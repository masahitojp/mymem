package p201

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p200"
	"sync/atomic"
	p "unsafe"
)

func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, s, b, t, w, k, x, l, y, z, c, A, C, D, E, F i
	var G, H, J, K, h, L, n, N, O, o, P, Q, R, S, T, d i
	var U, V, W, j, X, Y, Z, aa, ab, q, ac, ad, ae, af, ag, e i
	var f, ah, ai, aj, r i
	_ = R
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	if l1 == g {
		goto e
	}
	if l2 != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 531707, 5413, 368631)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	r = g
g:
	m.G0 = b + 16
	return r
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 560, 4)))
	c = Fn3352(m, y, l1, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn2921(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 1 {
		goto d
	}
	E = Fn2924(m, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto d
	}
	G = Fn2925(m, c, 0, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto h
	}
d:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 531707, 5422, 368631)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 786691, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = h
	f = 0
b:
	ah = *I(p.Add(a, v(u(b))+12))
	Fn3736(m, e, ah, 531707, 5455)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn3351(m, c)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		r = f
		goto g
	}
a:
	return 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 1))))
	if O&8 != 0 {
		goto c
	}
	o = *I(p.Add(a, u(n)))
	if o < 772 {
		goto c
	}
	if o == 65536 {
		goto c
	}
	P = Fn3258(m, l1, 890277)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = Fn2600(m, c, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = *I(p.Add(a, v(u(b))+12))
	d = Fn3730(m, T, 531707, 5429)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 531707, 5431, 368631)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 524303, j, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = j
	f = 0
	goto b
i:
	Y = Fn2925(m, c, d, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < Y {
		goto j
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 531707, 5439, 368631)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 47, 108, q, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = d
	f = 0
	goto b
j:
	if l3 == 0 {
		goto k
	}
	ad = *I(p.Add(a, v(u(b))+12))
	ae = Fn173(m, l0, d, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = d
	f = ae
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4))) = d
	ag = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4))) = ag
	e = 0
	f = 1
	goto b
}
func Fn179(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, E, F, G, n, o, f, H, J, g, K, h, L, N, j i
	var k, O, P, l, Q, q, R, S, r, T, U, V, W, X, Y, Z i
	var s, t, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, w, ak, al i
	var x, y, am, an, ao, z, ap, A, C, aq, ar, as, d i
	_ = ak
	D = m.G0
	c = D - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2328, 4)))
	if F != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+308)) = 0
	d = 1
b:
	m.G0 = c + 16
	return d
d:
	d = -1
	goto b
h:
	G = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(G)
	n = *I(p.Add(a, v(u(l0))+36))
	if n == 772 {
		goto i
	}
	o = n
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
	f = 0
	if l0 == f {
		g = f
		goto e
	}
	H = *I(p.Add(a, u(l0)))
	if H != 0 {
		g = f
		goto e
	}
	J = *I(p.Add(a, v(u(l0))+116))
	g = J
e:
	if g != 13 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+2276))
	if K != 0 {
		goto c
	}
	h = 0
	if l0 == h {
		j = h
		goto f
	}
	L = *I(p.Add(a, u(l0)))
	if L != 0 {
		j = h
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+36))
	j = N
f:
	if j&-256 != 768 {
		goto c
	}
	k = 0
	if l0 == k {
		l = k
		goto g
	}
	O = *I(p.Add(a, u(l0)))
	if O != 0 {
		l = k
		goto g
	}
	P = *I(p.Add(a, v(u(l0))+36))
	l = P
g:
	if l < 770 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+1840))
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = 769
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2
	q = l0 + 312
	*I(p.Add(a, v(u(c))+8)) = q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0+2312)), 52, 4)))
	if base.B2i32(R != 0) == 0 {
		goto k
	}
	S = *I(p.Add(a, v(u(l0))+308))
	if S == 2 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+308)) = 0
	goto d
i:
	o = 771
	goto j
k:
	t = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	ab = *I(p.Add(a, v(u(l0))+2328))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, aa, c, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = Fn614(m, l0, t, ad, 528070, 130)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < e {
		goto m
	}
	*I(p.Add(a, v(u(l0))+308)) = 2
	ag = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2364, 4))) = ag
	ah = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2368, 1))) = b(ah)
	ai = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2372, 4))) = ai
	d = e
	goto b
l:
	r = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	U = *I(p.Add(a, v(u(l0))+2328))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn614(m, l0, r, W, 528070, 119)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		goto d
	}
	s = 0
	*I(p.Add(a, v(u(l0))+308)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2364, 4))) = s
	d = r
	goto b
a:
	return 0
m:
	aj = *I(p.Add(a, v(u(l0))+44))
	w = 0
	ak = Fn1277(m, aj, 11, w, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, v(u(l0))+308)) = x
	y = *I(p.Add(a, v(u(l0))+928))
	if y == x {
		goto n
	}
	am = *I(p.Add(a, v(u(l0))+36))
	an = *I(p.Add(a, v(u(l0))+932))
	m.T0[y].(func(*base.Module, i, i, i, i, i, i, i))(m, 1, am, 21, q, 2, l0, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
n:
	z = *I(p.Add(a, v(u(l0))+1944))
	if z != 0 {
		C = z
		goto o
	}
	ap = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 176, 4)))
	if A == 0 {
		d = e
		goto b
	}
	C = A
o:
	aq = i(*B(p.Add(a, v(u(l0))+312)))
	ar = i(*B(p.Add(a, v(u(l0))+313)))
	m.T0[C].(func(*base.Module, i, i, i))(m, l0, 16392, aq<<8|ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, c, r, x, Q, R, k, S, y, T, U, g, d, V, z, W i
	var A, X, Y, Z, aa, ab, C, D, ac, ad, E, l, ae, F, af, ag i
	var G, ah, s, ai, K, t, aj, w, n, o, ak, al, am, an, L, q i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, e, f, az, N i
	var aA, O, aB, aC j
	P = m.G0
	c = P - 96
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4)))
	x = Fn2834(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x < 0 {
		N = 0
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = x
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2588, 4)))
	if R != 0 {
		g = r
		d = 0
		goto e
	}
	k = Fn2607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	y = 0
	e = y
	f = y
b:
	Fn2608(m, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = e
h:
	m.G0 = c + 96
	return N
a:
	return 0
c:
	q = 0
	ao = Fn3060(m, g, c+72, 13)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 1 {
		e = q
		f = d
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ar = *I(p.Add(a, v(u(l1))+8))
	as = Fn3060(m, g, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		e = q
		f = d
		goto b
	}
	au = Fn3062(m, g, l2, c+92)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 1 {
		e = q
		f = d
		goto b
	}
	aw = *I(p.Add(a, v(u(l0))+8))
	if aw != 0 {
		goto j
	}
	ax = Fn700(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = q
		f = d
		goto b
	}
j:
	e = 1
	f = d
	goto b
f:
	e = 0
	f = L
	goto b
e:
	V = *I(p.Add(a, v(u(l0))+8))
	if V != 0 {
		goto k
	}
	z = l0 + 2452
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2592, 4)))
	if W == 0 {
		goto g
	}
	A = 0
	X = Fn2633(m, g, 4, A, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		e = A
		f = d
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	if Z == 0 {
		goto g
	}
k:
	aa = *I(p.Add(a, v(u(l0))+2454))
	*I(p.Add(a, v(u(c))+74)) = aa
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+2458)), 0, 2))))
	*H(p.Add(a, v(u(c))+78)) = h(ab)
	C = i(*H(p.Add(a, v(u(l0))+32)))
	D = 8
	ac = C<<(uint(D)%32) | i(u(C)>>(uint(D)%32))
	*H(p.Add(a, v(u(c))+72)) = h(ac)
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*B(p.Add(a, v(u(c))+80)) = b(ad)
	E = i(*H(p.Add(a, v(u(l0))+12)))
	l = 8
	ae = E<<(uint(l)%32) | i(u(E)>>(uint(l)%32))
	*H(p.Add(a, v(u(c))+81)) = h(ae)
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 2))))
	af = F<<(uint(l)%32) | i(u(F)>>(uint(l)%32))
	*H(p.Add(a, v(u(c))+83)) = h(af)
	if l3 != 0 {
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+2584))
	if ag != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+2476))
	if G != 0 {
		goto m
	}
	s = 0
n:
	if s != 0 {
		goto o
	}
	K = 0
p:
	if K != 2 {
		goto c
	}
	t = 1
	aj = Fn2833(m, g)
	a = m.M
	w = Fn2818(m, aj)
	a = m.M
	if u(w+-672) < 4 {
		n = t
		goto d
	}
	if w == 4 {
		n = t
		goto d
	}
	if w == 64 {
		n = t
		goto d
	}
	n = 0
d:
	if n == 0 {
		goto c
	}
	o = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(o))+8)) = l1 + 12
	*I(p.Add(a, v(u(o))+4)) = 2
	*I(p.Add(a, u(o))) = 365951
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = O
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = ak
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = aB
	aC = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+52)) = aC
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	am = Fn3361(m, al, c+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	L = d
	goto f
i:
	T = Fn2622(m, k, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		L = k
		goto f
	}
	g = k
	d = k
	goto e
g:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, v(u(c))+72)) = aA
	goto l
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	s = ah
	goto n
o:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	K = ai & 983047
	goto p
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, D, c, f, E, n, q, h, o, r, F, g, s, G, k, H i
	var K, L, N, t, w, O, P, Q, R, S, T, U, l, V, W, X i
	var Y, Z, x, aa, y, ab, ac, ad, ae, af, ag, z, ah, ai, aj, A i
	var ak, al, am, d i
	var C, an, ao j
	e = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	if l2 != 1 {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2476, 4)))
	if f == 0 {
		d = e
		goto a
	}
	if f != 0 {
		goto f
	}
	n = 0
g:
	if n == 0 {
		d = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = 0
	if f == o {
		g = o
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = o
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	g = F
e:
	if g == 0 {
		d = e
		goto a
	}
	s = l1 + 8
	if l3 == 0 {
		goto c
	}
	if g == 1 {
		goto c
	}
	if q != 0 {
		goto c
	}
	G = base.I32_rem_u_s(h, g)
	k = g - G
	if k == 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	K = *I(p.Add(a, v(u(l1))+8))
	base.MemoryFill(m, H+K, i(0), k)
h:
	L = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = L + k
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	t = k + h
	w = -1
	O = k + w
	*B(p.Add(a, base.MemoryEA(m, v(u(N+t+w)), 0, 1))) = b(O)
	y = t
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ad = Fn2805(m, f, ab, ac, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if 0 < ad {
		goto j
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	Fn2573(m, 527647, 182, 232682)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	z = 0
	Fn654(m, l0, 20, 786691, z, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = c + 80
	return d
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = E
	goto g
c:
	if l3 != 0 {
		goto k
	}
	if h == 0 {
		d = e
		goto a
	}
	P = base.I32_rem_u_s(h, g)
	if P != 0 {
		d = e
		goto a
	}
k:
	if q == 0 {
		y = h
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	S = Fn2724(m, f, Q, c+76, R, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = e
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = U
	if l3 != 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	l = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = -1
	*I(p.Add(a, v(u(l))+12)) = l5
	*I(p.Add(a, v(u(l))+8)) = l4
	*I(p.Add(a, v(u(l))+4)) = 7
	*I(p.Add(a, u(l))) = 519982
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = C
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = V
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = an
	ao = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+52)) = ao
	W = Fn2742(m, f, c+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn2573(m, 527647, 175, 232682)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	x = 0
	Fn654(m, l0, 80, 786691, x, x)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		d = e
		goto a
	}
b:
	return 0
d:
	d = 1
	goto a
j:
	if l3 != 0 {
		d = 1
		goto a
	}
	ai = *I(p.Add(a, v(u(l1))+12))
	aj = *I(p.Add(a, v(u(l1))+20))
	if l4 != 0 {
		goto l
	}
	A = 0
m:
	ak = *I(p.Add(a, u(l0)))
	al = Fn7878(m, s, ai, aj, l4, A, g, l5, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	d = al
	goto a
l:
	A = l4 + 4
	goto m
}
func Fn887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, k, x, y, e, z, A, C, D, E, F, G, H, J, K i
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, d i
	var l, n, f, ab, ac, g, o, h, ad, ae, af, q, ag, ah, ai, r i
	var s, aj, ak, t, al, am, an, j, ao, b i
	w = m.G0
	c = w - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch k + -2 {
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
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	default:
	}
	switch k + -42 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	case 7:
		goto s
	}
h:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522379, 1098, 425873)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
c:
	Fn3734(m, j, 522379, 4102)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = 0
	goto b
s:
	am = Fn943(m, l0, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = am
	goto b
p:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	l = c + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(n) < 2 {
		h = d
		goto d
	}
	f = *I(p.Add(a, u(l1)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	g = ab<<8 | ac
	if n+-2 != g {
		h = d
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	o = f + 2
	*I(p.Add(a, u(l1))) = o + g
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = g
	*I(p.Add(a, u(l))) = o
	h = 1
d:
	if h == 0 {
		goto t
	}
	ad = *I(p.Add(a, v(u(l1))+4))
	if ad == 0 {
		goto u
	}
t:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 522379, 4085, 130076)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = 0
	Fn863(m, l0, 50, 159, q, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = d
	goto c
r:
	Z = Fn896(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = Z
	goto b
o:
	X = Fn946(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
	goto b
m:
	V = Fn895(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = V
	goto b
n:
	T = Fn945(m, l0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = T
	goto b
l:
	R = Fn894(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = R
	goto b
k:
	P = Fn893(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = P
	goto b
j:
	N = Fn892(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = N
	goto b
i:
	K = Fn891(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = K
	goto b
q:
	H = Fn938(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = H
	goto b
g:
	F = Fn890(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	goto b
e:
	D = Fn889(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = D
	goto b
f:
	A = Fn888(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = A
		goto b
	}
a:
	return 0
u:
	ah = Fn715(m, l0, c+8, 1024, c+4, 0, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+4))
	if ah == 0 {
		j = r
		goto c
	}
	s = 0
	aj = Fn717(m, l0, 1024, r, s, s, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+4))
	if aj == 0 {
		j = t
		goto c
	}
	Fn3734(m, t, 522379, 4098)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = 3
	goto b
}
func Fn2234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bB, d, ah, bC, x, ac, bD, y, ai, aj, z, r, A, bE, ak, al i
	var bF, e, l, G, am, an, H, ao, ap, c, n, I, aq, ar, K, as i
	var at, bG, C, bH, h, D, au, av, aw, s, L, ax, ay, N, az, aA i
	var t, O, aB, aC, P, aD, aE, f, w, aF, Q, aG, aH, R, aI, aJ i
	var o, T, aK, aL, U, aM, aN, E, aO, V, aP, aQ, W, aR, aS, g i
	var q, X, aT, aU, Y, aV, aW, ad, aX, bI, bJ, aY, bK, bL, bM i
	var Z, ae, aZ, aa, a0, F, ab, bN, bO, af, a1, bP, a2, a3, ag, a4 j
	var a5, bQ, a6, bR, bS, bT, a7, bU, bV, bW, a8, bX, bY, a9, bZ, b0 j
	var b1, ba, b2, b3, b4, bb, b5, b6, b7, bc, b8, b9, bd, ca, cb, cc j
	var cd, be, ce, cf, cg, ch, ci, cj, ck, cl, bf, cm, cn, co, bg, cp j
	var cq, bh, cr, cs, ct, cu, cv, cw, bi, cx, cy, cz, bj, cA, cB, bk j
	var cC, cD, cE, bl, cF, cG, cH, bm, cI, cJ, cK, bn, cL, cM, bo, cN j
	var cO, cP, bp, cQ, cR, cS, bq, cT, cU, cV, br, cW, cX, bs, cY, cZ j
	var c0, c1, c2, c3, bt, c4, c5, c6, bu, c7, c8, bv, c9, da, db, bw j
	var dc, dd, de, bx, df, dg, dh, by, di, dj, bz, dk, dl, bA j
	bB = m.G0
	d = bB - 320
	m.G0 = d
	base.MemoryCopy(m, d+256, l1, i(57))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 312, 1))))
	bC = ah & 127
	*B(p.Add(a, v(u(d))+312)) = b(bC)
	x = l0 + 64
	ac = 0
	Z = 0
	bD = m.G0
	y = bD - 16
	m.G0 = y
	ai = ac
	aj = ac
	ae = Z
	aZ = Z
	aa = Z
	a0 = Z
	z = ac
c:
	if z == 8 {
		goto d
	}
	r = ai
	A = aj
	F = ae
	ab = aZ
e:
	if 55 < u(A) {
		goto b
	}
	if 55 < u(r) {
		goto b
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+256+r)), 0, 1))))
	if r == 55 {
		goto f
	}
	ak = -1
g:
	Fn9606(m, y, base.I64_extend_i32_u(bE&ak)&255, 0, A)
	a = m.M
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	bO = *J(p.Add(a, u(y)))
	r = r + 1
	A = A + 8
	F = bO | F
	ab = bN | ab
	goto e
h:
	bF = i(*B(p.Add(a, v(u(d))+312)))
	Fn2198(m, l0, x)
	a = m.M
	e = l0 + 128
	l = 0
i:
	if l == 64 {
		goto j
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l+i(k[0]))), 0, 8)))
	if l == 32 {
		goto k
	}
	a6 = 144115188075855870
l:
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 8))) = bQ + a6 - bR
	l = l + 8
	goto i
d:
	m.G0 = y + 16
	ag = 0
	if ae == ag {
		goto m
	}
	a4 = ag
n:
	if aa == 0 {
		goto o
	}
	a5 = a4
p:
	goto h
b:
	al = z << 3
	if z == 7 {
		goto q
	}
	af = F & 72057594037927935
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(x+al)), 0, 8))) = af
	a1 = aa + af
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 9451504, 8)))
	a2 = a0 + base.I64_extend_i32_u(base.B2i32(v(a1) < v(aa))) - base.I64_extend_i32_u(base.B2i32(v(a1) < v(bP)))
	a3 = 56
	ai = r
	aj = A + -56
	ae = j(v(F)>>(uint(a3)%64)) | ab<<8
	aZ = j(v(ab) >> (uint(a3) % 64))
	aa = a2
	a0 = a2 >> 63
	z = z + 1
	goto c
f:
	ak = -1
	goto g
q:
	af = F
	goto r
m:
	a4 = -1
	goto n
o:
	a5 = ag
	goto p
s:
	c = l0 + 192
	Fn2197(m, c, l0, 39081)
	a = m.M
	Fn2205(m, c, 9473648, c)
	a = m.M
	n = 0
t:
	if n == 64 {
		goto u
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(n+i(k[0]))), 0, 8)))
	if n == 32 {
		goto v
	}
	ba = 144115188075855870
w:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = b1 + ba - b2
	n = n + 8
	goto t
j:
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	a7 = j(v(bT) >> 56)
	*J(p.Add(a, v(u(e))+32)) = bS + a7
	G = 0
x:
	if G == -56 {
		goto y
	}
	am = e + G
	an = am + 56
	bU = j(*B(p.Add(a, base.MemoryEA(m, v(u(am+55)), 0, 1))))
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, u(an))) = bU + bV&72057594037927935
	G = G + -8
	goto x
k:
	a6 = 144115188075855868
	goto l
y:
	bW = *J(p.Add(a, u(e)))
	a8 = bW&72057594037927935 + a7
	*J(p.Add(a, u(e))) = a8
	bX = *J(p.Add(a, v(u(e))+32))
	bY = *J(p.Add(a, v(u(e))+56))
	a9 = j(v(bY) >> 56)
	*J(p.Add(a, v(u(e))+32)) = bX + a9
	H = 0
z:
	if H != -56 {
		ao = e + H
		ap = ao + 56
		bZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(ao+55)), 0, 1))))
		b0 = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
		*J(p.Add(a, u(ap))) = bZ + b0&72057594037927935
		H = H + -8
		goto z
	}
	*J(p.Add(a, u(e))) = a8&72057594037927935 + a9
	goto s
A:
	Fn2196(m, l0, e, c)
	a = m.M
	cc = Fn2207(m, c, l0)
	a = m.M
	Fn2196(m, l0, c, e)
	a = m.M
	bG = m.G0
	C = bG - 64
	m.G0 = C
	base.MemoryCopy(m, C, l0, i(64))
	Fn2200(m, C)
	a = m.M
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	m.G0 = C + 64
	be = 0 - cd&1 ^ base.I64_extend_i32_s(ah>>7)
	bH = m.G0
	h = bH - 80
	m.G0 = h
	Fn2205(m, h, 9473648, l0)
	a = m.M
	D = 0
B:
	if D == 64 {
		goto C
	}
	au = l0 + D
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8))) = be
	cg = *J(p.Add(a, v(u(h))+72))
	*J(p.Add(a, v(u(h))+72)) = be ^ -1
	ch = *J(p.Add(a, v(u(h))+72))
	*J(p.Add(a, u(au))) = ce&ch | cg&cf
	D = D + 8
	goto B
u:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	bb = j(v(b4) >> 56)
	*J(p.Add(a, v(u(c))+32)) = b3 + bb
	I = 0
D:
	if I == -56 {
		goto E
	}
	aq = c + I
	ar = aq + 56
	b5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(aq+55)), 0, 1))))
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(ar))) = b5 + b6&72057594037927935
	I = I + -8
	goto D
v:
	ba = 144115188075855868
	goto w
E:
	b7 = *J(p.Add(a, u(c)))
	bc = b7&72057594037927935 + bb
	*J(p.Add(a, u(c))) = bc
	b8 = *J(p.Add(a, v(u(c))+32))
	b9 = *J(p.Add(a, v(u(c))+56))
	bd = j(v(b9) >> 56)
	*J(p.Add(a, v(u(c))+32)) = b8 + bd
	K = 0
F:
	if K != -56 {
		as = c + K
		at = as + 56
		ca = j(*B(p.Add(a, base.MemoryEA(m, v(u(as+55)), 0, 1))))
		cb = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
		*J(p.Add(a, u(at))) = ca + cb&72057594037927935
		K = K + -8
		goto F
	}
	*J(p.Add(a, u(c))) = bc&72057594037927935 + bd
	goto A
G:
	base.MemoryCopy(m, e, i(9473776), i(64))
	av = d + 64
	Fn2198(m, av, l0)
	a = m.M
	aw = d + 192
	Fn2198(m, aw, x)
	a = m.M
	s = 0
H:
	if s == 64 {
		goto I
	}
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(aw+s)), 0, 8)))
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(av+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = ci + cj
	s = s + 8
	goto H
C:
	m.G0 = h + 80
	goto G
J:
	t = 0
K:
	if t == 64 {
		goto L
	}
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(x+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = ct + cu
	t = t + 8
	goto K
I:
	ck = *J(p.Add(a, v(u(d))+32))
	cl = *J(p.Add(a, v(u(d))+56))
	bf = j(v(cl) >> 56)
	*J(p.Add(a, v(u(d))+32)) = ck + bf
	L = 0
M:
	if L != -56 {
		ax = d + L
		ay = ax + 56
		cm = j(*B(p.Add(a, base.MemoryEA(m, v(u(ax+55)), 0, 1))))
		cn = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		*J(p.Add(a, u(ay))) = cm + cn&72057594037927935
		L = L + -8
		goto M
	}
	co = *J(p.Add(a, u(d)))
	bg = co&72057594037927935 + bf
	*J(p.Add(a, u(d))) = bg
	cp = *J(p.Add(a, v(u(d))+32))
	cq = *J(p.Add(a, v(u(d))+56))
	bh = j(v(cq) >> 56)
	*J(p.Add(a, v(u(d))+32)) = cp + bh
	N = 0
N:
	if N != -56 {
		az = d + N
		aA = az + 56
		cr = j(*B(p.Add(a, base.MemoryEA(m, v(u(az+55)), 0, 1))))
		cs = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
		*J(p.Add(a, u(aA))) = cr + cs&72057594037927935
		N = N + -8
		goto N
	}
	*J(p.Add(a, u(d))) = bg&72057594037927935 + bh
	goto J
O:
	f = d + 128
	Fn2198(m, f, c)
	a = m.M
	w = 0
P:
	if w == 64 {
		goto Q
	}
	aF = f + w
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	if w == 32 {
		goto R
	}
	bl = 144115188075855870
S:
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8)))
	*J(p.Add(a, u(aF))) = cE + bl - cF
	w = w + 8
	goto P
L:
	cv = *J(p.Add(a, v(u(c))+32))
	cw = *J(p.Add(a, v(u(c))+56))
	bi = j(v(cw) >> 56)
	*J(p.Add(a, v(u(c))+32)) = cv + bi
	O = 0
T:
	if O != -56 {
		aB = c + O
		aC = aB + 56
		cx = j(*B(p.Add(a, base.MemoryEA(m, v(u(aB+55)), 0, 1))))
		cy = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
		*J(p.Add(a, u(aC))) = cx + cy&72057594037927935
		O = O + -8
		goto T
	}
	cz = *J(p.Add(a, u(c)))
	bj = cz&72057594037927935 + bi
	*J(p.Add(a, u(c))) = bj
	cA = *J(p.Add(a, v(u(c))+32))
	cB = *J(p.Add(a, v(u(c))+56))
	bk = j(v(cB) >> 56)
	*J(p.Add(a, v(u(c))+32)) = cA + bk
	P = 0
U:
	if P != -56 {
		aD = c + P
		aE = aD + 56
		cC = j(*B(p.Add(a, base.MemoryEA(m, v(u(aD+55)), 0, 1))))
		cD = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
		*J(p.Add(a, u(aE))) = cC + cD&72057594037927935
		P = P + -8
		goto U
	}
	*J(p.Add(a, u(c))) = bj&72057594037927935 + bk
	goto O
V:
	o = 0
W:
	if o == 64 {
		goto X
	}
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(d+192+o)), 0, 8)))
	if o == 32 {
		goto Y
	}
	bp = 144115188075855870
Z:
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(d+64+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = cP + bp - cQ
	o = o + 8
	goto W
Q:
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	bm = j(v(cH) >> 56)
	*J(p.Add(a, v(u(f))+32)) = cG + bm
	Q = 0
aa:
	if Q == -56 {
		goto ab
	}
	aG = f + Q
	aH = aG + 56
	cI = j(*B(p.Add(a, base.MemoryEA(m, v(u(aG+55)), 0, 1))))
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	*J(p.Add(a, u(aH))) = cI + cJ&72057594037927935
	Q = Q + -8
	goto aa
R:
	bl = 144115188075855868
	goto S
ab:
	cK = *J(p.Add(a, u(f)))
	bn = cK&72057594037927935 + bm
	*J(p.Add(a, u(f))) = bn
	cL = *J(p.Add(a, v(u(f))+32))
	cM = *J(p.Add(a, v(u(f))+56))
	bo = j(v(cM) >> 56)
	*J(p.Add(a, v(u(f))+32)) = cL + bo
	R = 0
ac:
	if R != -56 {
		aI = f + R
		aJ = aI + 56
		cN = j(*B(p.Add(a, base.MemoryEA(m, v(u(aI+55)), 0, 1))))
		cO = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
		*J(p.Add(a, u(aJ))) = cN + cO&72057594037927935
		R = R + -8
		goto ac
	}
	*J(p.Add(a, u(f))) = bn&72057594037927935 + bo
	goto V
ad:
	Fn2198(m, l0, e)
	a = m.M
	E = 0
ae:
	if E == 64 {
		goto af
	}
	aO = l0 + E
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	c1 = *J(p.Add(a, u(aO)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8))) = c0 + c1
	E = E + 8
	goto ae
X:
	cR = *J(p.Add(a, v(u(c))+32))
	cS = *J(p.Add(a, v(u(c))+56))
	bq = j(v(cS) >> 56)
	*J(p.Add(a, v(u(c))+32)) = cR + bq
	T = 0
ag:
	if T == -56 {
		goto ah
	}
	aK = c + T
	aL = aK + 56
	cT = j(*B(p.Add(a, base.MemoryEA(m, v(u(aK+55)), 0, 1))))
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(aL))) = cT + cU&72057594037927935
	T = T + -8
	goto ag
Y:
	bp = 144115188075855868
	goto Z
ah:
	cV = *J(p.Add(a, u(c)))
	br = cV&72057594037927935 + bq
	*J(p.Add(a, u(c))) = br
	cW = *J(p.Add(a, v(u(c))+32))
	cX = *J(p.Add(a, v(u(c))+56))
	bs = j(v(cX) >> 56)
	*J(p.Add(a, v(u(c))+32)) = cW + bs
	U = 0
ai:
	if U != -56 {
		aM = c + U
		aN = aM + 56
		cY = j(*B(p.Add(a, base.MemoryEA(m, v(u(aM+55)), 0, 1))))
		cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
		*J(p.Add(a, u(aN))) = cY + cZ&72057594037927935
		U = U + -8
		goto ai
	}
	*J(p.Add(a, u(c))) = br&72057594037927935 + bs
	goto ad
aj:
	g = d + 192
	q = 0
ak:
	if q == 64 {
		goto al
	}
	db = *J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8)))
	if q == 32 {
		goto am
	}
	bw = 144115188075855870
an:
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+q)), 0, 8))) = db + bw - dc
	q = q + 8
	goto ak
af:
	c2 = *J(p.Add(a, v(u(e))+32))
	c3 = *J(p.Add(a, v(u(e))+56))
	bt = j(v(c3) >> 56)
	*J(p.Add(a, v(u(e))+32)) = c2 + bt
	V = 0
ao:
	if V != -56 {
		aP = e + V
		aQ = aP + 56
		c4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(aP+55)), 0, 1))))
		c5 = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
		*J(p.Add(a, u(aQ))) = c4 + c5&72057594037927935
		V = V + -8
		goto ao
	}
	c6 = *J(p.Add(a, u(e)))
	bu = c6&72057594037927935 + bt
	*J(p.Add(a, u(e))) = bu
	c7 = *J(p.Add(a, v(u(e))+32))
	c8 = *J(p.Add(a, v(u(e))+56))
	bv = j(v(c8) >> 56)
	*J(p.Add(a, v(u(e))+32)) = c7 + bv
	W = 0
ap:
	if W != -56 {
		aR = e + W
		aS = aR + 56
		c9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(aR+55)), 0, 1))))
		da = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
		*J(p.Add(a, u(aS))) = c9 + da&72057594037927935
		W = W + -8
		goto ap
	}
	*J(p.Add(a, u(e))) = bu&72057594037927935 + bv
	goto aj
aq:
	ad = d + 192
	aX = d + 128
	Fn2196(m, l0, ad, aX)
	a = m.M
	Fn2196(m, e, c, ad)
	a = m.M
	Fn2196(m, x, c, d)
	a = m.M
	Fn2196(m, c, aX, d)
	a = m.M
	Fn3737(m, ad, 64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn3737(m, d+128, 64)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aY = 64
	Fn3737(m, d+aY, aY)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn3737(m, d, 64)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn3737(m, d+256, 57)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.G0 = d + 320
	if bF != 0 {
		goto ar
	}
	bA = a5
as:
	return base.I32_wrap_i64(cc & bA)
al:
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	bx = j(v(de) >> 56)
	*J(p.Add(a, v(u(g))+32)) = dd + bx
	X = 0
at:
	if X == -56 {
		goto au
	}
	aT = g + X
	aU = aT + 56
	df = j(*B(p.Add(a, base.MemoryEA(m, v(u(aT+55)), 0, 1))))
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, u(aU))) = df + dg&72057594037927935
	X = X + -8
	goto at
am:
	bw = 144115188075855868
	goto an
au:
	dh = *J(p.Add(a, u(g)))
	by = dh&72057594037927935 + bx
	*J(p.Add(a, u(g))) = by
	di = *J(p.Add(a, v(u(g))+32))
	dj = *J(p.Add(a, v(u(g))+56))
	bz = j(v(dj) >> 56)
	*J(p.Add(a, v(u(g))+32)) = di + bz
	Y = 0
av:
	if Y != -56 {
		aV = g + Y
		aW = aV + 56
		dk = j(*B(p.Add(a, base.MemoryEA(m, v(u(aV+55)), 0, 1))))
		dl = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
		*J(p.Add(a, u(aW))) = dk + dl&72057594037927935
		Y = Y + -8
		goto av
	}
	*J(p.Add(a, u(g))) = by&72057594037927935 + bz
	goto aq
a:
	return 0
ar:
	bA = 0
	goto as
}
func Fn2337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, K, j, L, k, q, N, l, O, P, r, Q, R, S i
	var s, T, U, n, V, W, X, t, e, w, o, Y, Z, aa, ab, ac i
	var f, g, ad, ae, af, ag, ah, ai, x, y, z, A, C, D, E, F i
	var aj, h, ak, al, am, an, ao, d i
	_, _ = al, an
	G = m.G0
	c = G - 48
	m.G0 = c
	if l1 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 531158, 55, 255079)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 60, 786690, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = j
b:
	m.G0 = c + 48
	return d
e:
	k = 0
	if l0 == k {
		l = k
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q == 0 {
		l = k
		goto c
	}
	N = Fn4797(m, q)
	a = m.M
	l = N
c:
	if l != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531158, 60, 255079)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 60, 102, 1016284, r)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		d = r
		goto b
	}
a:
	return 0
f:
	R = Fn2557(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	T = Fn1277(m, l1, 133, s, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= -1 {
		goto g
	}
	t = l1
	e = 0
h:
	w = c + 44
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = 0
	*I(p.Add(a, v(u(c))+32)) = t
	*I(p.Add(a, v(u(c))+28)) = l0
	o = l0 + 28
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	Z = Y | 1
	*B(p.Add(a, v(u(o))+12)) = b(Z)
	aa = Fn2339(m, 0, c+28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, u(w))))
	if ac&2 != 0 {
		h = aa
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	ad = Fn2557(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == R {
		goto i
	}
	af = Fn2556(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		h = 0
		goto d
	}
i:
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 531158, 104, 255079)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	x = 9359917
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = x
	if f != 0 {
		goto l
	}
	y = 9359917
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = y
	z = 0
	A = (base.B2i32(g == z) | base.B2i32(f == z)) & 1
	if A != 0 {
		goto n
	}
	C = 1553880
o:
	*I(p.Add(a, v(u(c))+12)) = C
	if g != 0 {
		goto p
	}
	D = 9359917
q:
	*I(p.Add(a, v(u(c))+8)) = D
	if g != 0 {
		goto r
	}
	E = 9359917
s:
	*I(p.Add(a, v(u(c))+4)) = E
	if A != 0 {
		goto t
	}
	F = 1555618
u:
	*I(p.Add(a, u(c))) = F
	Fn2574(m, 60, 524556, 172632, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
d:
	Fn3885(m, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if e == 0 {
		d = h
		goto b
	}
	al = Fn1284(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn1260(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = h
	goto b
g:
	n = Fn1259(m, 9475100)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto b
	}
	W = Fn1283(m, n, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = W
	e = n
	goto h
j:
	x = f
	goto k
l:
	y = 1543916
	goto m
n:
	C = 9359917
	goto o
p:
	D = g
	goto q
r:
	E = 1544076
	goto s
t:
	F = 9359917
	goto u
}
func Fn3954(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, f, E, F, G, H, J, t, w, K, L, N, g, k, l, O i
	var P, Q, n, R, S, o, q, x, T, U, V, y, W, c, X, Y i
	var Z, aa, z, ab, ac, ad, ae, af, A, ag, ah, ai, h, r, aj, ak i
	var al, d, am, an, ao, s, ap, aq, ar, as, C, e, at, au, av, aw i
	var j i
	_, _, _, _ = J, as, au, aw
	D = m.G0
	f = D - 128
	m.G0 = f
	base.MemoryFill(m, f+12, i(0), i(116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = Fn9558(m, E)
	a = m.M
	if base.B2i32(F == 0) == 0 {
		j = 0
		goto c
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	H = *I(p.Add(a, v(u(l0))+16))
	J = Fn9562(m, H)
	a = m.M
	t = 1
	if G&t == 0 {
		j = t
		goto c
	}
	w = 0
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn9564(m, K)
	a = m.M
	if base.B2i32(L == w) == 0 {
		j = w
		goto c
	}
	N = i(*B(p.Add(a, v(u(l0))+36)))
	if N&1 == 0 {
		goto f
	}
	g = 9515024
	k = 0
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l == 0 {
		goto h
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if O&1 == 0 {
		C = k
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = l
	P = *I(p.Add(a, v(u(l0))+24))
	Q = *I(p.Add(a, v(u(l0))+4))
	n = Fn4789(m, Q, f+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if n != -1 {
		goto j
	}
	S = *I(p.Add(a, v(u(l0))+28))
	o = P
	q = S
k:
	x = 0
	if q != 0 {
		goto l
	}
	y = 0
m:
	W = *I(p.Add(a, v(u(g))+8))
	c = Fn3942(m, l, W, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		e = x
		goto b
	}
	Y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = Y
	Z = Fn2566(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = Z
	z = 0
	ab = Fn3952(m, c, z, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= -1 {
		goto e
	}
	*I(p.Add(a, v(u(c))+44)) = l0
	ad = *I(p.Add(a, v(u(l0))+4))
	ae = Fn4792(m, ad, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
n:
	C = k + 1
i:
	g = g + 20
	k = C
	goto g
c:
	m.G0 = f + 128
	return j
f:
	av = *I(p.Add(a, v(u(l0))+16))
	aw = Fn9562(m, av)
	a = m.M
	j = 1
	goto c
b:
	at = *I(p.Add(a, v(u(l0))+16))
	au = Fn9562(m, at)
	a = m.M
	j = e
	goto c
j:
	h = 0
	r = *I(p.Add(a, v(u(l0))+4))
	if r == h {
		d = h
		goto d
	}
	if n < 0 {
		d = h
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aj <= n {
		d = 0
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+n<<2)), 0, 4)))
	d = al
d:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))))
	if am&1 != 0 {
		e = h
		goto b
	}
	an = *I(p.Add(a, v(u(d))+4))
	ao = Fn9564(m, an)
	a = m.M
	if base.B2i32(ao == 0) == 0 {
		e = h
		goto b
	}
	s = 0
	ap = Fn3952(m, d, s, s)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(d))+4))
	as = Fn9562(m, ar)
	a = m.M
	if ap < 0 {
		e = s
		goto b
	}
	goto n
e:
	Fn3930(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = x
	goto b
h:
	A = 1
	if A <= k {
		goto o
	}
	e = 0
	goto b
a:
	return 0
p:
	o = o + 20
	q = q + -1
	goto k
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	U = Fn9471(m, T, l)
	a = m.M
	if U != 0 {
		goto p
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4)))
	y = V
	goto m
o:
	ag = i(*B(p.Add(a, v(u(l0))+36)))
	ah = ag & 254
	*B(p.Add(a, v(u(l0))+36)) = b(ah)
	e = A
	goto b
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, z, c, A, C, l, D, j, E, F, G, H, J, K, L, N i
	var n, O, h, o, P, q, Q, R, S, r, d, T, V, W, s, X i
	var Y, t, Z, aa, ab, ac, w, ad, x, y, ae, af, ag, k, ah, f i
	var ai, aj, g i
	_, _ = N, aj
	e = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	if l1 == e {
		g = e
		goto b
	}
	if l0 == 0 {
		g = e
		goto b
	}
	if l2 < 1 {
		g = e
		goto b
	}
	if l3 == 0 {
		g = e
		goto b
	}
	if l0 != 0 {
		goto g
	}
	l = 0
h:
	if l == 0 {
		g = e
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if D == 0 {
		goto f
	}
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(j)
	*I(p.Add(a, v(u(c))+12)) = j
	*I(p.Add(a, v(u(c))+16)) = j
	E = 1
	*B(p.Add(a, v(u(c))+20)) = b(E)
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14759192), 4)))))
	*I(p.Add(a, v(u(c))+16)) = F
	*I(p.Add(a, v(u(l0))+20)) = 0
	G = *I(p.Add(a, v(u(l0))+4))
	Fn4360(m, G, 1292, c+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(l0))+16)) = J
	K = i(*B(p.Add(a, v(u(c))+20)))
	if K == 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(c))+16))
	N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(14759192), 4))), base.Ui32(L)))
f:
	n = 0
	O = *I(p.Add(a, v(u(l0))+4))
	h = Fn4362(m, O, base.I64_extend_i32_u(l2))
	a = m.M
	if h == 0 {
		k = n
		goto d
	}
	if l4 != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	o = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	q = Fn3457(m, P, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		f = o
		goto c
	}
	Fn4374(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = S + -1
	f = o
c:
	if l0 == 0 {
		goto j
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	aj = Fn4028(m, ai)
	a = m.M
j:
	g = f
b:
	m.G0 = c + 32
	return g
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = Fn4027(m, A)
	a = m.M
	l = C
	goto h
a:
	return 0
d:
	Fn3734(m, k, 520256, 945)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = n
	goto c
i:
	r = Fn9478(m, l3)
	a = m.M
	d = Fn3730(m, r+24, 520256, 922)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d == 0 {
		k = 0
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l6
	*I(p.Add(a, v(u(d))+12)) = l5
	*I(p.Add(a, v(u(d))+8)) = l4
	*I(p.Add(a, u(d))) = l1
	*I(p.Add(a, v(u(d))+4)) = d + 20
	V = m.T0[l5].(func(*base.Module, i) i)(m, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto e
	}
	s = r + 1
	if s == 0 {
		goto k
	}
	X = *I(p.Add(a, v(u(d))+4))
	base.MemoryCopy(m, X, l3, s)
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	t = Fn3455(m, Y, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if t == 0 {
		goto l
	}
	Fn4374(m, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = 1
	goto c
e:
	k = d
	goto d
l:
	ab = *I(p.Add(a, v(u(h))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 56, 4)))
	if ac != 0 {
		goto m
	}
	w = 1
	ad = *I(p.Add(a, v(u(l0))+16))
	x = ad + w
	*I(p.Add(a, v(u(l0))+16)) = x
	if u(x) < 500 {
		f = w
		goto c
	}
	y = 1
	*I(p.Add(a, v(u(l0))+20)) = y
	f = y
	goto c
m:
	ae = *I(p.Add(a, v(u(d))+8))
	af = *I(p.Add(a, v(u(d))+16))
	m.T0[af].(func(*base.Module, i))(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, g, B, b, C, D, E, F, G, h, H, e, s, f, J i
	var t, K, w, L, N, O, j, P, Q, k, R, S, T, U, V, x i
	var l, W, X, Y, y, Z, aa, ab, ac, ad, ae, n, af, c, d, o i
	var q, r, ag, ah, ai i
	_ = ah
	if l1 != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 529670, 179, 408605)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 11, 786690, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	d = g
b:
	o = 0
	q = c
	r = d
c:
	Fn5583(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn1260(m, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return q
e:
	b = Fn1259(m, 9376888)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	D = Fn1277(m, b, 108, 3, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 529670, 186, 408605)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 11, 524320, h, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = h
		d = b
		goto b
	}
a:
	return 0
g:
	switch l2 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 529670, 223, 408605)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 11, 100, n, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = n
	d = b
	goto b
i:
	x = 0
	l = Fn5567(m, b, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 529670, 218, 408605)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 11, 137, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = x
	d = b
	goto b
h:
	e = 0
k:
	s = 0
	f = Fn4180(m, b, s, s, 9359917)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
	t = Fn2557(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t < 0 {
		goto m
	}
	w = 8388607
n:
	if w&t != 108 {
		goto d
	}
	if e == 0 {
		goto d
	}
	Fn2549(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = 0 - e
	d = b
	goto b
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	T = Fn5404(m, S, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto o
	}
	o = f
	q = 0
	r = b
	goto c
d:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	Fn2573(m, 529670, 199, 408605)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 11, 137, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = j
	d = b
	goto b
m:
	w = 2147483647
	goto n
p:
	Fn2573(m, 529670, 201, 408605)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 11, 524297, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = k
	d = b
	goto b
o:
	Fn5583(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = e + -1
	goto k
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ab = Fn5404(m, aa, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = l
	q = ab
	r = b
	goto c
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, B, C, D, E, F, g, G, H, K, L, h, N, k, O i
	var P, Q, R, c, S, T, U, l, V, e, W, X, Y, Z, aa, ab i
	var n, ac, ad, o, ae, q, af, ag, ah, ai, s, aj, ak, al, am, r i
	var an, b, ao, ap, f i
	var t, w, x, y, z j
	A = m.G0
	d = A - 64
	m.G0 = d
	B = Fn7824(m, l0, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = 0
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if D != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 532374, 187, 368941)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 130, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = g
c:
	m.G0 = d + 64
	return f
a:
	return 0
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if H != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 532374, 192, 368941)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 131, h, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = h
	goto c
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	O = *I(p.Add(a, v(u(l0))+28))
	P = *I(p.Add(a, v(u(l0))+24))
	Q = *I(p.Add(a, v(u(l0))+20))
	R = *I(p.Add(a, v(u(l0))+16))
	c = Fn2607(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 532374, 63, 368592)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 524294, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = l
b:
	Fn3737(m, d, 64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2608(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = b
	goto c
f:
	e = 0
	W = Fn2614(m, c, k, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		b = e
		goto b
	}
	Y = Fn2615(m, c, R, Q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		b = e
		goto b
	}
	aa = Fn2615(m, c, P, O)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		b = e
		goto b
	}
	n = 0
	ac = Fn2617(m, c, d, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		b = n
		goto b
	}
	o = Fn2821(m, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if o < 1 {
		b = n
		goto b
	}
	if u(o) < u(l2) {
		goto g
	}
	w = 1
	if v(w) < v(t) {
		goto h
	}
	x = w
i:
	y = x
j:
	z = y + -1
	if z == 0 {
		goto k
	}
	q = 0
	af = Fn2614(m, c, k, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		b = q
		goto b
	}
	ah = Fn2615(m, c, d, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = q
		goto b
	}
	s = 0
	aj = Fn2617(m, c, d, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		y = z
		goto j
	}
	b = s
	goto b
g:
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 532374, 76, 368592)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 202, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	b = r
	goto b
h:
	x = t
	goto i
k:
	if l2 == 0 {
		goto l
	}
	base.MemoryCopy(m, l1, d, l2)
l:
	b = 1
	goto b
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var an, n, K, ao, ap, L, N, z, aq, ar, O, P, as, A, at, Q i
	var R, au, T, o, av, U, q, aw, V, W, r, ax, h, c, d, ay i
	var s, C, az, X, Y, Z, D, E, t, e, f, w, aa, aA, ab, F i
	var ac, x, g, y, ad, G, ae, H, af, aB, ag, j, aC, ah, aD, ai i
	var aE, aj, ak, J, aF, al, am, aG, l i
	if l0 != l5 {
		goto h
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if an == 1 {
		goto i
	}
	return -1
a:
	return l
h:
	if l0 != l6 {
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if O < 0 {
		goto j
	}
	P = O
k:
	if P == 0 {
		goto f
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if as == 1 {
		goto l
	}
	return -1
i:
	n = 0
	*B(p.Add(a, u(l1))) = b(n)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = K + 1
	ao = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ao)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if L < n {
		goto m
	}
	N = L
n:
	if N == 0 {
		l = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if 159 < z-l8 {
		l = n
		goto a
	}
	*I(p.Add(a, u(l9))) = z + 4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aq
	return 0
m:
	N = ap
	goto n
f:
	R = 28
	if l11&3 == 0 {
		goto o
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))))
	if au != l0&255 {
		goto p
	}
	e = l11
	f = R
b:
	w = e
	aa = f
q:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aA != l0&255 {
		goto r
	}
	F = w
s:
	if F != 0 {
		goto t
	}
	ac = l11 + 28
u:
	x = ac - l11
	if x <= 27 {
		goto v
	}
	return -1
j:
	P = ar
	goto k
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if !(A-l8 <= 159) {
		return 0
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = at
	*I(p.Add(a, u(l9))) = A + 4
	Q = 0
	*I(p.Add(a, u(l10))) = Q
	return Q
v:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+i(k[1]))), 0, 1))))
	switch x&-2 + -22 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	if u(g+-97) < 26 {
		goto y
	}
	j = g
z:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if j != aC {
		goto d
	}
	if u(j+-65) < 26 {
		goto A
	}
	ah = j
B:
	*B(p.Add(a, u(l2))) = b(ah)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aD != 1 {
		goto d
	}
	ai = 0
	*B(p.Add(a, u(l1))) = b(ai)
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if aj < ai {
		goto C
	}
	ak = aj
D:
	if ak == 0 {
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	if 159 < J-l8 {
		goto d
	}
	*I(p.Add(a, u(l9))) = J + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = aF
d:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = al + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(g)
	am = 0
	if 21 < x {
		l = am
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, u(l10))) = aG + 1
	l = am
	goto a
e:
	F = 0
	goto s
c:
	if h == 0 {
		goto e
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ay == l0&255 {
		E = c
		t = d
		goto g
	}
	if u(d) < 4 {
		E = c
		t = d
		goto g
	}
	s = c
	C = d
E:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = az ^ l0&255*16843009
	Y = -2139062144
	if (16843008-X|X)&Y != Y {
		e = s
		f = C
		goto b
	}
	Z = s + 4
	D = C + -4
	if 3 < u(D) {
		s = Z
		C = D
		goto E
	}
	E = Z
	t = D
g:
	if t == 0 {
		goto e
	}
	e = E
	f = t
	goto b
o:
	h = 1
	c = l11
	d = R
	goto c
p:
	T = 27
	o = l11 + 1
	if o&3 == 0 {
		h = 1
		c = o
		d = T
		goto c
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if av == l0&255 {
		e = o
		f = T
		goto b
	}
	U = 26
	q = l11 + 2
	if q&3 == 0 {
		h = 1
		c = q
		d = U
		goto c
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aw == l0&255 {
		e = q
		f = U
		goto b
	}
	V = 25
	W = 3
	r = l11 + W
	if r&W == 0 {
		h = 1
		c = r
		d = V
		goto c
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ax == l0&255 {
		e = r
		f = V
		goto b
	}
	h = 1
	c = l11 + 4
	d = 24
	goto c
r:
	ab = aa + -1
	if ab != 0 {
		w = w + 1
		aa = ab
		goto q
	}
	goto e
t:
	ac = F
	goto u
w:
	aB = 80
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(aB)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = ag + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(g)
	return 0
x:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if y == l3 {
		goto F
	}
	ad = -1
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(y+ad)), 0, 1))))
	if u(G+-97) < 26 {
		goto G
	}
	ae = G
H:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if u(H+-97) < 26 {
		goto I
	}
	af = H
J:
	if ae != af {
		l = ad
		goto a
	}
F:
	*I(p.Add(a, u(l4))) = y + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(g)
	return 0
G:
	ae = G & 95
	goto H
I:
	af = H & 95
	goto J
y:
	j = g & 95
	goto z
A:
	ah = j | 32
	goto B
C:
	ak = aE
	goto D
}
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var x, y, z, n, d, a, l, e, f, o, q, g, r, s, t, h i
	var w, j, k, b i
	if l1-l0 < 3 {
		d = l0
		goto b
	}
	if l4&4 == 0 {
		d = l0
		goto b
	}
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if x != 239 {
		d = l0
		goto b
	}
	y = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if y != 187 {
		d = l0
		goto b
	}
	z = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if z == 191 {
		goto f
	}
	n = 0
g:
	d = l0 + n
b:
	if u(l1) <= u(d) {
		b = d
		goto a
	}
	if l2 == 0 {
		b = d
		goto a
	}
	a = d
	l = 1
h:
	e = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	f = e & 255
	if e < 0 {
		goto i
	}
	if u(l3) < u(f) {
		b = a
		goto a
	}
	j = 1
c:
	k = a + j
	if u(l1) <= u(k) {
		b = k
		goto a
	}
	if u(l) < u(l2) {
		a = k
		l = l + 1
		goto h
	}
	b = k
a:
	return b - l0
f:
	n = 3
	goto g
i:
	if u(e) < 4294967234 {
		b = a
		goto a
	}
	if 4294967263 < u(e) {
		goto j
	}
	if l1-a < 2 {
		b = a
		goto a
	}
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	if o&192 != 128 {
		b = a
		goto a
	}
	if u(l3) < u(o&63|f<<6&1984) {
		b = a
		goto a
	}
	j = 2
	goto c
j:
	if 4294967279 < u(e) {
		goto k
	}
	if l1-a < 3 {
		b = a
		goto a
	}
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 2, 1))))
	g = i(*S(p.Add(c, v(u(a))+1)))
	switch f + -224 {
	case 0:
		goto l
	default:
	case 13:
		goto m
	}
	if -65 < g {
		b = a
		goto a
	}
d:
	if q&192 != 128 {
		b = a
		goto a
	}
	r = 63
	if u(l3) < u(g&r<<6|f<<12&61440|q&r) {
		b = a
		goto a
	}
	j = 3
	goto c
k:
	if 4294967284 < u(e) {
		b = a
		goto a
	}
	if l1-a < 4 {
		b = a
		goto a
	}
	s = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 3, 1))))
	t = i(*B(p.Add(c, v(u(a))+2)))
	h = i(*S(p.Add(c, v(u(a))+1)))
	switch f + -240 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	}
	if -65 < h {
		b = a
		goto a
	}
e:
	if t&192 != 128 {
		b = a
		goto a
	}
	if s&192 != 128 {
		b = a
		goto a
	}
	w = 63
	if u(l3) < u(h&w<<12|f<<18&1835008|t<<6&4032|s&w) {
		b = a
		goto a
	}
	j = 4
	goto c
m:
	if g < -96 {
		goto d
	}
	b = a
	goto a
l:
	if g&-32 == -96 {
		goto d
	}
	b = a
	goto a
o:
	if h < -112 {
		goto e
	}
	b = a
	goto a
n:
	if u((h+112)&255) < 48 {
		goto e
	}
	b = a
	goto a
}
func Fn8917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, ag, s, t, w, x, e, f, ah, ai, y, z, A, aj, ak, al i
	var C, d, D, E, F, G, g, h, am, an, H, K, L, ao, ap, aq i
	var k, N, ar, O, P, Q, R, S, l, n, as, T, U, V, W, at i
	var au, av, aw, X, o, Y, Z, aa, ab, q, r, ax, ac, ad, ae, af i
	var ay, az i
	var aA j
	_, _ = aj, ao
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if ag != 0 {
		d = c
		goto c
	}
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+9) <= u(t) {
		y = c
		z = s
		goto d
	}
	w = t << 1
	x = c + 1001
	if u(x) < u(w) {
		goto e
	}
	e = x
f:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, s, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l1))+4))
	y = ai
	z = f
d:
	A = z + y
	aj = 0
	aA = *J(p.Add(a, base.MemoryEA(m, 0, 1528236, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = aA
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 1528244, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 1))) = b(ak)
	al = *I(p.Add(a, v(u(l1))+4))
	C = al + 9
	*I(p.Add(a, v(u(l1))+4)) = C
	d = C
c:
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+7) <= u(E) {
		H = d
		K = D
		goto g
	}
	F = E << 1
	G = d + 999
	if u(G) < u(F) {
		goto h
	}
	g = G
i:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, D, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(l1))+4))
	H = an
	K = h
g:
	L = K + H
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 83877, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ap
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 83880, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+3)), 0, 4))) = aq
	k = *I(p.Add(a, v(u(l1))+4))
	N = k + 7
	*I(p.Add(a, v(u(l1))+4)) = N
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = ar + 1
	O = *I(p.Add(a, u(l1)))
	P = k + 8
	Q = *I(p.Add(a, v(u(l1))+8))
	if u(P) <= u(Q) {
		U = O
		V = N
		W = P
		goto j
	}
	R = Q << 1
	S = k + 1000
	if u(S) < u(R) {
		goto k
	}
	l = S
l:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, O, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	U = n
	V = T
	W = T + 1
j:
	*I(p.Add(a, v(u(l1))+4)) = W
	at = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(U+V)), 0, 1))) = b(at)
	au = *I(p.Add(a, v(u(l0))+8))
	Fn8730(m, au, l1, 19, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aw + -1
	X = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	Y = o + 1
	Z = *I(p.Add(a, v(u(l1))+8))
	if u(Y) <= u(Z) {
		ad = Y
		ae = X
		af = o
		goto m
	}
	aa = Z << 1
	ab = o + 993
	if u(ab) < u(aa) {
		goto n
	}
	q = ab
o:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, X, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(l1))+4))
	ad = ac + 1
	ae = r
	af = ac
m:
	*I(p.Add(a, v(u(l1))+4)) = ad
	ay = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+af)), 0, 1))) = b(ay)
	return
b:
	Fn9185(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = w
	goto f
a:
	return
h:
	g = F
	goto i
k:
	l = R
	goto l
n:
	q = aa
	goto o
}
func Fn9064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, W, ap, A, cE, Q, X, cF, cG, cH, aY, cI, av, cJ, aZ, cK i
	var a0, cL, w, aw, a1, a2, a3, a4, a5, z, R, ax, cM, cN, Y, a6 i
	var a7, cO, cP, f, cQ, a8, aq, s, d, cR, C, ay, cS, cT, Z, a9 i
	var ba, bb, bc, bd, D, aa, az, ab, be, bf, bg, bh, n, bi, bj, cU i
	var cV, cW, cX, aA, aB, b, h, ac, cY, cZ, c0, bk, c1, bl, bm, c2 i
	var c3, ar, ad, E, aC, c4, c5, ae, bn, bo, bp, bq, br, F, af, aD i
	var ag, bs, bt, o, bu, bv, c6, c7, c8, c9, aE, aF, x, bw, bx, by i
	var bz, da, aG, bA, bB, aH, bC, bD, bE, bF, bG, bH, bI, S, bJ, bK i
	var bL, bM, db, aI, G, dc, bN, bO, bP, H, aJ, aK, aL, T, as, bQ i
	var dd, g, bR, at, t, e, de, K, aM, df, dg, ah, bS, bT, bU, bV i
	var bW, L, ai, aN, aj, bX, bY, bZ, b0, q, b1, b2, dh, di, dj, dk i
	var aO, aP, c, l, ak, dl, dm, dn, b3, do, b4, b5, dp, dq, au, al i
	var N, aQ, dr, ds, am, b6, b7, b8, b9, ca, O, an, aR, ao, cb, cc i
	var r, cd, ce, dt, du, dv, dw, aS, aT, y, cf, cg, ch, ci, dx, aU i
	var cj, ck, aV, cl, cm, cn, co, cp, cq, cr, V, cs, ct, cu, cv, dy i
	var aW, P, dz, cw, cx, cy, dA, dB, cz, cA, cB, cC, cD i
	_, _, _, _, _, _, _, _, _, _, _, _ = cS, cV, cZ, c2, c4, c7, df, di, dm, dp, dr, du
	aX = 16
	if u(aX) < u(l0) {
		goto z
	}
	W = aX
A:
	if W&(W+-1) != 0 {
		goto B
	}
	A = W
C:
	if u(l1) < u(-64-A) {
		goto D
	}
	cE = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cE+28)), 0, 4))) = 48
	return 0
B:
	ap = 32
E:
	if u(ap) < u(W) {
		ap = ap << 1
		goto E
	}
	A = ap
	goto C
z:
	W = l0
	goto A
D:
	if u(l1) < 11 {
		goto F
	}
	Q = (l1 + 19) & -16
G:
	X = Fn9056(m, A+Q+12)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto H
	}
	if X == 0 {
		return 0
	}
	cG = 0
	cH = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643072, 1))))
	if cH&2 == cG {
		goto g
	}
	aY = 0
	cI = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, aY, i(17643076), 4))), base.Ui32(i(1))))
	if cI == aY {
		goto g
	}
	av = 1
I:
	cJ = *I(p.Add(a, base.MemoryEA(m, 0, 17643076, 4)))
	if cJ != 0 {
		goto J
	}
	aZ = 0
	cK = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, aZ, i(17643076), 4))), base.Ui32(i(1))))
	if cK == aZ {
		goto g
	}
J:
	if av&63 != 0 {
		goto n
	}
	a0 = Fn9143(m)
	a = m.M
	if a0 != 0 {
		goto K
	}
n:
	av = av + 1
	goto I
F:
	Q = 16
	goto G
H:
	return 0
g:
	w = X + -8
	if (A+-1)&X != 0 {
		goto L
	}
	H = w
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if aJ&3 == 0 {
		goto a
	}
	aK = aJ & -8
	if u(aK) <= u(Q+16) {
		goto a
	}
	aL = 1
	*I(p.Add(a, v(u(H))+4)) = Q | aJ&aL | 2
	T = H + Q
	as = aK - Q
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = as | 3
	bQ = H + aK
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 4, 4)))
	*I(p.Add(a, v(u(bQ))+4)) = dd | aL
	g = T + as
	bR = *I(p.Add(a, v(u(T))+4))
	if bR&aL != 0 {
		c = T
		l = as
		goto b
	}
	if bR&2 == 0 {
		goto h
	}
	at = *I(p.Add(a, u(T)))
	t = at + as
	e = T - at
	de = *I(p.Add(a, k[2]))
	if e == de {
		goto M
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if 255 < u(at) {
		goto N
	}
	aM = *I(p.Add(a, v(u(e))+8))
	if K != aM {
		goto O
	}
	df = 0
	dg = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = dg & base.I32_rotl(i(-2), i(u(at)>>3))
	c = e
	l = t
b:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if ak&2 != 0 {
		goto P
	}
	dl = *I(p.Add(a, k[4]))
	if g != dl {
		goto Q
	}
	dm = 0
	*I(p.Add(a, k[4])) = c
	dn = *I(p.Add(a, k[5]))
	b3 = dn + l
	*I(p.Add(a, k[5])) = b3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b3 | 1
	do = *I(p.Add(a, k[2]))
	if c != do {
		goto h
	}
	b4 = 0
	*I(p.Add(a, k[6])) = b4
	*I(p.Add(a, k[2])) = b4
a:
	dA = 0
	dB = i(*B(p.Add(a, k[7])))
	if dB&2 == dA {
		goto R
	}
	cz = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, cz, i(17643076), 4))), u(cz))
R:
	return H + 8
K:
	cL = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cL+28)), 0, 4))) = a0
	goto n
L:
	aw = X + -4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	a2 = -8
	a3 = 0
	a4 = (X+A+-1)&(a3-A) + a2
	if 15 < u(a4-w) {
		goto S
	}
	a5 = A
T:
	z = a4 + a5
	R = z - w
	ax = a1&a2 - R
	if a1&3 != 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = ax
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(z))) = cM + R
	H = z
	goto o
S:
	a5 = a3
	goto T
U:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Y = 1
	a6 = 2
	*I(p.Add(a, v(u(z))+4)) = ax | cN&Y | a6
	a7 = z + ax
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	*I(p.Add(a, v(u(a7))+4)) = cO | Y
	cP = *I(p.Add(a, u(aw)))
	*I(p.Add(a, u(aw))) = R | cP&Y | a6
	f = w + R
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = cQ | Y
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if a8&Y != 0 {
		b = w
		h = R
		goto c
	}
	if a8&2 == 0 {
		goto i
	}
	aq = *I(p.Add(a, u(w)))
	s = aq + R
	d = w - aq
	cR = *I(p.Add(a, k[2]))
	if d == cR {
		goto V
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if 255 < u(aq) {
		goto W
	}
	ay = *I(p.Add(a, v(u(d))+8))
	if C != ay {
		goto X
	}
	cS = 0
	cT = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = cT & base.I32_rotl(i(-2), i(u(aq)>>3))
	b = d
	h = s
c:
	ac = *I(p.Add(a, v(u(f))+4))
	if ac&2 != 0 {
		goto Y
	}
	cY = *I(p.Add(a, k[4]))
	if f != cY {
		goto Z
	}
	cZ = 0
	*I(p.Add(a, k[4])) = b
	c0 = *I(p.Add(a, k[5]))
	bk = c0 + h
	*I(p.Add(a, k[5])) = bk
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = bk | 1
	c1 = *I(p.Add(a, k[2]))
	if b != c1 {
		goto i
	}
	bl = 0
	*I(p.Add(a, k[6])) = bl
	*I(p.Add(a, k[2])) = bl
d:
	H = z
	goto o
i:
	goto d
j:
	if Z == 0 {
		b = d
		h = s
		goto c
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	bj = bi << 2
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 17642932, 4)))
	if d != cU {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+i(k[8]))), 0, 4))) = n
	if n != 0 {
		goto p
	}
	cV = 0
	cW = *I(p.Add(a, k[9]))
	*I(p.Add(a, k[9])) = cW & base.I32_rotl(i(-2), bi)
	b = d
	h = s
	goto c
ab:
	n = 0
	goto j
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4))) = C
	b = d
	h = s
	goto c
V:
	bg = *I(p.Add(a, v(u(f))+4))
	bh = 3
	if bg&bh != bh {
		b = d
		h = s
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = bg & -2
	*I(p.Add(a, k[6])) = s
	*I(p.Add(a, u(f))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = s | 1
	goto d
W:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if C != d {
		a9 = *I(p.Add(a, v(u(d))+8))
		*I(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 4))) = C
		*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = a9
		n = C
		goto j
	}
	ba = *I(p.Add(a, v(u(d))+20))
	if ba == 0 {
		goto ac
	}
	bc = ba
	bd = d + 20
ad:
	aa = bc
	ab = bd
	D = aa
	az = ab
q:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if be != 0 {
		aa = be
		ab = D + 20
		D = aa
		az = ab
		goto q
	}
	bf = *I(p.Add(a, v(u(D))+16))
	if bf != 0 {
		aa = bf
		ab = D + 16
		D = aa
		az = ab
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = 0
	n = D
	goto j
ac:
	bb = *I(p.Add(a, v(u(d))+16))
	if bb == 0 {
		goto ab
	}
	bc = bb
	bd = d + 16
	goto ad
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = Z
	aA = *I(p.Add(a, v(u(d))+16))
	if aA == 0 {
		goto ae
	}
	*I(p.Add(a, v(u(n))+16)) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 24, 4))) = n
ae:
	aB = *I(p.Add(a, v(u(d))+20))
	if aB == 0 {
		b = d
		h = s
		goto c
	}
	*I(p.Add(a, v(u(n))+20)) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 24, 4))) = n
	b = d
	h = s
	goto c
aa:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	if cX != d {
		goto af
	}
	*I(p.Add(a, v(u(Z))+16)) = n
ag:
	if n == 0 {
		b = d
		h = s
		goto c
	}
	goto p
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4))) = n
	goto ag
r:
	if 255 < u(x) {
		goto ah
	}
	bw = x & -8
	cA = bw + i(k[10])
	bx = bw + 17642668
	by = *I(p.Add(a, k[3]))
	bz = i(1) << (uint(i(u(x)>>3)) % 32)
	if by&bz != 0 {
		goto ai
	}
	*I(p.Add(a, k[3])) = i(j(by) | j(bz))
	aG = bx
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = bx
	*I(p.Add(a, v(u(b))+8)) = aG
	goto d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ad)), 0, 4))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = ad | 1
	if b != bm {
		x = ad
		goto r
	}
	*I(p.Add(a, k[6])) = ad
	goto d
k:
	if ae == 0 {
		goto e
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	bv = bu << 2
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 17642932, 4)))
	if f != c6 {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bv+i(k[8]))), 0, 4))) = o
	if o != 0 {
		goto s
	}
	c7 = 0
	c8 = *I(p.Add(a, k[9]))
	*I(p.Add(a, k[9])) = c8 & base.I32_rotl(i(-2), bu)
	goto e
al:
	o = 0
	goto k
Y:
	*I(p.Add(a, v(u(f))+4)) = ac & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h | 1
	x = h
	goto r
Z:
	bm = *I(p.Add(a, k[2]))
	if f == bm {
		c2 = 0
		*I(p.Add(a, k[2])) = b
		c3 = *I(p.Add(a, k[6]))
		ar = c3 + h
		*I(p.Add(a, k[6])) = ar
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = ar | 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b+ar)), 0, 4))) = ar
		goto d
	}
	ad = ac&-8 + h
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if 255 < u(ac) {
		goto am
	}
	aC = *I(p.Add(a, v(u(f))+8))
	if E != aC {
		goto an
	}
	c4 = 0
	c5 = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = c5 & base.I32_rotl(i(-2), i(u(ac)>>3))
	goto e
am:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if E == f {
		goto ao
	}
	bn = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 12, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = bn
	o = E
	goto k
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4))) = E
	goto e
ao:
	bo = *I(p.Add(a, v(u(f))+20))
	if bo == 0 {
		goto ap
	}
	bq = bo
	br = f + 20
aq:
	af = bq
	ag = br
	F = af
	aD = ag
t:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	if bs != 0 {
		af = bs
		ag = F + 20
		F = af
		aD = ag
		goto t
	}
	bt = *I(p.Add(a, v(u(F))+16))
	if bt != 0 {
		af = bt
		ag = F + 16
		F = af
		aD = ag
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 0
	o = F
	goto k
ap:
	bp = *I(p.Add(a, v(u(f))+16))
	if bp == 0 {
		goto al
	}
	bq = bp
	br = f + 16
	goto aq
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4))) = ae
	aE = *I(p.Add(a, v(u(f))+16))
	if aE == 0 {
		goto ar
	}
	*I(p.Add(a, v(u(o))+16)) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4))) = o
ar:
	aF = *I(p.Add(a, v(u(f))+20))
	if aF == 0 {
		goto e
	}
	*I(p.Add(a, v(u(o))+20)) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4))) = o
	goto e
ak:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	if c9 != f {
		goto as
	}
	*I(p.Add(a, v(u(ae))+16)) = o
at:
	if o == 0 {
		goto e
	}
	goto s
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4))) = o
	goto at
ah:
	if 16777215 < u(x) {
		S = 31
		goto au
	}
	bA = 8
	bB = i(u(x) >> (uint(bA) % 32))
	aH = 16
	bC = i(u(bB+1048320)>>(uint(aH)%32)) & bA
	bD = bB << (uint(bC) % 32)
	bE = i(u(i(j(bD)+j(i(520192))))>>(uint(aH)%32)) & 4
	bF = bD << (uint(bE) % 32)
	bG = i(u(i(j(bF)+j(i(245760))))>>(uint(aH)%32)) & 2
	bH = i(u(bF<<(uint(bG)%32))>>15) - (bE | bC | bG)
	bI = 1
	S = bH<<(uint(bI)%32) | i(u(x)>>(uint(bH+21)%32))&bI + 28
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = S
	*J(p.Add(a, v(u(b))+16)) = 0
	bJ = S << 2
	cB = bJ + i(k[8])
	bK = *I(p.Add(a, k[9]))
	bL = i(1) << (uint(S) % 32)
	if bK&bL != 0 {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4))) = b
	*I(p.Add(a, k[9])) = i(j(bK) | j(bL))
	*I(p.Add(a, v(u(b))+24)) = bJ + 17642932
	*I(p.Add(a, v(u(b))+8)) = b
	*I(p.Add(a, v(u(b))+12)) = b
	goto d
ai:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 4)))
	aG = da
	goto aj
av:
	if S == 31 {
		goto aw
	}
	bM = 25 - i(u(S)>>1)
ax:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	aI = x << (uint(bM) % 32)
	G = db
ay:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if dc&-8 == x {
		goto az
	}
	bN = G + i(u(aI)>>29)&4
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 16, 4)))
	if bO != 0 {
		aI = aI << 1
		G = bO
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bN+16)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+24)) = G
	*I(p.Add(a, v(u(b))+12)) = b
	*I(p.Add(a, v(u(b))+8)) = b
	goto d
aw:
	bM = 0
	goto ax
az:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bP)), 12, 4))) = b
	*I(p.Add(a, v(u(G))+8)) = b
	*I(p.Add(a, v(u(b))+24)) = 0
	*I(p.Add(a, v(u(b))+12)) = G
	*I(p.Add(a, v(u(b))+8)) = bP
	goto i
h:
	goto a
l:
	if ah == 0 {
		c = e
		l = t
		goto b
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	b2 = b1 << 2
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 17642932, 4)))
	if e != dh {
		goto aA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b2+i(k[8]))), 0, 4))) = q
	if q != 0 {
		goto u
	}
	di = 0
	dj = *I(p.Add(a, k[9]))
	*I(p.Add(a, k[9])) = dj & base.I32_rotl(i(-2), b1)
	c = e
	l = t
	goto b
aB:
	q = 0
	goto l
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4))) = aM
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4))) = K
	c = e
	l = t
	goto b
M:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	b0 = 3
	if bZ&b0 != b0 {
		c = e
		l = t
		goto b
	}
	*I(p.Add(a, v(u(g))+4)) = bZ & -2
	*I(p.Add(a, k[6])) = t
	*I(p.Add(a, u(g))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = t | 1
	goto a
N:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if K != e {
		bS = *I(p.Add(a, v(u(e))+8))
		*I(p.Add(a, base.MemoryEA(m, v(u(bS)), 12, 4))) = K
		*I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4))) = bS
		q = K
		goto l
	}
	bT = *I(p.Add(a, v(u(e))+20))
	if bT == 0 {
		goto aC
	}
	bV = bT
	bW = e + 20
aD:
	ai = bV
	aj = bW
	L = ai
	aN = aj
v:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	if bX != 0 {
		ai = bX
		aj = L + 20
		L = ai
		aN = aj
		goto v
	}
	bY = *I(p.Add(a, v(u(L))+16))
	if bY != 0 {
		ai = bY
		aj = L + 16
		L = ai
		aN = aj
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = 0
	q = L
	goto l
aC:
	bU = *I(p.Add(a, v(u(e))+16))
	if bU == 0 {
		goto aB
	}
	bV = bU
	bW = e + 16
	goto aD
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = ah
	aO = *I(p.Add(a, v(u(e))+16))
	if aO == 0 {
		goto aE
	}
	*I(p.Add(a, v(u(q))+16)) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 24, 4))) = q
aE:
	aP = *I(p.Add(a, v(u(e))+20))
	if aP == 0 {
		c = e
		l = t
		goto b
	}
	*I(p.Add(a, v(u(q))+20)) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 24, 4))) = q
	c = e
	l = t
	goto b
aA:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	if dk != e {
		goto aF
	}
	*I(p.Add(a, v(u(ah))+16)) = q
aG:
	if q == 0 {
		c = e
		l = t
		goto b
	}
	goto u
aF:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4))) = q
	goto aG
w:
	if 255 < u(y) {
		goto aH
	}
	cf = y & -8
	cC = cf + i(k[10])
	cg = cf + 17642668
	ch = *I(p.Add(a, k[3]))
	ci = i(1) << (uint(i(u(y)>>3)) % 32)
	if ch&ci != 0 {
		goto aI
	}
	*I(p.Add(a, k[3])) = i(j(ch) | j(ci))
	aU = cg
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(cC)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = cg
	*I(p.Add(a, v(u(c))+8)) = aU
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = al | 1
	if c != b5 {
		y = al
		goto w
	}
	*I(p.Add(a, k[6])) = al
	goto a
m:
	if am == 0 {
		goto f
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	ce = cd << 2
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 17642932, 4)))
	if g != dt {
		goto aK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ce+i(k[8]))), 0, 4))) = r
	if r != 0 {
		goto x
	}
	du = 0
	dv = *I(p.Add(a, k[9]))
	*I(p.Add(a, k[9])) = dv & base.I32_rotl(i(-2), cd)
	goto f
aL:
	r = 0
	goto m
P:
	*I(p.Add(a, v(u(g))+4)) = ak & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l | 1
	y = l
	goto w
Q:
	b5 = *I(p.Add(a, k[2]))
	if g == b5 {
		dp = 0
		*I(p.Add(a, k[2])) = c
		dq = *I(p.Add(a, k[6]))
		au = dq + l
		*I(p.Add(a, k[6])) = au
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = au | 1
		*I(p.Add(a, base.MemoryEA(m, v(u(c+au)), 0, 4))) = au
		goto a
	}
	al = ak&-8 + l
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if 255 < u(ak) {
		goto aM
	}
	aQ = *I(p.Add(a, v(u(g))+8))
	if N != aQ {
		goto aN
	}
	dr = 0
	ds = *I(p.Add(a, k[3]))
	*I(p.Add(a, k[3])) = ds & base.I32_rotl(i(-2), i(u(ak)>>3))
	goto f
aM:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if N == g {
		goto aO
	}
	b6 = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b6)), 12, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = b6
	r = N
	goto m
aN:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4))) = N
	goto f
aO:
	b7 = *I(p.Add(a, v(u(g))+20))
	if b7 == 0 {
		goto aP
	}
	b9 = b7
	ca = g + 20
aQ:
	an = b9
	ao = ca
	O = an
	aR = ao
y:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if cb != 0 {
		an = cb
		ao = O + 20
		O = an
		aR = ao
		goto y
	}
	cc = *I(p.Add(a, v(u(O))+16))
	if cc != 0 {
		an = cc
		ao = O + 16
		O = an
		aR = ao
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = 0
	r = O
	goto m
aP:
	b8 = *I(p.Add(a, v(u(g))+16))
	if b8 == 0 {
		goto aL
	}
	b9 = b8
	ca = g + 16
	goto aQ
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4))) = am
	aS = *I(p.Add(a, v(u(g))+16))
	if aS == 0 {
		goto aR
	}
	*I(p.Add(a, v(u(r))+16)) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 24, 4))) = r
aR:
	aT = *I(p.Add(a, v(u(g))+20))
	if aT == 0 {
		goto f
	}
	*I(p.Add(a, v(u(r))+20)) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4))) = r
	goto f
aK:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 4)))
	if dw != g {
		goto aS
	}
	*I(p.Add(a, v(u(am))+16)) = r
aT:
	if r == 0 {
		goto f
	}
	goto x
aS:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4))) = r
	goto aT
aH:
	if 16777215 < u(y) {
		V = 31
		goto aU
	}
	cj = 8
	ck = i(u(y) >> (uint(cj) % 32))
	aV = 16
	cl = i(u(ck+1048320)>>(uint(aV)%32)) & cj
	cm = ck << (uint(cl) % 32)
	cn = i(u(i(j(cm)+j(i(520192))))>>(uint(aV)%32)) & 4
	co = cm << (uint(cn) % 32)
	cp = i(u(i(j(co)+j(i(245760))))>>(uint(aV)%32)) & 2
	cq = i(u(co<<(uint(cp)%32))>>15) - (cn | cl | cp)
	cr = 1
	V = cq<<(uint(cr)%32) | i(u(y)>>(uint(cq+21)%32))&cr + 28
aU:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = V
	*J(p.Add(a, v(u(c))+16)) = 0
	cs = V << 2
	cD = cs + i(k[8])
	ct = *I(p.Add(a, k[9]))
	cu = i(1) << (uint(V) % 32)
	if ct&cu != 0 {
		goto aV
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4))) = c
	*I(p.Add(a, k[9])) = i(j(ct) | j(cu))
	*I(p.Add(a, v(u(c))+24)) = cs + 17642932
	*I(p.Add(a, v(u(c))+8)) = c
	*I(p.Add(a, v(u(c))+12)) = c
	goto a
aI:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 8, 4)))
	aU = dx
	goto aJ
aV:
	if V == 31 {
		goto aW
	}
	cv = 25 - i(u(V)>>1)
aX:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	aW = y << (uint(cv) % 32)
	P = dy
aY:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if dz&-8 == y {
		goto aZ
	}
	cw = P + i(u(aW)>>29)&4
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 16, 4)))
	if cx != 0 {
		aW = aW << 1
		P = cx
		goto aY
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cw+16)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+24)) = P
	*I(p.Add(a, v(u(c))+12)) = c
	*I(p.Add(a, v(u(c))+8)) = c
	goto a
aW:
	cv = 0
	goto aX
aZ:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cy)), 12, 4))) = c
	*I(p.Add(a, v(u(P))+8)) = c
	*I(p.Add(a, v(u(c))+24)) = 0
	*I(p.Add(a, v(u(c))+12)) = P
	*I(p.Add(a, v(u(c))+8)) = cy
	goto h
}
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ar, e, as, q, at, r, au, s, av, t, aw, w, x, y, z, ax i
	var f, A, C, D, E, ay, c, F, G, az, H, J, K, L, N, O i
	var l, aA, P, d, Q, aB, R, T, aC, U, V, W, X, Y, Z, n i
	var aD, aa, ab, g, aE, ac, ad, ae, af, aF, h, ag, ah, ai, aj, aG i
	var j, ak, al, aH, aI, aJ, aK, aL, am, o, aM, aN, an, ao, ap, k i
	var aq, aO, aP, aQ i
	ar = m.G0
	e = ar - 16
	m.G0 = e
	as = 1
	q = e + 12
	at = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(at+376)), 0, 4)))
	if q == 0 {
		goto e
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = au
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))) = b(as)
	s = Fn9409(m, l2, l3, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if s < 0 {
		goto c
	}
	t = s
f:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aw+t+-1)), 0, 1))) = b(w)
	x = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = x
	y = 58
	z = Fn9470(m, x+1, y)
	a = m.M
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ax == y {
		goto g
	}
	f = w
h:
	if f == 0 {
		goto a
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(A)
	C = f + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = C
	D = 58
	E = Fn9470(m, C, D)
	a = m.M
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ay == D {
		goto i
	}
	c = A
j:
	if c == 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
	G = c + 1
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	H = az + -48
	if 9 < u(H) {
		d = G
		Q = F
		goto k
	}
	J = G
	K = H
	L = 0
l:
	N = 10
	O = L*N + K
	l = J + 1
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	P = aA + -48
	if u(P) < u(N) {
		J = l
		K = P
		L = O
		goto l
	}
	d = l
	Q = O
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = Q
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aB != 58 {
		goto a
	}
	R = 0
	*B(p.Add(a, u(d))) = b(R)
	T = d + 1
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	U = aC + -48
	if 9 < u(U) {
		ab = R
		g = T
		goto m
	}
	V = U
	W = 0
	X = T
n:
	Y = 10
	Z = W*Y + V
	n = X + 1
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aa = aD + -48
	if u(aa) < u(Y) {
		V = aa
		W = Z
		X = n
		goto n
	}
	ab = Z
	g = n
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = ab
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aE != 58 {
		goto a
	}
	ac = 0
	*B(p.Add(a, u(g))) = b(ac)
	ad = g + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = ad
	ae = 58
	af = Fn9470(m, ad, ae)
	a = m.M
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aF == ae {
		goto o
	}
	h = ac
p:
	if h == 0 {
		goto a
	}
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ag)
	ah = h + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = ah
	ai = 58
	aj = Fn9470(m, ah, ai)
	a = m.M
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if aG == ai {
		goto q
	}
	j = ag
r:
	if j == 0 {
		goto a
	}
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(ak)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = j + 1
	ap = l1
	k = ak
s:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if 2 < u(aq) {
		goto t
	}
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 36, 1))) = b(aq)
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ap
	if k == 0 {
		goto u
	}
	aQ = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ+28)), 0, 4))) = k
u:
	m.G0 = e + 16
	return k
c:
	aI = m.G1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < aJ {
		goto v
	}
	aK = *I(p.Add(a, u(l0)))
	o = aK
d:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aI+28)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn9058(m, aN)
	a = m.M
	an = 0
	*I(p.Add(a, u(l2))) = an
	if i(u(o)>>5)&1 != 0 {
		goto w
	}
	ao = an
x:
	ap = 0
	k = ao
	goto s
b:
	return 0
a:
	al = Fn9409(m, l2, l3, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if 0 <= al {
		t = al
		goto f
	}
	goto c
g:
	f = z
	goto h
i:
	c = E
	goto j
o:
	h = af
	goto p
q:
	j = aj
	goto r
v:
	aL = Fn9369(m, l0)
	a = m.M
	am = *I(p.Add(a, u(l0)))
	if aL == 0 {
		o = am
		goto d
	}
	Fn9370(m, l0)
	a = m.M
	o = am
	goto d
w:
	ao = aM
	goto x
}
func Fn11626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, k, U, V, l, W, X, Y, x, Z, aa, d, ab, ac, ad i
	var y, ae, af, z, ag, ah, ai, aj, A, ak, al, C, am, an, ao, D i
	var ap, aq, ar, n, as, at, au, av, aw, ax, ay, o, E, F, G, H i
	var K, L, N, O, h, P, az, aA, e, q, f, g, Q, R, r, aB i
	var S, aC, s, aD, aE, aF, t, aG, aH, aI, aJ, w i
	var aK j
	T = m.G0
	c = T - 32
	m.G0 = c
	k = 1
	U = Fn12006(m, l0, l1, 0, k, k, 12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		w = k
		goto c
	}
	l = 1
	W = Fn12006(m, l0, l1, l, 2, l, 15)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		w = l
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 520, 4)))
	d = m.T0[aa].(func(*base.Module, i) i)(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = ad
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1760, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 1))))
	if af != 0 {
		goto g
	}
	z = y | 2
h:
	*I(p.Add(a, v(u(l0))+52)) = z
	ag = *I(p.Add(a, u(d)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 116, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 5 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 1
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(A)
	*I(p.Add(a, v(u(c))+24)) = A
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	ak = *I(p.Add(a, u(d)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 144, 4)))
	C = m.T0[al].(func(*base.Module, i, i) i)(m, d, c+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if L != 0 {
		goto k
	}
	r = 0
l:
	aB = i(*B(p.Add(a, v(u(c))+28)))
	if aB != 1 {
		s = r
		goto d
	}
	S = 0
	*I(p.Add(a, v(u(c))+24)) = S
	*B(p.Add(a, v(u(c))+28)) = b(S)
	aC = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aC)
	a = m.M
	s = r
d:
	aD = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aD)
	aE = *I(p.Add(a, v(u(l0))+44))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 88, 4)))
	t = aF * s
	*I(p.Add(a, v(u(l0))+80)) = t
	if 65535 < u(t) {
		goto m
	}
	aG = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aG)
e:
	aJ = 1
	*B(p.Add(a, v(u(l0))+105)) = b(aJ)
	w = 0
c:
	m.G0 = c + 32
	return w
b:
	return 0
g:
	z = y
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if ar == 5 {
		goto n
	}
	n = aq
o:
	as = *I(p.Add(a, u(d)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 84, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		o = n
		goto p
	}
	aw = *I(p.Add(a, v(u(d))+44))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 88, 4)))
	ay = base.I32_div_u_s(n, ax)
	o = ay
p:
	E = 16777216
	if u(o) < u(E) {
		goto q
	}
	F = E
r:
	G = F * 10
	H = 16777216
	if u(G) < u(H) {
		goto s
	}
	K = H
t:
	s = K
	goto d
j:
	an = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ao != 1 {
		goto u
	}
	D = 0
	*I(p.Add(a, v(u(c))+24)) = D
	*B(p.Add(a, v(u(c))+28)) = b(D)
	ap = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ap)
	a = m.M
u:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
n:
	n = 22
	goto o
q:
	F = o
	goto r
s:
	K = G
	goto t
k:
	N = *I(p.Add(a, u(C)))
	O = N + L
	h = N
	P = 0
v:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if az != 37 {
		q = h
		goto f
	}
	if h == O+-1 {
		q = h
		goto f
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	e = h + 1
	switch aA + -68 {
	case 0, 20, 21, 52:
		goto w
	default:
		q = e
	case 4, 39:
		goto x
	case 5, 15, 17, 18, 31, 32, 33, 36, 37, 40, 41, 44, 47, 49, 50, 53:
		goto y
	case 9, 19:
		f = e
		g = 64
		goto a
	case 16:
		goto z
	case 29, 30:
		goto A
	case 34:
		goto B
	case 38:
		goto C
	case 46:
		goto D
	}
f:
	f = q
	g = 1
a:
	Q = g + P
	R = f + 1
	if R != O {
		h = R
		P = Q
		goto v
	}
	r = Q
	goto l
B:
	f = e
	g = 6
	goto a
z:
	f = e
	g = 8
	goto a
D:
	f = e
	g = 11
	goto a
x:
	f = e
	g = 7
	goto a
y:
	f = e
	g = 2
	goto a
C:
	f = e
	g = 3
	goto a
A:
	f = e
	g = 32
	goto a
w:
	f = e
	g = 4
	goto a
m:
	if !(16777215 < u(t)) {
		aH = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aH)
		goto e
	}
	aI = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aI)
	goto e
}
func Fn12158(m *base.Module, l0 int32) int64 {
	a := m.M
	var H, o, K, L, N, O, q, P, Q, R, S, r, T, U, s, t i
	var V, f, W, X, w, Y, Z, aa, ab i
	var d, h, x, y, c, ac, ad, z, A, k, g, C, D, ae, E, F j
	var l, G, e, n j
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 132, 4)))
	d = m.T0[L].(func(*base.Module, i) j)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	h = m.T0[Q].(func(*base.Module, i) j)(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*B(p.Add(a, v(u(l0))+104)) = b(S)
	r = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 106, 1))))
	if U != 0 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 0 {
		e = 0
		goto b
	}
	if -1 < h {
		goto e
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 107, 1))))
	if V != 0 {
		goto e
	}
	x = 0
	y = x - h
	if 19 < v(y) {
		e = x
		goto b
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(y)<<3)), 14720976, 8)))
	f = i(*B(p.Add(a, v(u(l0))+107)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if W != 1 {
		goto h
	}
	if f&1 == 0 {
		goto i
	}
	ac = base.I64_rem_u_s(d, c)
	z = ac
j:
	return d - z
a:
	return 0
e:
	return d
d:
	return 0 - n
b:
	return e
c:
	e = 0
	goto b
g:
	ab = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ab)
	goto c
h:
	if -1 < d {
		goto k
	}
	if f&1 == 0 {
		goto l
	}
k:
	A = base.I64_rem_u_s(d, c)
	k = d - A
	if v(j(v(c)>>1)) <= v(A) {
		goto m
	}
	g = k
n:
	if -1 < g {
		e = g
		goto b
	}
	if f&1 != 0 {
		e = g
		goto b
	}
	Fn13471(m, l0, 774777)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
i:
	ad = base.I64_rem_s(d, c)
	z = ad
	goto j
l:
	if d != j(-9223372036854775807-1) {
		goto o
	}
	C = h + 19
	if 18 < v(C) {
		goto f
	}
	if j(1)<<(uint(C)%64)&388641 == 0 {
		goto f
	}
	Fn13471(m, l0, 774777)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
p:
	if f&1 != 0 {
		goto q
	}
	w = 774777
r:
	Fn13471(m, l0, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
m:
	if v(k^-1) < v(c) {
		goto p
	}
	g = k + c
	goto n
q:
	w = 984066
	goto r
o:
	E = 0 - d
	F = base.I64_rem_u_s(E, c)
	l = E - F
	if v(j(v(c)>>1)) <= v(F) {
		goto s
	}
	n = l
	goto d
f:
	D = j(-9223372036854775807 - 1)
	ae = base.I64_rem_s(D, c)
	return D - ae
s:
	if v(l^-1) < v(c) {
		n = 0
		goto d
	}
	G = l + c
	if -1 < G {
		n = G
		goto d
	}
	Fn13471(m, l0, 774777)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, o, b, c, A, e, d, ac, ad, ae, af, ag, s, q, ah, t i
	var C, D, f, E, ai, aj, ak, al, k, F, G, am, an, H, K, L i
	var h, w, r, ao, x, N, O, g, P, ap, aq, ar, as, l, Q, R i
	var at, au, S, T, U, j, V, av, aw, ax, W, X, ay, y, az, aA i
	var Y, aB, Z, aC, aa, aD, z, aE, aF, n i
	_ = ac
	ab = m.G0
	o = ab - 208
	m.G0 = o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = 1
	e = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, u(l1)))
	ac = base.B2i32(e == d)
	if e == d {
		goto h
	}
	if c != 0 {
		goto h
	}
	if b == 0 {
		n = A
		goto d
	}
h:
	if e == d {
		goto i
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	af = Fn9471(m, ad, ae)
	a = m.M
	if af == 0 {
		goto i
	}
	if e != 15060140 {
		goto p
	}
	if c <= b {
		goto a
	}
g:
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = d
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = aD
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = z
a:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aE | aF
q:
	n = 0
d:
	m.G0 = o + 208
	return n
i:
	if c < b {
		goto a
	}
	if b < c {
		goto g
	}
	if e == d {
		goto a
	}
	if c != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 4294967296
	n = A
	goto d
p:
	if d != 15060140 {
		goto s
	}
	if c < b {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = 15060140
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = ag
	goto j
s:
	if l2&1 == 0 {
		goto t
	}
	s = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if q&128 != 0 {
		goto u
	}
	ah = *I(p.Add(a, u(l1)))
	k = ah
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	G = 16512
	if q&G != G {
		goto k
	}
	if F&128 == 0 {
		goto k
	}
	am = *I(p.Add(a, v(u(l0))+4))
	an = *I(p.Add(a, v(u(l1))+4))
	if am == an {
		h = 1
		goto b
	}
k:
	if F&4096 == 0 {
		goto l
	}
	H = 1
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(l1))+4))
	if K < L {
		h = H
		goto b
	}
	if q&4096 != 0 {
		goto l
	}
	if K == L {
		h = H
		goto b
	}
l:
	h = 0
b:
	if h != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if r&128 != 0 {
		goto v
	}
	ao = *I(p.Add(a, u(l0)))
	l = ao
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	R = 16512
	if r&R != R {
		goto m
	}
	if Q&128 == 0 {
		goto m
	}
	at = *I(p.Add(a, v(u(l1))+4))
	au = *I(p.Add(a, v(u(l0))+4))
	if at == au {
		j = 1
		goto c
	}
m:
	if Q&4096 == 0 {
		goto n
	}
	S = 1
	T = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, v(u(l0))+4))
	if T < U {
		j = S
		goto c
	}
	if r&4096 != 0 {
		goto n
	}
	if T == U {
		j = S
		goto c
	}
n:
	j = 0
c:
	if j != 0 {
		goto g
	}
t:
	if l2&2 == 0 {
		goto o
	}
	if b <= c {
		goto w
	}
	if 2 < b {
		goto a
	}
w:
	if c < 3 {
		goto o
	}
	if b < c {
		goto g
	}
o:
	V = 1
	*I(p.Add(a, v(u(l0))+4)) = V
	*I(p.Add(a, u(l0))) = 15060140
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = av | aw
	n = V
	goto d
u:
	t = 1
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l1))+4))
	if C < D {
		h = t
		goto b
	}
	f = *I(p.Add(a, u(l1)))
	if C != D {
		k = f
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if E&128 == 0 {
		h = t
		goto b
	}
	if q&16384 == 0 {
		k = f
		goto e
	}
	if E&16384 != 0 {
		k = f
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if u(ai) <= u(aj) {
		k = f
		goto e
	}
	ak = *I(p.Add(a, v(u(s))+84))
	al = *I(p.Add(a, v(u(f))+84))
	if ak == al {
		h = t
		goto b
	}
	k = f
	goto e
v:
	x = 1
	N = *I(p.Add(a, v(u(l1))+4))
	O = *I(p.Add(a, v(u(l0))+4))
	if N < O {
		j = x
		goto c
	}
	g = *I(p.Add(a, u(l0)))
	if N != O {
		l = g
		goto f
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if P&128 == 0 {
		j = x
		goto c
	}
	if r&16384 == 0 {
		l = g
		goto f
	}
	if P&16384 != 0 {
		l = g
		goto f
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 88, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	if u(ap) <= u(aq) {
		l = g
		goto f
	}
	ar = *I(p.Add(a, v(u(w))+84))
	as = *I(p.Add(a, v(u(g))+84))
	if ar == as {
		j = x
		goto c
	}
	l = g
	goto f
r:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	W = 16
	X = ax & W
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if ay&W == 0 {
		goto x
	}
	y = 0
	if X == y {
		n = y
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 1
	n = y
	goto d
x:
	if X != 0 {
		*I(p.Add(a, v(u(l0))+4)) = b
		*I(p.Add(a, u(l0))) = d
		az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = az
		goto q
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryFill(m, o+12, i(0), i(196))
	Y = Fn52009(m, aA, 16, 0, o+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto y
	}
	Z = 1
	*I(p.Add(a, v(u(l0))+4)) = Z
	*I(p.Add(a, u(l0))) = Y
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 13, 1))))
	if aC&16 != 0 {
		goto z
	}
	aa = 3
A:
	z = aa
	goto j
y:
	return 0
z:
	aa = Z
	goto A
}
func Fn13421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, g, t, w, x, y, z, h, A, k, l, C, D, E, n i
	var F, G, H, J, o, K, L, N, O, P, Q, d, R, S, T, U i
	var q, V, W, X, Y, r, Z, aa, ab, e, ac, ad, f, ae, af, ag i
	var ah, ai j
	s = m.G0
	c = s - 64
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(g)
	*B(p.Add(a, v(u(c))+36)) = b(g)
	*I(p.Add(a, v(u(c))+32)) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l0, c+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if (x|z)&1 == 0 {
		goto f
	}
	e = 1
e:
	ac = i(*B(p.Add(a, v(u(c))+56)))
	if ac != 1 {
		goto c
	}
	ad = i(*B(p.Add(a, v(u(c))+36)))
	if ad&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+32))
	if f == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	m.T0[af].(func(*base.Module, i))(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
c:
	m.G0 = c + 64
	return e
g:
	U = *I(p.Add(a, v(u(c))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if q == 0 {
		goto h
	}
	V = *I(p.Add(a, u(c)))
	m.T0[q].(func(*base.Module, i))(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
h:
	Y = *I(p.Add(a, v(u(c))+28))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if r == 0 {
		e = l
		goto e
	}
	Z = *I(p.Add(a, v(u(c))+16))
	m.T0[r].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto j
	}
	e = l
	goto e
a:
	O = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if P != 1 {
		goto d
	}
	Q = i(*B(p.Add(a, v(u(c))+36)))
	if Q&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+32))
	if d == 0 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
d:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
b:
	return 0
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if h != 0 {
		goto k
	}
	k = 1016608
l:
	*I(p.Add(a, v(u(c))+28)) = 9780968
	*I(p.Add(a, v(u(c))+24)) = 5071
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = 9781020
	*I(p.Add(a, v(u(c))+8)) = 5072
	l = Fn28923(m, c+32, c+16, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
	goto g
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 140, 4)))
	k = A
	goto l
m:
	D = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if n == 0 {
		goto n
	}
	F = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto o
	}
n:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if o == 0 {
		goto p
	}
	K = *I(p.Add(a, v(u(c))+16))
	m.T0[o].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto q
	}
p:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, t, G, e, n, H, w, x, K, d, L, N, O, P, Q i
	var l, f, g, R, S, T, U, V, W, X, y, Y, Z, aa, ab, ac i
	var ad, z, A, ae, h, C, D, k, af, ag, E, ah, ai, o, aj, ak i
	var al, q, r, s, am, an, c i
	var ao, ap j
	F = m.G0
	b = F - 32
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	if t != 0 {
		e = t
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	e = G
e:
	n = *I(p.Add(a, v(u(l1))+172))
	if n != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+156))
	if H != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+100))
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 332, 4)))
	if K != 0 {
		c = 0
		goto a
	}
b:
	d = 0
	L = *I(p.Add(a, v(u(l1))+144))
	if base.B2i32(n == d)&base.B2i32(L != d) != 0 {
		c = d
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1070, 1))))
	if N&1 != 0 {
		c = d
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+120))
	if O != 0 {
		c = d
		goto a
	}
	P = *I(p.Add(a, v(u(l1))+156))
	if P != 0 {
		c = d
		goto a
	}
	if n != 0 {
		goto f
	}
	Q = *I(p.Add(a, v(u(l1))+176))
	if Q == 0 {
		goto g
	}
f:
	l = l1 + 444
	f = *I(p.Add(a, v(u(l1))+16))
	g = *I(p.Add(a, v(u(l1))+12))
	R = *I(p.Add(a, v(u(l1))+192))
	if R == 0 {
		q = f
		r = g
		s = l
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if T != 13 {
		q = f
		r = g
		s = l
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 840, 4)))
	V = *I(p.Add(a, v(u(e))+836))
	if U == V {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if W != 0 {
		y = 0
		goto i
	}
	X = *I(p.Add(a, v(u(l1))+452))
	y = X
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	Y = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, v(u(b))+16)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = Y
	Z = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, v(u(b))+20)) = Z
	ao = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = ao
	ap = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = ap
	aa = Fn15655(m, e, b+8, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	z = aa | y
j:
	if z&15 != 0 {
		c = d
		goto a
	}
	A = 0
	Fn52178(m, 1345, A, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	c = 1
a:
	m.G0 = b + 32
	return c
d:
	am = Fn15186(m, l0, s, r, q, l2, l3, e, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	c = am
	goto a
g:
	h = *I(p.Add(a, v(u(l1))+520))
	if h == 0 {
		goto k
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if C == D {
		c = d
		goto a
	}
	k = C
l:
	af = *I(p.Add(a, u(h)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	E = 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+ag<<(uint(E)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+k&255<<(uint(E)%32))), 0, 4)))
	o = Fn15188(m, l0, ai, l2, l3, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if o != 0 {
		c = o
		goto a
	}
	if base.B2i32(D+-1 == k) == 0 {
		k = k + 1
		goto l
	}
	c = o
	goto a
h:
	ac = Fn15189(m, l0, l, g, f, l2)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		z = ac
		goto j
	}
c:
	return 0
k:
	ak = *I(p.Add(a, v(u(l1))+16))
	al = *I(p.Add(a, v(u(l1))+12))
	q = ak
	r = al
	s = l1 + 444
	goto d
}
func Fn15969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, z, R, S, T, U, f, d, A, g, V, C, W i
	var D, E, X, Y, Z, aa, c, ab, ac, h, F, ad, l, G, ae, n i
	var o, af, q, H, e, K, r, L, s, ag, t, w, ah, x, y, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var N, ar j
	_, _, _, _ = Z, ak, an, ap
	O = m.G0
	b = O - 64
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 652, 4)))
	z = l1 + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = z
	*I(p.Add(a, v(u(b))+36)) = Q
	*I(p.Add(a, v(u(b))+32)) = P
	Fn52178(m, l3, 0, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	f = S
	d = -40
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[12]))), 0, 4)))
	if l3 < g {
		goto b
	}
	if A+g <= l3 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	C = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+(l3-g)<<(uint(C)%32)+f<<(uint(C)%32))), 0, 4)))
	E = W
e:
	X = *I(p.Add(a, v(u(l1))+20))
	Y = *I(p.Add(a, v(u(l1))+652))
	*I(p.Add(a, v(u(b))+20)) = Y
	*I(p.Add(a, v(u(b))+16)) = X
	Z = Fn16042(m, 17823484, l0, 11, E, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Fn9626(m, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	F = Fn64572(m, ac, 65536, h, h)
	a = m.M
	if F == h {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 3
f:
	N = base.I64_extend_i32_u(l2)
	ad = *I(p.Add(a, u(c)))
	l = 0
	G = Fn64572(m, ad, 2, l, l)
	a = m.M
	if G == l {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = N
g:
	ae = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, ae, 1024, n, n)
	a = m.M
	if o == n {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 15
	*I(p.Add(a, u(o))) = 441699
h:
	af = *I(p.Add(a, u(c)))
	q = 0
	H = Fn64572(m, af, 128, q, q)
	a = m.M
	if H == q {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 1584
i:
	e = 43
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[13]))), 0, 1))))
	if K == 47 {
		goto c
	}
	if K == 92 {
		goto c
	}
	r = -1
	L = e + r
	if L != r {
		e = L
		goto j
	}
	s = r
k:
	ag = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, ag, 64, t, t)
	a = m.M
	if w == t {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 42 - s
	*I(p.Add(a, u(w))) = s + 510906
l:
	ah = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ah, 256, x, x)
	a = m.M
	if y == x {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 18
	*I(p.Add(a, u(y))) = 209804
m:
	ai = *I(p.Add(a, v(u(l1))+20))
	aj = *I(p.Add(a, v(u(l1))+652))
	*I(p.Add(a, v(u(b))+8)) = z
	*I(p.Add(a, v(u(b))+4)) = aj
	*I(p.Add(a, u(b))) = ai
	ak = Fn9627(m, c, N, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto n
	}
	ap = Fn9629(m, c)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
o:
	E = 433701
	goto e
b:
	D = d + 4
	if D != 0 {
		f = A + f
		d = D
		goto d
	}
	goto o
c:
	s = e
	goto k
n:
	am = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = Fn9629(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
}
func Fn16659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, q, J, K, L, c, r, s, N, O, P, d, k, Q, R, S i
	var g, T, l, U, V, W, e, X, Y, Z, t, w, aa, h, x, y i
	var ab, ac, ad, n, ae, af, ag, ah, z, A, ai, C, o, D, aj, E i
	var ak, al, am, F, an, ao, ap, f, G, aq, ar, j i
	H = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = 1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if J != q {
		goto c
	}
	K = Fn13023(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		j = q
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if r == 0 {
		goto d
	}
	s = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4)))
	*I(p.Add(a, v(u(c))+392)) = N + s
	O = Fn10178(m, r, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		j = s
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+12))
	k = *I(p.Add(a, v(u(l0))+164))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 1))))
	if Q != 0 {
		h = d
		x = k
		goto e
	}
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(T-l) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(g))+4)) = l + 8
	e = l
g:
	if e != 0 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 0
i:
	t = *I(p.Add(a, v(u(l0))+164))
	w = *I(p.Add(a, v(u(l1))+12))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4))) = aa
	h = w
	x = t
e:
	y = 1
	*B(p.Add(a, v(u(l0))+108)) = b(y)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 424, 4)))
	*I(p.Add(a, v(u(h))+424)) = ab + y
	ac = i(*B(p.Add(a, v(u(l0))+111)))
	ad = ac | 8
	*B(p.Add(a, v(u(l0))+111)) = b(ad)
	z = h
	A = x
j:
	ai = *I(p.Add(a, v(u(l0))+128))
	if ai == 0 {
		f = z
		G = A
		goto k
	}
	C = 0
	o = C
	D = C
l:
	aj = *I(p.Add(a, v(u(l0))+116))
	E = aj + o
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	al = Fn10068(m, ak, l1, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		j = 1
		goto b
	}
	F = D + 1
	an = *I(p.Add(a, v(u(l0))+128))
	if u(F) < u(an) {
		o = o + 4
		D = F
		goto l
	}
	ao = *I(p.Add(a, v(u(l1))+12))
	ap = *I(p.Add(a, v(u(l0))+164))
	f = ao
	G = ap
k:
	if G != 0 {
		goto m
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 388, 4)))
	*I(p.Add(a, v(u(f))+388)) = aq + -1
c:
	j = 0
b:
	return j
a:
	return 0
d:
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 1))) = b(n)
	ae = *I(p.Add(a, v(u(c))+424))
	*I(p.Add(a, v(u(c))+424)) = ae + n
	af = i(*B(p.Add(a, v(u(l0))+111)))
	ag = af | 4
	*B(p.Add(a, v(u(l0))+111)) = b(ag)
	ah = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+388)) = ah + n
	z = c
	A = 0
	goto j
f:
	U = Fn52150(m, g, 8)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		e = U
		goto g
	}
	m.ExcPending = 0
	m.G0 = H
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = k + 24
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	*I(p.Add(a, v(u(d))+68)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = e
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, v(u(d))+72)) = Z + 1
	goto i
m:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 392, 4)))
	*I(p.Add(a, v(u(f))+392)) = ar + -1
	goto c
}
func Fn17319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, o, y, z, A, C, D, f, E, F, G, H, J, K, L i
	var N, O, P, Q, q, R, S, r, T, g, U, V, W, h, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, s, ai, aj, t, ak, k, al i
	var am, an, w, ao, ap, aq, l, ar, as, at, au, d, av, aw, n, ax i
	var ay, az, e i
	var aA, aB, aC j
	_ = ab
	x = m.G0
	c = x - 48
	m.G0 = c
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(o)
	*B(p.Add(a, v(u(c))+20)) = b(o)
	*I(p.Add(a, v(u(c))+16)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = l0 + 160
	E = Fn17311(m, y, 0, f, C, c+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 106, 1))))
	if J != 1 {
		goto i
	}
h:
	K = 1
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	d = 0
f:
	av = i(*B(p.Add(a, v(u(c))+40)))
	if av != 1 {
		e = d
		goto b
	}
	aw = i(*B(p.Add(a, v(u(c))+20)))
	if aw&1 != 0 {
		e = d
		goto b
	}
	n = *I(p.Add(a, v(u(c))+16))
	if n == 0 {
		e = d
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	m.T0[ay].(func(*base.Module, i))(m, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 48
	return e
j:
	ap = i(*B(p.Add(a, v(u(c))+40)))
	if ap != 1 {
		goto d
	}
	aq = i(*B(p.Add(a, v(u(c))+20)))
	if aq&1 != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(c))+16))
	if l == 0 {
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	m.T0[as].(func(*base.Module, i))(m, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	au = 0
	*B(p.Add(a, v(u(l0))+106)) = b(au)
	e = f
	goto b
c:
	U = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if V != 1 {
		goto e
	}
	W = i(*B(p.Add(a, v(u(c))+20)))
	if W&1 != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(c))+16))
	if h == 0 {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	m.T0[Y].(func(*base.Module, i))(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	aa = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	if aa == 0 {
		goto k
	}
	m.ExcPending = 1
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = 0
	Fn28937(m, c+8, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(c))+8))
	O = *I(p.Add(a, v(u(c))+12))
	P = Fn28764(m, f, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto j
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		d = 0
		goto f
	}
	R = *I(p.Add(a, v(u(l0))+44))
	S = i(*B(p.Add(a, v(u(l0))+40)))
	if S != 1 {
		goto l
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	T = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, T)
	a = m.M
l:
	g = 0
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+28)) = g
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = R
	d = l0 + 24
	goto f
k:
	m.G0 = c
	ab = Fn9042(m, i(aB))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 664, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	Fn25232(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(s)
	if s != 0 {
		w = 0
		goto m
	}
	ai = *I(p.Add(a, v(u(l0))+44))
	aj = i(*B(p.Add(a, v(u(l0))+40)))
	if aj != 1 {
		goto n
	}
	t = 0
	*I(p.Add(a, v(u(l0))+36)) = t
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	ak = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ak)
	a = m.M
n:
	k = 0
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	*I(p.Add(a, v(u(l0))+36)) = k
	*I(p.Add(a, v(u(l0))+28)) = k
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ai
	w = l0 + 24
m:
	Fn9043(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = w
	goto b
g:
	al = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		{
			m.ExcTag = u(al)
			m.ExcVals[0] = v(aC)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, k, L, V, N, W, X, O, l, Y, c, n, P, o, q, Z i
	var d, r, Q, s, t, aa, e, w, R, x, y, ab, f, z, S, A i
	var C, ac, g, D, T, E, F, ad, h, G, U, H, J, ae, j, af i
	_ = W
	if l0 == l1 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if K == 0 {
		goto b
	}
	Fn9058(m, K)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
b:
	k = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if L == k {
		N = k
		goto c
	}
	V = Fn9478(m, L)
	a = m.M
	N = V
c:
	W = Fn17650(m, l0, N)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l == 0 {
		c = k
		goto e
	}
	Y = Fn9478(m, l)
	a = m.M
	c = Y
e:
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, O, l, c)
f:
	n = 0
	P = O + c
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(n)
	o = P + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if q == n {
		d = n
		goto g
	}
	Z = Fn9478(m, q)
	a = m.M
	d = Z
g:
	if d == 0 {
		goto h
	}
	base.MemoryCopy(m, o, q, d)
h:
	r = 0
	Q = o + d
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(r)
	s = Q + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if t == r {
		e = r
		goto i
	}
	aa = Fn9478(m, t)
	a = m.M
	e = aa
i:
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, s, t, e)
j:
	w = 0
	R = s + e
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(w)
	x = R + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if y == w {
		f = w
		goto k
	}
	ab = Fn9478(m, y)
	a = m.M
	f = ab
k:
	if f == 0 {
		goto l
	}
	base.MemoryCopy(m, x, y, f)
l:
	z = 0
	S = x + f
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(z)
	A = S + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if C == z {
		g = z
		goto m
	}
	ac = Fn9478(m, C)
	a = m.M
	g = ac
m:
	if g == 0 {
		goto n
	}
	base.MemoryCopy(m, A, C, g)
n:
	D = 0
	T = A + g
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(D)
	E = T + 1
	*I(p.Add(a, v(u(l0))+4)) = E
	F = *I(p.Add(a, v(u(l1))+4))
	if F == D {
		h = D
		goto o
	}
	ad = Fn9478(m, F)
	a = m.M
	h = ad
o:
	if h == 0 {
		goto p
	}
	base.MemoryCopy(m, E, F, h)
p:
	G = 0
	U = E + h
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(G)
	H = U + 1
	*I(p.Add(a, u(l0))) = H
	J = *I(p.Add(a, u(l1)))
	if J == G {
		j = G
		goto q
	}
	ae = Fn9478(m, J)
	a = m.M
	j = ae
q:
	if j == 0 {
		goto r
	}
	base.MemoryCopy(m, H, J, j)
r:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+j)), 0, 1))) = b(af)
a:
	return l0
d:
	return 0
}
func Fn17741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, c, j, f, k, d, l, n, e, o i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = Fn17752(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == l1 {
		goto b
	}
	if b == l2 {
		e = b
		goto c
	}
	c = b
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j != 124 {
		e = c
		goto c
	}
	f = c + 1
	k = *I(p.Add(a, v(u(l0))+36))
	d = Fn17752(m, l0, f, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == d {
		goto b
	}
	Fn17749(m, l0, g, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != l2 {
		c = d
		goto d
	}
	e = d
c:
	return e
b:
	Fn17751(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, d, a, c, e, f i
	b = Fn17908(m, l0, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == l1 {
		goto b
	}
	a = b
c:
	c = Fn17908(m, l0, a, l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != c {
		a = c
		goto c
	}
	return a
b:
	Fn17751(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, l, n, c, d, w, x, y, z, e, A, g, C, D, h i
	var E, F, o, q, G, H, f, r, J, k, K, L, N, O, P, s i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah i
	var ai, aj j
	_ = A
	t = m.G0
	b = t - 32
	m.G0 = b
	l = l2 - l1
	if l < 2 {
		goto b
	}
	n = l + -2
	c = 0
g:
	d = l1 + c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if w != 61 {
		goto h
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	if x == 93 {
		goto i
	}
	if n != c {
		goto f
	}
b:
	Fn17828(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if d == l2 {
		goto b
	}
	Fn17867(m, b+20, l0, l1, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	A = base.B2i32(e < 0)
	if e < 0 {
		goto j
	}
	g = e
k:
	if g != 0 {
		goto l
	}
	Fn17868(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = c + 1
	goto g
h:
	if n == c {
		goto b
	}
	goto f
c:
	return 0
e:
	ab = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < ab {
		goto n
	}
	ac = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
n:
	ae = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < ae {
		goto o
	}
	af = *I(p.Add(a, v(u(b))+20))
	ag = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, af, ag&2147483647)
	a = m.M
o:
	m.G0 = b + 32
	return d + 2
d:
	X = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < Y {
		goto p
	}
	Z = *I(p.Add(a, v(u(b))+20))
	aa = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
l:
	D = *I(p.Add(a, v(u(b))+20))
	if e < 0 {
		goto q
	}
	h = b + 20
r:
	Fn17869(m, b+8, l0, h, h+g, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(b))+12))
	o = i(*S(p.Add(a, v(u(b))+19)))
	if o < 0 {
		goto s
	}
	q = o
t:
	if q == 0 {
		goto u
	}
	Fn15182(m, l3+68, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
j:
	g = z
	goto k
q:
	h = D
	goto r
a:
	T = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < U {
		goto v
	}
	V = *I(p.Add(a, v(u(b))+8))
	W = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, V, W&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto d
u:
	H = *I(p.Add(a, v(u(b))+24))
	f = i(*S(p.Add(a, v(u(b))+31)))
	if f < 0 {
		goto w
	}
	r = f
x:
	switch r + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	Fn17868(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
s:
	q = F
	goto t
y:
	P = *I(p.Add(a, v(u(b))+20))
	if f < 0 {
		goto A
	}
	s = b + 20
B:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	Fn17826(m, l3, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
z:
	J = *I(p.Add(a, v(u(b))+20))
	if f < 0 {
		goto C
	}
	k = b + 20
D:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	Fn17865(m, l3, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
w:
	r = H
	goto x
C:
	k = J
	goto D
A:
	s = P
	goto B
}
func Fn17908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, s, h, e, t, j, w, x, f, y, k, z, A, C i
	var D, l, E, g, F, G, H, J, d, n, K, L, N, o, O i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = Fn17909(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != l1 {
		d = c
		goto b
	}
	if c == l2 {
		d = c
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch h + -36 {
	case 0:
		goto d
	case 1, 2, 3:
		d = c
		goto b
	case 4:
		goto e
	default:
	}
	if h != 94 {
		d = c
		goto b
	}
	e = Fn9012(m, 12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+36))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = w
	*I(p.Add(a, u(e))) = 10037992
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(j))+4)) = e
	x = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(x&2032 == 1536))
	d = c + 1
b:
	if d == l1 {
		o = d
		goto f
	}
	n = 1
	K = *I(p.Add(a, v(u(l0))+16))
	L = Fn17766(m, l0, d, l2, r, q+n, K+n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = L
f:
	return o
c:
	Fn17769(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	Fn17773(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+24))
	l = 1
	*I(p.Add(a, v(u(l0))+24)) = D + l
	E = *I(p.Add(a, v(u(l0))+16))
	g = Fn17741(m, l0, c+l, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == l2 {
		goto c
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if G != 41 {
		goto c
	}
	Fn17774(m, l0, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = J + -1
	d = g + 1
	goto b
d:
	f = Fn9012(m, 12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+36))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = z
	*I(p.Add(a, u(f))) = 10038064
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(k))+4)) = f
	A = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(base.B2i32(A&2032 == 1536))
	d = c + 1
	goto b
}
func Fn18879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, b, T, U, w, e, x, f, y, h, z, k, l, V, n, W i
	var X, Y, A, B, C, E, c, F, G, Z, H, o, K, q, r, aa i
	var s, g i
	var ab, L, N d
	var O, ac, t, ad, P, Q, ae, af, ag, ah, ai, R j
	S = m.G0
	b = S - 128
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if T == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
c:
	*I(p.Add(a, v(u(l0))+28)) = l2
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = ab
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = U
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	e = l1 + 80
	if w == e {
		goto d
	}
	x = l0 + 72
	f = w
	O = 0
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if y == 0 {
		goto f
	}
	h = y
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if z != 0 {
		h = z
		goto g
	}
	n = h
h:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	t = ac + O
	if n != e {
		f = n
		O = t
		goto e
	}
	if base.B2i32(t == 0) == 0 {
		goto i
	}
d:
	ad = *J(p.Add(a, v(u(l1))+24))
	if ad == 0 {
		goto j
	}
	L = d(1)
k:
	*D(p.Add(a, v(u(l0))+16)) = L
	g = 0
a:
	m.G0 = b + 128
	return g
i:
	P = *J(p.Add(a, v(u(l1))+24))
	N = base.F64_convert_i64_u(P + t)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(P), N)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	X = Fn18877(m, x, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		g = 1
		goto a
	}
	A = 0
	B = *I(p.Add(a, v(u(l1))+76))
	if B == e {
		g = A
		goto a
	}
	C = b + 84
	E = b + 28
	Q = 0
	c = B
l:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	F = b + 16
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = af
	ag = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ag
	G = c + 36
	base.MemoryCopy(m, E, G, i(36))
	ah = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = E
	ai = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = ai
	base.MemoryCopy(m, C, G, i(36))
	R = ae + Q
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = base.F64_div(base.F64_convert_i64_u(R), N)
	*I(p.Add(a, v(u(b))+80)) = C
	Fn18878(m, x, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(c))+4))
	if H == 0 {
		goto m
	}
	o = H
n:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K != 0 {
		o = K
		goto n
	}
	s = o
o:
	if s != e {
		Q = R
		c = s
		goto l
	}
	g = A
	goto a
f:
	k = f
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != V {
		k = l
		goto p
	}
	n = l
	goto h
j:
	L = d(0)
	goto k
b:
	return 0
m:
	q = c
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != aa {
		q = r
		goto q
	}
	s = r
	goto o
}
func Fn18947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, c, R, l, S, T, U, n, f, V, h, W, X, Y, w i
	var Z, e, aa, ab, x, ac, ad, ae, af, y, o, ag, ah, z, ai, A i
	var aj, ak, al, q, C, r, E, am, an, ao, s, ap, aq, ar, F, t i
	var G, as, g, H, at, K, L, au, N, av, k, aw, O, ax i
	var ay, az j
	var aA d
	_ = am
	P = 0
	Q = m.G0
	c = Q - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(P)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, v(u(l1))+4))
	if u(R-l) < 88 {
		goto e
	}
	*I(p.Add(a, v(u(l1))+4)) = l + 88
	n = l
f:
	if n == 0 {
		goto a
	}
	f = Fn18716(m, n, l1, l0, c+7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 8))) = 0
	*I(p.Add(a, v(u(f))+72)) = l1
	*I(p.Add(a, u(f))) = 10110640
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4))) = 0
	h = f + 72
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	X = Fn18948(m, h, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+76))
	Z = *I(p.Add(a, v(u(l0))+80))
	e = w
g:
	if e == w+Z*56 {
		goto h
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = Fn52155(m, l1, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if x != 0 {
		goto i
	}
	ad = 1
	*B(p.Add(a, v(u(c))+7)) = b(ad)
	y = 15060140
	o = 0
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	z = Fn52155(m, l1, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if z != 0 {
		goto k
	}
	A = 1
	*B(p.Add(a, v(u(c))+7)) = b(A)
	q = A
	C = 15060140
	r = 0
l:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(E)
	*I(p.Add(a, v(u(c))+40)) = r
	*I(p.Add(a, v(u(c))+36)) = C
	*I(p.Add(a, v(u(c))+32)) = r
	*I(p.Add(a, v(u(c))+28)) = z
	*B(p.Add(a, v(u(c))+24)) = b(E)
	*I(p.Add(a, v(u(c))+20)) = o
	*I(p.Add(a, v(u(c))+16)) = y
	*I(p.Add(a, v(u(c))+12)) = o
	*I(p.Add(a, v(u(c))+8)) = x
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ay
	aA = *D(p.Add(a, v(u(e))+40))
	*D(p.Add(a, v(u(c))+48)) = aA
	if q&1 != 0 {
		goto m
	}
	am = Fn18949(m, h, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = e + 56
	goto g
e:
	S = Fn52150(m, l1, 88)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		n = S
		goto f
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
b:
	ap = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	if aq == 0 {
		goto n
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if ar == 0 {
		goto o
	}
	F = 0
	t = F
	G = F
p:
	as = *I(p.Add(a, v(u(h))+4))
	g = as + t
	H = g + 36
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if at != 1 {
		goto q
	}
	K = 0
	*B(p.Add(a, u(H))) = b(K)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 4))) = K
	L = g + 20
	au = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, au)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 0
q:
	N = g + 16
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if av != 1 {
		goto r
	}
	k = 0
	*B(p.Add(a, u(N))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = k
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aw)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = k
	*I(p.Add(a, u(g))) = k
r:
	O = G + 1
	ax = *I(p.Add(a, v(u(h))+8))
	if u(O) < u(ax) {
		t = t + 56
		G = O
		goto p
	}
o:
	*I(p.Add(a, v(u(h))+8)) = 0
n:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto c
d:
	m.G0 = c + 64
	return s
a:
	s = 0
	goto d
m:
	if q&1 == 0 {
		s = f
		goto d
	}
	goto a
h:
	ao = i(*B(p.Add(a, v(u(c))+7)))
	if ao&1 != 0 {
		goto a
	}
	s = f
	goto d
i:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	af = *I(p.Add(a, v(u(e))+4))
	y = ae
	o = af
	goto j
k:
	aj = i(*B(p.Add(a, v(u(c))+7)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	al = *I(p.Add(a, v(u(e))+24))
	q = aj
	C = ak
	r = al
	goto l
}
func Fn20217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, c, Y, z, Z, aa, ab, ac, A, ad, ae, af, C, ag, d, ah i
	var l, n, f, D, E, o, F, G, q, H, K, ai, L, aj, N, ak i
	var r, O, al, P, am, Q, e, R, s, S, g, an, ao, ap, T, aq i
	var ar, U, as, t, w, x, V, W, at, au, y, av, h, aw, ax, k i
	var ay i
	var az, aA j
	X = m.G0
	c = X - 48
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	*J(p.Add(a, v(u(c))+36)) = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 732, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, z, c+36)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = ac
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	af = 0
	*B(p.Add(a, v(u(c))+12)) = b(af)
	C = 24
	ag = base.I32_div_s(ae-ad, C)
	d = Fn13838(m, c+C, ag, c+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, v(u(l0))+160))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	D = *I(p.Add(a, v(u(c))+36))
	E = *I(p.Add(a, v(u(c))+40))
	if D == E {
		goto d
	}
	o = D
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if F == 0 {
		goto b
	}
	G = 24
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+F*G)), 8, 4)))
	H = f + q*G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ai != 42 {
		goto f
	}
	r = 1
c:
	if r == 0 {
		goto b
	}
	O = l + i(u(q)>>3)&536870908
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = i(j(al) | j(i(1)<<(uint(q)%32)))
b:
	P = o + 12
	if P != E {
		o = P
		goto e
	}
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if am == f {
		y = l
		goto g
	}
	Q = 0
	e = Q
	R = f
	s = l
	S = n
	g = Q
h:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(an)>>(uint(e)%32))&1 == 0 {
		t = R
		w = s
		x = S
		V = g
		goto i
	}
	*I(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+12)) = e
	Fn20209(m, l1, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto j
	}
	ar = *I(p.Add(a, u(d)))
	U = *I(p.Add(a, v(u(l0))+160))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	t = as
	w = ar
	x = U
	V = g + 1
i:
	W = e + 1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	au = base.I32_div_s(at-t, i(24))
	if u(W) < u(au) {
		e = W
		R = t
		s = w
		S = x
		g = V
		goto h
	}
	y = w
g:
	if y == 0 {
		goto k
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, y, av<<2)
	a = m.M
k:
	h = *I(p.Add(a, v(u(c))+36))
	if h == 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+40)) = h
	aw = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, h, aw-h)
	a = m.M
l:
	m.G0 = c + 48
	return
a:
	ax = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if k == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = k
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	Fn9018(m, k, ay-k)
	a = m.M
m:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	return
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	N = *I(p.Add(a, v(u(H))+12))
	if L != aj-N {
		r = 0
		goto c
	}
	ak = Fn9463(m, K, N, L)
	a = m.M
	r = base.B2i32(ak == 0)
	goto c
j:
	ap = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if T == 0 {
		goto n
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, T, aq<<2)
	a = m.M
n:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn20222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, G, K, n, L, N, O, P, Q, R, f, S, o, T, c i
	var U, V, W, g, X, r, Y, q, Z, s, aa, t, ab, w, x, ac i
	var ad, ae, af, y, ag, z, A, C, ah, k, ai, aj, ak, al, am, an i
	var l i
	var e, D, E j
	F = m.G0
	d = F - 96
	m.G0 = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	n = m.T0[K].(func(*base.Module, i, i) i)(m, l1, l0+180)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	l = base.B2i32(Q == 3)
b:
	m.G0 = d + 96
	return l
c:
	base.MemoryFill(m, d+24, i(0), i(72))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4))) = l0 + 160
	*I(p.Add(a, v(u(d))+20)) = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = R
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(d))+52)) = f
	*I(p.Add(a, v(u(d))+28)) = f
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = f + S
	*I(p.Add(a, v(u(d))+56)) = o
	*I(p.Add(a, v(u(d))+32)) = o
	Fn20223(m, d+20, d+36, f, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = Fn9798(m, 168)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	V = *I(p.Add(a, v(u(d))+88))
	W = *I(p.Add(a, v(u(d))+84))
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	X = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+X)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	r = 15060140
	*I(p.Add(a, v(u(c))+44)) = r
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = r
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Y)
	*H(p.Add(a, v(u(c))+96)) = h(g)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = e
	Z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Z&4096 != 0 {
		goto e
	}
	s = 3
f:
	*I(p.Add(a, v(u(c))+52)) = s
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = D
	aa = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = ab
	*I(p.Add(a, v(u(t))+8)) = c
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = E
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	x = 0
	*I(p.Add(a, v(u(c))+128)) = x
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = W
	*I(p.Add(a, v(u(c))+44)) = V
	*I(p.Add(a, u(c))) = 10185512
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = E
d:
	*I(p.Add(a, v(u(d))+80)) = c
	ac = Fn20224(m, d+20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto g
	}
	ae = Fn20225(m, d+20, 66)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto h
	}
g:
	y = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, v(u(d))+4)) = y
	ag = *I(p.Add(a, v(u(d))+32))
	z = ag - y
	A = 32
	if u(z) < u(A) {
		goto i
	}
	C = A
j:
	*I(p.Add(a, u(d))) = C
	Fn52179(m, 1105, 1484986, 0, d)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		l = 1
		goto b
	}
a:
	return 0
e:
	s = q
	goto f
h:
	k = *I(p.Add(a, v(u(d))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = k
	if k == 0 {
		goto k
	}
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 44, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, k, aj, l0+172)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		l = 1
		goto b
	}
k:
	l = 0
	goto b
i:
	C = z
	goto j
}
func Fn20748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, T, c, U, V, W, X, s, Y, Z, aa, t, ab, ac, d, ad i
	var ae, af, ag, w, x, ah, e, y, z, f, ai, aj, A, ak, al, am i
	var an, ao, C, ap, aq, D, ar, E, F, G, as, k, at, au, av, K i
	var l, aw, ax, n, L, g, N, ay, O, o, az, P, aA, Q, R, aB i
	var aC, S, aD i
	var q j
	_, _, _ = V, an, au
	r = 0
	T = m.G0
	c = T - 48
	m.G0 = c
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 2))) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = q
	*I(p.Add(a, v(u(c))+8)) = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(r)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+40)) = U
	V = Fn20690(m, l1+16, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = Fn10178(m, X, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 480, 1))) = b(aa)
	t = *I(p.Add(a, v(u(l0))+20))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	d = m.T0[ac].(func(*base.Module, i) i)(m, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 92, 4))) = d
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	w = 2
	x = *I(p.Add(a, v(u(d))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+ag<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ah+x&255<<(uint(w)%32))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if y == z {
		goto c
	}
	f = y
d:
	ai = *I(p.Add(a, u(e)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	A = 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj<<(uint(A)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+f&255<<(uint(A)%32))), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = al
	am = *I(p.Add(a, v(u(l1))+12))
	an = Fn12335(m, am+32, c+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = f + 1
	if z != C {
		f = C
		goto d
	}
c:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	D = 2
	ar = *I(p.Add(a, v(u(l1))+24))
	E = ar + -1
	F = 25
	G = base.I32_div_u_s(E, F)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ap+aq<<(uint(D)%32)+G<<(uint(D)%32))), 0, 4)))
	k = as + (E-G*F)*40
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = at
	au = Fn20695(m, c+12, k+4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+24))
	l = K + -1
	*I(p.Add(a, v(u(l1))+24)) = l
	aw = *I(p.Add(a, v(u(l1))+16))
	ax = *I(p.Add(a, v(u(l1))+36))
	n = 2
	L = aw + ax<<(uint(n)%32)
	g = 25
	N = base.I32_div_u_s(l, g)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<(uint(n)%32))), 0, 4)))
	O = 40
	o = ay + (l-N*g)*O
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4)))
	P = i(u(az) >> 1)
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = P
	*I(p.Add(a, v(u(o))+8)) = P
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 1))))
	*B(p.Add(a, v(u(c))+44)) = b(aA)
	Q = K + -2
	R = base.I32_div_u_s(Q, g)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L+R<<(uint(n)%32))), 0, 4)))
	aC = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+4)) = aC
	S = 4
	Fn20745(m, aB+(Q-R*g)*O+S, c+S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return s
a:
	return 0
}
func Fn22173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, W, t, X, g, Y, w, x, Z, b, aa, h, y, ab, ac, ad i
	var ae, z, af, A, e, c, ag, C, D, f, E, k, F, l, G, n i
	var ah, ai, aj, ak, al, H, o, K, L, am, an, ao, ap, N, O, aq i
	var ar, P, as, at, q, r, au, av, aw, Q, d, R, ax, S, T, ay i
	var U i
	var s, az j
	V = m.G0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if W != 0 {
		goto b
	}
	t = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	Y = *I(p.Add(a, v(u(l1))+248))
	if Y != 0 {
		goto h
	}
	w = t
i:
	x = Fn52206(m, X*w<<2, 16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = x
	if x == 0 {
		U = t
		goto c
	}
	b = Fn9012(m, 44)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 1065353216
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ac = *I(p.Add(a, v(u(y))+12))
	s = 0
	*J(p.Add(a, u(b))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = ac
	*I(p.Add(a, v(u(b))+36)) = h
	*I(p.Add(a, v(u(b))+28)) = ab
	*I(p.Add(a, v(u(b))+24)) = h
	Fn22174(m, b, 10)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto j
	}
	e = l0 + 24
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = b
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn22233(m, c, ag)
	a = m.M
	C = *I(p.Add(a, u(c)))
	D = 0
	*I(p.Add(a, u(c))) = D
	if C == D {
		goto k
	}
	Fn9058(m, C)
	a = m.M
k:
	Fn9018(m, c, 44)
	a = m.M
d:
	if 1 < u(g) {
		goto l
	}
	f = 1
m:
	E = 0
	k = E
	F = l1
	l = E
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if ah != 0 {
		goto e
	}
	ai = *I(p.Add(a, v(u(n))+48))
	aj = Fn22176(m, l0, ai, k*f, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto f
	}
	al = *I(p.Add(a, v(u(l1))+248))
	if al == 0 {
		goto e
	}
	H = n
	o = l
	K = f
o:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 48, 4)))
	ao = Fn22176(m, l0, an, o, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto f
	}
	N = K + -1
	if N != 0 {
		H = L
		o = o + 1
		K = N
		goto o
	}
e:
	O = k + 1
	aq = *I(p.Add(a, v(u(l1))+260))
	if u(O) < u(aq) {
		k = O
		F = G
		l = l + f
		goto n
	}
	ar = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	if P == 0 {
		goto b
	}
	as = *I(p.Add(a, v(u(l1))+248))
	at = *I(p.Add(a, v(u(l0))+28))
	q = P
p:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	if au != base.B2i32(as != 0) {
		goto q
	}
	av = *I(p.Add(a, v(u(r))+8))
	aw = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at+av<<2)), 0, 4))) = aw
q:
	Q = *I(p.Add(a, u(q)))
	if Q != 0 {
		q = Q
		goto p
	}
b:
	return 0
h:
	w = g
	goto i
a:
	return 0
c:
	return U
j:
	ae = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = V
	z = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn22233(m, b, af)
	a = m.M
	A = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = z
	if A == z {
		goto r
	}
	Fn9058(m, A)
	a = m.M
r:
	Fn9018(m, b, 44)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
l:
	f = g
	goto m
f:
	d = *I(p.Add(a, u(e)))
	R = 0
	*I(p.Add(a, u(e))) = R
	if d == R {
		goto g
	}
	if d == 0 {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn22233(m, d, ax)
	a = m.M
	S = *I(p.Add(a, u(d)))
	T = 0
	*I(p.Add(a, u(d))) = T
	if S == T {
		goto s
	}
	Fn9058(m, S)
	a = m.M
s:
	Fn9018(m, d, 44)
	a = m.M
g:
	ay = *I(p.Add(a, v(u(l0))+28))
	Fn9058(m, ay)
	a = m.M
	*I(p.Add(a, v(u(l0))+28)) = 0
	U = 1
	goto c
}
func Fn22683(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, c, e, N, h, A, O, P, x, j, b, y, B, Q, C i
	var R, S, k, l, n, D, T, o, E, d, q, r, s, U, g, t i
	var V, W, X, Y, Z, w, z, G, H, J, aa, ab i
	var ac f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(N), ac)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	A = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = A
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto a
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	B = Fn9012(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = B
	if C == 0 {
		k = B
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, C, R<<2)
	a = m.M
	S = *I(p.Add(a, u(l0)))
	k = S
q:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto r
	}
	base.MemoryFill(m, k, i(0), y)
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto s
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 8
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto a
	}
	d = E
	q = l
	r = o
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto u
	}
	g = s & (b + -1)
f:
	if g != r {
		goto v
	}
	w = d
	z = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = z
		goto t
	}
a:
	return
h:
	K = Fn7927(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto c
	}
b:
	return
p:
	Fn9770(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto w
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, H, aa<<2)
	a = m.M
w:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
d:
	O = Fn7927(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = O
	goto l
j:
	A = h
	goto k
m:
	j = c
	goto n
s:
	if u(n) < u(b) {
		o = n
		goto e
	}
	T = base.I32_rem_u_s(n, b)
	o = T
	goto e
u:
	if u(s) < u(b) {
		g = s
		goto f
	}
	U = base.I32_rem_u_s(s, b)
	g = U
	goto f
v:
	t = k + g<<2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if V == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		z = g
		goto g
	}
	W = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = W
	X = *I(p.Add(a, u(t)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(d))) = Y
	Z = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = d
	w = q
	z = r
	goto g
}
func Fn23521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, R, s, S, T, t, w, U, x, V, W, X, y i
	var z, Y, Z, l, n, aa, f, ab, ac, g, d, h, ad, ae, af, e i
	var ag, ah, ai, aj, A, o, ak, q, r, C, D, E, F, G, K, L i
	var al, am, an, ao, ap, c, aq, ar, N i
	var as, at, au, av, aw j
	_, _, _ = ah, ao, aq
	O = m.G0
	b = O - 32
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Q = Fn16390(m, P, 20000, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		N = 1
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	*J(p.Add(a, v(u(b))+16)) = 27
	*I(p.Add(a, u(b))) = 10277712
	S = Fn23741(m, l1, 40)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	t = 1
	if S != 0 {
		c = t
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	U = *I(p.Add(a, v(u(l2))+4))
	x = U + 4
	if u(x) <= u(w) {
		y = x
		goto h
	}
	V = Fn28751(m, l2, w+511, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		c = t
		goto a
	}
	X = *I(p.Add(a, v(u(l2))+4))
	y = X + 4
h:
	*I(p.Add(a, v(u(l2))+4)) = y
	z = 0
i:
	Y = Fn23512(m, l1, l2, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto e
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	if u(n) <= u(l) {
		d = l
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	f = l
j:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+1+ab)), 0, 1))))
	if ac&8 == 0 {
		d = f
		goto f
	}
	g = f + 1
	*I(p.Add(a, u(l1))) = g
	if g != n {
		f = g
		goto j
	}
	d = g
f:
	h = z + 1
	if u(n) <= u(d) {
		goto g
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ad != 44 {
		goto g
	}
	*I(p.Add(a, u(l1))) = d + 1
	z = h
	goto i
d:
	m.G0 = b + 32
	return N
c:
	return 0
a:
	aq = Fn23508(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	N = c
	goto d
e:
	c = 1
	goto a
b:
	an = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = Fn23508(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto c
k:
	if 1 < u(h) {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17901520, 4)))
	af = *I(p.Add(a, v(u(l1))+8))
	e = Fn52207(m, ae, af, 29, 64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+8)) = e
	ah = 0
	as = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+21)), 0, 8))) = as
	at = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = at
	au = *J(p.Add(a, k[16]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = au
	av = *J(p.Add(a, k[17]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = av
	goto e
g:
	goto k
l:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 2))))
	if ai&384 != 0 {
		goto m
	}
	aj = *I(p.Add(a, u(l2)))
	L = aj
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(L+s)), 0, 4))) = h
	al = Fn23741(m, l1, 41)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	c = al
	goto a
m:
	A = 1
	if u(h) < 4 {
		c = A
		goto a
	}
	o = *I(p.Add(a, u(l2)))
	ak = *I(p.Add(a, v(u(l2))+4))
	q = o + ak + -16
	r = o + s + 4
	C = 16
o:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if D != E {
		goto p
	}
	F = 1
	G = C + -1
	if G != 0 {
		q = q + F
		r = r + F
		C = G
		goto o
	}
	K = 0
q:
	if K != 0 {
		c = A
		goto a
	}
	L = o
	goto n
p:
	K = D - E
	goto q
}
func Fn23606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, T, l, U, V, W, e, o, q, r, f, s, t, w, X, Y i
	var Z, x, aa, ab, y, z, g, A, c, C, D, ac, ad, ae, af, E i
	var ag, h, F, G, H, j, ah, ai, J, aj, K, ak, al, L, am, n i
	var an, ao, ap, aq, N, ar, O, P, Q, R, d i
	k = 0
	T = m.G0
	l = T - 32
	m.G0 = l
	U = Fn16390(m, l1, 20000, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if u(l3) < 4 {
		d = k
		goto c
	}
	if U != 0 {
		d = k
		goto c
	}
	if l4 != 1 {
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = W
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	t = *I(p.Add(a, v(u(l5))+4))
	if u(t+4) <= u(s) {
		x = t
		goto g
	}
	w = 0
	X = Fn28751(m, l5, s+511, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		d = w
		goto c
	}
	Z = *I(p.Add(a, v(u(l5))+4))
	x = Z
g:
	aa = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+x)), 0, 4))) = f
	ab = *I(p.Add(a, v(u(l5))+4))
	y = 4
	*I(p.Add(a, v(u(l5))+4)) = ab + y
	z = l2 + y
	if f == 0 {
		R = z
		goto d
	}
	g = l3 + -4
	A = f
	c = z
h:
	if u(g) < 5 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 1 < u(C) {
		goto a
	}
	D = *I(p.Add(a, v(u(l5))+12))
	ac = *I(p.Add(a, v(u(l5))+4))
	if u(ac+5) <= u(D) {
		E = C
		goto i
	}
	ad = Fn28751(m, l5, D+511, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		goto a
	}
	af = i(*B(p.Add(a, u(c))))
	E = af
i:
	if E&255 != 1 {
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
	j = ag
k:
	ah = *I(p.Add(a, u(l5)))
	ai = *I(p.Add(a, v(u(l5))+4))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ah+ai)), 0, 1))) = b(J)
	aj = *I(p.Add(a, v(u(l5))+4))
	K = aj + J
	*I(p.Add(a, v(u(l5))+4)) = K
	ak = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+K)), 0, 4))) = j
	al = *I(p.Add(a, v(u(l5))+4))
	*I(p.Add(a, v(u(l5))+4)) = al + 4
	if u(j+-32) < 4294967265 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 17902240, 4)))
	if L == 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	n = m.T0[am].(func(*base.Module, i) i)(m, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	ao = i(*S(p.Add(a, u(c))))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	N = m.T0[aq].(func(*base.Module, i, i, i, i, i, i) i)(m, n, l1, c+5, g+-5, ao, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if N != 0 {
		goto l
	}
a:
	d = 0
c:
	m.G0 = l + 32
	return d
b:
	return 0
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = 24
	q = 65280
	r = 8
	f = e<<(uint(o)%32) | e&q<<(uint(r)%32) | (i(u(e)>>(uint(r)%32))&q | i(u(e)>>(uint(o)%32)))
	goto f
d:
	d = R - l2
	goto c
m:
	R = P
	goto d
l:
	O = N + 5
	P = c + O
	Q = A + -1
	if Q != 0 {
		g = g - O
		A = Q
		c = P
		goto h
	}
	goto m
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
	F = 24
	G = 65280
	H = 8
	j = h<<(uint(F)%32) | h&G<<(uint(H)%32) | (i(u(h)>>(uint(H)%32))&G | i(u(h)>>(uint(F)%32)))
	goto k
}
func Fn23847(m *base.Module) {
	a := m.M
	var N, e, O, g, C, P, h, Q, R, S, T, b, U, V, l, D i
	var W, n, E, c, F, o, X, Y, Z, G, d, aa, q, r, ab, ac i
	var s, H, f, K, t, L, w, ad, x, y, ae, z, A, af, ag, ah i
	var ai, aj, ak, al i
	var am j
	_, _, _ = af, ai, ak
	N = m.G0
	e = N - 16
	m.G0 = e
	O = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	if g == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8964, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 4)))
	if P != 3 {
		h = 1041
		Q = *I(p.Add(a, v(u(g))+1756))
		R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 52, 4)))
		S = Fn11504(m, R, h)
		a = m.M
		T = Fn26974(m, h)
		a = m.M
		Fn25213(m, C, h, S, T)
		a = m.M
	}
f:
	b = Fn9626(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = 0
	D = Fn64572(m, V, 65536, l, l)
	a = m.M
	if D == l {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
g:
	W = *I(p.Add(a, u(b)))
	n = 0
	E = Fn64572(m, W, 2, n, n)
	a = m.M
	if E == n {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10934
h:
	c = 47
i:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 1))))
	if F == 47 {
		goto c
	}
	if F == 92 {
		goto c
	}
	c = c + -1
	goto i
a:
	return
c:
	o = 0
	if j(1)<<(uint(base.I64_extend_i32_u(c+-3))%64)&552708603904 == 0 {
		d = o
		goto b
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[19]))), 0, 1))))
	if X != 112 {
		d = o
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[20]))), 0, 1))))
	if Y != 108 {
		d = o
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[21]))), 0, 1))))
	if Z == 95 {
		goto j
	}
	G = 0
k:
	d = G
b:
	if d == 0 {
		goto d
	}
	aa = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, aa, 512, q, q)
	a = m.M
	if r == q {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = d
	ab = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ab
d:
	ac = *I(p.Add(a, u(b)))
	s = 0
	H = Fn64572(m, ac, 128, s, s)
	a = m.M
	if H == s {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 62
l:
	f = 43
m:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if K == 47 {
		goto e
	}
	if K == 92 {
		goto e
	}
	t = -1
	L = f + t
	if L != t {
		f = L
		goto m
	}
	w = t
n:
	ad = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, ad, 64, x, x)
	a = m.M
	if y == x {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 42 - w
	*I(p.Add(a, u(y))) = w + 508576
o:
	ae = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, ae, 256, z, z)
	a = m.M
	if A == z {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 23
	*I(p.Add(a, u(A))) = 229895
p:
	af = Fn9627(m, b, 10934, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto q
	}
	ak = Fn9629(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = e + 16
	return
j:
	G = 305676
	goto k
q:
	ah = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ai = Fn9629(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
e:
	w = f
	goto n
}
func Fn24154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x, y, z, A, C, D, E, F, G, c j
	var K, L, N, g, O, P, Q, R, S, T, e, V, d, W, X, l i
	var n, o, q, f, Y, Z, aa, ab, ac, r, ad, ae, af, ag, s, ah i
	var ai, aj, ak, t, al, am, an, ao, ap, aq, ar, as, at i
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = w
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4))) = K
	L = *I(p.Add(a, v(u(l0))+v(k[22])))
	*I(p.Add(a, v(u(l1))+116)) = L
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6335, 1))))
	*B(p.Add(a, v(u(l1))+120)) = b(N)
	x = *J(p.Add(a, v(u(l0))+v(k[23])))
	*J(p.Add(a, v(u(l1))+72)) = x
	y = *J(p.Add(a, v(u(l0))+v(k[24])))
	*J(p.Add(a, v(u(l1))+80)) = y
	z = *J(p.Add(a, v(u(l0))+v(k[25])))
	*J(p.Add(a, v(u(l1))+104)) = z
	A = *J(p.Add(a, v(u(l0))+v(k[26])))
	*J(p.Add(a, v(u(l1))+96)) = A
	C = *J(p.Add(a, v(u(l0))+v(k[27])))
	*J(p.Add(a, v(u(l1))+88)) = C
	g = *I(p.Add(a, v(u(l0))+v(k[28])))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 76, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+112)) = Q
	D = *J(p.Add(a, v(u(l0))+v(k[29])))
	*J(p.Add(a, v(u(l1))+8)) = D
	E = *J(p.Add(a, v(u(l0))+v(k[30])))
	*J(p.Add(a, v(u(l1))+16)) = E
	S = *I(p.Add(a, v(u(l0))+v(k[31])))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	*I(p.Add(a, v(u(l1))+124)) = T
	e = *I(p.Add(a, v(u(l0))+1024))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if V == 0 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+v(k[32])))
	W = *I(p.Add(a, v(u(e))+4))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W<<2)), 17905328, 1))))
	if X&1 == 0 {
		q = d
		goto d
	}
	if d != 2 {
		o = d
		goto e
	}
	f = d
f:
	Y = i(*B(p.Add(a, v(u(l1))+2)))
	if Y&4 == 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(e))+4))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 17905328, 1))))
	if aa&1 == 0 {
		goto b
	}
	if f == 2 {
		goto b
	}
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6370, 1))) = b(ab)
	ac = 1
	*H(p.Add(a, v(u(l0))+v(k[33]))) = h(ac)
	G = *J(p.Add(a, v(u(l0))+v(k[34])))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6376, 8))) = G
b:
	r = *I(p.Add(a, v(u(l0))+v(k[28])))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 1 {
		goto h
	}
	s = *I(p.Add(a, v(u(l0))+v(k[28])))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, s)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto i
	}
h:
	t = Fn24124(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(t))+8)) = am & -131073
i:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[27]))), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[26]))), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[25]))), 0, 8))) = c
	*J(p.Add(a, v(u(l0))+v(k[30]))) = c
	an = *I(p.Add(a, v(u(l0))+v(k[22])))
	*I(p.Add(a, v(u(l0))+v(k[22]))) = an | l2
	ao = *I(p.Add(a, v(u(l0))+v(k[31])))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 0
	ap = *I(p.Add(a, v(u(l0))+v(k[32])))
	if ap != 2 {
		goto c
	}
	aq = i(*B(p.Add(a, v(u(l0))+1442)))
	if aq&4 == 0 {
		goto c
	}
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if ar == 1 {
		goto c
	}
	as = *I(p.Add(a, v(u(l0))+v(k[31])))
	Fn22839(m, as+320)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	f = q
	goto f
e:
	F = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = F & -262145
	q = o
	goto d
g:
	l = 2
	n = *I(p.Add(a, v(u(l0))+v(k[32])))
	if n == l {
		f = l
		goto f
	}
	o = n
	goto e
}
func Fn25224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, c, T, U, l, n, f, E, o, V, F, W, G, H, X, b i
	var Y, Z, q, K, aa, r, L, d, N, g, ab, ac, ad, O, e, ae i
	var s, t, af, ag, w, P, h, Q, x, R, y, ah, z, A, ai, C i
	var D, aj, ak, al, am, an, ao, ap i
	var aq j
	_, _, _ = aj, am, ao
	S = m.G0
	c = S - 48
	m.G0 = c
	if l0 == 0 {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	l = 1681
	n = 0
	f = -40
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 4)))
	if l < o {
		goto c
	}
	if E+o <= l {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	F = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+(l-o)<<(uint(F)%32)+n<<(uint(F)%32))), 0, 4)))
	H = W
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn25222(m, l0, 1, 1681, H, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	m.G0 = c + 48
	return
g:
	b = Fn9626(m, c+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = 0
	K = Fn64572(m, Z, 65536, q, q)
	a = m.M
	if K == q {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 2
k:
	aa = *I(p.Add(a, u(b)))
	r = 0
	L = Fn64572(m, aa, 2, r, r)
	a = m.M
	if L == r {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 11069
l:
	d = 33
m:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if N == 47 {
		goto d
	}
	if N == 92 {
		goto d
	}
	d = d + -1
	goto m
n:
	H = 433701
	goto i
c:
	G = f + 4
	if G != 0 {
		n = E + n
		f = G
		goto h
	}
	goto n
a:
	return
d:
	g = 0
	if i(1)<<(uint(d+-3)%32)&46137344 == g {
		e = g
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ab != 112 {
		e = g
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ac != 108 {
		e = g
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[38]))), 0, 1))))
	if ad == 95 {
		goto o
	}
	O = 0
p:
	e = O
b:
	if e == 0 {
		goto e
	}
	ae = *I(p.Add(a, u(b)))
	s = 0
	t = Fn64572(m, ae, 512, s, s)
	a = m.M
	if t == s {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = e
	af = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = af
e:
	ag = *I(p.Add(a, u(b)))
	w = 0
	P = Fn64572(m, ag, 128, w, w)
	a = m.M
	if P == w {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 724
q:
	h = 29
r:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[38]))), 0, 1))))
	if Q == 47 {
		goto f
	}
	if Q == 92 {
		goto f
	}
	x = -1
	R = h + x
	if R != x {
		h = R
		goto r
	}
	y = x
s:
	ah = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, ah, 64, z, z)
	a = m.M
	if A == z {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 28 - y
	*I(p.Add(a, u(A))) = y + 507632
t:
	ai = *I(p.Add(a, u(b)))
	C = 0
	D = Fn64572(m, ai, 256, C, C)
	a = m.M
	if D == C {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 35
	*I(p.Add(a, u(D))) = 82538
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	aj = Fn9627(m, b, 11069, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto v
	}
	ao = Fn9629(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
o:
	O = 305676
	goto p
v:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn9629(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
f:
	y = h
	goto s
}
func Fn25231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, c, ac, d, ad, A, o, C, ae, e, q, af, D, E, F, r i
	var G, s, H, J, f, K, ag, L, t, ah, ai, aj, ak, al, N, am i
	var an, ao, g, O, ap, aq, h, ar, as, w, j, P, x, at, Q, au i
	var R, S, av, aw, ax, ay, T, U, az, aA, aB, aC, l, aD, aE, y i
	var n, V, z, aF, W, aG, X, Y, aH, aI, aJ, aK, aL, Z, aa, aM i
	var aN i
	_, _, _, _ = ak, az, aK, aM
	ab = m.G0
	c = ab - 1104
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if ac == 0 {
		goto h
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if base.B2i32(u(d+-32) < 95) == 0 {
		goto i
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1095, 1))) = b(ad)
	*B(p.Add(a, v(u(c))+1094)) = b(d)
b:
	N = l2 + 24
	am = Fn9478(m, N)
	a = m.M
	an = Fn25226(m, c+576, 512, N, am, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1088, 4))) = an
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	O = *I(p.Add(a, v(u(l2))+12))
	switch O + -1 {
	case 0, 1:
		goto j
	case 2:
		goto k
	default:
	}
l:
	*I(p.Add(a, v(u(l2))+12)) = 0
h:
	m.G0 = c + 1104
	return
i:
	A = 10754848
	o = base.I32_extend8_s(d)
	C = 6
	ae = i(*B(p.Add(a, base.MemoryEA(m, 10754848, 0, 1))))
	if ae == o&255 {
		G = A
		s = C
		goto m
	}
	e = A
	q = C
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = af ^ o&255*16843009
	E = -2139062144
	if (16843008-D|D)&E != E {
		H = e
		J = q
		goto o
	}
	F = e + 4
	r = q + -4
	if 3 < u(r) {
		e = F
		q = r
		goto n
	}
	G = F
	s = r
m:
	if s == 0 {
		goto c
	}
	H = G
	J = s
o:
	f = H
	K = J
p:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ag != o&255 {
		goto q
	}
	t = f
r:
	if t != 0 {
		ah = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1096, 1))) = b(ah)
		ai = 92
		*B(p.Add(a, v(u(c))+1094)) = b(ai)
		aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t-10754848+i(k[39]))), 0, 1))))
		*B(p.Add(a, v(u(c))+1095)) = b(aj)
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = d
	ak = Fn9423(m, c+1094, 10, 39989, c+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
c:
	t = 0
	goto r
q:
	L = K + -1
	if L != 0 {
		f = f + 1
		K = L
		goto p
	}
	goto c
a:
	return
d:
	aa = 0
	aM = Fn24115(m, l0, Z, aa, 1, c+64, aa)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto l
k:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 60, 4)))
	l = 4096
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 52, 4)))
	y = 0
	n = -40
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[11]))), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[12]))), 0, 4)))
	if l < z {
		goto e
	}
	if V+z <= l {
		goto e
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	W = 2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+(l-z)<<(uint(W)%32)+y<<(uint(W)%32))), 0, 4)))
	Y = aG
t:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 644, 4)))
	*I(p.Add(a, v(u(c))+44)) = aJ
	*I(p.Add(a, v(u(c))+36)) = aH
	*I(p.Add(a, v(u(c))+40)) = c + 576
	*I(p.Add(a, v(u(c))+32)) = c + 1094
	aK = m.T0[aC].(func(*base.Module, i, i, i, i, i) i)(m, g, c+64, 512, Y, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = l
	goto d
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 60, 4)))
	h = 4095
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 52, 4)))
	w = 0
	j = -40
u:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[11]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[12]))), 0, 4)))
	if h < x {
		goto f
	}
	if P+x <= h {
		goto f
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	Q = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+(h-x)<<(uint(Q)%32)+w<<(uint(Q)%32))), 0, 4)))
	S = au
v:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 644, 4)))
	ay = i(*B(p.Add(a, v(u(l2))+17)))
	if ay != 0 {
		goto w
	}
	T = 45
x:
	if O == 2 {
		goto y
	}
	U = T
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = U
	*I(p.Add(a, v(u(c))+12)) = ax
	*I(p.Add(a, v(u(c))+4)) = av
	*I(p.Add(a, v(u(c))+8)) = c + 576
	*I(p.Add(a, u(c))) = c + 1094
	az = m.T0[aq].(func(*base.Module, i, i, i, i, i) i)(m, g, c+64, 512, S, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Z = h
	goto d
A:
	S = 433701
	goto v
f:
	R = j + 4
	if R != 0 {
		w = P + w
		j = R
		goto u
	}
	goto A
w:
	T = 58
	goto x
y:
	U = 32
	goto z
g:
	Y = 433701
	goto t
e:
	X = n + 4
	if X != 0 {
		y = V + y
		n = X
		goto s
	}
	goto g
	goto g
}
func Fn25873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, K, L, N, O, P, Q, R, S, T, g i
	var c, d, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al i
	var am, h, an, k, l, n, o, e, ao, q, r, s, ap, aq, ar, as j
	var at, t, au, w, x, y, z, f, av, A, B, C j
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E == 100 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn25873(m, F, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn25873(m, H, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = Fn25880(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	Q = *I(p.Add(a, v(u(l0))+32))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	R = *I(p.Add(a, v(u(l0))+36))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = an
	k = h & am
	if k == 0 {
		goto e
	}
	l = k
f:
	n = l & 2305843009213693951
	if base.B2i32(n == 0) == 0 {
		goto g
	}
	s = 0
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	Fn25943(m, P, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	g = *I(p.Add(a, u(l0)))
	if g == 101 {
		goto b
	}
	c = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 101 {
		goto b
	}
	switch g + -1 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	}
	if d == 4 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
g:
	S = *I(p.Add(a, v(u(l1))+4))
	o = 0
	e = n
k:
	ao = j(*U(p.Add(a, base.MemoryEA(m, v(u(S+40+base.I32_wrap_i64(base.I64_ctz(e))<<2)), 0, 4))))
	q = j(1)<<(uint(ao)%64) | o
	r = (e + -1) & e
	if r != 0 {
		o = q
		e = r
		goto k
	}
	s = q
	goto h
e:
	l = h
	goto f
b:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	ai = *I(p.Add(a, v(u(l0))+36))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aj = *I(p.Add(a, v(u(l0))+32))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = au
	w = t & at
	if w == 0 {
		goto l
	}
	x = w
m:
	y = x & 2305843009213693951
	if base.B2i32(y == 0) == 0 {
		goto n
	}
	C = 0
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	Fn25943(m, ah, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
p:
	ab = *I(p.Add(a, v(u(l0))+32))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	ac = Fn25944(m, l0, ar)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	af = Fn25944(m, c, as)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	goto b
j:
	switch d + -1 {
	case 0:
		goto q
	default:
		goto b
	case 3:
		goto p
	}
i:
	if d != 4 {
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+32))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	W = Fn25944(m, l0, ap)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto c
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	Z = Fn25944(m, c, aq)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	goto c
n:
	ak = *I(p.Add(a, v(u(l1))+4))
	z = 0
	f = y
r:
	av = j(*U(p.Add(a, base.MemoryEA(m, v(u(ak+40+base.I32_wrap_i64(base.I64_ctz(f))<<2)), 0, 4))))
	A = j(1)<<(uint(av)%64) | z
	B = (f + -1) & f
	if B != 0 {
		z = A
		f = B
		goto r
	}
	C = A
	goto o
l:
	x = t
	goto m
}
func Fn25982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, c, e, k, C, D, n, l, E, F, G, H, K, L, N i
	var O, o, P, q, g, Q, r, R, s, t, S, w, h, T, x, U i
	var V, W i
	var d, y, z, X j
	_, _ = C, H
	f = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = f
	d = 0
	*J(p.Add(a, v(u(l0))+88)) = d
	*I(p.Add(a, v(u(l0))+80)) = f
	*J(p.Add(a, v(u(l0))+72)) = d
	*I(p.Add(a, v(u(l0))+64)) = f
	*J(p.Add(a, v(u(l0))+56)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = d
	*J(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+21)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, v(u(l0))+32)) = e
	*I(p.Add(a, v(u(l0))+100)) = e
	*I(p.Add(a, v(u(l0))+84)) = e
	*I(p.Add(a, v(u(l0))+68)) = e
	*I(p.Add(a, v(u(l0))+52)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = f
	*J(p.Add(a, v(u(l0))+136)) = d
	*I(p.Add(a, v(u(l0))+132)) = e
	k = l0 + 84
	C = Fn25983(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = c + 16
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(l)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l
	*J(p.Add(a, v(u(c))+32)) = y
	E = 1
	*B(p.Add(a, v(u(c))+24)) = b(E)
	*I(p.Add(a, v(u(c))+20)) = l
	Fn25984(m, l0+32, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = z
	*J(p.Add(a, v(u(c))+8)) = z
	G = 1
	*B(p.Add(a, v(u(c))+24)) = b(G)
	H = Fn25985(m, l0+52, c+8)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = c + 48
		return l0
	}
a:
	L = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if N == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+140)) = 0
b:
	O = *I(p.Add(a, v(u(l0))+108))
	if O == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+108)) = 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if o == 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(k))+4))
	q = o
	g = P + 24
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if Q == 0 {
		goto f
	}
	*I(p.Add(a, u(g))) = 0
f:
	r = g + -16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if R == 0 {
		goto g
	}
	*I(p.Add(a, u(r))) = 0
g:
	s = q + -1
	if s != 0 {
		q = s
		g = g + 64
		goto e
	}
	*I(p.Add(a, v(u(k))+8)) = 0
d:
	t = *I(p.Add(a, v(u(l0))+76))
	if t == 0 {
		goto h
	}
	S = *I(p.Add(a, v(u(l0))+72))
	w = t
	h = S + 12
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if T == 0 {
		goto j
	}
	*I(p.Add(a, u(h))) = 0
j:
	x = w + -1
	if x != 0 {
		w = x
		h = h + 48
		goto i
	}
	*I(p.Add(a, v(u(l0))+76)) = 0
h:
	U = *I(p.Add(a, v(u(l0))+60))
	if U == 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+60)) = 0
k:
	V = *I(p.Add(a, v(u(l0))+40))
	if V == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
l:
	W = *I(p.Add(a, v(u(l0))+12))
	if W == 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
m:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	return 0
}
func Fn26095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Z, t, w, x, aa, ab, ac, ad, z, ae, K, af, c, ag, g, L i
	var C, N, ah, ai, aj, ak, al, O, am, d, an, k, P, D, Q, ao i
	var ap, aq, ar, as, R, at, e, au, l, S, E, T, U, av, aw, ax i
	var ay, az, V, aA, f, aB, n, W, F, X, y, A, aC, aD, aE, Y i
	var aF, aG, aH, G i
	var o, q, r, s j
	Z = m.G0
	t = Z - 16
	m.G0 = t
	if l3 != 0 {
		goto f
	}
	w = l5
g:
	if l3 != 0 {
		goto h
	}
	x = l4
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 672, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = l2 ^ l3
	if z != 1 {
		goto d
	}
	if ac != 4 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	K = Fn9693(m, 296, ae, 9685386)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	c = Fn10571(m, K, x, w)
	a = m.M
	ag = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ag)
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(g)
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	L = 1
	*I(p.Add(a, v(u(c))+80)) = L
	*I(p.Add(a, u(c))) = 9758276
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(g)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = o
	*B(p.Add(a, v(u(c))+272)) = b(g)
	*I(p.Add(a, v(u(c))+268)) = g
	C = 15060140
	*I(p.Add(a, v(u(c))+264)) = C
	*J(p.Add(a, v(u(c))+256)) = o
	*B(p.Add(a, v(u(c))+252)) = b(g)
	*I(p.Add(a, v(u(c))+248)) = g
	*I(p.Add(a, v(u(c))+244)) = C
	*J(p.Add(a, v(u(c))+236)) = o
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = C
	*I(p.Add(a, v(u(c))+220)) = g
	*B(p.Add(a, v(u(c))+216)) = b(L)
	N = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = o
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = o
	*I(p.Add(a, v(u(c))+172)) = N + 4
	*I(p.Add(a, u(c))) = 9739988
	*I(p.Add(a, v(u(c))+136)) = 0
	y = c
	A = 9739988
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = y
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i) i)(m, y, l0, t+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(t))+12))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 4)))
	if aG == 3 {
		goto j
	}
	Fn24138(m, l0, l6, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = Y
k:
	G = 0
e:
	m.G0 = t + 16
	return G
f:
	w = l4
	goto g
h:
	x = l5
	goto i
a:
	return 0
b:
	G = 1
	goto e
d:
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 672, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if z|base.B2i32(aj != 7) != 0 {
		goto l
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = Fn9693(m, 296, al, 9685386)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	d = Fn10571(m, O, w, x)
	a = m.M
	an = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(an)
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(k)
	*B(p.Add(a, v(u(d))+104)) = b(k)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	P = 1
	*I(p.Add(a, v(u(d))+80)) = P
	*I(p.Add(a, u(d))) = 9758276
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 1))) = b(k)
	*I(p.Add(a, v(u(d))+284)) = -1
	*J(p.Add(a, v(u(d))+276)) = q
	*B(p.Add(a, v(u(d))+272)) = b(k)
	*I(p.Add(a, v(u(d))+268)) = k
	D = 15060140
	*I(p.Add(a, v(u(d))+264)) = D
	*J(p.Add(a, v(u(d))+256)) = q
	*B(p.Add(a, v(u(d))+252)) = b(k)
	*I(p.Add(a, v(u(d))+248)) = k
	*I(p.Add(a, v(u(d))+244)) = D
	*J(p.Add(a, v(u(d))+236)) = q
	*J(p.Add(a, v(u(d))+228)) = 12884901889
	*I(p.Add(a, v(u(d))+224)) = D
	*I(p.Add(a, v(u(d))+220)) = k
	*B(p.Add(a, v(u(d))+216)) = b(P)
	Q = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+168)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 2))) = h(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = q
	*I(p.Add(a, v(u(d))+172)) = Q + 4
	*I(p.Add(a, u(d))) = 9738428
	*I(p.Add(a, v(u(d))+136)) = 0
	y = d
	A = 9738428
	goto c
l:
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 672, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if z|base.B2i32(aq != 5) != 0 {
		goto m
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = Fn9693(m, 296, as, 9685386)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	e = Fn10571(m, R, w, x)
	a = m.M
	au = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(au)
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 1))) = b(l)
	*B(p.Add(a, v(u(e))+104)) = b(l)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	S = 1
	*I(p.Add(a, v(u(e))+80)) = S
	*I(p.Add(a, u(e))) = 9758276
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 176, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 1))) = b(l)
	*I(p.Add(a, v(u(e))+284)) = -1
	*J(p.Add(a, v(u(e))+276)) = r
	*B(p.Add(a, v(u(e))+272)) = b(l)
	*I(p.Add(a, v(u(e))+268)) = l
	E = 15060140
	*I(p.Add(a, v(u(e))+264)) = E
	*J(p.Add(a, v(u(e))+256)) = r
	*B(p.Add(a, v(u(e))+252)) = b(l)
	*I(p.Add(a, v(u(e))+248)) = l
	*I(p.Add(a, v(u(e))+244)) = E
	*J(p.Add(a, v(u(e))+236)) = r
	*J(p.Add(a, v(u(e))+228)) = 12884901889
	*I(p.Add(a, v(u(e))+224)) = E
	*I(p.Add(a, v(u(e))+220)) = l
	*B(p.Add(a, v(u(e))+216)) = b(S)
	T = *I(p.Add(a, v(u(e))+116))
	*I(p.Add(a, v(u(e))+168)) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(e+184)), 0, 8))) = r
	*H(p.Add(a, base.MemoryEA(m, v(u(e+192)), 0, 2))) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 8))) = r
	*I(p.Add(a, v(u(e))+172)) = T + 4
	*I(p.Add(a, u(e))) = 9741544
	*I(p.Add(a, v(u(e))+136)) = 0
	y = e
	A = 9741544
	goto c
m:
	U = 1
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 672, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if z^U|base.B2i32(ax != 6) != 0 {
		goto k
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = Fn9693(m, 296, az, 9685386)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if V == 0 {
		G = U
		goto e
	}
	f = Fn10571(m, V, x, w)
	a = m.M
	aB = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))) = b(aB)
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 1))) = b(n)
	*B(p.Add(a, v(u(f))+104)) = b(n)
	*J(p.Add(a, v(u(f))+48)) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	W = 1
	*I(p.Add(a, v(u(f))+80)) = W
	*I(p.Add(a, u(f))) = 9758276
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 176, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 200, 8))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 1))) = b(n)
	*I(p.Add(a, v(u(f))+284)) = -1
	*J(p.Add(a, v(u(f))+276)) = s
	*B(p.Add(a, v(u(f))+272)) = b(n)
	*I(p.Add(a, v(u(f))+268)) = n
	F = 15060140
	*I(p.Add(a, v(u(f))+264)) = F
	*J(p.Add(a, v(u(f))+256)) = s
	*B(p.Add(a, v(u(f))+252)) = b(n)
	*I(p.Add(a, v(u(f))+248)) = n
	*I(p.Add(a, v(u(f))+244)) = F
	*J(p.Add(a, v(u(f))+236)) = s
	*J(p.Add(a, v(u(f))+228)) = 12884901889
	*I(p.Add(a, v(u(f))+224)) = F
	*I(p.Add(a, v(u(f))+220)) = n
	*B(p.Add(a, v(u(f))+216)) = b(W)
	X = *I(p.Add(a, v(u(f))+116))
	*I(p.Add(a, v(u(f))+168)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(f+184)), 0, 8))) = s
	*H(p.Add(a, base.MemoryEA(m, v(u(f+192)), 0, 2))) = h(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+208)), 0, 8))) = s
	*I(p.Add(a, v(u(f))+172)) = X + 4
	*I(p.Add(a, u(f))) = 9739208
	*I(p.Add(a, v(u(f))+136)) = 0
	y = f
	A = 9739208
	goto c
}
func Fn26191(m *base.Module, l0 int32) {
	a := m.M
	var g, h, z, c, j, A, d, k, C, l, n, D, E, F, o, G i
	var b, q, r, s, e, f, t, w, x, H, y, K i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if g == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+48)) = 14904
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	z = *I(p.Add(a, v(u(l0))+244))
	if z != 1 {
		goto h
	}
	if h&1 != 0 {
		goto i
	}
	c = 14906
j:
	*I(p.Add(a, v(u(l0))+52)) = c
	j = i(*B(p.Add(a, v(u(l0))+304)))
	A = i(*B(p.Add(a, v(u(l0))+303)))
	if A != 1 {
		goto k
	}
	if j&1 == 0 {
		l = c
		goto d
	}
	s = c
l:
	e = 14916
	f = s
c:
	*I(p.Add(a, v(u(l0))+56)) = e
	t = e
	w = f
	x = 14904
m:
	H = *I(p.Add(a, v(u(l0))+76))
	if H == 0 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if g == 0 {
		goto n
	}
	if y&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+52)) = 14917
	*I(p.Add(a, v(u(l0))+60)) = w
b:
	K = *I(p.Add(a, v(u(l0))+80))
	if K == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+56)) = 14918
	*I(p.Add(a, v(u(l0))+64)) = t
o:
	return
e:
	e = 14915
	f = r
	goto c
g:
	*J(p.Add(a, v(u(l0))+52)) = 0
	D = *I(p.Add(a, v(u(l0))+244))
	switch D + -1 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 1))))
	G = i(*B(p.Add(a, v(u(l0))+302)))
	if G != 1 {
		goto r
	}
	if o&1 == 0 {
		goto s
	}
	b = 14911
a:
	*I(p.Add(a, v(u(l0))+48)) = b
	q = 0
	t = q
	w = q
	x = b
	goto m
f:
	e = 14910
	f = n
	goto c
t:
	if k&1 != 0 {
		r = d
		goto e
	}
	n = d
	goto f
d:
	e = 14909
	f = l
	goto c
h:
	if h&1 != 0 {
		goto u
	}
	d = 14908
v:
	*I(p.Add(a, v(u(l0))+52)) = d
	k = i(*B(p.Add(a, v(u(l0))+304)))
	C = i(*B(p.Add(a, v(u(l0))+303)))
	if C != 1 {
		goto t
	}
	if k&1 != 0 {
		s = d
		goto l
	}
	l = d
	goto d
i:
	c = 14905
	goto j
k:
	if j&1 == 0 {
		n = c
		goto f
	}
	r = c
	goto e
u:
	d = 14907
	goto v
q:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if F != 1 {
		goto w
	}
	b = 14907
	goto a
p:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if E == 1 {
		b = 14905
		goto a
	}
	b = 14906
	goto a
w:
	b = 14908
	goto a
r:
	if o&1 == 0 {
		goto x
	}
	b = 14913
	goto a
s:
	b = 14912
	goto a
x:
	b = 14914
	goto a
n:
	if y&1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+52)) = 14917
	*I(p.Add(a, v(u(l0))+60)) = x
	goto b
}
func Fn26297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aR, b, z, W, k, g, A, q, h, aS, X, aT, r, Y, Z, l i
	var aU, aV, aa, e, f, aW, aX, n, o, aY, ab, aZ, s, ac, a0, a1 i
	var a2, c, ad, B, ae, af, a3, a4, t, ag, ah, ai, C, D, aj, ak i
	var E, a5, al, am, F, G, a6, H, K, an, ao, a7, a8, L, w, ap i
	var x, a9, ba, aq, N, bb, bc, ar, bd, as, be, at, O, au, d, av i
	var P, aw, ax, bf, bg, y, ay, az, aA, Q, R, aB, aC, S, bh, aD i
	var aE, T, U, bi i
	var aF, bj, aG, bk, bl, aH, bm, aI, aJ, aK, V, aL, bn, aM, bo, bp j
	var aN, bq, aO, aP, aQ, br j
	aR = m.G0
	b = aR - 32
	m.G0 = b
	z = (l1 - l0) >> 2
	if 4 < u(z) {
		goto o
	}
	W = l0 + 4
	if u(l1) <= u(W) {
		goto e
	}
	k = W
p:
	if u(k) <= u(l0) {
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = k
q:
	q = A + -4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 48, 8)))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 8)))
	if aF&bj != 0 {
		goto g
	}
	X = 1
	aT = *I(p.Add(a, v(u(h))+4))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 48, 8)))
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 8)))
	if aG&bk != 0 {
		r = X
		goto b
	}
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 8)))
	aH = bl & aG
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	aI = bm & aF
	if aI == 0 {
		goto r
	}
	if aH == 0 {
		goto g
	}
r:
	if aI != 0 {
		goto s
	}
	if aH != 0 {
		r = X
		goto b
	}
s:
	aJ = *J(p.Add(a, v(u(h))+72))
	aK = *J(p.Add(a, v(u(g))+72))
	if v(aK) < v(aJ) {
		r = 0
		goto b
	}
	r = base.B2i32(u(h) < u(g)) | base.B2i32(v(aJ) < v(aK))
b:
	Y = r
t:
	if Y != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = h
	*I(p.Add(a, u(q))) = g
	if u(l0) < u(q) {
		A = q
		goto q
	}
f:
	Z = k + 4
	if u(Z) < u(l1) {
		k = Z
		goto p
	}
e:
	m.G0 = b + 32
	return
o:
	l = l0 + z<<1&-4
	Fn26297(m, l0, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	Fn26297(m, l, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = V
	aa = z
	e = l
	f = l0
u:
	if f != l {
		goto v
	}
	Fn26305(m, b+8, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	H = e + 4
	K = l
h:
	an = aa + -1
	if an != 0 {
		aa = an
		e = H
		f = K
		goto u
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if ao == 0 {
		goto w
	}
	a7 = *I(p.Add(a, v(u(b))+24))
	a8 = *I(p.Add(a, v(u(b))+12))
	L = l0
	w = a8
	ap = ao
	x = a7
x:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(x)>>8)&16777212)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+x&1023<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ba
	aq = ap + -1
	*I(p.Add(a, v(u(b))+28)) = aq
	N = x + 1
	*I(p.Add(a, v(u(b))+24)) = N
	if u(N) < 2048 {
		at = w
		O = aq
		au = N
		goto y
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9018(m, bb, 4096)
	a = m.M
	bc = *I(p.Add(a, v(u(b))+12))
	ar = bc + 4
	*I(p.Add(a, v(u(b))+12)) = ar
	bd = *I(p.Add(a, v(u(b))+24))
	as = bd + -1024
	*I(p.Add(a, v(u(b))+24)) = as
	be = *I(p.Add(a, v(u(b))+28))
	at = ar
	O = be
	au = as
y:
	if O != 0 {
		L = L + 4
		w = at
		ap = O
		x = au
		goto x
	}
w:
	d = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	av = *I(p.Add(a, v(u(d))+8))
	P = *I(p.Add(a, v(u(d))+4))
	aw = (av - P) >> 2
	if u(aw) < 3 {
		Q = av
		R = P
		aB = aw
		goto z
	}
	ax = P
A:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	Fn9018(m, bf, 4096)
	a = m.M
	bg = *I(p.Add(a, v(u(d))+4))
	y = bg + 4
	*I(p.Add(a, v(u(d))+4)) = y
	ay = *I(p.Add(a, v(u(d))+8))
	az = 2
	aA = (ay - y) >> (uint(az) % 32)
	if u(az) < u(aA) {
		ax = y
		goto A
	}
	Q = ay
	R = y
	aB = aA
z:
	switch aB + -1 {
	case 0:
		aC = 512
		goto i
	case 1:
		goto B
	default:
	}
C:
	if R == Q {
		goto j
	}
	S = R
D:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Fn9018(m, bh, 4096)
	a = m.M
	aD = S + 4
	if aD != Q {
		S = aD
		goto D
	}
	aE = *I(p.Add(a, v(u(d))+4))
	T = *I(p.Add(a, v(u(d))+8))
	if aE == T {
		goto j
	}
	*I(p.Add(a, v(u(d))+8)) = T + (aE-T+3)&-4
j:
	U = *I(p.Add(a, u(d)))
	if U == 0 {
		goto E
	}
	bi = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, U, bi-U)
	a = m.M
E:
	goto e
g:
	Y = 0
	goto t
c:
	return
k:
	H = e
	K = f + 4
	goto h
F:
	H = e + 4
	K = f
	goto h
a:
	a2 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	ad = *I(p.Add(a, v(u(c))+8))
	B = *I(p.Add(a, v(u(c))+4))
	ae = (ad - B) >> 2
	if u(ae) < 3 {
		C = ad
		D = B
		aj = ae
		goto G
	}
	af = B
H:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn9018(m, a3, 4096)
	a = m.M
	a4 = *I(p.Add(a, v(u(c))+4))
	t = a4 + 4
	*I(p.Add(a, v(u(c))+4)) = t
	ag = *I(p.Add(a, v(u(c))+8))
	ah = 2
	ai = (ag - t) >> (uint(ah) % 32)
	if u(ah) < u(ai) {
		af = t
		goto H
	}
	C = ag
	D = t
	aj = ai
G:
	switch aj + -1 {
	case 0:
		ak = 512
		goto l
	case 1:
		goto I
	default:
	}
J:
	if D == C {
		goto m
	}
	E = D
K:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9018(m, a5, 4096)
	a = m.M
	al = E + 4
	if al != C {
		E = al
		goto K
	}
	am = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, v(u(c))+8))
	if am == F {
		goto m
	}
	*I(p.Add(a, v(u(c))+8)) = F + (am-F+3)&-4
m:
	G = *I(p.Add(a, u(c)))
	if G == 0 {
		goto L
	}
	a6 = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, G, a6-G)
	a = m.M
L:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto c
v:
	if e != l1 {
		goto M
	}
	Fn26305(m, b+8, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto k
M:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 48, 8)))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 8)))
	if aL&bn != 0 {
		goto n
	}
	ab = 1
	aZ = *I(p.Add(a, v(u(n))+4))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 48, 8)))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 8)))
	if aM&bo != 0 {
		s = ab
		goto d
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 8)))
	aN = bp & aM
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 96, 8)))
	aO = bq & aL
	if aO == 0 {
		goto N
	}
	if aN == 0 {
		goto n
	}
N:
	if aO != 0 {
		goto O
	}
	if aN != 0 {
		s = ab
		goto d
	}
O:
	aP = *J(p.Add(a, v(u(n))+72))
	aQ = *J(p.Add(a, v(u(o))+72))
	if v(aQ) < v(aP) {
		s = 0
		goto d
	}
	s = base.B2i32(u(n) < u(o)) | base.B2i32(v(aP) < v(aQ))
d:
	ac = s
P:
	if ac == 0 {
		goto Q
	}
	Fn26305(m, b+8, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto k
Q:
	Fn26305(m, b+8, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto F
n:
	ac = 0
	goto P
l:
	*I(p.Add(a, v(u(c))+16)) = ak
	goto J
I:
	ak = 1024
	goto l
i:
	*I(p.Add(a, v(u(d))+16)) = aC
	goto C
B:
	aC = 1024
	goto i
}
func Fn26449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, d, N, at, aX, o, O, aY, P, au, Q, aZ, q, r, av, R i
	var S, a0, s, T, a1, U, aw, V, a2, t, w, ax, c, a3, l, a4 i
	var ay, az, a5, aA, aB, a6, a7, W, aC, a8, x, X, a9, Y, aD, Z i
	var ba, y, g, bb, bc, z, bd, be, aa, A, aE, ab, bf, aF, bg, aG i
	var aH, bh, bi, ac, ad, bj, C, ae, bk, af, aI, ag, bl, D, E, aJ i
	var bm, bn, bo, bp, bq, aK, br, aL, ah, ai, bs, F, aj, bt, ak, aM i
	var al, bu, G, K, am, aN, bv, an, bw, L, aO, ao, aP, bx, ap, aQ i
	var aq, by, bz, bA, bB, f i
	var e, ar, n, aR, aS, aT, as, aU, aV j
	_ = bh
	aW = m.G0
	d = aW - 80
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	switch l2 + -22 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
		f = 1
	case 6:
		goto v
	}
a:
	m.G0 = d + 80
	return f
c:
	f = 1
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 913841
	Fn52178(m, 1210, 0, d+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	goto c
w:
	if aL == aK {
		f = 0
		goto a
	}
	goto e
d:
	ar = base.I64_extend_i32_u(am)
	aN = d + 48
	bv = m.G0
	an = bv - 16
	m.G0 = an
	if -1 < ar {
		n = ar
		L = aN
		goto x
	}
	bw = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))) = b(bw)
	n = 0 - ar
	L = d + 49
x:
	aO = Fn65655(m, an+15, n)
	a = m.M
	ao = L + aO
	if aO&1 != 0 {
		goto y
	}
	ap = ao
	aT = n
z:
	if u(ap) <= u(L) {
		goto A
	}
	aQ = ap
	as = aT
B:
	aq = aQ + -2
	aU = 100
	aV = base.I64_div_u_s(as, aU)
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(as-aV*aU)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))) = h(by)
	if u(L) < u(aq) {
		aQ = aq
		as = aV
		goto B
	}
A:
	bz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(bz)
	m.G0 = an + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 320649
	*I(p.Add(a, u(d))) = 22
	*I(p.Add(a, v(u(d))+4)) = d + 48
	Fn52178(m, 1243, 0, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto c
v:
	ah = l0 + 3304
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bs = m.G0
	F = bs - 16
	m.G0 = F
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 72, 4)))
	if aj == 0 {
		goto C
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 556, 4)))
	if ai == bt {
		K = aj
		goto f
	}
C:
	ak = 0
	aM = Fn24148(m, ah, F+12)
	a = m.M
	if aM == ak {
		G = ak
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	if al == 0 {
		G = ak
		goto g
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 596, 4)))
	if bu != 0 {
		K = 0
		goto f
	}
	G = al
g:
	*I(p.Add(a, v(u(ah))+72)) = G
	K = G
f:
	m.G0 = F + 16
	*I(p.Add(a, u(l3))) = K
	if K != 0 {
		f = 0
		goto a
	}
	am = ai
	goto d
r:
	ac = l0 + 3304
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bj = m.G0
	C = bj - 16
	m.G0 = C
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 72, 4)))
	if ae == 0 {
		goto D
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 556, 4)))
	if ad == bk {
		E = ae
		goto h
	}
D:
	af = 0
	aI = Fn24148(m, ac, C+12)
	a = m.M
	if aI == af {
		D = af
		goto i
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	if ag == 0 {
		D = af
		goto i
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 596, 4)))
	if bl != 0 {
		E = 0
		goto h
	}
	D = ag
i:
	*I(p.Add(a, v(u(ac))+72)) = D
	E = D
h:
	m.G0 = C + 16
	*I(p.Add(a, u(l3))) = E
	if E == 0 {
		am = ad
		goto d
	}
	aJ = Fn24176(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 80, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i) i)(m, aJ, 134217728)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	br = *I(p.Add(a, u(l3)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 36, 4)))
	if bp == 0 {
		goto w
	}
	if u(aK) < u(aL) {
		goto e
	}
	f = 0
	goto a
s:
	W = l0 + 3304
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a8 = m.G0
	x = a8 - 16
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = aC
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 72, 4)))
	if X == 0 {
		goto E
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 556, 4)))
	if aC == a9 {
		g = X
		goto j
	}
E:
	Y = 0
	aD = Fn24148(m, W, x+12)
	a = m.M
	if aD == Y {
		y = Y
		goto k
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	if Z == 0 {
		y = Y
		goto k
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 596, 4)))
	if ba != 0 {
		g = 0
		goto j
	}
	y = Z
k:
	*I(p.Add(a, v(u(W))+72)) = y
	g = y
j:
	m.G0 = x + 16
	*I(p.Add(a, u(l3))) = g
	if g == 0 {
		goto c
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if u(bb) < u(bc) {
		f = 0
		goto a
	}
	z = 1210
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = z
	*I(p.Add(a, v(u(g))+20)) = -1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 52, 4)))
	aa = 0
	A = -40
F:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[11]))), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[12]))), 0, 4)))
	if z < ab {
		goto l
	}
	if aE+ab <= z {
		goto l
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	aF = 2
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+(z-ab)<<(uint(aF)%32)+aa<<(uint(aF)%32))), 0, 4)))
	aH = bg
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 320649
	bh = Fn9424(m, g+44, aH, d+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto c
q:
	c = Fn9012(m, 652)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	l = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = e
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6192, 4)))
	ay = 1
	az = a4 + ay
	*I(p.Add(a, v(u(l0))+v(k[40]))) = az
	*B(p.Add(a, v(u(c))+16)) = b(l)
	*I(p.Add(a, v(u(c))+8)) = l
	*I(p.Add(a, v(u(c))+4)) = 9761244
	*I(p.Add(a, u(c))) = 10809764
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 595, 1))) = b(ay)
	*I(p.Add(a, v(u(c))+12)) = c + 612
	*I(p.Add(a, v(u(c))+556)) = az
	*J(p.Add(a, v(u(c))+560)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 1))) = b(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+587)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+580)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+604)), 0, 8))) = e
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 17901704, 4)))
	aA = *I(p.Add(a, v(u(l0))+1620))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4))) = aA
	*I(p.Add(a, v(u(c))+624)) = aA
	aB = 18399584
	*I(p.Add(a, v(u(c))+620)) = aB
	*I(p.Add(a, v(u(c))+616)) = aB
	*I(p.Add(a, v(u(c))+612)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 1))) = b(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = a5
	*I(p.Add(a, v(u(c))+644)) = 4192
	*B(p.Add(a, v(u(c))+44)) = b(l)
	*I(p.Add(a, u(l3))) = c
	a6 = Fn24140(m, l0+3304, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 != 0 {
		goto c
	}
	f = 0
	goto a
u:
	R = l0 + 3304
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a0 = m.G0
	s = a0 - 16
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 72, 4)))
	if T == 0 {
		goto H
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 556, 4)))
	if S == a1 {
		w = T
		goto m
	}
H:
	U = 0
	aw = Fn24148(m, R, s+12)
	a = m.M
	if aw == U {
		t = U
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	if V == 0 {
		t = U
		goto n
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 596, 4)))
	if a2 != 0 {
		w = 0
		goto m
	}
	t = V
n:
	*I(p.Add(a, v(u(R))+72)) = t
	w = t
m:
	m.G0 = s + 16
	*I(p.Add(a, u(l3))) = w
	ax = 0
	if w == ax {
		am = S
		goto d
	}
	f = ax
	goto a
t:
	N = l0 + 3304
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aX = m.G0
	o = aX - 16
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = at
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	if O == 0 {
		goto I
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 556, 4)))
	if at == aY {
		r = O
		goto o
	}
I:
	P = 0
	au = Fn24148(m, N, o+12)
	a = m.M
	if au == P {
		q = P
		goto p
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	if Q == 0 {
		q = P
		goto p
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 596, 4)))
	if aZ != 0 {
		r = 0
		goto o
	}
	q = Q
p:
	*I(p.Add(a, v(u(N))+72)) = q
	r = q
o:
	m.G0 = o + 16
	*I(p.Add(a, u(l3))) = r
	av = 0
	if r == av {
		goto c
	}
	f = av
	goto a
b:
	return 0
J:
	aH = 433701
	goto G
l:
	aG = A + 4
	if aG != 0 {
		aa = aE + aa
		A = aG
		goto F
	}
	goto J
y:
	aP = ao + -1
	aR = 10
	aS = base.I64_div_u_s(n, aR)
	bx = base.I32_wrap_i64(n-aS*aR) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(bx)
	ap = aP
	aT = aS
	goto z
}
func Fn26988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, d, Y, g, D, E, Z, F, aa, G, ab, ac, H, h, J, ad i
	var j, K, L, N, c, O, f, t, P, ae, af, o, ag, ah, ai, aj i
	var q, w, r, x, Q, R, y, z, T, e, s, ak, U, l, A, C i
	var V, W, n i
	_ = ah
	X = m.G0
	d = X - 1040
	m.G0 = d
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+l4)), 0, 1))))
	if Y == 0 {
		F = l3
		goto f
	}
	g = 0
g:
	if l4 == g {
		goto h
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+512+g)), 0, 1))) = b(D)
	if D != 0 {
		g = g + 1
		goto g
	}
h:
	E = d + 512
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+l4)), 0, 1))) = b(Z)
	F = E
f:
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	G = Fn27606(m, 16043552, F, aa, d, 512, d+1036)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1036, 4)))
	if ac != 0 {
		goto i
	}
	H = d
j:
	if G != 0 {
		goto k
	}
	h = l3
l:
	if l0 != 0 {
		goto m
	}
	j = 96
n:
	K = l2 - l1
	if K < 3 {
		U = K
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(j)
	L = l1 + 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if N == 0 {
		e = L
		goto a
	}
	c = L
	O = N
	f = h
o:
	t = l2 - c
	if t < 2 {
		e = c
		goto a
	}
	P = *I(p.Add(a, k[41]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	o = m.T0[af].(func(*base.Module, i, i) i)(m, P, base.I32_extend8_s(O))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = base.B2i32(1 < u(o))
	if 1 < u(o) {
		goto e
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if j != ai {
		goto e
	}
	if t == 2 {
		e = c
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(j)
	aj = i(*B(p.Add(a, u(f))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(aj)
	y = c + 2
	z = f + 1
p:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if T != 0 {
		c = y
		O = T
		f = z
		goto o
	}
	e = y
a:
	if u(l2) <= u(e) {
		n = e
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(j)
	s = e + 1
	if u(l2) <= u(s) {
		n = s
		goto b
	}
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ak)
	n = s
b:
	m.G0 = d + 1040
	return n
c:
	return 0
i:
	H = l3
	goto j
k:
	h = H
	goto l
d:
	l = l1
	A = U
	C = h
q:
	if A == 0 {
		n = l
		goto b
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(V)
	W = 1
	if V != 0 {
		l = l + W
		A = A + -1
		C = C + W
		goto q
	}
	n = l
	goto b
m:
	J = Fn26876(m, l0, h, G+-1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if J != -1 {
		j = J
		goto n
	}
	U = l2 - l1
	goto d
e:
	if 1 < u(o) {
		goto r
	}
	q = 1
s:
	if t <= q {
		e = c
		goto a
	}
	w = f
	r = c
	x = q
t:
	if x == 0 {
		goto u
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(Q)
	R = 1
	if Q != 0 {
		w = w + R
		r = r + R
		x = x + -1
		goto t
	}
u:
	y = r
	z = f + q
	goto p
r:
	q = o
	goto s
}
func Fn27133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, f, J, q, r, d, g, c, K, L, N, O, s i
	var t, P, h, w, k, x, Q, R, y, T, U, l, V, W, X, z i
	var Y, Z, aa, ab, ac, ad, ae, A, af, n, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, o, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, B, C, e, aC, D, E i
	var aD, aE j
	_ = aC
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 408, 4)))
	f = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if q == r {
		goto c
	}
	d = q
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = g + 32
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 60, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if s == 0 {
		goto b
	}
	if g != 0 {
		goto e
	}
	t = 0
f:
	P = *I(p.Add(a, v(u(l1))+100))
	h = P
	w = s << 2
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-48)), 0, 4)))
	y = t + R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	l = m.T0[U].(func(*base.Module, i) i)(m, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if X < 0 {
		goto h
	}
	z = l
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, x, z, Y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto j
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-48)), 0, 4)))
	A = c + ae
	af = *I(p.Add(a, u(k)))
	n = Fn11138(m, b+4, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, A, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, ao)
	a = m.M
l:
	ap = *I(p.Add(a, v(u(k))+24))
	o = Fn11138(m, b+4, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 72, 4)))
	m.T0[as].(func(*base.Module, i, i))(m, c, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto m
	}
	ax = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < ax {
		goto n
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, ay)
	a = m.M
n:
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 64, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, c, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	B = w + -4
	if B != 0 {
		h = h + 4
		w = B
		goto g
	}
b:
	C = d + 4
	e = *I(p.Add(a, v(u(f))+4))
	aC = base.B2i32(d == e)
	if d == e {
		goto o
	}
	D = C
p:
	if d == e {
		goto q
	}
	E = C
r:
	if E != r {
		d = D
		goto d
	}
c:
	m.G0 = b + 16
	return
a:
	return
e:
	t = c
	goto f
h:
	z = W
	goto i
k:
	ak = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < al {
		goto s
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, am)
	a = m.M
s:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
m:
	au = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < av {
		goto t
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aw)
	a = m.M
t:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
o:
	D = d
	goto p
q:
	E = e
	goto r
}
func Fn28645(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, c, b, j, y, z, A, C, D, E, F, G, d, J, K, l i
	var L, N, O, P, Q, R, S, T, n, U, o, V, q, f, r, s i
	var g, W, t, w, X, Y, Z, aa, ab, ac, ad, e i
	_, _, _, _, _ = A, C, N, O, S
	x = m.G0
	c = x - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 2047
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 14842012, 4)))
	A = Fn9465(m, b+85, z)
	a = m.M
	C = 0
	D = i(*H(p.Add(a, k[42])))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+601)), 0, 2))) = h(D)
	E = *I(p.Add(a, k[43]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 597, 4))) = E
	e = y
b:
	m.G0 = c + 16
	return e
e:
	F = Fn28729(m, b, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *I(p.Add(a, u(b)))
	if F == 0 {
		goto f
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	m.T0[J].(func(*base.Module, i))(m, d)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 2008
		l = 0
		*I(p.Add(a, u(b))) = l
		L = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
		N = Fn9465(m, b+85, L)
		a = m.M
		O = 0
		P = i(*H(p.Add(a, k[42])))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+601)), 0, 2))) = h(P)
		Q = *I(p.Add(a, k[43]))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 597, 4))) = Q
		e = l
		goto b
	}
a:
	return 0
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, d, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 724, 4)))
	if n == 0 {
		goto g
	}
	Fn28746(m, b, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 728, 4)))
	if o == 0 {
		goto h
	}
	Fn28747(m, b, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 844, 4)))
	if q == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if f == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+64)) = f
	r = *I(p.Add(a, u(b)))
	if r == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4))) = f
c:
	s = *I(p.Add(a, v(u(b))+808))
	if s == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+44)) = s
i:
	*I(p.Add(a, v(u(b))+700)) = 10
	g = *I(p.Add(a, v(u(b))+720))
	if g == 0 {
		goto d
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if W != 0 {
		goto d
	}
	t = *I(p.Add(a, u(b)))
	if u(g+-2147484) < 4292819813 {
		goto j
	}
	w = g * 1000
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 200, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, t, 0, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 < Y {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 94902
	ab = m.G4
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ac
	Fn28603(m, b, 2013, 1081172, aa, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = 0
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 15997
	e = 1
	goto b
j:
	w = -1
	goto k
}
func Fn28827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, P, t, w, Q, j, x, R, y, z, A, c, f, S, k i
	var l, T, U, n, o, B, V, g, d, W, C, q, r, X, Y, D i
	var E, h, F, s, G, Z, aa, ab, ac, ad, H, ae, e, J, K, af i
	var ag, ah, L, ai, aj, N, ak, al i
	_ = X
	O = m.G0
	b = O - 32
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, u(l0)))
	w = P - t
	Q = base.I32_div_s(w, i(92))
	j = Q + 1
	if 46684428 <= u(j) {
		goto b
	}
	x = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = x
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = base.I32_div_s(R-t, i(92))
	z = y << 1
	if u(j) < u(z) {
		goto c
	}
	A = j
d:
	if u(y) < 23342213 {
		goto e
	}
	c = 46684427
f:
	if c != 0 {
		goto g
	}
	o = 0
h:
	B = Fn28826(m, o+w, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, u(l0)))
	W = base.I32_div_s(g-d, i(-92))
	C = B + W*92
	if g == d {
		e = d
		goto i
	}
	q = C
	r = d
j:
	X = Fn28826(m, q, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = 92
	E = r + D
	if E != g {
		q = q + D
		r = E
		goto j
	}
	h = d
k:
	F = h + 88
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = 0
	*I(p.Add(a, u(F))) = G
	if s == G {
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	ac = Fn17281(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = 92
	if ac+H != g {
		h = h + H
		goto k
	}
	ae = *I(p.Add(a, u(l0)))
	e = ae
i:
	*I(p.Add(a, u(l0))) = C
	J = 92
	K = B + J
	*I(p.Add(a, v(u(l0))+4)) = K
	af = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = o + c*J
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+12)) = e
	*I(p.Add(a, v(u(b))+24)) = af
	Fn28836(m, b+12, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = b + 32
	return K
m:
	N = Fn9036(m, 4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	L = Fn9036(m, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706628
	Fn9040(m, L, 9706744, 3542)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn28837(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 46684428 <= u(c) {
		goto n
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	l = (c*92 + 7) & -8
	if u(S-k) < u(l) {
		goto o
	}
	*I(p.Add(a, v(u(f))+4)) = k + l
	n = k
p:
	if n == 0 {
		goto m
	}
	o = n
	goto h
c:
	A = z
	goto d
e:
	c = A
	goto f
o:
	T = Fn52150(m, f, l)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		n = T
		goto p
	}
a:
	return 0
}
func Fn29203(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, w, f, Y, E, Z, aa, ab, ac, x, ad, ae, af, ag, y, ah i
	var ai, aj, ak, F, al, am, an, G, ao, h, ap, aq, ar, z, j, H i
	var A, as, J, at, K, L, au, av, aw, ax, N, ay, az, e, l, d i
	var n, aA, aB, aC, o, q, aD, aE, aF, r, C, s, aG, aH, aI, t i
	var g, aJ, D, aK, c, O, aL, P, Q, R, S, T, aM, aN, aO, aP i
	var aQ, aR, aS, aT, V, W, aU, aV i
	_, _, _, _, _ = av, aw, ay, az, aU
	X = m.G0
	w = X - 16
	m.G0 = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4288, 4)))
	*I(p.Add(a, v(u(l0))+668)) = Y
	E = l0 + 664
	*I(p.Add(a, v(u(f))+v(k[28]))) = E
	Z = *I(p.Add(a, v(u(l0))+664))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 84, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.AtomicStore32_8(m, f, i(3296), ab)
	x = *I(p.Add(a, v(u(f))+v(k[28])))
	if x == 0 {
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 108, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(3300), 4))), u(af))
g:
	y = *I(p.Add(a, v(u(l0))+780))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8964, 4)))
	Fn25221(m, ah, y, l0, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(y))+v(k[44]))) = l0
	aj = *I(p.Add(a, v(u(l0))+780))
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 16043876, 4)))
	F = Fn25075(m, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17706028, 4)))
	*I(p.Add(a, k[45])) = an + 1
	G = *I(p.Add(a, v(u(l0))+656))
	if G == am {
		goto i
	}
	ao = *I(p.Add(a, v(u(l0))+660))
	h = 1041
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	z = ap
	j = -40
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[11]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[12]))), 0, 4)))
	if h < A {
		goto e
	}
	if H+A <= h {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	J = 2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+(h-A)<<(uint(J)%32)+z<<(uint(J)%32))), 0, 4)))
	L = at
k:
	m.T0[G].(func(*base.Module, i, i, i))(m, ao, h, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	av = 0
	aw = Fn9546(m, 17823660)
	a = m.M
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 17823744, 4)))
	N = ax + -1
	*I(p.Add(a, k[46])) = N
	if N != 0 {
		goto l
	}
	ay = Fn9517(m, 17823688)
	a = m.M
l:
	az = Fn9550(m, 17823660)
	a = m.M
m:
	m.G0 = w + 16
	return F
a:
	return 0
h:
	e = *I(p.Add(a, v(u(l0))+780))
	l = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1736, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if d == n {
		o = l
		goto b
	}
	if n == 0 {
		o = 1
		goto b
	}
	if n == 15060140 {
		o = 1
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	aC = Fn9471(m, aA, aB)
	a = m.M
	o = base.B2i32(d == 15060140) | base.B2i32(aC == 0)
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6332, 1))) = b(o)
	q = *I(p.Add(a, v(u(e))+1752))
	if d == q {
		r = l
		goto c
	}
	if q == 0 {
		r = l
		goto c
	}
	if q == 15060140 {
		r = l
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aF = Fn9471(m, aD, aE)
	a = m.M
	r = base.B2i32(d == 15060140) | base.B2i32(aF == 0)
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6333, 1))) = b(r)
	C = 1
	s = *I(p.Add(a, v(u(e))+1732))
	if d == s {
		t = C
		goto d
	}
	if s == 0 {
		t = C
		goto d
	}
	if s == 15060140 {
		t = C
		goto d
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aI = Fn9471(m, aG, aH)
	a = m.M
	t = base.B2i32(d == 15060140) | base.B2i32(aI == 0)
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6334, 1))) = b(t)
	g = *I(p.Add(a, v(u(l0))+780))
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	D = Fn20551(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 3124, 4))) = g + 4444
	*I(p.Add(a, v(u(g))+3120)) = D
	*I(p.Add(a, v(u(g))+1712)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 6208, 4))) = D
	c = *I(p.Add(a, v(u(l0))+780))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4500, 4))) = O
	aL = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aL+544)), 0, 4)))
	if P == O {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 2184, 4))) = 0
n:
	Q = *I(p.Add(a, v(u(c))+12))
	R = *I(p.Add(a, v(u(c))+1620))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4))) = R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5844, 4)))
	T = *I(p.Add(a, v(u(c))+1628))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 232, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 236, 4))) = T
	*I(p.Add(a, v(u(c))+3380)) = w + 15
	aM = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+384)), 0, 4))) = c
	aN = 1
	*B(p.Add(a, v(u(c))+v(k[47]))) = b(aN)
	aO = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+380)), 0, 4))) = c + 12
	aP = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6204, 4))) = aP
	aQ = *I(p.Add(a, k[48]))
	aR = *I(p.Add(a, v(u(l0))+780))
	Fn20544(m, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = m.G1
	V = *I(p.Add(a, v(u(l0))+780))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aT+432)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 9068, 4))) = W
	aU = Fn29204(m, 18367312, V, W, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+772)) = 1
	goto m
f:
	L = 433701
	goto k
e:
	K = j + 4
	if K != 0 {
		z = H + z
		j = K
		goto j
	}
	goto f
	goto f
}
func Fn29271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, c, aa, E, h, ab, ac, s, l, F, t, ad, G, ae, H, J i
	var af, ag, K, ah, L, ai, N, aj, ak, w, al, am, an, x, n, ao i
	var ap, aq, y, o, O, z, ar, P, as, Q, R, at, S, au, T, f i
	var av, aw, ax, ay, az, aA, aB, q, aC, aD, aE, A, r, V, C, aF i
	var W, aG, X, Y, aH, aI, aJ, aK, aL, d, aM, aN, aO, g, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, D, a0, a1, a2, a3, a4, e i
	var a5, a6, a7, a8 j
	_, _, _, _, _ = ag, ah, ak, an, ay
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17703604), 4)))))
	if aa == 1 {
		goto h
	}
	if l0 == 0 {
		e = 0
		goto b
	}
	E = 0
	h = 3168
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	s = E
	l = -40
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[11]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[12]))), 0, 4)))
	if h < t {
		goto c
	}
	if F+t <= h {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	G = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+(h-t)<<(uint(G)%32)+s<<(uint(G)%32))), 0, 4)))
	J = ae
j:
	m.T0[l0].(func(*base.Module, i, i, i))(m, l1, h, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = E
b:
	m.G0 = c + 16
	return e
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17823752, 4)))
	ah = Fn9546(m, 17823660)
	a = m.M
	L = *I(p.Add(a, k[46]))
	ai = *I(p.Add(a, k[49]))
	N = 1 | base.B2i32(u(L) <= u(ai))
	if N != 0 {
		goto l
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	*I(p.Add(a, v(u(K))+16)) = aj + 1
d:
	an = Fn9550(m, 17823660)
	a = m.M
	if N != 0 {
		goto m
	}
	x = 0
	if l0 == x {
		e = x
		goto b
	}
	n = 1040
	ao = 0
	ap = *I(p.Add(a, k[50]))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	y = ao
	o = -40
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[11]))), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[12]))), 0, 4)))
	if n < z {
		goto e
	}
	if O+z <= n {
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	P = 2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+(n-z)<<(uint(P)%32)+y<<(uint(P)%32))), 0, 4)))
	R = as
o:
	m.T0[l0].(func(*base.Module, i, i, i))(m, l1, n, R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = x
	goto b
p:
	J = 433701
	goto j
c:
	H = l + 4
	if H != 0 {
		s = F + s
		l = H
		goto i
	}
	goto p
l:
	ak = 0
	w = L + 1
	*I(p.Add(a, k[46])) = w
	al = *I(p.Add(a, k[51]))
	if u(w) <= u(al) {
		goto d
	}
	am = 0
	*I(p.Add(a, k[51])) = w
	a5 = Fn9095(m, am)
	a = m.M
	*U(p.Add(a, base.MemoryEA(m, 0, 17823756, 4))) = u(a5)
	goto d
m:
	S = Fn9012(m, 792)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	T = 0
	f = Fn29201(m, S, l0, l1, T, 1, T)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto q
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 780, 4)))
	aM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9065, 1))) = b(aM)
	aN = 0
	*B(p.Add(a, v(u(d))+v(k[52]))) = b(aN)
	aO = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+3380)) = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	aP = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aP+384)), 0, 4))) = d
	aQ = 1
	*B(p.Add(a, v(u(d))+v(k[47]))) = b(aQ)
	aR = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aR+380)), 0, 4))) = d + 12
	aS = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(d))+v(k[53]))) = aS
	aT = Fn29203(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(f))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 6204, 4))) = 0
	aW = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aW+384)), 0, 4))) = 0
	aX = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aX+380)), 0, 4))) = 0
	if aT == 0 {
		D = f
		goto r
	}
	aY = Fn29194(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn9018(m, aY, 792)
	a = m.M
	D = 0
r:
	if g == 0 {
		e = D
		goto b
	}
	a0 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a0+384)), 0, 4))) = g
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4404, 1))) = b(a1)
	a2 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+380)), 0, 4))) = g + 12
	a3 = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 6204, 4))) = a3
	e = D
	goto b
s:
	R = 433701
	goto o
e:
	Q = o + 4
	if Q != 0 {
		y = O + y
		o = Q
		goto n
	}
	goto s
f:
	ax = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto t
	}
	m.ExcPending = 1
	goto a
q:
	aw = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, S, 792)
	a = m.M
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto f
t:
	m.G0 = c
	ay = Fn9042(m, i(a7))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17706028, 4)))
	*I(p.Add(a, k[45])) = aB + 1
	if l0 == aA {
		goto u
	}
	q = 1041
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 52, 4)))
	A = aC
	r = -40
v:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[11]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[12]))), 0, 4)))
	if q < C {
		goto g
	}
	if V+C <= q {
		goto g
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	W = 2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+(q-C)<<(uint(W)%32)+A<<(uint(W)%32))), 0, 4)))
	Y = aG
w:
	m.T0[l0].(func(*base.Module, i, i, i))(m, l1, q, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto x
	}
u:
	Fn9043(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = 0
	goto b
x:
	aI = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto y
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
z:
	Y = 433701
	goto w
g:
	X = r + 4
	if X != 0 {
		A = V + A
		r = X
		goto v
	}
	goto z
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	return 0
}
func Fn31503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841320
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn31492(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn31492(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn31492(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367712))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367712)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367704, 8))) = 4636737291354636288
	Fn8949(m, 18367712)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367704, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[54]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841320
	ac = Fn31492(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841320
	ae = Fn31492(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn31514(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn32007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841320
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn31999(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn31999(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn31999(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367728))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367728)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367720, 8))) = 4636737291354636288
	Fn8949(m, 18367728)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367720, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[55]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841320
	ac = Fn31999(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841320
	ae = Fn31999(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn31514(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn32498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841320
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn32490(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn32490(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn32490(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367744))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367744)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367736, 8))) = 4636737291354636288
	Fn8949(m, 18367744)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367736, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[56]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841320
	ac = Fn32490(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841320
	ae = Fn32490(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn31514(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn32644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841320
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn32637(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn32637(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn32637(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367760))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367760)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367752, 8))) = 4636737291354636288
	Fn8949(m, 18367760)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367752, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[57]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841320
	ac = Fn32637(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841320
	ae = Fn32637(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn31514(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn33444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841392
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn33433(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn33433(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn33433(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841392
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367808))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367808)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367800, 8))) = 4636737291354636288
	Fn8949(m, 18367808)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367800, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[58]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841392
	ac = Fn33433(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841392
	ae = Fn33433(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn33454(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn33957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841392
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn33949(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn33949(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn33949(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841392
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367824))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367816, 8))) = 4636737291354636288
	Fn8949(m, 18367824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367816, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[59]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841392
	ac = Fn33949(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841392
	ae = Fn33949(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn33454(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn34482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841392
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn34474(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn34474(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn34474(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841392
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367840))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367840)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367832, 8))) = 4636737291354636288
	Fn8949(m, 18367840)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367832, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[60]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841392
	ac = Fn34474(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841392
	ae = Fn34474(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn33454(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn34628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841392
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn34621(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn34621(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn34621(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841392
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18367856))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18367856)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367848, 8))) = 4636737291354636288
	Fn8949(m, 18367856)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18367848, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[61]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841392
	ac = Fn34621(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841392
	ae = Fn34621(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn33454(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn39784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, c, V, W, X, Y, Z, z, e, n, A, o, aa, ab, q, ac i
	var ad, ae, af, x, r, ag, ah, f, C, ai, E, F, aj, G, K, ak i
	var L, al, am, k, an, ao, ap, aq, s, ar, as, g, at, au, av, aw i
	var ax, ay, l, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var t, N, O, y, P, Q, aI j
	var R, S, aJ, T, w, aK, aL, aM d
	_, _, _ = aB, aE, aG
	U = m.G0
	c = U - 208
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	m.T0[W].(func(*base.Module, i))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if Y == Z {
		goto c
	}
	t = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = t
	*J(p.Add(a, v(u(c))+24)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = t
	*J(p.Add(a, v(u(c))+48)) = t
	z = 10841320
	*I(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, v(u(c))+40)) = z
	e = c + 16
	N = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = N
	O = 9218868437227405311
	*J(p.Add(a, v(u(e))+8)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = N
	*J(p.Add(a, v(u(e))+16)) = O
	n = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+8))
	if n == A {
		goto d
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = S
	*D(p.Add(a, v(u(e))+40)) = S
	*D(p.Add(a, v(u(e))+32)) = R
	o = n + 24
f:
	if o == A {
		goto d
	}
	Fn30812(m, e, o)
	a = m.M
	o = o + 24
	goto f
b:
	return
c:
	m.G0 = c + 208
	return
g:
	aJ = *D(p.Add(a, v(u(c))+24))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	w = base.F64_abs(T)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(aJ, w)
	aK = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aK, w)
	aL = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(c))+48)) = base.F64_add(w, aL)
	aM = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+56)) = base.F64_add(w, aM)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = y
	aa = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 2))) = h(aa)
	*I(p.Add(a, v(u(c))+88)) = -1
	base.MemoryFill(m, c+96, i(0), i(48))
	P = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = P
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 8))) = Q
	*J(p.Add(a, v(u(c))+168)) = Q
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = T
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = c + 15
	ab = *I(p.Add(a, v(u(l0))+4))
	q = ab
h:
	ac = *I(p.Add(a, v(u(l0))+8))
	if q == ac {
		goto i
	}
	Fn39776(m, q, c+64, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = q + 24
	goto h
d:
	goto g
j:
	aG = Fn39775(m, c+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto c
a:
	aD = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn39775(m, c+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto b
i:
	Fn39767(m, c+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn39768(m, c+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = c + 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	ag = *I(p.Add(a, v(u(x))+16))
	ah = *I(p.Add(a, v(u(x))+12))
	f = ah
k:
	if f == ag {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+268)), 0, 1))))
	if ai != 1 {
		goto m
	}
	E = 28
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*E)), 25, 1))) = b(F)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+aj*E)), 25, 1))) = b(F)
n:
	f = f + 280
	goto k
l:
	L = c + 64
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	am = *I(p.Add(a, v(u(L))+12))
	k = am
o:
	if k == al {
		goto p
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+268)), 0, 1))))
	if an != 0 {
		goto q
	}
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+36)), 0, 1))) = b(ao)
q:
	k = k + 280
	goto o
m:
	G = 28
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+C*G)), 26, 1))) = b(K)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f+160)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+ak*G)), 26, 1))) = b(K)
	goto n
p:
	Fn39771(m, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn39772(m, c+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = c + 64
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	as = *I(p.Add(a, v(u(s))+32))
	g = as
r:
	if g != ar {
		goto s
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	au = *I(p.Add(a, v(u(s))+68))
	l = au
t:
	if l != at {
		az = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
		aA = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
		Fn31897(m, az, aA)
		a = m.M
		l = l + 24
		goto t
	}
u:
	aB = Fn39774(m, c+64, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
s:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+26)), 0, 1))))
	if av != 0 {
		goto e
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+25)), 0, 1))))
	if aw&1 != 0 {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	Fn31897(m, ax, ay)
	a = m.M
e:
	g = g + 28
	goto r
	goto u
}
func Fn39970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, l, ak, n, al, am, o, q, r, an, s, ao, ap, t, aq, ar i
	var as, at, g, au, w, av, aw, x, y, z, ax, A, ay, az, B, aA i
	var aB, aC, aD, b, C, c, aE, D, aF, E, d, F, aG, G, aH, aI i
	var H, K, L, aJ, N, aK, aL, O, aM, aN, aO, aP, h, P, aQ, aR i
	var Q, R, S, aS, T, aT, U, V, W, X, Y, aU, e, aV, Z, aa i
	var f, aW, ab, aX, aY, ac, ad, ae, aZ, af, a0, a1, ag, a2, a3, a4 i
	var a5, k, a6, ah, a7, ai i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn j
	var bo, bp, bq, br j
	aj = m.G0
	l = aj - 128
	m.G0 = l
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	am = Fn29684(m, ak+n, al+n)
	a = m.M
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, v(u(l1))+16))
	if am != 0 {
		s = 24
		ao = Fn29687(m, q+s, o+s)
		a = m.M
		if ao != 0 {
			as = *I(p.Add(a, u(l1)))
			at = *I(p.Add(a, u(l0)))
			g = base.B2i32(u(as) < u(at))
		} else {
			ap = *I(p.Add(a, v(u(l1))+16))
			t = 24
			aq = *I(p.Add(a, v(u(l0))+16))
			ar = Fn29606(m, ap+t, aq+t)
			a = m.M
			g = ar
		}
	} else {
		r = 4
		an = Fn29683(m, q+r, o+r)
		a = m.M
		g = an
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	w = 4
	av = *I(p.Add(a, v(u(l1))+16))
	aw = Fn29684(m, au+w, av+w)
	a = m.M
	x = *I(p.Add(a, v(u(l1))+16))
	y = *I(p.Add(a, v(u(l2))+16))
	if aw != 0 {
		A = 24
		ay = Fn29687(m, y+A, x+A)
		a = m.M
		if ay != 0 {
			aC = *I(p.Add(a, u(l2)))
			aD = *I(p.Add(a, u(l1)))
			b = base.B2i32(u(aC) < u(aD))
		} else {
			az = *I(p.Add(a, v(u(l2))+16))
			B = 24
			aA = *I(p.Add(a, v(u(l1))+16))
			aB = Fn29606(m, az+B, aA+B)
			a = m.M
			b = aB
		}
	} else {
		z = 4
		ax = Fn29683(m, y+z, x+z)
		a = m.M
		b = ax
	}
	if g != 0 {
		if b == 0 {
			bk = *J(p.Add(a, u(l0)))
			bl = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = bl
			X = 16
			Y = l0 + X
			aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
			e = l1 + X
			aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, u(Y))) = aV
			Z = 8
			aa = l0 + Z
			bm = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
			f = l1 + Z
			bn = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			*J(p.Add(a, u(aa))) = bn
			*J(p.Add(a, u(l1))) = bk
			*I(p.Add(a, u(e))) = aU
			*J(p.Add(a, u(f))) = bm
			aW = *I(p.Add(a, v(u(l2))+16))
			ab = 4
			aX = *I(p.Add(a, v(u(l1))+16))
			aY = Fn29684(m, aW+ab, aX+ab)
			a = m.M
			ac = *I(p.Add(a, v(u(l1))+16))
			ad = *I(p.Add(a, v(u(l2))+16))
			if aY != 0 {
				af = 24
				a0 = Fn29687(m, ad+af, ac+af)
				a = m.M
				if a0 != 0 {
					a4 = *I(p.Add(a, u(l2)))
					a5 = *I(p.Add(a, u(l1)))
					k = base.B2i32(u(a4) < u(a5))
				} else {
					a1 = *I(p.Add(a, v(u(l2))+16))
					ag = 24
					a2 = *I(p.Add(a, v(u(l1))+16))
					a3 = Fn29606(m, a1+ag, a2+ag)
					a = m.M
					k = a3
				}
			} else {
				ae = 4
				aZ = Fn29683(m, ad+ae, ac+ae)
				a = m.M
				k = aZ
			}
			if k == 0 {
			} else {
				bo = *J(p.Add(a, u(l1)))
				bp = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = bp
				a6 = *I(p.Add(a, u(e)))
				ah = l2 + 16
				a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
				*I(p.Add(a, u(e))) = a7
				bq = *J(p.Add(a, u(f)))
				ai = l2 + 8
				br = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
				*J(p.Add(a, u(f))) = br
				*J(p.Add(a, u(l2))) = bo
				*I(p.Add(a, u(ah))) = a6
				*J(p.Add(a, u(ai))) = bq
			}
		} else {
			bg = *J(p.Add(a, u(l0)))
			bh = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = bh
			R = 16
			S = l0 + R
			aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
			T = l2 + R
			aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
			*I(p.Add(a, u(S))) = aT
			U = 8
			V = l0 + U
			bi = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
			W = l2 + U
			bj = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
			*J(p.Add(a, u(V))) = bj
			*J(p.Add(a, u(l2))) = bg
			*I(p.Add(a, u(T))) = aS
			*J(p.Add(a, u(W))) = bi
		}
	} else {
		if b == 0 {
		} else {
			a8 = *J(p.Add(a, u(l1)))
			a9 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = a9
			C = 16
			c = l1 + C
			aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			D = l2 + C
			aF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
			*I(p.Add(a, u(c))) = aF
			E = 8
			d = l1 + E
			ba = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			F = l2 + E
			bb = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
			*J(p.Add(a, u(d))) = bb
			*J(p.Add(a, u(l2))) = a8
			*I(p.Add(a, u(D))) = aE
			*J(p.Add(a, u(F))) = ba
			aG = *I(p.Add(a, v(u(l1))+16))
			G = 4
			aH = *I(p.Add(a, v(u(l0))+16))
			aI = Fn29684(m, aG+G, aH+G)
			a = m.M
			H = *I(p.Add(a, v(u(l0))+16))
			K = *I(p.Add(a, v(u(l1))+16))
			if aI != 0 {
				N = 24
				aK = Fn29687(m, K+N, H+N)
				a = m.M
				if aK != 0 {
					aO = *I(p.Add(a, u(l1)))
					aP = *I(p.Add(a, u(l0)))
					h = base.B2i32(u(aO) < u(aP))
				} else {
					aL = *I(p.Add(a, v(u(l1))+16))
					O = 24
					aM = *I(p.Add(a, v(u(l0))+16))
					aN = Fn29606(m, aL+O, aM+O)
					a = m.M
					h = aN
				}
			} else {
				L = 4
				aJ = Fn29683(m, K+L, H+L)
				a = m.M
				h = aJ
			}
			if h == 0 {
			} else {
				bc = *J(p.Add(a, u(l0)))
				bd = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = bd
				P = l0 + 16
				aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
				aR = *I(p.Add(a, u(c)))
				*I(p.Add(a, u(P))) = aR
				Q = l0 + 8
				be = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
				bf = *J(p.Add(a, u(d)))
				*J(p.Add(a, u(Q))) = bf
				*J(p.Add(a, u(l1))) = bc
				*I(p.Add(a, u(c))) = aQ
				*J(p.Add(a, u(d))) = be
			}
		}
	}
	m.G0 = l + 128
	return
}
func Fn40225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, l, ak, n, al, am, o, q, r, an, s, ao, ap, t, aq, ar i
	var as, at, g, au, w, av, aw, x, y, z, ax, A, ay, az, B, aA i
	var aB, aC, aD, b, C, c, aE, D, aF, E, d, F, aG, G, aH, aI i
	var H, K, L, aJ, N, aK, aL, O, aM, aN, aO, aP, h, P, aQ, aR i
	var Q, R, S, aS, T, aT, U, V, W, X, Y, aU, e, aV, Z, aa i
	var f, aW, ab, aX, aY, ac, ad, ae, aZ, af, a0, a1, ag, a2, a3, a4 i
	var a5, k, a6, ah, a7, ai i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn j
	var bo, bp, bq, br j
	aj = m.G0
	l = aj - 128
	m.G0 = l
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	am = Fn29684(m, ak+n, al+n)
	a = m.M
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, v(u(l1))+16))
	if am != 0 {
		s = 24
		ao = Fn29687(m, q+s, o+s)
		a = m.M
		if ao != 0 {
			as = *I(p.Add(a, u(l1)))
			at = *I(p.Add(a, u(l0)))
			g = base.B2i32(u(as) < u(at))
		} else {
			ap = *I(p.Add(a, v(u(l1))+16))
			t = 24
			aq = *I(p.Add(a, v(u(l0))+16))
			ar = Fn29606(m, ap+t, aq+t)
			a = m.M
			g = ar
		}
	} else {
		r = 4
		an = Fn29683(m, q+r, o+r)
		a = m.M
		g = an
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	w = 4
	av = *I(p.Add(a, v(u(l1))+16))
	aw = Fn29684(m, au+w, av+w)
	a = m.M
	x = *I(p.Add(a, v(u(l1))+16))
	y = *I(p.Add(a, v(u(l2))+16))
	if aw != 0 {
		A = 24
		ay = Fn29687(m, y+A, x+A)
		a = m.M
		if ay != 0 {
			aC = *I(p.Add(a, u(l2)))
			aD = *I(p.Add(a, u(l1)))
			b = base.B2i32(u(aC) < u(aD))
		} else {
			az = *I(p.Add(a, v(u(l2))+16))
			B = 24
			aA = *I(p.Add(a, v(u(l1))+16))
			aB = Fn29606(m, az+B, aA+B)
			a = m.M
			b = aB
		}
	} else {
		z = 4
		ax = Fn29683(m, y+z, x+z)
		a = m.M
		b = ax
	}
	if g != 0 {
		if b == 0 {
			bk = *J(p.Add(a, u(l0)))
			bl = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = bl
			X = 16
			Y = l0 + X
			aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
			e = l1 + X
			aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, u(Y))) = aV
			Z = 8
			aa = l0 + Z
			bm = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
			f = l1 + Z
			bn = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			*J(p.Add(a, u(aa))) = bn
			*J(p.Add(a, u(l1))) = bk
			*I(p.Add(a, u(e))) = aU
			*J(p.Add(a, u(f))) = bm
			aW = *I(p.Add(a, v(u(l2))+16))
			ab = 4
			aX = *I(p.Add(a, v(u(l1))+16))
			aY = Fn29684(m, aW+ab, aX+ab)
			a = m.M
			ac = *I(p.Add(a, v(u(l1))+16))
			ad = *I(p.Add(a, v(u(l2))+16))
			if aY != 0 {
				af = 24
				a0 = Fn29687(m, ad+af, ac+af)
				a = m.M
				if a0 != 0 {
					a4 = *I(p.Add(a, u(l2)))
					a5 = *I(p.Add(a, u(l1)))
					k = base.B2i32(u(a4) < u(a5))
				} else {
					a1 = *I(p.Add(a, v(u(l2))+16))
					ag = 24
					a2 = *I(p.Add(a, v(u(l1))+16))
					a3 = Fn29606(m, a1+ag, a2+ag)
					a = m.M
					k = a3
				}
			} else {
				ae = 4
				aZ = Fn29683(m, ad+ae, ac+ae)
				a = m.M
				k = aZ
			}
			if k == 0 {
			} else {
				bo = *J(p.Add(a, u(l1)))
				bp = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = bp
				a6 = *I(p.Add(a, u(e)))
				ah = l2 + 16
				a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
				*I(p.Add(a, u(e))) = a7
				bq = *J(p.Add(a, u(f)))
				ai = l2 + 8
				br = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
				*J(p.Add(a, u(f))) = br
				*J(p.Add(a, u(l2))) = bo
				*I(p.Add(a, u(ah))) = a6
				*J(p.Add(a, u(ai))) = bq
			}
		} else {
			bg = *J(p.Add(a, u(l0)))
			bh = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = bh
			R = 16
			S = l0 + R
			aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
			T = l2 + R
			aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
			*I(p.Add(a, u(S))) = aT
			U = 8
			V = l0 + U
			bi = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
			W = l2 + U
			bj = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
			*J(p.Add(a, u(V))) = bj
			*J(p.Add(a, u(l2))) = bg
			*I(p.Add(a, u(T))) = aS
			*J(p.Add(a, u(W))) = bi
		}
	} else {
		if b == 0 {
		} else {
			a8 = *J(p.Add(a, u(l1)))
			a9 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = a9
			C = 16
			c = l1 + C
			aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			D = l2 + C
			aF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
			*I(p.Add(a, u(c))) = aF
			E = 8
			d = l1 + E
			ba = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			F = l2 + E
			bb = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
			*J(p.Add(a, u(d))) = bb
			*J(p.Add(a, u(l2))) = a8
			*I(p.Add(a, u(D))) = aE
			*J(p.Add(a, u(F))) = ba
			aG = *I(p.Add(a, v(u(l1))+16))
			G = 4
			aH = *I(p.Add(a, v(u(l0))+16))
			aI = Fn29684(m, aG+G, aH+G)
			a = m.M
			H = *I(p.Add(a, v(u(l0))+16))
			K = *I(p.Add(a, v(u(l1))+16))
			if aI != 0 {
				N = 24
				aK = Fn29687(m, K+N, H+N)
				a = m.M
				if aK != 0 {
					aO = *I(p.Add(a, u(l1)))
					aP = *I(p.Add(a, u(l0)))
					h = base.B2i32(u(aO) < u(aP))
				} else {
					aL = *I(p.Add(a, v(u(l1))+16))
					O = 24
					aM = *I(p.Add(a, v(u(l0))+16))
					aN = Fn29606(m, aL+O, aM+O)
					a = m.M
					h = aN
				}
			} else {
				L = 4
				aJ = Fn29683(m, K+L, H+L)
				a = m.M
				h = aJ
			}
			if h == 0 {
			} else {
				bc = *J(p.Add(a, u(l0)))
				bd = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = bd
				P = l0 + 16
				aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
				aR = *I(p.Add(a, u(c)))
				*I(p.Add(a, u(P))) = aR
				Q = l0 + 8
				be = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
				bf = *J(p.Add(a, u(d)))
				*J(p.Add(a, u(Q))) = bf
				*J(p.Add(a, u(l1))) = bc
				*I(p.Add(a, u(c))) = aQ
				*J(p.Add(a, u(d))) = be
			}
		}
	}
	m.G0 = l + 128
	return
}
func Fn41020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841392
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn36516(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn36516(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn36516(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841392
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18368352))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18368352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368344, 8))) = 4636737291354636288
	Fn8949(m, 18368352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18368344, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[62]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841392
	ac = Fn36516(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841392
	ae = Fn36516(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn41443(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn41057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841392
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn36384(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn36384(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn36384(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841392
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18368320))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18368320)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368312, 8))) = 4636737291354636288
	Fn8949(m, 18368320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18368312, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[63]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841392
	ac = Fn36384(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841392
	ae = Fn36384(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn41443(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn41059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841392
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn36475(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn36475(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn36475(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841392
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18368336))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18368336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368328, 8))) = 4636737291354636288
	Fn8949(m, 18368336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18368328, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[64]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841392
	ac = Fn36475(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841392
	ae = Fn36475(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn41443(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn41104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841320
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn36342(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn36342(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn36342(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18368288))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18368288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368280, 8))) = 4636737291354636288
	Fn8949(m, 18368288)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18368280, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[65]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841320
	ac = Fn36342(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841320
	ae = Fn36342(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn41236(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn41142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841320
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn36210(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn36210(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn36210(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18368256))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18368256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368248, 8))) = 4636737291354636288
	Fn8949(m, 18368256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18368248, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[66]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841320
	ac = Fn36210(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841320
	ae = Fn36210(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn41236(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn41144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, N, b, o, q, O, P, Q, R, r, S, T, U, V, t, g i
	var w, W, c, x, y, h, X, Y, z, l, A, B, C, Z, e, E i
	var F, n, aa, ab, G, ac, ad, ae, H i
	var f, af, ag, K, ah, ai, L, aj, ak j
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw d
	_, _, _ = Q, ac, ae
	s = 0
	N = m.G0
	b = N - 96
	m.G0 = b
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = f
	*J(p.Add(a, v(u(l0))+8)) = f
	o = 10841320
	*I(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+72)) = o
	*J(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+48)) = o
	q = l3 + 4
	O = Fn36301(m, l6, l7, q, s, l0)
	a = m.M
	if O == s {
		goto b
	}
	P = Fn36301(m, l6, l7, q, 1, b+72)
	a = m.M
	if P == 0 {
		goto b
	}
	Q = Fn36301(m, l6, l7, q, 2, b+48)
	a = m.M
b:
	R = Fn29370(m, l3+24, l3+32)
	a = m.M
	if R != 0 {
		goto e
	}
	r = b + 80
f:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = ag
	S = base.AtomicLoad32_8u(m, i(0), i(18368272))
	if S&1 != 0 {
		goto c
	}
	T = Fn8947(m, 18368272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368264, 8))) = 4636737291354636288
	Fn8949(m, 18368272)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 8
	g = -1
g:
	w = 0
	W = m.G0
	c = W - 48
	m.G0 = c
	al = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = am
	an = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+24)) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ao
	x = c + 40
	y = c + 32
	h = Fn29573(m, c+8, x, y, c+24, c+16)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, 18368264, 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*D(p.Add(a, u(h))) = base.F64_mul(ap, aq)
	X = Fn29574(m, x, y, h)
	a = m.M
	if X == w {
		z = w
		goto h
	}
	Y = Fn29574(m, c+24, c+16, h)
	a = m.M
	z = Y
h:
	m.G0 = c + 48
	if z == 0 {
		goto i
	}
	if -10 < g+1 {
		goto j
	}
i:
	l = 1
k:
	A = 24
	B = b + A
	C = 0
	Z = m.G0
	e = Z - 48
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ar
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(e))+32)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*D(p.Add(a, v(u(e))+24)) = at
	au = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(e))+16)) = au
	E = e + 40
	F = e + 32
	n = Fn29573(m, e+8, E, F, e+A, e+16)
	a = m.M
	av = *D(p.Add(a, k[67]))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(n))) = base.F64_mul(av, aw)
	aa = Fn29574(m, E, F, n)
	a = m.M
	if aa == C {
		G = C
		goto l
	}
	ab = Fn29574(m, e+24, e+16, n)
	a = m.M
	G = ab
l:
	m.G0 = e + 48
	if G == 0 {
		goto d
	}
	if 9 < u(l+-1) {
		goto d
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+8)) = K
	*I(p.Add(a, u(b))) = 10841320
	ac = Fn36301(m, l6, l7, l3+4, l, b)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = ai
	l = l + 1
	goto k
e:
	r = b + 56
	goto f
a:
	return
j:
	L = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = L
	*J(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, u(b))) = 10841320
	ae = Fn36301(m, l6, l7, l3+4, g, b)
	a = m.M
	H = 16
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = ak
	g = g + -1
	goto g
d:
	Fn41236(m, l1, l4, l5, l0, b+24, l3, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 96
	return
}
func Fn41584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, f, g, L, N, q, e, h, r, k, s, t, w, x, y i
	var O, z, c, A, B, C, E i
	var P, Q, R, S, T, U, V, F, W, X j
	var G, l, Y, Z, n, aa, ab, ac, ad, ae, o, H, af, ag, ah, ai d
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au d
	K = m.G0
	b = K - 96
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != g {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 10890480
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = 249108103268
	*I(p.Add(a, v(u(b))+44)) = 746666
	*I(p.Add(a, v(u(b))+40)) = 245681
	Fn40312(m, b+16, b+40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_le(l, G) == 0 {
		goto d
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = Y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = Z
a:
	m.G0 = b + 96
	return
c:
	N = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return
d:
	q = l3 + 8
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = R
	S = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = S
	T = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(b))+64)) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = U
	*I(p.Add(a, v(u(b))+40)) = 10841392
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(b))+48)) = V
	e = f
	n = G
e:
	h = e + 24
	if h == g {
		goto f
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	ae = Fn40216(m, aa, ab, ac, ad, b+80)
	a = m.M
	o = base.F64_add(n, ae)
	if base.F64_ge(o, l) == 0 {
		goto g
	}
	F = 9221120237041090560
	*J(p.Add(a, v(u(b))+32)) = F
	*J(p.Add(a, v(u(b))+24)) = F
	*I(p.Add(a, v(u(b))+16)) = 10841392
	H = base.F64_sub(o, n)
	*D(p.Add(a, v(u(b))+8)) = H
	*D(p.Add(a, u(b))) = base.F64_div(base.F64_sub(l, n), H)
	r = b + 64
	k = b + 40
	s = 24
	t = e + s
	w = 16
	x = b + w
	y = 8
	O = m.G0
	z = 80
	c = O - z
	m.G0 = c
	af = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = af
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ag
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, u(c))) = ai
	A = c + 32
	B = c + s
	C = c + w
	E = c + y
	Fn30096(m, A, B, C, E, c, r)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = aj
	ak = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(c))+24)) = ak
	al = *D(p.Add(a, v(u(k))+16))
	*D(p.Add(a, v(u(c))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8)))
	an = *D(p.Add(a, u(b)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(am, an)
	Fn40089(m, A, B, C, E, c+72, r)
	a = m.M
	ao = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = ao
	ap = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = ap
	m.G0 = c + z
	aq = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = aq
	ar = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = ar
	goto a
f:
	as = *D(p.Add(a, u(l1)))
	if base.F64_ne(l, as) != 0 {
		goto a
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = au
	goto a
g:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = X
	e = h
	n = o
	goto e
}
func Fn41903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, c, r, ah, ai, aj, ak, al, b, am, G, H, d, g, s, h i
	var e, an, t, ao, K, ap, w, aq, L, ar, l, as, n, N, O, P i
	var x, Q, R, at, y, au, T, av, z, aw, V, ax, o, ay, q, W i
	var X, Y, A, Z, aa, ab, ac, B, C, f, az, aA, aB, aC, aD, aE i
	var aF, aG, ad, aH, ae, aI, af, aJ, aK, aL, D, aM, E, aN, aO, aP i
	var aQ, aR, aS, aT, aU i
	var aV, aW, aX, F, aY, aZ j
	_, _, _, _, _, _, _, _, _ = ao, aq, au, aw, aF, aJ, aN, aO, aT
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	r = Fn9012(m, 16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = l1
	*I(p.Add(a, u(r))) = 10892680
	*J(p.Add(a, v(u(r))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = r
	b = Fn9646(m, c+4, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18372392, 4)))
	if G != 0 {
		goto h
	}
	H = 18372392
	B = H
	C = H
b:
	f = Fn9012(m, 36)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto i
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = F
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aY
	*J(p.Add(a, u(b))) = F
	ad = b + 8
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = aH
	ae = 0
	*I(p.Add(a, u(ad))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 8))) = F
	*I(p.Add(a, v(u(f))+8)) = B
	aI = *I(p.Add(a, k[68]))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if af == ae {
		goto j
	}
	*I(p.Add(a, k[68])) = af
j:
	aJ = 0
	aK = *I(p.Add(a, k[69]))
	Fn13373(m, aK, f)
	a = m.M
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 18372396, 4)))
	*I(p.Add(a, k[70])) = aL + 1
	D = f
k:
	aM = *I(p.Add(a, v(u(c))+16))
	E = *I(p.Add(a, v(u(c))+20))
	if E == 0 {
		goto l
	}
	aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, E, i(4), 4))), base.Ui32(i(1))))
l:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 8)))
	*I(p.Add(a, v(u(D))+28)) = aM
	*I(p.Add(a, v(u(D))+32)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = aZ
	aO = Fn41951(m, c+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aQ {
		goto m
	}
	aR = *I(p.Add(a, u(b)))
	aS = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
m:
	aT = Fn41951(m, c+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.G0 = c + 32
	return
g:
	ai = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	m.T0[ak].(func(*base.Module, i))(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
a:
	return
c:
	aE = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = Fn41951(m, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
h:
	g = G
	h = 18372392
	d = g
	s = h
d:
	e = d + 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	ao = base.B2i32(t < 0)
	if t < 0 {
		goto n
	}
	K = b
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aq = base.B2i32(w < 0)
	if w < 0 {
		goto p
	}
	L = e
q:
	ar = *I(p.Add(a, v(u(e))+4))
	if w < 0 {
		goto r
	}
	l = w
s:
	as = *I(p.Add(a, v(u(b))+4))
	if t < 0 {
		goto t
	}
	n = t
u:
	if u(l) < u(n) {
		goto v
	}
	N = n
w:
	O = Fn9463(m, K, L, N)
	a = m.M
	if O != 0 {
		x = O
		goto e
	}
	if n == l {
		x = 0
		goto e
	}
	if u(n) < u(l) {
		goto x
	}
	P = 1
y:
	x = P
e:
	Q = 0
	if -1 < base.I32_extend8_s(base.B2i32(Q < x)-base.B2i32(x < Q)) {
		goto z
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if R != 0 {
		g = R
		h = d
		d = g
		s = h
		goto d
	}
	B = d
	C = d
	goto b
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ac != 0 {
		D = ac
		goto k
	}
	B = d
	C = s
	goto b
z:
	at = *I(p.Add(a, u(e)))
	y = i(*S(p.Add(a, v(u(e))+11)))
	au = base.B2i32(y < 0)
	if y < 0 {
		goto B
	}
	T = e
C:
	av = *I(p.Add(a, u(b)))
	z = i(*S(p.Add(a, v(u(b))+11)))
	aw = base.B2i32(z < 0)
	if z < 0 {
		goto D
	}
	V = b
E:
	ax = *I(p.Add(a, v(u(b))+4))
	if z < 0 {
		goto F
	}
	o = z
G:
	ay = *I(p.Add(a, v(u(e))+4))
	if y < 0 {
		goto H
	}
	q = y
I:
	if u(o) < u(q) {
		goto J
	}
	W = q
K:
	X = Fn9463(m, T, V, W)
	a = m.M
	if X != 0 {
		A = X
		goto f
	}
	if q == o {
		A = 0
		goto f
	}
	if u(q) < u(o) {
		goto L
	}
	Y = 1
M:
	A = Y
f:
	Z = 0
	if -1 < base.I32_extend8_s(base.B2i32(Z < A)-base.B2i32(A < Z)) {
		goto A
	}
	aa = d + 4
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ab != 0 {
		g = ab
		h = aa
		d = g
		s = h
		goto d
	}
	B = d
	C = aa
	goto b
n:
	K = an
	goto o
p:
	L = ap
	goto q
r:
	l = ar
	goto s
t:
	n = as
	goto u
v:
	N = l
	goto w
x:
	P = -1
	goto y
B:
	T = at
	goto C
D:
	V = av
	goto E
F:
	o = ax
	goto G
H:
	q = ay
	goto I
J:
	W = o
	goto K
L:
	Y = -1
	goto M
i:
	aA = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aB {
		goto N
	}
	aC = *I(p.Add(a, u(b)))
	aD = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto c
}
func Fn44005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, c, h, A, j, k, e, l, n, o, q, b, B, C, r i
	var s, D, E, t, f, w, g, x, F, G, H, J, y, K i
	_ = H
	z = m.G0
	d = z - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(h) <= u(c) {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = A
	y = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = y
	m.G0 = d + 32
	return
d:
	Fn44008(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *I(p.Add(a, u(l0)))
	k = (c - j) >> 2
	e = k + 1
	if 1073741824 <= u(e) {
		goto d
	}
	l = h - j
	n = l >> 1
	if u(e) < u(n) {
		goto e
	}
	o = e
f:
	if u(l) < 2147483644 {
		goto g
	}
	q = 1073741823
h:
	b = Fn44006(m, d+12, q, k, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = 0
	*I(p.Add(a, u(l1))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = C
	*I(p.Add(a, v(u(b))+8)) = s + 4
	D = *I(p.Add(a, v(u(b))+4))
	E = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	f = E - t
	w = D - f
	if f == r {
		goto i
	}
	base.MemoryCopy(m, w, t, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = w
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = x
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(b))+12)) = F
	*I(p.Add(a, u(b))) = g
	H = Fn44007(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = x
	goto c
e:
	o = n
	goto f
g:
	q = o
	goto h
a:
	return
}
func Fn44718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, d, F, G, H, K, c, L, l, N, O, n, P, Q i
	var R, S, T, W, o, g, X, e, q, Y, Z, aa, ab, ac, r, ad i
	var ae, af, ag, ah i
	var h, ai, aj, s, t, w, ak, al, x, y, z, am, an, f, ao, ap j
	var A, C, aq j
	_, _, _, _ = O, Z, ab, ad
	D = m.G0
	b = D - 64
	m.G0 = b
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6864, 1))))
	if E != 0 {
		goto c
	}
	d = Fn44729(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *J(p.Add(a, v(u(l1))+v(k[71])))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	ai = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8)))))
	if (h^ai)&9223372036854775807 == 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	aj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, H, i(0), 8)))))
	s = 9223372036854775807
	t = h & s
	if v(t) <= v(aj&s) {
		goto b
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if K != 0 {
		goto b
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = w
	*I(p.Add(a, v(u(b))+28)) = 202
	*I(p.Add(a, v(u(b))+24)) = 509051
	c = l0 + 432
	*I(p.Add(a, v(u(b))+20)) = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if L&15 != 0 {
		goto e
	}
	l = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if N == l {
		goto f
	}
e:
	O = Fn9547(m, c, 0)
	a = m.M
f:
	n = l0 + 380
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	m.T0[Q].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, n, c, 14770752, b+32, 261487, 509051, 205)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
h:
	S = *I(p.Add(a, v(u(d))+40))
	ak = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, S, i(0), 8)))))
	if (ak^h)&9223372036854775807 == 0 {
		goto d
	}
	T = *I(p.Add(a, v(u(d))+60))
	al = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, T, i(0), 8)))))
	if v(t) <= v(al&9223372036854775807) {
		goto d
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if W != 0 {
		goto d
	}
	o = 0
	g = b + 48
	X = m.G0
	e = X - 16
	m.G0 = e
	q = Fn9115(m, o, 1, e+8)
	a = m.M
	if q == o {
		goto i
	}
	Y = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+28)), 0, 4))) = q
j:
	m.G0 = e + 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	f = 10000000
	ao = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))))
	ap = base.I64_div_u_s(ao, j(100))
	A = an*f + ap + f
	C = base.I64_div_u_s(A, f)
	*J(p.Add(a, u(b))) = C
	*I(p.Add(a, v(u(b))+8)) = base.I32_wrap_i64(A-C*f) * 100
	Z = Fn9520(m, n, c, b)
	a = m.M
	goto h
c:
	m.G0 = b + 64
	return
a:
	return
b:
	if l2 == 0 {
		goto c
	}
	Fn44719(m, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
d:
	r = *I(p.Add(a, v(u(b))+20))
	if r == 0 {
		goto k
	}
	ad = Fn9550(m, r)
	a = m.M
k:
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	m.T0[af].(func(*base.Module, i, i, i, i, i))(m, l1, b+32, 261487, 509051, 215)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
g:
	aa = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = Fn12971(m, b+20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	y = 1000000000
	z = base.I64_div_u_s(x, y)
	*J(p.Add(a, u(g))) = z
	am = x - z*y
	*U(p.Add(a, v(u(g))+8)) = u(am)
	goto j
}
func Fn44897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, c, e, A, f, g, C, D, E, F, G, H, d, J, K i
	var h, k, L, N, O, P, Q, R, T, l, U, V, W, X, Y, Z i
	var aa, n, o, ab, ac, ad, ae, q, af, ag, ah, ai, aj, ak, al, r i
	var s, am, an, ao, ap, t, aq, ar, as, at, au, av, aw, ax, ay, az i
	var w, aA, aB, x, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _ = E, O, R, W, Y, ad, ah, aj, ao, as
	y = 0
	z = m.G0
	c = z - 800
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(y)
	e = 766
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+12)) = c + 32
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	g = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 76, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, f, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn11009(m, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = Fn9646(m, l0, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l1))+48))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	k = c + 12
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 76, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, h, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(c))+16))
	if Q == 0 {
		goto c
	}
	R = Fn7953(m, d, 1028868, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = Fn11009(m, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9478(m, l)
	a = m.M
	W = Fn7953(m, d, l, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = Fn7953(m, d, 1028868, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	o = c + 12
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 76, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, n, o, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = Fn11009(m, c+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9478(m, q)
	a = m.M
	ah = Fn7953(m, d, q, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn7953(m, d, 1409390, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(l1))+48))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	s = c + 12
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 76, 4)))
	ao = m.T0[an].(func(*base.Module, i, i, i) i)(m, r, s, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = Fn11009(m, c+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9478(m, t)
	a = m.M
	as = Fn7953(m, d, t, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aB = i(*B(p.Add(a, v(u(c))+28)))
	if aB != 1 {
		goto d
	}
	x = 0
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+28)) = b(x)
	aC = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aC)
	a = m.M
d:
	m.G0 = c + 800
	return
b:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if az != 1 {
		goto e
	}
	w = 0
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	aA = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aA)
	a = m.M
e:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	return
a:
	au = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < av {
		goto f
	}
	aw = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
}
func Fn44971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, c, e, N, h, A, O, P, x, j, b, y, B, Q, C i
	var R, S, k, l, n, D, T, o, E, d, q, r, s, U, g, t i
	var V, W, X, Y, Z, w, z, G, H, J, aa, ab i
	var ac f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(N), ac)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	A = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = A
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto a
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	B = Fn9012(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = B
	if C == 0 {
		k = B
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, C, R<<2)
	a = m.M
	S = *I(p.Add(a, u(l0)))
	k = S
q:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto r
	}
	base.MemoryFill(m, k, i(0), y)
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto s
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 8
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto a
	}
	d = E
	q = l
	r = o
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto u
	}
	g = s & (b + -1)
f:
	if g != r {
		goto v
	}
	w = d
	z = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = z
		goto t
	}
a:
	return
h:
	K = Fn7927(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto c
	}
b:
	return
p:
	Fn9770(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto w
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, H, aa<<2)
	a = m.M
w:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
d:
	O = Fn7927(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = O
	goto l
j:
	A = h
	goto k
m:
	j = c
	goto n
s:
	if u(n) < u(b) {
		o = n
		goto e
	}
	T = base.I32_rem_u_s(n, b)
	o = T
	goto e
u:
	if u(s) < u(b) {
		g = s
		goto f
	}
	U = base.I32_rem_u_s(s, b)
	g = U
	goto f
v:
	t = k + g<<2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if V == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		z = g
		goto g
	}
	W = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = W
	X = *I(p.Add(a, u(t)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(d))) = Y
	Z = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = d
	w = q
	z = r
	goto g
}
func Fn45142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, c, A, n, C, D, o, q, r, E, F, G, f, s, e, H i
	var K, L, N, O, g, d, P, h, Q, R, t, S, T, w, V, W i
	var X, Y, Z, aa, ab, ac, ad, k, ae, af, x, y, l, ag, ah i
	var ai, aj, ak j
	_, _, _, _ = Y, aa, ac, ag
	z = m.G0
	c = z - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l1
	*I(p.Add(a, v(u(c))+40)) = l2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+36)) = A
	n = 1
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if C != n {
		goto f
	}
	Fn45112(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = 0
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if r < E {
		f = n
		goto c
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if F != 1 {
		f = 0
		goto c
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	f = base.B2i32(G == 0)
c:
	*B(p.Add(a, v(u(c))+35)) = b(f)
	if q == 0 {
		l = r
		goto d
	}
	s = o
	e = q
g:
	H = i(*B(p.Add(a, v(u(c))+35)))
	if H != 1 {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = K
i:
	*I(p.Add(a, v(u(c))+28)) = g
	if g == 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+44)) = 0
	d = Fn9012(m, 12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c + 28
	*I(p.Add(a, v(u(d))+4)) = c + 92
	*I(p.Add(a, u(d))) = c + 35
	*I(p.Add(a, v(u(c))+24)) = 11014476
	*I(p.Add(a, v(u(c))+20)) = 18826
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = 10831568
	h = Fn9012(m, 12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	aj = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aj
	t = 8
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 4))) = S
	*I(p.Add(a, v(u(c))+12)) = h
	Fn9018(m, d, 12)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	if w == 0 {
		goto e
	}
	V = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, c+36, c+48, 32, c+44)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	if V == 0 {
		goto e
	}
	aa = Fn28279(m, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	l = 1
d:
	ag = Fn45111(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = c + 96
		return l
	}
a:
	return 0
l:
	l = 0
	goto d
h:
	L = *I(p.Add(a, v(u(c))+92))
	N = Fn26320(m, L, e+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto i
j:
	R = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 12)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
e:
	ac = Fn28279(m, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+44))
	if k == 0 {
		goto m
	}
	if 33 <= u(k) {
		goto b
	}
	ae = Fn28764(m, l3, c+48, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != 0 {
		s = x
		e = y
		goto g
	}
	goto l
k:
	X = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = Fn28279(m, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
}
func Fn45585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var F, aq, r, G, K, c, z, ar, s, L, N, as, t, O, P, at i
	var w, Q, R, au, x, S, T, av, d, U, V, W, X, Y, aw, e i
	var Z, aa, ab, ac, ad, ax, f, ae, af, ag, ah, ai, ay, g, aj, ak i
	var al, am, an, q, ao, ap, az, aA i
	var y, aB, aC, aD, A, aE, aF, aG, C, aH, aI, aJ, D, aK, aL, aM j
	var E, aN, aO, aP, k, aQ, aR, aS, aT, aU, aV, l, aW, aX, aY, aZ j
	var a0, a1, n, a2, a3, a4, a5, a6, a7, o, a8, a9, ba, bb, bc, bd j
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1060, 1))) = b(F)
	*I(p.Add(a, u(l0))) = 11017348
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1136, 4))) = l1
	y = 0
	*J(p.Add(a, v(u(l0))+28)) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 1))) = b(F)
	aq = m.G0
	r = aq - 32
	G = r + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = y
	K = r + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = y
	aB = *J(p.Add(a, v(u(r))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = aB
	aC = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = aC
	aD = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = aD
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1512, 4))) = l10
	c = 0
	*I(p.Add(a, v(u(l0))+1508)) = c
	*J(p.Add(a, v(u(l0))+1500)) = 0
	*H(p.Add(a, v(u(l0))+1496)) = h(c)
	*I(p.Add(a, v(u(l0))+1492)) = c
	*I(p.Add(a, v(u(l0))+1488)) = l9
	*I(p.Add(a, v(u(l0))+1484)) = l8
	*I(p.Add(a, v(u(l0))+1480)) = l7
	*I(p.Add(a, v(u(l0))+1476)) = l6
	*I(p.Add(a, v(u(l0))+1472)) = l5
	*I(p.Add(a, v(u(l0))+1468)) = l4
	*I(p.Add(a, v(u(l0))+1464)) = l3
	*I(p.Add(a, v(u(l0))+1460)) = l2
	*I(p.Add(a, v(u(l0))+1248)) = c
	*I(p.Add(a, v(u(l0))+1220)) = c
	*I(p.Add(a, v(u(l0))+1164)) = c
	*I(p.Add(a, u(l0))) = 11017276
	*I(p.Add(a, v(u(l0))+1192)) = c
	z = l0 + 1516
	base.MemoryFill(m, z, i(0), i(194))
	ar = m.G0
	s = ar - 32
	L = s + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = A
	N = s + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = A
	aE = *J(p.Add(a, v(u(s))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1168)), 0, 8))) = aE
	aF = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1176)), 0, 8))) = aF
	aG = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1184)), 0, 8))) = aG
	*I(p.Add(a, v(u(l0))+1164)) = 0
	as = m.G0
	t = as - 32
	O = t + 16
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = C
	P = t + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = C
	aH = *J(p.Add(a, v(u(t))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1140)), 0, 8))) = aH
	aI = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1148)), 0, 8))) = aI
	aJ = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1156)), 0, 8))) = aJ
	*I(p.Add(a, v(u(l0))+1220)) = 0
	at = m.G0
	w = at - 32
	Q = w + 16
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = D
	R = w + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = D
	aK = *J(p.Add(a, v(u(w))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1196)), 0, 8))) = aK
	aL = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1204)), 0, 8))) = aL
	aM = *J(p.Add(a, u(R)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1212)), 0, 8))) = aM
	*I(p.Add(a, v(u(l0))+1248)) = 0
	au = m.G0
	x = au - 32
	S = x + 16
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = E
	T = x + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = E
	aN = *J(p.Add(a, v(u(x))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1224)), 0, 8))) = aN
	aO = *J(p.Add(a, u(S)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1232)), 0, 8))) = aO
	aP = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1240)), 0, 8))) = aP
	*I(p.Add(a, v(u(l0))+1300)) = 0
	av = m.G0
	d = av - 48
	U = d + 8
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = k
	V = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = k
	W = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = k
	X = d + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = k
	Y = d + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = k
	aQ = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1252)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(U)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1260)), 0, 8))) = aR
	aS = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1268)), 0, 8))) = aS
	aT = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1276)), 0, 8))) = aT
	aU = *J(p.Add(a, u(X)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1284)), 0, 8))) = aU
	aV = *J(p.Add(a, u(Y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1292)), 0, 8))) = aV
	*I(p.Add(a, v(u(l0))+1352)) = 0
	aw = m.G0
	e = aw - 48
	Z = e + 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = l
	aa = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = l
	ab = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = l
	ac = e + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = l
	ad = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l
	aW = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1304)), 0, 8))) = aW
	aX = *J(p.Add(a, u(Z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1312)), 0, 8))) = aX
	aY = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1320)), 0, 8))) = aY
	aZ = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1328)), 0, 8))) = aZ
	a0 = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1336)), 0, 8))) = a0
	a1 = *J(p.Add(a, u(ad)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1344)), 0, 8))) = a1
	*I(p.Add(a, v(u(l0))+1404)) = 0
	ax = m.G0
	f = ax - 48
	ae = f + 8
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = n
	af = f + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = n
	ag = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = n
	ah = f + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = n
	ai = f + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = n
	a2 = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1356)), 0, 8))) = a2
	a3 = *J(p.Add(a, u(ae)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1364)), 0, 8))) = a3
	a4 = *J(p.Add(a, u(af)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1372)), 0, 8))) = a4
	a5 = *J(p.Add(a, u(ag)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1380)), 0, 8))) = a5
	a6 = *J(p.Add(a, u(ah)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1388)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(ai)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1396)), 0, 8))) = a7
	*I(p.Add(a, v(u(l0))+1456)) = 0
	ay = m.G0
	g = ay - 48
	aj = g + 8
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = o
	ak = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = o
	al = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = o
	am = g + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = o
	an = g + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = o
	a8 = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1408)), 0, 8))) = a8
	a9 = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1416)), 0, 8))) = a9
	ba = *J(p.Add(a, u(ak)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1424)), 0, 8))) = ba
	bb = *J(p.Add(a, u(al)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1432)), 0, 8))) = bb
	bc = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1440)), 0, 8))) = bc
	bd = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1448)), 0, 8))) = bd
	if l11 == 0 {
		goto a
	}
	q = 0
b:
	ao = z + q
	if q == 192 {
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(ap)
	if ap != 0 {
		q = q + 1
		goto b
	}
d:
	return l0
a:
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aA)
	goto d
c:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(az)
	return l0
}
func Fn45792(m *base.Module, l0 int32) int32 {
	var S u
	a := m.M
	var T, f, V, W, F, h, g, X, G, n, H, o, Y, Z, aa, ab i
	var c, ac, ad, q, K, ae, r, L, d, N, s, af, ag, ah, O, e i
	var ai, t, w, aj, ak, x, P, l, Q, y, R, z, al, A, C, am i
	var D, E, an, ao, ap, aq, ar, as, at, au i
	var av j
	_, _, _, _ = Z, an, aq, at
	T = m.G0
	f = T - 16
	m.G0 = f
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if V != 0 {
		goto a
	}
	W = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(W)
	h = F + 4
i:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	G = 0
	n = g & 2147483647
	if n == 1 {
		goto j
	}
	H = g + -1
k:
	if n == 2147483647 {
		goto l
	}
	o = H
m:
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(g), base.Ui32(o)))
	if g != Y {
		goto i
	}
	if o != 0 {
		goto d
	}
	if X != 0 {
		goto n
	}
	if -1 < g {
		goto d
	}
n:
	Z = Fn9368(m, h, n)
	a = m.M
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if ab == 0 {
		goto a
	}
	c = Fn9626(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 0
	K = Fn64572(m, ad, 65536, q, q)
	a = m.M
	if K == q {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 3
o:
	ae = *I(p.Add(a, u(c)))
	r = 0
	L = Fn64572(m, ae, 2, r, r)
	a = m.M
	if L == r {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 11029
p:
	d = 35
q:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[72]))), 0, 1))))
	if N == 47 {
		goto e
	}
	if N == 92 {
		goto e
	}
	d = d + -1
	goto q
a:
	m.G0 = f + 16
	return l0
r:
	at = Fn9629(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	goto a
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = G
	goto k
l:
	o = G
	goto m
e:
	s = 0
	if (d+-3)&-5 != 17 {
		e = s
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[73]))), 0, 1))))
	if af != 112 {
		e = s
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[74]))), 0, 1))))
	if ag != 108 {
		e = s
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[75]))), 0, 1))))
	if ah == 95 {
		goto s
	}
	O = 0
t:
	e = O
c:
	if e == 0 {
		goto g
	}
	ai = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, ai, 512, t, t)
	a = m.M
	if w == t {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	aj = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aj
g:
	ak = *I(p.Add(a, u(c)))
	x = 0
	P = Fn64572(m, ak, 128, x, x)
	a = m.M
	if P == x {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 574
u:
	l = 31
v:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[75]))), 0, 1))))
	if Q == 47 {
		goto h
	}
	if Q == 92 {
		goto h
	}
	y = -1
	R = l + y
	if R != y {
		l = R
		goto v
	}
	z = y
w:
	al = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, al, 64, A, A)
	a = m.M
	if C == A {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 30 - z
	*I(p.Add(a, u(C))) = z + 519067
x:
	am = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, am, 256, D, D)
	a = m.M
	if E == D {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 10
	*I(p.Add(a, u(E))) = 1466707
y:
	an = Fn9627(m, c, 11029, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto z
	}
	goto r
s:
	O = 305676
	goto t
z:
	ap = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aq = Fn9629(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
h:
	z = l
	goto w
f:
	return 0
}
func Fn46364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, g, r, e, s, f, t, w, x, y, z, A, C, D, E i
	var F, G, K, L, k, l, N, O, P, Q, R, T, U, V, W, n i
	var X, Y i
	var Z, aa, o, d, ab j
	_, _, _ = O, V, X
	q = m.G0
	c = q - 784
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4))) = g
	base.MemoryFill(m, c+736, i(0), i(40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 776, 4))) = r
	*I(p.Add(a, v(u(g))+184)) = c + 732
	*I(p.Add(a, v(u(c))+728)) = 0
	e = Fn11138(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn11138(m, c+520, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn46958(m, g, e, f, c+728)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(f)))
	Fn9058(m, G)
	a = m.M
e:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto f
	}
	L = *I(p.Add(a, u(e)))
	Fn9058(m, L)
	a = m.M
f:
	if w != 0 {
		n = 1
		goto g
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 1))) = b(k)
	*I(p.Add(a, v(u(c))+592)) = k
	o = 0
	*J(p.Add(a, v(u(c))+584)) = o
	*J(p.Add(a, v(u(c))+520)) = o
	base.MemoryFill(m, c+532, i(0), i(49))
	base.MemoryFill(m, c+600, i(0), i(60))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+672)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+680)), 0, 8))) = d
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+688)), 0, 2))) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+700)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+712)) = d
	*I(p.Add(a, v(u(c))+660)) = c + 656
	*J(p.Add(a, v(u(c))+664)) = d
	*J(p.Add(a, v(u(c))+692)) = d
	N = 1
	*B(p.Add(a, v(u(c))+720)) = b(N)
	O = Fn26991(m, c, 512, l1, l2, 9359917, l, c+783)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(c))+728))
	R = Fn14755(m, l0, c, l1, l2, c+520, 1, 0, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = base.B2i32(R != 0)
g:
	X = Fn46843(m, c+732)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.G0 = c + 784
	return n
a:
	U = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn46843(m, c+732)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
c:
	return 0
b:
	C = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, u(e)))
	Fn9058(m, E)
	a = m.M
h:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
d:
	y = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, u(f)))
	Fn9058(m, A)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
}
func Fn47918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, J, b, K, L, N, O, P, Q, c, R, T, U, V, w, W i
	var X, x, Y, g, Z, aa, y, ab, ac, z, ad, q, A, h, B, ae i
	var C, e, D, af, E, ag, ah, ai, k, f, aj, ak, al, am, l, F i
	var an, ao, ap, r, aq, ar, as, G, at, au, H, av, aw, ax, s, ay i
	var az, aA, d, t, aB, aC, n i
	var aD, aE j
	_, _, _ = K, aw, aB
	o = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = o
	if l3 != 0 {
		goto j
	}
	K = Fn47844(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l4)))
	if N != 0 {
		n = o
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 4 <= O {
		goto f
	}
	n = o
e:
	m.G0 = b + 64
	return n
f:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn48681(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = Fn47146(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		t = 1
		goto g
	}
	w = Fn48531(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = -60
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+x)), 0, 4)))
	g = w + Y + 312
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+x)), 0, 4)))
	y = g + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	z = m.T0[ac].(func(*base.Module, i) i)(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	q = c + 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if A == 0 {
		goto h
	}
	h = A
	B = q
k:
	ae = Fn25398(m, h+16, z)
	a = m.M
	C = base.I32_extend8_s(ae)
	if C < 0 {
		goto l
	}
	e = h
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		h = D
		B = e
		goto k
	}
	if e == q {
		goto h
	}
	af = Fn25398(m, z, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(af) {
		E = e
		goto n
	}
h:
	E = q
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	ah = Fn47999(m, ag, l1, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(b))+12))
	if ah != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if k == f {
		d = f
		goto d
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 56, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, g, c, k, b+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al != 0 {
		goto i
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	F = Fn8999(m, l, 10282852, 11027240, -1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = F
	if F != 0 {
		d = f
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	r = m.T0[ap].(func(*base.Module, i) i)(m, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if as < 0 {
		goto o
	}
	G = r
p:
	*I(p.Add(a, u(b))) = G
	Fn52178(m, 3506, 0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+8))
	if s == 0 {
		goto i
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	m.T0[az].(func(*base.Module, i))(m, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	d = 1
d:
	if k == 0 {
		t = d
		goto g
	}
	Fn9018(m, k, 4)
	a = m.M
	t = d
g:
	aB = Fn46829(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = t
	goto e
j:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if Q < 4 {
		n = P
		goto e
	}
	goto f
a:
	return 0
b:
	av = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn46829(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
l:
	e = B
	goto m
c:
	au = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if H == 0 {
		goto q
	}
	Fn9018(m, H, 4)
	a = m.M
q:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
o:
	G = ar
	goto p
}
func Fn47921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, J, b, K, L, N, O, P, Q, c, R, T, U, V, w, W i
	var X, x, Y, g, Z, aa, y, ab, ac, z, ad, q, A, h, B, ae i
	var C, e, D, af, E, ag, ah, ai, k, f, aj, ak, al, am, l, F i
	var an, ao, ap, r, aq, ar, as, G, at, au, H, av, aw, ax, s, ay i
	var az, aA, d, t, aB, aC, n i
	var aD, aE j
	_, _, _ = K, aw, aB
	o = 0
	J = m.G0
	b = J - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = o
	if l3 != 0 {
		goto j
	}
	K = Fn47844(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l4)))
	if N != 0 {
		n = o
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 4 <= O {
		goto f
	}
	n = o
e:
	m.G0 = b + 64
	return n
f:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn48603(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = Fn47146(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		t = 1
		goto g
	}
	w = Fn48455(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = -60
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+x)), 0, 4)))
	g = w + Y + 312
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+x)), 0, 4)))
	y = g + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	z = m.T0[ac].(func(*base.Module, i) i)(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	q = c + 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if A == 0 {
		goto h
	}
	h = A
	B = q
k:
	ae = Fn25398(m, h+16, z)
	a = m.M
	C = base.I32_extend8_s(ae)
	if C < 0 {
		goto l
	}
	e = h
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		h = D
		B = e
		goto k
	}
	if e == q {
		goto h
	}
	af = Fn25398(m, z, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(af) {
		E = e
		goto n
	}
h:
	E = q
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	ah = Fn47999(m, ag, l1, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(b))+12))
	if ah != 0 {
		d = 1
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(b))+8)) = f
	if k == f {
		d = f
		goto d
	}
	aj = *I(p.Add(a, u(g)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 56, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, g, c, k, b+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al != 0 {
		goto i
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		d = f
		goto d
	}
	F = Fn8999(m, l, 10282852, 11027140, -1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = F
	if F != 0 {
		d = f
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	r = m.T0[ap].(func(*base.Module, i) i)(m, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if as < 0 {
		goto o
	}
	G = r
p:
	*I(p.Add(a, u(b))) = G
	Fn52178(m, 3506, 0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+8))
	if s == 0 {
		goto i
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	m.T0[az].(func(*base.Module, i))(m, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	d = 1
d:
	if k == 0 {
		t = d
		goto g
	}
	Fn9018(m, k, 4)
	a = m.M
	t = d
g:
	aB = Fn46829(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	n = t
	goto e
j:
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if Q < 4 {
		n = P
		goto e
	}
	goto f
a:
	return 0
b:
	av = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn46829(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
l:
	e = B
	goto m
c:
	au = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if H == 0 {
		goto q
	}
	Fn9018(m, H, 4)
	a = m.M
q:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
o:
	G = ar
	goto p
}
func Fn49444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, b, q, e, r, s, t, w, f, x, y, z, A, B, C i
	var D, E, F, g, G, H, h, K, L, N, O, P, Q, R, T, U i
	var V, d, W, k, X, l, Y, Z, aa, ab, ac, ad, n, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au j
	_, _, _, _, _, _ = W, aa, ac, ag, an, ap
	o = m.G0
	c = o - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = b + 8
	r = Fn9639(m, e, 1509442, 30)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, r, 1547684, 21)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 60, 4)))
	ar = m.T0[y].(func(*base.Module, i) j)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn8127(m, t, ar)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9639(m, A, 1536637, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9639(m, C, 1547835, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-48)), 0, 4)))
	h = g + H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	as = m.T0[L].(func(*base.Module, i) j)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn8127(m, E, as)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9639(m, O, 1536637, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn9639(m, Q, 1544617, 26)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	W = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	k = l0 + 20
d:
	X = *I(p.Add(a, v(u(l0))+24))
	if d < 0 {
		goto e
	}
	l = d
f:
	Y = Fn9639(m, T, k, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9639(m, Y, 1536772, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9639(m, e, 10484, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 12
	Fn23159(m, c+n, b+n, c+175)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < ai {
		goto g
	}
	aj = *I(p.Add(a, u(l1)))
	Fn9058(m, aj)
	a = m.M
g:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = au
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	al = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < al {
		goto h
	}
	am = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, am)
	a = m.M
h:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	an = Fn8423(m, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn8075(m, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	af = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = Fn23160(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
b:
	return
c:
	k = V
	goto d
e:
	l = X
	goto f
}
func Fn49852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, q, r, s, t, w, x, y, z, A, B, C, D, E i
	var F, G, H, K, L, N, O, e, f, b, g, P, Q, R, h, d i
	var S, k, l, T, V, W, X, Y, Z, aa i
	var ab, ac, ad j
	_, _, _, _, _, _ = o, K, N, S, V, Z
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn46689(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn48764(m, l2, l0+16, 406314, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn49029(m, l2, l0+36, 296120, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn49029(m, l2, l0+37, 468594, 12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn48765(m, l2, l0+40, 265285, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn48764(m, l2, l0+44, 81146, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn48767(m, l2, l0+56, 125390, 7)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn48767(m, l2, l0+88, 537621, 15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ab = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ab
	Fn48766(m, l2, c+8, 392301, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ac = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))))
	*J(p.Add(a, v(u(c))+8)) = ac
	Fn48766(m, l2, c+8, 301455, 9)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn49029(m, l2, l0+128, 87487, 21)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn49029(m, l2, l0+129, 413237, 10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn48764(m, l2, l0+132, 396023, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn48764(m, l2, l0+144, 373102, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn48764(m, l2, l0+156, 373007, 26)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn46690(m, l2, 5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn46691(m, l2, 110997, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn48769(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if e == f {
		goto b
	}
	b = e
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 64, 4)))
	m.T0[Q].(func(*base.Module, i, i, i))(m, g+4, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = b + 4
	d = *I(p.Add(a, v(u(l0))+176))
	S = base.B2i32(b == d)
	if b == d {
		goto d
	}
	k = h
e:
	if b == d {
		goto f
	}
	l = h
g:
	if l != f {
		b = k
		goto c
	}
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = T + -8
	V = Fn48770(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	Fn49853(m, l1, l2, ad, 358378, 14)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = Y + -8
	Z = Fn48911(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
d:
	k = b
	goto e
f:
	l = d
	goto g
}
func Fn51178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, c, e, d, ag, N, k, ah, O, l, P, ai, aj, Q, ak, f i
	var al, R, T, am, n, an, g, h, o, q, ao, U, ap, r, aq, ar i
	var V, as, s, at, au, av, t, w, W, aw, X, x, ax, ay, az, y i
	var Y, aA, aB, z, A, Z, aC, aa, C, aD, aE, aF, D, aG, aH, aI i
	var aJ, E, F, ab, aK, ac, G, aL, aM, aN, H, ad, aO, aP, aQ, aR i
	var ae, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, K i
	var L, a2 j
	_, _, _, _, _, _ = al, aS, aV, aW, aX, aY
	af = m.G0
	c = af - 96
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	N = c + 12
	*I(p.Add(a, v(u(c))+16)) = N
j:
	k = 11089750
	ah = Fn51155(m, l4, N, l2, k, k, k)
	a = m.M
	if ah != 0 {
		goto j
	}
	O = 12
	l = d + O
	P = c + O
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if aj < 0 {
		goto k
	}
	Q = l
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	al = base.B2i32(f < 0)
	if f < 0 {
		goto m
	}
	R = d
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	am = *I(p.Add(a, v(u(d))+4))
	if f < 0 {
		goto o
	}
	n = f
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = n
	h = T
	o = Q
	q = R
q:
	if g == 0 {
		goto r
	}
	if h == an {
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ao == U {
		goto s
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ap != U {
		goto c
	}
s:
	r = 1
	g = g + -1
	h = h + r
	o = o + r
	q = q + r
	goto q
d:
	m.G0 = c + 96
	return K
a:
	K = 0
	goto d
t:
	if base.B2i32(g == 0) == 0 {
		goto a
	}
	aq = Fn51179(m, c+16, d+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if as == 0 {
		goto a
	}
u:
	s = 11089750
	at = Fn51155(m, l4, c+12, l2, s, s, s)
	a = m.M
	if at != 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	au = Fn51157(m, V+16, c+12, l2, c+32, c+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		goto a
	}
	t = c + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn51151(m, w, W, aw)
	a = m.M
	X = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if x == ax {
		y = X
		goto f
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ay != az {
		y = X
		goto f
	}
	*I(p.Add(a, u(w))) = x + 1
	y = 0
f:
	if y != 0 {
		goto a
	}
	Y = 16
	aA = Fn51181(m, c+Y, d+36, e+Y)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto a
	}
	z = c + 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Fn51151(m, A, Z, aC)
	a = m.M
	aa = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if C == aD {
		D = aa
		goto g
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aE != aF {
		D = aa
		goto g
	}
	*I(p.Add(a, u(A))) = C + 1
	D = 0
g:
	if D != 0 {
		goto a
	}
	aG = Fn51181(m, c+16, d+44, e+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto a
	}
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = L
	aI = 0
	*B(p.Add(a, v(u(c))+32)) = b(aI)
	aJ = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l4
	*I(p.Add(a, v(u(c))+72)) = l3
	*I(p.Add(a, v(u(c))+68)) = l2
	*I(p.Add(a, v(u(c))+64)) = c + 60
	E = c + 64
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	Fn51151(m, F, ab, aK)
	a = m.M
	ac = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if G == aL {
		H = ac
		goto h
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aM != aN {
		H = ac
		goto h
	}
	*I(p.Add(a, u(F))) = G + 1
	H = 0
h:
	if H != 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	if aO == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = c + 32
	aP = Fn51175(m, ad+16, c+60, l2, c+84, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	if aP == 0 {
		goto e
	}
	aR = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+12)) = aR
	ae = 32
	aS = Fn51176(m, e+ae, c+ae)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto i
	}
e:
	aX = Fn7946(m, c+48)
	a = m.M
	aY = Fn7946(m, c+36)
	a = m.M
	aZ = Fn51179(m, c+16, d+60)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		K = 0
		goto d
	}
	a1 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = a1
	K = 1
	goto d
k:
	Q = ai
	goto l
m:
	R = ak
	goto n
o:
	n = am
	goto p
c:
	goto t
r:
	*I(p.Add(a, u(P))) = T + n
	goto c
b:
	return 0
i:
	aU = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn7946(m, c+48)
	a = m.M
	aW = Fn7946(m, c+36)
	a = m.M
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
}
func Fn52545(m *base.Module, l0 int32) int32 {
	a := m.M
	var ap, b, x, L, N, o, O, aq, P, g, Q, ar, as, d, R, at i
	var c, au, T, y, z, av, A, U, W, aw, ax, ay, az, X, q, r i
	var Y, B, aA, h, Z, aa, aB, f, aC, ab, C, D, aD, E, ac, ad i
	var aE, aF, aG, aH, ae, aI, af, F, ag, ah, s, ai, aJ, aj, l, ak i
	var aK, aL, e, aM, aN, aO, al, G, H, aP, J, am, n, aQ, aR, aS i
	var aT, aU, an, t, aV, aW, K, aX, ao, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, w i
	var ba, bb, bc j
	_, _, _, _, _ = au, aA, aC, aO, a4
	ap = m.G0
	b = ap - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	x = 18402920
	L = *I(p.Add(a, base.MemoryEA(m, 18402916, 4, 4)))
	if L == 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	o = L
	O = x
g:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	P = Fn9471(m, aq, N)
	a = m.M
	if P < 0 {
		goto h
	}
	g = o
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(P)>>29)&4)), 0, 4)))
	if Q != 0 {
		o = Q
		O = g
		goto g
	}
	if g == x {
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	as = Fn9471(m, N, ar)
	a = m.M
	if -1 < as {
		d = g
		goto j
	}
d:
	d = x
j:
	R = 1
	if d == 18402920 {
		w = R
		goto c
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	ba = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, at, i(8), 8)))))
	if ba != 0 {
		w = R
		goto c
	}
	c = *I(p.Add(a, v(u(d))+20))
	au = 18402916
	T = *I(p.Add(a, v(u(d))+4))
	if T != 0 {
		goto k
	}
	y = d
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y != av {
		y = z
		goto l
	}
	W = z
m:
	aw = *I(p.Add(a, k[76]))
	if aw != d {
		goto n
	}
	*I(p.Add(a, k[76])) = W
n:
	ax = *I(p.Add(a, base.MemoryEA(m, 18402916, 8, 4)))
	*I(p.Add(a, k[77])) = ax + -1
	ay = *I(p.Add(a, k[78]))
	Fn15374(m, ay, d)
	a = m.M
	Fn9018(m, d, 24)
	a = m.M
	az = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if X == az {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	r = X
	Y = 18402932
o:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	aA = base.B2i32(u(B) < u(q))
	if u(B) < u(q) {
		goto p
	}
	h = r
q:
	if u(B) < u(q) {
		goto r
	}
	Z = 0
s:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r+Z)), 0, 4)))
	if aa != 0 {
		r = aa
		Y = h
		goto o
	}
	if h == 18402932 {
		goto e
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if u(aB) <= u(q) {
		f = h
		goto t
	}
e:
	f = 18402932
t:
	aC = 18402928
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ab != 0 {
		goto u
	}
	C = f
v:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != aD {
		C = D
		goto v
	}
	ad = D
w:
	aE = *I(p.Add(a, base.MemoryEA(m, 18402928, 0, 4)))
	if aE != f {
		goto x
	}
	*I(p.Add(a, k[79])) = ad
x:
	aF = *I(p.Add(a, base.MemoryEA(m, 18402928, 8, 4)))
	*I(p.Add(a, k[80])) = aF + -1
	aG = *I(p.Add(a, k[81]))
	Fn15374(m, aG, f)
	a = m.M
	Fn9018(m, f, 24)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ae = c + 40
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if aI < 0 {
		goto y
	}
	af = ae
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = af
	F = 18402920
	ag = *I(p.Add(a, k[78]))
	if ag == 0 {
		goto f
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	s = ag
	ai = F
A:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aj = Fn9471(m, aJ, ah)
	a = m.M
	if aj < 0 {
		goto B
	}
	l = s
C:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(aj)>>29)&4)), 0, 4)))
	if ak != 0 {
		s = ak
		ai = l
		goto A
	}
	if l == F {
		goto f
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aL = Fn9471(m, ah, aK)
	a = m.M
	if -1 < aL {
		e = l
		goto D
	}
f:
	e = F
D:
	aM = base.B2i32(e == 18402920)
	if e == 18402920 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if aN != c {
		goto a
	}
	aO = 18402916
	al = *I(p.Add(a, v(u(e))+4))
	if al != 0 {
		goto E
	}
	G = e
F:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aP {
		G = H
		goto F
	}
	n = H
G:
	aQ = *I(p.Add(a, k[76]))
	if aQ != e {
		goto H
	}
	*I(p.Add(a, k[76])) = n
H:
	aR = *I(p.Add(a, k[77]))
	*I(p.Add(a, k[77])) = aR + -1
	aS = *I(p.Add(a, k[78]))
	Fn15374(m, aS, e)
	a = m.M
	Fn9018(m, e, 24)
	a = m.M
	if n == 18402920 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+40))
	aU = i(*S(p.Add(a, v(u(c))+51)))
	if aU < 0 {
		goto I
	}
	an = ae
J:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 51, 1))))
	if aW < 0 {
		goto K
	}
	K = t + 40
L:
	aX = Fn9471(m, an, K)
	a = m.M
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = K
	ao = b + 12
	Fn52547(m, b+24, 18402916, n, ao, ao, b+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto M
	}
a:
	a7 = *I(p.Add(a, u(c)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	m.T0[a8].(func(*base.Module, i))(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	w = aM
c:
	m.G0 = b + 32
	return w
M:
	aZ = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto N
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	m.T0[a1].(func(*base.Module, i))(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
N:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	a3 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	if a3 == 0 {
		goto O
	}
	m.ExcPending = 1
b:
	return 0
h:
	g = O
	goto i
k:
	A = T
P:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if U != 0 {
		A = U
		goto P
	}
	W = A
	goto m
p:
	h = Y
	goto q
r:
	Z = 4
	goto s
u:
	E = ab
Q:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ac != 0 {
		E = ac
		goto Q
	}
	ad = E
	goto w
y:
	af = aH
	goto z
B:
	l = ai
	goto C
E:
	J = al
R:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if am != 0 {
		J = am
		goto R
	}
	n = J
	goto G
I:
	an = aT
	goto J
K:
	K = aV
	goto L
O:
	m.G0 = b
	a4 = Fn9042(m, i(bc))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	w = 1
	goto c
}
func Fn53372(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, V, b, W, A, C, X, g, Y, Z, c, aa, f, ab, ac, D i
	var d, E, o, ad, F, ae, q, G, af, ag, ah, ai, aj, ak, H, e i
	var al, am, an, ao, ap, J, K, h, aq, l, L, ar, as, at, N, r i
	var s, t, O, P, Q, R, T, w, U, au, av, aw, x, n, ax, ay i
	var y i
	var az j
	_ = aa
	z = 0
	V = m.G0
	b = V - 32
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if A < z {
		goto g
	}
	C = A
h:
	if C == 0 {
		y = z
		goto b
	}
	Fn53373(m, b+16, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	g = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	aa = base.B2i32(c < g)
	if c < g {
		goto i
	}
	f = c
j:
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14853732, 4)))
	ac = Fn9478(m, ab)
	a = m.M
	if u(f) <= u(ac) {
		x = c
		n = g
		goto d
	}
	if c < g {
		goto k
	}
	D = b + 16
l:
	d = D + f
	E = d + -4
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ad = base.B2i32(o == 95)
	if o == 95 {
		goto m
	}
	F = 7
n:
	if f != F {
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d-ad+-7)), 0, 1))))
	if ae != 117 {
		goto a
	}
	if o == 95 {
		goto o
	}
	q = 0
p:
	G = d + q
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-6)), 0, 1))))
	if af != 110 {
		goto a
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+-5)), 0, 1))))
	if ag != 100 {
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+q)), 0, 1))))
	if ah != 111 {
		goto a
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-3)), 0, 1))))
	if 9 < u(ai+-48) {
		goto a
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 1))))
	if 9 < u(aj+-48) {
		goto a
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	if u(ak+-48) < 10 {
		x = c
		n = 1
		goto d
	}
a:
	H = 4
	e = Fn7955(m, b+H, b+16, f+-4, H, b+31)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto q
	}
	J = 0
	K = *I(p.Add(a, k[82]))
	h = Fn9478(m, K)
	a = m.M
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if l < J {
		goto r
	}
	L = l
s:
	if h != L {
		U = J
		goto e
	}
	if h != -1 {
		goto t
	}
	Fn15192(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 32
	return y
g:
	C = W
	goto h
c:
	return 0
d:
	if -1 < base.I32_extend8_s(x) {
		y = n
		goto b
	}
	ax = *I(p.Add(a, v(u(b))+16))
	ay = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
	y = n
	goto b
i:
	f = Z
	goto j
k:
	D = Y
	goto l
m:
	F = 8
	goto n
o:
	q = -1
	goto p
q:
	am = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < an {
		goto v
	}
	ao = *I(p.Add(a, v(u(b))+16))
	ap = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto c
e:
	if -1 < l {
		goto w
	}
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
w:
	aw = i(*B(p.Add(a, v(u(b))+27)))
	x = aw
	n = U
	goto d
r:
	L = aq
	goto s
t:
	at = *I(p.Add(a, u(e)))
	if l < 0 {
		goto x
	}
	N = e
y:
	r = 0
	if h == r {
		w = r
		goto f
	}
	s = N
	t = K
	O = h
z:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if P != Q {
		goto A
	}
	R = 1
	T = O + -1
	if T != 0 {
		s = s + R
		t = t + R
		O = T
		goto z
	}
	w = r
f:
	U = base.B2i32(w == 0)
	goto e
u:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	N = at
	goto y
A:
	w = P - Q
	goto f
}
func Fn53434(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, g, B, e, C, h, k, q, r, D, s, t, w, x, l i
	var y, z, E, f, F, G, c, H, n, J, K, L, N, O, P, Q i
	var R, T, U, V, d, W, o, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag i
	var ah, ai j
	_, _ = U, af
	A = m.G0
	b = A - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = B + l0&3<<2 + 256
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	z = Fn53431(m, y, l0, b+24, b+28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if z != 10 {
		goto d
	}
	f = *I(p.Add(a, v(u(b))+28))
	if f == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(b))+24))
	Fn53435(m, y, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn9646(m, b+12, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = Fn53436(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Q {
		goto g
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	U = Fn57601(m, n, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9058(m, n)
	a = m.M
h:
	d = Fn9646(m, b+12, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = Fn53437(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto i
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto j
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	af = Fn57601(m, o, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn9058(m, o)
	a = m.M
k:
	Fn9058(m, f)
	a = m.M
d:
	m.G0 = b + 32
	return z
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if e == 0 {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		l = C + l0&63<<2
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	k = *I(p.Add(a, u(e)))
	if h != k {
		goto l
	}
	s = 0
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = 2
	if s != 0 {
		goto n
	}
	x = t + l0&63<<(uint(w)%32)
o:
	l = x
	goto b
l:
	q = Fn9494(m, k, l0, (h-k)>>2)
	a = m.M
	if q != 0 {
		goto p
	}
	r = h
q:
	D = *I(p.Add(a, v(u(e))+4))
	s = base.B2i32(r != D)
	goto m
p:
	r = q
	goto q
n:
	x = t + l0&3<<(uint(w)%32) + 256
	goto o
a:
	return 0
e:
	Fn58989(m, 206206, 512239, 4359)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto r
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
i:
	Y = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto s
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn53483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, d, w, V, B, W, q, X, x, y, C, D, Y, E, F, G i
	var H, J, z, Z, aa, r, K, e, b, f, L, ab, s, ac, N, O i
	var l, n, ad, A, ae, P, c, af, g, h, Q, t, ag, o, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, R i
	var ay, S, az, aA, aB, aC, aD, aE, aF i
	var aG j
	_, _, _, _, _, _, _, _ = ah, aj, al, ao, aq, at, aw, aE
	T = m.G0
	d = T - 160
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(V+l0&3<<2)), 256, 4)))
	Fn53366(m, B, 7383)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = B
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0
	K = r + 4
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if b == e {
		c = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	L = base.I32_popcnt(b)
	if 1 < u(L) {
		goto j
	}
	s = (b + -1) & f
d:
	ac = *I(p.Add(a, u(K)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ac+s<<2)), 0, 4)))
	if N == 0 {
		c = e
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		c = e
		goto b
	}
	l = O
k:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if f == n {
		goto l
	}
	if 1 < u(L) {
		goto m
	}
	A = n & (b + -1)
e:
	if A != s {
		c = e
		goto b
	}
n:
	P = *I(p.Add(a, u(l)))
	if P != 0 {
		l = P
		goto k
	}
	c = e
b:
	if c != 0 {
		goto o
	}
	g = 0
	h = r
f:
	if l1 == -1 {
		goto p
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	if u(l1) <= u(Q) {
		S = Q
		goto g
	}
	t = Fn52838(m, d+8, 1, 11825)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150416
	o = t + 4
	ah = Fn9639(m, o, 1521674, 21)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = Fn8123(m, o, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = Fn9639(m, o, 1509996, 47)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(g))+116))
	ao = Fn8119(m, o, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = Fn9639(m, o, 110195, 22)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	aw = Fn59015(m, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(g))+116))
	if u(l1) <= u(R) {
		S = R
		goto g
	}
	Fn58989(m, 461511, 512239, 7394)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if q != 0 {
		goto q
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	J = X + l0&63<<2
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn53366(m, z, 7383)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l0 != 0 {
		r = z
		goto i
	}
	aa = *I(p.Add(a, k[83]))
	g = aa
	h = z
	goto f
a:
	return
q:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	y = *I(p.Add(a, u(q)))
	if x != y {
		goto s
	}
	E = 0
t:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	G = 2
	if E != 0 {
		goto u
	}
	H = F + l0&63<<(uint(G)%32)
v:
	J = H
	goto r
s:
	C = Fn9494(m, y, l0, (x-y)>>2)
	a = m.M
	if C != 0 {
		goto w
	}
	D = x
x:
	Y = *I(p.Add(a, v(u(q))+4))
	E = base.B2i32(D != Y)
	goto t
w:
	D = C
	goto x
u:
	H = F + l0&3<<(uint(G)%32) + 256
	goto v
o:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = af
	h = r
	goto f
j:
	if u(f) < u(b) {
		s = f
		goto d
	}
	ab = base.I32_rem_u_s(f, b)
	s = ab
	goto d
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ae != f {
		goto n
	}
	c = l
	goto b
m:
	if u(n) < u(b) {
		A = n
		goto e
	}
	ad = base.I32_rem_u_s(n, b)
	A = ad
	goto e
g:
	*I(p.Add(a, v(u(g))+116)) = S - l1
	az = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(88), 4))), u(az))
	aA = base.AtomicLoad32_8u(m, h, i(116))
	if aA != 1 {
		goto y
	}
	aB = 0
	base.AtomicStore32_8(m, h, i(116), aB)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	Fn57688(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[84])) = aF + 1
y:
	m.G0 = d + 160
	return
p:
	Fn58989(m, 1465472, 512239, 7387)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	at = Fn59015(m, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
}
func Fn53917(m *base.Module, l0 int32, l1 int32) int32 {
	var z u
	a := m.M
	var A, C, c, o, l, q, D, E, r, b, f, s, t, F, G, H i
	var J, K, L, w, n, N, O, x, g, P, Q, R, S, T, W, X i
	var Y, Z, aa, h, ab, ac, ad, ae, af, ag, ah, ai, d, y, e, aj i
	var ak, al i
	var am j
	_, _ = W, ag
	if l1 == 0 {
		goto f
	}
	if 101 <= u(l1) {
		goto g
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(96), 4)))))
	if u(c) < u(l0) {
		e = A
		goto b
	}
	o = base.I32_div_u_s(c*l1, i(100))
	if u(c) < u(o) {
		goto h
	}
	l = 0
	if u(c) <= u(l0) {
		e = l
		goto b
	}
	q = c - o
	if u(c) <= u(q) {
		e = l
		goto b
	}
	D = 0
	E = *I(p.Add(a, k[85]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 92, 4)))
	if r == D {
		e = l
		goto b
	}
	b = r
	f = 0
	s = c
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	Fn52872(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(b))+62)))
	if G&16 == 0 {
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	if H != 0 {
		goto k
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4)))
	if J != 0 {
		goto l
	}
	am = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(336), 8)))))
	if am != 0 {
		goto c
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(328), 4)))))
	if K != 0 {
		goto c
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(352), 4)))))
	if L != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+100))
	if w == 0 {
		goto e
	}
	n = w
m:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 352, 4)))
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4)))))
	if O != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(n))+348))
	if x == 0 {
		goto e
	}
	n = x
	goto m
f:
	Fn58989(m, 1083606, 505635, 1326)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1081090, 505635, 1327)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 328621, 505635, 1341)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return e
n:
	e = d
	goto b
a:
	return 0
d:
	if t == 0 {
		e = d
		goto b
	}
	y = s + -1
	if u(y) <= u(q) {
		e = d
		goto b
	}
	if u(l0) < u(c-d) {
		b = t
		f = d
		s = y
		goto i
	}
	goto n
e:
	h = *I(p.Add(a, u(b)))
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(ab))
	ac = base.AtomicLoad32_8u(m, h, i(28))
	if ac != 1 {
		goto o
	}
	ad = 0
	base.AtomicStore32_8(m, h, i(28), ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[84])) = ah + 1
o:
	Fn53918(m, b, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = f + 1
	goto d
l:
	Fn58989(m, 1464247, 505635, 1272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1464220, 505635, 1271)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 468022, 505635, 1270)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *I(p.Add(a, u(b)))
	P = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(P))
	Q = base.AtomicLoad32_8u(m, g, i(28))
	if Q != 1 {
		d = f
		goto d
	}
	R = 0
	base.AtomicStore32_8(m, g, i(28), R)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[84])) = X + 1
	d = f
	goto d
}
func Fn54431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, O, P, o, q, e, Q, r, h, R, S, T, s, V, l i
	var t, g, w, W, X, f, Y, Z, aa, ab, ac, ad, ae, af, ag, x i
	var ah, ai, aj, y, ak, z, al, am, A, an, ao, ap, aq, C, E, F i
	var G, ar, n, H, as i
	var K, at, L j
	var au d
	_, _ = af, ao
	N = m.G0
	c = N - 128
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if O == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+36))
	if P == 1 {
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = 0
	e = Fn59055(m, q, 1024, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	r = e + 16
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = K
	h = e + 24
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = R
	*I(p.Add(a, u(r))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	T = S + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(T))
c:
	s = *I(p.Add(a, v(u(l0))+36))
	if u(s) < 2 {
		goto d
	}
	V = *I(p.Add(a, v(u(l0))+16))
	l = -48
	t = s
	g = V
	w = 1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 193
	*I(p.Add(a, v(u(c))+8)) = 501571
	W = *I(p.Add(a, v(u(l0))+76))
	at = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = at
	Fn52839(m, W+12, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+76))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(aa))
	ab = base.AtomicLoad32_8u(m, f, i(40))
	if ab != 1 {
		goto f
	}
	ac = 0
	base.AtomicStore32_8(m, f, i(40), ac)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	Fn57688(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[84])) = ag + 1
f:
	x = Z + t<<5 + l
	au = *D(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 8)))
	if base.F64_ne(au, d(0)) != 0 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	C = ai
h:
	E = w + 1
	F = *I(p.Add(a, v(u(l0))+36))
	if u(E) < u(F) {
		l = l + -32
		t = F
		g = C
		w = E
		goto e
	}
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	n = G
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn59057(m, e, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if H != 0 {
		n = H
		goto i
	}
b:
	m.G0 = c + 128
	return 10
a:
	return 0
g:
	Fn54430(m, o, g, c+96, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.MemoryFill(m, c+8, i(0), i(63))
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = L
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = y
	ak = 1
	*B(p.Add(a, v(u(c))+88)) = b(ak)
	z = c + 8
	al = Fn54409(m, y, e, o, g, l1, l0, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	ao = Fn54423(m, z, al, A, an, c+96, A, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(c))+24))
	C = aq
	goto h
}
func Fn54531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, c, t, w, x, y, e, z, n, A, C, D, E, F, G, H i
	var K, o, L, f, d, N, O, P, Q, R, S, q, T, k, r, U i
	var g, V, h, W, X, Y, Z, aa, ab, ac, ad, l i
	var ae j
	_, _, _, _ = A, D, G, ac
	s = m.G0
	c = s - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4))) = 10
	t = *I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4)))
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA32(m, u(l4), 4, 8)))
	x = Fn54600(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	e = Fn52838(m, c+8, 1, 11964)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4))) = 11150416
	n = e + 4
	A = Fn9639(m, n, 1525397, 46)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = Fn59032(m, n, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	ac = Fn59015(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	l = 0
e:
	m.G0 = c + 160
	return l
b:
	K = *I(p.Add(a, base.MemoryEA32(m, u(l5), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA32(m, u(l4), 4, 8)))
	if (K&131071+-1)&o == 1 {
		goto h
	}
	if o != 5 {
		f = l1
		goto f
	}
	L = *I(p.Add(a, u(l4)))
	if L != 0 {
		f = l1
		goto f
	}
h:
	f = 1
f:
	d = Fn53759(m, l3, l4, l5, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA32(m, u(d), 80, 84)))
	P = *I(p.Add(a, base.MemoryEA32(m, u(O), 20, 24)))
	Q = *I(p.Add(a, u(l4)))
	if P != Q {
		goto i
	}
	R = i(*B(p.Add(a, base.MemoryEA32(m, u(l5), 6, 7))))
	if R&2 == 0 {
		goto j
	}
	q = 64
k:
	T = *I(p.Add(a, base.MemoryEA32(m, u(d+q), 0, 4)))
	k = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 44, 48))) = k
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+20)) = k
	*B(p.Add(a, v(u(c))+16)) = b(k)
	*I(p.Add(a, v(u(c))+8)) = 512
	if l2&1040 != 0 {
		goto l
	}
	r = 1
m:
	*I(p.Add(a, v(u(c))+12)) = r | l2&-258
	U = *I(p.Add(a, u(l5)))
	g = Fn53428(m, c+8, f, l4, l5, 0, U&131071, T, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = g
	if f == 0 {
		goto n
	}
	if g != 10 {
		goto g
	}
	h = 0
	W = Fn53765(m, d, h, h, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		l = h
		goto e
	}
o:
	l = 1
	goto e
a:
	return 0
c:
	F = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = Fn59015(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
p:
	Fn58989(m, 946510, 519021, 120)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1469921, 519021, 97)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = i(*B(p.Add(a, v(u(d))+21)))
	if S != 5 {
		goto p
	}
	q = 184
	goto k
l:
	r = 513
	goto m
g:
	if l2&128 != 0 {
		goto q
	}
	if g != 43 {
		goto r
	}
q:
	Fn53762(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
n:
	if g == 10 {
		goto o
	}
	goto g
r:
	Fn58989(m, 0, 519021, 140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, d, x, y, z, A, e, f, C, q, D, E, F, g, G i
	var K, l, L, r, N, O, P, Q, R, S, s, t, T, U, V, W i
	var n, X, Y, o j
	_ = y
	w = l1
	c = 0
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11155632
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	*H(p.Add(a, v(u(l0))+4)) = h(w)
	n = 0
	*J(p.Add(a, v(u(l0))+8)) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+21)), 0, 8))) = n
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	y = Fn54552(m, l0+48, l2, x&131071)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
	*J(p.Add(a, v(u(l0))+64)) = 0
	if l2 == 0 {
		goto f
	}
	if u(l2) < 536870912 {
		goto g
	}
	Fn54553(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
e:
	*I(p.Add(a, v(u(l0))+40)) = U
	return l0
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, v(u(l0))+64)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = 0
	L = 0
	*I(p.Add(a, v(u(l0))+76)) = L
	r = f + e
	*I(p.Add(a, v(u(l0))+72)) = r
	*I(p.Add(a, v(u(l0))+68)) = r
	N = *I(p.Add(a, k[86]))
	if l2 == N {
		goto i
	}
	Fn58989(m, 158747, 507107, 1293)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 0
	Fn58989(m, 1083916, 507107, 440)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	goto b
d:
	F = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if g == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = g
	Fn9058(m, g)
	a = m.M
k:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
g:
	e = l2 << 3
	f = Fn9060(m, 1, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if f != 0 {
		goto h
	}
	q = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9706628
	Fn9040(m, q, 9706744, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	goto b
j:
	K = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if l == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = l
	Fn9058(m, l)
	a = m.M
l:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
i:
	P = *I(p.Add(a, v(u(l0))+60))
	Q = *I(p.Add(a, k[87]))
	R = base.I32_div_u_s(P, Q)
	if R == e>>3 {
		goto m
	}
	Fn58989(m, 1464989, 507107, 1294)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	s = 0
	*B(p.Add(a, v(u(l0))+36)) = b(s)
	*I(p.Add(a, v(u(l0))+32)) = s
	t = l0 + 8
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+21)), 0, 8))) = o
	Fn53123(m, t, 12, 507107, 1296)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn57687(m, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn54941(m *base.Module) {
	a := m.M
	var z, c, l, A, C, e, n, o, D, d, q, E, F, G, H, K i
	var L, N, O, r, s, P, Q, R, g, t, S, w, T, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, x i
	var am, an, ao, ap, aq, ar, y, as, at i
	var h j
	_, _, _, _, _ = ab, ad, ak, am, ao
	z = m.G0
	c = z - 16
	m.G0 = c
	l = Fn54942(m, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18408732, 4)))
	*I(p.Add(a, k[88])) = l
	if e == C {
		d = l
		goto c
	}
	if e == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	o = 0
	*I(p.Add(a, v(u(e))+84)) = o
	if n == o {
		goto e
	}
	Fn9058(m, n+-16)
	a = m.M
e:
	Fn9058(m, e)
	a = m.M
d:
	D = *I(p.Add(a, k[88]))
	d = D
c:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(q)
	*I(p.Add(a, v(u(d))+24)) = q
	h = 0
	*J(p.Add(a, u(d))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+13)), 0, 8))) = h
	Fn53123(m, d, 55, 504076, 2778)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn57687(m, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, k[88]))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4))) = F
	L = Fn57687(m, H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	r = *I(p.Add(a, k[88]))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4))) = L
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4))) = s
	P = Fn54943(m, O, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	g = *I(p.Add(a, k[88]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4)))
	*I(p.Add(a, v(u(g))+84)) = P
	if t == R {
		w = g
		goto f
	}
	Fn9058(m, t+-16)
	a = m.M
	S = *I(p.Add(a, k[88]))
	w = S
f:
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 88, 1))) = b(T)
	V = 0
	W = *I(p.Add(a, k[89]))
	Fn54945(m, c, W, V, 23305)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18514592, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, k[90])) = aa
	*I(p.Add(a, u(c))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Z
	ab = Fn8033(m, c+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn54681(m, 18514596, c+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+8))
	if f == 0 {
		goto b
	}
	af = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(-1))))
	if af != 0 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn7929(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	ak = Fn8033(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18514608, 4)))
	am = Fn8034(m, x, 18514592)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn54946(m, x+4, 18514596)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn59063(m, 18514592)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	y = *I(p.Add(a, k[91]))
	if y == ar {
		goto g
	}
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	if as&-2 == 2 {
		goto h
	}
g:
	Fn58989(m, 1469267, 504076, 2801)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	m.G0 = c + 16
	return
}
func Fn56059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, ah, ai, aj, ak, al, z, am, g, A, an, h, k, C, l i
	var n, o, e, f, D, ao, E, F, q, r, G, H, K, ap, aq, L i
	var ar, as, s, N, O, P, Q, R, at, S, au, av, aw, d, T, U i
	var V, b, W, t, ax, ay, X, Y, w, Z, aa, ab, az, aA, aB, aC i
	var ac, ad, ae, aD, aE, aF, aG, x, af, ag i
	var aH j
	_ = ak
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 264, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 1))))
	if ah&1 != 0 {
		goto g
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 252, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, l0, 64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	aH = *J(p.Add(a, v(u(l0))+88))
	*J(p.Add(a, v(u(l1))+96)) = aH
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if c == 0 {
		g = z
		goto h
	}
	am = base.I32_div_u_s(z, c)
	g = am
h:
	*J(p.Add(a, v(u(l1))+64)) = 0
	A = *I(p.Add(a, v(u(l0))+564))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if an != 14814388 {
		goto a
	}
	h = *I(p.Add(a, u(y)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	l = 0
	n = k
	o = l
	e = l
	f = l
	D = h
i:
	if e == g {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 248, 4)))
	if ao == 0 {
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F != 0 {
		goto k
	}
	Q = 0
	R = f
l:
	if Q == c {
		d = R
		goto c
	}
a:
	return
b:
	return
m:
	if T != g {
		goto a
	}
	b = 0
	W = h
	t = k
n:
	ax = *I(p.Add(a, v(u(l0))+564))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 248, 4)))
	if ay == 0 {
		goto o
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if Y == 0 {
		x = b
		goto d
	}
	w = b << 2
	Z = b
	aa = X
	ab = Y
p:
	az = *I(p.Add(a, v(u(l0))+688))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+w)), 0, 4)))
	Fn56058(m, l0, ab, aB, d&1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	ac = Z + 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if ae != 0 {
		w = w + 4
		Z = ac
		aa = ad
		ab = ae
		goto p
	}
	x = ac
d:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if ag != 0 {
		b = x
		W = af
		t = ag
		goto n
	}
	goto a
c:
	T = e + 1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if V != 0 {
		n = V
		o = o + c<<2
		e = T
		f = d
		D = U
		goto i
	}
	goto m
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(at+e<<2)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 36, 4)))
	if au == 0 {
		goto e
	}
	av = *I(p.Add(a, v(u(S))+32))
	if av != 0 {
		goto e
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	if aw == 0 {
		d = f
		goto c
	}
e:
	d = 1
	goto c
k:
	q = 0
	r = o
	G = f
	H = E
	K = F
q:
	if c == q {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	if ap != 0 {
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aq+r)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	if ar != 0 {
		goto f
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	if as != 0 {
		s = G
		goto r
	}
f:
	s = 1
r:
	N = q + 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if P != 0 {
		q = N
		r = r + 4
		G = s
		H = O
		K = P
		goto q
	}
	Q = N
	R = s
	goto l
o:
	aD = *I(p.Add(a, v(u(l0))+688))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+b<<2)), 0, 4)))
	Fn56058(m, l0, t, aF, d&1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	x = b + 1
	goto d
}
func Fn56663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var S, b, T, z, n, d, e, f, o, q, E, r, F, G, H, s i
	var t, U, V, g, c, A, C, K, L, N, O, P, Q, W, X, Y i
	var Z, R, D, w, h, j, k, x, y, aa, ab, ac, ad, ae, af, l i
	S = m.G0
	b = S - 48
	m.G0 = b
	if u(l6) <= 19 {
		goto f
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 6, 1))))
	if T&2 == 0 {
		goto g
	}
	if l6 != 20 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	*I(p.Add(a, v(u(b))+20)) = l3
	*I(p.Add(a, v(u(b))+16)) = l2
	*I(p.Add(a, v(u(b))+12)) = l5
	*I(p.Add(a, v(u(b))+8)) = 20
	*I(p.Add(a, v(u(b))+4)) = l5
	*I(p.Add(a, u(b))) = l4
	z = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	d = 24
	e = 65280
	f = 8
	*I(p.Add(a, v(u(b))+24)) = n<<(uint(d)%32) | n&e<<(uint(f)%32) | (i(u(n)>>(uint(f)%32))&e | i(u(n)>>(uint(d)%32)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(b))+28)) = o<<(uint(d)%32) | o&e<<(uint(f)%32) | (i(u(o)>>(uint(f)%32))&e | i(u(o)>>(uint(d)%32)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, v(u(b))+32)) = q<<(uint(d)%32) | q&e<<(uint(f)%32) | (i(u(q)>>(uint(f)%32))&e | i(u(q)>>(uint(d)%32)))
	*I(p.Add(a, v(u(b))+44)) = l0
	*I(p.Add(a, v(u(b))+36)) = l1
	E = *I(p.Add(a, v(u(b))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = 24
	G = 65280
	H = 8
	s = r<<(uint(F)%32) | r&G<<(uint(H)%32) | (i(u(r)>>(uint(H)%32))&G | i(u(r)>>(uint(F)%32)))
	if s == 0 {
		goto c
	}
	t = Fn56855(m, b, E, 0, l3, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	if t == l3 {
		goto d
	}
	if u(l3) <= u(s) {
		goto i
	}
	if t == s {
		l = s
		goto b
	}
i:
	Fn58989(m, 1428395, 518164, 843)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 48
	return l
c:
	l = 0
	goto b
d:
	l = t
	goto b
e:
	l = l3
	goto b
j:
	Fn58989(m, 1451215, 518164, 858)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 909400, 518164, 821)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 909173, 518164, 818)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = l6 + -20
	if u(g) < u(l3) {
		goto k
	}
	if l3 == 0 {
		goto e
	}
	base.MemoryCopy(m, l2, l5, l3)
	goto e
a:
	return 0
k:
	if g == 0 {
		goto l
	}
	base.MemoryCopy(m, l2, l5, g)
l:
	c = l5 + g
	A = c
	C = 11179840
	K = 20
m:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if L != N {
		goto n
	}
	O = 1
	P = K + -1
	if P != 0 {
		A = A + O
		C = C + O
		K = P
		goto m
	}
	Q = 0
o:
	if Q == 0 {
		goto j
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	X = i(*B(p.Add(a, v(u(c))+16)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if W|X|Y|Z == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	*I(p.Add(a, v(u(b))+20)) = l3
	*I(p.Add(a, u(b))) = l4
	R = l2 + g
	*I(p.Add(a, v(u(b))+16)) = R
	*I(p.Add(a, v(u(b))+4)) = c
	*I(p.Add(a, v(u(b))+8)) = l6
	*I(p.Add(a, v(u(b))+12)) = c + l6 + -20
	D = *I(p.Add(a, v(u(b))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	h = 24
	j = 65280
	k = 8
	*I(p.Add(a, v(u(b))+24)) = w<<(uint(h)%32) | w&j<<(uint(k)%32) | (i(u(w)>>(uint(k)%32))&j | i(u(w)>>(uint(h)%32)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, v(u(b))+28)) = x<<(uint(h)%32) | x&j<<(uint(k)%32) | (i(u(x)>>(uint(k)%32))&j | i(u(x)>>(uint(h)%32)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	*I(p.Add(a, v(u(b))+32)) = y<<(uint(h)%32) | y&j<<(uint(k)%32) | (i(u(y)>>(uint(k)%32))&j | i(u(y)>>(uint(h)%32)))
	*I(p.Add(a, v(u(b))+44)) = l0
	*I(p.Add(a, v(u(b))+36)) = l1
	aa = *I(p.Add(a, v(u(b))+12))
	ab = Fn56716(m, b, aa, 0, l3, R)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = ab + g
	goto b
n:
	Q = L - N
	goto o
}
func Fn56897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, O, c, h, s, P, l, t, Q, w, R, n, S, T, U, V i
	var x, b, y, W, X, Y, Z, aa, ab, ac, ad, ae, f, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF i
	var aG, o, q, z, e, d, A, g, B, C, D, E, F, G, H, r j
	var aH, K, L, aI j
	_, _ = aB, aE
	N = 0
	O = m.G0
	c = O - 64
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	if s == N {
		n = h
		goto e
	}
	P = *I(p.Add(a, v(u(h))+64))
	l = P
	t = s * 136
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 499
	*I(p.Add(a, v(u(c))+40)) = 505535
	aG = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = aG
	Fn58611(m, l, 0, c+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	w = t + -136
	if w != 0 {
		l = l + 136
		t = w
		goto f
	}
	R = *I(p.Add(a, k[92]))
	n = R
e:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 98392, 4)))
	Fn52871(m, c+40, S+16, c+63)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	z = 0
	e = 4294967295
	d = 32
	A = j(v(o) >> (uint(d) % 64))
	g = o&e*1048577 + A ^ 1653893711
	B = j(v(g) >> (uint(d) % 64))
	C = j(v(q) >> (uint(d) % 64))
	D = g & e
	E = q & e
	F = D * E
	G = j(v(F)>>(uint(d)%64)) + D*C
	H = G&e + B*E
	*J(p.Add(a, v(u(c))+8)) = z*q + z*g + B*C + j(v(G)>>(uint(d)%64)) + j(v(H)>>(uint(d)%64))
	*J(p.Add(a, u(c))) = H<<(uint(d)%64) | F&e
	U = *I(p.Add(a, v(u(n))+v(k[93])))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	r = *J(p.Add(a, v(u(c))+40))
	aH = *J(p.Add(a, v(u(c))+8))
	K = g - r*aH
	if v(K) < v(r) {
		goto g
	}
	L = r
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(V+base.I32_wrap_i64(K-L)<<2)), 0, 4)))
	if x == 0 {
		goto i
	}
	b = x
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if W != base.I32_wrap_i64(o) {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if X != base.I32_wrap_i64(A) {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if Y&15 == 3 {
		goto b
	}
	Z = *I(p.Add(a, v(u(b))+12))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 56, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = Fn35214(m, aa, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = b + 60
	if ad != 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(b))+48))
	ag = *I(p.Add(a, u(b)))
	ah = Fn56898(m, af, l0, f, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(b))+48))
	ak = *I(p.Add(a, v(u(b))+12))
	al = *I(p.Add(a, u(b)))
	Fn56899(m, aj, l0, ak, al, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	an = *I(p.Add(a, v(u(b))+12))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 4)))
	ap = *I(p.Add(a, v(u(b))+60))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ar = Fn35214(m, ao, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(b))+48))
	au = *I(p.Add(a, u(b)))
	av = Fn56898(m, at, l1, f, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
	ax = *I(p.Add(a, v(u(b))+48))
	ay = *I(p.Add(a, v(u(b))+12))
	az = *I(p.Add(a, u(b)))
	Fn56899(m, ax, l1, ay, az, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	if y != 0 {
		b = y
		goto j
	}
i:
	aB = Fn56859(m, c+39)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.G0 = c + 64
	return
c:
	return
a:
	aD = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn56859(m, c+39)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto c
g:
	L = 0
	goto h
}
func Fn57382(m *base.Module) {
	a := m.M
	var h, t, c, w, x, l, y, z, d, A, n, C, o, D, E, F i
	var G, H, K, e, L, q, N, O, P, Q, r, R, f, T, s, V i
	var W, X, Y, Z, aa i
	var g, ab j
	_, _ = P, X
	h = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, 0, 18416168, 1))) = b(h)
	w = base.AtomicLoad32_8u(m, h, i(18416196))
	if w != 1 {
		goto c
	}
	Fn57383(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	l = 0
	g = 0
	*J(p.Add(a, k[94])) = g
	*J(p.Add(a, k[95])) = g
	*J(p.Add(a, k[96])) = g
	*B(p.Add(a, k[97])) = b(l)
	*I(p.Add(a, k[98])) = l
	Fn53123(m, 18411944, 120, 518255, 652)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 653
	*I(p.Add(a, v(u(c))+8)) = 518255
	ab = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ab
	Fn52839(m, 18411944, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18416172, 4))) = d
	*B(p.Add(a, k[99])) = b(d)
	*I(p.Add(a, base.MemoryEA(m, 0, 18416176, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, 0, 18416180, 1))) = b(d)
	A = i(*S(p.Add(a, k[100])))
	if -1 < A {
		goto d
	}
	n = 0
	C = *I(p.Add(a, k[101]))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(n)
	*I(p.Add(a, k[102])) = n
e:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18416184, 4))) = -1
	*B(p.Add(a, k[103])) = b(D)
	Fn57384(m, 18416108)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn57381(m, 911843)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
	H = Fn53353(m, 14862156)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18411944), 4))), u(e))
	L = base.AtomicLoad32_8u(m, e, i(18411972))
	if L != 1 {
		goto g
	}
	q = 0
	base.AtomicStore32_8(m, q, i(18411972), q)
	N = *I(p.Add(a, k[104]))
	Fn57688(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[84])) = Q + 1
g:
	r = 0
	R = 1
	base.AtomicStore32_8(m, r, i(18416196), R)
	if H == r {
		goto b
	}
h:
	m.G0 = c + 16
	return
a:
	return
d:
	o = 0
	*B(p.Add(a, k[100])) = b(o)
	*B(p.Add(a, k[101])) = b(o)
	goto e
b:
	Fn57383(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
f:
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18411944), 4))), u(f))
	T = base.AtomicLoad32_8u(m, f, i(18411972))
	if T != 1 {
		goto i
	}
	s = 0
	base.AtomicStore32_8(m, s, i(18411972), s)
	V = *I(p.Add(a, k[104]))
	Fn57688(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[84])) = Y + 1
i:
	Z = 1
	base.AtomicStore32_8(m, i(0), i(18416196), Z)
	goto b
}
func Fn57492(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, c, F, l, G, n, H, K, f, L, N, e, O, P, Q, R i
	var S, T, V, o, g, q, W, X, d, Y, Z, aa, r, ab, ac, ad i
	var s, t, ae, w, af, ag, ah, ai, aj, ak, al, x, am i
	var an, h, y, ao, z, A, C, D j
	_, _ = S, ac
	E = m.G0
	c = E - 240
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = 4052
	*I(p.Add(a, v(u(c))+224)) = 503985
	an = *J(p.Add(a, v(u(c))+224))
	*J(p.Add(a, v(u(c))+32)) = an
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	l = 32
	Fn52839(m, F+l, c+l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, k[105]))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 155, 1))))
	if H != 1 {
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 1))))
	*I(p.Add(a, k[106])) = K
d:
	f = 0
	*B(p.Add(a, k[107])) = b(f)
	Fn54934(m, f, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	e = *I(p.Add(a, k[105]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), u(N))
	O = base.AtomicLoad32_8u(m, e, i(60))
	if O != 1 {
		goto e
	}
	P = 0
	base.AtomicStore32_8(m, e, i(60), P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[84])) = T + 1
e:
	V = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18514564, 4)))
	if o == V {
		goto b
	}
	g = 0
	q = o
f:
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if W&-2 != 2 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = 100000000
	X = m.G0
	d = X - 16
	m.G0 = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8)))
	if h < 1 {
		goto c
	}
	y = base.I64_div_u_s(h, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	ao = y*3294967296 + h
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(ao)
	Y = m.G1
g:
	Z = Fn9094(m, d, d)
	a = m.M
	if Z != -1 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y+28)), 0, 4)))
	if aa == 27 {
		goto g
	}
c:
	m.G0 = d + 16
	if 599 <= u(g) {
		goto h
	}
	s = g + 1
i:
	t = *I(p.Add(a, k[108]))
	if t != 0 {
		g = s
		q = t
		goto f
	}
b:
	if l0 != 0 {
		goto j
	}
	ae = 0
	w = *I(p.Add(a, k[105]))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 172, 4)))
	*I(p.Add(a, v(u(w))+172)) = ae
	Fn57469(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 12884901888
	*J(p.Add(a, v(u(c))+24)) = z
	*J(p.Add(a, v(u(c))+64)) = z
	Fn57493(m, c+24, 6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = 25769803776
	*J(p.Add(a, v(u(c))+16)) = A
	*J(p.Add(a, v(u(c))+56)) = A
	Fn57493(m, c+16, 6)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 21474836480
	*J(p.Add(a, v(u(c))+8)) = C
	*J(p.Add(a, v(u(c))+48)) = C
	Fn57493(m, c+8, 7)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = 30064771072
	*J(p.Add(a, u(c))) = D
	*J(p.Add(a, v(u(c))+40)) = D
	Fn57493(m, c, 6)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = af
k:
	Fn54920(m)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = c + 240
		return x
	}
a:
	return 0
h:
	r = Fn52838(m, c+72, 3, 12563)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150376
	ac = Fn59015(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = 0
	goto i
j:
	Fn57469(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 0
	goto k
}
func Fn57939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, c, t, S, T, U, V, W, w, x, k, l, n, X, y, Y i
	var z, Z, A, aa, C, d, ab, o, ac, q, f, D, E, F, ad, ae i
	var G, af, ag, r, K, ah, ai, L, N, s, g, e, aj, ak, al, O i
	var P, am, Q i
	var an j
	R = m.G0
	c = R - 432
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = l4
	*I(p.Add(a, v(u(c))+12)) = 1202
	*I(p.Add(a, v(u(c))+8)) = 518078
	*I(p.Add(a, v(u(c))+16)) = 100
	an = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = an
	t = Fn59087(m, l1, l2, c+16, l3, c, c+428)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+U&1+-6)), 0, 1))))
	W = V & 240
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(W)
	if l3 == 0 {
		goto c
	}
	w = 8
	x = 0
	k = w
	l = x
	n = x
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	y = X & 67108864
	if y == 0 {
		d = n
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	z = Y + l
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 2))))
	if aa&4095 != 0 {
		goto f
	}
	C = A & 32767
g:
	d = C
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = ab + k
	if d != 0 {
		goto h
	}
	q = 0
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+12+d<<2)), 0, 4)))
	if 0 <= f {
		goto j
	}
	L = -1
k:
	N = l1 + q
	s = L
l:
	if s != -1 {
		g = N
		e = s
		goto a
	}
	O = 0
	P = -1
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 1))) = b(am)
	Q = n + 1
	if l3 != Q {
		k = k + 20
		l = l + 12
		n = Q
		goto d
	}
c:
	m.G0 = c + 432
	return
b:
	return
f:
	C = i(u(A) >> 16)
	goto g
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t+w+d<<2)), 0, 4)))
	q = ac & 268435455
	goto i
a:
	aj = *I(p.Add(a, v(u(c))+428))
	ak = Fn59051(m, aj, g, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	O = ak
	P = e
	goto m
j:
	if f&536870912 != 0 {
		goto n
	}
	D = 0
	if f&268435456 != 0 {
		g = D
		e = D
		goto a
	}
	E = 0
	F = f&268435455 - q
	switch F + 5 {
	case 0:
		g = E
		e = E
		goto a
	default:
		L = F
		goto k
	case 3:
	}
n:
	if y == 0 {
		G = d
		goto o
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad+d<<1)), 0, 2))))
	G = ae
o:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+G*12)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if r == 0 {
		K = 0
		g = K
		e = K
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	N = ah
	s = ai
	goto l
}
func Fn57945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, k, l, d, J, n, o, e, K, L, c, N, O, P i
	var Q, f, q, R, S, T, U, V, r, s, W, X, t, g, w, Y i
	var x, Z, aa, y, z, h, A, C, j, ab, D, ac, ad, E, ae, af i
	var ag, ah, ai, aj, F, ak, al i
	_, _, _, _, _, _, _ = K, P, U, ae, ag, ai, ak
	G = m.G0
	b = G - 64
	m.G0 = b
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	k = l1 + -3
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	d = l1 + -6
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = J & 240
	n = 1
	if l&n != 0 {
		goto c
	}
	o = 2
d:
	*I(p.Add(a, v(u(b))+52)) = o
	e = i(u(l|H<<8)>>1) & 1023
	*I(p.Add(a, v(u(b))+48)) = e
	K = Fn9386(m, l0, 1557401, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	c = 0
f:
	N = Fn57956(m, 0, l1, c, b+60)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+32)) = c
	P = Fn9386(m, l0, 1026750, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if f == -1 {
		goto g
	}
	q = l1 + N
	if 30 < u(f) {
		goto h
	}
	Fn59095(m, l0, q, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	ag = Fn9415(m, 59, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9415(m, 10, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = c + 1
	if F != e {
		c = F
		goto f
	}
e:
	ak = Fn57944(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = b + 64
	return
c:
	o = n
	goto d
a:
	return
g:
	r = i(*B(p.Add(a, u(k))))
	if c != 0 {
		goto i
	}
	s = 1
	W = i(*B(p.Add(a, u(d))))
	z = r & s
	h = s
	A = W & 64
	C = 0
j:
	if A != 0 {
		goto k
	}
	j = -6
l:
	if z == 0 {
		goto m
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+(j-h))), 0, 1))))
	E = ab & 127
n:
	*I(p.Add(a, u(b))) = E - C
	ae = Fn9386(m, l0, 1511207, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
h:
	Fn59095(m, l0, q, 30)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(b))+60))
	*I(p.Add(a, v(u(b))+16)) = T
	U = Fn9386(m, l0, 1419258, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	X = i(*B(p.Add(a, u(d))))
	t = X & 64
	if t != 0 {
		goto o
	}
	g = -6
p:
	w = r & 1
	if w == 0 {
		goto q
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+(g-c))), 0, 1))))
	y = Y & 127
r:
	z = w
	h = c + 1
	A = t
	C = y
	goto j
o:
	g = -7
	goto p
q:
	x = l1 + (g - c<<1)
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	y = Z<<8&16128 | aa
	goto r
k:
	j = -7
	goto l
m:
	D = l1 + (j - h<<1)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	E = ac<<8&16128 | ad
	goto n
}
func Fn58105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, g, C, d, h, D, E, F, G, e, H, K, L, l, N, n i
	var O, o, P, Q, q, R, r, S, s, T, c, U, t, V, W, w i
	var X, Y, Z, aa, ab, ac, ad, x, b i
	var y, f, z, ae j
	_, _ = E, aa
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	g = A + 1
	*I(p.Add(a, v(u(l0))+100)) = g
	if 15 < u(g) {
		b = 51
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+44))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
f:
	*I(p.Add(a, v(u(l0))+60)) = l1
	*I(p.Add(a, v(u(l0))+56)) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 4)))
	*I(p.Add(a, v(u(h))+288)) = 0
	E = Fn58447(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+100)) = 0
	G = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 288, 4))) = D
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 296, 4)))
	if e == 16 {
		goto g
	}
	if e != 10 {
		b = e
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if H != 1 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 212, 1))))
	if K&1 == 0 {
		goto d
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 8)))
	if y == 0 {
		goto d
	}
	*J(p.Add(a, v(u(l2))+240)) = y + -1
d:
	L = *I(p.Add(a, v(u(d))+48))
	l = L<<4&1008 + 16
	N = i(*B(p.Add(a, v(u(l2))+84)))
	if N != 1 {
		goto i
	}
	n = l << 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 18497532, 4)))
	*I(p.Add(a, v(u(n))+v(k[109]))) = O + 1
c:
	c = 10
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 212, 1))))
	if U&1 == 0 {
		b = c
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 264, 8)))
	*J(p.Add(a, v(u(l2))+264)) = f + 1
	z = *J(p.Add(a, v(u(l2))+240))
	t = *I(p.Add(a, v(u(l2))+224))
	if t&2 != 0 {
		goto j
	}
	if t&4 != 0 {
		goto e
	}
	V = 0
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 14870612, 1))))
	if W&1 == V {
		goto e
	}
j:
	ae = base.I64_div_u_s(z, j(10))
	if v(f) <= v(ae) {
		b = c
		goto a
	}
	w = *I(p.Add(a, v(u(l2))+228))
	if w&2 != 0 {
		goto k
	}
	if w&4 != 0 {
		b = c
		goto a
	}
	X = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, 0, 14870613, 1))))
	if Y&1 == X {
		b = c
		goto a
	}
k:
	Fn56448(m, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l2))+264)) = 0
	return 10
a:
	return b
l:
	b = x
	goto a
b:
	return 0
g:
	Fn57889(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	Fn57064(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(d))+296))
	if x == 10 {
		goto f
	}
	goto l
h:
	Q = *I(p.Add(a, v(u(d))+48))
	q = Q<<4&1008 + 16
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 1))))
	if R != 1 {
		goto m
	}
	r = q << 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 18493368, 4)))
	*I(p.Add(a, v(u(r))+v(k[110]))) = S + 1
	goto c
i:
	o = l << 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 18480876, 4)))
	*I(p.Add(a, v(u(o))+v(k[111]))) = P + 1
	goto c
m:
	s = q << 2
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 18476712, 4)))
	*I(p.Add(a, v(u(s))+v(k[112]))) = T + 1
	goto c
e:
	if v(f) <= v(j(v(z)>>4)+16) {
		b = c
		goto a
	}
	aa = Fn55778(m, l2, 1, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return 10
}
func Fn58989(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var D, b, d, E, c, F, G, n, o, q, r, f, g, s, t, h i
	var w, x, H, J, K, L, N, O, P, y, Q, R, l, T, U, V i
	var W, X, Y, Z, aa, ab, e, ac, z, ad, A, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, C, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE i
	var aF, aG j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = F, J, L, O, Q, U, W, ac, ae, al, aq, at, av, ay
	D = m.G0
	b = D - 176
	m.G0 = b
	d = Fn52838(m, b+24, 1, 13183)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	c = d + 4
	F = Fn9639(m, c, 1543934, 19)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if o == n {
		h = n
		goto c
	}
	q = 0
	r = o
	f = l1
d:
	if r&255 == 47 {
		goto e
	}
	g = q
f:
	s = f + 1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t != 0 {
		q = g
		r = t
		f = s
		goto d
	}
	h = g
c:
	if h != 0 {
		goto g
	}
	w = 0
h:
	x = l1 + w
	H = Fn9478(m, x)
	a = m.M
	J = Fn9639(m, c, x, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn9639(m, c, 1028868, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn8127(m, c, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if l0 != 0 {
		goto i
	}
	y = 9359917
j:
	Q = Fn9639(m, c, y, base.B2i32(l0 != 0))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if l0 != 0 {
		goto k
	}
	l = 9359917
l:
	T = Fn9478(m, l)
	a = m.M
	U = Fn9639(m, c, l, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = Fn9639(m, c, 1528412, 8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = m.G1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+376)), 0, 4)))
	Fn59068(m, b+12, Z, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	ac = base.B2i32(e < 0)
	if e < 0 {
		goto m
	}
	z = b + 12
n:
	ad = *I(p.Add(a, v(u(b))+16))
	if e < 0 {
		goto o
	}
	A = e
p:
	ae = Fn9639(m, c, z, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto q
	}
	an = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < an {
		goto r
	}
	ao = *I(p.Add(a, v(u(b))+12))
	ap = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
r:
	aq = Fn59015(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn64665(m, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	at = Fn9391(m, 9327083, C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9376(m, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	ay = Fn9376(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18516936, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 1))))
	if aB != 0 {
		goto s
	}
	aC = *I(p.Add(a, k[113]))
	m.T0[aC].(func(*base.Module, i))(m, 18516924)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	Fn52199(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	ak = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = Fn59015(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
e:
	g = f
	goto f
g:
	w = h - l1 + 1
	goto h
i:
	y = 1028868
	goto j
k:
	l = l0
	goto l
q:
	ag = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < ah {
		goto t
	}
	ai = *I(p.Add(a, v(u(b))+12))
	aj = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto b
m:
	z = ab
	goto n
o:
	A = ad
	goto p
}
func Fn59054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, t, c, h, d, r, w, x, j, Q, y, z, n, A, C i
	var D, o, R, q, S, E, T, F, G, H, U, V, W, J, X, K i
	var f, g, k, l, L, N, s, O, Y i
	P = m.G0
	e = P - 48
	m.G0 = e
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if t != 0 {
		goto d
	}
	s = l0
	O = 1
e:
	if s == 0 {
		goto f
	}
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(Y)
f:
	m.G0 = e + 48
	return O
d:
	c = l0
	h = l1
	d = l2
	r = t
	w = 0
g:
	x = h + 1
	if r&255 == 37 {
		goto h
	}
	if c != 0 {
		goto i
	}
	G = 0
	H = 1
j:
	f = G
	g = x
	k = d
	l = H
b:
	L = l + w
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if N != 0 {
		c = f
		h = g
		d = k
		r = N
		w = L
		goto g
	}
	s = f
	O = L + 1
	goto e
c:
	f = K
	g = n
	k = d + 4
	l = o
	goto b
k:
	if j == 108 {
		goto l
	}
	if c != 0 {
		goto m
	}
	f = 0
	g = n
	k = d
	l = 1
	goto b
n:
	Fn58989(m, 344933, 503096, 147)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 344932, 503096, 127)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(r)
	F = 1
	G = c + F
	H = F
	goto j
h:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	Q = base.B2i32(j == 108)
	if j == 108 {
		goto p
	}
	y = x
q:
	z = 1
	n = y + z
	if j == 108 {
		goto r
	}
	A = z
s:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+A)), 0, 1))))
	switch C + -115 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if C == 37 {
		goto k
	}
u:
	Fn58989(m, 0, 503096, 176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	y = h + 2
	goto q
v:
	if Q == 0 {
		goto n
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = R
	q = Fn9424(m, e+16, 50283, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
	E = 0
x:
	f = E
	g = n
	k = d + 4
	l = q
	goto b
t:
	if j == 108 {
		goto o
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = Fn9478(m, D)
	a = m.M
	if c != 0 {
		goto y
	}
	K = 0
	goto c
r:
	A = 2
	goto s
y:
	if o == 0 {
		goto z
	}
	base.MemoryCopy(m, c, D, o)
z:
	K = c + o
	goto c
a:
	return 0
w:
	if q == 0 {
		goto A
	}
	base.MemoryCopy(m, c, e+16, q)
A:
	E = c + q
	goto x
l:
	Fn58989(m, 344932, 503096, 165)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	W = 37
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(W)
	J = 1
	f = c + J
	g = n
	k = d
	l = J
	goto b
}
func Fn59119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, z, A, C, d, D, E, o, F, G, K, L, N, O, q i
	var P, Q, R, f, S, T, U, g, k, V, x, W, X, Y, r, Z i
	var aa, ab, y, s, ac, ad, ae, t, af, ag, ah, ai, w i
	var aj, e, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if n == l1 {
		goto c
	}
	c = l0 + 260
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if 0 < z {
		o = n
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	d = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, n, l1, 0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 0 < E {
		o = d
		goto d
	}
	if d != 0 {
		goto f
	}
	*I(p.Add(a, u(c))) = 7
	o = 0
d:
	*I(p.Add(a, v(u(l0))+16)) = o
	F = *I(p.Add(a, v(u(l0))+4))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 136, 1))))
	if G == 0 {
		goto e
	}
	K = *I(p.Add(a, v(u(l0))+20))
	g = K
	k = l0 + 20
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = g
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 0 < V {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aj = m.T0[X].(func(*base.Module, i) j)(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+24)) = aj
	r = *I(p.Add(a, v(u(l0))+12))
	if r == 0 {
		goto h
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	y = 0
	*I(p.Add(a, v(u(l0))+12)) = y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if s == y {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	m.T0[ad].(func(*base.Module, i, i, i))(m, s, l1, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	if t == 0 {
		goto c
	}
	af = *I(p.Add(a, v(u(l0))+16))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	m.T0[ah].(func(*base.Module, i, i, i))(m, t, af, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = e
	*J(p.Add(a, v(u(l0))+72)) = e
	*J(p.Add(a, v(u(l0))+56)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = e
	*J(p.Add(a, v(u(l0))+128)) = -1
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))) = b(w)
	*J(p.Add(a, v(u(l0))+228)) = 42949672960000
	*H(p.Add(a, v(u(l0))+144)) = h(w)
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	l = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l0))+96)) = l
	*J(p.Add(a, v(u(l0))+48)) = l
	*J(p.Add(a, v(u(l0))+80)) = l
	*J(p.Add(a, v(u(l0))+64)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = e
g:
	return l0
f:
	*I(p.Add(a, v(u(l0))+16)) = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = L & -9
	N = *I(p.Add(a, v(u(l0))+4))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 136, 1))))
	if O == 0 {
		goto e
	}
	q = l0 + 20
	P = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	f = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, P, d, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+260))
	if 0 < T {
		g = f
		k = q
		goto b
	}
	if f != 0 {
		goto j
	}
	*I(p.Add(a, u(c))) = 7
	g = 0
	k = q
	goto b
a:
	return 0
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = U & -9
	g = f
	k = q
	goto b
}
func Fn59897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, h, y, z, A, c, d, k, l, b, f, n, C, o, D, E i
	var g, q, r, s, t, F, w, G, I, e i
	if 55295 < u(l0) {
		goto f
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	c = x<<2 + l0&31
b:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1)), 11302144, 2))))
	if d&8 != 0 {
		goto g
	}
	if d&2 == 0 {
		e = l0
		goto a
	}
	return l0 + base.I32_extend16_s(d)>>7
f:
	if 65535 < u(l0) {
		goto h
	}
	if u(l0) < 56320 {
		goto i
	}
	h = 0
j:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+i(u(l0)>>4)&268435454)), 11302144, 2))))
	c = y<<2 + l0&31
	goto b
h:
	if u(l0) <= 1114111 {
		goto k
	}
	c = 3596
	goto b
i:
	h = 640
	goto j
k:
	if !(u(l0) <= 919551) {
		c = 13368
		goto b
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+z<<1)), 11302144, 2))))
	c = A<<2 + l0&31
	goto b
c:
	return 105
a:
	return e
g:
	k = i(u(d)>>3) & 8190
	l = i(*T(p.Add(a, base.MemoryEA(m, v(u(k)), 11298048, 2))))
	if -1 < l {
		goto d
	}
	if l1&7 != 0 {
		goto l
	}
	if l0 == 73 {
		goto c
	}
	if l0 == 304 {
		e = l0
		goto a
	}
d:
	b = l & 65535
	if b&512 != 0 {
		e = l0
		goto a
	}
	f = k + 11298050
	if d&2 == 0 {
		goto e
	}
	if b&16 == 0 {
		goto e
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b&15)), 11296144, 1))))
	if b&256 != 0 {
		goto m
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+n<<1)), 0, 2))))
	g = C
n:
	if b&1024 != 0 {
		goto o
	}
	q = g
p:
	return q + l0
l:
	if l0 == 73 {
		return 305
	}
	if l0 == 304 {
		goto c
	}
	goto d
e:
	if b&2 == 0 {
		goto q
	}
	r = 1
r:
	s = -1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(s<<(uint(r)%32))^j(s))&b)), 11296144, 1))))
	if b&256 != 0 {
		goto s
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+t<<1)), 0, 2))))
	return F
m:
	o = f + n<<2
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 2))))
	g = D<<16 | E
	goto n
o:
	q = 0 - g
	goto p
q:
	if b&1 == 0 {
		e = l0
		goto a
	}
	r = 0
	goto r
s:
	w = f + t<<2
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	I = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 2))))
	e = G<<16 | I
	goto a
}
func Fn60375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bZ, dH, j, dI, b0, t, be, b1, dJ, dK, x, dL, b2, au, b3, dM i
	var D, b4, b5, b6, aD, dN, aE, b7, b8, r, b9, bf, e, F, O, aF i
	var ca, dO, dP, cb, cc, cd, dQ, dR, dS, ce, l, P, cf, aG, cg, ch i
	var dT, dU, dV, ci, cj, dW, dX, ck, bg, bh, dY, dZ, d0, d1, cl, cm i
	var av, aw, cn, co, cp, G, cq, bi, d2, d3, d4, Z, g, aH, bj, y i
	var d5, d6, cr, cs, d7, d8, d9, bk, bl, bm, bn, ea, bo, eb, ec, ed i
	var ct, bp, aI, aJ, aK, aL, aM, cu, cv, bq, aN, br, aO, c, J, z i
	var ee, ef, cw, cx, eg, eh, ei, cy, n, Q, cz, aP, cA, ej, ek, cB i
	var cC, el, em, en, bs, bt, eo, ep, eq, er, cD, cE, cF, ax, aa, cG i
	var cH, cI, ab, ac, ad, aQ, ae, bu, aR, es, cJ, aS, bv, bw, V, W i
	var cK, cL, bx, af, cM, aT, et, cN, aU, by, bz, cO, ag, ah, ay, eu i
	var cP, ev, cQ, ai, bA, bB, ew, cR, ex, ey, ez, eA, eB, bC, eC, w i
	var aj, cS, cT, eD, E, cU, cV, aV, eE, aW, cW, cX, s, cY, bD, f i
	var K, R, aX, cZ, eF, eG, c0, c1, c2, eH, eI, eJ, c3, o, S, c4 i
	var aY, c5, c6, eK, eL, eM, c7, c8, eN, eO, c9, bE, bF, eP, eQ, eR i
	var eS, da, db, az, aA, dc, dd, de, L, df, bG, eT, eU, eV, ak, h i
	var aZ, bH, A, eW, eX, dg, dh, eY, eZ, e0, bI, bJ, bK, bL, e1, bM i
	var e2, e3, e4, di, bN, a0, a1, a2, a3, a4, dj, dk, bO, a5, bP, a6 i
	var d, N, C, e5, e6, dl, dm, e7, e8, e9, dn, q, U, do, a7, dp i
	var fa, fb, dq, dr, fc, fd, fe, bQ, bR, ff, fg, fh, fi, ds, dt, du i
	var aB, al, dv, dw, dx, am, an, ao, a8, ap, bS, a9, fj, dy, ba, bT i
	var bU, X, Y, dz, dA, bV, aq, dB, bb, fk, dC, bc, bW, bX, dD, ar i
	var as, aC, fl, dE, fm, dF, at, fn, bY, fo, fp, fq, fr, fs, ft, fu i
	var bd, fv, dG, fw, fx i
	bZ = 0
	dH = m.G0
	j = dH - 1040
	m.G0 = j
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b0 = i(*T(p.Add(a, v(u(l0))+4)))
	if b0 < bZ {
		goto X
	}
	t = b0 >> 5
Y:
	if t == 0 {
		goto a
	}
	be = 1024
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = be
	if t < be {
		goto Z
	}
	b1 = be
aa:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 12, 4)))
	x = m.T0[dK].(func(*base.Module, i, i, i, i, i, i) i)(m, l1, b1, t*3, j+16, 1024, j+12)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	b2 = 0
	*I(p.Add(a, v(u(j))+8)) = b2
	*I(p.Add(a, v(u(j))+4)) = b2
	au = *I(p.Add(a, v(u(j))+12))
	b3 = i(*H(p.Add(a, v(u(l0))+4)))
	if b3&17 != 0 {
		D = bZ
		goto u
	}
	if b3&2 == 0 {
		goto ab
	}
	D = l0 + 6
u:
	b4 = 0
	b5 = j + 8
	b6 = 65533
	aD = j + 4
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if dN <= b4 {
		goto ac
	}
v:
	bA = *I(p.Add(a, v(u(j))+4))
	if bA != 15 {
		goto ad
	}
	bB = *I(p.Add(a, v(u(j))+8))
	if bB != 0 {
		goto ae
	}
	w = 11206224
	aj = b4
af:
	cS = 0
	*I(p.Add(a, v(u(j))+4)) = cS
	cT = i(*H(p.Add(a, v(u(l0))+4)))
	if cT&17 != 0 {
		E = cS
		goto w
	}
	if cT&2 == 0 {
		goto ag
	}
	E = l0 + 6
w:
	cU = j + 8
	cV = 65533
	aV = j + 4
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if eE <= 0 {
		goto ah
	}
x:
	fn = *I(p.Add(a, v(u(j))+4))
	if fn <= 0 {
		bY = w
		goto y
	}
	bd = w
ai:
	if bd == 11206224 {
		goto a
	}
	fv = 0
	dG = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if dG == fv {
		goto aj
	}
	fw = *I(p.Add(a, k[114]))
	m.T0[dG].(func(*base.Module, i, i))(m, fw, bd)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
a:
	m.G0 = j + 1040
	return
X:
	t = dI
	goto Y
Z:
	b1 = t
	goto aa
b:
	return
ab:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = dM
	goto u
ac:
	aE = 1
	if au < 0 {
		ai = aE
		goto c
	}
	if t < -1 {
		ai = aE
		goto c
	}
	b7 = 0
	if base.B2i32(D == b7)&base.B2i32(t != b7) != 0 {
		ai = aE
		goto c
	}
	b8 = 0
	if base.B2i32(x == b8)&base.B2i32(au != b8) != 0 {
		ai = aE
		goto c
	}
	if x != 0 {
		goto ak
	}
	r = 0
al:
	if t != -1 {
		goto am
	}
	b9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if b9 != 0 {
		goto an
	}
	ag = x
	ah = 0
g:
	ay = ag - x + ah
	if b5 == 0 {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4))) = ay
ao:
	if ay < 0 {
		goto z
	}
	eu = *I(p.Add(a, u(aD)))
	if 0 < eu {
		goto z
	}
	if au <= ay {
		goto ap
	}
	cP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+ay)), 0, 1))) = b(cP)
	ev = *I(p.Add(a, u(aD)))
	if ev == -124 {
		ai = cP
		goto c
	}
aq:
	goto v
c:
	*I(p.Add(a, u(aD))) = ai
	goto aq
ak:
	r = x + au
	goto al
d:
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if cK == 0 {
		ag = e
		ah = W
		goto g
	}
	cL = cK
	bx = V
	af = W
ar:
	cM = bx + 2
	aT = cL & 65535
	if 127 < u(aT) {
		goto as
	}
	aU = af + 1
m:
	by = cM
	bz = aU
at:
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 2))))
	if cO != 0 {
		cL = cO
		bx = by
		af = bz
		goto ar
	}
	ag = e
	ah = bz
	goto g
am:
	co = 0
	cp = base.I32_div_s(r-x, i(3))
	if D != 0 {
		goto au
	}
	G = co
av:
	cq = (G - D) >> 1
	if cp < cq {
		goto aw
	}
	bi = cq
ax:
	if 3 <= bi {
		goto ay
	}
	aN = D
	br = x
az:
	if u(G) <= u(aN) {
		cG = aN
		cH = br
		goto aA
	}
	aO = aN
	c = br
aB:
	J = aO + 2
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 2))))
	if 127 < u(z) {
		goto aC
	}
	if u(r) <= u(c) {
		cI = J
		goto A
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(z)
	cF = J
aD:
	ax = c + 1
	aa = cF
n:
	if u(aa) < u(G) {
		aO = aa
		c = ax
		goto aB
	}
	cG = aa
	cH = ax
aA:
	ab = cH
	ac = cG
	ad = co
i:
	if u(G) <= u(ac) {
		ag = ab
		ah = ad
		goto g
	}
	aQ = ac
	ae = ad
aE:
	bu = aQ + 2
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 2))))
	if 127 < u(aR) {
		goto aF
	}
	aS = ae + 1
o:
	bv = bu
	bw = aS
aG:
	if u(bv) < u(G) {
		aQ = bv
		ae = bw
		goto aE
	}
	ag = ab
	ah = bw
	goto g
an:
	bf = D
	e = x
	F = b9
aH:
	O = bf + 2
	aF = F & 65535
	if 127 < u(aF) {
		goto aI
	}
	if u(e) < u(r) {
		goto aJ
	}
	V = O
	W = 1
	goto d
aK:
	ag = av
	ah = 0
	goto g
j:
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	if cn != 0 {
		bf = aw
		e = av
		F = cn
		goto aH
	}
	goto aK
B:
	av = e + 1
	aw = cm
	goto j
aI:
	if 2047 < u(aF) {
		goto aL
	}
	ca = 2
	if r-e < ca {
		V = O
		W = ca
		goto d
	}
	dO = F&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(dO)
	dP = i(u(F)>>6) | 192
	*B(p.Add(a, u(e))) = b(dP)
	cl = O
aM:
	av = e + 2
	aw = cl
	goto j
aJ:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(F)
	cm = O
	goto B
aL:
	if 63487 < u((F+8192)&65535) {
		goto aN
	}
	cb = 3
	if r-e < cb {
		V = O
		W = cb
		goto d
	}
	cc = 63
	cd = 128
	dQ = F&cc | cd
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(dQ)
	dR = i(u(F)>>6)&cc | cd
	*B(p.Add(a, v(u(e))+1)) = b(dR)
	dS = i(u(F&61440)>>12) | 224
	*B(p.Add(a, u(e))) = b(dS)
	ci = O
aO:
	av = e + 3
	aw = ci
	goto j
aP:
	bg = 63
	bh = 128
	dY = l&bg | bh
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(dY)
	dZ = i(u(l)>>18) | 240
	*B(p.Add(a, u(e))) = b(dZ)
	d0 = i(u(l)>>6)&bg | bh
	*B(p.Add(a, v(u(e))+2)) = b(d0)
	d1 = i(u(l)>>12)&bg | bh
	*B(p.Add(a, v(u(e))+1)) = b(d1)
	av = e + 4
	aw = P
	goto j
aQ:
	ck = 1
	if r-e < ck {
		V = P
		W = ck
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
	cm = P
	goto B
aR:
	cj = 2
	if r-e < cj {
		V = P
		W = cj
		goto d
	}
	dW = l&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(dW)
	dX = i(u(l)>>6) | 192
	*B(p.Add(a, u(e))) = b(dX)
	cl = P
	goto aM
aN:
	if aF&1024 != 0 {
		goto C
	}
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	if ce&64512 != 56320 {
		goto C
	}
	l = aF<<10 + ce + -56613888
	P = bf + 4
aS:
	if u(l) < 128 {
		goto aQ
	}
	if u(l) < 2048 {
		goto aR
	}
	if 55296 <= u(l) {
		goto aT
	}
	aG = 3
D:
	if r-e < aG {
		V = P
		W = aG
		goto d
	}
	if 65535 < u(l) {
		goto aP
	}
	cg = 63
	ch = 128
	dT = l&cg | ch
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(dT)
	dU = i(u(l)>>12) | 224
	*B(p.Add(a, u(e))) = b(dU)
	dV = i(u(l)>>6)&cg | ch
	*B(p.Add(a, v(u(e))+1)) = b(dV)
	ci = P
	goto aO
C:
	l = b6
	P = O
	goto aS
aT:
	if !(4293910528 <= u(l+-1114112)) {
		aG = 0
		goto D
	}
	if u(l) < 65536 {
		goto aU
	}
	cf = 4
aV:
	aG = cf
	goto D
aU:
	cf = 3
	goto aV
ay:
	d2 = -17
	d3 = -67
	d4 = -65
	Z = D
	g = x
	aH = bi
E:
	bj = Z + 2
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if 127 < u(y) {
		goto aW
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(y)
	bp = g + 1
F:
	aI = bj
	aJ = bp
	aK = aH
G:
	if 1 < aK {
		Z = aI
		g = aJ
		aH = aK + -1
		goto E
	}
	aL = aI
	aM = aJ
aX:
	cu = base.I32_div_s(r-aM, i(3))
	cv = (G - aL) >> 1
	if cu < cv {
		goto aY
	}
	bq = cv
aZ:
	if 3 <= bq {
		Z = aL
		g = aM
		aH = bq
		goto E
	}
	aN = aL
	br = aM
	goto az
au:
	G = D + t<<1
	goto av
aw:
	bi = cp
	goto ax
aW:
	if !(2047 < u(y)) {
		d5 = y&63 | 128
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(d5)
		d6 = i(u(y)>>6) | 192
		*B(p.Add(a, u(g))) = b(d6)
		bp = g + 2
		goto F
	}
	if !(63487 < u((y+8192)&65535)) {
		cr = 63
		cs = 128
		d7 = y&cr | cs
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(d7)
		d8 = i(u(y)>>12) | 224
		*B(p.Add(a, u(g))) = b(d8)
		d9 = i(u(y)>>6)&cr | cs
		*B(p.Add(a, v(u(g))+1)) = b(d9)
		bp = g + 3
		goto F
	}
	bk = aH + -1
	if bk == 0 {
		aL = Z
		aM = g
		goto aX
	}
	if y&1024 != 0 {
		goto a0
	}
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 2))))
	if bl&64512 == 56320 {
		bm = 63
		bn = 128
		ea = bl&bm | bn
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(ea)
		bo = y<<10 + bl + -56613888
		eb = i(u(bo)>>18) | 240
		*B(p.Add(a, u(g))) = b(eb)
		ec = i(u(bo)>>6)&bm | bn
		*B(p.Add(a, v(u(g))+2)) = b(ec)
		ed = i(u(bo)>>12)&bm | bn
		*B(p.Add(a, v(u(g))+1)) = b(ed)
		ct = 4
		aI = Z + ct
		aJ = g + ct
		aK = bk
		goto G
	}
a0:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(d3)
	*B(p.Add(a, v(u(g))+1)) = b(d4)
	*B(p.Add(a, u(g))) = b(d2)
	aI = bj
	aJ = g + 3
	aK = bk
	goto G
aY:
	bq = cu
	goto aZ
A:
	ab = c
	ac = cI
	ad = 1
	goto i
aC:
	if 2047 < u(z) {
		goto a1
	}
	if r-c < 2 {
		cA = J
		goto H
	}
	ee = z&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(ee)
	ef = i(u(z)>>6) | 192
	*B(p.Add(a, u(c))) = b(ef)
	cE = J
a2:
	ax = c + 2
	aa = cE
	goto n
I:
	ax = c + 3
	aa = cD
	goto n
a3:
	if 65535 < u(n) {
		goto a4
	}
	cB = 63
	cC = 128
	el = n&cB | cC
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(el)
	em = i(u(n)>>12) | 224
	*B(p.Add(a, u(c))) = b(em)
	en = i(u(n)>>6)&cB | cC
	*B(p.Add(a, v(u(c))+1)) = b(en)
	cD = Q
	goto I
a5:
	ej = n&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(ej)
	ek = i(u(n)>>6) | 192
	*B(p.Add(a, u(c))) = b(ek)
	cE = Q
	goto a2
a6:
	if r-c < 1 {
		cI = Q
		goto A
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(n)
	cF = Q
	goto aD
H:
	ab = c
	ac = cA
	ad = 2
	goto i
a1:
	if 63487 < u((z+8192)&65535) {
		goto a7
	}
	if 3 <= r-c {
		goto a8
	}
	ab = c
	ac = J
	ad = 3
	goto i
a7:
	if z&1024 != 0 {
		goto p
	}
	if u(G) <= u(J) {
		goto p
	}
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	if cy&64512 != 56320 {
		goto p
	}
	n = z<<10 + cy + -56613888
	Q = aO + 4
a9:
	if u(n) < 128 {
		goto a6
	}
	if u(n) < 2048 {
		goto ba
	}
	if 55296 <= u(n) {
		goto bb
	}
	aP = 3
J:
	if aP <= r-c {
		goto a3
	}
	ab = c
	ac = Q
	ad = aP
	goto i
a8:
	cw = 63
	cx = 128
	eg = z&cw | cx
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(eg)
	eh = i(u(z)>>12) | 224
	*B(p.Add(a, u(c))) = b(eh)
	ei = i(u(z)>>6)&cw | cx
	*B(p.Add(a, v(u(c))+1)) = b(ei)
	cD = J
	goto I
p:
	n = b6
	Q = J
	goto a9
ba:
	if 2 <= r-c {
		goto a5
	}
	cA = Q
	goto H
bb:
	if !(4293910528 <= u(n+-1114112)) {
		aP = 0
		goto J
	}
	if u(n) < 65536 {
		goto bc
	}
	cz = 4
bd:
	aP = cz
	goto J
bc:
	cz = 3
	goto bd
a4:
	bs = 63
	bt = 128
	eo = n&bs | bt
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(eo)
	ep = i(u(n)>>18) | 240
	*B(p.Add(a, u(c))) = b(ep)
	eq = i(u(n)>>6)&bs | bt
	*B(p.Add(a, v(u(c))+2)) = b(eq)
	er = i(u(n)>>12)&bs | bt
	*B(p.Add(a, v(u(c))+1)) = b(er)
	ax = c + 4
	aa = Q
	goto n
aF:
	if !(2047 < u(aR)) {
		aS = ae + 2
		goto o
	}
	if aR&63488 != 55296 {
		aS = ae + 3
		goto o
	}
	if aR&1024 != 0 {
		goto K
	}
	if u(G) <= u(bu) {
		goto K
	}
	es = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 2))))
	if es&64512 == 56320 {
		cJ = 4
		bv = aQ + cJ
		bw = ae + cJ
		goto aG
	}
K:
	aS = ae + 3
	goto o
as:
	if !(2047 < u(aT)) {
		aU = af + 2
		goto m
	}
	if aT&63488 != 55296 {
		aU = af + 3
		goto m
	}
	if aT&1024 != 0 {
		goto be
	}
	et = i(*H(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 2))))
	if et&64512 == 56320 {
		cN = 4
		by = bx + cN
		bz = af + cN
		goto at
	}
be:
	aU = af + 3
	goto m
z:
	goto v
ap:
	if ay == au {
		goto bf
	}
	cQ = 15
bg:
	ai = cQ
	goto c
bf:
	cQ = -124
	goto bg
y:
	fo = *I(p.Add(a, v(u(j))+8))
	fp = *I(p.Add(a, u(l1)))
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(fp)), 8, 4)))
	m.T0[fq].(func(*base.Module, i, i, i))(m, l1, bY, fo)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	fs = *I(p.Add(a, u(l1)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 16, 4)))
	m.T0[ft].(func(*base.Module, i))(m, l1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto b
	}
	if bA != 15 {
		goto a
	}
	bd = bY
	goto ai
ad:
	if 0 < bA {
		goto a
	}
	bY = x
	goto y
ae:
	ew = 0
	cR = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if cR == ew {
		goto bh
	}
	ex = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	ey = m.T0[cR].(func(*base.Module, i, i) i)(m, ex, bB)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto b
	}
	bC = ey
bi:
	if bC == 0 {
		goto a
	}
	eC = *I(p.Add(a, v(u(j))+8))
	w = bC
	aj = eC
	goto af
bh:
	eA = Fn9055(m, bB)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto b
	}
	bC = eA
	goto bi
ag:
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = eD
	goto w
ah:
	aW = 1
	if aj < 0 {
		at = aW
		goto e
	}
	if t < -1 {
		at = aW
		goto e
	}
	cW = 0
	if base.B2i32(E == cW)&base.B2i32(t != cW) != 0 {
		at = aW
		goto e
	}
	cX = 0
	if base.B2i32(w == cX)&base.B2i32(aj != cX) != 0 {
		at = aW
		goto e
	}
	if w != 0 {
		goto bj
	}
	s = 0
bk:
	if t != -1 {
		goto bl
	}
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if cY != 0 {
		goto bm
	}
	ar = w
	as = 0
h:
	aC = ar - w + as
	if cU == 0 {
		goto bn
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = aC
bn:
	if aC < 0 {
		goto L
	}
	fl = *I(p.Add(a, u(aV)))
	if 0 < fl {
		goto L
	}
	if aj <= aC {
		goto bo
	}
	dE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+aC)), 0, 1))) = b(dE)
	fm = *I(p.Add(a, u(aV)))
	if fm == -124 {
		at = dE
		goto e
	}
bp:
	goto x
e:
	*I(p.Add(a, u(aV))) = at
	goto bp
bj:
	s = w + aj
	goto bk
f:
	dz = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	if dz == 0 {
		ar = f
		as = Y
		goto h
	}
	dA = dz
	bV = X
	aq = Y
bq:
	dB = bV + 2
	bb = dA & 65535
	if 127 < u(bb) {
		goto br
	}
	bc = aq + 1
q:
	bW = dB
	bX = bc
bs:
	dD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 2))))
	if dD != 0 {
		dA = dD
		bV = bW
		aq = bX
		goto bq
	}
	ar = f
	as = bX
	goto h
bl:
	dd = 0
	de = base.I32_div_s(s-w, i(3))
	if E != 0 {
		goto bt
	}
	L = dd
bu:
	df = (L - E) >> 1
	if de < df {
		goto bv
	}
	bG = df
bw:
	if 3 <= bG {
		goto bx
	}
	a5 = E
	bP = w
by:
	if u(L) <= u(a5) {
		dv = a5
		dw = bP
		goto bz
	}
	a6 = a5
	d = bP
bA:
	N = a6 + 2
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))))
	if 127 < u(C) {
		goto bB
	}
	if u(s) <= u(d) {
		dx = N
		goto M
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(C)
	du = N
bC:
	aB = d + 1
	al = du
r:
	if u(al) < u(L) {
		a6 = al
		d = aB
		goto bA
	}
	dv = al
	dw = aB
bz:
	am = dw
	an = dv
	ao = dd
k:
	if u(L) <= u(an) {
		ar = am
		as = ao
		goto h
	}
	a8 = an
	ap = ao
bD:
	bS = a8 + 2
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 2))))
	if 127 < u(a9) {
		goto bE
	}
	ba = ap + 1
s:
	bT = bS
	bU = ba
bF:
	if u(bT) < u(L) {
		a8 = bT
		ap = bU
		goto bD
	}
	ar = am
	as = bU
	goto h
bm:
	bD = E
	f = w
	K = cY
bG:
	R = bD + 2
	aX = K & 65535
	if 127 < u(aX) {
		goto bH
	}
	if u(f) < u(s) {
		goto bI
	}
	X = R
	Y = 1
	goto f
bJ:
	ar = az
	as = 0
	goto h
l:
	dc = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if dc != 0 {
		bD = aA
		f = az
		K = dc
		goto bG
	}
	goto bJ
N:
	az = f + 1
	aA = db
	goto l
bH:
	if 2047 < u(aX) {
		goto bK
	}
	cZ = 2
	if s-f < cZ {
		X = R
		Y = cZ
		goto f
	}
	eF = K&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(eF)
	eG = i(u(K)>>6) | 192
	*B(p.Add(a, u(f))) = b(eG)
	da = R
bL:
	az = f + 2
	aA = da
	goto l
bI:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(K)
	db = R
	goto N
bK:
	if 63487 < u((K+8192)&65535) {
		goto bM
	}
	c0 = 3
	if s-f < c0 {
		X = R
		Y = c0
		goto f
	}
	c1 = 63
	c2 = 128
	eH = K&c1 | c2
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(eH)
	eI = i(u(K)>>6)&c1 | c2
	*B(p.Add(a, v(u(f))+1)) = b(eI)
	eJ = i(u(K&61440)>>12) | 224
	*B(p.Add(a, u(f))) = b(eJ)
	c7 = R
bN:
	az = f + 3
	aA = c7
	goto l
bO:
	bE = 63
	bF = 128
	eP = o&bE | bF
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(eP)
	eQ = i(u(o)>>18) | 240
	*B(p.Add(a, u(f))) = b(eQ)
	eR = i(u(o)>>6)&bE | bF
	*B(p.Add(a, v(u(f))+2)) = b(eR)
	eS = i(u(o)>>12)&bE | bF
	*B(p.Add(a, v(u(f))+1)) = b(eS)
	az = f + 4
	aA = S
	goto l
bP:
	c9 = 1
	if s-f < c9 {
		X = S
		Y = c9
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(o)
	db = S
	goto N
bQ:
	c8 = 2
	if s-f < c8 {
		X = S
		Y = c8
		goto f
	}
	eN = o&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(eN)
	eO = i(u(o)>>6) | 192
	*B(p.Add(a, u(f))) = b(eO)
	da = S
	goto bL
bM:
	if aX&1024 != 0 {
		goto O
	}
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if c3&64512 != 56320 {
		goto O
	}
	o = aX<<10 + c3 + -56613888
	S = bD + 4
bR:
	if u(o) < 128 {
		goto bP
	}
	if u(o) < 2048 {
		goto bQ
	}
	if 55296 <= u(o) {
		goto bS
	}
	aY = 3
P:
	if s-f < aY {
		X = S
		Y = aY
		goto f
	}
	if 65535 < u(o) {
		goto bO
	}
	c5 = 63
	c6 = 128
	eK = o&c5 | c6
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(eK)
	eL = i(u(o)>>12) | 224
	*B(p.Add(a, u(f))) = b(eL)
	eM = i(u(o)>>6)&c5 | c6
	*B(p.Add(a, v(u(f))+1)) = b(eM)
	c7 = S
	goto bN
O:
	o = cV
	S = R
	goto bR
bS:
	if !(4293910528 <= u(o+-1114112)) {
		aY = 0
		goto P
	}
	if u(o) < 65536 {
		goto bT
	}
	c4 = 4
bU:
	aY = c4
	goto P
bT:
	c4 = 3
	goto bU
bx:
	eT = -17
	eU = -67
	eV = -65
	ak = E
	h = w
	aZ = bG
Q:
	bH = ak + 2
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	if 127 < u(A) {
		goto bV
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(A)
	bN = h + 1
R:
	a0 = bH
	a1 = bN
	a2 = aZ
S:
	if 1 < a2 {
		ak = a0
		h = a1
		aZ = a2 + -1
		goto Q
	}
	a3 = a0
	a4 = a1
bW:
	dj = base.I32_div_s(s-a4, i(3))
	dk = (L - a3) >> 1
	if dj < dk {
		goto bX
	}
	bO = dk
bY:
	if 3 <= bO {
		ak = a3
		h = a4
		aZ = bO
		goto Q
	}
	a5 = a3
	bP = a4
	goto by
bt:
	L = E + t<<1
	goto bu
bv:
	bG = de
	goto bw
bV:
	if !(2047 < u(A)) {
		eW = A&63 | 128
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))) = b(eW)
		eX = i(u(A)>>6) | 192
		*B(p.Add(a, u(h))) = b(eX)
		bN = h + 2
		goto R
	}
	if !(63487 < u((A+8192)&65535)) {
		dg = 63
		dh = 128
		eY = A&dg | dh
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))) = b(eY)
		eZ = i(u(A)>>12) | 224
		*B(p.Add(a, u(h))) = b(eZ)
		e0 = i(u(A)>>6)&dg | dh
		*B(p.Add(a, v(u(h))+1)) = b(e0)
		bN = h + 3
		goto R
	}
	bI = aZ + -1
	if bI == 0 {
		a3 = ak
		a4 = h
		goto bW
	}
	if A&1024 != 0 {
		goto bZ
	}
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 2))))
	if bJ&64512 == 56320 {
		bK = 63
		bL = 128
		e1 = bJ&bK | bL
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))) = b(e1)
		bM = A<<10 + bJ + -56613888
		e2 = i(u(bM)>>18) | 240
		*B(p.Add(a, u(h))) = b(e2)
		e3 = i(u(bM)>>6)&bK | bL
		*B(p.Add(a, v(u(h))+2)) = b(e3)
		e4 = i(u(bM)>>12)&bK | bL
		*B(p.Add(a, v(u(h))+1)) = b(e4)
		di = 4
		a0 = ak + di
		a1 = h + di
		a2 = bI
		goto S
	}
bZ:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))) = b(eU)
	*B(p.Add(a, v(u(h))+1)) = b(eV)
	*B(p.Add(a, u(h))) = b(eT)
	a0 = bH
	a1 = h + 3
	a2 = bI
	goto S
bX:
	bO = dj
	goto bY
M:
	am = d
	an = dx
	ao = 1
	goto k
bB:
	if 2047 < u(C) {
		goto b0
	}
	if s-d < 2 {
		dp = N
		goto T
	}
	e5 = C&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e5)
	e6 = i(u(C)>>6) | 192
	*B(p.Add(a, u(d))) = b(e6)
	dt = N
b1:
	aB = d + 2
	al = dt
	goto r
U:
	aB = d + 3
	al = ds
	goto r
b2:
	if 65535 < u(q) {
		goto b3
	}
	dq = 63
	dr = 128
	fc = q&dq | dr
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(fc)
	fd = i(u(q)>>12) | 224
	*B(p.Add(a, u(d))) = b(fd)
	fe = i(u(q)>>6)&dq | dr
	*B(p.Add(a, v(u(d))+1)) = b(fe)
	ds = U
	goto U
b4:
	fa = q&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(fa)
	fb = i(u(q)>>6) | 192
	*B(p.Add(a, u(d))) = b(fb)
	dt = U
	goto b1
b5:
	if s-d < 1 {
		dx = U
		goto M
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
	du = U
	goto bC
T:
	am = d
	an = dp
	ao = 2
	goto k
b0:
	if 63487 < u((C+8192)&65535) {
		goto b6
	}
	if 3 <= s-d {
		goto b7
	}
	am = d
	an = N
	ao = 3
	goto k
b6:
	if C&1024 != 0 {
		goto t
	}
	if u(L) <= u(N) {
		goto t
	}
	dn = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if dn&64512 != 56320 {
		goto t
	}
	q = C<<10 + dn + -56613888
	U = a6 + 4
b8:
	if u(q) < 128 {
		goto b5
	}
	if u(q) < 2048 {
		goto b9
	}
	if 55296 <= u(q) {
		goto ca
	}
	a7 = 3
V:
	if a7 <= s-d {
		goto b2
	}
	am = d
	an = U
	ao = a7
	goto k
b7:
	dl = 63
	dm = 128
	e7 = C&dl | dm
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e7)
	e8 = i(u(C)>>12) | 224
	*B(p.Add(a, u(d))) = b(e8)
	e9 = i(u(C)>>6)&dl | dm
	*B(p.Add(a, v(u(d))+1)) = b(e9)
	ds = N
	goto U
t:
	q = cV
	U = N
	goto b8
b9:
	if 2 <= s-d {
		goto b4
	}
	dp = U
	goto T
ca:
	if !(4293910528 <= u(q+-1114112)) {
		a7 = 0
		goto V
	}
	if u(q) < 65536 {
		goto cb
	}
	do = 4
cc:
	a7 = do
	goto V
cb:
	do = 3
	goto cc
b3:
	bQ = 63
	bR = 128
	ff = q&bQ | bR
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(ff)
	fg = i(u(q)>>18) | 240
	*B(p.Add(a, u(d))) = b(fg)
	fh = i(u(q)>>6)&bQ | bR
	*B(p.Add(a, v(u(d))+2)) = b(fh)
	fi = i(u(q)>>12)&bQ | bR
	*B(p.Add(a, v(u(d))+1)) = b(fi)
	aB = d + 4
	al = U
	goto r
bE:
	if !(2047 < u(a9)) {
		ba = ap + 2
		goto s
	}
	if a9&63488 != 55296 {
		ba = ap + 3
		goto s
	}
	if a9&1024 != 0 {
		goto W
	}
	if u(L) <= u(bS) {
		goto W
	}
	fj = i(*H(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 2))))
	if fj&64512 == 56320 {
		dy = 4
		bT = a8 + dy
		bU = ap + dy
		goto bF
	}
W:
	ba = ap + 3
	goto s
br:
	if !(2047 < u(bb)) {
		bc = aq + 2
		goto q
	}
	if bb&63488 != 55296 {
		bc = aq + 3
		goto q
	}
	if bb&1024 != 0 {
		goto cd
	}
	fk = i(*H(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 2))))
	if fk&64512 == 56320 {
		dC = 4
		bW = bV + dC
		bX = aq + dC
		goto bs
	}
cd:
	bc = aq + 3
	goto q
L:
	goto x
bo:
	if aC == aj {
		goto ce
	}
	dF = 15
cf:
	at = dF
	goto e
ce:
	dF = -124
	goto cf
aj:
	Fn9058(m, bd)
	a = m.M
	goto a
}
func Fn60870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, ac, c, d, z, ad, A, l, ae, C, n, o, D, af, ag, ah i
	var ai, E, aj, ak, F, al, am, q, r, e, G, s, an, K, ao, L i
	var N, ap, aq, O, ar, as, t, w, f, P, x, at, Q, au, R, S i
	var av, T, V, aw, ax, ay, az, aA, aB, W, y, aC, aD, aE, X i
	var Y, aF, aG, Z, aa, ab j
	g = 0
	ac = m.G0
	c = ac - 624
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 372, 4)))
	if z == g {
		n = g
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	A = z
	l = ad + 4
g:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if ae&64 != 0 {
		goto h
	}
	C = A + -1
	if C == 0 {
		n = g
		goto b
	}
	A = C
	l = l + 112
	goto g
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 436, 4)))
	D = Fn60818(m, l2, c+92, c+88, c+620)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D != 0 {
		X = D
		goto i
	}
	base.MemoryFill(m, c+32, i(0), i(56))
	Y = *J(p.Add(a, v(u(d))+288))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = Y
	aF = *J(p.Add(a, v(u(d))+280))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aF
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 86, 1))) = b(base.B2i32(ag == 0))
	aG = j(*U(p.Add(a, v(u(d))+296)))
	*J(p.Add(a, v(u(c))+64)) = Y * aG
	ah = *I(p.Add(a, v(u(d))+168))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*H(p.Add(a, v(u(c))+84)) = h(ai)
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 8)))
	aa = Z + -1
	if v(Z) < v(aa) {
		goto j
	}
	ab = aa
k:
	*J(p.Add(a, v(u(c))+56)) = ab
	E = *I(p.Add(a, v(u(l3))+64))
	aj = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400693, 1))))
	if aj != 1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+36)) = E
	ak = *I(p.Add(a, v(u(l3))+68))
	*I(p.Add(a, v(u(c))+32)) = ak
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 156, 4)))
	V = 9359917
	aw = Fn52070(m, c+96, l1, V, V, 260)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(d))+372))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4)))
	aB = *I(p.Add(a, v(u(c))+88))
	W = 0
	y = 2
	aC = Fn61016(m, aw, ay, az, aA, aB, W, W, c+32, o<<1&y|o&64|i(u(o)>>(uint(y)%32))&8|n|T&16|T<<(uint(y)%32)&4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, aE)
	a = m.M
	X = aC
i:
	m.G0 = c + 624
	return X
h:
	n = 128
	goto b
a:
	return 0
j:
	ab = 0
	goto k
l:
	if E == 0 {
		goto m
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1756, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 52, 4)))
	q = 1618
	r = 0
	e = -40
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 4)))
	if q < s {
		goto d
	}
	if G+s <= q {
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	K = 2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+(q-s)<<(uint(K)%32)+r<<(uint(K)%32))), 0, 4)))
	N = ao
o:
	*I(p.Add(a, v(u(c))+16)) = 750884
	Fn25222(m, F, 1, 1618, N, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
m:
	aq = *I(p.Add(a, v(u(l3))+68))
	if aq == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 1756, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 52, 4)))
	t = 1618
	w = 0
	f = -40
p:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 4)))
	if t < x {
		goto e
	}
	if P+x <= t {
		goto e
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	Q = 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+(t-x)<<(uint(Q)%32)+w<<(uint(Q)%32))), 0, 4)))
	S = au
q:
	*I(p.Add(a, u(c))) = 750754
	Fn25222(m, O, 1, 1618, S, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
r:
	N = 433701
	goto o
d:
	L = e + 4
	if L != 0 {
		r = G + r
		e = L
		goto n
	}
	goto r
f:
	S = 433701
	goto q
e:
	R = f + 4
	if R != 0 {
		w = P + w
		f = R
		goto p
	}
	goto f
	goto f
}
func Fn61388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, c, e, N, h, A, O, P, x, j, b, y, B, Q, C i
	var R, S, k, l, n, D, T, o, E, d, q, r, s, U, g, t i
	var V, W, X, Y, Z, w, z, G, H, J, aa, ab i
	var ac f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(N), ac)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	A = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = A
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto a
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	B = Fn9012(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = B
	if C == 0 {
		k = B
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, C, R<<2)
	a = m.M
	S = *I(p.Add(a, u(l0)))
	k = S
q:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto r
	}
	base.MemoryFill(m, k, i(0), y)
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto s
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 8
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto a
	}
	d = E
	q = l
	r = o
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto u
	}
	g = s & (b + -1)
f:
	if g != r {
		goto v
	}
	w = d
	z = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = z
		goto t
	}
a:
	return
h:
	K = Fn7927(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto c
	}
b:
	return
p:
	Fn9770(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto w
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, H, aa<<2)
	a = m.M
w:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
d:
	O = Fn7927(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = O
	goto l
j:
	A = h
	goto k
m:
	j = c
	goto n
s:
	if u(n) < u(b) {
		o = n
		goto e
	}
	T = base.I32_rem_u_s(n, b)
	o = T
	goto e
u:
	if u(s) < u(b) {
		g = s
		goto f
	}
	U = base.I32_rem_u_s(s, b)
	g = U
	goto f
v:
	t = k + g<<2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if V == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		z = g
		goto g
	}
	W = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = W
	X = *I(p.Add(a, u(t)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(d))) = Y
	Z = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = d
	w = q
	z = r
	goto g
}
func Fn61394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, c, e, N, h, A, O, P, x, j, b, y, B, Q, C i
	var R, S, k, l, n, D, T, o, E, d, q, r, s, U, g, t i
	var V, W, X, Y, Z, w, z, G, H, J, aa, ab i
	var ac f
	if l1 == 1 {
		c = 2
		goto c
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(N), ac)))
	if u(e) < 3 {
		goto d
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto d
	}
	if u(h) < 2 {
		goto j
	}
	A = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = A
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto a
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	if 1073741824 <= u(b) {
		goto p
	}
	y = b << 2
	B = Fn9012(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = B
	if C == 0 {
		k = B
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, C, R<<2)
	a = m.M
	S = *I(p.Add(a, u(l0)))
	k = S
q:
	*I(p.Add(a, v(u(l0))+4)) = b
	if y == 0 {
		goto r
	}
	base.MemoryFill(m, k, i(0), y)
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto s
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 8
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto a
	}
	d = E
	q = l
	r = o
t:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto u
	}
	g = s & (b + -1)
f:
	if g != r {
		goto v
	}
	w = d
	z = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = z
		goto t
	}
a:
	return
h:
	K = Fn7927(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto c
	}
b:
	return
p:
	Fn9770(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto w
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, H, aa<<2)
	a = m.M
w:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
d:
	O = Fn7927(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = O
	goto l
j:
	A = h
	goto k
m:
	j = c
	goto n
s:
	if u(n) < u(b) {
		o = n
		goto e
	}
	T = base.I32_rem_u_s(n, b)
	o = T
	goto e
u:
	if u(s) < u(b) {
		g = s
		goto f
	}
	U = base.I32_rem_u_s(s, b)
	g = U
	goto f
v:
	t = k + g<<2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if V == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		z = g
		goto g
	}
	W = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = W
	X = *I(p.Add(a, u(t)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(d))) = Y
	Z = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = d
	w = q
	z = r
	goto g
}
func Fn63011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, d, g, l, c, Q, R, r, S, h, s, T, t, f, n, V i
	var W, X, w, Y, x, y, z, Z, aa, A, ab, C, D, ac, ad, ae i
	var af, ag, ah, E, e i
	var ai, aj, F, ak, G, H, K, al, am, an, ao, k, L, o, N, ap j
	var aq, O, ar, as, at, q, au, av j
	P = m.G0
	d = P - 16
	m.G0 = d
	g = 134
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if u(c) < u(l) {
		e = g
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if u(l+Q<<8) <= u(c) {
		e = g
		goto a
	}
	if c == 0 {
		e = g
		goto a
	}
	if (c-l)&255 != 0 {
		e = g
		goto a
	}
	ai = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ai
	aj = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = aj
	F = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = F
	ak = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = ak
	R = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = R
	if F != 0 {
		goto d
	}
	r = 0
	S = m.G0
	h = S - 16
	m.G0 = h
	s = Fn9115(m, r, 1, h+8)
	a = m.M
	if s == r {
		goto e
	}
	T = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+28)), 0, 4))) = s
f:
	m.G0 = h + 16
	am = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	an = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	k = am*1000000000 + an
g:
	t = l0 + 72
	L = 0
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if o != L {
		goto h
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = N
	q = L
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = q
	n = c + 24
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if V != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+60)) = n
c:
	D = 128
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n+D)), 0, 4)))
	*I(p.Add(a, v(u(l0))+64)) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	Fn63355(m, ad, ae, l0+96, 64, l0+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto k
	}
	ag = i(*B(p.Add(a, v(u(c))+8)))
	if ag&8 == 0 {
		goto l
	}
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))) = b(ah)
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = av
	e = 0
a:
	m.G0 = d + 16
	return e
d:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	k = ao
	goto g
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	G = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	H = 1000000000
	K = base.I64_div_u_s(G, H)
	*J(p.Add(a, u(d))) = K
	al = G - K*H
	*U(p.Add(a, v(u(d))+8)) = u(al)
	goto f
h:
	f = *I(p.Add(a, v(u(l0))+12))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = (o - ap) * aq
	if k == 0 {
		O = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = O
		q = O
		goto b
	}
	ar = *J(p.Add(a, u(f)))
	as = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = (k - ar) * as
	at = *J(p.Add(a, v(u(f))+8))
	q = at * (k - o)
	goto b
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	X = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	if w != 0 {
		goto m
	}
	x = 0
n:
	y = *I(p.Add(a, v(u(c))+156))
	if u(x+-1) < u(W) {
		goto o
	}
	z = n
p:
	*I(p.Add(a, v(u(l0))+60)) = z
	if y == 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(c))+164))
	aa = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	if A != 0 {
		goto q
	}
	C = 0
r:
	if u(C+-1) < u(Z) {
		D = 136
		goto j
	}
	goto c
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1968, 4)))
	x = Y
	goto n
o:
	z = y
	goto p
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1968, 4)))
	C = ab
	goto r
k:
	return 0
l:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))) = b(E)
	e = E
	goto a
}
func Fn64354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, C, e, o, c, f, D, E, F, g, G, q, K, L, N, O i
	var P, Q, R, S, k, T, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, r, ao, ap, s, aq, ar, t i
	var w, x, as, at, au, av, aw, ax, ay, az, y i
	var d, aA, aB, l, z, A j
	_, _, _, _, _, _ = O, Z, ae, aj, ao, aq
	n = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if o == n {
		goto e
	}
	c = o
	f = l3 + 4
f:
	if l4 == 0 {
		goto g
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = D
h:
	switch q & 65535 {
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
	default:
	}
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if y != 0 {
		c = y
		f = f + 4
		goto f
	}
e:
	m.G0 = e + 16
	return 0
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(u(g)>>3))), 0, 1))))
	if i(u(G)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	q = g
	goto h
d:
	t = 0
	w = *I(p.Add(a, v(u(c))+12))
	if w == t {
		goto q
	}
	x = w + t
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	au = as | at
	*B(p.Add(a, u(x))) = b(au)
r:
	goto a
p:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004964, 4)))
	if s == 0 {
		goto d
	}
	aq = Fn10906(m, c, l0+1004708, s, 16044356)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
o:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004704, 4)))
	if r == 0 {
		goto d
	}
	ao = Fn10906(m, c, l0+1004608, r, 16044356)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
n:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004600, 8)))
	if l == 0 {
		goto d
	}
	z = 1000000
	A = base.I64_div_u_s(l, z)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l - A*z
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 144, 4)))
	m.T0[am].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004592, 4)))
	ah = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i, i) i)(m, c, l0+1004528, ag, 16044356)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004524, 4)))
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, c, l0+1004460, ab, 16044356)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004456, 4)))
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003432, W, 16044356)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
j:
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003428, 4))))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch Q + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	case 7:
		goto w
	}
c:
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003424, 4)))
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003360, K, 16044356)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto a
	}
b:
	return 0
w:
	V = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = d
	goto c
v:
	T = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = u(d)
	goto c
u:
	k = *I(p.Add(a, v(u(c))+4))
	aA = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(aA)
	aB = j(v(d) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(aB)
	*B(p.Add(a, u(k))) = b(d)
	goto c
t:
	S = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))) = h(d)
	goto c
s:
	R = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(d)
	goto c
q:
	av = i(*B(p.Add(a, v(u(c))+16)))
	if av != 1 {
		goto x
	}
	aw = 1
	*B(p.Add(a, v(u(c))+17)) = b(aw)
	ax = m.G1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = az
x:
	goto r
}
func Fn65519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aH, d, f, g, e, c, V, W, aI, k, X, t, aJ, Y, l, A i
	var Z, aa, C, ab, ac, ad, D, E, n, ae, af, aK, ag, ah, ai, aj i
	var ak, al, aL, F, aM, w, am, G, an, aN, J, ao, K, aO, aP, ap i
	var L, aQ, N, aq, O, ar, aR, P, as, Q, aS, aT, aU, R, o, at i
	var aV, au, av, aW, aw, q, x, y, z i
	var S, r, ax, ay, az, T, aA, aB, s, aC, aD, aE, U, aF, aG j
	aH = m.G0
	d = aH - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l4
	f = l1 + l2
	g = l3
	e = l4
	c = l1
e:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if V == 37 {
		goto f
	}
	if V == 0 {
		q = c
		goto a
	}
	if u(f) <= u(c) {
		q = c
		goto a
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(W)
	*H(p.Add(a, u(c))) = h(W)
	aI = i(*B(p.Add(a, u(g))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(aI)
	ai = g
g:
	x = ai
	y = e
	z = c + 4
b:
	g = x + 1
	e = y
	c = z
	goto e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
	m.G0 = d + 32
	return q - l1
c:
	if u(f-c) <= 63 {
		q = c
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if A != 100 {
		goto h
	}
	S = base.I64_extend_i32_s(aj)
	ak = 16
	al = d + ak
	aL = m.G0
	F = aL - ak
	m.G0 = F
	if -1 < S {
		r = S
		w = al
		goto i
	}
	aM = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(aM)
	r = 0 - S
	w = d + 17
i:
	am = Fn65655(m, F+15, r)
	a = m.M
	G = w + am
	if am&1 != 0 {
		goto j
	}
	J = G
	az = r
k:
	if u(J) <= u(w) {
		goto l
	}
	ao = J
	T = az
m:
	K = ao + -2
	aA = 100
	aB = base.I64_div_u_s(T, aA)
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(T-aB*aA)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))) = h(aO)
	if u(w) < u(K) {
		ao = K
		T = aB
		goto m
	}
l:
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aP)
	m.G0 = F + 16
n:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aU == 0 {
		aw = c
		goto o
	}
	R = d + 16
	o = c
p:
	at = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(at)
	*B(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 1))) = b(at)
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+3)), 0, 1))) = b(aV)
	au = o + 4
	av = R + 1
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aW != 0 {
		R = av
		o = au
		goto p
	}
	aw = au
o:
	x = l
	y = e + 4
	z = aw
	goto b
f:
	k = g + 2
q:
	X = k + -1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if u((t+-48)&255) < 10 {
		goto d
	}
	if u(t+-45) < 2 {
		goto d
	}
	if t != 108 {
		goto r
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	Y = aJ
	l = k
s:
	A = Y & 255
	switch A + -115 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto c
	default:
	}
	if A == 100 {
		goto c
	}
u:
	if c != f {
		goto v
	}
	q = f
	goto a
d:
	k = k + 1
	goto q
r:
	Y = t
	l = X
	goto s
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = e + 4
	if Z != 0 {
		goto w
	}
	C = 1428874
x:
	ab = Fn9478(m, C)
	a = m.M
	ac = f - c
	ad = 2
	if u(ab<<(uint(ad)%32)) < u(ac) {
		goto y
	}
	D = i(u(ac)>>(uint(ad)%32)) + -1
z:
	if D == 0 {
		x = l
		y = aa
		z = c
		goto b
	}
	E = C
	n = c
	ae = D
A:
	af = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(af)
	*B(p.Add(a, base.MemoryEA(m, v(u(n+2)), 0, 1))) = b(af)
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+3)), 0, 1))) = b(aK)
	ag = n + 4
	ah = ae + -1
	if ah != 0 {
		E = E + 1
		n = ag
		ae = ah
		goto A
	}
	x = l
	y = aa
	z = ag
	goto b
w:
	C = Z
	goto x
y:
	D = ab
	goto z
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 620756992
	ai = l
	goto g
h:
	s = base.I64_extend_i32_u(aj)
	ap = 16
	L = d + ap
	aQ = m.G0
	N = aQ - ap
	m.G0 = N
	if !(-1 < s) {
	}
	aq = Fn65655(m, N+15, s)
	a = m.M
	O = L + aq
	if aq&1 != 0 {
		goto B
	}
	P = O
	aE = s
C:
	if u(P) <= u(L) {
		goto D
	}
	as = P
	U = aE
E:
	Q = as + -2
	aF = 100
	aG = base.I64_div_u_s(U, aF)
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(U-aG*aF)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))) = h(aS)
	if u(L) < u(Q) {
		as = Q
		U = aG
		goto E
	}
D:
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aT)
	m.G0 = N + 16
	goto n
j:
	an = G + -1
	ax = 10
	ay = base.I64_div_u_s(r, ax)
	aN = base.I32_wrap_i64(r-ay*ax) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(aN)
	J = an
	az = ay
	goto k
B:
	ar = O + -1
	aC = 10
	aD = base.I64_div_u_s(s, aC)
	aR = base.I32_wrap_i64(s-aD*aC) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(aR)
	P = ar
	aE = aD
	goto C
}
func Fn65680(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var af, c, d, e, f, g, h, l, y, k, z, ag, n, A, ah, ai i
	var C, aj, D, E, F, ak, al, G, H, K, L, N, am, o, O, P i
	var Q, R, an, ao, S, ap, aq, T, ar, q, U, V, W, as i
	var X, Y, Z, r, at, s, au, aa, t, w, av, aw, ax, ab, x, ay j
	var ac, ad, ae j
	af = m.G0
	c = af - 64
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 8030 < u(d+-1969) {
		ae = 0
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	X = base.I64_extend_i32_u(f*60 + g)
	Y = *J(p.Add(a, base.MemoryEA(m, 0, 23988304, 8)))
	h = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, v(u(l0))+8))
	y = base.B2i32(4 < u(l)) & (base.B2i32(d == 9999) & base.B2i32(h == 1))
	if y != 0 {
		goto d
	}
	k = l
e:
	if h|d != 0 {
		goto f
	}
	D = 0
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = base.I64_extend_i32_u(e)*3600 + X + Y + base.I64_extend_i32_s(D)*86400 + -62167222800
	if y != 0 {
		goto h
	}
	Z = 0
i:
	E = c + 8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	if v(r+-67908586878892801) < 18310926899920143615 {
		goto j
	}
	F = 0
	Fn9574(m, r, F, c+40, c+44, F, c+48)
	a = m.M
	at = j(*I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4))))
	ak = Fn9578(m, r+at, E)
	a = m.M
	if -1 < ak {
		goto k
	}
j:
	al = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(al+28)), 0, 4))) = 61
k:
	s = Y
	G = 1
l:
	H = *I(p.Add(a, v(u(c))+8))
	K = *I(p.Add(a, v(u(c))+12))
	L = *I(p.Add(a, v(u(c))+16))
	if e != L {
		goto a
	}
	if f != K {
		goto a
	}
	if g == H {
		x = s
		goto b
	}
a:
	au = *J(p.Add(a, v(u(c))+56))
	N = 24
	am = *I(p.Add(a, v(u(c))+20))
	o = k - am
	if 1 < o {
		goto m
	}
	O = o * N
n:
	if o < -1 {
		goto o
	}
	P = O
p:
	aa = base.I64_extend_i32_s(g - H + (f-K)*60 + (e-L+P)*3600)
	*J(p.Add(a, v(u(c))+56)) = au + aa
	t = s + aa + 3600
	Q = c + 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	if v(w+-67908586878892801) < 18310926899920143615 {
		goto q
	}
	R = 0
	Fn9574(m, w, R, c+40, c+44, R, c+48)
	a = m.M
	av = j(*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 36, 4))))
	an = Fn9578(m, w+av, Q)
	a = m.M
	if -1 < an {
		goto r
	}
q:
	ao = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+28)), 0, 4))) = 61
r:
	if G&1 != 0 {
		s = t
		G = 0
		goto l
	}
	S = *I(p.Add(a, v(u(c))+16))
	if e == S {
		x = t
		goto b
	}
	ap = *I(p.Add(a, v(u(c))+8))
	aq = *I(p.Add(a, v(u(c))+12))
	T = 24
	ar = *I(p.Add(a, v(u(c))+20))
	q = k - ar
	if 1 < q {
		goto s
	}
	U = q * T
t:
	if q < -1 {
		goto u
	}
	V = U
v:
	W = g - ap + (f-aq)*60 + (e-S+V)*3600
	if W == -3600 {
		goto w
	}
	if W != 3600 {
		goto x
	}
	aw = *J(p.Add(a, v(u(c))+56))
	ab = aw + base.I64_extend_i32_u(f*-60-g+3600)
y:
	*J(p.Add(a, v(u(c))+56)) = ab
x:
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(as)
	x = t
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = x
	ay = *J(p.Add(a, v(u(c))+56))
	ac = ay + Z
	if v(ac) < 32536771200 {
		goto z
	}
	ad = 0
A:
	ae = ad
c:
	m.G0 = c + 64
	return ae
d:
	k = l + -2
	goto e
f:
	z = d*365 + h*31 + k + -31
	if 2 < u(h) {
		goto B
	}
	n = d + -1
	A = z
C:
	ah = base.I32_div_s(n, i(4))
	ai = base.I32_div_s(n, i(100))
	C = 3
	aj = base.I32_div_s(ai*C+C, i(-4))
	D = ah + A + aj
	goto g
B:
	ag = base.I32_div_s(h<<2+23, i(-10))
	n = d
	A = z + ag
	goto C
h:
	Z = 172800
	goto i
m:
	O = -24
	goto n
o:
	P = N
	goto p
w:
	ax = *J(p.Add(a, v(u(c))+56))
	ab = ax - X
	goto y
s:
	U = -24
	goto t
u:
	V = T
	goto v
z:
	ad = ac
	goto A
}
func Fn65928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, w, x, Q, n, R, o, S, q, T, f, r, y, U, s, c j
	var b, g, V, z, A, C, W, D, E, F, X, G, H, t, K, Y i
	var L, N, h, k, l, Z, O, P, d i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	w = *J(p.Add(a, u(l0)))
	if u(l2) < 4 {
		r = w
		h = 0
		goto d
	}
	x = w
	b = 0
e:
	g = l1 + b
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(V<<3)), 14727824, 8)))
	n = Q + x<<1
	if n&e != 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	A = 1
	C = z + A
	*I(p.Add(a, u(l4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+z<<2)), 0, 4))) = b + A
	if C == 64 {
		goto g
	}
f:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 1))))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(W<<3)), 14727824, 8)))
	o = R + n<<1
	if o&e != 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	E = D + 1
	*I(p.Add(a, u(l4))) = E
	F = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+D<<(uint(F)%32))), 0, 4))) = b + F
	if E == 64 {
		goto i
	}
h:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+2)), 0, 1))))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 14727824, 8)))
	q = S + o<<1
	if q&e != 0 {
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	H = G + 1
	*I(p.Add(a, u(l4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+G<<2)), 0, 4))) = b + 3
	if H == 64 {
		goto k
	}
j:
	t = b + 4
	K = 3
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+K)), 0, 1))))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(Y<<(uint(K)%32))), 14727824, 8)))
	f = T + q<<1
	if f&e != 0 {
		goto l
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	N = L + 1
	*I(p.Add(a, u(l4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+L<<2)), 0, 4))) = t
	if N == 64 {
		goto m
	}
l:
	if u(b+7) < u(l2) {
		x = f
		b = t
		goto e
	}
	r = f
	h = t
d:
	if u(l2) <= u(h) {
		c = r
		d = h
		goto a
	}
	y = r
	k = h
n:
	l = k + 1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 1))))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 14727824, 8)))
	s = U + y<<1
	if s&e != 0 {
		goto o
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	P = O + 1
	*I(p.Add(a, u(l4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+O<<2)), 0, 4))) = l
	if P == 64 {
		goto c
	}
	if u(l) < u(l2) {
		goto b
	}
c:
	c = s
	d = k + 1
a:
	*J(p.Add(a, u(l0))) = c
	return d
m:
	c = f
	d = b + 4
	goto a
k:
	c = q
	d = b + 3
	goto a
i:
	c = o
	d = b + 2
	goto a
g:
	c = n
	d = b + 1
	goto a
b:
	y = s
	k = l
	goto n
o:
	if u(l2) <= u(l) {
		goto c
	}
	goto b
	goto b
}
func Fn66002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, h, t, w, x, d, k, y, z, A, C, e, l, D, E i
	var F, G, n, o, H, K, L, q, r, N, O, P, c, Q, R i
	var f, S, g j
	s = l4 - l3
	switch i(j(i(1)<<(uint(s)%32)) + j(i(-1))) {
	case 0:
		if l1 == l2 {
		} else {
			n = l0
			o = l1
			for {
				H = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
				if l6 == 1 {
					K = H
				} else {
					K = H<<8 | l5
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = K | (l6<<24 + l3<<16)
				L = o + 1
				if L != l2 {
					n = n + 4
					o = L
					continue
				}
				break
				break
			}
		}
	case 1:
		if l1 == l2 {
		} else {
			e = l0
			l = l1
			for {
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
				if l6 == 1 {
					E = D
				} else {
					E = D<<8 | l5
				}
				F = E | (l6<<24 + l3<<16)
				*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = F
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = F
				G = l + 1
				if G != l2 {
					e = e + 8
					l = G
					continue
				}
				break
				break
			}
		}
	default:
		if l1 == l2 {
		} else {
			q = l0
			r = l1
			for {
				N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
				if l6 == 1 {
					O = N
				} else {
					O = N<<8 | l5
				}
				g = base.I64_extend_i32_u(O|(l6<<24+l3<<16)) * 4294967297
				P = i(j(q) + j(i(4)<<(uint(s&31)%32)))
				c = q
				for {
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
					*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
					*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = g
					*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
					Q = c + 32
					if Q != P {
						c = Q
						continue
					}
					break
					break
				}
				R = r + 1
				if R != l2 {
					q = P
					r = R
					continue
				}
				break
				break
			}
		}
	case 3:
		if l1 == l2 {
		} else {
			d = l0
			k = l1
			for {
				y = 8
				z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
				if l6 == 1 {
					A = z
				} else {
					A = z<<(uint(y)%32) | l5
				}
				S = base.I64_extend_i32_u(A|(l6<<24+l3<<16)) * 4294967297
				*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = S
				*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = S
				C = k + 1
				if C != l2 {
					d = d + 16
					k = C
					continue
				}
				break
				break
			}
		}
	case 7:
		if l1 == l2 {
		} else {
			b = l0
			h = l1
			for {
				t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
				if l6 == 1 {
					w = t
				} else {
					w = t<<8 | l5
				}
				f = base.I64_extend_i32_u(w|(l6<<24+l3<<16)) * 4294967297
				*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
				*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
				*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
				x = h + 1
				if x != l2 {
					b = b + 32
					h = x
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn66094(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, w, ah, ai, aj, x, ak, b, c, al, bt, am, bu, an, y, ao i
	var z, bv, ap, bw, aq, A, ar, B, bx, as, by, at, C, au, D, bz i
	var av, bA, aw, E, ax, F, G, h, ay, az, bB, aA, aB, k, aC, aD i
	var aE, H, aF, aG, aH, aI, K, aJ, d, f, aK, bC, aL, bD, aM, L i
	var aN, N, bE, aO, bF, aP, O, aQ, P, bG, aR, bH, aS, Q, aT, R i
	var bI, aU, bJ, aV, T, aW, l, aX, aY, bK, aZ, a0, n, a1, a2, a3 i
	var V, a4, a5, a6, a7, W, a8, e, o, a9, bL, ba, bM, bb, X, bc i
	var Y, bN, bd, bO, be, Z, bf, aa, bP, q, bg, bh, bQ, bi, bj, r i
	var bk, bl, s, g, bR, bm, bS, bn, ab, bo, ac, ad, ae, t, bp, bq i
	var bT, br, bs, af i
	var bU, bV, bW, bX, bY j
	ag = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if w == ag {
		aE = ag
	} else {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if ah != 0 {
			ai = ah + 4
		} else {
			ai = 0
		}
		aj = w
		x = ai
		ak = w << 2
		for {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			if c&63 != 0 {
				al = 0
				if c&1 == al {
					z = al
				} else {
					bt = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
					am = bt & -4
					bu = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
					an = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 11, 1))))
					if an < 0 {
						y = bu
					} else {
						y = an
					}
					ao = 1
					z = y + i(u((base.I32_clz(y|ao)^31)*9+73)>>6) + ao
				}
				if c&2 == 0 {
					B = z
				} else {
					bv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
					ap = bv & -4
					bw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
					aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap)), 11, 1))))
					if aq < 0 {
						A = bw
					} else {
						A = aq
					}
					ar = 1
					B = z + A + i(u((base.I32_clz(A|ar)^31)*9+73)>>6) + ar
				}
				if c&4 == 0 {
					D = B
				} else {
					bx = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
					as = bx & -4
					by = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
					at = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 11, 1))))
					if at < 0 {
						C = by
					} else {
						C = at
					}
					au = 1
					D = B + C + i(u((base.I32_clz(C|au)^31)*9+73)>>6) + au
				}
				if c&8 == 0 {
					F = D
				} else {
					bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
					av = bz & -4
					bA = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
					aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(av)), 11, 1))))
					if aw < 0 {
						E = bA
					} else {
						E = aw
					}
					ax = 1
					F = D + E + i(u((base.I32_clz(E|ax)^31)*9+73)>>6) + ax
				}
				if c&16 == 0 {
					G = F
				} else {
					bU = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
					G = i(u((base.I32_wrap_i64(base.I64_clz(bU|1))^63)*9+137)>>6) + F
				}
				if c&32 == 0 {
					h = G
				} else {
					bV = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
					h = i(u((base.I32_wrap_i64(base.I64_clz(bV|1))^63)*9+137)>>6) + G
				}
			} else {
				h = 0
			}
			ay = *I(p.Add(a, v(u(b))+4))
			if ay&1 == 0 {
				k = h
			} else {
				az = ay & -2
				bB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
				aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(az)), 15, 1))))
				if aA < 0 {
					aB = bB
				} else {
					aB = aA
				}
				k = aB + h
			}
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(k))
			aC = k + aj + i(u((base.I32_clz(k|1)^31)*9+73)>>6)
			aD = ak + -4
			if aD != 0 {
				aj = aC
				x = x + 4
				ak = aD
				continue
			}
			break
			break
		}
		aE = aC
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aF = H + aE
	if H == 0 {
		a3 = aF
	} else {
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		if aG != 0 {
			aH = aG + 4
		} else {
			aH = 0
		}
		aI = aF
		K = aH
		aJ = H << 2
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
			f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			if f&15 != 0 {
				aK = 0
				if f&1 == aK {
					N = aK
				} else {
					bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
					aL = bC & -4
					bD = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
					aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(aL)), 11, 1))))
					if aM < 0 {
						L = bD
					} else {
						L = aM
					}
					aN = 1
					N = L + i(u((base.I32_clz(L|aN)^31)*9+73)>>6) + aN
				}
				if f&2 == 0 {
					P = N
				} else {
					bE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
					aO = bE & -4
					bF = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
					aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(aO)), 11, 1))))
					if aP < 0 {
						O = bF
					} else {
						O = aP
					}
					aQ = 1
					P = N + O + i(u((base.I32_clz(O|aQ)^31)*9+73)>>6) + aQ
				}
				if f&4 == 0 {
					R = P
				} else {
					bG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
					aR = bG & -4
					bH = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
					aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(aR)), 11, 1))))
					if aS < 0 {
						Q = bH
					} else {
						Q = aS
					}
					aT = 1
					R = P + Q + i(u((base.I32_clz(Q|aT)^31)*9+73)>>6) + aT
				}
				if f&8 == 0 {
					l = R
				} else {
					bI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
					aU = bI & -4
					bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
					aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(aU)), 11, 1))))
					if aV < 0 {
						T = bJ
					} else {
						T = aV
					}
					aW = 1
					l = R + T + i(u((base.I32_clz(T|aW)^31)*9+73)>>6) + aW
				}
			} else {
				l = 0
			}
			aX = *I(p.Add(a, v(u(d))+4))
			if aX&1 == 0 {
				n = l
			} else {
				aY = aX & -2
				bK = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
				aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aY)), 15, 1))))
				if aZ < 0 {
					a0 = bK
				} else {
					a0 = aZ
				}
				n = a0 + l
			}
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(n))
			a1 = n + aI + i(u((base.I32_clz(n|1)^31)*9+73)>>6)
			a2 = aJ + -4
			if a2 != 0 {
				aI = a1
				K = K + 4
				aJ = a2
				continue
			}
			break
			break
		}
		a3 = a1
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	a4 = V + a3
	if V == 0 {
		s = a4
	} else {
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
		if a5 != 0 {
			a6 = a5 + 4
		} else {
			a6 = 0
		}
		a7 = a4
		W = a6
		a8 = V << 2
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			if o&7 != 0 {
				a9 = 0
				if o&1 == a9 {
					Y = a9
				} else {
					bL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
					ba = bL & -4
					bM = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
					bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(ba)), 11, 1))))
					if bb < 0 {
						X = bM
					} else {
						X = bb
					}
					bc = 1
					Y = X + i(u((base.I32_clz(X|bc)^31)*9+73)>>6) + bc
				}
				if o&2 == 0 {
					aa = Y
				} else {
					bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
					bd = bN & -4
					bO = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
					be = i(*S(p.Add(a, base.MemoryEA(m, v(u(bd)), 11, 1))))
					if be < 0 {
						Z = bO
					} else {
						Z = be
					}
					bf = 1
					aa = Y + Z + i(u((base.I32_clz(Z|bf)^31)*9+73)>>6) + bf
				}
				if o&4 == 0 {
					q = aa
				} else {
					bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
					q = i(u((base.I32_clz(bP|1)^31)*9+137)>>6) + aa
				}
			} else {
				q = 0
			}
			bg = *I(p.Add(a, v(u(e))+4))
			if bg&1 == 0 {
				r = q
			} else {
				bh = bg & -2
				bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
				bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(bh)), 15, 1))))
				if bi < 0 {
					bj = bQ
				} else {
					bj = bi
				}
				r = bj + q
			}
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(r))
			bk = r + a7 + i(u((base.I32_clz(r|1)^31)*9+73)>>6)
			bl = a8 + -4
			if bl != 0 {
				a7 = bk
				W = W + 4
				a8 = bl
				continue
			}
			break
			break
		}
		s = bk
	}
	g = *I(p.Add(a, v(u(l0))+8))
	if g&15 == 0 {
		t = s
	} else {
		if g&1 == 0 {
			ac = s
		} else {
			bR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
			bm = bR & -4
			bS = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
			bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(bm)), 11, 1))))
			if bn < 0 {
				ab = bS
			} else {
				ab = bn
			}
			bo = 1
			ac = s + ab + i(u((base.I32_clz(ab|bo)^31)*9+73)>>6) + bo
		}
		if g&2 == 0 {
			ad = ac
		} else {
			bW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
			ad = i(u((base.I32_wrap_i64(base.I64_clz(bW|1))^63)*9+137)>>6) + ac
		}
		if g&4 == 0 {
			ae = ad
		} else {
			bX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
			ae = i(u((base.I32_wrap_i64(base.I64_clz(bX|1))^63)*9+137)>>6) + ad
		}
		if g&8 == 0 {
			t = ae
		} else {
			bY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
			t = i(u((base.I32_wrap_i64(base.I64_clz(bY|1))^63)*9+137)>>6) + ae
		}
	}
	bp = *I(p.Add(a, v(u(l0))+4))
	if bp&1 == 0 {
		af = t
	} else {
		bq = bp & -2
		bT = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 4)))
		br = i(*S(p.Add(a, base.MemoryEA(m, v(u(bq)), 15, 1))))
		if br < 0 {
			bs = bT
		} else {
			bs = br
		}
		af = bs + t
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(af))
	return af
}
func Fn66491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, k, T, l, n, o, q, r, s, t, w, d, x, y, f i
	var z, U, A, C, D, E, c, V i
	var F, G, K, L, N, O, P, Q, R, S j
	if 99 < u(l0) {
		if 9999 < u(l0) {
			if 99999999 < u(l0) {
				w = 100000000
				d = base.I32_div_u_s(l0, w)
				x = 10
				y = i(u(d*103) >> (uint(x) % 32))
				f = 8
				z = (d + -10) >> (uint(f) % 32)
				U = i(u((y*16777206+d)<<(uint(f)%32)|y+12336) >> (uint(z&f) % 32))
				*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(U)
				A = l1 + z
				C = l0 - d*w
				D = 10000
				E = base.I32_div_u_s(C, D)
				P = base.I64_extend_i32_u(C-E*D)<<32 | base.I64_extend_i32_u(E)
				Q = j(v(P*10486)>>20) & 545460846719
				R = (Q*281474976710556+P)<<16 + Q
				S = j(v(R*103)>>10) & 4222189076152335
				*J(p.Add(a, base.MemoryEA(m, v(u(A+2)), 0, 8))) = (S*72057594037927926+R)<<8 + S + 3472328296227680304
				c = A + x
			} else {
				s = 10000
				t = base.I32_div_u_s(l0, s)
				F = base.I64_extend_i32_u(l0-t*s)<<32 | base.I64_extend_i32_u(t)
				G = j(v(F*10486)>>20) & 545460846719
				K = (G*281474976710556+F)<<16 + G
				L = j(v(K*103)>>10) & 4222189076152335
				N = (L*72057594037927926+K)<<8 + L
				O = base.I64_ctz(N)
				*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = j(v(N+3472328296227680304) >> (uint(O&56) % 64))
				c = l1 - i(u(base.I32_wrap_i64(O))>>3) + 8
			}
		} else {
			l = i(u(l0*10486) >> 20)
			n = (l*-100+l0)<<16 | l
			o = i(u(n*103)>>10) & 983055
			q = (o*16777206+n)<<8 + o
			r = base.I32_ctz(q)
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(u(q+808464432) >> (uint(r&24) % 32))
			c = l1 - i(u(r)>>3) + 4
		}
	} else {
		g = i(u(l0*103) >> 10)
		e = 8
		k = (l0 + -10) >> (uint(e) % 32)
		T = i(u((g*16777206+l0)<<(uint(e)%32)+g+12336) >> (uint(k&e) % 32))
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(T)
		c = l1 + k + 2
	}
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(V)
	return c
}
