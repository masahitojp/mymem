package p205

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p204"
	"sync/atomic"
	p "unsafe"
)

func Fn256(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, s, t, w, x, y, z, A, c, C, D, E, k, F i
	var G, H, l, K, L, d, N, O, P, Q, R, S, T, U, g, V i
	var W, X, n, Y, Z, aa, ab, ac, ad, h, ae, af, ag, ah, e i
	var o j
	f = 0
	if l0 == f {
		e = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 0 {
		e = f
		goto b
	}
	r = Fn469(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	Fn456(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1880)) = 0
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1884, 4)))
	Fn456(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1884)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1888, 4)))
	Fn3734(m, z, 531362, 590)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4))) = c
	*I(p.Add(a, v(u(l0))+1840)) = c
	*J(p.Add(a, v(u(l0))+1888)) = 0
	*I(p.Add(a, v(u(l0))+1948)) = c
	*I(p.Add(a, v(u(l0))+936)) = c
	*I(p.Add(a, v(u(l0))+72)) = c
	C = *I(p.Add(a, v(u(l0))+2276))
	if C == c {
		goto e
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 531362, 601, 90856)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, 786691, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
b:
	return e
a:
	return 0
e:
	Fn859(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = 1
	H = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, v(u(l0))+2012)) = l
	*I(p.Add(a, v(u(l0))+36)) = l
	K = *I(p.Add(a, v(u(l0))+168))
	Fn1490(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2280)) = -1
	d = 0
	*I(p.Add(a, v(u(l0))+2008)) = d
	*I(p.Add(a, v(u(l0))+168)) = d
	o = 0
	*J(p.Add(a, v(u(l0))+2232)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2240)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+2248)), 0, 4))) = d
	N = *I(p.Add(a, v(u(l0))+2304))
	Fn2608(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+968)) = -1
	*I(p.Add(a, v(u(l0))+2304)) = 0
	P = *I(p.Add(a, v(u(l0))+960))
	Fn5659(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+956)) = 0
	R = *I(p.Add(a, v(u(l0))+940))
	Fn5535(m, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 4)))
	Fn3734(m, T, 531362, 634)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 8))) = 0
	g = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, v(u(l0))+8))
	if g == V {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	m.T0[W].(func(*base.Module, i))(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = n
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		e = d
		goto b
	}
c:
	h = *I(p.Add(a, v(u(l0))+216))
	if h == 0 {
		goto g
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 1))))
	af = ae & 247
	*B(p.Add(a, v(u(h))+92)) = b(af)
g:
	ag = Fn615(m, l0+2312)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = base.B2i32(ag != 0)
	goto b
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		e = d
		goto b
	}
	goto c
	goto c
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, h, s, d, k, l, n, o, q, c, t, w, L, r, x i
	var y, z, A, N, O, P, Q, B, C, R, e, D, E, S, F, G i
	var H, K, T, U, V, W, f i
	var X, Y, Z, aa, ab, ac j
	_ = P
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = *I(p.Add(a, v(u(l0))+28))
	h = g & 512
	if h != 0 {
		goto f
	}
	s = 4
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = *I(p.Add(a, u(d)))
	switch l1 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3, 4, 5, 6:
		goto e
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto d
	case 10, 11:
		goto b
	default:
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(g)>>7)&4)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if k == o {
		goto m
	}
	q = k - o
n:
	switch l1 + -128 {
	case 0:
		goto o
	case 1, 3, 4:
		goto e
	case 2:
		goto p
	case 5:
		f = q
		goto c
	default:
	}
	switch l1 + -114 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
e:
	f = 0
c:
	return f
f:
	s = 0
	goto g
b:
	return 1
p:
	*I(p.Add(a, v(u(l0))+36)) = l2
	goto b
l:
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto b
k:
	W = *I(p.Add(a, v(u(l0))+24))
	return W
r:
	if l3 == 0 {
		f = 1
		goto c
	}
	if h != 0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+20))
	if R == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+40))
	if e == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	S = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if E == F {
		goto a
	}
	G = *I(p.Add(a, u(D)))
	if G == 0 {
		goto s
	}
	base.MemoryCopy(m, F, E, G)
s:
	H = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = U
a:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = V
	return 1
q:
	P = Fn1331(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l3
	*I(p.Add(a, v(u(l0))+24)) = l2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = ab
	C = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l3+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B+C)), 0, 8))) = ac
	goto b
d:
	return l
j:
	if l3 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	goto d
i:
	return base.B2i32(l == 0)
o:
	if 0 <= l2 {
		goto u
	}
	return -1
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t == 0 {
		f = 1
		goto c
	}
	if h != 0 {
		goto v
	}
	if g&1024 != 0 {
		r = c
		goto w
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if w == 0 {
		goto x
	}
	base.MemoryFill(m, t, i(0), w)
x:
	*I(p.Add(a, u(c))) = 0
	L = *I(p.Add(a, u(b)))
	r = L
w:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = X
	y = 8
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(r+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 8))) = Y
	return 1
m:
	q = 0
	goto n
v:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(c))) = Z
	A = 8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(z+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = aa
	return 1
u:
	if q+l < l2 {
		f = -1
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = o + l2
	N = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(d))) = N - l2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = O - l2
	return l2
t:
	return 0
}
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, x, ag, ah, ai, J, aj, K, L, ak, y, l, al, N, O, P i
	var r, k, z, A, Q, am, C, an, ao, ap, R, S, aq, ar, as, n i
	var T, c, at, U, V, s, t, W, au, av, d, g, X, D, h, Y i
	var E, o, w, q, Z, aa, F, G, aw, ab, ax, ay, H, ac, e, f i
	var az, aA, ad, aB, ae, aC i
	_ = am
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if base.B2i32(af == 0) == 0 {
		goto h
	}
	x = Fn3730(m, 1, 524995, 32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if x == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 1
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ah)
	return x
f:
	Fn3734(m, ae, 524995, 134)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	return 0
e:
	ae = 0
	goto f
h:
	if 4294967289 <= u(l1+-8) {
		goto i
	}
	K = 42
j:
	e = K
	f = 0
a:
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	Fn2573(m, 524995, e, 906005)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	ad = 0
	Fn2574(m, 3, 786691, ad, ad)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		ae = f
		goto f
	}
b:
	return 0
k:
	L = 0
	ak = *I(p.Add(a, v(u(l0))+4))
	if ak == L {
		e = J
		f = L
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	l = y + -1
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if al&4 == 0 {
		goto l
	}
	N = *I(p.Add(a, v(u(l0))+8))
	O = 0
	if O < N {
		goto m
	}
	P = O
n:
	r = 0
	k = r
	z = r
	A = r
	Q = r
o:
	if P == k {
		goto p
	}
	am = base.B2i32(l == k)
	if l == k {
		goto q
	}
	C = Q
r:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+z)), 0, 4)))
	ap = Fn1357(m, ao)
	a = m.M
	if l == k {
		goto s
	}
	R = 0
t:
	k = k + 1
	z = z + 4
	A = (C^-1)&32 + A + R
	Q = C
	goto o
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	J = 54
	aj = *I(p.Add(a, u(l0)))
	if aj != 0 {
		goto k
	}
	K = J
	goto j
c:
	T = n + 1
	c = Fn3730(m, T, 524995, 59)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	U = 0
	V = 1
	s = V << (uint(l1) % 32)
	t = i(2) << (uint(l1) % 32)
	W = i(j(t) + j(i(-1)))
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	d = av & W
	g = U
u:
	if d != 0 {
		goto v
	}
	if u(n) <= u(l1+g+1) {
		goto w
	}
	X = 0
x:
	w = X
	q = 0
d:
	if ai != 0 {
		goto y
	}
	Z = q
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(Z)
	aa = g + 1
	F = aa + l1
	G = 0
	if F < G {
		H = G
		goto g
	}
	aw = *I(p.Add(a, v(u(l0))+4))
	ab = i(u(F) >> 5)
	if aw <= ab {
		H = G
		goto g
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+ab<<2)), 0, 4)))
	H = i(u(ay)>>(uint(F)%32)) & 1
g:
	ac = i(j(H<<(uint(l1)%32)) + j(w>>1))
	if ac <= t {
		d = ac
		g = aa
		goto u
	}
	e = 121
	f = c
	goto a
l:
	if y != 0 {
		goto A
	}
	n = 0
	goto c
m:
	P = N
	goto n
p:
	if y != 0 {
		goto B
	}
	S = 0
C:
	n = S
	goto c
q:
	C = -1
	goto r
s:
	R = ap
	goto t
B:
	S = A
	goto C
A:
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+l<<2)), 0, 4)))
	as = Fn1357(m, ar)
	a = m.M
	n = as + l<<5
	goto c
w:
	if u(g) <= u(T) {
		goto D
	}
	e = 127
	f = c
	goto a
E:
	if d&s != 0 {
		goto F
	}
	h = d
	Y = 0
G:
	E = 98
	if h <= U-s {
		e = E
		f = c
		goto a
	}
	if s <= h {
		e = E
		f = c
		goto a
	}
	if Y != 0 {
		e = E
		f = c
		goto a
	}
	o = d - h
	if o != 0 {
		goto H
	}
	w = 0
	q = h
	goto d
v:
	if d&1 != 0 {
		goto E
	}
	X = d
	goto x
F:
	if u(l1+g+1) < u(n) {
		goto I
	}
	D = d & i(u(W)>>(uint(V)%32))
J:
	h = D
	Y = base.B2i32(D&1 == 0)
	goto G
I:
	D = d - t
	goto J
H:
	if o == t {
		w = o
		q = h
		goto d
	}
	if o == s {
		w = o
		q = h
		goto d
	}
	e = 110
	f = c
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	return c
y:
	Z = 0 - q
	goto z
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, d, s, t, k, w, x, y, z, e, A, B, C, D, E i
	var l, F, f, n, g, G, H, J, K, L, N, O, P, o, Q, h i
	var q, j, R, S, c i
	r = m.G0
	b = r - 96
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	s = *I(p.Add(a, v(u(l1))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	k = Fn4141(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l3 == 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if x != 0 {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 9359917
	*I(p.Add(a, v(u(b))+48)) = l2
	y = Fn1302(m, l0, 1861775, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = base.B2i32(0 < y)
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	c = 0
	goto b
d:
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l2
	O = Fn1302(m, l0, 9326207, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 1 {
		goto c
	}
	o = 32
	Q = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if h == 1034 {
		j = o
		goto e
	}
	if h == 1087 {
		j = o
		goto e
	}
	if h == 1035 {
		goto j
	}
	q = 57
k:
	j = q
e:
	R = Fn1600(m, l0, d+9, j, l2+4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = base.B2i32(R != 0)
	goto b
g:
	if d != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = l2
	J = Fn1302(m, l0, 1861801, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = k
	*I(p.Add(a, v(u(b))+84)) = 9359917
	*I(p.Add(a, v(u(b))+80)) = l2
	e = 0
	A = Fn1302(m, l0, 9324461, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 1 {
		c = e
		goto b
	}
	*I(p.Add(a, v(u(b))+68)) = 9359917
	*I(p.Add(a, v(u(b))+64)) = l2
	C = Fn1302(m, l0, 9324541, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 1 {
		c = e
		goto b
	}
	E = *I(p.Add(a, v(u(d))+68))
	l = 32
	F = *I(p.Add(a, v(u(l1))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if f == 1034 {
		g = l
		goto f
	}
	if f == 1087 {
		g = l
		goto f
	}
	if f == 1035 {
		goto m
	}
	n = 57
n:
	g = n
f:
	G = Fn1600(m, l0, E, g, l2+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = e
		goto b
	}
	goto d
m:
	n = 56
	goto n
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = k
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l2
	L = Fn1302(m, l0, 9324481, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		goto c
	}
	goto d
j:
	q = 56
	goto k
}
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, d, t, k, w, e, f, x, y, z, g, h, A i
	var B, C, l, E, F, G, n, H, K, L, j, N, O, P, o, Q i
	var b i
	q = m.G0
	c = q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523578, 630, 1065790)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 15, 786690, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = d
b:
	m.G0 = c + 16
	return b
c:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = k
	w = *I(p.Add(a, v(u(l0))+4))
	switch w + -1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 523578, 694, 1065790)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 129, o, o)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = k
		goto b
	}
a:
	return 0
f:
	n = *I(p.Add(a, v(u(l0))+8))
	if n != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+16)) = 8
	b = 1
	goto b
d:
	*I(p.Add(a, v(u(l0))+16)) = 4
	g = 1
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		b = g
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+12))
	switch A + -4 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	}
	F = Fn3834(m, l0, c+12, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	goto b
e:
	*I(p.Add(a, v(u(l0))+16)) = 4
	e = 1
	f = *I(p.Add(a, v(u(l0))+8))
	if f == 0 {
		b = e
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+12))
	switch x + -4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	y = Fn3834(m, l0, c+12, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = y
	goto b
k:
	*I(p.Add(a, v(u(l0))+16)) = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = base.I64_extend_i32_u(l1)
	b = e
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l1
	b = e
	goto b
i:
	*I(p.Add(a, v(u(l0))+16)) = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = base.I64_extend_i32_u(l1)
	b = g
	goto b
h:
	if !(l1 < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l1
		b = g
		goto b
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 523578, 662, 1065790)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 15, 126, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = 0
	goto b
g:
	H = *I(p.Add(a, v(u(l0))+12))
	if H == 8 {
		*I(p.Add(a, v(u(l0))+16)) = 8
		*D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = base.F64_convert_i32_u(l1)
		b = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 523578, 690, 1065790)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 15, 130, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, r, s, G, H, J, K, L, t, w, g, ad, ae, c, x, d i
	var N, af, O, P, ag, y, z, k, Q, R, o, l, e, S, h, A i
	var ah, ai, b, aj, q, ak, al, T, am, an, ao, U, ap, V, aq, ar i
	var f, as, at, au, av, aw, ax, W, ay, az, C, X, aA, Y, aB, j i
	var aC, D, aD, aE, aF, aG, aH, Z, aI, aJ, E, aa, ab, aK, ac, aL i
	var aM, F i
	n = 0
	if l3 == n {
		t = n
		goto f
	}
	r = l1
	s = l2
	G = l3
i:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if H != J {
		goto j
	}
	K = 1
	L = G + -1
	if L != 0 {
		r = r + K
		s = s + K
		G = L
		goto i
	}
	t = n
f:
	if 0 < t {
		F = n
		goto e
	}
	w = 0
	g = w
k:
	if l3 != g {
		goto l
	}
	c = l3
m:
	x = l3
	d = l3 + -1
n:
	N = 1
	if N <= d+N {
		goto o
	}
	y = -1
	z = 0
g:
	if c < y {
		h = -1
		goto b
	}
	if c < z {
		goto p
	}
	A = c << 3
q:
	if A < 0 {
		goto r
	}
	ah = Fn5054(m, l0, l1, A, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return ah
e:
	return F
j:
	t = H - J
	goto f
r:
	b = Fn5044(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		F = w
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 1
	q = Fn5043(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = q
	if q == 0 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if al != 0 {
		U = q
		goto s
	}
	T = Fn1156(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = T
	if T == 0 {
		goto d
	}
	ao = *I(p.Add(a, v(u(b))+4))
	U = ao
s:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if ap != 0 {
		goto t
	}
	V = Fn1156(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = V
	if V == 0 {
		goto d
	}
t:
	f = l3
u:
	if f == 0 {
		goto h
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f+-1)), 0, 1))))
	if as != 0 {
		goto h
	}
	f = f + -1
	goto u
l:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 1))))
	if ad != ae {
		c = g
		goto m
	}
	g = g + 1
	goto k
v:
	y = d
	z = d + 1
	goto g
o:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	if af != 0 {
		goto v
	}
	O = -1
	P = x + O
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
	if ag == 255 {
		x = P
		d = d + O
		goto n
	}
	y = P
	z = x
	goto g
b:
	A = h
	goto q
p:
	k = -1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	o = Q ^ R
	l = o & 255
	switch l + k {
	case 0:
		e = 7
		goto c
	case 1, 3, 4, 5:
		h = k
		goto b
	case 2:
		goto w
	case 6:
		goto x
	default:
	}
	if l == 15 {
		goto y
	}
	if l == 31 {
		goto z
	}
	if l == 63 {
		goto A
	}
	if l != 127 {
		h = k
		goto b
	}
	e = 1
c:
	if o&R&255 != 0 {
		h = k
		goto b
	}
	S = 255
	if o&Q&S != o&S {
		h = k
		goto b
	}
	h = e | c<<3
	goto b
A:
	e = 2
	goto c
z:
	e = 3
	goto c
y:
	e = 4
	goto c
x:
	e = 5
	goto c
w:
	e = 6
	goto c
a:
	return 0
d:
	Fn5045(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	F = w
	goto e
h:
	at = *I(p.Add(a, v(u(b))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = Fn1099(m, au, l1, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto d
	}
	ax = *I(p.Add(a, v(u(b))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	*I(p.Add(a, v(u(W))+12)) = 0 | ay&-16 | 8
	if f == 0 {
		goto B
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f+-1)), 0, 1))))
	C = -8
C:
	X = C + 1
	if az<<(uint(C+9)%32)&255 != 0 {
		C = X
		goto C
	}
	aA = *I(p.Add(a, v(u(b))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	*I(p.Add(a, v(u(Y))+12)) = aB | (0 - X)
B:
	j = l3
D:
	if 1 <= j {
		goto E
	}
	D = 0
F:
	aD = *I(p.Add(a, v(u(b))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aF = Fn1099(m, aE, l2, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	aH = *I(p.Add(a, v(u(b))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	*I(p.Add(a, v(u(Z))+12)) = 0 | aI&-16 | 8
	if j < 1 {
		goto G
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+D+-1)), 0, 1))))
	E = -8
H:
	aa = E + 1
	ab = i(base.Ui32(i(255)) >> (uint(E+9) % 32))
	if ab&aJ != ab {
		E = aa
		goto H
	}
	aK = *I(p.Add(a, v(u(b))+4))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	*I(p.Add(a, v(u(ac))+12)) = aL | (0 - aa)
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	return 1
I:
	j = j + -1
	goto D
E:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+j+-1)), 0, 1))))
	if aC == 255 {
		goto I
	}
	D = j
	goto F
}
func Fn5110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, q, c, r, s, t, w, x, d, y, z, A, B, C i
	var D, E, e, F, G, f, H, J, K, L, N, O, P, Q, g, R i
	var S, h, T, U, V, W, X, Y, Z, aa, j, ab, ac, k, ad, ae i
	var af, ag, l i
	_, _, _, _, _, _, _, _, _, _, _ = w, A, D, F, K, O, R, V, Y, ab, af
	n = m.G0
	b = n - 64
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522116, 97, 305825)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 34, 524550, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = c
d:
	m.G0 = b + 64
	return l
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s != 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t == 0 {
		goto f
	}
	e = l1 + 4
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l3
	F = Fn1302(m, l2, 1550062, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	J = *I(p.Add(a, u(f)))
	K = Fn1274(m, l2, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if N == 0 {
		goto i
	}
	O = Fn1274(m, l2, 9359890, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = l1 + 8
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l3
	R = Fn1302(m, l2, 1537346, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	U = *I(p.Add(a, u(h)))
	V = Fn1274(m, l2, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if X == 0 {
		goto b
	}
	Y = Fn1274(m, l2, 9359890, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = l1 + 12
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = l3
	ab = Fn1302(m, l2, 1550026, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	ae = *I(p.Add(a, u(k)))
	af = Fn1274(m, l2, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	l = 1
	goto d
a:
	return 0
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if aa == 0 {
		goto b
	}
	j = l1 + 12
	goto k
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if Q == 0 {
		goto l
	}
	g = l1 + 8
	goto j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 9359917
	*I(p.Add(a, v(u(b))+48)) = l3
	w = Fn1302(m, l2, 1550044, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	z = *I(p.Add(a, u(d)))
	A = Fn1274(m, l2, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if C == 0 {
		goto h
	}
	D = Fn1274(m, l2, 9359890, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = l1 + 4
	goto g
}
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, f, g, n, k, o, q, d, r, s, j, t, w, x, e i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, c, h i
	l = m.G0
	b = l - 80
	m.G0 = b
	f = l3 + 4
	g = 0
e:
	if l1 != 0 {
		goto f
	}
	k = -1
g:
	if g < k {
		goto h
	}
	c = 1
a:
	m.G0 = b + 80
	return c
i:
	c = d
	goto a
h:
	if g == 0 {
		goto d
	}
	o = Fn1278(m, l2, 9359890)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if 1 <= o {
		goto d
	}
	c = 0
	goto a
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = n
	goto g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 9359917
	*I(p.Add(a, v(u(b))+64)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = g + 1
	d = 0
	r = Fn1302(m, l2, 9326142, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r < 1 {
		c = d
		goto a
	}
	h = 0
	j = g + h
	if l1 == h {
		e = h
		goto c
	}
	if j < 0 {
		e = h
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t <= j {
		e = 0
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+j<<2)), 0, 4)))
	e = x
c:
	*I(p.Add(a, v(u(b))+52)) = 9359917
	*I(p.Add(a, v(u(b))+48)) = f
	y = Fn1302(m, l2, 1545011, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y < 1 {
		c = d
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = Fn5241(m, l2, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 1 {
		c = d
		goto a
	}
	D = Fn1278(m, l2, 9359890)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D < 1 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = f
	F = Fn1302(m, l2, 1539625, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		c = d
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = Fn5241(m, l2, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 1 {
		c = d
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if L == 0 {
		goto j
	}
	N = Fn1278(m, l2, 9359890)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 1 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = f
	P = Fn1302(m, l2, 1027473, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 1 {
		c = d
		goto a
	}
	R = *I(p.Add(a, v(u(e))+8))
	S = Fn4943(m, l2, R, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		c = d
		goto a
	}
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if U == 0 {
		goto k
	}
	V = Fn1278(m, l2, 9359890)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V < 1 {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = f
	X = Fn1302(m, l2, 9325171, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X < 1 {
		c = d
		goto a
	}
	Z = *I(p.Add(a, v(u(e))+12))
	aa = Fn5323(m, l2, Z, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa < 1 {
		c = d
		goto a
	}
k:
	ac = Fn1278(m, l2, 9359890)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 1 {
		g = g + 1
		goto e
	}
	goto i
b:
	return 0
}
func Fn5307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var H, n, J, W, K, s, L, N, t, h, o, w, x, X, y, z i
	var g, Y, j, b, c, Z, O, A, aa, ab, ac, d, ad, ae, af, ag i
	var ah, ai, P, aj, q, k, Q, ak, R, al, e, f, S, C, am, r i
	var T, l, an, D, ao, ap, aq, ar, E, F, as, U, V, at, G i
	H = 1
	n = l3 & -32769
	J = 22
	switch l4 + -1 {
	case 0:
		t = H
		h = n
		o = 1627
		w = J
		x = 48
		goto e
	case 1:
		goto j
	default:
	}
	N = 0
	t = N
	h = n
	o = 1630
	w = 4
	x = N
e:
	if l2 != 0 {
		y = l2
		goto k
	}
	X = Fn9478(m, l1)
	a = m.M
	y = X
k:
	z = 0
	g = Fn5375(m, l0, 85, z, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if g == 0 {
		goto f
	}
	j = z
	b = w
	c = 0
l:
	if g != 0 {
		goto m
	}
	O = -1
n:
	if j < O {
		goto o
	}
	S = c
	C = 0
p:
	Fn4991(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if C != 0 {
		G = C
		goto g
	}
	if h&1 != 0 {
		goto f
	}
	if S != 0 {
		goto h
	}
f:
	if t^1|i(u(h&32)>>5) != 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	T = -1
q:
	l = Fn5549(m, r, x, T)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if l < 0 {
		G = 0
		goto g
	}
	if r != 0 {
		goto r
	}
	F = 0
s:
	if F != 0 {
		goto t
	}
	U = 0
u:
	V = Fn5312(m, U, -1, o, h, l1, y, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if V == 0 {
		T = l
		goto q
	}
	G = V
g:
	return G
j:
	if u(l2) < 2 {
		s = n
		goto v
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if W == 46 {
		goto w
	}
	K = 0
x:
	s = K | n
v:
	if s&2 != 0 {
		goto y
	}
	L = 1629
z:
	t = H
	h = s
	o = L
	w = J
	x = 13
	goto e
w:
	K = 32768
	goto x
y:
	L = 1628
	goto z
h:
	return 0
b:
	return 0
o:
	A = 0
	if g == A {
		d = A
		goto d
	}
	if j < 0 {
		d = A
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aa <= j {
		d = 0
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+j<<2)), 0, 4)))
	d = ac
d:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch ad {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		e = b
		f = c
	case 7:
		goto D
	}
a:
	j = j + 1
	b = e
	c = f
	goto l
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = Z
	goto n
c:
	Q = 1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	R = Fn5312(m, ak, k, o, h, l1, y, l5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if R != 0 {
		S = Q
		C = R
		goto p
	}
	e = k
	f = Q
	goto a
D:
	if l4 != 7 {
		e = b
		f = c
		goto a
	}
	q = d
	k = b
	goto c
C:
	if l4 == 2 {
		q = d
		k = b
		goto c
	}
	e = b
	f = c
	goto a
B:
	if l4 == 1 {
		q = d
		k = b
		goto c
	}
	e = b
	f = c
	goto a
A:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = Fn4149(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if l4 != 1 {
		e = b
		f = c
		goto a
	}
	if ag != 1208 {
		e = b
		f = c
		goto a
	}
	ai = *I(p.Add(a, v(u(d))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aj == 12 {
		q = P
		k = 0
		goto c
	}
	e = b
	f = c
	goto a
r:
	D = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ap = Fn4797(m, ao)
	a = m.M
	if l < D {
		E = D
		goto i
	}
	if ap <= l {
		E = D
		goto i
	}
	aq = *I(p.Add(a, u(r)))
	ar = Fn4798(m, aq, l)
	a = m.M
	E = ar
i:
	F = E
	goto s
t:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	U = as
	goto u
}
func Fn5841(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, h, k, E, d, F, s, l, G, t, w, H, K, L, N i
	var O, x, f, n, g, o, P, q, Q, R, S, r, T, U, V, W i
	var y, X, Y, Z, aa, ab, e, ac, ad, ae, z, A i
	var C, af, ag, ah j
	D = m.G0
	c = D - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h != 16 {
		goto e
	}
	k = 1008477
c:
	E = *I(p.Add(a, v(u(l0))+12))
	d = Fn2718(m, E, k, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	if s != 0 {
		t = s
		goto f
	}
	l = Fn2713(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = l
	if l == 0 {
		e = d
		goto b
	}
	t = l
f:
	w = 0
	H = Fn2736(m, t, d, l0+28, w, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		e = d
		goto b
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8))) = C
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0+148)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = L
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	O = N & 251
	*B(p.Add(a, v(u(l0))+408)) = b(O)
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = x
	af = *J(p.Add(a, v(u(l0))+140))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = af
	f = x
	n = l0 + 92
g:
	if f != 2 {
		goto h
	}
	g = 0
	o = 2
i:
	P = *I(p.Add(a, v(u(l0))+24))
	if u(P) <= u(g) {
		goto j
	}
	q = 16
	*I(p.Add(a, v(u(c))+12)) = q
	*I(p.Add(a, v(u(c))+16)) = o
	Q = *I(p.Add(a, u(l0)))
	R = Fn2725(m, Q, c+32, c+12, c+q, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		e = d
		goto b
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g+60)), 0, 8))) = ag
	g = g + 8
	o = o + 1
	goto i
d:
	m.G0 = c + 48
	return A
b:
	ac = *I(p.Add(a, u(l0)))
	Fn2714(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2711(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = 0
	*I(p.Add(a, u(l0))) = z
	A = z
	goto d
e:
	if h == 32 {
		goto k
	}
	if h != 24 {
		e = 0
		goto b
	}
	k = 1008608
	goto c
k:
	k = 1008519
	goto c
a:
	return 0
j:
	W = *I(p.Add(a, u(l0)))
	y = 0
	X = Fn2736(m, W, d, l0+60, y, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = d
		goto b
	}
	Z = i(*B(p.Add(a, v(u(l0))+408)))
	aa = Z & 231
	*B(p.Add(a, v(u(l0))+408)) = b(aa)
	Fn2711(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 1
	goto d
h:
	r = 16
	*I(p.Add(a, v(u(c))+12)) = r
	*I(p.Add(a, v(u(c))+16)) = f
	T = *I(p.Add(a, u(l0)))
	U = Fn2725(m, T, c+32, c+12, c+r, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		e = d
		goto b
	}
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = ah
	f = f + 1
	n = n + 8
	goto g
}
func Fn6319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, s, t, e, w, x, y, f, z, A, b, B, C, D, E, g i
	var F, G, h, H, J, j, k, l, K, L, n, N, O, P, o, Q i
	var R, S, q, T, d, U, V, r, W i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 == 0 {
		goto f
	}
	if 19 < u(l1) {
		b = c
		goto c
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 522781, 769, 236032)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 9, 125, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
g:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 522781, 779, 236032)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 9, 116, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	switch B + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 522781, 802, 236032)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 9, 133, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
f:
	if 23 < u(l1) {
		goto j
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522781, 774, 236032)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 9, 125, f, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if A != -1330253538 {
		goto g
	}
	b = c + 4
	goto c
b:
	return d
d:
	*I(p.Add(a, u(l0))) = b + 20
	d = 1
	goto b
k:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 522781, 796, 236032)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 9, 131, o, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
e:
	*I(p.Add(a, u(l3))) = h
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = J
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = j
	k = 0
	if 102400 < u(j) {
		d = k
		goto b
	}
	l = *I(p.Add(a, u(l4)))
	if 10240 < u(l) {
		d = k
		goto b
	}
	if H == 0 {
		goto d
	}
	if l != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 522781, 813, 236032)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 9, 121, n, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 0
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if G == 0 {
		goto k
	}
	h = 1
	goto e
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if C != 1 {
		h = 0
		goto e
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 522781, 789, 236032)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 9, 132, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
}
func Fn7058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, w, x, y, d, z, A, f, B, C, D, g, E, F, G, H i
	var h, J, K, j, b, L, c, N, O, P, Q, R, S, T, U, V i
	var W, k, l, n, o, q, X, Y, Z, aa, r, ab, ac, e, ad, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t != 0 {
		s = -2
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	y = Fn1358(m, x)
	a = m.M
	d = base.I32_div_s(y+7, i(8))
	if l1 != 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 525695, 388, 225079)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 158, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
c:
	return s
f:
	if l4 == d {
		goto h
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 525695, 400, 225079)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 142, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	return 1
a:
	return 0
h:
	if l2 == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(l4) <= u(F) {
		goto d
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 525695, 410, 225079)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 217, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
d:
	K = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	b = Fn1365(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = Fn1365(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	O = Fn1374(m, l3, l4, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	Q = Fn1369(m, c, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn1486(m, c, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto i
	}
b:
	Fn1363(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn1363(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
i:
	W = Fn1388(m, b, 9391864)
	a = m.M
	if 1 <= W {
		goto j
	}
	o = 0
	q = 111
k:
	Fn1363(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn1363(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 525695, 446, 225079)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, q, r, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
j:
	k = 0
	l = Fn1388(m, b, c)
	a = m.M
	if l < k {
		goto m
	}
	n = 132
n:
	o = i(u(l) >> 31)
	q = n
	goto k
m:
	n = k
	goto n
l:
	ac = *I(p.Add(a, v(u(l0))+4))
	e = Fn4593(m, l4, l3, l1, ac, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	if e < 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
e:
	s = base.B2i32(0 < e)
	goto c
}
func Fn7939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, d, b, c, n, o, e, f, g i
	var q j
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706800
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if l < 0 {
		d = k
	} else {
		d = l1
	}
	b = Fn9478(m, d)
	a = m.M
	c = Fn9012(m, b+13)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		o = i(m.ExcTag)
		q = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = h
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(q)
			m.ExcPending = 1
		}
		return 0
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, u(c))) = b
	f = c + 12
	g = b + 1
	if g == e {
	} else {
		base.MemoryCopy(m, f, d, g)
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	return l0
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, t, w, x, y, z, A, C, c, k, D, E, F, G, l, H i
	var J, n, b, j, o, K, L, N, O, P, Q, q, R, S, T, U i
	var d, r, V, W, X, Y, Z, s, f, aa, ab, ac, ad, ae, af, ag i
	var g, ah, ai, aj, ak, al, am, h, an i
	_ = Y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		c = 1
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if t != w {
		c = 0
		goto d
	}
	x = *I(p.Add(a, u(e)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto i
	}
	C = *I(p.Add(a, u(l1)))
	c = base.B2i32(C == 0)
d:
	if l2 != 0 {
		goto j
	}
	k = 0
	if c == k {
		b = k
		goto e
	}
	h = 6
b:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = an | h
f:
	return
i:
	*I(p.Add(a, u(l1))) = 0
	c = 1
	goto d
a:
	return
k:
	h = 6
	goto b
e:
	j = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if o != K {
		goto l
	}
	L = *I(p.Add(a, u(j)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = O
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 36, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, l4, base.I32_extend8_s(q), 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 37 {
		goto n
	}
	h = 4
	goto b
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if D == E {
		goto o
	}
	if c != 0 {
		b = l2
		goto e
	}
	h = 6
	goto b
o:
	F = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	l = m.T0[G].(func(*base.Module, i) i)(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = base.B2i32(l == -1)
	if c == J {
		goto k
	}
	if l == -1 {
		goto p
	}
	n = l2
q:
	b = n
	goto e
p:
	n = 0
	goto q
l:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	q = Q
	goto m
n:
	d = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if r == V {
		goto r
	}
	*I(p.Add(a, v(u(d))+12)) = r + 1
	f = d
s:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if aa == ab {
		goto t
	}
	g = 0
g:
	if b != 0 {
		goto u
	}
	if g != 0 {
		goto c
	}
	goto f
h:
	g = 1
	goto g
r:
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	if s == 0 {
		goto h
	}
	f = s
	goto s
t:
	ac = *I(p.Add(a, u(f)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 36, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		ag = *I(p.Add(a, u(l1)))
		g = base.B2i32(ag == 0)
		goto g
	}
	*I(p.Add(a, u(l1))) = 0
	goto h
c:
	h = 2
	goto b
u:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if ah == ai {
		goto v
	}
	if g == 0 {
		goto c
	}
	goto f
v:
	aj = *I(p.Add(a, u(b)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 36, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if g^base.B2i32(al == -1) != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn8841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, c, w, h, x, y, z, k, l, W, X, A, C, D, Y, Z i
	var aa, ab, n, E, d, o, q, F, G, H, J, K, L, r, N, e i
	var O, P, Q, R, s, t, ac, ad, S, T, ae, af, ag i
	var U, f, g j
	_ = Y
	V = m.G0
	c = V - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(h+5) <= u(x) {
		A = w
		C = h
		goto e
	}
	y = x << 1
	z = h + 997
	if u(z) < u(y) {
		goto f
	}
	k = z
g:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, w, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(l1))+4))
	A = l
	C = X
e:
	D = A + C
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 1028519, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = Z
	aa = i(*B(p.Add(a, base.MemoryEA(m, 0, 1028523, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+4)), 0, 1))) = b(aa)
	ab = *I(p.Add(a, v(u(l1))+4))
	n = ab + 5
	*I(p.Add(a, v(u(l1))+4)) = n
	U = 30064771072
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch E {
	default:
		r = 209448
		g = 38654705664
	case 1, 2:
		goto h
	case 3:
		d = 304063
		f = U
		goto b
	case 4:
		goto i
	case 5:
		goto j
	}
d:
	N = *I(p.Add(a, u(l1)))
	e = base.I32_wrap_i64(j(v(g) >> 32))
	O = n + e
	P = *I(p.Add(a, v(u(l1))+8))
	if u(O) <= u(P) {
		S = N
		T = n
		goto k
	}
	Q = P << 1
	R = O + 992
	if u(R) < u(Q) {
		goto l
	}
	s = R
m:
	*I(p.Add(a, v(u(l1))+8)) = s
	t = Fn9061(m, N, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = t
	if t == 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(l1))+4))
	S = t
	T = ad
k:
	if e == 0 {
		goto n
	}
	base.MemoryCopy(m, S+T, r|base.I32_wrap_i64(g), e)
n:
	ae = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ae + e
	m.G0 = c + 16
	return
c:
	Fn9185(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = y
	goto g
a:
	return
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 9359917
	*I(p.Add(a, v(u(c))+4)) = 1726
	*I(p.Add(a, u(c))) = 340370
	Fn8984(m, 196563, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = d
	q = 545265
	F = 6
p:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if G != H {
		goto q
	}
	J = 1
	K = F + -1
	if K != 0 {
		o = o + J
		q = q + J
		F = K
		goto p
	}
	L = 0
r:
	if L != 0 {
		goto o
	}
	r = d + 6
	g = f
	goto d
h:
	if 2 <= u(E) {
		goto s
	}
	r = 348934
	g = 51539607552
	goto d
j:
	d = 304034
	f = 34359738368
	goto b
i:
	d = 304049
	f = U
	goto b
s:
	d = 348934
	f = 25769803776
	goto b
q:
	L = G - H
	goto r
l:
	s = Q
	goto m
}
func Fn9022(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, b, s, K, t, L, N, O, f, P, w, x, y, g, c, l i
	var n, o, z, Q, d, A, q, C, r, D, E, R, S, T, F, V i
	var G, e, W i
	var X j
	_, _, _, _ = N, P, T, W
	J = m.G0
	b = J - 32
	m.G0 = b
	s = 17642040
	K = i(*B(p.Add(a, base.MemoryEA(m, 17642040, 0, 1))))
	if K&15 != 0 {
		goto c
	}
	t = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if L == t {
		goto d
	}
c:
	N = Fn9547(m, s, 0)
	a = m.M
d:
	O = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17642064, 4)))
	if f != 0 {
		goto e
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17642092, 4))) = 8192128
	w = 17642092
	*I(p.Add(a, k[0])) = w
	x = w
f:
	y = i(u(l0+3) >> 2)
	g = y + 1
	l = x
	o = 0
	c = l
	n = o
g:
	z = c + 4
	if z&15 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 9359917
	*I(p.Add(a, v(u(b))+20)) = 146
	*I(p.Add(a, v(u(b))+16)) = 248325
	Fn8984(m, 196563, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	W = Fn9550(m, 17642040)
	a = m.M
	m.G0 = b + 32
	return e
e:
	if f == 17642592 {
		e = O
		goto a
	}
	x = f
	goto f
j:
	e = 0
	goto a
k:
	if u(d) <= u(y) {
		goto l
	}
	F = i(*H(p.Add(a, u(c))))
	if n != 0 {
		goto m
	}
	*I(p.Add(a, k[0])) = F<<2 + 17642080
n:
	V = 0
	*H(p.Add(a, u(c))) = h(V)
	e = z
	goto a
b:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn9550(m, 17642040)
	a = m.M
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	return 0
h:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	if u(g) < u(d) {
		goto o
	}
	A = 0
p:
	q = A + g
	if u(d) <= u(q) {
		goto k
	}
	C = d - q
	*H(p.Add(a, v(u(c))+2)) = h(C)
	r = c + C&65535<<2
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 2))) = h(q)
	D = 0
	*H(p.Add(a, u(r))) = h(D)
	E = r + 4
	if E&15 == D {
		e = E
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 9359917
	*I(p.Add(a, v(u(b))+4)) = 167
	*I(p.Add(a, u(b))) = 248325
	Fn8984(m, 196563, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto i
o:
	A = (d - g) & 3
	goto p
l:
	G = i(*H(p.Add(a, u(c))))
	if G != 128 {
		l = G<<2 + 17642080
		o = c
		c = l
		n = o
		goto g
	}
	goto j
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(F)
	goto n
}
func Fn9310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, e, N, j, k, O, g, l, n, P, o, q, Q, h, r i
	var F, R, s, t, T, f, w, U, V, G, x, W, y, H, z, J i
	var K, A, C, D, E, c i
	L = m.G0
	d = L - 16
	m.G0 = d
	e = Fn9460(m, l0, d+12, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if j != l0 {
		goto c
	}
	c = 0
a:
	m.G0 = d + 16
	return c
b:
	return 0
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if k == 46 {
		goto d
	}
	if k != 0 {
		c = 0
		goto a
	}
d:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if !(u(O+-48) <= 9) {
		c = 0
		goto a
	}
	if k == 0 {
		goto e
	}
	g = 0
	l = j + 1
	n = Fn9460(m, l, d+12, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(d))+12))
	if o == l {
		c = g
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q == 46 {
		goto f
	}
	if q != 0 {
		c = g
		goto a
	}
f:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if 9 < u(Q+-48) {
		c = g
		goto a
	}
	if q != 0 {
		goto g
	}
	y = n
	H = e
h:
	z = y & 65535
	J = H
	K = i(u(y) >> 16)
i:
	A = J
	C = i(u(z) >> 8)
	D = K
	E = z & 255
j:
	if u(A) <= 255 {
		goto k
	}
	c = 0
	goto a
e:
	y = e & 16777215
	H = i(u(e) >> 24)
	goto h
g:
	h = 0
	r = o + 1
	F = Fn9460(m, r, d+12, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(d))+12))
	if s == r {
		c = h
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t == 46 {
		goto l
	}
	if t != 0 {
		c = h
		goto a
	}
l:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if 9 < u(T+-48) {
		c = h
		goto a
	}
	if t == 0 {
		z = F
		J = e
		K = n
		goto i
	}
	f = 0
	w = s + 1
	U = Fn9460(m, w, d+12, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(d))+12))
	if G == w {
		c = f
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if x == 46 {
		goto m
	}
	if x != 0 {
		c = f
		goto a
	}
m:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if 9 < u(W+-48) {
		c = f
		goto a
	}
	if x == 0 {
		A = e
		C = F
		D = n
		E = U
		goto j
	}
	c = f
	goto a
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(A)
	if !(u(D) <= 255) {
		c = 0
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(D)
	if !(u(C) <= 255) {
		c = 0
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(C)
	if 255 < u(E) {
		c = 0
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(E)
	c = 1
	goto a
}
func Fn12090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, F, c, k, G, l, H, K, L, N, n, O, o, q, P, Q i
	var R, S, T, U, r, V, e, W, s, h, t, X, w, Y, x, y i
	var Z, z, aa, ab, f, ac, ad, ae, A, af, C, ag, D, g i
	var E j
	d = 0
	F = m.G0
	c = F - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = d
	k = 9
	*I(p.Add(a, v(u(c))+64)) = k
	*B(p.Add(a, v(u(c))+68)) = b(d)
	E = 1
	*J(p.Add(a, v(u(c))+56)) = E
	*I(p.Add(a, v(u(c))+72)) = c + 76
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = c + 20
	*I(p.Add(a, v(u(c))+8)) = k
	*B(p.Add(a, v(u(c))+12)) = b(d)
	*J(p.Add(a, u(c))) = E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 152, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, l, c+56)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 0 {
		g = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 152, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, q, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+116))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	if r != 0 {
		g = d
		goto b
	}
	V = Fn52039(m, L, R, l1)
	a = m.M
	e = Fn28811(m, l1, 28, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if e&2 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 99
	h = 4
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(s+h)), 0, 4))) = 999999999
	t = h + 4
	if t != 32 {
		h = t
		goto g
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
f:
	if e == 4 {
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if X != 1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Y = *I(p.Add(a, u(l1)))
	x = 8
	y = 9
	Z = base.I32_div_s(Y+x, y)
	z = 2
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = base.I32_div_s(aa+x, y)
	f = w
h:
	if u(w+Z<<(uint(z)%32)+ab<<(uint(z)%32)) <= u(f) {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ac == 0 {
		f = f + 4
		goto h
	}
d:
	if e != 2 {
		goto j
	}
	ae = i(*B(p.Add(a, v(u(l0))+107)))
	if ae != 0 {
		goto k
	}
	A = 882979
l:
	Fn13471(m, l0, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	g = l1
b:
	m.G0 = c + 112
	return g
a:
	return 0
c:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		g = d
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = D
	*B(p.Add(a, v(u(l1))+12)) = b(D)
	*J(p.Add(a, u(l1))) = 1
	goto e
i:
	ad = 0
	*B(p.Add(a, v(u(l1))+12)) = b(ad)
	goto d
j:
	if e < 4 {
		goto e
	}
	goto c
k:
	A = 984282
	goto l
}
func Fn13419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, g, x, y, z, A, h, C, k, D, l, n, E, o, q i
	var F, G, H, r, K, L, N, O, P, Q, e, R, S, T, U, s i
	var V, t, W, X, Y, d, Z, aa, f, ab, ac, ad i
	var ae, af j
	w = m.G0
	c = w - 48
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 160, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, l0, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto f
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(h)
	if h == 0 {
		goto g
	}
h:
	d = 0
a:
	Z = i(*B(p.Add(a, v(u(c))+40)))
	if Z != 1 {
		goto c
	}
	aa = i(*B(p.Add(a, v(u(c))+20)))
	if aa&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+16))
	if f == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	m.T0[ac].(func(*base.Module, i))(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
c:
	m.G0 = c + 48
	return d
i:
	V = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if t == 0 {
		d = q
		goto a
	}
	W = *I(p.Add(a, u(c)))
	m.T0[t].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto j
	}
	d = q
	goto a
g:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = s
	*B(p.Add(a, v(u(l1))+12)) = b(s)
	*J(p.Add(a, u(l1))) = 1
	d = l1
	goto a
b:
	O = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if P != 1 {
		goto e
	}
	Q = i(*B(p.Add(a, v(u(c))+20)))
	if Q&1 != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
e:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
d:
	return 0
f:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if C != 1 {
		goto k
	}
	k = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	if k != 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = l
	*B(p.Add(a, v(u(l1))+12)) = b(l)
	*J(p.Add(a, u(l1))) = 1
	d = l1
	goto a
k:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if n != 0 {
		goto l
	}
	o = 1016608
m:
	*I(p.Add(a, v(u(c))+12)) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	*I(p.Add(a, u(c))) = o
	q = Fn28921(m, c+16, c, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto n
	}
	goto i
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 140, 4)))
	o = E
	goto m
n:
	G = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if r == 0 {
		goto o
	}
	K = *I(p.Add(a, u(c)))
	m.T0[r].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto b
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn13824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, d, k, l, n, e, o, q, r, s, t, w, c, f, g i
	var x, y, z, A, C, D, E, F, G, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, b i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 172, 4)))
	e = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 172, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = m.G1
	c = 0
	if d == 245 {
		b = c
		goto a
	}
	if s != e {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	g = e + -247
	if 8 < u(g) {
		goto f
	}
	if i(1)<<(uint(g)%32)&259 != 0 {
		b = c
		goto a
	}
f:
	if u(e+-15) < 2 {
		b = c
		goto a
	}
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 376, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		b = c
		goto a
	}
	switch d + -252 {
	case 0, 3:
		goto g
	default:
	}
c:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 308, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 308, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if G != N {
		b = c
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if R != V {
		b = c
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if (X^Y)&32 != 0 {
		b = c
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+24))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 477, 1))))
	ac = *I(p.Add(a, v(u(l1))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 477, 1))))
	if ab != ae {
		b = c
		goto a
	}
	if e != 246 {
		goto h
	}
	af = *I(p.Add(a, v(u(l0))+96))
	ag = *I(p.Add(a, v(u(l1))+96))
	if af != ag {
		b = c
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 145, 1))))
	if ah != ai {
		b = c
		goto a
	}
h:
	if 12 < u(d) {
		goto d
	}
	if i(1)<<(uint(d)%32)&6272 == 0 {
		goto d
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 208, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 208, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if al != ap {
		b = c
		goto a
	}
d:
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1434, 2))))
	if ar&896 == 0 {
		goto e
	}
	switch d + -10 {
	case 0, 2:
		b = c
		goto a
	default:
	}
	if d != 7 {
		goto e
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1768, 1))))
	if as&1 != 0 {
		b = c
		goto a
	}
e:
	b = 1
a:
	return b
b:
	return 0
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1691, 1))))
	if D != 0 {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn13911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, e, y, f, z, A, C, c, d, D, E, F, G, K, L, o i
	var q, r, N, O, s, P, Q, R, S, g, t, T, U, V, W, X i
	var Y, Z, aa i
	var k, l, w, n, ab j
	x = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(y-f) < 136 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = f + 136
	c = f
e:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
	k = -4436860832214679552
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = k
	l = 0
	*J(p.Add(a, v(u(c))+80)) = l
	*J(p.Add(a, v(u(c))+72)) = k
	*J(p.Add(a, v(u(c))+64)) = k
	w = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = w
	*I(p.Add(a, v(u(c))+48)) = d
	*J(p.Add(a, v(u(c))+40)) = l
	n = 1
	*J(p.Add(a, v(u(c))+32)) = n
	*J(p.Add(a, v(u(c))+24)) = n
	*J(p.Add(a, v(u(c))+16)) = w
	*J(p.Add(a, v(u(c))+4)) = l
	D = 255
	*B(p.Add(a, v(u(c))+3)) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = n
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(d)
	E = i(*B(p.Add(a, v(u(c))+2)))
	F = 30
	*B(p.Add(a, u(c))) = b(F)
	G = E&252 | l4
	*B(p.Add(a, v(u(c))+2)) = b(G)
	*I(p.Add(a, v(u(c))+112)) = l3
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, v(u(c))+120)) = ab
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 37, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 129, 1))) = b(d)
	*B(p.Add(a, v(u(c))+128)) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 200, 4)))
	if L == d {
		goto f
	}
	o = *I(p.Add(a, v(u(l2))+88))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 130, 1))) = b(base.B2i32(o == 0))
	g = o
c:
	t = c + 104
	if g == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 0
b:
	Y = i(*B(p.Add(a, v(u(c))+2)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	aa = Y&253 | Z&2
	*B(p.Add(a, v(u(c))+2)) = b(aa)
	return c
d:
	z = Fn52150(m, e, 136)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto e
	}
	m.ExcPending = 0
	m.G0 = x
	Fn8954(m)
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
f:
	q = l2 + 40
	r = l2 + 4
	N = i(*B(p.Add(a, v(u(l2))+38)))
	Fn14567(m, q, l2, r, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l2))+88))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 130, 1))) = b(base.B2i32(s == 0))
	P = *I(p.Add(a, v(u(l2))+200))
	if P != 0 {
		g = s
		goto c
	}
	Q = i(*B(p.Add(a, v(u(l2))+38)))
	Fn14567(m, q, l2, r, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l2))+88))
	g = S
	goto c
g:
	T = *I(p.Add(a, v(u(l2))+12))
	if T != 1 {
		goto h
	}
	U = *I(p.Add(a, v(u(l2))+8))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 220, 4)))
	if W == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 0
		goto b
	}
h:
	Fn13912(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, c, N, O, P, Q, w, R, S, x, T, l, U, as, at, n i
	var au, d, av, W, aw, o, y, z, X, Y, ax, ay, az, aA, f, Z i
	var aB, aa, aC, aD, A, aE, aF, aG, C, ab, q, aH, ac, ad, g, D i
	var r, E, ae, F, af, aI, aJ, s, aK, e, aL, ag, aM, t, G, H i
	var ah, ai, aN, aO, aP, aQ, h, aj, aR, ak, aS, aT, K, aU, L, aV i
	var al, am, an, ao i
	var aW, ap, aX, aY, aq, aZ j
	_, _, _, _ = ay, aO, aX, aZ
	ar = m.G0
	c = ar - 544
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	O = *I(p.Add(a, v(u(l0))+v(k[1])))
	if O != 0 {
		goto f
	}
	P = 16
g:
	Q = N + P
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+12)), 0, 4))) = w
	R = N + base.B2i32(O == w)<<4
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 1))) = b(w)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if S != 0 {
		goto h
	}
	C = 0
i:
	ab = Q + 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if q != 0 {
		goto j
	}
	ac = 0
k:
	ad = *I(p.Add(a, v(u(l1))+12))
	if q == ad {
		an = C
		ao = ad
		goto l
	}
	D = ac
	E = q
	F = C
	g = D
	r = E
	ae = F
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aI = *I(p.Add(a, v(u(l0))+v(k[1])))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	s = m.T0[aJ].(func(*base.Module, i, i, i) i)(m, af, l0, base.B2i32(aI == 0))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if s == 0 {
		K = ae
		goto n
	}
	e = c + 32
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aL)
	ag = s + -120
	if 89 < u(ag) {
		goto o
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ag<<2)), 11141184, 4)))
	t = e
	G = aM
	H = 511
p:
	if H == 0 {
		goto q
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ah)
	ai = 1
	if ah != 0 {
		t = t + ai
		G = G + ai
		H = H + -1
		goto p
	}
b:
	aP = i(*B(p.Add(a, u(e))))
	if aP == 0 {
		goto r
	}
	aQ = Fn9471(m, e, 276951)
	a = m.M
	if aQ != 0 {
		goto c
	}
r:
	h = 0
s:
	aj = e + h
	if 511 == h {
		goto t
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(aR)
	ak = h + 1
	if ak != 14 {
		h = ak
		goto s
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	*I(p.Add(a, u(c))) = s
	Fn52178(m, 1181, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = 1
n:
	aY = *J(p.Add(a, v(u(l0))+2120))
	aq = 1
	*J(p.Add(a, v(u(l0))+2120)) = aY + aq
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	aZ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aU&63*1680, i(17712856), 8))), base.Ui64(aq)))
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 1))) = b(L)
	*J(p.Add(a, u(r))) = 0
	if g == L {
		al = L
		goto u
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	al = aV
u:
	am = *I(p.Add(a, v(u(l1))+12))
	if base.B2i32(g == am) == 0 {
		D = al
		E = g
		F = K
		g = D
		r = E
		ae = F
		goto m
	}
	an = K
	ao = am
l:
	*I(p.Add(a, u(ab))) = ao
	m.G0 = c + 544
	return an
f:
	P = 0
	goto g
h:
	x = S
	T = 0
v:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	U = *I(p.Add(a, u(x)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	n = m.T0[at].(func(*base.Module, i, i, i) i)(m, l, l0, l1+24+as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if n == 0 {
		A = T
		goto w
	}
	d = c + 32
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(av)
	W = n + -120
	if 89 < u(W) {
		goto x
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(W<<2)), 11141184, 4)))
	o = d
	y = aw
	z = 511
y:
	if z == 0 {
		goto z
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(X)
	Y = 1
	if X != 0 {
		o = o + Y
		y = y + Y
		z = z + -1
		goto y
	}
d:
	az = i(*B(p.Add(a, u(d))))
	if az == 0 {
		goto A
	}
	aA = Fn9471(m, d, 276951)
	a = m.M
	if aA != 0 {
		goto e
	}
A:
	f = 0
B:
	Z = d + f
	if 511 == f {
		goto C
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aB)
	aa = f + 1
	if aa != 14 {
		f = aa
		goto B
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = d
	*I(p.Add(a, v(u(c))+16)) = n
	Fn52178(m, 1181, 0, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	A = 1
w:
	aW = *J(p.Add(a, v(u(l0))+2168))
	ap = 1
	*J(p.Add(a, v(u(l0))+2168)) = aW + ap
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	aX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aE&63*1680, i(17712872), 8))), base.Ui64(ap)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	if aF != 0 {
		goto D
	}
	aG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 1))) = b(aG)
D:
	if U != 0 {
		x = U
		T = A
		goto v
	}
	C = A
	goto i
a:
	return 0
x:
	ay = Fn9475(m, n, d, 512)
	a = m.M
	goto d
z:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ax)
	goto d
C:
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aC)
	goto e
j:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ac = aH
	goto k
o:
	aO = Fn9475(m, s, e, 512)
	a = m.M
	goto b
q:
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aN)
	goto b
t:
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(aS)
	goto c
}
func Fn15025(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var W u
	a := m.M
	var X, e, c, g, Y, f, x, y, z, o, A, Z, aa, C, D, ab i
	var q, r, l, ac, s, n, ad, ae, af, E, F, G, ag, K, L, N i
	var O, P, ah, ai, Q, aj, ak, al, am, d, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, R, aB, aC, aD, aE, aF, aG, S i
	var aH, aI, aJ, aK, aL, aM i
	var t, T, k, w, aN, U j
	_, _, _, _, _, _ = ae, an, aq, az, aC, aD
	X = m.G0
	e = X - 400
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	base.MemoryFill(m, e+6, i(0), i(393))
	g = l0 + 84
	Y = m.G0
	f = Y - 16
	m.G0 = f
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	y = x + -1
	*I(p.Add(a, v(u(g))+32)) = y
	z = *I(p.Add(a, v(u(l2))+8))
	o = *I(p.Add(a, v(u(l2))+4))
	if o == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = z
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = o
	A = g + l1<<3
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if Z != l2 {
		goto j
	}
	aa = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+4)), 0, 4))) = aa
j:
	C = *I(p.Add(a, v(u(g))+24))
	if u(y) < u(C+-1) {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if x != C {
		goto k
	}
	Fn15029(m, D)
	a = m.M
b:
	m.G0 = f + 16
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 33, 1))))
	if af != 1 {
		goto l
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if u(E+-5) < 4 {
		goto m
	}
	if E != 15 {
		goto n
	}
m:
	F = i(*H(p.Add(a, u(c))))
	G = i(*H(p.Add(a, v(u(c))+4)))
	L = F
	N = G
	O = F + G + 1
o:
	P = O & 65535
	if P == 0 {
		goto p
	}
	base.MemoryCopy(m, e+12, c+6, P)
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 2))) = h(L)
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 2))) = h(N)
	ah = i(*H(p.Add(a, v(u(c))+2)))
	*H(p.Add(a, v(u(e))+8)) = h(ah)
l:
	ai = i(*B(p.Add(a, v(u(l2))+32)))
	if ai != 1 {
		goto q
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	ak = *I(p.Add(a, v(u(l2))+20))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<3)), 112, 8)))
	T = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(528), 8)))))
	if T&2305843009213693952 != 0 {
		goto f
	}
	k = T
r:
	W++
	if W&16383 == 0 {
		base.SpinRelax()
	}
	w = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, c, i(528), 8))), base.Ui64(k), base.Ui64(k-t)))
	if w == k {
		U = k
		goto g
	}
	if base.B2i32(w&2305843009213693952 == 0) == 0 {
		goto f
	}
	k = w
	goto r
k:
	ab = *I(p.Add(a, v(u(l2))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = ab
	Fn15030(m, f+8, D, f+4)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if q == r {
		n = q
		goto h
	}
	l = q
s:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if ac == l2 {
		n = l
		goto h
	}
	s = *I(p.Add(a, u(l)))
	if s != r {
		l = s
		goto s
	}
	n = s
h:
	if n == r {
		goto b
	}
	ad = *I(p.Add(a, v(u(g))+36))
	ae = Fn15031(m, ad, n)
	a = m.M
	goto b
n:
	ag = i(*H(p.Add(a, v(u(c))+4)))
	K = i(*H(p.Add(a, u(c))))
	L = K
	N = ag
	O = K
	goto o
c:
	aG = i(*B(p.Add(a, v(u(l2))+33)))
	if aG != 1 {
		goto t
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	m.T0[aI].(func(*base.Module, i, i))(m, S, e+6)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))) = 0
	aK = *I(p.Add(a, u(l2)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	m.T0[aL].(func(*base.Module, i))(m, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.G0 = e + 400
	return
g:
	if base.B2i32(u(Q) < 14)&i(base.Ui32(i(8707))>>(uint(Q)%32))|base.B2i32(U != t) != 0 {
		goto c
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	Fn15003(m, l0, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
f:
	d = c + 396
	an = Fn9546(m, d)
	a = m.M
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if ao == 0 {
		goto u
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	*I(p.Add(a, v(u(d))+76)) = ap + 1
v:
	aq = Fn9522(m, c+420, d)
	a = m.M
	ar = *I(p.Add(a, v(u(d))+72))
	if ar != 0 {
		goto v
	}
	as = *I(p.Add(a, v(u(d))+76))
	*I(p.Add(a, v(u(d))+76)) = as + -1
u:
	at = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(at)
	aN = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(528), 8))), base.Ui64(0-t)))
	au = *I(p.Add(a, v(u(c))+524))
	if au == 0 {
		goto w
	}
	Fn14994(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
w:
	aw = i(*B(p.Add(a, v(u(d))+80)))
	if aw != 1 {
		goto x
	}
	ax = 0
	*B(p.Add(a, v(u(d))+80)) = b(ax)
	ay = *I(p.Add(a, v(u(d))+76))
	if ay != 0 {
		goto d
	}
e:
	aD = Fn9550(m, d)
	a = m.M
	U = aN
	goto g
q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	Fn15002(m, c, l0, al, 488, l2)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto c
	}
a:
	return
d:
	aC = Fn9517(m, c+420)
	a = m.M
	goto e
x:
	az = Fn9546(m, d)
	a = m.M
	aA = *I(p.Add(a, v(u(d))+72))
	R = aA + -1
	*I(p.Add(a, v(u(d))+72)) = R
	if R != 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(d))+76))
	if aB == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn16751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c j
	var w, x, y, z, e, A, B, C, f, E, g, h, k, l, F, n d
	var o, q, r, s, t d
	var G, H, K, L, N, O, P i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if l6 == 0 {
		goto c
	}
	if l7 == 0 {
		goto d
	}
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(l2))) = base.F64_sub(w, base.F64_sub(l5, x))
	*J(p.Add(a, u(l4))) = b + -1
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	z = *D(p.Add(a, u(l1)))
	e = base.F64_sub(l5, z)
	*D(p.Add(a, u(l3))) = base.F64_sub(y, base.F64_mul(e, e))
a:
	n = *D(p.Add(a, u(l1)))
	if base.I64_reinterpret_f64(n)&9223372036854775807 < 9218868437227405312 {
		o = n
		goto e
	}
	Fn13471(m, l0, 936065)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = d(0)
e:
	*D(p.Add(a, u(l1))) = o
	q = *D(p.Add(a, u(l2)))
	if base.I64_reinterpret_f64(q)&9223372036854775807 < 9218868437227405312 {
		r = q
		goto f
	}
	Fn13471(m, l0, 936065)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	r = d(0)
f:
	*D(p.Add(a, u(l2))) = r
	if l3 == 0 {
		goto g
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.I64_reinterpret_f64(s)&9223372036854775807 < 9218868437227405312 {
		t = s
		goto h
	}
	Fn13471(m, l0, 936065)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = d(0)
h:
	*D(p.Add(a, u(l3))) = t
g:
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8964, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 4)))
	return base.B2i32(P == 3)
c:
	c = b + 1
	*J(p.Add(a, u(l4))) = c
	if b != 0 {
		goto i
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	goto a
d:
	*J(p.Add(a, u(l4))) = b + 1
	if b != 0 {
		goto j
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l5
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	g = d(0)
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = g
	goto a
j:
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(l2))) = base.F64_add(A, base.F64_sub(l5, B))
	C = *D(p.Add(a, u(l1)))
	f = base.F64_sub(l5, C)
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	g = base.F64_add(base.F64_mul(f, f), E)
	goto k
i:
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	k = base.F64_sub(l5, h)
	l = base.F64_add(h, base.F64_div(k, base.F64_convert_i64_u(c)))
	*D(p.Add(a, u(l1))) = l
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, u(l2))) = base.F64_add(base.F64_mul(k, base.F64_sub(l5, l)), F)
	goto a
b:
	return 0
}
func Fn17340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, l, n, o, E, q, F, G, H, r, J, s, t, K, L i
	var w, x, N, O, P, y, z, Q, R, S, T, U, V, f, W, X i
	var Y, A, Z, aa, ab, g, ac, ad, ae, af, ag, ah, C, ai, h, d i
	var k, aj, ak, al, e i
	var am j
	_ = S
	D = m.G0
	c = D - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 98, 1))))
	if o == 245 {
		goto h
	}
	if o != 6 {
		goto i
	}
	E = 1
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	e = 0
c:
	m.G0 = c + 48
	return e
d:
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	k = *I(p.Add(a, v(u(c))+44))
	if k == 0 {
		e = d
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	m.T0[ak].(func(*base.Module, i))(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = d
	goto c
f:
	ai = i(*B(p.Add(a, v(u(l0))+105)))
	h = ai
	d = 1
	goto d
g:
	h = C
	d = 0
	goto d
j:
	if Z != 0 {
		goto f
	}
	af = *I(p.Add(a, v(u(l0))+116))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 106, 1))))
	C = ah
	goto g
b:
	ab = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if g == 0 {
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
k:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
a:
	return 0
i:
	s = 0
	t = l0 + 160
	K = Fn17285(m, l, s, t, 261967, c+44, s, c+43)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto f
	}
	w = 1
	x = *I(p.Add(a, v(u(l0))+116))
	N = i(*B(p.Add(a, v(u(c))+43)))
	if N != w {
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))))
	if P != 0 {
		h = w
		d = 0
		goto d
	}
	y = *I(p.Add(a, v(u(c))+44))
	z = 0
	*I(p.Add(a, v(u(c))+44)) = z
	Q = 1
	*B(p.Add(a, v(u(c))+32)) = b(Q)
	*B(p.Add(a, v(u(c))+12)) = b(z)
	*I(p.Add(a, v(u(c))+8)) = y
	if y != 0 {
		goto m
	}
	R = 1
	*B(p.Add(a, v(u(c))+12)) = b(R)
m:
	S = Fn28887(m, l1, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = i(*B(p.Add(a, v(u(c))+32)))
	if U != 1 {
		goto e
	}
	V = i(*B(p.Add(a, v(u(c))+12)))
	if V&1 != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(c))+8))
	if f == 0 {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i))(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	C = 0
	goto g
h:
	q = Fn17312(m, n, l1, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if q == 0 {
		goto n
	}
	r = l0 + 105
o:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(J)
	e = q
	goto c
n:
	G = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	r = H + 106
	goto o
l:
	A = 0
	Z = Fn17338(m, x, A, 261967, t, l0+180, l1, A, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto j
	goto a
}
func Fn17856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, c, H, e, K, f, L, z, g, N, h, k, l, n, A, O i
	var o, P, d, q, Q, R, T, U, V, W, r, C, X, s, t, D i
	var Y, w, Z, aa, ab, ac, ad, ae, af, x, y, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, E, F, aq, ar, as i
	var at, au, av j
	_, _, _ = L, P, ag
	G = m.G0
	c = G - 32
	m.G0 = c
	Fn17859(m, c+20, l2, l3, l3-l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	L = base.B2i32(f < e)
	if f < e {
		goto e
	}
	z = f
f:
	if z == 0 {
		goto a
	}
	g = c + 8
	N = *I(p.Add(a, v(u(c))+20))
	if f < e {
		goto g
	}
	h = c + 20
h:
	k = 111
	l = 9694896
i:
	n = i(u(k) >> 1)
	A = l + n<<3
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	o = Fn9471(m, O, h)
	a = m.M
	P = base.B2i32(o < 0)
	if o < 0 {
		goto j
	}
	d = l
k:
	if o < 0 {
		goto l
	}
	q = n
m:
	if q != 0 {
		k = q
		l = d
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	if d == 9695784 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = Fn9471(m, h, Q)
	a = m.M
	if R != 0 {
		goto c
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))) = b(T)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*B(p.Add(a, u(g))) = b(U)
c:
	at = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l0))) = at
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = V
	W = *I(p.Add(a, v(u(l0))+4))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if r < 0 {
		goto n
	}
	C = r
o:
	if C != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+24))
	s = i(*S(p.Add(a, v(u(c))+31)))
	if s < 0 {
		goto p
	}
	t = s
q:
	if 2 < u(t) {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Y = *I(p.Add(a, v(u(c))+20))
	if s < 0 {
		goto r
	}
	w = c + 20
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	m.T0[aa].(func(*base.Module, i, i, i, i))(m, c+8, D, w, w+t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if -1 < r {
		goto t
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
t:
	au = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l0))) = au
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+4))
	x = i(*S(p.Add(a, v(u(l0))+11)))
	if x < 0 {
		goto u
	}
	y = x
v:
	if y == 12 {
		goto w
	}
	if y != 1 {
		goto x
	}
w:
	ag = Fn9696(m, l0, c+20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
a:
	aq = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aq {
		goto y
	}
	ar = *I(p.Add(a, v(u(c))+20))
	as = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ar, as&2147483647)
	a = m.M
y:
	m.G0 = c + 32
	return
b:
	return
e:
	z = K
	goto f
x:
	if -1 < x {
		goto z
	}
	ap = *I(p.Add(a, u(l0)))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(E)
	*I(p.Add(a, v(u(l0))+4)) = E
	goto a
d:
	ai = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < aj {
		goto A
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
A:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < am {
		goto B
	}
	an = *I(p.Add(a, v(u(c))+20))
	ao = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, an, ao&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
g:
	h = N
	goto h
j:
	d = A + 8
	goto k
l:
	q = k + (n ^ -1)
	goto m
n:
	C = W
	goto o
p:
	t = X
	goto q
r:
	w = Y
	goto s
u:
	y = af
	goto v
z:
	F = 0
	*B(p.Add(a, v(u(l0))+11)) = b(F)
	*B(p.Add(a, u(l0))) = b(F)
	goto a
}
func Fn17867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, c, H, e, K, f, L, z, g, N, h, k, l, n, A, O i
	var o, P, d, q, Q, R, T, U, V, W, r, C, X, s, t, D i
	var Y, w, Z, aa, ab, ac, ad, ae, af, x, y, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, E, F, aq, ar, as i
	var at, au, av j
	_, _, _ = L, P, ag
	G = m.G0
	c = G - 32
	m.G0 = c
	Fn9662(m, c+20, l2, l3, l3-l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	L = base.B2i32(f < e)
	if f < e {
		goto e
	}
	z = f
f:
	if z == 0 {
		goto a
	}
	g = c + 8
	N = *I(p.Add(a, v(u(c))+20))
	if f < e {
		goto g
	}
	h = c + 20
h:
	k = 111
	l = 9694896
i:
	n = i(u(k) >> 1)
	A = l + n<<3
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	o = Fn9471(m, O, h)
	a = m.M
	P = base.B2i32(o < 0)
	if o < 0 {
		goto j
	}
	d = l
k:
	if o < 0 {
		goto l
	}
	q = n
m:
	if q != 0 {
		k = q
		l = d
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	if d == 9695784 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = Fn9471(m, h, Q)
	a = m.M
	if R != 0 {
		goto c
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))) = b(T)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*B(p.Add(a, u(g))) = b(U)
c:
	at = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l0))) = at
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = V
	W = *I(p.Add(a, v(u(l0))+4))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if r < 0 {
		goto n
	}
	C = r
o:
	if C != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+24))
	s = i(*S(p.Add(a, v(u(c))+31)))
	if s < 0 {
		goto p
	}
	t = s
q:
	if 2 < u(t) {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Y = *I(p.Add(a, v(u(c))+20))
	if s < 0 {
		goto r
	}
	w = c + 20
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	m.T0[aa].(func(*base.Module, i, i, i, i))(m, c+8, D, w, w+t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if -1 < r {
		goto t
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
t:
	au = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l0))) = au
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+4))
	x = i(*S(p.Add(a, v(u(l0))+11)))
	if x < 0 {
		goto u
	}
	y = x
v:
	if y == 12 {
		goto w
	}
	if y != 1 {
		goto x
	}
w:
	ag = Fn9696(m, l0, c+20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
a:
	aq = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aq {
		goto y
	}
	ar = *I(p.Add(a, v(u(c))+20))
	as = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ar, as&2147483647)
	a = m.M
y:
	m.G0 = c + 32
	return
b:
	return
e:
	z = K
	goto f
x:
	if -1 < x {
		goto z
	}
	ap = *I(p.Add(a, u(l0)))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(E)
	*I(p.Add(a, v(u(l0))+4)) = E
	goto a
d:
	ai = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < aj {
		goto A
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
A:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < am {
		goto B
	}
	an = *I(p.Add(a, v(u(c))+20))
	ao = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, an, ao&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
g:
	h = N
	goto h
j:
	d = A + 8
	goto k
l:
	q = k + (n ^ -1)
	goto m
n:
	C = W
	goto o
p:
	t = X
	goto q
r:
	w = Y
	goto s
u:
	y = af
	goto v
z:
	F = 0
	*B(p.Add(a, v(u(l0))+11)) = b(F)
	*B(p.Add(a, u(l0))) = b(F)
	goto a
}
func Fn18231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, E, F, s, G, H, J, K, L, t, w, N, O, x, P, c i
	var d, k, e, l, f, y, Q, R, S, T, U, V, W, X, Y, g i
	var Z, aa, z, ab, ac, ad, ae, af, ag, n, ah, ai, A, aj, o i
	var C, D, q, h j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 132, 4)))
	C = m.T0[H].(func(*base.Module, i) j)(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if 64 < u(w) {
		q = C
		goto g
	}
	D = -1
	q = C & (D<<(uint(base.I64_extend_i32_u(w+-1))%64) ^ D)
g:
	N = *I(p.Add(a, v(u(l0))+44))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if O != 1 {
		goto h
	}
	x = 0
	*I(p.Add(a, v(u(l0))+172)) = x
	*B(p.Add(a, v(u(l0))+176)) = b(x)
	P = *I(p.Add(a, v(u(l0))+160))
	Fn9058(m, P)
	a = m.M
h:
	c = l0 + 160
	d = 0
	*B(p.Add(a, v(u(l0))+176)) = b(d)
	*I(p.Add(a, v(u(l0))+172)) = d
	*I(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+160)) = 9359917
	*I(p.Add(a, v(u(l0))+168)) = N
	if q == 0 {
		goto e
	}
	k = r + 4
	h = q
	e = d
i:
	if h&1 == 0 {
		n = e
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if l == y {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	S = Fn9471(m, Q, R)
	a = m.M
	if S != 0 {
		goto k
	}
j:
	T = *I(p.Add(a, u(f)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 144, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
l:
	if g != 0 {
		goto m
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8964, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 72, 4)))
	if aa != 3 {
		n = e
		goto b
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	if z != 0 {
		goto d
	}
c:
	ah = *I(p.Add(a, v(u(l0))+44))
	ai = i(*B(p.Add(a, v(u(l0))+40)))
	if ai != 1 {
		goto n
	}
	A = 0
	*I(p.Add(a, v(u(l0))+36)) = A
	*B(p.Add(a, v(u(l0))+40)) = b(A)
	aj = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aj)
	a = m.M
n:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ah
	return l0 + 24
a:
	return 0
d:
	return 0
e:
	return c
b:
	if 2 <= v(h) {
		k = k + 4
		h = j(v(h) >> 1)
		e = n
		goto i
	}
	goto e
k:
	X = Fn11996(m, l, f, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = X
	goto l
m:
	if e&1 == 0 {
		goto o
	}
	ab = Fn28767(m, c, 1409934, 1, 15060140)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	ad = Fn28763(m, c, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto c
	}
f:
	n = 1
	goto b
o:
	af = Fn28758(m, c, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn19389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, y, z, A, n, C, D, g, E, o, k, c, l, F, G, K i
	var L, q, N, O, r, P, Q, s, R, S, t, T, U, V, W, w i
	var X, Y, e, x, d, Z j
	_ = F
	f = 0
	y = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = X
	A = 12
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = f
	e = 0
	*J(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(l0))) = 9948048
	C = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(C)
	D = 256
	*H(p.Add(a, v(u(l0))+96)) = h(D)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = e
	E = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if E&4096 != 0 {
		o = g
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = x
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	k = 1
	*I(p.Add(a, v(u(l0))+136)) = k
	*B(p.Add(a, v(u(l0))+132)) = b(k)
	*I(p.Add(a, v(u(l0))+128)) = k
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+120)) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+212)) = c
	l = 15060140
	*I(p.Add(a, v(u(l0))+208)) = l
	*J(p.Add(a, v(u(l0))+200)) = d
	*B(p.Add(a, v(u(l0))+196)) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	*I(p.Add(a, v(u(l0))+188)) = l
	*J(p.Add(a, v(u(l0))+180)) = d
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = l
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10035672
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	F = Fn17274(m, l0+220, l1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		K = i(m.ExcTag)
		Z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = y
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
		if L != 1 {
		} else {
			q = 0
			*I(p.Add(a, v(u(l0))+212)) = q
			*B(p.Add(a, v(u(l0))+216)) = b(q)
			N = *I(p.Add(a, v(u(l0))+200))
			Fn9058(m, N)
			a = m.M
			*J(p.Add(a, v(u(l0))+200)) = 0
		}
		O = i(*B(p.Add(a, v(u(l0))+196)))
		if O != 1 {
		} else {
			r = 0
			*I(p.Add(a, v(u(l0))+192)) = r
			*B(p.Add(a, v(u(l0))+196)) = b(r)
			P = *I(p.Add(a, v(u(l0))+180))
			Fn9058(m, P)
			a = m.M
			*J(p.Add(a, v(u(l0))+180)) = 0
		}
		Q = i(*B(p.Add(a, v(u(l0))+176)))
		if Q != 1 {
		} else {
			s = 0
			*I(p.Add(a, v(u(l0))+172)) = s
			*B(p.Add(a, v(u(l0))+176)) = b(s)
			R = *I(p.Add(a, v(u(l0))+160))
			Fn9058(m, R)
			a = m.M
			*J(p.Add(a, v(u(l0))+160)) = 0
		}
		*I(p.Add(a, u(l0))) = 9948048
		S = i(*B(p.Add(a, v(u(l0))+40)))
		if S != 1 {
		} else {
			t = 0
			*I(p.Add(a, v(u(l0))+36)) = t
			*B(p.Add(a, v(u(l0))+40)) = b(t)
			T = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, T)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(Z)
			m.ExcPending = 1
		}
		return 0
	}
	U = 245
	*B(p.Add(a, v(u(l0))+98)) = b(U)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4))) = 0
	*I(p.Add(a, v(u(l0))+48)) = 2
	*I(p.Add(a, v(u(l0))+44)) = 16044356
	V = 31
	*B(p.Add(a, v(u(l0))+104)) = b(V)
	*I(p.Add(a, v(u(l0))+80)) = -1
	W = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if W&4096 != 0 {
		w = 1
	} else {
		w = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = w
	return l0
}
func Fn20453(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, h, j, l, z, A, C, D, E, F, n, G, H, J, K, o i
	var L, N, q, r, O, P, s, d, t, w, c, Q, R, T, U, V i
	var W, X, e, Y, f, g, Z, aa, ab, x, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an i
	_ = G
	y = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		Fn9016(m, h)
		a = m.M
	}
	j = 0
	*I(p.Add(a, v(u(l0))+4)) = j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l == j {
		goto a
	}
	Fn28622(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = 0
	*I(p.Add(a, v(u(l0))+100)) = A
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704300, 1))))
	if C != 1 {
		goto a
	}
	D = 0
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 23988276, 1))))
	if E == D {
		goto a
	}
	F = 0
	n = *I(p.Add(a, k[3]))
	if n == F {
		goto d
	}
	G = Fn3900(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
d:
	K = 0
	*B(p.Add(a, k[4])) = b(K)
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if o == 0 {
		goto e
	}
	L = Fn20440(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn9018(m, L, 32)
	a = m.M
e:
	q = 0
	*I(p.Add(a, v(u(l0))+180)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if r == q {
		goto f
	}
	O = Fn20441(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn9018(m, O, 28)
	a = m.M
f:
	s = 0
	*I(p.Add(a, v(u(l0))+184)) = s
	d = *I(p.Add(a, v(u(l0))+88))
	if d == s {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+92))
	if d == t {
		e = d
		goto h
	}
	w = t
i:
	c = w + -24
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < Q {
		goto j
	}
	R = *I(p.Add(a, v(u(c))+12))
	T = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, R, T&2147483647)
	a = m.M
j:
	U = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < U {
		goto k
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
k:
	if c != d {
		w = c
		goto i
	}
	X = *I(p.Add(a, v(u(l0))+88))
	e = X
h:
	*I(p.Add(a, v(u(l0))+92)) = d
	Y = *I(p.Add(a, v(u(l0))+96))
	Fn9018(m, e, Y-e)
	a = m.M
g:
	f = 0
l:
	g = l0 + f
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+79)), 0, 1))))
	if -1 < Z {
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g+68)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g+76)), 0, 4)))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
m:
	x = f + -12
	if x != -24 {
		f = x
		goto l
	}
	ac = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < ac {
		goto n
	}
	ad = *I(p.Add(a, v(u(l0))+44))
	ae = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
n:
	af = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < af {
		goto o
	}
	ag = *I(p.Add(a, v(u(l0))+32))
	ah = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
o:
	ai = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < ai {
		goto p
	}
	aj = *I(p.Add(a, v(u(l0))+20))
	ak = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
p:
	al = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < al {
		goto q
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, am, an&2147483647)
	a = m.M
q:
	return l0
c:
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn20868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, F, e, s, t, b, G, k, w, H, K, L, N, d, O, P i
	var Q, R, S, T, U, V, f, W, l, X, Y, Z, c, g, n, x i
	var aa, ab, o, q, y, ac, r, ad, z, A, B, C, D, ae, E, af i
	var ag, ah j
	_ = T
	h = 0
	F = m.G0
	e = F - 64
	m.G0 = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 47
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	b = Fn20689(m, e+4, l1, t, h, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = k
	w = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = w + 528
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 524, 4)))
	*I(p.Add(a, v(u(b))+48)) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	L = Fn20765(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		g = h
		goto b
	}
	d = 0
	O = *I(p.Add(a, v(u(l0))+216))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	Q = Fn26118(m, t, l1, O, d, d, 2, 3, P, d, d, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		g = d
		goto b
	}
	V = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 1048, 4))) = k
	f = *I(p.Add(a, v(u(l1))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	l = *I(p.Add(a, v(u(f))+4))
	if u(W-l) < 32 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = l + 32
	c = l
e:
	if c == 0 {
		g = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = k
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*I(p.Add(a, u(c))) = 10738884
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = ah
	g = c
b:
	n = *I(p.Add(a, v(u(b))+20))
	x = *I(p.Add(a, v(u(b))+24))
	if n == x {
		goto f
	}
	aa = *I(p.Add(a, v(u(b))+16))
	ab = *I(p.Add(a, v(u(b))+36))
	o = n * 40
	q = n
g:
	y = base.I32_div_u_s(q, i(25))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa+ab<<2+y<<2)), 0, 4)))
	r = ac + (o - y*1000)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 4)))
	z = 1
	A = i(u(ad) >> (uint(z) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4))) = A
	B = q + z
	if x != B {
		o = o + 40
		q = B
		goto g
	}
f:
	C = *I(p.Add(a, u(b)))
	D = 0
	*I(p.Add(a, u(b))) = D
	ae = *I(p.Add(a, v(u(b))+28))
	E = i(u(ae) >> 1)
	*I(p.Add(a, v(u(b))+24)) = E
	*I(p.Add(a, v(u(b))+20)) = E
	if C == D {
		goto h
	}
	Fn20692(m, b, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	m.G0 = e + 64
	return g
a:
	return 0
c:
	S = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	T = Fn20728(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
d:
	X = Fn52150(m, f, 32)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = X
		goto e
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, H, e, s, t, b, K, k, w, L, N, O, P, d, Q, R i
	var x, S, T, U, V, W, X, Y, f, Z, l, aa, ab, ac, c, g i
	var n, y, ad, ae, o, q, z, af, r, ag, A, C, D, E, F, ah i
	var G, ai i
	var aj j
	_ = W
	h = 0
	H = m.G0
	e = H - 64
	m.G0 = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 48
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	b = Fn20689(m, e+4, l1, t, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = k
	w = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = w + 528
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 524, 4)))
	*I(p.Add(a, v(u(b))+48)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	O = Fn20765(m, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		g = h
		goto b
	}
	d = 0
	Q = *I(p.Add(a, v(u(l0))+216))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 1))))
	x = 2
	S = *I(p.Add(a, v(u(l0))+224))
	T = Fn26118(m, t, l1, Q, d, R<<1&x, x, 3, S, d, d, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T == 0 {
		g = d
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 1048, 4))) = k
	f = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	l = *I(p.Add(a, v(u(f))+4))
	if u(Z-l) < 24 {
		goto d
	}
	*I(p.Add(a, v(u(f))+4)) = l + 24
	c = l
e:
	if c == 0 {
		g = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = k
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*I(p.Add(a, u(c))) = 10739068
	g = c
b:
	n = *I(p.Add(a, v(u(b))+20))
	y = *I(p.Add(a, v(u(b))+24))
	if n == y {
		goto f
	}
	ad = *I(p.Add(a, v(u(b))+16))
	ae = *I(p.Add(a, v(u(b))+36))
	o = n * 40
	q = n
g:
	z = base.I32_div_u_s(q, i(25))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae<<2+z<<2)), 0, 4)))
	r = af + (o - z*1000)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 4)))
	A = 1
	C = i(u(ag) >> (uint(A) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4))) = C
	D = q + A
	if y != D {
		o = o + 40
		q = D
		goto g
	}
f:
	E = *I(p.Add(a, u(b)))
	F = 0
	*I(p.Add(a, u(b))) = F
	ah = *I(p.Add(a, v(u(b))+28))
	G = i(u(ah) >> 1)
	*I(p.Add(a, v(u(b))+24)) = G
	*I(p.Add(a, v(u(b))+20)) = G
	if E == F {
		goto h
	}
	Fn20692(m, b, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	m.G0 = e + 64
	return g
a:
	return 0
c:
	V = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	W = Fn20728(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
d:
	aa = Fn52150(m, f, 24)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = aa
		goto e
	}
	m.ExcPending = 0
	m.G0 = e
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
func Fn22620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, c, K, L, N, O, P, l, aw, n, ax, ay, az, aA, aB, Q i
	var aC, aD, aE, R, aF, o, q, S, T, U, r, V, s, W, aG, t i
	var X, f, Y, aH, w, Z, x, aI, aJ, aK, aL, aa, g, aM, aN, aO i
	var aP, ab, aQ, aR, aS, ac, aT, y, z, ad, ae, af, A, ag, C, ah i
	var aU, D, ai, k, aj, aV, E, ak, F, aW, aX, aY, aZ, a0, a1 i
	var d, al, am, an, G, ao, ap, e, aq, ar, as, J, at, au j
	_, _, _, _, _, _, _, _ = ay, aA, aD, aK, aO, aR, aY, a0
	av = m.G0
	c = av - 64
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if N == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(L))+4))
	P = 1
	l = O
c:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 160, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	if P&1 != 0 {
		goto d
	}
	ay = Fn9813(m, l1, 44)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9813(m, l2, 44)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aw+ax*112)), 56, 4)))
	aC = Fn9478(m, Q)
	a = m.M
	aD = Fn28764(m, l1, Q, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(n))+104))
	if R != 0 {
		goto e
	}
	d = 0
f:
	aG = m.G0
	t = aG - 16
	m.G0 = t
	if !(-1 < d) {
	}
	X = Fn65655(m, t+15, d)
	a = m.M
	f = c + X
	if X&1 != 0 {
		goto g
	}
	w = f
	an = d
h:
	if u(w) <= u(c) {
		goto i
	}
	Z = w
	G = an
j:
	x = Z + -2
	ao = 100
	ap = base.I64_div_u_s(G, ao)
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(G-ap*ao)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(aI)
	if u(c) < u(x) {
		Z = x
		G = ap
		goto j
	}
i:
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aJ)
	m.G0 = t + 16
	aK = Fn28764(m, l2, c, f-c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aa = l + 4
	if aa != O+N<<2 {
		P = 0
		l = aa
		goto c
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if g == 0 {
		goto k
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 160, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	aO = Fn9813(m, l1, 44)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aN*112)), 56, 4)))
	aQ = Fn9478(m, ab)
	a = m.M
	aR = Fn28764(m, l1, ab, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(g))+104))
	if ac != 0 {
		goto l
	}
	e = 0
m:
	aU = m.G0
	D = aU - 16
	m.G0 = D
	if !(-1 < e) {
	}
	ai = Fn65655(m, D+15, e)
	a = m.M
	k = c + ai
	if ai&1 != 0 {
		goto n
	}
	E = k
	as = e
o:
	if u(E) <= u(c) {
		goto p
	}
	ak = E
	J = as
q:
	F = ak + -2
	at = 100
	au = base.I64_div_u_s(J, at)
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(J-au*at)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))) = h(aW)
	if u(c) < u(F) {
		ak = F
		J = au
		goto q
	}
p:
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(aX)
	m.G0 = D + 16
	aY = Fn9813(m, l2, 44)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn28764(m, l2, c, k-c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	m.G0 = c + 64
	return
a:
	return
e:
	aF = *I(p.Add(a, v(u(n))+100))
	o = 0
	q = aF
	S = R << 2
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 2))))
	if U < o {
		goto s
	}
	r = U
t:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 10, 2))))
	if u(V) < u(r) {
		goto u
	}
	s = V
v:
	W = S + -4
	if W != 0 {
		o = s
		q = q + 4
		S = W
		goto r
	}
	d = base.I64_extend_i32_u(s)
	goto f
s:
	r = o
	goto t
u:
	s = r
	goto v
g:
	Y = f + -1
	al = 10
	am = base.I64_div_u_s(d, al)
	aH = base.I32_wrap_i64(d-am*al) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aH)
	w = Y
	an = am
	goto h
l:
	aT = *I(p.Add(a, v(u(g))+100))
	y = 0
	z = aT
	ad = ac << 2
w:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 2))))
	if af < y {
		goto x
	}
	A = af
y:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 10, 2))))
	if u(ag) < u(A) {
		goto z
	}
	C = ag
A:
	ah = ad + -4
	if ah != 0 {
		y = C
		z = z + 4
		ad = ah
		goto w
	}
	e = base.I64_extend_i32_u(C)
	goto m
x:
	A = y
	goto y
z:
	C = A
	goto A
n:
	aj = k + -1
	aq = 10
	ar = base.I64_div_u_s(e, aq)
	aV = base.I32_wrap_i64(e-ar*aq) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(aV)
	E = aj
	as = ar
	goto o
}
func Fn22813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, d, ai, aj, ak, al, C, c, D, E, F, am, an, ao, ap, aq i
	var ar, as, at, l, au, av, G, s, K, aw, ax, ay, az, aA, aB, aC i
	var t, w, g, f, aD, x, L, N, n, aE, O, aF, aG, P, aH, aI i
	var aJ, e, y, Q, aK, aL, R, aM, S, o, aN, T, z, aO, aP, V i
	var aQ, W, q, aR, aS, aT, aU, X, Y, A, aV, Z, aa, r, ab, aW i
	var aX, aY, aZ, ac, a0, a1, ad, ae, a2, a3, af i
	var ag, a4 j
	_, _, _ = as, aK, aO
	ah = m.G0
	d = ah - 176
	m.G0 = d
	ai = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	aj = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12)))
	ak = Fn26109(m, l1, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	if ak != 0 {
		af = 1
		goto m
	}
	ag = 0
	*J(p.Add(a, base.MemoryEA32(m, u(d+152), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA32(m, u(d), 144, 152))) = ag
	*I(p.Add(a, v(u(d))+140)) = -1
	C = 0
	*H(p.Add(a, v(u(d))+12)) = h(C)
	c = d + 148
	D = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	if D == C {
		goto n
	}
	Fn9058(m, D)
	a = m.M
	*I(p.Add(a, u(c))) = 0
n:
	E = *I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8)))
	if E == 0 {
		goto o
	}
	Fn9058(m, E)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = 0
o:
	F = *I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12)))
	if F == 0 {
		goto p
	}
	Fn9058(m, F)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = 0
p:
	*J(p.Add(a, base.MemoryEA32(m, u(c), 12, 20))) = 12884901889
	am = 0
	*B(p.Add(a, base.MemoryEA32(m, u(d), 172, 173))) = b(am)
	an = *I(p.Add(a, base.MemoryEA32(m, u(l1), 1032, 1036)))
	ao = *I(p.Add(a, base.MemoryEA32(m, u(l1), 1036, 1040)))
	ap = Fn25465(m, d+16, l1, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		ad = 1
		goto q
	}
	ar = 0
	*B(p.Add(a, v(u(d))+115)) = b(ar)
	as = Fn25475(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6340, 6344)))
	if l == 0 {
		goto r
	}
	au = *I(p.Add(a, v(u(l1))+1024))
	av = *I(p.Add(a, base.MemoryEA32(m, u(l), 8, 12)))
	*I(p.Add(a, base.MemoryEA32(m, u(au), 1084, 1088))) = av
r:
	G = *I(p.Add(a, v(u(l1))+v(k[5])))
	s = 0
	*I(p.Add(a, v(u(l1))+v(k[5]))) = s
	K = *I(p.Add(a, v(u(l1))+v(k[6])))
	*I(p.Add(a, v(u(l1))+v(k[6]))) = s
	aw = Fn26114(m, l1, d+12, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l1))+v(k[6]))) = K
	X = 1
	Y = G
t:
	*I(p.Add(a, v(u(l1))+v(k[5]))) = Y
	A = X
u:
	if l != 0 {
		Z = A
		goto g
	}
	aV = *I(p.Add(a, v(u(l1))+1024))
	r = aV
	ab = A
v:
	Fn25478(m, r)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA32(m, u(r), 1084, 1088)))
	Fn23201(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, v(u(r))+1084)) = 0
	ad = ab
q:
	ae = *I(p.Add(a, u(c)))
	if ae == 0 {
		goto w
	}
	Fn9058(m, ae)
	a = m.M
	a2 = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, a2)
	a = m.M
	a3 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, a3)
	a = m.M
w:
	af = ad
m:
	m.G0 = d + 176
	return af
f:
	return 0
a:
	aZ = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ac = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	if ac == 0 {
		goto x
	}
	Fn9058(m, ac)
	a = m.M
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8)))
	Fn9058(m, a0)
	a = m.M
	a1 = *I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12)))
	Fn9058(m, a1)
	a = m.M
x:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto f
g:
	aa = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA32(m, u(aa), 1084, 1088))) = 0
	r = aa
	ab = Z
	goto v
s:
	*I(p.Add(a, v(u(l1))+v(k[5]))) = G
	*I(p.Add(a, v(u(l1))+v(k[6]))) = K
	ay = *I(p.Add(a, base.MemoryEA32(m, u(l1), 8964, 8968)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(ay), 72, 76)))
	if az == 3 {
		A = 1
		goto u
	}
	if l == 0 {
		goto y
	}
	aA = *I(p.Add(a, v(u(l1))+1024))
	aB = Fn22816(m, l1, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		Z = 1
		goto g
	}
y:
	t = *I(p.Add(a, v(u(l1))+1024))
	w = 0
	g = *I(p.Add(a, base.MemoryEA32(m, u(t), 4, 8)))
	if 29 < g {
		goto z
	}
	switch g + -1 {
	case 0, 4, 5:
		goto c
	default:
		f = w
	case 3:
		goto h
	case 6:
		goto i
	}
b:
	aD = *I(p.Add(a, base.MemoryEA32(m, u(t), 972, 976)))
	switch aD + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		x = f
	}
j:
	L = *I(p.Add(a, v(u(t))+68))
	if L == 0 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA32(m, u(L), 132, 136)))
	if N == 0 {
		goto k
	}
	n = N
C:
	aE = *I(p.Add(a, base.MemoryEA32(m, u(n), 436, 440)))
	if aE < 6 {
		goto D
	}
	*B(p.Add(a, base.MemoryEA32(m, u(n), 624, 625))) = b(x)
D:
	O = *I(p.Add(a, u(n)))
	if O != 0 {
		n = O
		goto C
	}
k:
	aF = *I(p.Add(a, v(u(l1))+v(k[5])))
	*I(p.Add(a, v(u(l1))+v(k[5]))) = 0
	Fn22752(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = 0
	Fn26621(m, l1, P, P)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn26433(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = m.G1
	e = *I(p.Add(a, base.MemoryEA32(m, u(aJ+544), 0, 4)))
	y = *I(p.Add(a, v(u(l1))+1160))
	if y == 0 {
		goto E
	}
	if e == 0 {
		goto d
	}
	Q = *I(p.Add(a, v(u(l1))+1156))
	aK = 2200
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4)))))
	R = aL & -4
	aM = R | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4))), u(aM))
	S = 1024
	if u(y) < u(S) {
		goto F
	}
	o = S
G:
	if Q == 0 {
		goto l
	}
	if o == 0 {
		goto l
	}
	base.MemoryCopy(m, e+2212, Q, o)
l:
	*I(p.Add(a, base.MemoryEA32(m, u(e), 3236, 3240))) = o
	aN = R + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4))), u(aN))
d:
	aS = 1
	base.AtomicStore32_8(m, l1, i(1060), aS)
	aT = Fn26115(m, l1, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	X = base.B2i32(aT != 0)
	Y = aF
	goto t
i:
	f = 4
	goto b
h:
	f = 2
	goto b
c:
	f = 1
	goto b
z:
	switch g + -30 {
	case 0:
		goto c
	case 1:
		f = w
		goto b
	case 2:
		goto H
	default:
	}
	if u(g+-40) < 2 {
		goto c
	}
	switch g + -74 {
	case 0:
		goto i
	case 1:
		goto h
	default:
		f = w
		goto b
	}
H:
	f = 7
	goto b
A:
	x = f | 4
	goto j
B:
	x = f | 2
	goto j
E:
	if e == 0 {
		goto d
	}
	T = *I(p.Add(a, v(u(l1))+1032))
	z = *I(p.Add(a, v(u(l1))+1036))
	aO = 2200
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4)))))
	V = aP & -4
	aQ = V | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4))), u(aQ))
	W = 1024
	if u(z) < u(W) {
		goto I
	}
	q = W
J:
	if T == 0 {
		goto e
	}
	if z == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	base.MemoryCopy(m, e+2212, T, q)
e:
	*I(p.Add(a, base.MemoryEA32(m, u(e), 3236, 3240))) = q
	aR = V + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(2200), 4))), u(aR))
	goto d
F:
	o = y
	goto G
I:
	q = z
	goto J
}
func Fn23145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, ac, y, ad, ae, z, af, d, A, e, C, D, ag, t, o i
	var E, F, G, ah, ai, aj, ak, K, f, al, g, L, N, am, w, q i
	var O, P, Q, an, ao, ap, aq, R, S, l, n, T, V, ar, x, r i
	var W, X, Y, as, at, au, av, Z, aw, ax, aa, ay, az, aA, aB, s i
	var aC j
	ab = m.G0
	c = ab - 1280
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1264, 8))) = 0
	base.MemoryFill(m, c+848, i(0), i(413))
	*J(p.Add(a, v(u(c))+840)) = 0
	base.MemoryFill(m, c+424, i(0), i(413))
	*J(p.Add(a, v(u(c))+416)) = 0
	base.MemoryFill(m, c, i(0), i(413))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if ac == 0 {
		goto c
	}
	y = 0
	Fn52178(m, 1192, y, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = 1
b:
	m.G0 = c + 1280
	return s
c:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5852, 4)))
	if ae == 0 {
		goto d
	}
	z = 0
	Fn52178(m, 1223, z, z)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		s = 1
		goto b
	}
a:
	return 0
d:
	d = c + 868
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(A)
	e = A
e:
	C = d + e
	if e == 192 {
		goto f
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C+7)), 0, 1))) = b(D)
	if D != 0 {
		e = e + 1
		goto e
	}
g:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	t = 0
	o = e + 8
h:
	E = d + o
	if t == 192 {
		goto i
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(F)
	G = 1
	if F != 0 {
		t = t + G
		o = o + G
		goto h
	}
j:
	ai = o + -5
	*H(p.Add(a, u(d))) = h(ai)
	aj = i(*H(p.Add(a, v(u(d))+2)))
	ak = o - aj + -8
	*H(p.Add(a, v(u(d))+4)) = h(ak)
	*I(p.Add(a, v(u(c))+1268)) = 752
	*I(p.Add(a, v(u(c))+1264)) = 512845
	K = 0
	*I(p.Add(a, v(u(c))+864)) = K
	*J(p.Add(a, v(u(c))+848)) = 0
	f = c + 444
	al = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(al)
	g = K
k:
	L = f + g
	if g == 192 {
		goto l
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L+7)), 0, 1))) = b(N)
	if N != 0 {
		g = g + 1
		goto k
	}
m:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	w = 0
	q = g + 8
n:
	O = f + q
	if w == 192 {
		goto o
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(P)
	Q = 1
	if P != 0 {
		w = w + Q
		q = q + Q
		goto n
	}
p:
	ao = q + -5
	*H(p.Add(a, u(f))) = h(ao)
	ap = i(*H(p.Add(a, v(u(f))+2)))
	aq = q - ap + -8
	*H(p.Add(a, v(u(f))+4)) = h(aq)
	*I(p.Add(a, v(u(c))+844)) = 754
	*I(p.Add(a, v(u(c))+840)) = 512845
	R = 0
	*I(p.Add(a, v(u(c))+440)) = R
	*J(p.Add(a, v(u(c))+424)) = 4294967306
	S = 1
	l = c + 20
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))) = b(S)
	n = R
q:
	T = l + n
	if n == 192 {
		goto r
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T+7)), 0, 1))) = b(V)
	if V != 0 {
		n = n + 1
		goto q
	}
s:
	*H(p.Add(a, v(u(l))+2)) = h(n)
	x = 0
	r = n + 8
t:
	W = l + r
	if x == 192 {
		goto u
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(X)
	Y = 1
	if X != 0 {
		x = x + Y
		r = r + Y
		goto t
	}
v:
	at = r + -5
	*H(p.Add(a, u(l))) = h(at)
	au = i(*H(p.Add(a, v(u(l))+2)))
	av = r - au + -8
	*H(p.Add(a, v(u(l))+4)) = h(av)
	*I(p.Add(a, v(u(c))+420)) = 756
	*I(p.Add(a, v(u(c))+416)) = 512845
	Z = 0
	*I(p.Add(a, v(u(c))+16)) = Z
	*J(p.Add(a, u(c))) = 4294967296
	*I(p.Add(a, v(u(c))+432)) = Z
	*I(p.Add(a, v(u(c))+436)) = c + 856
	*I(p.Add(a, v(u(c))+860)) = c + 8
	*I(p.Add(a, v(u(c))+12)) = c + 1276
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 4))) = 3
	*I(p.Add(a, v(u(c))+856)) = c + 424
	*I(p.Add(a, v(u(c))+8)) = c + 848
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = c
	aC = j(*U(p.Add(a, v(u(l0))+1500)))
	aw = Fn15020(m, l0+776, c+1272, aC)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		s = S
		goto b
	}
	aa = 1
	ay = Fn15141(m, l0, aa)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		s = aa
		goto b
	}
	aA = Fn25108(m, l0, l1, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = aA
	goto b
f:
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+7)), 0, 1))) = b(ag)
	goto g
i:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ah)
	goto j
l:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L+7)), 0, 1))) = b(am)
	goto m
o:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(an)
	goto p
r:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T+7)), 0, 1))) = b(ar)
	goto s
u:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))) = b(as)
	goto v
}
func Fn23255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var e, z, c, A, h, k, f, C, D, E, F, g, l, G, H, n i
	var K, d, L, N, O, P, Q, o, R, S, q, r, s, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, t, af, ag, ah, w, ai, aj i
	var x, y, ak, al j
	e = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1 + 6936
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1400, 8)))
	y = x & 1
	if y == 0 {
		d = e
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3<<2)), 17905329, 1))))
	if A&64 == 0 {
		d = e
		goto c
	}
	if l3 != 31 {
		goto d
	}
	h = l4
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if f == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		h = k
		goto f
	}
	d = e
c:
	L = *I(p.Add(a, u(l0)))
	N = i(*B(p.Add(a, v(u(l1))+1384)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1416, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1420, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1424, 4)))
	ak = *J(p.Add(a, v(u(l1))+1408))
	o = Fn20677(m, L, d, base.I32_wrap_i64(y), N, base.I32_wrap_i64(j(v(x&2)>>1)), O, P, Q, ak)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(o)
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if q == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == 0 {
		goto a
	}
	if l7 == 0 {
		goto g
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(s)
	*I(p.Add(a, v(u(c))+24)) = s
	*J(p.Add(a, v(u(c))+12)) = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	m.T0[V].(func(*base.Module, i, i, i))(m, l7, l1, c+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = *I(p.Add(a, v(u(c))+12))
	ab = *I(p.Add(a, v(u(c))+16))
	Fn20672(m, Z, aa, ab, l8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	ah = i(*B(p.Add(a, v(u(c))+28)))
	if ah != 1 {
		goto a
	}
	w = 0
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	ai = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ai)
	a = m.M
a:
	Fn23256(m, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.G0 = c + 32
	return l0
d:
	if l2 == 0 {
		goto h
	}
	g = l2
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4)))
	if l == 0 {
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	H = Fn9471(m, G, 10275280)
	a = m.M
	if H == 0 {
		d = e
		goto c
	}
j:
	n = *I(p.Add(a, v(u(g))+4))
	if n != 0 {
		g = n
		goto i
	}
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	d = base.B2i32(K == 0)
	goto c
b:
	return 0
g:
	Fn20672(m, r, l5, l6, l8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
e:
	ad = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ae != 1 {
		goto k
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	af = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, af)
	a = m.M
k:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
}
func Fn23611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, h, q, r, k, O, s, e, l, t, g, n, w, P, c, Q i
	var R, S, T, U, V, x, W, X, f, Y, y, z, A, o, C, D i
	var Z, aa, ab, E, ac, F, ad, G, ae, af, H, ag, ah, d i
	var ai, K, L j
	N = m.G0
	h = N - 32
	m.G0 = h
	q = 1
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = base.I32_wrap_i64(j(v(ai)>>9)) & 1073741823
	if u(r) < 4 {
		d = q
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if u(O) <= u(l1+-1) {
		d = q
		goto a
	}
	s = k + r
	e = 1
	l = k + 4
	t = l1
d:
	g = l + 5
	if u(s) < u(g) {
		d = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 4)))
	if u(n+-32) < 4294967265 {
		d = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 17902240, 4)))
	if w == 0 {
		d = e
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	c = m.T0[P].(func(*base.Module, i) i)(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = g
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if V != 1 {
		goto e
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if K&549755813376 == 8192 {
		goto c
	}
	*J(p.Add(a, v(u(c))+16)) = K&-4947802324481 | 8192
c:
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	f = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if f == -1 {
		d = e
		goto a
	}
	y = t + -1
	if y != 0 {
		l = g + f
		t = y
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	A = *I(p.Add(a, v(u(l2))+4))
	o = f + 5
	if u(A+o) <= u(z) {
		E = A
		goto f
	}
	C = 512
	if u(C) < u(o) {
		goto g
	}
	D = C
h:
	Z = Fn28751(m, l2, D+z+-1, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		d = e
		goto a
	}
	ab = *I(p.Add(a, v(u(l2))+4))
	E = ab
f:
	ac = *I(p.Add(a, u(l2)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+E)), 0, 1))) = b(F)
	ad = *I(p.Add(a, v(u(l2))+4))
	G = ad + F
	*I(p.Add(a, v(u(l2))+4)) = G
	ae = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+G)), 0, 4))) = n
	af = *I(p.Add(a, v(u(l2))+4))
	H = af + 4
	*I(p.Add(a, v(u(l2))+4)) = H
	if f == 0 {
		goto i
	}
	ag = *I(p.Add(a, u(l2)))
	base.MemoryCopy(m, ag+H, g, f)
i:
	ah = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = ah + f
	d = 0
a:
	m.G0 = h + 32
	return d
b:
	return 0
e:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	x = s - g
	if base.I32_wrap_i64(j(v(L)>>9))&1073741823 == x {
		goto c
	}
	*J(p.Add(a, v(u(c))+16)) = L&-4947802324481 | base.I64_extend_i32_u(x&1073741823)<<9
	goto c
g:
	D = o
	goto h
}
func Fn23964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, r, s, t, w, x, f, y, e, z, A, C, D, E, F, G i
	var g, h, H, J, d, K, L, c, N, O, P, j, Q, R, S, T i
	var U, V, W, k, X, Y, Z, aa, ab, ac, ad, ae, l, af, ag, ah i
	var ai, aj, ak, al, n, o, am, an i
	_, _, _, _ = F, U, ac, ak
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 552, 4)))
	if q != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 560, 4)))
	if r == 0 {
		goto b
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	d = base.B2i32(t == 2)
d:
	if l4 != 0 {
		goto g
	}
	if l5 == 0 {
		goto b
	}
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 560, 4)))
	if K == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 564, 4)))
	c = L
h:
	if l4 == 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	if u(N+-1) < 2 {
		goto j
	}
i:
	if l5 == 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	if 1 < u(O+-1) {
		goto e
	}
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	j = 4
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c+j)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	U = Fn23103(m, l1, P, j, Q, R, S, T, d, d, 0, l6)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	if l4 == 0 {
		goto k
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	if u(W+-3) < 3 {
		goto l
	}
k:
	if l5 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	if k&-2 != 4 {
		l = k
		goto m
	}
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	ac = Fn23103(m, l1, X, 5, Y, Z, aa, ab, d, d, 0, l6)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if l5 == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	l = ae
m:
	if l != 3 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	ak = Fn23103(m, l1, af, 6, ag, ah, ai, aj, d, d, 0, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	n = 24
	o = c + n
	am = *I(p.Add(a, v(u(l2))+564))
	an = *I(p.Add(a, v(u(l2))+560))
	if u(o) < u(am+an*n) {
		c = o
		goto h
	}
b:
	return
f:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	f = base.B2i32(x == 2)
	if l3 != 0 {
		goto n
	}
	if l4 == 0 {
		d = f
		goto d
	}
n:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 556, 4)))
	e = y
o:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	F = Fn23103(m, l1, z, 3, A, C, D, E, f, f, 0, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 40
	h = e + g
	H = *I(p.Add(a, v(u(l2))+556))
	J = *I(p.Add(a, v(u(l2))+552))
	if u(h) < u(H+J*g) {
		e = h
		goto o
	}
	d = f
	goto d
a:
	return
}
func Fn24298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, d, n, o, q, g, f, r, k i
	var c, e j
	l = l5
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = d
	*I(p.Add(a, v(u(l0))+76)) = d
	n = 257
	*H(p.Add(a, v(u(l0))+37)) = h(n)
	*I(p.Add(a, v(u(l0))+33)) = d
	*B(p.Add(a, v(u(l0))+32)) = b(l)
	*I(p.Add(a, v(u(l0))+28)) = l6
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, v(u(l0))+20)) = l1
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = d
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+80)) = 14814388
	*I(p.Add(a, v(u(l0))+39)) = d
	*I(p.Add(a, v(u(l0))+84)) = l0 + 80
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 0
	*J(p.Add(a, v(u(l0))+96)) = 0
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(l0))+92)) = g
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = f
	*I(p.Add(a, v(u(l0))+168)) = f
	*B(p.Add(a, v(u(l0))+164)) = b(f)
	*I(p.Add(a, v(u(l0))+160)) = f
	*J(p.Add(a, v(u(l0))+152)) = -1
	*I(p.Add(a, v(u(l0))+144)) = f
	*I(p.Add(a, v(u(l0))+120)) = f
	c = 0
	*J(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+108)) = g
	*J(p.Add(a, v(u(l0))+176)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = c
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))) = b(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+224)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+300)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 8))) = c
	base.MemoryFill(m, l0+256, i(0), i(33))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 346, 1))) = b(k)
	*H(p.Add(a, v(u(l0))+344)) = h(k)
	e = 0
	*J(p.Add(a, v(u(l0))+328)) = e
	*J(p.Add(a, v(u(l0))+320)) = 1
	*J(p.Add(a, v(u(l0))+124)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = e
	*J(p.Add(a, v(u(l0))+44)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = e
	return l0
}
func Fn25108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, b, n, o, s, t, w, x, y, g, z, A, C, q, D i
	var e, E, F, G, H, J, K, L, N, O, h, l, P, Q, R, T i
	var U, V, W, X, Y, Z, f, aa, ab, ac, ad, c i
	var ae, af j
	_, _, _, _ = W, Y, aa, ac
	d = 0
	r = m.G0
	b = r - 96
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	o = base.I32_rotl(n+-512, i(23))
	if base.B2i32(u(o) < 8)&i(base.Ui32(i(139))>>(uint(o&255)%32)) != 0 {
		c = d
		goto a
	}
	if n == 8192 {
		c = d
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if s != 0 {
		c = d
		goto a
	}
	t = i(*B(p.Add(a, v(u(l0))+v(k[8]))))
	if t != 0 {
		c = d
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+1024))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	switch x + -36 {
	case 0, 2:
		c = d
		goto a
	default:
	}
	if l2 == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 572, 4)))
	switch y + -1 {
	case 0:
		c = d
		goto a
	case 1:
		goto f
	default:
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 0
	*I(p.Add(a, v(u(b))+88)) = l0
	g = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(b))+40)) = g
	base.MemoryFill(m, b+44, i(0), i(40))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, v(u(b))+84)) = z
	*I(p.Add(a, v(u(g))+184)) = b + 40
	*I(p.Add(a, v(u(b))+36)) = 0
	A = Fn46334(m, l0, l1, 2, b+92)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	q = 1
	if A != 0 {
		f = q
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+1028))
	e = Fn11138(m, b+24, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = Fn46840(m, D, e, b+36)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto h
	}
	O = *I(p.Add(a, u(e)))
	Fn9058(m, O)
	a = m.M
h:
	if F != 0 {
		f = q
		goto d
	}
	h = 0
	l = *I(p.Add(a, v(u(b))+36))
	if l == h {
		f = h
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if R == 0 {
		f = h
		goto d
	}
	*I(p.Add(a, u(b))) = l1
	Fn52178(m, 3989, 0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	f = 1
d:
	aa = Fn46843(m, b+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn46335(m, b+88)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 96
	return c
c:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn46843(m, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = Fn46335(m, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
b:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	Fn52178(m, 3989, 0, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = 1
	goto a
g:
	H = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < J {
		goto i
	}
	K = *I(p.Add(a, u(e)))
	Fn9058(m, K)
	a = m.M
i:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto c
	goto b
}
func Fn25289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, e, r, O, P, Q, s, t, w, x, R, S, g, j, T, U i
	var V, W, X, Y, y, z, f, k, Z, l, c, aa, ab, n, o, ac i
	var ad, ae, A, af, ag, ah, C, ai, D, aj, ak, E, F, al, am, an i
	var G, ao, ap, q, aq, ar, J, as, at, au, av, aw, K, ax, ay, az i
	var L, d i
	N = m.G0
	e = N - 16
	m.G0 = e
	r = 1
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if O != r {
		goto e
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	if P != 0 {
		d = r
		goto b
	}
	Q = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Q)
f:
	d = 0
b:
	m.G0 = e + 16
	return d
g:
	ar = *I(p.Add(a, v(u(l1))+24))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 116, 4)))
	au = m.T0[at].(func(*base.Module, i, i) i)(m, J, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		d = F
		goto b
	}
	aw = *I(p.Add(a, v(u(l1))+24))
	K = 1
	ax = Fn27328(m, l0, aw, q, K, K, e+15)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if ax != 0 {
		goto h
	}
	L = az
i:
	d = L
	goto b
e:
	s = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, u(l1)))
	w = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<(uint(w)%32))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	T = *I(p.Add(a, u(g)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 380, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l1))+16))
	Y = *I(p.Add(a, v(u(l1))+20))
	y = X + Y
	if V != 1 {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(y)
	z = 1
k:
	f = j + z
	k = *I(p.Add(a, v(u(l1))+16))
	if k == 0 {
		l = f
		goto l
	}
	if k == 0 {
		goto m
	}
	base.MemoryFill(m, f, i(0), k)
m:
	Z = *I(p.Add(a, v(u(l1))+16))
	l = f + Z
l:
	if t == s {
		goto n
	}
	c = t
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1688, 1))))
	if ac != 1 {
		goto d
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1690, 1))))
	if ad != 1 {
		goto d
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	A = f + ae
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+10)), 0, 1))))
	ah = af | ag
	*B(p.Add(a, u(A))) = b(ah)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 280, 4)))
	if C == 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	base.MemoryFill(m, l+ai, i(0), C)
c:
	E = c + 12
	if E != s {
		c = E
		goto o
	}
n:
	F = 1
	al = *I(p.Add(a, v(u(l1))+24))
	am = Fn25290(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = F
		goto b
	}
	G = *I(p.Add(a, v(u(l1))+24))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 4)))
	q = Fn14820(m, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	goto f
a:
	return 0
j:
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))) = h(y)
	z = w
	goto k
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 280, 4)))
	if D == 0 {
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	ak = *I(p.Add(a, v(u(o))+36))
	base.MemoryCopy(m, l+aj, ak, D)
	goto c
h:
	L = -1
	goto i
}
func Fn25313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, c, q, d, e, N, O, P, Q, R, f, r, s, t, S, g i
	var w, T, x, y, z, U, h, A, V, C, D, E, W, k, F, X i
	var G, l, n, H, o, Y, K i
	var Z, aa j
	L = m.G0
	c = L - 32
	m.G0 = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q == 21 {
		o = l0
		goto c
	}
	d = l0
	e = q
e:
	switch e&255 + -13 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 12:
		goto i
	case 13:
		goto j
	case 14:
		goto k
	case 15:
		goto l
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		l = 96
		goto d
	case 19:
		goto m
	case 22:
		goto n
	case 29:
		goto b
	}
a:
	m.G0 = c + 32
	return
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = c + 8
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(Y)
	*I(p.Add(a, v(u(c))+24)) = c + 31
	*I(p.Add(a, v(u(c))+20)) = c + 4
	Fn13914(m, o, c+20)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	aa = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(K))) = Z | aa
	goto a
o:
	o = n
	goto c
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if H != 21 {
		d = n
		e = H
		goto e
	}
	goto o
b:
	l = 100
	goto d
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if E == 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(D))+4))
	k = W
	F = E << 2
p:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn25313(m, X, l1)
	a = m.M
	G = F + -4
	if G != 0 {
		k = k + 4
		F = G
		goto p
	}
	goto a
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(y))+4))
	h = U
	A = z << 2
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn25313(m, V, l1)
	a = m.M
	C = A + -4
	if C != 0 {
		h = h + 4
		A = C
		goto q
	}
	goto a
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(s))+4))
	g = S
	w = t << 2
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn25313(m, T, l1)
	a = m.M
	x = w + -4
	if x != 0 {
		g = g + 4
		w = x
		goto r
	}
	goto a
n:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if r != 21 {
		d = f
		e = r
		goto e
	}
	o = f
	goto c
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25313(m, R, l1)
	a = m.M
	l = 108
	goto d
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25313(m, Q, l1)
	a = m.M
	goto b
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25313(m, P, l1)
	a = m.M
	goto b
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25313(m, O, l1)
	a = m.M
	goto b
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25313(m, N, l1)
	a = m.M
	goto b
}
func Fn26289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, Y, n, d, o, Z, aa, ab, ac, ad, q, r, ae, s, af i
	var t, ag, ah, w, e, x, ai, aj, ak, al, am, y, z, an, A, ao i
	var C, ap, aq, f, D, ar, as, at, E, F, au, G, av, J, aw, K i
	var L, ax, g, N, ay, O, P, Q, az, h, R, aA, S, T, U, V i
	var aB, k, W, aC, X i
	c = l0
b:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l == 14 {
		goto c
	}
	switch l + -12 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	}
a:
	return
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if V == 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(U))+4))
	k = aB
	W = V << 2
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn26289(m, aC, l1)
	a = m.M
	X = W + -4
	if X != 0 {
		k = k + 4
		W = X
		goto i
	}
	goto a
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if Q == 0 {
		goto j
	}
	az = *I(p.Add(a, v(u(P))+4))
	h = az
	R = Q << 2
k:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn26289(m, aA, l1)
	a = m.M
	S = R + -4
	if S != 0 {
		h = h + 4
		R = S
		goto k
	}
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if T != 0 {
		c = T
		goto b
	}
	goto a
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if L == 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(K))+4))
	g = ax
	N = L << 2
l:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn26289(m, ay, l1)
	a = m.M
	O = N + -4
	if O != 0 {
		g = g + 4
		N = O
		goto l
	}
	goto a
d:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	if aq == 0 {
		goto a
	}
	f = 12
	D = 0
m:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	as = *I(p.Add(a, v(u(c))+96))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+f)), 0, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 104, 2))))
	F = ar + i(u(E)>>3)
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	G = 1
	av = i(j(au) | j(G<<(uint(E&7)%32)))
	*B(p.Add(a, u(F))) = b(av)
	J = D + G
	aw = *I(p.Add(a, v(u(c))+120))
	if u(J) < u(aw) {
		f = f + 20
		D = J
		goto m
	}
	goto a
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if ah == 0 {
		goto a
	}
	w = 0
	e = w
	x = w
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+e)), 0, 4)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 104, 2))))
	z = ai + i(u(y)>>3)
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	A = 1
	ao = i(j(an) | j(A<<(uint(y&7)%32)))
	*B(p.Add(a, u(z))) = b(ao)
	C = x + A
	ap = *I(p.Add(a, v(u(c))+104))
	if u(C) < u(ap) {
		e = e + 24
		x = C
		goto n
	}
	goto a
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if Y == 0 {
		goto a
	}
	n = 0
	d = n
	o = n
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+d)), 0, 4)))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 104, 2))))
	r = Z + i(u(q)>>3)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	s = 1
	af = i(j(ae) | j(s<<(uint(q&7)%32)))
	*B(p.Add(a, u(r))) = b(af)
	t = o + s
	ag = *I(p.Add(a, v(u(c))+104))
	if u(t) < u(ag) {
		d = d + 24
		o = t
		goto o
	}
	goto a
	goto a
}
func Fn26470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, e, A, f, C, g, D, h, l, E, F, G, H, n i
	var K, L, o, N, O, P, Q, R, S, T, U, V, W, X, q, Y i
	var Z, aa, r, ab, ac, ad, ae, af, s, ag, ah, ai, aj, ak, t, al i
	var am, w, an, d i
	var x, ao, ap, aq, ar, as, at j
	_, _, _, _, _, _, _, _ = E, H, K, L, ab, ae, ag, ah
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA32(m, u(l1), 5884, 5888)))
	x = *J(p.Add(a, v(u(l1))+v(k[9])))
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24))) = 3
	*I(p.Add(a, v(u(l1))+v(k[9]))) = l1 + 5872
	e = *I(p.Add(a, v(u(l1))+v(k[10])))
	*I(p.Add(a, v(u(l1))+v(k[10]))) = l1 + 5876
	*I(p.Add(a, base.MemoryEA32(m, u(c), 36, 40))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(c), 40, 48))) = x
	A = *I(p.Add(a, v(u(l0))+12))
	f = Fn18598(m, 1496, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if f != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 560, 564))) = 0
	d = 1
c:
	m.G0 = c + 48
	return d
d:
	g = Fn25539(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 560, 564))) = g
	*I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4))) = 10108392
	h = 0
	*B(p.Add(a, v(u(c))+28)) = b(h)
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	l = l1 + 3128
	E = Fn9546(m, l)
	a = m.M
	F = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, u(c))) = F
	G = *I(p.Add(a, v(u(l0))+560))
	*I(p.Add(a, v(u(l1))+1024)) = G
	H = Fn9550(m, l)
	a = m.M
	ao = *J(p.Add(a, v(u(l1))+1032))
	*J(p.Add(a, v(u(c))+4)) = ao
	ap = *J(p.Add(a, base.MemoryEA32(m, u(l0), 564, 572)))
	n = l1 + 3156
	K = Fn9546(m, n)
	a = m.M
	*J(p.Add(a, v(u(l1))+1032)) = ap
	L = Fn9550(m, n)
	a = m.M
	o = 1060
	N = base.AtomicLoad32_8u(m, l1, o)
	*B(p.Add(a, v(u(c))+32)) = b(N)
	O = 1
	base.AtomicStore32_8(m, l1, o, O)
	Fn26445(m, c, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+v(k[11]))) = l0 + 4
	Q = *I(p.Add(a, v(u(l1))+12))
	R = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l1))+12)) = R
	S = *I(p.Add(a, v(u(l1))+8))
	T = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l1))+8)) = T
	U = *I(p.Add(a, v(u(l1))+20))
	V = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l1))+20)) = V
	W = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA32(m, u(W), 0, 4)))
	q = m.T0[X].(func(*base.Module, i, i) i)(m, l2, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn24135(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aq = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+8)) = aq
	aa = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l0))+20)) = aa
	*I(p.Add(a, v(u(l1))+8)) = S
	*I(p.Add(a, v(u(l1))+20)) = U
	*I(p.Add(a, v(u(l1))+12)) = Q
	r = l1 + 3128
	ab = Fn9546(m, r)
	a = m.M
	ac = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, v(u(l0))+560)) = ac
	ad = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(l1))+1024)) = ad
	ae = Fn9550(m, r)
	a = m.M
	af = i(*B(p.Add(a, v(u(c))+32)))
	base.AtomicStore32_8(m, l1, i(1060), af)
	ar = *J(p.Add(a, v(u(l1))+1032))
	*J(p.Add(a, v(u(l0))+564)) = ar
	as = *J(p.Add(a, v(u(c))+4))
	s = l1 + 3156
	ag = Fn9546(m, s)
	a = m.M
	*J(p.Add(a, v(u(l1))+1032)) = as
	ah = Fn9550(m, s)
	a = m.M
	Fn26447(m, c, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+v(k[9]))) = x
	*I(p.Add(a, v(u(l1))+v(k[10]))) = e
	*I(p.Add(a, v(u(l1))+v(k[11]))) = z
	*I(p.Add(a, v(u(c))+36)) = c + 40
	am = i(*B(p.Add(a, v(u(c))+28)))
	*I(p.Add(a, v(u(c))+40)) = c + 36
	if am != 1 {
		d = q
		goto c
	}
	w = 0
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	an = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, an)
	a = m.M
	d = q
	goto c
b:
	return 0
a:
	aj = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = i(*B(p.Add(a, base.MemoryEA32(m, u(c), 28, 29))))
	if ak != 1 {
		goto e
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	al = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, al)
	a = m.M
e:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto b
}
func Fn26479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, f, g, e, k, l, n, o, q, h, r, s, t, w i
	var x, y, z, A, C, D, E, F, G, H, J, K, L, c i
	j = m.G0
	b = j - 80
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	f = *I(p.Add(a, v(u(l0))+1072))
	if f != 0 {
		goto h
	}
	g = 9359917
i:
	e = Fn9646(m, b+68, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 824, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < n {
		goto j
	}
	o = *I(p.Add(a, u(e)))
	q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, o, q&2147483647)
	a = m.M
j:
	h = 0
	if l&64 != 0 {
		c = h
		goto b
	}
	if l1&1 == 0 {
		goto c
	}
	Fn15659(m, b+68, d, 806013, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 1))))
	if s != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+64)) = 806003
	Fn52178(m, 1227, 0, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 80
	return c
h:
	g = f
	goto i
a:
	return 0
c:
	if l1&2097152 == 0 {
		goto d
	}
	Fn15659(m, b+68, d, 791424, 21)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 1))))
	if x != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+48)) = 791414
	Fn52178(m, 1227, 0, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 1
	goto b
d:
	if l1&16 == 0 {
		goto e
	}
	Fn15659(m, b+68, d, 790733, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 1))))
	if A != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+32)) = 790723
	Fn52178(m, 1227, 0, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 1
	goto b
e:
	if l1&524288 == 0 {
		goto f
	}
	Fn15659(m, b+68, d, 806643, 20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 1))))
	if E != 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+16)) = 806633
	Fn52178(m, 1227, 0, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = 1
	goto b
f:
	if l1&1064964 == 0 {
		goto g
	}
	Fn15659(m, b+68, d, 804381, 12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 1))))
	if H != 0 {
		goto g
	}
	*I(p.Add(a, u(b))) = 804371
	Fn52178(m, 1227, 0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 1
	goto b
g:
	if l1&-3686422 == 0 {
		c = h
		goto b
	}
	K = Fn15245(m, l0, 64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
}
func Fn26968(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, s, d, t, w, e, x, y, f, z, A, g, C, D i
	var h, E, F, j, G, H, k, K, L, l, N, O, n, P, Q, o i
	var R i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if q != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		r = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+196)))
	if s != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		t = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	w = i(*B(p.Add(a, v(u(l0))+176)))
	if w != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		x = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	y = i(*B(p.Add(a, v(u(l0))+156)))
	if y != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+152)) = f
		*B(p.Add(a, v(u(l0))+156)) = b(f)
		z = *I(p.Add(a, v(u(l0))+140))
		Fn9058(m, z)
		a = m.M
		*J(p.Add(a, v(u(l0))+140)) = 0
	}
	A = i(*B(p.Add(a, v(u(l0))+136)))
	if A != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+132)) = g
		*B(p.Add(a, v(u(l0))+136)) = b(g)
		C = *I(p.Add(a, v(u(l0))+120))
		Fn9058(m, C)
		a = m.M
		*J(p.Add(a, v(u(l0))+120)) = 0
	}
	D = i(*B(p.Add(a, v(u(l0))+116)))
	if D != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(l0))+112)) = h
		*B(p.Add(a, v(u(l0))+116)) = b(h)
		E = *I(p.Add(a, v(u(l0))+100))
		Fn9058(m, E)
		a = m.M
		*J(p.Add(a, v(u(l0))+100)) = 0
	}
	F = i(*B(p.Add(a, v(u(l0))+96)))
	if F != 1 {
	} else {
		j = 0
		*I(p.Add(a, v(u(l0))+92)) = j
		*B(p.Add(a, v(u(l0))+96)) = b(j)
		G = *I(p.Add(a, v(u(l0))+80))
		Fn9058(m, G)
		a = m.M
		*J(p.Add(a, v(u(l0))+80)) = 0
	}
	H = i(*B(p.Add(a, v(u(l0))+76)))
	if H != 1 {
	} else {
		k = 0
		*I(p.Add(a, v(u(l0))+72)) = k
		*B(p.Add(a, v(u(l0))+76)) = b(k)
		K = *I(p.Add(a, v(u(l0))+60))
		Fn9058(m, K)
		a = m.M
		*J(p.Add(a, v(u(l0))+60)) = 0
	}
	L = i(*B(p.Add(a, v(u(l0))+56)))
	if L != 1 {
	} else {
		l = 0
		*I(p.Add(a, v(u(l0))+52)) = l
		*B(p.Add(a, v(u(l0))+56)) = b(l)
		N = *I(p.Add(a, v(u(l0))+40))
		Fn9058(m, N)
		a = m.M
		*J(p.Add(a, v(u(l0))+40)) = 0
	}
	O = i(*B(p.Add(a, v(u(l0))+36)))
	if O != 1 {
	} else {
		n = 0
		*I(p.Add(a, v(u(l0))+32)) = n
		*B(p.Add(a, v(u(l0))+36)) = b(n)
		P = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, P)
		a = m.M
		*J(p.Add(a, v(u(l0))+20)) = 0
	}
	Q = i(*B(p.Add(a, v(u(l0))+16)))
	if Q != 1 {
	} else {
		o = 0
		*I(p.Add(a, v(u(l0))+12)) = o
		*B(p.Add(a, v(u(l0))+16)) = b(o)
		R = *I(p.Add(a, u(l0)))
		Fn9058(m, R)
		a = m.M
		*J(p.Add(a, u(l0))) = 0
	}
	return l0
}
func Fn27305(m *base.Module, l0 int32) {
	a := m.M
	var C, D, E, F, f, G, H, b, J, K, L, g, N, h, j, O i
	var P, Q, l, R, n, o, S, T, q, U, r, s, V, W, X, Y i
	var Z, aa, ab, ac, ad, t, ae, af, c, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, w i
	var aC, aD, d, aE, aF, aG, x, aH, aI, e, y, aJ, aK, z, aL, A i
	var B, aM, aN, aO, aP, aQ i
	_, _, _, _, _, _, _ = X, aj, an, ar, av, aI, aO
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17706016, 4)))
	E = Fn14662(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	H = *I(p.Add(a, k[12]))
	b = Fn14665(m, f, f, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 344, 4)))
	g = m.T0[L].(func(*base.Module, i) i)(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 3072
	if u(g) < u(h) {
		goto b
	}
	j = h
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 17906860, 4))) = j
	O = 0
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 348, 4)))
	l = m.T0[Q].(func(*base.Module, i, i) i)(m, b, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 3072
	if u(l) < u(n) {
		goto d
	}
	o = n
e:
	*I(p.Add(a, base.MemoryEA(m, 0, 17906864, 4))) = o
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 340, 4)))
	q = m.T0[T].(func(*base.Module, i) i)(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 16
	if u(q) < u(r) {
		goto f
	}
	s = r
g:
	*I(p.Add(a, base.MemoryEA(m, 0, 17906868, 4))) = s
	V = *I(p.Add(a, u(b)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn26325(m, 0, E)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *I(p.Add(a, k[13]))
	ac = Fn14662(m, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = 0
	ae = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, k[13]))
	c = Fn14665(m, t, t, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 344, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 348, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 340, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn26325(m, 0, ac)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *I(p.Add(a, k[14]))
	aA = Fn14662(m, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = 0
	aC = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, k[14]))
	d = Fn14665(m, w, w, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 344, 4)))
	x = m.T0[aG].(func(*base.Module, i) i)(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	e = 3072
	*I(p.Add(a, base.MemoryEA(m, 0, 17906876, 4))) = e
	if u(x) < u(e) {
		goto h
	}
	y = e
i:
	*I(p.Add(a, k[15])) = y
	aJ = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 340, 4)))
	z = m.T0[aK].(func(*base.Module, i) i)(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 16
	if u(z) < u(A) {
		goto j
	}
	B = A
k:
	*I(p.Add(a, base.MemoryEA(m, 0, 17906880, 4))) = B
	aM = *I(p.Add(a, u(d)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn26325(m, 0, aA)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		return
	}
a:
	return
b:
	j = g
	goto c
d:
	o = l
	goto e
f:
	s = q
	goto g
h:
	y = x
	goto i
j:
	B = z
	goto k
}
func Fn28164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, g, h, k, P, Q, l, R, n, S, T, V, W, o, X i
	var q, Y, r, Z, s, aa, t, w, c, d, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, x, y, ak, al, am, an, ao, ap, aq, ar, z, A, as i
	var at, C, au, e, av, D, E, aw, F, f, ax, ay, G, J, az, aA i
	var K, L, aB, aC, aD i
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if N == 1 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4)))
	if O != 2 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 320, 4)))
	if h == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if k == 0 {
		goto d
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 193, 1))))
	if P&2 != 0 {
		goto b
	}
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 444, 4)))
	if u(Q) < 64 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = i(u(R+31)>>3) & 536870908
	if n == 0 {
		goto e
	}
	S = *I(p.Add(a, u(l)))
	base.MemoryFill(m, S, i(255), n)
e:
	T = *I(p.Add(a, v(u(l1))+1652))
	switch T {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 152, 4)))
	m.T0[aC].(func(*base.Module, i))(m, L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
b:
	return
h:
	au = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 444, 4)))
	if 63 < u(e) {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	D = *I(p.Add(a, v(u(l0))+160))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+e*112)), 12, 4)))
	if E == 0 {
		goto k
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D+e*112)), 52, 4)))
	F = E * 24
	f = aw + 16
l:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	G = ay + -1
	J = ax + i(u(G)>>3)
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	aA = i(j(az) | j(i(1)<<(uint(G&7)%32)))
	*B(p.Add(a, u(J))) = b(aA)
	K = F + -24
	if K != 0 {
		F = K
		f = f + 24
		goto l
	}
k:
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto a
	}
	c = w
	d = t + 4
m:
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 444, 4)))
	if 63 < u(ac) {
		goto f
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if ad&2 != 0 {
		goto n
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 168, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if ag == 252 {
		goto f
	}
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	y = aj + i(u(x)>>3)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	al = i(j(ak) | j(i(1)<<(uint(x&7)%32)))
	*B(p.Add(a, u(y))) = b(al)
f:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 168, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if ao == 252 {
		goto o
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	A = ar + i(u(z)>>3)
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	at = i(j(as) | j(i(1)<<(uint(z&7)%32)))
	*B(p.Add(a, u(A))) = b(at)
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if C != 0 {
		c = C
		d = d + 4
		goto m
	}
	goto a
j:
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 444, 4)))
	if 63 < u(W) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = i(u(X+31)>>3) & 536870908
	if q == 0 {
		goto g
	}
	Y = *I(p.Add(a, u(o)))
	base.MemoryFill(m, Y, i(255), q)
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = i(u(Z+31)>>3) & 536870908
	if s == 0 {
		goto a
	}
	aa = *I(p.Add(a, u(r)))
	base.MemoryFill(m, aa, i(255), s)
	goto a
c:
	return
}
func Fn28398(m *base.Module) {
	a := m.M
	var d, h, y, z, A, C, D, E, c, l, F, G, H, n, K, L i
	var o, N, O, q, P, r, Q, R, S, T, U, V, s, e, t, w i
	var x, W, X i
	var f, Y, g, Z j
	_, _, _, _, _, _, _, _ = y, A, D, F, H, Q, S, W
	d = 0
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, 0, 18365628, 4))) = 15078284
	*I(p.Add(a, k[16])) = 6
	*I(p.Add(a, k[17])) = 865711
	*B(p.Add(a, base.MemoryEA(m, 0, 18365636, 1))) = b(d)
	*I(p.Add(a, k[18])) = d
	y = Fn9255(m, 15884, d, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn28360(m, 18365640, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9255(m, 15885, 0, 1024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18365712, 8))) = 0
	*J(p.Add(a, k[19])) = 2199023256064
	l = 18399584
	*I(p.Add(a, k[20])) = l
	*I(p.Add(a, k[21])) = l
	*I(p.Add(a, base.MemoryEA(m, 0, 18365724, 4))) = 4192
	*I(p.Add(a, k[22])) = c
	*B(p.Add(a, k[23])) = b(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 18365728, 4))) = c
	F = Fn9255(m, 15886, c, 1024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18365732, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, 0, 18365764, 4))) = 1065353216
	n = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*J(p.Add(a, k[24])) = f
	*J(p.Add(a, k[25])) = f
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18365772, 4))) = K
	o = 15078284
	*I(p.Add(a, k[26])) = o
	*I(p.Add(a, k[27])) = L
	*I(p.Add(a, k[28])) = o
	Fn28374(m, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Q = Fn9255(m, 15887, 0, 1024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18365792, 8))) = g
	*J(p.Add(a, k[29])) = g
	*J(p.Add(a, k[30])) = g
	*I(p.Add(a, base.MemoryEA(m, 0, 18365800, 4))) = 1065353216
	Fn28397(m, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	W = Fn9255(m, 15888, 0, 1024)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return
	}
a:
	return
b:
	O = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	q = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18365744, 4)))
	Fn28368(m, 18365732, P)
	a = m.M
	r = *I(p.Add(a, k[31]))
	*I(p.Add(a, k[31])) = q
	if r == q {
		goto d
	}
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
c:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	V = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18365788, 4)))
	if s == V {
		goto e
	}
	e = s
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if t != 0 {
		e = t
		goto f
	}
e:
	w = 0
	x = *I(p.Add(a, k[30]))
	*I(p.Add(a, k[30])) = w
	if x == w {
		goto g
	}
	Fn9058(m, x)
	a = m.M
g:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn28707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, R, c, S, e, T, V, W, s, X, t, Y, Z, w, l, x i
	var aa, ab, y, z, A, C, ac, D, g, E, h, F, ad, ae, G, af i
	var ag, ah, ai, aj, ak, H, J, K, al, n, L, am, f, j, o, N i
	var O, P, Q, q, an, ao, d, ap, aq, ar i
	_, _ = Z, ap
	r = 0
	R = m.G0
	c = R - 576
	m.G0 = c
	if l1 == r {
		e = r
		goto h
	}
	S = Fn9478(m, l1)
	a = m.M
	e = S
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18366772, 1))))
	if T != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 460523
	V = *I(p.Add(a, k[32]))
	Fn28603(m, l0, 2059, 1081172, V, c+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
j:
	m.G0 = c + 576
	return 0
i:
	s = 18366776
	X = i(*B(p.Add(a, base.MemoryEA(m, 18366776, 0, 1))))
	if X&15 != 0 {
		goto k
	}
	t = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if Y == t {
		goto l
	}
k:
	Z = Fn9547(m, s, 0)
	a = m.M
l:
	if l2 < 0 {
		goto c
	}
	if 4 < u(l2) {
		goto d
	}
	w = l2<<2 + 18366752
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if l == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	ab = Fn9471(m, aa, l1)
	a = m.M
	if ab != 0 {
		w = l
		goto m
	}
	y = x
n:
	if y == 0 {
		goto c
	}
	d = 487031
a:
	ap = Fn9550(m, 18366776)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	aq = *I(p.Add(a, k[32]))
	Fn28603(m, l0, 2059, 1081172, aq, c)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		goto j
	}
b:
	return 0
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if z == 0 {
		goto o
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A != 0 {
		g = A
		goto p
	}
o:
	C = Fn9252(m, 823310)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if C != 0 {
		goto q
	}
	D = 288020
r:
	g = D
p:
	E = *I(p.Add(a, v(u(l0))+644))
	if E != 0 {
		goto s
	}
	h = 16044356
t:
	F = l1 + e
	ad = Fn65658(m, h, l1, F, 1089853, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if u(e) <= u(ad) {
		goto u
	}
	d = 22436
	goto a
d:
	y = 0
	goto n
q:
	D = C
	goto r
u:
	G = 405873
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i, i) i)(m, h, l1, F, 64, c+44)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if aj != 0 {
		d = G
		goto a
	}
	if e != ah {
		d = G
		goto a
	}
	ak = Fn9478(m, g)
	a = m.M
	if 4294966784 <= u(e+ak+-511) {
		goto v
	}
	d = 332188
	goto a
s:
	h = E
	goto t
v:
	H = 0
	*I(p.Add(a, v(u(c))+28)) = H
	*I(p.Add(a, v(u(c))+24)) = 253726
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = 1089853
	J = c + 48
	K = 16
	al = m.G0
	n = al - K
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + K
	if g == H {
		q = J
		goto e
	}
	L = c + 560
	am = *I(p.Add(a, v(u(n))+12))
	f = J
	j = g
	o = am
f:
	if f != L {
		goto w
	}
	q = L
e:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(an)
	ao = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 52
	d = 448911
	goto a
g:
	q = f
	goto e
w:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(N)
	if N != 0 {
		O = 1
		f = f + O
		j = j + O
		goto f
	}
	P = o + 4
	*I(p.Add(a, v(u(n))+12)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if Q != 0 {
		j = Q
		o = P
		goto f
	}
	goto g
	goto g
}
func Fn29010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, D, l, n, E, F, G, H, J, K, L, o, N, O, P i
	var Q, d, R, q, r, S, T, V, W, X, Y, Z, s, aa, ab, ac i
	var g, ad, ae, af, ag, ah, ai, t, w, aj, ak, al, x, am, an, ao i
	var h, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, y, aB, e i
	var z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, A, aL, aM, j, aN, aO i
	var aP, f i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = J, K, N, O, X, Y, aa, ab, ak, aD, aI, aJ, aL, aM
	C = m.G0
	c = C - 16
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400900, 1))))
	if D != 0 {
		goto c
	}
	l = 1
	n = 0
	E = *I(p.Add(a, k[33]))
	*I(p.Add(a, k[33])) = E + l
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	m.T0[G].(func(*base.Module, i, i, i, i))(m, l1, 1041, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = 0
	K = Fn9546(m, 17823660)
	a = m.M
	L = *I(p.Add(a, k[34]))
	o = L + -1
	*I(p.Add(a, k[34])) = o
	if o != 0 {
		goto d
	}
	N = Fn9517(m, 17823688)
	a = m.M
d:
	O = Fn9550(m, 17823660)
	a = m.M
	f = l
b:
	m.G0 = c + 16
	return f
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	d = m.T0[Q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	if d != 0 {
		goto e
	}
	q = 1
	r = 0
	S = *I(p.Add(a, k[33]))
	*I(p.Add(a, k[33])) = S + q
	T = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	m.T0[V].(func(*base.Module, i, i, i, i))(m, l1, 1041, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = Fn9546(m, 17823660)
	a = m.M
	Z = *I(p.Add(a, k[34]))
	s = Z + -1
	*I(p.Add(a, k[34])) = s
	if s != 0 {
		goto f
	}
	aa = Fn9517(m, 17823688)
	a = m.M
f:
	ab = Fn9550(m, 17823660)
	a = m.M
	f = q
	goto b
a:
	return 0
e:
	ac = *I(p.Add(a, k[35]))
	g = Fn20551(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3124, 4))) = d + 4444
	*I(p.Add(a, v(u(d))+3120)) = g
	*I(p.Add(a, v(u(d))+1712)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6208, 4))) = g
	*I(p.Add(a, v(u(d))+3380)) = c + 12
	ae = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+384)), 0, 4))) = d
	af = 1
	*B(p.Add(a, v(u(d))+v(k[36]))) = b(af)
	ag = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+380)), 0, 4))) = d + 12
	ah = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(d))+v(k[37]))) = ah
	ai = m.G1
	t = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ai+544)), 0, 4)))
	if w == 0 {
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 520, 4))) = aj
g:
	ak = Fn24124(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = *I(p.Add(a, k[35]))
	am = *I(p.Add(a, v(u(c))+12))
	Fn20544(m, x, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(c))+12))
	h = Fn25077(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	m.T0[ar].(func(*base.Module, i))(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	at = *I(p.Add(a, v(u(c))+12))
	au = Fn25079(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto j
	}
	aw = *I(p.Add(a, v(u(c))+12))
	ax = Fn26112(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto i
	}
j:
	az = *I(p.Add(a, v(u(c))+12))
	Fn25076(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	y = *I(p.Add(a, v(u(c))+12))
	Fn24132(m, y, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4260, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 848, 4)))
	if z == 0 {
		goto k
	}
	aC = 0
	aD = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(e))+848)) = aC
	Fn15633(m, e)
	a = m.M
k:
	Fn15673(m, e+860)
	a = m.M
	aE = *I(p.Add(a, v(u(c))+12))
	Fn24123(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(c))+12))
	Fn20548(m, x, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = Fn9546(m, 17823660)
	a = m.M
	aK = *I(p.Add(a, k[34]))
	A = aK + -1
	*I(p.Add(a, k[34])) = A
	if A != 0 {
		goto l
	}
	aL = Fn9517(m, 17823688)
	a = m.M
l:
	aM = Fn9550(m, 17823660)
	a = m.M
	j = *I(p.Add(a, v(u(c))+12))
	if j == 0 {
		f = h
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	m.T0[aO].(func(*base.Module, i))(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = h
	goto b
}
func Fn29183(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, y, z, A, C, D, E, F, G, f, H, J, K, L, N, O i
	var P, Q, R, h, c, S, T, V, W, j, X, Y, k, n, o, d i
	var e, Z, q, r, s, aa, ab, ac, ad, ae, l, t, af, w, ag, ah i
	var x, ai, aj i
	_ = ai
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 772, 4)))
	if g == 2 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6204, 4)))
		A = m.G1
		C = *I(p.Add(a, base.MemoryEA(m, v(u(A+376)), 0, 4)))
		return base.B2i32(base.B2i32(z == C) == 0)
	}
	if g == 1 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	if D == F {
		goto b
	}
e:
	G = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	if f != 0 {
		goto f
	}
	H = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+432)), 0, 4)))
	if J != 0 {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, v(u(l0))+772)) = 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3380, 4))) = h
	S = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4))) = c
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4404, 1))) = b(T)
	V = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(V+380)), 0, 4))) = c + 12
	W = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6204, 4))) = W
	j = Fn29181(m, 18367312, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 772, 4))) = 3
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 780, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 3380, 4))) = 0
g:
	k = 0
	n = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(n+496)), 0, 4))) = k
	o = n + 544
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+780))
	if e == k {
		q = k
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6208, 4)))
	q = Z
h:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3756, 4))) = e
	*I(p.Add(a, v(u(d))+3752)) = e
	*I(p.Add(a, v(u(d))+520)) = q
i:
	r = *I(p.Add(a, v(u(l0))+776))
	if r != 0 {
		l = d
		t = r
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4288, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(o)))
	l = ae
	t = ac
j:
	if l == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 2188, 4))) = t
k:
	if g != 1 {
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+780))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(6932), 4)))))
	if w == 0 {
		goto l
	}
	Fn62420(m, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	ah = *I(p.Add(a, v(u(l0))+780))
	x = 0
	ai = Fn16042(m, 17823484, ah, 11, x, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return 0
b:
	return 0
m:
	R = *I(p.Add(a, v(u(f))+3380))
	h = R
	goto d
c:
	P = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+436)), 0, 4)))
	h = Q
	goto d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6204, 4))) = 0
	K = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4))) = 0
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+380)), 0, 4))) = 0
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+432)), 0, 4)))
	if O == 0 {
		goto m
	}
	goto c
a:
	return 0
}
func Fn29187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, e, Q, t, R, S, f, k, g, w, l, T, h, x, y i
	var V, b, z, A, C, n, o, d, W, D, E, q, X, Y, Z, aa i
	var ab, ac, F, G, ad, ae, af, H, ag, K, ah, ai, L, r, s, aj i
	var N i
	var O, ak j
	_, _, _, _, _, _ = S, T, X, aa, ae, aj
	P = m.G0
	c = P - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 156
	*I(p.Add(a, v(u(c))+8)) = 511051
	e = l0 + 4
	*I(p.Add(a, v(u(c))+4)) = e
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if Q&15 != 0 {
		goto e
	}
	t = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if R == t {
		goto f
	}
e:
	S = Fn9547(m, e, 0)
	a = m.M
f:
	f = l0 + 40
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if k != 0 {
		goto g
	}
	n = f
	o = f
b:
	d = Fn9012(m, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = d
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = H
	*I(p.Add(a, v(u(d))+16)) = l1
	*I(p.Add(a, v(u(d))+8)) = o
	ag = *I(p.Add(a, v(u(l0))+36))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if K == H {
		goto i
	}
	*I(p.Add(a, v(u(l0))+36)) = K
i:
	ah = *I(p.Add(a, v(u(l0))+40))
	Fn13373(m, ah, d)
	a = m.M
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+44)) = ai + 1
	L = d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4))) = l2
	r = e
	s = 0
c:
	aj = Fn9550(m, r)
	a = m.M
	N = s
k:
	m.G0 = c + 16
	return N
g:
	g = k
	w = f
l:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	T = base.B2i32(u(l) < u(l1))
	if u(l) < u(l1) {
		goto m
	}
	h = g
n:
	if u(l) < u(l1) {
		goto o
	}
	x = 0
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 4)))
	if y != 0 {
		g = y
		w = h
		goto l
	}
	if h == f {
		goto q
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if u(V) <= u(l1) {
		r = e
		s = 0
		goto c
	}
q:
	b = k
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(z) <= u(l1) {
		goto r
	}
	A = *I(p.Add(a, u(b)))
	if A != 0 {
		b = A
		goto d
	}
	n = b
	o = b
	goto b
m:
	h = w
	goto n
o:
	x = 4
	goto p
s:
	n = b + 4
	o = b
	goto b
r:
	if !(u(z) < u(l1)) {
		L = b
		goto j
	}
	C = *I(p.Add(a, v(u(b))+4))
	if C != 0 {
		b = C
		goto d
	}
	goto s
a:
	ad = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn12971(m, c+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto t
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
t:
	return 0
h:
	D = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	if D != 0 {
		m.ExcPending = 1
		goto a
	}
	E = i(O)
	m.G0 = c
	q = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 10840380
	*I(p.Add(a, u(q))) = 0
	X = Fn9026(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if Z != 1 {
		goto u
	}
	aa = Fn9042(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = 1
	if F == 0 {
		N = G
		goto k
	}
	r = F
	s = G
	goto c
u:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn30559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, q, E, c, F, G, g, r, H, s, K, L, N, O, e i
	var P, Q, R, S, t, h, T, U, V, W, X, Y, Z, k, l, aa i
	var f, ab, ac, w, ad, ae, af, ag, ah, x, ai, n, o, aj, y, z i
	var A, ak, al, am j
	var an, ao d
	_, _ = X, ag
	C = m.G0
	b = C - 96
	m.G0 = b
	q = l0 + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = E
e:
	if c == q {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if G != -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 10843832
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = g
	A = 0
	*J(p.Add(a, v(u(b))+60)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = g
	*J(p.Add(a, v(u(b))+80)) = A
	*I(p.Add(a, v(u(b))+76)) = 10843528
	*I(p.Add(a, v(u(b))+56)) = 10843444
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+72)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = r
	H = i(*B(p.Add(a, v(u(c))+72)))
	s = 16
	z = 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = K
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ak
	Fn34403(m, b+52, l1, l2, l3, b+s, H, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	O = *I(p.Add(a, v(u(c))+96))
	e = O
g:
	if e != N {
		goto h
	}
	P = Fn33130(m, b+52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u(P) < 4 {
		goto c
	}
	an = Fn33131(m, b+52, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+40)) = an
	*J(p.Add(a, v(u(b))+32)) = 0
	S = m.G0
	t = 16
	h = S - t
	m.G0 = h
	T = Fn29441(m, b+40, b+32, h+15)
	a = m.M
	m.G0 = h + t
	ao = *D(p.Add(a, v(u(b))+40))
	if T|(base.F64_gt(ao, d(0))^1) != 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, l4, b+52)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = Fn30684(m, b+52)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, v(u(c))+4))
	if x == 0 {
		goto i
	}
	ai = Fn31424(m, x)
	a = m.M
	y = ai
j:
	c = y
	goto e
a:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn30684(m, b+52)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto k
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
k:
	return 0
f:
	m.G0 = b + 96
	return l4
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = l0 + 4
	l = Fn33873(m, l0, e, Z, k)
	a = m.M
	if l == k {
		goto l
	}
	aa = Fn31465(m, e, l+16)
	a = m.M
	if aa == 0 {
		f = l
		goto m
	}
l:
	f = k
m:
	if f == q {
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if ab != 0 {
		goto d
	}
	ac = i(*B(p.Add(a, v(u(f))+72)))
	w = 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = ad
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = al
	Fn34403(m, b+52, l1, l2, l3, b, ac, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	e = e + 12
	goto g
i:
	n = c
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aj {
		n = o
		goto n
	}
	y = o
	goto j
}
func Fn30621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, q, E, c, F, G, g, r, H, s, K, L, N, O, e i
	var P, Q, R, S, t, h, T, U, V, W, X, Y, Z, k, l, aa i
	var f, ab, ac, w, ad, ae, af, ag, ah, x, ai, n, o, aj, y, z i
	var A, ak, al, am j
	var an, ao d
	_, _ = X, ag
	C = m.G0
	b = C - 96
	m.G0 = b
	q = l0 + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = E
e:
	if c == q {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if G != -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 10843676
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = g
	A = 0
	*J(p.Add(a, v(u(b))+60)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = g
	*J(p.Add(a, v(u(b))+80)) = A
	*I(p.Add(a, v(u(b))+76)) = 10843264
	*I(p.Add(a, v(u(b))+56)) = 10843180
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+72)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = r
	H = i(*B(p.Add(a, v(u(c))+72)))
	s = 16
	z = 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = K
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ak
	Fn32415(m, b+52, l1, l2, l3, b+s, H, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	O = *I(p.Add(a, v(u(c))+96))
	e = O
g:
	if e != N {
		goto h
	}
	P = Fn31099(m, b+52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u(P) < 4 {
		goto c
	}
	an = Fn29399(m, b+52, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+40)) = an
	*J(p.Add(a, v(u(b))+32)) = 0
	S = m.G0
	t = 16
	h = S - t
	m.G0 = h
	T = Fn29441(m, b+40, b+32, h+15)
	a = m.M
	m.G0 = h + t
	ao = *D(p.Add(a, v(u(b))+40))
	if T|(base.F64_gt(ao, d(0))^1) != 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, l4, b+52)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = Fn30680(m, b+52)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, v(u(c))+4))
	if x == 0 {
		goto i
	}
	ai = Fn31424(m, x)
	a = m.M
	y = ai
j:
	c = y
	goto e
a:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn30680(m, b+52)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto k
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
k:
	return 0
f:
	m.G0 = b + 96
	return l4
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = l0 + 4
	l = Fn31912(m, l0, e, Z, k)
	a = m.M
	if l == k {
		goto l
	}
	aa = Fn31465(m, e, l+16)
	a = m.M
	if aa == 0 {
		f = l
		goto m
	}
l:
	f = k
m:
	if f == q {
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if ab != 0 {
		goto d
	}
	ac = i(*B(p.Add(a, v(u(f))+72)))
	w = 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = ad
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = al
	Fn32415(m, b+52, l1, l2, l3, b, ac, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	e = e + 12
	goto g
i:
	n = c
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aj {
		n = o
		goto n
	}
	y = o
	goto j
}
func Fn31489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, X, b, k, t, w, Y, x, Z, aa, y, z, A, B, ab, ac i
	var C, E, F, G, ad, ae, af, H, e, K, ag, L, l, ah, N, f i
	var O, ai, P, n, aj, Q, g, R, ak, S, o, T, al, U, h, V i
	var am, W, q, an, ao, r i
	var c j
	var ap, aq, ar, as, at, au, av, aw d
	_, _, _ = aa, ac, ae
	s = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	k = 10841320
	*I(p.Add(a, v(u(b))+120)) = k
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = k
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = k
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = k
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = k
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = Y + 4
	Z = Fn31492(m, t, w, x, s, b+120)
	a = m.M
	if Z == s {
	} else {
		aa = Fn31492(m, t, w, x, 1, b+96)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l1))+12))
	B = 0
	ab = Fn31492(m, y, z, A, B, b+72)
	a = m.M
	if ab == B {
	} else {
		ac = Fn31492(m, y, z, A, 1, b+48)
		a = m.M
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = 0
	ad = Fn31492(m, C, E, F, G, b+24)
	a = m.M
	if ad == G {
	} else {
		ae = Fn31492(m, C, E, F, 1, b)
		a = m.M
	}
	af = m.G0
	H = 32
	e = af - H
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	K = e + 24
	ap = Fn29585(m, b+120, b+96, b+48, K)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = ap
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, K)
	a = m.M
	aq = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + H
	if base.F64_gt(aq, d(0)) != 0 {
		L = 1
	} else {
		L = -1
	}
	if ag != 0 {
		l = 0
	} else {
		l = L
	}
	ah = m.G0
	N = 32
	f = ah - N
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	O = f + 24
	ar = Fn29585(m, b+120, b+96, b, O)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = ar
	*J(p.Add(a, v(u(f))+8)) = 0
	ai = Fn29574(m, f+16, f+8, O)
	a = m.M
	as = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + N
	if base.F64_gt(as, d(0)) != 0 {
		P = 1
	} else {
		P = -1
	}
	if ai != 0 {
		n = 0
	} else {
		n = P
	}
	if l == n {
		aj = m.G0
		Q = 32
		g = aj - Q
		m.G0 = g
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
		R = g + 24
		at = Fn29585(m, b+72, b+48, b, R)
		a = m.M
		*D(p.Add(a, v(u(g))+16)) = at
		*J(p.Add(a, v(u(g))+8)) = 0
		ak = Fn29574(m, g+16, g+8, R)
		a = m.M
		au = *D(p.Add(a, v(u(g))+16))
		m.G0 = g + Q
		if base.F64_gt(au, d(0)) != 0 {
			S = 1
		} else {
			S = -1
		}
		if ak != 0 {
			o = 0
		} else {
			o = S
		}
		T = 24
		al = m.G0
		U = 32
		h = al - U
		m.G0 = h
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
		V = h + T
		av = Fn29585(m, b+T, b, b+48, V)
		a = m.M
		*D(p.Add(a, v(u(h))+16)) = av
		*J(p.Add(a, v(u(h))+8)) = 0
		am = Fn29574(m, h+16, h+8, V)
		a = m.M
		aw = *D(p.Add(a, v(u(h))+16))
		m.G0 = h + U
		if base.F64_gt(aw, d(0)) != 0 {
			W = 1
		} else {
			W = -1
		}
		if am != 0 {
			q = 0
		} else {
			q = W
		}
		if o == q {
			an = *I(p.Add(a, u(l1)))
			ao = *I(p.Add(a, u(l2)))
			r = base.B2i32(u(an) < u(ao))
		} else {
			r = base.B2i32(q < o)
		}
	} else {
		r = base.B2i32(l < n)
	}
	m.G0 = b + 144
	return r
}
func Fn31996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, X, b, k, t, w, Y, x, Z, aa, y, z, A, B, ab, ac i
	var C, E, F, G, ad, ae, af, H, e, K, ag, L, l, ah, N, f i
	var O, ai, P, n, aj, Q, g, R, ak, S, o, T, al, U, h, V i
	var am, W, q, an, ao, r i
	var c j
	var ap, aq, ar, as, at, au, av, aw d
	_, _, _ = aa, ac, ae
	s = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	k = 10841320
	*I(p.Add(a, v(u(b))+120)) = k
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = k
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = k
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = k
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = k
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = Y + 4
	Z = Fn31999(m, t, w, x, s, b+120)
	a = m.M
	if Z == s {
	} else {
		aa = Fn31999(m, t, w, x, 1, b+96)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l1))+12))
	B = 0
	ab = Fn31999(m, y, z, A, B, b+72)
	a = m.M
	if ab == B {
	} else {
		ac = Fn31999(m, y, z, A, 1, b+48)
		a = m.M
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = 0
	ad = Fn31999(m, C, E, F, G, b+24)
	a = m.M
	if ad == G {
	} else {
		ae = Fn31999(m, C, E, F, 1, b)
		a = m.M
	}
	af = m.G0
	H = 32
	e = af - H
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	K = e + 24
	ap = Fn29585(m, b+120, b+96, b+48, K)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = ap
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, K)
	a = m.M
	aq = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + H
	if base.F64_gt(aq, d(0)) != 0 {
		L = 1
	} else {
		L = -1
	}
	if ag != 0 {
		l = 0
	} else {
		l = L
	}
	ah = m.G0
	N = 32
	f = ah - N
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	O = f + 24
	ar = Fn29585(m, b+120, b+96, b, O)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = ar
	*J(p.Add(a, v(u(f))+8)) = 0
	ai = Fn29574(m, f+16, f+8, O)
	a = m.M
	as = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + N
	if base.F64_gt(as, d(0)) != 0 {
		P = 1
	} else {
		P = -1
	}
	if ai != 0 {
		n = 0
	} else {
		n = P
	}
	if l == n {
		aj = m.G0
		Q = 32
		g = aj - Q
		m.G0 = g
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
		R = g + 24
		at = Fn29585(m, b+72, b+48, b, R)
		a = m.M
		*D(p.Add(a, v(u(g))+16)) = at
		*J(p.Add(a, v(u(g))+8)) = 0
		ak = Fn29574(m, g+16, g+8, R)
		a = m.M
		au = *D(p.Add(a, v(u(g))+16))
		m.G0 = g + Q
		if base.F64_gt(au, d(0)) != 0 {
			S = 1
		} else {
			S = -1
		}
		if ak != 0 {
			o = 0
		} else {
			o = S
		}
		T = 24
		al = m.G0
		U = 32
		h = al - U
		m.G0 = h
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
		V = h + T
		av = Fn29585(m, b+T, b, b+48, V)
		a = m.M
		*D(p.Add(a, v(u(h))+16)) = av
		*J(p.Add(a, v(u(h))+8)) = 0
		am = Fn29574(m, h+16, h+8, V)
		a = m.M
		aw = *D(p.Add(a, v(u(h))+16))
		m.G0 = h + U
		if base.F64_gt(aw, d(0)) != 0 {
			W = 1
		} else {
			W = -1
		}
		if am != 0 {
			q = 0
		} else {
			q = W
		}
		if o == q {
			an = *I(p.Add(a, u(l1)))
			ao = *I(p.Add(a, u(l2)))
			r = base.B2i32(u(an) < u(ao))
		} else {
			r = base.B2i32(q < o)
		}
	} else {
		r = base.B2i32(l < n)
	}
	m.G0 = b + 144
	return r
}
func Fn32487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, X, b, k, t, w, Y, x, Z, aa, y, z, A, B, ab, ac i
	var C, E, F, G, ad, ae, af, H, e, K, ag, L, l, ah, N, f i
	var O, ai, P, n, aj, Q, g, R, ak, S, o, T, al, U, h, V i
	var am, W, q, an, ao, r i
	var c j
	var ap, aq, ar, as, at, au, av, aw d
	_, _, _ = aa, ac, ae
	s = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	k = 10841320
	*I(p.Add(a, v(u(b))+120)) = k
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = k
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = k
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = k
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = k
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = Y + 4
	Z = Fn32490(m, t, w, x, s, b+120)
	a = m.M
	if Z == s {
	} else {
		aa = Fn32490(m, t, w, x, 1, b+96)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l1))+12))
	B = 0
	ab = Fn32490(m, y, z, A, B, b+72)
	a = m.M
	if ab == B {
	} else {
		ac = Fn32490(m, y, z, A, 1, b+48)
		a = m.M
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = 0
	ad = Fn32490(m, C, E, F, G, b+24)
	a = m.M
	if ad == G {
	} else {
		ae = Fn32490(m, C, E, F, 1, b)
		a = m.M
	}
	af = m.G0
	H = 32
	e = af - H
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	K = e + 24
	ap = Fn29585(m, b+120, b+96, b+48, K)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = ap
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, K)
	a = m.M
	aq = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + H
	if base.F64_gt(aq, d(0)) != 0 {
		L = 1
	} else {
		L = -1
	}
	if ag != 0 {
		l = 0
	} else {
		l = L
	}
	ah = m.G0
	N = 32
	f = ah - N
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	O = f + 24
	ar = Fn29585(m, b+120, b+96, b, O)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = ar
	*J(p.Add(a, v(u(f))+8)) = 0
	ai = Fn29574(m, f+16, f+8, O)
	a = m.M
	as = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + N
	if base.F64_gt(as, d(0)) != 0 {
		P = 1
	} else {
		P = -1
	}
	if ai != 0 {
		n = 0
	} else {
		n = P
	}
	if l == n {
		aj = m.G0
		Q = 32
		g = aj - Q
		m.G0 = g
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
		R = g + 24
		at = Fn29585(m, b+72, b+48, b, R)
		a = m.M
		*D(p.Add(a, v(u(g))+16)) = at
		*J(p.Add(a, v(u(g))+8)) = 0
		ak = Fn29574(m, g+16, g+8, R)
		a = m.M
		au = *D(p.Add(a, v(u(g))+16))
		m.G0 = g + Q
		if base.F64_gt(au, d(0)) != 0 {
			S = 1
		} else {
			S = -1
		}
		if ak != 0 {
			o = 0
		} else {
			o = S
		}
		T = 24
		al = m.G0
		U = 32
		h = al - U
		m.G0 = h
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
		V = h + T
		av = Fn29585(m, b+T, b, b+48, V)
		a = m.M
		*D(p.Add(a, v(u(h))+16)) = av
		*J(p.Add(a, v(u(h))+8)) = 0
		am = Fn29574(m, h+16, h+8, V)
		a = m.M
		aw = *D(p.Add(a, v(u(h))+16))
		m.G0 = h + U
		if base.F64_gt(aw, d(0)) != 0 {
			W = 1
		} else {
			W = -1
		}
		if am != 0 {
			q = 0
		} else {
			q = W
		}
		if o == q {
			an = *I(p.Add(a, u(l1)))
			ao = *I(p.Add(a, u(l2)))
			r = base.B2i32(u(an) < u(ao))
		} else {
			r = base.B2i32(q < o)
		}
	} else {
		r = base.B2i32(l < n)
	}
	m.G0 = b + 144
	return r
}
func Fn32634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, X, b, k, t, w, Y, x, Z, aa, y, z, A, B, ab, ac i
	var C, E, F, G, ad, ae, af, H, e, K, ag, L, l, ah, N, f i
	var O, ai, P, n, aj, Q, g, R, ak, S, o, T, al, U, h, V i
	var am, W, q, an, ao, r i
	var c j
	var ap, aq, ar, as, at, au, av, aw d
	_, _, _ = aa, ac, ae
	s = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	k = 10841320
	*I(p.Add(a, v(u(b))+120)) = k
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = k
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = k
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = k
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = k
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = Y + 4
	Z = Fn32637(m, t, w, x, s, b+120)
	a = m.M
	if Z == s {
	} else {
		aa = Fn32637(m, t, w, x, 1, b+96)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l1))+12))
	B = 0
	ab = Fn32637(m, y, z, A, B, b+72)
	a = m.M
	if ab == B {
	} else {
		ac = Fn32637(m, y, z, A, 1, b+48)
		a = m.M
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = 0
	ad = Fn32637(m, C, E, F, G, b+24)
	a = m.M
	if ad == G {
	} else {
		ae = Fn32637(m, C, E, F, 1, b)
		a = m.M
	}
	af = m.G0
	H = 32
	e = af - H
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	K = e + 24
	ap = Fn29585(m, b+120, b+96, b+48, K)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = ap
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, K)
	a = m.M
	aq = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + H
	if base.F64_gt(aq, d(0)) != 0 {
		L = 1
	} else {
		L = -1
	}
	if ag != 0 {
		l = 0
	} else {
		l = L
	}
	ah = m.G0
	N = 32
	f = ah - N
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	O = f + 24
	ar = Fn29585(m, b+120, b+96, b, O)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = ar
	*J(p.Add(a, v(u(f))+8)) = 0
	ai = Fn29574(m, f+16, f+8, O)
	a = m.M
	as = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + N
	if base.F64_gt(as, d(0)) != 0 {
		P = 1
	} else {
		P = -1
	}
	if ai != 0 {
		n = 0
	} else {
		n = P
	}
	if l == n {
		aj = m.G0
		Q = 32
		g = aj - Q
		m.G0 = g
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
		R = g + 24
		at = Fn29585(m, b+72, b+48, b, R)
		a = m.M
		*D(p.Add(a, v(u(g))+16)) = at
		*J(p.Add(a, v(u(g))+8)) = 0
		ak = Fn29574(m, g+16, g+8, R)
		a = m.M
		au = *D(p.Add(a, v(u(g))+16))
		m.G0 = g + Q
		if base.F64_gt(au, d(0)) != 0 {
			S = 1
		} else {
			S = -1
		}
		if ak != 0 {
			o = 0
		} else {
			o = S
		}
		T = 24
		al = m.G0
		U = 32
		h = al - U
		m.G0 = h
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
		V = h + T
		av = Fn29585(m, b+T, b, b+48, V)
		a = m.M
		*D(p.Add(a, v(u(h))+16)) = av
		*J(p.Add(a, v(u(h))+8)) = 0
		am = Fn29574(m, h+16, h+8, V)
		a = m.M
		aw = *D(p.Add(a, v(u(h))+16))
		m.G0 = h + U
		if base.F64_gt(aw, d(0)) != 0 {
			W = 1
		} else {
			W = -1
		}
		if am != 0 {
			q = 0
		} else {
			q = W
		}
		if o == q {
			an = *I(p.Add(a, u(l1)))
			ao = *I(p.Add(a, u(l2)))
			r = base.B2i32(u(an) < u(ao))
		} else {
			r = base.B2i32(q < o)
		}
	} else {
		r = base.B2i32(l < n)
	}
	m.G0 = b + 144
	return r
}
func Fn36085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, q, r, F, G, s, H, K, L, t, N, d, f, O, k i
	var l, P, e, Q, R, S, w, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, x, g, y, ah, ai, z, h, A, aj, n, o i
	var ak, C, al, D, am i
	var an, ao, ap, aq j
	_ = ad
	E = m.G0
	c = E - 144
	m.G0 = c
	q = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+40)) = -4294967296
	r = c + 56
	*I(p.Add(a, v(u(c))+52)) = r
	F = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	an = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = an
	Fn34585(m, l0, l1, c+16, c+52, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	*J(p.Add(a, v(u(c))+28)) = -4294967295
	H = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	ao = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, u(c))) = ao
	Fn34585(m, l1, l0, c, c+52, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn33717(m, l3, L)
	a = m.M
	*I(p.Add(a, u(l3))) = l3 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = 0
	t = c + 128
	N = *I(p.Add(a, v(u(c))+52))
	d = N
e:
	if d == r {
		goto f
	}
	f = d + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = l2 + 4
	l = Fn31806(m, l2, f, O, k)
	a = m.M
	if l == k {
		goto g
	}
	P = Fn31465(m, f, l+16)
	a = m.M
	if P == 0 {
		e = l
		goto h
	}
g:
	e = k
h:
	if e != l2+4 {
		goto i
	}
	w = 0
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch T {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if w&1 != 0 {
		goto b
	}
c:
	Y = Fn33710(m, c+64, d+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(aa)
	ab = Fn30573(m, l3, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = Fn33711(m, ab, Y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	ai = m.G0
	z = 16
	h = ai - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = t
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + z
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A == 0 {
		goto m
	}
	aj = Fn31424(m, A)
	a = m.M
	C = aj
n:
	d = C
	goto e
a:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 52
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn33717(m, D, am)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
f:
	y = c + 52
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn33717(m, y, ah)
	a = m.M
	m.G0 = c + 144
	return
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if Q&1 != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 29, 1))))
	if R&1 != 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 30, 1))))
	w = S
	goto j
l:
	W = Fn34705(m, d+40, l1, l0, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto c
	}
	goto b
k:
	U = Fn34705(m, d+40, l0, l1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	goto b
d:
	af = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	x = 16
	g = ag - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = t
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	n = d
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != ak {
		n = o
		goto o
	}
	C = o
	goto n
}
func Fn36106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, q, r, F, G, s, H, K, L, t, N, d, f, O, k i
	var l, P, e, Q, R, S, w, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, x, g, y, ah, ai, z, h, A, aj, n, o i
	var ak, C, al, D, am i
	var an, ao, ap, aq j
	_ = ad
	E = m.G0
	c = E - 144
	m.G0 = c
	q = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+40)) = -4294967296
	r = c + 56
	*I(p.Add(a, v(u(c))+52)) = r
	F = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	an = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = an
	Fn33119(m, l0, l1, c+16, c+52, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	*J(p.Add(a, v(u(c))+28)) = -4294967295
	H = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	ao = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, u(c))) = ao
	Fn33119(m, l1, l0, c, c+52, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn33717(m, l3, L)
	a = m.M
	*I(p.Add(a, u(l3))) = l3 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = 0
	t = c + 128
	N = *I(p.Add(a, v(u(c))+52))
	d = N
e:
	if d == r {
		goto f
	}
	f = d + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = l2 + 4
	l = Fn31806(m, l2, f, O, k)
	a = m.M
	if l == k {
		goto g
	}
	P = Fn31465(m, f, l+16)
	a = m.M
	if P == 0 {
		e = l
		goto h
	}
g:
	e = k
h:
	if e != l2+4 {
		goto i
	}
	w = 0
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch T {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if w&1 != 0 {
		goto b
	}
c:
	Y = Fn33710(m, c+64, d+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(aa)
	ab = Fn30573(m, l3, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = Fn33711(m, ab, Y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	ai = m.G0
	z = 16
	h = ai - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = t
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + z
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A == 0 {
		goto m
	}
	aj = Fn31424(m, A)
	a = m.M
	C = aj
n:
	d = C
	goto e
a:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 52
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn33717(m, D, am)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
f:
	y = c + 52
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn33717(m, y, ah)
	a = m.M
	m.G0 = c + 144
	return
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if Q&1 != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 29, 1))))
	if R&1 != 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 30, 1))))
	w = S
	goto j
l:
	W = Fn33709(m, d+40, l1, l0, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto c
	}
	goto b
k:
	U = Fn33709(m, d+40, l0, l1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	goto b
d:
	af = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	x = 16
	g = ag - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = t
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	n = d
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != ak {
		n = o
		goto o
	}
	C = o
	goto n
}
func Fn36112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, q, r, F, G, s, H, K, L, t, N, d, f, O, k i
	var l, P, e, Q, R, S, w, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, x, g, y, ah, ai, z, h, A, aj, n, o i
	var ak, C, al, D, am i
	var an, ao, ap, aq j
	_ = ad
	E = m.G0
	c = E - 144
	m.G0 = c
	q = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+40)) = -4294967296
	r = c + 56
	*I(p.Add(a, v(u(c))+52)) = r
	F = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	an = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = an
	Fn33888(m, l0, l1, c+16, c+52, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	*J(p.Add(a, v(u(c))+28)) = -4294967295
	H = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	ao = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, u(c))) = ao
	Fn33889(m, l1, l0, c, c+52, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn33717(m, l3, L)
	a = m.M
	*I(p.Add(a, u(l3))) = l3 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = 0
	t = c + 128
	N = *I(p.Add(a, v(u(c))+52))
	d = N
e:
	if d == r {
		goto f
	}
	f = d + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = l2 + 4
	l = Fn31806(m, l2, f, O, k)
	a = m.M
	if l == k {
		goto g
	}
	P = Fn31465(m, f, l+16)
	a = m.M
	if P == 0 {
		e = l
		goto h
	}
g:
	e = k
h:
	if e != l2+4 {
		goto i
	}
	w = 0
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch T {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if w&1 != 0 {
		goto b
	}
c:
	Y = Fn33710(m, c+64, d+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(aa)
	ab = Fn30573(m, l3, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = Fn33711(m, ab, Y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	ai = m.G0
	z = 16
	h = ai - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = t
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + z
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A == 0 {
		goto m
	}
	aj = Fn31424(m, A)
	a = m.M
	C = aj
n:
	d = C
	goto e
a:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 52
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn33717(m, D, am)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
f:
	y = c + 52
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn33717(m, y, ah)
	a = m.M
	m.G0 = c + 144
	return
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if Q&1 != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 29, 1))))
	if R&1 != 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 30, 1))))
	w = S
	goto j
l:
	W = Fn34056(m, d+40, l1, l0, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto c
	}
	goto b
k:
	U = Fn34055(m, d+40, l0, l1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	goto b
d:
	af = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	x = 16
	g = ag - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = t
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	n = d
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != ak {
		n = o
		goto o
	}
	C = o
	goto n
}
func Fn36132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, q, r, F, G, s, H, K, L, t, N, d, f, O, k i
	var l, P, e, Q, R, S, w, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, x, g, y, ah, ai, z, h, A, aj, n, o i
	var ak, C, al, D, am i
	var an, ao, ap, aq j
	_ = ad
	E = m.G0
	c = E - 144
	m.G0 = c
	q = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+40)) = -4294967296
	r = c + 56
	*I(p.Add(a, v(u(c))+52)) = r
	F = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	an = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = an
	Fn32601(m, l0, l1, c+16, c+52, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	*J(p.Add(a, v(u(c))+28)) = -4294967295
	H = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	ao = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, u(c))) = ao
	Fn32601(m, l1, l0, c, c+52, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn31805(m, l3, L)
	a = m.M
	*I(p.Add(a, u(l3))) = l3 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = 0
	t = c + 128
	N = *I(p.Add(a, v(u(c))+52))
	d = N
e:
	if d == r {
		goto f
	}
	f = d + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = l2 + 4
	l = Fn31806(m, l2, f, O, k)
	a = m.M
	if l == k {
		goto g
	}
	P = Fn31465(m, f, l+16)
	a = m.M
	if P == 0 {
		e = l
		goto h
	}
g:
	e = k
h:
	if e != l2+4 {
		goto i
	}
	w = 0
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch T {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if w&1 != 0 {
		goto b
	}
c:
	Y = Fn31796(m, c+64, d+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(aa)
	ab = Fn30633(m, l3, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = Fn31797(m, ab, Y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	ai = m.G0
	z = 16
	h = ai - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = t
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + z
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A == 0 {
		goto m
	}
	aj = Fn31424(m, A)
	a = m.M
	C = aj
n:
	d = C
	goto e
a:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 52
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn31805(m, D, am)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
f:
	y = c + 52
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn31805(m, y, ah)
	a = m.M
	m.G0 = c + 144
	return
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if Q&1 != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 29, 1))))
	if R&1 != 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 30, 1))))
	w = S
	goto j
l:
	W = Fn32721(m, d+40, l1, l0, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto c
	}
	goto b
k:
	U = Fn32721(m, d+40, l0, l1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	goto b
d:
	af = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	x = 16
	g = ag - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = t
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	n = d
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != ak {
		n = o
		goto o
	}
	C = o
	goto n
}
func Fn36154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, q, r, F, G, s, H, K, L, t, N, d, f, O, k i
	var l, P, e, Q, R, S, w, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, x, g, y, ah, ai, z, h, A, aj, n, o i
	var ak, C, al, D, am i
	var an, ao, ap, aq j
	_ = ad
	E = m.G0
	c = E - 144
	m.G0 = c
	q = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+40)) = -4294967296
	r = c + 56
	*I(p.Add(a, v(u(c))+52)) = r
	F = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	an = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = an
	Fn31087(m, l0, l1, c+16, c+52, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	*J(p.Add(a, v(u(c))+28)) = -4294967295
	H = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	ao = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, u(c))) = ao
	Fn31087(m, l1, l0, c, c+52, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn31805(m, l3, L)
	a = m.M
	*I(p.Add(a, u(l3))) = l3 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = 0
	t = c + 128
	N = *I(p.Add(a, v(u(c))+52))
	d = N
e:
	if d == r {
		goto f
	}
	f = d + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = l2 + 4
	l = Fn31806(m, l2, f, O, k)
	a = m.M
	if l == k {
		goto g
	}
	P = Fn31465(m, f, l+16)
	a = m.M
	if P == 0 {
		e = l
		goto h
	}
g:
	e = k
h:
	if e != l2+4 {
		goto i
	}
	w = 0
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch T {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if w&1 != 0 {
		goto b
	}
c:
	Y = Fn31796(m, c+64, d+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(aa)
	ab = Fn30633(m, l3, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = Fn31797(m, ab, Y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	ai = m.G0
	z = 16
	h = ai - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = t
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + z
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A == 0 {
		goto m
	}
	aj = Fn31424(m, A)
	a = m.M
	C = aj
n:
	d = C
	goto e
a:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 52
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn31805(m, D, am)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
f:
	y = c + 52
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn31805(m, y, ah)
	a = m.M
	m.G0 = c + 144
	return
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if Q&1 != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 29, 1))))
	if R&1 != 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 30, 1))))
	w = S
	goto j
l:
	W = Fn31795(m, d+40, l1, l0, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto c
	}
	goto b
k:
	U = Fn31795(m, d+40, l0, l1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	goto b
d:
	af = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	x = 16
	g = ag - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = t
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	n = d
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != ak {
		n = o
		goto o
	}
	C = o
	goto n
}
func Fn36160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, q, r, F, G, s, H, K, L, t, N, d, f, O, k i
	var l, P, e, Q, R, S, w, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, x, g, y, ah, ai, z, h, A, aj, n, o i
	var ak, C, al, D, am i
	var an, ao, ap, aq j
	_ = ad
	E = m.G0
	c = E - 144
	m.G0 = c
	q = c + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+40)) = -4294967296
	r = c + 56
	*I(p.Add(a, v(u(c))+52)) = r
	F = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = F
	an = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = an
	Fn31938(m, l0, l1, c+16, c+52, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = c + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	*J(p.Add(a, v(u(c))+28)) = -4294967295
	H = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = H
	ao = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, u(c))) = ao
	Fn31939(m, l1, l0, c, c+52, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn31805(m, l3, L)
	a = m.M
	*I(p.Add(a, u(l3))) = l3 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = 0
	t = c + 128
	N = *I(p.Add(a, v(u(c))+52))
	d = N
e:
	if d == r {
		goto f
	}
	f = d + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = l2 + 4
	l = Fn31806(m, l2, f, O, k)
	a = m.M
	if l == k {
		goto g
	}
	P = Fn31465(m, f, l+16)
	a = m.M
	if P == 0 {
		e = l
		goto h
	}
g:
	e = k
h:
	if e != l2+4 {
		goto i
	}
	w = 0
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch T {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if w&1 != 0 {
		goto b
	}
c:
	Y = Fn31796(m, c+64, d+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(aa)
	ab = Fn30633(m, l3, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = Fn31797(m, ab, Y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	ai = m.G0
	z = 16
	h = ai - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = t
	Fn31816(m, h+12)
	a = m.M
	m.G0 = h + z
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A == 0 {
		goto m
	}
	aj = Fn31424(m, A)
	a = m.M
	C = aj
n:
	d = C
	goto e
a:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 52
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn31805(m, D, am)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
f:
	y = c + 52
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn31805(m, y, ah)
	a = m.M
	m.G0 = c + 144
	return
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if Q&1 != 0 {
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 29, 1))))
	if R&1 != 0 {
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 30, 1))))
	w = S
	goto j
l:
	W = Fn32106(m, d+40, l1, l0, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto c
	}
	goto b
k:
	U = Fn32105(m, d+40, l0, l1, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	goto b
d:
	af = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = m.G0
	x = 16
	g = ag - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = t
	Fn31816(m, g+12)
	a = m.M
	m.G0 = g + x
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
m:
	n = d
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != ak {
		n = o
		goto o
	}
	C = o
	goto n
}
func Fn36207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, X, b, k, t, w, Y, x, Z, aa, y, z, A, B, ab, ac i
	var C, E, F, G, ad, ae, af, H, e, K, ag, L, l, ah, N, f i
	var O, ai, P, n, aj, Q, g, R, ak, S, o, T, al, U, h, V i
	var am, W, q, an, ao, r i
	var c j
	var ap, aq, ar, as, at, au, av, aw d
	_, _, _ = aa, ac, ae
	s = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	k = 10841320
	*I(p.Add(a, v(u(b))+120)) = k
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = k
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = k
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = k
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = k
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = Y + 4
	Z = Fn36210(m, t, w, x, s, b+120)
	a = m.M
	if Z == s {
	} else {
		aa = Fn36210(m, t, w, x, 1, b+96)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l1))+12))
	B = 0
	ab = Fn36210(m, y, z, A, B, b+72)
	a = m.M
	if ab == B {
	} else {
		ac = Fn36210(m, y, z, A, 1, b+48)
		a = m.M
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = 0
	ad = Fn36210(m, C, E, F, G, b+24)
	a = m.M
	if ad == G {
	} else {
		ae = Fn36210(m, C, E, F, 1, b)
		a = m.M
	}
	af = m.G0
	H = 32
	e = af - H
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	K = e + 24
	ap = Fn29585(m, b+120, b+96, b+48, K)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = ap
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, K)
	a = m.M
	aq = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + H
	if base.F64_gt(aq, d(0)) != 0 {
		L = 1
	} else {
		L = -1
	}
	if ag != 0 {
		l = 0
	} else {
		l = L
	}
	ah = m.G0
	N = 32
	f = ah - N
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	O = f + 24
	ar = Fn29585(m, b+120, b+96, b, O)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = ar
	*J(p.Add(a, v(u(f))+8)) = 0
	ai = Fn29574(m, f+16, f+8, O)
	a = m.M
	as = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + N
	if base.F64_gt(as, d(0)) != 0 {
		P = 1
	} else {
		P = -1
	}
	if ai != 0 {
		n = 0
	} else {
		n = P
	}
	if l == n {
		aj = m.G0
		Q = 32
		g = aj - Q
		m.G0 = g
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
		R = g + 24
		at = Fn29585(m, b+72, b+48, b, R)
		a = m.M
		*D(p.Add(a, v(u(g))+16)) = at
		*J(p.Add(a, v(u(g))+8)) = 0
		ak = Fn29574(m, g+16, g+8, R)
		a = m.M
		au = *D(p.Add(a, v(u(g))+16))
		m.G0 = g + Q
		if base.F64_gt(au, d(0)) != 0 {
			S = 1
		} else {
			S = -1
		}
		if ak != 0 {
			o = 0
		} else {
			o = S
		}
		T = 24
		al = m.G0
		U = 32
		h = al - U
		m.G0 = h
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
		V = h + T
		av = Fn29585(m, b+T, b, b+48, V)
		a = m.M
		*D(p.Add(a, v(u(h))+16)) = av
		*J(p.Add(a, v(u(h))+8)) = 0
		am = Fn29574(m, h+16, h+8, V)
		a = m.M
		aw = *D(p.Add(a, v(u(h))+16))
		m.G0 = h + U
		if base.F64_gt(aw, d(0)) != 0 {
			W = 1
		} else {
			W = -1
		}
		if am != 0 {
			q = 0
		} else {
			q = W
		}
		if o == q {
			an = *I(p.Add(a, u(l1)))
			ao = *I(p.Add(a, u(l2)))
			r = base.B2i32(u(an) < u(ao))
		} else {
			r = base.B2i32(q < o)
		}
	} else {
		r = base.B2i32(l < n)
	}
	m.G0 = b + 144
	return r
}
func Fn36298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, X, b, k, t, w, Y, x, Z, aa, y, z, A, B, ab, ac i
	var C, E, F, G, ad, ae, af, H, e, K, ag, L, l, ah, N, f i
	var O, ai, P, n, aj, Q, g, R, ak, S, o, T, al, U, h, V i
	var am, W, q, an, ao, r i
	var c j
	var ap, aq, ar, as, at, au, av, aw d
	_, _, _ = aa, ac, ae
	s = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	k = 10841320
	*I(p.Add(a, v(u(b))+120)) = k
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = k
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = k
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = k
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = k
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = Y + 4
	Z = Fn36301(m, t, w, x, s, b+120)
	a = m.M
	if Z == s {
	} else {
		aa = Fn36301(m, t, w, x, 1, b+96)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l1))+12))
	B = 0
	ab = Fn36301(m, y, z, A, B, b+72)
	a = m.M
	if ab == B {
	} else {
		ac = Fn36301(m, y, z, A, 1, b+48)
		a = m.M
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = 0
	ad = Fn36301(m, C, E, F, G, b+24)
	a = m.M
	if ad == G {
	} else {
		ae = Fn36301(m, C, E, F, 1, b)
		a = m.M
	}
	af = m.G0
	H = 32
	e = af - H
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	K = e + 24
	ap = Fn29585(m, b+120, b+96, b+48, K)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = ap
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, K)
	a = m.M
	aq = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + H
	if base.F64_gt(aq, d(0)) != 0 {
		L = 1
	} else {
		L = -1
	}
	if ag != 0 {
		l = 0
	} else {
		l = L
	}
	ah = m.G0
	N = 32
	f = ah - N
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	O = f + 24
	ar = Fn29585(m, b+120, b+96, b, O)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = ar
	*J(p.Add(a, v(u(f))+8)) = 0
	ai = Fn29574(m, f+16, f+8, O)
	a = m.M
	as = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + N
	if base.F64_gt(as, d(0)) != 0 {
		P = 1
	} else {
		P = -1
	}
	if ai != 0 {
		n = 0
	} else {
		n = P
	}
	if l == n {
		aj = m.G0
		Q = 32
		g = aj - Q
		m.G0 = g
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
		R = g + 24
		at = Fn29585(m, b+72, b+48, b, R)
		a = m.M
		*D(p.Add(a, v(u(g))+16)) = at
		*J(p.Add(a, v(u(g))+8)) = 0
		ak = Fn29574(m, g+16, g+8, R)
		a = m.M
		au = *D(p.Add(a, v(u(g))+16))
		m.G0 = g + Q
		if base.F64_gt(au, d(0)) != 0 {
			S = 1
		} else {
			S = -1
		}
		if ak != 0 {
			o = 0
		} else {
			o = S
		}
		T = 24
		al = m.G0
		U = 32
		h = al - U
		m.G0 = h
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
		V = h + T
		av = Fn29585(m, b+T, b, b+48, V)
		a = m.M
		*D(p.Add(a, v(u(h))+16)) = av
		*J(p.Add(a, v(u(h))+8)) = 0
		am = Fn29574(m, h+16, h+8, V)
		a = m.M
		aw = *D(p.Add(a, v(u(h))+16))
		m.G0 = h + U
		if base.F64_gt(aw, d(0)) != 0 {
			W = 1
		} else {
			W = -1
		}
		if am != 0 {
			q = 0
		} else {
			q = W
		}
		if o == q {
			an = *I(p.Add(a, u(l1)))
			ao = *I(p.Add(a, u(l2)))
			r = base.B2i32(u(an) < u(ao))
		} else {
			r = base.B2i32(q < o)
		}
	} else {
		r = base.B2i32(l < n)
	}
	m.G0 = b + 144
	return r
}
func Fn36339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, X, b, k, t, w, Y, x, Z, aa, y, z, A, B, ab, ac i
	var C, E, F, G, ad, ae, af, H, e, K, ag, L, l, ah, N, f i
	var O, ai, P, n, aj, Q, g, R, ak, S, o, T, al, U, h, V i
	var am, W, q, an, ao, r i
	var c j
	var ap, aq, ar, as, at, au, av, aw d
	_, _, _ = aa, ac, ae
	s = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	k = 10841320
	*I(p.Add(a, v(u(b))+120)) = k
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = k
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = k
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = k
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = k
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	x = Y + 4
	Z = Fn36342(m, t, w, x, s, b+120)
	a = m.M
	if Z == s {
	} else {
		aa = Fn36342(m, t, w, x, 1, b+96)
		a = m.M
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l1))+12))
	B = 0
	ab = Fn36342(m, y, z, A, B, b+72)
	a = m.M
	if ab == B {
	} else {
		ac = Fn36342(m, y, z, A, 1, b+48)
		a = m.M
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	G = 0
	ad = Fn36342(m, C, E, F, G, b+24)
	a = m.M
	if ad == G {
	} else {
		ae = Fn36342(m, C, E, F, 1, b)
		a = m.M
	}
	af = m.G0
	H = 32
	e = af - H
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	K = e + 24
	ap = Fn29585(m, b+120, b+96, b+48, K)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = ap
	*J(p.Add(a, v(u(e))+8)) = 0
	ag = Fn29574(m, e+16, e+8, K)
	a = m.M
	aq = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + H
	if base.F64_gt(aq, d(0)) != 0 {
		L = 1
	} else {
		L = -1
	}
	if ag != 0 {
		l = 0
	} else {
		l = L
	}
	ah = m.G0
	N = 32
	f = ah - N
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	O = f + 24
	ar = Fn29585(m, b+120, b+96, b, O)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = ar
	*J(p.Add(a, v(u(f))+8)) = 0
	ai = Fn29574(m, f+16, f+8, O)
	a = m.M
	as = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + N
	if base.F64_gt(as, d(0)) != 0 {
		P = 1
	} else {
		P = -1
	}
	if ai != 0 {
		n = 0
	} else {
		n = P
	}
	if l == n {
		aj = m.G0
		Q = 32
		g = aj - Q
		m.G0 = g
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
		R = g + 24
		at = Fn29585(m, b+72, b+48, b, R)
		a = m.M
		*D(p.Add(a, v(u(g))+16)) = at
		*J(p.Add(a, v(u(g))+8)) = 0
		ak = Fn29574(m, g+16, g+8, R)
		a = m.M
		au = *D(p.Add(a, v(u(g))+16))
		m.G0 = g + Q
		if base.F64_gt(au, d(0)) != 0 {
			S = 1
		} else {
			S = -1
		}
		if ak != 0 {
			o = 0
		} else {
			o = S
		}
		T = 24
		al = m.G0
		U = 32
		h = al - U
		m.G0 = h
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
		V = h + T
		av = Fn29585(m, b+T, b, b+48, V)
		a = m.M
		*D(p.Add(a, v(u(h))+16)) = av
		*J(p.Add(a, v(u(h))+8)) = 0
		am = Fn29574(m, h+16, h+8, V)
		a = m.M
		aw = *D(p.Add(a, v(u(h))+16))
		m.G0 = h + U
		if base.F64_gt(aw, d(0)) != 0 {
			W = 1
		} else {
			W = -1
		}
		if am != 0 {
			q = 0
		} else {
			q = W
		}
		if o == q {
			an = *I(p.Add(a, u(l1)))
			ao = *I(p.Add(a, u(l2)))
			r = base.B2i32(u(an) < u(ao))
		} else {
			r = base.B2i32(q < o)
		}
	} else {
		r = base.B2i32(l < n)
	}
	m.G0 = b + 144
	return r
}
func Fn36724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, y, z, k, az, A, aA, g, aB, B, C i
	var E, aC, aD, c, h, aE, e, aF, f, F, G, H, K, L, N, O i
	var P, l, Q, R, S, n, T, aG, o, U, V, aH, aI, aJ, W, X i
	var q, aK, Y, aL, aM, aN, aO, aP, r, Z, aa, ab, s, ac, aQ, t i
	var ad, ae, aR i
	var aS, w, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var af, a6, ag, a7, ah, ai, a8, aj, a9, ak, x, ba, al, am, an, bb d
	var ao, ap, bc, aq, bd, ar, be, as, bf, at, bg d
	au = m.G0
	b = au - 48
	m.G0 = b
	av = Fn36755(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 10887952
	*J(p.Add(a, v(u(b))+24)) = 236223201607
	*I(p.Add(a, v(u(b))+20)) = 745507
	*I(p.Add(a, v(u(b))+16)) = 246186
	Fn36717(m, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = w
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aT | 2199023255552
	*I(p.Add(a, v(u(b))+12)) = l0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if y != 0 {
		goto f
	}
	z = -1
g:
	*I(p.Add(a, v(u(b))+8)) = z
	k = y
h:
	if k == 0 {
		A = -1
		goto i
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	A = az
i:
	aA = *I(p.Add(a, v(u(b))+8))
	if aA == A {
		goto j
	}
	g = Fn36756(m, b+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = aU | 2199023255552
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if B == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = g
	E = 0
	*I(p.Add(a, v(u(b))+40)) = E
	if C == E {
		goto b
	}
	aC = Fn36718(m, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = aC
k:
	h = b + 40
	Fn36998(m, h, h, 1, 0)
	a = m.M
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aE == C {
		goto b
	}
	e = Fn36718(m, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = b + 16
	af = d(0)
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = aV | 2199023255552
	F = *I(p.Add(a, v(u(c))+8))
	if F == 0 {
		ag = af
		goto l
	}
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ag = a6
l:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = aW | 2199023255552
	G = *I(p.Add(a, v(u(e))+8))
	if G == 0 {
		ah = af
		goto m
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ah = a7
m:
	aX = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aX | 2199023255552
	ai = d(0)
	H = *I(p.Add(a, v(u(c))+8))
	if H == 0 {
		aj = ai
		goto n
	}
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	aj = a8
n:
	aY = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = aY | 2199023255552
	K = *I(p.Add(a, v(u(e))+8))
	if K == 0 {
		ak = ai
		goto o
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	ak = a9
o:
	x = d(0)
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	al = base.F64_sub(ag, ah)
	am = base.F64_sub(aj, ak)
	an = base.F64_sqrt(base.F64_add(base.F64_mul(al, al), base.F64_add(base.F64_mul(am, am), x)))
	*D(p.Add(a, u(f))) = base.F64_add(ba, an)
	aZ = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aZ | 2199023255552
	L = *I(p.Add(a, v(u(c))+8))
	if L == 0 {
		ao = x
		goto p
	}
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	ao = bb
p:
	ap = base.F64_mul(an, d(0.5))
	a0 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = a0 | 2199023255552
	N = *I(p.Add(a, v(u(e))+8))
	if N == 0 {
		aq = x
		goto q
	}
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	aq = bc
q:
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, v(u(f))+8)) = base.F64_add(bd, base.F64_mul(ap, base.F64_add(ao, aq)))
	a1 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = a1 | 2199023255552
	ar = d(0)
	O = *I(p.Add(a, v(u(c))+8))
	if O == 0 {
		as = ar
		goto r
	}
	be = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	as = be
r:
	a2 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = a2 | 2199023255552
	P = *I(p.Add(a, v(u(e))+8))
	if P == 0 {
		at = ar
		goto s
	}
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	at = bf
s:
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, v(u(f))+16)) = base.F64_add(bg, base.F64_mul(ap, base.F64_add(as, at)))
	c = e
	goto k
a:
	return
e:
	ay = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
f:
	z = 0
	goto g
j:
	aI = Fn36721(m, b+16, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto c
	}
	a4 = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = a4 | 2199023255552
	*I(p.Add(a, v(u(b))+20)) = l0
	W = *I(p.Add(a, v(u(l0))+28))
	if W != 0 {
		goto t
	}
	X = -1
u:
	*I(p.Add(a, v(u(b))+16)) = X
	q = W
v:
	if q == 0 {
		Y = -1
		goto w
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	Y = aK
w:
	aL = *I(p.Add(a, v(u(b))+16))
	if aL == Y {
		goto c
	}
	aM = Fn36756(m, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn36722(m, l1, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto c
	}
	r = b + 16
	Z = -1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aa < Z {
		ae = Z
		goto x
	}
	ab = aa + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*J(p.Add(a, v(u(s))+16)) = a5 | 2199023255552
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if ac != 0 {
		goto y
	}
	t = 0
z:
	if ab < t {
		goto A
	}
	ad = t
B:
	ae = ad
x:
	*I(p.Add(a, u(r))) = ae
	aR = *I(p.Add(a, v(u(l0))+28))
	q = aR
	goto v
b:
	l = b + 8
	Q = -1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if R < Q {
		V = Q
		goto C
	}
	S = R + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*J(p.Add(a, v(u(n))+16)) = a3 | 2199023255552
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if T != 0 {
		goto D
	}
	o = 0
E:
	if S < o {
		goto F
	}
	U = o
G:
	V = U
C:
	*I(p.Add(a, u(l))) = V
	aH = *I(p.Add(a, v(u(l0))+28))
	k = aH
	goto h
D:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	o = aG
	goto E
F:
	U = S
	goto G
c:
	m.G0 = b + 48
	return
t:
	X = 0
	goto u
y:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	t = aQ
	goto z
A:
	ad = ab
	goto B
}
func Fn39790(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, c, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, x, aj i
	var y, z, ak, e, al, am, A, C, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, f, az, E, F, k, t, G, H, l, n, g, J i
	var aA, aB, aC, aD, K, L, aE, o, aF, aG, aH, aI, aJ, aK, N, q i
	var O, w, P, Q, aL, h, aM, aN, R, aO, aP, aQ, S, r i
	var aR, aS, aT, T, s, aU, U, V, aV, aW d
	var aX j
	_, _, _, _ = ad, an, av, aI
	W = m.G0
	c = W - 32
	m.G0 = c
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 2 < u(Z) {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ad = Fn40026(m, ab, ac, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	w = *I(p.Add(a, u(l2)))
	if O-w != 48 {
		goto d
	}
	P = O + -24
	Q = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aV
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, u(h))) = aW
	aM = Fn29370(m, h+8, h)
	a = m.M
	if aM == Q {
		R = Q
		goto g
	}
	aN = Fn29440(m, w, P)
	a = m.M
	R = aN
g:
	m.G0 = h + 16
	if R == 0 {
		goto d
	}
	Fn40027(m, l2, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	return
h:
	aP = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = m.G0
	S = 16
	r = aQ - S
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = f
	Fn37542(m, r+12)
	a = m.M
	m.G0 = r + S
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
a:
	return
f:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 2 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = aj + -24
	z = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, u(e))) = aT
	al = Fn29370(m, e+8, e)
	a = m.M
	if al == z {
		A = z
		goto i
	}
	am = Fn29440(m, x, y)
	a = m.M
	A = am
i:
	m.G0 = e + 16
	if A == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+4))
	an = Fn40026(m, C, C+24, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 44, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 2 < u(ar) {
		goto j
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	av = Fn40026(m, at, au, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
j:
	T = base.F64_div(base.F64_abs(aR), d(1000))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = base.F64_mul(T, T)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn37537(m, c+20, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 1))) = b(F)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 1))) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	t = c + 16
	G = c + 15
	H = k + -8
	l = E
k:
	if u(k-l) < 17 {
		goto c
	}
	n = l + 8
	s = d(-1)
	g = k
l:
	if n != H {
		goto m
	}
	aU = *D(p.Add(a, u(c)))
	if base.F64_lt(aU, s) == 0 {
		goto c
	}
	if g == k {
		goto c
	}
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(J)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = aA + J
	Fn37538(m, l, g+8, c, t, G)
	a = m.M
	l = g
	goto k
n:
	aE = *I(p.Add(a, u(f)))
	o = aE
o:
	aF = *I(p.Add(a, v(u(f))+4))
	if o == aF {
		goto p
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	if aG != 1 {
		goto q
	}
	aH = *I(p.Add(a, u(o)))
	aI = Fn32201(m, l2, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
q:
	o = o + 8
	goto o
c:
	goto n
m:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	U = Fn37541(m, G, aB, aC, aD)
	a = m.M
	K = base.F64_lt(s, U)
	if K != 0 {
		goto r
	}
	V = s
s:
	if K != 0 {
		goto t
	}
	L = g
u:
	n = n + 8
	s = V
	g = L
	goto l
r:
	V = U
	goto s
t:
	L = n
	goto u
p:
	aK = m.G0
	N = 16
	q = aK - N
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = f
	Fn37542(m, q+12)
	a = m.M
	m.G0 = q + N
	goto b
	goto a
}
func Fn40029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var B, b, C, f, c, k, l, r, e, E, s, F, n, G, H, K i
	var L, g, h, t, w, x, o, y, N, O, P, z, Q, R, q i
	var A, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	var ad d
	_, _ = O, Q
	B = m.G0
	b = B - 48
	m.G0 = b
	A = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = A
	*J(p.Add(a, v(u(b))+32)) = A
	*I(p.Add(a, v(u(b))+24)) = 10841320
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	Fn37562(m, b+12, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 8
	c = l1
	k = 2
	l = 1
b:
	r = c
d:
	e = r + 24
	if e != l2 {
		goto e
	}
	z = k
f:
	Q = Fn29799(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.G0 = b + 48
	return z
a:
	N = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn29799(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
c:
	return 0
g:
	n = l & 1
	if n != 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, v(u(b))+16))
	Fn40034(m, l0, b+24, c, l8, l9, e, G, H+-24, 0, l3, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, c, e, b+12, n, base.F64_eq(ad, d(0)))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = S
	g = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = T
	h = *I(p.Add(a, v(u(b))+12))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(h+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+g)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+f)), 0, 8))) = V
	t = *I(p.Add(a, v(u(b))+16))
	w = t + -16
	x = t + -8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+g)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+f)), 0, 8))) = X
	o = 0
	if n == o {
		c = e
		k = o
		l = o
		goto b
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+f)), 0, 8))) = Y
	q = 16
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+q)), 0, 8))) = Z
	aa = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+q)), 0, 8))) = aa
	ab = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+f)), 0, 8))) = ab
	y = 0
	c = e
	k = y
	l = y
	goto b
e:
	Fn29814(m, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = Fn40028(m, c, e, l3, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch s + -1 {
	case 0:
		z = s
		goto f
	case 1:
		r = e
		goto d
	default:
	}
	goto g
}
func Fn40048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var B, b, C, f, c, k, l, r, e, E, s, F, n, G, H, K i
	var L, g, h, t, w, x, o, y, N, O, P, z, Q, R, q i
	var A, S, T, U, V, W, X, Y, Z, aa, ab, ac j
	var ad d
	_, _ = O, Q
	B = m.G0
	b = B - 48
	m.G0 = b
	A = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = A
	*J(p.Add(a, v(u(b))+32)) = A
	*I(p.Add(a, v(u(b))+24)) = 10841320
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	Fn37562(m, b+12, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 8
	c = l1
	k = 2
	l = 1
b:
	r = c
d:
	e = r + 24
	if e != l2 {
		goto e
	}
	z = k
f:
	Q = Fn29799(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.G0 = b + 48
	return z
a:
	N = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn29799(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
c:
	return 0
g:
	n = l & 1
	if n != 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, v(u(b))+16))
	Fn40050(m, l0, b+24, c, l8, l9, e, G, H+-24, 0, l3, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, c, e, b+12, n, base.F64_eq(ad, d(0)))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = S
	g = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = T
	h = *I(p.Add(a, v(u(b))+12))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(h+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+g)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+f)), 0, 8))) = V
	t = *I(p.Add(a, v(u(b))+16))
	w = t + -16
	x = t + -8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+g)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+f)), 0, 8))) = X
	o = 0
	if n == o {
		c = e
		k = o
		l = o
		goto b
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+f)), 0, 8))) = Y
	q = 16
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+q)), 0, 8))) = Z
	aa = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+q)), 0, 8))) = aa
	ab = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+f)), 0, 8))) = ab
	y = 0
	c = e
	k = y
	l = y
	goto b
e:
	Fn29814(m, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = Fn40028(m, c, e, l3, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch s + -1 {
	case 0:
		z = s
		goto f
	case 1:
		r = e
		goto d
	default:
	}
	goto g
}
func Fn40060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, c, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, x, aj i
	var y, z, ak, e, al, am, A, C, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, f, az, E, F, k, t, G, H, l, n, g, J i
	var aA, aB, aC, aD, K, L, aE, o, aF, aG, aH, aI, aJ, aK, N, q i
	var O, w, P, Q, aL, h, aM, aN, R, aO, aP, aQ, S, r i
	var aR, aS, aT, T, s, aU, U, V, aV, aW d
	var aX j
	_, _, _, _ = ad, an, av, aI
	W = m.G0
	c = W - 32
	m.G0 = c
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 2 < u(Z) {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ad = Fn40065(m, ab, ac, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	w = *I(p.Add(a, u(l2)))
	if O-w != 48 {
		goto d
	}
	P = O + -24
	Q = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aV
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, u(h))) = aW
	aM = Fn29370(m, h+8, h)
	a = m.M
	if aM == Q {
		R = Q
		goto g
	}
	aN = Fn29440(m, w, P)
	a = m.M
	R = aN
g:
	m.G0 = h + 16
	if R == 0 {
		goto d
	}
	Fn40027(m, l2, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	return
h:
	aP = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = m.G0
	S = 16
	r = aQ - S
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = f
	Fn37542(m, r+12)
	a = m.M
	m.G0 = r + S
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
a:
	return
f:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 2 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = aj + -24
	z = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, u(e))) = aT
	al = Fn29370(m, e+8, e)
	a = m.M
	if al == z {
		A = z
		goto i
	}
	am = Fn29440(m, x, y)
	a = m.M
	A = am
i:
	m.G0 = e + 16
	if A == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+4))
	an = Fn40065(m, C, C+24, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 44, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 2 < u(ar) {
		goto j
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	av = Fn40065(m, at, au, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
j:
	T = base.F64_div(base.F64_abs(aR), d(1000))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = base.F64_mul(T, T)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn37537(m, c+20, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 1))) = b(F)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 1))) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	t = c + 16
	G = c + 15
	H = k + -8
	l = E
k:
	if u(k-l) < 17 {
		goto c
	}
	n = l + 8
	s = d(-1)
	g = k
l:
	if n != H {
		goto m
	}
	aU = *D(p.Add(a, u(c)))
	if base.F64_lt(aU, s) == 0 {
		goto c
	}
	if g == k {
		goto c
	}
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(J)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = aA + J
	Fn37538(m, l, g+8, c, t, G)
	a = m.M
	l = g
	goto k
n:
	aE = *I(p.Add(a, u(f)))
	o = aE
o:
	aF = *I(p.Add(a, v(u(f))+4))
	if o == aF {
		goto p
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	if aG != 1 {
		goto q
	}
	aH = *I(p.Add(a, u(o)))
	aI = Fn32201(m, l2, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
q:
	o = o + 8
	goto o
c:
	goto n
m:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	U = Fn37541(m, G, aB, aC, aD)
	a = m.M
	K = base.F64_lt(s, U)
	if K != 0 {
		goto r
	}
	V = s
s:
	if K != 0 {
		goto t
	}
	L = g
u:
	n = n + 8
	s = V
	g = L
	goto l
r:
	V = U
	goto s
t:
	L = n
	goto u
p:
	aK = m.G0
	N = 16
	q = aK - N
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = f
	Fn37542(m, q+12)
	a = m.M
	m.G0 = q + N
	goto b
	goto a
}
func Fn40411(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var L, c, f, g, N, O, l, n, h, P, o, Q, q, R, r, S i
	var s, T, t, w, U, x, e, y, z, A, C, V, E, k, W, X i
	var Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, F, ai, aj, G d
	var ak, al, H, am, an, K, ao, ap, aq j
	_, _ = Z, ab
	L = m.G0
	c = L - 144
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		goto b
	}
	if f+24 != g {
		goto b
	}
	ad = Fn40387(m, f, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	G = ad
e:
	m.G0 = c + 144
	return G
b:
	Fn34223(m, c+8, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(n)
	*I(p.Add(a, v(u(c))+40)) = n
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = l
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ak
	al = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = al
	H = 0
	*J(p.Add(a, v(u(c))+24)) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = H
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+80)) = an
	h = Fn40885(m, c+104, f, g, c+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(c))+96)) = K
	*J(p.Add(a, v(u(c))+88)) = K
	*I(p.Add(a, v(u(c))+80)) = 10841392
	o = 1
f:
	Q = Fn34202(m, c+64, c+32)
	a = m.M
	if Q^1 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+60)) = 1
	q = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+52)) = q
	R = i(*B(p.Add(a, v(u(c))+76)))
	if R != 0 {
		goto g
	}
	r = 24
h:
	*I(p.Add(a, v(u(c))+56)) = q + r
	Fn40886(m, h, c+52, c+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+52)) = s
	T = i(*B(p.Add(a, v(u(c))+76)))
	if T != 0 {
		goto i
	}
	t = 24
j:
	*I(p.Add(a, v(u(c))+56)) = s + t
	w = c + 52
	U = m.G0
	x = 64
	e = U - x
	m.G0 = e
	y = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = y
	*I(p.Add(a, v(u(e))+16)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*D(p.Add(a, v(u(e))+24)) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	*D(p.Add(a, v(u(e))+32)) = af
	A = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = ag
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = ah
	C = 8
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l2+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+C)), 0, 8))) = ao
	ap = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(e))) = ap
	F = Fn40730(m, e, c+80, e+16, e+40)
	a = m.M
	m.G0 = e + x
	ai = *D(p.Add(a, v(u(c))+24))
	if (o|base.F64_lt(F, ai))&1 == 0 {
		goto k
	}
	*D(p.Add(a, v(u(c))+24)) = F
	V = m.G0
	E = 16
	k = V - E
	m.G0 = k
	W = Fn29441(m, c+24, c+136, k+15)
	a = m.M
	m.G0 = k + E
	if W != 0 {
		goto c
	}
k:
	Fn34189(m, c+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	o = 0
	goto f
a:
	return d(0)
c:
	ab = Fn40888(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aj = *D(p.Add(a, v(u(c))+24))
	G = aj
	goto e
d:
	Y = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn40888(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
g:
	r = 0
	goto h
i:
	t = 0
	goto j
}
func Fn41618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, q, E, c, F, G, g, r, H, s, K, L, N, O, e i
	var P, Q, R, S, t, h, T, U, V, W, X, Y, Z, k, l, aa i
	var f, ab, ac, w, ad, ae, af, ag, ah, x, ai, n, o, aj, y, z i
	var A, ak, al, am j
	var an, ao d
	_, _ = X, ag
	C = m.G0
	b = C - 96
	m.G0 = b
	q = l0 + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = E
e:
	if c == q {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if G != -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 10843676
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = g
	A = 0
	*J(p.Add(a, v(u(b))+60)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = g
	*J(p.Add(a, v(u(b))+80)) = A
	*I(p.Add(a, v(u(b))+76)) = 10843264
	*I(p.Add(a, v(u(b))+56)) = 10843180
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+72)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = r
	H = i(*B(p.Add(a, v(u(c))+72)))
	s = 16
	z = 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = K
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ak
	Fn41644(m, b+52, l1, l2, l3, b+s, H, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	O = *I(p.Add(a, v(u(c))+96))
	e = O
g:
	if e != N {
		goto h
	}
	P = Fn31099(m, b+52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u(P) < 4 {
		goto c
	}
	an = Fn29399(m, b+52, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+40)) = an
	*J(p.Add(a, v(u(b))+32)) = 0
	S = m.G0
	t = 16
	h = S - t
	m.G0 = h
	T = Fn29441(m, b+40, b+32, h+15)
	a = m.M
	m.G0 = h + t
	ao = *D(p.Add(a, v(u(b))+40))
	if T|(base.F64_gt(ao, d(0))^1) != 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, l4, b+52)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = Fn30680(m, b+52)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, v(u(c))+4))
	if x == 0 {
		goto i
	}
	ai = Fn31424(m, x)
	a = m.M
	y = ai
j:
	c = y
	goto e
a:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn30680(m, b+52)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto k
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
k:
	return 0
f:
	m.G0 = b + 96
	return l4
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = l0 + 4
	l = Fn31912(m, l0, e, Z, k)
	a = m.M
	if l == k {
		goto l
	}
	aa = Fn31465(m, e, l+16)
	a = m.M
	if aa == 0 {
		f = l
		goto m
	}
l:
	f = k
m:
	if f == q {
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if ab != 0 {
		goto d
	}
	ac = i(*B(p.Add(a, v(u(f))+72)))
	w = 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = ad
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = al
	Fn41644(m, b+52, l1, l2, l3, b, ac, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	e = e + 12
	goto g
i:
	n = c
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aj {
		n = o
		goto n
	}
	y = o
	goto j
}
func Fn41637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, g, r, K, L, N, s, t, O, k, w, x, y, c, P i
	var Q, h, l, z, A, R, S, T, U, V, W, n, o, X, B, d i
	var e, f, Y, Z, aa, ab, q, C, ac, ad, ae, D, af, E, ag, F i
	var G, H i
	var ah, ai j
	_, _, _, _, _ = T, aa, ad, af, ag
	J = m.G0
	b = J - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(r) <= u(g) {
		goto b
	}
	K = Fn30455(m, g, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	G = K + 44
	*I(p.Add(a, v(u(l0))+4)) = G
	H = G
d:
	*I(p.Add(a, v(u(l0))+4)) = H
	m.G0 = b + 32
	return
b:
	s = *I(p.Add(a, u(l0)))
	t = g - s
	O = base.I32_div_s(t, i(44))
	k = O + 1
	if 97612894 <= u(k) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	w = base.I32_div_s(r-s, i(44))
	x = w << 1
	if u(k) < u(x) {
		goto f
	}
	y = k
g:
	if u(w) < 48806446 {
		goto h
	}
	c = 97612893
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	*I(p.Add(a, v(u(b))+12)) = h
	l = h + t
	*I(p.Add(a, v(u(b))+20)) = l
	z = h + c*44
	*I(p.Add(a, v(u(b))+24)) = z
	*I(p.Add(a, v(u(b))+16)) = l
	A = Fn30455(m, l, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto l
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	X = base.I32_div_s(n-o, i(-44))
	B = A + X*44
	d = o
	e = B
m:
	if d != n {
		goto n
	}
	f = o
o:
	if f == n {
		goto p
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = f + 44
	goto o
c:
	N = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
a:
	return
q:
	Fn9770(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn41639(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 97612894 <= u(c) {
		goto q
	}
	P = Fn9012(m, c*44)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
	goto k
f:
	y = x
	goto g
h:
	c = y
	goto i
l:
	S = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn41638(m, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10843676
	D = 4
	af = Fn31907(m, e+D, d+D)
	a = m.M
	E = 28
	ag = Fn34778(m, e+E, d+E)
	a = m.M
	F = 44
	d = d + F
	e = e + F
	goto m
p:
	q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = B
	C = A + 44
	*I(p.Add(a, v(u(l0))+4)) = C
	ac = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = z
	*I(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, v(u(b))+20)) = q
	*I(p.Add(a, v(u(b))+24)) = ac
	*I(p.Add(a, v(u(b))+12)) = q
	ad = Fn41638(m, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = C
	goto d
}
func Fn41707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, q, E, c, F, G, g, r, H, s, K, L, N, O, e i
	var P, Q, R, S, t, h, T, U, V, W, X, Y, Z, k, l, aa i
	var f, ab, ac, w, ad, ae, af, ag, ah, x, ai, n, o, aj, y, z i
	var A, ak, al, am j
	var an, ao d
	_, _ = X, ag
	C = m.G0
	b = C - 96
	m.G0 = b
	q = l0 + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = E
e:
	if c == q {
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if G != -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 10843832
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = g
	A = 0
	*J(p.Add(a, v(u(b))+60)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = g
	*J(p.Add(a, v(u(b))+80)) = A
	*I(p.Add(a, v(u(b))+76)) = 10843528
	*I(p.Add(a, v(u(b))+56)) = 10843444
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+72)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = r
	H = i(*B(p.Add(a, v(u(c))+72)))
	s = 16
	z = 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = K
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ak
	Fn41733(m, b+52, l1, l2, l3, b+s, H, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	O = *I(p.Add(a, v(u(c))+96))
	e = O
g:
	if e != N {
		goto h
	}
	P = Fn33130(m, b+52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u(P) < 4 {
		goto c
	}
	an = Fn33131(m, b+52, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+40)) = an
	*J(p.Add(a, v(u(b))+32)) = 0
	S = m.G0
	t = 16
	h = S - t
	m.G0 = h
	T = Fn29441(m, b+40, b+32, h+15)
	a = m.M
	m.G0 = h + t
	ao = *D(p.Add(a, v(u(b))+40))
	if T|(base.F64_gt(ao, d(0))^1) != 0 {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, l4, b+52)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = Fn30684(m, b+52)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, v(u(c))+4))
	if x == 0 {
		goto i
	}
	ai = Fn31424(m, x)
	a = m.M
	y = ai
j:
	c = y
	goto e
a:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn30684(m, b+52)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto k
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
k:
	return 0
f:
	m.G0 = b + 96
	return l4
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = l0 + 4
	l = Fn33873(m, l0, e, Z, k)
	a = m.M
	if l == k {
		goto l
	}
	aa = Fn31465(m, e, l+16)
	a = m.M
	if aa == 0 {
		f = l
		goto m
	}
l:
	f = k
m:
	if f == q {
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	if ab != 0 {
		goto d
	}
	ac = i(*B(p.Add(a, v(u(f))+72)))
	w = 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = ad
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = al
	Fn41733(m, b+52, l1, l2, l3, b, ac, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	e = e + 12
	goto g
i:
	n = c
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != aj {
		n = o
		goto n
	}
	y = o
	goto j
}
func Fn41726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, g, r, K, L, N, s, t, O, k, w, x, y, c, P i
	var Q, h, l, z, A, R, S, T, U, V, W, n, o, X, B, d i
	var e, f, Y, Z, aa, ab, q, C, ac, ad, ae, D, af, E, ag, F i
	var G, H i
	var ah, ai j
	_, _, _, _, _ = T, aa, ad, af, ag
	J = m.G0
	b = J - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(r) <= u(g) {
		goto b
	}
	K = Fn30508(m, g, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	G = K + 44
	*I(p.Add(a, v(u(l0))+4)) = G
	H = G
d:
	*I(p.Add(a, v(u(l0))+4)) = H
	m.G0 = b + 32
	return
b:
	s = *I(p.Add(a, u(l0)))
	t = g - s
	O = base.I32_div_s(t, i(44))
	k = O + 1
	if 97612894 <= u(k) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	w = base.I32_div_s(r-s, i(44))
	x = w << 1
	if u(k) < u(x) {
		goto f
	}
	y = k
g:
	if u(w) < 48806446 {
		goto h
	}
	c = 97612893
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	*I(p.Add(a, v(u(b))+12)) = h
	l = h + t
	*I(p.Add(a, v(u(b))+20)) = l
	z = h + c*44
	*I(p.Add(a, v(u(b))+24)) = z
	*I(p.Add(a, v(u(b))+16)) = l
	A = Fn30508(m, l, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto l
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	X = base.I32_div_s(n-o, i(-44))
	B = A + X*44
	d = o
	e = B
m:
	if d != n {
		goto n
	}
	f = o
o:
	if f == n {
		goto p
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = f + 44
	goto o
c:
	N = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
a:
	return
q:
	Fn9770(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn41728(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 97612894 <= u(c) {
		goto q
	}
	P = Fn9012(m, c*44)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
	goto k
f:
	y = x
	goto g
h:
	c = y
	goto i
l:
	S = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn41727(m, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10843832
	D = 4
	af = Fn33868(m, e+D, d+D)
	a = m.M
	E = 28
	ag = Fn34793(m, e+E, d+E)
	a = m.M
	F = 44
	d = d + F
	e = e + F
	goto m
p:
	q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = B
	C = A + 44
	*I(p.Add(a, v(u(l0))+4)) = C
	ac = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = z
	*I(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, v(u(b))+20)) = q
	*I(p.Add(a, v(u(b))+24)) = ac
	*I(p.Add(a, v(u(b))+12)) = q
	ad = Fn41727(m, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = C
	goto d
}
func Fn42262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, l, s, e, t, c, w, n, x, y, f, z, g, A, B i
	var C, E, F, G, H, K, L, N, O, P, Q, R, T, U, V, W i
	var X, h, Y, Z, aa, ab, ac, k, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq j
	var ar, as, at, o, au, q d
	_, _, _, _, _ = ab, ac, ag, ah, aj
	r = m.G0
	b = r - 32
	m.G0 = b
	l = Fn9012(m, 328)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	e = Fn41958(m, l, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10919300
	c = Fn9646(m, b+16, 298090)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = e + 304
	x = Fn41895(m, l1, c, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto f
	}
	f = Fn9646(m, b, 304303)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = e + 296
	A = Fn41895(m, l1, f, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < R {
		goto h
	}
	T = *I(p.Add(a, u(f)))
	U = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
h:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < V {
		goto i
	}
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
i:
	if A == 0 {
		goto d
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if base.F64_le(ar, d(0)) != 0 {
		goto j
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(as, d(0)) == 0 {
		goto k
	}
j:
	h = Fn41819(m, b+16, -39)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 390842024119
	*I(p.Add(a, v(u(b))+4)) = 564049
	*I(p.Add(a, u(b))) = 242063
	Fn41820(m, h, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto l
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 24, 8))) = 0
	at = *D(p.Add(a, u(g)))
	o = base.F64_add(at, d(1))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	q = base.F64_sqrt(base.F64_div(o, au))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = q
	*D(p.Add(a, v(u(g))+16)) = base.F64_div(q, o)
	*I(p.Add(a, u(e))) = 10918824
	m.G0 = b + 32
	return e
c:
	ak = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, l, 328)
	a = m.M
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
e:
	return 0
a:
	ai = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	aj = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto c
d:
	k = Fn41819(m, b+16, -39)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 373662154937
	*I(p.Add(a, v(u(b))+4)) = 564049
	*I(p.Add(a, u(b))) = 242063
	Fn41820(m, k, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto n
	}
	goto m
f:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < O {
		goto o
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
o:
	goto d
b:
	H = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto p
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
g:
	C = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < E {
		goto q
	}
	F = *I(p.Add(a, u(f)))
	G = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
l:
	aa = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10891920
	ab = Fn8971(m, h+8)
	a = m.M
	ac = Fn8959(m, h)
	a = m.M
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
n:
	af = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891920
	ag = Fn8971(m, k+8)
	a = m.M
	ah = Fn8959(m, k)
	a = m.M
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
}
func Fn42605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, g, O, ac, n, G, ad, ae, o, H, af, ag, q, K, ah, t i
	var ai, aj, ak, al, am, an, r, L, ao, ap i
	var c, s, aq, w, x, ar, as, at, au, e, av, y, z, aw, ax, ay d
	var az, f, aA, A, C, aB, aC, aD, aE, b, aF, aG, aH, P, Q, R d
	var k, aI, aJ, aK, S, l, aL, E, F, aM, aN, aO, aP, h, aQ, aR d
	var aS, aT, T, aU, N, U, V, W, X, Y, aV, Z, aW, aa d
	var aX j
	_, _ = al, am
	ab = m.G0
	g = ab - 32
	m.G0 = g
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ac = m.G0
	n = ac - 16
	m.G0 = n
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto i
	}
	if u(G) < 1044816030 {
		e = d(1)
		goto a
	}
	aq = Fn11982(m, s, d(0))
	a = m.M
	e = aq
a:
	m.G0 = n + 16
	ae = m.G0
	o = ae - 16
	m.G0 = o
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto j
	}
	if u(H) < 1044816030 {
		f = d(1)
		goto b
	}
	av = Fn11982(m, c, d(0))
	a = m.M
	f = av
b:
	m.G0 = o + 16
	ag = m.G0
	q = ag - 16
	m.G0 = q
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto k
	}
	if u(K) < 1045430272 {
		b = c
		goto c
	}
	aA = Fn11985(m, c, d(0), 0)
	a = m.M
	b = aA
c:
	m.G0 = q + 16
	switch O {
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
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	k = aF
e:
	aI = *D(p.Add(a, v(u(l0))+32))
	if base.F64_lt(k, aI) == 0 {
		goto p
	}
	t = Fn41819(m, g+16, -20)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 412316860536
	*I(p.Add(a, v(u(g))+4)) = 581775
	*I(p.Add(a, u(g))) = 243558
	Fn41820(m, t, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if !(u(G) < 2146435072) {
		e = base.F64_sub(s, s)
		goto a
	}
	ad = Fn11984(m, s, n)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	x = *D(p.Add(a, u(n)))
	switch ad & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	ar = Fn11982(m, x, w)
	a = m.M
	e = ar
	goto a
t:
	au = Fn11985(m, x, w, 1)
	a = m.M
	e = au
	goto a
s:
	at = Fn11982(m, x, w)
	a = m.M
	e = base.F64_neg(at)
	goto a
r:
	as = Fn11985(m, x, w, 1)
	a = m.M
	e = base.F64_neg(as)
	goto a
j:
	if !(u(H) < 2146435072) {
		f = base.F64_sub(c, c)
		goto b
	}
	af = Fn11984(m, c, o)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	z = *D(p.Add(a, u(o)))
	switch af & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aw = Fn11982(m, z, y)
	a = m.M
	f = aw
	goto b
w:
	az = Fn11985(m, z, y, 1)
	a = m.M
	f = az
	goto b
v:
	ay = Fn11982(m, z, y)
	a = m.M
	f = base.F64_neg(ay)
	goto b
u:
	ax = Fn11985(m, z, y, 1)
	a = m.M
	f = base.F64_neg(ax)
	goto b
k:
	if !(u(K) < 2146435072) {
		b = base.F64_sub(c, c)
		goto c
	}
	ah = Fn11984(m, c, q)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	C = *D(p.Add(a, u(q)))
	switch ah & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aB = Fn11985(m, C, A, 1)
	a = m.M
	b = aB
	goto c
z:
	aE = Fn11982(m, C, A)
	a = m.M
	b = base.F64_neg(aE)
	goto c
y:
	aD = Fn11985(m, C, A, 1)
	a = m.M
	b = base.F64_neg(aD)
	goto c
x:
	aC = Fn11982(m, C, A)
	a = m.M
	b = aC
	goto c
l:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	k = b
	goto e
m:
	R = base.F64_neg(b)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = R
	k = R
	goto e
n:
	Q = base.F64_mul(f, e)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = Q
	k = Q
	goto e
o:
	aG = *D(p.Add(a, v(u(l0))+8))
	aH = *D(p.Add(a, v(u(l0))+16))
	P = base.F64_add(base.F64_mul(aG, b), base.F64_mul(e, base.F64_mul(f, aH)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = P
	k = P
	goto e
p:
	aJ = *D(p.Add(a, v(u(l0))+40))
	aK = *D(p.Add(a, v(u(l0))+24))
	S = base.F64_div(aJ, base.F64_sub(aK, k))
	*D(p.Add(a, u(l4))) = S
	l = *D(p.Add(a, u(l1)))
	an = m.G0
	r = an - 16
	m.G0 = r
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto A
	}
	if u(L) < 1045430272 {
		h = l
		goto d
	}
	aL = Fn11985(m, l, d(0), 0)
	a = m.M
	h = aL
d:
	m.G0 = r + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(base.F64_mul(f, S), h)
	switch O {
	case 0:
		goto B
	case 1:
		T = e
		goto h
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
E:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))))
	if ap != 1 {
		goto F
	}
	U = *D(p.Add(a, u(l3)))
	V = *D(p.Add(a, v(u(l0))+64))
	W = *D(p.Add(a, u(l4)))
	X = *D(p.Add(a, v(u(l0))+72))
	Y = *D(p.Add(a, v(u(l0))+88))
	aV = *D(p.Add(a, v(u(l0))+80))
	Z = base.F64_add(base.F64_mul(W, V), base.F64_mul(U, X))
	aW = *D(p.Add(a, v(u(l0))+56))
	aa = base.F64_div(d(1), base.F64_add(base.F64_mul(base.F64_mul(aV, Z), aW), Y))
	*D(p.Add(a, u(l3))) = base.F64_mul(base.F64_mul(base.F64_sub(base.F64_mul(U, V), base.F64_mul(W, X)), Y), aa)
	*D(p.Add(a, u(l4))) = base.F64_mul(Z, aa)
F:
	m.G0 = g + 32
	return
g:
	return
q:
	ak = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 10891920
	al = Fn8971(m, t+8)
	a = m.M
	am = Fn8959(m, t)
	a = m.M
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto g
A:
	if !(u(L) < 2146435072) {
		h = base.F64_sub(l, l)
		goto d
	}
	ao = Fn11984(m, l, r)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	F = *D(p.Add(a, u(r)))
	switch ao & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	aM = Fn11985(m, F, E, 1)
	a = m.M
	h = aM
	goto d
I:
	aP = Fn11982(m, F, E)
	a = m.M
	h = base.F64_neg(aP)
	goto d
H:
	aO = Fn11985(m, F, E, 1)
	a = m.M
	h = base.F64_neg(aO)
	goto d
G:
	aN = Fn11982(m, F, E)
	a = m.M
	h = aN
	goto d
f:
	*D(p.Add(a, u(l4))) = N
	goto E
h:
	aU = *D(p.Add(a, u(l4)))
	N = base.F64_mul(aU, base.F64_mul(f, T))
	goto f
B:
	T = base.F64_neg(e)
	goto h
C:
	aT = *D(p.Add(a, u(l4)))
	N = base.F64_mul(b, aT)
	goto f
D:
	aQ = *D(p.Add(a, u(l4)))
	aR = *D(p.Add(a, v(u(l0))+16))
	aS = *D(p.Add(a, v(u(l0))+8))
	N = base.F64_mul(aQ, base.F64_sub(base.F64_mul(aR, b), base.F64_mul(base.F64_mul(f, aS), e)))
	goto f
}
func Fn42974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, U, V, W, w, x, X, Y, Z, aa, f, b, ab, y, z, ac d
	var ad, ae, af, g, ag, A, B, ah, ai, aj, ak, h, O, P, Q, R d
	var c, al, am, C, E, an, ao, ap, aq, l, ar, as, at, F, G, au d
	var av, aw, ax, n, ay d
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, o, H, aR, S, T, aS, q, I, aT, aU, r, K, aV, aW i
	var s, L, aX, aY, t, N, aZ i
	_ = aP
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	az = base.AtomicLoad32_8u(m, i(0), i(18376416))
	if az&1 != 0 {
		goto g
	}
	aA = Fn8947(m, 18376416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376408, 8))) = 4614256656552045848
	Fn8949(m, 18376416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	aD = base.AtomicLoad32_8u(m, i(0), i(18376432))
	if aD&1 != 0 {
		goto h
	}
	aE = Fn8947(m, 18376432)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376424, 8))) = 4609753056924675352
	Fn8949(m, 18376432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
h:
	aH = base.AtomicLoad32_8u(m, i(0), i(18376448))
	if aH&1 != 0 {
		goto i
	}
	aI = Fn8947(m, 18376448)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376440, 8))) = 4605249457297304856
	Fn8949(m, 18376448)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
i:
	aL = base.AtomicLoad32_8u(m, i(0), i(18376464))
	if aL&1 != 0 {
		goto j
	}
	aM = Fn8947(m, 18376464)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376456, 8))) = 4603909380684499075
	Fn8949(m, 18376464)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	aP = 0
	U = *D(p.Add(a, base.MemoryEA(m, 0, 18376456, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(e, U)
	V = *D(p.Add(a, k[38]))
	aQ = m.G0
	o = aQ - 16
	m.G0 = o
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto k
	}
	if u(H) < 1045430272 {
		f = e
		goto b
	}
	W = Fn11985(m, e, d(0), 0)
	a = m.M
	f = W
b:
	m.G0 = o + 16
	S = -11
	b = base.F64_mul(e, d(1.8))
l:
	T = S + 1
	if T == 0 {
		goto m
	}
	aS = m.G0
	q = aS - 16
	m.G0 = q
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto n
	}
	if u(I) < 1044816030 {
		g = d(1)
		goto c
	}
	ab = Fn11982(m, b, d(0))
	a = m.M
	g = ab
c:
	m.G0 = q + 16
	aU = m.G0
	r = aU - 16
	m.G0 = r
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto o
	}
	if u(K) < 1045430272 {
		h = b
		goto d
	}
	ag = Fn11985(m, b, d(0), 0)
	a = m.M
	h = ag
d:
	m.G0 = r + 16
	O = base.F64_div(base.F64_sub(base.F64_add(b, h), base.F64_mul(V, f)), base.F64_add(g, d(1)))
	P = base.F64_sub(b, O)
	if base.F64_lt(base.F64_abs(O), d(1e-07)) == 0 {
		S = T
		b = P
		goto l
	}
	c = base.F64_mul(P, d(0.5))
p:
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	aW = m.G0
	s = aW - 16
	m.G0 = s
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto q
	}
	if u(L) < 1044816030 {
		l = d(1)
		goto e
	}
	am = Fn11982(m, c, d(0))
	a = m.M
	l = am
e:
	m.G0 = s + 16
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(ar, d(0.5)), base.F64_add(l, al))
	as = *D(p.Add(a, u(l5)))
	aY = m.G0
	t = aY - 16
	m.G0 = t
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto r
	}
	if u(N) < 1045430272 {
		n = c
		goto f
	}
	at = Fn11985(m, c, d(0), 0)
	a = m.M
	n = at
f:
	m.G0 = t + 16
	ay = *D(p.Add(a, k[39]))
	*D(p.Add(a, u(l5))) = base.F64_mul(ay, base.F64_add(n, as))
	return
a:
	return
k:
	if !(u(H) < 2146435072) {
		f = base.F64_sub(e, e)
		goto b
	}
	aR = Fn11984(m, e, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch aR & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	X = Fn11985(m, x, w, 1)
	a = m.M
	f = X
	goto b
u:
	aa = Fn11982(m, x, w)
	a = m.M
	f = base.F64_neg(aa)
	goto b
t:
	Z = Fn11985(m, x, w, 1)
	a = m.M
	f = base.F64_neg(Z)
	goto b
s:
	Y = Fn11982(m, x, w)
	a = m.M
	f = Y
	goto b
m:
	Q = *D(p.Add(a, k[40]))
	if base.F64_lt(b, d(0)) != 0 {
		goto v
	}
	R = Q
w:
	c = R
	goto p
n:
	if !(u(I) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	aT = Fn11984(m, b, q)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(a, u(q)))
	switch aT & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	ac = Fn11982(m, z, y)
	a = m.M
	g = ac
	goto c
z:
	af = Fn11985(m, z, y, 1)
	a = m.M
	g = af
	goto c
y:
	ae = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(ae)
	goto c
x:
	ad = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(ad)
	goto c
o:
	if !(u(K) < 2146435072) {
		h = base.F64_sub(b, b)
		goto d
	}
	aV = Fn11984(m, b, r)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	B = *D(p.Add(a, u(r)))
	switch aV & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	ah = Fn11985(m, B, A, 1)
	a = m.M
	h = ah
	goto d
C:
	ak = Fn11982(m, B, A)
	a = m.M
	h = base.F64_neg(ak)
	goto d
B:
	aj = Fn11985(m, B, A, 1)
	a = m.M
	h = base.F64_neg(aj)
	goto d
A:
	ai = Fn11982(m, B, A)
	a = m.M
	h = ai
	goto d
v:
	R = base.F64_neg(Q)
	goto w
q:
	if !(u(L) < 2146435072) {
		l = base.F64_sub(c, c)
		goto e
	}
	aX = Fn11984(m, c, s)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	E = *D(p.Add(a, u(s)))
	switch aX & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	an = Fn11982(m, E, C)
	a = m.M
	l = an
	goto e
F:
	aq = Fn11985(m, E, C, 1)
	a = m.M
	l = aq
	goto e
E:
	ap = Fn11982(m, E, C)
	a = m.M
	l = base.F64_neg(ap)
	goto e
D:
	ao = Fn11985(m, E, C, 1)
	a = m.M
	l = base.F64_neg(ao)
	goto e
r:
	if !(u(N) < 2146435072) {
		n = base.F64_sub(c, c)
		goto f
	}
	aZ = Fn11984(m, c, t)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	G = *D(p.Add(a, u(t)))
	switch aZ & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	au = Fn11985(m, G, F, 1)
	a = m.M
	n = au
	goto f
I:
	ax = Fn11982(m, G, F)
	a = m.M
	n = base.F64_neg(ax)
	goto f
H:
	aw = Fn11985(m, G, F, 1)
	a = m.M
	n = base.F64_neg(aw)
	goto f
G:
	av = Fn11982(m, G, F)
	a = m.M
	n = av
	goto f
}
func Fn44807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, c, e, t, n, d, o, q, S, T, w, U, f, W, X, Y i
	var r, x, y, z, A, Z, C, D, aa, E, h, F, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, G, ar, as, H i
	var at, au, K, av, aw, L, ax, N, s, ay, az, g, aA, l, aB, aC i
	var O i
	var P, aD, aE, aF, aG, aH, aI, Q j
	R = m.G0
	c = R - 48
	m.G0 = c
	if l1 != 0 {
		goto b
	}
	O = 0
c:
	m.G0 = c + 48
	return O
b:
	e = l0 + 512
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = l0 + 516
	if t == n {
		goto d
	}
	d = t
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = *I(p.Add(a, u(d)))
	if q == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = o
f:
	if o == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = q
g:
	*J(p.Add(a, u(d))) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, S)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9058(m, T)
	a = m.M
	Fn9018(m, d, 16)
	a = m.M
	w = *I(p.Add(a, u(e)))
	if w != n {
		d = w
		goto e
	}
d:
	*I(p.Add(a, u(e))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = e
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = U
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == W {
		N = 0
		goto i
	}
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	r = 2
	x = X + Y<<(uint(r)%32)
	y = f + 1
	z = 6
	A = 67108860
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(y)>>(uint(z)%32))&A)), 0, 4)))
	C = 255
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Z+y&C<<(uint(r)%32))), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(f)>>(uint(z)%32))&A)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aa+f&C<<(uint(r)%32))), 0, 4)))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(h)
	*I(p.Add(a, v(u(c))+40)) = h
	F = 15060140
	*I(p.Add(a, v(u(c))+36)) = F
	P = 0
	*J(p.Add(a, v(u(c))+28)) = P
	*B(p.Add(a, v(u(c))+24)) = b(h)
	*I(p.Add(a, v(u(c))+20)) = h
	*I(p.Add(a, v(u(c))+16)) = F
	*J(p.Add(a, v(u(c))+8)) = P
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 144, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, E, c+28)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9694(m, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 144, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, D, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9694(m, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn44779(m, c, e, af, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	au = i(*B(p.Add(a, v(u(c))+24)))
	if au != 1 {
		goto j
	}
	K = 0
	*I(p.Add(a, v(u(c))+20)) = K
	*B(p.Add(a, v(u(c))+24)) = b(K)
	av = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, av)
	a = m.M
j:
	aw = i(*B(p.Add(a, v(u(c))+44)))
	if aw != 1 {
		goto k
	}
	L = 0
	*I(p.Add(a, v(u(c))+40)) = L
	*B(p.Add(a, v(u(c))+44)) = b(L)
	ax = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ax)
	a = m.M
k:
	if an == 0 {
		f = f + 2
		goto h
	}
	N = 1
i:
	s = l0 + 152
	aE = 0
	ay = m.G0
	az = 16
	g = ay - az
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(16), 8))), v(aE))
	aA = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aA+384)), 0, 4)))
	if l != 0 {
		goto l
	}
m:
	aB = Fn9091(m, g, 0)
	a = m.M
	if aB != 0 {
		goto m
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	Q = aF*1000000 + aG
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = Q
	m.G0 = g + 16
	O = N
	goto c
a:
	ap = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aq != 1 {
		goto o
	}
	G = 0
	*I(p.Add(a, v(u(c))+20)) = G
	*B(p.Add(a, v(u(c))+24)) = b(G)
	ar = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ar)
	a = m.M
o:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if as != 1 {
		goto p
	}
	H = 0
	*I(p.Add(a, v(u(c))+40)) = H
	*B(p.Add(a, v(u(c))+44)) = b(H)
	at = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, at)
	a = m.M
p:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
l:
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6326, 1))) = b(aC)
	aH = *J(p.Add(a, v(u(l))+v(k[41])))
	aI = *J(p.Add(a, v(u(l))+v(k[42])))
	Q = aH*1000000 + aI
	goto n
}
func Fn45760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, f, d, F, G, ah, q, ai, n, K, r, L, aj, s, N, t i
	var ak, al, e, am, O, an, ao, P, Q, R, w, o, x, c, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, S, y i
	var g, T, z, aF, aG, aH, V, aI, aJ, A, C, W, X, Y, aK, Z i
	var D, l, aa, ab, ac, E, ad, ae, af j
	_, _, _, _, _, _ = ao, ax, aA, aE, aJ, aK
	ag = m.G0
	f = ag - 48
	m.G0 = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1492, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6320, 8)))
	F = 16
	G = f + F
	ah = m.G0
	q = ah - F
	m.G0 = q
	if -1 < D {
		l = D
		n = G
		goto d
	}
	ai = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ai)
	l = 0 - D
	n = f + 17
d:
	K = Fn65655(m, q+15, l)
	a = m.M
	r = n + K
	if K&1 != 0 {
		goto e
	}
	s = r
	ac = l
f:
	if u(s) <= u(n) {
		goto g
	}
	N = s
	E = ac
h:
	t = N + -2
	ad = 100
	ae = base.I64_div_u_s(E, ad)
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(E-ae*ad)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(ak)
	if u(n) < u(t) {
		N = t
		E = ae
		goto h
	}
g:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(al)
	m.G0 = q + 16
	Z = l1 + i(k[43])
	e = l1 + 8320
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if am&15 != 0 {
		goto i
	}
	O = 0
	an = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(O), base.Ui32(i(10))))
	if an == O {
		goto j
	}
i:
	ao = Fn9547(m, e, 0)
	a = m.M
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8300, 4)))
	if P != 0 {
		goto k
	}
	Y = 0
l:
	aK = Fn9550(m, e)
	a = m.M
	if l2 != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12972, 4))) = 0
m:
	m.G0 = f + 48
	return Y
e:
	L = r + -1
	aa = 10
	ab = base.I64_div_u_s(l, aa)
	aj = base.I32_wrap_i64(l-ab*aa) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aj)
	s = L
	ac = ab
	goto f
k:
	Q = l1 + 8348
	R = 0
	w = P
	o = R
	x = R
n:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if l2 == 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ap != l2 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 0 < aq {
		A = o
		C = x
		goto o
	}
a:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ar < 1 {
		goto b
	}
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(6288), 4)))))
	if as != 0 {
		goto b
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = af
	at = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = af
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	m.T0[av].(func(*base.Module, i, i, i, i, i, i, i, i))(m, d, Q, e, 14769188, f, 333180, 516154, 153)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
p:
	ax = Fn9520(m, Q, e, 0)
	a = m.M
	ay = *I(p.Add(a, v(u(c))+12))
	if ay == 0 {
		goto q
	}
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(6288), 4)))))
	if az == 0 {
		goto p
	}
q:
	*I(p.Add(a, v(u(c))+8)) = at
	aA = Fn9550(m, e)
	a = m.M
	aB = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	m.T0[aC].(func(*base.Module, i, i, i, i, i))(m, d, f, 333180, 516154, 164)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	S = o + 1
r:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if y == 0 {
		goto s
	}
	g = y
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = d
	T = *I(p.Add(a, v(u(g))+8))
	if T != 0 {
		g = T
		goto t
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if z == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = g
u:
	*I(p.Add(a, v(u(d))+52)) = y
	*I(p.Add(a, v(u(g))+8)) = z
s:
	*I(p.Add(a, v(u(c))+16)) = 0
	aF = *I(p.Add(a, v(u(c))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 16080, 4)))
	aH = i(*B(p.Add(a, u(Z))))
	if aH&15 != 0 {
		goto v
	}
	V = 0
	aI = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(V), base.Ui32(i(10))))
	if aI == V {
		goto w
	}
v:
	aJ = Fn9547(m, e, 0)
	a = m.M
w:
	A = S
	C = base.B2i32(aG != 1) | x
o:
	W = *I(p.Add(a, u(w)))
	if W != 0 {
		w = W
		o = A
		x = C
		goto n
	}
	if C&1 != 0 {
		goto x
	}
	X = A
y:
	Y = X
	goto l
b:
	aE = Fn9550(m, e)
	a = m.M
	S = o
	goto r
c:
	return 0
x:
	X = -1
	goto y
}
func Fn45951(m *base.Module, l0 int32) {
	a := m.M
	var z, L, c, N, O, b, P, Q, g, A, R, h, C, d, D, l i
	var S, T, U, E, e, V, n, o, W, X, q, F, f, G, r, H i
	var s, Y, t, w, Z, x, y, K, aa, ab, ac, ad, ae, af, ag i
	var ah j
	_, _, _, _ = N, aa, ad, af
	z = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	N = Fn44923(m, l0+8, c+28, z, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = Fn9626(m, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	A = Fn64572(m, Q, 65536, g, g)
	a = m.M
	if A == g {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 0
f:
	R = *I(p.Add(a, u(b)))
	h = 0
	C = Fn64572(m, R, 2, h, h)
	a = m.M
	if C == h {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 10379
g:
	d = 49
h:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[44]))), 0, 1))))
	if D == 47 {
		goto c
	}
	if D == 92 {
		goto c
	}
	d = d + -1
	goto h
a:
	return
c:
	l = 0
	if (d+-3)&-5 != 17 {
		e = l
		goto b
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[45]))), 0, 1))))
	if S != 112 {
		e = l
		goto b
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[46]))), 0, 1))))
	if T != 108 {
		e = l
		goto b
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[47]))), 0, 1))))
	if U == 95 {
		goto i
	}
	E = 0
j:
	e = E
b:
	if e == 0 {
		goto d
	}
	V = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, V, 512, n, n)
	a = m.M
	if o == n {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	W = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = W
d:
	X = *I(p.Add(a, u(b)))
	q = 0
	F = Fn64572(m, X, 128, q, q)
	a = m.M
	if F == q {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 240
k:
	f = 45
l:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if G == 47 {
		goto e
	}
	if G == 92 {
		goto e
	}
	r = -1
	H = f + r
	if H != r {
		f = H
		goto l
	}
	s = r
m:
	Y = *I(p.Add(a, u(b)))
	t = 0
	w = Fn64572(m, Y, 64, t, t)
	a = m.M
	if w == t {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 44 - s
	*I(p.Add(a, u(w))) = s + 506420
n:
	Z = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, Z, 256, x, x)
	a = m.M
	if y == x {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 33
	*I(p.Add(a, u(y))) = 425966
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, u(c))) = K
	aa = Fn9627(m, b, 10379, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto p
	}
	af = Fn9629(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn9058(m, K)
	a = m.M
	m.G0 = c + 32
	return
i:
	E = 305676
	goto j
p:
	ac = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn9629(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
e:
	s = f
	goto m
}
func Fn45989(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, c, G, K, d, g, e, o, L, N, O, P, Q, R, k, T i
	var l, U, r, V, s, W, X, Y, Z, t, aa, w, x, y, ab, z i
	var ac, ad, ae, af, ag, A, ah, f, q, ai, aj, ak, al, am, an, n i
	var ao, ap, aq, ar, as, at, au, av, C, aw, ax, ay, az, aA, aB, D i
	var aC, aD, aE i
	var aF, E, aG j
	_, _, _, _, _ = U, Y, aq, az, aC
	F = m.G0
	c = F - 3088
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G+K*1200)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if o == 0 {
		goto e
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	O = L & (N ^ -1)
	*B(p.Add(a, u(o))) = b(O)
	P = *I(p.Add(a, u(g)))
	k = P
c:
	T = *I(p.Add(a, v(u(l0))+32))
	l = i(*S(p.Add(a, v(u(l0))+43)))
	U = base.B2i32(l < 0)
	if l < 0 {
		goto f
	}
	r = l0 + 32
g:
	V = *I(p.Add(a, v(u(l0))+36))
	if l < 0 {
		goto h
	}
	s = l
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, k, r, s, 15060140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	t = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3084, 4))) = t
	aa = 0
	*H(p.Add(a, v(u(c))+8)) = h(aa)
	*J(p.Add(a, u(c))) = 4294967296
	w = 0
	x = 1
	y = Fn45975(m, c, d, w, x, x, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y != 120 {
		goto j
	}
	E = 1
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if q == 0 {
		goto l
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	ak = ai & (aj ^ -1)
	*B(p.Add(a, u(q))) = b(ak)
	al = *I(p.Add(a, v(u(g))+4))
	n = al
d:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	aq = m.T0[ap].(func(*base.Module, i, j, i) i)(m, n, E, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(d))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	au = Fn14820(m, as, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = au
m:
	aw = Fn45976(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = base.B2i32(C|aw != 0)
n:
	aC = Fn45976(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto o
	}
	m.G0 = c + 3088
	return D
e:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if Q != 1 {
		k = e
		goto c
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(R)
	k = e
	goto c
f:
	r = T
	goto g
h:
	s = V
	goto i
b:
	return 0
a:
	ay = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = Fn45976(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto p
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto b
j:
	if y != 0 {
		D = t
		goto n
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 52, 4)))
	aF = m.T0[ad].(func(*base.Module, i) j)(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(d))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	A = Fn14822(m, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A != 0 {
		C = A
		goto m
	}
	E = aF + 1
	goto k
l:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if am != 1 {
		n = f
		goto d
	}
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(an)
	n = f
	goto d
p:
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
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46682(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var K, c, o, q, r, L, N, O, P, Q, s, d, R, t, T, V i
	var w, W, X, n, Y, e, Z, aa, ab, x, ac, ad, y, f, z, A i
	var ae, l, k, C, D, E, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, F, au, av, G, aw, ax, ay, az, g i
	var aA, aB j
	K = m.G0
	c = K - 448
	m.G0 = c
	o = 18385544
	if l1 == -1 {
		g = o
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if q == 0 {
		g = o
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	L = Fn46977(m, r, l1, c+20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto d
	}
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(O)
	g = 18385544
a:
	m.G0 = c + 448
	return g
d:
	P = *I(p.Add(a, v(u(c))+20))
	if P != 0 {
		goto e
	}
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(Q)
	g = 18385544
	goto a
b:
	return 0
e:
	s = *I(p.Add(a, v(u(l0))+40))
	d = Fn11138(m, c+8, 9359917)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(c))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+-48)), 0, 4)))
	w = t + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	n = m.T0[X].(func(*base.Module, i) i)(m, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	e = c + 44
	Z = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if ab < 0 {
		goto f
	}
	x = d
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if ad < 0 {
		goto h
	}
	y = n
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(Z)
	f = 0
j:
	z = e + f
	if f == 192 {
		goto k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z+7)), 0, 1))) = b(A)
	if A != 0 {
		f = f + 1
		goto j
	}
l:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	l = 0
	k = f + 8
m:
	C = e + k
	if l == 192 {
		goto n
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	E = 1
	if D != 0 {
		l = l + E
		k = k + E
		goto m
	}
o:
	ag = k + -5
	*H(p.Add(a, u(e))) = h(ag)
	ah = i(*H(p.Add(a, v(u(e))+2)))
	ai = k - ah + -8
	*H(p.Add(a, v(u(e))+4)) = h(ai)
	*I(p.Add(a, v(u(c))+444)) = 86
	*I(p.Add(a, v(u(c))+440)) = 338345
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 4294967296
	aA = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 1500, 4))))
	aj = Fn15017(m, s+776, c+24, aA)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	ao = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ao {
		goto p
	}
	ap = *I(p.Add(a, u(d)))
	Fn9058(m, ap)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(aq)
	g = 18385544
	goto a
c:
	al = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < am {
		goto r
	}
	an = *I(p.Add(a, u(d)))
	Fn9058(m, an)
	a = m.M
r:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
f:
	x = aa
	goto g
h:
	y = ac
	goto i
k:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+7)), 0, 1))) = b(ae)
	goto l
n:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(af)
	goto o
q:
	*I(p.Add(a, v(u(c))+24)) = 0
	ar = Fn46975(m, r, l1, c+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		at = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(at)
		g = 18385544
		goto a
	}
	F = *I(p.Add(a, v(u(c))+24))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-48)), 0, 4)))
	G = F + av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	g = ay
	goto a
}
func Fn48908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, y, z, A, C, D, E, F, G, H, s, K, L, N, O i
	var P, d, o, Q, R, S, T, U, V, W, X, g, t, Y, Z, aa i
	var ab, w, ac, ad, ae, af, ag, e, q, ah, ai, aj, ak, al, am, an i
	var ao, h, k, ap, aq, ar, as, at, au, f, r, av, aw, ax, ay, az i
	var aA, aB, aC, l, aD, aE, aF, aG, aH, aI, aJ, aK, c i
	var aL, aM, aN, aO j
	n = 1
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	x = Fn47984(m, l1, 0, aL)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = n
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	E = Fn47988(m, l1, 3, l0+68, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	c = n
b:
	return c
a:
	return 0
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 84, 4)))
	aM = m.T0[L].(func(*base.Module, i) j)(m, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if o == 0 {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	S = Q & (R ^ -1)
	*B(p.Add(a, u(o))) = b(S)
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	g = V
d:
	t = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, j, i) i)(m, g, aM, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = t
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+88))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 60, 4)))
	aN = m.T0[ad].(func(*base.Module, i) j)(m, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if q == 0 {
		goto i
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	aj = ah & (ai ^ -1)
	*B(p.Add(a, u(q))) = b(aj)
	ak = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 48, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	h = am
e:
	k = 1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	ar = m.T0[aq].(func(*base.Module, i, j, i) i)(m, h, aN, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		c = k
		goto b
	}
	aO = j(*I(p.Add(a, v(u(l0))+36)))
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if r == 0 {
		goto j
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	ax = av & (aw ^ -1)
	*B(p.Add(a, u(r))) = b(ax)
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	l = aA
f:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = m.T0[aE].(func(*base.Module, i, j, i) i)(m, l, aO, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		c = k
		goto b
	}
	aH = Fn47988(m, l1, 5, l0+40, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		c = k
		goto b
	}
	aJ = Fn47988(m, l1, 6, l0+52, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = aJ
	goto b
g:
	G = Fn47988(m, l1, 3, l0+16, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		c = n
		goto b
	}
	goto c
h:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if W != 1 {
		g = d
		goto d
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(X)
	g = d
	goto d
i:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if an != 1 {
		h = e
		goto e
	}
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ao)
	h = e
	goto e
j:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aB != 1 {
		l = f
		goto f
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(aC)
	l = f
	goto f
}
func Fn49991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, r, s, t, w, x, o, y, z, A, C, D, e, k, E, F i
	var G, H, K, L, N, O, g, q, P, Q, R, S, T, V, f, l i
	var W, X, Y, Z, aa, ab, ac, ad, h, d, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, c i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT j
	n = 1
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = Fn47984(m, l1, 0, aI)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = n
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	w = Fn47988(m, l1, 4, l0+16, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = n
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 60, 4)))
	aJ = m.T0[z].(func(*base.Module, i) j)(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if k == 0 {
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	G = E & (F ^ -1)
	*B(p.Add(a, u(k))) = b(G)
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	g = L
c:
	q = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	R = m.T0[Q].(func(*base.Module, i, j, i) i)(m, g, aJ, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		c = q
		goto b
	}
	aK = j(*U(p.Add(a, v(u(l0))+68)))
	T = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if l == 0 {
		goto f
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	Y = W & (X ^ -1)
	*B(p.Add(a, u(l))) = b(Y)
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	h = ab
d:
	d = 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i) i)(m, h, aK, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		c = d
		goto b
	}
	ai = Fn47988(m, l1, 6, l0+52, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		c = d
		goto b
	}
	aL = j(*I(p.Add(a, v(u(l0))+40)))
	ak = i(*B(p.Add(a, v(u(l0))+44)))
	al = Fn47989(m, l1, 3, aL, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = d
		goto b
	}
	aM = j(*I(p.Add(a, v(u(l0))+48)))
	an = Fn47989(m, l1, 5, aM, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = d
		goto b
	}
	aN = j(*B(p.Add(a, v(u(l0))+64)))
	ap = Fn47989(m, l1, 7, aN, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = d
		goto b
	}
	aO = j(*B(p.Add(a, v(u(l0))+65)))
	ar = Fn47989(m, l1, 8, aO, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		c = d
		goto b
	}
	aP = j(*U(p.Add(a, v(u(l0))+72)))
	at = Fn47985(m, l1, 9, aP, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = d
		goto b
	}
	aQ = j(*U(p.Add(a, v(u(l0))+76)))
	av = i(*B(p.Add(a, v(u(l0))+80)))
	aw = Fn47985(m, l1, 10, aQ, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		c = d
		goto b
	}
	aR = j(*U(p.Add(a, v(u(l0))+84)))
	ay = i(*B(p.Add(a, v(u(l0))+88)))
	az = Fn47985(m, l1, 11, aR, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		c = d
		goto b
	}
	aS = j(*U(p.Add(a, v(u(l0))+92)))
	aB = i(*B(p.Add(a, v(u(l0))+96)))
	aC = Fn47985(m, l1, 12, aS, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		c = d
		goto b
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	aE = Fn47987(m, l1, 13, aT)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		c = d
		goto b
	}
	aG = Fn47990(m, l1, 14, l0+124)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = aG
b:
	return c
a:
	return 0
e:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if N != 1 {
		g = e
		goto c
	}
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(O)
	g = e
	goto c
f:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if ac != 1 {
		h = f
		goto d
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(ad)
	h = f
	goto d
}
func Fn50503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, A, d, n, C, D, E, F, G, H, K, L, g, t i
	var N, O, P, Q, R, S, T, U, w, V, W, X, Y, Z, aa, e i
	var o, ab, ac, ad, ae, af, ag, ah, ai, h, q, aj, ak, al, am, an i
	var ao, ap, aq, f, r, ar, as, at, au, av, aw, ax, ay, l, s, az i
	var aA, aB, aC, aD, aE, aF, aG, c i
	var aH, aI, aJ, aK, aL j
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if x != 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(y) < 80016 {
		goto c
	}
g:
	aH = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if n == 0 {
		goto h
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	E = C & (D ^ -1)
	*B(p.Add(a, u(n))) = b(E)
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4)))
	g = H
d:
	t = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, g, aH, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		c = t
		goto b
	}
	R = i(*B(p.Add(a, k[48])))
	if R != 0 {
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(S) < 80017 {
		goto c
	}
i:
	T = Fn47990(m, l1, 8, l0+60)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		c = t
		goto b
	}
c:
	w = 1
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	V = Fn47984(m, l1, 0, aI)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		c = w
		goto b
	}
	X = Fn47988(m, l1, 2, l0+16, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		c = w
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if o == 0 {
		goto j
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	ad = ab & (ac ^ -1)
	*B(p.Add(a, u(o))) = b(ad)
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	h = ag
e:
	q = 1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	al = m.T0[ak].(func(*base.Module, i, j, i) i)(m, h, 1, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = q
		goto b
	}
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	an = Fn47987(m, l1, 3, aJ)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = q
		goto b
	}
	aK = *J(p.Add(a, v(u(l0))+40))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if r == 0 {
		goto k
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	at = ar & (as ^ -1)
	*B(p.Add(a, u(r))) = b(at)
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	l = aw
f:
	s = 1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = m.T0[aA].(func(*base.Module, i, j, i) i)(m, l, aK, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		c = s
		goto b
	}
	aL = *J(p.Add(a, v(u(l0))+48))
	aD = Fn47985(m, l1, 5, aL, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		c = s
		goto b
	}
	aF = Fn47990(m, l1, 6, l0+92)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = aF
b:
	return c
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if K != 1 {
		g = d
		goto d
	}
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(L)
	g = d
	goto d
a:
	return 0
j:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ah != 1 {
		h = e
		goto e
	}
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ai)
	h = e
	goto e
k:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if ax != 1 {
		l = f
		goto f
	}
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(ay)
	l = f
	goto f
}
func Fn53489(m *base.Module, l0 int32) {
	a := m.M
	var h, C, c, D, E, f, F, q, j, G, d, H, g, K, l, n i
	var r, s, L, t, w, x, y, o, e, N, O, P, Q, R, S, T i
	var V, W, X, z, A, Y, Z, aa, ab, ac, ad i
	_, _ = V, Z
	h = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = h
	*J(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+12)) = h
	*B(p.Add(a, v(u(c))+8)) = b(h)
	*J(p.Add(a, u(c))) = 4294967808
	D = Fn57625(m, l0, c+40, c+44, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 10 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if f == 0 {
		goto b
	}
	F = i(*B(p.Add(a, v(u(c))+4)))
	if F&4 != 0 {
		goto e
	}
	if 130 <= u(l0) {
		goto f
	}
	q = l0 << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 18469888, 4))) = 409917
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if 50799999 < u(d+50800016) {
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	o = H + d&3<<2 + 256
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn53366(m, e, 7945)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn53403(m, e, f, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(88), 4))), u(P))
	Q = base.AtomicLoad32_8u(m, e, i(116))
	if Q != 1 {
		goto h
	}
	R = 0
	base.AtomicStore32_8(m, e, i(116), R)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	Fn57688(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = W + 1
h:
	X = *I(p.Add(a, u(f)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 73, 1))))
	if 4 < u(z) {
		goto b
	}
	if i(1)<<(uint(z)%32)&22 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[50]))), 0, 4))) = 426831
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if A == 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(c))+40))
	Z = Fn53765(m, A, 0, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
f:
	Fn58989(m, 809004, 503904, 882)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1466690, 512239, 7939)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 795263, 512239, 7930)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if g == 0 {
		K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		o = K + d&63<<2
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	n = *I(p.Add(a, u(g)))
	if l != n {
		goto i
	}
	t = 0
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	x = 2
	if t != 0 {
		goto k
	}
	y = w + d&63<<(uint(x)%32)
l:
	o = y
	goto c
i:
	r = Fn9494(m, n, d, (l-n)>>2)
	a = m.M
	if r != 0 {
		goto m
	}
	s = l
n:
	L = *I(p.Add(a, v(u(g))+4))
	t = base.B2i32(s != L)
	goto j
m:
	s = r
	goto n
k:
	y = w + d&3<<(uint(x)%32) + 256
	goto l
}
func Fn53637(m *base.Module) {
	a := m.M
	var f, b, e, g, h, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, F, G, H, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab i
	var ac, c, d j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g, l, o, r, t, x, z, B, D, F, H, L, O, Q, S, U
	_, _ = X, aa
	f = m.G0
	b = f - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11150708), i(96))
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = e
	*I(p.Add(a, v(u(b))+104)) = b + e
	ac = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = ac
	g = Fn52780(m, 18405816, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = Fn9255(m, 23067, 0, 1024)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn11138(m, 18405836, 404434)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9255(m, 23068, 0, 1024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn11138(m, 18405848, 404450)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9255(m, 23069, 0, 1024)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn11138(m, 18405860, 152595)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9255(m, 23070, 0, 1024)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn11138(m, 18405872, 125528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9255(m, 23071, 0, 1024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn11138(m, 18405884, 161942)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9255(m, 23072, 0, 1024)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn11138(m, 18405896, 141385)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9255(m, 23073, 0, 1024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn11138(m, 18405908, 130403)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9255(m, 23074, 0, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18405964, 8))) = c
	*J(p.Add(a, k[51])) = c
	*J(p.Add(a, k[52])) = c
	X = Fn9255(m, 23075, W, 1024)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18405992, 8))) = d
	*J(p.Add(a, k[53])) = d
	*J(p.Add(a, k[54])) = d
	aa = Fn9255(m, 23076, Z, 1024)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*J(p.Add(a, k[55])) = 4294967295
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn53656(m *base.Module, l0 int32) {
	a := m.M
	var s, t, e, w, c, h, x, l, y, n, z, A, d, f, C, o i
	var D, E, F, G, H, K, L, N, q, g, O, r, P, Q, R, S i
	var T, V i
	var W, X j
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	e = i(*B(p.Add(a, v(u(l0))+21)))
	if u(e+-1) < 2 {
		goto b
	}
	if e == 5 {
		goto b
	}
	if e == 0 {
		goto f
	}
	Fn58989(m, 1434845, 504031, 1555)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 426451, 504031, 1574)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = t + s*9120
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8980, 4)))
	if l0 != h {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	*I(p.Add(a, v(u(c))+v(k[56]))) = x
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8992, 4)))
	if l0 != l {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	*I(p.Add(a, v(u(c))+v(k[57]))) = y
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9004, 4)))
	if l0 != n {
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	*I(p.Add(a, v(u(c))+v(k[58]))) = z
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9020, 4)))
	if l0 != A {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+v(k[61]))) = d
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if u(f+-1) < 2 {
		goto d
	}
	if f == 5 {
		goto d
	}
	if f == 0 {
		goto g
	}
	Fn58989(m, 1434845, 501420, 538)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn53657(m, c+9008, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *J(p.Add(a, v(u(c))+v(k[59])))
	X = j(*U(p.Add(a, v(u(l0))+8)))
	*J(p.Add(a, v(u(c))+v(k[59]))) = W - X&131071
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if F == 0 {
		goto e
	}
	G = i(*B(p.Add(a, v(u(l0))+21)))
	if G != 5 {
		goto e
	}
	H = *I(p.Add(a, k[62]))
	K = i(*B(p.Add(a, v(u(l0))+23)))
	Fn53658(m, H+K*9120+9028, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4)))))
	if 511 < u(N) {
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[63]))), 0, 4)))
	if q == 0 {
		goto m
	}
	g = q
n:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))) = b(O)
	r = *I(p.Add(a, v(u(g))+60))
	if r != 0 {
		g = r
		goto n
	}
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 9020, 8))) = 0
	return
d:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))) = b(o)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9024, 4)))
	*I(p.Add(a, v(u(c))+v(k[60]))) = D + o
	goto c
l:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if P != 1 {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9024, 4)))
	*I(p.Add(a, v(u(c))+v(k[60]))) = Q + -1
o:
	Fn53653(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
}
func Fn54226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, d, H, K, L, N, O, P, Q, R, T, U, t, e, V i
	var W, X, Y, Z, aa, ab, ac, ad, w, ae, af, ag, ah, g, k, c i
	var ai, x, aj, f, l, h, y, ak, al, am, n, o, q, z, A, C i
	var D, E, r, F, an, ao, s i
	var ap, aq, ar j
	_, _ = Y, ai
	G = m.G0
	b = G - 32
	m.G0 = b
	d = Fn11138(m, b+16, 375309)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto g
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto h
	}
	U = *I(p.Add(a, u(d)))
	Fn9058(m, U)
	a = m.M
h:
	if N == 0 {
		goto b
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	e = Fn11138(m, b+4, 375309)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		w = t
		goto d
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, l0, e, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto j
	}
	ah = *I(p.Add(a, u(e)))
	Fn9058(m, ah)
	a = m.M
j:
	g = 0
	k = *I(p.Add(a, v(u(b))+16))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	ai = base.B2i32(c < g)
	if c < g {
		goto k
	}
	x = b + 16
l:
	aj = *I(p.Add(a, v(u(b))+20))
	if c < g {
		goto m
	}
	f = c
n:
	l = 11153744
	h = g
o:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ak = Fn9478(m, y)
	a = m.M
	if ak != f {
		goto e
	}
	if f != -1 {
		goto p
	}
	Fn12959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto r
	}
	R = *I(p.Add(a, u(d)))
	Fn9058(m, R)
	a = m.M
r:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
a:
	return 0
c:
	m.G0 = b + 32
	return s
s:
	if -1 < c {
		s = h
		goto c
	}
	Fn9058(m, k)
	a = m.M
	s = h
	goto c
b:
	an = Fn54215(m, l0, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = an
	goto c
d:
	ae = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if -1 < base.I32_extend8_s(w) {
		goto t
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9058(m, af)
	a = m.M
t:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
i:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ab {
		goto u
	}
	ac = *I(p.Add(a, u(e)))
	Fn9058(m, ac)
	a = m.M
u:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	w = ad
	goto d
k:
	x = k
	goto l
m:
	f = aj
	goto n
v:
	if -1 < c {
		goto b
	}
	Fn9058(m, k)
	a = m.M
	goto b
e:
	F = h + 1
	if F != 6 {
		l = l + 4
		h = F
		goto o
	}
	goto v
p:
	n = 0
	if f == n {
		r = n
		goto f
	}
	o = x
	q = y
	z = f
w:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if A != C {
		goto x
	}
	D = 1
	E = z + -1
	if E != 0 {
		o = o + D
		q = q + D
		z = E
		goto w
	}
	r = n
f:
	if r == 0 {
		goto s
	}
	goto e
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	r = A - C
	goto f
}
func Fn54263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var O, e, E, f, P, F, Q, g, o, q, G, h, H, r, R, S i
	var s, t, k, w, T, V, x, W, c, X, J, y, K, l, L, z i
	var Y, Z, A, C, n, D, d, aa, N, ab, ac i
	var ad, ae j
	O = l8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	E = e + 1048576
	*I(p.Add(a, v(u(l0))+56)) = (e+1024)&1047552 | e&-1073740801 | E&1072693248
	f = i(u(e)>>20) & 1023
	if l2 == 0 {
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	F = i(u(E) >> 20)
	if (P^F)&1023 != 0 {
		g = l1
		goto g
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	g = Q
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if f == 0 {
		w = o
		goto b
	}
	if o != 0 {
		w = o
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	h = F & 1023
	H = (h + 7) & 2040
	ad = j(*U(p.Add(a, v(u(q))+28)))
	if v(base.I64_extend_i32_u(G)+base.I64_extend_i32_u(H)) <= v(ad) {
		s = q
		t = G
		goto c
	}
	r = Fn59052(m, g, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	k = 0
i:
	if h == 0 {
		goto j
	}
	base.MemoryFill(m, k, i(0), h)
j:
	*I(p.Add(a, v(u(l0))+80)) = k
	w = k
b:
	T = Fn59041(m, w, f, l2, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = T
f:
	x = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = W + f*40
	Fn59047(m, c, l6, l3, l4, l5, 1, -1, x, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	if l7 == 0 {
		D = x
		goto d
	}
	J = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	l = l7 << 2
	L = (l + 7) & -8
	ae = j(*U(p.Add(a, v(u(y))+28)))
	if v(base.I64_extend_i32_u(K)+base.I64_extend_i32_u(L)) <= v(ae) {
		A = y
		C = K
		goto e
	}
	z = Fn59052(m, J, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if z != 0 {
		goto k
	}
	n = 0
l:
	if l == 0 {
		D = n
		goto d
	}
	base.MemoryFill(m, n, i(0), l)
	D = n
d:
	*I(p.Add(a, v(u(c))+28)) = l7
	*I(p.Add(a, v(u(c))+24)) = D
	d = Fn9055(m, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	N = Fn9036(m, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = t + H
	k = s + t
	goto i
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	s = r
	t = S
	goto c
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4))) = C + L
	n = A + C
	goto l
k:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	A = z
	C = Z
	goto e
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = d
	*B(p.Add(a, v(u(c))+15)) = b(O)
	*I(p.Add(a, v(u(d))+4)) = d
	*I(p.Add(a, u(d))) = d
	return c
}
func Fn54314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, O, c, s, P, t, w, x, Q, R, e, S, g, y, z, A i
	var T, V, C, W, X, D, Y, Z, f, E, l, F, G, n, aa, ab i
	var o, q, h, J, ac, ad, ae, k, K, L, N, d i
	var af j
	_, _ = T, W
	r = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	s = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = s
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-6)), 0, 1))))
	if P&32 == r {
		goto d
	}
	d = 806995
a:
	m.G0 = c + 16
	return d
d:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 2))))
	w = 8
	if (t<<(uint(w)%32)|i(u(t)>>(uint(w)%32)))&2046 != 10 {
		d = 442934
		goto a
	}
	x = 0
	Q = Fn57956(m, x, l1, x, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = 806952
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if S != 4 {
		d = e
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+Q)), 0, 4)))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, u(l2))) = g<<(uint(y)%32) | g&z<<(uint(A)%32) | (i(u(g)>>(uint(A)%32))&z | i(u(g)>>(uint(y)%32)))
	T = Fn57956(m, 0, l1, 1, c+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+12))
	if C == 6 {
		goto e
	}
	if C != -1 {
		d = e
		goto a
	}
e:
	W = Fn57956(m, 0, l1, 2, c+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(c))+12))
	if D == 7 {
		goto f
	}
	if D != -1 {
		d = e
		goto a
	}
f:
	Y = Fn57956(m, 0, l1, 3, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(c))+12))
	E = f + 1
	if u(E) < 2 {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	G = f&-8 + 8
	af = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(F)+base.I64_extend_i32_u(G)) <= v(af) {
		o = l
		q = F
		goto c
	}
	n = Fn59052(m, l0, E)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if n != 0 {
		goto g
	}
	h = 0
h:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+f)), 0, 1))) = b(J)
	if f == J {
		goto i
	}
	base.MemoryCopy(m, h, l1+Y, f)
i:
	*I(p.Add(a, u(l3))) = h
	ac = Fn57956(m, 0, l1, 4, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(c))+12))
	if ae != 4 {
		d = e
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ac)), 0, 4)))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, u(l4))) = k<<(uint(K)%32) | k&L<<(uint(N)%32) | (i(u(k)>>(uint(N)%32))&L | i(u(k)>>(uint(K)%32)))
	d = 0
	goto a
b:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + G
	h = o + q
	goto h
g:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	o = n
	q = ab
	goto c
}
func Fn54413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, y, c, l, z, f, A, g, C, n, D, E, F, e, o, d i
	var G, q, r, H, s, h, K, L, N, O, P, Q, t, R, S, w i
	var T, V i
	var W j
	_ = P
	x = l1
	y = m.G0
	c = y - 32
	m.G0 = c
	if l4 != 0 {
		goto b
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(l)
	*I(p.Add(a, v(u(l0))+36)) = l
	base.MemoryFill(m, l0, i(0), i(33))
	Fn53123(m, l0+12, 67, 518883, 898)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 8))) = 0
	base.MemoryFill(m, l0+44, i(0), i(824))
	base.MemoryFill(m, l0+872, i(0), i(53))
b:
	f = Fn9055(m, 12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 0
	*J(p.Add(a, u(f))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	g = Fn9055(m, 12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = n
	*J(p.Add(a, u(g))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 920, 1))) = b(x)
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4))) = n
	*I(p.Add(a, v(u(l0))+916)) = l3
	*I(p.Add(a, v(u(l0))+912)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 929
	*I(p.Add(a, v(u(c))+12)) = 518883
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 432, 4)))
	W = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(c))) = W
	Fn52839(m, D+4, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l3))+432))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = o
	d = Fn54407(m, c+20, o, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0
	q = 0
	*I(p.Add(a, u(d))) = q
	*I(p.Add(a, v(u(d))+4)) = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(d))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = d
	*I(p.Add(a, u(e))) = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	s = 1
	*I(p.Add(a, v(u(e))+8)) = H + s
	h = *I(p.Add(a, v(u(l3))+432))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), u(q))
	K = base.AtomicLoad32_8u(m, h, i(32))
	if K != s {
		goto e
	}
	L = 0
	base.AtomicStore32_8(m, h, i(32), L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = Q + 1
e:
	m.G0 = c + 32
	return
a:
	return
d:
	w = Fn9036(m, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9706628
	Fn9040(m, w, 9706744, 3542)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706628
	Fn9040(m, t, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, w, x, y, c, z, d, A, g, C, h, e, D, l i
	var n, E, F, G, H, K, L, N, O, P, f, Q, o, R, S, q i
	var r, T, V, W, X, Y, Z, aa, ab i
	var ac j
	_ = aa
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18407776, 4)))
	if w == s {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	y = *I(p.Add(a, k[64]))
	c = Fn54584(m, l0, x, base.B2i32(y == 2))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, v(u(b))+24)) = d
	if l2 == d {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = (A + 511) & -512
	if g == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+28)) = g
	h = l2 + 4
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if u(D&131071) < u(e) {
		goto h
	}
	*I(p.Add(a, v(u(b))+20)) = 617
	*I(p.Add(a, v(u(b))+16)) = 507107
	l = c + 48
	n = *I(p.Add(a, v(u(b))+28))
i:
	ac = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = ac
	Fn52839(m, c+8, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn54585(m, l, n, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = Fn54586(m, c, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	L = Fn54585(m, l, n, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	Fn58989(m, 116002, 507107, 625)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return
c:
	return
d:
	Fn54556(m, l1, b+28, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	h = b + 24
	goto g
j:
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[49])) = ab + 1
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	Q = *I(p.Add(a, v(u(c))+72))
	o = *I(p.Add(a, v(u(c))+64))
	if u(f) < u((Q-o)>>3) {
		goto k
	}
	Fn58989(m, 1464961, 507107, 449)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto l
	}
	goto f
h:
	Fn58989(m, 1467872, 507107, 614)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto f
k:
	q = 1
	*I(p.Add(a, v(u(c))+76)) = f + q
	r = o + f<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = l2
	*I(p.Add(a, u(r))) = l1
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), u(T))
	V = base.AtomicLoad32_8u(m, c, i(36))
	if V != q {
		goto b
	}
	W = 0
	base.AtomicStore32_8(m, c, i(36), W)
	X = *I(p.Add(a, v(u(c))+12))
	Fn57688(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, c, H, e, K, f, L, z, g, N, h, k, l, n, A, O i
	var o, P, d, q, Q, R, T, U, V, W, r, C, X, s, t, D i
	var Y, w, Z, aa, ab, ac, ad, ae, af, x, y, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, E, F, aq, ar, as i
	var at, au, av j
	_, _, _ = L, P, ag
	G = m.G0
	c = G - 32
	m.G0 = c
	Fn41861(m, c+20, l2, l3, l3-l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	L = base.B2i32(f < e)
	if f < e {
		goto e
	}
	z = f
f:
	if z == 0 {
		goto a
	}
	g = c + 8
	N = *I(p.Add(a, v(u(c))+20))
	if f < e {
		goto g
	}
	h = c + 20
h:
	k = 111
	l = 9694896
i:
	n = i(u(k) >> 1)
	A = l + n<<3
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	o = Fn9471(m, O, h)
	a = m.M
	P = base.B2i32(o < 0)
	if o < 0 {
		goto j
	}
	d = l
k:
	if o < 0 {
		goto l
	}
	q = n
m:
	if q != 0 {
		k = q
		l = d
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	if d == 9695784 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = Fn9471(m, h, Q)
	a = m.M
	if R != 0 {
		goto c
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))) = b(T)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*B(p.Add(a, u(g))) = b(U)
c:
	at = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l0))) = at
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = V
	W = *I(p.Add(a, v(u(l0))+4))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if r < 0 {
		goto n
	}
	C = r
o:
	if C != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+24))
	s = i(*S(p.Add(a, v(u(c))+31)))
	if s < 0 {
		goto p
	}
	t = s
q:
	if 2 < u(t) {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Y = *I(p.Add(a, v(u(c))+20))
	if s < 0 {
		goto r
	}
	w = c + 20
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	m.T0[aa].(func(*base.Module, i, i, i, i))(m, c+8, D, w, w+t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if -1 < r {
		goto t
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
t:
	au = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(l0))) = au
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+4))
	x = i(*S(p.Add(a, v(u(l0))+11)))
	if x < 0 {
		goto u
	}
	y = x
v:
	if y == 12 {
		goto w
	}
	if y != 1 {
		goto x
	}
w:
	ag = Fn9696(m, l0, c+20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
a:
	aq = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aq {
		goto y
	}
	ar = *I(p.Add(a, v(u(c))+20))
	as = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, ar, as&2147483647)
	a = m.M
y:
	m.G0 = c + 32
	return
b:
	return
e:
	z = K
	goto f
x:
	if -1 < x {
		goto z
	}
	ap = *I(p.Add(a, u(l0)))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(E)
	*I(p.Add(a, v(u(l0))+4)) = E
	goto a
d:
	ai = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < aj {
		goto A
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
A:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < am {
		goto B
	}
	an = *I(p.Add(a, v(u(c))+20))
	ao = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, an, ao&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
g:
	h = N
	goto h
j:
	d = A + 8
	goto k
l:
	q = k + (n ^ -1)
	goto m
n:
	C = W
	goto o
p:
	t = X
	goto q
r:
	w = Y
	goto s
u:
	y = af
	goto v
z:
	F = 0
	*B(p.Add(a, v(u(l0))+11)) = b(F)
	*B(p.Add(a, u(l0))) = b(F)
	goto a
}
func Fn54868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, d, b, y, z, A, q, C, f, D, h, E, F, r, G i
	var H, J, K, L, N, O, P, s, Q, R, g, S, k, T, U, t i
	var V, W, X, Y, Z, aa, ab, ac, w, ad, l, ae, n, af, ag, c i
	var ah, ai, aj, ak, al, e i
	var am, an j
	_, _, _, _, _, _, _, _, _, _ = E, H, K, O, T, W, Y, ab, ai, ak
	o = 0
	x = m.G0
	d = x - 160
	m.G0 = d
	b = Fn54867(m, l0, l1, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	switch b + -42 {
	case 0, 2:
		c = b
		goto c
	case 1:
		goto f
	default:
	}
	if b == 10 {
		c = b
		goto c
	}
	if b == 113 {
		c = b
		goto c
	}
f:
	if b == 39 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if z&8192 != 0 {
		e = b
		goto b
	}
g:
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	q = Fn54861(m, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == 10 {
		goto h
	}
	f = Fn52838(m, d+8, 1, 12220)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	h = f + 4
	E = Fn9639(m, h, 1497294, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	G = Fn9478(m, r)
	a = m.M
	H = Fn9639(m, h, r, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	K = Fn9639(m, h, 1321677, 89)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	ak = Fn59015(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = q
b:
	m.G0 = d + 160
	return e
i:
	ai = Fn59015(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = s
	goto b
c:
	if c == 113 {
		goto j
	}
	if c != 10 {
		e = c
		goto b
	}
j:
	Fn54864(m, l0, 0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		e = c
		goto b
	}
a:
	return 0
h:
	s = Fn54869(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s != 10 {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if R != 0 {
		goto l
	}
k:
	g = Fn52838(m, d+8, 1, 12221)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	k = g + 4
	T = Fn9639(m, k, 1497294, 10)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	V = Fn9478(m, t)
	a = m.M
	W = Fn9639(m, k, t, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = Fn9639(m, k, 1164402, 70)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	goto i
d:
	N = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	O = Fn59015(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
l:
	w = Fn54870(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if w != 10 {
		e = w
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l == 0 {
		goto m
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
	Fn9058(m, l-ae)
	a = m.M
m:
	n = 0
	*I(p.Add(a, v(u(l0))+48)) = n
	af = Fn54867(m, l0, l1, n, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto c
e:
	aa = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = Fn59015(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
}
func Fn55736(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, g, q, r, s, t, w, x, y, z, A, B, C, c, D i
	var E, F, G, H, J, K, L, e, N, O, P, Q, h, R, S, T i
	var V, l, W, X, Y, d, Z, aa, ab, ac, ad, ae, f, af, ag, n i
	var ah, ai j
	_, _, _, _, _, _ = z, B, J, aa, ad, af
	o = m.G0
	b = o - 176
	m.G0 = b
	g = 1
	q = base.AtomicLoad32_8u(m, l0, i(86))
	if q == g {
		f = g
		goto b
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515008, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = l0
	Fn55738(m, b, s, r, 23495, b+168)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, k[65]))
	y = *I(p.Add(a, u(b)))
	*I(p.Add(a, k[65])) = y
	*I(p.Add(a, u(b))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = x
	z = Fn8033(m, b+172)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn54681(m, 18514652, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+8))
	if c == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	J = Fn8033(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn59063(m, 18514648)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+164)) = 9916788
	*I(p.Add(a, v(u(b))+160)) = 22829
	e = 0
	N = Fn55723(m, l0, 1, e, 0, e, e, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	V = *I(p.Add(a, v(u(b))+164))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if l == 0 {
		goto e
	}
	W = *I(p.Add(a, v(u(b))+152))
	m.T0[l].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto f
	}
e:
	if N != 0 {
		goto g
	}
	d = Fn52838(m, b, 1, 11975)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	aa = Fn9639(m, d+4, 57646, 39)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	af = Fn59015(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = 0
i:
	m.G0 = b + 176
	return n
b:
	base.AtomicStore32_8(m, l0, i(87), f)
	n = f
	goto i
a:
	return 0
d:
	P = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if h == 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(b))+152))
	m.T0[h].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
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
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = 1
	goto b
h:
	ac = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = Fn59015(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
}
func Fn56599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, P, c, w, x, r, Q, R, S, y, z, T, V, W, l, A i
	var X, s, C, d, t, g, D, E, Y, Z, aa, F, G, ab, ac, ad i
	var ae, af, ag, n, K, L, N, o, ah, ai, aj, ak, al, O, am, an i
	var ao, ap, aq, q, ar, as i
	var k, e, at, au, av j
	_, _, _, _, _, _ = Q, T, Y, ab, ap, ar
	f = 0
	P = m.G0
	c = P - 1168
	m.G0 = c
	w = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	x = c + 36
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = x
	r = 1
	Q = 28
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	S = R + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(S))
	y = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	z = c + 580
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = z
	T = 572
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	W = V + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(W))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, u(l0)))
	if A != 0 {
		goto d
	}
	if l == 4 {
		q = r
		goto a
	}
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = X & 131071
	C = base.B2i32((s+-1)&l == 1)
	if (s+-1)&l == 1 {
		q = C
		goto a
	}
	if A != 0 {
		q = C
		goto a
	}
	if l3 != 0 {
		n = l3
		K = 0
		L = l
		N = s
		goto e
	}
	d = c + 16
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	D = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	E = c + 580
	*I(p.Add(a, v(u(d))+548)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(D))) = E
	Y = 556
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aa = Z + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aa))
	*J(p.Add(a, u(d))) = e
	F = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	G = c + 36
	*I(p.Add(a, v(u(d))+4)) = G
	*I(p.Add(a, u(F))) = G
	ab = 12
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ad = ac + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ad))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, v(u(l0))+4))
	n = c + 16
	K = af
	L = ag
	N = ae & 131071
e:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = at
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = L&(o-N) + 1
	*I(p.Add(a, v(u(c))+1160)) = K
	au = *J(p.Add(a, v(u(c))+1152))
	*J(p.Add(a, v(u(c))+8)) = au
	ah = Fn53750(m, c+1160, l1, 2, o, o, c+8, n, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l1)))
	O = base.I32_rem_u_s(ak, al&131071)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(O)>>1))), 94, 1))))
	if n != c+16 {
		goto f
	}
	Fn57561(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
f:
	q = i(u(i(u(am)>>(uint(O<<2&4)%32))&8) >> 3)
a:
	ar = Fn53157(m, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	m.G0 = c + 1168
	return q
b:
	ao = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn53157(m, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn56777(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, O, c, q, r, P, Q, s, R, t, w, S, T, V, x, W i
	var d, o, g, y, z, X, Y, Z, A, C, aa, ab, ac, ad, l, D i
	var ae, af, ag, E, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, F, az, n, G, K, L, N, aA, aB i
	var k, e, aC j
	_, _, _, _, _, _ = P, S, X, aa, ax, aA
	f = 0
	O = m.G0
	c = O - 1152
	m.G0 = c
	q = c + 16
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = f
	r = c + 28
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = f
	*J(p.Add(a, v(u(c))+540)) = k
	*I(p.Add(a, v(u(c))+12)) = r
	P = 20
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	s = 1
	R = Q + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(R))
	t = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = f
	w = c + 572
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = f
	*J(p.Add(a, v(u(c))+1084)) = k
	*I(p.Add(a, v(u(c))+556)) = w
	S = 564
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	V = T + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(V))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*B(p.Add(a, v(u(c))+1098)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = f
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if W != 3 {
		goto d
	}
	d = c + 8
	o = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	y = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(o)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	z = c + 572
	*I(p.Add(a, v(u(d))+548)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	*I(p.Add(a, u(y))) = z
	X = 556
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	Z = Y + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(Z))
	*J(p.Add(a, u(d))) = e
	A = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	C = c + 28
	*I(p.Add(a, v(u(d))+4)) = C
	*I(p.Add(a, u(A))) = C
	aa = 12
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ac = ab + o
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ac))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ad = *I(p.Add(a, u(l0)))
	l = c + 8
	D = ad
e:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1144, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 4)))
	E = 1
	ah = Fn53299(m, c+1148, ag, E, 3, l, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto f
	}
	Fn57561(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 14
	N = 0
g:
	aA = Fn53157(m, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	m.G0 = c + 1152
	return N
b:
	F = *I(p.Add(a, v(u(l0))+1148))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	G = 24
	K = 65280
	L = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1152, 4))) = n<<(uint(G)%32) | n&K<<(uint(L)%32) | (i(u(n)>>(uint(L)%32))&K | i(u(n)>>(uint(G)%32)))
	N = F
	goto g
a:
	aw = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn53157(m, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
c:
	return 0
d:
	l = l0 + 8
	D = x
	goto e
f:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	am = Fn54450(m, al, ae+1, 113, 0, l, l0+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1148, 4))) = am
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4)))
	Fn53483(m, aq, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 24, 4)))
	if au != 3 {
		goto b
	}
	Fn57561(m, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn56812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, c, A, o, q, d, C, D, E, F, G, K, r, L, N, O i
	var s, f, P, Q, R, g, S, t, e, w, x, y, T, U, l, V i
	var W, X, n, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj j
	_ = L
	z = m.G0
	c = z - 48
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	q = o + 88
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 13, 1))))
	D = i(*B(p.Add(a, v(u(d))+12)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	if C|D|E|F == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	r = i(u(K)>>1) & 15
	if r != 0 {
		goto c
	}
	ai = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ai
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))))
	g = 8
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	t = R<<(uint(g)%32) | S
	e = *I(p.Add(a, v(u(d))+16))
	w = 24
	x = 65280
	y = e<<(uint(w)%32) | e&x<<(uint(g)%32) | (i(u(e)>>(uint(g)%32))&x | i(u(e)>>(uint(w)%32)))
	if y == -1 {
		goto e
	}
	if u(t) <= 37 {
		goto f
	}
e:
	T = *I(p.Add(a, k[66]))
	if u((T+-1)&(d+16)) <= 37 {
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = y
	*I(p.Add(a, v(u(c))+40)) = Q
	*I(p.Add(a, v(u(c))+16)) = 57
	*I(p.Add(a, v(u(c))+12)) = 500576
	aj = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(c))) = aj
	l = 0
	V = Fn53750(m, c+40, c+32, 2, l, l, c, U, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 184, 4)))
	n = X + t
	Y = *I(p.Add(a, v(u(l1))+4))
	Fn54504(m, d+12, n, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = l2
	*I(p.Add(a, v(u(c))+12)) = n
	aa = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+16)) = aa
	Fn56813(m, l1, c+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, v(u(l1))+4))
	Fn54501(m, q, ac, n, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	Fn56809(m, l0, l1, l2, l3, q, o+72)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.G0 = c + 48
	return
g:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = i(512) << (uint(r) % 32) & 130048
	L = 0
	N = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	s = (N | O<<16) & 131071
	if s != 0 {
		goto h
	}
	f = 147456
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 2))) = h(f)
	P = i(u(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 38, 1))) = b(P)
	goto d
h:
	f = s | 131072
	goto i
a:
	return
}
func Fn57057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, Q, R, T, n, x, U, y, V, f, z, W, g, A, X, C i
	var Y, D, c, Z, o, aa, E, F, G, ab, ac, J, ad, ae, af, ag i
	var ah, ai, k, aj, d, ak, K, L, N, O, q, l, P, r, s, al i
	var am, an, t, ao, ap, aq, ar, w i
	var as j
	_, _ = af, aj
	e = l1
	Q = m.G0
	if e == -1 {
		return 0
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if n == x {
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	q = U
	l = n
	P = x
g:
	r = l + 1
	if u(r) < u(q) {
		goto h
	}
	s = r
i:
	*I(p.Add(a, v(u(l0))+44)) = s
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if al&8 == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+16)) = s
	am = *I(p.Add(a, v(u(l0))+32))
	an = i(*S(p.Add(a, v(u(l0))+43)))
	if an < 0 {
		goto k
	}
	t = l0 + 32
l:
	*I(p.Add(a, v(u(l0))+8)) = t
	*I(p.Add(a, v(u(l0))+12)) = t + (T - R)
j:
	if l != P {
		goto m
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 52, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, l0, e&255)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return aq
b:
	return w
f:
	y = -1
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if V&16 == 0 {
		w = y
		goto b
	}
	f = l0 + 32
	z = *I(p.Add(a, v(u(l0))+20))
	W = *I(p.Add(a, v(u(l0))+44))
	g = i(*S(p.Add(a, v(u(l0))+43)))
	if g < 0 {
		goto n
	}
	A = 10
	if g == A {
		c = A
		goto c
	}
	X = (g + 1) & 127
	*B(p.Add(a, v(u(l0))+43)) = b(X)
	E = g
	F = f
o:
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(F+E)), 0, 2))) = h(G)
	ab = *I(p.Add(a, v(u(l0))+40))
	ac = i(*S(p.Add(a, v(u(l0))+43)))
	if ac < G {
		goto p
	}
	J = 10
q:
	Fn57018(m, f, J)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	ai = *I(p.Add(a, v(u(l0))+32))
	k = i(*S(p.Add(a, v(u(l0))+43)))
	aj = base.B2i32(k < 0)
	if k < 0 {
		goto r
	}
	d = f
s:
	*I(p.Add(a, v(u(l0))+20)) = d
	ak = *I(p.Add(a, v(u(l0))+36))
	if k < 0 {
		goto t
	}
	K = k
u:
	L = d + K
	*I(p.Add(a, v(u(l0))+28)) = L
	N = d + (W - z)
	*I(p.Add(a, v(u(l0))+44)) = N
	O = d + (n - z)
	*I(p.Add(a, v(u(l0))+24)) = O
	q = N
	l = O
	P = L
	goto g
d:
	ae = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	if ae == 0 {
		goto v
	}
	m.ExcPending = 1
a:
	return 0
e:
	*I(p.Add(a, v(u(l0))+36)) = o + 1
	aa = *I(p.Add(a, v(u(l0))+32))
	E = o
	F = aa
	goto o
c:
	Fn57058(m, f, c, 1, c, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	o = c
	goto e
n:
	C = *I(p.Add(a, v(u(l0))+36))
	Y = *I(p.Add(a, v(u(l0))+40))
	D = Y&2147483647 + -1
	if C != D {
		o = C
		goto e
	}
	c = D
	goto c
p:
	J = ab&2147483647 + -1
	goto q
v:
	m.G0 = Q
	af = Fn9042(m, i(as))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = y
	goto b
r:
	d = ai
	goto s
t:
	K = ak
	goto u
h:
	s = q
	goto i
k:
	t = am
	goto l
m:
	*I(p.Add(a, v(u(l0))+24)) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(e)
	w = e & 255
	goto b
}
func Fn57240(m *base.Module, l0 int32) {
	a := m.M
	var ab, k, ac, ad, L, q, N, b, O, r, P, s, t, ae, l, Q i
	var e, w, x, R, c, S, y, T, z, A, af, n, U, f, W, C i
	var X, D, E, ag, g, o, ah, Y, F, Z, G, H, ai, K, aj, ak i
	var al, am, an, ao, ap, aq i
	var d, h, ar, as, at, aa, au, av, aw, ax j
	_ = ac
	ab = m.G0
	k = ab - 16
	m.G0 = k
	ac = Fn57140(m, l0, k+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(d) <= 8191 {
		goto e
	}
	if v(h) < v(d) {
		goto f
	}
	if d == h {
		goto b
	}
	L = l0 + 1648
	q = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = l0 + 1656
	if q == N {
		Q = q
		goto c
	}
	b = q
g:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if v(d) < v(ar) {
		goto h
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if v(d) < v(as) {
		Q = b
		goto c
	}
h:
	O = *I(p.Add(a, v(u(b))+4))
	if O == 0 {
		goto i
	}
	r = O
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if P != 0 {
		r = P
		goto j
	}
	l = r
k:
	if l != N {
		b = l
		goto g
	}
	e = l
l:
	w = l0 + 1656
	if e == w {
		goto m
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if v(d) < v(at) {
		goto n
	}
	aa = h + -1
	x = *I(p.Add(a, v(u(L))+4))
	R = l0 + 1656
	if x == R {
		U = x
		goto d
	}
	c = x
o:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(aa) < v(au) {
		goto p
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(aa) < v(av) {
		U = c
		goto d
	}
p:
	S = *I(p.Add(a, v(u(c))+4))
	if S == 0 {
		goto q
	}
	y = S
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if T != 0 {
		y = T
		goto r
	}
	n = y
s:
	if n != R {
		c = n
		goto o
	}
	f = n
t:
	if f == w {
		goto u
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	if v(aw) < v(h) {
		goto v
	}
	W = *I(p.Add(a, v(u(f))+4))
	if W == 0 {
		goto w
	}
	C = W
x:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if X != 0 {
		C = X
		goto x
	}
	g = C
y:
	if g == w {
		goto z
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	if v(ax) < v(h) {
		goto A
	}
z:
	if e == g {
		goto b
	}
	o = e
B:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 1))))
	if ah == 1 {
		goto C
	}
	Y = *I(p.Add(a, v(u(o))+4))
	if Y == 0 {
		goto D
	}
	F = Y
E:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if Z != 0 {
		F = Z
		goto E
	}
	K = F
F:
	if K != g {
		o = K
		goto B
	}
b:
	m.G0 = k + 16
	return
a:
	return
C:
	Fn58989(m, 475480, 507661, 713)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn58989(m, 259370, 338192, 207)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 260838, 338192, 204)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 1470584, 338192, 203)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 259784, 338192, 200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1470563, 338192, 199)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 260922, 338192, 193)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 843754, 338192, 192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = Q
	goto l
i:
	s = b
G:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != ae {
		s = t
		goto G
	}
	l = t
	goto k
d:
	f = U
	goto t
q:
	z = c
H:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if z != af {
		z = A
		goto H
	}
	n = A
	goto s
w:
	D = f
I:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != ag {
		D = E
		goto I
	}
	g = E
	goto y
D:
	G = o
J:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != ai {
		G = H
		goto J
	}
	K = H
	goto F
}
func Fn57595(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, e, C, d, D, E, o, F, f, G, q, r, g, H, s i
	var t, w, x, y, K, h, L, N, O, P, Q, R, S, T, V, W i
	var X, l, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c, ai, aj, ak i
	var al, n, z, am j
	_, _, _, _, _, _, _, _ = D, N, P, S, Z, ab, ad, af
	A = m.G0
	b = A - 160
	m.G0 = b
	e = b + 4
	C = m.G4
	d = 1
e:
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18424820, 4)))
	o = 1
	*I(p.Add(a, k[67])) = E + o
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 18470408, 1))))
	if F != o {
		goto f
	}
	f = Fn9119(m, l0)
	a = m.M
	if f != 0 {
		goto g
	}
	r = 0
h:
	x = r
i:
	if x == 0 {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	switch y + -27 {
	case 0:
		goto k
	case 1:
		goto b
	case 2:
		goto l
	default:
	}
	if y != 46 {
		goto b
	}
	if 1000 <= u(d) {
		goto m
	}
	K = base.I32_rem_u_s(d&65535, i(100))
	if K != 0 {
		goto n
	}
	h = Fn52838(m, b, 2, 12598)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150336
	N = Fn9639(m, e, 1548836, 9)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = Fn9639(m, e, 346402, 28)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	af = Fn59015(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 200000000
	ah = m.G0
	c = ah - 16
	m.G0 = c
	n = *J(p.Add(a, u(b)))
	if n < 1 {
		goto d
	}
	z = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	am = z*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(am)
	ai = m.G1
o:
	aj = Fn9094(m, c, c)
	a = m.M
	if aj != -1 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+28)), 0, 4)))
	if ak == 27 {
		goto o
	}
d:
	m.G0 = c + 16
p:
	d = d + 1
	goto e
f:
	g = Fn9132(m, l0)
	a = m.M
	if g != 0 {
		goto q
	}
	w = 0
r:
	x = w
	goto i
g:
	G = m.G1
	if f == 76 {
		goto s
	}
	q = f
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = q
	r = -1
	goto h
s:
	q = 8
	goto t
q:
	H = m.G1
	s = 28
	if g == 76 {
		goto u
	}
	t = g
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(H+s)), 0, 4))) = t
	w = -1
	goto r
u:
	t = s
	goto v
l:
	l = Fn52838(m, b, 1, 13622)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 2866
	*I(p.Add(a, v(u(b))+152)) = 515009
	Z = Fn9639(m, e, 1249823, 31)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto w
	}
	ad = Fn59017(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 1999 < u(d) {
		goto x
	}
	goto p
b:
	Fn58989(m, 0, 515009, 2877)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 160
	return 1
m:
	Fn58989(m, 1081354, 515009, 2853)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	R = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = Fn59015(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
x:
	Fn58989(m, 1081304, 515009, 2873)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.ExcPending = 0
	m.G0 = b
	ab = Fn59017(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, h, z, k, W, X, l, n, c, A, f, g, B, C, Y, Z i
	var D, o, q, r, d, E, F, G, aa, ab, ac, H, s, t, e, K i
	var ad, ae, b, w, L, af, N, ag, O, P, ah, Q, ai, aj, R, S i
	var x, ak i
	var al, T, am, V j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	al = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(z)+24) <= v(al) {
		l = h
		n = z
		goto b
	}
	k = Fn59052(m, y, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	c = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l5
	*I(p.Add(a, v(u(c))+12)) = l4
	*I(p.Add(a, v(u(c))+8)) = l3
	*I(p.Add(a, v(u(c))+4)) = l2
	*I(p.Add(a, u(c))) = l1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if A != 0 {
		b = A
		goto e
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	T = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(B)+16) <= v(T) {
		o = B
		q = g
		r = g
		V = T
		goto f
	}
	C = Fn59052(m, f, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	D = *I(p.Add(a, v(u(f))+20))
	am = j(*U(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4))))
	o = Z
	q = C
	r = D
	V = am
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = o + 16
	d = q + o
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f
	*I(p.Add(a, v(u(d))+4)) = 24030
	*I(p.Add(a, v(u(d))+8)) = 24031
	E = 24032
	*I(p.Add(a, u(d))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if v(base.I64_extend_i32_u(F)+24) <= v(V) {
		H = E
		s = F
		t = r
		goto g
	}
	G = Fn59052(m, f, 20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	ac = *I(p.Add(a, u(d)))
	H = ac
	s = ab
	t = G
g:
	e = t + s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 34359738368
	K = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = s + K
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = K
	*I(p.Add(a, u(e))) = d
	ad = m.T0[H].(func(*base.Module, i, i) i)(m, d, 192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(e))+4)) = ad
	b = e
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(L) <= u(w) {
		goto h
	}
	af = *I(p.Add(a, v(u(b))+4))
	R = w
	S = af
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, S+x*R, c, x)
j:
	ak = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = ak + 1
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + 24
	c = l + n
	goto d
c:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = k
	n = X
	goto b
a:
	return
h:
	N = *I(p.Add(a, u(b)))
	ag = *I(p.Add(a, v(u(b))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	P = L << 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Q = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, N, ag, O*w, O*P)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = P
	*I(p.Add(a, v(u(b))+4)) = Q
	aj = *I(p.Add(a, v(u(b))+8))
	R = aj
	S = Q
	goto i
}
func Fn57829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, d, w, W, X, x, g, Y, Z, y, k, f, h, z, A, aa i
	var ab, B, l, n, o, c, C, D, E, ac, ad, ae, q, r, F, e i
	var af, ag, b, s, G, ah, H, ai, K, L, aj, N, ak, al, O, t i
	var am, P, an, ao, ap, aq, Q, R i
	var S, ar, T j
	if l0 != 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 12, 4)))
	k = V
d:
	if k != 0 {
		b = k
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	S = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(z)+16) <= v(S) {
		l = h
		n = z
		o = h
		T = S
		goto f
	}
	A = Fn59052(m, f, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	B = *I(p.Add(a, v(u(f))+20))
	ar = j(*U(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4))))
	l = A
	n = ab
	o = B
	T = ar
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + 16
	c = l + n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+4)) = 24030
	*I(p.Add(a, v(u(c))+8)) = 24031
	C = 24032
	*I(p.Add(a, u(c))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if v(base.I64_extend_i32_u(D)+24) <= v(T) {
		q = D
		r = o
		F = C
		goto g
	}
	E = Fn59052(m, f, 20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	ae = *I(p.Add(a, u(c)))
	q = ad
	r = E
	F = ae
g:
	e = r + q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 34359738368
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = q + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 8
	*I(p.Add(a, u(e))) = c
	af = m.T0[F].(func(*base.Module, i, i) i)(m, c, 64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = e
	*I(p.Add(a, v(u(e))+4)) = af
	b = e
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(G) <= u(s) {
		goto h
	}
	ah = *I(p.Add(a, v(u(b))+4))
	O = ah
	t = s
i:
	*I(p.Add(a, v(u(b))+8)) = t + 1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	P = O + am*t
	if l1 == 0 {
		Q = l2
		goto j
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ao = Fn9478(m, l2)
	a = m.M
	ap = Fn59051(m, an, l2, ao+1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = ap
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	R = P
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = l3
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if w == 0 {
		b = d
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	X = *I(p.Add(a, v(u(d))+4))
	x = w
	g = X
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Z = Fn9471(m, Y, l2)
	a = m.M
	if Z == 0 {
		R = g
		goto k
	}
	y = x + -1
	if y != 0 {
		x = y
		g = g + W
		goto l
	}
	k = d
	goto d
a:
	return
h:
	H = *I(p.Add(a, u(b)))
	ai = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	L = G << 1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	N = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, H, ai, K*s, K*L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, v(u(b))+4)) = N
	al = *I(p.Add(a, v(u(b))+8))
	O = N
	t = al
	goto i
}
func Fn58351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ab, b, o, ac, q, ad, D, ae, E, af, F, ag, G, J, ah i
	var c, r, ai, aj, K, L, ak, s, t, al, am, N, an, O, ao, P i
	var d, ap, w, e, Q, f, g, aq, k, ar, as, at, au, av, aw, l i
	var ax, ay, az, aA, aB, aC, aD, aE, x, aF, y, aG, R, aH, S, aI i
	var T, aJ, U, V, aK, n, z, aL, aM, W, X, aN, A, Y, aO, aP i
	var aQ, aR, aS, aT, aU, Z, aV, aW, aX, aY, aa, aZ, a0, a1, a2 i
	var a3 j
	_, _, _, _, _, _, _, _, _, _ = ar, at, av, ay, aB, aD, aO, aT, aX, a0
	C = 0
	ab = m.G0
	b = ab - 160
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 49, 1))))
	if ac&128 != 0 {
		goto h
	}
	q = -3
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	D = i(u(ad)>>10) & 1023
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if ae&64 == 0 {
		goto j
	}
	E = -1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	F = af & 1023
	if F == 0 {
		s = E
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	G = 24
	J = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	c = ah
	r = J
k:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	if ai&4095 != 0 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aj != ag+q*G+D*G+J {
		goto f
	}
	t = r
l:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if al&4 == 0 {
		d = t
		goto m
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	N = am + t*12
	an = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 2))))
	if ao&4095 != 0 {
		goto n
	}
	P = O & 32767
o:
	d = P
m:
	if d == 0 {
		w = C
		goto p
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3+d<<2)), 8, 4)))
	w = ap & 268435455
p:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3+d<<2+12)), 0, 4)))
	if 0 <= e {
		goto q
	}
	f = -1
d:
	g = Fn52838(m, b+8, 1, 12854)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	k = g + 4
	ar = Fn9639(m, k, 1519647, 29)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn8123(m, k, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9639(m, k, 1510695, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = Fn54261(m, k, l2+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9639(m, l, 1524434, 10)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l2))+20))
	aB = Fn54262(m, l, aA+20)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9639(m, l, 1515398, 15)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l2))+20))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 49, 1))))
	if aF&128 != 0 {
		goto r
	}
	y = -3
s:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	R = i(u(aG)>>10) & 1023
	aH = i(*B(p.Add(a, v(u(l2))+32)))
	if aH&64 == 0 {
		goto t
	}
	S = -1
	aI = *I(p.Add(a, v(u(l2))+40))
	T = aI & 1023
	if T == 0 {
		A = S
		goto e
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	U = 24
	V = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	n = aK
	z = V
u:
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 2))))
	if aL&4095 != 0 {
		goto g
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aM != aJ+y*U+R*U+V {
		goto g
	}
	Y = z
v:
	aO = Fn8123(m, l, Y)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn58353(m, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aX = Fn59015(m, aQ)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	Fn57947(m, aa, l1, l3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = Fn9415(m, 10, aa)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Fn58989(m, 0, 512284, 2477)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = -2
	goto i
c:
	t = s
	goto l
j:
	L = 0
	ak = Fn54283(m, l2, D+C+q, L, L)
	a = m.M
	s = ak
	goto c
f:
	K = r + 1
	if F != K {
		c = c + 12
		r = K
		goto k
	}
	s = E
	goto c
n:
	P = i(u(O) >> 16)
	goto o
w:
	Z = l1 + w
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 94, 4))) = aV
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z+4)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+98)), 0, 2))) = h(aW)
	m.G0 = b + 160
	return
q:
	if e&536870912 != 0 {
		f = -2
		goto d
	}
	if e&268435456 != 0 {
		f = -5
		goto d
	}
	Q = e&268435455 - w
	if Q == 6 {
		goto w
	}
	f = Q
	goto d
b:
	return
a:
	aS = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = Fn59015(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
r:
	y = -2
	goto s
e:
	Y = A
	goto v
t:
	X = 0
	aN = Fn54283(m, l2, R+0+y, X, X)
	a = m.M
	A = aN
	goto e
g:
	W = z + 1
	if T != W {
		n = n + 12
		z = W
		goto u
	}
	A = S
	goto e
}
func Fn58874(m *base.Module, l0 int32) {
	a := m.M
	var r, c, s, f, t, d, w, x, y, z, A, C, D, E, F, G i
	var H, K, L, N, O, l, P, Q, R, n, S, T, h, V, W, X i
	var g, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, k, aq, ar, as, at i
	var o, q, au, av j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, y, A, D, F, K, N, Q, V, Z, ac, ae, ah, aj, am, ao
	_ = as
	r = m.G0
	c = r - 160
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 239, 1))))
	if s != 1 {
		goto d
	}
	f = Fn52838(m, c+8, 1, 13027)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	d = f + 4
	w = Fn9639(m, d, 1476303, 15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn8133(m, d, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn9639(m, d, 1553880, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *J(p.Add(a, v(u(l0))+48))
	if o == 0 {
		goto e
	}
	q = o
f:
	D = Fn8127(m, d, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn9639(m, d, 1007662, 50)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	N = Fn59015(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	Fn58877(m, l, l0, 600)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9415(m, 10, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if n == 0 {
		goto g
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6321, 1))))
	if S != 0 {
		goto d
	}
g:
	T = i(*B(p.Add(a, v(u(l0))+239)))
	if T == 0 {
		goto d
	}
	h = 0
	*B(p.Add(a, v(u(l0))+239)) = b(h)
	*I(p.Add(a, v(u(l0))+240)) = h
	V = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18426988), 4))), base.Ui32(i(1))))
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	if W != 0 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if X == 0 {
		goto i
	}
h:
	g = Fn52838(m, c+8, 1, 13028)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	e = g + 4
	Z = Fn9639(m, e, 1513178, 60)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l0))+280))
	ac = Fn8119(m, e, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = Fn9639(m, e, 1513355, 35)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	ah = Fn8119(m, e, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = Fn9639(m, e, 1409169, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	ao = Fn59015(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	Fn58877(m, k, l0, 600)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn59095(m, k, l0, 504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9415(m, 10, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	*I(p.Add(a, v(u(l0))+232)) = 0
	m.G0 = c + 160
	return
a:
	return
b:
	H = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn59015(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
e:
	q = base.I64_extend_i32_u(l0) | 281474976710656
	goto f
c:
	al = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn59015(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
}
func Fn60029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, ax, d, Q, e, ay, az, R, S, aA, l, aB, c, T, aC, aD i
	var aE, f, aF, U, aG, aH, V, W, X, D, g, E, n, Y, Z, aa i
	var ab, r, s, ac, ad, aI, t, ae, F, af, G, h, H, o, ag, ah i
	var ai, aj, w, x, ak, al, aJ, am, aK, y, aL, an, ao, K, k, L i
	var q, ap, aq, ar, as, z, A, at, au, aM, C, aN, aO, N, aP, aQ i
	var aR, aS, aT, aU, aV, aW, av, aX, aY, aZ, a0, a1, a2, O i
	var aw j
	_, _, _, _, _, _ = aD, aG, aR, aV, aX, aZ
	P = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if P < ax {
		O = P
		goto d
	}
	d = l0 + 80
	Q = 0
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		O = Q
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != ay {
		goto k
	}
	az = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = az
l:
	aB = Fn9478(m, e)
	a = m.M
	c = aB
m:
	if c == 0 {
		goto h
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = T
	aC = *I(p.Add(a, v(u(l0))+80))
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(T)
	aD = Fn59301(m, d, e, c, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+80))
	aF = Fn9478(m, f)
	a = m.M
	U = Fn9485(m, f, 47, aF+1)
	a = m.M
	aG = base.B2i32(c < 4)
	if c < 4 {
		goto b
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if aH&255 == 0 {
		goto b
	}
	V = f + c
	W = *I(p.Add(a, v(u(l0))+12))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+-4)), 0, 1))))
	if X != 0 {
		goto n
	}
	ac = W
	ad = 0
o:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if ad-aI != 0 {
		goto b
	}
	if U != 0 {
		goto p
	}
	t = f
q:
	ae = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, v(u(l0))+20))
	if F != 0 {
		goto r
	}
	am = 0
s:
	if am != 0 {
		goto b
	}
	aK = Fn9478(m, t)
	a = m.M
	if aK == F+4 {
		goto i
	}
b:
	y = f + c
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-1)), 0, 1))))
	if aL == 47 {
		goto t
	}
	if c < 4 {
		goto u
	}
	an = 100332
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-4)), 0, 1))))
	if ao != 0 {
		goto v
	}
	at = an
	au = 0
w:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if au-aM == 0 {
		goto h
	}
u:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if C == 0 {
		goto c
	}
	if c <= C {
		goto c
	}
	aN = *I(p.Add(a, v(u(l0))+136))
	aO = Fn9471(m, y-C, aN)
	a = m.M
	if aO != 0 {
		goto c
	}
	N = c - C
	aP = *I(p.Add(a, v(u(l0))+132))
	if aP <= N {
		goto c
	}
	*I(p.Add(a, v(u(l0))+132)) = N
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 1))) = b(aQ)
c:
	aR = Fn59302(m, d, 47, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
t:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	aV = Fn59301(m, d, aT+1, aU+-1, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+16))
	if av == 0 {
		goto i
	}
	if av < 5 {
		goto x
	}
	aX = Fn59307(m, d, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
x:
	aw = *J(p.Add(a, v(u(l0))+12))
	aZ = Fn59301(m, d, base.I32_wrap_i64(aw), base.I32_wrap_i64(j(v(aw)>>32)), l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	return a1
d:
	return O
y:
	O = Q
	goto d
z:
	*I(p.Add(a, v(u(l0))+4)) = l + 1
	c = l - e
	goto m
k:
	R = 58
	S = Fn9470(m, e, R)
	a = m.M
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if aA == R {
		goto A
	}
	l = 0
B:
	*I(p.Add(a, v(u(l0))+4)) = l
	if l != 0 {
		goto z
	}
	goto l
A:
	l = S
	goto B
h:
	a2 = *I(p.Add(a, u(l0)))
	if a2 != 0 {
		goto j
	}
	goto y
a:
	return 0
n:
	D = V + -3
	g = W
	E = 3
	n = X
C:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n&255 != Y {
		r = g
		s = n
		goto e
	}
	if Y == 0 {
		r = g
		s = n
		goto e
	}
	if E == 0 {
		r = g
		s = n
		goto e
	}
	Z = 1
	aa = g + Z
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ab != 0 {
		D = D + Z
		g = aa
		E = E + -1
		n = ab
		goto C
	}
	r = aa
	s = 0
e:
	ac = r
	ad = s & 255
	goto o
p:
	t = U + 1
	goto q
r:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if af != 0 {
		goto D
	}
	ak = ae
	al = 0
E:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	am = al - aJ
	goto s
D:
	G = t + 1
	h = ae
	H = F + -1
	o = af
F:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o&255 != ag {
		w = h
		x = o
		goto f
	}
	if ag == 0 {
		w = h
		x = o
		goto f
	}
	if H == 0 {
		w = h
		x = o
		goto f
	}
	ah = 1
	ai = h + ah
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aj != 0 {
		G = G + ah
		h = ai
		H = H + -1
		o = aj
		goto F
	}
	w = ai
	x = 0
f:
	ak = w
	al = x & 255
	goto E
v:
	K = y + -3
	k = an
	L = 3
	q = ao
G:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if q&255 != ap {
		z = k
		A = q
		goto g
	}
	if ap == 0 {
		z = k
		A = q
		goto g
	}
	if L == 0 {
		z = k
		A = q
		goto g
	}
	aq = 1
	ar = k + aq
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if as != 0 {
		K = K + aq
		k = ar
		L = L + -1
		q = as
		goto G
	}
	z = ar
	A = 0
g:
	at = z
	au = A & 255
	goto w
}
func Fn60402(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, K, L, N, O, l, P, n, o, Q, q, d, e, r, R, s i
	var b, t, w, f, x, y, S, z, T, V, g, A, W, C, X, Y i
	var Z, D, aa, E, ab, ac, ad, h, F, ae, af, ag, ah, ai, c, aj i
	var G, ak, J i
	_ = ad
	j = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j < K {
		J = j
		goto e
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18527460), 4)))))
	if L == 2 {
		goto c
	}
	N = Fn60174(m, 18527460)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	if l < 1 {
		goto f
	}
	P = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18527468, 4))) = P
	c = l
b:
	*I(p.Add(a, k[68])) = c
	Fn60175(m, 18527460)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = *I(p.Add(a, u(l0)))
	J = base.B2i32(ak < 1)
e:
	return J
c:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18527464, 4)))
	if G < 1 {
		goto d
	}
	*I(p.Add(a, u(l0))) = G
	goto d
a:
	return 0
f:
	n = 0
	o = Fn60035(m, n, 50374, 56907, 24916, n, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18527468, 4))) = o
	q = *I(p.Add(a, u(l0)))
	if 0 < q {
		c = q
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	r = 8
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if R != 0 {
		goto g
	}
	s = e
h:
	b = d + s&65535
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if !(11 < t) {
		w = 3
		*I(p.Add(a, u(l0))) = w
		c = w
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	x = t << 2
	y = f - x
	if y < 16 {
		goto i
	}
	S = 0
	z = -1
	T = Fn60020(m, z, z, b+x, y, S, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, k[69])) = T
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	A = g - f
	if A < 16 {
		goto j
	}
	W = 0
	C = -1
	X = Fn60020(m, C, C, b+f, A, W, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, k[70])) = X
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = Z - g
	if D < 16 {
		goto k
	}
	aa = 0
	E = -1
	ab = Fn60020(m, E, E, b+g, D, aa, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, k[71])) = ab
k:
	ad = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	*I(p.Add(a, k[72])) = i(u(h) >> 24)
	F = 255
	*I(p.Add(a, k[73])) = i(u(h)>>16) & F
	*I(p.Add(a, k[74])) = i(u(h)>>8) & F
	Fn60173(m, 18526348)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	*I(p.Add(a, k[75])) = 24917
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(18526372), 4)))))
	Fn8040(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, u(l0)))
	c = ai
	goto b
g:
	s = e<<(uint(r)%32) | i(u(e)>>(uint(r)%32))
	goto h
}
func Fn61004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, Z, c, o, q, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, g, an, ao, ap, aq, ar, r, as, at, au, av, aw, s, t i
	var ax, ay, az, k, w, aA, aB, x, aC, b, aD, y, aE, aF, z, A i
	var C, E, aG, aH, aI, aJ, G, K, aK, aL i
	var aM, aN, L, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, h, N, O j
	var P, e, l, aY, aZ j
	var Q, R, V f
	var W, X, Y d
	_, _, _, _, _ = af, ak, at, aG, aK
	n = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 308, 4)))
	if q == n {
		goto f
	}
	aM = *J(p.Add(a, v(u(o))+152))
	if base.I32_wrap_i64(j(v(aM)>>(uint(base.I64_extend_i32_u(q+-1))%64)))&1 != 0 {
		goto g
	}
f:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if aa&32 != 0 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4)))
	*I(p.Add(a, u(c))) = ab
	Fn60822(m, l0, 1555720, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	return
g:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 170, 1))))
	if ad&66 != 0 {
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4)))
	*I(p.Add(a, v(u(c))+32)) = ae
	af = Fn9414(m, 1562310, c+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	ah = Fn61095(m, l1, -1, c+44)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto i
	}
	Fn60820(m, l0, 442680, 0)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto d
	}
a:
	return
i:
	ak = Fn61058(m, l1, 7, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 8))) = -1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 300, 4)))
	*I(p.Add(a, v(u(l1))+300)) = am | 16
	g = *I(p.Add(a, v(u(c))+44))
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 308, 4)))
	ap = Fn61147(m, l1, g, ao+-1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto j
	}
	ar = m.G1
	r = ar + 496
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if as == 137 {
		goto k
	}
	at = Fn61058(m, l1, 8, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 528, 4)))
	if aw&1 != 0 {
		goto l
	}
	s = 0
m:
	if g != 0 {
		goto n
	}
	t = 0
o:
	Fn9058(m, g+t)
	a = m.M
	ax = *I(p.Add(a, u(r)))
	*I(p.Add(a, v(u(c))+16)) = ax
	Fn60820(m, l0, 442536, c+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
e:
	aG = Fn61058(m, l1, 8, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 528, 4)))
	if aJ&1 != 0 {
		goto p
	}
	G = 0
q:
	if g != 0 {
		goto r
	}
	K = 0
s:
	Fn9058(m, g+K)
	a = m.M
	aK = Fn61003(m, l0, l1, 8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
j:
	k = *I(p.Add(a, u(l1)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 8)))
	w = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 412, 4)))
	aB = *I(p.Add(a, v(u(w))+308))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aB*68+-36)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	b = g + aC
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 1))))
	switch aD + -2 {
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
	default:
		P = 0
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	}
F:
	e = P
b:
	if v(e) < v(L) {
		goto G
	}
	l = e
H:
	*J(p.Add(a, v(u(k))+96)) = l
	if l2 != 0 {
		goto e
	}
	C = k + 96
	aY = *J(p.Add(a, u(l0)))
	if v(l) < v(aY) {
		goto I
	}
	E = C
J:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aZ
	goto e
k:
	if l2 != 0 {
		goto e
	}
	az = *I(p.Add(a, u(l1)))
	aN = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 96, 8))) = aN
	goto e
l:
	s = -24
	goto m
n:
	t = s
	goto o
c:
	N = 0
	if N < h {
		goto K
	}
	O = N
L:
	P = O
	goto F
E:
	aX = j(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = aX
	goto c
B:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	e = aW
	goto b
A:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = aV
	goto c
x:
	W = d(0)
	X = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_le(X, W) != 0 {
		goto M
	}
	Y = X
N:
	e = base.I64_trunc_sat_f64_u(Y)
	goto b
w:
	Q = f(0)
	R = *F(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if base.F32_le(R, Q) != 0 {
		goto O
	}
	V = R
P:
	e = base.I64_trunc_sat_f32_u(V)
	goto b
D:
	aT = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	aU = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	e = aT | aU<<16
	goto b
C:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aE = i(*B(p.Add(a, u(b))))
	aF = i(*B(p.Add(a, v(u(b))+1)))
	z = y&255<<16 | aE | aF<<8
	if y < 0 {
		goto Q
	}
	A = z
R:
	h = base.I64_extend_i32_s(A)
	goto c
z:
	aS = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	e = aS
	goto b
v:
	aR = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	h = aR
	goto c
y:
	aQ = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	e = aQ
	goto b
u:
	aP = j(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	h = aP
	goto c
t:
	aO = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = aO
	goto b
Q:
	A = z | -16777216
	goto R
O:
	V = Q
	goto P
M:
	Y = W
	goto N
K:
	O = h
	goto L
G:
	l = L
	goto H
I:
	E = l0
	goto J
p:
	G = -24
	goto q
r:
	K = G
	goto s
}
func Fn61045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, f, O, P, Q, l, n, R, S, T, V, W, X, Y, Z i
	var aa, ab, ac, ad, g, e, o, h i
	var q, ae, af, ag, c, r, s, t, w, x, y, z, ah, A, d, B j
	var C, D, E, F, G, H, ai, aj, k, ak, K, al, am, L, an j
	N = m.G0
	b = N - 80
	m.G0 = b
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 8)))
	if q != ae {
		goto e
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, v(u(f))+88)) = af
	k = q
	g = f
f:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	K = -1
	*J(p.Add(a, v(u(g))+80)) = ak + K
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = al + K
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	L = j(*U(p.Add(a, v(u(l1))+28)))
	*J(p.Add(a, v(u(e))+16)) = am - L
	o = 0
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	if an != k {
		h = o
		goto c
	}
	*J(p.Add(a, v(u(l0))+232)) = k + L
	h = o
c:
	m.G0 = b + 80
	return h
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	P = Fn61044(m, b+8, O, ag)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P&4 == 0 {
		goto b
	}
	c = *J(p.Add(a, v(u(l1))+48))
	r = 56
	s = 65280
	t = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	*J(p.Add(a, v(u(b))+12)) = c<<(uint(r)%64) | c&s<<(uint(t)%64) | (c&w<<(uint(x)%64) | c&y<<(uint(z)%64)) | (j(v(c)>>(uint(z)%64))&y | j(v(c)>>(uint(x)%64))&w | (j(v(c)>>(uint(t)%64))&s | j(v(c)>>(uint(r)%64))))
	l = 8
	n = 4
	ah = *J(p.Add(a, v(u(l1))+56))
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 512, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, j, i) i)(m, l0, b+l|n, l, ah+4, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	A = *J(p.Add(a, v(u(l1))+48))
	if A == -1 {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+292))
	X = Fn61044(m, b+8, W, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X&4 == 0 {
		goto b
	}
	d = *J(p.Add(a, v(u(l1))+56))
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*J(p.Add(a, v(u(b))+20)) = d<<(uint(B)%64) | d&C<<(uint(D)%64) | (d&E<<(uint(F)%64) | d&G<<(uint(H)%64)) | (j(v(d)>>(uint(H)%64))&G | j(v(d)>>(uint(F)%64))&E | (j(v(d)>>(uint(D)%64))&C | j(v(d)>>(uint(B)%64))))
	ai = *J(p.Add(a, v(u(l1))+48))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 512, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i, j, i) i)(m, l0, b+20, 8, ai+12, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto d
	}
b:
	h = 1
	goto c
d:
	aj = *J(p.Add(a, v(u(l1))+40))
	ad = *I(p.Add(a, u(l0)))
	k = aj
	g = ad
	goto f
a:
	return 0
}
func Fn61158(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var K, d, e, f, g, h, L, N, O, k, l, n, o, q, P, Q i
	var R, S, T, V, W, X, Y, r, Z, aa, ab, ac, ad, ae, s, af j
	var ag, ah, ai, aj, t, w, b, x, y, z, A, C, D, E, F, c j
	var ak, G j
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4)))
	switch K + -2 {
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
	}
	Fn52199(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return -1
c:
	return G
a:
	Q = i(*B(p.Add(a, v(u(l0))+528)))
	if Q&5 == 0 {
		goto l
	}
	return c
j:
	w = -1
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	C = 24
	D = 4278190080
	E = 8
	F = b<<(uint(x)%64) | b&y<<(uint(z)%64) | (b&A<<(uint(C)%64) | b&D<<(uint(E)%64)) | (j(v(b)>>(uint(E)%64))&D | j(v(b)>>(uint(C)%64))&A | (j(v(b)>>(uint(z)%64))&y | j(v(b)>>(uint(x)%64))))
	if F == w {
		G = w
		goto c
	}
	c = F
	goto a
d:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	n = 8
	o = l<<(uint(n)%32) | i(u(l)>>(uint(n)%32))
	q = 65535
	if o&q == q {
		goto b
	}
	c = base.I64_extend_i32_u(o) & 65535
	goto a
e:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	O = i(*B(p.Add(a, u(l1))))
	k = L<<8 | N | O<<16
	if k == 16777215 {
		goto b
	}
	c = base.I64_extend_i32_u(k)
	goto a
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	h = d<<(uint(e)%32) | d&f<<(uint(g)%32) | (i(u(d)>>(uint(g)%32))&f | i(u(d)>>(uint(e)%32)))
	if h == -1 {
		goto b
	}
	c = base.I64_extend_i32_u(h)
	goto a
g:
	af = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	ah = j(*B(p.Add(a, v(u(l1))+2)))
	ai = j(*B(p.Add(a, v(u(l1))+1)))
	aj = j(*B(p.Add(a, u(l1))))
	t = af<<8 | ag | ah<<16 | ai<<24 | aj<<32
	if t == 1099511627775 {
		goto b
	}
	c = t
	goto a
h:
	Z = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	aa = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	ab = j(*B(p.Add(a, v(u(l1))+3)))
	ac = j(*B(p.Add(a, v(u(l1))+2)))
	ad = j(*B(p.Add(a, v(u(l1))+1)))
	ae = j(*B(p.Add(a, u(l1))))
	s = Z<<8 | aa | ab<<16 | ac<<24 | ad<<32 | ae<<40
	if s == 281474976710655 {
		goto b
	}
	c = s
	goto a
i:
	R = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	S = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	T = j(*B(p.Add(a, v(u(l1))+4)))
	V = j(*B(p.Add(a, v(u(l1))+3)))
	W = j(*B(p.Add(a, v(u(l1))+2)))
	X = j(*B(p.Add(a, v(u(l1))+1)))
	Y = j(*B(p.Add(a, u(l1))))
	r = R<<8 | S | T<<16 | V<<24 | W<<32 | X<<40 | Y<<48
	if r != 72057594037927935 {
		c = r
		goto a
	}
	goto b
k:
	return 0
l:
	ak = j(*U(p.Add(a, v(u(l0))+272)))
	G = c * ak
	goto c
}
func Fn62091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, E, f, g, ad, c, ae, F, x, G, H, J, af, o, K, L i
	var N, y, d, z, h, O, P, Q, R, q, r, S, T, ag, U, V i
	var A, e, C, j, W, X, Y, Z, s, t, aa, ab, ah, l, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, n, aC, aD, aE, aF, aG, D, w i
	ac = m.G0
	E = 16
	f = ac - E
	m.G0 = f
	g = Fn9478(m, l0)
	a = m.M
	ad = Fn9478(m, l1)
	a = m.M
	c = Fn52206(m, g+ad+14, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c
	F = 1
	if c == 0 {
		w = F
		goto c
	}
	x = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, x, l0, g)
g:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+g)), 0, 1))) = b(G)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	H = 58
	J = Fn9470(m, l1, H)
	a = m.M
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if af == H {
		goto h
	}
	o = G
i:
	if o == 0 {
		D = F
		goto d
	}
	K = 1
	if o-l1 != 5 {
		D = K
		goto d
	}
	L = 310933
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if N != 0 {
		goto j
	}
	S = L
	T = 0
k:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if T-ag == 0 {
		goto l
	}
	U = 880616
	V = i(*B(p.Add(a, u(l1))))
	if V != 0 {
		goto m
	}
	aa = U
	ab = 0
n:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if ab-ah != 0 {
		D = K
		goto d
	}
l:
	l = o + 1
	ai = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, 15078284, l, 213874)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto o
	}
	n = 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = n
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18699076, 4)))
	aE = Fn62092(m, aD, f+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		w = aC
		goto c
	}
	aG = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, aG)
	a = m.M
p:
	w = 1
c:
	m.G0 = f + 16
	return w
a:
	return 0
d:
	Fn9058(m, c)
	a = m.M
	w = D
	goto c
h:
	o = J
	goto i
j:
	y = l1 + 1
	d = L
	z = 4
	h = N
q:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h&255 != O {
		q = d
		r = h
		goto e
	}
	if O == 0 {
		q = d
		r = h
		goto e
	}
	if z == 0 {
		q = d
		r = h
		goto e
	}
	P = 1
	Q = d + P
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if R != 0 {
		y = y + P
		d = Q
		z = z + -1
		h = R
		goto q
	}
	q = Q
	r = 0
e:
	S = q
	T = r & 255
	goto k
m:
	A = l1 + 1
	e = U
	C = 4
	j = V
r:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if j&255 != W {
		s = e
		t = j
		goto f
	}
	if W == 0 {
		s = e
		t = j
		goto f
	}
	if C == 0 {
		s = e
		t = j
		goto f
	}
	X = 1
	Y = e + X
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if Z != 0 {
		A = A + X
		e = Y
		C = C + -1
		j = Z
		goto r
	}
	s = Y
	t = 0
f:
	aa = s
	ab = t & 255
	goto n
s:
	Fn9058(m, c)
	a = m.M
	goto p
o:
	am = *I(p.Add(a, k[76]))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i) i)(m, 15078284, l, 261683)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		n = 2
		goto b
	}
	aq = *I(p.Add(a, k[76]))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i) i)(m, 15078284, l, 256168)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		n = 3
		goto b
	}
	au = *I(p.Add(a, k[76]))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i) i)(m, 15078284, l, 341155)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		n = 4
		goto b
	}
	ay = *I(p.Add(a, k[76]))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i) i)(m, 15078284, l, 393115)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto s
	}
	n = 0
	goto b
}
func Fn63059(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, T, n, V, W, o, q, C, X, Y, d, Z, D, aa, r, ab i
	var ac, E, b, ad, F, e, ae, af, g, s, G, t, ag, w, x, ah i
	var ai, y, H, aj, ak, al, am, K, c, an, L, f, z, ao, ap, N i
	var O, aq, ar, as, at, P, au, A, av, aw i
	var h, Q, l, R j
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18695436, 4)))
	if T == S {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050368, 4)))
	*I(p.Add(a, v(u(l0))+v(k[77]))) = n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050372, 4)))
	*I(p.Add(a, v(u(l0))+v(k[78]))) = V
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(W) <= u(n) {
		goto d
	}
	o = n
j:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(o)>>6)&67108860, i(18574988), 4)))))
	if q == 0 {
		goto d
	}
	C = o & 255
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
	if u(X) <= u(C) {
		goto d
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	d = Y + C*3904
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if Z&3 != 2 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050376, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if aa == 0 {
		goto k
	}
	r = D + 40
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	ab = base.B2i32(h == 0)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	if ac != 1 {
		goto l
	}
	b = ab ^ 1
e:
	ad = *I(p.Add(a, v(u(r))+8))
	switch ad {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		F = 0
	}
r:
	e = F
b:
	if e == 0 {
		goto a
	}
k:
	ae = *I(p.Add(a, k[79]))
	af = *I(p.Add(a, v(u(l0))+v(k[78])))
	g = af
	s = ae
s:
	if u(s) <= u(g) {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+v(k[80])))
	t = G + 64
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1384, 1))))
	w = g
	x = g * 1456
t:
	if ag&1 != 0 {
		goto u
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1388, 4)))
	if u(ah) <= u(w) {
		goto a
	}
u:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1392, 4)))
	y = ai + x
	H = y + 48
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aj == 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if u(ak) < 2 {
		goto g
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8)))
	al = base.B2i32(l == 0)
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	if am != 1 {
		goto v
	}
	c = al ^ 1
f:
	an = *I(p.Add(a, v(u(t))+8))
	switch an {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
		L = 0
	}
B:
	f = L
c:
	if f != 0 {
		goto g
	}
	z = w + 1
	*I(p.Add(a, v(u(l0))+v(k[78]))) = z
	if u(z) < u(s) {
		w = z
		x = x + 1456
		goto t
	}
a:
	P = 0
	*I(p.Add(a, v(u(l0))+v(k[78]))) = P
	au = *I(p.Add(a, v(u(l0))+v(k[77])))
	A = au + 1
	*I(p.Add(a, v(u(l0))+v(k[77]))) = A
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(18574848), 4)))))
	if u(A) < u(av) {
		o = A
		goto j
	}
d:
	*I(p.Add(a, v(u(l0))+v(k[78]))) = 0
	aw = *I(p.Add(a, v(u(l0))+v(k[77])))
	*I(p.Add(a, v(u(l0))+v(k[77]))) = aw + 1
i:
	return 137
l:
	E = -1
	if h == 0 {
		b = E
		goto e
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	if v(h) < v(Q) {
		b = E
		goto e
	}
	b = base.B2i32(v(Q) < v(h))
	goto e
p:
	F = base.B2i32(0 < b)
	goto r
q:
	e = i(u(b) >> 31)
	goto b
o:
	e = base.B2i32(b < 1)
	goto b
n:
	e = base.B2i32(-1 < b)
	goto b
m:
	e = base.B2i32(b == 0)
	goto b
h:
	*I(p.Add(a, v(u(l0))+v(k[81]))) = N + 1
	at = *I(p.Add(a, v(u(l0))+v(k[77])))
	*I(p.Add(a, v(u(l0))+v(k[82]))) = at
	return 0
C:
	ao = Fn63057(m, l0, d, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto D
	}
	N = *I(p.Add(a, v(u(l0))+v(k[78])))
	if ao == 0 {
		goto h
	}
	O = N + 1
	*I(p.Add(a, v(u(l0))+v(k[78]))) = O
	aq = 0
	ar = *I(p.Add(a, k[79]))
	as = *I(p.Add(a, u(H)))
	if as == aq {
		goto a
	}
	g = O
	s = ar
	goto s
g:
	goto C
v:
	K = -1
	if l == 0 {
		c = K
		goto f
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	if v(l) < v(R) {
		c = K
		goto f
	}
	c = base.B2i32(v(R) < v(l))
	goto f
z:
	L = base.B2i32(0 < c)
	goto B
A:
	f = i(u(c) >> 31)
	goto c
y:
	f = base.B2i32(c < 1)
	goto c
x:
	f = base.B2i32(-1 < c)
	goto c
w:
	f = base.B2i32(c == 0)
	goto c
D:
	return 0
	goto h
}
func Fn64405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, f, D, n, ag, ah, ai, E, aj, ak, al, am, F, an, ao, ap i
	var G, o, aq, ar, as, K, L, q, N, r, s, at, g, O, au, av i
	var aw, ax, ay, l, az, P, Q, R, t, w, S, aA, x, T, c, aB i
	var aC, y, U, aD, aE, aF, V, aG, d, W, e, aH, aI, aJ, X, Y i
	var aK, aL, Z, aM, z, aN, aa, aO, ab, aP, ac, A, C, aQ, aR, ad i
	var aS, aT, aU, aV, aW, aX, aY, k i
	var aZ, ae j
	_, _ = aQ, aW
	af = m.G0
	f = af - 16
	m.G0 = f
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if D == 0 {
		goto h
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	if n == 0 {
		goto h
	}
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 2088, 8)))
	*J(p.Add(a, v(u(n))+2088)) = aZ + 1
h:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 64, 4)))
	ai = *I(p.Add(a, v(u(l0))+276))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah+ai<<3)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	m.T0[ak].(func(*base.Module, i, i))(m, f+4, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 120, 4)))
	ao = *I(p.Add(a, v(u(l0))+276))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao*112)), 32, 4)))
	if ap == 1 {
		goto i
	}
	k = 138
c:
	m.G0 = f + 16
	return k
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = 0
	goto c
b:
	ac = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	if ac == 0 {
		goto j
	}
	m.ExcPending = 1
a:
	return 0
i:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if G != 0 {
		goto k
	}
	o = 4
l:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0+492+o)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f+4+o)), 0, 4)))
	if aq == ar {
		k = 137
		goto c
	}
	if G != 0 {
		goto m
	}
	Fn52199(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto f
k:
	o = 8
	goto l
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		goto n
	}
	q = L
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if N != 0 {
		q = N
		goto o
	}
	g = q
p:
	*I(p.Add(a, v(u(l0))+500)) = g
	O = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 368, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	switch au {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	Fn52199(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto f
n:
	r = K
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r == at {
		r = s
		goto t
	}
	g = s
	goto p
s:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	ay = *I(p.Add(a, v(u(l0))+472))
	l = ay + 120
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	P = *I(p.Add(a, u(l)))
	if az == P {
		goto u
	}
	Q = 0
	R = P
	t = Q
	w = 12
	S = Q
v:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	x = aA + w
	T = x + -8
	c = R + t
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aB != 1 {
		goto w
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	y = l1 + aC
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aD != 1 {
		goto x
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	V = aE | U
y:
	*B(p.Add(a, u(y))) = b(V)
w:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	d = l1 + aG
	W = x + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	switch aH + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
	}
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = 1
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+Y)), 0, 1))))
	if aK != Y {
		goto D
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	Z = l1 + aL
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aM != 1 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 0
e:
	aa = S + 1
	aO = *I(p.Add(a, v(u(l))+4))
	ab = *I(p.Add(a, u(l)))
	if u(aa) < u((aO-ab)>>4) {
		R = ab
		t = t + 16
		w = w + 12
		S = aa
		goto v
	}
u:
	goto g
r:
	if O == 0 {
		goto g
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	base.MemoryCopy(m, l1, aw, O)
	goto g
q:
	Fn52199(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto f
x:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	V = aF & (U ^ -1)
	goto y
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	goto d
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	aI = i(u(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aI)
	aJ = i(u(e) >> 8)
	*B(p.Add(a, v(u(d))+1)) = b(aJ)
	goto d
A:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(e)
	goto d
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	goto d
D:
	z = *I(p.Add(a, u(W)))
	if z == 0 {
		goto e
	}
	if z == 0 {
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	base.MemoryCopy(m, l1+aN, X, z)
	goto e
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = X
	goto e
j:
	A = i(ae)
	m.G0 = f
	C = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 11577296
	*I(p.Add(a, u(C))) = 0
	aQ = Fn9026(m, A)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if ad != 2 {
		goto F
	}
	aS = Fn9042(m, A)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	Fn9043(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	k = aU
	goto c
F:
	if ad != 1 {
		goto G
	}
	aW = Fn9042(m, A)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	k = 128
	goto c
G:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
}
func Fn65200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var R, d, g, t, S, T, c, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, o, ah, ai, b, w, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, f, at, x, au, y, av, aw, l, ax, z, A, ay, az, k i
	var C, D, q, aA, E, aB, F, aC, r, s, aD, aE, aF, aG, aH, G i
	var e i
	var n, K, L, N, O, P, Q, aI, aJ, aK j
	_, _, _, _ = af, ao, ap, aI
	R = m.G0
	d = R - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	if l6 != 0 {
		goto l
	}
	g = d + 8
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		f = t
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn257(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = c
	if c != 0 {
		goto n
	}
	W = Fn2553(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = W
	e = 1
b:
	m.G0 = d + 16
	return e
e:
	Fn2549(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4))) = f
	x = m.T0[l4].(func(*base.Module, i) i)(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 0 < x {
		goto f
	}
	y = x
o:
	av = Fn65196(m, l1, y, d+12, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto p
	}
	r = -1
g:
	*I(p.Add(a, v(u(l1))+208)) = 0
	s = r
q:
	switch s + 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		e = s
		goto b
	}
l:
	g = l6
	goto m
a:
	return 0
n:
	if l3 == 0 {
		goto h
	}
	Y = Fn468(m, c, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto h
	}
	Fn2549(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	if l7 == 0 {
		goto i
	}
	ab = Fn269(m, c, 55, 0, l7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto i
	}
	ad = Fn2553(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = ad
	e = 1
	goto b
i:
	af = Fn255(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = 0
	if c == o {
		b = o
		goto j
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ah != 0 {
		b = o
		goto j
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1880, 4)))
	b = ai
j:
	if b == 0 {
		goto c
	}
	if l2 < 0 {
		goto c
	}
	n = base.I64_extend_i32_s(l2) * 1000000000
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 776, 4)))
	if w == 0 {
		goto t
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 492, 4)))
	ak = Fn4027(m, aj)
	a = m.M
	if ak != 0 {
		goto u
	}
v:
	ap = Fn283(m, c, S)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aI = Fn365(m, c, 131072)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, u(g))) = c
	as = *I(p.Add(a, v(u(d))+8))
	f = as
	goto e
c:
	goto v
k:
	goto c
t:
	*J(p.Add(a, v(u(b))+680)) = n
	O = *J(p.Add(a, v(u(b))+688))
	P = O + n
	if v(P) < v(O) {
		goto w
	}
	Q = P
x:
	*J(p.Add(a, v(u(b))+696)) = Q
	goto k
u:
	*J(p.Add(a, v(u(b))+680)) = n
	K = *J(p.Add(a, v(u(b))+688))
	L = K + n
	if v(L) < v(K) {
		goto y
	}
	N = L
z:
	*J(p.Add(a, v(u(b))+696)) = N
	al = *I(p.Add(a, v(u(b))+776))
	Fn465(m, al, b)
	a = m.M
	am = *I(p.Add(a, v(u(b))+776))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 492, 4)))
	ao = Fn4028(m, an)
	a = m.M
	goto k
y:
	N = -1
	goto z
w:
	Q = -1
	goto x
f:
	r = 0
	goto g
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 332, 1))))
	if ax != 0 {
		goto A
	}
	if l == 0 {
		goto B
	}
	if l == 1 {
		goto C
	}
	z = -1
D:
	s = z
	goto q
A:
	if l != 0 {
		goto E
	}
	A = 16
F:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 4)))
	az = m.G0
	k = az - 16
	m.G0 = k
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = 0
	aJ = *J(p.Add(a, u(l1)))
	*U(p.Add(a, v(u(k))+8)) = u(aJ)
	if 2 < u(l) {
		goto G
	}
	aK = j(base.Ui64(j(8590065665)) >> (uint(base.I64_extend_i32_u(l<<4)) % 64))
	*H(p.Add(a, v(u(k))+12)) = h(aK)
G:
	C = m.G4
	D = -1
H:
	q = Fn9072(m, k+8, 1, ay)
	a = m.M
	if -1 < q {
		goto I
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aA != 27 {
		goto d
	}
	E = D + 1
	aB = *I(p.Add(a, v(u(l1))+24))
	if E < aB {
		D = E
		goto H
	}
d:
	m.G0 = k + 16
	if 4294967293 < u(q+-1) {
		r = -1
		goto g
	}
	F = m.T0[l4].(func(*base.Module, i) i)(m, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if F < 1 {
		y = F
		goto o
	}
	goto f
B:
	e = -2
	goto b
C:
	z = -3
	goto D
E:
	A = 20
	goto F
I:
	if q != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 73
	goto d
s:
	aE = Fn281(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn65169(m, l1, 4, aE, f, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		e = 1
		goto b
	}
	if g == d+8 {
		e = 0
		goto b
	}
	G = 0
	*I(p.Add(a, u(g))) = G
	e = G
	goto b
r:
	Fn263(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, u(g))) = 0
	e = -1
	goto b
}
func Fn65477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, d, A, B, g, C, h, D, k, E, F, G, l, n i
	var H, K, L, o, q, r, s, N, t, O, P, Q, R, S, f, T i
	var c, w, e, x i
	var U, V j
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, u(l0)))
	A = base.I32_div_s(z-d, i(84))
	if u(A) < u(l3) {
		goto c
	}
	B = *I(p.Add(a, v(u(l0))+4))
	g = B - d
	C = base.I32_div_s(g, i(84))
	if u(l3) <= u(C) {
		goto d
	}
	h = l1 + g
	Fn65481(m, b+8, l1, h, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	E = Fn65479(m, l0, h, l2, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = E
b:
	m.G0 = b + 16
	return
d:
	Fn65481(m, b+8, l1, l2, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	T = m.G0
	c = T - 16
	m.G0 = c
	w = *I(p.Add(a, v(u(l0))+4))
	if f == w {
		goto f
	}
	e = w
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e + -68
	Fn65430(m, c+12)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = e + -80
	Fn65430(m, c+8)
	a = m.M
	x = e + -84
	if x != f {
		e = x
		goto g
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = f
	m.G0 = c + 16
	goto b
c:
	l = *I(p.Add(a, u(l0)))
	if l == 0 {
		goto h
	}
	Fn65470(m, l0, l)
	a = m.M
	n = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, n, H-n)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
h:
	if 51130564 <= u(l3) {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(K-L, i(84))
	q = o << 1
	if u(l3) < u(q) {
		goto j
	}
	r = l3
k:
	if u(o) < 25565281 {
		goto l
	}
	s = 51130563
m:
	Fn65468(m, l0, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	O = Fn65479(m, l0, l1, l2, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = O
	goto b
a:
	return
e:
	G = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = k
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
i:
	Fn65469(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = q
	goto k
l:
	s = r
	goto m
n:
	Q = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = t
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn65481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, s, f, g, h, t, w, j, k, l, x, y, n, o i
	var e, q, r i
	if l1 == l2 {
		q = l1
		r = l3
		goto b
	}
	c = 0
c:
	d = l3 + c
	b = l1 + c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	if l3 == l1 {
		goto d
	}
	f = 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	t = base.I32_div_s(h-g, i(84))
	Fn65477(m, d+f, g, h, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+j)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	x = base.I32_div_s(l-k, i(84))
	Fn65477(m, d+j, k, l, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = 28
	base.MemoryCopy(m, d+n, b+n, i(56))
	o = 84
	e = c + o
	if b+o != l2 {
		c = e
		goto c
	}
	q = l1 + e
	r = l3 + e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = r
	*I(p.Add(a, u(l0))) = q
	return
a:
	return
}
func Fn65497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aG, d, f, g, e, c, V, aH, aI, k, W, q, aJ, X, l, A i
	var Y, Z, C, aa, ab, ac, D, E, r, ad, aK, ae, aL, af, ag, aM i
	var ah, ai, aj, ak, aN, F, aO, s, al, G, am, aP, J, an, K, aQ i
	var aR, ao, L, aS, N, ap, O, aq, aT, P, ar, Q, aU, aV, aW, R i
	var t, aX, as, aY, at, au, aZ, av, w, x, y, z, a0 i
	var S, n, aw, ax, ay, T, az, aA, o, aB, aC, aD, U, aE, aF j
	aG = m.G0
	d = aG - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l4
	f = l1 + l2 + -1
	g = l3
	e = l4
	c = l1
f:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if V == 37 {
		goto g
	}
	if V == 0 {
		z = c
		goto a
	}
	if c == f {
		goto c
	}
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aH)
	aI = i(*B(p.Add(a, u(g))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(aI)
	ah = g
h:
	w = ah
	x = e
	y = c + 2
b:
	g = w + 1
	e = x
	c = y
	goto f
a:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(a0)
	m.G0 = d + 32
	return z - l1
c:
	z = f
	goto a
d:
	if u(f-c) <= 31 {
		z = c
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if A != 100 {
		goto i
	}
	S = base.I64_extend_i32_s(ai)
	aj = 16
	ak = d + aj
	aN = m.G0
	F = aN - aj
	m.G0 = F
	if -1 < S {
		n = S
		s = ak
		goto j
	}
	aO = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))) = b(aO)
	n = 0 - S
	s = d + 17
j:
	al = Fn65655(m, F+15, n)
	a = m.M
	G = s + al
	if al&1 != 0 {
		goto k
	}
	J = G
	ay = n
l:
	if u(J) <= u(s) {
		goto m
	}
	an = J
	T = ay
n:
	K = an + -2
	az = 100
	aA = base.I64_div_u_s(T, az)
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(T-aA*az)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))) = h(aQ)
	if u(s) < u(K) {
		an = K
		T = aA
		goto n
	}
m:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aR)
	m.G0 = F + 16
o:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aW == 0 {
		av = c
		goto p
	}
	R = d + 16
	t = c
q:
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aX)
	as = 1
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+as)), 0, 1))) = b(aY)
	at = t + 2
	au = R + as
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if aZ != 0 {
		R = au
		t = at
		goto q
	}
	av = at
p:
	w = l
	x = e + 4
	y = av
	goto b
g:
	k = g + 2
r:
	W = k + -1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if u((q+-48)&255) < 10 {
		goto e
	}
	if u(q+-45) < 2 {
		goto e
	}
	if q != 108 {
		goto s
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	X = aJ
	l = k
t:
	A = X & 255
	switch A + -115 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto d
	default:
	}
	if A == 100 {
		goto d
	}
v:
	if c == f {
		goto c
	}
	aM = 9472
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(aM)
	ah = l
	goto h
e:
	k = k + 1
	goto r
s:
	X = q
	l = W
	goto t
u:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = e + 4
	if Y != 0 {
		goto w
	}
	C = 1428874
x:
	aa = Fn9478(m, C)
	a = m.M
	ab = f - c
	ac = 1
	if u(aa<<(uint(ac)%32)) < u(ab) {
		goto y
	}
	D = i(u(ab)>>(uint(ac)%32)) + -1
z:
	if D == 0 {
		w = l
		x = Z
		y = c
		goto b
	}
	E = C
	r = c
	ad = D
A:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aK)
	ae = 1
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+ae)), 0, 1))) = b(aL)
	af = r + 2
	ag = ad + -1
	if ag != 0 {
		E = E + ae
		r = af
		ad = ag
		goto A
	}
	w = l
	x = Z
	y = af
	goto b
w:
	C = Y
	goto x
y:
	D = aa
	goto z
i:
	o = base.I64_extend_i32_u(ai)
	ao = 16
	L = d + ao
	aS = m.G0
	N = aS - ao
	m.G0 = N
	if !(-1 < o) {
	}
	ap = Fn65655(m, N+15, o)
	a = m.M
	O = L + ap
	if ap&1 != 0 {
		goto B
	}
	P = O
	aD = o
C:
	if u(P) <= u(L) {
		goto D
	}
	ar = P
	U = aD
E:
	Q = ar + -2
	aE = 100
	aF = base.I64_div_u_s(U, aE)
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(U-aF*aE)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))) = h(aU)
	if u(L) < u(Q) {
		ar = Q
		U = aF
		goto E
	}
D:
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aV)
	m.G0 = N + 16
	goto o
k:
	am = G + -1
	aw = 10
	ax = base.I64_div_u_s(n, aw)
	aP = base.I32_wrap_i64(n-ax*aw) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(aP)
	J = am
	ay = ax
	goto l
B:
	aq = O + -1
	aB = 10
	aC = base.I64_div_u_s(o, aB)
	aT = base.I32_wrap_i64(o-aC*aB) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(aT)
	P = aq
	aD = aC
	goto C
}
func Fn65812(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.M
	var c, r, d, s, t, D, E, w, e, f, F, x, y, G, H i
	var I, K, L, N, af, g, h, O, k, P, ag, Q, R, ah, S, T j
	var ai, V, W, l, n, a, o, X, z, Y, aj, Z, aa, A, ak, C j
	var ab, al, ac, q, ad, ae j
	if l0 == 0 {
		goto a
	}
	if u(l1) < 32 {
		goto a
	}
	c = l0
	I = l2
	K = l2 + 7046029288634856825
	L = l2 + -4417276706812531889
	N = l2 + 6983438078262162902
c:
	af = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
	g = -4417276706812531889
	h = 31
	O = base.I64_rotl(af*g+N, h)
	k = -7046029288634856825
	P = O * k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	Q = base.I64_rotl(ag*g+K, h)
	R = Q * k
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	S = base.I64_rotl(ah*g+I, h)
	T = S * k
	ai = *J(p.Add(b, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	V = base.I64_rotl(ai*g+L, h)
	W = V * k
	r = c + 32
	if u(r) < u(l0+l1+-31) {
		c = r
		I = T
		K = R
		L = W
		N = P
		goto c
	}
	l = -2381459717836149591
	n = 31
	a = -7046029288634856825
	o = -8796714831421723037
	d = r
	X = ((((base.I64_rotl(W, j(7))+base.I64_rotl(P, j(1))+base.I64_rotl(T, j(12))+base.I64_rotl(R, j(18))^base.I64_rotl(O*l, n)*a)*a+o^base.I64_rotl(V*l, n)*a)*a+o^base.I64_rotl(S*l, n)*a)*a+o^base.I64_rotl(Q*l, n)*a)*a + o
d:
	z = X + base.I64_extend_i32_u(l1)
	if d == 0 {
		q = z
		goto b
	}
	s = l1 & 31
	if 8 <= u(s) {
		goto e
	}
	A = z
	e = s
	f = d
f:
	if 4 <= u(e) {
		goto g
	}
	C = A
	F = f
	x = e
h:
	if x == 0 {
		q = C
		goto b
	}
	ab = C
	y = F
	G = x
i:
	al = j(*B(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 1))))
	ac = base.I64_rotl(al*2870177450012600261^ab, j(11)) * -7046029288634856825
	H = G + -1
	if H != 0 {
		ab = ac
		y = y + 1
		G = H
		goto i
	}
	q = ac
b:
	ad = (j(v(q)>>33) ^ q) * -4417276706812531889
	ae = (j(v(ad)>>29) ^ ad) * 1609587929392839161
	return j(v(ae)>>32) ^ ae
a:
	d = l0
	X = l2 + 2870177450012600261
	goto d
e:
	Y = z
	t = d
	D = s
j:
	aj = *J(p.Add(b, base.MemoryEA(m, v(u(t)), 0, 8)))
	Z = -7046029288634856825
	aa = base.I64_rotl(base.I64_rotl(aj*-4417276706812531889, j(31))*Z^Y, j(27))*Z + -8796714831421723037
	E = t + 8
	w = D + -8
	if 7 < u(w) {
		Y = aa
		t = E
		D = w
		goto j
	}
	A = aa
	e = w
	f = E
	goto f
g:
	ak = j(*U(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4))))
	C = base.I64_rotl(ak*-7046029288634856825^A, j(23))*-4417276706812531889 + 1609587929392839161
	F = f + 4
	x = e + -4
	goto h
}
func Fn65952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, l, t, w, x, y, c, z, A, C, D, E, j, d, X, Y i
	var F, o, e, Z, aa, G, b, n, J, K, L, N, O, f, P, Q i
	var R, S, T, k, g, ab, ac, U, q, h, ad, ae, V, r, W i
	s = l0 + (l3 - l1)
	if u(s) < u(l2) {
		goto f
	}
	l = l2
g:
	t = l + -3
	if u(t) <= u(l0) {
		j = l1
		d = l0
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w != x {
		goto h
	}
	y = 4
	c = 0
i:
	z = l0 + y + c
	if u(t) <= u(z) {
		goto j
	}
	A = c + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+y+c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if C == D {
		c = A
		goto i
	}
	b = i(u(base.I32_ctz(D^C))>>3) + A
b:
	if l1+b != l3 {
		W = b
		goto k
	}
	n = l0 + b
	J = l2 + -3
	if u(n) < u(J) {
		goto l
	}
	k = l4
	g = n
m:
	if u(l2+-1) <= u(g) {
		q = k
		h = g
		goto c
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if ab != ac {
		q = k
		h = g
		goto c
	}
	U = 2
	q = k + U
	h = g + U
c:
	if u(l2) <= u(h) {
		V = h
		goto n
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	V = h + base.B2i32(ad == ae)
n:
	r = V - n
d:
	W = r + b
k:
	return W
h:
	b = i(u(base.I32_ctz(x^w)) >> 3)
	goto b
a:
	if u(l+-1) <= u(d) {
		o = j
		e = d
		goto e
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if X != Y {
		o = j
		e = d
		goto e
	}
	F = 2
	o = j + F
	e = d + F
e:
	if u(l) <= u(e) {
		G = e
		goto o
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	G = e + base.B2i32(Z == aa)
o:
	b = G - l0
	goto b
f:
	l = s
	goto g
j:
	E = 4
	j = l1 + c + E
	d = l0 + c + E
	goto a
p:
	r = i(u(base.I32_ctz(L^K)) >> 3)
	goto d
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if K != L {
		goto p
	}
	N = 4
	O = l0 + b
	f = 0
q:
	P = O + N + f
	if u(J) <= u(P) {
		goto r
	}
	Q = f + 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4+N+f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if R == S {
		f = Q
		goto q
	}
	r = i(u(base.I32_ctz(S^R))>>3) + Q
	goto d
r:
	T = 4
	k = l4 + f + T
	g = O + f + T
	goto m
}
func Fn66023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, R, T, U, o, V, W, X, f, Y, Z, aa, q, ab, E, r i
	var ac, F, s, t, ad, ae, af, g, ag, ah, ai, w, aj, G, x, ak i
	var H, y, z, al, am, an, d, K, h, ao, k, ap, A, aq, ar, e i
	var as, at, L i
	var C, l, N, O, D, n, P, Q j
	_ = ap
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c&1 == 0 {
		o = l1
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	T = Fn66024(m, l2, 1, R&-4, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = T
c:
	if c&2 == 0 {
		f = o
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	W = Fn66024(m, l2, 2, V&-4, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = W
d:
	if c&16 == 0 {
		t = f
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(f) < u(Y) {
		q = f
		goto f
	}
	Z = Fn66231(m, l2, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
f:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	ab = 24
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ab)
	E = q + 1
	if 128 <= v(C) {
		goto g
	}
	s = E
	O = C
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(O)
	t = s + 1
e:
	if c&4 == 0 {
		g = t
		goto i
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ae = Fn66024(m, l2, 4, ad&-4, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = ae
i:
	if c&32 == 0 {
		z = g
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(g) < u(ag) {
		w = g
		goto k
	}
	ah = Fn66231(m, l2, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = ah
k:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	aj = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(aj)
	G = w + 1
	if 128 <= v(D) {
		goto l
	}
	y = G
	Q = D
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(Q)
	z = y + 1
j:
	if c&8 == 0 {
		d = z
		goto n
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	am = Fn66024(m, l2, 6, al&-4, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
n:
	K = *I(p.Add(a, v(u(l0))+4))
	if K&1 == 0 {
		L = d
		goto b
	}
	h = K & -2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 15, 1))))
	ap = base.B2i32(k < 0)
	if k < 0 {
		goto o
	}
	A = h + 4
p:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, v(u(h))+8))
	if k < 0 {
		goto q
	}
	e = k
r:
	if e <= aq-d {
		goto s
	}
	as = Fn66232(m, l2, A, e, d)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		return as
	}
a:
	return 0
g:
	r = E
	l = C
t:
	ac = base.I32_wrap_i64(l) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ac)
	F = r + 1
	N = j(v(l) >> 7)
	if 16383 < v(l) {
		r = F
		l = N
		goto t
	}
	s = F
	O = N
	goto h
l:
	x = G
	n = D
u:
	ak = base.I32_wrap_i64(n) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ak)
	H = x + 1
	P = j(v(n) >> 7)
	if 16383 < v(n) {
		x = H
		n = P
		goto u
	}
	y = H
	Q = P
	goto m
b:
	return L
o:
	A = ao
	goto p
s:
	if e == 0 {
		goto v
	}
	base.MemoryCopy(m, d, A, e)
v:
	L = d + e
	goto b
q:
	e = ar
	goto r
}
func Fn66277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, c, ab, C, ac, ad, k, ae, f, af, ag, ah, ai, aj, l, ak i
	var D, al, E, F, G, am, d, an, ao, K, ap, n, L, N, q, r i
	var O, aq, ar, as, e, at, au, P, av, o, Q, R, s, t, T, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ, g, aK i
	var U, V, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, W, x, y, X, aW, aX, aY, aZ, Y, z, A, Z, a0, a1 j
	var a2, a3 j
	_, _, _, _, _ = ak, ay, aF, aN, aS
	aa = m.G0
	c = aa - 80
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	k = m.T0[ad].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if -1 < k {
		goto e
	}
	f = Fn66335(m, c+16, 514409, 493)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i, i))(m, c+24, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	ak = base.B2i32(l < 0)
	if l < 0 {
		goto f
	}
	D = l
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = D
	al = *I(p.Add(a, v(u(c))+24))
	if l < 0 {
		goto h
	}
	E = c + 24
i:
	*I(p.Add(a, v(u(c))+72)) = E
	aU = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = aU
	F = 8
	G = c + F
	am = m.G0
	d = am - 32
	m.G0 = d
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aV
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = d + 16
	Fn66351(m, d+F, 7, base.I64_extend_i32_u(ao+20), K)
	a = m.M
	W = *J(p.Add(a, u(G)))
	*J(p.Add(a, u(d))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = W
	ap = Fn66350(m, 1, d, K)
	a = m.M
	if ap == 0 {
		goto j
	}
	x = *J(p.Add(a, v(u(d))+8))
	n = base.I32_wrap_i64(x)
	if n == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(d))+16))
	if u(L) < u(n) {
		goto b
	}
	if v(x) < 4294967296 {
		goto b
	}
	N = base.I32_wrap_i64(j(v(x) >> 32))
	q = n
	y = base.I64_extend_i32_s(L - (n + N))
	r = N
k:
	if r == 1 {
		goto l
	}
	X = 128
m:
	aW = X | y&127
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aW)
	O = r + -1
	if O != 0 {
		q = q + 1
		y = j(v(y) >> 7)
		r = O
		goto k
	}
b:
	aq = *I(p.Add(a, v(u(f))+4))
	aX = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 15244, 8))) = aX
n:
	m.G0 = d + 32
	*I(p.Add(a, v(u(c))+76)) = 40
	*I(p.Add(a, v(u(c))+72)) = 1548162
	aY = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, u(c))) = aY
	as = m.G0
	e = as - 32
	m.G0 = e
	at = *I(p.Add(a, v(u(f))+4))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aZ
	au = *I(p.Add(a, v(u(c))+4))
	P = e + 16
	Fn66351(m, e+8, 7, base.I64_extend_i32_u(au+20), P)
	a = m.M
	Y = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = Y
	av = Fn66350(m, 6, e, P)
	a = m.M
	if av == 0 {
		goto o
	}
	z = *J(p.Add(a, v(u(e))+8))
	o = base.I32_wrap_i64(z)
	if o == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(e))+16))
	if u(Q) < u(o) {
		goto c
	}
	if v(z) < 4294967296 {
		goto c
	}
	R = base.I32_wrap_i64(j(v(z) >> 32))
	s = o
	A = base.I64_extend_i32_s(Q - (o + R))
	t = R
p:
	if t == 1 {
		goto q
	}
	Z = 128
r:
	a0 = Z | A&127
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(a0)
	T = t + -1
	if T != 0 {
		s = s + 1
		A = j(v(A) >> 7)
		t = T
		goto p
	}
c:
	aw = *I(p.Add(a, v(u(f))+4))
	a1 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 15244, 8))) = a1
s:
	m.G0 = e + 32
	*I(p.Add(a, v(u(c))+72)) = k
	ay = Fn66330(m, f, c+72)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto t
	}
	aP = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aP {
		goto u
	}
	aQ = *I(p.Add(a, v(u(c))+24))
	aR = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
u:
	aS = Fn66336(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
v:
	m.G0 = c + 80
	return i(u(k^-1) >> 31)
e:
	if C < 0 {
		goto w
	}
	w = C
x:
	Fn66278(m, l1, k+w)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, u(l1)))
	aJ = i(*S(p.Add(a, v(u(l1))+11)))
	g = 0
	aK = base.AtomicLoad32_8u(m, g, i(23988332))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))) = b(g)
	*B(p.Add(a, v(u(c))+70)) = b(aK)
	*H(p.Add(a, v(u(c))+68)) = h(g)
	*I(p.Add(a, v(u(c))+64)) = g
	*I(p.Add(a, v(u(c))+28)) = g
	if aJ < g {
		goto y
	}
	U = l1
z:
	V = U + w
	*I(p.Add(a, v(u(c))+24)) = V + k
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 48, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i) i)(m, l0, V, c+24)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto v
	}
a:
	return 0
d:
	aE = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn66336(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
f:
	D = aj
	goto g
h:
	E = al
	goto i
t:
	aA = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aB {
		goto A
	}
	aC = *I(p.Add(a, v(u(c))+24))
	aD = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto d
j:
	ar = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 15248, 4))) = 0
	goto n
l:
	X = 0
	goto m
o:
	ax = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 15248, 4))) = 0
	goto s
q:
	Z = 0
	goto r
w:
	w = ab
	goto x
y:
	U = aI
	goto z
}
