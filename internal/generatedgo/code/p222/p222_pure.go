package p222

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p221"
	"sync/atomic"
	p "unsafe"
)

func Fn1423(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, x, y, e, z, A, b, B, f, d, C, n, D, E, F, G i
	var o, q, H, g, h, r, c, s, K, L, k, N, O, t, P i
	var w j
	l = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if x != 0 {
		k = l
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if y != 0 {
		k = l
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+16))
	if e != z {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	b = Fn3730(m, 328, 521005, 324)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = 0
f:
	if f == 320 {
		goto g
	}
	d = b + f
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = w
	if A&8 != 0 {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
		*I(p.Add(a, v(u(d))+16)) = C | 8
	}
	f = f + 20
	goto f
c:
	*I(p.Add(a, v(u(l0))+40)) = 1
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 521005, 231, 95185)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 3, 109, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
b:
	return k
d:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = K & -5
	L = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = L + 1
	k = c
	goto b
e:
	if e != 0 {
		goto h
	}
	G = *I(p.Add(a, u(l0)))
	g = G
i:
	*I(p.Add(a, v(u(l0))+4)) = g
	h = g
	r = 0
j:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	if h == 0 {
		goto c
	}
	c = h + r*20
	goto d
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 324, 4))) = 0
	n = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(b))+320)) = n
	D = *I(p.Add(a, u(l0)))
	if D != 0 {
		goto k
	}
	*I(p.Add(a, u(l0))) = b
l:
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	E = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = E + 16
	F = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = F + 1
	c = b
	goto d
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 324, 4))) = b
	goto l
h:
	o = *I(p.Add(a, v(u(l0))+4))
	q = e & 15
	if q != 0 {
		h = o
		r = q
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 324, 4)))
	g = H
	goto i
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ab, b, G, H, ac, c, ad, s, f, ae, J, K, L, l, d i
	var t, w, N, af, x, ag, ah, ai, O, P, aj, ak, al, n, g, h i
	var y, j, am, Q, R, S, o, e, z, A, T, an, C, ao, ap, aq i
	var U, V, ar, as, at, D, W, au, av, X, aw, Y, ax, ay, E, az i
	var Z, aA, q, aB, aC, aa, aD, aE, aF, F, aG, k i
	_, _ = af, an
	r = 0
	ab = m.G0
	b = ab - 16
	m.G0 = b
	G = 8
	Fn3414(m, l0+G, b+G, r, r)
	a = m.M
	H = b + 12
	if H == 0 {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = ac
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ad == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = s + -1
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if ae&4 == 0 {
		goto i
	}
	J = *I(p.Add(a, v(u(c))+8))
	K = 0
	if K < J {
		goto j
	}
	L = K
k:
	l = 0
	d = l
	t = l
	w = l
	N = l
l:
	if L == d {
		goto m
	}
	af = base.B2i32(f == d)
	if f == d {
		goto n
	}
	x = N
o:
	ag = *I(p.Add(a, u(c)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+t)), 0, 4)))
	ai = Fn1357(m, ah)
	a = m.M
	if f == d {
		goto p
	}
	O = 0
q:
	d = d + 1
	t = t + 4
	w = (x^-1)&32 + w + O
	N = x
	goto l
b:
	m.G0 = b + 16
	return k
r:
	if l1 == 0 {
		goto d
	}
	if l3 != 0 {
		goto s
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if Y == 0 {
		goto d
	}
	if u(g) <= u(l2) {
		q = Y
		goto g
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 520658, 439, 356902)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 5, 129, E, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = E
	goto b
c:
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 520658, 431, 356902)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 5, 102, X, X)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = r
	goto b
e:
	g = base.I32_div_s(n+7, i(8))
	if u(n+14) < 15 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = y + -1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if am&4 == 0 {
		goto t
	}
	Q = *I(p.Add(a, v(u(h))+8))
	R = 0
	if R < Q {
		goto u
	}
	S = R
v:
	o = 0
	e = o
	z = o
	A = o
	T = o
w:
	if S == e {
		goto x
	}
	an = base.B2i32(j == e)
	if j == e {
		goto y
	}
	C = T
z:
	ao = *I(p.Add(a, u(h)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+z)), 0, 4)))
	aq = Fn1357(m, ap)
	a = m.M
	if j == e {
		goto A
	}
	U = 0
B:
	e = e + 1
	z = z + 4
	A = (C^-1)&32 + A + U
	T = C
	goto w
i:
	if s != 0 {
		goto C
	}
	n = 0
	goto e
j:
	L = J
	goto k
m:
	if s != 0 {
		goto D
	}
	P = 0
E:
	n = P
	goto e
n:
	x = -1
	goto o
p:
	O = ai
	goto q
D:
	P = w
	goto E
C:
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+f<<2)), 0, 4)))
	al = Fn1357(m, ak)
	a = m.M
	n = al + f<<5
	goto e
f:
	W = 14
	if u(W) < u(D+W) {
		goto r
	}
	goto c
t:
	if y != 0 {
		goto F
	}
	D = 0
	goto f
u:
	S = Q
	goto v
x:
	if y != 0 {
		goto G
	}
	V = 0
H:
	D = V
	goto f
y:
	C = -1
	goto z
A:
	U = aq
	goto B
G:
	V = A
	goto H
F:
	ar = *I(p.Add(a, u(h)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+j<<2)), 0, 4)))
	at = Fn1357(m, as)
	a = m.M
	D = at + j<<5
	goto f
a:
	return 0
d:
	k = g
	goto b
g:
	aB = *I(p.Add(a, v(u(b))+12))
	if 0 <= g {
		goto I
	}
	aa = -1
J:
	if -1 < aa {
		goto K
	}
	if l3 == 0 {
		goto L
	}
	Fn3734(m, q, 520658, 453)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
L:
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 520658, 454, 356902)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 5, 106, F, F)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = F
	goto b
s:
	Z = Fn3730(m, g, 520658, 441)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if Z != 0 {
		q = Z
		goto g
	}
	k = 0
	goto b
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	goto d
I:
	aC = Fn1378(m, aB, q, g, 0, 1)
	a = m.M
	aa = aC
	goto J
}
func Fn1782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, h, t, w, x, j, y, z, A, k, B, C, D, d, E i
	var F, l, e, n, G, H, J, c, o, K, q, L, N, f, g, O i
	var P, r, Q, R i
	b = Fn3731(m, 112, 531663, 134)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	h = Fn4025(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = h
	if h != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531663, 141, 261567)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 10, 524303, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3734(m, b, 531663, 142)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	return b
b:
	return 0
a:
	return 0
g:
	A = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(80), 4))), u(A))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = l1
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14758300, 4)))
	*I(p.Add(a, v(u(b))+92)) = k
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	*I(p.Add(a, v(u(b))+72)) = B & -1025
	if l0 == 0 {
		goto h
	}
	C = Fn2429(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	f = 524326
	g = 158
d:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531663, g, 261567)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 10, f, r, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	Fn1783(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	*I(p.Add(a, v(u(b))+72)) = G & -1025
	H = Fn3571(m, l1, 7, b, b+84)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	c = b + 8
	base.MemoryFill(m, c, i(0), i(56))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 3
	o = -1
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+24)) = o
	K = *I(p.Add(a, v(u(b))+92))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if q == 0 {
		goto c
	}
	L = m.T0[q].(func(*base.Module, i) i)(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	f = 786693
	g = 184
	goto d
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, v(u(b))+92)) = e
	if e != 0 {
		n = e
		goto e
	}
	f = 524326
	g = 167
	goto d
i:
	*I(p.Add(a, v(u(b))+96)) = l0
	l = l0
	goto f
h:
	d = Fn2506(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+96)) = d
	if d != 0 {
		l = d
		goto f
	}
	F = *I(p.Add(a, v(u(b))+92))
	n = F
	goto e
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, b, g, q, r, c, s, t, w, d, x, y, z, A, B i
	var C, D, E, F, G, H, J, h, j, K, L, k, N, O, P, Q i
	var l, R, S, T, n, U, V, e i
	_ = E
	f = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	g = b + 108
	if g == f {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = r
e:
	c = Fn3230(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 520500, 36, 31803)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 524294, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = d
c:
	m.G0 = b + 112
	return e
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	z = Fn4149(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn3224(m, c, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+108))
	E = Fn1105(m, b+16, 80, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 520500, 42, 31803)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = b + 16
	Fn2574(m, 6, 118, 173727, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	Fn3229(m, c)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		e = f
		goto c
	}
a:
	return 0
d:
	e = c
	goto c
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 4)))
	if j == 0 {
		goto h
	}
	K = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, c, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto d
h:
	k = *I(p.Add(a, v(u(h))+36))
	if k == 0 {
		goto i
	}
	N = m.T0[k].(func(*base.Module, i, i) i)(m, c, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 520500, 52, 31803)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 145, l, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 520500, 56, 31803)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 144, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3353(m *base.Module, l0 int32) {
	a := m.M
	var b, c, l, t, w, x, d, y, e, n, z, A, B, f, C, g i
	var o, D, E, F, h, G, j, q, H, K, L, k, N, r, s, O i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b&49648 == 0 {
		goto g
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == 0 {
		d = c
		goto b
	}
	if c != 0 {
		goto h
	}
	d = 0
b:
	Fn3384(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+20)) = 0
	return
g:
	if b&2048 == 0 {
		goto i
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if n == 0 {
		f = e
		goto c
	}
	if e != 0 {
		goto j
	}
	f = 0
c:
	Fn2913(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+20)) = 0
	return
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	m.T0[t].(func(*base.Module, i))(m, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *I(p.Add(a, v(u(l0))+20))
		d = x
		goto b
	}
a:
	return
i:
	if b&12288 == 0 {
		goto k
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if o == 0 {
		h = g
		goto d
	}
	if g != 0 {
		goto l
	}
	h = 0
d:
	Fn2943(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+20)) = 0
	return
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	m.T0[z].(func(*base.Module, i))(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+20))
	f = B
	goto c
k:
	if b&1536 == 0 {
		goto m
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if q == 0 {
		k = j
		goto e
	}
	if j != 0 {
		goto n
	}
	k = 0
e:
	Fn2584(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+20)) = 0
	return
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	m.T0[D].(func(*base.Module, i))(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+20))
	h = F
	goto d
m:
	if b&6 == 0 {
		goto o
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 0 {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+16))
	if s == 0 {
		goto f
	}
	Fn2994(m, s, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+20)) = 0
o:
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	m.T0[H].(func(*base.Module, i))(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+20))
	k = L
	goto e
}
func Fn4018(m *base.Module, l0 int32) {
	var c u
	a := m.M
	var g, F, w, G, H, J, K, b, L, x, N, O, d, y, z, P i
	var k, A, l, C, Q, R, S, T, n, o, W, X, Y, Z, f, aa i
	var D, ab, ac, h, ad, ae, af, ag, ah, q, r, ai, aj, ak, al, E i
	var am, an, ao, ap, aq, ar, s, t, as, at, au, e, av, aw, ax, ay i
	var az, aA i
	var aB, aC j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, K, O, P, S, X, Y, ac, ag, aj, ak, an, aq, at, au, aA
	_ = aB
	g = l0 + 36
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if F&15 != 0 {
		goto b
	}
	w = 0
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if G == w {
		goto c
	}
b:
	H = Fn9547(m, g, 0)
	a = m.M
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	K = Fn9550(m, g)
	a = m.M
	b = l0 + 60
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if L&15 != 0 {
		goto d
	}
	x = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if N == x {
		goto e
	}
d:
	O = Fn9547(m, b, 0)
	a = m.M
e:
	d = l0 + 84
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if !(1 < u(y-z)) {
		P = Fn9520(m, d, b, 0)
		a = m.M
		goto f
	}
	k = 1
	*I(p.Add(a, v(u(l0))+32)) = z + k
	A = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = A + k
	l = *I(p.Add(a, v(u(l0))+28))
	C = base.I32_rem_u_s(l+k, y)
	*I(p.Add(a, v(u(l0))+28)) = C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(C))
	Q = *I(p.Add(a, v(u(l0))+8))
	aB = j(base.AtomicRmwOrU64(V(p.Add(a, base.AtomicEA(m, Q+l<<3, i(0), 8))), base.Ui64(j(0))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if R != 0 {
		goto g
	}
	S = Fn9521(m, d, 1)
	a = m.M
h:
	Y = Fn9550(m, b)
	a = m.M
	Z = *I(p.Add(a, v(u(l0))+8))
	f = l0 + 132
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aa&15 != 0 {
		goto i
	}
	D = 0
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(D), base.Ui32(i(10))))
	if ab == D {
		goto j
	}
i:
	ac = Fn9547(m, f, 0)
	a = m.M
j:
	h = l0 + 156
k:
	ad = *I(p.Add(a, v(u(l0))+24))
	if ad != A {
		goto l
	}
m:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	aC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z+l<<3, i(0), 8)))))
	if aC != 0 {
		goto m
	}
	ae = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = ae + 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if af != 0 {
		goto n
	}
	ag = Fn9521(m, h, -1)
	a = m.M
o:
	ak = Fn9550(m, f)
	a = m.M
	al = i(*B(p.Add(a, u(b))))
	if al&15 != 0 {
		goto p
	}
	E = 0
	am = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if am == E {
		goto q
	}
p:
	an = Fn9547(m, b, 0)
	a = m.M
q:
	ao = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = ao + -1
	ap = *I(p.Add(a, u(d)))
	if ap != 0 {
		goto r
	}
	aq = Fn9521(m, d, 1)
	a = m.M
s:
	au = Fn9550(m, b)
	a = m.M
	e = J
t:
	if e == 0 {
		goto u
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aw = *I(p.Add(a, v(u(e))+4))
	ax = *I(p.Add(a, u(e)))
	m.T0[ax].(func(*base.Module, i))(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn3734(m, e, 530620, 500)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = av
	goto t
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if T == 0 {
		goto v
	}
	n = l0 + 92
w:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(o), base.Ui32(o+1)))
	if o != W {
		goto w
	}
	X = Fn9368(m, n, 1)
	a = m.M
v:
	goto h
l:
	aA = Fn9520(m, h, f, 0)
	a = m.M
	goto k
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if ah == 0 {
		goto x
	}
	q = l0 + 164
y:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(r), base.Ui32(r+1)))
	if r != ai {
		goto y
	}
	aj = Fn9368(m, q, 2147483647)
	a = m.M
x:
	goto o
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if ar == 0 {
		goto z
	}
	s = l0 + 92
A:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(t), base.Ui32(t+1)))
	if t != as {
		goto A
	}
	at = Fn9368(m, s, 1)
	a = m.M
z:
	goto s
u:
	return
a:
	return
}
func Fn4547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, B, C, c, D, d, E, F, f, G, H, K, L, N, O i
	var g, P, h, k, Q, l, n, R, o, q, S, r, s, T, t, U i
	var V, W, X, Y, Z, aa, ab, w, ac, ad, ae, x, y, af, ag, e i
	var z j
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	C = *I(p.Add(a, v(u(l1))+4))
	c = Fn4604(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = d
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	*I(p.Add(a, v(u(b))+4)) = d
	if c != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 527326, 862, 299339)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 5, 524292, f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = d
d:
	m.G0 = b + 32
	return e
a:
	return 0
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	*I(p.Add(a, v(u(c))+92)) = H & -61441
	K = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = K | l2
	L = *I(p.Add(a, v(u(l1))+4))
	N = Fn4566(m, b+8, b+4, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	if l2 == 4096 {
		goto f
	}
	if l2 != 0 {
		goto b
	}
	g = b + 8
	if g != 0 {
		goto g
	}
	h = 1
h:
	if h != 0 {
		goto c
	}
b:
	Fn4602(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	goto d
c:
	ad = Fn4562(m, c, l0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	if l2 != 0 {
		goto i
	}
	x = 6
j:
	y = Fn3238(m, B, x, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto d
	}
	goto b
f:
	k = b + 8
	if k != 0 {
		goto k
	}
	l = 1
l:
	if l != 0 {
		goto c
	}
	n = b + 8
	if n != 0 {
		goto m
	}
	o = 64
n:
	q = b + 8
	if q != 0 {
		goto o
	}
	r = 64
p:
	s = b + 8
	if s != 0 {
		goto q
	}
	t = 20
r:
	U = Fn4140(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn3098(m, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn4140(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn3098(m, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = Fn4517(m, W, aa, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+72)) = w
	if w == 0 {
		goto b
	}
	goto c
g:
	P = Fn9463(m, g, 17638484, 20)
	a = m.M
	h = base.B2i32(P == 0)
	goto h
k:
	Q = Fn9463(m, k, 17638484, 20)
	a = m.M
	l = base.B2i32(Q == 0)
	goto l
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = R
	goto n
o:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	r = S
	goto p
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	t = T
	goto r
i:
	if l2 != 4096 {
		goto b
	}
	x = 912
	goto j
}
func Fn5301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, h, j, d, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, e, D, E, F, G, f i
	g = m.G0
	c = g - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	h = Fn9471(m, b, 912091)
	a = m.M
	if h == 0 {
		goto c
	}
	j = Fn9471(m, b, 369366)
	a = m.M
	if j == 0 {
		goto c
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d == 121 {
		goto f
	}
	if d != 89 {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if k != 0 {
		goto e
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 255
g:
	f = 1
h:
	m.G0 = c + 16
	return f
a:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	Fn2573(m, 526028, 291, 306709)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	e = 0
	Fn2574(m, 34, 104, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = F
	*I(p.Add(a, v(u(c))+8)) = 1019130
	*I(p.Add(a, v(u(c))+4)) = E
	*I(p.Add(a, u(c))) = 1019199
	Fn2568(m, 4, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	f = e
	goto h
i:
	q = Fn9471(m, b, 919137)
	a = m.M
	if q == 0 {
		goto b
	}
	r = Fn9471(m, b, 383293)
	a = m.M
	if r == 0 {
		goto b
	}
	if d == 110 {
		goto j
	}
	if d != 78 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if s == 0 {
		goto b
	}
	t = i(*B(p.Add(a, v(u(b))+1)))
	if t != 79 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if w == 0 {
		goto b
	}
	goto a
e:
	n = Fn9471(m, b, 801962)
	a = m.M
	if n == 0 {
		goto c
	}
	o = Fn9471(m, b, 141149)
	a = m.M
	if o != 0 {
		goto i
	}
	goto c
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if l == 0 {
		goto c
	}
	goto e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	goto g
j:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if x == 0 {
		goto b
	}
	y = i(*B(p.Add(a, v(u(b))+1)))
	if y != 111 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if z != 0 {
		goto a
	}
	goto b
d:
	return 0
}
func Fn7163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, b, G, r, H, J, e, K, L, s, t, w, x, N, d i
	var y, z, A, O, P, Q, R, S, f, g, h, j, T, U, C, D i
	var V, W, X, k, l, n, o, Y, Z, E, c i
	q = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	r = l1 & 3
	if r != 0 {
		goto f
	}
	c = 1
a:
	m.G0 = b + 64
	return c
f:
	if l3 == G {
		goto g
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn2573(m, 522553, 978, 377943)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	e = 0
	Fn2574(m, 57, 173, e, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = e
	goto a
g:
	if l1&2 == 0 {
		goto h
	}
	L = i(*B(p.Add(a, v(u(l0))+8)))
	s = 1
	t = L & s
	if l1&s == 0 {
		d = t
		goto c
	}
	w = 0
	if t == w {
		d = w
		goto c
	}
i:
	N = *I(p.Add(a, v(u(l0))+68))
	d = base.B2i32(N != 0)
c:
	if r == 3 {
		goto j
	}
	c = d
	goto a
b:
	return 0
h:
	x = 1
	if l1&x == 0 {
		d = x
		goto c
	}
	goto i
j:
	if u(l2) < 2 {
		goto k
	}
	if d == 0 {
		c = q
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+68))
	A = *I(p.Add(a, u(l0)))
	if l2 != 2 {
		goto l
	}
	O = Fn2190(m, A, b, z, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto d
	}
m:
	c = 0
	goto a
k:
	if d == 0 {
		c = q
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+68))
	if l2&1 != 0 {
		goto n
	}
	Fn2193(m, b, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
o:
	X = *I(p.Add(a, v(u(l0))+72))
	k = l0 + 9
	l = b
	n = X
	o = 0
p:
	if n == 0 {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	E = 1
	k = k + E
	l = l + E
	n = n + -1
	o = Y ^ Z | o
	goto p
d:
	S = *I(p.Add(a, v(u(l0))+72))
	f = l0 + 9
	g = b
	h = S
	j = 0
q:
	if h == 0 {
		goto r
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	C = 1
	f = f + C
	g = g + C
	h = h + -1
	j = T ^ U | j
	goto q
l:
	Q = Fn2253(m, A, b, z, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		goto m
	}
	goto d
r:
	c = base.B2i32(j&255 == 0)
	goto a
n:
	Fn2245(m, b, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto o
e:
	c = base.B2i32(o&255 == 0)
	goto a
	goto e
}
func Fn7217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, q, r, f, s, t, w, x, g, h, j, c, y, d, z i
	var e, A, B, C, k, D, E, F, G, l, H, J, K, L, N, O i
	var P, n, Q, R i
	b = Fn3819(m, l1, 43428)
	a = m.M
	if b == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if o == 5 {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 522500, 188, 536452)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 524550, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
c:
	return 0
b:
	e = Fn3819(m, l1, 155499)
	a = m.M
	if e == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if A == 4 {
		goto g
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 522500, 203, 536452)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 524550, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3742(m, t, w, 522500, 191)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = 1
	if u(h) < u(g) {
		goto h
	}
	j = h
i:
	c = Fn3739(m, j, 522500, 193)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto j
	}
	z = *I(p.Add(a, v(u(b))+8))
	base.MemoryCopy(m, c, z, d)
j:
	*I(p.Add(a, v(u(l0))+12)) = d
	goto b
a:
	return 0
h:
	j = g
	goto i
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if J == 0 {
		goto e
	}
	K = *I(p.Add(a, u(l0)))
	L = Fn5710(m, l0+16, l1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 522500, 213, 536452)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 524550, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3734(m, E, 522500, 206)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = Fn3747(m, G, 522500, 207)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = l
	if l == 0 {
		goto c
	}
	goto d
e:
	R = *I(p.Add(a, v(u(l0))+8))
	return base.B2i32(R != 0)
}
func Fn7601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, l, e, n, o, w, x, y, q, z, A, C, D, r, E i
	var s, F, G, f, H, J, K, g, L, h, c, j, k, N, O, P i
	var Q, R, d i
	t = m.G0
	b = t - 80
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 != 64 {
		d = 0
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	n = e & 2
	if e&8 == 0 {
		goto e
	}
	if n != 0 {
		goto f
	}
	o = 0
	w = *I(p.Add(a, u(l0)))
	x = Fn2625(m, w, 1067314, o, l3, l4, b+16, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	q = 64
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if z != q {
		goto c
	}
	A = i(*B(p.Add(a, v(u(l0))+272)))
	h = b + 16
	c = A
	j = q
d:
	k = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Q = Fn2186(m, h, j, l1, l+9, i(u(c)>>2)&k, i(u(c)>>3)&k, i(u(c)>>4)&k, l0+273, N, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
b:
	m.G0 = b + 80
	return d
e:
	if n == 0 {
		h = l3
		c = e
		j = l4
		goto d
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 528272, 614, 26482)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 243, g, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = g
	goto b
f:
	s = 64
	if l4 == s {
		h = l3
		c = e
		j = s
		goto d
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 528272, 608, 26482)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 166, f, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = f
	goto b
c:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 528272, 602, 26482)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 241, r, r)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		d = o
		goto b
	}
a:
	return 0
}
func Fn7998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, d, h, k, o, l, e, f, q, r, g, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, K, L, N i
	var O, P, Q j
	n = m.G0
	c = n - 32
	m.G0 = c
	d = Fn9478(m, l2)
	a = m.M
	if 2147483640 <= u(d) {
		goto d
	}
	if u(d) < 11 {
		goto e
	}
	h = d | 7
	k = Fn9012(m, h+1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = h + -2147483647
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+12)) = d
	e = k
f:
	if d == 0 {
		f = e
		goto b
	}
	base.MemoryCopy(m, e, l2, d)
	f = e
b:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+d)), 0, 1))) = b(q)
	Fn7997(m, c+20, l1, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	g = Fn7939(m, l0, c+20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+20))
	H = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, G, H&2147483647)
	a = m.M
h:
	K = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < K {
		goto i
	}
	L = *I(p.Add(a, v(u(c))+8))
	N = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, L, N&2147483647)
	a = m.M
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9685952
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = Q
	m.G0 = c + 32
	return g
d:
	Fn9654(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))) = b(d)
	l = c + 8
	if d == 0 {
		f = l
		goto b
	}
	e = l
	goto f
a:
	return 0
c:
	z = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < A {
		goto j
	}
	C = *I(p.Add(a, v(u(c))+8))
	D = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < w {
		goto k
	}
	x = *I(p.Add(a, v(u(c))+20))
	y = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, x, y&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var k, b, l, c, n, f, o, q, r, s, t, w, x, y, z, g i
	var A, B i
	var C, e, h, d j
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == l1 {
		goto f
	}
	l = m.G1
	c = l + 28
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = 0
	*I(p.Add(a, u(c))) = f
	o = base.AtomicLoad32_8u(m, f, i(17640228))
	if o&1 != 0 {
		goto c
	}
	q = Fn8947(m, 17640228)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	s = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = s
	Fn8949(m, 17640228)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	e = Fn9459(m, l0, b+12, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if B != l1 {
		goto d
	}
	if g != 68 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	if 0 < e {
		goto i
	}
	h = j(-9223372036854775807 - 1)
j:
	d = h
b:
	m.G0 = b + 16
	return d
e:
	d = 0
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto e
a:
	return 0
g:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto e
h:
	*I(p.Add(a, u(c))) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if A == l1 {
		d = e
		goto b
	}
	goto d
i:
	h = 9223372036854775807
	goto j
}
func Fn8226(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var l, b, n, c, o, h, q, r, s, t, w, x, y, z, A, B i
	var k, C, D i
	var E j
	var f, g, e d
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == l1 {
		goto e
	}
	n = m.G1
	c = n + 28
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	*I(p.Add(a, u(c))) = h
	q = base.AtomicLoad32_8u(m, h, i(17640228))
	if q&1 != 0 {
		goto c
	}
	r = Fn8947(m, 17640228)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	t = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = t
	Fn8949(m, 17640228)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	f = Fn9456(m, l0, b+12, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	if k == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if D == l1 {
		goto h
	}
	g = d(0)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	e = g
b:
	m.G0 = b + 16
	return e
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	e = d(0)
	goto b
a:
	return d(0)
f:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, u(c))) = o
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if C == l1 {
		e = f
		goto b
	}
	g = d(0)
	goto d
h:
	if k != 68 {
		e = f
		goto b
	}
	g = f
	goto d
}
func Fn9464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, n, e, c, k, f, o, q, r, g, s i
	var l j
	d = l1
	if u(l2) < 33 {
		goto b
	}
	if l2 != 0 {
		base.MemoryFill(m, l0, d, l2)
		return l0
	}
a:
	return l0
b:
	if l2 == 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(d)
	h = l0 + l2
	*B(p.Add(a, base.MemoryEA(m, v(u(h+-1)), 0, 1))) = b(d)
	if u(l2) < 3 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+1)) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(h+-3)), 0, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 1))) = b(d)
	if u(l2) < 7 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 1))) = b(d)
	if u(l2) < 9 {
		goto a
	}
	n = (0 - l0) & 3
	e = l0 + n
	c = d & 255 * 16843009
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	k = (l2 - n) & 60
	f = e + k
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = c
	if u(k) < 9 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = c
	*I(p.Add(a, v(u(e))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4))) = c
	if u(k) < 25 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = c
	*I(p.Add(a, v(u(e))+20)) = c
	*I(p.Add(a, v(u(e))+16)) = c
	*I(p.Add(a, v(u(e))+12)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-16)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-20)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-28)), 0, 4))) = c
	o = e&4 | 24
	q = k - o
	if u(q) < 32 {
		goto a
	}
	l = base.I64_extend_i32_u(c) * 4294967297
	r = q
	g = e + o
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = l
	s = r + -32
	if 31 < u(s) {
		r = s
		g = g + 32
		goto c
	}
	goto a
	goto a
}
func Fn9610(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var W, b, r, s, X, t, Y, w, q, x, Z, e, y, z, aa, A i
	var f, B i
	var C, D, h, k, E, c, F, l, n, G, g, H, K, L, ab, ac j
	var ad, N, ae, af, ag, O, d, P, Q, o, R, S, T, U, V, ah j
	var ai j
	_, _ = X, Y
	W = m.G0
	b = W - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	if l1|(l2^j(-9223372036854775807-1)) != 0 {
		goto c
	}
	C = 0
	if l4 == C {
		goto d
	}
	r = base.B2i32(l4 != C)
e:
	if r != 0 {
		goto b
	}
a:
	d = 32
	P = j(v(l1) >> (uint(d) % 64))
	Q = j(v(l3) >> (uint(d) % 64))
	o = 4294967295
	R = l1 & o
	S = l3 & o
	T = R * S
	U = j(v(T)>>(uint(d)%64)) + R*Q
	V = U&o + P*S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l2*l3 + l4*l1 + P*Q + j(v(U)>>(uint(d)%64)) + j(v(V)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = V<<(uint(d)%64) | T&o
	ah = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = ah
	ai = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = ai
	m.G0 = b + 48
	return
b:
	*I(p.Add(a, u(l5))) = 1
	goto a
c:
	if l3|(l4^j(-9223372036854775807-1)) != 0 {
		goto f
	}
	D = 0
	if l2 == D {
		goto g
	}
	s = base.B2i32(l2 != D)
h:
	if s != 0 {
		goto b
	}
	goto a
d:
	r = base.B2i32(1 < v(l3))
	goto e
f:
	h = 0
	X = base.B2i32(l2 < h)
	if l2 < h {
		goto i
	}
	k = l1
j:
	E = 0
	if l2 < h {
		goto k
	}
	c = l2
l:
	F = 0
	if c == F {
		goto m
	}
	t = base.B2i32(c < F)
n:
	if t != 0 {
		goto a
	}
	l = 0
	Y = base.B2i32(l4 < l)
	if l4 < l {
		goto o
	}
	n = l3
p:
	G = 0
	if l4 < l {
		goto q
	}
	g = l4
r:
	H = 0
	if g == H {
		goto s
	}
	w = base.B2i32(g < H)
t:
	if w != 0 {
		goto a
	}
	K = 63
	L = l2>>(uint(K)%64) ^ l4>>(uint(K)%64)
	if L|L != 0 {
		goto u
	}
	q = 16
	x = b + q
	Z = m.G0
	e = Z - q
	m.G0 = e
	Fn9612(m, e, -1, 9223372036854775807, n, g, 0)
	a = m.M
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	ac = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = ab
	m.G0 = e + q
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if c == N {
		goto v
	}
	y = base.B2i32(v(N) < v(c))
w:
	if y != 0 {
		goto b
	}
	goto a
g:
	s = base.B2i32(1 < v(l1))
	goto h
i:
	k = h - l1
	goto j
k:
	c = E - (l2 + base.I64_extend_i32_u(base.B2i32(l1 != E)))
	goto l
m:
	t = base.B2i32(v(k) < 2)
	goto n
o:
	n = l - l3
	goto p
q:
	g = G - (l4 + base.I64_extend_i32_u(base.B2i32(l3 != G)))
	goto r
s:
	w = base.B2i32(v(n) < 2)
	goto t
u:
	z = b + 32
	aa = m.G0
	A = 16
	f = aa - A
	m.G0 = f
	Fn9612(m, f, 0, j(-9223372036854775807-1), n, g, 0)
	a = m.M
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	af = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = ae
	m.G0 = f + A
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	if c == O {
		goto x
	}
	B = base.B2i32(v(c) <= v(O))
y:
	if B != 0 {
		goto a
	}
	goto b
v:
	y = base.B2i32(v(ad) < v(k))
	goto w
x:
	B = base.B2i32(v(k) <= v(ag))
	goto y
}
func Fn9863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, r, e, s, t, w, x, h, y, z, j, k, l, f, n i
	var A, o, C, D, E, F, G, H, J, g, K, L, N, d i
	q = m.G0
	c = q - 32
	m.G0 = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if r == 243 {
		goto d
	}
	e = 0
	if l3 == e {
		d = e
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 19 {
		d = e
		goto a
	}
d:
	if l2 == 245 {
		goto e
	}
	if l2 != 15 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 4
	h = 0
	*I(p.Add(a, v(u(c))+16)) = h
	*B(p.Add(a, v(u(c))+12)) = b(h)
	*I(p.Add(a, v(u(c))+8)) = 15
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1752, 4)))
	*I(p.Add(a, v(u(c))+20)) = j
	f = j + 12
c:
	n = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A&4096 != 0 {
		goto g
	}
	o = 3
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l0, l1, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		d = n
		goto a
	}
	if l3 == 0 {
		goto i
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	m.T0[H].(func(*base.Module, i))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
i:
	g = 0
	if l4 == g {
		d = g
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 92, 4)))
	m.T0[L].(func(*base.Module, i))(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = g
a:
	m.G0 = c + 32
	return d
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	l = 0
	*I(p.Add(a, v(u(c))+16)) = l
	*B(p.Add(a, v(u(c))+12)) = b(l)
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+20)) = 15078284
	f = 15078296
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 4
	k = 0
	*I(p.Add(a, v(u(c))+16)) = k
	*B(p.Add(a, v(u(c))+12)) = b(k)
	*I(p.Add(a, v(u(c))+8)) = 245
	*I(p.Add(a, v(u(c))+20)) = 16044356
	f = 16044368
	goto c
g:
	o = n
	goto h
}
func Fn11610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, c, w, f, e, x, h, y, z, g, A, C, l, D, E i
	var F, G, n, H, K, L, N, O, P, Q, R, S, T, U, V, W i
	var o i
	var X, q, r, s j
	d = 0
	t = m.G0
	c = t - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(d)
	*I(p.Add(a, v(u(c))+84)) = d
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = -2
	w = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if e == 0 {
		g = d
		goto b
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(x)
	h = *I(p.Add(a, v(u(f))+v(k[0])))
	y = *I(p.Add(a, base.MemoryEA(m, v(u((6-e)<<3)), 14720976, 4)))
	z = base.I32_rem_s(h, y)
	g = h - z
b:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 732, 4)))
	l = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i, i, j))(m, l, c, X)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 2
	n = 0
	*I(p.Add(a, v(u(c))+8)) = n
	*B(p.Add(a, v(u(c))+88)) = b(e)
	H = *I(p.Add(a, v(u(c))+12))
	K = *I(p.Add(a, v(u(c))+16))
	L = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+24)) = g
	q = 0
	*J(p.Add(a, u(c))) = q
	r = base.I64_extend_i32_s(L|(K<<6|H<<12))<<24 + base.I64_extend_i32_u(g)
	N = i(*B(p.Add(a, v(u(c))+28)))
	if N != 0 {
		goto c
	}
	s = r
d:
	*J(p.Add(a, v(u(c))+40)) = s
	O = Fn65686(m, c, c+48, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = O
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 15 < u(Q) {
		goto e
	}
	R = Fn28750(m, l1, 15)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		o = n
		goto f
	}
e:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	T = *I(p.Add(a, u(l1)))
	U = i(*B(p.Add(a, v(u(l0))+104)))
	V = Fn65686(m, c, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = V
	o = l1
f:
	m.G0 = c + 96
	return o
a:
	return 0
c:
	s = q - r
	goto d
}
func Fn11981(m *base.Module, l0 float64, l1 float64) float64 {
	n := m.M
	var H, I, x, J j
	var y, K, k, o, L, N, t, q, w, l, r, O i
	var f, a, z, b, P, Q, X, Y, R, S, A, B, Z, g, h, c d
	var C, e, T, U, aa, ab, V, W, E, F, s, ac, G d
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	H = base.I64_reinterpret_f64(l1)
	y = base.I32_wrap_i64(j(v(H) >> 32))
	K = base.I32_wrap_i64(H)
	if y+-1072693248|K != 0 {
		goto h
	}
	I = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(j(v(I)>>32)) & 2147483647
	if u(k) < 1141899264 {
		goto i
	}
	if base.F64_ne(l0, l0) != 0 {
		A = l0
		goto c
	}
	B = base.F64_copysign(d(1.5707963267948966), l0)
e:
	return B
h:
	N = i(u(y)>>30) & 2
	x = base.I64_reinterpret_f64(l0)
	t = N | base.I32_wrap_i64(j(v(x)>>63))
	q = base.I32_wrap_i64(j(v(x)>>32)) & 2147483647
	if q|base.I32_wrap_i64(x) != 0 {
		goto j
	}
	switch t {
	default:
		G = l0
	case 2:
		goto k
	case 3:
		goto l
	}
f:
	return G
c:
	B = A
	goto e
i:
	if 1071382527 < u(k) {
		goto m
	}
	if 1044381696 <= u(k) {
		a = l0
		o = -1
		goto a
	}
	A = l0
	goto c
a:
	z = base.F64_mul(a, a)
	b = base.F64_mul(z, z)
	P = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	Q = base.F64_mul(z, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(k) {
		goto n
	}
	B = base.F64_sub(a, base.F64_mul(a, base.F64_add(P, Q)))
	goto e
m:
	f = base.F64_abs(l0)
	if 1072889855 < u(k) {
		goto o
	}
	if 1072037887 < u(k) {
		goto p
	}
	a = base.F64_div(base.F64_add(base.F64_add(f, f), d(-1)), base.F64_add(f, d(2)))
	o = 0
	goto a
o:
	if 1073971199 < u(k) {
		goto q
	}
	a = base.F64_div(base.F64_add(f, d(-1.5)), base.F64_add(base.F64_mul(f, d(1.5)), d(1)))
	o = 2
	goto a
p:
	a = base.F64_div(base.F64_add(f, d(-1)), base.F64_add(f, d(1)))
	o = 1
	goto a
q:
	a = base.F64_div(d(-1), f)
	o = 3
	goto a
n:
	L = o << 3
	X = *D(p.Add(n, base.MemoryEA(m, v(u(L)), 9826080, 8)))
	Y = *D(p.Add(n, base.MemoryEA(m, v(u(L)), 9826112, 8)))
	R = base.F64_sub(X, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(P, Q)), Y), a))
	if I < 0 {
		goto r
	}
	S = R
s:
	A = S
	goto c
r:
	S = base.F64_neg(R)
	goto s
j:
	w = y & 2147483647
	if w|K != 0 {
		goto t
	}
	return base.F64_copysign(d(1.5707963267948966), l0)
l:
	return d(-3.141592653589793)
k:
	return d(3.141592653589793)
t:
	if w != 2146435072 {
		goto u
	}
	if q == 2146435072 {
		Z = *D(p.Add(n, base.MemoryEA(m, v(u(t<<3)), 9826144, 8)))
		return Z
	}
	ac = *D(p.Add(n, base.MemoryEA(m, v(u(t<<3)), 9826176, 8)))
	G = ac
	goto f
u:
	if q == 2146435072 {
		goto v
	}
	if u(q) <= u(w+67108864) {
		goto w
	}
v:
	return base.F64_copysign(d(1.5707963267948966), l0)
w:
	if N == 0 {
		goto x
	}
	if u(q+67108864) < u(w) {
		s = d(0)
		goto y
	}
x:
	g = base.F64_abs(base.F64_div(l0, l1))
	J = base.I64_reinterpret_f64(g)
	l = base.I32_wrap_i64(j(v(J)>>32)) & 2147483647
	if u(l) < 1141899264 {
		goto z
	}
	if base.F64_ne(g, g) != 0 {
		E = g
		goto d
	}
	F = base.F64_copysign(d(1.5707963267948966), g)
g:
	s = F
y:
	switch t {
	default:
		G = s
		goto f
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
d:
	F = E
	goto g
z:
	if 1071382527 < u(l) {
		goto D
	}
	if 1044381696 <= u(l) {
		c = g
		r = -1
		goto b
	}
	E = g
	goto d
b:
	C = base.F64_mul(c, c)
	e = base.F64_mul(C, C)
	T = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	U = base.F64_mul(C, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(l) {
		goto E
	}
	F = base.F64_sub(c, base.F64_mul(c, base.F64_add(T, U)))
	goto g
D:
	h = base.F64_abs(g)
	if 1072889855 < u(l) {
		goto F
	}
	if 1072037887 < u(l) {
		goto G
	}
	c = base.F64_div(base.F64_add(base.F64_add(h, h), d(-1)), base.F64_add(h, d(2)))
	r = 0
	goto b
F:
	if 1073971199 < u(l) {
		goto H
	}
	c = base.F64_div(base.F64_add(h, d(-1.5)), base.F64_add(base.F64_mul(h, d(1.5)), d(1)))
	r = 2
	goto b
G:
	c = base.F64_div(base.F64_add(h, d(-1)), base.F64_add(h, d(1)))
	r = 1
	goto b
H:
	c = base.F64_div(d(-1), h)
	r = 3
	goto b
E:
	O = r << 3
	aa = *D(p.Add(n, base.MemoryEA(m, v(u(O)), 9826080, 8)))
	ab = *D(p.Add(n, base.MemoryEA(m, v(u(O)), 9826112, 8)))
	V = base.F64_sub(aa, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(T, U)), ab), c))
	if J < 0 {
		goto I
	}
	W = V
J:
	E = W
	goto d
I:
	W = base.F64_neg(V)
	goto J
C:
	return base.F64_add(base.F64_add(s, d(-1.2246467991473532e-16)), d(-3.141592653589793))
B:
	return base.F64_sub(d(3.141592653589793), base.F64_add(s, d(-1.2246467991473532e-16)))
A:
	return base.F64_neg(s)
}
func Fn12149(m *base.Module, l0 int32) int64 {
	a := m.M
	var bS, c, bT, av, bU, bV, bW, bX, bY, aw, bZ, b0, b1, b2, b3, b4 i
	var ax, o, b5, b6, Q, e, ay, b7, az, aA, w, R, n, g, b8, aB i
	var b9, aC, r, f, aD, A, ca, h, aE, S, l, aF, aG, T, aH, U i
	var aI, V, cb, cc, aJ, aK, aL, aM, aN, cd, s, aO, q, aP, W, aQ i
	var X, ce, aR, aS, aT, cf, aU, C, aV, cg, Y, Z, ch, t, aW, aa i
	var aX, aY, aZ, a0, a1, a2, a3, ab, x, F, ci, a4, a5, a6, cj, ac i
	var a7, a8, a9, ba, D, ck, ad, G, ae, bb, af, ag, cl, ah, bc, bd i
	var be, bf, bg, bh, bi, E, y, bj, bk, cm, cn, bl, bm, H, K, bn i
	var co, bo, bp, ai, bq, br, bs, bt, bu, bv, aj, bw, cp, bx, ak, by i
	var z, bz, bA, bB, al, bC, am, bD, an, cq, cr, ao, ap, bE, bF, aq i
	var bG, cs, bH, ar, bI, bJ, ct, cu, cv, bK, cw, cx, cy, cz, cA, cB i
	var cC, L, bL, cD, as, bM, at, au, bN, bO, N, bP, bQ, O, bR, cE j
	var P j
	var cF d
	_, _, _, _ = ca, ci, cj, ct
	bS = m.G0
	c = bS - 128
	m.G0 = c
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 84, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, av)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	switch bW + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	cv = *I(p.Add(a, v(u(l0))+116))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 128, 4)))
	cF = m.T0[cx].(func(*base.Module, i) d)(m, bK)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	cz = *I(p.Add(a, v(u(l0))+116))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(cB)
	P = base.I64_trunc_sat_f64_s(base.F64_ceil(cF))
f:
	m.G0 = c + 128
	return P
v:
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ax
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(ax)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	o = Fn12150(m, l0, c+8)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if o != 0 {
		goto w
	}
	P = 0
	goto f
u:
	bY = *I(p.Add(a, v(u(l0))+116))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 132, 4)))
	cC = m.T0[b0].(func(*base.Module, i) j)(m, aw)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		b2 = *I(p.Add(a, v(u(l0))+116))
		b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
		b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 106, 1))))
		*B(p.Add(a, v(u(l0))+106)) = b(b4)
		P = cC
		goto f
	}
b:
	return 0
w:
	b6 = i(*B(p.Add(a, v(u(l0))+107)))
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = Q
	e = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(Q)
	*J(p.Add(a, v(u(c))+72)) = 1
	ay = base.I32_div_s(i(1), i(9))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	az = 8
	aA = 9
	w = base.I32_div_s(b7+az, aA)
	R = *I(p.Add(a, u(o)))
	n = base.I32_div_s(R+az, aA)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	switch i(2) {
	case 0:
		goto x
	case 1, 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
		r = 0
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aD = g - n
	A = n + ay
	ca = base.B2i32(g < A)
	if g < A {
		goto B
	}
	h = Q
C:
	if -1 < h+R {
		goto D
	}
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aE
	*B(p.Add(a, v(u(e))+12)) = b(aE)
	*J(p.Add(a, u(e))) = 1
g:
	if b6 != 1 {
		goto E
	}
	K = c + 72
	bn = c + 64
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if co != 0 {
		at = 0
		goto h
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	bp = *I(p.Add(a, u(K)))
	if 1 <= bp {
		goto F
	}
	bt = bo
	bM = 0
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = bM
	bu = 0
	bv = *I(p.Add(a, v(u(K))+4))
	if bv < 1 {
		ak = bu
		goto i
	}
	aj = bt
	bw = bv + 9
H:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if cp == 0 {
		goto I
	}
	by = 1
J:
	bJ = by
K:
	ct = Fn28811(m, o, 30, bJ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	cE = *J(p.Add(a, v(u(c))+64))
	P = cE
	goto f
x:
	r = 10
	goto c
A:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if b9 != 0 {
		goto L
	}
	aC = 10
M:
	r = aC
	goto c
z:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if b8 != 0 {
		goto N
	}
	aB = 0
O:
	r = aB
	goto c
y:
	r = 5
	goto c
N:
	aB = 10
	goto O
L:
	aC = 0
	goto M
D:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if g < A {
		goto P
	}
	l = ay
Q:
	if e == o {
		aK = S
		goto R
	}
	if l < w {
		goto S
	}
	aF = l
T:
	aG = 2
	T = aF<<(uint(aG)%32) + n<<(uint(aG)%32)
	if T < 1 {
		goto U
	}
	aH = T + S
	U = T + f + -4
V:
	aI = -4
	V = aH + aI
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = cb
	if u(S) < u(V) {
		aH = V
		U = U + aI
		goto V
	}
U:
	cc = i(*B(p.Add(a, v(u(o))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(cc)
	if g < n {
		goto W
	}
	aJ = n
X:
	*I(p.Add(a, u(e))) = aJ * 9
	aK = f
R:
	if l <= w {
		goto Y
	}
	if g < A {
		goto Z
	}
	aL = A
aa:
	aM = (aL - (n + w)) << 2
	if aM == 0 {
		H = h
		goto j
	}
	aN = 2
	base.MemoryFill(m, f+n<<(uint(aN)%32)+w<<(uint(aN)%32), i(0), aM)
	H = h
j:
	*I(p.Add(a, v(u(e))+4)) = H
	goto g
B:
	h = aD * 9
	goto C
P:
	l = aD
	goto Q
S:
	aF = w
	goto T
W:
	aJ = g
	goto X
Y:
	cd = *I(p.Add(a, v(u(o))+4))
	if cd <= h {
		H = h
		goto j
	}
	s = l + n
	aO = s<<2 + -4
	q = f + aO
	aP = l * 9
	if h != aP {
		goto ab
	}
	W = aK + aO
	if r == 5 {
		goto ac
	}
	if r != 0 {
		goto d
	}
	aQ = w - l
	if aQ < 1 {
		goto d
	}
	X = W + aQ<<2
ad:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if ce != 0 {
		goto k
	}
	aR = X + -4
	if u(aR) <= u(W) {
		goto d
	}
	X = aR
	goto ad
Z:
	aL = g
	goto aa
e:
	if w <= l {
		goto l
	}
	if u(R+16) < 17 {
		goto ae
	}
	aW = s
af:
	if h != 0 {
		goto ag
	}
	aa = aW
ah:
	if g <= aa {
		goto l
	}
	aX = 2
	aY = aa << (uint(aX) % 32)
	aZ = f + aY
	a0 = aZ + 4
	a1 = g<<(uint(aX)%32) + f
	if u(a1) < u(a0) {
		goto ai
	}
	a2 = a1
aj:
	a3 = (f^-1-aY+a2)&-4 + 4
	if a3 == 0 {
		goto l
	}
	base.MemoryFill(m, aZ, i(0), a3)
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if 999999999 < ab {
		goto ak
	}
	if ab != 0 {
		E = t
		y = h
		goto a
	}
	af = t
al:
	if af == f {
		goto am
	}
	ag = af + -4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if cl != 0 {
		E = ag
		y = h
		goto a
	}
	af = ag
	goto al
an:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = ch + 1
	t = q
	goto e
k:
	if 1 <= s {
		goto an
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 1000000000
	t = q + 4
	goto e
ab:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u((aP+(h^-1))<<2+i(k[1]))), 0, 4)))
	C = base.I32_div_s(cf, aU)
	aV = 10
	cg = base.I32_div_s(C, aV)
	Y = C - cg*aV
	if r < Y {
		goto ao
	}
	if r != 5 {
		Z = C
		goto n
	}
	if Y != 5 {
		Z = C
		goto n
	}
ao:
	Z = C + 10
n:
	*I(p.Add(a, u(q))) = (Z - Y) * aU
	t = q
	goto e
d:
	if l != 0-n {
		t = q
		goto e
	}
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aT
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	*J(p.Add(a, u(e))) = 1
	goto g
ac:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if 599999999 < aS {
		goto k
	}
	if 99999999 < u(aS+-500000000) {
		goto d
	}
	goto k
ae:
	aW = 1
	goto af
ag:
	aa = s
	goto ah
ai:
	a2 = a0
	goto aj
a:
	bj = *I(p.Add(a, u(e)))
	bk = base.I32_rem_s(bj, i(9))
	if bk == 0 {
		goto o
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bk<<2+i(k[1]))), 0, 4)))
	if cm < cn {
		goto o
	}
	*I(p.Add(a, u(e))) = bj + 1
o:
	bl = 0
	if bl < y {
		goto ap
	}
	bm = bl
aq:
	H = bm
	goto j
ak:
	*I(p.Add(a, u(t))) = ab + -1000000000
	x = t + -4
ar:
	if u(x) < u(f) {
		goto as
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ci = base.B2i32(999999998 < F)
	if 999999998 < F {
		goto at
	}
	a4 = 1
au:
	*I(p.Add(a, u(x))) = a4 + F
	if 999999998 < F {
		x = x + -4
		goto ar
	}
	E = x + 0
	y = h
	goto a
as:
	a5 = n << 2
	a6 = l + -1
	cj = base.B2i32(s < g)
	if s < g {
		goto av
	}
	ac = a6
aw:
	a7 = 0
	if a7 < ac {
		goto ax
	}
	a8 = a7
ay:
	a9 = a8 << 2
	ba = f + a5 + a9
	if 1 <= a9+a5 {
		goto az
	}
	G = ba
aA:
	if s < g {
		goto aB
	}
	ae = a6 * 9
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 1
	bb = *I(p.Add(a, u(e)))
	if bb < g*9 {
		goto aD
	}
	E = G
	y = ae
	goto a
at:
	a4 = -999999999
	goto au
av:
	ac = l
	goto aw
ax:
	a8 = ac
	goto ay
az:
	D = ba
aE:
	if u(f+g<<2) <= u(D) {
		goto aF
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(D+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ck
aF:
	ad = D + -4
	if u(f) < u(ad) {
		D = ad
		goto aE
	}
	G = ad
	goto aA
aB:
	ae = h
	goto aC
aD:
	*I(p.Add(a, u(e))) = bb + 1
	E = G
	y = ae
	goto a
am:
	ah = 0
	*B(p.Add(a, v(u(e))+12)) = b(ah)
	*I(p.Add(a, u(e))) = 1
	if ah < h {
		goto aG
	}
	bc = ah
aH:
	*I(p.Add(a, v(u(e))+4)) = bc
	if l < 0 {
		goto p
	}
	bd = 2
	be = s << (uint(bd) % 32)
	bf = n << (uint(bd) % 32)
	bg = be - bf
	if u(f-bf+be) < u(bg) {
		goto aI
	}
	bh = bg
aJ:
	bi = bh + 4
	if bi == 0 {
		goto p
	}
	base.MemoryFill(m, f, i(0), bi)
p:
	goto g
aG:
	bc = h
	goto aH
aI:
	bh = 0
	goto aJ
ap:
	bm = y
	goto aq
E:
	z = c + 72
	bz = c + 64
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	bB = *I(p.Add(a, u(z)))
	if bB < 1 {
		goto aK
	}
	al = bA
	bC = bB + 9
	au = 0
aL:
	if au < -9223372036 {
		goto q
	}
	bN = au * 1000000000
	bO = j(*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))))
	if bN < bO|j(-9223372036854775807-1) {
		goto q
	}
	N = bN - bO
	am = al + 4
	bD = bC + -9
	if 9 < bD {
		al = am
		bC = bD
		au = N
		goto aL
	}
	an = i(*B(p.Add(a, v(u(z))+12)))
	if an != 0 {
		ao = am
		ap = an
		O = N
		goto r
	}
	if N == j(-9223372036854775807-1) {
		bQ = 9223372036854775807
		goto s
	}
	ao = am
	ap = an
	O = N
r:
	if ap&1 != 0 {
		goto aM
	}
	bR = 0 - O
aN:
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = bR
	bE = 0
	bF = *I(p.Add(a, v(u(z))+4))
	if bF < 1 {
		ar = bE
		goto m
	}
	aq = ao
	bG = bF + 9
aO:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if cs == 0 {
		goto aP
	}
	bI = 1
aQ:
	bJ = bI
	goto K
i:
	by = ak
	goto J
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = at
	ak = 2
	goto i
F:
	ai = bo
	bq = bp + 9
	L = 0
aR:
	bL = -1
	if 18446744073 < v(L) {
		at = bL
		goto h
	}
	cD = j(*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))))
	as = L*1000000000 + cD
	if v(as) < v(L) {
		at = bL
		goto h
	}
	br = ai + 4
	bs = bq + -9
	if 9 < bs {
		ai = br
		bq = bs
		L = as
		goto aR
	}
	bt = br
	bM = as
	goto G
I:
	bx = bw + -9
	if 9 < bx {
		aj = aj + 4
		bw = bx
		goto H
	}
	ak = bu
	goto i
m:
	bI = ar
	goto aQ
aK:
	cr = i(*B(p.Add(a, v(u(z))+12)))
	ao = bA
	ap = cr
	O = 0
	goto r
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = bQ
	ar = 2
	goto m
q:
	cq = i(*B(p.Add(a, v(u(z))+12)))
	if cq != 0 {
		goto aS
	}
	bP = 9223372036854775807
aT:
	bQ = bP
	goto s
aS:
	bP = j(-9223372036854775807 - 1)
	goto aT
aM:
	bR = O
	goto aN
t:
	ar = bE
	goto m
aP:
	bH = bG + -9
	if 9 < bH {
		aq = aq + 4
		bG = bH
		goto aO
	}
	goto t
	goto t
}
func Fn12152(m *base.Module, l0 int32) int64 {
	a := m.M
	var bS, c, bT, av, bU, bV, bW, bX, bY, aw, bZ, b0, b1, b2, b3, b4 i
	var ax, o, b5, b6, Q, e, ay, b7, az, aA, w, R, n, g, b8, aB i
	var b9, aC, r, f, aD, A, ca, h, aE, S, l, aF, aG, T, aH, U i
	var aI, V, cb, cc, aJ, aK, aL, aM, aN, cd, s, aO, q, aP, W, aQ i
	var X, ce, aR, aS, aT, cf, aU, C, aV, cg, Y, Z, ch, t, aW, aa i
	var aX, aY, aZ, a0, a1, a2, a3, ab, x, F, ci, a4, a5, a6, cj, ac i
	var a7, a8, a9, ba, D, ck, ad, G, ae, bb, af, ag, cl, ah, bc, bd i
	var be, bf, bg, bh, bi, E, y, bj, bk, cm, cn, bl, bm, H, K, bn i
	var co, bo, bp, ai, bq, br, bs, bt, bu, bv, aj, bw, cp, bx, ak, by i
	var z, bz, bA, bB, al, bC, am, bD, an, cq, cr, ao, ap, bE, bF, aq i
	var bG, cs, bH, ar, bI, bJ, ct, cu, cv, bK, cw, cx, cy, cz, cA, cB i
	var cC, L, bL, cD, as, bM, at, au, bN, bO, N, bP, bQ, O, bR, cE j
	var P j
	var cF d
	_, _, _, _ = ca, ci, cj, ct
	bS = m.G0
	c = bS - 128
	m.G0 = c
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 84, 4)))
	bW = m.T0[bV].(func(*base.Module, i) i)(m, av)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	switch bW + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	cv = *I(p.Add(a, v(u(l0))+116))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 128, 4)))
	cF = m.T0[cx].(func(*base.Module, i) d)(m, bK)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	cz = *I(p.Add(a, v(u(l0))+116))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(cB)
	P = base.I64_trunc_sat_f64_s(base.F64_floor(cF))
f:
	m.G0 = c + 128
	return P
v:
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ax
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(ax)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	o = Fn12153(m, l0, c+8)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if o != 0 {
		goto w
	}
	P = 0
	goto f
u:
	bY = *I(p.Add(a, v(u(l0))+116))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 132, 4)))
	cC = m.T0[b0].(func(*base.Module, i) j)(m, aw)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		b2 = *I(p.Add(a, v(u(l0))+116))
		b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
		b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 106, 1))))
		*B(p.Add(a, v(u(l0))+106)) = b(b4)
		P = cC
		goto f
	}
b:
	return 0
w:
	b6 = i(*B(p.Add(a, v(u(l0))+107)))
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = Q
	e = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(Q)
	*J(p.Add(a, v(u(c))+72)) = 1
	ay = base.I32_div_s(i(1), i(9))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	az = 8
	aA = 9
	w = base.I32_div_s(b7+az, aA)
	R = *I(p.Add(a, u(o)))
	n = base.I32_div_s(R+az, aA)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	switch i(2) {
	case 0:
		goto x
	case 1, 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
		r = 0
	}
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aD = g - n
	A = n + ay
	ca = base.B2i32(g < A)
	if g < A {
		goto B
	}
	h = Q
C:
	if -1 < h+R {
		goto D
	}
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aE
	*B(p.Add(a, v(u(e))+12)) = b(aE)
	*J(p.Add(a, u(e))) = 1
g:
	if b6 != 1 {
		goto E
	}
	K = c + 72
	bn = c + 64
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if co != 0 {
		at = 0
		goto h
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	bp = *I(p.Add(a, u(K)))
	if 1 <= bp {
		goto F
	}
	bt = bo
	bM = 0
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = bM
	bu = 0
	bv = *I(p.Add(a, v(u(K))+4))
	if bv < 1 {
		ak = bu
		goto i
	}
	aj = bt
	bw = bv + 9
H:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if cp == 0 {
		goto I
	}
	by = 1
J:
	bJ = by
K:
	ct = Fn28811(m, o, 30, bJ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	cE = *J(p.Add(a, v(u(c))+64))
	P = cE
	goto f
x:
	r = 10
	goto c
A:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if b9 != 0 {
		goto L
	}
	aC = 10
M:
	r = aC
	goto c
z:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if b8 != 0 {
		goto N
	}
	aB = 0
O:
	r = aB
	goto c
y:
	r = 5
	goto c
N:
	aB = 10
	goto O
L:
	aC = 0
	goto M
D:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if g < A {
		goto P
	}
	l = ay
Q:
	if e == o {
		aK = S
		goto R
	}
	if l < w {
		goto S
	}
	aF = l
T:
	aG = 2
	T = aF<<(uint(aG)%32) + n<<(uint(aG)%32)
	if T < 1 {
		goto U
	}
	aH = T + S
	U = T + f + -4
V:
	aI = -4
	V = aH + aI
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = cb
	if u(S) < u(V) {
		aH = V
		U = U + aI
		goto V
	}
U:
	cc = i(*B(p.Add(a, v(u(o))+12)))
	*B(p.Add(a, v(u(e))+12)) = b(cc)
	if g < n {
		goto W
	}
	aJ = n
X:
	*I(p.Add(a, u(e))) = aJ * 9
	aK = f
R:
	if l <= w {
		goto Y
	}
	if g < A {
		goto Z
	}
	aL = A
aa:
	aM = (aL - (n + w)) << 2
	if aM == 0 {
		H = h
		goto j
	}
	aN = 2
	base.MemoryFill(m, f+n<<(uint(aN)%32)+w<<(uint(aN)%32), i(0), aM)
	H = h
j:
	*I(p.Add(a, v(u(e))+4)) = H
	goto g
B:
	h = aD * 9
	goto C
P:
	l = aD
	goto Q
S:
	aF = w
	goto T
W:
	aJ = g
	goto X
Y:
	cd = *I(p.Add(a, v(u(o))+4))
	if cd <= h {
		H = h
		goto j
	}
	s = l + n
	aO = s<<2 + -4
	q = f + aO
	aP = l * 9
	if h != aP {
		goto ab
	}
	W = aK + aO
	if r == 5 {
		goto ac
	}
	if r != 0 {
		goto d
	}
	aQ = w - l
	if aQ < 1 {
		goto d
	}
	X = W + aQ<<2
ad:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if ce != 0 {
		goto k
	}
	aR = X + -4
	if u(aR) <= u(W) {
		goto d
	}
	X = aR
	goto ad
Z:
	aL = g
	goto aa
e:
	if w <= l {
		goto l
	}
	if u(R+16) < 17 {
		goto ae
	}
	aW = s
af:
	if h != 0 {
		goto ag
	}
	aa = aW
ah:
	if g <= aa {
		goto l
	}
	aX = 2
	aY = aa << (uint(aX) % 32)
	aZ = f + aY
	a0 = aZ + 4
	a1 = g<<(uint(aX)%32) + f
	if u(a1) < u(a0) {
		goto ai
	}
	a2 = a1
aj:
	a3 = (f^-1-aY+a2)&-4 + 4
	if a3 == 0 {
		goto l
	}
	base.MemoryFill(m, aZ, i(0), a3)
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if 999999999 < ab {
		goto ak
	}
	if ab != 0 {
		E = t
		y = h
		goto a
	}
	af = t
al:
	if af == f {
		goto am
	}
	ag = af + -4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if cl != 0 {
		E = ag
		y = h
		goto a
	}
	af = ag
	goto al
an:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = ch + 1
	t = q
	goto e
k:
	if 1 <= s {
		goto an
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 1000000000
	t = q + 4
	goto e
ab:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u((aP+(h^-1))<<2+i(k[1]))), 0, 4)))
	C = base.I32_div_s(cf, aU)
	aV = 10
	cg = base.I32_div_s(C, aV)
	Y = C - cg*aV
	if r < Y {
		goto ao
	}
	if r != 5 {
		Z = C
		goto n
	}
	if Y != 5 {
		Z = C
		goto n
	}
ao:
	Z = C + 10
n:
	*I(p.Add(a, u(q))) = (Z - Y) * aU
	t = q
	goto e
d:
	if l != 0-n {
		t = q
		goto e
	}
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aT
	*B(p.Add(a, v(u(e))+12)) = b(aT)
	*J(p.Add(a, u(e))) = 1
	goto g
ac:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if 599999999 < aS {
		goto k
	}
	if 99999999 < u(aS+-500000000) {
		goto d
	}
	goto k
ae:
	aW = 1
	goto af
ag:
	aa = s
	goto ah
ai:
	a2 = a0
	goto aj
a:
	bj = *I(p.Add(a, u(e)))
	bk = base.I32_rem_s(bj, i(9))
	if bk == 0 {
		goto o
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bk<<2+i(k[1]))), 0, 4)))
	if cm < cn {
		goto o
	}
	*I(p.Add(a, u(e))) = bj + 1
o:
	bl = 0
	if bl < y {
		goto ap
	}
	bm = bl
aq:
	H = bm
	goto j
ak:
	*I(p.Add(a, u(t))) = ab + -1000000000
	x = t + -4
ar:
	if u(x) < u(f) {
		goto as
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ci = base.B2i32(999999998 < F)
	if 999999998 < F {
		goto at
	}
	a4 = 1
au:
	*I(p.Add(a, u(x))) = a4 + F
	if 999999998 < F {
		x = x + -4
		goto ar
	}
	E = x + 0
	y = h
	goto a
as:
	a5 = n << 2
	a6 = l + -1
	cj = base.B2i32(s < g)
	if s < g {
		goto av
	}
	ac = a6
aw:
	a7 = 0
	if a7 < ac {
		goto ax
	}
	a8 = a7
ay:
	a9 = a8 << 2
	ba = f + a5 + a9
	if 1 <= a9+a5 {
		goto az
	}
	G = ba
aA:
	if s < g {
		goto aB
	}
	ae = a6 * 9
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 1
	bb = *I(p.Add(a, u(e)))
	if bb < g*9 {
		goto aD
	}
	E = G
	y = ae
	goto a
at:
	a4 = -999999999
	goto au
av:
	ac = l
	goto aw
ax:
	a8 = ac
	goto ay
az:
	D = ba
aE:
	if u(f+g<<2) <= u(D) {
		goto aF
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(D+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = ck
aF:
	ad = D + -4
	if u(f) < u(ad) {
		D = ad
		goto aE
	}
	G = ad
	goto aA
aB:
	ae = h
	goto aC
aD:
	*I(p.Add(a, u(e))) = bb + 1
	E = G
	y = ae
	goto a
am:
	ah = 0
	*B(p.Add(a, v(u(e))+12)) = b(ah)
	*I(p.Add(a, u(e))) = 1
	if ah < h {
		goto aG
	}
	bc = ah
aH:
	*I(p.Add(a, v(u(e))+4)) = bc
	if l < 0 {
		goto p
	}
	bd = 2
	be = s << (uint(bd) % 32)
	bf = n << (uint(bd) % 32)
	bg = be - bf
	if u(f-bf+be) < u(bg) {
		goto aI
	}
	bh = bg
aJ:
	bi = bh + 4
	if bi == 0 {
		goto p
	}
	base.MemoryFill(m, f, i(0), bi)
p:
	goto g
aG:
	bc = h
	goto aH
aI:
	bh = 0
	goto aJ
ap:
	bm = y
	goto aq
E:
	z = c + 72
	bz = c + 64
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	bB = *I(p.Add(a, u(z)))
	if bB < 1 {
		goto aK
	}
	al = bA
	bC = bB + 9
	au = 0
aL:
	if au < -9223372036 {
		goto q
	}
	bN = au * 1000000000
	bO = j(*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))))
	if bN < bO|j(-9223372036854775807-1) {
		goto q
	}
	N = bN - bO
	am = al + 4
	bD = bC + -9
	if 9 < bD {
		al = am
		bC = bD
		au = N
		goto aL
	}
	an = i(*B(p.Add(a, v(u(z))+12)))
	if an != 0 {
		ao = am
		ap = an
		O = N
		goto r
	}
	if N == j(-9223372036854775807-1) {
		bQ = 9223372036854775807
		goto s
	}
	ao = am
	ap = an
	O = N
r:
	if ap&1 != 0 {
		goto aM
	}
	bR = 0 - O
aN:
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = bR
	bE = 0
	bF = *I(p.Add(a, v(u(z))+4))
	if bF < 1 {
		ar = bE
		goto m
	}
	aq = ao
	bG = bF + 9
aO:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if cs == 0 {
		goto aP
	}
	bI = 1
aQ:
	bJ = bI
	goto K
i:
	by = ak
	goto J
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = at
	ak = 2
	goto i
F:
	ai = bo
	bq = bp + 9
	L = 0
aR:
	bL = -1
	if 18446744073 < v(L) {
		at = bL
		goto h
	}
	cD = j(*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))))
	as = L*1000000000 + cD
	if v(as) < v(L) {
		at = bL
		goto h
	}
	br = ai + 4
	bs = bq + -9
	if 9 < bs {
		ai = br
		bq = bs
		L = as
		goto aR
	}
	bt = br
	bM = as
	goto G
I:
	bx = bw + -9
	if 9 < bx {
		aj = aj + 4
		bw = bx
		goto H
	}
	ak = bu
	goto i
m:
	bI = ar
	goto aQ
aK:
	cr = i(*B(p.Add(a, v(u(z))+12)))
	ao = bA
	ap = cr
	O = 0
	goto r
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = bQ
	ar = 2
	goto m
q:
	cq = i(*B(p.Add(a, v(u(z))+12)))
	if cq != 0 {
		goto aS
	}
	bP = 9223372036854775807
aT:
	bQ = bP
	goto s
aS:
	bP = j(-9223372036854775807 - 1)
	goto aT
aM:
	bR = O
	goto aN
t:
	ar = bE
	goto m
aP:
	bH = bG + -9
	if 9 < bH {
		aq = aq + 4
		bG = bH
		goto aO
	}
	goto t
	goto t
}
func Fn13109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, f, g, q, r, s, t, j, w, x, y, z, A, k, l, C i
	var D, E, F, G, h, c, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, d, W, X, Y, Z, aa, ab, ac, n, ad, ae, af, e i
	o = m.G0
	f = o - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	g = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != g {
		goto e
	}
	r = Fn13023(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = g
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	j = l0 + 112
	w = Fn10068(m, t, l1, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		e = g
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = Fn10068(m, y, l1, l0+116)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = g
		goto b
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(k)
	l = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 196, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	G = i(*B(p.Add(a, v(u(l0))+120)))
	if G == 0 {
		goto c
	}
	e = k
b:
	m.G0 = f + 16
	return e
e:
	e = 0
	goto b
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 768483
	Fn52178(m, 1210, 0, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = 1
	goto b
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != 0 {
		goto g
	}
	d = 0
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 196, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto h
	}
	aa = 0
	*B(p.Add(a, v(u(l0))+120)) = b(aa)
	goto c
g:
	c = Fn8999(m, h, 9940420, 9916520, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		d = h
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 672, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 46 {
		goto i
	}
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 672, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 51 {
		d = h
		goto d
	}
i:
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 704, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto d
h:
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 116, 4)))
	n = m.T0[ac].(func(*base.Module, i) i)(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = base.B2i32(n != 2)
	*B(p.Add(a, v(u(l0))+120)) = b(ae)
	if n != 2 {
		goto e
	}
	goto c
	goto c
}
func Fn13868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, r, A, s, B, C, d, e, f, t, D, g, w, h, b, j i
	var k, E, c, l, F, G, H, J, K, n, q, x, y, z, L, N i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	o = l1 << 2
	r = Fn9012(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, s, B<<2)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	d = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, d, i(0), o)
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto j
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	h = e
	b = w
	j = g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto m
	}
	n = b
	q = j
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		h = n
		b = x
		j = q
		goto k
	}
a:
	return
g:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, y, L<<2)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	D = base.I32_rem_u_s(f, l1)
	g = D
	goto c
l:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	E = base.I32_rem_u_s(k, l1)
	c = E
	goto d
m:
	l = d + c<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		q = c
		goto e
	}
	G = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	H = *I(p.Add(a, u(l)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(b))) = J
	K = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b
	n = h
	q = j
	goto e
}
func Fn13878(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, k, l, t, w, x, y, n, z, A, f, C, D, o, E i
	var F, G, H, J, K, d, L, N, O, P, Q, R, g, S, T, U i
	var q, V, r, e, W, X, h, Y, Z, aa i
	var ab j
	_ = J
	s = m.G0
	c = s - 32
	m.G0 = c
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(k)
	*B(p.Add(a, v(u(c))+4)) = b(k)
	*I(p.Add(a, u(c))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	z = *I(p.Add(a, v(u(l0))+4))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	if A != 1 {
		goto i
	}
	if n&1 == 0 {
		goto e
	}
	e = 0
b:
	W = i(*B(p.Add(a, v(u(c))+24)))
	if W != 1 {
		goto c
	}
	X = i(*B(p.Add(a, v(u(c))+4)))
	if X&1 != 0 {
		goto c
	}
	h = *I(p.Add(a, u(c)))
	if h == 0 {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	m.T0[Z].(func(*base.Module, i))(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
c:
	m.G0 = c + 32
	return e
e:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(r)
	e = r
	goto b
g:
	q = 1
	*B(p.Add(a, v(u(d))+24)) = b(q)
	*I(p.Add(a, u(d))) = N
	V = 0
	*B(p.Add(a, v(u(d))+4)) = b(V)
	e = q
	goto b
a:
	P = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if Q != 1 {
		goto d
	}
	R = i(*B(p.Add(a, v(u(c))+4)))
	if R&1 != 0 {
		goto d
	}
	g = *I(p.Add(a, u(c)))
	if g == 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	m.T0[T].(func(*base.Module, i))(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
d:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
f:
	return 0
i:
	if n&1 != 0 {
		goto h
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if C != 1 {
		goto j
	}
	D = *I(p.Add(a, u(f)))
	if D == 0 {
		goto h
	}
j:
	o = 0
	E = Fn28912(m, f, c, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = o
		goto b
	}
h:
	G = 0
	*B(p.Add(a, v(u(l0))+8)) = b(G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	J = Fn28887(m, H, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	if L != 0 {
		e = 1
		goto b
	}
	N = Fn28850(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn15003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, g, k, w, l, n, x, y, z, A, o, q, e, C, c, D i
	var E, F, G, J, K, L, N, O, P, Q, R, r, S, T, W, X i
	var Y, Z, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, t, av, aw, ax, ay, az, aA, f i
	var aB, aC, aD j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = D, G, Q, T, W, ab, ae, af, aj, am, at, aw, ax
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17821764), 4))), base.Ui32(i(1))))
	if h < 1000 {
		goto f
	}
	g = h + 1
j:
	k = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(17821740), 4)))))
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_s(w), d(0.25)), base.F64_convert_i32_u(g)) == k {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	if -1 < l {
		o = l
		goto k
	}
	n = *I(p.Add(a, v(u(l0))+124))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = z
k:
	q = (o*1103515245 + 12345) & 2147483647
	*I(p.Add(a, v(u(l0))+232)) = q
	e = Fn52063(m, 17821624, l1, 8656, q, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(e) <= 1 {
		goto l
	}
	c = e + 396
	D = Fn9546(m, c)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if E == 0 {
		goto m
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = F + 1
n:
	G = Fn9522(m, e+420, c)
	a = m.M
	J = *I(p.Add(a, v(u(c))+72))
	if J != 0 {
		goto n
	}
	K = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = K + -1
m:
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(L)
	aB = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(528), 8)))))
	if aB&4611686018427387904 == 0 {
		goto o
	}
	N = i(*B(p.Add(a, v(u(c))+80)))
	if N != 1 {
		goto p
	}
	O = 0
	*B(p.Add(a, v(u(c))+80)) = b(O)
	P = *I(p.Add(a, v(u(c))+76))
	if P != 0 {
		goto g
	}
b:
	W = Fn9550(m, c)
	a = m.M
l:
	az = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), u(az))
q:
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17821764), 4)))))
	f = aA
h:
	if 1000 < f {
		g = f
		goto j
	}
f:
	return
a:
	return
o:
	X = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), u(X))
	aC = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, e, i(528), 8))), base.Ui64(j(0)), base.Ui64(j(4611686018427387904))))
	Y = i(*B(p.Add(a, v(u(c))+80)))
	if Y != 1 {
		goto r
	}
	Z = 0
	*B(p.Add(a, v(u(c))+80)) = b(Z)
	aa = *I(p.Add(a, v(u(c))+76))
	if aa != 0 {
		goto i
	}
c:
	af = Fn9550(m, c)
	a = m.M
	if aC != 0 {
		goto q
	}
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	ah = Fn52061(m, 17821624, l1, e+6, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto s
	}
	aj = Fn9546(m, c)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+72))
	if ak == 0 {
		goto t
	}
	al = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = al + 1
u:
	am = Fn9522(m, e+420, c)
	a = m.M
	an = *I(p.Add(a, v(u(c))+72))
	if an != 0 {
		goto u
	}
	ao = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = ao + -1
t:
	ap = 1
	*B(p.Add(a, v(u(c))+80)) = b(ap)
	aD = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(528), 8))), v(aD))
	aq = i(*B(p.Add(a, v(u(c))+80)))
	if aq != 1 {
		goto v
	}
	ar = 0
	*B(p.Add(a, v(u(c))+80)) = b(ar)
	as = *I(p.Add(a, v(u(c))+76))
	if as != 0 {
		goto d
	}
e:
	ax = Fn9550(m, c)
	a = m.M
	f = g
	goto h
g:
	T = Fn9517(m, e+420)
	a = m.M
	goto b
p:
	Q = Fn9546(m, c)
	a = m.M
	R = *I(p.Add(a, v(u(c))+72))
	r = R + -1
	*I(p.Add(a, v(u(c))+72)) = r
	if r != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(c))+76))
	if S == 0 {
		goto b
	}
	goto g
i:
	ae = Fn9517(m, e+420)
	a = m.M
	goto c
r:
	ab = Fn9546(m, c)
	a = m.M
	ac = *I(p.Add(a, v(u(c))+72))
	s = ac + -1
	*I(p.Add(a, v(u(c))+72)) = s
	if s != 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(c))+76))
	if ad == 0 {
		goto c
	}
	goto i
s:
	ay = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17821764), 4))), base.Ui32(i(1))))
	f = ay + -1
	goto h
d:
	aw = Fn9517(m, e+420)
	a = m.M
	goto e
v:
	at = Fn9546(m, c)
	a = m.M
	au = *I(p.Add(a, v(u(c))+72))
	t = au + -1
	*I(p.Add(a, v(u(c))+72)) = t
	if t != 0 {
		goto e
	}
	av = *I(p.Add(a, v(u(c))+76))
	if av == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn15136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, g, h, x, y, j, k, l, e, z, n, A, f, o, c i
	var C, D, E, q, F, G, H, J, K, r, L, N, O, P, Q, R i
	var S, s, T, U, t, d i
	_ = R
	w = m.G0
	b = w - 1632
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if g != 0 {
		l = g
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1724, 4)))
	if h != 0 {
		j = h
		goto g
	}
	x = Fn26320(m, l0, 17710116)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	if k == 0 {
		goto b
	}
	l = k
f:
	e = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 193, 1))))
	if z&8 == e {
		d = e
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if n == 0 {
		d = e
		goto c
	}
	A = *I(p.Add(a, v(u(l2))+36))
	f = A
	o = n << 2
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if C != 5 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	G = Fn15140(m, b+432, D, E, q, F, q, -1)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 444, 4)))
	J = Fn15060(m, l0, 2048, H, b+884, b+888, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	r = 1
	L = Fn15134(m, l0, 2048, G, 0, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 885, 1))))
	if O&8 != 0 {
		goto d
	}
e:
	P = *I(p.Add(a, v(u(c))+84))
	Q = *I(p.Add(a, v(u(c))+100))
	*I(p.Add(a, v(u(b))+20)) = Q
	*I(p.Add(a, v(u(b))+16)) = P
	R = Fn9423(m, b+32, 386, 175774, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	*I(p.Add(a, v(u(b))+8)) = T
	*I(p.Add(a, v(u(b))+4)) = s + 100
	*I(p.Add(a, u(b))) = 806787
	*I(p.Add(a, v(u(b))+12)) = b + 32
	Fn52178(m, 1142, 0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = 1
c:
	m.G0 = b + 1632
	return d
b:
	d = 0
	goto c
a:
	return 0
d:
	t = o + -4
	if t != 0 {
		f = f + 4
		o = t
		goto h
	}
	goto b
	goto b
}
func Fn15375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, r, A, s, B, C, d, e, f, t, D, g, w, h, b, j i
	var k, E, c, l, F, G, H, J, K, n, q, x, y, z, L, N i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	o = l1 << 2
	r = Fn9012(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, s, B<<2)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	d = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, d, i(0), o)
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto j
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	h = e
	b = w
	j = g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto m
	}
	n = b
	q = j
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		h = n
		b = x
		j = q
		goto k
	}
a:
	return
g:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, y, L<<2)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	D = base.I32_rem_u_s(f, l1)
	g = D
	goto c
l:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	E = base.I32_rem_u_s(k, l1)
	c = E
	goto d
m:
	l = d + c<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		q = c
		goto e
	}
	G = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	H = *I(p.Add(a, u(l)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(b))) = J
	K = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b
	n = h
	q = j
	goto e
}
func Fn15408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, r, A, s, B, C, d, e, f, t, D, g, w, h, b, j i
	var k, E, c, l, F, G, H, J, K, n, q, x, y, z, L, N i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	o = l1 << 2
	r = Fn9012(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, s, B<<2)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	d = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, d, i(0), o)
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto j
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	h = e
	b = w
	j = g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto m
	}
	n = b
	q = j
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		h = n
		b = x
		j = q
		goto k
	}
a:
	return
g:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, y, L<<2)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	D = base.I32_rem_u_s(f, l1)
	g = D
	goto c
l:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	E = base.I32_rem_u_s(k, l1)
	c = E
	goto d
m:
	l = d + c<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		q = c
		goto e
	}
	G = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	H = *I(p.Add(a, u(l)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(b))) = J
	K = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b
	n = h
	q = j
	goto e
}
func Fn15731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, r, A, s, B, C, d, e, f, t, D, g, w, h, b, j i
	var k, E, c, l, F, G, H, J, K, n, q, x, y, z, L, N i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	o = l1 << 2
	r = Fn9012(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, s, B<<2)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	d = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, d, i(0), o)
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto j
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	h = e
	b = w
	j = g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto m
	}
	n = b
	q = j
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		h = n
		b = x
		j = q
		goto k
	}
a:
	return
g:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, y, L<<2)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	D = base.I32_rem_u_s(f, l1)
	g = D
	goto c
l:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	E = base.I32_rem_u_s(k, l1)
	c = E
	goto d
m:
	l = d + c<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		q = c
		goto e
	}
	G = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	H = *I(p.Add(a, u(l)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(b))) = J
	K = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b
	n = h
	q = j
	goto e
}
func Fn16733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, W, X, r, Y, Z, s, aa, ab, ac, ad, t, ae, w, af, f i
	var x, y, ag, g, z, A, d, C, c, D, E, ah, l, F, G, K i
	var L, N, O, n, ai, P, Q, aj, R, o, S, q, T i
	var ak, V j
	e = Fn16713(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	X = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 2))) = h(X)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1596, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4))) = r
	Y = *I(p.Add(a, v(u(l0))+212))
	if Y != 4 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 208, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+360))
	ae = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 1))))
	f = t + af
	x = 30
	if u(f) < u(x) {
		goto d
	}
	y = x
e:
	*B(p.Add(a, v(u(l0))+104)) = b(y)
	ag = 246
	*B(p.Add(a, v(u(l0))+98)) = b(ag)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	g = t + ac
	z = 43
	if g < z {
		goto f
	}
	A = z
g:
	d = A + 22
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4))) = d
	C = i(*B(p.Add(a, v(u(w))+104)))
	if u(d) < u(C) {
		goto h
	}
	c = C
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 4))) = c
	D = g & 255
	E = 0
	ah = i(*B(p.Add(a, v(u(l0))+107)))
	l = 1
	F = D + base.B2i32(f != E) + base.B2i32(D != E)&(ah^l)
	if u(l) < u(F) {
		goto j
	}
	G = l
k:
	ak = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	V = base.I64_extend_i32_u(G) * ak
	if base.I32_wrap_i64(j(v(V)>>32)) != 0 {
		goto l
	}
	K = base.I32_wrap_i64(V)
m:
	*I(p.Add(a, v(u(l0))+80)) = K
	L = 9
	N = base.I32_div_u_s(c, L)
	O = -9
	n = 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u((N*O+c)<<(uint(n)%32)+i(k[2]))), 0, 4)))
	P = d - c
	Q = base.I32_div_s(P, L)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u((Q*O+P)<<(uint(n)%32)+i(k[2]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4))) = ai + aj + (Q+N)<<(uint(n)%32)
	return e
a:
	return e
b:
	return 0
c:
	R = i(*B(p.Add(a, v(u(l0))+104)))
	if R == 31 {
		goto a
	}
	o = r + R
	S = 31
	if u(o) < u(S) {
		goto n
	}
	q = S
o:
	*B(p.Add(a, v(u(l0))+104)) = b(q)
	if 30 < u(o) {
		goto p
	}
	T = q + 17
q:
	*I(p.Add(a, v(u(l0))+80)) = T
	goto a
d:
	y = f
	goto e
f:
	A = g
	goto g
h:
	c = d
	goto i
j:
	G = F
	goto k
l:
	K = -1
	goto m
n:
	q = o
	goto o
p:
	T = 23
	goto q
}
func Fn16945(m *base.Module, l0 int32) float64 {
	a := m.M
	var o, c, q, f, r, s, t, w, x, y, z, A, C, D, E, F i
	var g, G, H, J, K, L, N, O, P, Q, h, R, S, T, U, V i
	var k, W, X, Y i
	var l, n, e d
	var Z j
	o = m.G0
	c = o - 16
	m.G0 = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if q != 1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 369, 1))))
	if r != 0 {
		goto e
	}
	s = i(*B(p.Add(a, v(u(f))+272)))
	if s != 1 {
		goto d
	}
	t = i(*B(p.Add(a, v(u(f))+57)))
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 776, 4)))
	m.T0[x].(func(*base.Module, i))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 780, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
f:
	e = d(0)
b:
	m.G0 = c + 16
	return e
g:
	V = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if k == 0 {
		e = n
		goto b
	}
	W = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	e = n
	goto b
e:
	U = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	goto f
c:
	l = d(0)
	F = i(*B(p.Add(a, v(u(l0))+106)))
	if F != 0 {
		e = l
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))))
	if G != 1 {
		goto i
	}
	H = *I(p.Add(a, u(g)))
	if H == 0 {
		e = l
		goto b
	}
i:
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 664, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	*I(p.Add(a, u(c))) = L
	n = Fn28920(m, g, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	goto g
a:
	return d(0)
j:
	P = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if h == 0 {
		goto k
	}
	R = *I(p.Add(a, u(c)))
	m.T0[h].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, r, A, s, B, C, d, e, f, t, D, g, w, h, b, j i
	var k, E, c, l, F, G, H, J, K, n, q, x, y, z, L, N i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	o = l1 << 2
	r = Fn9012(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, s, B<<2)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	d = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, d, i(0), o)
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto j
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	h = e
	b = w
	j = g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto m
	}
	n = b
	q = j
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		h = n
		b = x
		j = q
		goto k
	}
a:
	return
g:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, y, L<<2)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	D = base.I32_rem_u_s(f, l1)
	g = D
	goto c
l:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	E = base.I32_rem_u_s(k, l1)
	c = E
	goto d
m:
	l = d + c<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		q = c
		goto e
	}
	G = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	H = *I(p.Add(a, u(l)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(b))) = J
	K = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b
	n = h
	q = j
	goto e
}
func Fn18004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, l, c, B, n, o, C, D, E, F, G i
	var q, d, K, r, e, L, s, f, N, t, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac i
	var g, ad, ae, af, ag j
	_, _, _, _, _, _, _, _, _ = z, C, F, O, R, T, V, Z, ab
	w = m.G0
	b = w - 80
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	x = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 78, 2))) = h(x)
	Fn18005(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17825840, 4)))
	*I(p.Add(a, v(u(b))+40)) = A
	ad = *J(p.Add(a, base.MemoryEA(m, 0, 17825848, 8)))
	*J(p.Add(a, v(u(b))+48)) = ad
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l != 0 {
		n = l
		goto d
	}
	c = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	n = c
d:
	o = l0 + 104
	C = Fn17708(m, b+56, b+40, o, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn17975(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, k[3]))
	*I(p.Add(a, v(u(b))+24)) = G
	ae = *J(p.Add(a, k[4]))
	*J(p.Add(a, v(u(b))+32)) = ae
	q = *I(p.Add(a, v(u(l0))+20))
	if q != 0 {
		r = q
		goto e
	}
	d = Fn9012(m, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
	r = d
e:
	e = Fn17691(m, b, l1, r, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	f = Fn9012(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
	t = f
f:
	O = Fn17708(m, b+56, b+24, e, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	T = Fn17561(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn17672(m, o, b+56)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn17976(m, l0, 20, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ab = Fn17561(m, b+56)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		m.G0 = b + 80
		return
	}
b:
	return
a:
	Y = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn17561(m, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
c:
	Q = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn17561(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn18140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, o, G, H, f, K, L, N, O, P, Q, R, q, S i
	var T, g, h, d, r, l, U, s, V, t, w, W, X, Y, Z, aa i
	var ab, n, e, x, y, ac, ad, z, ae, af, A, ag, C i
	var D j
	E = m.G0
	c = E - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	f = m.T0[H].(func(*base.Module, i, i) i)(m, o, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	if f == 0 {
		goto d
	}
	L = 0
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = D
	*J(p.Add(a, v(u(c))+16)) = D
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	P = Fn52384(m, c+16, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	R = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1756, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	g = 4073
	h = 0
	d = -40
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 4)))
	if g < l {
		goto b
	}
	if r+l <= g {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	s = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+(g-l)<<(uint(s)%32)+h<<(uint(s)%32))), 0, 4)))
	w = V
g:
	*I(p.Add(a, u(c))) = 1314178
	Fn25222(m, q, 1, 4073, w, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 32 < u(X) {
		goto c
	}
	Y = Fn28750(m, l1, 32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	aa = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
h:
	C = 0
i:
	m.G0 = c + 32
	return C
a:
	return 0
d:
	ag = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ag)
	goto h
j:
	w = 433701
	goto g
b:
	t = d + 4
	if t != 0 {
		h = r + h
		d = t
		goto f
	}
	goto j
c:
	ab = *I(p.Add(a, u(l1)))
	n = 0
	e = ab
k:
	x = 16
	y = c + x + n
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(ac)>>4))), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ad)
	z = 1
	ae = i(*B(p.Add(a, u(y))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae&15+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 1))) = b(af)
	A = n + z
	if A != x {
		n = A
		e = e + 2
		goto k
	}
	*I(p.Add(a, v(u(l1))+4)) = 32
	C = l1
	goto i
}
func Fn18172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, P, Q, R, w, f, e, g, S, T, U, l, n, V, W i
	var X, o, t, q, Y, Z, aa, r, x, d, y, z, A, ab, ac, ad i
	var ae, af, ag, C, ah, s, D, ai, aj, ak, E, al, am, an, F, ao i
	var ap, G, aq, ar, K, L, as, at i
	var N, au, av j
	O = m.G0
	c = O - 192
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if P == 0 {
		goto e
	}
	Q = *I(p.Add(a, u(l2)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l2))+4)) = 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4))) = w
	f = 1
	e = *I(p.Add(a, v(u(l0))+1736))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if e == g {
		l = f
		goto a
	}
	if g == 0 {
		l = 1
		goto a
	}
	if g == 15060140 {
		l = 1
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	U = Fn9471(m, S, T)
	a = m.M
	l = base.B2i32(e == 15060140) | base.B2i32(U == 0)
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6332, 1))) = b(l)
	n = *I(p.Add(a, v(u(l0))+1752))
	if e == n {
		o = f
		goto b
	}
	if n == 0 {
		o = f
		goto b
	}
	if n == 15060140 {
		o = f
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	X = Fn9471(m, V, W)
	a = m.M
	o = base.B2i32(e == 15060140) | base.B2i32(X == 0)
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6333, 1))) = b(o)
	t = 1
	q = *I(p.Add(a, v(u(l0))+1732))
	if e == q {
		r = t
		goto c
	}
	if q == 0 {
		r = t
		goto c
	}
	if q == 15060140 {
		r = t
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aa = Fn9471(m, Y, Z)
	a = m.M
	r = base.B2i32(e == 15060140) | base.B2i32(aa == 0)
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6334, 1))) = b(r)
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = N
	*I(p.Add(a, v(u(c))+156)) = -1
	x = 0
	*H(p.Add(a, v(u(c))+28)) = h(x)
	d = c + 164
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y == x {
		goto f
	}
	Fn9058(m, y)
	a = m.M
	*I(p.Add(a, u(d))) = 0
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if z == 0 {
		goto g
	}
	Fn9058(m, z)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if A == 0 {
		goto h
	}
	Fn9058(m, A)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = 12884901889
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))) = b(ab)
	ac = Fn11009(m, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(l2))+4))
	af = Fn25465(m, c+32, l0, ac, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af != 0 {
		K = 1
		goto i
	}
	C = *I(p.Add(a, v(u(l0))+v(k[8])))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4))) = ah
	s = 0
	*B(p.Add(a, v(u(c))+131)) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6384, 4))) = c + 28
	*I(p.Add(a, v(u(c))+152)) = C
	*B(p.Add(a, v(u(c))+24)) = b(s)
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = l0
	*I(p.Add(a, v(u(c))+8)) = 10105128
	*I(p.Add(a, v(u(c))+12)) = s
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if D == s {
		goto j
	}
	*I(p.Add(a, v(u(c))+12)) = D
j:
	*I(p.Add(a, v(u(l0))+v(k[9]))) = c + 8
	ai = Fn24171(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	G = *I(p.Add(a, v(u(c))+16))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 6944, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	*I(p.Add(a, v(u(G))+v(k[9]))) = ar
	K = ai
i:
	L = *I(p.Add(a, u(d)))
	if L == 0 {
		goto l
	}
	Fn9058(m, L)
	a = m.M
	as = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, as)
	a = m.M
	at = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, at)
	a = m.M
l:
	m.G0 = c + 192
	return K
d:
	an = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if F == 0 {
		goto m
	}
	Fn9058(m, F)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn9058(m, ao)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, ap)
	a = m.M
m:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	return 0
k:
	ak = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 6944, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	*I(p.Add(a, v(u(E))+v(k[9]))) = am
	*I(p.Add(a, v(u(c))+8)) = 10105128
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto d
}
func Fn18991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, c, w, h, x, y, z, k, e, A, l, n, C, E, F i
	var o, G, f, q, H, K, L, N, r, g, O, P i
	var Q d
	var R, S j
	_ = K
	s = 0
	t = m.G0
	c = t - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(w-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 112
	return g
d:
	x = Fn52150(m, l1, 88)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = x
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	O = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if P == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10110760
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	E = Fn18992(m, n, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	G = *I(p.Add(a, v(u(l0))+80))
	f = o
h:
	if f == o+G*96 {
		goto i
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 8)))
	q = 40
	base.MemoryCopy(m, c+56, f+q, q)
	base.MemoryCopy(m, c+16, f, i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = R
	*D(p.Add(a, v(u(c))+96)) = Q
	H = i(*B(p.Add(a, v(u(c))+15)))
	if H != 0 {
		g = l
		goto a
	}
	K = Fn18993(m, n, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	f = f + 96
	goto h
i:
	N = i(*B(p.Add(a, v(u(c))+15)))
	if N != 0 {
		goto j
	}
	r = e
k:
	g = r
	goto a
j:
	r = 0
	goto k
}
func Fn19096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, y, h, S, z, T, n, g, k, d, U, V, A, C, W i
	var X, Y, e, D, Z, aa, ab, o, E, ac, F, ad, q, r, s, ae i
	var t, G, H, af, ag, ah, ai, aj, ak, al, am, K, an, ao, ap, aq i
	var L, ar, w, N, f, as, at, O, au, av, aw, l, ax, ay, az, x i
	var P, Q j
	_ = ap
	R = m.G0
	c = R - 32
	m.G0 = c
	y = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 160, 1))))
	if S != y {
		goto e
	}
	z = 0
	Fn52178(m, 1242, z, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = y
c:
	m.G0 = c + 32
	return x
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	n = c + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	P = 32
	Q = base.I64_extend_i32_u(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.I64_extend_i32_u(k)<<(uint(P)%64) | Q
	d = *I(p.Add(a, v(u(g))+4))
	*J(p.Add(a, u(n))) = base.I64_extend_i32_u(d)<<(uint(P)%64) | Q
	if d == k {
		goto d
	}
	U = *I(p.Add(a, u(g)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	A = 2
	C = U + V<<(uint(A)%32)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(d)>>6)&67108860)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+d&255<<(uint(A)%32))), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 109, 1))))
	if Y != 1 {
		o = d
		goto b
	}
	e = d + 1
f:
	if k == e {
		goto g
	}
	D = 1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(e)>>6)&67108860)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+e&255<<2)), 0, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 109, 1))))
	if ab != D {
		goto h
	}
	e = e + D
	goto f
a:
	return 0
i:
	E = *I(p.Add(a, v(u(c))+16))
	ac = *I(p.Add(a, v(u(c))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	if E == F {
		goto j
	}
	ad = *I(p.Add(a, v(u(c))+12))
	q = ad
	r = E
	s = 0
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	t = 2
	G = s << (uint(t) % 32)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ae+G)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+ag<<(uint(t)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+r&255<<(uint(t)%32))), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 668, 4)))
	m.T0[ak].(func(*base.Module, i, i))(m, H, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(h))+168))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(am+G)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 672, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = 1
	ar = *I(p.Add(a, v(u(c))+16))
	w = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+24))
	f = ar + L
l:
	if N == f {
		l = N
		goto m
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	O = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+at<<(uint(O)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+f&255<<(uint(O)%32))), 0, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 109, 1))))
	if aw != 0 {
		f = f + 1
		goto l
	}
	l = f + 0
m:
	*I(p.Add(a, v(u(c))+16)) = l
	if l != F {
		q = w
		r = l
		s = s + L
		goto k
	}
j:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 72, 4)))
	if ay == 3 {
		x = 1
		goto c
	}
	az = 1
	*B(p.Add(a, v(u(h))+160)) = b(az)
	x = 0
	goto c
d:
	goto i
b:
	*I(p.Add(a, v(u(n))+4)) = o
	goto d
h:
	o = e + 0
	goto b
g:
	o = k
	goto b
}
func Fn19839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, n, o, q, E, F, c, G, r, K, L, s, t, N i
	var O, P, w, f, Q, R, g, S, x, k, y, T, U, l i
	var e, V, W, z, A j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 200, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	V = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = V
	P = 12
	W = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = A
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	y = 0
	*I(p.Add(a, v(u(c))+112)) = y
	*I(p.Add(a, v(u(c))+120)) = O
	T = 31
	*B(p.Add(a, v(u(c))+104)) = b(T)
	U = 5
	*B(p.Add(a, v(u(c))+98)) = b(U)
	*I(p.Add(a, v(u(c))+80)) = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))) = b(y)
	*J(p.Add(a, v(u(c))+184)) = 4640537203540230144
	*J(p.Add(a, v(u(c))+176)) = -4582834833314545664
	*J(p.Add(a, v(u(c))+168)) = 4636033603912859648
	*J(p.Add(a, v(u(c))+160)) = -4587338432941916160
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10153536
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = A
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, g, P, Q, k, R, x, f, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 200, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 1))) = b(f)
	*J(p.Add(a, v(u(c))+184)) = 4640537203540230144
	*J(p.Add(a, v(u(c))+176)) = -4582834833314545664
	*J(p.Add(a, v(u(c))+168)) = 4636033603912859648
	*J(p.Add(a, v(u(c))+160)) = -4587338432941916160
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10158680
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = k
	goto f
}
func Fn20220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, l, t, w, x, y, z, A, d, e, f, C, h, D i
	var E, F, G, H, n, K, L, N, o, O, P, q, Q, R, S, T i
	var U, V, k, W, g, X i
	var Y, Z, aa j
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 732, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, l, c+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = y
	z = *I(p.Add(a, v(u(c))+24))
	A = *I(p.Add(a, v(u(c))+20))
	d = A
	e = 0
c:
	if d != z {
		goto d
	}
	f = *I(p.Add(a, v(u(c))+20))
	if f == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+24)) = f
	C = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, f, C-f)
	a = m.M
e:
	m.G0 = c + 32
	return
a:
	W = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if g == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = g
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Fn9018(m, g, X-g)
	a = m.M
f:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	return
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 8))) = Y
	D = 0
	*B(p.Add(a, v(u(h))+164)) = b(D)
	E = *I(p.Add(a, v(u(c))+24))
	F = *I(p.Add(a, v(u(c))+20))
	G = base.I32_div_s(E-F, i(12))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 176, 4))) = G
	H = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 132, 4)))
	Z = m.T0[L].(func(*base.Module, i) j)(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = base.I32_wrap_i64(Z)
	if o < 1 {
		k = e
		goto b
	}
	O = *I(p.Add(a, v(u(d))+4))
	if O == o+-1 {
		goto g
	}
	P = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 264, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		k = e
		goto b
	}
g:
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = e
	U = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+8)) = U
	Fn20209(m, l1, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = e + 1
b:
	d = d + 12
	e = k
	goto c
}
func Fn20358(m *base.Module, l0 int32) int64 {
	a := m.M
	var z, d, A, l, C, D, n, E, F, G, o, H, J, q, K, L i
	var N, O, P, Q, c, R, e, S, T, f, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, r, af, ag, s, g, ah, ai, aj, ak, al, t i
	var am, an, w, h i
	var ao, ap, aq, x, y, k j
	_, _, _, _ = Z, ac, ah, ak
	z = m.G0
	d = z - 272
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	n = m.T0[D].(func(*base.Module, i, i) i)(m, l, l0+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	k = 0
d:
	m.G0 = d + 272
	return k
e:
	G = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 144, 4)))
	q = m.T0[J].(func(*base.Module, i, i) i)(m, o, l0+180)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	k = 0
	goto d
a:
	return 0
f:
	N = Fn11009(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11009(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = Fn44939(m, d+204, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Fn44905(m, d+108, c, N, d+268, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 268, 4)))
	if T != 0 {
		y = 1
		goto g
	}
	f = Fn44905(m, d+12, c, P, d+268, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(d))+268))
	if V != 0 {
		x = 1
		goto h
	}
	W = Fn44930(m, e, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto i
	}
	x = base.I64_extend_i32_u(W)
h:
	ah = Fn44910(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = x
g:
	aj = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aj)
	ak = Fn44910(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Fn44942(m, c+48, am)
	a = m.M
	an = *I(p.Add(a, v(u(c))+32))
	Fn44947(m, c+20, an)
	a = m.M
	w = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = t
	if w == t {
		goto j
	}
	Fn9058(m, w)
	a = m.M
j:
	h = *I(p.Add(a, v(u(c))+4))
	if h == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+8)) = h
	Fn9058(m, h)
	a = m.M
k:
	k = y
	goto d
b:
	ae = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Fn44942(m, c+48, af)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+32))
	Fn44947(m, c+20, ag)
	a = m.M
	s = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = r
	if s == r {
		goto l
	}
	Fn9058(m, s)
	a = m.M
l:
	g = *I(p.Add(a, v(u(c))+4))
	if g == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+8)) = g
	Fn9058(m, g)
	a = m.M
m:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
c:
	ab = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ac = Fn44910(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto b
i:
	Y = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Z = Fn44910(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto c
}
func Fn20791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, c, r, s, t, f, w, x, y, z, h, A, C, D, k i
	var g, d, E, F, G, H, K, L, N, O, P, Q, R, S, T, l i
	var U, n, V, W, X, Y, Z, e, aa, ab i
	var ac, ad, ae, af, ag j
	_, _ = Y, aa
	o = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	*B(p.Add(a, v(u(c))+16)) = b(o)
	*I(p.Add(a, v(u(c))+20)) = c + 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = Fn16390(m, r, 20000, c+31)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 1
	if s != 0 {
		e = f
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	x = *I(p.Add(a, v(u(c))+24))
	y = Fn10178(m, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		e = f
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if h == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(c))+24))
	C = Fn20765(m, h, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		e = f
		goto b
	}
d:
	k = *I(p.Add(a, v(u(c))+24))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 8)))
	d = *I(p.Add(a, v(u(l0))+28))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, v(u(g))+136)) = ac | ad
	E = *I(p.Add(a, v(u(k))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	G = *I(p.Add(a, v(u(d))+20))
	H = *I(p.Add(a, v(u(d))+28))
	K = *I(p.Add(a, v(u(d))+32))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	O = *I(p.Add(a, v(u(d))+48))
	P = *I(p.Add(a, v(u(d))+36))
	Q = *I(p.Add(a, v(u(d))+44))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	T = i(*B(p.Add(a, v(u(d))+40)))
	l = *I(p.Add(a, v(u(d))+24))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	*J(p.Add(a, v(u(c))+8)) = ae
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	af = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = af
	if l&1073741824 != 0 {
		goto e
	}
	n = 1
f:
	V = Fn26133(m, g, E, l0+20, G, H, K, l, L, N, d+64, 0, O, P, T, Q, R, S, F, c, U, n, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
b:
	aa = Fn20792(m, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	m.G0 = c + 32
	return e
a:
	X = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn20792(m, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
c:
	return 0
e:
	n = 4
	goto f
}
func Fn20843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, c, r, s, t, g, h, w, x, y, z, k, e, d, A i
	var C, D, E, F, G, H, K, L, N, O, P, Q, R, l, S, n i
	var T, U, V, W, X, f, Y, Z i
	var aa, ab, ac, ad, ae, af, ag j
	_, _ = W, Y
	o = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	*B(p.Add(a, v(u(c))+16)) = b(o)
	*I(p.Add(a, v(u(c))+20)) = c + 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = Fn16390(m, r, 20000, c+31)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
	if s != 0 {
		f = g
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(h))+136)) = aa | ab
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	x = *I(p.Add(a, v(u(c))+24))
	y = Fn10178(m, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = g
		goto b
	}
	k = *I(p.Add(a, v(u(c))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	d = *I(p.Add(a, v(u(l0))+48))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, v(u(e))+136)) = ac | ad
	A = *I(p.Add(a, v(u(k))+4))
	C = *I(p.Add(a, v(u(l0))+32))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	E = *I(p.Add(a, v(u(d))+20))
	F = *I(p.Add(a, v(u(d))+28))
	G = *I(p.Add(a, v(u(d))+32))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	L = *I(p.Add(a, v(u(d))+48))
	N = *I(p.Add(a, v(u(d))+36))
	O = *I(p.Add(a, v(u(d))+44))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	R = i(*B(p.Add(a, v(u(d))+40)))
	l = *I(p.Add(a, v(u(d))+24))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
	*J(p.Add(a, v(u(c))+8)) = ae
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	af = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = af
	if l&1073741824 != 0 {
		goto d
	}
	n = 1
e:
	T = Fn26133(m, e, A, l0+40, E, F, G, l, H, K, d+64, C, L, N, R, O, P, Q, D, c, S, n, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
b:
	Y = Fn20844(m, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	m.G0 = c + 32
	return f
a:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = Fn20844(m, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
c:
	return 0
d:
	n = 4
	goto e
}
func Fn23555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, b, B, C, D, c, k, l, n, d, o, q, r, E, F, G i
	var s, H, K, t, e, f, w, x, g, L, N, O, P, Q, R, h i
	var y, z, S, T j
	_, _ = O, Q
	A = m.G0
	b = A - 32
	m.G0 = b
	B = Fn16390(m, l1, 20000, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(l3) < 4 {
		goto b
	}
	if B != 0 {
		goto b
	}
	if l4 != 1 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = D
e:
	if d == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	q = *I(p.Add(a, v(u(l5))+4))
	if u(q+4) <= u(o) {
		s = q
		goto f
	}
	r = 0
	E = Fn28751(m, l5, o+511, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		h = r
		goto c
	}
	G = *I(p.Add(a, v(u(l5))+4))
	s = G
f:
	H = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+s)), 0, 4))) = d
	K = *I(p.Add(a, v(u(l5))+4))
	t = 4
	*I(p.Add(a, v(u(l5))+4)) = K + t
	e = l2 + t
	f = l3 + -4
	w = d + 1
	y = 549755813931
g:
	x = w + -1
	if x == 0 {
		goto h
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = z
	*J(p.Add(a, v(u(b))+4)) = z
	*I(p.Add(a, u(b))) = 10278476
	S = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = y | S&-9007199254740992
	g = Fn23522(m, b, l1, e, f, l4, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	Q = Fn23553(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		e = e + g
		f = f - g
		w = x
		y = 1099511627819
		goto g
	}
b:
	h = 0
c:
	m.G0 = b + 32
	return h
a:
	return 0
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = 24
	l = 65280
	n = 8
	d = c<<(uint(k)%32) | c&l<<(uint(n)%32) | (i(u(c)>>(uint(n)%32))&l | i(u(c)>>(uint(k)%32)))
	goto e
h:
	h = e - l2
	goto c
i:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn23553(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn23605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, b, ax, ay, az, Z, aa, ab, aA, aB, aC, ac, H, o, aD, q i
	var aE, aF, r, e, ad, f, aG, aH, J, aI, ae, aJ, c, af, K, s i
	var aK, t, aL, aM, w, g, ag, aN, ah, ai, aO, l, L, aj, ak, aP i
	var N, aQ, al, am, O, h, P, Q, x, R, aR, aS, an, ao, ap, aq i
	var y, z, aT, aU, aV, aW, aX, S, T, A, aY, C, aZ, a0, D, j i
	var ar, k, a1, a2, U, a3, as, a4, d, at, au, a5, a6, V, W, a7 i
	var E, a8, a9, F, n, X, ba, Y, bb, bc, av, bd, G i
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ay = Fn16390(m, ax, 20000, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	if ay != 0 {
		G = 1
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aa = *I(p.Add(a, v(u(l2))+4))
	ab = aa + 4
	if u(ab) <= u(Z) {
		ac = ab
		goto s
	}
	aA = Fn28751(m, l2, Z+511, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	if aA != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l2))+4))
	ac = aC + 4
s:
	*I(p.Add(a, v(u(l2))+4)) = ac
	H = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	if u(o) <= u(H) {
		e = H
		goto h
	}
	aD = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	q = H
t:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+1+aE)), 0, 1))))
	if aF&8 == 0 {
		e = q
		goto h
	}
	r = q + 1
	*I(p.Add(a, u(l1))) = r
	if r != o {
		q = r
		goto t
	}
	e = r
h:
	if u(o) <= u(e) {
		c = 1
		goto b
	}
	ad = 2
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if f == 95 {
		c = ad
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG+f)), 1, 1))))
	if aH&3 != 0 {
		c = ad
		goto b
	}
	J = 3
	if u((f+-48)&255) < 10 {
		c = J
		goto b
	}
	switch f + -43 {
	case 0, 2:
		c = J
		goto b
	default:
	}
	if u(o-e) < 2 {
		goto i
	}
	if f != 46 {
		goto i
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if 10 <= u((aI+-48)&255) {
		goto j
	}
	c = J
b:
	af = c
u:
	if af != 2 {
		goto v
	}
	K = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+4))
	if u(s) <= u(K) {
		g = K
		goto k
	}
	aK = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	t = K
w:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+1+aL)), 0, 1))))
	if aM&8 == 0 {
		g = t
		goto k
	}
	w = t + 1
	*I(p.Add(a, u(l1))) = w
	if w != s {
		t = w
		goto w
	}
	g = w
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	if u(s) <= u(g) {
		N = 1
		goto l
	}
	ag = 1
	aN = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	ah = aN + ag
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ai == 95 {
		goto x
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+ai)), 0, 1))))
	if aO&3 == 0 {
		N = ag
		goto l
	}
x:
	l = 1
m:
	L = g + l
	*I(p.Add(a, u(l1))) = L
	if u(s) <= u(L) {
		goto y
	}
	aj = l + 1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+ak)), 0, 1))))
	if ak == 95 {
		l = aj
		goto m
	}
	if aP&7 != 0 {
		l = aj
		goto m
	}
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	N = 0
l:
	if N != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aQ != 5 {
		goto a
	}
	al = *I(p.Add(a, u(b)))
	am = i(*B(p.Add(a, base.MemoryEA(m, 748977, 0, 1))))
	if am == 0 {
		aq = al
		goto z
	}
	O = 748978
	h = al
	P = 4
	Q = am
A:
	x = Q & 255
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if R == 0 {
		y = h
		z = x
		goto f
	}
	if P == 0 {
		y = h
		z = x
		goto f
	}
	if Q&255 == R {
		goto B
	}
	aR = Fn9245(m, x)
	a = m.M
	aS = Fn9245(m, R)
	a = m.M
	if aR != aS {
		y = h
		z = x
		goto f
	}
B:
	an = 1
	ao = h + an
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if ap != 0 {
		O = O + an
		h = ao
		P = P + -1
		Q = ap
		goto A
	}
	aq = ao
z:
	y = aq
	z = 0
f:
	aT = Fn9245(m, z)
	a = m.M
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aV = Fn9245(m, aU)
	a = m.M
	if aT-aV != 0 {
		goto a
	}
	av = 0
C:
	bd = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+aa)), 0, 4))) = av
	G = 0
e:
	m.G0 = b + 32
	return G
d:
	return 0
a:
	G = 1
	goto e
v:
	aW = Fn23741(m, l1, 40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	if aW != 0 {
		goto a
	}
	S = 0
D:
	if S != 0 {
		goto n
	}
	T = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, v(u(l1))+4))
	if u(A) <= u(T) {
		j = T
		goto o
	}
	aY = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	C = T
E:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+1+aZ)), 0, 1))))
	if a0&8 == 0 {
		j = C
		goto o
	}
	D = C + 1
	*I(p.Add(a, u(l1))) = D
	if D != A {
		C = D
		goto E
	}
	j = D
o:
	if u(A) <= u(j) {
		d = 1
		goto c
	}
	ar = 2
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if k == 95 {
		d = ar
		goto c
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+k)), 1, 1))))
	if a2&3 != 0 {
		d = ar
		goto c
	}
	U = 3
	if u((k+-48)&255) < 10 {
		d = U
		goto c
	}
	switch k + -43 {
	case 0, 2:
		d = U
		goto c
	default:
	}
	if u(A-j) < 2 {
		goto p
	}
	if k != 46 {
		goto p
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if 10 <= u((a3+-48)&255) {
		goto g
	}
	d = U
c:
	at = d
F:
	if at != 5 {
		goto n
	}
	Y = 0
q:
	bb = Fn23741(m, l1, 41)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	if bb != 0 {
		goto a
	}
	av = Y
	goto C
G:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae<<2)), 10279788, 4)))
	c = aJ
	goto b
j:
	af = 0
	goto u
i:
	ae = (f + -40) & 255
	if u(ae) < 5 {
		goto G
	}
	goto j
n:
	au = 1
	a5 = Fn23492(m, b, l1, l2, au, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	if a5 == 0 {
		G = au
		goto e
	}
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, v(u(l1))+4))
	if u(W) <= u(V) {
		n = V
		goto r
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	E = V
H:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+1+a8)), 0, 1))))
	if a9&8 == 0 {
		n = E
		goto r
	}
	F = E + 1
	*I(p.Add(a, u(l1))) = F
	if F != W {
		E = F
		goto H
	}
	n = F
r:
	X = S + 1
	if u(W) <= u(n) {
		Y = X
		goto q
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ba != 44 {
		Y = X
		goto q
	}
	*I(p.Add(a, u(l1))) = n + 1
	S = X
	goto D
I:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(as<<2)), 10279788, 4)))
	d = a4
	goto c
g:
	at = 0
	goto F
p:
	as = (k + -40) & 255
	if u(as) < 5 {
		goto I
	}
	goto g
	goto g
}
func Fn23744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, q, d, r, s, t, w, x, y, z, A, B, C, D i
	var E, F, G, H, K, L, N, O, P, Q, R, S, T, U, g, V i
	var W, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, c, aq, ar, h, as, at, f i
	var l j
	_, _, _, _, _, _, _ = B, F, O, S, aa, ag, ak
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	b = Fn24176(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = o
c:
	if d == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	m.T0[t].(func(*base.Module, i))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	x = Fn9478(m, l2)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, b, l2, x, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	if l1 == 0 {
		goto g
	}
	H = Fn9478(m, l1)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, b, l1, H, K)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	U = *I(p.Add(a, v(u(d))+232))
	g = U << 3
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 10754816, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 10754820, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, b, V, W, X)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(d))+200))
	if e == 0 {
		goto i
	}
	ac = Fn9478(m, e)
	a = m.M
	ad = *I(p.Add(a, k[10]))
	ae = *I(p.Add(a, u(b)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, b, e, ac, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 92, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		d = r
		goto c
	}
j:
	return base.B2i32(d != 0)
a:
	return 0
d:
	c = *I(p.Add(a, v(u(l0))+v(k[11])))
	aq = *I(p.Add(a, v(u(l0))+1024))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 1096, 4)))
	if ar != 2 {
		goto k
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = h
	as = *I(p.Add(a, v(u(c))+632))
	at = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = h + as + at
k:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = f
	*I(p.Add(a, v(u(c))+44)) = f
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	goto j
e:
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
g:
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
i:
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, g, t, w, x, d, y, z, A, C, n, D, E, o, F, G i
	var H, K, L, e, N, O, q, f, c, k, h, P, Q, R, l, S i
	var T, U, r i
	var V, W j
	s = m.G0
	g = s - 16
	m.G0 = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch t {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 950454
	Fn52178(m, 1235, 0, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 1
l:
	m.G0 = g + 16
	return r
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = h
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+28))
	if l == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	m.T0[T].(func(*base.Module, i))(m, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = 0
	r = Q
	goto l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	k = f
	h = c
	goto c
d:
	f = 10281672
	c = q
	goto b
f:
	e = Fn9012(m, 24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10280984
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l1
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(O)
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, v(u(e))+8)) = W
	k = 10280984
	h = e
	goto c
k:
	H = Fn9012(m, 8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 10281724
	c = H
	goto b
j:
	o = Fn9012(m, 12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 1))) = b(G)
	q = o
	goto d
i:
	n = Fn9012(m, 12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))) = b(E)
	q = n
	goto d
h:
	A = Fn9012(m, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 10281612
	c = A
	goto b
g:
	d = Fn9012(m, 24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10280984
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l1
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(z)
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, v(u(d))+8)) = V
	k = 10280984
	h = d
	goto c
e:
	w = Fn9012(m, 8)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 10281552
		c = w
		goto b
	}
a:
	return 0
}
func Fn24928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, l, c, B, n, o, C, D, E, F, G i
	var q, d, K, r, e, L, s, f, N, t, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac i
	var g, ad, ae, af, ag j
	_, _, _, _, _, _, _, _, _ = z, C, F, O, R, T, V, Z, ab
	w = m.G0
	b = w - 80
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	x = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 78, 2))) = h(x)
	Fn24929(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17903360, 4)))
	*I(p.Add(a, v(u(b))+40)) = A
	ad = *J(p.Add(a, base.MemoryEA(m, 0, 17903368, 8)))
	*J(p.Add(a, v(u(b))+48)) = ad
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l != 0 {
		n = l
		goto d
	}
	c = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	n = c
d:
	o = l0 + 104
	C = Fn17708(m, b+56, b+40, o, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn24899(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, k[12]))
	*I(p.Add(a, v(u(b))+24)) = G
	ae = *J(p.Add(a, k[13]))
	*J(p.Add(a, v(u(b))+32)) = ae
	q = *I(p.Add(a, v(u(l0))+20))
	if q != 0 {
		r = q
		goto e
	}
	d = Fn9012(m, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
	r = d
e:
	e = Fn17691(m, b, l1, r, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		t = s
		goto f
	}
	f = Fn9012(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
	t = f
f:
	O = Fn17708(m, b+56, b+24, e, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	T = Fn17561(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn17672(m, o, b+56)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn24900(m, l0, 20, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ab = Fn17561(m, b+56)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		m.G0 = b + 80
		return
	}
b:
	return
a:
	Y = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn17561(m, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
c:
	Q = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn17561(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn25136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	a := m.M
	var al, f, am, an, t, e, ao, c, K, d, w, ap, aq, ar, as, x i
	var L, N, O, at, y, P, au, Q, R, S, av, z, T, aw, V, W i
	var X, ax, A, Y, ay, Z, C, D, aa, E, az, ab, ac, ad, aA, ae i
	var g, af, aB, aC, F, aD, aE, ag i
	var aF, aG, aH, ah, h, G, n, k, l, aI, aJ, ai, o, aK, aj, H j
	var aL, ak, q, r, s j
	al = m.G0
	f = al - 16
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = l5
	*J(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, u(l0))) = 10739872
	*I(p.Add(a, v(u(l0))+4)) = l1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 97, 1))))
	if an != 1 {
		ah = 0
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 616, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	*I(p.Add(a, v(u(f))+4)) = f + 8
	e = f + 4
	ao = m.G0
	c = ao - 32
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if K == 28 {
		E = t
		goto c
	}
	d = t
	w = K
f:
	switch w&255 + -13 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 12:
		goto k
	case 13:
		goto l
	case 14:
		goto m
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		C = 96
		goto d
	case 19:
		goto n
	case 22:
		goto o
	case 29:
		goto b
	}
a:
	m.G0 = c + 32
	aH = *J(p.Add(a, v(u(f))+8))
	ah = aH
g:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = h
	ac = *I(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+97)), 0, 8))) = h
	*J(p.Add(a, v(u(l0))+32)) = ah
	ad = 0
	*I(p.Add(a, v(u(l0))+76)) = ad
	*J(p.Add(a, v(u(l0))+68)) = h
	*I(p.Add(a, v(u(l0))+80)) = ac
	*I(p.Add(a, v(u(l0))+64)) = ac
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 344, 4)))
	if ae == ad {
		goto p
	}
	G = 0
	g = ae
	n = G
	k = G
	l = G
q:
	aI = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))))
	if j(v(l4)>>(uint(aI)%64))&1 == 0 {
		q = n
		r = k
		s = l
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 1))))
	if aC&1 != 0 {
		o = n
		goto r
	}
	aJ = *J(p.Add(a, v(u(g))+48))
	ai = aJ | n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = ai
	o = ai
r:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 216, 4)))
	if F == 0 {
		q = o
		r = k
		s = l
		goto e
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if aD == 0 {
		H = k
		goto s
	}
	aK = *J(p.Add(a, v(u(g))+48))
	aj = aK | k
	*J(p.Add(a, v(u(l0))+48)) = aj
	H = aj
s:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	if aE == 0 {
		q = o
		r = H
		s = l
		goto e
	}
	aL = *J(p.Add(a, v(u(g))+48))
	ak = aL | l
	*J(p.Add(a, v(u(l0))+56)) = ak
	q = o
	r = H
	s = ak
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 212, 4)))
	if ag != 0 {
		g = ag
		n = q
		k = r
		l = s
		goto q
	}
p:
	m.G0 = f + 16
	return l0
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = c + 8
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(az)
	*I(p.Add(a, v(u(c))+24)) = c + 31
	*I(p.Add(a, v(u(c))+20)) = c + 4
	Fn13914(m, E, c+20)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	aG = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(ab))) = aF | aG
	goto a
t:
	E = D
	goto c
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aa != 28 {
		d = D
		w = aa
		goto f
	}
	goto t
b:
	C = 100
	goto d
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	if X == 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(W))+4))
	A = ax
	Y = X << 2
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn13960(m, ay, e)
	a = m.M
	Z = Y + -4
	if Z != 0 {
		A = A + 4
		Y = Z
		goto u
	}
	goto a
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if S == 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(R))+4))
	z = av
	T = S << 2
v:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn13960(m, aw, e)
	a = m.M
	V = T + -4
	if V != 0 {
		z = z + 4
		T = V
		goto v
	}
	goto a
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if O == 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(N))+4))
	y = at
	P = O << 2
w:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn13960(m, au, e)
	a = m.M
	Q = P + -4
	if Q != 0 {
		y = y + 4
		P = Q
		goto w
	}
	goto a
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if L != 28 {
		d = x
		w = L
		goto f
	}
	E = x
	goto c
n:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13960(m, as, e)
	a = m.M
	C = 108
	goto d
m:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13960(m, ar, e)
	a = m.M
	goto b
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13960(m, aq, e)
	a = m.M
	goto b
k:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn13960(m, ap, e)
	a = m.M
	goto b
}
func Fn25902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, S, n, d, T, f, h, U, V, W, y, X, o, z, Y i
	var A, Z, g, k, aa, ab, ac, C, ad, q, D, ae, E, af, ag, F i
	var ah, G, r, e, ai, H, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, K, ax, ay, az, aA, aB, L, aC, l i
	var s, aD, aE, N, aF, O, t, w, aG, aH, P, aI, Q, x, aJ, aK j
	var aL, aM j
	_ = am
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if S == 100 {
		goto k
	}
	n = 1
	d = l1
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	f = T
	s = 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(h+-2) < 2 {
		goto m
	}
	if u(h) <= 4 {
		goto n
	}
o:
	switch h + -100 {
	case 0:
		goto p
	case 1:
		goto f
	case 2:
		goto q
	default:
	}
r:
	t = 0
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	g = Z
	w = 0
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(k+-2) < 2 {
		goto s
	}
	if u(k) <= 4 {
		goto t
	}
u:
	switch k + -100 {
	case 0:
		goto v
	case 1:
		goto i
	case 2:
		goto w
	default:
	}
x:
	x = 0
j:
	aJ = *J(p.Add(a, v(u(d))+8))
	af = Fn25899(m, l0, t|s|(x|w), aJ, d+56)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		l = n
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if F == 0 {
		goto d
	}
	ah = *I(p.Add(a, v(u(d))+60))
	G = F << 2
	r = ah
y:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 111, 1))))
	if ai&1 != 0 {
		goto b
	}
	H = e + 99
	aj = i(*B(p.Add(a, v(u(e))+99)))
	if aj != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 13417
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 300, 4)))
	aK = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aK
	am = m.T0[al].(func(*base.Module, i, i, i, i) i)(m, e, c+8, 2, c+20)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 1
	*B(p.Add(a, v(u(e))+99)) = b(ao)
z:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	if ap&1 != 0 {
		goto b
	}
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 188, 4)))
	aL = m.T0[ar].(func(*base.Module, i) j)(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if aL&-2305843009213693953 != 0 {
		goto b
	}
	at = *I(p.Add(a, u(e)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 132, 4)))
	aM = m.T0[au].(func(*base.Module, i) j)(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 1))) = b(aw)
d:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 72, 4)))
	if ay == 3 {
		l = n
		goto c
	}
	az = *I(p.Add(a, v(u(d))+32))
	aA = Fn25902(m, l0, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		l = n
		goto c
	}
	L = *I(p.Add(a, v(u(d))+36))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if aC != 100 {
		d = L
		goto l
	}
k:
	l = 0
c:
	m.G0 = c + 32
	return l
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if y == 0 {
		goto r
	}
	X = *I(p.Add(a, v(u(f))+44))
	o = X
	z = y << 2
	N = 0
A:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aF = Fn25898(m, Y)
	a = m.M
	O = aF | N
	A = z + -4
	if A != 0 {
		o = o + 4
		z = A
		N = O
		goto A
	}
	t = O
	goto g
f:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	aE = Fn25898(m, V)
	a = m.M
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	f = W
	s = aE | s
	goto e
n:
	if i(1)<<(uint(h)%32)&19 != 0 {
		goto f
	}
	goto o
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	f = U
	goto e
p:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	t = aD
	goto g
w:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if C == 0 {
		goto x
	}
	ad = *I(p.Add(a, v(u(g))+44))
	q = ad
	D = C << 2
	P = 0
B:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aI = Fn25898(m, ae)
	a = m.M
	Q = aI | P
	E = D + -4
	if E != 0 {
		q = q + 4
		D = E
		P = Q
		goto B
	}
	x = Q
	goto j
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	aH = Fn25898(m, ab)
	a = m.M
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	g = ac
	w = aH | w
	goto h
t:
	if i(1)<<(uint(k)%32)&19 != 0 {
		goto i
	}
	goto u
s:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	g = aa
	goto h
v:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	x = aG
	goto j
a:
	return 0
b:
	K = G + -4
	if K != 0 {
		G = K
		r = r + 4
		goto y
	}
	goto d
	goto d
}
func Fn25905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, f, q, d, g, h, r, s, t, w, x, y, z i
	var A, B, e, C, k, D, l, E, F, G, H, K, L, N, O, P i
	var Q, R, T, U i
	var V, W, X j
	_, _, _ = y, C, E
	n = m.G0
	b = n - 16
	m.G0 = b
	c = Fn9646(m, l0, 1431543)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = f
	g = 1
d:
	if d == f+q<<2 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g&1 == 0 {
		goto f
	}
	Fn13480(m, b+4, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto g
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
g:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(c))) = V
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = x
c:
	d = d + 4
	g = 0
	goto d
b:
	return
h:
	R = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < R {
		goto c
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, T, U&2147483647)
	a = m.M
	goto c
e:
	m.G0 = b + 16
	return
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < O {
		goto i
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
f:
	y = Fn7953(m, c, 1535252, 5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn13480(m, b+4, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	C = base.B2i32(e < 0)
	if e < 0 {
		goto j
	}
	k = b + 4
k:
	D = *I(p.Add(a, v(u(b))+8))
	if e < 0 {
		goto l
	}
	l = e
m:
	E = Fn7953(m, c, k, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto h
	}
	G = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < H {
		goto n
	}
	K = *I(p.Add(a, v(u(b))+4))
	L = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, K, L&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
j:
	k = B
	goto k
l:
	l = D
	goto m
}
func Fn25919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, f, q, d, g, h, r, s, t, w, x, y, z i
	var A, B, e, C, k, D, l, E, F, G, H, K, L, N, O, P i
	var Q, R, T, U i
	var V, W, X j
	_, _, _ = y, C, E
	n = m.G0
	b = n - 16
	m.G0 = b
	c = Fn9646(m, l0, 1431543)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = f
	g = 1
d:
	if d == f+q<<2 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g&1 == 0 {
		goto f
	}
	Fn13480(m, b+4, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto g
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
g:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(c))) = V
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = x
c:
	d = d + 4
	g = 0
	goto d
b:
	return
h:
	R = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < R {
		goto c
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, T, U&2147483647)
	a = m.M
	goto c
e:
	m.G0 = b + 16
	return
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < O {
		goto i
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
f:
	y = Fn7953(m, c, 1535252, 5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn13480(m, b+4, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	C = base.B2i32(e < 0)
	if e < 0 {
		goto j
	}
	k = b + 4
k:
	D = *I(p.Add(a, v(u(b))+8))
	if e < 0 {
		goto l
	}
	l = e
m:
	E = Fn7953(m, c, k, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto h
	}
	G = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < H {
		goto n
	}
	K = *I(p.Add(a, v(u(b))+4))
	L = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, K, L&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
j:
	k = B
	goto k
l:
	l = D
	goto m
}
func Fn26362(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, n, E, o, h, q, k, F, G, H, r, K, s, L i
	var N, l, t, O, w, P, Q, R, f, S, T, V, x, W, X, y i
	var Y, Z, z, g, aa, ab, ac, A, ad, ae, C, af, ag, ah, ai, aj i
	var ak i
	var D j
	_, _, _, _, _, _, _ = E, G, N, Q, ah, ai, aj
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1728, 4)))
	e = *I(p.Add(a, v(u(l0))+1724))
	*J(p.Add(a, v(u(l0))+1724)) = 0
	c = l0 + 1336
	if l0 == 0 {
		goto c
	}
	n = l0 + 3128
	E = Fn9546(m, n)
	a = m.M
	o = *I(p.Add(a, v(u(l0))+1352))
	if o == 0 {
		goto d
	}
	h = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn9058(m, h)
	a = m.M
	if q != 0 {
		h = q
		goto e
	}
d:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1872, 4))) = k
	*I(p.Add(a, v(u(l0))+1352)) = k
	Fn28071(m, l0+9036)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn9058(m, F)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = k
	*J(p.Add(a, u(c))) = 0
	G = Fn9550(m, n)
	a = m.M
f:
	r = 17820852
	K = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if K&15 != 0 {
		goto g
	}
	s = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if L == s {
		goto h
	}
g:
	N = Fn9547(m, r, 0)
	a = m.M
h:
	base.MemoryCopy(m, c, i(17709728), i(688))
	l = 0
	*I(p.Add(a, v(u(l0))+1348)) = l
	D = 0
	*J(p.Add(a, v(u(l0))+1724)) = D
	*J(p.Add(a, v(u(l0))+1336)) = D
	if l1 == l {
		goto i
	}
	t = 17906692
	O = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if O&15 != 0 {
		goto j
	}
	w = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if P == w {
		goto k
	}
j:
	Q = Fn9547(m, t, 0)
	a = m.M
k:
	R = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17710116, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if S&12 == R {
		x = l
		goto l
	}
	T = *I(p.Add(a, v(u(f))+12))
	if T == 0 {
		goto m
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, v(u(f))+20)) = V + 1
m:
	x = f
l:
	*I(p.Add(a, v(u(l0))+1724)) = x
	if e == 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if W == 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	y = X + -1
	*I(p.Add(a, v(u(e))+20)) = y
	Y = *I(p.Add(a, v(u(e))+16))
	if Y != 2 {
		goto a
	}
	if y != 0 {
		goto a
	}
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(Z)
a:
	z = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17710120, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aa&12 == z {
		A = z
		goto n
	}
	ab = *I(p.Add(a, v(u(g))+12))
	if ab == 0 {
		goto o
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, v(u(g))+20)) = ac + 1
o:
	A = g
n:
	*I(p.Add(a, v(u(l0))+1728)) = A
	if d == 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if ad == 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	C = ae + -1
	*I(p.Add(a, v(u(d))+20)) = C
	af = *I(p.Add(a, v(u(d))+16))
	if af != 2 {
		goto b
	}
	if C != 0 {
		goto b
	}
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(ag)
b:
	ah = Fn9550(m, 17906692)
	a = m.M
i:
	ai = Fn9550(m, 17820852)
	a = m.M
	aj = Fn28066(m, l0+9036, l0+1872)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto p
	}
	return
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn9058(m, H)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	goto f
p:
	return
}
func Fn26366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, f, e, n, g, C, o, D, q, r, E i
	var F, G, s, H, K, d, L, N, h, t, O, l, w, P, Q, R i
	var S, T, V, W i
	var c, X j
	_, _, _ = F, S, V
	x = m.G0
	b = x - 528
	m.G0 = b
	if u(l0) < 2 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1756, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	f = 0
	e = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	if l1 < g {
		goto d
	}
	if n+g <= l1 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	o = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+(l1-g)<<(uint(o)%32)+f<<(uint(o)%32))), 0, 4)))
	r = D
g:
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn9444(m, b+16, 512, r, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(14844664), 4)))))
	m.T0[H].(func(*base.Module, i, i, i))(m, l1, b+16, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 528
	return
e:
	if 1720 < l1 {
		goto h
	}
	switch l1 + -1124 {
	case 0:
		c = 13179
		goto b
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	if l1 != 1037 {
		goto c
	}
	c = 10935
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	d = Fn9626(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = 0
	t = Fn64572(m, N, 1, h, h)
	a = m.M
	if t == h {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 1
l:
	O = *I(p.Add(a, u(d)))
	l = 0
	w = Fn64572(m, O, 65536, l, l)
	a = m.M
	if w == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 1
m:
	P = *I(p.Add(a, v(u(b))+12))
	Fn9628(m, d, c, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
	V = Fn9629(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	r = 433701
	goto g
d:
	q = e + 4
	if q != 0 {
		f = n + f
		e = q
		goto f
	}
	goto o
a:
	return
p:
	c = 13422
	goto b
i:
	c = 13180
	goto b
k:
	c = 10900
	goto b
j:
	c = 10901
	goto b
h:
	if l1 == 1721 {
		goto p
	}
	if l1 != 3838 {
		goto c
	}
	c = 13421
	goto b
n:
	R = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = Fn9629(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn26392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, w, c, q, x, r, y, z, d, A, g, h, C, D, E, e i
	var F, G, f, H, J, K, L, k, l, N, O, P, Q, R, s, S i
	var n, T, t, U i
	var V j
	o = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = q
	*I(p.Add(a, v(u(c))+16)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = x
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	d = m.T0[z].(func(*base.Module, i, i) i)(m, r, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		n = o
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, u(l2))) = g
	h = *I(p.Add(a, u(d)))
	if h != 0 {
		goto e
	}
	e = 0
c:
	if e == l1 {
		n = l1
		goto b
	}
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if e != 0 {
		goto f
	}
	k = f
	l = 0
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	O = Fn52155(m, N, l, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
b:
	T = i(*B(p.Add(a, v(u(c))+28)))
	if T != 1 {
		goto g
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	U = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, U)
	a = m.M
g:
	m.G0 = c + 32
	return n
a:
	Q = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if R != 1 {
		goto h
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	S = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, S)
	a = m.M
h:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	return 0
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(C) <= u(g) {
		e = h
		goto c
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+g)), 0, 1))) = b(D)
	E = *I(p.Add(a, u(d)))
	e = E
	goto c
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(H) <= u(f) {
		k = f
		l = e
		goto d
	}
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))) = b(J)
	K = *I(p.Add(a, v(u(d))+4))
	L = *I(p.Add(a, u(d)))
	k = K
	l = L
	goto d
}
func Fn26453(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, f, z, A, C, D, g, E, F, G, H, h, K, L, N i
	var O, j, P, Q, R, S, k, q, d, l, T, U, V, e, W, X i
	var Y, Z, aa, ab, n, ac, ad, ae, c, r, s, t, af, o, w i
	_, _, _ = G, N, R
	x = m.G0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 1))))
	if y != 1 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+28))
	if f == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	m.T0[A].(func(*base.Module, i))(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = 0
	*B(p.Add(a, v(u(l0))+576)) = b(D)
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 4)))
	if g == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 584, 4)))
	if h == 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4)))
	if j == 0 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	k = 0
	*I(p.Add(a, v(u(l0))+28)) = k
	*I(p.Add(a, v(u(l0))+588)) = k
	*J(p.Add(a, v(u(l0))+580)) = 0
	q = *I(p.Add(a, v(u(l0))+8))
	if q == k {
		goto h
	}
	d = q
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	T = *I(p.Add(a, u(d)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	m.T0[U].(func(*base.Module, i))(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	if l != 0 {
		d = l
		goto i
	}
h:
	e = *I(p.Add(a, v(u(l0))+560))
	if e == 0 {
		goto d
	}
	Fn25478(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1084, 4)))
	Fn23201(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+1084)) = 0
	Z = *I(p.Add(a, v(u(l0))+560))
	Fn18604(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+560))
	if n == 0 {
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	c = l0 + 612
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r == 0 {
		goto j
	}
	s = 0
	*I(p.Add(a, u(c))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = s
	t = 18399584
	*I(p.Add(a, v(u(c))+8)) = t
	*I(p.Add(a, v(u(c))+4)) = t
	af = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = af
	o = r
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	a = m.M
	if w != 0 {
		o = w
		goto k
	}
j:
	return l0
b:
	m.ExcPending = 0
	m.G0 = x
	Fn8954(m)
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
	goto a
}
func Fn26651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, g, h, s, t, e, d, l, w, x, y, z, A, C i
	var n, D, E, F, G, H, K, L, N, o, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, f i
	var ac, ad, ae j
	_, _, _, _, _, _, _, _, _ = w, A, D, H, L, P, R, V, Y
	q = m.G0
	c = q - 64
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r != 1 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == g {
		f = g
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if s == 0 {
		f = g
		goto b
	}
	t = *I(p.Add(a, u(h)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(d)
	*I(p.Add(a, v(u(c))+56)) = d
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+52)) = l
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, v(u(c))+44)) = ac
	*B(p.Add(a, v(u(c))+40)) = b(d)
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = l
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(c))+24)) = ad
	*I(p.Add(a, v(u(c))+16)) = d
	*B(p.Add(a, v(u(c))+20)) = b(d)
	*I(p.Add(a, v(u(c))+12)) = l
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	*J(p.Add(a, v(u(c))+4)) = ae
	w = Fn28764(m, l1, 1530118, 11)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, k[10]))
	A = Fn44023(m, y, z, c+44, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 1
	D = Fn28764(m, l1, 1015363, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, k[10]))
	H = Fn44023(m, F, G, c+24, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn28764(m, l1, 1498125, 18)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(e))+72))
	O = Fn9478(m, o)
	a = m.M
	P = Fn28764(m, l1, o, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn28764(m, l1, 1529938, 5)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, k[10]))
	V = Fn44023(m, T, U, c+4, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, v(u(e))+25)))
	if X != 1 {
		f = n
		goto b
	}
	Y = Fn28764(m, l1, 954829, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = n
b:
	m.G0 = c + 64
	return f
c:
	aa = Fn26650(m, l0, l1)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		f = aa
		goto b
	}
a:
	return 0
}
func Fn27029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, F, b, t, w, G, H, K, x, L, c, g, d, y, h, l i
	var N, O, P, Q, R, S, T, U, V, W, X, Y, n, o, e, z i
	var q, Z, A, aa, C, D, ab, ac, f, r i
	var ad, E j
	s = 0
	F = m.G0
	b = F - 560
	m.G0 = b
	t = l3 + 8
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+552)), 0, 8))) = ad
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8))) = E
	w = base.I32_wrap_i64(E)
	if u(w) < 2 {
		r = s
		goto b
	}
	G = *I(p.Add(a, u(t)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 552, 4)))
	x = 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4)))
	c = H
	g = K + x
	d = G
	y = w
	h = L + x
f:
	*I(p.Add(a, v(u(b))+556)) = h
	*I(p.Add(a, v(u(b))+552)) = g
	l = y + -1
	*I(p.Add(a, v(u(b))+544)) = l
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = Fn27604(m, b+544, N, O, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *I(p.Add(a, u(d)))
	S = *I(p.Add(a, u(c)))
	T = Fn25226(m, b+28, 512, R, S, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+540)) = T
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1434, 1))))
	if V&96 == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+16)) = l2
	*I(p.Add(a, v(u(b))+20)) = b + 28
	Fn52178(m, 1291, 0, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 1
b:
	m.G0 = b + 560
	return r
h:
	r = 0
	goto b
c:
	f = 4
	if 1 < u(l) {
		c = c + f
		g = g + f
		d = d + f
		y = l
		h = h + f
		goto f
	}
	goto h
a:
	return 0
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	n = 1291
	o = 0
	e = -40
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	if n < q {
		goto d
	}
	if z+q <= n {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	A = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(n-q)<<(uint(A)%32)+o<<(uint(A)%32))), 0, 4)))
	D = aa
j:
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, u(b))) = l2
	*I(p.Add(a, v(u(b))+4)) = b + 28
	Fn25222(m, l0, 0, 1291, D, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = ac + 1
	goto c
e:
	D = 433701
	goto j
d:
	C = e + 4
	if C != 0 {
		o = z + o
		e = C
		goto i
	}
	goto e
	goto e
}
func Fn27607(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var e, t, c, f, k, w, x, g, y, z, A, C, l, D, E, F i
	var G, H, J, K, L, N, n, O, o, q, r, h, P, s, Q i
	var d, R j
	_, _, _, _ = A, E, G, J
	e = 0
	t = m.G0
	c = t - 672
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = 640
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+12)) = c + 32
	d = l2
	f = e
d:
	if d != 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(c))+16))
	if k == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, v(u(c))+12))
	g = Fn52155(m, w, x, k+-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l1 == 0 {
		h = g
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	z = *I(p.Add(a, v(u(c))+16))
	q = g
	r = z + -1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = r
	h = q
c:
	P = i(*B(p.Add(a, v(u(c))+28)))
	if P != 1 {
		goto h
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	Q = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Q)
	a = m.M
h:
	m.G0 = c + 672
	return h
b:
	d = j(v(d) >> 1)
	f = f + 1
	goto d
f:
	o = 9359917
	if l1 == 0 {
		h = o
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 9359917
	q = o
	r = 0
	goto g
a:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if N != 1 {
		goto i
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	O = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, O)
	a = m.M
i:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	return 0
e:
	if d&1 == 0 {
		goto b
	}
	if l4 == 0 {
		goto j
	}
	A = Fn9813(m, c+12, 39)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3+f<<2)), 0, 4)))
	D = Fn9478(m, l)
	a = m.M
	E = Fn28764(m, c+12, l, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l4 == 0 {
		goto k
	}
	G = Fn9813(m, c+12, 39)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	J = Fn9813(m, c+12, 44)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn28088(m *base.Module, l0 int32) {
	a := m.M
	var d, A, C, D, E, F, G, j, e, k, l, n, H, J, o, q i
	var K, b, r, s, L, N, O, t, f, P, Q, R, w, g, S, T i
	var U, c, x, y, V, h, z i
	_ = G
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if d == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+528)) = 0
b:
	E = *I(p.Add(a, v(u(l0))+508))
	if E == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+508)) = 0
c:
	F = *I(p.Add(a, v(u(l0))+332))
	if F == 0 {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4)))
	}
	j = *I(p.Add(a, u(l0)))
	if j == 0 {
		goto d
	}
	e = 0
e:
	k = j + e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto f
	}
	Fn16379(m, l)
	a = m.M
	*I(p.Add(a, u(k))) = 0
f:
	n = e + 4
	if n != 64 {
		e = n
		goto e
	}
	*I(p.Add(a, u(l0))) = 0
d:
	H = *I(p.Add(a, v(u(l0))+320))
	Fn26325(m, 0, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, v(u(l0))+320)) = o
	q = *I(p.Add(a, v(u(l0))+372))
	if q == o {
		goto g
	}
	K = *I(p.Add(a, v(u(l0))+120))
	b = K + 40
	r = q
h:
	s = b + -36
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	if L&64 == 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn26325(m, 0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
i:
	t = r + -1
	if t != 0 {
		b = b + 112
		r = t
		goto h
	}
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4)))
	if f == 0 {
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	m.T0[Q].(func(*base.Module, i))(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	w = 0
	*I(p.Add(a, v(u(l0))+544)) = w
	g = *I(p.Add(a, v(u(l0))+540))
	if g == w {
		goto k
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	m.T0[T].(func(*base.Module, i))(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	c = 0
	*I(p.Add(a, v(u(l0))+540)) = c
	*I(p.Add(a, v(u(l0))+32)) = c
	x = 18399584
	*I(p.Add(a, v(u(l0))+16)) = x
	*I(p.Add(a, v(u(l0))+12)) = x
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = c
	V = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+20)) = V
	if y == c {
		goto l
	}
	h = y
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, h)
	a = m.M
	if z != 0 {
		h = z
		goto m
	}
l:
	return
a:
	return
}
func Fn28466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, d, c, f, o, q, r, e, s, t, w, x, y i
	var z, A, C, g, D, E, F, G, H, J, K, h, L, N, O, P i
	var Q, R, S, T i
	var V, W, X j
	_, _, _, _, _, _ = o, q, r, w, y, H
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if l != 0 {
		goto d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))))
	if n&1 == 0 {
		goto c
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	if c == 0 {
		goto e
	}
	f = 1
	o = 4
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f)))
	r = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f)))
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = d
	*I(p.Add(a, v(u(b))+12)) = 10833076
	*I(p.Add(a, v(u(b))+8)) = 15930
	e = Fn9012(m, 8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	*I(p.Add(a, u(e))) = d
	*I(p.Add(a, u(b))) = e
	y = Fn28468(m, l1+6912, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	K = *I(p.Add(a, v(u(b))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if h == 0 {
		goto h
	}
	L = *I(p.Add(a, u(b)))
	m.T0[h].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
h:
	if c == 0 {
		goto c
	}
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	m.T0[R].(func(*base.Module, i))(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
b:
	G = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn28438(m, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
a:
	return
f:
	t = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn28438(m, b+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto b
g:
	A = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if g == 0 {
		goto j
	}
	D = *I(p.Add(a, u(b)))
	m.T0[g].(func(*base.Module, i))(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto b
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var W, e, h, X, q, Y, Z, aa, ab, k, r, s, t, w, y, x i
	var z, ac, ad, ae, af, ag, j, d, c, A, C, D, E, F, ah, ai i
	var G, J, K, L, f, l, N, aj, ak, al, am, an, O, P, Q, R i
	var S, ao, ap, n, T, U, o, V, g i
	_, _, _, _, _, _ = ad, ae, ag, ak, al, an
	W = m.G0
	e = W - 16
	m.G0 = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 != 0 {
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if X&255 == 0 {
		goto c
	}
	if u(l1) < 2 {
		g = 1
		goto a
	}
	q = 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 699, 1))))
	if Y&q == 0 {
		goto e
	}
	Fn28604(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	g = q
a:
	m.G0 = e + 16
	return g
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = h
	k = h + l1
	r = 0
	if l3 == r {
		o = r
		goto d
	}
	s = h
	t = l5
	w = l4
	y = l3
	x = 0
g:
	if u(s) < u(k) {
		goto h
	}
	z = 2027
	if l0 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = z
	ac = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	ad = Fn9472(m, l0+85, ac)
	a = m.M
	ae = Fn9472(m, l0+597, 1081172)
	a = m.M
j:
	g = -1
	goto a
e:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = aa
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 2))))
	*I(p.Add(a, v(u(l0))+708)) = ab
	g = q
	goto a
f:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+l3<<2)), 0, 4))) = o + 1
	if u(k) <= u(o) {
		g = r
		goto a
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(V)
	g = V
	goto a
k:
	o = n
	goto d
h:
	j = e + 12
	d = k - s
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 250 < u(A) {
		goto l
	}
	*I(p.Add(a, u(j))) = c + 1
	C = i(*B(p.Add(a, u(c))))
	if u(d) < u(C) {
		goto m
	}
	D = C
n:
	f = D
b:
	l = *I(p.Add(a, v(u(e))+12))
	if u(l) <= u(k) {
		goto o
	}
	N = 2000
	if l0 == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = N
	aj = *I(p.Add(a, base.MemoryEA(m, 14841824, 0, 4)))
	ak = Fn9472(m, l0+85, aj)
	a = m.M
	al = Fn9472(m, l0+597, 1081172)
	a = m.M
q:
	g = -1
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = z
	af = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	ag = Fn9472(m, 18366176, af)
	a = m.M
	goto j
l:
	switch A + -251 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	*I(p.Add(a, u(j))) = c + 9
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
	if u(K) < u(d) {
		goto u
	}
	L = d
v:
	f = L
	goto b
m:
	D = d
	goto n
t:
	*I(p.Add(a, u(j))) = c + 4
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	G = ah | ai<<16
	if u(G) < u(d) {
		goto w
	}
	J = d
x:
	f = J
	goto b
s:
	*I(p.Add(a, u(j))) = c + 3
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	if u(d) < u(E) {
		goto y
	}
	F = E
z:
	f = F
	goto b
r:
	*I(p.Add(a, u(j))) = c + 1
	f = -1
	goto b
y:
	F = d
	goto z
w:
	J = G
	goto x
u:
	L = K
	goto v
o:
	if f != -1 {
		goto A
	}
	O = 0
	Q = l
	R = O
	S = O
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = S
	if x == 0 {
		n = Q
		goto C
	}
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ao)
	ap = *I(p.Add(a, v(u(e))+12))
	n = ap
C:
	T = 4
	U = y + -1
	if U != 0 {
		s = n
		t = t + T
		w = w + T
		y = U
		x = n
		goto g
	}
	goto k
p:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = N
	am = *I(p.Add(a, base.MemoryEA(m, 14841824, 0, 4)))
	an = Fn9472(m, 18366176, am)
	a = m.M
	goto q
A:
	P = l + f
	*I(p.Add(a, v(u(e))+12)) = P
	Q = P
	R = f
	S = l
	goto B
}
func Fn28725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, c, k, f, l, n, o, q, r, s, t, w, x, e i
	var y, z, A, g, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R i
	var T, U j
	_, _, _ = t, K, N
	d = 0
	h = m.G0
	b = h - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = 0
	c = Fn16244(m, b+12, l0, 24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		e = d
		goto a
	}
d:
	f = Fn16246(m, c, b+160, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+o)), 16, 1))))
	if q&5 != 0 {
		goto e
	}
	Fn15182(m, l1, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
e:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9686584
	E = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = E
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, v(u(c))+44))
	H = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	K = Fn8423(m, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = Fn8075(m, c+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < P {
		goto g
	}
	Q = *I(p.Add(a, v(u(b))+160))
	R = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, Q, R&2147483647)
	a = m.M
g:
	m.G0 = b + 176
	return
a:
	y = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if -1 < base.I32_extend8_s(e) {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	Fn9018(m, z, A&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
c:
	return
b:
	s = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn15197(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		e = d
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	e = x
	goto a
}
func Fn28742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, n, o, b, h, D, c, E, F, d, q, G, r, J, K i
	var s, j, t, w, L, N, O, P, Q, e, x, y, f, k, z, A i
	var R, S, T, U, V, C i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = g - l
	if u(n) < 4 {
		f = g
		goto a
	}
	o = g
	b = l
	h = n
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = D + b
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	d = E | F<<16
	if d != 0 {
		goto d
	}
	*I(p.Add(a, u(l1))) = b + 4
	return 1
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if k == 0 {
		C = f
		goto e
	}
	z = f - k
	if z == 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	base.MemoryCopy(m, A, A+k, z)
f:
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l2))) = R - S
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l1))) = T - U
	*I(p.Add(a, u(l4))) = 0
	V = *I(p.Add(a, u(l2)))
	C = V
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = C
	return 0
b:
	f = e
	goto a
d:
	q = d + 4
	if u(h) < u(q) {
		f = o
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if G == 0 {
		goto g
	}
	r = h + -4
	if r == 0 {
		goto h
	}
	base.MemoryCopy(m, c, c+4, r)
h:
	J = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = J + d
	K = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = K + -4
i:
	if d == 16777215 {
		goto j
	}
	*I(p.Add(a, u(l3))) = 0
	return 1
g:
	*I(p.Add(a, u(l1))) = q + b
	goto i
j:
	*I(p.Add(a, u(l3))) = 4
	s = *I(p.Add(a, u(l2)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if j == 0 {
		e = s
		goto k
	}
	t = s - j
	if t == 0 {
		goto l
	}
	w = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, w, w+j, t)
l:
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l2))) = L - N
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l1))) = O - P
	*I(p.Add(a, u(l4))) = 0
	Q = *I(p.Add(a, u(l2)))
	e = Q
k:
	x = *I(p.Add(a, u(l1)))
	y = e - x
	if 3 < u(y) {
		o = e
		b = x
		h = y
		goto c
	}
	goto b
	goto b
}
func Fn28808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, c, n, d, o, q, r, e, s, j, t, w, x, y, k i
	var U, V, W, f, z, A, C, D, X, E, F, Y, G, J, K, L i
	var N, O, P, Q, l, Z, aa, ab, ac, R, ad, S, ae, af, ag, ah i
	var T, ai, aj i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if b != 0 {
		goto c
	}
	c = 4
d:
	n = *I(p.Add(a, v(u(l0))+8))
	if b != 0 {
		goto e
	}
	d = 4
f:
	o = n * d
	q = i(*B(p.Add(a, v(u(l0))+20)))
	if q != 0 {
		goto g
	}
	r = o
h:
	if b != 0 {
		goto i
	}
	e = 3
j:
	s = e * l2
	j = g + c + r + s
	if q == 0 {
		goto k
	}
	G = e
	J = 0
	K = g
	L = j
	N = c
	O = n
l:
	P = L - l3
	Q = j + e
	l = K + N + J + O*G - Q
	if l == 0 {
		goto m
	}
	base.MemoryCopy(m, l4+P, Q, l)
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aa = Fn28201(m, Z, l1, P, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+8))
	R = ac + -1
	ad = *I(p.Add(a, u(l0)))
	S = l4 + (ad - l3)
	ae = i(*B(p.Add(a, v(u(l0))+21)))
	if ae != 1 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = R
o:
	af = *I(p.Add(a, v(u(l1))+24))
	ag = *I(p.Add(a, u(l0)))
	ah = i(*B(p.Add(a, v(u(l0))+21)))
	if ah != 0 {
		goto p
	}
	T = 2
q:
	ai = Fn28201(m, af, l1, ag-l3, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return ai
c:
	c = 8
	goto d
e:
	d = 6
	goto f
g:
	r = 0
	goto h
i:
	e = 5
	goto j
b:
	return 1
k:
	t = d * l2
	w = g + t + c
	x = w - l3
	if b != 0 {
		goto r
	}
	y = -4
s:
	k = s + y - t + o
	if k == 0 {
		goto t
	}
	base.MemoryCopy(m, l4+x, w+d, k)
t:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	V = Fn28201(m, U, l1, x, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	f = i(*B(p.Add(a, v(u(l0))+21)))
	if f != 0 {
		goto u
	}
	z = 3
v:
	if f != 0 {
		goto w
	}
	A = 4
x:
	if f != 0 {
		goto y
	}
	C = 4
z:
	D = *I(p.Add(a, v(u(l0))+8))
	X = i(*B(p.Add(a, v(u(l0))+20)))
	if X != 0 {
		goto A
	}
	E = C * D
B:
	if f != 0 {
		goto C
	}
	F = -4
D:
	Y = *I(p.Add(a, u(l0)))
	G = z
	J = E
	K = Y
	L = j + F
	N = A
	O = D
	goto l
r:
	y = -6
	goto s
a:
	return 0
u:
	z = 5
	goto v
w:
	A = 8
	goto x
y:
	C = 6
	goto z
A:
	E = 0
	goto B
C:
	F = -6
	goto D
n:
	*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))) = h(R)
	goto o
p:
	T = 4
	goto q
}
func Fn29279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, w, c, g, h, x, k, y, z, l, A, C, D, E, F, n i
	var e, G, H, o, q, r, K, L, N, O, P, Q, s, R, S, T i
	var U, t, d i
	var V, W j
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 896, 4)))
	if g != 0 {
		k = g
		goto g
	}
	h = Fn28607(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+896)) = h
	k = h
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 452, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	switch A + -1 {
	case 0:
		goto h
	case 1:
		q = f
		goto e
	default:
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
i:
	d = 0
b:
	m.G0 = c + 32
	return d
a:
	return 0
d:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	d = t
	goto b
e:
	r = *I(p.Add(a, v(u(l1))+620))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K == 0 {
		goto j
	}
	Fn29275(m, c, q, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, l0, c, 20, c+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 1 {
		d = 1
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if Q <= -1 {
		goto d
	}
	goto c
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if C != 0 {
		o = f
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+12))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l0, c+24, c+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		d = 1
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if n <= -1 {
		goto d
	}
	if n == 21 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 2012
	goto i
f:
	*I(p.Add(a, v(u(l))+108)) = 2
	q = o
	goto e
k:
	e = *I(p.Add(a, v(u(c))+24))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, v(u(l1))+858)) = V
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	H = 0
	*B(p.Add(a, v(u(l1))+878)) = b(H)
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+866)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+874)), 0, 4))) = G
	o = e
	goto f
j:
	s = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, l0, s, s, c+28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 1 {
		d = 1
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if U <= -1 {
		goto d
	}
	goto c
	goto c
}
func Fn30896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, s, Q, t, R, S, T, U, f, w i
	var V, W, X, x, y, e, Y, z, A, C, E, Z, aa, ab, ac, ad i
	var g, ae, af, ag, ah, ai, h i
	var aj, ak, al, am, an, ao, ap, aq j
	var F, ar, G, H, as, K, at, au, L, N, av, O, aw, P d
	_ = Y
	k = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	l = 16
	n = 24
	o = l3 + k*n
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ak
	c = l3 + k*56
	q = 72
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8))) = aq
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	s = Fn30960(m, l0)
	a = m.M
	Q = base.B2i32(s == 2)
	if s == 2 {
		f = 0
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
		S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
		T = Fn30920(m, l5)
		a = m.M
		U = Fn29558(m, R, S, T)
		a = m.M
		f = U
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	X = Fn30921(m, l5)
	a = m.M
	x = Fn29558(m, V, W, X)
	a = m.M
	if r == 1 {
		y = f
	} else {
		y = x
	}
	e = y * r
	Y = base.B2i32(e == 1)
	if e == 1 {
		z = 2
	} else {
		z = 1
	}
	if e != 0 {
		A = z
	} else {
		A = 4
	}
	*I(p.Add(a, v(u(l2))+104)) = A
	if e == 1 {
		C = 1
	} else {
		C = 2
	}
	if e != 0 {
		E = C
	} else {
		E = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = E
	if Q|base.B2i32(f != 0) != 0 {
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ad
	} else {
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Z != 0 {
		} else {
			aa = *I(p.Add(a, v(u(l0))+12))
			Fn30936(m, l0, aa, l0+16)
			a = m.M
			ab = 1
			*B(p.Add(a, v(u(l0))+32)) = b(ab)
		}
		ac = *I(p.Add(a, v(u(l0))+16))
		g = ac
	}
	F = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	G = base.F64_sub(F, ar)
	H = *D(p.Add(a, v(u(l2))+16))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	K = base.F64_sub(H, as)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(G, G), base.F64_mul(K, K))
	if x != 0 {
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ai
		L = F
		N = H
	} else {
		ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ae != 0 {
		} else {
			af = *I(p.Add(a, v(u(l1))+12))
			Fn30937(m, l1, af, l1+16)
			a = m.M
			ag = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ag)
		}
		ah = *I(p.Add(a, v(u(l1))+16))
		at = *D(p.Add(a, v(u(l2))+16))
		au = *D(p.Add(a, v(u(l2))+8))
		h = ah + -24
		L = au
		N = at
	}
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	O = base.F64_sub(L, av)
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	P = base.F64_sub(N, aw)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 8))) = base.F64_add(base.F64_mul(O, O), base.F64_mul(P, P))
	return
}
func Fn31563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843264
	*I(p.Add(a, v(u(b))+8)) = 10843180
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn31613(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31614(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn31615(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+40))
	Fn31616(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30458(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30458(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	P = *I(p.Add(a, v(u(l0))+32))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn31617(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn32018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843264
	*I(p.Add(a, v(u(b))+8)) = 10843180
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn32065(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31614(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn31615(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+40))
	Fn32066(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30458(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30458(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	P = *I(p.Add(a, v(u(l0))+32))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn32067(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn32509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843264
	*I(p.Add(a, v(u(b))+8)) = 10843180
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn32556(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31614(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn31615(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+40))
	Fn32557(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30458(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30458(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	P = *I(p.Add(a, v(u(l0))+32))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn32558(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn32655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843264
	*I(p.Add(a, v(u(b))+8)) = 10843180
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn32702(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31614(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn31615(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+40))
	Fn32703(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30458(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30458(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	P = *I(p.Add(a, v(u(l0))+32))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn32704(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn32945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, n, o, c, q, r, s, Q, t, R, S, T, U, f, w i
	var V, W, X, x, y, e, Y, z, A, C, E, Z, aa, ab, ac, ad i
	var g, ae, af, ag, ah, ai, h i
	var aj, ak, al, am, an, ao, ap, aq j
	var F, ar, G, H, as, K, at, au, L, N, av, O, aw, P d
	_ = Y
	k = Fn29606(m, l3+80, l3+136)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = 5
	l = 16
	n = 24
	o = l3 + k*n
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+l)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(o+l)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = ak
	c = l3 + k*56
	q = 72
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+80)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+136)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+144)), 0, 8))) = aq
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	s = Fn32994(m, l0)
	a = m.M
	Q = base.B2i32(s == 2)
	if s == 2 {
		f = 0
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
		S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
		T = Fn32970(m, l5)
		a = m.M
		U = Fn30039(m, l5, R, S, T)
		a = m.M
		f = U
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	X = Fn32971(m, l5)
	a = m.M
	x = Fn30039(m, l5, V, W, X)
	a = m.M
	if r == 1 {
		y = f
	} else {
		y = x
	}
	e = y * r
	Y = base.B2i32(e == 1)
	if e == 1 {
		z = 2
	} else {
		z = 1
	}
	if e != 0 {
		A = z
	} else {
		A = 4
	}
	*I(p.Add(a, v(u(l2))+104)) = A
	if e == 1 {
		C = 1
	} else {
		C = 2
	}
	if e != 0 {
		E = C
	} else {
		E = 4
	}
	*I(p.Add(a, v(u(l2))+40)) = E
	if Q|base.B2i32(f != 0) != 0 {
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		g = ad
	} else {
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
		if Z != 0 {
		} else {
			aa = *I(p.Add(a, v(u(l0))+12))
			Fn32984(m, l0, aa, l0+16)
			a = m.M
			ab = 1
			*B(p.Add(a, v(u(l0))+32)) = b(ab)
		}
		ac = *I(p.Add(a, v(u(l0))+16))
		g = ac
	}
	F = *D(p.Add(a, v(u(l2))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	G = base.F64_sub(F, ar)
	H = *D(p.Add(a, v(u(l2))+16))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	K = base.F64_sub(H, as)
	*D(p.Add(a, v(u(l2))+88)) = base.F64_add(base.F64_mul(G, G), base.F64_mul(K, K))
	if x != 0 {
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		h = ai
		L = F
		N = H
	} else {
		ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
		if ae != 0 {
		} else {
			af = *I(p.Add(a, v(u(l1))+12))
			Fn32985(m, l1, af, l1+16)
			a = m.M
			ag = 1
			*B(p.Add(a, v(u(l1))+32)) = b(ag)
		}
		ah = *I(p.Add(a, v(u(l1))+16))
		at = *D(p.Add(a, v(u(l2))+16))
		au = *D(p.Add(a, v(u(l2))+8))
		h = ah + -24
		L = au
		N = at
	}
	av = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	O = base.F64_sub(L, av)
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	P = base.F64_sub(N, aw)
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 8))) = base.F64_add(base.F64_mul(O, O), base.F64_mul(P, P))
	return
}
func Fn33501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843528
	*I(p.Add(a, v(u(b))+8)) = 10843444
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn33548(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33549(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn33550(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+60))
	Fn33551(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30511(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30511(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+48))
	P = *I(p.Add(a, v(u(l0))+52))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn33552(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn33968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843528
	*I(p.Add(a, v(u(b))+8)) = 10843444
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn34015(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33549(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn33550(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+60))
	Fn34016(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30511(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30511(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+48))
	P = *I(p.Add(a, v(u(l0))+52))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn34017(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn34493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843528
	*I(p.Add(a, v(u(b))+8)) = 10843444
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn34540(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33549(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn33550(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+60))
	Fn34541(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30511(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30511(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+48))
	P = *I(p.Add(a, v(u(l0))+52))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn34542(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn34639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, d, K, L, g, N, O, P, Q i
	var R, S, T, U, V, W, X, Y i
	var Z j
	_, _ = V, X
	h = m.G0
	b = h - 32
	m.G0 = b
	e = l1 + l3*104
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4)))
	if k != 0 {
		goto b
	}
	c = e + 40
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 1))))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(c)))
	switch o + -2 {
	case 0, 2:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10843528
	*I(p.Add(a, v(u(b))+8)) = 10843444
	q = 0
	*I(p.Add(a, v(u(b))+20)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	f = Fn34686(m, l0, b+8, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33549(m, b+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(A) < 4 {
		goto c
	}
	Fn33550(m, l4, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+60))
	Fn34687(m, l0, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = G + 1
c:
	X = Fn30511(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
a:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn30511(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	g = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(g)>>2)&1073741820)), 0, 4)))
	O = *I(p.Add(a, v(u(l0))+48))
	P = *I(p.Add(a, v(u(l0))+52))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn34688(m, H, l4, b+8, d, l1, N+g&15*248+l3*104+40, f, O, P, Q, R, l6, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn34706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, z, A, k, b, C, E, g, F, G, H, K, l, n, L i
	var N, O, P, o, q, Q, R, S, T, e, U, V, r, W, s, c i
	var t, X, Y i
	var h, w, Z d
	var aa, f j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	h = *D(p.Add(a, v(u(l2))+48))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	k = l1 * 80
	b = A + k
	aa = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aa
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = f
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+48)) = f
	*J(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+24)) = base.F64_abs(h)
	if y != 0 {
		goto b
	}
	w = h
c:
	*D(p.Add(a, v(u(b))+16)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = x
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	g = E + k
	F = *I(p.Add(a, u(l2)))
	switch F {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	r = g + 32
	W = m.G0
	s = 16
	c = W - s
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	Fn33815(m, c+12)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = r
	Fn33816(m, c+8)
	a = m.M
	m.G0 = c + s
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(Z, d(0)) == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = X + 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = l1
h:
	return
b:
	w = base.F64_neg(h)
	goto c
a:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn33795(m, e, g+32, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	goto g
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = *I(p.Add(a, v(u(l2))+4))
	T = Fn33797(m, R, S)
	a = m.M
	e = T
	goto a
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	P = *I(p.Add(a, v(u(l2))+4))
	o = O + P*44
	q = *I(p.Add(a, v(u(l2))+8))
	if -1 < q {
		goto j
	}
	e = o + 4
	goto a
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = *I(p.Add(a, v(u(l2))+4))
	l = H + K*44
	n = *I(p.Add(a, v(u(l2))+8))
	if !(-1 < n) {
		e = l + 4
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	e = L + n*24
	goto a
j:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	e = Q + q*24
	goto a
i:
	return
}
func Fn35022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, e, g, f, q, h, k, x, y, l, r, z, n, b, A, B i
	var C, D, E, d, F, s, t, G, o, c, H, K, L, N, O, P i
	var Q i
	var R j
	_, _ = L, P
	w = m.G0
	e = w - 32
	m.G0 = e
	g = l0 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	h = f - q
	k = base.I32_div_s(h, i(20))
	if u(l1) <= u(k) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = base.I32_div_s(x-f, i(20))
	l = l1 - k
	if u(y) < u(l) {
		goto d
	}
	r = 20
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	n = l1*r - h
	b = f
e:
	if n == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = z
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 10842864
	n = n + -20
	b = b + 20
	goto e
b:
	m.G0 = e + 32
	return
g:
	P = Fn34812(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
c:
	if u(k) <= u(l1) {
		goto b
	}
	Fn32344(m, g, q+l1*20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	A = Fn34809(m, g, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, v(u(l0))+4))
	E = base.I32_div_s(C-D, i(20))
	d = Fn34810(m, e+12, A, E, l0+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = 20
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	o = l1*t - h
	c = s
h:
	if o == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = G
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 10842864
	o = o + -20
	c = c + 20
	goto h
f:
	*I(p.Add(a, v(u(l0))+8)) = f + l*r
	goto b
a:
	return
i:
	*I(p.Add(a, v(u(d))+8)) = s + l*t
	Fn34811(m, g, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto g
	}
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	L = Fn34812(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn35036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, e, g, f, q, h, k, x, y, l, r, z, n, b, A, B i
	var C, D, E, d, F, s, t, G, o, c, H, K, L, N, O, P i
	var Q i
	var R j
	_, _ = L, P
	w = m.G0
	e = w - 32
	m.G0 = e
	g = l0 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	h = f - q
	k = base.I32_div_s(h, i(20))
	if u(l1) <= u(k) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = base.I32_div_s(x-f, i(20))
	l = l1 - k
	if u(y) < u(l) {
		goto d
	}
	r = 20
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	n = l1*r - h
	b = f
e:
	if n == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = z
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	*I(p.Add(a, u(b))) = 10843052
	n = n + -20
	b = b + 20
	goto e
b:
	m.G0 = e + 32
	return
g:
	P = Fn34822(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
c:
	if u(k) <= u(l1) {
		goto b
	}
	Fn34332(m, g, q+l1*20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	A = Fn34819(m, g, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, v(u(l0))+4))
	E = base.I32_div_s(C-D, i(20))
	d = Fn34820(m, e+12, A, E, l0+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = 20
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	o = l1*t - h
	c = s
h:
	if o == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = G
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 10843052
	o = o + -20
	c = c + 20
	goto h
f:
	*I(p.Add(a, v(u(l0))+8)) = f + l*r
	goto b
a:
	return
i:
	*I(p.Add(a, v(u(d))+8)) = s + l*t
	Fn34821(m, g, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto g
	}
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	L = Fn34822(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn36539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, q, b, f, g, r, c, s, t, h, w, d, x, y, z, A i
	var B, C, l, D, E, n, F, G, H, K, L, N, O, P i
	var o, Q, R j
	_, _, _, _ = y, B, K, O
	e = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843676
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	o = 0
	*J(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	*J(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 10843264
	*I(p.Add(a, v(u(l0))+4)) = 10843180
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = f
	g = Fn36599(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	c = 0
f:
	if u(g) <= u(c) {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 10843264
	*I(p.Add(a, v(u(b))+24)) = 10843180
	s = 0
	*I(p.Add(a, v(u(b))+36)) = s
	t = *I(p.Add(a, k[14]))
	*I(p.Add(a, v(u(b))+40)) = t
	h = Fn36599(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(h) < 4 {
		goto h
	}
	d = 0
i:
	if u(d) < u(h) {
		goto j
	}
	Fn34748(m, l0, b+44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn30458(m, b+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = c + 1
	goto f
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn30680(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
c:
	return
a:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn30458(m, b+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
h:
	n = Fn9036(m, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9706668
	Fn9040(m, n, 9706680, 3542)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	l = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706668
	Fn9040(m, l, 9706680, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto d
g:
	m.G0 = b + 48
	return
j:
	Fn36537(m, b, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn34728(m, b+28, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = d + 1
	goto i
	goto c
}
func Fn36548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, q, b, f, g, r, c, s, t, h, w, d, x, y, z, A i
	var B, C, l, D, E, n, F, G, H, K, L, N, O, P i
	var o, Q, R j
	_, _, _, _ = y, B, K, O
	e = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843832
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
	o = 0
	*J(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = e
	*J(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 10843528
	*I(p.Add(a, v(u(l0))+4)) = 10843444
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(l0))+20)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = f
	g = Fn36606(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	c = 0
f:
	if u(g) <= u(c) {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 10843528
	*I(p.Add(a, v(u(b))+24)) = 10843444
	s = 0
	*I(p.Add(a, v(u(b))+36)) = s
	t = *I(p.Add(a, k[14]))
	*I(p.Add(a, v(u(b))+40)) = t
	h = Fn36606(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(h) < 4 {
		goto h
	}
	d = 0
i:
	if u(d) < u(h) {
		goto j
	}
	Fn34758(m, l0, b+44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn30511(m, b+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = c + 1
	goto f
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn30684(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
c:
	return
a:
	H = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn30511(m, b+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
h:
	n = Fn9036(m, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9706668
	Fn9040(m, n, 9706680, 3542)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	l = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9706668
	Fn9040(m, l, 9706680, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto d
g:
	m.G0 = b + 48
	return
j:
	Fn36546(m, b, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn34734(m, b+28, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = d + 1
	goto i
	goto c
}
func Fn38040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var z, A, h, c, C, E, e, F, G, H, J, K, L, N, O, P i
	var Q, R, S, T, U, V, W, X, Y, j, Z, aa, ab, ac, ad, ae i
	var af, ag, k, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, l, aO, n, o, aP, f, aQ, aR, q, r, aS, aT i
	var aU, aV, s, aW, t, w, aX, g, aY, aZ, x, a0, y, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	h = 20
	c = z + A*h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	E = *I(p.Add(a, v(u(l2))+40))
	e = C + E*h
	F = *I(p.Add(a, v(u(l2))+88))
	switch F {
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
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if aG != 70 {
		goto i
	}
	aH = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aH)
j:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 44, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM != 2 {
		r = 1
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	n = aO + -24
	o = 0
	aP = m.G0
	f = aP - 16
	m.G0 = f
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bc
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(f))) = bd
	aQ = Fn29370(m, f+8, f)
	a = m.M
	if aQ == o {
		q = o
		goto l
	}
	aR = Fn29440(m, l, n)
	a = m.M
	q = aR
l:
	m.G0 = f + 16
	r = q ^ 1
k:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 44, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 2 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = aW + -24
	w = 0
	aX = m.G0
	g = aX - 16
	m.G0 = g
	be = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = be
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, u(g))) = bf
	aY = Fn29370(m, g+8, g)
	a = m.M
	if aY == w {
		x = w
		goto m
	}
	aZ = Fn29440(m, s, t)
	a = m.M
	x = aZ
m:
	m.G0 = g + 16
	if r&x != 1 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(l1))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 2, 1))))
	if y == 70 {
		goto n
	}
	if y != 48 {
		goto o
	}
n:
	a1 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a1)
p:
	if l7 == 0 {
		goto c
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	a5 = Fn29384(m, l5, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		goto c
	}
	a7 = *I(p.Add(a, v(u(l1))+12))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 5, 1))))
	if a8 != 70 {
		goto q
	}
	a9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a9)
r:
	goto c
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 44, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 2 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 2, 1))))
	if k == 70 {
		goto s
	}
	if k != 48 {
		goto t
	}
s:
	ah = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ah)
u:
	ak = Fn29383(m, l5, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		goto v
	}
	am = *I(p.Add(a, v(u(l1))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 3, 1))))
	if an != 70 {
		goto w
	}
	ao = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ao)
d:
	if l7 == 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ax = Fn29384(m, l5, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l1))+12))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 5, 1))))
	if aA != 70 {
		goto x
	}
	aB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aB)
y:
	return
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 2 {
		goto a
	}
	L = Fn29383(m, l5, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto z
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 3, 1))))
	if P != 70 {
		goto A
	}
	Q = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Q)
e:
	Y = *I(p.Add(a, v(u(l1))+12))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 1))))
	if j == 70 {
		goto B
	}
	if j != 48 {
		goto C
	}
B:
	Z = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Z)
D:
	goto c
b:
	return
z:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if U != 70 {
		goto E
	}
	V = 1
	*B(p.Add(a, v(u(l1))+9)) = b(V)
F:
	goto e
A:
	R = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((R+-58)&255) {
		goto G
	}
	S = 48
	*B(p.Add(a, v(u(l1))+3)) = b(S)
G:
	goto e
E:
	W = i(*B(p.Add(a, u(l1))))
	if 245 < u((W+-58)&255) {
		goto H
	}
	X = 48
	*B(p.Add(a, u(l1))) = b(X)
H:
	goto F
C:
	aa = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aa+-58)&255) {
		goto I
	}
	ab = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ab)
I:
	goto D
t:
	ai = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((ai+-58)&255) {
		goto J
	}
	aj = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aj)
J:
	goto u
v:
	ar = *I(p.Add(a, v(u(l1))+12))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if as != 70 {
		goto K
	}
	at = 1
	*B(p.Add(a, v(u(l1))+9)) = b(at)
L:
	goto d
w:
	ap = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ap+-58)&255) {
		goto M
	}
	aq = 48
	*B(p.Add(a, v(u(l1))+3)) = b(aq)
M:
	goto d
K:
	au = i(*B(p.Add(a, u(l1))))
	if 245 < u((au+-58)&255) {
		goto N
	}
	av = 48
	*B(p.Add(a, u(l1))) = b(av)
N:
	goto L
x:
	aC = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((aC+-58)&255) {
		goto O
	}
	aD = 48
	*B(p.Add(a, v(u(l1))+5)) = b(aD)
O:
	goto y
i:
	aI = i(*B(p.Add(a, u(l1))))
	if 245 < u((aI+-58)&255) {
		goto P
	}
	aJ = 48
	*B(p.Add(a, u(l1))) = b(aJ)
P:
	goto j
o:
	a2 = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((a2+-58)&255) {
		goto Q
	}
	a3 = 49
	*B(p.Add(a, v(u(l1))+2)) = b(a3)
Q:
	goto p
q:
	ba = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((ba+-58)&255) {
		goto R
	}
	bb = 48
	*B(p.Add(a, v(u(l1))+5)) = b(bb)
R:
	goto r
}
func Fn38043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var z, A, h, c, C, E, e, F, G, H, J, K, L, N, O, P i
	var Q, R, S, T, U, V, W, X, Y, j, Z, aa, ab, ac, ad, ae i
	var af, ag, k, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, l, aO, n, o, aP, f, aQ, aR, q, r, aS, aT i
	var aU, aV, s, aW, t, w, aX, g, aY, aZ, x, a0, y, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	h = 20
	c = z + A*h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	e = C + E*h
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	switch F {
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
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	aE = *I(p.Add(a, v(u(l2))+88))
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if aG != 70 {
		goto i
	}
	aH = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aH)
j:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 44, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM != 2 {
		r = 1
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	n = aO + -24
	o = 0
	aP = m.G0
	f = aP - 16
	m.G0 = f
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bc
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(f))) = bd
	aQ = Fn29370(m, f+8, f)
	a = m.M
	if aQ == o {
		q = o
		goto l
	}
	aR = Fn29440(m, l, n)
	a = m.M
	q = aR
l:
	m.G0 = f + 16
	r = q ^ 1
k:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 44, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 2 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = aW + -24
	w = 0
	aX = m.G0
	g = aX - 16
	m.G0 = g
	be = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = be
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, u(g))) = bf
	aY = Fn29370(m, g+8, g)
	a = m.M
	if aY == w {
		x = w
		goto m
	}
	aZ = Fn29440(m, s, t)
	a = m.M
	x = aZ
m:
	m.G0 = g + 16
	if r&x != 1 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(l1))+12))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 6, 1))))
	if y == 70 {
		goto n
	}
	if y != 48 {
		goto o
	}
n:
	a1 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a1)
p:
	if l7 == 0 {
		goto c
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	a5 = Fn29384(m, l5, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		goto c
	}
	a7 = *I(p.Add(a, v(u(l1))+12))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 7, 1))))
	if a8 != 70 {
		goto q
	}
	a9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a9)
r:
	goto c
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 44, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 2 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 6, 1))))
	if k == 70 {
		goto s
	}
	if k != 48 {
		goto t
	}
s:
	ah = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ah)
u:
	ak = Fn29383(m, l5, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		goto v
	}
	am = *I(p.Add(a, v(u(l1))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 1, 1))))
	if an != 70 {
		goto w
	}
	ao = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ao)
d:
	if l7 == 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ax = Fn29384(m, l5, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l1))+12))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 7, 1))))
	if aA != 70 {
		goto x
	}
	aB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aB)
y:
	return
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 2 {
		goto a
	}
	L = Fn29383(m, l5, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto z
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 1, 1))))
	if P != 70 {
		goto A
	}
	Q = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Q)
e:
	Y = *I(p.Add(a, v(u(l1))+12))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 6, 1))))
	if j == 70 {
		goto B
	}
	if j != 48 {
		goto C
	}
B:
	Z = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Z)
D:
	goto c
b:
	return
z:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if U != 70 {
		goto E
	}
	V = 1
	*B(p.Add(a, v(u(l1))+9)) = b(V)
F:
	goto e
A:
	R = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((R+-58)&255) {
		goto G
	}
	S = 48
	*B(p.Add(a, v(u(l1))+1)) = b(S)
G:
	goto e
E:
	W = i(*B(p.Add(a, u(l1))))
	if 245 < u((W+-58)&255) {
		goto H
	}
	X = 48
	*B(p.Add(a, u(l1))) = b(X)
H:
	goto F
C:
	aa = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aa+-58)&255) {
		goto I
	}
	ab = 49
	*B(p.Add(a, v(u(l1))+6)) = b(ab)
I:
	goto D
t:
	ai = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((ai+-58)&255) {
		goto J
	}
	aj = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aj)
J:
	goto u
v:
	ar = *I(p.Add(a, v(u(l1))+12))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if as != 70 {
		goto K
	}
	at = 1
	*B(p.Add(a, v(u(l1))+9)) = b(at)
L:
	goto d
w:
	ap = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((ap+-58)&255) {
		goto M
	}
	aq = 48
	*B(p.Add(a, v(u(l1))+1)) = b(aq)
M:
	goto d
K:
	au = i(*B(p.Add(a, u(l1))))
	if 245 < u((au+-58)&255) {
		goto N
	}
	av = 48
	*B(p.Add(a, u(l1))) = b(av)
N:
	goto L
x:
	aC = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((aC+-58)&255) {
		goto O
	}
	aD = 48
	*B(p.Add(a, v(u(l1))+7)) = b(aD)
O:
	goto y
i:
	aI = i(*B(p.Add(a, u(l1))))
	if 245 < u((aI+-58)&255) {
		goto P
	}
	aJ = 48
	*B(p.Add(a, u(l1))) = b(aJ)
P:
	goto j
o:
	a2 = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((a2+-58)&255) {
		goto Q
	}
	a3 = 49
	*B(p.Add(a, v(u(l1))+6)) = b(a3)
Q:
	goto p
q:
	ba = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((ba+-58)&255) {
		goto R
	}
	bb = 48
	*B(p.Add(a, v(u(l1))+7)) = b(bb)
R:
	goto r
}
func Fn38352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var s, t, g, c, w, x, d, y, z, A, C, D, E, F, G, H i
	var J, K, L, N, O, P, Q, R, S, h, T, U, V, W, X, Y i
	var Z, aa, j, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, k, e, l, aL, n, aM, aN, aO, aP i
	var aQ, aR, aS, o, f, q, aT, aU, r, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5 i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	g = 20
	c = s + t*g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	x = *I(p.Add(a, v(u(l2))+40))
	d = w + x*g
	y = *I(p.Add(a, v(u(l2))+88))
	switch y {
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
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if aA != 70 {
		goto i
	}
	aB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aB)
j:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 44, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 2 {
		n = 1
		goto k
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aK = m.G0
	k = 32
	e = aK - k
	m.G0 = e
	l = e + 16
	Fn29839(m, aI, l)
	a = m.M
	Fn29839(m, aJ+-24, e)
	a = m.M
	aL = Fn29840(m, l, e)
	a = m.M
	m.G0 = e + k
	n = aL ^ 1
k:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 44, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 2 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aS = m.G0
	o = 32
	f = aS - o
	m.G0 = f
	q = f + 16
	Fn29839(m, aQ, q)
	a = m.M
	Fn29839(m, aR+-24, f)
	a = m.M
	aT = Fn29840(m, q, f)
	a = m.M
	m.G0 = f + o
	if n&aT != 1 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 2, 1))))
	if r == 70 {
		goto l
	}
	if r != 48 {
		goto m
	}
l:
	aV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aV)
n:
	if l7 == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aZ = Fn29337(m, l5, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		goto c
	}
	a1 = *I(p.Add(a, v(u(l1))+12))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 5, 1))))
	if a2 != 70 {
		goto o
	}
	a3 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a3)
p:
	goto c
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 44, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 2 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	if j == 70 {
		goto q
	}
	if j != 48 {
		goto r
	}
q:
	ab = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ab)
s:
	ae = Fn29336(m, l5, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto t
	}
	ag = *I(p.Add(a, v(u(l1))+12))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 3, 1))))
	if ah != 70 {
		goto u
	}
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
d:
	if l7 == 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ar = Fn29337(m, l5, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l1))+12))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 5, 1))))
	if au != 70 {
		goto v
	}
	av = 1
	*B(p.Add(a, v(u(l1))+9)) = b(av)
w:
	return
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 2 {
		goto a
	}
	E = Fn29336(m, l5, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto x
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 3, 1))))
	if H != 70 {
		goto y
	}
	J = 1
	*B(p.Add(a, v(u(l1))+9)) = b(J)
e:
	S = *I(p.Add(a, v(u(l1))+12))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 1))))
	if h == 70 {
		goto z
	}
	if h != 48 {
		goto A
	}
z:
	T = 1
	*B(p.Add(a, v(u(l1))+9)) = b(T)
B:
	goto c
b:
	return
x:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if O != 70 {
		goto C
	}
	P = 1
	*B(p.Add(a, v(u(l1))+9)) = b(P)
D:
	goto e
y:
	K = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((K+-58)&255) {
		goto E
	}
	L = 48
	*B(p.Add(a, v(u(l1))+3)) = b(L)
E:
	goto e
C:
	Q = i(*B(p.Add(a, u(l1))))
	if 245 < u((Q+-58)&255) {
		goto F
	}
	R = 48
	*B(p.Add(a, u(l1))) = b(R)
F:
	goto D
A:
	U = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((U+-58)&255) {
		goto G
	}
	V = 49
	*B(p.Add(a, v(u(l1))+2)) = b(V)
G:
	goto B
r:
	ac = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((ac+-58)&255) {
		goto H
	}
	ad = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ad)
H:
	goto s
t:
	al = *I(p.Add(a, v(u(l1))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if am != 70 {
		goto I
	}
	an = 1
	*B(p.Add(a, v(u(l1))+9)) = b(an)
J:
	goto d
u:
	aj = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((aj+-58)&255) {
		goto K
	}
	ak = 48
	*B(p.Add(a, v(u(l1))+3)) = b(ak)
K:
	goto d
I:
	ao = i(*B(p.Add(a, u(l1))))
	if 245 < u((ao+-58)&255) {
		goto L
	}
	ap = 48
	*B(p.Add(a, u(l1))) = b(ap)
L:
	goto J
v:
	aw = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((aw+-58)&255) {
		goto M
	}
	ax = 48
	*B(p.Add(a, v(u(l1))+5)) = b(ax)
M:
	goto w
i:
	aC = i(*B(p.Add(a, u(l1))))
	if 245 < u((aC+-58)&255) {
		goto N
	}
	aD = 48
	*B(p.Add(a, u(l1))) = b(aD)
N:
	goto j
m:
	aW = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aW+-58)&255) {
		goto O
	}
	aX = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aX)
O:
	goto n
o:
	a4 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a4+-58)&255) {
		goto P
	}
	a5 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a5)
P:
	goto p
}
func Fn38353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var s, t, g, c, w, x, d, y, z, A, C, D, E, F, G, H i
	var J, K, L, N, O, P, Q, R, S, h, T, U, V, W, X, Y i
	var Z, aa, j, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, k, e, l, aL, n, aM, aN, aO, aP i
	var aQ, aR, aS, o, f, q, aT, aU, r, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5 i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	g = 20
	c = s + t*g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	d = w + x*g
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	switch y {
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
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
f:
	ay = *I(p.Add(a, v(u(l2))+88))
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if aA != 70 {
		goto i
	}
	aB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aB)
j:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 44, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 2 {
		n = 1
		goto k
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aK = m.G0
	k = 32
	e = aK - k
	m.G0 = e
	l = e + 16
	Fn29839(m, aI, l)
	a = m.M
	Fn29839(m, aJ+-24, e)
	a = m.M
	aL = Fn29840(m, l, e)
	a = m.M
	m.G0 = e + k
	n = aL ^ 1
k:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 44, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 2 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aS = m.G0
	o = 32
	f = aS - o
	m.G0 = f
	q = f + 16
	Fn29839(m, aQ, q)
	a = m.M
	Fn29839(m, aR+-24, f)
	a = m.M
	aT = Fn29840(m, q, f)
	a = m.M
	m.G0 = f + o
	if n&aT != 1 {
		goto a
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 6, 1))))
	if r == 70 {
		goto l
	}
	if r != 48 {
		goto m
	}
l:
	aV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aV)
n:
	if l7 == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aZ = Fn29337(m, l5, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		goto c
	}
	a1 = *I(p.Add(a, v(u(l1))+12))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 7, 1))))
	if a2 != 70 {
		goto o
	}
	a3 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a3)
p:
	goto c
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 44, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 2 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 6, 1))))
	if j == 70 {
		goto q
	}
	if j != 48 {
		goto r
	}
q:
	ab = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ab)
s:
	ae = Fn29336(m, l5, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto t
	}
	ag = *I(p.Add(a, v(u(l1))+12))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1, 1))))
	if ah != 70 {
		goto u
	}
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
d:
	if l7 == 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ar = Fn29337(m, l5, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l1))+12))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 7, 1))))
	if au != 70 {
		goto v
	}
	av = 1
	*B(p.Add(a, v(u(l1))+9)) = b(av)
w:
	return
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 2 {
		goto a
	}
	E = Fn29336(m, l5, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto x
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1, 1))))
	if H != 70 {
		goto y
	}
	J = 1
	*B(p.Add(a, v(u(l1))+9)) = b(J)
e:
	S = *I(p.Add(a, v(u(l1))+12))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 6, 1))))
	if h == 70 {
		goto z
	}
	if h != 48 {
		goto A
	}
z:
	T = 1
	*B(p.Add(a, v(u(l1))+9)) = b(T)
B:
	goto c
b:
	return
x:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if O != 70 {
		goto C
	}
	P = 1
	*B(p.Add(a, v(u(l1))+9)) = b(P)
D:
	goto e
y:
	K = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((K+-58)&255) {
		goto E
	}
	L = 48
	*B(p.Add(a, v(u(l1))+1)) = b(L)
E:
	goto e
C:
	Q = i(*B(p.Add(a, u(l1))))
	if 245 < u((Q+-58)&255) {
		goto F
	}
	R = 48
	*B(p.Add(a, u(l1))) = b(R)
F:
	goto D
A:
	U = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((U+-58)&255) {
		goto G
	}
	V = 49
	*B(p.Add(a, v(u(l1))+6)) = b(V)
G:
	goto B
r:
	ac = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((ac+-58)&255) {
		goto H
	}
	ad = 49
	*B(p.Add(a, v(u(l1))+6)) = b(ad)
H:
	goto s
t:
	al = *I(p.Add(a, v(u(l1))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if am != 70 {
		goto I
	}
	an = 1
	*B(p.Add(a, v(u(l1))+9)) = b(an)
J:
	goto d
u:
	aj = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((aj+-58)&255) {
		goto K
	}
	ak = 48
	*B(p.Add(a, v(u(l1))+1)) = b(ak)
K:
	goto d
I:
	ao = i(*B(p.Add(a, u(l1))))
	if 245 < u((ao+-58)&255) {
		goto L
	}
	ap = 48
	*B(p.Add(a, u(l1))) = b(ap)
L:
	goto J
v:
	aw = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((aw+-58)&255) {
		goto M
	}
	ax = 48
	*B(p.Add(a, v(u(l1))+7)) = b(ax)
M:
	goto w
i:
	aC = i(*B(p.Add(a, u(l1))))
	if 245 < u((aC+-58)&255) {
		goto N
	}
	aD = 48
	*B(p.Add(a, u(l1))) = b(aD)
N:
	goto j
m:
	aW = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aW+-58)&255) {
		goto O
	}
	aX = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aX)
O:
	goto n
o:
	a4 = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((a4+-58)&255) {
		goto P
	}
	a5 = 48
	*B(p.Add(a, v(u(l1))+7)) = b(a5)
P:
	goto p
}
func Fn39795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var k, a, f, l, n, o, q, g, r, s, h, d, t, w, x, y i
	var z, A, B, C, D, E, e i
	var F, G, H, c, K j
	_, _, _, _, _ = o, r, z, B, D
	k = m.G0
	a = k - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	f = Fn40028(m, l2+-24, l2+-48, l3, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = *I(p.Add(b, v(u(a))+64))
	G = *J(p.Add(b, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = G
	H = *J(p.Add(b, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = H
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	h = 10841320
	*I(p.Add(b, v(u(a))+40)) = h
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = h
	d = Fn40052(m, l0, l1, l2, l3, l4, l5, a+64, a+40, a+16)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40044(m, a+16, a+88, a+4)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	Fn40045(m, l0, a+4)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	D = Fn29799(m, a+4)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = d
b:
	m.G0 = a + 112
	return e
d:
	n = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return 0
e:
	B = Fn29799(m, a+64)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
	goto b
c:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn29799(m, a+4)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn39799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var k, a, f, l, n, o, q, g, r, s, h, d, t, w, x, y i
	var z, A, B, C, D, E, e i
	var F, G, H, c, K j
	_, _, _, _, _ = o, r, z, B, D
	k = m.G0
	a = k - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	f = Fn40028(m, l2+-24, l2+-48, l3, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = *I(p.Add(b, v(u(a))+64))
	G = *J(p.Add(b, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = G
	H = *J(p.Add(b, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = H
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	h = 10841320
	*I(p.Add(b, v(u(a))+40)) = h
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = h
	d = Fn40043(m, l0, l1, l2, l3, l4, l5, a+64, a+40, a+16)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40044(m, a+16, a+88, a+4)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	Fn40045(m, l0, a+4)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	D = Fn29799(m, a+4)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = d
b:
	m.G0 = a + 112
	return e
d:
	n = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return 0
e:
	B = Fn29799(m, a+64)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
	goto b
c:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn29799(m, a+4)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn39839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var k, a, f, l, n, o, q, g, r, s, h, d, t, w, x, y i
	var z, A, B, C, D, E, e i
	var F, G, H, c, K j
	_, _, _, _, _ = o, r, z, B, D
	k = m.G0
	a = k - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	f = Fn40028(m, l2+-24, l2+-48, l3, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = *I(p.Add(b, v(u(a))+64))
	G = *J(p.Add(b, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = G
	H = *J(p.Add(b, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = H
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	h = 10841320
	*I(p.Add(b, v(u(a))+40)) = h
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = h
	d = Fn40043(m, l0, l1, l2, l3, l4, l5, a+64, a+40, a+16)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40044(m, a+16, a+88, a+4)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	Fn40045(m, l0, a+4)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	D = Fn29799(m, a+4)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = d
b:
	m.G0 = a + 112
	return e
d:
	n = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return 0
e:
	B = Fn29799(m, a+64)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
	goto b
c:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn29799(m, a+4)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn39843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var k, a, f, l, n, o, q, g, r, s, h, d, t, w, x, y i
	var z, A, B, C, D, E, e i
	var F, G, H, c, K j
	_, _, _, _, _ = o, r, z, B, D
	k = m.G0
	a = k - 112
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = 10841320
	*I(p.Add(b, v(u(a))+72)) = 0
	*J(p.Add(b, v(u(a))+64)) = 0
	f = Fn40028(m, l2+-24, l2+-48, l3, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = *I(p.Add(b, v(u(a))+64))
	G = *J(p.Add(b, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+96)), 0, 8))) = G
	H = *J(p.Add(b, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = H
	r = Fn29799(m, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	h = 10841320
	*I(p.Add(b, v(u(a))+40)) = h
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = h
	d = Fn40052(m, l0, l1, l2, l3, l4, l5, a+64, a+40, a+16)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40044(m, a+16, a+88, a+4)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	Fn40045(m, l0, a+4)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	D = Fn29799(m, a+4)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = d
b:
	m.G0 = a + 112
	return e
d:
	n = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return 0
e:
	B = Fn29799(m, a+64)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
	goto b
c:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn29799(m, a+4)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn42065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, ag, ah, q, N, ai, T, U, aj, r i
	var O, ak, al, s, P, am, an, t, Q, ao, ap, w, R, aq, ar, x i
	var S, as i
	var c, at, au, av, y, z, aw, ax, ay, az, e, b, aA, A, B, aB d
	var aC, aD, aE, f, aF, C, E, aG, aH, aI, aJ, g, V, W, X, aK d
	var F, G, aL, aM, aN, aO, h, o, aP, H, I, aQ, aR, aS, aT, k d
	var aU, Y, l, aV, K, L, aW, aX, aY, aZ, n, a0 d
	Z = base.AtomicLoad32_8u(m, i(0), i(18372656))
	if Z&1 != 0 {
		goto h
	}
	aa = Fn8947(m, 18372656)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	if aa == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372648, 8))) = 4609753056924675352
	Fn8949(m, 18372656)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
h:
	ad = base.AtomicLoad32_8u(m, i(0), i(18372672))
	if ad&1 != 0 {
		goto i
	}
	ae = Fn8947(m, 18372672)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	if ae == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372664, 8))) = 4614256656552045848
	Fn8949(m, 18372672)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
i:
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, 0, 18372648, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(c), at)), d(1e-07)) != 0 {
		Y = d(0)
		l = c
		goto j
	}
	au = *D(p.Add(a, base.MemoryEA(m, 0, 18372664, 8)))
	ah = m.G0
	q = ah - 16
	m.G0 = q
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto k
	}
	if u(N) < 1045430272 {
		e = c
		goto a
	}
	av = Fn11985(m, c, d(0), 0)
	a = m.M
	e = av
a:
	m.G0 = q + 16
	b = c
	T = -21
l:
	U = T + 1
	if U == 0 {
		X = b
		goto m
	}
	aj = m.G0
	r = aj - 16
	m.G0 = r
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto n
	}
	if u(O) < 1044816030 {
		f = d(1)
		goto b
	}
	aA = Fn11982(m, b, d(0))
	a = m.M
	f = aA
b:
	m.G0 = r + 16
	al = m.G0
	s = al - 16
	m.G0 = s
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto o
	}
	if u(P) < 1045430272 {
		g = b
		goto c
	}
	aF = Fn11985(m, b, d(0), 0)
	a = m.M
	g = aF
c:
	m.G0 = s + 16
	V = base.F64_div(base.F64_sub(base.F64_add(b, g), base.F64_mul(au, e)), base.F64_add(f, d(1)))
	W = base.F64_sub(b, V)
	if base.F64_lt(base.F64_abs(V), d(1e-07)) == 0 {
		b = W
		T = U
		goto l
	}
	X = W
m:
	an = m.G0
	t = an - 16
	m.G0 = t
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto p
	}
	if u(Q) < 1044816030 {
		h = d(1)
		goto d
	}
	aK = Fn11982(m, c, d(0))
	a = m.M
	h = aK
d:
	m.G0 = t + 16
	o = base.F64_mul(X, d(0.5))
	ap = m.G0
	w = ap - 16
	m.G0 = w
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto q
	}
	if u(R) < 1044816030 {
		k = d(1)
		goto e
	}
	aP = Fn11982(m, o, d(0))
	a = m.M
	k = aP
e:
	m.G0 = w + 16
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Y = base.F64_div(base.F64_mul(aU, d(2.00276)), base.F64_add(base.F64_div(d(1), h), base.F64_div(d(1.11072), k)))
	l = o
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = Y
	ar = m.G0
	x = ar - 16
	m.G0 = x
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto r
	}
	if u(S) < 1045430272 {
		n = l
		goto f
	}
	aV = Fn11985(m, l, d(0), 0)
	a = m.M
	n = aV
f:
	m.G0 = x + 16
	a0 = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(base.F64_add(base.F64_mul(n, d(1.4142135623730951)), a0), d(0.49931))
	return
g:
	return
k:
	if !(u(N) < 2146435072) {
		e = base.F64_sub(c, c)
		goto a
	}
	ai = Fn11984(m, c, q)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(a, u(q)))
	switch ai & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	aw = Fn11985(m, z, y, 1)
	a = m.M
	e = aw
	goto a
u:
	az = Fn11982(m, z, y)
	a = m.M
	e = base.F64_neg(az)
	goto a
t:
	ay = Fn11985(m, z, y, 1)
	a = m.M
	e = base.F64_neg(ay)
	goto a
s:
	ax = Fn11982(m, z, y)
	a = m.M
	e = ax
	goto a
n:
	if !(u(O) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	ak = Fn11984(m, b, r)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	B = *D(p.Add(a, u(r)))
	switch ak & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	aB = Fn11982(m, B, A)
	a = m.M
	f = aB
	goto b
x:
	aE = Fn11985(m, B, A, 1)
	a = m.M
	f = aE
	goto b
w:
	aD = Fn11982(m, B, A)
	a = m.M
	f = base.F64_neg(aD)
	goto b
v:
	aC = Fn11985(m, B, A, 1)
	a = m.M
	f = base.F64_neg(aC)
	goto b
o:
	if !(u(P) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	am = Fn11984(m, b, s)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	E = *D(p.Add(a, u(s)))
	switch am & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	aG = Fn11985(m, E, C, 1)
	a = m.M
	g = aG
	goto c
A:
	aJ = Fn11982(m, E, C)
	a = m.M
	g = base.F64_neg(aJ)
	goto c
z:
	aI = Fn11985(m, E, C, 1)
	a = m.M
	g = base.F64_neg(aI)
	goto c
y:
	aH = Fn11982(m, E, C)
	a = m.M
	g = aH
	goto c
p:
	if !(u(Q) < 2146435072) {
		h = base.F64_sub(c, c)
		goto d
	}
	ao = Fn11984(m, c, t)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	G = *D(p.Add(a, u(t)))
	switch ao & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	aL = Fn11982(m, G, F)
	a = m.M
	h = aL
	goto d
D:
	aO = Fn11985(m, G, F, 1)
	a = m.M
	h = aO
	goto d
C:
	aN = Fn11982(m, G, F)
	a = m.M
	h = base.F64_neg(aN)
	goto d
B:
	aM = Fn11985(m, G, F, 1)
	a = m.M
	h = base.F64_neg(aM)
	goto d
q:
	if !(u(R) < 2146435072) {
		k = base.F64_sub(o, o)
		goto e
	}
	aq = Fn11984(m, o, w)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	I = *D(p.Add(a, u(w)))
	switch aq & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	aQ = Fn11982(m, I, H)
	a = m.M
	k = aQ
	goto e
G:
	aT = Fn11985(m, I, H, 1)
	a = m.M
	k = aT
	goto e
F:
	aS = Fn11982(m, I, H)
	a = m.M
	k = base.F64_neg(aS)
	goto e
E:
	aR = Fn11985(m, I, H, 1)
	a = m.M
	k = base.F64_neg(aR)
	goto e
r:
	if !(u(S) < 2146435072) {
		n = base.F64_sub(l, l)
		goto f
	}
	as = Fn11984(m, l, x)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	L = *D(p.Add(a, u(x)))
	switch as & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	aW = Fn11985(m, L, K, 1)
	a = m.M
	n = aW
	goto f
J:
	aZ = Fn11982(m, L, K)
	a = m.M
	n = base.F64_neg(aZ)
	goto f
I:
	aY = Fn11985(m, L, K, 1)
	a = m.M
	n = base.F64_neg(aY)
	goto f
H:
	aX = Fn11982(m, L, K)
	a = m.M
	n = aX
	goto f
}
func Fn42102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, f, L, N, O, P, Q, R, T, U, V, W, X, h, y i
	var Y, n, Z, aa, ab, ac, ad, ae, k, z, af, A i
	var ag, ah, ai, aj, ak j
	var l, al, o, q, am, an, ao, ap, c, B, g, aq, r, s, ar, as d
	var at, au, e, av, t, C, E, w, F, G, x, aw, ax, H d
	_, _ = ac, ad
	K = m.G0
	b = K - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	f = Fn9646(m, b, 114676)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = Fn41899(m, l0, f, b+40)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < U {
		goto f
	}
	V = *I(p.Add(a, u(f)))
	W = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
f:
	if N == 0 {
		goto d
	}
	l = *D(p.Add(a, v(u(b))+40))
	X = m.G0
	h = X - 16
	m.G0 = h
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto g
	}
	if u(y) < 1044816030 {
		c = d(1)
		goto a
	}
	al = Fn11982(m, l, d(0))
	a = m.M
	c = al
a:
	m.G0 = h + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8))) = c
	if base.F64_lt(c, d(0)) == 0 {
		goto d
	}
	n = Fn41819(m, b, -24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	*J(p.Add(a, v(u(b))+32)) = 420906795154
	*I(p.Add(a, v(u(b))+28)) = 567908
	*I(p.Add(a, v(u(b))+24)) = 247617
	Fn41820(m, n, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Q {
		goto i
	}
	R = *I(p.Add(a, u(f)))
	T = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
c:
	return
d:
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_eq(B, d(0)) != 0 {
		goto j
	}
	*D(p.Add(a, v(u(l1))+16)) = base.F64_sqrt(B)
	g = *D(p.Add(a, v(u(b))+40))
	ae = m.G0
	k = ae - 16
	m.G0 = k
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto k
	}
	if u(z) < 1045430272 {
		e = g
		goto b
	}
	aq = Fn11985(m, g, d(0), 0)
	a = m.M
	e = aq
b:
	m.G0 = k + 16
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	*D(p.Add(a, v(u(l1))+96)) = base.F64_div(av, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(e, base.F64_mul(B, e)))))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	C = base.F64_mul(t, t)
	E = base.F64_mul(t, C)
	*D(p.Add(a, v(u(b))+16)) = base.F64_mul(E, d(0.016415012942191543))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(base.F64_mul(E, d(0.0664021164021164)), base.F64_mul(C, d(0.06388888888888888)))
	*D(p.Add(a, u(b))) = base.F64_add(base.F64_mul(E, d(0.10257936507936508)), base.F64_add(base.F64_mul(C, d(0.17222222222222222)), base.F64_mul(t, d(0.3333333333333333))))
	A = 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+A)), 0, 8))) = aj
	ak = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = ak
	*J(p.Add(a, u(b))) = 4607182418800017408
	w = *D(p.Add(a, u(b)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	if base.F64_ge(F, d(1e-07)) == 0 {
		goto l
	}
	G = d(1)
	x = base.F64_mul(F, w)
	aw = Fn9283(m, base.F64_div(base.F64_sub(G, x), base.F64_add(x, G)))
	a = m.M
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	H = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), F), aw), base.F64_div(w, base.F64_sub(G, base.F64_mul(x, x)))), ax)
m:
	*D(p.Add(a, u(l2))) = H
j:
	m.G0 = b + 48
	return
g:
	if !(u(y) < 2146435072) {
		c = base.F64_sub(l, l)
		goto a
	}
	Y = Fn11984(m, l, h)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, u(h)))
	switch Y & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	am = Fn11982(m, q, o)
	a = m.M
	c = am
	goto a
p:
	ap = Fn11985(m, q, o, 1)
	a = m.M
	c = ap
	goto a
o:
	ao = Fn11982(m, q, o)
	a = m.M
	c = base.F64_neg(ao)
	goto a
n:
	an = Fn11985(m, q, o, 1)
	a = m.M
	c = base.F64_neg(an)
	goto a
h:
	ab = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10891920
	ac = Fn8971(m, n+8)
	a = m.M
	ad = Fn8959(m, n)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
k:
	if !(u(z) < 2146435072) {
		e = base.F64_sub(g, g)
		goto b
	}
	af = Fn11984(m, g, k)
	a = m.M
	r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	s = *D(p.Add(a, u(k)))
	switch af & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ar = Fn11985(m, s, r, 1)
	a = m.M
	e = ar
	goto b
s:
	au = Fn11982(m, s, r)
	a = m.M
	e = base.F64_neg(au)
	goto b
r:
	at = Fn11985(m, s, r, 1)
	a = m.M
	e = base.F64_neg(at)
	goto b
q:
	as = Fn11982(m, s, r)
	a = m.M
	e = as
	goto b
l:
	H = base.F64_add(w, w)
	goto m
}
func Fn42124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, e, y, G, b, H, g, J, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, h, s, Z, aa, k, t, ab i
	var ac, ad, ae j
	var af, z, ag, l, w, A, B, c, ah, n, o, ai, aj, ak, al, f d
	var C, am, q, x, E, an, ao, ap, aq, r d
	_ = T
	F = m.G0
	e = F - 32
	m.G0 = e
	y = Fn9012(m, 344)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	b = Fn41958(m, y, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10905936
	g = Fn9646(m, e+12, 1077526)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	K = Fn41895(m, l1, g, e+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < V {
		goto g
	}
	W = *I(p.Add(a, u(g)))
	X = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
g:
	af = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if K != 0 {
		goto h
	}
	z = d(0)
i:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	l = base.F64_div(z, ag)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8))) = l
	w = d(1)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = base.F64_add(l, w)
	A = *D(p.Add(a, v(u(b))+32))
	B = base.F64_sub(w, A)
	c = *D(p.Add(a, v(u(b))+80))
	Y = m.G0
	h = Y - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto j
	}
	if u(s) < 1045430272 {
		f = c
		goto a
	}
	ah = Fn11985(m, c, d(0), 0)
	a = m.M
	f = ah
a:
	m.G0 = h + 16
	C = base.F64_sub(w, base.F64_mul(base.F64_mul(A, f), f))
	am = Fn9793(m, C, d(1.5))
	a = m.M
	q = base.F64_div(B, am)
	*D(p.Add(a, v(u(b))+304)) = q
	x = d(1)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 8))) = base.F64_mul(base.F64_add(base.F64_div(l, B), x), q)
	E = base.F64_div(x, base.F64_sqrt(C))
	*D(p.Add(a, v(u(b))+312)) = base.F64_add(base.F64_div(l, E), x)
	aa = m.G0
	k = aa - 16
	m.G0 = k
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(t) {
		goto k
	}
	if u(t) < 1044381696 {
		r = c
		goto b
	}
	an = Fn11988(m, c, d(0), 0)
	a = m.M
	r = an
b:
	m.G0 = k + 16
	*D(p.Add(a, v(u(b))+320)) = base.F64_div(r, base.F64_mul(E, base.F64_add(q, q)))
	*I(p.Add(a, u(b))) = 10905452
	m.G0 = e + 32
	return b
c:
	U = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, y, 344)
	a = m.M
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
e:
	return 0
d:
	R = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	T = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto c
f:
	N = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < O {
		goto l
	}
	P = *I(p.Add(a, u(g)))
	Q = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto d
h:
	z = af
	goto i
j:
	if !(u(s) < 2146435072) {
		f = base.F64_sub(c, c)
		goto a
	}
	Z = Fn11984(m, c, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch Z & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	ai = Fn11985(m, o, n, 1)
	a = m.M
	f = ai
	goto a
o:
	al = Fn11982(m, o, n)
	a = m.M
	f = base.F64_neg(al)
	goto a
n:
	ak = Fn11985(m, o, n, 1)
	a = m.M
	f = base.F64_neg(ak)
	goto a
m:
	aj = Fn11982(m, o, n)
	a = m.M
	f = aj
	goto a
k:
	if !(u(t) < 2146435072) {
		r = base.F64_sub(c, c)
		goto b
	}
	ab = Fn11984(m, c, k)
	a = m.M
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	aq = Fn11988(m, ao, ap, ab&1)
	a = m.M
	r = aq
	goto b
}
func Fn42134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, f, T, U, V, W, l, q, X, Y, Z, aa, ab, ac, n, w i
	var ad i
	var A, ae, B, b, C, e, E, c, F, k, G, H, o, K, x, L d
	var N, r, O, P, g, af, s, t, ag, ah, ai, aj, h, y, Q, ak d
	var R d
	var z, al j
	_, _ = aa, ab
	S = m.G0
	f = S - 32
	m.G0 = f
	T = base.AtomicLoad32_8u(m, i(0), i(18372912))
	if T&1 != 0 {
		goto d
	}
	U = Fn8947(m, 18372912)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372904, 8))) = 4609753056924675352
	Fn8949(m, 18372912)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
d:
	A = d(1)
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = base.F64_add(base.F64_div(ae, d(1.772453850905516)), d(-1))
	b = base.F64_sub(A, base.F64_mul(B, B))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	C = base.F64_abs(b)
	if base.F64_lt(C, A) == 0 {
		goto f
	}
	z = base.I64_reinterpret_f64(b)
	l = base.I32_wrap_i64(j(v(z)>>32)) & 2147483647
	if u(l) < 1072693248 {
		goto g
	}
	if l+-1072693248|base.I32_wrap_i64(z) != 0 {
		goto h
	}
	r = base.F64_add(base.F64_mul(b, d(1.5707963267948966)), d(7.52316384526264e-37))
c:
	g = r
i:
	*D(p.Add(a, u(l5))) = g
	ac = m.G0
	n = ac - 16
	m.G0 = n
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto j
	}
	if u(w) < 1045430272 {
		h = g
		goto a
	}
	af = Fn11985(m, g, d(0), 0)
	a = m.M
	h = af
a:
	m.G0 = n + 16
	y = base.F64_sub(d(1), h)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = y
	Q = d(0)
	if base.F64_le(y, Q) != 0 {
		R = Q
		goto k
	}
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	R = base.F64_div(ak, base.F64_mul(base.F64_sqrt(y), d(1.1283791670955126)))
k:
	*D(p.Add(a, u(l4))) = R
	m.G0 = f + 32
	return
b:
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_gt(C, d(1.0000001)) == 0 {
		goto m
	}
	q = Fn41819(m, f+16, -20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 412316860504
	*I(p.Add(a, v(u(f))+4)) = 579368
	*I(p.Add(a, u(f))) = 245428
	Fn41820(m, q, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto n
	}
	goto l
g:
	if 1071644671 < u(l) {
		goto o
	}
	if u(l+-1048576) < 1044381696 {
		N = b
		goto e
	}
	e = base.F64_mul(b, b)
	r = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), b)
	goto c
h:
	r = base.F64_div(d(0), base.F64_sub(b, b))
	goto c
e:
	r = N
	goto c
o:
	E = d(1)
	c = base.F64_mul(base.F64_sub(E, base.F64_abs(b)), d(0.5))
	F = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), E))
	k = base.F64_sqrt(c)
	if u(l) < 1072640819 {
		goto p
	}
	G = base.F64_add(base.F64_mul(k, F), k)
	x = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(G, G), d(-6.123233995736766e-17)))
q:
	if z < 0 {
		goto r
	}
	L = x
s:
	N = L
	goto e
p:
	H = d(0.7853981633974483)
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(k) & -4294967296)
	K = base.F64_div(base.F64_sub(c, base.F64_mul(o, o)), base.F64_add(k, o))
	x = base.F64_add(base.F64_sub(base.F64_sub(H, base.F64_add(o, o)), base.F64_sub(base.F64_mul(base.F64_add(k, k), F), base.F64_sub(d(6.123233995736766e-17), base.F64_add(K, K)))), H)
	goto q
r:
	L = base.F64_neg(x)
	goto s
m:
	O = *D(p.Add(a, base.MemoryEA(m, 0, 18372904, 8)))
	if base.F64_lt(b, d(0)) != 0 {
		goto t
	}
	P = O
u:
	g = P
	goto i
n:
	Z = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10891920
	aa = Fn8971(m, q+8)
	a = m.M
	ab = Fn8959(m, q)
	a = m.M
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
t:
	P = base.F64_neg(O)
	goto u
j:
	if !(u(w) < 2146435072) {
		h = base.F64_sub(g, g)
		goto a
	}
	ad = Fn11984(m, g, n)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	t = *D(p.Add(a, u(n)))
	switch ad & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	ag = Fn11985(m, t, s, 1)
	a = m.M
	h = ag
	goto a
x:
	aj = Fn11982(m, t, s)
	a = m.M
	h = base.F64_neg(aj)
	goto a
w:
	ai = Fn11985(m, t, s, 1)
	a = m.M
	h = base.F64_neg(ai)
	goto a
v:
	ah = Fn11982(m, t, s)
	a = m.M
	h = ah
	goto a
}
func Fn43713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, d, o, g, q, r, h, k, s, t, e, f, w, c, x i
	var y, z, A, C, D, E, F, G, H, l, K, L, N, O, P i
	var Q, R, T j
	_, _, _ = r, D, E
	n = m.G0
	b = n - 576
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 572, 4))) = 0
	*J(p.Add(a, v(u(b))+564)) = 0
	base.MemoryFill(m, b+24, i(0), i(537))
	if l2 == 0 {
		goto b
	}
	d = l1 + 844
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if o&15 != 0 {
		goto c
	}
	g = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if q == g {
		goto b
	}
c:
	r = Fn9547(m, d, 0)
	a = m.M
b:
	*I(p.Add(a, v(u(b))+20)) = 0
	h = b + 12
	*I(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(b))+12)) = h
	k = 0
	s = Fn43631(m, l1, b+24, k, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
d:
	if e != 0 {
		goto e
	}
	f = Fn9646(m, b, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn9012(m, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = R
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = H
	l = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(c))) = l
	*I(p.Add(a, v(u(c))+4)) = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = c
	*I(p.Add(a, v(u(b))+12)) = c
	K = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = K + 1
	L = Fn43632(m, l1, b+24, 0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		e = L
		goto d
	}
a:
	O = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn43557(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
g:
	return
e:
	if l2 == 0 {
		goto h
	}
	D = Fn9550(m, l1+844)
	a = m.M
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	E = Fn43714(m, l0+4, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn43557(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 576
	return
f:
	y = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn44367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, z, e, l, A, C, D, E, F, n, G, o, K, L, d i
	var N, O, q, P, r, s, t, w, x, g, Q i
	var y, R, S, f j
	k = m.G0
	c = Fn52625(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = e
	*I(p.Add(a, v(u(c))+168)) = e
	y = 0
	*J(p.Add(a, v(u(c))+160)) = y
	*I(p.Add(a, v(u(c))+148)) = e
	l = 1
	*B(p.Add(a, v(u(c))+144)) = b(l)
	*I(p.Add(a, v(u(c))+140)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 8))) = y
	*I(p.Add(a, v(u(c))+136)) = 11003180
	*I(p.Add(a, u(c))) = 11003136
	*I(p.Add(a, v(u(c))+180)) = c + 88
	*I(p.Add(a, v(u(c))+176)) = c + 40
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	C = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+152)) = A & C
	D = i(*B(p.Add(a, v(u(c))+82)))
	if D != l {
		goto c
	}
	E = i(*H(p.Add(a, v(u(c))+80)))
	F = E | 128
	*H(p.Add(a, v(u(c))+80)) = h(F)
	n = Fn9012(m, 64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = Fn44939(m, n, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+268)) = o
	d = Fn9012(m, 96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = o
	g = 0
	*I(p.Add(a, v(u(d))+28)) = g
	*I(p.Add(a, u(d))) = g
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8))) = f
	*J(p.Add(a, v(u(d))+76)) = f
	*I(p.Add(a, v(u(c))+272)) = d
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(d))+36)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d+84)), 0, 1))) = b(g)
c:
	return c
b:
	return 0
a:
	O = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = 11011844
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	if q == 0 {
		goto e
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))))
	if P != 1 {
		goto f
	}
	Fn9058(m, q)
	a = m.M
f:
	*I(p.Add(a, v(u(c))+140)) = 0
e:
	*I(p.Add(a, u(c))) = 11144928
	r = *I(p.Add(a, v(u(c))+92))
	if r == 0 {
		goto g
	}
	Fn9058(m, r)
	a = m.M
g:
	s = 0
	*I(p.Add(a, v(u(c))+92)) = s
	t = *I(p.Add(a, v(u(c))+104))
	if t == s {
		goto h
	}
	Fn9058(m, t)
	a = m.M
h:
	*I(p.Add(a, v(u(c))+104)) = 0
	w = c + 112
	Fn52628(m, w)
	a = m.M
	x = c + 124
	Fn52628(m, x)
	a = m.M
	Fn52627(m, x)
	a = m.M
	Fn52627(m, w)
	a = m.M
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto b
d:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	Fn9018(m, n, 64)
	a = m.M
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn45008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, k, l, n, d, o, e, q, f, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, g, N, O i
	var P, Q, R, T, U, V, W i
	var X, Y j
	_, _, _, _, _ = o, y, K, T, V
	h = m.G0
	b = h - 160
	m.G0 = b
	c = Fn15420(m, b+20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn45010(m, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	o = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	e = b + 8
e:
	q = *I(p.Add(a, v(u(b))+12))
	if d < 0 {
		goto f
	}
	f = d
g:
	r = Fn9639(m, c, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = Fn9639(m, r, 545311, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn9478(m, l1)
	a = m.M
	y = Fn9639(m, t, l1, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	E = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, v(u(b))+8))
	G = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, F, G&2147483647)
	a = m.M
h:
	Fn15195(m, l0, c+4, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, v(u(c))+36))
	R = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, Q, R&2147483647)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	T = Fn8423(m, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn8075(m, c+56)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 160
		return
	}
a:
	return
b:
	J = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn15421(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
c:
	A = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, v(u(b))+8))
	D = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
d:
	e = n
	goto e
f:
	f = q
	goto g
}
func Fn45383(m *base.Module, l0 int32) int32 {
	var ac u
	a := m.M
	var ad, ae, af, c, w, n, J, o, x, ag, f, K, L, ah, ai, q i
	var N, y, aj, g, O, P, ak, z, e, A, al, Q, r, R, S, h i
	var T, am, j, d, an, ao, s, ap, V, aq, ar, as, at, au, C, av i
	var W, aw, ax, ay, az, aA, aB, X, D, Y, E, F, aC, aD, Z, t i
	var l, aE, aa, G, ab, H, aF, aG i
	_, _, _, _, _, _, _, _ = af, ag, aj, ar, at, ax, aB, aG
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	af = Fn9559(m, ae+4, ad)
	a = m.M
	c = 0
	w = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if w == c {
		goto b
	}
	n = 18381848
	J = n
	o = w
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	ag = base.B2i32(x < c)
	if x < c {
		goto i
	}
	f = o
j:
	if x < c {
		goto k
	}
	K = 0
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+K)), 0, 4)))
	if L != 0 {
		J = f
		o = L
		goto h
	}
	if f != n {
		goto m
	}
n:
	q = w
	N = n
o:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aj = base.B2i32(y < c)
	if y < c {
		goto p
	}
	g = q
q:
	if y < c {
		goto r
	}
	O = 0
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q+O)), 0, 4)))
	if P != 0 {
		q = P
		N = g
		goto o
	}
	if g == n {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if c < ak {
		goto b
	}
	z = g + 24
e:
	e = z
f:
	A = 18382896
	al = 0
	Q = *I(p.Add(a, k[15]))
	if Q == al {
		j = A
		goto c
	}
	r = Q
	R = 18381848
t:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if S < 0 {
		goto u
	}
	h = r
v:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(S)>>29)&4)), 0, 4)))
	if T != 0 {
		r = T
		R = h
		goto t
	}
	if h == 18381848 {
		j = A
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if 0 < am {
		j = A
		goto c
	}
	j = h + 24
c:
	if e == j {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if d == 0 {
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1710, 1))))
	if an == 0 {
		goto a
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9677, 1))))
	if ao != 1 {
		goto a
	}
	if l0&1 == 0 {
		goto w
	}
	s = d + 1168
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ap&15 != 0 {
		goto x
	}
	V = 0
	aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(V), base.Ui32(i(10))))
	if aq == V {
		goto y
	}
x:
	ar = Fn9547(m, s, 0)
	a = m.M
y:
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(1500), 4)))))
	at = Fn9550(m, s)
	a = m.M
	if as != 0 {
		goto d
	}
w:
	if l0&2 == 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(d))+v(k[16])))
	C = au + 1168
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if av&15 != 0 {
		goto z
	}
	W = 0
	aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aw == W {
		goto A
	}
z:
	ax = Fn9547(m, C, 0)
	a = m.M
A:
	ay = *I(p.Add(a, v(u(d))+v(k[16])))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ay, i(1500), 4)))))
	aA = *I(p.Add(a, v(u(d))+v(k[16])))
	aB = Fn9550(m, aA+1168)
	a = m.M
	if az != 0 {
		goto d
	}
a:
	X = *I(p.Add(a, v(u(e))+4))
	if X == 0 {
		goto B
	}
	D = X
C:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if Y != 0 {
		D = Y
		goto C
	}
	e = D
	goto f
b:
	z = 18382896
	goto e
i:
	f = J
	goto j
k:
	K = 4
	goto l
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if c < ah {
		goto n
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	z = ai
	goto e
p:
	g = N
	goto q
r:
	O = 4
	goto s
D:
	aD = 0
	Z = *I(p.Add(a, k[17]))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aD)
	t = Z + 4
E:
	ac++
	if ac&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aa = 0
	G = l & 2147483647
	if G == 1 {
		goto F
	}
	ab = l + -1
G:
	if G == 2147483647 {
		goto H
	}
	H = ab
I:
	aF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(l), base.Ui32(H)))
	if l != aF {
		goto E
	}
	if H != 0 {
		goto g
	}
	if aE != 0 {
		goto J
	}
	if -1 < l {
		goto g
	}
J:
	aG = Fn9368(m, t, G)
	a = m.M
g:
	return base.B2i32(e != j)
u:
	h = R
	goto v
d:
	goto D
B:
	E = e
K:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if base.B2i32(E == aC) == 0 {
		E = F
		goto K
	}
	e = F
	goto f
F:
	ab = aa
	goto G
H:
	H = aa
	goto I
}
func Fn45504(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, F, n, o, q, r, s, g, G, h, c, t, w, H, K, k i
	var x, y, l, e, z, L, f, A, N, C, O, D, P i
	var E j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	F = *I(p.Add(a, v(u(l0))+4))
	if F != 0 {
		goto b
	}
	n = -1
	E = base.I64_extend_i32_u(d) * 20
	o = base.I32_wrap_i64(E)
	q = o + 4
	if u(q) < u(o) {
		goto c
	}
	r = q
d:
	if base.I32_wrap_i64(j(v(E)>>32)) != 0 {
		goto e
	}
	s = r
f:
	g = Fn9015(m, s, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = d
	h = g + 4
	if d == 0 {
		goto h
	}
	c = h
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 15060140
	w = c + 20
	if w != h+d*20 {
		c = w
		goto i
	}
h:
	*I(p.Add(a, v(u(l0))+4)) = h
b:
	H = Fn52159(m, l0+8, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	k = *I(p.Add(a, v(u(l0))+4))
	if k == 0 {
		goto k
	}
	x = k + -4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
		goto l
	}
	l = y * 20
m:
	e = k + l
	z = e + -4
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if L != 1 {
		goto n
	}
	f = 0
	*B(p.Add(a, u(z))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = f
	A = e + -20
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4))) = f
	*I(p.Add(a, u(A))) = f
n:
	C = l + -20
	if C != 0 {
		l = C
		goto m
	}
l:
	Fn9019(m, x)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+4)) = 0
	return 1
g:
	*I(p.Add(a, v(u(l0))+4)) = 0
	return 1
c:
	r = n
	goto d
e:
	s = n
	goto f
a:
	return 0
j:
	O = *I(p.Add(a, v(u(l0))+12))
	D = i(u(O+31)>>3) & 536870908
	if D == 0 {
		goto o
	}
	P = *I(p.Add(a, v(u(l0))+8))
	base.MemoryFill(m, P, i(0), D)
o:
	return 0
}
func Fn45750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, f, e, y, z, j, l, A, C, D, E, F, G, H, J, d i
	var g, K, L, N, O, c, n, o, P, q, r, Q, s, t, R, h i
	var S, T, V, w i
	_ = P
	x = m.G0
	f = x - 16
	m.G0 = f
	if l1 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1792, 4)))
	switch y {
	case 0, 3:
		goto f
	default:
	}
c:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 173, 1))))
	H = i(*B(p.Add(a, v(u(l1))+172)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 174, 1))))
	d = G<<8 | H<<16 | J
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14176, 4)))
	if g != 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16076, 4)))
	c = K
h:
	if d == c {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+1492))
	if n == 0 {
		goto a
	}
	if u(c) < u(d) {
		goto i
	}
	o = c
j:
	if u(o) < 329222 {
		goto a
	}
	P = base.B2i32(u(d) < u(c))
	if u(d) < u(c) {
		goto k
	}
	q = c
l:
	if 329221 < u(q) {
		goto a
	}
	if u(d) < u(c) {
		goto m
	}
	r = 18982
n:
	m.T0[r].(func(*base.Module, i))(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14176, 4)))
	if s == 0 {
		goto b
	}
	t = 1
	R = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(308), 4))), base.Ui32(t)))
	if R != t {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+v(k[18])))
	if h == 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	m.T0[T].(func(*base.Module, i))(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
b:
	*I(p.Add(a, v(u(l0))+v(k[18]))) = l1
	w = 0
o:
	m.G0 = f + 16
	return w
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6216, 4)))
	j = 1
	l = z & j
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14200, 1))))
	if A&j != 0 {
		goto e
	}
	C = i(*B(p.Add(a, v(u(e))+1442)))
	if C&16 != 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6544, 4)))
	if D|l == 0 {
		E = 0
		*B(p.Add(a, v(u(e))+1816)) = b(E)
		*I(p.Add(a, v(u(e))+1792)) = 4
		goto c
	}
e:
	if l == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 56568
	Fn52178(m, 1766, 0, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		w = 1
		goto o
	}
d:
	return 0
g:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 173, 1))))
	N = i(*B(p.Add(a, v(u(g))+172)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 174, 1))))
	c = L<<8 | N<<16 | O
	goto h
i:
	o = d
	goto j
k:
	q = d
	goto l
m:
	r = 18981
	goto n
}
func Fn46331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, t, w, x, e, y, h, z, A, B, f, C, D, E i
	var k, l, F, G, g, H, K, L, n, N, O, P, Q, o, R, q i
	var b, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, d i
	var af, ag, ah j
	r = m.G0
	c = r - 16
	m.G0 = c
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4528, 8)))
	ag = Fn46674(m, af)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 176, 4)))
	m.T0[w].(func(*base.Module, i, j))(m, l1, ag)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	switch y {
	case 0:
		goto c
	case 1:
		goto h
	case 2:
		h = 3
		goto d
	default:
		d = e
	}
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if u(f+-1) < 4 {
		goto i
	}
	if f == 0 {
		goto e
	}
	d = e
	goto b
d:
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, l1, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
h:
	h = 2
	goto d
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if k == 0 {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 104, 4)))
	g = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if L < 0 {
		goto j
	}
	n = g
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, l, k, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto f
	}
	o = 0
	Fn52178(m, 6004, o, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = e
	goto b
i:
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 100, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l1, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	q = *I(p.Add(a, u(l2)))
	if q == 0 {
		goto g
	}
	b = Fn11138(m, c+4, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 184, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, l1, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto l
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aa {
		goto g
	}
	ab = *I(p.Add(a, u(b)))
	Fn9058(m, ab)
	a = m.M
g:
	ac = *I(p.Add(a, v(u(l0))+1028))
	ad = Fn47044(m, ac, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = ad
	goto b
j:
	n = K
	goto k
l:
	X = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < Y {
		goto m
	}
	Z = *I(p.Add(a, u(b)))
	Fn9058(m, Z)
	a = m.M
m:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, e, q, l, r, s, f, t, w, x, y, g, n, z, A i
	var C, D, E, d, F, G, H, K, L, N, h, O, P, Q, k, R i
	var T, V, W, X i
	var Y, Z j
	_, _, _, _ = s, x, L, X
	o = m.G0
	c = o - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 219
	*I(p.Add(a, v(u(c))+56)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(c))+52)) = e
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if q&15 != 0 {
		goto e
	}
	l = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if r == l {
		goto f
	}
e:
	s = Fn9547(m, e, 0)
	a = m.M
f:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027476
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l2, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		d = f
		goto b
	}
	n = Fn46846(m, g+64, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == g+68 {
		d = f
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	d = E
b:
	*I(p.Add(a, v(u(c))+8)) = 11027476
	F = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, G)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	Fn46849(m, l0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	m.T0[P].(func(*base.Module, i))(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 11027536
	k = 1
	*B(p.Add(a, v(u(d))+80)) = b(k)
	*B(p.Add(a, v(u(d))+32)) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(k)
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, v(u(d))+100))
	Fn9058(m, T)
	a = m.M
j:
	*I(p.Add(a, v(u(d))+40)) = 11027476
	V = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < V {
		goto k
	}
	W = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, W)
	a = m.M
k:
	Fn9018(m, d, 128)
	a = m.M
h:
	X = Fn9550(m, e)
	a = m.M
	m.G0 = c + 64
	return
c:
	K = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = Fn12971(m, c+52)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
d:
	return
a:
	A = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < C {
		goto l
	}
	D = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, D)
	a = m.M
l:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto c
}
func Fn47951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, h, g, A, C, D, E, F, G, j, H, d, J, k, K i
	var l, L, N, O, P, Q, R, n, T, e, U, o, V, q, W, X i
	var Y, Z, aa, ab, r, ac, f, ad, s, ae, t, af, ag, ah, ai, aj i
	var w, c, ak, x, y, al, am i
	_, _, _, _, _, _ = J, O, U, Y, ad, ah
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = z + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = h
	*I(p.Add(a, v(u(b))+340)) = h
	g = *I(p.Add(a, v(u(b))+4))
	if g == 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if A&1 == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 152, 4)))
	m.T0[D].(func(*base.Module, i))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *I(p.Add(a, v(u(b))+48))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(F+G<<2)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	J = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	k = l0 + 12
d:
	K = *I(p.Add(a, v(u(l0))+16))
	if d < 0 {
		goto e
	}
	l = d
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, j, k, l, 15060140)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+48))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	U = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	o = l0 + 28
h:
	V = *I(p.Add(a, v(u(l0))+32))
	if e < 0 {
		goto i
	}
	q = e
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, n, o, q, 15060140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(b))+48))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aa+ab<<2)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	ad = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	s = l0 + 44
l:
	ae = *I(p.Add(a, v(u(l0))+48))
	if f < 0 {
		goto m
	}
	t = f
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i) i)(m, r, s, t, 15060140)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(b))+160))
	w = *I(p.Add(a, v(u(l0))+4))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = 7
	*I(p.Add(a, v(u(c))+3072)) = w
	x = aj + w*112
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = y
	al = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, al, x, y)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		return c
	}
a:
	return 0
c:
	k = H
	goto d
e:
	l = K
	goto f
g:
	o = T
	goto h
i:
	q = V
	goto j
k:
	s = ac
	goto l
m:
	t = ae
	goto n
}
func Fn48220(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, b, l, d, n, o, q, f, r, g, s, t, w, x, y i
	var z, A, B, C, D, E, F, h, G, H, J, K, L, N, O, e i
	var P, Q, R, T, U, V, W, X i
	var Y, Z, aa, ab j
	_ = o
	k = m.G0
	c = k - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11039400
	b = Fn48221(m, l0, 11038904)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11038880
	d = b + 4
	Fn48222(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn12400(m, b+8, 18389108)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = Fn11138(m, c+20, 749521)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn11138(m, c+8, 1459708)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	Fn48023(m, d, 9, f, g, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < C {
		goto e
	}
	D = *I(p.Add(a, u(g)))
	Fn9058(m, D)
	a = m.M
e:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, u(f)))
	Fn9058(m, F)
	a = m.M
f:
	h = Fn11138(m, c+20, 403930)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn25388(m, b+44, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < W {
		goto h
	}
	X = *I(p.Add(a, u(h)))
	Fn9058(m, X)
	a = m.M
h:
	m.G0 = c + 32
	return b
b:
	return 0
a:
	N = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11039132
	O = m.G0
	e = O - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11028624
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 75, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, Q)
	a = m.M
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = b + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 44
	Fn23093(m, e+12)
	a = m.M
	R = *I(p.Add(a, v(u(d))+32))
	Fn46651(m, b+32, R)
	a = m.M
	T = *I(p.Add(a, v(u(d))+20))
	Fn46652(m, b+20, T)
	a = m.M
	*I(p.Add(a, u(d))) = 11028864
	U = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < U {
		goto j
	}
	V = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, V)
	a = m.M
j:
	m.G0 = e + 16
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto b
c:
	z = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < A {
		goto k
	}
	B = *I(p.Add(a, u(f)))
	Fn9058(m, B)
	a = m.M
k:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
d:
	w = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < x {
		goto l
	}
	y = *I(p.Add(a, u(g)))
	Fn9058(m, y)
	a = m.M
l:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto c
g:
	J = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, u(h)))
	Fn9058(m, L)
	a = m.M
m:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn48574(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, c, B, C, D, E, F, G, k, d, H, l, K, L, N i
	var n, O, P, o, Q, h, q, f, r, R, s, e, t, T, w, U i
	var x, V, g, W, X, y, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var z, ai, aj i
	var ak, al, am, an j
	_, _ = ad, ai
	A = m.G0
	b = A - 64
	m.G0 = b
	c = Fn46828(m, b+16, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn51272(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = Fn47146(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		z = 1
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if G < 0 {
		goto h
	}
	k = l2
i:
	d = Fn48572(m, l1, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	l = Fn46598(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-60)), 0, 4)))
	n = l + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	o = m.T0[P].(func(*base.Module, i) i)(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	h = c + 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if q == 0 {
		goto d
	}
	f = q
	r = h
j:
	R = Fn25398(m, f+16, o)
	a = m.M
	s = base.I32_extend8_s(R)
	if s < 0 {
		goto k
	}
	e = f
l:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(s)>>29)&4)), 0, 4)))
	if t != 0 {
		f = t
		r = e
		goto j
	}
	if e == h {
		goto d
	}
	T = Fn25398(m, o, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(T) {
		w = e
		goto m
	}
d:
	w = h
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	x = Fn47999(m, U, d, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(b))+12))
	if x != 0 {
		goto n
	}
	if g == 0 {
		goto f
	}
	ak = Fn48573(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	*J(p.Add(a, u(l3))) = ak
o:
	Fn9018(m, g, 4)
	a = m.M
f:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	m.T0[ag].(func(*base.Module, i))(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = x
g:
	ai = Fn46829(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = b + 64
	return z
n:
	if g == 0 {
		goto f
	}
	goto o
b:
	ac = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = Fn46829(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
a:
	return 0
h:
	k = F
	goto i
c:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	m.T0[aa].(func(*base.Module, i))(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto b
k:
	e = r
	goto l
e:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if y == 0 {
		goto q
	}
	Fn9018(m, y, 4)
	a = m.M
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn48762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, r, s, t, w, k, x, y, z, A, q, C, D, E, F, G i
	var H, d, l, K, L, N, O, P, Q, R, S, g, T, V, W, X i
	var Y, Z, e, n, aa, ab, ac, ad, ae, af, ag, ah, h, f, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, c i
	var au, av, aw, ax, ay, az j
	o = 1
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = Fn47984(m, l1, 0, au)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = o
		goto b
	}
	t = Fn47988(m, l1, 2, l0+16, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = o
		goto b
	}
	k = 1
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	x = Fn47987(m, l1, k, av)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = k
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-28)), 0, 4)))
	q = l0 + A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 92, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l == 0 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	N = K & (L ^ -1)
	*B(p.Add(a, u(l))) = b(N)
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	g = Q
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	W = m.T0[V].(func(*base.Module, i, j, i) i)(m, g, base.I64_extend_i32_s(E), 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		c = k
		goto b
	}
	aw = j(*U(p.Add(a, v(u(l0))+32)))
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if n == 0 {
		goto f
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	ac = aa & (ab ^ -1)
	*B(p.Add(a, u(n))) = b(ac)
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	h = af
d:
	f = 1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, h, aw, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		c = f
		goto b
	}
	am = Fn47990(m, l1, 10, l0+60)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		c = f
		goto b
	}
	ax = *J(p.Add(a, v(u(l0))+40))
	ao = Fn47985(m, l1, 22, ax, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		c = f
		goto b
	}
	ay = *J(p.Add(a, v(u(l0))+48))
	aq = Fn47985(m, l1, 23, ay, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		c = f
		goto b
	}
	az = j(*I(p.Add(a, v(u(l0))+56)))
	as = Fn47989(m, l1, 9, az, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
b:
	return c
a:
	return 0
e:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if R != 1 {
		g = d
		goto c
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(S)
	g = d
	goto c
f:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ag != 1 {
		h = e
		goto d
	}
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ah)
	h = e
	goto d
}
func Fn52008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, C, D, g, E, F, q, G, K, l, r, L, e, s, f i
	var t, w, N, O, x, P, Q, o, d, R, T, V, y, W, X, Y i
	var Z, aa, ab, z, ac, ad, ae, n i
	var af, ag, ah j
	_, _ = O, P
	A = m.G0
	c = A - 560
	m.G0 = c
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18398240), 4)))))
	if C == -1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 22515
	*I(p.Add(a, v(u(c))+20)) = c + 32
	Fn7918(m, 18398240, c+20, 22516)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	g = Fn65209(m, c+556, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 23988284, 4)))
	q = Fn65224(m, F, g, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if l1&16 == 0 {
		goto f
	}
	if q == 0 {
		goto g
	}
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	n = K
c:
	if n != 0 {
		Fn9016(m, n)
		a = m.M
	}
	m.G0 = c + 560
	return q
a:
	return 0
h:
	ac = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ac {
		n = o
		goto c
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
	n = o
	goto c
b:
	ab = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z != 0 {
		Fn9016(m, z)
		a = m.M
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
g:
	l = c + 32
	r = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	s = *I(p.Add(a, k[19]))
	if s == r {
		goto i
	}
	f = r
j:
	t = l + f
	if f == 511 {
		goto k
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	if w != 0 {
		f = f + 1
		goto j
	}
d:
	x = Fn52068(m, l, l, 0)
	a = m.M
	m.G0 = e + 16
	P = 0
	Q = i(*H(p.Add(a, k[20])))
	*H(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 2))) = h(Q)
	af = *J(p.Add(a, k[21]))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = af
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = Fn9646(m, c+20, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if V < 0 {
		goto l
	}
	y = d
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = c + 32
	Fn52178(m, 28, 0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto n
	}
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	*I(p.Add(a, v(u(e))+4)) = 1089362
	*I(p.Add(a, u(e))) = 1089853
	O = Fn52296(m, l, 388203, e)
	a = m.M
	goto d
k:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(N)
	goto d
l:
	y = T
	goto m
n:
	X = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Y {
		goto o
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
}
func Fn52060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var t u
	a := m.M
	var w, x, k, y, l, z, b, A, B, f, n, C, D, g, h, o i
	var q, E, F, c, G, H, J, K, L, N, j, O, e, P, Q, r i
	var R, S, s, T, d i
	_, _ = x, B
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = l0
h:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, u(l6)))
	x = 0
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4))) = k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l7, i(4), 4))), u(k))
	y = *I(p.Add(a, u(l6)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	z = *I(p.Add(a, v(u(l6))+4))
	if l != z {
		goto h
	}
	b = 0
	if l == b {
		d = b
		goto a
	}
e:
	A = *I(p.Add(a, v(u(l6))+4))
	B = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	n = f & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4))) = n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l7, i(0), 4))), u(n))
	C = *I(p.Add(a, v(u(l6))+4))
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	if f != D {
		goto e
	}
	g = *I(p.Add(a, v(u(l6))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	o = *I(p.Add(a, v(u(g))+8))
	q = *I(p.Add(a, v(u(g))+4))
	E = *I(p.Add(a, u(l6)))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	c = *I(p.Add(a, v(u(l6))+4))
	if F != c {
		goto d
	}
	if f&1 != 0 {
		goto i
	}
	if u(q) < u(l3) {
		e = c
		goto b
	}
	if u(l3) < u(q) {
		d = b
		goto a
	}
	if l1 == 0 {
		goto j
	}
	if h != 0 {
		goto k
	}
	if l5 != 0 {
		e = c
		goto b
	}
	return 1
a:
	return d
l:
	d = base.B2i32(j == 0)
	goto a
c:
	s = *I(p.Add(a, v(u(l6))+8))
	*I(p.Add(a, v(u(l6))+4)) = s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l7, i(4), 4))), u(s))
	T = *I(p.Add(a, v(u(l6))+4))
	if T != 0 {
		goto e
	}
	d = b
	goto a
i:
	P = *I(p.Add(a, u(l6)))
	Q = *I(p.Add(a, v(u(l6))+8))
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(c), base.Ui32(Q)))
	if r == c {
		goto m
	}
	*I(p.Add(a, v(u(l6))+4)) = r
	goto d
b:
	*I(p.Add(a, u(l6))) = e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l7, i(8), 4))), u(e))
	goto c
f:
	if -1 < j {
		goto l
	}
	O = *I(p.Add(a, v(u(l6))+4))
	e = O
	goto b
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i, i, i) i)(m, l2, o, h, l4, l5, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	j = L
	goto f
k:
	if l5 == 0 {
		d = b
		goto a
	}
	G = m.T0[l1].(func(*base.Module, i, i, i, i) i)(m, o, h, l4, l5)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		j = G
		goto f
	}
g:
	return 0
m:
	R = *I(p.Add(a, v(u(l6))+4))
	Fn52047(m, l7, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn52192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, c, z, ab, ac, ad, ae, A, o, af, q, ag, ah, ai, C, h i
	var aj, D, ak, al, d, am, E, an, j, r, s, F, G, ao, ap, aq i
	var ar, f, H, as, J, at, au, av, t, aw, ax, ay, K, l, az, L i
	var aA, aB, e, aC, N, aD, n, w, x, O, P, aE, aF, aG, aH, g i
	var Q, aI, R, aJ, aK, aL, S, T, aM, U, aN, aO, aP, V, y, W i
	var X, Y, Z i
	_, _ = ap, aF
	aa = m.G0
	c = aa - 160
	m.G0 = c
	z = Fn9393(m, l1, 1, l2, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != l2 {
		goto k
	}
	X = l3 & 6
l:
	if X != 0 {
		goto m
	}
	Y = z
n:
	Z = Y
o:
	m.G0 = c + 160
	return Z
k:
	if l3&26 == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < ac {
		goto p
	}
	ad = *I(p.Add(a, u(l0)))
	o = ad
c:
	if i(u(o)>>5)&1 == 0 {
		goto q
	}
	af = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(af+496)), 0, 4)))
	ag = *I(p.Add(a, v(u(l0))+72))
	if -1 < ag {
		goto r
	}
	ah = *I(p.Add(a, v(u(l0))+56))
	h = ah
d:
	if -1 < h {
		D = h
		goto s
	}
	aj = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+28)), 0, 4))) = 8
	D = -1
s:
	ak = Fn52187(m, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = c + 32
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(am)
	E = q + -120
	if 89 < u(E) {
		goto t
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E<<2)), 11141184, 4)))
	j = d
	r = an
	s = 127
u:
	if s == 0 {
		goto v
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(F)
	G = 1
	if F != 0 {
		j = j + G
		r = r + G
		s = s + -1
		goto u
	}
e:
	aq = i(*B(p.Add(a, u(d))))
	if aq == 0 {
		goto w
	}
	ar = Fn9471(m, d, 276951)
	a = m.M
	if ar != 0 {
		goto f
	}
w:
	f = 0
x:
	H = d + f
	if 127 == f {
		goto y
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(as)
	J = f + 1
	if J != 14 {
		f = J
		goto x
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	*I(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, v(u(c))+16)) = ak
	Fn52178(m, 2, 0, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	aL = m.G4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if S != 0 {
		goto z
	}
	T = -1
A:
	aM = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+496)), 0, 4))) = T
	U = -1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if U < aN {
		goto B
	}
	aO = *I(p.Add(a, u(l0)))
	y = aO
g:
	W = l3 & 6
	if i(u(y)>>5)&1|W != 0 {
		Z = U
		goto o
	}
	X = W
	goto l
a:
	return 0
q:
	if l3&6 == 0 {
		goto b
	}
	av = m.G4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, v(u(l0))+72))
	if -1 < aw {
		goto C
	}
	ax = *I(p.Add(a, v(u(l0))+56))
	l = ax
h:
	if -1 < l {
		L = l
		goto D
	}
	az = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(az+28)), 0, 4))) = 8
	L = -1
D:
	aA = Fn52187(m, L)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = c + 32
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aC)
	N = t + -120
	if 89 < u(N) {
		goto E
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 11141184, 4)))
	n = e
	w = aD
	x = 127
F:
	if x == 0 {
		goto G
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(O)
	P = 1
	if O != 0 {
		n = n + P
		w = w + P
		x = x + -1
		goto F
	}
i:
	aG = i(*B(p.Add(a, u(e))))
	if aG == 0 {
		goto H
	}
	aH = Fn9471(m, e, 276951)
	a = m.M
	if aH != 0 {
		goto j
	}
H:
	g = 0
I:
	Q = e + g
	if 127 == g {
		goto J
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[22]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(aI)
	R = g + 1
	if R != 14 {
		g = R
		goto I
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, u(c))) = aA
	Fn52178(m, 9, 0, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
p:
	ae = Fn9369(m, l0)
	a = m.M
	A = *I(p.Add(a, u(l0)))
	if ae == 0 {
		o = A
		goto c
	}
	Fn9370(m, l0)
	a = m.M
	o = A
	goto c
r:
	ai = Fn9369(m, l0)
	a = m.M
	C = *I(p.Add(a, v(u(l0))+56))
	if ai == 0 {
		h = C
		goto d
	}
	Fn9370(m, l0)
	a = m.M
	h = C
	goto d
t:
	ap = Fn9475(m, q, d, 128)
	a = m.M
	goto e
v:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(ao)
	goto e
y:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(at)
	goto f
C:
	ay = Fn9369(m, l0)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+56))
	if ay == 0 {
		l = K
		goto h
	}
	Fn9370(m, l0)
	a = m.M
	l = K
	goto h
E:
	aF = Fn9475(m, t, e, 128)
	a = m.M
	goto i
G:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(aE)
	goto i
J:
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(aJ)
	goto j
z:
	T = S
	goto A
B:
	aP = Fn9369(m, l0)
	a = m.M
	V = *I(p.Add(a, u(l0)))
	if aP == 0 {
		y = V
		goto g
	}
	Fn9370(m, l0)
	a = m.M
	y = V
	goto g
m:
	Y = 0
	goto n
}
func Fn52322(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int64 {
	a := m.M
	var K, aj, c, L, b, x, N, o, O, P, y, l, n, F, Q, G i
	var ak, R, z, al, q, S, T, A, r, H, am, J, U, C, V, s i
	var W, X, D, f, g, Y i
	var Z, aa, d, e, E, ab, ac, t, w, h, k, ad, ae, af, ag, ah j
	var ai j
	K = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = K
	if l5 != 0 {
		goto g
	}
	ag = l2
	ah = 0
	ai = -1
h:
	m.G0 = c + 16
	return (ah | ag) & ai
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l4
	L = c + 12
	b = l4 + l5
	x = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = Fn52319(m, x, l0, 8)
	a = m.M
	if x == b {
		y = x
		goto b
	}
	o = x
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if O == 44 {
		y = o
		goto b
	}
	if O == 61 {
		y = o
		goto b
	}
	P = o + 1
	if P != b {
		o = P
		goto i
	}
	y = b
b:
	*I(p.Add(a, u(L))) = y
	if 1 <= N {
		goto j
	}
	Z = 0
	f = l4
	g = K
	h = Z
	k = Z
a:
	*I(p.Add(a, u(l6))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = b - f
	Y = g
	ad = h
	ae = k
k:
	if Y&1 != 0 {
		goto l
	}
	af = l2
m:
	ag = af
	ah = ad
	ai = ae ^ -1
	goto h
j:
	aa = 0
	l = l4
	n = 0
	d = aa
	e = aa
	F = N
n:
	if F != l1 {
		goto o
	}
	Q = 1
	if n&Q == 0 {
		t = d
		w = e
		r = Q
		goto e
	}
	f = l
	g = 1
	h = d
	k = e
	goto a
p:
	f = J
	g = r
	h = t
	k = w
	goto a
e:
	H = *I(p.Add(a, v(u(c))+12))
	if u(H) < u(b) {
		goto q
	}
	Y = r
	ad = t
	ae = w
	goto k
o:
	E = j(1) << (uint(base.I64_extend_i32_u(F+-1)) % 64)
	if E&(d|e) != 0 {
		f = l
		g = n
		h = d
		k = e
		goto a
	}
	G = *I(p.Add(a, v(u(c))+12))
	if u(b) <= u(G) {
		f = l
		g = n
		h = d
		k = e
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = G + 1
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ak != 61 {
		f = l
		g = n
		h = d
		k = e
		goto a
	}
	R = c + 12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	al = Fn52319(m, z, 14844856, 8)
	a = m.M
	if z == b {
		A = z
		goto c
	}
	q = z
r:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if S == 44 {
		A = q
		goto c
	}
	if S == 61 {
		A = q
		goto c
	}
	T = q + 1
	if T != b {
		q = T
		goto r
	}
	A = b
c:
	*I(p.Add(a, u(R))) = A
	switch al {
	case 0:
		f = l
		g = n
		h = d
		k = e
		goto a
	case 1:
		goto f
	case 2:
		goto s
	default:
	}
	if E&l3 == 0 {
		goto f
	}
s:
	ab = E | d
	ac = e
t:
	t = ab
	w = ac
	r = n
	goto e
f:
	ab = d
	ac = E | e
	goto t
q:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if am != 44 {
		f = l
		g = r
		h = t
		k = w
		goto a
	}
	J = H + 1
	*I(p.Add(a, v(u(c))+12)) = J
	U = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = Fn52319(m, C, l0, 8)
	a = m.M
	if C == b {
		D = C
		goto d
	}
	s = C
u:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if W == 44 {
		D = s
		goto d
	}
	if W == 61 {
		D = s
		goto d
	}
	X = s + 1
	if X != b {
		s = X
		goto u
	}
	D = b
d:
	*I(p.Add(a, u(U))) = D
	if 1 <= V {
		l = J
		n = r
		d = t
		e = w
		F = V
		goto n
	}
	goto p
l:
	af = l3
	goto m
}
func Fn53249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, r, A, s, B, C, d, e, f, t, D, g, w, h, b, j i
	var k, E, c, l, F, G, H, J, K, n, q, x, y, z, L, N i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	o = l1 << 2
	r = Fn9012(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, s, B<<2)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	d = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, d, i(0), o)
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto j
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	h = e
	b = w
	j = g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto m
	}
	n = b
	q = j
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		h = n
		b = x
		j = q
		goto k
	}
a:
	return
g:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, y, L<<2)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	D = base.I32_rem_u_s(f, l1)
	g = D
	goto c
l:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	E = base.I32_rem_u_s(k, l1)
	c = E
	goto d
m:
	l = d + c<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		q = c
		goto e
	}
	G = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	H = *I(p.Add(a, u(l)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(b))) = J
	K = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b
	n = h
	q = j
	goto e
}
func Fn53776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, g, n, A, C, D, e, c, f, t, E, o, F, w, x, h i
	var l, G, r, H, y, d, K, L, N, O, P, Q, R, S, T, U i
	var q, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar i
	var s, as j
	_, _, _ = D, Y, ae
	z = m.G0
	g = z - 16
	m.G0 = g
	n = Fn9639(m, l0, 1500248, 19)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))) = b(C)
	D = 18406460
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 18406460, 4, 4)))
	if c == e {
		d = e
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+15)), 0, 1))))
	t = base.I32_popcnt(c)
	if 1 < u(t) {
		goto f
	}
	o = (c + -1) & f
d:
	F = *I(p.Add(a, k[23]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(F+o<<2)), 0, 4)))
	if w == 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == 0 {
		d = e
		goto b
	}
	h = x
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if l == f {
		goto h
	}
	if 1 < u(t) {
		goto i
	}
	r = l & (c + -1)
e:
	if r != o {
		d = e
		goto b
	}
j:
	y = *I(p.Add(a, u(h)))
	if y != 0 {
		h = y
		goto g
	}
	d = e
b:
	if d == 0 {
		goto k
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8)))
	if 8589934591 < v(s) {
		goto l
	}
	K = i(*B(p.Add(a, v(u(g))+15)))
	switch K {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	Fn58989(m, 0, 513838, 384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	Fn12960(m, 444521)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if u(f) < u(c) {
		o = f
		goto d
	}
	E = base.I32_rem_u_s(f, c&255)
	o = E
	goto d
h:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))))
	if H != f {
		goto j
	}
	d = h
	goto b
i:
	if u(l) < u(c) {
		r = l
		goto e
	}
	G = base.I32_rem_u_s(l, c)
	r = G
	goto e
c:
	V = Fn9639(m, q, 1028684, 19)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	Y = Fn8119(m, V, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = i(*B(p.Add(a, v(u(l1))+21)))
	switch aa {
	case 0:
		goto p
	case 1, 2, 5:
		goto q
	default:
	}
r:
	ag = Fn9639(m, l0, 1028770, 28)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 1))))
	aj = Fn8113(m, ag, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9639(m, aj, 1028753, 16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
	an = Fn8127(m, al, as)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9639(m, an, 9058, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.G0 = g + 16
	return ap
l:
	T = Fn9639(m, n, base.I32_wrap_i64(s), base.I32_wrap_i64(j(v(s)>>32)))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = T
	goto c
o:
	Q = Fn9639(m, n, 747849, 9)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = Q
	goto c
n:
	O = Fn9639(m, n, 946451, 8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = O
	goto c
m:
	L = Fn9639(m, n, 890310, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = L
	goto c
q:
	ac = Fn9639(m, l0, 1028814, 8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn53784(m, ac, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto r
p:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, r, A, s, B, C, d, e, f, t, D, g, w, h, b, j i
	var k, E, c, l, F, G, H, J, K, n, q, x, y, z, L, N i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	o = l1 << 2
	r = Fn9012(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = r
	if s == 0 {
		d = r
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, s, B<<2)
	a = m.M
	C = *I(p.Add(a, u(l0)))
	d = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, d, i(0), o)
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = base.I32_popcnt(l1)
	if 1 < u(t) {
		goto j
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	w = *I(p.Add(a, u(e)))
	if w == 0 {
		goto a
	}
	h = e
	b = w
	j = g
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(t) {
		goto l
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto m
	}
	n = b
	q = j
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if x != 0 {
		h = n
		b = x
		j = q
		goto k
	}
a:
	return
g:
	Fn9770(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, y, L<<2)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
j:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	D = base.I32_rem_u_s(f, l1)
	g = D
	goto c
l:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	E = base.I32_rem_u_s(k, l1)
	c = E
	goto d
m:
	l = d + c<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		q = c
		goto e
	}
	G = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	H = *I(p.Add(a, u(l)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(b))) = J
	K = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = b
	n = h
	q = j
	goto e
}
func Fn53979(m *base.Module) {
	a := m.M
	var z, A, b, B, C, D, E, F, G, o, g, H, h, c, d, K i
	var L, N, e, q, r, O, s, l, t, w, P, Q, R, f, S, T i
	var W, X, Y, Z, aa, ab i
	var ac, x, ad, n, ae, y, af j
	_, _ = Y, af
	z = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	if B != 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57105(m, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4397
	*I(p.Add(a, v(u(b))+8)) = 505635
	ac = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ac
	E = *I(p.Add(a, k[24]))
	Fn52839(m, E+12, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	o = *I(p.Add(a, k[24]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if g == G {
		t = z
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 4)))
	h = 0
	c = g
	d = H
f:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(148), 4)))))
	if K != 0 {
		e = h
		goto c
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 6 < L {
		e = h
		goto c
	}
	Fn53976(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = 1
c:
	if d != 0 {
		goto g
	}
	q = o
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != c {
		s = d
		l = r
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	s = c
	l = O
i:
	if l != 0 {
		h = e
		c = l
		d = s
		goto f
	}
	t = e
e:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(64), 8)))))
	if -1 < x {
		n = x
		goto j
	}
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(72), 8)))))
	n = ad
j:
	P = *I(p.Add(a, k[25]))
	ae = base.I64_div_u_s(n, j(496))
	y = n + ae<<4 + 12
	Fn57105(m, P, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	f = *I(p.Add(a, k[24]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(R))
	S = base.AtomicLoad32_8u(m, f, i(40))
	if S != 1 {
		goto k
	}
	T = 0
	base.AtomicStore32_8(m, f, i(40), T)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	Fn57688(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[26])) = Z + 1
k:
	if t&1 == 0 {
		goto b
	}
	aa = *I(p.Add(a, k[25]))
	af = Fn57512(m, aa, y, 1)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto b
	}
a:
	return
g:
	q = d + 156
	goto h
}
func Fn54068(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11153304), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18406904, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23142, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18406924, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23143, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18406936, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23144, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18406948, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23145, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18406960, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23146, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18406972, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23147, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18406984, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23148, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18406996, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23149, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54087(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11153540), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18407012, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23161, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18407032, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23162, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18407044, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23163, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18407056, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23164, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18407068, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23165, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18407080, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23166, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18407092, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23167, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18407104, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23168, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54167(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var w, b, x, y, l, z, A, e, B, n, o, c, q, f, C, D i
	var E, F, G, H, g, J, h, K, L, N, O, P, Q, R, T, U i
	var V, k, W, X, Y, Z, aa, ab, ac, ad, r, d, ae, s, t i
	var af, ag j
	_, _ = X, ae
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-148)), 0, 4)))
	l = l0 + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 116, 4)))
	e = m.T0[A].(func(*base.Module, i) i)(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n == o {
		goto d
	}
	c = n
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = q + 32
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 200, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 280, 4)))
	g = m.T0[H].(func(*base.Module, i) i)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	h = Fn11138(m, b+4, 456402)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, g, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < U {
		goto g
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, V)
	a = m.M
g:
	if O != 0 {
		goto b
	}
	k = Fn11138(m, b+4, 456402)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn27204(m, g, k, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto h
	}
	ac = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < ac {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, ad)
	a = m.M
b:
	r = c + 4
	d = *I(p.Add(a, v(u(e))+4))
	ae = base.B2i32(c == d)
	if c == d {
		goto i
	}
	s = r
j:
	if c == d {
		goto k
	}
	t = r
l:
	if t != o {
		c = s
		goto e
	}
d:
	m.G0 = b + 16
	return
a:
	return
f:
	Q = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < R {
		goto m
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, T)
	a = m.M
m:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
h:
	Z = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aa {
		goto n
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, ab)
	a = m.M
n:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
i:
	s = c
	goto j
k:
	t = d
	goto l
}
func Fn54175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, C, D, d, E, q, F, G, H, J, K, L, N i
	var O, P, Q, e, R, T, U, V, W, X, Y, Z, l, g, r, aa i
	var s, h, n, o, t, w, ab, x, ac, f i
	var ad, ae j
	_ = T
	y = m.G0
	c = y - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = Fn11138(m, c+12, 459957)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	q = Fn46405(m, C, d, c+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto f
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
f:
	if q != 0 {
		goto g
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	e = Fn11138(m, c+12, 140802)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	T = Fn46405(m, P, e, c+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Y {
		goto i
	}
	Z = *I(p.Add(a, u(e)))
	Fn9058(m, Z)
	a = m.M
i:
	l = 0
	g = *I(p.Add(a, v(u(c))+28))
	r = g + 50800016
	if u(r) < 50800000 {
		f = l
		goto a
	}
	if g == 0 {
		f = l
		goto a
	}
	aa = *I(p.Add(a, v(u(c))+24))
	if aa&2048 != 0 {
		f = l
		goto a
	}
	s = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if h == s {
		goto j
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	o = *I(p.Add(a, u(h)))
	if n != o {
		goto k
	}
	x = 0
l:
	if x != 0 {
		f = s
		goto a
	}
j:
	ac = *I(p.Add(a, k[27]))
	f = base.B2i32(u(r) < 4294567297) & base.B2i32(g != ac)
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
g:
	m.G0 = c + 32
	return q
e:
	G = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < H {
		goto m
	}
	J = *I(p.Add(a, u(d)))
	Fn9058(m, J)
	a = m.M
m:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
b:
	return 0
c:
	goto b
h:
	V = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto n
	}
	X = *I(p.Add(a, u(e)))
	Fn9058(m, X)
	a = m.M
n:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto b
d:
	goto b
k:
	t = Fn9494(m, o, g, (n-o)>>2)
	a = m.M
	if t != 0 {
		goto o
	}
	w = n
p:
	ab = *I(p.Add(a, v(u(h))+4))
	x = base.B2i32(w != ab)
	goto l
o:
	w = t
	goto p
}
func Fn54252(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11153636), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18407116, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23172, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18407136, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23173, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18407148, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23174, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18407160, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23175, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18407172, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23176, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18407184, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23177, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18407196, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23178, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18407208, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23179, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54294(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11154196), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18407220, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23180, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18407240, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23181, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18407252, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23182, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18407264, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23183, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18407276, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23184, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18407288, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23185, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18407300, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23186, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18407312, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23187, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54688(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11156140), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18407800, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23234, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18407820, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23235, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18407832, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23236, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18407844, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23237, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18407856, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23238, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18407868, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23239, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18407880, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23240, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18407892, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23241, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54705(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11156236), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18407936, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23242, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18407956, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23243, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18407968, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23244, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18407980, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23245, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18407992, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23246, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18408004, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23247, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18408016, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23248, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18408028, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23249, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54872(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11156928), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18408368, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23278, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18408388, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23279, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18408400, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23280, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18408412, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23281, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18408424, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23282, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18408436, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23283, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18408448, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23284, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18408460, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23285, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn54888(m *base.Module) {
	a := m.M
	var f, A, c, o, q, C, D, r, E, s, t, F, G, K, L, d i
	var l, g, w, x, N, O, P, y, z, Q, R, S, n, T, V, W i
	var X, Y, Z, aa, ab, ac, ad i
	var k, ae, e, af, ag j
	_, _, _, _, _, _ = C, F, N, Q, aa, ac
	f = 0
	k = 0
	A = m.G0
	c = A - 1168
	m.G0 = c
	o = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	q = c + 36
	*I(p.Add(a, u(o))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = q
	C = 28
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	r = 1
	E = D + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(E))
	s = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	t = c + 580
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = t
	F = 572
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	K = G + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(K))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 8)))
	d = c + 16
	l = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	w = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(l)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	x = c + 580
	*I(p.Add(a, v(u(d))+548)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(w))) = x
	N = 556
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	P = O + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(P))
	*J(p.Add(a, u(d))) = e
	y = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	z = c + 36
	*I(p.Add(a, v(u(d))+4)) = z
	*I(p.Add(a, u(y))) = z
	Q = 12
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	S = R + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(S))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = 30064771072
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 56
	*I(p.Add(a, v(u(c))+1160)) = 504868
	af = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = af
	n = 0
	T = Fn53750(m, c+1152, 18514668, 2, n, n, c+8, c+16, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	Fn57542(m, W+38, ae, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ac = Fn53157(m, c+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.G0 = c + 1168
	return
a:
	Z = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = Fn53157(m, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
b:
	return
}
func Fn54891(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11157136), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18408492, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23287, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18408512, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23288, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18408524, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23289, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18408536, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23290, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18408548, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23291, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18408560, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23292, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18408572, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23293, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18408584, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23294, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn55116(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	a := m.M
	var e, b, f, g, h, d, k, l, n, o, q, r, s, t, w, x i
	var c, y, z, A, B, C, D i
	var E j
	_ = f
	e = m.G0
	b = e - 160
	m.G0 = b
	if base.B2i32(l2&511 == 0) == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	*J(p.Add(a, v(u(b))+16)) = l2
	*I(p.Add(a, v(u(b))+8)) = 6
	f = Fn7950(m, b+24, 393670, 11)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = d
	if d != 0 {
		goto f
	}
	Fn58989(m, 1084109, 513371, 226)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	if c == x {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2412, 4)))
	if y == 0 {
		goto b
	}
	z = Fn57668(m, c+2412, 0, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		goto b
	}
	base.MemoryFill(m, l1+1024, i(0), i(512))
	base.MemoryCopy(m, l1+1072, b+48, i(111))
b:
	B = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+24))
	D = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, C, D&2147483647)
	a = m.M
g:
	m.G0 = b + 160
	return
e:
	Fn58989(m, 1086365, 513371, 217)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < r {
		goto h
	}
	s = *I(p.Add(a, v(u(b))+24))
	t = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, s, t&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
d:
	return
f:
	Fn57285(m, b+8, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, u(b))) = l3
	Fn57288(m, b, l1+512)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57288(m, b, l1+1536)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55173(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11159780), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18409044, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23349, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18409064, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23350, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18409076, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23351, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18409088, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23352, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18409100, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23353, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18409112, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23354, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18409124, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23355, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18409136, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23356, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn55247(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11159912), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18409148, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23369, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18409168, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23370, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18409180, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23371, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18409192, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23372, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18409204, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23373, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18409216, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23374, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18409228, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23375, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18409240, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23376, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn55252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, g, d, s, G, c, h, j, t, H, k, w, x, y, l i
	var z, n, A, B, e, f, K, o, q, L, C, D, E, F, N i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, u(l0)))
	if u((r-b)>>2) < u(l3) {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+4))
	d = g - b
	if u(l3) <= u(d>>2) {
		goto e
	}
	s = l1 + d
	if g == b {
		c = g
		goto f
	}
	if d == 0 {
		goto g
	}
	base.MemoryCopy(m, b, l1, d)
g:
	G = *I(p.Add(a, v(u(l0))+4))
	c = G
f:
	if s == l2 {
		y = c
		goto h
	}
	h = c
	j = s
	t = c
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = H
	k = 4
	w = t + k
	x = j + k
	if x != l2 {
		h = h + k
		j = x
		t = w
		goto i
	}
	y = w
h:
	*I(p.Add(a, v(u(l0))+4)) = c + (y - c)
	return
d:
	if b == 0 {
		n = r
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	Fn9058(m, b)
	a = m.M
	z = 0
	*I(p.Add(a, v(u(l0))+8)) = z
	*J(p.Add(a, u(l0))) = 0
	n = z
j:
	if 1073741824 <= u(l3) {
		goto a
	}
	A = n >> 1
	if u(l3) < u(A) {
		goto k
	}
	B = l3
l:
	if u(n) < 2147483644 {
		goto m
	}
	e = 1073741823
n:
	if 1073741824 <= u(e) {
		goto a
	}
	f = Fn55195(m, l0, e, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+8)) = f + e<<2
	if l1 == l2 {
		F = f
		goto o
	}
	o = l1
	q = f
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = L
	C = 4
	D = q + C
	E = o + C
	if E != l2 {
		o = E
		q = D
		goto p
	}
	F = D
o:
	*I(p.Add(a, v(u(l0))+4)) = F
	return
e:
	l = l2 - l1
	if l2 == l1 {
		goto c
	}
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, b, l1, l)
c:
	*I(p.Add(a, v(u(l0))+4)) = b + l
	return
a:
	Fn55196(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	B = A
	goto l
m:
	e = B
	goto n
b:
	return
}
func Fn55479(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, l, z, P, Q, R, T, U, V, W, X i
	var Y, Z, c, A, C, aa, D, E, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am i
	var an, ao, ap j
	_, _, _, _ = Q, aa, ab, ai
	F = m.G0
	b = F - 8224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 8589948052
	d = 13460
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if q == o {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if H == 0 {
		goto b
	}
	K = Fn11504(m, r, d)
	a = m.M
	h = K
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 483370
	N = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(N+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	aa = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 16
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	ab = Fn9639(m, n, D, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto k
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(b))+16))
	am = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, al, am&2147483647)
	a = m.M
l:
	m.G0 = b + 8224
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	if d < g {
		goto n
	}
	if d < s+g {
		goto o
	}
n:
	t = e + 4
	if t != 0 {
		f = s + f
		e = t
		goto m
	}
	h = 0
	goto c
o:
	w = 0
	x = f + d - g
	if x < w {
		y = w
		goto p
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[28]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	ah = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn15421(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	P = Fn9478(m, z)
	a = m.M
	Q = Fn7953(m, b+16, z, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		X = *I(p.Add(a, v(u(b))+20))
		Y = *I(p.Add(a, v(u(b))+16))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = Z
		A = X
		C = Y
		goto f
	}
	T = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < U {
		goto q
	}
	V = *I(p.Add(a, v(u(b))+16))
	W = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, V, W&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto d
k:
	ad = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ae {
		goto r
	}
	af = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, af, ag&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto d
g:
	D = C
	goto h
i:
	E = A
	goto j
}
func Fn55510(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11162216), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18409396, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23440, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18409416, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23441, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18409428, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23442, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18409440, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23443, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18409452, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23444, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18409464, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23445, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18409476, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23446, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18409488, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23447, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn55542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var s, b, j, e, k, c, f, t, w, l, d, n, x, y, o, z i
	var A, g, B, q, C, D, r, E, F, G, H, K, h i
	_ = H
	s = m.G0
	b = s - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l1
	*J(p.Add(a, v(u(b))+32)) = l3
	j = l0 + 16
	e = 0
	k = 1
	c = 2
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j+e<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = f
	if f == 0 {
		goto g
	}
	t = Fn55613(m, f, l1, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
h:
	h = 0
c:
	m.G0 = b + 48
	return h
i:
	*I(p.Add(a, v(u(b))+28)) = d
	if d == 2 {
		goto d
	}
	if l1 != 1 {
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if x == 1 {
		goto d
	}
j:
	if l1 != 2 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if y != 1 {
		goto e
	}
d:
	*I(p.Add(a, u(b))) = 1
	o = 3634
	Fn52178(m, o, 0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = o
	goto c
b:
	n = 1
	if k&n != 0 {
		e = n
		k = 0
		c = d
		goto f
	}
	goto i
g:
	if c == 2 {
		goto k
	}
	l = c
l:
	d = l
	goto b
a:
	return 0
k:
	l = e
	goto l
e:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18516952, 4)))
	g = Fn55543(m, A, b+44, b+40, b+28, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, u(l5))) = g
	if g != 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+16)) = 424
	q = 1037
	Fn52178(m, q, 0, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = q
	goto c
m:
	D = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(j+D<<2)), 0, 4))) = g
	r = *I(p.Add(a, v(u(b))+44))
	if r != 1 {
		goto n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = E + 1
o:
	G = *I(p.Add(a, u(l5)))
	H = Fn55613(m, G, r, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = F + 1
	goto o
}
func Fn55777(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, l, n, o, q, d, r, s, t, w, x, y, z, e, A i
	var C, D, b, E, F, G, H, J, f, K, L, N, O, P, Q, R i
	var S, T, V, W, g, h, X, Y, Z, aa, ab i
	_, _, _, _, _ = t, D, P, S, X
	j = m.G0
	c = j - 16
	m.G0 = c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if o != 1 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s != 10 {
		goto e
	}
	t = Fn58906(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	z = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	Fn58874(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn58876(m, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18406892, 4)))
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if E != 0 {
		goto g
	}
	F = 0
	base.AtomicStore32_8(m, b, i(5), F)
g:
	G = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if H == G {
		goto h
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if J != -268435456 {
		goto i
	}
h:
	f = 536870912
	K = 0
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(f)))
	if K < L+f {
		goto j
	}
	Fn58989(m, 0, 500378, 399)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58913(m, d, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn58777(m, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
b:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn55782(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
i:
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if V == -536870912 {
		h = 536870912
		goto l
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if W == -805306368 {
		goto m
	}
	g = 1
n:
	h = g
l:
	X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(h)))
	goto b
j:
	O = base.AtomicLoad32_8u(m, b, i(4))
	if O != 1 {
		goto b
	}
	P = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[26])) = T + 1
	goto b
m:
	g = 536870912
	goto n
k:
	return 0
}
func Fn55902(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S i
	var T j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11169580), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	T = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = T
	e = Fn52780(m, 18409772, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23524, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18409792, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23525, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18409804, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23526, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18409816, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23527, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18409828, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23528, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18409840, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23529, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18409852, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23530, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18409864, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23531, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn55957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, y, k, R, S, z, l, n, o, d, q, e, A, r, C, D i
	var E, T, V, s, t, c, w, W, F, X, f, G, J, K, L, Y i
	var Z, N, aa, x, O, ab i
	var P, ac, Q j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	P = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(y)+16) <= v(P) {
		l = g
		n = g
		o = y
		Q = P
		goto b
	}
	k = Fn59052(m, l2, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	z = *I(p.Add(a, v(u(l2))+20))
	ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4))))
	l = z
	n = k
	o = S
	Q = ac
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = o + 16
	d = n + o
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0
	*I(p.Add(a, u(d))) = l2
	q = 1
	*I(p.Add(a, v(u(d))+4)) = q
	if u(q) < u(l1) {
		goto d
	}
	e = q
e:
	A = e * 20
	r = A + 28
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	D = (A + 35) & -8
	if v(base.I64_extend_i32_u(C)+base.I64_extend_i32_u(D)) <= v(Q) {
		s = C
		t = l
		goto f
	}
	E = Fn59052(m, l2, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	s = V
	t = E
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = s + D
	c = t + s
	if r == 0 {
		goto g
	}
	base.MemoryFill(m, c, i(0), r)
g:
	w = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(w)
	*H(p.Add(a, v(u(c))+2)) = h(e)
	*H(p.Add(a, u(c))) = h(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = w
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*H(p.Add(a, v(u(c))+4)) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	Fn53946(m, c, l0, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(d))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	f = X
	G = e
h:
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = J
	K = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = K
	*B(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 1))) = b(J)
	L = G + K
	if L != 0 {
		f = f + 20
		G = L
		goto h
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))))
	Z = Y & 1023
	*H(p.Add(a, v(u(F))+4)) = h(Z)
	return d
c:
	N = *I(p.Add(a, v(u(l2))+20))
	Fn59059(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	x = N
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn59057(m, l2, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if O != 0 {
		x = O
		goto j
	}
i:
	return 0
a:
	return 0
d:
	e = l1
	goto e
}
func Fn56347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, c, D, n, E, F, G, H, J, d, o, e, K, f, q i
	var r, s, t, g, h, k, L, N, w, O, P, x, Q, R, S, T i
	var y, z, U, W, X, Y, Z, l, aa, ab, ac, ad, A, ae, af i
	var B j
	_ = R
	C = m.G0
	b = C - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	n = l0 + 4
	E = *I(p.Add(a, u(l0)))
	Fn56348(m, n, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, u(l0)))
	J = base.I32_div_u_s(l3, H)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(d) < 32769 {
		goto b
	}
	o = 4194304
c:
	if u(d) < 16385 {
		goto d
	}
	e = o
e:
	K = base.I32_rem_u_s(e, d)
	f = base.I32_div_u_s(J, e-K)
	q = i(u(f) >> 2)
	r = 16
	if u(q) < u(r) {
		goto f
	}
	s = r
g:
	if u(f) < 8 {
		goto h
	}
	t = s
i:
	g = l0 + 32
	h = 0
	k = G
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn56346(m, L+k, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = Fn9055(m, 336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = Fn56403(m, w, D, P, h, t, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = x
	R = Fn56412(m, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn56349(m, l0+16, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = h + 1
	z = *I(p.Add(a, u(l0)))
	if u(y) < u(z) {
		h = y
		k = k + 176
		goto j
	}
	U = *I(p.Add(a, v(u(l1))+12))
	B = Fn56413(m, g, c, U, l2, z, base.B2i32(u(f) < 8))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	Z = *I(p.Add(a, v(u(c))+36))
	l = Fn53429(m, Y, Z, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 1
	base.AtomicStore32_8(m, l, i(33), ab)
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l, i(40), 8))), v(B))
	Fn53430(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	Fn56414(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return 10
a:
	return 0
b:
	o = 2097152
	goto c
d:
	e = 1048576
	goto e
f:
	s = q
	goto g
h:
	t = 4
	goto i
k:
	A = Fn9036(m, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 9706628
	Fn9040(m, A, 9706744, 3542)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56596(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, O, c, P, d, Q, j, k, l, R, n, T, U, V, W, X i
	var o, q, r, s, Y, Z, t, aa, ab, w, x, ac, ad, e, ae, af i
	var y, ag, z, A, C, f, ah, ai, D, E, g, F, G, aj, h, J i
	var K, L, N i
	_ = Q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	O = i(*B(p.Add(a, v(u(l0))+14)))
	if O&2 != 0 {
		goto a
	}
	c = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	Q = base.B2i32(d < c)
	if d < c {
		goto b
	}
	j = -137
c:
	k = P + j
	if d < c {
		goto d
	}
	l = -125
e:
	R = i(*B(p.Add(a, v(u(b))+40)))
	n = 8
	T = i(*B(p.Add(a, v(u(b))+41)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	X = i(*B(p.Add(a, v(u(b))+54)))
	o = k - (l + (R<<(uint(n)%32) | T) - (U<<(uint(n)%32) | V) + i(u(W<<1|X<<9+5)>>2))
	if u(k) < u(o) {
		goto f
	}
	q = o
g:
	G = q
h:
	aj = *I(p.Add(a, v(u(l0))+8))
	h = base.I32_div_u_s(G, i(u(aj)>>5)&4095)
	J = 3
	if u(h) < u(J) {
		goto i
	}
	K = J
j:
	if h == 3 {
		goto k
	}
	L = K
l:
	N = L
m:
	return N
a:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	s = r & 255
	Y = i(*B(p.Add(a, v(u(b))+40)))
	Z = i(*B(p.Add(a, v(u(b))+41)))
	t = Y<<8 | Z
	if -1 < r {
		goto n
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	w = t + i(u(s<<8&32512|aa)>>1) + -120
	x = -132
o:
	ac = i(*H(p.Add(a, v(u(l0))+70)))
	ad = i(*H(p.Add(a, v(u(l0))+68)))
	e = *I(p.Add(a, v(u(l0))+64))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
	af = i(*B(p.Add(a, v(u(e))+42)))
	y = -2
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 2))))
	if ag != 0 {
		goto p
	}
	z = y
q:
	A = i(*B(p.Add(a, v(u(l0))+73)))
	if A != 0 {
		goto r
	}
	C = 0
s:
	f = ac*-20 - ad + (ae|af<<8&32512+y)*z + C + -5
	if f < 0 {
		N = 0
		goto m
	}
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	D = x + ai
	E = D - w
	if u(D) < u(E) {
		goto t
	}
	g = E
u:
	if u(g) < u(f) {
		goto v
	}
	F = f
w:
	G = F
	goto h
b:
	j = -132
	goto c
d:
	l = -120
	goto e
f:
	q = c
	goto g
n:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	w = t + i(u(ab<<1|s<<9)>>2) + -125
	x = -137
	goto o
p:
	z = -6
	goto q
r:
	C = i(512) << (uint(A) % 32)
	goto s
t:
	g = ah
	goto u
v:
	F = g
	goto w
i:
	K = h
	goto j
k:
	L = 2
	goto l
}
func Fn56613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, s, e, f, t, w, x, g, y, h, k i
	var z, A, C, c, d, D, E, F i
	var G, H, J j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if l&64 != 0 {
		goto g
	}
	b = *I(p.Add(a, base.MemoryEA(m, 0, 14862148, 4)))
	switch l0 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
c:
	Fn58989(m, 0, 513745, 3350)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
k:
	Fn58989(m, 954996, 513745, 3406)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1471015, 513745, 3302)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return d
e:
	e = 0
	f = Fn56615(m, l2, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l2))+20))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 1))))
	if x&1 != 0 {
		goto l
	}
	g = -137
m:
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(i(u(g+y)>>1)) <= u(f) {
		d = e
		goto b
	}
	h = base.B2i32(b < 2)
	k = Fn56616(m, 36, l0, h, l1, f, l2, l3, l4, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 1000 {
		c = k
		goto n
	}
	A = Fn56616(m, 32801, l0, h, l1, f, l2, l3, l4, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = A
n:
	if c != 10 {
		goto o
	}
	return 1
f:
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	G = j(*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	H = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	J = base.I64_rem_u_s(G*1048577+base.I64_extend_i32_u(i(u(q)>>6))^1653893711, H)
	r = Fn56614(m, o+base.I32_wrap_i64(J)*9120, l3, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = n
		goto b
	}
	goto e
j:
	if 5 < u(b) {
		goto c
	}
	if i(1)<<(uint(b)%32)&11 != 0 {
		goto d
	}
	goto e
i:
	if u(b+-2) < 4 {
		goto f
	}
	if u(b) < 2 {
		goto d
	}
	goto c
h:
	if 5 < u(b) {
		goto c
	}
	if i(1)<<(uint(b)%32)&21 == 0 {
		goto f
	}
	goto d
a:
	return 0
l:
	g = -132
	goto m
o:
	if c == 34 {
		d = e
		goto b
	}
	if c != 1003 {
		goto k
	}
	d = e
	goto b
}
func Fn56985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, d, e, f, c, C, D, g, E, F, G, h, k, l, n i
	var H, o, q, K, r, s, t, w, L, N, x, O, y, z, P, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae j
	_, _ = T, Y
	A = m.G0
	b = A - 32
	m.G0 = b
	d = -1
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-2)), 0, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	if d < C {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	g = 8
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	h = f<<(uint(g)%32) | e
	if h != 0 {
		goto d
	}
	k = F
e:
	l = c + k
	s = l + -3
	t = l + -4
	w = D<<(uint(g)%32) | E
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 3204
	*I(p.Add(a, v(u(b))+16)) = 512797
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ad = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = ad
	x = Fn54415(m, b+24, b+8, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 3
	z = i(u(w) >> (uint(y) % 32))
	Fn56971(m, l0, l0, i(u(L|N<<8)>>(uint(y)%32)), z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn56980(m, l0, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Y = Fn56864(m, x+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, aa+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	m.G0 = b + 32
	return
c:
	n = -5
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 1))))
	o = 8
	q = -4
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 1))))
	r = c + f<<(uint(o)%32) + e
	s = r + q
	t = r + n
	w = H<<(uint(o)%32) | K
	goto f
d:
	k = (G + -1) & (l1 + h)
	goto e
a:
	return
b:
	R = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn56864(m, x+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, V+64)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		{
			m.ExcTag = u(R)
			m.ExcVals[0] = v(ae)
			m.ExcPending = 1
		}
		goto a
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
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, l, z, Q, R, T, U, V, W, X i
	var Y, Z, aa, c, A, C, ab, D, E, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an i
	var ao, ap, aq j
	_, _, _, _ = R, ab, ac, aj
	F = m.G0
	b = F - 8224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294982386
	d = 15090
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if q == o {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if H == 0 {
		goto b
	}
	K = Fn11504(m, r, d)
	a = m.M
	h = K
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = N
	O = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(O+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ab = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 16
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	ac = Fn9639(m, n, D, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < al {
		goto l
	}
	am = *I(p.Add(a, v(u(b))+16))
	an = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, am, an&2147483647)
	a = m.M
l:
	m.G0 = b + 8224
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	if d < g {
		goto n
	}
	if d < s+g {
		goto o
	}
n:
	t = e + 4
	if t != 0 {
		f = s + f
		e = t
		goto m
	}
	h = 0
	goto c
o:
	w = 0
	x = f + d - g
	if x < w {
		y = w
		goto p
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[28]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	ai = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = Fn15421(m, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	Q = Fn9478(m, z)
	a = m.M
	R = Fn7953(m, b+16, z, Q)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		Y = *I(p.Add(a, v(u(b))+20))
		Z = *I(p.Add(a, v(u(b))+16))
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = aa
		A = Y
		C = Z
		goto f
	}
	U = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < V {
		goto q
	}
	W = *I(p.Add(a, v(u(b))+16))
	X = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, W, X&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto d
k:
	ae = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < af {
		goto r
	}
	ag = *I(p.Add(a, v(u(b))+16))
	ah = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto d
g:
	D = C
	goto h
i:
	E = A
	goto j
}
func Fn58305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, f, c, l, n, d, o, q, g, r, h, s, t, w, x, y i
	var z, A, C, e i
	var D j
	k = m.G0
	f = 16
	c = k - f
	m.G0 = c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if l&f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 965
	*I(p.Add(a, v(u(c))+8)) = 503767
	D = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = D
	Fn54405(m, l0, 0, l1, 13, l2, l3, c, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	switch t + -5 {
	case 0, 1, 2:
		e = 2
		goto b
	case 3:
		goto e
	default:
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	z = *I(p.Add(a, v(u(l3))+8))
	switch (y+-1)&z + -99 {
	case 0, 2:
		e = 1
		goto b
	default:
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	e = base.B2i32(A != C)
b:
	m.G0 = c + 16
	return e
c:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 140, 4))) = d
	*B(p.Add(a, v(u(l3))+92)) = b(d)
	*I(p.Add(a, v(u(l3))+84)) = d
	*I(p.Add(a, v(u(l3))+96)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 148, 8))) = 0
	*I(p.Add(a, v(u(l3))+76)) = d
	*I(p.Add(a, v(u(l3))+132)) = 4
	*I(p.Add(a, v(u(l3))+108)) = d
	*I(p.Add(a, v(u(l3))+88)) = l2 & -1048065
	o = *I(p.Add(a, v(u(l0))+20))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 49, 1))))
	if q&128 == d {
		goto f
	}
	g = 0
	Fn54359(m, l0, g, l1, 4, l3, 503767, 967, l4, base.B2i32(l2&35 != g))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l3))+136)) = 0
	*I(p.Add(a, v(u(l3))+128)) = 3
	goto d
a:
	return 0
f:
	h = 0
	Fn54348(m, l0, h, l1, 4, l2, l3, h, 503767, 967, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
e:
	if l2&8192 == 0 {
		goto h
	}
	w = i(*B(p.Add(a, v(u(l0))+33)))
	if w&16 == 0 {
		e = 3
		goto b
	}
h:
	Fn58989(m, 1411802, 503767, 976)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59194(m *base.Module, l0 int32) {
	a := m.M
	var f, F, G, H, g, o, h, b, c, j, J, q, K, L, N, r i
	var O, d, e, s, k, P, Q, R, t, w, S, x, l, T, U, V i
	var y, z, W, X, Y, A, B, Z, C, D, aa, ab, n, ac, ad, ae i
	var E, af i
	_ = aa
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+16)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if o < 2 {
		k = g
		goto d
	}
	h = 1
	b = g
	c = o
	j = 4
e:
	if c <= h {
		d = b
		e = c
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(J+j)), 0, 4)))
	if q == 0 {
		d = b
		e = c
		goto b
	}
	K = Fn60245(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn60393(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+84))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = r
	e = O
b:
	s = h + 1
	if s < e {
		h = s
		b = d
		c = e
		j = j + 4
		goto e
	}
	k = d
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	*I(p.Add(a, v(u(l0))+84)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if w == t {
		goto f
	}
	Fn60395(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	x = 0
	*I(p.Add(a, v(u(l0))+88)) = x
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if l == x {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	m.T0[U].(func(*base.Module, i))(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	y = 0
	*I(p.Add(a, v(u(l0))+108)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if z == y {
		goto h
	}
	W = Fn60245(m, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn60393(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	A = 0
	*I(p.Add(a, v(u(l0))+124)) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if B == A {
		goto i
	}
	Fn60393(m, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	C = 0
	*I(p.Add(a, v(u(l0))+132)) = C
	D = *I(p.Add(a, v(u(l0))+4))
	if D == C {
		goto j
	}
	aa = Fn60589(m, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
j:
	n = *I(p.Add(a, v(u(l0))+8))
	if n == 0 {
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if E == 0 {
		goto l
	}
	Fn60054(m, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+140)) = 0
l:
	return
a:
	return
}
func Fn59210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, d, t, e, w, f, g, k, x, y, z, A, C, D, E i
	var F, G, K, L, N, O, P, l, Q, R, S, n i
	var o, T, U, V, W, q, r j
	_, _, _, _ = A, E, K, O
	c = m.G0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 8))) = o
	s = 2
	*H(p.Add(a, v(u(l0))+284)) = h(s)
	*I(p.Add(a, v(u(l0))+352)) = 11535592
	*I(p.Add(a, v(u(l0))+280)) = 11515044
	*I(p.Add(a, u(l0))) = 11201752
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+364)), 0, 8))) = o
	d = l0 + 352
	Fn60644(m, d, 8, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = Fn60621(m, l0+388, 24359, 0, 8, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = 11533292
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	g = 0
	k = Fn60621(m, l0+412, g, g, 8, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = f
	Fn59254(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	q = -1
	*J(p.Add(a, v(u(l0))+48)) = q
	r = 0
	*J(p.Add(a, v(u(l0))+16)) = r
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*J(p.Add(a, v(u(l0))+40)) = r
	*J(p.Add(a, v(u(l0))+32)) = 1
	l = 0
	*H(p.Add(a, v(u(l0))+24)) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 8))) = q
	Q = 1
	*B(p.Add(a, v(u(l0))+26)) = b(Q)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 8))) = 4294967295
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+268)) = R | -2147483648
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l < S {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	if n < 1 {
		goto d
	}
	*I(p.Add(a, u(l2))) = n
d:
	return l0
a:
	N = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn60353(m, l0+280)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
f:
	return 0
b:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn60645(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	D = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn60622(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
e:
	z = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn60622(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
}
func Fn59232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, w, x, y, z, A, h, B, C, D, E, F, k, l, G, H i
	var K, L, c, e, n, N, O, d, o, P, Q, f, q, R, S, T i
	var U, r, s, V, W, X, t, g, Y i
	var Z, aa j
	b = Fn59229(m, l0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn59230(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn59230(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn59230(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	if A < 0 {
		goto g
	}
	h = 1
h:
	B = Fn59217(m, l0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn59225(m, l0, l1, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if b < 0 {
		goto b
	}
	if l <= b {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+b<<3)), 0, 8))) = base.I64_extend_i32_s(D)
b:
	H = Fn59225(m, l0, 31, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b < -1 {
		d = e
		goto c
	}
	n = b + 1
	if e <= n {
		d = e
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+n<<3)), 0, 8))) = base.I64_extend_i32_s(H)
	O = *I(p.Add(a, v(u(c))+4))
	d = O
c:
	if b < -2 {
		f = d
		goto d
	}
	o = b + 2
	if d <= o {
		f = d
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Z = j(*I(p.Add(a, v(u(l0))+380)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+o<<3)), 0, 8))) = Z
	Q = *I(p.Add(a, v(u(c))+4))
	f = Q
d:
	if b < -3 {
		goto e
	}
	q = b + 3
	if f <= q {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aa = j(*I(p.Add(a, v(u(l0))+384)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R+q<<3)), 0, 8))) = aa
e:
	S = Fn59225(m, l0, l2, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn59223(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+380))
	if 16777215 < u(r) {
		goto i
	}
	s = *I(p.Add(a, v(u(l0))+384))
	if s < 16777216 {
		t = r
		g = s
		goto j
	}
i:
	Fn59216(m, l0, 66311)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+384))
	X = *I(p.Add(a, v(u(l0))+380))
	t = X
	g = W
j:
	if g == -1 {
		goto f
	}
	if t <= g {
		goto f
	}
	Fn59216(m, l0, 66313)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	return
a:
	return
g:
	h = 2
	goto h
}
func Fn59489(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, x, h, y, c, z, A, B, j, d, C i
	var D, E, l, e, F, G, H, n, f, J, K, L, g, N, o, O i
	var P, Q, R, S i
	_, _ = w, C
	q = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11254592
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if b == l0+168 {
		goto c
	}
	if b == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+164)) = 0
	w = Fn60589(m, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+128))
	if h == 0 {
		goto e
	}
	Fn59768(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+128)) = 0
e:
	c = *I(p.Add(a, v(u(l0))+144))
	if c == 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	m.T0[A].(func(*base.Module, i))(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
f:
	j = 0
	*I(p.Add(a, v(u(l0))+144)) = j
	d = *I(p.Add(a, v(u(l0))+148))
	if d == j {
		goto h
	}
	C = Fn60645(m, d+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn60393(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
h:
	l = 0
	*I(p.Add(a, v(u(l0))+148)) = l
	e = *I(p.Add(a, v(u(l0))+152))
	if e == l {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	n = 0
	*I(p.Add(a, v(u(l0))+152)) = n
	f = *I(p.Add(a, v(u(l0))+156))
	if f == n {
		goto j
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	*I(p.Add(a, v(u(l0))+156)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if g == 11206224 {
		goto d
	}
	N = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if o == N {
		goto k
	}
	O = *I(p.Add(a, k[29]))
	m.T0[o].(func(*base.Module, i, i))(m, O, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
d:
	*I(p.Add(a, v(u(l0))+196)) = 0
	R = Fn59267(m, l0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return R
	}
a:
	return 0
k:
	Fn9058(m, g)
	a = m.M
	goto d
b:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto a
	goto a
}
func Fn59651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, b, E, l, F, G, n, o, H, J, K, L, d, N, O i
	var e, q, r, P, f, s, t, Q, R, S, g, w, x, y, T, U i
	var V, z, W, X, h, A, Y, Z, aa, ab, k, ac, B, ad, ae, af i
	var C i
	var ag j
	_ = H
	D = m.G0
	c = D - 16
	m.G0 = c
	b = Fn60392(m, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = 0
	F = Fn60154(m, l, l, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	*I(p.Add(a, u(b))) = F
	o = 8
	H = Fn60621(m, b+o, 24359, n, o, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = b
	d = l0 + 52
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < N {
		B = b
		goto d
	}
	O = *I(p.Add(a, v(u(l0))+32))
	e = 0
	q = 1
	r = Fn60026(m, O, e, q, q, e, e, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r < 0 {
		goto e
	}
	f = r
	s = 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if t == 1 {
		goto g
	}
	Q = *I(p.Add(a, v(u(l0))+52))
	Fn59688(m, l0, s, f, t&65535, Q, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	S = *I(p.Add(a, v(u(l0))+32))
	g = 1
	w = f + g
	x = 0
	y = Fn60026(m, S, w, g, g, x, x, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if -1 < y {
		f = y
		s = w
		goto f
	}
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	z = 1
	W = Fn60161(m, V, z, z, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = W
	A = *I(p.Add(a, u(h)))
	if A == 0 {
		k = h
		goto h
	}
	Y = Fn60156(m, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn60393(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(d)))
	k = ab
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	ac = *I(p.Add(a, u(l1)))
	if ac < 1 {
		goto i
	}
	B = k
d:
	ad = Fn59642(m, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn60393(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 0
i:
	m.G0 = c + 16
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 7
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 0
	C = l0 + 52
	goto j
a:
	return
b:
	K = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
}
func Fn59653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, D, E, o, F, G, J, K, d, e, L, N, O, P, Q i
	var R, S, f, T, g, c, q, U, V, W, k, X, Y, r, s, Z i
	var aa, t, ab, w, ac, ad, ae, x, af, y, l, n, z, ag, A, ah i
	var ai, j i
	C = m.G0
	b = C - 16
	m.G0 = b
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(l2) < u(D) {
		g = l1
		c = l2
		goto b
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
	if u(l2) < u(E) {
		goto e
	}
	if 64511 < u(l2) {
		goto f
	}
	o = 0
g:
	F = Fn59637(m, l3, l1, o&255, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = F
c:
	m.G0 = b + 16
	return j
b:
	q = i(*H(p.Add(a, v(u(l0))+10)))
	if u(q) <= u(c) {
		goto h
	}
	U = Fn59637(m, l3, g, 0, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = U
	goto c
e:
	J = i(*H(p.Add(a, v(u(l0))+26)))
	if u(J) <= u(l2) {
		g = l1
		c = l2
		goto b
	}
	K = i(*H(p.Add(a, v(u(l0))+24)))
	d = l1 + i(u(l2)>>3) - K
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 65535 < u(d) {
		goto i
	}
	N = *I(p.Add(a, u(e)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+i(u(d)>>5)&134217726)), 0, 2))))
	f = d&63 + O
d:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+f<<1)), 0, 2))))
	g = d
	c = T
	goto b
f:
	o = i(u(l2) >> 1)
	goto g
a:
	return 0
i:
	if 1114111 < u(d) {
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if d < P {
		goto k
	}
	Q = *I(p.Add(a, v(u(e))+12))
	f = Q + -2
	goto d
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	f = S + -1
	goto d
k:
	R = Fn60021(m, e, d)
	a = m.M
	f = R
	goto d
h:
	if c == q {
		goto l
	}
	W = i(*H(p.Add(a, v(u(l0))+12)))
	if c != W|1 {
		goto m
	}
l:
	k = g + -44032
	X = base.I32_div_s(k, i(588))
	Y = X + 4352
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 2))) = h(Y)
	r = 28
	s = base.I32_div_s(k, r)
	Z = base.I32_rem_s(s, i(21))
	aa = Z + 4449
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(aa)
	t = k - s*r
	if t != 0 {
		goto n
	}
	w = b + 14
o:
	ac = Fn59639(m, l3, b+10, w, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = ac
	goto c
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	x = i(*H(p.Add(a, v(u(l0))+26)))
	af = i(*H(p.Add(a, v(u(l0))+22)))
	if u(c) < u(x) {
		goto p
	}
	y = c - x + af
q:
	l = ae + y&65534
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	z = 0
	if n&128 == z {
		A = z
		goto r
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-1)), 0, 1))))
	A = ag
r:
	ah = Fn59634(m, l3, l+2, n&31, 1, A&255, i(u(n)>>8), l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = ah
	goto c
n:
	ab = t + 4519
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(ab)
	w = b + 16
	goto o
p:
	y = c
	goto q
}
func Fn61141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) float64 {
	a := m.M
	var y, e, z, n, A, C, D, o, E, F, G, J, f, K, L, N i
	var O, b, P, Q, R, c, T, U i
	var t, q, r, s, k, l d
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, w, g, ax, ay j
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO j
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, x, h j
	y = m.G0
	e = y - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	if l5 != -1 {
		goto f
	}
	l = d(0.5)
d:
	m.G0 = e + 16
	return l
f:
	t = d(-1)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	n = Fn61133(m, l0, l1, l5, 3, z, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	if n == 0 {
		l = t
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	o = m.T0[D].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, l0, l1, n, l2, l3, l4, e+4, C, e+11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if -1 < F {
		f = 0
		goto g
	}
	G = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 300, 4)))
	f = J
g:
	K = *I(p.Add(a, v(u(e))+4))
	L = Fn61142(m, l0, l1, n, K, e+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	if o == 0 {
		goto h
	}
	if o == 32738 {
		l = t
		goto d
	}
	if o < 1 {
		goto i
	}
	if f == 0 {
		k = d(1)
		goto a
	}
i:
	O = *I(p.Add(a, v(u(e))+4))
	b = O - f
	switch f + -1 {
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
	default:
		w = -1
	}
q:
	g = w
b:
	q = Fn61141(m, l0, l1, l2, l3, l4, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	if base.F64_lt(q, d(0)) == 0 {
		k = q
		goto a
	}
	l = q
	goto d
e:
	return d(0)
a:
	U = *I(p.Add(a, v(u(e))+12))
	l = base.F64_div(base.F64_add(k, base.F64_convert_i32_u(L)), base.F64_convert_i32_u(U+1))
	goto d
h:
	r = d(1)
	if l4&1 == 0 {
		k = r
		goto a
	}
	if f == 0 {
		k = r
		goto a
	}
	if l3 != 2224 {
		goto r
	}
	Q = i(*H(p.Add(a, v(u(l1))+6)))
	if Q&17 == 1 {
		k = r
		goto a
	}
r:
	R = *I(p.Add(a, v(u(e))+4))
	c = R - f
	switch f + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	default:
		x = -1
	}
z:
	h = x
c:
	s = Fn61141(m, l0, l1, l2, l3, 1, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if base.F64_lt(s, d(0)) != 0 {
		l = s
		goto d
	}
	k = s
	goto a
j:
	aw = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	w = aw << 10
	goto q
k:
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	g = au<<18 | av<<10
	goto b
l:
	ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	as = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	at = j(*B(p.Add(a, u(b))))
	g = ar<<18 | as<<10 | at<<26
	goto b
m:
	an = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	ao = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	ap = j(*B(p.Add(a, v(u(b))+1)))
	aq = j(*B(p.Add(a, u(b))))
	g = an<<18 | ao<<10 | ap<<26 | aq<<34
	goto b
n:
	ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	ak = j(*B(p.Add(a, v(u(b))+2)))
	al = j(*B(p.Add(a, v(u(b))+1)))
	am = j(*B(p.Add(a, u(b))))
	g = ai<<18 | aj<<10 | ak<<26 | al<<34 | am<<42
	goto b
o:
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	ae = j(*B(p.Add(a, v(u(b))+3)))
	af = j(*B(p.Add(a, v(u(b))+2)))
	ag = j(*B(p.Add(a, v(u(b))+1)))
	ah = j(*B(p.Add(a, u(b))))
	g = ac<<18 | ad<<10 | ae<<26 | af<<34 | ag<<42 | ah<<50
	goto b
p:
	V = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	W = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	X = j(*B(p.Add(a, v(u(b))+4)))
	Y = j(*B(p.Add(a, v(u(b))+3)))
	Z = j(*B(p.Add(a, v(u(b))+2)))
	aa = j(*B(p.Add(a, v(u(b))+1)))
	ab = j(*B(p.Add(a, u(b))))
	g = V<<18 | W<<10 | X<<26 | Y<<34 | Z<<42 | aa<<50 | ab<<58
	goto b
s:
	aY = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	x = aY << 10
	goto z
t:
	aW = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	aX = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	h = aW<<18 | aX<<10
	goto c
u:
	aT = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	aU = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aV = j(*B(p.Add(a, u(c))))
	h = aT<<18 | aU<<10 | aV<<26
	goto c
v:
	aP = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	aR = j(*B(p.Add(a, v(u(c))+1)))
	aS = j(*B(p.Add(a, u(c))))
	h = aP<<18 | aQ<<10 | aR<<26 | aS<<34
	goto c
w:
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aM = j(*B(p.Add(a, v(u(c))+2)))
	aN = j(*B(p.Add(a, v(u(c))+1)))
	aO = j(*B(p.Add(a, u(c))))
	h = aK<<18 | aL<<10 | aM<<26 | aN<<34 | aO<<42
	goto c
x:
	aE = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aF = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aG = j(*B(p.Add(a, v(u(c))+3)))
	aH = j(*B(p.Add(a, v(u(c))+2)))
	aI = j(*B(p.Add(a, v(u(c))+1)))
	aJ = j(*B(p.Add(a, u(c))))
	h = aE<<18 | aF<<10 | aG<<26 | aH<<34 | aI<<42 | aJ<<50
	goto c
y:
	ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	ay = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	az = j(*B(p.Add(a, v(u(c))+4)))
	aA = j(*B(p.Add(a, v(u(c))+3)))
	aB = j(*B(p.Add(a, v(u(c))+2)))
	aC = j(*B(p.Add(a, v(u(c))+1)))
	aD = j(*B(p.Add(a, u(c))))
	h = ax<<18 | ay<<10 | az<<26 | aA<<34 | aB<<42 | aC<<50 | aD<<58
	goto c
}
func Fn61230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, b, s, t, w, S, T, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, ae, af, n, x, o, d, ag, ah, q, ai, e, g, y, aj, z i
	var c, A, ak, al, C, D, am, j, E, an, F, G, ao, k, K, ap i
	var aq, L, ar, N, as, at, au, r, O, f, av, aw, ax, P, ay, Q i
	var l i
	R = m.G0
	b = R - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	s = 1
	t = l2 << 2
	if l2 != 0 {
		goto e
	}
	w = 0
f:
	Fn61236(m, l1, l1+t, b+8, w, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	if T != 0 {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	V = Fn52143(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+960))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 708, 4)))
	aa = Fn52065(m, l4, V, 770387, 65536, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		l = s
		goto b
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8))) = base.I64_extend_i32_u(l2)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = *I(p.Add(a, u(l4)))
	af = *I(p.Add(a, v(u(l4))+28))
	*J(p.Add(a, u(l3))) = base.I64_extend_i32_s(ad + ae - af)
	if l2 == 0 {
		goto h
	}
	n = l1
	x = t
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6, 1))))
	if ag&40 != 0 {
		goto j
	}
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 14, 2))))
	k = ah
k:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(k)
	K = *I(p.Add(a, v(u(l4))+40))
	ap = *I(p.Add(a, v(u(l4))+44))
	if u(ap) < u(K+2) {
		goto l
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))) = h(k)
	aq = *I(p.Add(a, v(u(l4))+40))
	L = aq + 2
	*I(p.Add(a, v(u(l4))+40)) = L
	r = L
	O = k
m:
	f = O & 65535
	av = *I(p.Add(a, v(u(l4))+44))
	if u(av) < u(r+f) {
		goto n
	}
	if f == 0 {
		goto o
	}
	base.MemoryCopy(m, r, d, f)
o:
	aw = *I(p.Add(a, v(u(l4))+40))
	*I(p.Add(a, v(u(l4))+40)) = aw + f
c:
	Q = x + -4
	if Q != 0 {
		n = n + 4
		x = Q
		goto i
	}
h:
	l = 0
b:
	m.G0 = b + 16
	return l
e:
	w = 62 - base.I32_clz(l2)<<(uint(s)%32)
	goto f
a:
	return 0
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 1))))
	if ai != 0 {
		goto p
	}
	F = q
	G = d
q:
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 2))))
	k = G - d + ao
	goto k
p:
	e = q
	g = d
r:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+14)), 0, 2))))
	if y&16 != 0 {
		goto s
	}
	c = g
t:
	if y&41 == 0 {
		goto u
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if A == 255 {
		goto v
	}
	C = A
	D = 1
w:
	j = c + D + C
d:
	E = e + 28
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 1))))
	if an != 0 {
		e = E
		g = j
		goto r
	}
	F = E
	G = j
	goto q
s:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	z = g + 1
	if aj == 0 {
		j = z
		goto d
	}
	c = z
	goto t
u:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 2))))
	j = c + am
	goto d
v:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	C = ak<<8 | al
	D = 3
	goto w
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 92, 4)))
	N = m.T0[ar].(func(*base.Module, i, i, i) i)(m, l4, b+14, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if N != 0 {
		l = N
		goto b
	}
	at = *I(p.Add(a, v(u(l4))+40))
	au = i(*H(p.Add(a, v(u(b))+14)))
	r = at
	O = au
	goto m
n:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 92, 4)))
	P = m.T0[ax].(func(*base.Module, i, i, i) i)(m, l4, d, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if P != 0 {
		l = P
		goto b
	}
	goto c
	goto c
}
func Fn61840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, y, j, z, A, d, l, C, D, f, E, n, F, G, g i
	var o, H, q, h, r, J, K, L, N, s, O, t, P, Q, w, R i
	var S, e i
	_, _, _ = F, P, R
	x = m.G0
	c = x - 528
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = l1
	if l3 != 0 {
		goto a
	}
	y = Fn9478(m, l2)
	a = m.M
	j = 0
	*B(p.Add(a, v(u(c))+8)) = b(j)
	*I(p.Add(a, v(u(c))+520)) = j
	z = Fn61836(m, l2, y, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto e
	}
	d = *I(p.Add(a, v(u(c))+520))
	if 511 < u(d+-1) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4))) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, l1+24, c+8, d)
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if l != 0 {
		g = l
		goto d
	}
	C = 0
	D = i(*B(p.Add(a, base.MemoryEA(m, 0, 18695388, 1))))
	if D == C {
		goto g
	}
	f = Fn52043(m, 18695284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+468)) = f
	if f != 0 {
		g = f
		goto d
	}
g:
	n = 1
	F = 0
	G = *I(p.Add(a, k[30]))
	*I(p.Add(a, k[30])) = G + n
	e = n
c:
	m.G0 = c + 528
	return e
e:
	w = 1
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18548520, 4)))
	*I(p.Add(a, k[30])) = S + w
	e = w
	goto c
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4))) = 0
	goto a
d:
	o = Fn52057(m, 18695264, g, c+524)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4))), u(q))
	if o == q {
		e = 0
		goto c
	}
	h = *I(p.Add(a, v(u(c))+524))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	J = 0
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	L = K & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(L))
	N = base.AtomicLoad32_8u(m, r, J)
	if N != 1 {
		goto h
	}
	s = 0
	base.AtomicStore32_8(m, r, s, s)
h:
	O = base.AtomicLoad32_8u(m, i(0), i(18548525))
	if O != 1 {
		goto i
	}
	t = 0
	base.AtomicStore32_8(m, t, i(18548525), t)
i:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18548520, 4)))
	*I(p.Add(a, k[30])) = Q + 1
	e = o
	goto c
}
func Fn61944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, T, e, f, V, w, g, o, W, X, Y, x, Z, y, z, aa i
	var A, ab, ac, ad, C, ae, D, af, E, q, F, r, c, s, d, G i
	var J, K, L, j, l, N, O, ag, P, ah, ai, n, aj, ak, b, al i
	var am, an, ao, Q, ap, aq, ar, R, as, at, au, av, aw, t i
	_ = as
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18699096, 4)))
	if T == S {
		goto d
	}
	e = 164
	f = 1
e:
	V = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	g = w + e
	o = g + -8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W == V {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	if x != 0 {
		goto g
	}
	y = 0
h:
	if u(y+-1) < u(X) {
		z = 136
		goto i
	}
f:
	z = 128
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w+z+e+-140)), 0, 4)))
	if aa != l1 {
		goto j
	}
	A = g + -140
	ab = *I(p.Add(a, u(o)))
	if ab == 0 {
		q = A
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if C != 0 {
		goto l
	}
	D = 0
m:
	af = *I(p.Add(a, u(o)))
	if u(D+-1) < u(ac) {
		goto n
	}
	E = A
o:
	q = E
k:
	if l1 != 0 {
		goto p
	}
	P = 0
q:
	if P == 0 {
		t = f
		goto a
	}
j:
	ah = *I(p.Add(a, k[31]))
	if u(f) < u(ah) {
		e = e + 256
		f = f + 1
		goto e
	}
d:
	ai = 0
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(18701372), 4))), base.Ui32(i(1))))
	aj = *I(p.Add(a, k[31]))
	if u(aj) <= u(n) {
		goto r
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = ak + n<<8
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn61902(m, b, l0, l1, al, am, an, 3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = Q
	*H(p.Add(a, v(u(b))+4)) = h(Q)
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18701320, 4)))
	*I(p.Add(a, v(u(b))+20)) = ap + n
	aq = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = aq & 37
	Fn61903(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	R = 1
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4))), base.Ui32(R)))
	return n + R
a:
	return t
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1968, 4)))
	y = Z
	goto h
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1968, 4)))
	D = ae
	goto m
n:
	E = af
	goto o
p:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if F != 0 {
		goto s
	}
	N = l0
	O = 0
t:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	P = O - ag
	goto q
s:
	r = q + 1
	c = l0
	s = l1 + -1
	d = F
u:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != G {
		j = c
		l = d
		goto b
	}
	if G == 0 {
		j = c
		l = d
		goto b
	}
	if s == 0 {
		j = c
		l = d
		goto b
	}
	J = 1
	K = c + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L != 0 {
		r = r + J
		c = K
		s = s + -1
		d = L
		goto u
	}
	j = K
	l = 0
b:
	N = j
	O = l & 255
	goto t
r:
	at = 0
	au = i(*B(p.Add(a, k[32])))
	if au != 1 {
		t = at
		goto a
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18699100, 4)))
	*I(p.Add(a, k[33])) = aw + 1
	t = av
	goto a
c:
	return 0
}
func Fn61958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, H, c, l, J, K, j, L, h, n, N, O, o, P, d, Q i
	var R, q, e, r, s, S, T, V, t, W, w, k, x, f, y, z i
	var X, Y, Z, A, aa, C, D, E, ab, ac, ad, ae, F, af, G, ag i
	_ = Q
	g = 0
	H = m.G0
	c = H - 400
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = g
	*B(p.Add(a, v(u(c))+8)) = b(g)
	*I(p.Add(a, v(u(c))+200)) = g
	*B(p.Add(a, v(u(c))+204)) = b(g)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if l != 0 {
		h = l
		goto f
	}
	J = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18701336, 1))))
	if K == J {
		goto b
	}
	j = Fn52043(m, 18701204)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+472)) = j
	if j == 0 {
		goto b
	}
	h = j
f:
	if l1 != 0 {
		goto g
	}
	n = 4
h:
	*B(p.Add(a, v(u(c))+4)) = b(n)
	Fn61976(m, c+8, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn61977(m, c+204, l4, l5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = Fn52062(m, 18701184, h, c+4, 396)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(o) < 2 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = Fn52061(m, 18701184, h, d+8, 396)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = 0
	e = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, d, i(416), 4))), base.Ui32(q)))
	if e == q {
		goto d
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 328, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 332, 4)))
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	T = S & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(T))
	V = base.AtomicLoad32_8u(m, s, r)
	if V != 1 {
		goto i
	}
	t = 0
	base.AtomicStore32_8(m, s, t, t)
i:
	W = base.AtomicLoad32_8u(m, i(0), i(18592613))
	if W != 1 {
		goto d
	}
	w = 0
	base.AtomicStore32_8(m, w, i(18592613), w)
d:
	k = 0
j:
	x = 0
	f = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, d+420+k, i(0), 4))), base.Ui32(x)))
	if f == x {
		goto e
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 336, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 340, 4)))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	Y = X & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(Y))
	Z = base.AtomicLoad32_8u(m, z, y)
	if Z != 1 {
		goto k
	}
	A = 0
	base.AtomicStore32_8(m, z, A, A)
k:
	aa = base.AtomicLoad32_8u(m, i(0), i(18609177))
	if aa != 1 {
		goto e
	}
	C = 0
	base.AtomicStore32_8(m, C, i(18609177), C)
e:
	D = k + 4
	if D != 260 {
		k = D
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 408, 4)))
	ab = 0
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	ad = ac & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(ad))
	ae = base.AtomicLoad32_8u(m, E, ab)
	if ae != 1 {
		goto l
	}
	F = 0
	base.AtomicStore32_8(m, E, F, F)
l:
	af = base.AtomicLoad32_8u(m, i(0), i(18576049))
	if af != 1 {
		goto c
	}
	G = 0
	base.AtomicStore32_8(m, G, i(18576049), G)
c:
	ag = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(8), 4))), u(ag))
b:
	m.G0 = c + 400
	return
a:
	return
g:
	n = 6
	goto h
}
func Fn62796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, q, e, k, c, f, r, s, t, g, w, l, n, x, y, z i
	var A, C, E, F, G, K, L, N, O, P, Q, R, S, T, V, W i
	var X, Y, Z, aa, ab, o i
	var ac, ad, ae, af, ag j
	var ah, ai d
	_, _, _, _, _, _ = A, G, O, S, X, Z
	h = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == h {
		goto c
	}
	c = k
	f = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = r
f:
	n = l & 65535
	switch n {
	case 0, 1:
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
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o != 0 {
		c = o
		f = f + 4
		goto d
	}
c:
	m.G0 = e + 16
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(g)>>3))), 0, 1))))
	if i(u(w)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	l = g
	goto f
m:
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 7552, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ah
	Z = Fn10754(m, c, e+8, d(1.7976931348623157e+308))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(c))+4))
	ai = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = ai
	goto a
l:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7544, 8)))
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, j, i) i)(m, c, ag, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
k:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7536, 8)))
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	S = m.T0[R].(func(*base.Module, i, j, i) i)(m, c, af, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
j:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7528, 8)))
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, j, i) i)(m, c, ae, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
i:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7520, 8)))
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	G = m.T0[F].(func(*base.Module, i, j, i) i)(m, c, ad, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
h:
	ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 7512, 4))))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, c, ac, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	Fn63359(m, l0+24, n, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
b:
	return 0
}
func Fn62876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, c, f, x, y, z, g, A, o, q, C, D, E, k, F i
	var G, r, s, t, K, L, N, O, P, Q, R, T, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, w i
	var d, ak, al, am j
	_, _, _ = Y, ad, ah
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if n == l {
		goto e
	}
	c = n
	f = l3 + 4
f:
	if l4 == 0 {
		goto g
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = x
h:
	q = o & 65535
	switch q {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		e = l0 + 424
		goto b
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
	Fn63370(m, l0+464, q+-8, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if w != 0 {
		c = w
		f = f + 4
		goto f
	}
e:
	return 0
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(g)>>3))), 0, 1))))
	if i(u(A)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	o = g
	goto h
b:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, j, i) i)(m, c, am, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	goto a
o:
	e = l0 + 456
	goto b
n:
	e = l0 + 448
	goto b
m:
	e = l0 + 440
	goto b
l:
	e = l0 + 432
	goto b
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i, i) i)(m, c, l0+224, aa, 16044356)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto a
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, c, l0+28, V, 16044356)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto a
i:
	d = j(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if d == 0 {
		goto p
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch C + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	case 7:
		goto u
	}
c:
	goto a
p:
	r = 0
	s = *I(p.Add(a, v(u(c))+12))
	if s == r {
		goto v
	}
	t = s + r
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	N = K | L
	*B(p.Add(a, u(t))) = b(N)
w:
	goto a
u:
	G = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = d
	goto c
t:
	F = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = u(d)
	goto c
s:
	k = *I(p.Add(a, v(u(c))+4))
	ak = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(ak)
	al = j(v(d) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(al)
	*B(p.Add(a, u(k))) = b(d)
	goto c
r:
	E = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))) = h(d)
	goto c
q:
	D = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(d)
	goto c
v:
	O = i(*B(p.Add(a, v(u(c))+16)))
	if O != 1 {
		goto x
	}
	P = 1
	*B(p.Add(a, v(u(c))+17)) = b(P)
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = T
x:
	goto w
d:
	return 0
}
func Fn64456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, Q, b, e, R, S, j, x, y, k, l, n, z, A, C i
	var D, E, o, c, d, T, F, U, V, W, X, Y, G, Z, aa, ab i
	var H, ac, J, K, ad, ae, af, L, ag, N, f, g, ah, q, ai, aj i
	var ak, al, am, O, an, ao, ap, aq, r, s, P, ar, as, at, au, h i
	t = 1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if Q == t {
		return 0 - (w^1)&255
	}
	if w&1 != 0 {
		h = t
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b == e {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = S
	d = R
g:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	switch T {
	case 0:
		goto h
	case 1:
		f = b
		g = e
		goto c
	case 2:
		goto i
	default:
	}
	Fn52199(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return h
f:
	j = 0
	if b == j {
		h = j
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	k = 0
	if b == k {
		o = k
		goto d
	}
	l = x
	n = y
	z = b
j:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if A != C {
		goto k
	}
	D = 1
	E = z + -1
	if E != 0 {
		l = l + D
		n = n + D
		z = E
		goto j
	}
	o = k
d:
	if o == 0 {
		h = j
		goto b
	}
	c = x
	d = y
	goto g
k:
	o = A - C
	goto d
c:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))))
	if ah != 1 {
		r = f
		s = g
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	if ai != 1 {
		r = f
		s = g
		goto e
	}
	aj = *I(p.Add(a, v(u(q))+108))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, q, c, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+4))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, O, d, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = al
	s = ap
e:
	P = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i, i, i) i)(m, P, c, r, d, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = at
	goto b
i:
	G = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	H = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, G, c, c+b, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if u(H) < u(b) {
		goto l
	}
	J = b
m:
	K = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, v(u(l0))+12))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	L = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, K, d, d+e, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if u(L) < u(e) {
		goto n
	}
	N = e
o:
	f = J
	g = N
	goto c
h:
	F = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 200, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, F, c, d)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return W
	}
a:
	return 0
l:
	J = H
	goto m
n:
	N = L
	goto o
}
func Fn64744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, o, q, r, g, s, t, w, d, h, x, y, j, z i
	var A, f, B, C, D, k, E, F, G, H, K, L, N, l, e, O i
	var P, Q i
	_, _ = E, P
	n = m.G0
	b = n - 80
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = c
	base.MemoryFill(m, b+36, i(0), i(40))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = o
	*I(p.Add(a, v(u(c))+184)) = b + 32
	*I(p.Add(a, v(u(b))+28)) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	q = Fn46814(m, c, b+20, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	g = 1815
	*I(p.Add(a, u(b))) = 1000233
	Fn52178(m, g, 0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = g
d:
	e = *I(p.Add(a, v(u(b))+20))
	if e == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+24)) = e
	O = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, e, O-e)
	a = m.M
e:
	P = Fn46843(m, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.G0 = b + 80
	return l
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *I(p.Add(a, v(u(b))+24))
	w = *I(p.Add(a, v(u(b))+20))
	d = w
f:
	if d == t {
		l = 0
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	j = h + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	f = m.T0[A].(func(*base.Module, i) i)(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if D < 0 {
		goto g
	}
	k = f
h:
	E = Fn7951(m, b+8, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15182(m, l1, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, v(u(b))+8))
	L = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	d = d + 4
	goto f
g:
	k = C
	goto h
b:
	return 0
}
func Fn64972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, A, n, e, o, q, B, C, r, s, t, D, E, w i
	var F, G, x, y, H, K, c, L, N, f, O, g, P, h, Q, R i
	var S, T, U, V, W, z, d i
	var X j
	_ = S
	k = m.G0
	l = 48
	b = Fn52206(m, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 1
	if l1 == 0 {
		d = n
		goto b
	}
	if b == 0 {
		d = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 896, 4)))
	if o != 0 {
		r = o
		goto d
	}
	q = Fn28607(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 896, 4))) = q
	r = q
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s + 8
	t = Fn52206(m, 24, 48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = t
	if t == 0 {
		goto e
	}
	w = Fn52206(m, 8192, 48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	if w != 0 {
		goto f
	}
e:
	y = 0
	Fn52178(m, 3950, y, y)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if c == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn52152(m, L)
	a = m.M
	N = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, N)
	a = m.M
	Fn9058(m, c)
	a = m.M
g:
	Fn9058(m, b)
	a = m.M
	return 1
b:
	return d
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = z
	*I(p.Add(a, v(u(b))+8)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = h
	d = z
	goto b
c:
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto h
a:
	R = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	if R == 0 {
		goto k
	}
	m.ExcPending = 1
	goto c
f:
	f = Fn9012(m, 12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = f
	g = Fn9012(m, 12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = g
	h = Fn9012(m, 12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	m.G0 = k
	S = Fn9042(m, i(X))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	Fn52473(m, 70170)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	d = 1
	goto b
i:
	return 0
}
func Fn65066(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	_, _, _, _, _, _, _, _, _, _, _ = e, j, q, w, A, F, K, P, T, X, ab
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, 219806, 23988232)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, k[34]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, 222172, 23988236)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, k[34]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, 219592, 23988240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, k[34]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, 220356, 23988244)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, k[34]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, 221789, 23988248)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, k[34]))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, 221681, 23988264)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, k[34]))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, 221870, 23988252)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, k[34]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, 221161, 23988256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, k[34]))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, 216781, 23988260)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, k[34]))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, 220039, 23988268)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, k[34]))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, 217974, 23988272)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		ad = 1
		*B(p.Add(a, base.MemoryEA(m, 0, 23988228, 1))) = b(ad)
		return
	}
a:
	return
}
func Fn65412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var an, t, N, ao, O, ap, e, w, P, Q, o, R, c, q, g, x i
	var S, T, U, j, V, W, X, aq, ar, Y, y, z, A, Z, d, r i
	var h, C, aa, ab, ac, l, ad, ae, af, as, at, ag, D, E, F, ah i
	var s, f, ai, aj, G, H, au, J, K, L, ak, al, am, n, av, aw i
	_ = au
	an = m.G0
	t = an - 80
	m.G0 = t
	N = l2 + l4 + 2
	if 81 <= u(N) {
		goto h
	}
	e = t
	w = 0
i:
	if l2 == 0 {
		goto j
	}
	base.MemoryCopy(m, e, l1, l2)
j:
	P = e + l2
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(Q)
	o = P + 1
	if l4 == Q {
		goto k
	}
	base.MemoryCopy(m, o, l3, l4)
k:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+l4)), 0, 1))) = b(R)
	if l2 == R {
		goto l
	}
	c = e
	q = 248
	g = l2
m:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	S = base.I32_extend8_s(x)
	if -1 < S {
		goto n
	}
	T = x * 20
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 13725104, 4)))
	if U&16 != 0 {
		goto o
	}
	j = q
p:
	if g == 1 {
		goto b
	}
	if U&32 == 0 {
		goto b
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if u(V+-207) < 4294967250 {
		goto b
	}
	*B(p.Add(a, v(u(c))+1)) = b(S)
	*B(p.Add(a, u(c))) = b(V)
	y = j
	z = g + -1
	A = c + 1
d:
	Z = z + -1
	if Z != 0 {
		c = A + 1
		q = y
		g = Z
		goto m
	}
l:
	if l4 == 0 {
		goto q
	}
	d = o
	r = 248
	h = l4
r:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aa = base.I32_extend8_s(C)
	if -1 < aa {
		goto s
	}
	ab = C * 20
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 13725104, 4)))
	if ac&16 != 0 {
		goto t
	}
	l = r
u:
	if h == 1 {
		goto c
	}
	if ac&32 == 0 {
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if u(ad+-207) < 4294967250 {
		goto c
	}
	*B(p.Add(a, v(u(d))+1)) = b(aa)
	*B(p.Add(a, u(d))) = b(ad)
	D = l
	E = h + -1
	F = d + 1
e:
	ah = E + -1
	if ah != 0 {
		d = F + 1
		r = D
		h = ah
		goto r
	}
q:
	if u(l4) < u(l2) {
		goto v
	}
	s = l2
w:
	f = e
x:
	if u(e+s) <= u(f) {
		goto y
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+(l2+1))), 0, 1))))
	if ai == aj {
		f = f + 1
		goto x
	}
	n = ai - aj
a:
	if w == 0 {
		goto z
	}
	av = *I(p.Add(a, base.MemoryEA(m, 0, 16063700, 4)))
	m.T0[av].(func(*base.Module, i))(m, w)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto A
	}
z:
	m.G0 = t + 80
	return n
h:
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 16063696, 4)))
	O = m.T0[ao].(func(*base.Module, i) i)(m, N)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		e = O
		w = O
		goto i
	}
A:
	return 0
f:
	y = Y
	z = g
	A = c
	goto d
n:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 13721744, 1))))
	*B(p.Add(a, u(c))) = b(ar)
	Y = q + -8
	goto f
o:
	j = q + -8
	goto p
b:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(k[35]))), 4, 4)))
	if W < 9 {
		Y = j
		goto f
	}
	X = g + -1
	if X == 0 {
		goto B
	}
	base.MemoryCopy(m, c, c+1, X)
B:
	aq = j + W + -8
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l2+-1)), 0, 1))) = b(aq)
	y = j
	z = g
	A = c + -1
	goto d
g:
	D = ag
	E = h
	F = d
	goto e
s:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 13721744, 1))))
	*B(p.Add(a, u(d))) = b(at)
	ag = r + -8
	goto g
t:
	l = r + -8
	goto u
c:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(k[35]))), 4, 4)))
	if ae < 9 {
		ag = l
		goto g
	}
	af = h + -1
	if af == 0 {
		goto C
	}
	base.MemoryCopy(m, d, d+1, af)
C:
	as = l + ae + -8
	*B(p.Add(a, base.MemoryEA(m, v(u(o+l4+-1)), 0, 1))) = b(as)
	D = l
	E = h
	F = d + -1
	goto e
v:
	s = l4
	goto w
y:
	G = 0
	if l2 == l4 {
		n = G
		goto a
	}
	if u(l4) < u(l2) {
		goto D
	}
	H = l4
E:
	if H-s < 1 {
		n = G
		goto a
	}
	au = base.B2i32(u(l2) < u(l4))
	if u(l2) < u(l4) {
		goto F
	}
	J = f
G:
	if u(l2) < u(l4) {
		goto H
	}
	K = 1
I:
	L = J
J:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if ak != 32 {
		goto K
	}
	al = L + 1
	if u(J+H-s) <= u(al) {
		n = G
		goto a
	}
	L = al
	goto J
D:
	H = l2
	goto E
F:
	J = l2 + f + 1
	goto G
H:
	K = -1
	goto I
K:
	if u(ak) < 32 {
		goto L
	}
	am = K
M:
	n = am
	goto a
L:
	am = 0 - K
	goto M
}
func Fn65539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, W, b, e, f, g, h, X, Y, F, Z, aa, ab, G, ac, t i
	var w, x, y, z, A, H, J, K, L, N, o, O, P, Q, R, q i
	var r, j, k, l, n, ad, C, s, D, E, ae, af, S, ag, T, U i
	var V, d i
	_ = ad
	c = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	e = l3 + l4
	f = l1 + l2
	if l2 == c {
		j = l1
		k = l3
		goto b
	}
	if l4 == 0 {
		j = l1
		k = l3
		goto b
	}
	g = l1
	h = l3
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	F = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, g, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(l0))+108))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	G = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, h, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if F < 1 {
		goto f
	}
	if 0 < G {
		goto g
	}
f:
	t = e - h
	w = f - g
	if t < w {
		goto h
	}
	x = w
i:
	y = 0
	if x == y {
		o = y
		goto d
	}
	z = g
	A = h
	H = x
j:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if J != K {
		goto k
	}
	L = 1
	N = H + -1
	if N != 0 {
		z = z + L
		A = A + L
		H = N
		goto j
	}
	o = y
d:
	if o != 0 {
		goto l
	}
	O = w - t
m:
	d = O
a:
	m.G0 = b + 16
	return d
b:
	l = f - j
	n = e - k
	if l == n {
		d = c
		goto a
	}
	ad = base.B2i32(u(l) < u(n))
	if u(l) < u(n) {
		goto n
	}
	C = j
o:
	if u(l) < u(n) {
		goto p
	}
	s = f
q:
	if u(s) <= u(C) {
		d = c
		goto a
	}
	if u(l) < u(n) {
		goto r
	}
	D = 1
s:
	E = C
t:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	S = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, E, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if S < 1 {
		d = c
		goto a
	}
	T = *I(p.Add(a, v(u(b))+12))
	if T == 32 {
		goto u
	}
	if u(T) < 32 {
		goto v
	}
	U = D
w:
	d = U
	goto a
x:
	j = r
	k = q
	goto b
c:
	return 0
g:
	P = *I(p.Add(a, v(u(b))+12))
	Q = *I(p.Add(a, v(u(b))+8))
	if P == Q {
		goto y
	}
	if u(Q) < u(P) {
		goto z
	}
	R = -1
A:
	d = R
	goto a
h:
	x = t
	goto i
k:
	o = J - K
	goto d
l:
	O = o
	goto m
y:
	q = h + G
	r = g + F
	if u(f) <= u(r) {
		j = r
		k = q
		goto b
	}
	if u(q) < u(e) {
		g = r
		h = q
		goto e
	}
	goto x
z:
	R = 1
	goto A
n:
	C = k
	goto o
p:
	s = e
	goto q
r:
	D = -1
	goto s
B:
	d = c
	goto a
u:
	V = E + S
	if u(V) < u(s) {
		E = V
		goto t
	}
	goto B
v:
	U = 0 - D
	goto w
}
func Fn66255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, n, o, S, q, T, d, A, C, D, U, E, V, W, r i
	var X, f, F, g, h, s, Y, G, c, H, Z, t, w, aa, K, ab i
	var k, ac, x, ad, l, ae, L, af, ag, ah, e, N, O, P, y, Q i
	var ai, aj i
	var z j
	R = m.G0
	b = R - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n != 0 {
		goto d
	}
	o = Fn9012(m, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 0
	*I(p.Add(a, u(o))) = 14734920
	d = o
e:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = A
	C = 14734920
	*I(p.Add(a, v(u(d))+8)) = C
	if l1 == A {
		f = C
		goto f
	}
	D = l1
g:
	m.T0[l2].(func(*base.Module, i, i))(m, b+16, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = b + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = E
	*I(p.Add(a, v(u(b))+40)) = b + 36
	Fn66256(m, b+4, d, E, 9958345, b+44, b+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(b))+36))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = r
	if r != 0 {
		D = r
		goto g
	}
	X = *I(p.Add(a, v(u(d))+8))
	f = X
f:
	*I(p.Add(a, v(u(b))+16)) = f
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	*I(p.Add(a, v(u(b))+20)) = F
	g = f
	h = F
	s = 0
c:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	if Y == 0 {
		goto h
	}
	G = h + -1
	*I(p.Add(a, v(u(b))+20)) = G
	if 0 < h {
		e = g
		N = G
		goto i
	}
h:
	c = b + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 7, 1))))
	if Z == 0 {
		goto j
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if -1 < z {
		goto b
	}
	t = base.I32_wrap_i64(z)
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 7, 1))))
	if aa != 0 {
		goto l
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))))
	*I(p.Add(a, u(c))) = w
	*I(p.Add(a, v(u(c))+4)) = K + -1
	if K == 0 {
		t = w
		goto k
	}
b:
	ag = i(*B(p.Add(a, v(u(b))+20)))
	ah = *I(p.Add(a, v(u(b))+16))
	e = ah
	N = ag
i:
	O = 24
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+N&255*O+O)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = s
	y = *I(p.Add(a, v(u(b))+20))
	Q = *I(p.Add(a, v(u(b))+36))
	ai = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if e != aj {
		g = e
		h = y
		s = Q
		goto c
	}
	if y != 0 {
		g = e
		h = y
		s = Q
		goto c
	}
	m.G0 = b + 48
	return d | 1
d:
	q = Fn66122(m, n, 16, 4, 28851)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = n
		*I(p.Add(a, u(q))) = 14734920
		d = q
		goto e
	}
a:
	return 0
j:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H+ab<<2+248)), 0, 4)))
	*I(p.Add(a, u(c))) = k
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 7, 1))))
	if ac != 0 {
		L = k
		goto m
	}
	x = k
n:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+ad<<2+248)), 0, 4)))
	*I(p.Add(a, u(c))) = l
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	if ae == 0 {
		x = l
		goto n
	}
	L = l
m:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 6, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = af + -1
	goto b
l:
	*J(p.Add(a, u(c))) = z
	goto b
}
func Fn66490(m *base.Module, l0 int32) int32 {
	d := m.M
	var z, n, h, k, o, A, t, B, C, D, E, g, w, F, q, G i
	var L, H, r, e, b, x, N, f, l, O, s, P, y, Q, c, K i
	var a i
	var R j
	z = 1
	n = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		a = z
		goto a
	}
	h = *I(p.Add(d, u(l0)))
	k = h + n
	if 8 <= n {
		goto f
	}
	g = h
	w = h
c:
	if u(k) <= u(g) {
		r = g
		goto d
	}
	F = k - w
	q = g
	G = F
g:
	L = i(*S(p.Add(d, base.MemoryEA(m, v(u(q)), 0, 1))))
	if L < 0 {
		r = q
		goto d
	}
	H = G + -1
	if H != 0 {
		q = q + 1
		G = H
		goto g
	}
	r = g + F
d:
	if u(k) <= u(r) {
		a = z
		goto a
	}
	e = r
h:
	b = i(*S(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 1))))
	if -1 < b {
		c = 1
		goto b
	}
	x = k - e
	if u(x) < 2 {
		goto e
	}
	if 29 < u((b+62)&255) {
		goto e
	}
	N = i(*S(p.Add(d, base.MemoryEA(m, v(u(e)), 1, 1))))
	if N < -64 {
		c = 2
		goto b
	}
e:
	f = 0
	if u(x) < 3 {
		a = f
		goto a
	}
	l = i(*S(p.Add(d, base.MemoryEA(m, v(u(e)), 1, 1))))
	if -65 < l {
		a = f
		goto a
	}
	O = i(*S(p.Add(d, base.MemoryEA(m, v(u(e)), 2, 1))))
	if -65 < O {
		a = f
		goto a
	}
	s = 3
	if u((b+31)&255) < 12 {
		c = s
		goto b
	}
	if base.B2i32(b == -32)&base.B2i32(4294967199 < u(l)) != 0 {
		c = s
		goto b
	}
	if b&-2 == -18 {
		c = s
		goto b
	}
	if base.B2i32(b == -19)&base.B2i32(u(l) < 4294967200) != 0 {
		c = s
		goto b
	}
	if x == 3 {
		a = f
		goto a
	}
	P = i(*S(p.Add(d, base.MemoryEA(m, v(u(e)), 3, 1))))
	if -65 < P {
		a = f
		goto a
	}
	y = 4
	if u((b+15)&255) < 3 {
		c = y
		goto b
	}
	Q = base.B2i32(4294967183 < u(l))
	if base.B2i32(b == -16)&Q != 0 {
		c = y
		goto b
	}
	if b != -12 {
		a = f
		goto a
	}
	if 4294967183 < u(l) {
		a = f
		goto a
	}
	c = y
b:
	K = e + c
	if u(K) < u(k) {
		e = K
		goto h
	}
	a = 1
a:
	return a
f:
	o = h
	A = n
	t = h
i:
	R = *J(p.Add(d, base.MemoryEA(m, v(u(o)), 0, 8)))
	if R&-9187201950435737472 != 0 {
		g = o
		w = t
		goto c
	}
	B = 8
	C = t + B
	D = o + B
	E = A + -8
	if 7 < E {
		o = D
		A = E
		t = C
		goto i
	}
	g = D
	w = C
	goto c
}
