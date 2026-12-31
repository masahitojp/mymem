package p214

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p213"
	"sync/atomic"
	p "unsafe"
)

func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, f, t, b, w, x, y, g, z, A, B, C, D, l, E i
	var h, F, G, H, n, J, K, L, N, O, P, j, Q, o, R, S i
	var T, U, e, q, V, W, k, X, Y, Z, aa, c, d, ab, ac i
	_ = ab
	if l1 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531860, 177, 408234)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = f
	d = 0
b:
	ab = Fn1260(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return c
d:
	b = Fn1259(m, 9376888)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 531860, 183, 408234)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 524295, g, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = g
		d = 0
		goto b
	}
a:
	return 0
e:
	A = Fn1277(m, b, 108, 3, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 < A {
		goto f
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 531860, 188, 408234)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 20, 524290, l, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	d = b
	goto b
f:
	switch l2 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531860, 208, 408234)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 20, 124, j, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = j
	d = b
	goto b
c:
	if e != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 531860, 212, 408234)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 20, q, k, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = k
	d = b
	goto b
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 560, 4)))
	T = Fn5572(m, b, 0, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	q = 524301
	goto c
g:
	h = 0
	if l0 == h {
		c = h
		d = b
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if F != 0 {
		c = h
		d = b
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3688, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3692, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 560, 4)))
	L = Fn4230(m, b, 0, G, H, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	q = 524297
	goto c
i:
	Y = Fn429(m, l0, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn3229(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Y
	d = b
	goto b
}
func Fn563(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, e, o, G, H, q, J, K, r, s, L, N, O, g, t, w i
	var k, x, y, z, f, P, Q, R, S, T, U, V, W, X, Y, d i
	var Z, aa, b, ab, ac, ad, c, ae, af, ag, ah, ai, l, aj, ak, al i
	var n, h, j, A, C, D, am, an, ao, ap, aq, E i
	_ = ak
	F = m.G0
	e = F - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if H == 2 {
		g = 80
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+604))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 1))))
	if J&20 == 0 {
		goto g
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	if K == 256 {
		goto h
	}
	r = 80
i:
	g = r
e:
	t = Fn361(m, l0)
	a = m.M
	w = 0
	if w < t {
		goto j
	}
	k = w
k:
	x = 5
	if k < x {
		goto l
	}
	y = x
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 9361648, 4)))
	if z < g {
		goto n
	}
	f = z
o:
	if f < 192 {
		goto p
	}
	P = Fn1355(m, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
b:
	if d == 0 {
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 560, 4)))
	b = Fn3349(m, Z, 890277, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	ac = Fn3293(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 1 {
		n = b
		goto d
	}
	c = Fn3798(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		n = b
		goto d
	}
	af = Fn3806(m, c, 253066, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		h = c
		j = b
		goto c
	}
	ah = Fn3804(m, c, 356819, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		h = c
		j = b
		goto c
	}
	l = Fn3811(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if l == 0 {
		h = c
		j = b
		goto c
	}
	ak = Fn3295(m, b, e+12, 132, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = c
	C = b
	D = l
q:
	Fn3882(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn3799(m, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn3351(m, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn1363(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(e))+12))
	E = aq
r:
	m.G0 = e + 16
	return E
g:
	s = *I(p.Add(a, v(u(l0))+708))
	if s != 0 {
		goto s
	}
	E = 0
	goto r
h:
	r = 128
	goto i
s:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	N = Fn3221(m, L)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = N
		goto e
	}
a:
	return 0
p:
	if f < 152 {
		goto t
	}
	R = Fn1354(m, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = R
	goto b
j:
	k = t
	goto k
l:
	y = k
	goto m
n:
	f = g
	goto o
t:
	if f < 128 {
		goto u
	}
	T = Fn1353(m, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto b
u:
	if f < 112 {
		goto v
	}
	V = Fn1352(m, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
	goto b
v:
	X = Fn1351(m, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto b
c:
	A = h
	C = j
	D = 0
	goto q
d:
	h = 0
	j = n
	goto c
f:
	n = 0
	goto d
}
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, k, l, c, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch e + -21 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 16:
		goto j
	case 17:
		goto k
	case 18:
		goto l
	case 19:
		goto m
	case 20:
		goto n
	case 23:
		goto o
	case 25:
		goto p
	case 29:
		goto q
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn2573(m, 523954, 1118, 425756)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = 0
	Fn863(m, l0, 80, 236, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
a:
	return 1
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 338
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 357
	goto a
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 20
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 337
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 22
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 356
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 355
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 14
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 354
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 353
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 352
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 15
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 336
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 351
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 350
	goto a
c:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 349
	goto a
l:
	j = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 257
	if l&8 != 0 {
		goto r
	}
	c = 331
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	goto a
b:
	return 0
r:
	c = 330
	goto s
}
func Fn1278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, w, x, k, y, l, z, A, B, n, C, D, E, d, o i
	var F, G, H, K, q, L, N, O, e, P, f, Q, R, g, S, T i
	var h, r, U, V, s, W, c i
	var X j
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	if l0 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531277, 500, 104242)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 32, 786690, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = -1
b:
	m.G0 = b + 16
	return c
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if z != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531277, 504, 104242)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 32, 121, n, n)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = -2
		goto b
	}
a:
	return 0
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if D != 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if E == 0 {
		goto h
	}
g:
	d = 0
	o = Fn1261(m, l0, 4, l1, d, d, d, 1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o < 1 {
		c = o
		goto b
	}
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if G != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 531277, 515, 104242)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 32, 120, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
i:
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	e = m.T0[O].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 1 <= e {
		goto j
	}
	f = e
k:
	Q = *I(p.Add(a, v(u(l0))+8))
	if Q != 0 {
		goto l
	}
	R = *I(p.Add(a, v(u(l0))+12))
	if R == 0 {
		h = f
		goto m
	}
l:
	g = 0
	S = Fn1261(m, l0, 132, l1, g, g, g, f, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
m:
	if h < 1 {
		c = h
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	if -1 < r {
		c = r
		goto b
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 531277, 533, 104242)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 32, 102, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
j:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	*I(p.Add(a, v(u(b))+12)) = e
	*J(p.Add(a, v(u(l0))+64)) = X + base.I64_extend_i32_u(e)
	f = 1
	goto k
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, A, h, f, j, C, D, k, l, d, n, E, F, o, G, q i
	var H, r, e, c, s, t, w, J, x, y, K, L, z, g i
	b = Fn2550(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if b == 0 {
		return 0
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 580, 4)))
	f = *I(p.Add(a, v(u(b))+576))
	if h == f {
		g = 0
		goto a
	}
	j = 2
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+f<<(uint(j)%32))), 0, 1))))
	if C&j == 0 {
		goto d
	}
	Fn2534(m, b, f, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(b))+576))
	if 0 < k {
		goto e
	}
	l = 15
f:
	*I(p.Add(a, v(u(b))+576)) = l
	goto c
b:
	return 0
a:
	return g
g:
	o = b + 128
	if l0 != 2 {
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o+f<<2)), 0, 4)))
	e = G
	c = f
	s = 0
i:
	if l1 == 0 {
		goto j
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2+384)), 0, 4)))
	if t != 0 {
		goto k
	}
	w = 9359917
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = w
j:
	if l2 == 0 {
		goto m
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2+448)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = J
m:
	if l3 == 0 {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2+512)), 0, 4)))
	if x != 0 {
		goto o
	}
	y = 9359917
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = y
n:
	if l5 == 0 {
		goto q
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2+320)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = K
q:
	if l4 != 0 {
		goto r
	}
	if s == 0 {
		g = e
		goto a
	}
	Fn2535(m, b, c, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	return e
d:
	d = base.I32_rem_s(h+1, i(16))
	n = 2
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+d<<(uint(n)%32))), 0, 1))))
	if E&n == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+580)) = d
	Fn2534(m, b, d, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
e:
	l = k + -1
	goto f
h:
	q = o + d<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if l0 != 0 {
		r = 0
		goto s
	}
	*I(p.Add(a, u(q))) = 0
	*I(p.Add(a, v(u(b))+580)) = d
	r = 1
s:
	e = H
	c = d
	s = r
	goto i
k:
	w = t
	goto l
o:
	y = x
	goto p
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2+192)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = z
	if z != 0 {
		g = e
		goto a
	}
	*I(p.Add(a, u(l4))) = 9359917
	if l5 == 0 {
		g = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	g = e
	goto a
}
func Fn2845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, z, l, n, c, o, A, X, C, q, d, D, Y, Z, aa, ab i
	var E, ac, F, b, ad, ae, G, J, e, r, f, K, s, L, t, N i
	var af, O, ag, w, P, Q, R, T, U, ah, V, g, ai, h, x, aj i
	var y, W, ak, al, am, j i
	if l1 == 0 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if k == 0 {
		j = k
		goto c
	}
	if k != 45 {
		l = l1
		n = 0
		goto e
	}
	z = 1
	l = l1 + z
	n = z
e:
	c = 7
	o = 0
f:
	if c == 536870919 {
		goto a
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+c+-7)), 0, 1))))
	if 127 < u(A) {
		C = 0
		goto g
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(A<<1)), 9500240, 2))))
	C = base.B2i32(16&X != 0)
g:
	if C == 0 {
		goto h
	}
	c = c + 1
	o = o + 4
	goto f
c:
	return j
a:
	j = 0
	goto c
h:
	if c == 7 {
		goto a
	}
	q = n + c + -7
	if l0 == 0 {
		j = q
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		goto i
	}
	D = Fn1365(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if D != 0 {
		b = D
		goto d
	}
	goto a
d:
	ad = Fn2846(m, b, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto j
	}
	G = c + -7
	J = i(u(c) >> 3)
	e = G
	r = G + l
	f = 0
k:
	if f == J {
		goto l
	}
	K = 8
	if u(e) < u(K) {
		goto m
	}
	s = K
n:
	L = s + 1
	t = r - s
	N = 0
o:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	O = (af + -48) & 255
	if 54 < u(O) {
		w = -1
		goto p
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(O<<2)), 9514244, 4)))
	w = ag
p:
	P = 0
	if P < w {
		goto q
	}
	Q = P
r:
	R = Q | N<<4
	T = 1
	U = L + -1
	if u(T) < u(U) {
		L = U
		t = t + T
		N = R
		goto o
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+f<<2)), 0, 4))) = R
	V = -8
	e = e + V
	r = r + V
	f = f + 1
	goto k
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if Z&2 == 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn2573(m, 521704, 151, 296243)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	E = 0
	Fn2574(m, 3, 524550, E, E)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return 0
	}
b:
	return 0
s:
	F = 0
	*I(p.Add(a, v(u(d))+4)) = F
	*I(p.Add(a, v(u(d))+12)) = F
	b = d
	goto d
j:
	al = *I(p.Add(a, u(l0)))
	if al != 0 {
		goto a
	}
	Fn1363(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = J
	g = *I(p.Add(a, v(u(b))+4))
	if g < 1 {
		W = g
		goto t
	}
	ai = *I(p.Add(a, u(b)))
	h = g
	x = g<<2 + ai + -4
u:
	if 1 <= h {
		goto v
	}
	y = 0
w:
	*I(p.Add(a, v(u(b))+4)) = y
	W = y
t:
	if W != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
x:
	*I(p.Add(a, u(l0))) = b
	ak = *I(p.Add(a, v(u(b))+4))
	if ak == 0 {
		j = q
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	return q
m:
	s = e
	goto n
q:
	Q = w
	goto r
v:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aj != 0 {
		y = h
		goto w
	}
	h = h + -1
	x = x + -4
	goto u
}
func Fn2906(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, c, d, y, z, A, B, C, q, D, E, F, e, G i
	var H, J, h, K, r, s, L, N, O, P, j, Q, R, S, k, T i
	var U, V, l, W, f, g, X, n, o, Y, t i
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if x == 0 {
		goto d
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	d = Fn2898(m, l0, 135, 831768, 256934, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		f = c
		g = d
		goto b
	}
	z = Fn2852(m, d, b+12, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		f = c
		g = d
		goto b
	}
	B = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+4)) = B
	C = *I(p.Add(a, v(u(b))+8))
	q = Fn1085(m, 0, b+4, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, E, 520500, 149)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q == 0 {
		f = c
		g = d
		goto b
	}
	n = q
	o = d
c:
	Fn2885(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = n
e:
	m.G0 = b + 16
	return t
b:
	Fn1088(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	o = g
	goto c
d:
	e = Fn1087(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 520500, 155, 1032508)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 524301, h, h)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		t = h
		goto e
	}
a:
	return 0
f:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if s == 0 {
		goto h
	}
	L = m.T0[s].(func(*base.Module, i, i) i)(m, e, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	n = e
	o = 0
	goto c
g:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 520500, 170, 1032508)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 118, l, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = e
	g = l
	goto b
h:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 520500, 166, 1032508)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 144, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = e
	g = k
	goto b
i:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 520500, 162, 1032508)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 146, j, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = e
	g = j
	goto b
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, l, n, C, D, E, F, G, H, J, K, o, L, t, w i
	var e, N, f, O, q, P, Q, R, S, d, T, U, V, W, X, Y i
	var x, Z, aa, ab, g, ac, ad, ae, af, ag, ah, r, ai, y, z, h i
	var aj, j, ak, s, al, am, an, ao, k, A, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, c i
	_, _, _, _, _, _ = W, Y, aq, av, aB, aG
	B = m.G0
	b = B - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+56))
	if n == l1 {
		c = l
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if C != D {
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if E == F {
		c = l
		goto a
	}
j:
	G = *I(p.Add(a, v(u(l0))+32))
	H = Fn9558(m, G)
	a = m.M
	if base.B2i32(H == 0) == 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if J != K {
		goto d
	}
	o = 0
	L = *I(p.Add(a, v(u(l0))+68))
	t = Fn4797(m, L)
	a = m.M
	if o < t {
		goto k
	}
	w = o
l:
	e = o
m:
	if w != e {
		goto n
	}
	d = 0
e:
	if d == 0 {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if T == 0 {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	V = *I(p.Add(a, v(u(l0))+32))
	W = Fn9562(m, V)
	a = m.M
	c = U
a:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto a
d:
	X = *I(p.Add(a, v(u(l0))+32))
	Y = Fn9562(m, X)
	a = m.M
	x = *I(p.Add(a, v(u(l0))+56))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	if Z == 0 {
		goto c
	}
	aa = Fn2962(m, x, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+4)) = l1
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	ac = Fn2959(m, l0, l2, 751, b+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		c = g
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+32))
	af = Fn9564(m, ae)
	a = m.M
	if af == 0 {
		goto o
	}
	ag = *I(p.Add(a, v(u(b))+8))
	Fn2988(m, l1, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = g
	goto a
k:
	w = t
	goto l
n:
	N = *I(p.Add(a, v(u(l0))+68))
	f = Fn4798(m, N, e)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if O&l2 != l2 {
		goto f
	}
	q = *I(p.Add(a, u(f)))
	if l1 == q {
		d = f
		goto e
	}
	P = *I(p.Add(a, v(u(l1))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if P != Q {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if R == S {
		d = f
		goto e
	}
f:
	e = e + 1
	goto m
b:
	return 0
o:
	r = 0
	ai = *I(p.Add(a, v(u(l0))+68))
	y = Fn4797(m, ai)
	a = m.M
	if r < y {
		goto p
	}
	z = r
q:
	h = r
r:
	if z != h {
		goto s
	}
	k = 0
g:
	if k == 0 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if A == 0 {
		goto h
	}
	ap = *I(p.Add(a, v(u(l0))+32))
	aq = Fn9562(m, ap)
	a = m.M
	ar = *I(p.Add(a, v(u(b))+8))
	Fn2988(m, l1, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	c = A
	goto a
h:
	at = *I(p.Add(a, v(u(l0))+64))
	au = *I(p.Add(a, v(u(l0))+72))
	if at == au {
		goto t
	}
	av = Fn2963(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
t:
	ax = *I(p.Add(a, v(u(b))+8))
	ay = Fn2964(m, l0, l1, ax, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto u
	}
	aA = *I(p.Add(a, v(u(l0))+32))
	aB = Fn9562(m, aA)
	a = m.M
	aC = *I(p.Add(a, v(u(b))+8))
	Fn2988(m, l1, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	c = g
	goto a
p:
	z = y
	goto q
s:
	aj = *I(p.Add(a, v(u(l0))+68))
	j = Fn4798(m, aj, h)
	a = m.M
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if ak&l2 != l2 {
		goto i
	}
	s = *I(p.Add(a, u(j)))
	if l1 == s {
		k = j
		goto g
	}
	al = *I(p.Add(a, v(u(l1))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if al != am {
		goto i
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	if an == ao {
		k = j
		goto g
	}
i:
	h = h + 1
	goto r
u:
	aE = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+72)) = aE
	aF = *I(p.Add(a, v(u(l0))+32))
	aG = Fn9562(m, aF)
	a = m.M
	aH = *I(p.Add(a, v(u(b))+8))
	c = aH
	goto a
}
func Fn3105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, t, d, b, w, x, y, n, z, A, o, B, C, D, E, g i
	var F, q, c, e, G, H, J, K, L, N, O, P, Q, h, R, S i
	var T, U, V, W, X, r, f, j, k, Y, Z, aa, ab, s i
	l = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l
	b = Fn3103(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 529988, 39, 37832)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 13, 524301, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = l
f:
	j = 0
	k = r
c:
	Fn3734(m, j, 529988, 76)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn3104(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(d))+12))
	Fn1071(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = 0
g:
	m.G0 = d + 16
	return s
b:
	j = f
	k = b
	goto c
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l2 < 1 {
		goto h
	}
	o = l2
i:
	B = Fn1023(m, A, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 529988, 45, 37832)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 13, 524301, g, g)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = g
		goto b
	}
a:
	return 0
j:
	q = 0
	if l4 != 0 {
		goto k
	}
	c = 8
l:
	if c < 0 {
		f = q
		goto b
	}
	e = Fn3730(m, c, 529988, 53)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		f = q
		goto b
	}
	if l3 == 0 {
		goto m
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l3, c)
d:
	K = *I(p.Add(a, u(b)))
	Fn1074(m, K, e, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn1092(m, b, 9493424, d+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 529988, 65, 37832)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 13, 524301, h, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = h
	goto b
h:
	o = 2048
	goto i
k:
	c = l4
	goto l
m:
	H = Fn4483(m, l5, e, c, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 1 <= H {
		goto d
	}
	j = e
	k = b
	goto c
n:
	Fn3104(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn4136(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(d))+12))
	W = Fn1200(m, l0, T, 16, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		s = 1
		goto g
	}
	r = 0
	goto f
}
func Fn3133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, b, n, y, z, A, C, o, D, E, g, d, F, G, H i
	var q, r, J, K, L, N, s, O, P, Q, e, R, t, f, h, j i
	var S, w, T, U, V, k, l i
	_ = P
	x = m.G0
	c = x - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n == 0 {
		goto f
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if y != 0 {
		goto c
	}
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if z != 0 {
		goto c
	}
	if l2 == 0 {
		goto g
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = base.B2i32(A == 10)
g:
	if l0 != 0 {
		goto h
	}
	o = 0
i:
	D = Fn1276(m, o, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = D
d:
	m.G0 = c + 16
	return l
b:
	l = 0
	goto d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	g = l1
	d = l2
e:
	if d == 0 {
		l = 1
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if F == 0 {
		goto j
	}
	G = *I(p.Add(a, u(b)))
	if G == 0 {
		goto k
	}
	if l0 != 0 {
		goto l
	}
	q = 0
m:
	r = *I(p.Add(a, u(b)))
	J = Fn9478(m, r)
	a = m.M
	K = Fn1276(m, q, r, J, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
k:
	if l0 != 0 {
		goto n
	}
	s = 0
o:
	O = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9359917
	*I(p.Add(a, u(c))) = O
	P = Fn1302(m, s, 172469, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = 0
j:
	e = 0
p:
	if d != e {
		goto q
	}
	t = d
r:
	f = g
	h = t + base.B2i32(u(e) < u(d))
	j = d
s:
	if h == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	if l0 != 0 {
		goto u
	}
	w = 0
v:
	T = Fn1276(m, w, f, h, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	V = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l3))) = V + k
	f = f + k
	h = h - k
	j = j - k
	goto s
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = C
	goto i
a:
	return 0
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	q = H
	goto m
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	s = N
	goto o
w:
	e = e + 1
	goto p
q:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 1))))
	if R != 10 {
		goto w
	}
	t = e
	goto r
t:
	if u(d) <= u(e) {
		g = f
		d = j
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = 1
	g = f
	d = j
	goto e
u:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	w = S
	goto v
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, y, z, A, o, C, b, d, D, E, q, F, G, H, r, J i
	var j, e, K, s, L, N, t, O, P, Q, R, S, g, k, T, U i
	var w, V, W, f, h, X, x, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, l, ai, c i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if n == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if y != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 527149, 404, 368657)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 5, 108, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	d = Fn3253(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+76))
	q = Fn3253(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 527149, 410, 368657)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 5, 108, r, r)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return 0
	}
a:
	return 0
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	e = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	switch K + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		c = e
	}
b:
	return c
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if k == 0 {
		c = e
		goto b
	}
	T = *I(p.Add(a, v(u(b))+40))
	if T == 0 {
		c = e
		goto b
	}
	if l1 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	return 1
h:
	if l1 != 0 {
		goto k
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if s != 0 {
		goto l
	}
	t = -1
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	return 1
k:
	O = *I(p.Add(a, v(u(b))+16))
	if O == 0 {
		goto n
	}
	P = Fn1707(m, l1, j, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
o:
	if 1 <= g {
		goto p
	}
	return g
l:
	L = Fn1358(m, s)
	a = m.M
	N = base.I32_div_s(L+7, i(8))
	t = N
	goto m
n:
	R = Fn1706(m, l1, j, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto o
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	return 1
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if U != k {
		c = e
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if w != 0 {
		goto q
	}
	f = -1
r:
	if f < 1 {
		c = e
		goto b
	}
	h = Fn3730(m, f, 527149, 443)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if h == 0 {
		c = e
		goto b
	}
	x = 0
	Y = Fn1707(m, h, j, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		l = x
		goto c
	}
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, v(u(b))+40))
	ac = *I(p.Add(a, v(u(b))+48))
	ad = *I(p.Add(a, v(u(b))+52))
	ae = *I(p.Add(a, v(u(b))+44))
	af = Fn3300(m, l1, aa, h, f, ab, ac, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		l = x
		goto c
	}
	ah = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, u(l2))) = ah
	l = 1
c:
	Fn3736(m, h, f, 527149, 453)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = l
	goto b
q:
	V = Fn1358(m, w)
	a = m.M
	W = base.I32_div_s(V+7, i(8))
	f = W
	goto r
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aG, r, c, aH, y, z, A, C, D, E, F, G, H, J, K, L i
	var s, t, w, N, d, e, j, k, O, l, P, Q, R, S, T, U i
	var n, V, W, o, X, Y, Z, aa, q, ab, ac, ad, ae, f, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var g, h, ax, aI, ay, aJ, az, aK, aL, aM, aN, aA, aB, aC, aO, aP i
	var aQ, x, aD, aR, aE, aS, aF, aT, aU, aV, aW i
	aG = m.G0
	r = 16
	c = aG - r
	m.G0 = c
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(y)
	z = i(*B(p.Add(a, v(u(l6))+6)))
	*B(p.Add(a, v(u(c))+14)) = b(z)
	A = i(*B(p.Add(a, v(u(l6))+5)))
	*B(p.Add(a, v(u(c))+13)) = b(A)
	C = i(*B(p.Add(a, v(u(l6))+4)))
	*B(p.Add(a, v(u(c))+12)) = b(C)
	D = i(*B(p.Add(a, v(u(l6))+3)))
	*B(p.Add(a, v(u(c))+11)) = b(D)
	E = i(*B(p.Add(a, v(u(l6))+2)))
	*B(p.Add(a, v(u(c))+10)) = b(E)
	F = i(*B(p.Add(a, v(u(l6))+1)))
	*B(p.Add(a, v(u(c))+9)) = b(F)
	G = i(*B(p.Add(a, u(l6))))
	*B(p.Add(a, v(u(c))+8)) = b(G)
	H = 8
	J = 24
	K = C | A<<(uint(H)%32) | z<<(uint(r)%32) | y<<(uint(J)%32)
	*I(p.Add(a, v(u(c))+4)) = K
	L = G | F<<(uint(H)%32) | E<<(uint(r)%32) | D<<(uint(J)%32)
	*I(p.Add(a, u(c))) = L
	s = l0
	t = l1
	w = l2
	N = aH
	d = K
	e = L
	j = 0
	for {
		k = N & 7
		if w == 0 {
			break
		}
		if k != 0 {
			aA = d
			aB = e
			aC = j
		} else {
			O = *I(p.Add(a, v(u(c))+4))
			l = 4
			P = *I(p.Add(a, u(c)))
			Q = 252645135
			R = (i(u(O)>>(uint(l)%32)) ^ P) & Q
			S = R<<(uint(l)%32) ^ O
			T = 65535
			U = R ^ P
			n = 16
			V = S&T ^ i(u(U)>>(uint(n)%32))
			W = V ^ S
			o = 2
			X = V<<(uint(n)%32) ^ U
			Y = 858993459
			Z = (i(u(W)>>(uint(o)%32)) ^ X) & Y
			aa = Z ^ X
			q = 8
			ab = Z<<(uint(o)%32) ^ W
			ac = 16711935
			ad = (i(u(aa)>>(uint(q)%32)) ^ ab) & ac
			ae = ad ^ ab
			f = 1
			af = ad<<(uint(q)%32) ^ aa
			ag = 1431655765
			ah = (i(u(ae)>>(uint(f)%32)) ^ af) & ag
			*I(p.Add(a, u(c))) = ah ^ af
			*I(p.Add(a, v(u(c))+4)) = ah<<(uint(f)%32) ^ ae
			Fn3607(m, c, l3, f)
			a = m.M
			Fn3607(m, c, l4, 0)
			a = m.M
			Fn3607(m, c, l5, f)
			a = m.M
			ai = *I(p.Add(a, v(u(c))+4))
			aj = *I(p.Add(a, u(c)))
			ak = (i(u(ai)>>(uint(f)%32)) ^ aj) & ag
			al = ak ^ aj
			am = ak<<(uint(f)%32) ^ ai
			an = (i(u(al)>>(uint(q)%32)) ^ am) & ac
			ao = an ^ am
			ap = an<<(uint(q)%32) ^ al
			aq = (i(u(ao)>>(uint(o)%32)) ^ ap) & Y
			ar = aq<<(uint(o)%32) ^ ao
			as = aq ^ ap
			at = ar&T ^ i(u(as)>>(uint(n)%32))
			au = at ^ ar
			av = at<<(uint(n)%32) ^ as
			aw = (i(u(au)>>(uint(l)%32)) ^ av) & Q
			*I(p.Add(a, u(c))) = aw ^ av
			*I(p.Add(a, v(u(c))+4)) = aw<<(uint(l)%32) ^ au
			g = *I(p.Add(a, v(u(c))+4))
			*B(p.Add(a, v(u(c))+12)) = b(g)
			h = *I(p.Add(a, u(c)))
			*B(p.Add(a, v(u(c))+8)) = b(h)
			ax = 24
			aI = i(u(g) >> (uint(ax) % 32))
			*B(p.Add(a, v(u(c))+15)) = b(aI)
			ay = 16
			aJ = i(u(g) >> (uint(ay) % 32))
			*B(p.Add(a, v(u(c))+14)) = b(aJ)
			az = 8
			aK = i(u(g) >> (uint(az) % 32))
			*B(p.Add(a, v(u(c))+13)) = b(aK)
			aL = i(u(h) >> (uint(ax) % 32))
			*B(p.Add(a, v(u(c))+11)) = b(aL)
			aM = i(u(h) >> (uint(ay) % 32))
			*B(p.Add(a, v(u(c))+10)) = b(aM)
			aN = i(u(h) >> (uint(az) % 32))
			*B(p.Add(a, v(u(c))+9)) = b(aN)
			aA = g
			aB = h
			aC = j + 1
		}
		aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8+k)), 0, 1))))
		aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
		aQ = aO ^ aP
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aQ)
		x = 1
		s = s + x
		t = t + x
		w = w + -1
		N = k + x
		d = aA
		e = aB
		j = aC
		continue
		break
	}
	if j == 0 {
	} else {
		*B(p.Add(a, v(u(l6))+4)) = b(d)
		*B(p.Add(a, u(l6))) = b(e)
		aD = 24
		aR = i(u(d) >> (uint(aD) % 32))
		*B(p.Add(a, v(u(l6))+7)) = b(aR)
		aE = 16
		aS = i(u(d) >> (uint(aE) % 32))
		*B(p.Add(a, v(u(l6))+6)) = b(aS)
		aF = 8
		aT = i(u(d) >> (uint(aF) % 32))
		*B(p.Add(a, v(u(l6))+5)) = b(aT)
		aU = i(u(e) >> (uint(aD) % 32))
		*B(p.Add(a, v(u(l6))+3)) = b(aU)
		aV = i(u(e) >> (uint(aE) % 32))
		*B(p.Add(a, v(u(l6))+2)) = b(aV)
		aW = i(u(e) >> (uint(aF) % 32))
		*B(p.Add(a, v(u(l6))+1)) = b(aW)
	}
	*I(p.Add(a, u(l7))) = k
	m.G0 = c + 16
	return
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, c, L, X, d, Y, Z, A, e, N, aa, f, ab, ac, B, g i
	var O, ad, h, P, ae, af, C, j, Q, ag, k, ah, ai, D, l, R i
	var aj, n, ak, al, E, o, S, am, q, an, ao, F, r, T, ap, s i
	var aq, ar, G, t, U, as, w, at, au, V, H, x, W, av, y, aw i
	var ax, b, ay, az, J, aA, K i
	z = 0
	if l0 == z {
		d = z
		goto c
	}
	c = l0
u:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if L == 0 {
		d = z
		goto c
	}
	X = Fn9471(m, 429435, L)
	a = m.M
	if X != 0 {
		goto v
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	Y = Fn3832(m, d, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	b = 52
b:
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 525066, b, 133569)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 57, 104, J, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = J
e:
	return K
d:
	A = 0
	if l0 == A {
		f = A
		goto f
	}
	e = l0
w:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if N == 0 {
		f = A
		goto f
	}
	aa = Fn9471(m, 492689, N)
	a = m.M
	if aa != 0 {
		goto x
	}
	f = e
f:
	if f == 0 {
		goto g
	}
	ab = Fn3825(m, f, base.I32_wrap_i64(l2)&1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto g
	}
	b = 58
	goto b
v:
	c = c + 20
	goto u
a:
	return 0
g:
	B = 0
	if l0 == B {
		h = B
		goto h
	}
	g = l0
y:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if O == 0 {
		h = B
		goto h
	}
	ad = Fn9471(m, 43489, O)
	a = m.M
	if ad != 0 {
		goto z
	}
	h = g
h:
	if h == 0 {
		goto i
	}
	P = 1
	ae = Fn3825(m, h, i(u(base.I32_wrap_i64(l2))>>(uint(P)%32))&P)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto i
	}
	b = 64
	goto b
x:
	e = e + 20
	goto w
i:
	C = 0
	if l0 == C {
		k = C
		goto j
	}
	j = l0
A:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if Q == 0 {
		k = C
		goto j
	}
	ag = Fn9471(m, 114146, Q)
	a = m.M
	if ag != 0 {
		goto B
	}
	k = j
j:
	if k == 0 {
		goto k
	}
	ah = Fn3825(m, k, i(u(base.I32_wrap_i64(l2))>>2)&1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto k
	}
	b = 70
	goto b
z:
	g = g + 20
	goto y
k:
	D = 0
	if l0 == D {
		n = D
		goto l
	}
	l = l0
C:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if R == 0 {
		n = D
		goto l
	}
	aj = Fn9471(m, 323064, R)
	a = m.M
	if aj != 0 {
		goto D
	}
	n = l
l:
	if n == 0 {
		goto m
	}
	ak = Fn3825(m, n, i(u(base.I32_wrap_i64(l2))>>3)&1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto m
	}
	b = 76
	goto b
B:
	j = j + 20
	goto A
m:
	E = 0
	if l0 == E {
		q = E
		goto n
	}
	o = l0
E:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if S == 0 {
		q = E
		goto n
	}
	am = Fn9471(m, 26902, S)
	a = m.M
	if am != 0 {
		goto F
	}
	q = o
n:
	if q == 0 {
		goto o
	}
	an = Fn3825(m, q, i(u(base.I32_wrap_i64(l2))>>4)&1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto o
	}
	b = 82
	goto b
D:
	l = l + 20
	goto C
o:
	F = 0
	if l0 == F {
		s = F
		goto p
	}
	r = l0
G:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if T == 0 {
		s = F
		goto p
	}
	ap = Fn9471(m, 293991, T)
	a = m.M
	if ap != 0 {
		goto H
	}
	s = r
p:
	if s == 0 {
		goto q
	}
	aq = Fn3848(m, s, i(u(l3)>>3))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto q
	}
	b = 87
	goto b
F:
	o = o + 20
	goto E
q:
	G = 0
	if l0 == G {
		w = G
		goto r
	}
	t = l0
I:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if U == 0 {
		w = G
		goto r
	}
	as = Fn9471(m, 359435, U)
	a = m.M
	if as != 0 {
		goto J
	}
	w = t
r:
	if w == 0 {
		goto s
	}
	at = Fn3848(m, w, i(u(l4)>>3))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto s
	}
	b = 92
	goto b
H:
	r = r + 20
	goto G
s:
	V = 1
	H = 0
	if l0 == H {
		y = H
		goto t
	}
	x = l0
K:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if W == 0 {
		y = H
		goto t
	}
	av = Fn9471(m, 294005, W)
	a = m.M
	if av != 0 {
		goto L
	}
	y = x
t:
	if y == 0 {
		K = V
		goto e
	}
	aw = Fn3848(m, y, i(u(l5)>>3))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		K = V
		goto e
	}
	b = 97
	goto b
J:
	t = t + 20
	goto I
L:
	x = x + 20
	goto K
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, l, q, f, r, s, c, t, w, g, x, e, y, z, h i
	var A, B, C, j, D, E, F, G, H, J, K, n, k, L, N, O i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, b i
	o = m.G0
	d = o - 64
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 0 {
		goto c
	}
	f = 0
d:
	r = Fn6882(m, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = 0
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	if c != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 528873, 225, 368723)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 129, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = g
b:
	m.G0 = d + 64
	return b
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = q
	goto d
a:
	return 0
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 528873, 229, 368723)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 128, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = h
	goto b
f:
	if l2 != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 528873, 233, 368723)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 105, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = j
	goto b
g:
	E = *I(p.Add(a, v(u(l0))+4))
	switch E + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	G = *I(p.Add(a, v(u(l0))+60))
	H = *I(p.Add(a, v(u(l0))+32))
	J = *I(p.Add(a, v(u(l0))+24))
	K = *I(p.Add(a, v(u(l0))+20))
	n = 0
	k = Fn2821(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k < 1 {
		b = n
		goto b
	}
	N = Fn6883(m, f, c, K, J, e, H, d, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		b = n
		goto b
	}
	P = Fn6884(m, c, d, k, G, F, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3737(m, d, 64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = P
	goto b
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	aa = Fn6884(m, c, e, X, Y, Z, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = aa
	goto b
h:
	S = *I(p.Add(a, v(u(l0))+20))
	T = *I(p.Add(a, v(u(l0))+24))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	V = Fn6883(m, f, c, S, T, e, U, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = V
	goto b
}
func Fn7268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ai, j, aj, ak, al, A, l, C, am, e, D, E, F, an, G, H i
	var J, K, ao, L, N, O, P, ap, Q, aq, ar, as, R, at, au, av i
	var f, T, U, aw, c, ax, k, ay, az, n, V, W, X, Y, o, q i
	var r, s, g, Z, aA, aa, aB, ab, ac, ad, ae, af, t, w, x, y i
	var h, ag, aC, ah, aD, aE, z, aF, aG, aH, d i
	if l4 != 0 {
		goto c
	}
	if l1 != 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if ai != -1 {
		goto h
	}
	return 0
a:
	return d
d:
	d = 1
	goto a
c:
	if l3 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = -1
	D = *I(p.Add(a, u(l0)))
	if l4 == 0 {
		goto j
	}
	E = 0
	F = Fn2735(m, D, l3, l4, E, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	G = 0
	H = base.B2i32(F != G)
	if l1 == G {
		d = H
		goto a
	}
	if F != 0 {
		goto e
	}
	d = H
	goto a
h:
	j = 0
	aj = *I(p.Add(a, u(l0)))
	ak = Fn2736(m, aj, j, j, 9669136, l5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		d = j
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	l = 0
	if A == l {
		e = l
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		e = l
		goto f
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	e = am
f:
	if e == 0 {
		d = j
		goto a
	}
	if e == 0 {
		goto k
	}
	base.MemoryFill(m, l0+68, i(0), e)
k:
	*I(p.Add(a, v(u(l0))+132)) = 0
	goto d
b:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = -1
	O = 0
	P = *I(p.Add(a, u(l0)))
	if P != 0 {
		goto l
	}
	Q = 0
m:
	if Q == 0 {
		d = O
		goto a
	}
	aq = *I(p.Add(a, u(l0)))
	ar = Fn2739(m, aq, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar < 1 {
		d = O
		goto a
	}
	R = 0
	at = *I(p.Add(a, u(l0)))
	au = Fn2736(m, at, R, l1, 9669136, l5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		d = R
		goto a
	}
	f = 0
	T = *I(p.Add(a, u(l0)))
	if T == f {
		c = f
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if U == 0 {
		c = f
		goto g
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	c = aw
g:
	if c < 0 {
		d = f
		goto a
	}
	ax = *I(p.Add(a, u(l0)))
	k = l0 + 68
	ay = Fn2805(m, ax, k, 9669136, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay < 1 {
		d = f
		goto a
	}
	n = l0 + 4
	V = c + -1
	if u(c) < u(V) {
		goto n
	}
	W = V
o:
	if c != 0 {
		goto p
	}
	X = c
q:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	o = Y
	q = X
	r = l0 + 69
	s = n
r:
	if c == q {
		goto s
	}
	g = 1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aA = o<<(uint(g)%32) | i(u(Z)>>7)&g
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(aA)
	o = Z
	q = q + g
	r = r + g
	s = s + g
	goto r
i:
	if l1 == 0 {
		goto d
	}
	goto e
j:
	J = 0
	K = Fn2736(m, D, l3, J, J, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	L = 0
	N = base.B2i32(K != L)
	if l1 == L {
		d = N
		goto a
	}
	if K != 0 {
		goto e
	}
	d = N
	goto a
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = ap
	goto m
t:
	ab = l0 + 36
	ac = c + -1
	if u(c) < u(ac) {
		goto u
	}
	ad = ac
v:
	if c != 0 {
		goto w
	}
	ae = c
x:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	t = af
	w = ae
	x = l0 + 5
	y = ab
y:
	if c == w {
		goto z
	}
	h = 1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aC = t<<(uint(h)%32) | i(u(ag)>>7)&h
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aC)
	t = ag
	w = w + h
	x = x + h
	y = y + h
	goto y
n:
	W = 0
	goto o
p:
	X = 1
	goto q
s:
	if c == 16 {
		goto A
	}
	aa = 27
B:
	aB = o<<1 ^ i(u(Y)>>7)&aa
	*B(p.Add(a, base.MemoryEA(m, v(u(n+W)), 0, 1))) = b(aB)
	goto t
A:
	aa = -121
	goto B
C:
	Fn3737(m, k, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	z = 0
	aF = *I(p.Add(a, u(l0)))
	aG = Fn2736(m, aF, z, z, 9669136, l5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		d = z
		goto a
	}
	if c == 0 {
		goto D
	}
	base.MemoryFill(m, k, i(0), c)
D:
	*I(p.Add(a, v(u(l0))+132)) = 0
	goto d
u:
	ad = 0
	goto v
w:
	ae = 1
	goto x
z:
	if c == 16 {
		goto E
	}
	ah = 27
F:
	aD = t<<1 ^ i(u(af)>>7)&ah
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+ad)), 0, 1))) = b(aD)
	goto C
E:
	ah = -121
	goto F
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, b, t, d, w, f, c, x, y, z, A, B, j, C, D, E i
	var F, G, H, J, K, L, N, O, k, P, Q, R, S, T, U, g i
	var V, W, X, Y, l, Z, h, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, e, ak, al, am, n, an, o, q, ao, ap, r i
	_, _, _, _, _, _, _, _ = D, J, L, R, aa, ad, ai, ak
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn5701(m, t, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = -1
	f = 0
	if d == f {
		h = f
		goto c
	}
	c = Fn1489(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = Fn1491(m, c, 24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 526880, 246, 433335)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 9, 524295, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = c
c:
	aa = Fn1260(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn1490(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = f
f:
	m.G0 = b + 16
	return r
a:
	return 0
b:
	ak = Fn1260(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e != 0 {
		n = c
		goto g
	}
	Fn1490(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 0
g:
	an = *I(p.Add(a, u(b)))
	if an != 0 {
		goto h
	}
	o = 1010958
i:
	if e != 0 {
		goto j
	}
	q = 0
k:
	ao = Fn7760(m, l0, 2, 314629, q, n, l3, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	r = ao
	goto f
l:
	ad = Fn2576(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+4))
	ag = Fn1271(m, d, af+24, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn2578(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = base.B2i32(ag == g)
	goto b
e:
	D = Fn2576(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = Fn1271(m, d, F, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn2578(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if G != 24 {
		e = 0
		goto b
	}
	L = Fn2576(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = O
	k = 0
	P = Fn6319(m, b+12, 24, k, b, b+8, b+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn2578(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if P < 1 {
		e = k
		goto b
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(b))+8))
	g = T + U
	V = Fn1491(m, c, g+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 526880, 267, 433335)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 9, 524295, l, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = c
	goto c
h:
	o = 1010989
	goto i
j:
	q = o
	goto k
}
func Fn9651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, c, k, l, n, e, o, q, r, s, b, F, t, w, G i
	var H, x, f, J, y, g, z, K, L, A, h, B, C, N, j, O i
	var D, P i
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	base.MemoryCopy(m, c, l1, i(72))
	D = c + 72
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = d + 32
	return
d:
	Fn9773(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = base.I32_div_s(c-l, i(72))
	e = n + 1
	if 59652324 <= u(e) {
		goto d
	}
	o = base.I32_div_s(k-l, i(72))
	q = o << 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 29826161 {
		goto g
	}
	s = 59652323
h:
	b = Fn9771(m, d+12, s, n, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, t, l1, i(72))
	w = 72
	*I(p.Add(a, v(u(b))+8)) = t + w
	G = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	f = H - x
	J = base.I32_div_s(f, i(-72))
	y = G + J*w
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, y, x, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = y
	z = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = z
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L
	*I(p.Add(a, v(u(b))+12)) = K
	*I(p.Add(a, u(b))) = g
	A = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if A == h {
		goto j
	}
	B = -72
	C = h - A + B
	N = base.I32_rem_u_s(C, i(72))
	*I(p.Add(a, v(u(b))+8)) = h + (N - C) + B
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, O-j)
	a = m.M
k:
	D = z
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn9856(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, o, K, L, N, O, q, P, Q, R, S, f, T, U, V, W i
	var X, Y, g, Z, c, r, h, s, j, d, aa, k, t, w, x, y i
	var ab, ac, z, A, ad, l, ae, af, ag, ah, ai, C, D, aj, ak, al i
	var am, E, an, F, ao, G, ap, H, n, aq, ar, e i
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 552, 4)))
	m.T0[L].(func(*base.Module, i))(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 552, 4)))
	m.T0[Q].(func(*base.Module, i))(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if T != 0 {
		goto h
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 106, 1))))
	if W != 1 {
		goto i
	}
h:
	n = l0 + 16
c:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 106, 1))) = b(ar)
	e = -1
b:
	return e
a:
	return 0
d:
	return 0
i:
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 532, 4)))
	g = m.T0[Y].(func(*base.Module, i) i)(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	c = l0 + 16
	r = 0
	h = r
	s = r
j:
	j = h * 120
	d = h
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = aa + j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	w = 1
	x = k + t>>(uint(w)%32)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if t&w == 0 {
		z = y
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+y)), 0, 4)))
	z = ac
l:
	A = m.T0[z].(func(*base.Module, i) i)(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	if ae != 1 {
		goto e
	}
	af = *I(p.Add(a, u(l)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 116, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 2 {
		goto e
	}
	C = -1
	D = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 672, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch al + -3 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		e = C
		goto b
	default:
	}
	E = *I(p.Add(a, u(c)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 288, 1))))
	if an == 0 {
		G = E
		goto f
	}
	e = C
	goto b
n:
	n = c
	goto c
f:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))) = b(ap)
	H = 1
	if g+-1 != d {
		h = d + H
		s = H
		goto j
	}
	goto n
m:
	ao = *I(p.Add(a, u(c)))
	G = ao
	goto f
g:
	if s&1 == 0 {
		goto d
	}
	n = c
	goto c
e:
	if A != 0 {
		e = A
		goto b
	}
	F = d + 1
	if g != F {
		j = j + 120
		d = F
		goto k
	}
	goto g
	goto g
}
func Fn10803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, N, b, t, O, P, Q, R, S, T, U, V, W, X, Y, w i
	var f, Z, aa, ab, ac, q, ad, x, ae, af, j, r, y, ag, g, l i
	var ah, z, ai, A, C, c, d, e, D, E, s, n, aj, ak, al, am i
	var F, an, G, H, J, K, ao, ap, aq, ar, L, o i
	_ = U
	h = 0
	N = m.G0
	b = N - 560
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 516, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if t == h {
		goto h
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if O&P == 0 {
		goto d
	}
	o = h
e:
	m.G0 = b + 560
	return o
d:
	base.MemoryFill(m, b+520, i(0), i(40))
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 412, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, l0, b+520)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	if W|X != 0 {
		w = 1
		goto i
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 4)))
	w = base.B2i32(Y != 0)
i:
	f = b + 520
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 408, 4)))
	q = m.T0[ac].(func(*base.Module, i, i) i)(m, l0, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if w == 0 {
		goto j
	}
	if q&17 == 1 {
		goto k
	}
	x = 32
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if ae == 0 {
		c = x
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if af == 0 {
		c = x
		goto a
	}
k:
	j = 0
	if q&64 != 0 {
		d = j
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if r == 0 {
		d = j
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[0]))), 0, 1))))
	if u(y) <= u(ag) {
		d = j
		goto c
	}
	g = 2
	if r != g {
		c = g
		goto a
	}
	l = *I(p.Add(a, u(f)))
	if l&3 != 0 {
		c = g
		goto a
	}
	ah = base.I32_rem_u_s(l, i(100))
	if ah != 0 {
		A = 1
		goto l
	}
	z = 0
	ai = base.I32_rem_u_s(l, i(400))
	A = base.B2i32(l != z) & base.B2i32(ai == z)
l:
	if y != 29 {
		c = g
		goto a
	}
	if A == 0 {
		c = g
		goto a
	}
	d = j
c:
	e = *I(p.Add(a, v(u(b))+516))
	if d == 0 {
		s = 0
		goto g
	}
	if e&16 == 0 {
		goto m
	}
	n = 1
f:
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 168, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	F = al + -7
	if 5 < u(F) {
		G = -2
		goto n
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 9781084, 4)))
	G = an
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 552, 4))) = G
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	J = 6
	if u(H) < u(J) {
		goto o
	}
	K = J
p:
	ao = Fn65686(m, b+520, b, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+512)) = ao
	aq = Fn10785(m, l0, b, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto q
	}
	L = n
r:
	o = L
	goto e
h:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if Q != 1 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if R&1 != 0 {
		o = h
		goto e
	}
	goto d
b:
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+516)), 0, 4))) = c
	d = 1
	goto c
j:
	C = 0
	if q&32 == C {
		d = C
		goto c
	}
	c = 8
	goto a
g:
	if e == 0 {
		o = s
		goto e
	}
	n = s
	goto f
m:
	D = 2
	if e&D != 0 {
		n = 3
		goto f
	}
	if e&1 != 0 {
		n = D
		goto f
	}
	if e&40 != 0 {
		goto s
	}
	E = 0
t:
	s = E
	goto g
s:
	E = 7
	goto t
o:
	K = H
	goto p
q:
	L = 7
	goto r
}
func Fn11049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, O, c, w, x, e, P, Q, R, y, S, T, z, A, o, V i
	var W, f, X, Y, Z, aa, C, l, g, D, E, ab, ac, ad, ae, af i
	var ag, ah, F, ai, G, K, aj, ak, al, q, L, am, an, ao, ap, aq i
	var k, ar, as, at, r, au, av, aw i
	var s, t, N, ax, d, ay, az j
	_, _, _ = X, aj, am
	n = 0
	O = m.G0
	c = O - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 127, 1))) = b(n)
	*I(p.Add(a, v(u(c))+120)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	w = 80
	*I(p.Add(a, v(u(c))+24)) = w
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = w
	x = c + 32
	*I(p.Add(a, v(u(c))+12)) = x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if l3 == e {
		goto d
	}
	if e == 0 {
		goto d
	}
	if e == 15060140 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	R = Fn9471(m, P, Q)
	a = m.M
	if R == 0 {
		goto d
	}
	y = 1
	if l3 != 15060140 {
		f = y
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	T = base.I32_rem_u_s(l2, S)
	if T != 0 {
		f = y
		goto a
	}
d:
	z = 0
	if l3 != 15060140 {
		f = z
		goto a
	}
	if e == 15060140 {
		f = z
		goto a
	}
	A = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	if 2 < u(o) {
		f = A
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if o != V {
		f = A
		goto a
	}
	W = base.I32_rem_u_s(l2, o)
	f = base.B2i32(W != 0)
a:
	if f == 0 {
		l = l1
		g = l2
		D = x
		E = e
		goto h
	}
	X = Fn28755(m, c+12, l1, l2, l3, e, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(c))+16))
	aa = *I(p.Add(a, v(u(l0))+144))
	C = *I(p.Add(a, v(u(c))+12))
	l = C
	g = Z
	D = C
	E = aa
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	s = Fn27602(m, ab, l, g, E, c+116, c+112, c+127)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 20 < u(g+-1) {
		goto f
	}
	if s != 0 {
		goto f
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 88, 4)))
	t = m.T0[ae].(func(*base.Module, i, i, i, i, i, i) j)(m, l3, l, g, 10, c+8, c+120)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(c))+120))
	if ag != 0 {
		goto g
	}
	ah = *I(p.Add(a, v(u(c))+8))
	if ah != l+g {
		goto g
	}
	F = 0
	ai = *I(p.Add(a, v(u(l0))+160))
	N = j(*U(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))))
	if 63 < v(N) {
		k = F
		d = t
		goto e
	}
	if j(v(t)>>(uint(N)%64)) == 0 {
		k = F
		d = t
		goto e
	}
g:
	G = 1
	K = 0
	aj = Fn10626(m, l0, G, 1265, G, K, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	k = 4
	d = 0
e:
	ar = *I(p.Add(a, v(u(l0))+156))
	switch ar + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	case 7:
		goto m
	}
c:
	aw = i(*B(p.Add(a, v(u(c))+28)))
	if aw != 1 {
		goto n
	}
	Fn9058(m, D)
	a = m.M
n:
	m.G0 = c + 128
	return k
b:
	ao = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ap != 1 {
		goto o
	}
	aq = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aq)
	a = m.M
o:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	return 0
f:
	al = i(*B(p.Add(a, v(u(c))+127)))
	if al != 1 {
		k = 0
		d = s
		goto e
	}
	q = 0
	L = 1
	am = Fn10626(m, l0, L, 1265, L, q, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	k = q
	d = s
	goto e
m:
	av = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = d
	goto c
l:
	au = *I(p.Add(a, v(u(l0))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = u(d)
	goto c
k:
	r = *I(p.Add(a, v(u(l0))+4))
	ay = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))) = b(ay)
	az = j(v(d) >> 8)
	*B(p.Add(a, v(u(r))+1)) = b(az)
	*B(p.Add(a, u(r))) = b(d)
	goto c
j:
	at = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))) = h(d)
	goto c
i:
	as = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(d)
	goto c
}
func Fn13188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, g, N, O, P, Q, b, R, q, S, r, T, s, t, h i
	var U, V, W, e, j, w, x, k, y, d, z, A, X, C, D, l i
	var Y, Z, E, F, G, H, J, n, o, aa, K, ab, ac, f i
	L = m.G0
	c = L - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	g = 1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if N != g {
		goto a
	}
	O = Fn13023(m, l0, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		f = g
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1024, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1043, 1))))
	if R != 0 {
		goto e
	}
	q = 0
	Fn52178(m, 1351, q, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = g
c:
	m.G0 = c + 16
	return f
a:
	f = 0
	goto c
b:
	return 0
e:
	r = *I(p.Add(a, v(u(b))+940))
	if r == 0 {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	s = b + 432
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if h == 0 {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 268, 4)))
	if T+r != U {
		s = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	V = Fn13189(m, h+276, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	f = V
	goto c
d:
	e = *I(p.Add(a, v(u(b))+956))
	j = *I(p.Add(a, v(u(b))+960))
	if e == j {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+432))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = w
	d = x
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 268, 4)))
	if k != z {
		goto h
	}
	J = k
i:
	n = e + 4
	o = j - n
	if j == n {
		K = J
		goto j
	}
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, e, n, o)
k:
	aa = *I(p.Add(a, v(u(d))+268))
	K = aa
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = K
	*I(p.Add(a, v(u(b))+960)) = e + o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	ab = Fn13189(m, d+276, c+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = ab
	goto c
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 284, 4)))
	if A == 0 {
		goto l
	}
	X = *I(p.Add(a, v(u(d))+280))
	C = A << 2
	D = 0
	l = X
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 268, 4)))
	E = base.B2i32(k == Z) | D
	F = C + -4
	if F != 0 {
		C = F
		D = E
		l = l + 4
		goto m
	}
	if E&1 != 0 {
		J = z
		goto i
	}
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H == 0 {
		goto a
	}
	y = G
	d = H
	goto g
}
func Fn14700(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o j
	var q, r, s, t, w, x, y, z, A, C, D, E i
	if l2&16 != 0 {
	} else {
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 280, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = c
	}
	if l2&32 != 0 {
	} else {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = d
	}
	if l2&64 != 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = q
	}
	if l2&512 != 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = r
	}
	if l2&524288 != 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = s
	}
	if l2&16777216 != 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 348, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = t
	}
	if l2&8388608 != 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 352, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = w
	}
	if l2&33554432 != 0 {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = x
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if y != 0 {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 500, 4)))
		*I(p.Add(a, v(u(l0))+164)) = z
	}
	if l2&262144 != 0 {
	} else {
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 228, 8)))
		*J(p.Add(a, v(u(l0))+12)) = e
	}
	if l2&65536 != 0 {
	} else {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 8)))
		*J(p.Add(a, v(u(l0))+28)) = f
	}
	if l2&67108864 != 0 {
	} else {
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 8)))
		*J(p.Add(a, v(u(l0))+36)) = g
	}
	if l2&134217728 != 0 {
	} else {
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 148, 8)))
		*J(p.Add(a, v(u(l0))+44)) = h
	}
	if l2&536870912 != 0 {
	} else {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 8)))
		*J(p.Add(a, v(u(l0))+52)) = k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 1))))
	*B(p.Add(a, v(u(l0))+60)) = b(A)
	if l2&34359738368 != 0 {
	} else {
		C = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))) = b(C)
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 312, 8)))
		*J(p.Add(a, v(u(l0))+192)) = l
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if D != 0 {
	} else {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 8))) = n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if E != 0 {
	} else {
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 8))) = o
	}
	return
}
func Fn15962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, f, q, r, s, t, w, x, y, z, A, B, C, D, E i
	var F, G, H, J, K, L, N, b, O, g, P, Q, R, T, h, U i
	var V, W, d, X, k, Y, l, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var n, ai, aj, ak, e, al i
	var am j
	_ = X
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 748, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, f, 524288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+724))
	if w != 2 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+696))
	y = *I(p.Add(a, v(u(l0))+684))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if x == B {
		goto f
	}
c:
	*I(p.Add(a, v(u(l0))+700)) = 0
f:
	C = *I(p.Add(a, v(u(l0))+720))
	if C != 0 {
		goto g
	}
	D = Fn15997(m, l0, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
b:
	al = *I(p.Add(a, v(u(l0))+720))
	*I(p.Add(a, v(u(l0))+720)) = al + 1
	m.G0 = c + 16
	return e
a:
	return 0
g:
	F = *I(p.Add(a, v(u(l0))+724))
	switch F + -2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ag = Fn28740(m, af+5216, 1, 9359917, 0, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = ag
	goto b
d:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ai {
		goto j
	}
	aj = *I(p.Add(a, u(b)))
	ak = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
j:
	*I(p.Add(a, v(u(l0))+724)) = 1
	e = n
	goto b
i:
	J = *I(p.Add(a, v(u(l0))+684))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	b = Fn9646(m, c+4, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+748))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, g, 268435456)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	h = 0
	if R == h {
		n = h
		goto d
	}
	U = *I(p.Add(a, v(u(l0))+748))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto k
	}
	k = b
l:
	Y = *I(p.Add(a, v(u(b))+4))
	if d < 0 {
		goto m
	}
	l = d
n:
	Z = Fn28740(m, V+5216, 2, k, l+1, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	n = Z
	goto d
h:
	G = Fn15996(m, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto b
e:
	ab = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ac {
		goto o
	}
	ad = *I(p.Add(a, u(b)))
	ae = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
k:
	k = W
	goto l
m:
	l = Y
	goto n
}
func Fn16387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, B, q, r, s, C, D, c, f, g, w, E, h, x, b, j i
	var k, l, F, d, n, G, H, K, L, N, o, t, y, z, O, P i
	var A, Q, R i
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	q = *I(p.Add(a, v(u(e))+4))
	r = l1 << 2
	s = (r + 7) & -8
	if u(B-q) < u(s) {
		goto h
	}
	*I(p.Add(a, v(u(e))+4)) = q + s
	c = q
i:
	if c == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	if r == 0 {
		goto k
	}
	base.MemoryFill(m, c, i(0), r)
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = base.I32_popcnt(l1)
	if 1 < u(w) {
		goto l
	}
	h = g & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+h<<2)), 0, 4))) = l0 + 12
	x = *I(p.Add(a, u(f)))
	if x == 0 {
		goto b
	}
	b = x
	j = f
	k = h
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(w) {
		goto n
	}
	d = l & (l1 + -1)
d:
	if d != k {
		goto o
	}
	o = b
	t = k
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if y != 0 {
		b = y
		j = o
		k = t
		goto m
	}
b:
	return
j:
	A = Fn9036(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 9706628
	Fn9040(m, A, 9706744, 3542)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = Fn9036(m, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 9706628
	Fn9040(m, z, 9706744, 3542)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	goto b
h:
	C = Fn52150(m, e, s)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto i
	}
a:
	return
l:
	if u(g) < u(l1) {
		h = g
		goto c
	}
	E = base.I32_rem_u_s(g, l1)
	h = E
	goto c
n:
	if u(l) < u(l1) {
		d = l
		goto d
	}
	F = base.I32_rem_u_s(l, l1)
	d = F
	goto d
o:
	n = c + d<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if G == 0 {
		*I(p.Add(a, u(n))) = j
		o = b
		t = d
		goto e
	}
	H = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = H
	K = *I(p.Add(a, u(n)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(b))) = L
	N = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = b
	o = j
	t = k
	goto e
}
func Fn16671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, n, o, q, r, s, t, w, d, x, y i
	var z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q, e i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, f, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, ay, az, aA, aB, aC, b i
	if l0 == l1 {
		return 1
	}
	c = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j != o {
		b = c
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if r != s {
		b = c
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 732, 4)))
	d = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 732, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != A {
		b = c
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if D != E {
		b = c
		goto b
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 808, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 808, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
d:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 812, 4)))
	e = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 812, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 80, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, e, U, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
b:
	return b
a:
	return 0
e:
	aa = *I(p.Add(a, v(u(l0))+128))
	ab = *I(p.Add(a, v(u(l1))+128))
	if aa != ab {
		b = c
		goto b
	}
	if d == 11 {
		goto f
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 664, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 664, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9471(m, ae, ai)
	a = m.M
	if ak != 0 {
		b = c
		goto b
	}
c:
	ay = *I(p.Add(a, v(u(l0))+116))
	az = *I(p.Add(a, v(u(l1))+116))
	aA = *I(p.Add(a, v(u(l0))+128))
	aB = Fn13484(m, ay, az, aA, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = aB
	goto b
f:
	al = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	am = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 664, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(l1)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 664, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i) i)(m, f, ao, as)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		b = al
		goto b
	}
	goto c
	goto c
}
func Fn16707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, w, f, x, y, z, A, C, l, D, E, F, G i
	var H, K, L, d, N, O, P, Q, R, S, T, e, U, g, V, W i
	var X, c, h, n, o, Y, Z, aa, k i
	var ab j
	_, _ = A, Q
	q = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = Fn13322(m, l1, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = f
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+212))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 668, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, l, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = Fn13322(m, l1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = d
	if d == 0 {
		k = 1
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 664, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(U-g) < 120 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 120
	c = g
d:
	if c != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	return 1
a:
	return 0
b:
	return k
c:
	V = Fn52150(m, e, 120)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		c = V
		goto d
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.MemoryFill(m, c, i(0), i(112))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = -4294967296
	h = 15060140
	*I(p.Add(a, v(u(c))+96)) = h
	n = 0
	*I(p.Add(a, v(u(c))+92)) = n
	*I(p.Add(a, v(u(c))+76)) = h
	*J(p.Add(a, v(u(c))+60)) = 12884901889
	*I(p.Add(a, v(u(c))+56)) = h
	o = 1
	*B(p.Add(a, v(u(c))+48)) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = c
	Y = Fn9831(m, c, l0, l0+216, l0+212, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		k = o
		goto b
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, v(u(l0))+44)) = ab
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, v(u(l0))+52)) = aa
	k = 0
	goto b
}
func Fn16975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, y, g, z, h, A, k, C, l, D, E, F, c, n, G i
	var o, s, H, t, K, d, L, N, O, P, Q, R, S, T, q, U i
	var V, W, r, f i
	var X, w j
	x = m.G0
	e = x - 16
	m.G0 = e
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if y == 0 {
		goto d
	}
	f = l0
b:
	m.G0 = e + 16
	return f
d:
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = Fn10026(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		f = g
		goto b
	}
	k = *I(p.Add(a, v(u(l1))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = *I(p.Add(a, v(u(k))+4))
	if u(C-l) < 24 {
		goto e
	}
	*I(p.Add(a, v(u(k))+4)) = l + 24
	c = l
f:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10836904
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	*I(p.Add(a, v(u(c))+12)) = n
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+16)) = G
	o = c + 12
	*I(p.Add(a, v(u(c))+8)) = o
	s = c + 8
	H = *I(p.Add(a, v(u(l1))+12))
	t = Fn9693(m, 296, H, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l1
	*I(p.Add(a, v(u(e))+8)) = l0
	d = Fn16952(m, t, h, e+12, e+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 284, 8))) = w
	r = 0
	*B(p.Add(a, v(u(d))+276)) = b(r)
	*I(p.Add(a, v(u(d))+272)) = r
	*I(p.Add(a, v(u(d))+268)) = 15060140
	*J(p.Add(a, v(u(d))+260)) = w
	*I(p.Add(a, v(u(d))+256)) = c
	*I(p.Add(a, u(d))) = 9986672
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 292, 1))) = b(r)
	*I(p.Add(a, v(u(d))+280)) = d + 284
	f = d
	goto b
a:
	return 0
e:
	D = Fn52150(m, k, 24)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = D
		goto f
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
c:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 1))))
	if S != 1 {
		f = g
		goto b
	}
	T = i(*B(p.Add(a, v(u(h))+4)))
	if T&1 != 0 {
		f = g
		goto b
	}
	q = *I(p.Add(a, u(h)))
	if q == 0 {
		f = g
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	m.T0[V].(func(*base.Module, i))(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = g
	goto b
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn15689(m, s, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
h:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn15689(m, s, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn17305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, r, d, e, s, t, w, x, y, g, z, A, h, C i
	var D, k, E, F, l, G, H, K, L, n i
	var f, N j
	_ = t
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = Fn11999(m, l0, l2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(d)
	*I(p.Add(a, v(u(c))+212)) = d
	e = 15060140
	*I(p.Add(a, v(u(c))+208)) = e
	f = 0
	*J(p.Add(a, v(u(c))+200)) = f
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = e
	*J(p.Add(a, v(u(c))+180)) = f
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = e
	*J(p.Add(a, v(u(c))+160)) = f
	*I(p.Add(a, u(c))) = 10035672
	s = *I(p.Add(a, v(u(c))+128))
	t = Fn17274(m, c+220, l1, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	H = 245
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 936, 4))) = 0
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = 16044356
	K = 31
	*B(p.Add(a, v(u(c))+104)) = b(K)
	*I(p.Add(a, v(u(c))+80)) = -1
	L = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if L&4096 != 0 {
		goto c
	}
	n = 3
d:
	*I(p.Add(a, v(u(c))+52)) = n
	return c
a:
	return 0
b:
	x = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))))
	if y != 1 {
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(c))+212)) = g
	*B(p.Add(a, v(u(c))+216)) = b(g)
	z = *I(p.Add(a, v(u(c))+200))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, v(u(c))+200)) = 0
e:
	A = i(*B(p.Add(a, v(u(c))+196)))
	if A != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(c))+192)) = h
	*B(p.Add(a, v(u(c))+196)) = b(h)
	C = *I(p.Add(a, v(u(c))+180))
	Fn9058(m, C)
	a = m.M
	*J(p.Add(a, v(u(c))+180)) = 0
f:
	D = i(*B(p.Add(a, v(u(c))+176)))
	if D != 1 {
		goto g
	}
	k = 0
	*I(p.Add(a, v(u(c))+172)) = k
	*B(p.Add(a, v(u(c))+176)) = b(k)
	E = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, E)
	a = m.M
	*J(p.Add(a, v(u(c))+160)) = 0
g:
	*I(p.Add(a, u(c))) = 9948048
	F = i(*B(p.Add(a, v(u(c))+40)))
	if F != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(c))+36)) = l
	*B(p.Add(a, v(u(c))+40)) = b(l)
	G = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, G)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
h:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
c:
	n = 1
	goto d
}
func Fn17604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, e, y, c, z, A, B, C, D, n, E, F, G, H, o i
	var d, f, K, L, N, O, q, P, Q, R, S, r, T, U, s, V i
	var W, t i
	var g, X, w, h, k, Y, l, Z j
	x = m.G0
	b = x - 32
	m.G0 = b
	e = Fn17703(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn17704(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	Fn17700(m, l0, 12, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if G == 0 {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, H)
	a = m.M
h:
	o = *I(p.Add(a, v(u(b))+4))
	if o == 0 {
		goto d
	}
	Fn9018(m, o, 1)
	a = m.M
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 8))) = base.I64_extend_i32_u(e)
	d = 0
	f = e
e:
	if f == -1 {
		goto i
	}
	if d != -1 {
		goto j
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	Fn17700(m, l0, 10, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if V == 0 {
		goto l
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, W)
	a = m.M
l:
	t = *I(p.Add(a, v(u(b))+4))
	if t == 0 {
		goto b
	}
	Fn9018(m, t, 1)
	a = m.M
b:
	m.G0 = b + 32
	return
a:
	return
c:
	if e != 0 {
		goto d
	}
	if c != 0 {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	F = *I(p.Add(a, v(u(l0))+132))
	d = E
	f = F
	goto e
g:
	B = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if C == 0 {
		goto n
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, D)
	a = m.M
n:
	n = *I(p.Add(a, v(u(b))+4))
	if n == 0 {
		goto o
	}
	Fn9018(m, n, 1)
	a = m.M
o:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
m:
	if c == 3 {
		goto p
	}
	w = 4
q:
	if c == 4 {
		goto r
	}
	h = w
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 8))) = h | base.I64_extend_i32_u(c)<<32
	d = c
	f = base.I32_wrap_i64(h)
	goto e
p:
	w = 5
	goto q
r:
	h = 9
	goto s
j:
	if f&-2 != 4 {
		goto f
	}
	if 3 < u(d) {
		goto f
	}
	if d != 1 {
		goto b
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	Fn17700(m, l0, 11, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto t
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if T == 0 {
		goto u
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, U)
	a = m.M
u:
	s = *I(p.Add(a, v(u(b))+4))
	if s == 0 {
		goto v
	}
	Fn9018(m, s, 1)
	a = m.M
v:
	goto b
k:
	L = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if N == 0 {
		goto w
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, O)
	a = m.M
w:
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto x
	}
	Fn9018(m, q, 1)
	a = m.M
x:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
t:
	Q = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if R == 0 {
		goto y
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, S)
	a = m.M
y:
	r = *I(p.Add(a, v(u(b))+4))
	if r == 0 {
		goto z
	}
	Fn9018(m, r, 1)
	a = m.M
z:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn18066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, G, h, k, l, H, K, L, N, O, n, P, o, Q i
	var R, e, S, T, q, U, r, c, s, V, W, X, f, Y, Z, aa i
	var ab, ac, g, ad, ae, af, ag, t, ah, ai, aj, w, ak, d, x i
	var al, y, z, am, an, A, C, ao j
	_, _, _ = V, aa, af
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if D != 1 {
		x = 0
		goto f
	}
	E = Fn18080(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if G&1 == 0 {
		goto h
	}
g:
	h = *I(p.Add(a, v(u(l0))+40))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+-96)), 0, 4)))
	l = h + -104
	H = Fn18092(m, k, l, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	L = Fn18087(m, k, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if O&1 != 0 {
		goto b
	}
h:
	n = 0
	P = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < P-o {
		e = o
		goto j
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+64))
	e = R
j:
	*I(p.Add(a, v(u(l0))+64)) = e + 1
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = T + -1
	d = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	x = d
f:
	return x
b:
	q = *I(p.Add(a, v(u(l0))+36))
	U = *I(p.Add(a, v(u(l0))+40))
	if q == U {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	r = 1
m:
	c = q
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s == 0 {
		goto o
	}
	V = Fn18090(m, s, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
o:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if X == 0 {
		goto d
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if al == 0 {
		goto d
	}
	f = 0
	y = 0
p:
	Y = *I(p.Add(a, v(u(c))+36))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+f)), 0, 4)))
	aa = Fn18066(m, Z+-4, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = y + 1
	am = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(am) {
		f = f + 4
		y = z
		goto p
	}
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ac == 0 {
		goto e
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if an == 0 {
		goto e
	}
	g = 0
	A = 0
q:
	ad = *I(p.Add(a, v(u(c))+48))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+g)), 0, 4)))
	af = Fn18066(m, ae+-4, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = A + 1
	ao = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(ao) {
		g = g + 4
		A = C
		goto q
	}
e:
	t = c + 104
	ah = *I(p.Add(a, v(u(l0))+40))
	if t != ah {
		c = t
		goto n
	}
k:
	ai = Fn18083(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto r
	}
	w = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if ak&1 == w {
		d = w
		goto c
	}
r:
	d = 1
	goto c
a:
	return 0
l:
	r = 2
	goto m
}
func Fn18161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, h, C, D, E, F, G, k, f, H, J, K, L, l i
	var N, O, P, Q, n, R, o, q, S, e, T, U, r, V, W, X i
	var Y, Z, aa, ab, ac, s, ad, t, ae, af, w, ag, g, d i
	var x, y j
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	x = m.T0[D].(func(*base.Module, i) j)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	f = 0
	if k != 0 {
		d = f
		goto b
	}
	H = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L != 3 {
		goto e
	}
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		d = f
		goto b
	}
c:
	ae = *I(p.Add(a, v(u(l0))+44))
	af = i(*B(p.Add(a, v(u(l0))+40)))
	if af != 1 {
		goto f
	}
	w = 0
	*I(p.Add(a, v(u(l0))+36)) = w
	*B(p.Add(a, v(u(l0))+40)) = b(w)
	ag = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ag)
	a = m.M
f:
	g = 0
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+28)) = g
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ae
	d = l0 + 24
b:
	m.G0 = c + 32
	return d
a:
	return 0
e:
	*I(p.Add(a, v(u(l0))+32)) = 15060140
	y = -1025
	if v(y) < v(x+y) {
		goto g
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 664, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = P
	*I(p.Add(a, u(c))) = 331605
	n = 0
	Fn52178(m, 1690, n, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o == 0 {
		goto c
	}
	d = n
	goto b
g:
	q = l0 + 24
	S = *I(p.Add(a, v(u(l0))+36))
	e = base.I32_wrap_i64(x)
	if u(e) < u(S) {
		goto d
	}
	T = Fn28750(m, q, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	r = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	if r == 0 {
		goto c
	}
	d = f
	goto b
d:
	*I(p.Add(a, v(u(l0))+32)) = 15060140
	V = *I(p.Add(a, v(u(l0))+24))
	W = Fn4485(m, V, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto h
	}
	Fn2549(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 664, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 143143
	*I(p.Add(a, v(u(c))+16)) = ab
	s = 0
	Fn52178(m, 1220, s, c+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t == 0 {
		goto c
	}
	d = s
	goto b
h:
	*I(p.Add(a, v(u(l0))+28)) = e
	d = q
	goto b
}
func Fn18249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, af, c, ag, ah, x, ai, aj, d, ak, y, al, am, z, an, ao i
	var ap, aq, A, ar, as, C, at, au, av, aw, o, ax, ay, D, E, e i
	var f, az, F, G, H, K, q, g, L, N, O, aA, aB, P, r, Q i
	var R, aC, aD, S, h, k, aE, T, U, V, W, s, l, X, Y, Z i
	var aF, aG, aa, t, ab, ac, aH, aI, aJ, aK, aL, aM, ad, aN, ae, aO i
	var n i
	var aP j
	w = 0
	af = m.G0
	c = af - 544
	m.G0 = c
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(ag)
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 144, 4)))
	d = m.T0[aj].(func(*base.Module, i, i) i)(m, x, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 0 {
		n = w
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+116))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 106, 1))))
	if am != 0 {
		n = w
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if z == 16 {
		goto d
	}
	an = *I(p.Add(a, u(d)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ap = Fn25226(m, c+16, 512, an, z, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 349238
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4))) = ap
	*I(p.Add(a, v(u(c))+8)) = 452494
	*I(p.Add(a, v(u(c))+4)) = c + 16
	A = 0
	Fn52178(m, 1411, A, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = A
b:
	m.G0 = c + 544
	return n
a:
	return 0
d:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if as != 2 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 156, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	o = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ax
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = aP
	ay = *I(p.Add(a, u(o)))
	D = 16
	*I(p.Add(a, v(u(c))+20)) = base.I32_rotl(ay, D)
	E = c + D
	e = l0 + 180
	f = 0
e:
	if f == 0 {
		F = e
		goto f
	}
	az = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(az)
	F = e + 1
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14721328, 4)))
	H = 1
	if H < G {
		goto g
	}
	K = H
h:
	q = E
	g = F
	L = K
i:
	N = 1
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(O&15)), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 1))) = b(aA)
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(O)>>4))), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aB)
	P = q + N
	r = g + 2
	Q = L + -1
	if Q != 0 {
		q = P
		g = r
		L = Q
		goto i
	}
	R = f + 1
	if R != 5 {
		E = P
		e = r
		f = R
		goto e
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aC)
j:
	aI = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aI)
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	aK = m.G1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 1752, 4)))
	if aJ != 1 {
		goto k
	}
	ad = 0
	*I(p.Add(a, v(u(l1))+12)) = ad
	*B(p.Add(a, v(u(l1))+16)) = b(ad)
	aN = *I(p.Add(a, u(l1)))
	Fn9058(m, aN)
	a = m.M
k:
	ae = 36
	*I(p.Add(a, v(u(l1))+12)) = ae
	*I(p.Add(a, u(l1))) = l0 + 180
	aO = 0
	*B(p.Add(a, v(u(l1))+16)) = b(aO)
	*I(p.Add(a, v(u(l1))+4)) = ae
	*I(p.Add(a, v(u(l1))+8)) = aM
	n = l1
	goto b
c:
	aD = *I(p.Add(a, u(d)))
	S = aD
	h = l0 + 180
	k = 0
l:
	if k == 0 {
		T = h
		goto m
	}
	aE = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(aE)
	T = h + 1
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2)), 14721328, 4)))
	V = 1
	if V < U {
		goto n
	}
	W = V
o:
	s = S
	l = T
	X = W
p:
	Y = 1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z&15)), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+Y)), 0, 1))) = b(aF)
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(Z)>>4))), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aG)
	aa = s + Y
	t = l + 2
	ab = X + -1
	if ab != 0 {
		s = aa
		l = t
		X = ab
		goto p
	}
	ac = k + 1
	if ac != 5 {
		S = aa
		h = t
		k = ac
		goto l
	}
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aH)
	goto j
g:
	K = G
	goto h
n:
	W = U
	goto o
}
func Fn18629(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, C, D, E, F, c, G, K, L, N, O, d, P, n, Q, R i
	var S, o, q, T, r, s, t, V, W, X, Y, Z, aa, ab, ac, ad i
	var e, ae, w, f, af, ag, ah, ai, g i
	var x, aj, b, ak, k, l, y, al, z, am, an j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 200, 4)))
	if C == 0 {
		goto e
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if x != 0 {
		y = x
		goto f
	}
g:
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	F = *I(p.Add(a, v(u(l0))+12))
	c = Fn14704(m, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	if c != 134 {
		goto l
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(6288), 4)))))
	if L == 0 {
		goto g
	}
l:
	N = Fn18612(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
b:
	return g
e:
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = Fn14704(m, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 134 {
		goto m
	}
	if e != 0 {
		goto c
	}
	w = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == w {
		g = w
		goto b
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = an + 1
	return 0
d:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	z = al + 1
	*J(p.Add(a, v(u(l0))+48)) = z
	am = *J(p.Add(a, v(u(l0))+40))
	if v(z) <= v(am) {
		g = 0
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+4))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(6288), 4)))))
	if W == 0 {
		goto n
	}
	X = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 1
f:
	*J(p.Add(a, v(u(l0))+32)) = y + -1
	goto d
o:
	y = l
	goto f
k:
	d = *I(p.Add(a, v(u(l0))+24))
	if d == 0 {
		goto p
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = aj + 1
p:
	P = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 200, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 52, 4)))
	b = m.T0[R].(func(*base.Module, i) j)(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+8))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 204, 1))))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 208, 4)))
	if 1 < u(T+-5) {
		goto q
	}
	if q&1 == 0 {
		k = b
		goto h
	}
	if b == 0 {
		goto i
	}
	goto d
a:
	return 0
j:
	if l == 0 {
		goto g
	}
	goto o
h:
	*J(p.Add(a, v(u(l0))+32)) = k
	l = k
	goto j
r:
	r = base.I32_wrap_i64(j(v(b) >> 32))
	s = base.I32_wrap_i64(b)
	if u(r) < u(s) {
		goto s
	}
	t = s
t:
	k = base.I64_extend_i32_u(t)
	goto h
i:
	ak = *J(p.Add(a, v(u(l0))+32))
	l = ak
	goto j
q:
	if q&1 == 0 {
		goto r
	}
	if b == 0 {
		goto d
	}
	goto i
s:
	t = r
	goto t
n:
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 1689, 2))) = h(aa)
	g = -1
	goto b
c:
	ah = Fn18612(m, l0, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return ah
m:
	af = *I(p.Add(a, v(u(l0))+4))
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(6288), 4)))))
	if ag == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn18652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, q, r, s, t, w, x, d, y, c, e, k, l, n, o, g i
	var f, z, A, C, D, E j
	_ = t
	h = 0
	q = m.G0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l0))) = z
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*J(p.Add(a, u(l2))) = f
	*I(p.Add(a, v(u(l2))+8)) = h
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	t = Fn13941(m, l0+16, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		x = i(m.ExcTag)
		A = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = q
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
			y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			Fn9018(m, d, y-d)
			a = m.M
		}
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(A)
			m.ExcPending = 1
		}
		return 0
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 328, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+344)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+360)), 0, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+336)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+352)), 0, 8))) = E
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4))) = c
	*J(p.Add(a, v(u(l0))+380)) = 70368744194048
	e = 18399584
	*I(p.Add(a, v(u(l0))+376)) = e
	*I(p.Add(a, v(u(l0))+372)) = e
	*I(p.Add(a, v(u(l0))+368)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+396)), 0, 1))) = b(c)
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17901664, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 8))) = 1099511628032
	*I(p.Add(a, v(u(l0))+416)) = e
	*I(p.Add(a, v(u(l0))+412)) = e
	*I(p.Add(a, v(u(l0))+408)) = c
	l = 4192
	*I(p.Add(a, v(u(l0))+400)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+436)), 0, 1))) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = 15060140
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4))) = c
	n = 16384
	if u(n) < u(l3) {
		o = l3
	} else {
		o = n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4))) = o
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4))) = g
	*J(p.Add(a, v(u(l0))+448)) = 0
	*B(p.Add(a, v(u(l0))+468)) = b(g)
	*I(p.Add(a, v(u(l0))+388)) = g
	return l0
}
func Fn18726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, t, w, x, y, z, A, C, D, E, F i
	var G, H, K, L, N, O, P, Q, R, c, h, d, T, e, f, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, g, ae, af, k i
	var l j
	_ = T
	n = m.G0
	b = n - 64
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 9 {
		goto c
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 10 {
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 11 {
		goto c
	}
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 12 {
		goto g
	}
c:
	base.MemoryCopy(m, l2, l1+8, i(40))
h:
	k = 0
i:
	m.G0 = b + 64
	return k
g:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	if K != 0 {
		goto e
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 5 {
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	R = *I(p.Add(a, v(u(l1))+8))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	h = 8
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	d = 0
	T = base.B2i32(c < d)
	if c < d {
		goto j
	}
	e = l1 + h
k:
	if c < d {
		goto l
	}
	f = c
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch U + -6 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
f:
	k = 1
	goto i
a:
	return 0
b:
	Fn18714(m, l3, l1, 27)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
e:
	Fn18714(m, l3, l1, 16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
j:
	e = R
	goto k
l:
	f = Q
	goto m
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = g
	goto h
p:
	ab = Fn27275(m, 16044356, e, f, l2, 0, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	ad = *I(p.Add(a, u(b)))
	if ad != 0 {
		goto b
	}
	g = 1
	goto d
n:
	Y = Fn27275(m, 16044356, e, f, l2, 0, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	aa = *I(p.Add(a, u(b)))
	if aa == 0 {
		g = d
		goto d
	}
	goto b
o:
	V = Fn27274(m, 16044356, e, f, l2, 0, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	X = *I(p.Add(a, u(b)))
	if X != 0 {
		goto b
	}
	g = 2
	goto d
}
func Fn19183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, k, l, n, o, q, d, r, s, t, w, x, e, y, z, f i
	var A, B, C, D, b, E, F, G, H, J, K, L, N, O, P, Q i
	var R, g, S, T, U, V, W, X, Y, Z, h, aa, ab, ac, ad, ae i
	var af, j, ag, ah, ai, aj, ak i
	_, _, _, _, _, _, _, _, _, _, _, _ = k, n, w, B, F, K, Q, T, V, Y, ae, aj
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if c != 3 {
		goto d
	}
	k = Fn28764(m, l2, 1476182, 23)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	q = *I(p.Add(a, v(u(l0))+44))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4)))
	m.T0[s].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28764(m, l2, 1517922, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 432, 4)))
	if y != 1 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 232, 4)))
	A = Fn9478(m, f)
	a = m.M
	B = Fn28764(m, l2, f, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 160, 4)))
	P = *I(p.Add(a, v(u(l0))+28))
	Q = Fn28764(m, l2, 1517161, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(O+P*112)), 56, 4)))
	S = Fn9478(m, g)
	a = m.M
	T = Fn28764(m, l2, g, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c != 9 {
		goto f
	}
	V = Fn28764(m, l2, 870355, 14)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if X == 0 {
		goto g
	}
	Y = Fn28764(m, l2, 1521743, 7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+92))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 220, 4)))
	m.T0[ab].(func(*base.Module, i, i, i, i))(m, h, l1, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ad == 0 {
		goto h
	}
	ae = Fn28764(m, l2, 1519919, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+104))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 220, 4)))
	m.T0[ah].(func(*base.Module, i, i, i, i))(m, j, l1, l2, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	aj = Fn9813(m, l2, 41)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
d:
	n = Fn28764(m, l2, 1476206, 15)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
a:
	return
c:
	D = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if E != 1 {
		goto i
	}
	F = Fn28764(m, l2, 1017494, 17)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4)))
	K = Fn28764(m, l2, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, r, d, e, s, t, w, x, y, g, z, A, h, C i
	var D, k, E, F, l, G, H, K, L, n i
	var f, N j
	_ = t
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = Fn11999(m, l0, l2, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(d)
	*I(p.Add(a, v(u(c))+212)) = d
	e = 15060140
	*I(p.Add(a, v(u(c))+208)) = e
	f = 0
	*J(p.Add(a, v(u(c))+200)) = f
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = e
	*J(p.Add(a, v(u(c))+180)) = f
	*B(p.Add(a, v(u(c))+176)) = b(d)
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+168)) = e
	*J(p.Add(a, v(u(c))+160)) = f
	*I(p.Add(a, u(c))) = 10035672
	s = *I(p.Add(a, v(u(c))+128))
	t = Fn17274(m, c+220, l1, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	H = 245
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 936, 4))) = 0
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = 16044356
	K = 31
	*B(p.Add(a, v(u(c))+104)) = b(K)
	*I(p.Add(a, v(u(c))+80)) = -1
	L = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if L&4096 != 0 {
		goto c
	}
	n = 3
d:
	*I(p.Add(a, v(u(c))+52)) = n
	return c
a:
	return 0
b:
	x = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))))
	if y != 1 {
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(c))+212)) = g
	*B(p.Add(a, v(u(c))+216)) = b(g)
	z = *I(p.Add(a, v(u(c))+200))
	Fn9058(m, z)
	a = m.M
	*J(p.Add(a, v(u(c))+200)) = 0
e:
	A = i(*B(p.Add(a, v(u(c))+196)))
	if A != 1 {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(c))+192)) = h
	*B(p.Add(a, v(u(c))+196)) = b(h)
	C = *I(p.Add(a, v(u(c))+180))
	Fn9058(m, C)
	a = m.M
	*J(p.Add(a, v(u(c))+180)) = 0
f:
	D = i(*B(p.Add(a, v(u(c))+176)))
	if D != 1 {
		goto g
	}
	k = 0
	*I(p.Add(a, v(u(c))+172)) = k
	*B(p.Add(a, v(u(c))+176)) = b(k)
	E = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, E)
	a = m.M
	*J(p.Add(a, v(u(c))+160)) = 0
g:
	*I(p.Add(a, u(c))) = 9948048
	F = i(*B(p.Add(a, v(u(c))+40)))
	if F != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(c))+36)) = l
	*B(p.Add(a, v(u(c))+40)) = b(l)
	G = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, G)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
h:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
c:
	n = 1
	goto d
}
func Fn20142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, l, x, y, z, n, A, C, D, E, F, o, G, H, J i
	var K, L, N, O, P, d, h, q, Q, R, S, T, U, e, V, W i
	var X, f, j, r, Y, Z, aa, ab, ac, g, ad, ae, af, ag, s, ah i
	var ai, aj, ak, al, am, an, ao, t, ap, aq, k i
	w = m.G0
	c = w - 16
	m.G0 = c
	l = 1
	x = Fn12006(m, l0, l1, 0, 2, l, 15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		k = l
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 296, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 296, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = Fn20143(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+116))
	if O == 0 {
		e = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 98, 1))))
	switch q + -252 {
	case 0, 2:
		goto f
	case 1:
		e = d
		goto b
	default:
	}
	if q != 15 {
		e = d
		goto b
	}
f:
	Q = *I(p.Add(a, u(h)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 296, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 15060140 {
		goto e
	}
	U = *I(p.Add(a, v(u(l0))+116))
	e = U
b:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	W = Fn20143(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+116))
	if W == 0 {
		g = f
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 98, 1))))
	switch r + -252 {
	case 0, 2:
		goto g
	case 1:
		g = f
		goto c
	default:
	}
	if r != 15 {
		g = f
		goto c
	}
g:
	Y = *I(p.Add(a, u(j)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 296, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 15060140 {
		goto e
	}
	ac = *I(p.Add(a, v(u(l0))+116))
	g = ac
c:
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 664, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 1
	ah = Fn13022(m, l0+44, af, g, 2, 7, s, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = ah
d:
	m.G0 = c + 16
	return k
a:
	return 0
e:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 664, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = an
	*I(p.Add(a, v(u(c))+4)) = ak
	*I(p.Add(a, u(c))) = aj
	t = 0
	Fn52178(m, 3995, t, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aq)
	k = t
	goto d
}
func Fn20408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, f, x, y, g, k, z, l, d, n, e, A, C, D, E, F i
	var G, c, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, o, ac, ad, ae, af, ag, ah, ai, aj, ak, q, r, al i
	var am, an, ao, s, ap, aq, t i
	var ar, as, at, au, av j
	w = m.G0
	f = w - 352
	m.G0 = f
	x = Fn16390(m, l1, 80000, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	g = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 2))) = h(g)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if k == g {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+112))
	l = k << 2
	d = z
	n = 1
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if A != 0 {
		c = e
		goto f
	}
	C = *I(p.Add(a, u(e)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, e, l1, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	G = *I(p.Add(a, u(d)))
	c = G
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 188, 4)))
	ar = m.T0[L].(func(*base.Module, i) j)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *J(p.Add(a, v(u(l0))+120))
	*J(p.Add(a, v(u(l0))+120)) = ar | as
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 192, 4)))
	at = m.T0[P].(func(*base.Module, i) j)(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *J(p.Add(a, v(u(l0))+128))
	*J(p.Add(a, v(u(l0))+128)) = at | au
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 188, 4)))
	av = m.T0[T].(func(*base.Module, i) j)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if av != 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1022, 1))))
	if W&2 != 0 {
		goto c
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 532, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(c)))
	if 1 < u(Z) {
		goto g
	}
	o = 244
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+o)), 0, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	ag = ad | af
	*B(p.Add(a, v(u(l0))+140)) = b(ag)
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 72, 4)))
	if ai == 3 {
		goto b
	}
	aj = i(*B(p.Add(a, v(u(l0))+105)))
	if aj != 0 {
		q = 1
		goto i
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	q = ak
i:
	r = n & base.B2i32(R != 243)
	al = q & 1
	*B(p.Add(a, v(u(l0))+105)) = b(al)
	am = i(*B(p.Add(a, v(u(l0))+111)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	ao = am | an
	*B(p.Add(a, v(u(l0))+111)) = b(ao)
	s = l + -4
	if s != 0 {
		l = s
		d = d + 4
		n = r
		goto e
	}
	if r == 0 {
		goto j
	}
d:
	ap = 6
	*B(p.Add(a, v(u(l0))+98)) = b(ap)
j:
	aq = 1
	*B(p.Add(a, v(u(l0))+103)) = b(aq)
	t = 0
k:
	m.G0 = f + 352
	return t
b:
	t = 1
	goto k
a:
	return 0
g:
	o = 548
	goto h
}
func Fn20418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, e, l, n, f, D, E, o, g, h, F, G, H, K, q i
	var c, r, L, N, s, O, P, d, Q, t, R, w, x, S, T, U i
	var y, V, z, A, W, X, B, Y, Z, k i
	var aa, ab j
	C = m.G0
	b = C - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = 1
	n = l0 + e>>(uint(l)%32)
	f = *I(p.Add(a, u(l1)))
	if e&l == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+f)), 0, 4)))
	o = E
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	h = *I(p.Add(a, u(l3)))
	F = m.T0[o].(func(*base.Module, i, i) i)(m, n, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		k = l0
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if H == 0 {
		goto e
	}
	K = m.G1
	q = 0
	c = q
	r = q
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = L
	N = *I(p.Add(a, v(u(l0))+112))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N+c)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = e
	*I(p.Add(a, v(u(b))+36)) = f
	*I(p.Add(a, v(u(b))+32)) = g
	*I(p.Add(a, v(u(b))+28)) = h
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 308, 4)))
	aa = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+8)) = aa
	ab = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+16)) = ab
	d = m.T0[P].(func(*base.Module, i, i, i, i, i) i)(m, s, b+16, b+44, b+8, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+112))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t+c)), 0, 4)))
	if R == d {
		goto h
	}
	w = t + c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 5884, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	if T == 3 {
		goto i
	}
	Fn24138(m, x, w, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = d
h:
	y = r + 1
	V = *I(p.Add(a, v(u(l0))+136))
	if u(y) < u(V) {
		c = c + 4
		r = y
		goto f
	}
e:
	z = 1
	A = l0 + g>>(uint(z)%32)
	if g&z == 0 {
		B = h
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+h)), 0, 4)))
	B = X
j:
	Y = m.T0[B].(func(*base.Module, i, i) i)(m, A, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = Y
b:
	m.G0 = b + 48
	return k
c:
	o = f
	goto d
a:
	return 0
g:
	k = 0
	goto b
}
func Fn20458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, e, d, G, k, l, c, n, H, f, y, z, J, g, A, o i
	var K, s, h, L, t, N, q, O, j, C, P, r, Q, w, D, R i
	var x, T, U, V, W, E i
	F = m.G0
	e = F - 16
	m.G0 = e
	d = Fn15171(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
	E = 0
j:
	m.G0 = e + 16
	return E
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = *I(p.Add(a, u(d)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = base.I32_popcnt(c)
	if 1 < u(n) {
		goto k
	}
	f = (c + -1) & k
b:
	y = *I(p.Add(a, u(l0)))
	z = y + f<<2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	g = J
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A != d {
		g = A
		goto l
	}
	if g == l0+8 {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(n) {
		goto n
	}
	s = o & (c + -1)
c:
	if s == f {
		q = l
		goto o
	}
m:
	if l == 0 {
		goto p
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if 1 < u(n) {
		goto q
	}
	t = h & (c + -1)
d:
	if t == f {
		j = h
		C = l
		goto e
	}
p:
	*I(p.Add(a, u(z))) = 0
	N = *I(p.Add(a, u(d)))
	q = N
o:
	if q != 0 {
		goto r
	}
	w = 0
f:
	*I(p.Add(a, u(g))) = w
	D = 0
	*I(p.Add(a, u(d))) = D
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = R + -1
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(x)
	*I(p.Add(a, v(u(e))+8)) = l0
	*I(p.Add(a, v(u(e))+4)) = D
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8)), 4, 1))))
	if T != x {
		goto s
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < U {
		goto a
	}
	V = *I(p.Add(a, v(u(d))+8))
	W = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, V, W&2147483647)
	a = m.M
a:
	Fn9018(m, d, 20)
	a = m.M
t:
	E = x
	goto j
h:
	return 0
k:
	if u(k) < u(c) {
		f = k
		goto b
	}
	H = base.I32_rem_u_s(k, c)
	f = H
	goto b
e:
	if 1 < u(n) {
		goto u
	}
	r = j & (c + -1)
g:
	if r == f {
		w = C
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y+r<<2)), 0, 4))) = g
	Q = *I(p.Add(a, u(d)))
	w = Q
	goto f
n:
	if u(o) < u(c) {
		s = o
		goto c
	}
	K = base.I32_rem_u_s(o, c)
	s = K
	goto c
q:
	if u(h) < u(c) {
		t = h
		goto d
	}
	L = base.I32_rem_u_s(h, c)
	t = L
	goto d
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	j = O
	C = q
	goto e
u:
	if u(j) < u(c) {
		r = j
		goto g
	}
	P = base.I32_rem_u_s(j, c)
	r = P
	goto g
s:
	if d == 0 {
		goto t
	}
	goto a
	goto a
}
func Fn20580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, g, l, G, K, n, L, o, q, r, c, s, N, O i
	var P, t, w, x, y, z, Q, b, R, S, T, U, V, e, W, d i
	var X, A, B, Y, C i
	var D, Z j
	_, _ = T, X
	E = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10213208
	if 1 < u(l1) {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4602678819172646912
	*J(p.Add(a, v(u(l0))+40)) = 4626322717216342016
	D = 4591870180066957722
	*J(p.Add(a, v(u(l0))+32)) = D
	*J(p.Add(a, v(u(l0))+24)) = 4607182418800017408
	*J(p.Add(a, v(u(l0))+16)) = 4587366580439587226
	*J(p.Add(a, v(u(l0))+8)) = D
e:
	f = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17821004, 4)))
	g = *I(p.Add(a, k[1]))
	if g < f {
		goto f
	}
	l = g
g:
	G = Fn20581(m, l0+56, f, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = l1
	n = 0
	*I(p.Add(a, v(u(l0))+124)) = n
	L = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+60))
	if o < n {
		goto h
	}
	q = o
i:
	if q == 0 {
		goto j
	}
	r = 0
	c = r
	s = r
k:
	N = 0
	O = *I(p.Add(a, k[2]))
	P = *I(p.Add(a, k[1]))
	if P < N {
		goto l
	}
	t = 17821000
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+c)), 0, 4)))
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if x == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 264, 4)))
	if y == 0 {
		goto b
	}
	z = m.T0[y].(func(*base.Module, i) i)(m, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if z != 0 {
		e = z
		goto d
	}
b:
	b = Fn9012(m, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	V = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 2))) = h(V)
	*I(p.Add(a, u(b))) = 10213228
	if 1 < u(l1) {
		e = b
		goto d
	}
	*J(p.Add(a, v(u(b))+8)) = 4598175219545276416
	*J(p.Add(a, v(u(b))+16)) = 4607182418800017408
	e = b
d:
	W = *I(p.Add(a, v(u(l0))+64))
	d = *I(p.Add(a, v(u(l0))+60))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto n
	}
	A = l0 + 64
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+c)), 0, 4))) = e
	B = s + 1
	Y = *I(p.Add(a, v(u(l0))+68))
	if d < 0 {
		goto p
	}
	C = d
q:
	if u(B) < u(C) {
		c = c + 4
		s = B
		goto k
	}
j:
	return l0
f:
	l = F
	goto g
a:
	return 0
h:
	q = L
	goto i
c:
	S = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = E
	T = Fn20582(m, G)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
l:
	t = O
	goto m
n:
	A = W
	goto o
p:
	C = Y
	goto q
}
func Fn20599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, c, n, D, E, F, d, G, o, H, K, q, L, N, O i
	var P, g, h, f, r, l, Q, s, R, t, w, S, T, U, V, W i
	var x, X, Y, Z, aa, ab, y, ac, ad, z, ae i
	var A, af, ag j
	e = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(e)
	*I(p.Add(a, v(u(c))+40)) = e
	n = 15060140
	*I(p.Add(a, v(u(c))+36)) = n
	A = 0
	*J(p.Add(a, v(u(c))+28)) = A
	*B(p.Add(a, v(u(c))+24)) = b(e)
	*I(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, v(u(c))+16)) = n
	*J(p.Add(a, v(u(c))+8)) = A
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 36, 4)))
	m.T0[E].(func(*base.Module, i, i, i))(m, l0, l1, c+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
d:
	if u(d) < 23 {
		goto e
	}
	G = i(*B(p.Add(a, v(u(c))+24)))
	if G != 1 {
		goto f
	}
	o = 0
	*I(p.Add(a, v(u(c))+20)) = o
	*B(p.Add(a, v(u(c))+24)) = b(o)
	H = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, H)
	a = m.M
f:
	K = i(*B(p.Add(a, v(u(c))+44)))
	if K != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(c))+40)) = q
	*B(p.Add(a, v(u(c))+44)) = b(q)
	L = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, L)
	a = m.M
g:
	m.G0 = c + 48
	return
a:
	aa = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ab != 1 {
		goto h
	}
	y = 0
	*I(p.Add(a, v(u(c))+20)) = y
	*B(p.Add(a, v(u(c))+24)) = b(y)
	ac = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ac)
	a = m.M
h:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if ad != 1 {
		goto i
	}
	z = 0
	*I(p.Add(a, v(u(c))+40)) = z
	*B(p.Add(a, v(u(c))+44)) = b(z)
	ae = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ae)
	a = m.M
i:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	return
e:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if j(v(af)>>(uint(base.I64_extend_i32_u(d))%64))&1 == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	Fn20598(m, l0, c+8, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 52, 4)))
	g = 3128
	h = 0
	f = -40
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[3]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[4]))), 0, 4)))
	if g < l {
		goto b
	}
	if r+l <= g {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	s = 2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+(g-l)<<(uint(s)%32)+h<<(uint(s)%32))), 0, 4)))
	w = R
l:
	S = Fn11009(m, c+28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn11009(m, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = U
	*I(p.Add(a, u(c))) = S
	Fn25222(m, l1, 1, 3128, w, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	m.T0[Y].(func(*base.Module, i, i))(m, x, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	d = d + 1
	goto d
c:
	w = 433701
	goto l
b:
	t = f + 4
	if t != 0 {
		h = r + h
		f = t
		goto k
	}
	goto c
	goto c
}
func Fn20674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ab, ac, C, l, D, q, n, f, r, ad, E, ae, af, F, ag i
	var ah, G, d, ai, g, aj, s, H, K, L, ak, N, O, P, al, t i
	var am, an, w, ao, Q, o, R, x, y, h, ap, aq, S, c, ar, e i
	var as, j, at, z, T, U, V, au, W, X, Y, av, A, aw, ax, Z i
	var ay, az, aa, aA, aB, aC i
	_, _ = aj, at
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 != 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 228, 4)))
	if -1 < ab {
		goto b
	}
c:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 88, 4)))
	C = *I(p.Add(a, v(u(k))+80))
	if C < 0 {
		goto d
	}
	l = C
e:
	if l+-1 < 0 {
		w = k
		goto f
	}
	D = l
	q = l<<2 + -4
g:
	n = D + -1
	f = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	if l1 != 0 {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	if r < 0 {
		goto i
	}
	E = r
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 228, 4)))
	if E+ae <= n {
		goto a
	}
h:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	if r < 0 {
		goto k
	}
	F = f + 84
l:
	ag = Fn20675(m, f+148, F+q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto m
	}
	if ag != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l0)))
	d = G + 76
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	aj = base.B2i32(g < 0)
	if g < 0 {
		goto n
	}
	s = G + 84
o:
	H = n << 2
	K = s + H
	L = K + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if g < 0 {
		goto p
	}
	N = g
q:
	O = N << 2
	if L == s+O {
		t = g
		goto r
	}
	P = O - H + -4
	if P == 0 {
		goto s
	}
	base.MemoryCopy(m, K, L, P)
s:
	al = *I(p.Add(a, v(u(d))+4))
	t = al
r:
	if t < 0 {
		goto t
	}
	*I(p.Add(a, v(u(d))+4)) = t + -1
a:
	if 0 < n {
		D = n
		q = q + -4
		goto g
	}
	an = *I(p.Add(a, u(l0)))
	w = an
f:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 160, 4)))
	Q = *I(p.Add(a, v(u(w))+152))
	if Q < 0 {
		goto u
	}
	o = Q
v:
	if o+-1 < 0 {
		goto b
	}
	R = o
	x = o<<2 + -4
w:
	y = R + -1
	h = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4)))
	aq = *I(p.Add(a, v(u(h))+152))
	if aq < 0 {
		goto x
	}
	S = h + 156
y:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(S+x)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ar != 1 {
		goto z
	}
	e = h + 148
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	j = *I(p.Add(a, v(u(e))+4))
	at = base.B2i32(j < 0)
	if j < 0 {
		goto A
	}
	z = h + 156
B:
	T = y << 2
	U = z + T
	V = U + 4
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if j < 0 {
		goto C
	}
	W = j
D:
	X = W << 2
	if V == z+X {
		A = j
		goto E
	}
	Y = X - T + -4
	if Y == 0 {
		goto F
	}
	base.MemoryCopy(m, U, V, Y)
F:
	av = *I(p.Add(a, v(u(e))+4))
	A = av
E:
	if A < 0 {
		goto G
	}
	*I(p.Add(a, v(u(e))+4)) = A + -1
H:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))))
	if ax != 1 {
		goto I
	}
	Z = 0
	*I(p.Add(a, v(u(c))+140)) = Z
	*B(p.Add(a, v(u(c))+144)) = b(Z)
	ay = *I(p.Add(a, v(u(c))+128))
	Fn9058(m, ay)
	a = m.M
	*J(p.Add(a, v(u(c))+128)) = 0
I:
	az = i(*B(p.Add(a, v(u(c))+116)))
	if az != 1 {
		goto J
	}
	aa = 0
	*I(p.Add(a, v(u(c))+112)) = aa
	*B(p.Add(a, v(u(c))+116)) = b(aa)
	aA = *I(p.Add(a, v(u(c))+100))
	Fn9058(m, aA)
	a = m.M
	*J(p.Add(a, v(u(c))+100)) = 0
J:
	aB = *I(p.Add(a, v(u(c))+24))
	if -1 < aB {
		goto K
	}
	aC = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aC)
	a = m.M
K:
	Fn9018(m, c, 176)
	a = m.M
z:
	if 0 < y {
		R = y
		x = x + -4
		goto w
	}
b:
	return
d:
	l = ac
	goto e
i:
	E = ad
	goto j
k:
	F = af
	goto l
m:
	return
n:
	s = ai
	goto o
p:
	N = ak
	goto q
t:
	am = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(d))+12)) = am + -1
	goto a
u:
	o = ao
	goto v
x:
	S = ap
	goto y
A:
	z = as
	goto B
C:
	W = au
	goto D
G:
	aw = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(e))+12)) = aw + -1
	goto H
}
func Fn22205(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, am, r, an, s, ba, ao, ap, aq, bb, bc, bd, d, be, ar, t i
	var bf, as, bg, at, bh, bi, bj, bk, au, w, bl, bm, j, bn, av, bo i
	var x, aw, bp, k, ax, y, ay, z, A, az, C, D, aA, E, aB, F i
	var aC, aD, aE, aF, aG, bq, br, aH, G, K, aI, L, aJ, N, aK, aL i
	var l, O, P, bs, bt, aM, bu, f, bv, c, g, bw, Q, bx, R, S i
	var by, aN, n, aO, bz, bA, T, bB, aP, U, V, aQ, W, aR, X, aS i
	var aT, aU, o, Y, aV, Z, aa, aW, ab, aX, ac, aY, aZ, bC, bD, ad i
	var ae, a0, af, a1, ag, a2, a3, ah, ai, a4, aj, a5, ak, a6, a7, e i
	var a8, a9, bE, bF, bG, bH, bI, bJ, bK, al i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	if u(r) <= u(am) {
		aq = 0
		goto k
	}
	an = 0
	s = am
l:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ao = base.I32_popcnt(ba) + an
	ap = s + 4
	if u(ap) < u(r) {
		an = ao
		s = ap
		goto l
	}
	aq = ao
k:
	bb = *I(p.Add(a, v(u(q))+140))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bd != 0 {
		goto d
	}
	d = Fn9013(m, 32, 9685386)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	if d != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
	return 128
d:
	t = base.I32_popcnt(bc&(bb^-1)) + aq
	bf = *I(p.Add(a, v(u(l0))+76))
	if bf != 0 {
		goto n
	}
	as = 1
	bg = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bh = i(*B(p.Add(a, v(u(l0))+16)))
	if bh != as {
		goto e
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 444, 4)))
	if bi == 64 {
		goto e
	}
	au = 0
	w = 2
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = au
	*I(p.Add(a, v(u(l0))+88)) = w
	bl = *I(p.Add(a, v(u(l0))+68))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 380, 4)))
	j = Fn52206(m, (bl+w)*t+bm, 16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+76)) = j
	av = 128
	if j == 0 {
		al = av
		goto f
	}
	bo = *I(p.Add(a, v(u(l0))+12))
	x = bo + 132
	aw = 0
	bp = m.G0
	k = bp - 16
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if u(y) <= u(ax) {
		aG = aw
		goto g
	}
	ay = 0
	z = ax
	A = -1
p:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if az == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = az
	C = 0
	D = k + 8
r:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if aA == 0 {
		goto s
	}
	E = 0
	aB = A - C
t:
	F = 1
	aC = aB + F
	if i(u(aA)>>(uint(E)%32))&F == 0 {
		E = E + F
		aB = aC
		goto t
	}
	l = aC
h:
	if l == -1 {
		a8 = j
		goto u
	}
	O = l
	P = j
v:
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(O)
	bs = *I(p.Add(a, v(u(l0))+88))
	bt = *I(p.Add(a, v(u(l0))+68))
	aM = P + bs + bt
	bu = *I(p.Add(a, v(u(l0))+12))
	f = bu + 132
	bv = m.G0
	c = bv - 16
	g = O + 1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(bw) <= u(g) {
		e = -1
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	bx = *I(p.Add(a, u(f)))
	R = i(u(g) >> 5)
	S = bx + R<<2
	by = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = by
	aN = 3
	n = i(u(g)>>(uint(aN)%32)) & aN
	if n == 0 {
		goto i
	}
	if n == 0 {
		goto i
	}
	base.MemoryFill(m, c+8, i(0), n)
i:
	aO = c + 8 | n
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	bA = bz & (i(255) << (uint(g&7) % 32))
	*B(p.Add(a, u(aO))) = b(bA)
	T = *I(p.Add(a, v(u(c))+8))
	if S != Q {
		goto w
	}
	bB = *I(p.Add(a, v(u(f))+8))
	aP = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = T & (bB ^ aP)
	U = 0
	V = g&-32 + aP
x:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+U)), 0, 1))))
	if aQ == 0 {
		goto y
	}
	W = 0
	aR = V
z:
	X = 1
	aS = aR + X
	if i(u(aQ)>>(uint(W)%32))&X == 0 {
		W = W + X
		aR = aS
		goto z
	}
	e = aS
a:
	if e != -1 {
		O = e
		P = aM
		goto v
	}
	a8 = aM
u:
	*I(p.Add(a, v(u(l0))+48)) = a8
	a9 = *I(p.Add(a, v(u(l0))+80))
	bE = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4))) = bE
	bF = Fn22206(m, a9, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if bF != 0 {
		al = av
		goto f
	}
n:
	bH = *I(p.Add(a, u(l0)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 120, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, l0, t)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	al = bJ
f:
	return al
m:
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = ar
	*J(p.Add(a, v(u(d))+16)) = 0
	*B(p.Add(a, v(u(d))+12)) = b(ar)
	*I(p.Add(a, v(u(d))+4)) = 13255
	*I(p.Add(a, v(u(l0))+80)) = d
	*I(p.Add(a, u(d))) = l0 + 92
	goto d
c:
	return 0
e:
	bj = *I(p.Add(a, v(u(l0))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 280, 4)))
	au = as
	w = bk
	goto o
j:
	l = -1
	goto h
g:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	br = *I(p.Add(a, v(u(x))+8))
	aH = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = bq & (br ^ aH)
	G = aw
	K = aG + aH
A:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+12+G)), 0, 1))))
	if aI == 0 {
		goto B
	}
	L = 0
	aJ = K
C:
	N = 1
	aK = aJ + N
	if i(u(aI)>>(uint(L)%32))&N == 0 {
		L = L + N
		aJ = aK
		goto C
	}
	l = aK
	goto h
D:
	aG = aE << 5
	goto g
q:
	aE = ay + 1
	aF = z + 4
	if u(aF) < u(y) {
		ay = aE
		z = aF
		A = A + 32
		goto p
	}
	goto D
s:
	aD = C + -8
	if aD != -32 {
		C = aD
		D = D + 1
		goto r
	}
	goto j
B:
	aL = G + 1
	if aL != 4 {
		G = aL
		K = K + 8
		goto A
	}
	goto j
b:
	e = -1
	goto a
w:
	if T != 0 {
		goto E
	}
	aU = S
	o = R<<5 | 31
F:
	Y = aU + 4
	if u(Q) <= u(Y) {
		goto G
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aV == 0 {
		aU = Y
		o = o + 32
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aV
	Z = 0
	aa = o
H:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Z)), 0, 1))))
	if aW == 0 {
		goto I
	}
	ab = 0
	aX = aa
J:
	ac = 1
	aY = aX + ac
	if i(u(aW)>>(uint(ab)%32))&ac == 0 {
		ab = ab + ac
		aX = aY
		goto J
	}
	e = aY
	goto a
y:
	aT = U + 1
	if aT != 4 {
		U = aT
		V = V + 8
		goto x
	}
	goto b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = T
	ah = 0
	ai = R<<5 + -1
K:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+ah)), 0, 1))))
	if a4 == 0 {
		goto L
	}
	aj = 0
	a5 = ai
M:
	ak = 1
	a6 = a5 + ak
	if i(u(a4)>>(uint(aj)%32))&ak == 0 {
		aj = aj + ak
		a5 = a6
		goto M
	}
	e = a6
	goto a
G:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bD = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bC & (bD ^ -1)
	ad = 0
	ae = c + 12
N:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if a0 == 0 {
		goto O
	}
	af = 0
	a1 = o - ad
P:
	ag = 1
	a2 = a1 + ag
	if i(u(a0)>>(uint(af)%32))&ag == 0 {
		af = af + ag
		a1 = a2
		goto P
	}
	e = a2
	goto a
I:
	aZ = Z + 1
	if aZ != 4 {
		Z = aZ
		aa = aa + 8
		goto H
	}
	goto b
O:
	a3 = ad + -8
	if a3 != -32 {
		ad = a3
		ae = ae + 1
		goto N
	}
	goto b
L:
	a7 = ah + 1
	if a7 != 4 {
		ah = a7
		ai = ai + 8
		goto K
	}
	goto b
	goto b
}
func Fn22292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, d, o, q, r, s, e, t, w, x, y, z, f, A, C i
	var D, E, F, g, G, H, K, L, N, O, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, h, k, l i
	var ac, ad, ae, af, ag, ah, ai, aj j
	c = m.G0
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if n < 0 {
		goto c
	}
	ac = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ac
	d = 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = o
d:
	e = l0 + 12
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if t < 0 {
		goto e
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ad
	h = 20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = w
f:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ae
	f = l0 + 32
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	if A < 0 {
		goto g
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = af
	k = 40
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4))) = C
h:
	g = l0 + 44
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	if G < 0 {
		goto i
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ag
	l = 52
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = H
j:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))) = b(ab)
	return l0
c:
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
k:
	return 0
a:
	X = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto k
e:
	x = *I(p.Add(a, v(u(l1))+12))
	y = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, e, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
b:
	T = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < U {
		goto m
	}
	V = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, V, W&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
g:
	D = *I(p.Add(a, v(u(l1))+32))
	E = *I(p.Add(a, v(u(l1))+36))
	Fn7948(m, f, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto h
i:
	K = *I(p.Add(a, v(u(l1))+44))
	L = *I(p.Add(a, v(u(l1))+48))
	Fn7948(m, g, K, L)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto j
	}
	O = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < P {
		goto n
	}
	Q = *I(p.Add(a, v(u(l0))+32))
	R = *I(p.Add(a, v(u(l0))+40))
	Fn9018(m, Q, R&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto b
}
func Fn22631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, G, g, H, l, K, L, N, n, e, O, P, o, Q, R i
	var q, S, T, U, V, W, X, h, Y, r, Z, aa, ab, d, A, C i
	var s, D, t, ac, w, E, x, ad, y, ae, af, f, z, ag, k i
	var ah j
	F = m.G0
	c = F - 64
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G == 2 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	l = *I(p.Add(a, v(u(g))+4))
	if u(H-l) < 16 {
		goto f
	}
	*I(p.Add(a, v(u(g))+4)) = l + 16
	n = l
g:
	if n != 0 {
		goto h
	}
	k = 0
b:
	m.G0 = c + 64
	return k
i:
	if o == 0 {
		f = e
		goto c
	}
	if l1 == 0 {
		goto j
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if X != 0 {
		f = e
		goto c
	}
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	r = *I(p.Add(a, v(u(h))+4))
	if u(Y-r) < 16 {
		goto k
	}
	*I(p.Add(a, v(u(h))+4)) = r + 16
	d = r
l:
	if d == 0 {
		f = e
		goto c
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = A
	*I(p.Add(a, v(u(d))+4)) = o
	*I(p.Add(a, u(d))) = 2
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	s = o
	D = A
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	if t == 0 {
		w = 1
		goto d
	}
	if t == C {
		w = 1
		goto d
	}
	ac = Fn22634(m, t)
	a = m.M
	w = ac + 1
d:
	E = w + D
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if x == 0 {
		goto n
	}
	if x != C {
		s = x
		D = E
		goto m
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = E
	ad = *I(p.Add(a, v(u(c))+8))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4))) = y
	*I(p.Add(a, v(u(d))+8)) = y
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = ae
	af = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4))) = y
	f = d
c:
	z = *I(p.Add(a, v(u(c))+52))
	if z == 0 {
		k = f
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, v(u(z))+8)) = ag + -1
	k = f
	goto b
h:
	T = *I(p.Add(a, v(u(l1))+20))
	U = *I(p.Add(a, u(l0)))
	V = Fn22633(m, n, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = V
	goto b
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	e = 0
	*I(p.Add(a, v(u(c))+20)) = e
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(O)
	*I(p.Add(a, v(u(c))+12)) = e
	*I(p.Add(a, v(u(c))+8)) = c + 12
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = Fn22632(m, P, l1, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto o
	}
	goto i
f:
	K = Fn52150(m, g, 16)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		n = K
		goto g
	}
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
a:
	return 0
o:
	R = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if q == 0 {
		goto p
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(q))+8)) = S + -1
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
k:
	Z = Fn52150(m, h, 16)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		d = Z
		goto l
	}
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
}
func Fn23121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, c, r, s, t, w, x, y, z, A, C, D, E, d, F i
	var g, G, h, H, J, K, k, L, N, O, P, Q, R, S, T, U i
	var V, W, l, X, Y, Z, aa, ab, ac, ad, ae, af, n, ag, ah, o i
	var ai, e i
	var aj j
	_, _, _, _, _, _, _, _ = H, N, Q, S, U, Y, aa, ac
	f = 0
	q = m.G0
	c = q - 112
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	switch t {
	case 0:
		goto d
	case 1, 2, 4:
		goto e
	default:
		e = f
	}
c:
	m.G0 = c + 112
	return e
d:
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	d = m.T0[E].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if d == 0 {
		e = f
		goto c
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(g)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+16)) = g
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = G
	*I(p.Add(a, v(u(c))+12)) = c + 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	H = Fn9813(m, c+12, 95)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(d))+8))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	L = Fn9478(m, k)
	a = m.M
	N = Fn28764(m, c+12, k, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 105, 1))))
	if P != 1 {
		goto f
	}
	Q = Fn9813(m, c+12, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	S = Fn44023(m, l0, h, d, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn28764(m, c+12, 1498177, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	X = Fn9478(m, l)
	a = m.M
	Y = Fn28764(m, c+12, l, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9813(m, c+12, 39)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn28758(m, l2, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ah = i(*B(p.Add(a, v(u(c))+28)))
	if ah != 1 {
		goto g
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	ai = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ai)
	a = m.M
g:
	e = l2
	goto c
e:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if x == 16 {
		goto d
	}
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		e = A
		goto c
	}
b:
	return 0
a:
	ae = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if af != 1 {
		goto h
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	ag = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ag)
	a = m.M
h:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
}
func Fn23649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, d, l, n, G, o, H, K, e, q, b, L, r, N, s, t i
	var c, O, f, g, w, P, Q, R i
	var S, x, T, h, k, y, z, A, B, C, D, E j
	_ = P
	F = m.G0
	d = F - 48
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if l != 0 {
		e = l
		goto b
	}
	n = Fn9012(m, 24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = Fn23638(m, n, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+28)) = o
	e = o
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = q + 1
	b = Fn23622(m, e, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = x
	T = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = T&-9007199254740992 | 2199023255611
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, u(b))) = 10277832
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(b))+24)) = r
	k = h | 2199023255560
	*J(p.Add(a, v(u(b))+16)) = k
	N = *I(p.Add(a, v(u(l1))+8))
	y = 9
	s = 1073741823
	z = *J(p.Add(a, v(u(l1))+16))
	t = base.I32_wrap_i64(j(v(z)>>(uint(y)%64))) & s
	if base.I32_wrap_i64(j(v(h)>>(uint(y)%64)))&s == t {
		B = k
		goto d
	}
	A = k&-4947802324481 | z&549755813376
	*J(p.Add(a, v(u(b))+16)) = A
	B = A
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = B
	c = Fn23535(m, d+16, N, t, d+8, r, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(b))+28)) = g
	if f == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = b
e:
	if g == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = b
f:
	w = 0
	*I(p.Add(a, v(u(c))+28)) = w
	*I(p.Add(a, v(u(c))+8)) = w
	C = *J(p.Add(a, v(u(c))+16))
	D = C | 8
	if C&549755813376 == 0 {
		goto g
	}
	E = D & -4947802324481
h:
	*J(p.Add(a, v(u(c))+16)) = E
	P = Fn23536(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(b))+4)) = R
	m.G0 = d + 48
	return
c:
	K = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, n, 24)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
a:
	return
g:
	E = D
	goto h
}
func Fn24055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, y, f, z, A, C, D, n, o, q, E, F, g, r, G i
	var H, K, L, N, O, s, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, c, ab, h, ac, e i
	var ad, t, w, l j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = Fn23100(m, l1, 2, y, l1+6344)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+28))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = C
	*I(p.Add(a, u(d))) = 921903
	Fn52178(m, 1305, 0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = d + 32
	return e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 4)))
	if n == 0 {
		goto e
	}
	o = 1
	if n&o != 0 {
		goto f
	}
	q = 268839
g:
	E = Fn24056(m, f, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		e = o
		goto b
	}
e:
	g = 1
	r = *I(p.Add(a, v(u(l0))+28))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	K = Fn29162(m, l1, g, 913858, G, H, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = g
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if O&8 == 0 {
		goto c
	}
	s = Fn24176(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 80, 4)))
	S = m.T0[R].(func(*base.Module, i, i) i)(m, s, 131072)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto h
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 240, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = U
	Fn52178(m, 1312, 0, d+16)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		e = g
		goto b
	}
a:
	return 0
f:
	q = 233669
	goto g
c:
	ad = *J(p.Add(a, v(u(l1))+1448))
	*J(p.Add(a, v(u(l1))+1448)) = -1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Y = Fn23226(m, f, l1, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+1448)) = ad
	aa = *I(p.Add(a, v(u(l1))+v(k[5])))
	*I(p.Add(a, v(u(l1))+v(k[5]))) = aa & (N | -9)
	if Y != 0 {
		e = g
		goto b
	}
	t = *J(p.Add(a, v(u(l1))+v(k[6])))
	w = 0
	if w < t {
		goto i
	}
	l = w
j:
	*J(p.Add(a, v(u(l1))+v(k[6]))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(ab+-3) < 2 {
		e = 0
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 616, 8))) = 0
	*J(p.Add(a, v(u(c))+608)) = l
	h = 0
	*I(p.Add(a, v(u(c))+588)) = h
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+72)) = 1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = ac
	e = h
	goto b
h:
	W = *I(p.Add(a, v(u(l1))+v(k[5])))
	*I(p.Add(a, v(u(l1))+v(k[5]))) = W | 8
	goto c
i:
	l = t
	goto j
}
func Fn24837(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, G, r, s, H, K, g, t, h, w, x, y, k, L, N i
	var z, O, d, e, l, A, B, P, Q, R, f, T, n, C, D, E i
	var U, c, o, V, q i
	var W j
	_ = P
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if r < 0 {
		goto g
	}
	s = r
h:
	if s != 0 {
		goto i
	}
	q = 1
d:
	m.G0 = b + 16
	return q
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	H = Fn24833(m, l0, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	g = *I(p.Add(a, v(u(b))+4))
	t = *I(p.Add(a, v(u(b))+8))
	if g != t {
		goto k
	}
	c = g
	o = 0
l:
	if c == 0 {
		q = o
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = c
	V = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, c, V-c)
	a = m.M
	q = o
	goto d
g:
	s = G
	goto h
e:
	U = *I(p.Add(a, v(u(b))+4))
	c = U
	o = E
	goto l
b:
	E = 0
	goto e
c:
	E = 1
	goto e
f:
	if z != 0 {
		goto b
	}
	goto c
m:
	if e == d {
		goto c
	}
	n = e
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if C == 0 {
		goto o
	}
	Fn9058(m, C)
	a = m.M
o:
	D = n + 4
	if D != d {
		n = D
		goto n
	}
	goto f
a:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, f, T-f)
	a = m.M
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return 0
j:
	y = *I(p.Add(a, v(u(b))+8))
	k = *I(p.Add(a, v(u(b))+4))
	if y == k {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 23988056, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	z = m.T0[N].(func(*base.Module, i, i) i)(m, k, (y-k)>>2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+8))
	e = *I(p.Add(a, v(u(b))+4))
	if z == 0 {
		goto m
	}
	if e == d {
		goto q
	}
	l = e
r:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if A == 0 {
		goto s
	}
	Fn9058(m, A)
	a = m.M
s:
	B = l + 4
	if B != d {
		l = B
		goto r
	}
q:
	P = Fn7950(m, l0+36, 409604, 51)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
k:
	h = g
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if w == 0 {
		goto u
	}
	Fn9058(m, w)
	a = m.M
u:
	x = h + 4
	if x != t {
		h = x
		goto t
	}
	goto b
	goto b
}
func Fn24853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, G, h, k, l, H, K, L, N, O, n, P, o, Q i
	var R, e, S, T, q, U, r, c, s, V, W, X, f, Y, Z, aa i
	var ab, ac, g, ad, ae, af, ag, t, ah, ai, aj, w, ak, d, x i
	var al, y, z, am, an, A, C, ao j
	_, _, _ = V, aa, af
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if D != 1 {
		x = 0
		goto f
	}
	E = Fn24985(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if G&1 == 0 {
		goto h
	}
g:
	h = *I(p.Add(a, v(u(l0))+40))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+-96)), 0, 4)))
	l = h + -104
	H = Fn18092(m, k, l, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	L = Fn18087(m, k, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if O&1 != 0 {
		goto b
	}
h:
	n = 0
	P = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < P-o {
		e = o
		goto j
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+64))
	e = R
j:
	*I(p.Add(a, v(u(l0))+64)) = e + 1
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = T + -1
	d = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	x = d
f:
	return x
b:
	q = *I(p.Add(a, v(u(l0))+36))
	U = *I(p.Add(a, v(u(l0))+40))
	if q == U {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	r = 1
m:
	c = q
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s == 0 {
		goto o
	}
	V = Fn18090(m, s, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
o:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if X == 0 {
		goto d
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if al == 0 {
		goto d
	}
	f = 0
	y = 0
p:
	Y = *I(p.Add(a, v(u(c))+36))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+f)), 0, 4)))
	aa = Fn24853(m, Z+-4, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = y + 1
	am = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(am) {
		f = f + 4
		y = z
		goto p
	}
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ac == 0 {
		goto e
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if an == 0 {
		goto e
	}
	g = 0
	A = 0
q:
	ad = *I(p.Add(a, v(u(c))+48))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+g)), 0, 4)))
	af = Fn24853(m, ae+-4, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = A + 1
	ao = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(ao) {
		g = g + 4
		A = C
		goto q
	}
e:
	t = c + 104
	ah = *I(p.Add(a, v(u(l0))+40))
	if t != ah {
		c = t
		goto n
	}
k:
	ai = Fn24986(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto r
	}
	w = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if ak&1 == w {
		d = w
		goto c
	}
r:
	d = 1
	goto c
a:
	return 0
l:
	r = 2
	goto m
}
func Fn25065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, g, w, h, x, y, l, z, n, A, C, D, E, F, c i
	var d, G, H, K, e, L, N, O, f, o, q, P, Q, R, S, T i
	var V, r i
	var s, W j
	_, _, _ = y, Q, V
	t = m.G0
	b = t - 128
	m.G0 = b
	base.MemoryFill(m, b+44, i(0), i(84))
	g = 17704344
	w = i(*B(p.Add(a, base.MemoryEA(m, 17704344, 0, 1))))
	if w&15 != 0 {
		goto f
	}
	h = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if x == h {
		goto g
	}
f:
	y = Fn9547(m, g, 0)
	a = m.M
g:
	l = b + 108
	z = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17710088, 4)))
	if n == z {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+20))
	if u(C) <= u(n) {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4504, 1))))
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = E
	Fn52178(m, 1203, 0, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = l
c:
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6088, 4)))
	*I(p.Add(a, v(u(l0))+v(k[7]))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	*I(p.Add(a, v(u(q))+20)) = P + -1
	Q = Fn9550(m, 17704344)
	a = m.M
	R = *I(p.Add(a, v(u(l0))+3424))
	Fn16014(m, R, b+44)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = o
h:
	m.G0 = b + 128
	return r
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = T + 1
	V = Fn9550(m, 17704344)
	a = m.M
	r = 0
	goto h
a:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4560, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6088, 4)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if v(s-W) < 3600000000 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1
	*J(p.Add(a, v(u(c))+24)) = 0
	*J(p.Add(a, v(u(c))+8)) = s
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if d == 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(l1))+20))
	if u(G) <= u(d) {
		goto e
	}
	H = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
	*I(p.Add(a, v(u(b))+20)) = 127032
	*I(p.Add(a, v(u(b))+16)) = H
	Fn52178(m, 1226, 0, b+16)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	e = *I(p.Add(a, v(u(l1))+44))
	if e == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(l1))+24))
	if u(L) < u(e) {
		goto d
	}
	N = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*I(p.Add(a, v(u(b))+4)) = 202642
	*I(p.Add(a, u(b))) = N
	Fn52178(m, 1226, 0, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	f = b + 112
	goto c
}
func Fn25164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, c, h, ao, s, ap, k, t, w, aq, ar, x, as, at, au, av i
	var y, H, K, l, L, z, n, aw, N, O, o, d, P, A, Q, R i
	var ax, S, C, T, ay, U, V, W, X, az, D, Y, Z, aa, aA, aB i
	var E, aC, ab, ac, e, aD, f, g, aE, aF, q, F, ad, aG, aH, ae i
	var af, aI, ag, aJ, aK, ah, aL, G, aM, ai, aN, aj, aO, ak, aP, al i
	var am, aQ, aR, r i
	an = m.G0
	c = an - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	s = *I(p.Add(a, v(u(h))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 136, 4)))
	t = i(u(k+31)>>3) & 536870908
	w = (t + 7) & 1073741816
	if u(ao-s) < u(w) {
		goto i
	}
	*I(p.Add(a, v(u(h))+4)) = s + w
	x = s
j:
	if x != 0 {
		goto k
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	au = Fn25163(m, l0, l1, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	r = au
a:
	m.G0 = c + 16
	return r
i:
	aq = Fn52150(m, h, w)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		x = aq
		goto j
	}
e:
	return 0
k:
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, u(c))) = x
	y = *I(p.Add(a, v(u(c))+4))
	H = 7
	K = y + H
	l = i(-2) << (uint(K&H) % 32)
	L = *I(p.Add(a, u(c)))
	if y != 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+12)) = L
m:
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+11)) = b(l)
b:
	n = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, v(u(c))+4))
	N = i(u(aw+31)>>3) & 536870908
	if N == 0 {
		goto n
	}
	base.MemoryFill(m, n, i(0), N)
n:
	O = *I(p.Add(a, v(u(c))+4))
	if u(O) < u(k) {
		goto o
	}
	o = k
p:
	d = i(u(o) >> 3)
	P = *I(p.Add(a, u(c)))
	if u(o) < 8 {
		goto f
	}
	if d == 0 {
		goto f
	}
	base.MemoryFill(m, P, i(255), d)
f:
	A = P + d
	Q = o & 7
	if Q == 0 {
		C = d
		T = A
		goto q
	}
	R = -1
	ax = i(j(R<<(uint(Q)%32)) ^ j(R))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(ax)
	S = 1
	C = d + S
	T = A + S
q:
	ay = *I(p.Add(a, v(u(c))+4))
	U = i(u(ay+7) >> 3)
	if U == C {
		goto g
	}
	V = U - C
	if V == 0 {
		goto g
	}
	base.MemoryFill(m, T, i(0), V)
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if X == 0 {
		goto c
	}
	az = *I(p.Add(a, v(u(c))+8))
	D = *I(p.Add(a, v(u(c))+12))
	Y = X
	Z = W
r:
	aa = Fn25163(m, l0, l1, Y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	switch aa + 1 {
	case 0:
		goto d
	case 1:
		r = aa
		goto a
	default:
	}
	aB = *I(p.Add(a, v(u(l1))+56))
	E = aB + 132
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ab = 31
	ac = 5
	e = i(u(aC+ab) >> (uint(ac) % 32))
	aD = *I(p.Add(a, v(u(c))+4))
	f = i(u(aD+ab) >> (uint(ac) % 32))
	if u(e) < u(f) {
		goto s
	}
	g = f
t:
	if g == 0 {
		goto u
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, u(E)))
	q = aE
	F = aF
	ad = g
v:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(q))) = aG & aH
	ae = 4
	af = ad + -1
	if af != 0 {
		q = q + ae
		F = F + ae
		ad = af
		goto v
	}
u:
	if u(f) < u(e) {
		goto w
	}
	aI = *I(p.Add(a, u(c)))
	ag = aI + e<<2 + -4
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, u(ag))) = aJ & (aK ^ -1)
w:
	if u(f) <= u(e) {
		goto d
	}
	ah = (f - g) << 2
	if ah == 0 {
		goto d
	}
	aL = *I(p.Add(a, u(c)))
	base.MemoryFill(m, aL+g<<2, i(0), ah)
d:
	if u(D) <= u(n) {
		goto x
	}
	G = n
y:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aM != 0 {
		goto h
	}
	ai = G + 4
	if u(ai) < u(D) {
		G = ai
		goto y
	}
x:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aN&(az^-1) != 0 {
		goto h
	}
	r = 0
	goto a
l:
	z = 3
	*I(p.Add(a, v(u(c))+12)) = L + i(u(y+31)>>(uint(z)%32))&536870908 + -4
	switch i(u(K)>>(uint(z)%32)) & z {
	default:
		goto m
	case 1:
		goto z
	case 2:
		goto A
	case 3:
	}
	*I(p.Add(a, v(u(c))+8)) = -16777216
	*B(p.Add(a, v(u(c))+10)) = b(l)
	goto b
A:
	*I(p.Add(a, v(u(c))+8)) = -256
	*B(p.Add(a, v(u(c))+9)) = b(l)
	goto b
z:
	*I(p.Add(a, v(u(c))+8)) = -1
	*B(p.Add(a, v(u(c))+8)) = b(l)
	goto b
o:
	o = O
	goto p
c:
	if t == 0 {
		goto B
	}
	aQ = *I(p.Add(a, v(u(l1))+56))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 132, 4)))
	base.MemoryCopy(m, aR, n, t)
B:
	r = 1
	goto a
s:
	g = e
	goto t
h:
	aj = *I(p.Add(a, v(u(l1))+56))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 136, 4)))
	ak = i(u(aO+31)>>3) & 536870908
	if ak == 0 {
		goto C
	}
	aP = *I(p.Add(a, v(u(aj))+132))
	base.MemoryFill(m, aP, i(0), ak)
C:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if am != 0 {
		Y = am
		Z = al
		goto r
	}
	goto c
	goto c
}
func Fn26636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, x, y, e, z, f, A, C, D, E, F, G, g, H, K i
	var L, N, O, P, Q, h, R, S, k, T, U, V, W, X, Y, Z i
	var aa, l, n, ab, ac, ad, ae, af, o, q, d, r, ag, ah, ai, aj i
	var s, t i
	var ak j
	_, _, _, _, _, _, _, _ = C, F, O, U, W, Z, ac, ag
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn26637(m, x, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = l1 + 128
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 1))))
	if z != 1 {
		g = e
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	C = Fn28764(m, l3, 997320, 11)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn26631(m, l0, A, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn28764(m, l3, 853674, 23)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = f
f:
	H = i(*B(p.Add(a, v(u(l1))+116)))
	if H != 0 {
		goto c
	}
	K = i(*B(p.Add(a, v(u(l1))+118)))
	if K != 0 {
		goto c
	}
	L = i(*B(p.Add(a, v(u(l1))+117)))
	if L != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if N != 1 {
		goto b
	}
c:
	O = Fn28764(m, l3, 997320, 11)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(l1))+118)))
	if Q != 0 {
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != 1 {
		k = h
		goto h
	}
g:
	Fn26630(m, l0, l1, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = S
h:
	T = i(*B(p.Add(a, v(u(l1))+116)))
	if T != 1 {
		goto e
	}
	if k != 0 {
		goto e
	}
	U = Fn28764(m, l3, 1529429, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn28764(m, l3, 1017055, 8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	ae = *I(p.Add(a, v(u(l1))+136))
	if ae == 0 {
		goto d
	}
	af = i(*B(p.Add(a, v(u(l1))+140)))
	if af != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == 0 {
		goto d
	}
	d = q
	r = o
i:
	ag = Fn28764(m, l3, 997316, 15)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn26631(m, l0, d, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn26632(m, l0, d, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 0 {
		d = t
		r = s
		goto i
	}
d:
	m.G0 = c + 32
	return
a:
	return
e:
	Y = *I(p.Add(a, v(u(l1))+84))
	if Y == 0 {
		goto b
	}
	Z = Fn28764(m, l3, 1529939, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(l)
	*I(p.Add(a, v(u(c))+24)) = l
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = n
	ak = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, v(u(c))+12)) = ak
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = Fn44023(m, ab, n, c+12, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, H, j, l, r, s, d, J, c, K, L, f, N, O, P, t i
	var Q, R, S, T, U, V, W, X, Y, Z, aa, g, w, x, y, z i
	var n, ab, A, ac, o, ad, ae, e, C, af, D, E, q, F, G i
	if l1 != 0 {
		goto g
	}
	h = 0
	q = h
	F = h
	G = h
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4))) = q
	*I(p.Add(a, v(u(l0))+324)) = F
	*I(p.Add(a, v(u(l0))+328)) = G + q
	return
g:
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))) = b(H)
	j = 0
	l = l1
	r = j
	s = j
	d = j
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 176, 4)))
	f = m.T0[L].(func(*base.Module, i) i)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if f == 0 {
		goto j
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 168, 4)))
	t = m.T0[P].(func(*base.Module, i) i)(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	switch t + -15 {
	case 0:
		goto d
	case 1:
		goto c
	default:
	}
	switch t + -252 {
	case 0:
		goto e
	case 1:
		goto d
	default:
	}
	S = *I(p.Add(a, u(f)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 108, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = U + d
a:
	C = s + 1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	D = r + af
	E = *I(p.Add(a, u(l)))
	if E != 0 {
		l = E
		r = D
		s = C
		d = e
		goto i
	}
	q = D
	F = C
	G = e
	goto h
k:
	ae = *I(p.Add(a, v(u(c))+80))
	e = d + ae + 2
	goto a
e:
	e = d + 16777216
	goto a
f:
	if o != 252 {
		goto k
	}
	goto e
l:
	Fn52178(m, 1041, 1024, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	e = d
	goto a
c:
	e = d + 8
	goto a
j:
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 84, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	switch Y {
	case 0:
		goto m
	case 1, 2:
		goto c
	default:
		goto l
	case 4:
		goto n
	}
b:
	return
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	e = d + R + 2
	goto a
m:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if 19 < u(o) {
		goto f
	}
	if i(1)<<(uint(o)%32)&949376 == 0 {
		goto f
	}
	goto c
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	w = aa - g - base.B2i32(g != 0)
	x = 9
	y = base.I32_div_s(w, x)
	z = -9
	n = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u((y*z+w)<<(uint(n)%32)+i(k[8]))), 0, 4)))
	A = base.I32_div_u_s(g, x)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u((A*z+g)<<(uint(n)%32)+i(k[8]))), 0, 4)))
	e = ab + d + ac + (y+A)<<(uint(n)%32)
	goto a
}
func Fn26998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, g, V, W, o, X, t, w, x, d, q, y, Y, Z, z, aa i
	var ab, r, ac, ad, ae, A, j, C, D, af, E, ag, ah, ai, aj, ak i
	var c, al, e, am, f, F, G, an, l, k, K, L, N, ao, ap, aq i
	var ar, O, s, as, P, n, at, Q, R, T i
	_, _ = ai, at
	U = m.G0
	g = U - 208
	m.G0 = g
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 316, 4)))
	o = m.T0[W].(func(*base.Module, i) i)(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if t == w {
		goto b
	}
	x = l3 + 4
	d = t
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		goto e
	}
	y = 0
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-48)), 0, 4)))
	z = y + Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	r = m.T0[ab].(func(*base.Module, i) i)(m, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if ae < 0 {
		goto g
	}
	A = r
h:
	j = 0
i:
	C = g + j
	if j == 192 {
		goto j
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	if D != 0 {
		j = j + 1
		goto i
	}
k:
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, E, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn16235(m, 424, ak, 9685386)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	e = c + 20
	am = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(am)
	f = 0
m:
	F = e + f
	if f == 192 {
		goto n
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(G)
	if G != 0 {
		f = f + 1
		goto m
	}
o:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	l = 0
	k = f + 8
p:
	K = e + k
	if l == 192 {
		goto q
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	N = 1
	if L != 0 {
		l = l + N
		k = k + N
		goto p
	}
r:
	ap = k + -5
	*H(p.Add(a, u(e))) = h(ap)
	aq = i(*H(p.Add(a, v(u(e))+2)))
	ar = k - aq + -8
	*H(p.Add(a, v(u(e))+4)) = h(ar)
	*I(p.Add(a, v(u(c))+420)) = 1434
	*I(p.Add(a, v(u(c))+416)) = 515174
	O = 0
	*I(p.Add(a, v(u(c))+16)) = O
	*J(p.Add(a, u(c))) = 10
	s = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = s
	if s == O {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = c + 8
s:
	*I(p.Add(a, v(u(c))+12)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = c
	as = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = as + 1
	P = d + 4
	n = *I(p.Add(a, v(u(o))+4))
	at = base.B2i32(d == n)
	if d == n {
		goto t
	}
	Q = P
u:
	if d == n {
		goto v
	}
	R = P
w:
	if R == w {
		goto b
	}
	d = Q
	goto d
c:
	m.G0 = g + 208
	return T
b:
	T = 0
	goto c
a:
	return 0
l:
	T = 1
	goto c
e:
	y = q + 32
	goto f
g:
	A = ad
	goto h
j:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(af)
	goto k
n:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(an)
	goto o
q:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ao)
	goto r
t:
	Q = d
	goto u
v:
	R = n
	goto w
}
func Fn28092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var y, g, c, z, A, l, n, C, o, D, E, F, G, K, q, L i
	var d, h, k, r, e, f, N, O, P, Q, R, S, T, V, W, X i
	var Y, s, t, w, Z, x, aa, ab, ac, ad j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	g = y + l5*24
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l4 == l2 {
		goto c
	}
	if l5 != 0 {
		goto c
	}
	z = i(*B(p.Add(a, v(u(l3))+4)))
	if z&1 == 0 {
		n = 8
		goto g
	}
	A = *I(p.Add(a, v(u(l3))+12))
	if A == 1 {
		goto h
	}
	l = 8
i:
	n = l
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, v(u(c))+100)) = C | n
j:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, v(u(c))+56)) = Y | j(1)<<(uint(base.I64_extend_i32_u(l4))%64)
k:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 109, 1))) = b(o)
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 164, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 2))))
	if F == K {
		goto l
	}
	s = j(*U(p.Add(a, v(u(l3))+4)))
	d = base.I32_wrap_i64(j(v(s&1024) >> 10))
	w = s
m:
	if w&128 == 0 {
		goto n
	}
	h = 0
	k = d
o:
	Z = *J(p.Add(a, v(u(c))+64))
	x = j(1) << (uint(base.I64_extend_i32_u(l4)) % 64)
	*J(p.Add(a, v(u(c))+64)) = Z | x
	if l7 == 0 {
		e = h
		f = k
		goto b
	}
	aa = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+88)) = aa | x
	e = h
	f = k
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 328, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, l1, l4, l5, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	if P&64 == 0 {
		goto d
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8)))
	*J(p.Add(a, v(u(l0))+272)) = ac | j(1)<<(uint(base.I64_extend_i32_u(l4))%64)
d:
	if e == 0 {
		goto e
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 328, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l1, l4, l5, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T&4 == 0 {
		goto e
	}
	ad = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+80)) = ad | j(1)<<(uint(base.I64_extend_i32_u(l4))%64)
e:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 18, 1))))
	if W&128 != 0 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if X != l5 {
		goto f
	}
	*I(p.Add(a, u(l6))) = l5 + 1
f:
	return
c:
	if l5 != 0 {
		goto k
	}
	goto j
h:
	l = 4
	goto i
n:
	if d|(l7^1) != 0 {
		e = 0
		f = d
		goto b
	}
	ab = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+72)) = ab | j(1)<<(uint(base.I64_extend_i32_u(l4))%64)
	r = 0
	e = r
	f = r
	goto b
l:
	t = j(*U(p.Add(a, v(u(l3))+4)))
	q = base.I32_wrap_i64(j(v(t&1024) >> 10))
	L = i(*B(p.Add(a, v(u(c))+100)))
	if L&16 == 0 {
		h = o
		k = q
		goto o
	}
	d = q
	w = t
	goto m
a:
	return
}
func Fn28267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, g, h, k, x, y, z, A, C, l, n, c, D, E, F i
	var G, o, H, q, J, K, L, N, O, P, Q, R, S, d, e, f i
	var r, T, U, V, W, X, s, Y, Z, t i
	var aa j
	_ = T
	w = m.G0
	b = w - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = b + 20
	*I(p.Add(a, v(u(b))+24)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 196, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 204, 4)))
	z = Fn46393(m, l1, g+1724, x, y, l2, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		t = 1
		goto e
	}
	Fn28268(m, l0, l1, b+20, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = 14814388
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = b + 8
	l = b + 20
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if c == 0 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))))
	if D != 0 {
		q = b + 8
		goto h
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(c))+104))
	G = *I(p.Add(a, v(u(c))+108))
	o = Fn28265(m, l0, E+1724, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	q = o
h:
	J = *I(p.Add(a, v(u(l0))+4))
	K = Fn28344(m, q, J+1724, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		l = n
		goto f
	}
c:
	s = 1
i:
	Fn28342(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	t = s
e:
	m.G0 = b + 32
	return t
a:
	return 0
b:
	V = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn28342(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto k
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if N|O != 0 {
		goto l
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if P|Q == 0 {
		goto m
	}
l:
	R = Fn28266(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto c
	}
m:
	d = b + 20
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 0 {
		s = 0
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	if r == 0 {
		d = e
		goto d
	}
	T = Fn23213(m, r, l1, l0, f+144, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	d = e
	goto d
k:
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
j:
	m.ExcPending = 0
	m.G0 = b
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
func Fn29514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, c, d, g, ah, y, z, A, C, D, q, E, F, ai, G, r i
	var e, h, H, aj, ak, al, s, t, K, L, N, O, am, an, ao, ap i
	var aq, ar, as, at, au, av, k, f, l, P, aw, w, Q, R, S, ax i
	var T, U, o, V, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, W i
	var aJ, aK, aL, aM, aN, X, n, Y, Z, x, aa, ab, ac, ad, ae i
	var aO, aP, af, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	_ = ax
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aP
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch ah + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aW
	E = 16
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aX
	F = 8
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aY
c:
	d = d + 64
	g = g + 4
	goto g
m:
	ai = Fn29563(m, l0)
	a = m.M
	G = Fn29563(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto d
	}
	k = h
	f = h
	l = h
o:
	if f != 1 {
		goto e
	}
	if k&e != -1 {
		goto e
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	aw = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aw)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ad = 16
	C = c + ad
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ad)), 0, 8))) = aT
	aU = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aU
	aV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aV
	goto c
j:
	y = 8
	ae = 16
	z = c + ae
	af = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = af
	Fn29578(m, c+y)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ae)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto c
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	ao = Fn29557(m, l5)
	a = m.M
	ap = Fn29558(m, am, an, ao)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn29557(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	av = Fn29558(m, ar, as, au)
	a = m.M
	k = s
	f = ap
	l = av
	goto o
d:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	al = Fn29557(m, l5)
	a = m.M
	s = Fn29558(m, aj, ak, al)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto d
e:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = S
	return
a:
	ax = base.B2i32(e != f)
	if e != f {
		goto f
	}
	if e != k {
		goto f
	}
	T = 1
	U = base.B2i32(f == T) ^ (r | base.B2i32(l != 0))
	o = U ^ T
	if base.B2i32(ai == 2)|r != 0 {
		n = o
		goto b
	}
	if l*e != -1 {
		n = o
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn29558(m, ay, az, aB)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+4))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn29554(m, l5)
	a = m.M
	aG = *I(p.Add(a, v(u(l5))+8))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn29558(m, aE, aF, aH)
	a = m.M
	if aC*aI != 1 {
		n = o
		goto b
	}
	W = *I(p.Add(a, v(u(l5))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aL = *I(p.Add(a, v(u(l5))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn29558(m, aJ, aK, aM)
	a = m.M
	if aN*l == -1 {
		goto u
	}
	X = o
v:
	n = X
b:
	Y = l2 + 32
	Z = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+n<<(uint(Z)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+(n^x)<<(uint(Z)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
f:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	aa = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	*I(p.Add(a, v(u(l2))+32)) = aa
	return
u:
	X = U
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	ab = 1
	if f == ab {
		goto y
	}
	ac = ab
z:
	*I(p.Add(a, v(u(l2))+32)) = ac
	return
y:
	ac = 2
	goto z
}
func Fn29515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, ag, G, r i
	var e, h, H, ah, ai, aj, s, t, K, L, N, O, ak, al, am, an i
	var ao, ap, aq, ar, as, at, k, f, l, P, au, w, Q, R, S, av i
	var n, T, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, U, aH, aI i
	var aJ, aK, aL, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aM, aN, ad, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	_ = av
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aN
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aU
	E = 16
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aV
	F = 8
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aW
c:
	d = d + 64
	g = g + 4
	goto g
m:
	ag = Fn29563(m, l0)
	a = m.M
	G = Fn29563(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto d
	}
	k = h
	f = h
	l = h
o:
	if f != 1 {
		goto e
	}
	if k&e != -1 {
		goto e
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	au = 1
	*B(p.Add(a, v(u(l2))+20)) = b(au)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aR
	aS = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aS
	aT = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	goto c
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aO
	aP = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aP
	aQ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aQ
	goto c
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	am = Fn29557(m, l5)
	a = m.M
	an = Fn29558(m, ak, al, am)
	a = m.M
	ao = *I(p.Add(a, v(u(l5))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn29557(m, l5)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn29558(m, ap, aq, as)
	a = m.M
	k = s
	f = an
	l = at
	goto o
d:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aj = Fn29557(m, l5)
	a = m.M
	s = Fn29558(m, ah, ai, aj)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto d
e:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	av = base.B2i32(e != f)
	if e != f {
		goto f
	}
	if e != k {
		goto f
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if base.B2i32(ag == 2)|r != 0 {
		o = n
		goto b
	}
	if l*e != -1 {
		o = n
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn29558(m, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn29554(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn29558(m, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto b
	}
	U = *I(p.Add(a, v(u(l5))+8))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+4))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn29558(m, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto u
	}
	V = n
v:
	o = V
b:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
f:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn29998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, c, d, g, ah, y, z, A, C, D, q, E, F, ai, G, r i
	var e, h, H, aj, ak, al, s, t, K, L, N, O, am, an, ao, ap i
	var aq, ar, as, at, au, av, k, f, l, P, aw, w, Q, R, S, ax i
	var T, U, o, V, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, W i
	var aJ, aK, aL, aM, aN, X, n, Y, Z, x, aa, ab, ac, ad, ae i
	var aO, aP, af, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	_ = ax
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aP
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch ah + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aW
	E = 16
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aX
	F = 8
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aY
c:
	d = d + 64
	g = g + 4
	goto g
m:
	ai = Fn30044(m, l0)
	a = m.M
	G = Fn30044(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto d
	}
	k = h
	f = h
	l = h
o:
	if f != 1 {
		goto e
	}
	if k&e != -1 {
		goto e
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	aw = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aw)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ad = 16
	C = c + ad
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ad)), 0, 8))) = aT
	aU = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aU
	aV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aV
	goto c
j:
	y = 8
	ae = 16
	z = c + ae
	af = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = af
	Fn29578(m, c+y)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ae)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto c
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	ao = Fn30038(m, l5)
	a = m.M
	ap = Fn30039(m, l5, am, an, ao)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn30038(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	av = Fn30039(m, l5, ar, as, au)
	a = m.M
	k = s
	f = ap
	l = av
	goto o
d:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	al = Fn30038(m, l5)
	a = m.M
	s = Fn30039(m, l5, aj, ak, al)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto d
e:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = S
	return
a:
	ax = base.B2i32(e != f)
	if e != f {
		goto f
	}
	if e != k {
		goto f
	}
	T = 1
	U = base.B2i32(f == T) ^ (r | base.B2i32(l != 0))
	o = U ^ T
	if base.B2i32(ai == 2)|r != 0 {
		n = o
		goto b
	}
	if l*e != -1 {
		n = o
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn30039(m, l5, ay, az, aB)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+16))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn30035(m, l5)
	a = m.M
	aG = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn30039(m, l5, aE, aF, aH)
	a = m.M
	if aC*aI != 1 {
		n = o
		goto b
	}
	W = *I(p.Add(a, v(u(l5))+20))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aL = *I(p.Add(a, v(u(l5))+16))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn30039(m, l5, aJ, aK, aM)
	a = m.M
	if aN*l == -1 {
		goto u
	}
	X = o
v:
	n = X
b:
	Y = l2 + 32
	Z = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+n<<(uint(Z)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+(n^x)<<(uint(Z)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
f:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	aa = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	*I(p.Add(a, v(u(l2))+32)) = aa
	return
u:
	X = U
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	ab = 1
	if f == ab {
		goto y
	}
	ac = ab
z:
	*I(p.Add(a, v(u(l2))+32)) = ac
	return
y:
	ac = 2
	goto z
}
func Fn29999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, ag, G, r i
	var e, h, H, ah, ai, aj, s, t, K, L, N, O, ak, al, am, an i
	var ao, ap, aq, ar, as, at, k, f, l, P, au, w, Q, R, S, av i
	var n, T, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, U, aH, aI i
	var aJ, aK, aL, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aM, aN, ad, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	_ = av
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aN
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aU
	E = 16
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aV
	F = 8
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aW
c:
	d = d + 64
	g = g + 4
	goto g
m:
	ag = Fn30044(m, l0)
	a = m.M
	G = Fn30044(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto d
	}
	k = h
	f = h
	l = h
o:
	if f != 1 {
		goto e
	}
	if k&e != -1 {
		goto e
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	au = 1
	*B(p.Add(a, v(u(l2))+20)) = b(au)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aR
	aS = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aS
	aT = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	goto c
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aO
	aP = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aP
	aQ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aQ
	goto c
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	am = Fn30038(m, l5)
	a = m.M
	an = Fn30039(m, l5, ak, al, am)
	a = m.M
	ao = *I(p.Add(a, v(u(l5))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn30038(m, l5)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn30039(m, l5, ap, aq, as)
	a = m.M
	k = s
	f = an
	l = at
	goto o
d:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aj = Fn30038(m, l5)
	a = m.M
	s = Fn30039(m, l5, ah, ai, aj)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto d
e:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	av = base.B2i32(e != f)
	if e != f {
		goto f
	}
	if e != k {
		goto f
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if base.B2i32(ag == 2)|r != 0 {
		o = n
		goto b
	}
	if l*e != -1 {
		o = n
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn30035(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto b
	}
	U = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto u
	}
	V = n
v:
	o = V
b:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
f:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn35221(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var g, b, h, k, l, n, e, o, q, r, s, t, w, x, y, z i
	var A, B, C, E, f, F, G, H, J, K, L, N, O, P, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah d
	var c d
	var ai j
	_ = P
	g = m.G0
	b = g - 80
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841228
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = e
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+48)) = S
	T = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+40)) = T
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = U
	V = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+64)) = V
	W = Fn35219(m, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = W
b:
	m.G0 = b + 80
	return c
a:
	O = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto f
	}
	m.ExcPending = 1
c:
	return d(0)
e:
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 148, 4)))
	Y = m.T0[r].(func(*base.Module, i, d) d)(m, l0, X)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 148, 4)))
	aa = m.T0[w].(func(*base.Module, i, d) d)(m, l0, Z)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ab = *D(p.Add(a, v(u(l1))+8))
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 148, 4)))
	ac = m.T0[z].(func(*base.Module, i, d) d)(m, l0, ab)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 148, 4)))
	ae = m.T0[C].(func(*base.Module, i, d) d)(m, l0, ad)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = aa
	*D(p.Add(a, v(u(b))+40)) = Y
	*I(p.Add(a, v(u(b))+24)) = 10841468
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = ae
	*D(p.Add(a, v(u(b))+64)) = ac
	f = 10841392
	*I(p.Add(a, v(u(b))+32)) = f
	*I(p.Add(a, v(u(b))+56)) = f
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	af = m.T0[G].(func(*base.Module, i) d)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 120, 4)))
	ag = m.T0[K].(func(*base.Module, i) d)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+16)) = ag
	*D(p.Add(a, v(u(b))+8)) = af
	ah = Fn35222(m, b+24, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = ah
	goto b
f:
	m.G0 = b
	P = Fn9042(m, i(ai))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	c = d(0)
	goto b
}
func Fn35350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, C, e, D, E, F, k, l, G, n, H, K, L, N, c, h i
	var O, f, P, Q, R, o, q, S, r, T, U, V, W, d, X, s i
	var t, Y, Z, w, x, aa, ab, ac, y, z, ad, ae, af, A i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av j
	g = 0
	C = Fn29551(m, l1)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	e = l1 + 8
	D = Fn29550(m, e)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	E = Fn29552(m, l1)
	a = m.M
	if E == 0 {
		c = g
		goto a
	}
	F = Fn29553(m, l1)
	a = m.M
	if F != 0 {
		goto d
	}
	k = 0
	l = Fn29522(m, e)
	a = m.M
	G = Fn29526(m, e)
	a = m.M
	if l != k-G {
		c = k
		goto a
	}
	if l != 0 {
		c = 1
		goto a
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	L = Fn29554(m, e)
	a = m.M
	N = Fn29555(m, H, K, L)
	a = m.M
	c = base.B2i32(N == -1)
a:
	h = 0
	O = Fn29553(m, l1)
	a = m.M
	if O != 0 {
		d = h
		goto b
	}
	f = l1 + 8
	P = Fn29524(m, f)
	a = m.M
	if P != 0 {
		d = h
		goto b
	}
	Q = Fn29556(m, l1)
	a = m.M
	if Q == 0 {
		d = h
		goto b
	}
	R = Fn29551(m, l1)
	a = m.M
	if R != 0 {
		goto e
	}
	o = 0
	q = Fn29523(m, f)
	a = m.M
	S = Fn29525(m, f)
	a = m.M
	if q != o-S {
		d = o
		goto b
	}
	if q != 0 {
		d = 1
		goto b
	}
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	V = Fn29557(m, f)
	a = m.M
	W = Fn29555(m, T, U, V)
	a = m.M
	d = base.B2i32(W == -1)
b:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	s = 1
	t = c & base.B2i32(X == s)
	if t != s {
		goto f
	}
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(Y)
	Z = 1
	*B(p.Add(a, v(u(l0))+92)) = b(Z)
	*I(p.Add(a, v(u(l0))+16)) = 4
	w = 64
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ag
	ah = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, u(l0))) = ah
	ai = *J(p.Add(a, v(u(l1))+128))
	*J(p.Add(a, v(u(l0))+56)) = ai
	x = 136
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l1+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	an = *J(p.Add(a, v(u(l1))+152))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = al
	*I(p.Add(a, v(u(l0))+96)) = 2
	*J(p.Add(a, v(u(l0))+120)) = an
	Fn35345(m, l2, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	Fn35345(m, l2, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
f:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 4)))
	y = 1
	if d&base.B2i32(ac == y) != y {
		A = t
		goto g
	}
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(z)
	ad = 0
	*B(p.Add(a, v(u(l0))+92)) = b(ad)
	*I(p.Add(a, v(u(l0))+16)) = 4
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ao
	ap = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, u(l0))) = ap
	aq = *J(p.Add(a, v(u(l1))+72))
	*J(p.Add(a, v(u(l0))+56)) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l1+104)), 0, 8)))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1+112)), 0, 8)))
	av = *J(p.Add(a, v(u(l1))+96))
	*I(p.Add(a, v(u(l0))+32)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = au
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = at
	*I(p.Add(a, v(u(l0))+96)) = 3
	*J(p.Add(a, v(u(l0))+120)) = av
	Fn35345(m, l2, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	Fn35345(m, l2, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	A = z
g:
	return A
c:
	return 0
}
func Fn35749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, s, c, d, t, w, x, y, z, e, f, A, g i
	var h, k, C, D, l i
	var E, F, G, H, K, L, N, O, P, Q, R, S, T, U, V, W j
	n = Fn30003(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn30004(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	c = 1
	d = n & base.B2i32(s == c)
	if d != c {
		goto b
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(t)
	w = 1
	*B(p.Add(a, v(u(l0))+92)) = b(w)
	*I(p.Add(a, v(u(l0))+16)) = 4
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = E
	F = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, u(l0))) = F
	G = *J(p.Add(a, v(u(l1))+152))
	*J(p.Add(a, v(u(l0))+56)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1+184)), 0, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+192)), 0, 8)))
	O = *J(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, v(u(l0))+32)) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = L
	*I(p.Add(a, v(u(l0))+96)) = 2
	*J(p.Add(a, v(u(l0))+120)) = O
	Fn35744(m, l2, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	Fn35744(m, l2, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
	e = 1
	if q&base.B2i32(z == e) != e {
		l = d
		goto c
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(f)
	A = 0
	*B(p.Add(a, v(u(l0))+92)) = b(A)
	*I(p.Add(a, v(u(l0))+16)) = 4
	g = 72
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = P
	Q = *J(p.Add(a, v(u(l1))+64))
	*J(p.Add(a, u(l0))) = Q
	R = *J(p.Add(a, v(u(l1))+96))
	*J(p.Add(a, v(u(l0))+56)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = T
	h = 128
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	k = 136
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	W = *J(p.Add(a, v(u(l1))+120))
	*I(p.Add(a, v(u(l0))+32)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = U
	*I(p.Add(a, v(u(l0))+96)) = 3
	*J(p.Add(a, v(u(l0))+120)) = W
	Fn35744(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	Fn35744(m, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = f
c:
	return l
a:
	return 0
}
func Fn37581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, c, y, z, l, A, n, B, C, E, F, G, H, J, K i
	var g, L, N, o, O, P, Q, q, R, S, T, U, V, r, s, k i
	var t, W, X, Y, Z, aa, ab, h i
	var e, f d
	var w j
	_, _ = W, Z
	x = m.G0
	b = x - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 10845080
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = e
	f = *D(p.Add(a, v(u(l0))+24))
	*D(p.Add(a, v(u(b))+96)) = f
	*D(p.Add(a, v(u(b))+88)) = e
	*D(p.Add(a, v(u(b))+80)) = f
	*D(p.Add(a, v(u(b))+72)) = e
	*D(p.Add(a, v(u(b))+64)) = f
	*D(p.Add(a, v(u(b))+48)) = e
	*D(p.Add(a, v(u(b))+40)) = f
	*D(p.Add(a, v(u(b))+32)) = e
	*D(p.Add(a, v(u(b))+24)) = f
	*D(p.Add(a, v(u(b))+16)) = e
	*D(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, u(b))) = 10888904
	c = 0
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	l = m.T0[z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = base.B2i32(u(l) <= u(c))
	if u(l) <= u(c) {
		h = n
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 68, 4)))
	E = m.T0[C].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, l0, E)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		h = n
		goto b
	}
	g = 0
e:
	if c == g {
		goto f
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 68, 4)))
	o = m.T0[N].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	q = m.T0[Q].(func(*base.Module, i, i) i)(m, l1, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn35238(m, b+56, o, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn37738(m, b, o, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	if U != 0 {
		goto c
	}
	h = 0
b:
	m.G0 = b + 112
	return h
a:
	return 0
c:
	g = g + 1
	goto e
f:
	c = c + 1
	goto d
g:
	r = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if r != 0 {
		m.ExcPending = 1
		goto a
	}
	s = i(w)
	m.G0 = b
	k = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 10888740
	t = 0
	*I(p.Add(a, u(k))) = t
	W = Fn9026(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if Y != 1 {
		goto h
	}
	Z = Fn9042(m, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = t
	goto b
h:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn37872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, f, c, h, s, g, t, w, x, y, e, z, A, C, D i
	var E, F, G, H, d, K, k, L, N, O, P, Q, R, S, T, U i
	var V, l, W, X, Y, Z, n, aa, ab, ac, ad, ae, af, o i
	var ag, ah j
	q = 0
	r = m.G0
	f = r - 32
	m.G0 = f
	c = Fn29445(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	*B(p.Add(a, v(u(c))+9)) = b(q)
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = ah
	h = Fn32743(m, l0, l1, f+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if h < 1 {
		goto h
	}
	g = *I(p.Add(a, v(u(c))+12))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if t != 70 {
		goto i
	}
	w = 1
	*B(p.Add(a, v(u(c))+9)) = b(w)
	d = g
a:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	k = K + -48
	if 22 < u(k) {
		goto c
	}
	if i(1)<<(uint(k)%32)&4194307 == 0 {
		goto c
	}
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
d:
	P = i(*B(p.Add(a, v(u(c))+9)))
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(c))+12))
	R = Fn37993(m, Q, c)
	a = m.M
	if R != 0 {
		goto j
	}
	S = *I(p.Add(a, v(u(c))+12))
	T = Fn37994(m, S, c)
	a = m.M
	if T == 0 {
		goto b
	}
j:
	U = *I(p.Add(a, v(u(c))+12))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 6, 1))))
	l = V + -48
	if 22 < u(l) {
		goto e
	}
	if i(1)<<(uint(l)%32)&4194307 == 0 {
		goto e
	}
	W = 1
	*B(p.Add(a, v(u(c))+9)) = b(W)
f:
	Z = *I(p.Add(a, v(u(c))+12))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 7, 1))))
	if n == 70 {
		goto k
	}
	if n != 48 {
		goto l
	}
k:
	aa = 1
	*B(p.Add(a, v(u(c))+9)) = b(aa)
b:
	ad = i(*B(p.Add(a, v(u(c))+9)))
	if ad != 0 {
		o = 0
		goto m
	}
	ae = *I(p.Add(a, v(u(c))+12))
	af = Fn37966(m, ae, c)
	a = m.M
	o = af
m:
	m.G0 = f + 32
	return o
h:
	e = *I(p.Add(a, v(u(c))+12))
	if h != 0 {
		goto n
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if z != 70 {
		goto o
	}
	A = 1
	*B(p.Add(a, v(u(c))+9)) = b(A)
	d = e
	goto a
g:
	return 0
i:
	x = i(*B(p.Add(a, u(c))))
	if 245 < u((x+-58)&255) {
		d = g
		goto a
	}
	y = 48
	*B(p.Add(a, u(c))) = b(y)
	d = g
	goto a
n:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if E != 70 {
		goto p
	}
	F = 1
	*B(p.Add(a, v(u(c))+9)) = b(F)
	d = e
	goto a
o:
	C = i(*B(p.Add(a, v(u(c))+1)))
	if 245 < u((C+-58)&255) {
		d = e
		goto a
	}
	D = 48
	*B(p.Add(a, v(u(c))+1)) = b(D)
	d = e
	goto a
p:
	G = i(*B(p.Add(a, v(u(c))+2)))
	if 245 < u((G+-58)&255) {
		d = e
		goto a
	}
	H = 48
	*B(p.Add(a, v(u(c))+2)) = b(H)
	d = e
	goto a
c:
	N = i(*B(p.Add(a, v(u(c))+8)))
	if 247 < u((N+-58)&255) {
		goto d
	}
	O = 50
	*B(p.Add(a, v(u(c))+8)) = b(O)
	goto d
e:
	X = i(*B(p.Add(a, v(u(c))+6)))
	if 247 < u((X+-58)&255) {
		goto f
	}
	Y = 50
	*B(p.Add(a, v(u(c))+6)) = b(Y)
	goto f
l:
	ab = i(*B(p.Add(a, v(u(c))+7)))
	if 246 < u((ab+-58)&255) {
		goto q
	}
	ac = 49
	*B(p.Add(a, v(u(c))+7)) = b(ac)
q:
	goto b
}
func Fn38126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38135(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38135(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38135(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38135(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn38146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, d, t, w, x, y, z, j, A, e, B, C, D, E i
	var F, f, k, l, G, g, H, J, K, L, N, n, o, O, h, P i
	var Q, R, S, T, q, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t != w {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
		j = base.B2i32(y < z)
	} else {
		x = Fn38155(m, d+15, l1, l0)
		a = m.M
		j = x
	}
	m.G0 = d + 16
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	C = *I(p.Add(a, v(u(l1))+104))
	if B != C {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		f = base.B2i32(E < F)
	} else {
		D = Fn38155(m, e+15, l2, l1)
		a = m.M
		f = D
	}
	m.G0 = e + 16
	if j != 0 {
		if f == 0 {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, b+8, i(164))
			o = 1
			O = m.G0
			h = O - 16
			m.G0 = h
			P = *I(p.Add(a, v(u(l2))+104))
			Q = *I(p.Add(a, v(u(l1))+104))
			if P != Q {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				q = base.B2i32(S < T)
			} else {
				R = Fn38155(m, h+15, l2, l1)
				a = m.M
				q = R
			}
			m.G0 = h + 16
			if q == 0 {
				c = o
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				c = o
			}
		} else {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			c = 1
		}
	} else {
		k = 0
		if f == k {
			c = k
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			l = 1
			G = m.G0
			g = G - 16
			m.G0 = g
			H = *I(p.Add(a, v(u(l1))+104))
			J = *I(p.Add(a, v(u(l0))+104))
			if H != J {
				L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
				n = base.B2i32(L < N)
			} else {
				K = Fn38155(m, g+15, l1, l0)
				a = m.M
				n = K
			}
			m.G0 = g + 16
			if n == 0 {
				c = l
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
				c = l
			}
		}
	}
	m.G0 = b + 176
	return c
}
func Fn38200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 100
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38209(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 100
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38209(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 100
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38209(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 100
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38209(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn38433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38442(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38442(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38442(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38442(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn38453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, d, t, w, x, y, z, j, A, e, B, C, D, E i
	var F, f, k, l, G, g, H, J, K, L, N, n, o, O, h, P i
	var Q, R, S, T, q, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t != w {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
		j = base.B2i32(y < z)
	} else {
		x = Fn38462(m, d+15, l1, l0)
		a = m.M
		j = x
	}
	m.G0 = d + 16
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	C = *I(p.Add(a, v(u(l1))+104))
	if B != C {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		f = base.B2i32(E < F)
	} else {
		D = Fn38462(m, e+15, l2, l1)
		a = m.M
		f = D
	}
	m.G0 = e + 16
	if j != 0 {
		if f == 0 {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, b+8, i(164))
			o = 1
			O = m.G0
			h = O - 16
			m.G0 = h
			P = *I(p.Add(a, v(u(l2))+104))
			Q = *I(p.Add(a, v(u(l1))+104))
			if P != Q {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				q = base.B2i32(S < T)
			} else {
				R = Fn38462(m, h+15, l2, l1)
				a = m.M
				q = R
			}
			m.G0 = h + 16
			if q == 0 {
				c = o
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				c = o
			}
		} else {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			c = 1
		}
	} else {
		k = 0
		if f == k {
			c = k
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			l = 1
			G = m.G0
			g = G - 16
			m.G0 = g
			H = *I(p.Add(a, v(u(l1))+104))
			J = *I(p.Add(a, v(u(l0))+104))
			if H != J {
				L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
				n = base.B2i32(L < N)
			} else {
				K = Fn38462(m, g+15, l1, l0)
				a = m.M
				n = K
			}
			m.G0 = g + 16
			if n == 0 {
				c = l
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
				c = l
			}
		}
	}
	m.G0 = b + 176
	return c
}
func Fn38502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 100
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38511(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 100
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38511(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 100
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38511(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 100
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38511(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn38718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38727(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38727(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38727(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38727(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn38738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, d, t, w, x, y, z, j, A, e, B, C, D, E i
	var F, f, k, l, G, g, H, J, K, L, N, n, o, O, h, P i
	var Q, R, S, T, q, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t != w {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
		j = base.B2i32(y < z)
	} else {
		x = Fn38747(m, d+15, l1, l0)
		a = m.M
		j = x
	}
	m.G0 = d + 16
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	C = *I(p.Add(a, v(u(l1))+104))
	if B != C {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		f = base.B2i32(E < F)
	} else {
		D = Fn38747(m, e+15, l2, l1)
		a = m.M
		f = D
	}
	m.G0 = e + 16
	if j != 0 {
		if f == 0 {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, b+8, i(164))
			o = 1
			O = m.G0
			h = O - 16
			m.G0 = h
			P = *I(p.Add(a, v(u(l2))+104))
			Q = *I(p.Add(a, v(u(l1))+104))
			if P != Q {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				q = base.B2i32(S < T)
			} else {
				R = Fn38747(m, h+15, l2, l1)
				a = m.M
				q = R
			}
			m.G0 = h + 16
			if q == 0 {
				c = o
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				c = o
			}
		} else {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			c = 1
		}
	} else {
		k = 0
		if f == k {
			c = k
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			l = 1
			G = m.G0
			g = G - 16
			m.G0 = g
			H = *I(p.Add(a, v(u(l1))+104))
			J = *I(p.Add(a, v(u(l0))+104))
			if H != J {
				L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
				n = base.B2i32(L < N)
			} else {
				K = Fn38747(m, g+15, l1, l0)
				a = m.M
				n = K
			}
			m.G0 = g + 16
			if n == 0 {
				c = l
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
				c = l
			}
		}
	}
	m.G0 = b + 176
	return c
}
func Fn38780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 100
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38789(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 100
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38789(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 100
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38789(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 100
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38789(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn38961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 36
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn38970(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 36
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn38970(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 36
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn38970(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 36
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn38970(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn38981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, d, t, w, x, y, z, j, A, e, B, C, D, E i
	var F, f, k, l, G, g, H, J, K, L, N, n, o, O, h, P i
	var Q, R, S, T, q, c i
	r = m.G0
	b = r - 176
	m.G0 = b
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t != w {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
		j = base.B2i32(y < z)
	} else {
		x = Fn38990(m, d+15, l1, l0)
		a = m.M
		j = x
	}
	m.G0 = d + 16
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	C = *I(p.Add(a, v(u(l1))+104))
	if B != C {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
		f = base.B2i32(E < F)
	} else {
		D = Fn38990(m, e+15, l2, l1)
		a = m.M
		f = D
	}
	m.G0 = e + 16
	if j != 0 {
		if f == 0 {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, b+8, i(164))
			o = 1
			O = m.G0
			h = O - 16
			m.G0 = h
			P = *I(p.Add(a, v(u(l2))+104))
			Q = *I(p.Add(a, v(u(l1))+104))
			if P != Q {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				q = base.B2i32(S < T)
			} else {
				R = Fn38990(m, h+15, l2, l1)
				a = m.M
				q = R
			}
			m.G0 = h + 16
			if q == 0 {
				c = o
			} else {
				base.MemoryCopy(m, b+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, b+8, i(164))
				c = o
			}
		} else {
			base.MemoryCopy(m, b+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			c = 1
		}
	} else {
		k = 0
		if f == k {
			c = k
		} else {
			base.MemoryCopy(m, b+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, b+8, i(164))
			l = 1
			G = m.G0
			g = G - 16
			m.G0 = g
			H = *I(p.Add(a, v(u(l1))+104))
			J = *I(p.Add(a, v(u(l0))+104))
			if H != J {
				L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
				N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
				n = base.B2i32(L < N)
			} else {
				K = Fn38990(m, g+15, l1, l0)
				a = m.M
				n = K
			}
			m.G0 = g + 16
			if n == 0 {
				c = l
			} else {
				base.MemoryCopy(m, b+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, b+8, i(164))
				c = l
			}
		}
	}
	m.G0 = b + 176
	return c
}
func Fn39023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var y, a, g, h, j, z, A, B, d, k, l, n, C, D, E, c i
	var o, q, r, s, t, F, G, H, e, u, v, w, x, I, J, K i
	var f, b i
	y = m.G0
	a = y - 176
	m.G0 = a
	g = 100
	h = l1 + g
	j = l0 + g
	z = Fn29683(m, h, j)
	if z == 0 {
		A = Fn29684(m, h, j)
		if A != 0 {
			B = Fn39032(m, l1, l0)
			d = B
		} else {
			d = 0
		}
	} else {
		d = 1
	}
	k = 100
	l = l2 + k
	n = l1 + k
	C = Fn29683(m, l, n)
	if C == 0 {
		D = Fn29684(m, l, n)
		if D != 0 {
			E = Fn39032(m, l2, l1)
			c = E
		} else {
			c = 0
		}
	} else {
		c = 1
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l1, i(164))
			base.MemoryCopy(m, l1, a+8, i(164))
			u = 1
			v = 100
			w = l2 + v
			x = l1 + v
			I = Fn29683(m, w, x)
			if I == 0 {
				J = Fn29684(m, w, x)
				if J != 0 {
					K = Fn39032(m, l2, l1)
					f = K
				} else {
					f = 0
				}
			} else {
				f = 1
			}
			if f == 0 {
				b = u
			} else {
				base.MemoryCopy(m, a+8, l1, i(168))
				base.MemoryCopy(m, l1, l2, i(164))
				base.MemoryCopy(m, l2, a+8, i(164))
				b = u
			}
		} else {
			base.MemoryCopy(m, a+8, l0, i(168))
			base.MemoryCopy(m, l0, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			b = 1
		}
	} else {
		o = 0
		if c == o {
			b = o
		} else {
			base.MemoryCopy(m, a+8, l1, i(168))
			base.MemoryCopy(m, l1, l2, i(164))
			base.MemoryCopy(m, l2, a+8, i(164))
			q = 1
			r = 100
			s = l1 + r
			t = l0 + r
			F = Fn29683(m, s, t)
			if F == 0 {
				G = Fn29684(m, s, t)
				if G != 0 {
					H = Fn39032(m, l1, l0)
					e = H
				} else {
					e = 0
				}
			} else {
				e = 1
			}
			if e == 0 {
				b = q
			} else {
				base.MemoryCopy(m, a+8, l0, i(168))
				base.MemoryCopy(m, l0, l1, i(164))
				base.MemoryCopy(m, l1, a+8, i(164))
				b = q
			}
		}
	}
	m.G0 = a + 176
	return b
}
func Fn39656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, c, d, g, ah, y, z, A, C, D, q, E, F, ai, G, r i
	var e, h, H, aj, ak, al, s, t, K, L, N, O, am, an, ao, ap i
	var aq, ar, as, at, au, av, k, f, l, P, aw, w, Q, R, S, ax i
	var T, U, o, V, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, W i
	var aJ, aK, aL, aM, aN, X, n, Y, Z, x, aa, ab, ac, ad, ae i
	var aO, aP, af, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	_ = ax
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aP
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch ah + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aW
	E = 16
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aX
	F = 8
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aY
c:
	d = d + 64
	g = g + 4
	goto g
m:
	ai = Fn39690(m, l0)
	a = m.M
	G = Fn39690(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto d
	}
	k = h
	f = h
	l = h
o:
	if f != 1 {
		goto e
	}
	if k&e != -1 {
		goto e
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	aw = 1
	*B(p.Add(a, v(u(l2))+20)) = b(aw)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ad = 16
	C = c + ad
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ad)), 0, 8))) = aT
	aU = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aU
	aV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aV
	goto c
j:
	y = 8
	ae = 16
	z = c + ae
	af = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = af
	Fn29578(m, c+y)
	a = m.M
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ae)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aR
	aS = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aS
	goto c
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	ao = Fn39688(m, l5)
	a = m.M
	ap = Fn30039(m, l5, am, an, ao)
	a = m.M
	aq = *I(p.Add(a, v(u(l5))+20))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = Fn39688(m, l5)
	a = m.M
	at = *I(p.Add(a, v(u(l5))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	av = Fn30039(m, l5, ar, as, au)
	a = m.M
	k = s
	f = ap
	l = av
	goto o
d:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	al = Fn39688(m, l5)
	a = m.M
	s = Fn30039(m, l5, aj, ak, al)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto d
e:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = S
	return
a:
	ax = base.B2i32(e != f)
	if e != f {
		goto f
	}
	if e != k {
		goto f
	}
	T = 1
	U = base.B2i32(f == T) ^ (r | base.B2i32(l != 0))
	o = U ^ T
	if base.B2i32(ai == 2)|r != 0 {
		n = o
		goto b
	}
	if l*e != -1 {
		n = o
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aC = Fn30039(m, l5, ay, az, aB)
	a = m.M
	aD = *I(p.Add(a, v(u(l5))+16))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = Fn39686(m, l5)
	a = m.M
	aG = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	aI = Fn30039(m, l5, aE, aF, aH)
	a = m.M
	if aC*aI != 1 {
		n = o
		goto b
	}
	W = *I(p.Add(a, v(u(l5))+20))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aL = *I(p.Add(a, v(u(l5))+16))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = Fn30039(m, l5, aJ, aK, aM)
	a = m.M
	if aN*l == -1 {
		goto u
	}
	X = o
v:
	n = X
b:
	Y = l2 + 32
	Z = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+n<<(uint(Z)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+(n^x)<<(uint(Z)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
f:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	aa = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	*I(p.Add(a, v(u(l2))+32)) = aa
	return
u:
	X = U
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = 3
	ab = 1
	if f == ab {
		goto y
	}
	ac = ab
z:
	*I(p.Add(a, v(u(l2))+32)) = ac
	return
y:
	ac = 2
	goto z
}
func Fn39657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, c, d, g, af, y, z, A, C, D, q, E, F, ag, G, r i
	var e, h, H, ah, ai, aj, s, t, K, L, N, O, ak, al, am, an i
	var ao, ap, aq, ar, as, at, k, f, l, P, au, w, Q, R, S, av i
	var n, T, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, U, aH, aI i
	var aJ, aK, aL, V, o, W, X, x, Y, Z, aa, ab, ac i
	var aM, aN, ad, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	_ = av
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 4
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, u(l2))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = aN
	d = l2 + 56
	g = 0
g:
	if g == 8 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4+36+g)), 0, 4)))
	switch af + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	if g != 0 {
		goto k
	}
	D = 40
l:
	q = l3 + D
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aU
	E = 16
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 8))) = aV
	F = 8
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = aW
c:
	d = d + 64
	g = g + 4
	goto g
m:
	ag = Fn39690(m, l0)
	a = m.M
	G = Fn39690(m, l1)
	a = m.M
	r = base.B2i32(G == 2)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if r == 0 {
		goto n
	}
	h = 0
	if e == h {
		t = h
		goto d
	}
	k = h
	f = h
	l = h
o:
	if f != 1 {
		goto e
	}
	if k&e != -1 {
		goto e
	}
	P = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = P
	*I(p.Add(a, v(u(l2))+32)) = P
	au = 1
	*B(p.Add(a, v(u(l2))+20)) = b(au)
	return
h:
	m.G0 = c + 32
	goto m
i:
	A = 8
	ab = 16
	C = c + ab
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	Fn29578(m, c+A)
	a = m.M
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ab)), 0, 8))) = aR
	aS = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = aS
	aT = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aT
	goto c
j:
	y = 8
	ac = 16
	z = c + ac
	ad = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ad
	Fn29578(m, c+y)
	a = m.M
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 8))) = aO
	aP = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 8))) = aP
	aQ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aQ
	goto c
k:
	D = 64
	goto l
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	am = Fn39688(m, l5)
	a = m.M
	an = Fn30039(m, l5, ak, al, am)
	a = m.M
	ao = *I(p.Add(a, v(u(l5))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	aq = Fn39688(m, l5)
	a = m.M
	ar = *I(p.Add(a, v(u(l5))+16))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = Fn30039(m, l5, ap, aq, as)
	a = m.M
	k = s
	f = an
	l = at
	goto o
d:
	K = l2 + 32
	L = -1
	N = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t != L)<<(uint(N)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(K+base.B2i32(t == L)<<(uint(N)%32))), 0, 4))) = 1
	return
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	aj = Fn39688(m, l5)
	a = m.M
	s = Fn30039(m, l5, ah, ai, aj)
	a = m.M
	if e != 0-s {
		goto p
	}
	t = s
	goto d
e:
	if f != -1 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if k != 1 {
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = w
	*B(p.Add(a, v(u(l2))+20)) = b(w)
	Q = 3
	if l != -1 {
		goto q
	}
	R = w
r:
	if G == 2 {
		goto s
	}
	S = R
t:
	*I(p.Add(a, v(u(l2))+32)) = S
	return
a:
	av = base.B2i32(e != f)
	if e != f {
		goto f
	}
	if e != k {
		goto f
	}
	n = base.B2i32(f == 1) ^ (r | base.B2i32(l != 0))
	if base.B2i32(ag == 2)|r != 0 {
		o = n
		goto b
	}
	if l*e != -1 {
		o = n
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = Fn30039(m, l5, aw, ax, az)
	a = m.M
	aB = *I(p.Add(a, v(u(l5))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = Fn39686(m, l5)
	a = m.M
	aE = *I(p.Add(a, v(u(l5))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	aG = Fn30039(m, l5, aC, aD, aF)
	a = m.M
	if aA*aG != 1 {
		o = n
		goto b
	}
	U = *I(p.Add(a, v(u(l5))+20))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	aJ = *I(p.Add(a, v(u(l5))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = Fn30039(m, l5, aH, aI, aK)
	a = m.M
	if aL*l == -1 {
		goto u
	}
	V = n
v:
	o = V
b:
	W = l2 + 32
	X = 6
	x = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+o<<(uint(X)%32))), 0, 4))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(W+(o^x)<<(uint(X)%32))), 0, 4))) = 2
	return
q:
	R = Q
	goto r
s:
	S = Q
	goto t
f:
	if k != 0 {
		goto w
	}
	if e != f {
		goto x
	}
	Y = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = Y
	*I(p.Add(a, v(u(l2))+32)) = Y
	return
u:
	V = n ^ 1
	goto v
w:
	*I(p.Add(a, v(u(l2))+16)) = 8
	return
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = 3
	Z = 1
	if f == Z {
		goto y
	}
	aa = Z
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4))) = aa
	return
y:
	aa = 2
	goto z
}
func Fn39968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, o, at, q, au, r, b, av, s, aw, t, c, w, ax, x, ay i
	var az, y, aA, z, A, aB, B, aC, C, D, E, aD, F, aE, aF, G i
	var H, K, aG, L, aH, aI, N, aJ, aK, aL, aM, h, O, d, aN, P i
	var aO, Q, e, R, aP, S, aQ, aR, T, U, V, aS, W, aT, aU, X i
	var aV, aW, aX, aY, k, Y, aZ, a0, Z, a1, aa, a2, a3, ab, ac, ad i
	var a4, ae, a5, a6, af, a7, a8, a9, ba, l, ag, f, bb, ah, bc, ai i
	var g, aj, bd, ak, be, bf, al, am, an, bg, ao, bh, bi, ap, bj, bk i
	var bl, bm, n, aq, bn, bo, ar i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE j
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ j
	as = m.G0
	o = as - 96
	m.G0 = o
	at = m.G0
	q = at - 80
	m.G0 = q
	Fn39970(m, l0, l1, l2)
	a = m.M
	au = Fn39966(m, l3, l2)
	a = m.M
	if au == 0 {
	} else {
		bp = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		bq = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = bq
		r = 16
		b = l2 + r
		av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		s = l3 + r
		aw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		*I(p.Add(a, u(b))) = aw
		t = 8
		c = l2 + t
		br = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		w = l3 + t
		bs = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(c))) = bs
		*J(p.Add(a, u(l3))) = bp
		*I(p.Add(a, u(s))) = av
		*J(p.Add(a, u(w))) = br
		ax = Fn39966(m, l2, l1)
		a = m.M
		if ax == 0 {
		} else {
			bt = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			bu = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = bu
			x = l1 + 16
			ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			az = *I(p.Add(a, u(b)))
			*I(p.Add(a, u(x))) = az
			y = l1 + 8
			bv = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			bw = *J(p.Add(a, u(c)))
			*J(p.Add(a, u(y))) = bw
			*J(p.Add(a, u(l2))) = bt
			*I(p.Add(a, u(b))) = ay
			*J(p.Add(a, u(c))) = bv
			aA = Fn39966(m, l1, l0)
			a = m.M
			if aA == 0 {
			} else {
				bx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				by = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = by
				z = 16
				A = l0 + z
				aB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
				B = l1 + z
				aC = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
				*I(p.Add(a, u(A))) = aC
				C = 8
				D = l0 + C
				bz = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
				E = l1 + C
				bA = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				*J(p.Add(a, u(D))) = bA
				*J(p.Add(a, u(l1))) = bx
				*I(p.Add(a, u(B))) = aB
				*J(p.Add(a, u(E))) = bz
			}
		}
	}
	m.G0 = q + 80
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	F = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aF = Fn29684(m, aD+F, aE+F)
	a = m.M
	G = *I(p.Add(a, v(u(l3))+16))
	H = *I(p.Add(a, v(u(l4))+16))
	if aF != 0 {
		L = 24
		aH = Fn29687(m, H+L, G+L)
		a = m.M
		if aH != 0 {
			aL = *I(p.Add(a, u(l4)))
			aM = *I(p.Add(a, u(l3)))
			h = base.B2i32(u(aL) < u(aM))
		} else {
			aI = *I(p.Add(a, v(u(l4))+16))
			N = 24
			aJ = *I(p.Add(a, v(u(l3))+16))
			aK = Fn29606(m, aI+N, aJ+N)
			a = m.M
			h = aK
		}
	} else {
		K = 4
		aG = Fn29683(m, H+K, G+K)
		a = m.M
		h = aG
	}
	if h == 0 {
	} else {
		bB = *J(p.Add(a, u(l3)))
		bC = *J(p.Add(a, u(l4)))
		*J(p.Add(a, u(l3))) = bC
		O = 16
		d = l3 + O
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		P = l4 + O
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		*I(p.Add(a, u(d))) = aO
		Q = 8
		e = l3 + Q
		bD = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		R = l4 + Q
		bE = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
		*J(p.Add(a, u(e))) = bE
		*J(p.Add(a, u(l4))) = bB
		*I(p.Add(a, u(P))) = aN
		*J(p.Add(a, u(R))) = bD
		aP = *I(p.Add(a, v(u(l3))+16))
		S = 4
		aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
		aR = Fn29684(m, aP+S, aQ+S)
		a = m.M
		T = *I(p.Add(a, v(u(l2))+16))
		U = *I(p.Add(a, v(u(l3))+16))
		if aR != 0 {
			W = 24
			aT = Fn29687(m, U+W, T+W)
			a = m.M
			if aT != 0 {
				aX = *I(p.Add(a, u(l3)))
				aY = *I(p.Add(a, u(l2)))
				k = base.B2i32(u(aX) < u(aY))
			} else {
				aU = *I(p.Add(a, v(u(l3))+16))
				X = 24
				aV = *I(p.Add(a, v(u(l2))+16))
				aW = Fn29606(m, aU+X, aV+X)
				a = m.M
				k = aW
			}
		} else {
			V = 4
			aS = Fn29683(m, U+V, T+V)
			a = m.M
			k = aS
		}
		if k == 0 {
		} else {
			bF = *J(p.Add(a, u(l2)))
			bG = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = bG
			Y = l2 + 16
			aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
			a0 = *I(p.Add(a, u(d)))
			*I(p.Add(a, u(Y))) = a0
			Z = l2 + 8
			bH = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
			bI = *J(p.Add(a, u(e)))
			*J(p.Add(a, u(Z))) = bI
			*J(p.Add(a, u(l3))) = bF
			*I(p.Add(a, u(d))) = aZ
			*J(p.Add(a, u(e))) = bH
			a1 = *I(p.Add(a, v(u(l2))+16))
			aa = 4
			a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			a3 = Fn29684(m, a1+aa, a2+aa)
			a = m.M
			ab = *I(p.Add(a, v(u(l1))+16))
			ac = *I(p.Add(a, v(u(l2))+16))
			if a3 != 0 {
				ae = 24
				a5 = Fn29687(m, ac+ae, ab+ae)
				a = m.M
				if a5 != 0 {
					a9 = *I(p.Add(a, u(l2)))
					ba = *I(p.Add(a, u(l1)))
					l = base.B2i32(u(a9) < u(ba))
				} else {
					a6 = *I(p.Add(a, v(u(l2))+16))
					af = 24
					a7 = *I(p.Add(a, v(u(l1))+16))
					a8 = Fn29606(m, a6+af, a7+af)
					a = m.M
					l = a8
				}
			} else {
				ad = 4
				a4 = Fn29683(m, ac+ad, ab+ad)
				a = m.M
				l = a4
			}
			if l == 0 {
			} else {
				bJ = *J(p.Add(a, u(l1)))
				bK = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = bK
				ag = 16
				f = l1 + ag
				bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				ah = l2 + ag
				bc = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
				*I(p.Add(a, u(f))) = bc
				ai = 8
				g = l1 + ai
				bL = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				aj = l2 + ai
				bM = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
				*J(p.Add(a, u(g))) = bM
				*J(p.Add(a, u(l2))) = bJ
				*I(p.Add(a, u(ah))) = bb
				*J(p.Add(a, u(aj))) = bL
				bd = *I(p.Add(a, v(u(l1))+16))
				ak = 4
				be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				bf = Fn29684(m, bd+ak, be+ak)
				a = m.M
				al = *I(p.Add(a, v(u(l0))+16))
				am = *I(p.Add(a, v(u(l1))+16))
				if bf != 0 {
					ao = 24
					bh = Fn29687(m, am+ao, al+ao)
					a = m.M
					if bh != 0 {
						bl = *I(p.Add(a, u(l1)))
						bm = *I(p.Add(a, u(l0)))
						n = base.B2i32(u(bl) < u(bm))
					} else {
						bi = *I(p.Add(a, v(u(l1))+16))
						ap = 24
						bj = *I(p.Add(a, v(u(l0))+16))
						bk = Fn29606(m, bi+ap, bj+ap)
						a = m.M
						n = bk
					}
				} else {
					an = 4
					bg = Fn29683(m, am+an, al+an)
					a = m.M
					n = bg
				}
				if n == 0 {
				} else {
					bN = *J(p.Add(a, u(l0)))
					bO = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = bO
					aq = l0 + 16
					bn = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
					bo = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(aq))) = bo
					ar = l0 + 8
					bP = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
					bQ = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(ar))) = bQ
					*J(p.Add(a, u(l1))) = bN
					*I(p.Add(a, u(f))) = bn
					*J(p.Add(a, u(g))) = bP
				}
			}
		}
	}
	m.G0 = o + 96
	return
}
func Fn40223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, o, at, q, au, r, b, av, s, aw, t, c, w, ax, x, ay i
	var az, y, aA, z, A, aB, B, aC, C, D, E, aD, F, aE, aF, G i
	var H, K, aG, L, aH, aI, N, aJ, aK, aL, aM, h, O, d, aN, P i
	var aO, Q, e, R, aP, S, aQ, aR, T, U, V, aS, W, aT, aU, X i
	var aV, aW, aX, aY, k, Y, aZ, a0, Z, a1, aa, a2, a3, ab, ac, ad i
	var a4, ae, a5, a6, af, a7, a8, a9, ba, l, ag, f, bb, ah, bc, ai i
	var g, aj, bd, ak, be, bf, al, am, an, bg, ao, bh, bi, ap, bj, bk i
	var bl, bm, n, aq, bn, bo, ar i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE j
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ j
	as = m.G0
	o = as - 96
	m.G0 = o
	at = m.G0
	q = at - 80
	m.G0 = q
	Fn40225(m, l0, l1, l2)
	a = m.M
	au = Fn40221(m, l3, l2)
	a = m.M
	if au == 0 {
	} else {
		bp = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		bq = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = bq
		r = 16
		b = l2 + r
		av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		s = l3 + r
		aw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		*I(p.Add(a, u(b))) = aw
		t = 8
		c = l2 + t
		br = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		w = l3 + t
		bs = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(c))) = bs
		*J(p.Add(a, u(l3))) = bp
		*I(p.Add(a, u(s))) = av
		*J(p.Add(a, u(w))) = br
		ax = Fn40221(m, l2, l1)
		a = m.M
		if ax == 0 {
		} else {
			bt = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			bu = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = bu
			x = l1 + 16
			ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			az = *I(p.Add(a, u(b)))
			*I(p.Add(a, u(x))) = az
			y = l1 + 8
			bv = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
			bw = *J(p.Add(a, u(c)))
			*J(p.Add(a, u(y))) = bw
			*J(p.Add(a, u(l2))) = bt
			*I(p.Add(a, u(b))) = ay
			*J(p.Add(a, u(c))) = bv
			aA = Fn40221(m, l1, l0)
			a = m.M
			if aA == 0 {
			} else {
				bx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				by = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = by
				z = 16
				A = l0 + z
				aB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
				B = l1 + z
				aC = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
				*I(p.Add(a, u(A))) = aC
				C = 8
				D = l0 + C
				bz = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
				E = l1 + C
				bA = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
				*J(p.Add(a, u(D))) = bA
				*J(p.Add(a, u(l1))) = bx
				*I(p.Add(a, u(B))) = aB
				*J(p.Add(a, u(E))) = bz
			}
		}
	}
	m.G0 = q + 80
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	F = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	aF = Fn29684(m, aD+F, aE+F)
	a = m.M
	G = *I(p.Add(a, v(u(l3))+16))
	H = *I(p.Add(a, v(u(l4))+16))
	if aF != 0 {
		L = 24
		aH = Fn29687(m, H+L, G+L)
		a = m.M
		if aH != 0 {
			aL = *I(p.Add(a, u(l4)))
			aM = *I(p.Add(a, u(l3)))
			h = base.B2i32(u(aL) < u(aM))
		} else {
			aI = *I(p.Add(a, v(u(l4))+16))
			N = 24
			aJ = *I(p.Add(a, v(u(l3))+16))
			aK = Fn29606(m, aI+N, aJ+N)
			a = m.M
			h = aK
		}
	} else {
		K = 4
		aG = Fn29683(m, H+K, G+K)
		a = m.M
		h = aG
	}
	if h == 0 {
	} else {
		bB = *J(p.Add(a, u(l3)))
		bC = *J(p.Add(a, u(l4)))
		*J(p.Add(a, u(l3))) = bC
		O = 16
		d = l3 + O
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		P = l4 + O
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		*I(p.Add(a, u(d))) = aO
		Q = 8
		e = l3 + Q
		bD = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		R = l4 + Q
		bE = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
		*J(p.Add(a, u(e))) = bE
		*J(p.Add(a, u(l4))) = bB
		*I(p.Add(a, u(P))) = aN
		*J(p.Add(a, u(R))) = bD
		aP = *I(p.Add(a, v(u(l3))+16))
		S = 4
		aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
		aR = Fn29684(m, aP+S, aQ+S)
		a = m.M
		T = *I(p.Add(a, v(u(l2))+16))
		U = *I(p.Add(a, v(u(l3))+16))
		if aR != 0 {
			W = 24
			aT = Fn29687(m, U+W, T+W)
			a = m.M
			if aT != 0 {
				aX = *I(p.Add(a, u(l3)))
				aY = *I(p.Add(a, u(l2)))
				k = base.B2i32(u(aX) < u(aY))
			} else {
				aU = *I(p.Add(a, v(u(l3))+16))
				X = 24
				aV = *I(p.Add(a, v(u(l2))+16))
				aW = Fn29606(m, aU+X, aV+X)
				a = m.M
				k = aW
			}
		} else {
			V = 4
			aS = Fn29683(m, U+V, T+V)
			a = m.M
			k = aS
		}
		if k == 0 {
		} else {
			bF = *J(p.Add(a, u(l2)))
			bG = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = bG
			Y = l2 + 16
			aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
			a0 = *I(p.Add(a, u(d)))
			*I(p.Add(a, u(Y))) = a0
			Z = l2 + 8
			bH = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
			bI = *J(p.Add(a, u(e)))
			*J(p.Add(a, u(Z))) = bI
			*J(p.Add(a, u(l3))) = bF
			*I(p.Add(a, u(d))) = aZ
			*J(p.Add(a, u(e))) = bH
			a1 = *I(p.Add(a, v(u(l2))+16))
			aa = 4
			a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			a3 = Fn29684(m, a1+aa, a2+aa)
			a = m.M
			ab = *I(p.Add(a, v(u(l1))+16))
			ac = *I(p.Add(a, v(u(l2))+16))
			if a3 != 0 {
				ae = 24
				a5 = Fn29687(m, ac+ae, ab+ae)
				a = m.M
				if a5 != 0 {
					a9 = *I(p.Add(a, u(l2)))
					ba = *I(p.Add(a, u(l1)))
					l = base.B2i32(u(a9) < u(ba))
				} else {
					a6 = *I(p.Add(a, v(u(l2))+16))
					af = 24
					a7 = *I(p.Add(a, v(u(l1))+16))
					a8 = Fn29606(m, a6+af, a7+af)
					a = m.M
					l = a8
				}
			} else {
				ad = 4
				a4 = Fn29683(m, ac+ad, ab+ad)
				a = m.M
				l = a4
			}
			if l == 0 {
			} else {
				bJ = *J(p.Add(a, u(l1)))
				bK = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = bK
				ag = 16
				f = l1 + ag
				bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				ah = l2 + ag
				bc = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
				*I(p.Add(a, u(f))) = bc
				ai = 8
				g = l1 + ai
				bL = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				aj = l2 + ai
				bM = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
				*J(p.Add(a, u(g))) = bM
				*J(p.Add(a, u(l2))) = bJ
				*I(p.Add(a, u(ah))) = bb
				*J(p.Add(a, u(aj))) = bL
				bd = *I(p.Add(a, v(u(l1))+16))
				ak = 4
				be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				bf = Fn29684(m, bd+ak, be+ak)
				a = m.M
				al = *I(p.Add(a, v(u(l0))+16))
				am = *I(p.Add(a, v(u(l1))+16))
				if bf != 0 {
					ao = 24
					bh = Fn29687(m, am+ao, al+ao)
					a = m.M
					if bh != 0 {
						bl = *I(p.Add(a, u(l1)))
						bm = *I(p.Add(a, u(l0)))
						n = base.B2i32(u(bl) < u(bm))
					} else {
						bi = *I(p.Add(a, v(u(l1))+16))
						ap = 24
						bj = *I(p.Add(a, v(u(l0))+16))
						bk = Fn29606(m, bi+ap, bj+ap)
						a = m.M
						n = bk
					}
				} else {
					an = 4
					bg = Fn29683(m, am+an, al+an)
					a = m.M
					n = bg
				}
				if n == 0 {
				} else {
					bN = *J(p.Add(a, u(l0)))
					bO = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = bO
					aq = l0 + 16
					bn = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
					bo = *I(p.Add(a, u(f)))
					*I(p.Add(a, u(aq))) = bo
					ar = l0 + 8
					bP = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
					bQ = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(ar))) = bQ
					*J(p.Add(a, u(l1))) = bN
					*I(p.Add(a, u(f))) = bn
					*J(p.Add(a, u(g))) = bP
				}
			}
		}
	}
	m.G0 = o + 96
	return
}
func Fn40392(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var G, b, f, h, H, o, K, L, N, O, P, Q, k, R, l, g i
	var e, q, S, r, T, s, c, t, w, x, y, U, z, n, V, W i
	var X, Y, A, Z, aa i
	var ab, ac, ad, ae, af, B, ag, ah, C d
	var E, ai, aj, F, ak, al, am j
	_, _ = X, Z
	G = m.G0
	b = G - 96
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == h {
		goto b
	}
	if f+24 != h {
		goto b
	}
	ab = Fn40383(m, f, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	C = ab
d:
	m.G0 = b + 96
	return C
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn34156(m, b, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	Q = *I(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = E
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = aj
	k = Fn40885(m, b+56, f, h, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	F = 9221120237041090560
	*J(p.Add(a, v(u(b))+48)) = F
	*J(p.Add(a, v(u(b))+40)) = F
	*I(p.Add(a, v(u(b))+32)) = 10841392
	if u(N) < 2 {
		goto e
	}
	l = 24
f:
	g = o
	e = o
	q = 1
g:
	if e == Q {
		goto c
	}
	*I(p.Add(a, v(u(b))+28)) = 1
	*I(p.Add(a, v(u(b))+20)) = g
	*I(p.Add(a, v(u(b))+24)) = l + g
	Fn40886(m, k, b+20, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+24)) = e + l
	*I(p.Add(a, v(u(b))+20)) = e
	r = b + 20
	T = m.G0
	s = 64
	c = T - s
	m.G0 = c
	t = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = t
	*I(p.Add(a, v(u(c))+16)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = ac
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = ad
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = af
	y = 8
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l2+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = ak
	al = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(c))) = al
	B = Fn40730(m, c, b+32, c+16, c+40)
	a = m.M
	m.G0 = c + s
	ag = *D(p.Add(a, v(u(b))+8))
	if (q|base.F64_lt(B, ag))&1 == 0 {
		goto i
	}
	*D(p.Add(a, v(u(b))+8)) = B
	U = m.G0
	z = 16
	n = U - z
	m.G0 = n
	V = Fn29441(m, b+8, b+88, n+15)
	a = m.M
	m.G0 = n + z
	if V != 0 {
		goto c
	}
i:
	A = 24
	g = g + A
	e = e + A
	q = 0
	goto g
a:
	return d(0)
e:
	l = 0
	goto f
c:
	Z = Fn40888(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ah = *D(p.Add(a, v(u(b))+8))
	C = ah
	goto d
h:
	W = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn40888(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn42665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, h, z, b, A, B, C, E, F, G, H, K, L, N, O, l i
	var c i
	var P j
	var n, o, f, q, r, s, t, e, w, x, g d
	y = m.G0
	h = Fn9012(m, 336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = Fn41958(m, h, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10952944
	C = base.AtomicLoad32_8u(m, i(0), i(18375584))
	if C&1 != 0 {
		goto c
	}
	E = Fn8947(m, 18375584)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375576, 8))) = 4605249457297304856
	Fn8949(m, 18375584)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = base.AtomicLoad32_8u(m, i(0), i(18375600))
	if H&1 != 0 {
		goto d
	}
	K = Fn8947(m, 18375600)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375592, 8))) = 4609753056924675352
	Fn8949(m, 18375600)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	O = 0
	o = *D(p.Add(a, base.MemoryEA(m, 0, 18375592, 8)))
	f = *D(p.Add(a, k[9]))
	q = base.F64_add(o, base.F64_mul(f, d(-0.5)))
	if base.F64_ge(n, q) == O {
		goto f
	}
	c = 4
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 4))) = c
	t = *D(p.Add(a, v(u(b))+32))
	if base.F64_eq(t, d(0)) != 0 {
		goto g
	}
	e = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(b))+296)) = base.F64_mul(e, e)
	w = d(1)
	x = base.F64_mul(e, base.F64_sqrt(base.F64_sub(w, t)))
	*D(p.Add(a, v(u(b))+304)) = x
	g = base.F64_sub(w, base.F64_div(base.F64_sub(e, x), e))
	*D(p.Add(a, v(u(b))+312)) = g
	*D(p.Add(a, v(u(b))+320)) = base.F64_mul(g, g)
g:
	*I(p.Add(a, u(b))) = 10952480
	return b
e:
	B = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = y
	Fn9018(m, h, 336)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
f:
	if base.F64_le(n, base.F64_neg(q)) != 0 {
		c = 5
		goto b
	}
	r = *D(p.Add(a, v(u(b))+72))
	s = base.F64_abs(r)
	if base.F64_le(s, f) != 0 {
		c = 0
		goto b
	}
	if base.F64_le(s, base.F64_add(o, f)) == 0 {
		c = 2
		goto b
	}
	if base.F64_gt(r, d(0)) != 0 {
		goto h
	}
	l = 3
i:
	c = l
	goto b
h:
	l = 1
	goto i
}
func Fn42847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, ac, at, c, au, av, aw, ax, ay, az, aA, t, T, aB, aC, w i
	var U, aD, x, aE, y, V, aF, aG, z, W, aH, aI, A, X, aJ, aK i
	var B, Y, aL i
	var aM, Z j
	var C, ad, aa, ae, e, aN, F, G, aO, aP, aQ, aR, g, af, aS, H d
	var K, aT, aU, aV, aW, l, ag, L, h, k, ah, f, ai, q, aj, ak d
	var E, al, ab, am, an, b, ao, aX, N, O, aY, aZ, a0, a1, n, a2 d
	var P, Q, a3, a4, a5, a6, o, ap, aq, ar, a7, r, a8, a9, ba, bb d
	var R, bc, s, bd, be, bf, bg, S d
	as = m.G0
	ac = Fn9012(m, 360)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	c = Fn41958(m, ac, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10969268
	aw = base.AtomicLoad32_8u(m, i(0), i(18376048))
	if aw&1 != 0 {
		goto i
	}
	ax = Fn8947(m, 18376048)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	if ax == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376040, 8))) = 4605249457297304856
	Fn8949(m, 18376048)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
i:
	*I(p.Add(a, u(c))) = 10968792
	C = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = C
	ad = d(1)
	aa = base.F64_mul(C, C)
	ae = base.F64_sub(ad, aa)
	e = *D(p.Add(a, v(u(c))+80))
	aA = m.G0
	t = aA - 16
	m.G0 = t
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto l
	}
	if u(T) < 1045430272 {
		g = e
		goto a
	}
	aN = Fn11985(m, e, d(0), 0)
	a = m.M
	g = aN
a:
	m.G0 = t + 16
	af = base.F64_div(base.F64_sqrt(ae), base.F64_sub(ad, base.F64_mul(base.F64_mul(aa, g), g)))
	*D(p.Add(a, v(u(c))+320)) = base.F64_add(af, af)
	aC = m.G0
	w = aC - 16
	m.G0 = w
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto m
	}
	if u(U) < 1044816030 {
		l = d(1)
		goto b
	}
	aS = Fn11982(m, e, d(0))
	a = m.M
	l = aS
b:
	m.G0 = w + 16
	ag = base.F64_mul(l, l)
	L = base.F64_sqrt(base.F64_add(base.F64_div(base.F64_mul(ag, base.F64_mul(aa, ag)), ae), d(1)))
	*D(p.Add(a, v(u(c))+328)) = L
	h = base.F64_div(g, L)
	Z = base.I64_reinterpret_f64(h)
	x = base.I32_wrap_i64(j(v(Z)>>32)) & 2147483647
	if u(x) < 1072693248 {
		goto n
	}
	if x+-1072693248|base.I32_wrap_i64(Z) != 0 {
		goto o
	}
	b = base.F64_add(base.F64_mul(h, d(1.5707963267948966)), d(7.52316384526264e-37))
f:
	*D(p.Add(a, v(u(c))+296)) = b
	ao = base.F64_mul(C, base.F64_mul(L, d(0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 8))) = ao
	aE = m.G0
	y = aE - 16
	m.G0 = y
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto p
	}
	if u(V) < 1045430272 {
		n = b
		goto c
	}
	aX = Fn11985(m, b, d(0), 0)
	a = m.M
	n = aX
c:
	m.G0 = y + 16
	*D(p.Add(a, v(u(c))+312)) = n
	aG = m.G0
	z = aG - 16
	m.G0 = z
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto q
	}
	if u(W) < 1044816030 {
		o = d(1)
		goto d
	}
	a2 = Fn11982(m, b, d(0))
	a = m.M
	o = a2
d:
	m.G0 = z + 16
	*D(p.Add(a, v(u(c))+304)) = o
	ap = *D(p.Add(a, base.MemoryEA(m, 0, 18376040, 8)))
	aq = d(1)
	ar = base.F64_mul(C, g)
	a7 = Fn9793(m, base.F64_div(base.F64_sub(aq, ar), base.F64_add(ar, aq)), ao)
	a = m.M
	r = base.F64_add(ap, base.F64_mul(e, d(0.5)))
	aI = m.G0
	A = aI - 16
	m.G0 = A
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto r
	}
	if u(X) < 1044381696 {
		R = r
		goto g
	}
	a8 = Fn11988(m, r, d(0), 0)
	a = m.M
	R = a8
g:
	m.G0 = A + 16
	bc = Fn9793(m, R, L)
	a = m.M
	s = base.F64_add(ap, base.F64_mul(b, d(0.5)))
	aK = m.G0
	B = aK - 16
	m.G0 = B
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto s
	}
	if u(Y) < 1044381696 {
		S = s
		goto h
	}
	bd = Fn11988(m, s, d(0), 0)
	a = m.M
	S = bd
h:
	m.G0 = B + 16
	*D(p.Add(a, v(u(c))+336)) = base.F64_div(S, base.F64_mul(bc, a7))
	return c
k:
	av = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = as
	Fn9018(m, ac, 360)
	a = m.M
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
e:
	return 0
l:
	if !(u(T) < 2146435072) {
		g = base.F64_sub(e, e)
		goto a
	}
	aB = Fn11984(m, e, t)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	G = *D(p.Add(a, u(t)))
	switch aB & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aO = Fn11985(m, G, F, 1)
	a = m.M
	g = aO
	goto a
v:
	aR = Fn11982(m, G, F)
	a = m.M
	g = base.F64_neg(aR)
	goto a
u:
	aQ = Fn11985(m, G, F, 1)
	a = m.M
	g = base.F64_neg(aQ)
	goto a
t:
	aP = Fn11982(m, G, F)
	a = m.M
	g = aP
	goto a
m:
	if !(u(U) < 2146435072) {
		l = base.F64_sub(e, e)
		goto b
	}
	aD = Fn11984(m, e, w)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	K = *D(p.Add(a, u(w)))
	switch aD & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aT = Fn11982(m, K, H)
	a = m.M
	l = aT
	goto b
y:
	aW = Fn11985(m, K, H, 1)
	a = m.M
	l = aW
	goto b
x:
	aV = Fn11982(m, K, H)
	a = m.M
	l = base.F64_neg(aV)
	goto b
w:
	aU = Fn11985(m, K, H, 1)
	a = m.M
	l = base.F64_neg(aU)
	goto b
n:
	if 1071644671 < u(x) {
		goto z
	}
	if u(x+-1048576) < 1044381696 {
		an = h
		goto j
	}
	k = base.F64_mul(h, h)
	b = base.F64_add(base.F64_mul(h, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), h)
	goto f
o:
	b = base.F64_div(d(0), base.F64_sub(h, h))
	goto f
j:
	b = an
	goto f
z:
	ah = d(1)
	f = base.F64_mul(base.F64_sub(ah, base.F64_abs(h)), d(0.5))
	ai = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ah))
	q = base.F64_sqrt(f)
	if u(x) < 1072640819 {
		goto A
	}
	aj = base.F64_add(base.F64_mul(q, ai), q)
	ab = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aj, aj), d(-6.123233995736766e-17)))
B:
	if Z < 0 {
		goto C
	}
	am = ab
D:
	an = am
	goto j
A:
	ak = d(0.7853981633974483)
	E = base.F64_reinterpret_i64(base.I64_reinterpret_f64(q) & -4294967296)
	al = base.F64_div(base.F64_sub(f, base.F64_mul(E, E)), base.F64_add(q, E))
	ab = base.F64_add(base.F64_sub(base.F64_sub(ak, base.F64_add(E, E)), base.F64_sub(base.F64_mul(base.F64_add(q, q), ai), base.F64_sub(d(6.123233995736766e-17), base.F64_add(al, al)))), ak)
	goto B
C:
	am = base.F64_neg(ab)
	goto D
p:
	if !(u(V) < 2146435072) {
		n = base.F64_sub(b, b)
		goto c
	}
	aF = Fn11984(m, b, y)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	O = *D(p.Add(a, u(y)))
	switch aF & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	aY = Fn11985(m, O, N, 1)
	a = m.M
	n = aY
	goto c
G:
	a1 = Fn11982(m, O, N)
	a = m.M
	n = base.F64_neg(a1)
	goto c
F:
	a0 = Fn11985(m, O, N, 1)
	a = m.M
	n = base.F64_neg(a0)
	goto c
E:
	aZ = Fn11982(m, O, N)
	a = m.M
	n = aZ
	goto c
q:
	if !(u(W) < 2146435072) {
		o = base.F64_sub(b, b)
		goto d
	}
	aH = Fn11984(m, b, z)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	Q = *D(p.Add(a, u(z)))
	switch aH & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	a3 = Fn11982(m, Q, P)
	a = m.M
	o = a3
	goto d
J:
	a6 = Fn11985(m, Q, P, 1)
	a = m.M
	o = a6
	goto d
I:
	a5 = Fn11982(m, Q, P)
	a = m.M
	o = base.F64_neg(a5)
	goto d
H:
	a4 = Fn11985(m, Q, P, 1)
	a = m.M
	o = base.F64_neg(a4)
	goto d
r:
	if !(u(X) < 2146435072) {
		R = base.F64_sub(r, r)
		goto g
	}
	aJ = Fn11984(m, r, A)
	a = m.M
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	bb = Fn11988(m, a9, ba, aJ&1)
	a = m.M
	R = bb
	goto g
s:
	if !(u(Y) < 2146435072) {
		S = base.F64_sub(s, s)
		goto h
	}
	aL = Fn11984(m, s, B)
	a = m.M
	be = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	bg = Fn11988(m, be, bf, aL&1)
	a = m.M
	S = bg
	goto h
}
func Fn45043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, o, q, E, F, G, H, r, J, e, s, K, b, f, g i
	var L, h, N, O, P, Q, R, S, T, U, V, W, X, t, Y, Z i
	var j, l, d, w, n, aa, x, ab, y, z, ac, ad, ae, af, ag, ah i
	var A, C i
	D = m.G0
	c = D - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 304, 4)))
	if q == 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	F = *I(p.Add(a, v(u(o))+128))
	base.MemoryCopy(m, E, F, q)
f:
	if l2 == 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	*I(p.Add(a, v(u(l0))+344)) = l0 + 276
	H = *I(p.Add(a, v(u(l0))+280))
	r = i(u(H+31)>>3) & 536870908
	if r == 0 {
		goto h
	}
	J = *I(p.Add(a, v(u(l0))+276))
	base.MemoryFill(m, J, i(255), r)
h:
	e = *I(p.Add(a, v(u(l0))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s == 0 {
		goto i
	}
	K = m.G1
	b = s
	f = e
	g = e + 4
j:
	L = *I(p.Add(a, v(u(l0))+48))
	h = (f - L) >> 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(N) <= u(h) {
		goto k
	}
	O = *I(p.Add(a, u(l1)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(u(h)>>3))), 0, 1))))
	if i(u(P)>>(uint(h&7)%32))&1 != 0 {
		goto a
	}
k:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 101, 1))))
	if Q&16 == 0 {
		goto c
	}
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 172, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 247 {
		goto c
	}
	V = *I(p.Add(a, u(b)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 148, 4)))
	m.T0[W].(func(*base.Module, i))(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1756, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	j = 1364
	l = 0
	d = -40
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if j < n {
		goto d
	}
	if w+n <= j {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	x = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+(j-n)<<(uint(x)%32)+l<<(uint(x)%32))), 0, 4)))
	z = ab
m:
	ac = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ac
	Fn25222(m, t, 1, 1364, z, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	A = 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C != 0 {
		b = C
		f = f + A
		g = g + A
		goto j
	}
i:
	*I(p.Add(a, v(u(l0))+344)) = G
g:
	m.G0 = c + 16
	return 0
c:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if ae&10 == 0 {
		goto a
	}
	af = *I(p.Add(a, u(b)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 148, 4)))
	m.T0[ag].(func(*base.Module, i))(m, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto a
	}
b:
	return 0
e:
	z = 433701
	goto m
d:
	y = d + 4
	if y != 0 {
		l = w + l
		d = y
		goto l
	}
	goto e
	goto e
}
func Fn45317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, c, n, o, q, r, d, s, t, w, x, y, z, e, A i
	var B, C, D, E, F, f, G, H, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, g, h, k i
	var ab, ac, ad, ae, af, ag, ah j
	b = m.G0
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if l < 0 {
		goto c
	}
	ab = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ab
	c = 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = n
d:
	d = l0 + 12
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if s < 0 {
		goto e
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ac
	g = 20
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = t
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = z
	e = l0 + 28
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	if A < 0 {
		goto g
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ad
	h = 36
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = B
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = F
	f = l0 + 44
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	if G < 0 {
		goto i
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ae
	k = 52
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 4))) = H
	return l0
c:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
j:
	return 0
k:
	return l0
a:
	X = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto j
e:
	w = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, d, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
b:
	T = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < U {
		goto m
	}
	V = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, V, W&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
g:
	C = *I(p.Add(a, v(u(l1))+28))
	D = *I(p.Add(a, v(u(l1))+32))
	Fn7948(m, e, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto h
i:
	K = *I(p.Add(a, v(u(l1))+44))
	L = *I(p.Add(a, v(u(l1))+48))
	Fn7948(m, f, K, L)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto k
	}
	O = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < P {
		goto n
	}
	Q = *I(p.Add(a, v(u(l0))+28))
	R = *I(p.Add(a, v(u(l0))+36))
	Fn9018(m, Q, R&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
}
func Fn45678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, g, q, h, r, d, s, t, w, x, y, z, A, C i
	var D, E, F, G, H, e, J, K, L, k, l, N, O, P, Q, R i
	var f, S, T, U i
	var V j
	n = m.G0
	c = n - 32
	m.G0 = c
	o = m.G1
	g = o + 384
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q != 0 {
		h = g
		goto e
	}
	h = l0 + 1492
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	d = Fn45073(m, c+16, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(t)
	*I(p.Add(a, v(u(c))+8)) = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = w
	x = Fn15792(m, c+4, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		l = 6
		goto f
	}
	z = Fn15790(m, l2, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto g
	}
	k = 6
h:
	l = k
f:
	N = i(*B(p.Add(a, v(u(c))+12)))
	if N != 1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 9969724
	O = *I(p.Add(a, v(u(c))+4))
	Fn15035(m, O+776, c+28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
i:
	*I(p.Add(a, u(d))) = 11013556
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if R != 1 {
		goto c
	}
	f = *I(p.Add(a, v(u(d))+4))
	if f == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	m.T0[T].(func(*base.Module, i))(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return l
a:
	return 0
b:
	C = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if D != 1 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 9969724
	E = *I(p.Add(a, v(u(c))+4))
	Fn15035(m, E+776, c+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto l
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11013556
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if H != 1 {
		goto d
	}
	e = *I(p.Add(a, v(u(d))+4))
	if e == 0 {
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = 0
	goto h
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, c, d, e, K, L, N, O, f, g, h, j, P, Q, R i
	var S, k, l, n, o, T, U, V, W, q, r, s, t, X, Y, Z i
	var aa, w, x, y, z, ab, ac, ad, ae, A, B, C, D, af, ag, ah i
	var ai, E, F, G, H, aj, ak, al, am i
	Fn46271(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b != 0 {
		goto d
	}
	c = 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d != 0 {
		goto f
	}
	e = 0
g:
	K = Fn46270(m, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	N = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = O
	*I(p.Add(a, u(l3))) = N
	f = *I(p.Add(a, u(l2)))
	if f != 0 {
		goto h
	}
	g = 0
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != 0 {
		goto j
	}
	j = 0
k:
	P = Fn46270(m, g, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = S
	*I(p.Add(a, u(l2))) = R
	k = *I(p.Add(a, u(l1)))
	if k != 0 {
		goto l
	}
	l = 0
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		goto n
	}
	o = 0
o:
	T = Fn46270(m, l, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = W
	*I(p.Add(a, u(l1))) = V
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		goto p
	}
	r = 0
q:
	s = *I(p.Add(a, u(l3)))
	if s != 0 {
		goto r
	}
	t = 0
s:
	X = Fn46270(m, r, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *I(p.Add(a, u(l3)))
	aa = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = aa
	*I(p.Add(a, u(l4))) = Z
	w = *I(p.Add(a, u(l3)))
	if w != 0 {
		goto t
	}
	x = 0
u:
	y = *I(p.Add(a, u(l2)))
	if y != 0 {
		goto v
	}
	z = 0
w:
	ab = Fn46270(m, x, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ae
	*I(p.Add(a, u(l3))) = ad
	A = *I(p.Add(a, u(l2)))
	if A != 0 {
		goto x
	}
	B = 0
y:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if C != 0 {
		goto z
	}
	D = 0
A:
	af = Fn46270(m, B, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ai
	*I(p.Add(a, u(l2))) = ah
	E = *I(p.Add(a, u(l1)))
	if E != 0 {
		goto B
	}
	F = 0
C:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G != 0 {
		goto D
	}
	H = 0
E:
	aj = Fn46270(m, F, H)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = am
	*I(p.Add(a, u(l1))) = al
b:
	return
a:
	return
d:
	c = b + 32
	goto e
f:
	e = d + 32
	goto g
h:
	g = f + 32
	goto i
j:
	j = h + 32
	goto k
l:
	l = k + 32
	goto m
n:
	o = n + 32
	goto o
p:
	r = q + 32
	goto q
r:
	t = s + 32
	goto s
t:
	x = w + 32
	goto u
v:
	z = y + 32
	goto w
x:
	B = A + 32
	goto y
z:
	D = C + 32
	goto A
B:
	F = E + 32
	goto C
D:
	H = G + 32
	goto E
}
func Fn46276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, c, d, e, K, L, N, O, f, g, h, j, P, Q, R i
	var S, k, l, n, o, T, U, V, W, q, r, s, t, X, Y, Z i
	var aa, w, x, y, z, ab, ac, ad, ae, A, B, C, D, af, ag, ah i
	var ai, E, F, G, H, aj, ak, al, am i
	Fn46275(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b != 0 {
		goto d
	}
	c = 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d != 0 {
		goto f
	}
	e = 0
g:
	K = Fn46274(m, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	N = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = O
	*I(p.Add(a, u(l3))) = N
	f = *I(p.Add(a, u(l2)))
	if f != 0 {
		goto h
	}
	g = 0
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != 0 {
		goto j
	}
	j = 0
k:
	P = Fn46274(m, g, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = S
	*I(p.Add(a, u(l2))) = R
	k = *I(p.Add(a, u(l1)))
	if k != 0 {
		goto l
	}
	l = 0
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		goto n
	}
	o = 0
o:
	T = Fn46274(m, l, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = W
	*I(p.Add(a, u(l1))) = V
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		goto p
	}
	r = 0
q:
	s = *I(p.Add(a, u(l3)))
	if s != 0 {
		goto r
	}
	t = 0
s:
	X = Fn46274(m, r, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *I(p.Add(a, u(l3)))
	aa = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = aa
	*I(p.Add(a, u(l4))) = Z
	w = *I(p.Add(a, u(l3)))
	if w != 0 {
		goto t
	}
	x = 0
u:
	y = *I(p.Add(a, u(l2)))
	if y != 0 {
		goto v
	}
	z = 0
w:
	ab = Fn46274(m, x, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ae
	*I(p.Add(a, u(l3))) = ad
	A = *I(p.Add(a, u(l2)))
	if A != 0 {
		goto x
	}
	B = 0
y:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if C != 0 {
		goto z
	}
	D = 0
A:
	af = Fn46274(m, B, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ai
	*I(p.Add(a, u(l2))) = ah
	E = *I(p.Add(a, u(l1)))
	if E != 0 {
		goto B
	}
	F = 0
C:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G != 0 {
		goto D
	}
	H = 0
E:
	aj = Fn46274(m, F, H)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = am
	*I(p.Add(a, u(l1))) = al
b:
	return
a:
	return
d:
	c = b + 32
	goto e
f:
	e = d + 32
	goto g
h:
	g = f + 32
	goto i
j:
	j = h + 32
	goto k
l:
	l = k + 32
	goto m
n:
	o = n + 32
	goto o
p:
	r = q + 32
	goto q
r:
	t = s + 32
	goto s
t:
	x = w + 32
	goto u
v:
	z = y + 32
	goto w
x:
	B = A + 32
	goto y
z:
	D = C + 32
	goto A
B:
	F = E + 32
	goto C
D:
	H = G + 32
	goto E
}
func Fn46284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, c, d, e, K, L, N, O, f, g, h, j, P, Q, R i
	var S, k, l, n, o, T, U, V, W, q, r, s, t, X, Y, Z i
	var aa, w, x, y, z, ab, ac, ad, ae, A, B, C, D, af, ag, ah i
	var ai, E, F, G, H, aj, ak, al, am i
	Fn46283(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b != 0 {
		goto d
	}
	c = 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d != 0 {
		goto f
	}
	e = 0
g:
	K = Fn46282(m, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	N = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = O
	*I(p.Add(a, u(l3))) = N
	f = *I(p.Add(a, u(l2)))
	if f != 0 {
		goto h
	}
	g = 0
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != 0 {
		goto j
	}
	j = 0
k:
	P = Fn46282(m, g, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = S
	*I(p.Add(a, u(l2))) = R
	k = *I(p.Add(a, u(l1)))
	if k != 0 {
		goto l
	}
	l = 0
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		goto n
	}
	o = 0
o:
	T = Fn46282(m, l, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = W
	*I(p.Add(a, u(l1))) = V
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		goto p
	}
	r = 0
q:
	s = *I(p.Add(a, u(l3)))
	if s != 0 {
		goto r
	}
	t = 0
s:
	X = Fn46282(m, r, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *I(p.Add(a, u(l3)))
	aa = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = aa
	*I(p.Add(a, u(l4))) = Z
	w = *I(p.Add(a, u(l3)))
	if w != 0 {
		goto t
	}
	x = 0
u:
	y = *I(p.Add(a, u(l2)))
	if y != 0 {
		goto v
	}
	z = 0
w:
	ab = Fn46282(m, x, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ae
	*I(p.Add(a, u(l3))) = ad
	A = *I(p.Add(a, u(l2)))
	if A != 0 {
		goto x
	}
	B = 0
y:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if C != 0 {
		goto z
	}
	D = 0
A:
	af = Fn46282(m, B, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ai
	*I(p.Add(a, u(l2))) = ah
	E = *I(p.Add(a, u(l1)))
	if E != 0 {
		goto B
	}
	F = 0
C:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G != 0 {
		goto D
	}
	H = 0
E:
	aj = Fn46282(m, F, H)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = am
	*I(p.Add(a, u(l1))) = al
b:
	return
a:
	return
d:
	c = b + 4
	goto e
f:
	e = d + 4
	goto g
h:
	g = f + 4
	goto i
j:
	j = h + 4
	goto k
l:
	l = k + 4
	goto m
n:
	o = n + 4
	goto o
p:
	r = q + 4
	goto q
r:
	t = s + 4
	goto s
t:
	x = w + 4
	goto u
v:
	z = y + 4
	goto w
x:
	B = A + 4
	goto y
z:
	D = C + 4
	goto A
B:
	F = E + 4
	goto C
D:
	H = G + 4
	goto E
}
func Fn46293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, c, d, e, K, L, N, O, f, g, h, j, P, Q, R i
	var S, k, l, n, o, T, U, V, W, q, r, s, t, X, Y, Z i
	var aa, w, x, y, z, ab, ac, ad, ae, A, B, C, D, af, ag, ah i
	var ai, E, F, G, H, aj, ak, al, am i
	Fn46292(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b != 0 {
		goto d
	}
	c = 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d != 0 {
		goto f
	}
	e = 0
g:
	K = Fn46291(m, c, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	N = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = O
	*I(p.Add(a, u(l3))) = N
	f = *I(p.Add(a, u(l2)))
	if f != 0 {
		goto h
	}
	g = 0
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != 0 {
		goto j
	}
	j = 0
k:
	P = Fn46291(m, g, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = S
	*I(p.Add(a, u(l2))) = R
	k = *I(p.Add(a, u(l1)))
	if k != 0 {
		goto l
	}
	l = 0
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		goto n
	}
	o = 0
o:
	T = Fn46291(m, l, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = W
	*I(p.Add(a, u(l1))) = V
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if q != 0 {
		goto p
	}
	r = 0
q:
	s = *I(p.Add(a, u(l3)))
	if s != 0 {
		goto r
	}
	t = 0
s:
	X = Fn46291(m, r, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *I(p.Add(a, u(l3)))
	aa = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = aa
	*I(p.Add(a, u(l4))) = Z
	w = *I(p.Add(a, u(l3)))
	if w != 0 {
		goto t
	}
	x = 0
u:
	y = *I(p.Add(a, u(l2)))
	if y != 0 {
		goto v
	}
	z = 0
w:
	ab = Fn46291(m, x, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ae
	*I(p.Add(a, u(l3))) = ad
	A = *I(p.Add(a, u(l2)))
	if A != 0 {
		goto x
	}
	B = 0
y:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if C != 0 {
		goto z
	}
	D = 0
A:
	af = Fn46291(m, B, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ai
	*I(p.Add(a, u(l2))) = ah
	E = *I(p.Add(a, u(l1)))
	if E != 0 {
		goto B
	}
	F = 0
C:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if G != 0 {
		goto D
	}
	H = 0
E:
	aj = Fn46291(m, F, H)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = am
	*I(p.Add(a, u(l1))) = al
b:
	return
a:
	return
d:
	c = b + 32
	goto e
f:
	e = d + 32
	goto g
h:
	g = f + 32
	goto i
j:
	j = h + 32
	goto k
l:
	l = k + 32
	goto m
n:
	o = n + 32
	goto o
p:
	r = q + 32
	goto q
r:
	t = s + 32
	goto s
t:
	x = w + 32
	goto u
v:
	z = y + 32
	goto w
x:
	B = A + 32
	goto y
z:
	D = C + 32
	goto A
B:
	F = E + 32
	goto C
D:
	H = G + 32
	goto E
}
func Fn47847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, e, q, l, r, s, f, t, w, x, y, g, n, z, A i
	var C, D, E, d, F, G, H, K, L, N, h, O, P, Q, k, R i
	var T, V i
	var W, X j
	_, _, _, _ = s, x, L, V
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
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 0 {
		d = f
		goto b
	}
	n = Fn46876(m, g+64, c+8)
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
	Fn46879(m, l0, d)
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
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(d))+32)) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(k)
	*I(p.Add(a, v(u(d))+40)) = 11027476
	R = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, T)
	a = m.M
j:
	Fn9018(m, d, 88)
	a = m.M
h:
	V = Fn9550(m, e)
	a = m.M
	m.G0 = c + 64
	return
c:
	K = i(m.ExcTag)
	X = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
d:
	return
a:
	A = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < C {
		goto k
	}
	D = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, D)
	a = m.M
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto c
}
func Fn47886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, e, q, l, r, s, f, t, w, x, y, g, n, z, A i
	var C, D, E, d, F, G, H, K, L, N, h, O, P, Q, k, R i
	var T, V i
	var W, X j
	_, _, _, _ = s, x, L, V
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
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		d = f
		goto b
	}
	n = Fn47014(m, g+64, c+8)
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
	Fn47007(m, l0, d)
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
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(d))+32)) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(k)
	*I(p.Add(a, v(u(d))+40)) = 11027476
	R = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, T)
	a = m.M
j:
	Fn9018(m, d, 88)
	a = m.M
h:
	V = Fn9550(m, e)
	a = m.M
	m.G0 = c + 64
	return
c:
	K = i(m.ExcTag)
	X = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
d:
	return
a:
	A = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < C {
		goto k
	}
	D = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, D)
	a = m.M
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto c
}
func Fn47898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, e, q, l, r, s, f, t, w, x, y, g, n, z, A i
	var C, D, E, d, F, G, H, K, L, N, h, O, P, Q, k, R i
	var T, V i
	var W, X j
	_, _, _, _ = s, x, L, V
	o = m.G0
	c = o - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 219
	*I(p.Add(a, v(u(c))+72)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(c))+68)) = e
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027920
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l2, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == 0 {
		d = f
		goto b
	}
	n = Fn47031(m, g+64, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == g+68 {
		d = f
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	d = E
b:
	*I(p.Add(a, v(u(c))+8)) = 11027920
	F = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, G)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	Fn47029(m, l0, d)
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
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 1))) = b(k)
	*B(p.Add(a, v(u(d))+32)) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(k)
	*I(p.Add(a, v(u(d))+40)) = 11027920
	R = i(*S(p.Add(a, v(u(d))+87)))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, v(u(d))+76))
	Fn9058(m, T)
	a = m.M
j:
	Fn9018(m, d, 104)
	a = m.M
h:
	V = Fn9550(m, e)
	a = m.M
	m.G0 = c + 80
	return
c:
	K = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = Fn12971(m, c+68)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
d:
	return
a:
	A = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027920
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < C {
		goto k
	}
	D = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, D)
	a = m.M
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto c
}
func Fn47911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, e, q, l, r, s, f, t, w, x, y, g, n, z, A i
	var C, D, E, d, F, G, H, K, L, N, h, O, P, Q, k, R i
	var T, V i
	var W, X j
	_, _, _, _ = s, x, L, V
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
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == 0 {
		d = f
		goto b
	}
	n = Fn46928(m, g+64, c+8)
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
	Fn46921(m, l0, d)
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
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(d))+32)) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(k)
	*I(p.Add(a, v(u(d))+40)) = 11027476
	R = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, T)
	a = m.M
j:
	Fn9018(m, d, 88)
	a = m.M
h:
	V = Fn9550(m, e)
	a = m.M
	m.G0 = c + 64
	return
c:
	K = i(m.ExcTag)
	X = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
d:
	return
a:
	A = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < C {
		goto k
	}
	D = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, D)
	a = m.M
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto c
}
func Fn47936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, C, q, h, D, E, F, G, H, K, r, L, e, N, s, O i
	var t, P, Q, R, T, k, U, f, l, V, W, X, Y, Z, aa, n i
	var ab, w, ac, ad, ae, af, ag, ah, g, o, ai, aj, ak, al, am, an i
	var x, d, ao, y, z, A, ap, aq i
	var ar, as j
	_, _, _ = N, R, ae
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = C + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = q
	*I(p.Add(a, v(u(c))+340)) = q
	h = *I(p.Add(a, v(u(c))+4))
	if h == 0 {
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if D&1 == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 152, 4)))
	m.T0[F].(func(*base.Module, i))(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, v(u(c))+48))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(H+K<<2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	N = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	s = l0 + 12
f:
	O = *I(p.Add(a, v(u(l0))+16))
	if e < 0 {
		goto g
	}
	t = e
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, r, s, t, 15060140)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+48))
	U = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+U<<2)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if l == 0 {
		goto i
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	X = V & (W ^ -1)
	*B(p.Add(a, u(l))) = b(X)
	Y = *I(p.Add(a, v(u(c))+48))
	n = Y
c:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n+ab<<2)), 0, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	ae = m.T0[ad].(func(*base.Module, i, j, i) i)(m, w, ar, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(c))+48))
	ah = *I(p.Add(a, v(u(l0))+24))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ah<<2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if o == 0 {
		goto j
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	ak = ai & (aj ^ -1)
	*B(p.Add(a, u(o))) = b(ak)
d:
	an = *I(p.Add(a, v(u(c))+160))
	as = *J(p.Add(a, v(u(l0))+32))
	x = *I(p.Add(a, v(u(l0))+4))
	d = Fn9013(m, 3084, 9685386)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3072, 4))) = x
	if as == -1 {
		goto k
	}
	y = -1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3080, 4))) = y
	z = an + x*112
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, v(u(d))+3076)) = A
	ap = *I(p.Add(a, v(u(c))+56))
	Fn16211(m, d, ap, z, A)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		return d
	}
a:
	return 0
e:
	s = L
	goto f
g:
	t = O
	goto h
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if Z != 1 {
		n = k
		goto c
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(aa)
	n = k
	goto c
j:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if al != 1 {
		goto d
	}
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(am)
	goto d
k:
	y = 1
	goto l
}
func Fn48753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, A, r, g, C, D, s, t, E, F, G, H, K, w, x, L i
	var N, O, P, Q, R, T, U, f, y, h, k, V, l, W, X, Y i
	var Z, n, aa, ab, ac, c, ad, ae, af, ag, d, ah, ai, z, aj, ak i
	var al, am, an, ao, ap i
	var e, aq, o j
	q = 0
	A = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = r
	g = -20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r+g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+C)), 0, 4))) = D
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = s
	t = -24
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+E)), 0, 4))) = F
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 4))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = -1
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(w)
	e = 0
	*J(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = q
	x = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = x
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x+t)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+L)), 0, 4))) = N
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 4))) = Q
	R = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-28)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+T)), 0, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 80413
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = e
	*I(p.Add(a, v(u(l0))+56)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = e
	*I(p.Add(a, v(u(l0))+64)) = l0 + 68
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = q
	*I(p.Add(a, v(u(l0))+76)) = l0 + 80
	*J(p.Add(a, v(u(l0))+40)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = e
	*I(p.Add(a, v(u(l0))+60)) = 11021644
	f = l0 + 76
	y = l0 + 64
	h = l1 + 4
	k = 0
	V = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V+492)), 0, 4)))
	if l == k {
		n = k
		goto b
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))))
	if W != 0 {
		n = k
		goto b
	}
	X = *I(p.Add(a, u(l)))
	Y = m.G1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	n = base.B2i32(X == Z)
b:
	if n == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+88)) = 18389636
a:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+100)), 0, 8))) = o
	return l0
d:
	ac = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if c == 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46572(m, f, ad)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46572(m, f, ae)
	a = m.M
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < af {
		goto f
	}
	ag = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, ag)
	a = m.M
f:
	Fn9018(m, c, 28)
	a = m.M
e:
	d = *I(p.Add(a, v(u(l0))+68))
	if d == 0 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn46564(m, y, ah)
	a = m.M
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn46564(m, y, ai)
	a = m.M
	Fn46582(m, d+16)
	a = m.M
	Fn9018(m, d, 40)
	a = m.M
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(l0))) = z
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z+-24)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+aj)), 0, 4))) = ak
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-20)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+am)), 0, 4))) = an
	ao = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < ao {
		goto h
	}
	ap = *I(p.Add(a, v(u(l0))+16))
	Fn9058(m, ap)
	a = m.M
h:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return 0
c:
	if f == 18389636 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18389636, 4)))
	Fn48754(m, f, aa, 18389640)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn50522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, q, r, c, s, t, w, x, y, z, A, B i
	var C, D, E, d, F, G, e, f, H, K, L, N, O, P, g, Q i
	var R, T, h, U i
	var V, W, X, Y, Z, aa j
	_ = H
	k = m.G0
	b = k - 1104
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	V = m.T0[n].(func(*base.Module, i) j)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	c = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	W = *J(p.Add(a, v(u(l0))+48))
	X = *J(p.Add(a, v(u(l0))+40))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	Fn46547(m, b+68, l0+60)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	Fn46547(m, b+56, l0+92)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = x
	if A < 0 {
		goto c
	}
	d = b + 68
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = d
	F = *I(p.Add(a, v(u(b))+56))
	G = i(*S(p.Add(a, v(u(b))+67)))
	if G < 0 {
		goto e
	}
	e = b + 56
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = e
	*J(p.Add(a, u(b))) = V
	if w < 0 {
		goto g
	}
	f = c
h:
	*I(p.Add(a, v(u(b))+8)) = f
	H = Fn9424(m, b+80, 184966, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*S(p.Add(a, v(u(b))+67)))
	if -1 < L {
		goto i
	}
	N = *I(p.Add(a, v(u(b))+56))
	Fn9058(m, N)
	a = m.M
i:
	O = i(*S(p.Add(a, v(u(b))+79)))
	if -1 < O {
		goto j
	}
	P = *I(p.Add(a, v(u(b))+68))
	Fn9058(m, P)
	a = m.M
j:
	g = Fn11138(m, b+68, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < R {
		goto k
	}
	T = *I(p.Add(a, u(l1)))
	Fn9058(m, T)
	a = m.M
k:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(l1))) = aa
	h = 8
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 4))) = U
	m.G0 = b + 1104
	return
a:
	return
b:
	C = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < D {
		goto l
	}
	E = *I(p.Add(a, v(u(b))+68))
	Fn9058(m, E)
	a = m.M
l:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
c:
	d = z
	goto d
e:
	e = F
	goto f
g:
	f = t
	goto h
}
func Fn50701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, l, q, r, s, t, w, x, h, y, z, A, k i
	var B, C, E, e, F, G, H, J, K, L, N, O, P, f, Q, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az j
	var aA, aB, aC, aD d
	_, _, _, _ = q, t, ar, at
	n = m.G0
	b = n - 176
	m.G0 = b
	c = Fn15194(m, b+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	l = c + 8
	q = Fn29411(m, l, 498231)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn50702(m, b+16, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn41845(m, l, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	k = b + 16
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < B {
		goto f
	}
	C = *I(p.Add(a, u(k)))
	E = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, C, E&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+16, 1020539)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn50683(m, c, e, l1+136)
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
	P = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
h:
	f = Fn9646(m, b+16, 1020523)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	R = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	aB = m.T0[T].(func(*base.Module, i) d)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_mul(aA, aB)
	Fn50683(m, c, f, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aa {
		goto i
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
i:
	g = Fn9646(m, b+16, 1020516)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	aD = m.T0[af].(func(*base.Module, i) d)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_mul(aC, aD)
	Fn50683(m, c, g, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto j
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
j:
	Fn29412(m, l0, c+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	at = Fn15197(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	m.G0 = b + 176
	return
a:
	aq = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn15197(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
b:
	return
e:
	x = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = b + 16
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < y {
		goto k
	}
	z = *I(p.Add(a, u(h)))
	A = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
g:
	H = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < J {
		goto l
	}
	K = *I(p.Add(a, u(e)))
	L = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
c:
	W = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto m
	}
	Y = *I(p.Add(a, u(f)))
	Z = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
d:
	ai = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto n
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
}
func Fn51552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, E, F, G, d, H, e, K, L, N, o, O, P, Q, q i
	var R, h, r, g, s, S, t, f, w, T, k, U, x, V, W, y i
	var z, X, Y, Z, aa, ab, ac, ad, ae, af, ag, l, ah, A, C, ai i
	var aj, n, ak, al, am, an, ao i
	var ap, aq, ar, as j
	_, _ = ab, ak
	D = m.G0
	c = D - 64
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 60, 4)))
	ap = m.T0[F].(func(*base.Module, i) j)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn9013(m, 24, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = ap
	*J(p.Add(a, v(u(d))+4)) = 55834574853
	*I(p.Add(a, u(d))) = 11027352
h:
	e = Fn46828(m, c+16, l1, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	Fn51272(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn51702(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = Fn48549(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	q = m.T0[Q].(func(*base.Module, i) i)(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = e + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 4, 4)))
	if r == 0 {
		goto d
	}
	g = r
	s = h
i:
	S = Fn25398(m, g+16, q)
	a = m.M
	t = base.I32_extend8_s(S)
	if t < 0 {
		goto j
	}
	f = g
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(t)>>29)&4)), 0, 4)))
	if w != 0 {
		g = w
		s = f
		goto i
	}
	if f == h {
		goto d
	}
	T = Fn25398(m, q, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(T) {
		k = f
		goto l
	}
d:
	k = h
l:
	if k == e+16 {
		x = 0
		goto m
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	x = U
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	V = Fn47146(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	y = 1
	if V != 0 {
		n = y
		goto f
	}
	z = Fn48002(m, x, d, c+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(c))+12))
	if z != 0 {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(ah == A))
	*I(p.Add(a, v(u(c))+12)) = A
g:
	ai = Fn47998(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9018(m, ai, 12)
	a = m.M
	n = z
f:
	ak = Fn46829(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	m.T0[an].(func(*base.Module, i))(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	m.G0 = c + 64
	return n
a:
	return 0
c:
	ad = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto p
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	m.T0[af].(func(*base.Module, i))(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
p:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
b:
	aa = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = Fn46829(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto c
j:
	f = s
	goto k
e:
	Y = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn46049(m, c+12, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto b
n:
	C = 0
	*I(p.Add(a, v(u(c))+12)) = C
	if l == C {
		n = y
		goto f
	}
	goto g
	goto g
}
func Fn52145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, c, w, f, q, x, S, T, V, y, W, z, g, X, Y, A i
	var Z, d, r, C, aa, D, E, ab, F, ac, G, H, ad, h, ae, af i
	var ag, l, e, ah, J, ai, n, s, t, K, L, aj, ak, al, am, j i
	var N, an, O, ao, ap, aq, ar, as, P, at, Q, au, av, aw, ax, ay i
	var o i
	_, _, _, _, _, _, _ = S, ad, ak, ar, av, aw, ay
	R = m.G0
	c = R - 176
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	w = 1199992
g:
	f = 0
h:
	q = c + 16 + f
	if f == 23 {
		goto i
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(x)
	if x != 0 {
		f = f + 1
		goto h
	}
i:
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 758850, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = T
	V = *I(p.Add(a, base.MemoryEA(m, 0, 758853, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+3)), 0, 4))) = V
	if l1 != 0 {
		g = l1
		goto j
	}
	y = Fn9252(m, 824005)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		goto k
	}
	z = 249594
l:
	g = z
j:
	X = Fn9478(m, g)
	a = m.M
	if u(X+f+6) < 511 {
		goto m
	}
	Y = m.G4
	A = 37
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = A
	Z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+496)), 0, 4))) = A
	o = -1
b:
	m.G0 = c + 176
	return o
f:
	w = l2
	goto g
a:
	return 0
k:
	z = y
	goto l
m:
	d = 0
n:
	r = l0 + d
	if g+510-g == d {
		goto o
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(C)
	if C != 0 {
		d = d + 1
		goto n
	}
p:
	if d == 0 {
		G = l0
		goto q
	}
	D = l0 + d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-1)), 0, 1))))
	if E == 0 {
		goto c
	}
	if E == 47 {
		goto c
	}
	ab = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ab)
	F = D + 1
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ac)
	G = F
q:
	H = G
r:
	ad = Fn9465(m, H, c+16)
	a = m.M
	h = Fn9497(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if -1 < h {
		goto s
	}
	af = m.G1
	ag = m.G4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af+496)), 0, 4))) = l
	if l5&24 == 0 {
		o = h
		goto b
	}
	e = c + 48
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ah)
	J = l + -120
	if 89 < u(J) {
		goto t
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 11141184, 4)))
	n = e
	s = ai
	t = 127
u:
	if t == 0 {
		goto v
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(K)
	L = 1
	if K != 0 {
		n = n + L
		s = s + L
		t = t + -1
		goto u
	}
d:
	al = i(*B(p.Add(a, u(e))))
	if al == 0 {
		goto w
	}
	am = Fn9471(m, e, 276951)
	a = m.M
	if am != 0 {
		goto e
	}
w:
	j = 0
x:
	N = e + j
	if 127 == j {
		goto y
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+i(k[10]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(an)
	O = j + 1
	if O != 14 {
		j = O
		goto x
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 1, 0, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = h
	goto b
o:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))) = b(aa)
	goto p
c:
	H = r
	goto r
s:
	Fn52184(m, h, l0, 5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l4 != 0 {
		goto z
	}
	ar = Fn9216(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
z:
	P = 18400816
	at = i(*B(p.Add(a, base.MemoryEA(m, 18400816, 0, 1))))
	if at&15 != 0 {
		goto A
	}
	Q = 0
	au = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(4), 4))), base.Ui32(Q), base.Ui32(i(10))))
	if au == Q {
		goto B
	}
A:
	av = Fn9547(m, P, 0)
	a = m.M
B:
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18400672, 4)))
	*I(p.Add(a, k[11])) = ax + 1
	ay = Fn9550(m, 18400816)
	a = m.M
	o = h
	goto b
t:
	ak = Fn9475(m, l, e, 128)
	a = m.M
	goto d
v:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(aj)
	goto d
y:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(ao)
	goto e
}
func Fn52178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, d, j, y, z, A, C, D, k, l, e, c, f, E, n, o i
	var q, r, s, t, w, g, F, h, G, J i
	_, _ = z, C
	x = m.G0
	d = x - 528
	m.G0 = d
	j = Fn52177(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if j != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l0
	z = Fn9423(m, d+16, 512, 494519, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
e:
	k = Fn9478(m, d+16)
	a = m.M
	if k == 0 {
		goto f
	}
	l = d + 16
	e = l + k
	c = l
g:
	if u(e) <= u(c) {
		goto a
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f <= -1 {
		goto h
	}
	g = 1
b:
	h = c + g
i:
	if h != e {
		c = h
		goto g
	}
f:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4)))))
	m.T0[G].(func(*base.Module, i, i, i))(m, l0, d+16, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = d + 528
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	C = Fn9444(m, d+16, 512, j, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto e
	}
c:
	return
a:
	F = 63
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
	h = c + 1
	goto i
h:
	if 4294967263 < u(f) {
		goto j
	}
	if u(f) < 4294967234 {
		goto a
	}
	if u(e) < u(c+2) {
		goto a
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if -64 <= E {
		goto a
	}
	g = 2
	goto b
j:
	n = f & 255
	if 4294967279 < u(f) {
		goto k
	}
	if u(e) < u(c+3) {
		goto a
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	if o&49344 != 32896 {
		goto a
	}
	q = n << 12 & 61440
	r = q | o<<6&4032
	if u(r) < 2048 {
		goto a
	}
	s = 3
	if u(r) < 55296 {
		g = s
		goto b
	}
	if 57344 <= u(q) {
		g = s
		goto b
	}
	goto a
k:
	if u(e) < u(c+4) {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t&-1061109512 != -2139062032 {
		goto a
	}
	w = 4
	if u(n<<18&1835008|t<<(uint(w)%32)&196608+-1114112) < 4293918720 {
		goto a
	}
	g = w
	goto b
}
func Fn52826(m *base.Module, l0 int32) {
	a := m.M
	var g, r, s, C, D, t, E, F, d, G, w, H, h, K, L, N i
	var k, O, P, l, Q, R, S, T, V, x, n, W, y, X, e, Y i
	var Z, aa, ab, ac, ad, z, ae, f, af, o, ag, q, c, ah, A, ai i
	var aj, ak i
	var al j
	_, _ = K, T
	g = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	if s != 0 {
		t = s
		goto e
	}
d:
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	t = D
e:
	Fn52817(m, l0, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 239, 1))))
	if G != 1 {
		k = d
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	if w == 0 {
		goto f
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6321, 1))))
	if H != 0 {
		k = d
		goto b
	}
f:
	h = 0
	*B(p.Add(a, v(u(d))+239)) = b(h)
	*I(p.Add(a, v(u(d))+240)) = h
	K = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18426988), 4))), base.Ui32(i(1))))
	L = *I(p.Add(a, v(u(l0))+504))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	k = N
b:
	Fn58913(m, k, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+504))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	Fn52818(m, l, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+504))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = Fn58901(m, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+32))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	W = *I(p.Add(a, v(u(l0))+504))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	X = m.G0
	e = X - 16
	m.G0 = e
	Fn14679(m, n, 0, x, e+8)
	a = m.M
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 225, 1))))
	if Y != 0 {
		goto c
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1442, 1))))
	if Z&24 == 0 {
		goto c
	}
	Fn14679(m, n, 1, x, e+8)
	a = m.M
c:
	aa = 1
	*B(p.Add(a, v(u(y))+225)) = b(aa)
	m.G0 = e + 16
	z = *I(p.Add(a, v(u(l0))+504))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	*I(p.Add(a, v(u(z))+16)) = ae & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 4))) = 5
	f = *I(p.Add(a, v(u(l0))+504))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 8))) = 5
	af = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(f))+16)) = af | 16
	*I(p.Add(a, v(u(f))+48)) = 2
	o = *I(p.Add(a, v(u(l0))+504))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = ag & -9
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 196, 1))) = b(q)
	c = *I(p.Add(a, v(u(l0))+504))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(q)
	*B(p.Add(a, v(u(c))+197)) = b(q)
	ah = i(*B(p.Add(a, v(u(c))+228)))
	if ah != 1 {
		goto h
	}
	A = 0
	*I(p.Add(a, v(u(c))+232)) = A
	*B(p.Add(a, v(u(c))+228)) = b(A)
	ai = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = ai&-97 | 64
h:
	Fn52819(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto i
	}
	return
a:
	return
g:
	ab = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn52819(m, l)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		{
			m.ExcTag = u(ab)
			m.ExcVals[0] = v(al)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = g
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
func Fn53284(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, W, c, X, l, Y, w, f, x, Z, aa, y, ab, z, A, ac i
	var ad, ae, C, n, D, af, E, F, G, K, ag, L, q, N, ah, d i
	var r, g, O, P, ai, aj, ak, Q, R, al, am, an, s, ao, ap, aq i
	var o, t, S, T, ar, as, at, au, av, aw, ax i
	var k, e, ay, az j
	_, _, _, _, _, _ = Z, ac, ai, al, au, aw
	V = 0
	W = m.G0
	c = W - 1168
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	l = Fn53429(m, X, -2, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	w = c + 32
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = k
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	x = c + 44
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = f
	*J(p.Add(a, v(u(c))+556)) = k
	*I(p.Add(a, v(u(c))+28)) = x
	Z = 36
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	y = 1
	ab = aa + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(ab))
	z = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	A = c + 588
	*I(p.Add(a, u(z))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*J(p.Add(a, v(u(c))+1100)) = k
	*I(p.Add(a, v(u(c))+572)) = A
	ac = 580
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	ae = ad + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(ae))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = f
	C = 16
	n = c + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))))
	E = i(u(D)>>6) & 15
	if E != 0 {
		goto d
	}
	F = 16384
e:
	G = F & 130560
	K = af<<(uint(C)%32)&-131072 | G
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = i(u(D)>>1) & 15
	if L != 0 {
		goto f
	}
	q = K & 16645632
	N = G
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(q)
	ah = i(u(q) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))) = b(ah)
	*I(p.Add(a, u(n))) = N | ag&-131072
	d = c + 24
	r = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	O = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(r)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	P = c + 588
	*I(p.Add(a, v(u(d))+548)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	*I(p.Add(a, u(O))) = P
	ai = 556
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ak = aj + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ak))
	*J(p.Add(a, u(d))) = e
	Q = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	R = c + 44
	*I(p.Add(a, v(u(d))+4)) = R
	*I(p.Add(a, u(Q))) = R
	al = 12
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	an = am + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(an))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 4294967294
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 1004
	*I(p.Add(a, v(u(c))+1160)) = 509650
	ay = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = ay
	s = 0
	ao = Fn53750(m, c+8, n, 4, s, s, c, c+24, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 184, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	t = 24
	S = 65280
	T = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o<<(uint(t)%32) | o&S<<(uint(T)%32) | (i(u(o)>>(uint(T)%32))&S | i(u(o)>>(uint(t)%32)))
	Fn57561(m, c+t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn53430(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	aw = Fn53157(m, c+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = c + 1168
	return base.B2i32(l == 0)
a:
	return 0
d:
	F = i(512) << (uint(E) % 32)
	goto e
f:
	q = K | 131072
	N = i(512) << (uint(L) % 32) & 130048
	goto g
b:
	at = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn53157(m, c+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn53549(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, P, b, Q, R, T, U, V, W, A, r, n, s, X, d, Y i
	var B, c, e, C, Z, o, aa, D, E, g, h, ab, t, ac, F, f i
	var ad, ae, w, af, ag, ah, G, ai, q, x, y, H, J, aj, K, z i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, l, L, N i
	var aB j
	_, _, _, _, _ = al, an, aq, at, az
	O = 0
	P = m.G0
	b = P - 160
	m.G0 = b
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 168, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn54605(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 0
	W = *I(p.Add(a, k[12]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 188, 4)))
	if A == V {
		N = O
		goto g
	}
	r = b + 8
	n = 0
	s = A
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = X
	d = 0
	Y = *I(p.Add(a, k[12]))
	B = Y + 200
	c = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if c == d {
		f = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+156)), 0, 4)))
	C = base.I32_popcnt(c)
	if 1 < u(C) {
		goto i
	}
	o = (c + -1) & e
e:
	aa = *I(p.Add(a, u(B)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aa+o<<2)), 0, 4)))
	if D == 0 {
		f = d
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E == 0 {
		f = d
		goto b
	}
	g = E
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == h {
		goto k
	}
	if 1 < u(C) {
		goto l
	}
	t = h & (c + -1)
f:
	if t != o {
		f = d
		goto b
	}
m:
	F = *I(p.Add(a, u(g)))
	if F != 0 {
		g = F
		goto j
	}
	f = d
b:
	if f != 0 {
		goto n
	}
	ad = *I(p.Add(a, v(u(b))+156))
	Fn53443(m, b+4, l0+72, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+16))
	af = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < af {
		goto o
	}
	ag = *I(p.Add(a, v(u(b))+4))
	ah = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
o:
	if w != 0 {
		goto p
	}
	G = *I(p.Add(a, v(u(b))+156))
	if u(G+50800016) < 50800000 {
		l = n
		goto c
	}
	ai = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if q == ai {
		goto q
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	y = *I(p.Add(a, u(q)))
	if x != y {
		goto r
	}
	K = 0
s:
	if K != 0 {
		l = n
		goto c
	}
q:
	z = Fn52838(m, b+4, 1, 12179)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150416
	al = Fn9639(m, r, 329300, 39)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	an = Fn9639(m, r, 1548096, 20)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	ap = *I(p.Add(a, v(u(b))+156))
	aq = Fn8119(m, r, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	az = Fn59015(m, z)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = 1
c:
	L = *I(p.Add(a, u(s)))
	if L != 0 {
		n = l
		s = L
		goto h
	}
	N = l
g:
	m.G0 = b + 160
	return N & 1
a:
	return 0
t:
	Fn58989(m, 1464182, 512239, 10266)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1088037, 512239, 10249)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if u(e) < u(c) {
		o = e
		goto e
	}
	Z = base.I32_rem_u_s(e, c)
	o = Z
	goto e
k:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if ac != e {
		goto m
	}
	f = g
	goto b
l:
	if u(h) < u(c) {
		t = h
		goto f
	}
	ab = base.I32_rem_u_s(h, c)
	t = ab
	goto f
p:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if av == aw {
		goto t
	}
	l = n
	goto c
r:
	H = Fn9494(m, y, G, (x-y)>>2)
	a = m.M
	if H != 0 {
		goto u
	}
	J = x
v:
	aj = *I(p.Add(a, v(u(q))+4))
	K = base.B2i32(J != aj)
	goto s
u:
	J = H
	goto v
d:
	as = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = Fn59015(m, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
}
func Fn53708(m *base.Module) {
	a := m.M
	var n, K, c, L, o, d, q, N, O, r, s, e, P, Q, R, S i
	var t, T, w, f, x, V, W, y, X, Y, Z, aa, ab, ac, ad, ae i
	var z, A, g, C, D, h, E, af, l, F, ag, G, ah, ai, aj, ak i
	var H, al i
	var am j
	_, _, _, _ = P, V, ac, aj
	n = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if L == n {
		e = n
		goto e
	}
	o = 0
	d = o
	q = o
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1027
	*I(p.Add(a, v(u(c))+8)) = 513838
	am = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = am
	N = *I(p.Add(a, k[13]))
	Fn52839(m, N+d, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = q + 1
	s = *I(p.Add(a, k[14]))
	if u(r) < u(s) {
		d = d + 9120
		q = r
		goto f
	}
	e = s
e:
	P = 0
	Q = i(*B(p.Add(a, k[15])))
	R = i(*B(p.Add(a, k[16])))
	S = i(*B(p.Add(a, k[17])))
	t = R & (S ^ -1) & 1
	if Q == t {
		g = e
		goto c
	}
	T = 0
	*B(p.Add(a, k[15])) = b(t)
	if e == T {
		goto d
	}
	w = 0
	f = w
	x = w
g:
	V = 0
	W = *I(p.Add(a, k[13]))
	y = W + f
	X = i(*B(p.Add(a, k[15])))
	if X != 1 {
		goto h
	}
	Y = Fn53707(m, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
i:
	z = x + 1
	A = *I(p.Add(a, k[14]))
	if u(z) < u(A) {
		f = f + 9120
		x = z
		goto g
	}
	g = A
c:
	if g == 0 {
		goto d
	}
	C = 0
	D = C
	h = C
j:
	E = 0
	af = *I(p.Add(a, k[13]))
	l = af + h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(E))
	F = l + 28
	ag = base.AtomicLoad32_8u(m, F, E)
	if ag != 1 {
		goto k
	}
	G = 0
	base.AtomicStore32_8(m, F, G, G)
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	Fn57688(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = ak + 1
k:
	H = D + 1
	al = *I(p.Add(a, k[14]))
	if u(H) < u(al) {
		D = H
		h = h + 9120
		goto j
	}
d:
	m.G0 = c + 16
	return
a:
	return
b:
	ac = 0
	ad = *I(p.Add(a, k[19]))
	*I(p.Add(a, k[19])) = ad & -257
	ae = *I(p.Add(a, k[14]))
	g = ae
	goto c
h:
	aa = Fn53706(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn53863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, y, ag, z, ah, A, B, ai, n, o, aj, ak, al, C, am i
	var D, e, an, ao, E, F, q, G, r, f, ap, H, aq, ar i
	var g, s, K, c, L, N, h, O, P, Q, R, S, t, as, T, U j
	var at, au, k, w, V, d, W, X, l, Y, Z, aa, ab, ac, x, av j
	var ad, ae j
	af = m.G0
	b = af - 64
	m.G0 = b
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	y = l0 + 16
	Fn52871(m, b+40, y, b+63)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = b + 16
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	K = 0
	c = 32
	L = j(v(g) >> (uint(c) % 64))
	N = j(v(s) >> (uint(c) % 64))
	h = 4294967295
	O = g & h
	P = s & h
	Q = O * P
	R = j(v(Q)>>(uint(c)%64)) + O*N
	S = R&h + L*P
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = K*s + K*g + L*N + j(v(R)>>(uint(c)%64)) + j(v(S)>>(uint(c)%64))
	*J(p.Add(a, u(z))) = S<<(uint(c)%64) | Q&h
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	t = *J(p.Add(a, v(u(b))+40))
	as = *J(p.Add(a, v(u(b))+24))
	T = g - t*as
	if v(T) < v(t) {
		goto d
	}
	U = t
e:
	A = ah + base.I32_wrap_i64(T-U)<<2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if B != l1 {
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, u(A))) = ai
g:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	D = C + am
	e = D + -16
	if l1 == e {
		goto b
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(l1))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(D+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = au
	k = *J(p.Add(a, u(e)))
	Fn52871(m, b+40, y, b+63)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = *J(p.Add(a, v(u(b))+48))
	V = 0
	d = 32
	W = j(v(k) >> (uint(d) % 64))
	X = j(v(w) >> (uint(d) % 64))
	l = 4294967295
	Y = k & l
	Z = w & l
	aa = Y * Z
	ab = j(v(aa)>>(uint(d)%64)) + Y*X
	ac = ab&l + W*Z
	*J(p.Add(a, v(u(b))+8)) = V*w + V*k + W*X + j(v(ab)>>(uint(d)%64)) + j(v(ac)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = ac<<(uint(d)%64) | aa&l
	ao = *I(p.Add(a, v(u(l0))+40))
	x = *J(p.Add(a, v(u(b))+40))
	av = *J(p.Add(a, v(u(b))+8))
	ad = k - x*av
	if v(ad) < v(x) {
		goto h
	}
	ae = x
i:
	E = ao + base.I32_wrap_i64(ad-ae)<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F != e {
		goto j
	}
	*I(p.Add(a, u(E))) = l1
b:
	r = *I(p.Add(a, v(u(l0))+52))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	H = ap + -16
	*I(p.Add(a, v(u(f))+40)) = H
	if r == f {
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if H != aq {
		goto c
	}
	Fn59057(m, r, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	m.G0 = b + 64
	return
a:
	return
f:
	n = B
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == l1 {
		goto l
	}
	if o != 0 {
		n = o
		goto k
	}
	Fn58989(m, 1059465, 518808, 221)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 0
	goto e
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(n))+8)) = ak
	goto g
j:
	q = F
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if e != G {
		q = G
		goto m
	}
	*I(p.Add(a, v(u(q))+8)) = l1
	goto b
h:
	ae = 0
	goto i
}
func Fn54422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, A, C, P, Q, k, l, c, R, n, E, o, S, T, q, r i
	var s, F, G, K, f, V, L, W, X, N, Y, Z, t, w, O, x i
	var aa, ab, y, z, e, ac i
	var ad, ae, af j
	var ag, ah, ai, aj d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	ad = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(A)+72) <= v(ad) {
		k = g
		l = A
		goto c
	}
	C = Fn59052(m, l4, 68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	k = C
	l = Q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l + 72
	c = k + l
	base.MemoryFill(m, c, i(0), i(68))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = c + 28
	*I(p.Add(a, v(u(c))+2)) = 131074
	Fn53946(m, c, l0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l4))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	ae = j(*U(p.Add(a, v(u(n))+28)))
	if v(base.I64_extend_i32_u(E)+8) <= v(ae) {
		q = n
		r = E
		goto b
	}
	o = Fn59052(m, l4, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	s = 0
e:
	F = 24
	G = 65280
	K = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l3<<(uint(F)%32) | l3&G<<(uint(K)%32) | (i(u(l3)>>(uint(K)%32))&G | i(u(l3)>>(uint(F)%32)))
	f = *I(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 8))) = 1099511627780
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	*I(p.Add(a, v(u(f))+36)) = V&-536870912 | 1031
	L = 0
	*B(p.Add(a, v(u(f))+24)) = b(L)
	*I(p.Add(a, v(u(f))+20)) = s
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 48, 4)))
	N = 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+X&N+-6)), 0, 1))))
	Z = (Y | N) & 241
	*H(p.Add(a, u(c))) = h(Z)
	t = *I(p.Add(a, v(u(c))+8))
	w = *I(p.Add(a, v(u(l4))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	af = j(*U(p.Add(a, v(u(w))+28)))
	if v(base.I64_extend_i32_u(O)+32) <= v(af) {
		y = w
		z = O
		goto f
	}
	x = Fn59052(m, l4, 32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x == 0 {
		e = L
		goto g
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	y = x
	z = ab
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + 32
	e = y + z
g:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ag
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = ai
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = 32
	ac = 0
	*B(p.Add(a, v(u(t))+4)) = b(ac)
	*I(p.Add(a, u(t))) = e
	return c
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = r + 8
	s = q + r
	goto e
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	q = o
	r = T
	goto b
}
func Fn55132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, t, c, w, x, y, z, g, A, C, D, E, F, G, H, K i
	var L, h, k, N, e, O, P, Q, l, R, T, n, o, q, U, W i
	var r, X, Y, Z, s, d i
	var aa, ab, ac, ad, ae j
	_, _ = U, X
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l1 == f {
		h = f
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57278(m, c+4, w+1632)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if z < 0 {
		goto e
	}
	g = c + 4
f:
	A = Fn55076(m, l2, g, 0, 257865, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	H = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < H {
		goto h
	}
	K = *I(p.Add(a, v(u(c))+4))
	L = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, K, L&2147483647)
	a = m.M
h:
	h = base.B2i32(A != 10)
d:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ac = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(104), 8)))))
	k = Fn55129(m, l0, h|base.B2i32(v(ab) < v(ac)), l3, c+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k != 1 {
		n = k
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e != 0 {
		goto i
	}
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(O)
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
g:
	D = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, v(u(c))+4))
	G = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, F, G&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
e:
	g = y
	goto f
c:
	switch n {
	case 0, 3:
		goto k
	default:
	case 5:
		goto l
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(s)
	d = s
	goto b
i:
	ad = *J(p.Add(a, u(l3)))
	P = Fn55130(m, l0, l2, ad, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 10 {
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(l)
		ae = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l3))) = ae + base.I64_extend_i32_u(e)
		d = l
		goto b
	}
	R = Fn55129(m, l0, 1, l3, c+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = R
	goto c
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if r == -1 {
		goto m
	}
	X = Fn57604(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+24)) = -1
m:
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(Z)
	*J(p.Add(a, u(l3))) = 9223372036854775807
	d = 0
	goto b
l:
	o = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if q == -1 {
		d = o
		goto b
	}
	U = Fn57604(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+24)) = -1
	d = o
	goto b
}
func Fn55349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, o, q, d, L, N, r, s, O, P, t, Q, R, S, w i
	var x, T, V, c, y, h, z, A, W, X, e, B, C, D, k, l i
	var E, F, n, Y, G, Z, f, H, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am i
	var g, an, ao j
	_ = Z
	K = m.G0
	b = K - 80
	m.G0 = b
	o = 10
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+l1<<2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if L == -1 {
		f = o
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if u(N) < 2 {
		f = o
		goto c
	}
	r = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = d + r
	s = 0
	*I(p.Add(a, v(u(b))+60)) = s
	O = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+48)) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = P
	t = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	*I(p.Add(a, v(u(b))+52)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	*I(p.Add(a, v(u(b))+56)) = R
	S = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(b))+72)) = (S - q) >> 2
	*I(p.Add(a, v(u(b))+68)) = b + 48
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, u(b))) = s
	*J(p.Add(a, v(u(b))+40)) = g
	w = 64
	*I(p.Add(a, v(u(b))+4)) = b + w
	x = Fn55749(m, b, l0, d+w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if x != 10 {
		goto e
	}
	an = *J(p.Add(a, v(u(b))+40))
	ao = j(*U(p.Add(a, v(u(d))+8)))
	if an == ao {
		goto e
	}
	Fn58989(m, 166773, 509275, 2022)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if f == 10 {
		goto i
	}
	ac = *I(p.Add(a, v(u(l0))+8))
	ad = *I(p.Add(a, u(l0)))
	Fn55203(m, ac, f, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn55332(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	al = *I(p.Add(a, v(u(l0))+8))
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, al, i(0), 4)))))
	m.G0 = b + 80
	return am
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), base.Ui32(i(1))))
	if H != 0 {
		goto h
	}
	Fn58989(m, 1083526, 509275, 2026)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto g
e:
	c = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	y = *I(p.Add(a, v(u(c))+8))
	h = *I(p.Add(a, v(u(c))+4))
	z = (y - h) >> 2
	if u(z) < 3 {
		k = y
		l = h
		E = z
		goto j
	}
	A = h
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, W)
	a = m.M
	X = *I(p.Add(a, v(u(c))+4))
	e = X + 4
	*I(p.Add(a, v(u(c))+4)) = e
	B = *I(p.Add(a, v(u(c))+8))
	C = 2
	D = (B - e) >> (uint(C) % 32)
	if u(C) < u(D) {
		A = e
		goto k
	}
	k = B
	l = e
	E = D
j:
	switch E + -1 {
	case 0:
		F = 256
		goto f
	case 1:
		goto l
	default:
	}
m:
	if l == k {
		goto n
	}
	n = l
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	G = n + 4
	if G != k {
		n = G
		goto o
	}
n:
	Z = Fn55183(m, c)
	a = m.M
	f = x
	goto c
f:
	*I(p.Add(a, v(u(c))+16)) = F
	goto m
l:
	F = 512
	goto f
a:
	return 0
i:
	if H != 1 {
		goto b
	}
	ag = base.AtomicLoad32_8u(m, l0, i(4))
	if ag != 3 {
		goto b
	}
	Fn55332(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = -1
	*I(p.Add(a, u(b))) = l0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	Fn55393(m, aj, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn56272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, d, w, g, h, j, e, k, f, q, x, l, y, n, z, A i
	var c, C, D, E, F, G, H, J, K, L, N, O, P, Q, o, R i
	var r, s, S i
	_ = P
	t = m.G0
	d = t - 16
	m.G0 = d
	if l2 != 0 {
		goto b
	}
	s = 0
c:
	m.G0 = d + 16
	return s
d:
	Fn58989(m, 205767, 508076, 11413)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if h == j {
		goto e
	}
	e = h + 176
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+-148)), 0, 4)))
	if k != 10 {
		goto g
	}
	if e != j {
		e = e + 176
		goto f
	}
g:
	f = h + 176
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+-144)), 0, 4)))
	if q != 0 {
		goto i
	}
	if f != j {
		f = f + 176
		goto h
	}
i:
	Fn56273(m, l2, k, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 10 {
		l = 1
		goto j
	}
e:
	l = l3
j:
	y = *I(p.Add(a, v(u(l0))+504))
	n = Fn56356(m, l2, y, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn56273(m, l2, n, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 496, 4)))
	if c == 0 {
		goto d
	}
	if (l^-1)&base.B2i32(n == 10) != 0 {
		goto k
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(C)
	Fn54960(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+496)) = 0
	E = Fn54959(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9058(m, E)
	a = m.M
l:
	P = Fn56269(m, l2+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if o == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = o
	Fn9058(m, o)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2 + 4
	Fn56270(m, d+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9058(m, l2)
	a = m.M
	if n != 10 {
		goto n
	}
	r = 0
o:
	s = r
	goto c
a:
	return 0
k:
	Fn54960(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+496)) = 0
	H = Fn54959(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9058(m, H)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+504))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	Fn53490(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
n:
	r = 168
	goto o
}
func Fn56295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, A, b, e, C, D, E, n, F, o, f, G, K, L, N i
	var g, O, P, q, r, h, k, s, Q, t, w, d, l, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, x, am, y i
	var an, ao j
	_, _, _, _, _, _, _, _, _ = S, V, X, Z, ab, ad, af, ai, ak
	z = m.G0
	c = z - 160
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if A == 0 {
		goto d
	}
	b = c + 12
	e = 0
g:
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+e<<2)), 0, 4)))
	n = C + E*112
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	if F&4 == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 4)))
	if G == 0 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 1))))
	if K == 1 {
		goto e
	}
	y = 48
h:
	m.G0 = c + 160
	return y
d:
	y = 10
	goto h
c:
	x = e + 1
	am = *I(p.Add(a, v(u(l0))+28))
	if u(x) < u(am) {
		e = x
		goto g
	}
	goto d
e:
	L = *I(p.Add(a, v(u(f))+40))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 2))))
	g = Fn53892(m, l1, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	q = P + g*24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r&255 != 5 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if h != 0 {
		goto i
	}
	d = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4))) = r&-256 | 14
	l = Fn52838(m, c+8, 3, 12423)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	S = Fn9639(m, b, 286817, 23)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9478(m, d)
	a = m.M
	V = Fn9639(m, b, d, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9639(m, b, 1524135, 10)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn54262(m, b, l1+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9639(m, b, 1513322, 14)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	an = *J(p.Add(a, v(u(l1))+8))
	ad = Fn8127(m, b, an)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9639(m, b, 750201, 17)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ak = Fn59015(m, l)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto c
	}
b:
	return 0
i:
	if g == 0 {
		d = h
		goto f
	}
	k = h
	s = g
j:
	Q = Fn9478(m, k)
	a = m.M
	t = k + Q + 1
	w = s + -1
	if w != 0 {
		k = t
		s = w
		goto j
	}
	d = t
	goto f
a:
	ah = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn59015(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto b
}
func Fn56455(m *base.Module) {
	a := m.M
	var g, c, e, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, f i
	var Y, d j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h, n, q, s, w, y, A, D, F, H, L, O, Q, S, U, W
	g = m.G0
	c = g - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11172276), i(96))
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = e
	*I(p.Add(a, v(u(c))+104)) = c + e
	Y = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = Y
	h = Fn52780(m, 18410368, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23754, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18410388, 404434)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23755, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18410400, 404450)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23756, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18410412, 152595)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9255(m, 23757, 0, 1024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11138(m, 18410424, 125528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9255(m, 23758, 0, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn11138(m, 18410436, 161942)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9255(m, 23759, 0, 1024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn11138(m, 18410448, 141385)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9255(m, 23760, 0, 1024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn11138(m, 18410460, 130403)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9255(m, 23761, 0, 1024)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		f = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, 0, 18410472, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410480, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18410485, 8))) = d
		*B(p.Add(a, base.MemoryEA(m, 0, 18410500, 1))) = b(f)
		*I(p.Add(a, k[20])) = f
		m.G0 = c + 112
		return
	}
a:
	return
}
func Fn57126(m *base.Module, l0 int32) {
	a := m.M
	var P, d, Q, R, S, b, T, W, X, Y, Z, q, aa, ab, r, s i
	var ac, t, ad i
	var w, ae, h, af, x, ag, e, y, f, g, z, c, l, A, C, D j
	var E, n, F, ah, G, H, ai, K, L, aj, N, O, ak, al, o, am j
	_, _, _ = aa, ac, ad
	P = m.G0
	d = P - 16
	m.G0 = d
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < w {
		h = w
		goto d
	}
	ae = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	h = ae
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2816, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	af = base.I64_div_u_s(h, j(496))
	x = h + af<<4 + 12
	ag = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2752), 8)))))
	if v(x) <= v(ag) {
		goto f
	}
	e = 100
	y = 0
	f = 4
g:
	g = y + 1
	if g != f {
		c = e
		l = f
		goto h
	}
	z = f + 4
	if 50001 <= e {
		goto i
	}
	c = e << 1
	l = z
h:
	if c < 1 {
		G = c
		H = l
		goto j
	}
	if v(c) < 9223372036000000 {
		goto k
	}
	A = 9223372036854775807
l:
	C = c
	D = l
	E = A
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = E
	S = m.G0
	b = S - 16
	m.G0 = b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	if n < 1 {
		goto b
	}
	F = base.I64_div_u_s(n, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	ah = F*3294967296 + n
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(ah)
	T = m.G1
n:
	W = Fn9094(m, b, b)
	a = m.M
	if W != -1 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(T+28)), 0, 4)))
	if X == 27 {
		goto n
	}
b:
	m.G0 = b + 16
	G = C
	H = D
j:
	ai = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2752), 8)))))
	if v(ai) < v(x) {
		e = G
		y = g
		f = H
		goto g
	}
	if g != 0 {
		goto o
	}
f:
	Y = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427049, 1))))
	if Z&32 == Y {
		goto a
	}
	q = 0
	aa = 18449848
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(18449848), 8)))))
	L = K + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, q, i(18449848), 8))), v(L))
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 18449856, 8)))
	if K < aj {
		goto a
	}
	*J(p.Add(a, k[21])) = L
a:
	m.G0 = d + 16
	return
e:
	return
o:
	ab = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18427048, 4)))
	if r&16384 == ab {
		goto c
	}
	s = 0
	ac = 18449944
	N = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(18449944), 8)))))
	O = N + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(18449944), 8))), v(O))
	ak = *J(p.Add(a, base.MemoryEA(m, 0, 18449952, 8)))
	if N < ak {
		goto c
	}
	*J(p.Add(a, k[22])) = O
c:
	if r&32768 == 0 {
		goto a
	}
	t = 0
	ad = 18450040
	al = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(18450040), 8)))))
	o = al + g
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, t, i(18450040), 8))), v(o))
	am = *J(p.Add(a, base.MemoryEA(m, 0, 18450048, 8)))
	if o <= am {
		goto a
	}
	*J(p.Add(a, k[23])) = o
	goto a
i:
	C = 100000
	D = z
	E = 100000000
	goto m
k:
	A = c * 1000
	goto l
}
func Fn57832(m *base.Module) {
	a := m.M
	var g, c, e, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, f i
	var Y, d j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h, n, q, s, w, y, A, D, F, H, L, O, Q, S, U, W
	g = m.G0
	c = g - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11179876), i(96))
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = e
	*I(p.Add(a, v(u(c))+104)) = c + e
	Y = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = Y
	h = Fn52780(m, 18425196, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24033, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18425216, 404434)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24034, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18425228, 404450)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24035, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18425240, 152595)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9255(m, 24036, 0, 1024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11138(m, 18425252, 125528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9255(m, 24037, 0, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn11138(m, 18425264, 161942)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9255(m, 24038, 0, 1024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn11138(m, 18425276, 141385)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9255(m, 24039, 0, 1024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn11138(m, 18425288, 130403)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9255(m, 24040, 0, 1024)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		f = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, 0, 18425304, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18425312, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18425317, 8))) = d
		*B(p.Add(a, base.MemoryEA(m, 0, 18425332, 1))) = b(f)
		*I(p.Add(a, k[24])) = f
		m.G0 = c + 112
		return
	}
a:
	return
}
func Fn57941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var U, V, w, W, X, x, y, Y, Z, aa, ab, ac, ad, ae, o, af i
	var z, d, ag, ah, ai, A, aj, q, C, D, ak, al, E, F, G, am i
	var J, r, K, e, f, k, an, ao, L, ap, aq, ar, g, j, N, O i
	var P, l, as, s, at, Q, t, R, au, av, aw, n, ax, c, T, ay i
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if V&67108864 != 0 {
		goto e
	}
	w = 10
f:
	W = i(u(U)>>(uint(w)%32)) & 1023
	*H(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 2))) = h(W)
	X = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(X)
	x = l0 + -6
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x
	y = Fn57942(m, l1, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
	switch y {
	default:
	case 1:
		goto h
	case 2, 4:
		goto i
	case 3:
		goto j
	case 5:
		goto k
	}
	l = *I(p.Add(a, v(u(l1))+44))
	if l&33554432 == 0 {
		goto l
	}
	s = i(u(l)>>10) & 1023
c:
	*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))) = h(s)
	at = *I(p.Add(a, v(u(l1))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 52, 4)))
	t = 1023
	R = 10
	au = *I(p.Add(a, v(u(l1))+40))
	av = i(u(Q)>>20)&t - i(u(Q)>>(uint(R)%32))&t + i(u(au)>>(uint(R)%32))&t
	*H(p.Add(a, u(l5))) = h(av)
	aw = i(*H(p.Add(a, u(l4))))
	T = aw
m:
	ay = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ay - i(u(T&65535+7)>>3)
	return y
e:
	w = 20
	goto f
a:
	*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))) = h(c)
	T = c
	goto m
j:
	n = *I(p.Add(a, v(u(l1))+44))
	if n&33554432 == 0 {
		goto n
	}
	c = i(u(n)>>10) & 1023
	goto a
h:
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if o < 0 {
		goto o
	}
	z = -1
	d = o
p:
	*H(p.Add(a, u(l5))) = h(d)
	ag = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = ag + z
	ah = i(*B(p.Add(a, v(u(l1))+47)))
	if ah&4 == 0 {
		goto q
	}
	ai = *I(p.Add(a, v(u(l1))+40))
	A = ai & 1023
	if A != 0 {
		goto r
	}
s:
	P = 0
t:
	c = P
	goto a
i:
	aa = *I(p.Add(a, u(l2)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	*B(p.Add(a, u(l6))) = b(ab)
	ac = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = ac + -1
	ad = i(*B(p.Add(a, u(l6))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1+ad<<2)), 76, 4)))
	c = ae
	goto a
k:
	Z = *I(p.Add(a, v(u(l1))+44))
	c = Z & 1023
	goto a
g:
	return 0
o:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-7)), 0, 1))))
	z = -2
	d = o&127<<8 | af
	goto p
d:
	P = O
	goto t
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	J = 0
	r = am
	K = A
	e = J
	f = J
u:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))))
	if u((an+-1)&255) < 254 {
		g = e
		j = f
		goto b
	}
	ao = *I(p.Add(a, v(u(k))+16))
	L = ao & 32767
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 21, 1))))
	if 253 < u((ap+-1)&255) {
		goto v
	}
	if u(d) <= u(L) {
		g = e
		j = f
		goto b
	}
	aq = *I(p.Add(a, v(u(k))+4))
	g = i(u(aq^-1)>>8)&1 + e
	j = f
b:
	N = K + -1
	if N != 0 {
		r = r + 12
		K = N
		e = g
		f = j
		goto u
	}
	O = g + j
	goto d
q:
	if d == 0 {
		goto s
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	q = aj
	C = d
	D = 0
w:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	E = -1
	F = i(u(al^E)>>8)&1 + D
	G = C + E
	if G != 0 {
		q = q + 12
		C = G
		D = F
		goto w
	}
	O = F
	goto d
v:
	if u(d) <= u(L) {
		g = e
		j = f
		goto b
	}
	ar = *I(p.Add(a, v(u(k))+4))
	g = e
	j = i(u(ar^-1)>>8)&1 + f
	goto b
l:
	if l&67108864 != 0 {
		as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
		s = as
		goto c
	}
	s = l & 1023
	goto c
n:
	if n&67108864 != 0 {
		ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
		c = ax
		goto a
	}
	c = n & 1023
	goto a
}
func Fn58005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, e, h, k, s, t, l, w, n, o, x, y, z, A, C i
	var f, D, q, E, F, G, H, K, L, N, O, P, Q, R, S i
	var d, g, T, V j
	_, _, _, _, _, _, _ = s, x, E, G, L, P, R
	c = 0
	r = m.G0
	e = r - 160
	m.G0 = e
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	h = l0 + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, v(u(l0))+540)) = d
	k = l0 + 28
	*I(p.Add(a, v(u(l0))+12)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = c
	*I(p.Add(a, u(h))) = k
	s = 20
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	l = 1
	w = t + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(w))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = d
	n = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1092, 4))) = c
	*J(p.Add(a, v(u(l0))+1084)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = c
	o = l0 + 572
	*I(p.Add(a, v(u(l0))+556)) = o
	*I(p.Add(a, u(n))) = o
	x = 564
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(564), 4)))))
	z = y + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(564), 4))), u(z))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4))) = c
	*B(p.Add(a, v(u(l0))+1098)) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1112, 4))) = c
	base.MemoryFill(m, l0+1144, i(0), i(63))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1216)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1208, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1228, 8))) = g
	A = 1
	*B(p.Add(a, v(u(l0))+1224)) = b(A)
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1236)), 0, 1))) = b(C)
	base.MemoryFill(m, l0+1240, i(0), i(60))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1308, 4))) = 0
	*I(p.Add(a, v(u(l0))+1304)) = l2
	f = Fn52838(m, e+8, 3, 12759)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	q = f + 4
	E = Fn9639(m, q, 1510706, 36)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn54261(m, q, l2+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	R = Fn59015(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	m.G0 = e + 160
	return l0
a:
	O = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	P = Fn53157(m, l0+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
c:
	return 0
b:
	K = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	L = Fn59015(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn58141(m *base.Module) {
	a := m.M
	var g, c, e, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, f i
	var Y, d j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h, n, q, s, w, y, A, D, F, H, L, O, Q, S, U, W
	g = m.G0
	c = g - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11194600), i(96))
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = e
	*I(p.Add(a, v(u(c))+104)) = c + e
	Y = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = Y
	h = Fn52780(m, 18425928, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24098, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18425948, 404434)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24099, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18425960, 404450)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24100, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18425972, 152595)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9255(m, 24101, 0, 1024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11138(m, 18425984, 125528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9255(m, 24102, 0, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn11138(m, 18425996, 161942)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9255(m, 24103, 0, 1024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn11138(m, 18426008, 141385)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9255(m, 24104, 0, 1024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn11138(m, 18426020, 130403)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9255(m, 24105, 0, 1024)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		f = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, 0, 18426032, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18426040, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18426045, 8))) = d
		*B(p.Add(a, base.MemoryEA(m, 0, 18426060, 1))) = b(f)
		*I(p.Add(a, k[25])) = f
		m.G0 = c + 112
		return
	}
a:
	return
}
func Fn58935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, h, k, E, f, b, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, g, D, F, G, H, K, L, N, O, P, Q, R, S, T, U j
	var V, W, X, Y j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if v(g) < v(D) {
		goto d
	}
	if v(C) < v(g) {
		goto e
	}
	b = c
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if v(L) <= v(K) {
		goto c
	}
	*I(p.Add(a, u(l2))) = l
	*I(p.Add(a, u(l3))) = b
	n = *I(p.Add(a, u(l2)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	o = *I(p.Add(a, u(l1)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	if v(O) <= v(N) {
		goto c
	}
	*I(p.Add(a, u(l1))) = n
	*I(p.Add(a, u(l2))) = o
	q = *I(p.Add(a, u(l1)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	r = *I(p.Add(a, u(l0)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 8)))
	if v(Q) <= v(P) {
		goto c
	}
	*I(p.Add(a, u(l0))) = q
	*I(p.Add(a, u(l1))) = r
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 8)))
	t = *I(p.Add(a, u(l3)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 8)))
	if v(S) <= v(R) {
		goto b
	}
	*I(p.Add(a, u(l3))) = s
	*I(p.Add(a, u(l4))) = t
	w = *I(p.Add(a, u(l3)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8)))
	x = *I(p.Add(a, u(l2)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	if v(U) <= v(T) {
		goto b
	}
	*I(p.Add(a, u(l2))) = w
	*I(p.Add(a, u(l3))) = x
	y = *I(p.Add(a, u(l2)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 8)))
	z = *I(p.Add(a, u(l1)))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 8)))
	if v(W) <= v(V) {
		goto b
	}
	*I(p.Add(a, u(l1))) = y
	*I(p.Add(a, u(l2))) = z
	A = *I(p.Add(a, u(l1)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 8)))
	B = *I(p.Add(a, u(l0)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 48, 8)))
	if v(Y) <= v(X) {
		goto b
	}
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, u(l1))) = B
b:
	return
d:
	if v(g) <= v(C) {
		goto f
	}
	*I(p.Add(a, u(l0))) = c
g:
	*I(p.Add(a, u(l2))) = e
	b = e
	goto a
e:
	*I(p.Add(a, u(l1))) = c
	*I(p.Add(a, u(l2))) = d
	h = *I(p.Add(a, u(l1)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8)))
	k = *I(p.Add(a, u(l0)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	if v(G) <= v(F) {
		b = d
		goto a
	}
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, u(l1))) = k
	E = *I(p.Add(a, u(l2)))
	b = E
	goto a
f:
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, u(l1))) = e
	f = *I(p.Add(a, u(l2)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8)))
	if v(D) <= v(H) {
		b = f
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	goto g
}
func Fn58954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var O, b, f, P, Q, g, R, S, n, d, e, o, q, r, h, T i
	var k, U, s, t, w, x, y, z, A, l, V, W, C i
	var X, Y, c, D, E, F, G, K, L, N j
	O = m.G0
	b = O - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l3
	*I(p.Add(a, v(u(b))+16)) = l1
	if l5 != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 142
	*I(p.Add(a, v(u(b))+24)) = 501171
	X = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = X
	f = 0
	P = Fn53750(m, b+16, l2, 1, f, f, b, l6, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	if l0 == 0 {
		goto d
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(d+l4)), 0, 8)))
	D = 56
	E = 65280
	F = 40
	G = 16711680
	K = 24
	L = 4278190080
	N = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c<<(uint(D)%64) | c&E<<(uint(F)%64) | (c&G<<(uint(K)%64) | c&L<<(uint(N)%64)) | (j(v(c)>>(uint(N)%64))&L | j(v(c)>>(uint(K)%64))&G | (j(v(c)>>(uint(F)%64))&E | j(v(c)>>(uint(D)%64))))
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	o = 24
	q = 65280
	r = 8
	if l3 != e<<(uint(o)%32)|e&q<<(uint(r)%32)|(i(u(e)>>(uint(r)%32))&q|i(u(e)>>(uint(o)%32))) {
		x = 56
		goto e
	}
	h = d + l4
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 18, 1))))
	k = 8
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	s = T<<(uint(k)%32) | U
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 30, 2))))
	w = t<<(uint(k)%32) | i(u(t)>>(uint(k)%32))
	if w&65535 != 0 {
		A = w
		l = s
		goto f
	}
	x = s
e:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 2))))
	z = 8
	A = y<<(uint(z)%32) | i(u(y)>>(uint(z)%32))
	l = x
f:
	if l == A&65535 {
		goto g
	}
	C = d + l
h:
	m.G0 = b + 32
	return C
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 127
	*I(p.Add(a, v(u(b))+24)) = 501171
	Y = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = Y
	g = 0
	R = Fn53750(m, b+16, l2, 2, g, g, b+8, l6, g)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		n = R
		goto c
	}
a:
	return 0
g:
	V = Fn58953(m, l1, l2, d, l3, l4, l5, l6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = V
	goto h
}
func Fn58966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, f, g, l, n, o i
	var e, q, r, s, t, w, x, y, z, A, C, D, E, F, G, H j
	var I, h, d, J, K, L, N, k j
	_ = l
	if u(l2) < u(l1+5) {
		goto b
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	e = base.I64_extend_i32_u(b) & 255
	if b < 0 {
		goto d
	}
	c = 1
	d = e
a:
	f = l1 + c
	g = f + 4
	if u(l2) < u(g) {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	J = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	K = j(*B(p.Add(a, u(f))))
	L = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	N = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	k = J<<16 | K<<24 | L<<8 | N | d<<32
	switch l0 + -24 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	return g
b:
	return 0
d:
	if !(4294967231 < u(b)) {
		q = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
		c = 2
		d = e<<8&16128 | q
		goto a
	}
	if !(4294967263 < u(b)) {
		r = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
		s = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
		c = 3
		d = r<<8 | e<<16&2031616 | s
		goto a
	}
	if 4294967279 < u(b) {
		goto g
	}
	t = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	w = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	x = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	h = t<<16 | e<<24&251658240 | w<<8 | x
h:
	c = 4
	d = h
	goto a
g:
	if !(4294967287 < u(b)) {
		y = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
		z = j(*B(p.Add(a, v(u(l1))+1)))
		A = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
		C = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
		c = 5
		d = y<<16 | z<<24 | A<<8 | C
		goto a
	}
	if !(4294967291 < u(b)) {
		D = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
		c = 2
		d = e<<8 | D | 4294966272
		goto a
	}
	if !(4294967293 < u(b)) {
		E = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
		F = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
		c = 3
		d = e<<16 | E<<8 | F | 4294836224
		goto a
	}
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	H = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	I = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	h = G<<16 | H<<8 | I | 4278190080
	goto h
e:
	Fn58959(m, l3, k, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	goto c
f:
	l = Fn58960(m, l3, k, l4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return g
	}
i:
	return 0
}
func Fn59148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, g, w, x, h, y, z, A, C, k, l, n, o, D, E, c i
	var F, G, K, q, L, N, b, O, P, Q, r, R, s, S, T, d i
	var e, U, V, f, W j
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < t {
		d = l2
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if g < 1 {
		goto f
	}
	*I(p.Add(a, u(l4))) = g
	return l2
a:
	return d
f:
	w = i(*B(p.Add(a, v(u(l0))+106)))
	if w == 0 {
		*I(p.Add(a, u(l4))) = 66306
		return l2
	}
	if l1 < 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 108, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if l1 <= y {
		goto h
	}
g:
	*I(p.Add(a, u(l4))) = 8
	return l2
h:
	if l1 != 0 {
		goto i
	}
	l = l0 + 112
	n = l0 + 120
j:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if -1 < e {
		goto k
	}
	o = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	c = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, l2, o, 0, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, u(l4)))
	if 0 < G {
		d = c
		goto a
	}
	if c != 0 {
		goto l
	}
	*I(p.Add(a, u(l4))) = 7
	return 0
i:
	z = *I(p.Add(a, v(u(l0))+152))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+l1<<2+-4)), 0, 4)))
	k = z + C<<3
	l = k + 16
	n = k + 24
	goto j
k:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l3))) = U - e
	q = *I(p.Add(a, v(u(l0))+16))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	b = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, l2, q, 0, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, u(l4)))
	if 0 < P {
		goto m
	}
	if b != 0 {
		goto n
	}
	*I(p.Add(a, u(l4))) = 7
	return 0
b:
	return 0
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = K & -9
	return c
d:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	f = e - V
	if f < 0 {
		goto c
	}
	W = j(*I(p.Add(a, v(u(b))+28)))
	if W <= f {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	s = base.I32_wrap_i64(f)
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+s<<1)), 0, 2))))
	if 56319 < u(S) {
		goto c
	}
	*I(p.Add(a, v(u(b))+40)) = s
e:
	d = b
	goto a
m:
	r = 0
	if b == r {
		d = r
		goto a
	}
	goto d
n:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = Q & -9
	goto d
c:
	Fn60583(m, b, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn59175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, l, t, w, x, y, z, A, c, n, B, C, D, E, F, f i
	var G, H, K, d, L, N, g, O, P, b, o, Q, R, S, T, U i
	var h, V, W, X, e, Y, Z, k, aa, ab i
	var ac, ad, ae, af, q, ag, ah, r j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < s {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	*I(p.Add(a, u(l2))) = 1
	return l0
b:
	return l0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	ac = m.T0[w].(func(*base.Module, i) j)(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	ad = m.T0[z].(func(*base.Module, i) j)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if ac != ad {
		*I(p.Add(a, u(l2))) = 1
		return l0
	}
	c = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	B = *I(p.Add(a, v(u(c))+28))
	if B < n {
		goto f
	}
	ae = *J(p.Add(a, v(u(c))+32))
	f = c
	q = ae + base.I64_extend_i32_s(n)
g:
	G = *I(p.Add(a, u(l2)))
	if 0 < G {
		g = f
		goto c
	}
	H = *I(p.Add(a, v(u(l1))+52))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	d = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, f, l1, 0, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l2)))
	if 0 < N {
		g = d
		goto c
	}
	if d != 0 {
		goto h
	}
	*I(p.Add(a, u(l2))) = 7
	g = 0
c:
	*I(p.Add(a, v(u(l0))+16)) = g
	return l0
a:
	return 0
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	af = m.T0[D].(func(*base.Module, i) j)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+16))
	f = F
	q = af
	goto g
h:
	*I(p.Add(a, v(u(l0))+16)) = d
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = O & -9
	Fn60583(m, d, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Q = *I(p.Add(a, v(u(b))+28))
	if Q < o {
		goto i
	}
	ag = *J(p.Add(a, v(u(b))+32))
	h = b
	r = ag + base.I64_extend_i32_s(o)
j:
	V = *I(p.Add(a, u(l2)))
	if 0 < V {
		k = h
		goto d
	}
	W = *I(p.Add(a, v(u(l1))+52))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	e = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, h, l1, 0, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l2)))
	if 0 < Z {
		k = e
		goto d
	}
	if e != 0 {
		goto k
	}
	*I(p.Add(a, u(l2))) = 7
	k = 0
d:
	*I(p.Add(a, v(u(l0))+20)) = k
	return l0
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	ah = m.T0[S].(func(*base.Module, i) j)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+20))
	h = U
	r = ah
	goto j
k:
	*I(p.Add(a, v(u(l0))+20)) = e
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = aa & -9
	Fn60583(m, e, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn60513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, l, n, e, o, f, q, g, K, r, L, N, s, t, w i
	var x, h, O, P, y, z, j, A, Q, B, C, D, E, F, k, R i
	var G, J, S, b i
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch i(u(l1)>>28) + -2 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 3:
		goto d
	}
a:
	return b
c:
	if d == 0 {
		b = c
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = C + d<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E <= l2 {
		b = c
		goto a
	}
	F = D + 4
	if l3 == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F+l2<<2)), 0, 4)))
	if k < 0 {
		goto f
	}
	G = C + k
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = G
e:
	J = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(F+E<<(uint(J)%32)+l2<<(uint(J)%32))), 0, 4)))
	b = S
	goto a
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = N + d<<1
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if u(t) <= u(l2) {
		b = c
		goto a
	}
	w = s + 2
	if l3 == 0 {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+l2<<1)), 0, 2))))
	if x <= h {
		goto i
	}
	O = *I(p.Add(a, v(u(l0))+4))
	y = O + h
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = y
h:
	z = 1
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+l2<<(uint(z)%32)+t<<(uint(z)%32))), 0, 2))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if j < A {
		B = j
		goto k
	}
	Q = *I(p.Add(a, v(u(l0))+28))
	B = j - A + Q
k:
	return B | 1610612736
b:
	if d == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = l + d<<2
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if u(e) <= u(l2) {
		b = c
		goto a
	}
	o = n + 2
	f = 1
	if l3 == 0 {
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+l2<<1)), 0, 2))))
	if q <= g {
		goto m
	}
	r = l + g
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+e<<(uint(f)%32)+(e^-1)&f<<(uint(f)%32)+l2<<2)), 0, 4)))
	return L
m:
	K = *I(p.Add(a, v(u(l0))+12))
	r = K + g - q
	goto n
i:
	P = *I(p.Add(a, v(u(l0))+12))
	y = P + h - x
	goto j
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = R + k&2147483647
	goto g
}
func Fn60830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, h, f, l, x, y, z, A, C, D, E, F, G, H i
	var K, L, N, e, O, n, P, Q, R, S, T, V, o, g, W, X i
	var Y, Z, q, r, aa, ab, ac, d i
	var s j
	_, _, _ = A, Q, V
	t = m.G0
	c = t - 18528
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	base.MemoryFill(m, c+8, i(0), i(18504))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 704, 8))) = 223673892864
	s = -1
	*J(p.Add(a, v(u(c))+40)) = s
	*J(p.Add(a, v(u(c))+16)) = s
	f = 1
	*B(p.Add(a, v(u(c))+179)) = b(f)
	*J(p.Add(a, v(u(c))+128)) = 1125865547366392
	*J(p.Add(a, v(u(c))+120)) = 520192
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(c))+136)) = 16
	*J(p.Add(a, v(u(c))+32)) = 2097144
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18520, 4))) = 359412
	*I(p.Add(a, v(u(c))+v(k[26]))) = l1
	*I(p.Add(a, v(u(c))+172)) = 1024
	*J(p.Add(a, v(u(c))+24)) = 9223372036854775807
	l = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 232, 4)))
	*I(p.Add(a, v(u(c))+v(k[27]))) = x
	y = *I(p.Add(a, u(l)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 196, 4)))
	*I(p.Add(a, v(u(c))+v(k[28]))) = z
	*B(p.Add(a, v(u(c))+178)) = b(f)
	*I(p.Add(a, v(u(c))+168)) = 37750032
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14887460, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14887468, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l1, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18524, 4))) = G
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 200, 1))))
	if H&8 == 0 {
		d = f
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+472))
	L = Fn60976(m, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	e = h + 704
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if O&15 != 0 {
		goto d
	}
	n = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if P == n {
		goto e
	}
d:
	Q = Fn9547(m, e, 0)
	a = m.M
e:
	R = *I(p.Add(a, v(u(l0))+472))
	S = Fn61003(m, c, R, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = Fn9550(m, e)
	a = m.M
	if S != 0 {
		goto f
	}
	o = 0
g:
	d = o
b:
	m.G0 = c + 18528
	return d
a:
	return 0
c:
	g = -3
	W = *I(p.Add(a, v(u(l0))+472))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 200, 1))))
	if Y&2 != 0 {
		d = g
		goto b
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if Z != 0 {
		d = g
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+472))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 200, 1))))
	ab = aa | 2
	*B(p.Add(a, v(u(r))+200)) = b(ab)
	Fn60824(m, q, 0, 511424, 936)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = g
	goto b
f:
	o = -3
	goto g
}
func Fn61028(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, f, g, t, w, x, y, z, A, c, h, k, C, l i
	var n, D, E, F, e, G, H, K, L, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, o, q, ac, ad, ae i
	var d, af, ag j
	_, _, _, _ = O, R, Z, ac
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 529, 1))))
	if r&128 != 0 {
		s = m.G1
		f = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(s+496)), 0, 4))) = f
		return f
	}
	g = 1
	t = Fn61077(m, l0, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		x = m.G1
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x+496)), 0, 4)))
		return y
	}
	z = Fn61079(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	d = 0
	*J(p.Add(a, v(u(b))+80)) = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
	*I(p.Add(a, v(u(b))+192)) = 65535
	*J(p.Add(a, v(u(b))+88)) = -1
	af = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 0
	*J(p.Add(a, v(u(c))+40)) = d
	*J(p.Add(a, v(u(c))+32)) = af
	h = *I(p.Add(a, v(u(b))+320))
	if u(h) < 1024 {
		goto c
	}
	k = i(u(h)>>7) & 33554424
	if k == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(b))+128))
	base.MemoryFill(m, C, i(255), k)
c:
	l = *I(p.Add(a, v(u(b))+304))
	if l == 0 {
		goto d
	}
	n = l << 3
	if n == 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(b))+124))
	base.MemoryFill(m, D, i(255), n)
d:
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14890220, 4)))
	if F < E {
		goto e
	}
	e = 0
	Fn61083(m, 7, l0, e, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *I(p.Add(a, v(u(b))+464))
	K = Fn60877(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4)))
	O = Fn52113(m, H, K, N, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(b))+460))
	if Q == 0 {
		goto f
	}
	R = Fn61033(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	U = Fn52168(m, T, 0, 0, 16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(b))+556))
	ag = *J(p.Add(a, v(u(b))+216))
	X = Fn52168(m, W, ag, 0, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	Z = Fn61078(m, l0, 1)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		return 0
	}
a:
	return 0
b:
	ab = m.G1
	o = ab + 496
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ac = Fn61078(m, l0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, u(o))) = q
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, v(u(l0))+300)) = ae | 4
	return q
}
func Fn61438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, d, H, c, J, K, l, L, n, N, o, O, q, P, r, s i
	var Q, g, t, w, R, S, T, V, W, f, h, j, e, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, x, y, z, A, C, D, E, F, ah i
	_, _, _, _, _ = J, N, O, P, Y
	G = m.G0
	d = G - 16
	m.G0 = d
	H = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(H+544)), 0, 4)))
	if c == 0 {
		goto f
	}
	J = 1408
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	l = K & -4
	L = l | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(L))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3768, 4)))
	if n == 0 {
		goto g
	}
	N = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(840), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3768)) = 0
g:
	o = *I(p.Add(a, v(u(c))+3764))
	if o == 0 {
		goto h
	}
	O = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(568), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3764)) = 0
h:
	q = *I(p.Add(a, v(u(c))+3760))
	if q == 0 {
		goto i
	}
	P = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, q, i(728), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3760)) = 0
i:
	r = c + 1412
	if 95 < u(l1+-1) {
		goto j
	}
	*I(p.Add(a, v(u(c))+1508)) = l1
	if l1 == 0 {
		goto a
	}
	base.MemoryCopy(m, r, l0, l1)
a:
	s = c + 1512
	if 254 < u(l3+-1) {
		goto k
	}
	*I(p.Add(a, v(u(c))+1768)) = l3
	if l3 == 0 {
		goto b
	}
	base.MemoryCopy(m, s, l2, l3)
b:
	Fn61824(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+3768))
	if g == 0 {
		goto l
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 800, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(t)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 801, 1))))
	*B(p.Add(a, v(u(d))+14)) = b(w)
	h = t
	j = w
d:
	*B(p.Add(a, v(u(c))+437)) = b(j)
	*B(p.Add(a, v(u(c))+436)) = b(h)
	e = 0
	X = i(*B(p.Add(a, v(u(c))+437)))
	if X != 1 {
		x = e
		y = e
		z = e
		A = e
		C = e
		D = e
		E = e
		F = e
		goto m
	}
	Y = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18690752, 1))))
	aa = i(*B(p.Add(a, k[29])))
	ab = i(*B(p.Add(a, k[30])))
	ac = i(*B(p.Add(a, k[31])))
	ad = i(*B(p.Add(a, k[32])))
	ae = i(*B(p.Add(a, k[33])))
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691328, 1))))
	ag = i(*B(p.Add(a, k[34])))
	x = ag
	y = af
	z = ae
	A = ad
	C = ac
	D = ab
	E = aa
	F = Z
m:
	*B(p.Add(a, v(u(c))+445)) = b(F)
	*B(p.Add(a, v(u(c))+444)) = b(E)
	*B(p.Add(a, v(u(c))+443)) = b(D)
	*B(p.Add(a, v(u(c))+442)) = b(C)
	*B(p.Add(a, v(u(c))+441)) = b(A)
	*B(p.Add(a, v(u(c))+440)) = b(z)
	*B(p.Add(a, v(u(c))+439)) = b(y)
	*B(p.Add(a, v(u(c))+438)) = b(x)
	ah = l + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4))), u(ah))
f:
	m.G0 = d + 16
	return
j:
	*I(p.Add(a, v(u(c))+1508)) = 0
	goto a
k:
	*I(p.Add(a, v(u(c))+1768)) = 0
	goto b
c:
	return
l:
	R = *I(p.Add(a, v(u(c))+1508))
	if R == 0 {
		goto e
	}
	S = *I(p.Add(a, v(u(c))+1768))
	if S == 0 {
		goto e
	}
	Fn62112(m, c, r, s, d+15, d+14)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	h = W
	j = V
	goto d
e:
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(f)
	h = f
	j = f
	goto d
}
func Fn62125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, C, c, j, D, l, q, E, F, n, G, d, e, r, s, f i
	var g, t, H, o, J, K, w, L, N, O, P, x, Q, y, z, R i
	var h i
	_ = J
	A = l0
	C = m.G0
	c = C - 400
	m.G0 = c
	j = 128
	D = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D+544)), 0, 4)))
	if l == 0 {
		h = j
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 480, 4)))
	if q != 0 {
		d = q
		goto f
	}
	E = 0
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711252, 1))))
	if F == E {
		h = j
		goto a
	}
	n = Fn52043(m, 18711148)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l))+480)) = n
	if n == 0 {
		h = j
		goto a
	}
	d = n
f:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = e
	*B(p.Add(a, v(u(c))+8)) = b(e)
	*I(p.Add(a, v(u(c))+200)) = e
	*B(p.Add(a, v(u(c))+204)) = b(e)
	*B(p.Add(a, v(u(c))+4)) = b(A)
	r = c + 204
	s = c + 8
	if s == l1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if 191 < u(f+-1) {
		goto c
	}
	*I(p.Add(a, v(u(c))+200)) = f
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, s, l1, f)
c:
	if r == l2 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 4)))
	if 191 < u(g+-1) {
		goto g
	}
	*I(p.Add(a, v(u(c))+396)) = g
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, r, l2, g)
d:
	t = Fn52062(m, 18711128, d, c+4, 396)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if u(t) < 2 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	J = Fn52061(m, 18711128, d, c+4, 396)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 404, 4)))
	L = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	O = N & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(O))
	P = base.AtomicLoad32_8u(m, w, L)
	if P != 1 {
		goto h
	}
	x = 0
	base.AtomicStore32_8(m, w, x, x)
h:
	Q = base.AtomicLoad32_8u(m, i(0), i(18532381))
	if Q != 1 {
		goto e
	}
	y = 0
	base.AtomicStore32_8(m, y, i(18532381), y)
e:
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), u(z))
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18711124, 4)))
	*I(p.Add(a, k[35])) = R + 1
	h = z
a:
	m.G0 = c + 400
	return h
b:
	return 0
g:
	*I(p.Add(a, v(u(c))+396)) = 0
	goto d
}
func Fn63374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z i
	_, _, _, _, _, _, _, _, _, _, _ = d, h, n, s, y, C, G, L, Q, U, Y
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	default:
	}
m:
	return
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, l0, 911599, 9, 16044356)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i) i)(m, l0, 914812, 20, 16044356)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i, i) i)(m, l0, 914524, 15, 16044356)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 24, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, l0, 753612, 16, 16044356)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l0, 942857, 17, 16044356)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, l0, 838839, 21, 16044356)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i) i)(m, l0, 914759, 12, 16044356)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, 1001060, 11, 16044356)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, 838861, 16, 16044356)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, l0, 982043, 6, 16044356)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, 911547, 19, 16044356)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn63924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var d u
	a := m.M
	var ao, A, a1, a2, a3, N, a4, a5, c, O, P, a6, f, a7, g, a8 i
	var a9, ap, ba, bb, bc, bd, be, bf, h, bg, aq, ar, bh, bi, Q, C i
	var bj, as, bk, bl, bm, at, bn, R, bo, r, au, l, bp, bq, br, S i
	var T, av, aw, V, D, bs, ax, bt, bu, ay, bv, W, bw, s, az, n i
	var bx, by, bz, X, Y, aA, aB, Z, E, bA, aC, bB, bC, aD, bD, aa i
	var bE, bF, t, aE, o, bG, bH, bI, ab, ac, aF, aG, ad, F, bJ, aH i
	var bK, bL, aI, e, bM, ae, af, aJ, aK, bN, bO, ag, bP, aL, bQ, bR i
	var bS, bT, bU, bV, ah, ai, bW, bX, bY, aM, aN, aj, G, bZ, aO, b0 i
	var b1, aP, b2, ak, b3, w, aQ, q, b4, b5, b6, b7, al, am, aR, aS i
	var an, K, b8, aT, b9, ca, aU, cb, cc, cd, ce, cf, L, aV, aW, aX i
	var cg, ch, ci, cj, ck, cl, aY, x, cm, cn, co, cp, cq, cr, aZ, y j
	var cs, ct, cu, cv, cw, cx, a0, z j
	_, _, _, _, _, _, _, _, _, _, _ = bj, bn, bs, bv, bA, bD, bJ, bZ, b2, b8, cb
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if ao == 0 {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	N = 1
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	c = ao
	O = l4 + 4
x:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2+i(u(P)>>3))), 0, 1))))
	if i(u(a6)>>(uint(P&7)%32))&1 == 0 {
		goto a
	}
	switch P + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 3:
		goto A
	}
	aX = 131
B:
	return aX
k:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch bh + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	default:
		aX = 0
		goto B
	case 7:
		goto I
	}
J:
	goto k
a:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if ar != 0 {
		c = ar
		O = O + 4
		goto x
	}
	goto J
A:
	if a5&N == 0 {
		goto a
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 1))))
	if a9&128 != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(c))+12))
	if ap == 0 {
		goto K
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if ba&bb == 0 {
		goto e
	}
f:
	aq = 0
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = aq
	goto a
z:
	if a4&N == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+4))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch a8 + -1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	default:
		aZ = 0
	case 7:
		goto Q
	}
R:
	y = aZ
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 5, 1))) = b(base.B2i32(base.I32_wrap_i64(y) == 1))
	goto a
y:
	if a3&N == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+4))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch a7 + -1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		aY = 0
	case 7:
		goto W
	}
X:
	x = aY
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 1))) = b(base.B2i32(base.I32_wrap_i64(x) == 1))
	goto a
W:
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aY = cl
	goto X
V:
	ck = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))))
	x = ck
	goto c
U:
	ci = j(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	cj = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	x = ci | cj<<16
	goto c
T:
	ch = j(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	x = ch
	goto c
S:
	cg = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	x = cg
	goto c
Q:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	aZ = cr
	goto R
P:
	cq = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	y = cq
	goto b
O:
	co = j(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	cp = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	y = co | cp<<16
	goto b
N:
	cn = j(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	y = cn
	goto b
M:
	cm = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	y = cm
	goto b
e:
	h = *I(p.Add(a, v(u(c))+4))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch bg + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	default:
		a0 = 0
	case 7:
		goto ac
	}
ad:
	z = a0
d:
	if base.I32_wrap_i64(z)&1 != 0 {
		aq = 4096
		goto L
	}
	goto f
K:
	bc = i(*B(p.Add(a, v(u(c))+16)))
	if bc != 1 {
		goto ae
	}
	bd = i(*B(p.Add(a, v(u(c))+17)))
	if bd == 0 {
		goto e
	}
	goto f
ae:
	be = *I(p.Add(a, v(u(c))+24))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 1690, 1))))
	if bf != 0 {
		goto f
	}
	goto e
ac:
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	a0 = cx
	goto ad
ab:
	cw = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))))
	z = cw
	goto d
aa:
	cu = j(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	cv = j(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	z = cu | cv<<16
	goto d
Z:
	ct = j(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	z = ct
	goto d
Y:
	cs = j(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	z = cs
	goto d
I:
	an = 0
af:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, an<<2, i(18570712), 4)))))
	if K == 0 {
		goto l
	}
	b8 = 68
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(68), 4)))))
	b9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(68), 4)))))
	ca = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(72), 4)))))
	aU = b9 + ca<<9
	if u(aU) <= u(aT) {
		goto l
	}
	cb = 0
	cc = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700612, 1))))
	cd = i(*B(p.Add(a, k[36])))
	ce = cc & cd & 1
	cf = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700613, 1))))
	L = aT
ag:
	*B(p.Add(a, base.MemoryEA(m, v(u(L+5)), 0, 1))) = b(cf)
	*B(p.Add(a, base.MemoryEA(m, v(u(L+4)), 0, 1))) = b(ce)
	aV = L + 512
	if u(aV) < u(aU) {
		L = aV
		goto ag
	}
l:
	aW = an + 1
	if aW != 1024 {
		an = aW
		goto af
	}
	return 0
H:
	aj = 0
ah:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aj<<2, i(18569508), 4)))))
	if G == 0 {
		goto m
	}
	bZ = 68
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(68), 4)))))
	b0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(68), 4)))))
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(72), 4)))))
	aP = b0 + b1*224
	if u(aP) <= u(aO) {
		goto m
	}
	b2 = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b3 = *I(p.Add(a, k[37]))
	w = aO
ai:
	aQ = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(w+88)), 0, 4)))
	if u(q) < u(ak) {
		goto g
	}
	if u(ak+b3*320) <= u(q) {
		goto g
	}
	b4 = base.I32_rem_u_s(q-ak, i(320))
	if q == 0 {
		goto g
	}
	if b4 != 0 {
		al = aQ
		am = 0
		goto n
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	b6 = i(*B(p.Add(a, k[36])))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 5, 1))))
	al = b5 & b6 & 1
	am = b7
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(al)
	*B(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 1))) = b(am)
	aR = w + 224
	if u(aR) < u(aP) {
		w = aR
		goto ai
	}
m:
	aS = aj + 1
	if aS != 256 {
		aj = aS
		goto ah
	}
	return 0
G:
	ad = 0
aj:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad<<2, i(18565232), 4)))))
	if F == 0 {
		goto o
	}
	bJ = 68
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(72), 4)))))
	aI = bK + bL*9216
	if u(aI) <= u(aH) {
		goto o
	}
	e = aH
ak:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	ae = Fn61959(m, 18576044, bM)
	a = m.M
	if ae == 0 {
		goto al
	}
	af = 0
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 1))))
	if aJ != 1 {
		ag = af
		goto p
	}
	aK = 0
	bN = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if bN&1 == aK {
		ag = aK
		goto p
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))))
	ag = bO
p:
	bP = ag & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(bP)
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 5, 1))))
	bQ = 0
	bR = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700037, 1))))
	bS = aL & bR
	*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))) = b(bS)
	if aJ == bQ {
		ah = af
		goto q
	}
	bT = 0
	bU = i(*B(p.Add(a, k[36])))
	if bU&1 == bT {
		ah = af
		goto q
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))))
	ah = bV
q:
	ai = 1
	bW = ah & ai
	*B(p.Add(a, base.MemoryEA(m, v(u(e+ai)), 0, 1))) = b(bW)
	bX = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700229, 1))))
	bY = aL & bX & ai
	*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))) = b(bY)
am:
	aM = e + 9216
	if u(aM) < u(aI) {
		e = aM
		goto ak
	}
o:
	aN = ad + 1
	if aN != 1024 {
		ad = aN
		goto aj
	}
	return 0
F:
	Z = 0
an:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Z<<2, i(18548668), 4)))))
	if E == 0 {
		goto r
	}
	bA = 68
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(68), 4)))))
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(68), 4)))))
	bC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(72), 4)))))
	aD = bB + bC*704
	if u(aD) <= u(aC) {
		goto r
	}
	bD = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	bE = *I(p.Add(a, k[38]))
	bF = i(*B(p.Add(a, k[36])))
	t = aC
ao:
	aE = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(t+540)), 0, 4)))
	if u(o) < u(aa) {
		goto h
	}
	if u(aa+bE*320) <= u(o) {
		goto h
	}
	bG = base.I32_rem_u_s(o-aa, i(320))
	if o == 0 {
		goto h
	}
	if bG != 0 {
		ab = aE
		ac = 0
		goto s
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	ab = bH & bF & 1
	ac = bI
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(t+5)), 0, 1))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 1))) = b(ab)
	aF = t + 704
	if u(aF) < u(aD) {
		t = aF
		goto ao
	}
r:
	aG = Z + 1
	if aG != 4096 {
		Z = aG
		goto an
	}
	return 0
E:
	V = 0
ap:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V<<2, i(18547464), 4)))))
	if D == 0 {
		goto t
	}
	bs = 68
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4)))))
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4)))))
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(72), 4)))))
	ay = bt + bu<<6
	if u(ay) <= u(ax) {
		goto t
	}
	bv = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	bw = *I(p.Add(a, k[39]))
	s = ax
aq:
	az = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s+24)), 0, 4)))
	if u(n) < u(W) {
		goto i
	}
	if u(W+bw<<8) <= u(n) {
		goto i
	}
	if n == 0 {
		goto i
	}
	if (n-W)&255 != 0 {
		X = az
		Y = 0
		goto u
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	by = i(*B(p.Add(a, k[36])))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	X = bx & by & 1
	Y = bz
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(X)
	*B(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 1))) = b(Y)
	aA = s + 64
	if u(aA) < u(ay) {
		s = aA
		goto aq
	}
t:
	aB = V + 1
	if aB != 256 {
		V = aB
		goto ap
	}
	return 0
D:
	Q = 0
ar:
	d++
	if d&4095 == 0 {
		base.SpinRelax()
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q<<2, i(18543188), 4)))))
	if C == 0 {
		goto v
	}
	bj = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
	bl = 72
	bm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(72), 4)))))
	at = bk + bm*bl
	if u(at) <= u(as) {
		goto v
	}
	bn = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	bo = *I(p.Add(a, k[40]))
	r = as
as:
	au = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 4)))
	if u(l) < u(R) {
		goto j
	}
	if u(R+bo<<8) <= u(l) {
		goto j
	}
	if l == 0 {
		goto j
	}
	if (l-R)&255 != 0 {
		S = au
		T = 0
		goto w
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	bq = i(*B(p.Add(a, k[36])))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	S = bp & bq & 1
	T = br
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(S)
	*B(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 1))) = b(T)
	av = r + 72
	if u(av) < u(at) {
		r = av
		goto as
	}
v:
	aw = Q + 1
	if aw != 1024 {
		Q = aw
		goto ar
	}
	return 0
C:
	Fn61886(m)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		return 0
	}
	return 0
j:
	S = au
	T = 0
	goto w
i:
	X = az
	Y = 0
	goto u
h:
	ab = aE
	ac = 0
	goto s
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	goto am
g:
	al = aQ
	am = 0
	goto n
}
func Fn64236(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, y, z, f, g, k, A, B, b, C, l, D, E, F, G, n i
	var o, q, r, H, J, K, L, c, N, O, s, P, t, Q, R, w i
	var d, h, x, S, j, T, V, W i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 904, 4)))
	*I(p.Add(a, v(u(l0))+896)) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 908, 4)))
	*I(p.Add(a, v(u(l0))+900)) = y
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if u(z) <= u(e) {
		goto a
	}
	f = e
f:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>10)&4194300, i(18576192), 4)))))
	if g == 0 {
		goto a
	}
	k = f & 4095
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(A) <= u(k) {
		goto a
	}
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	b = B + k*704
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if C&3 != 2 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 912, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, l, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+900))
	if 64 < u(n) {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 404, 4)))
	q = n
g:
	r = *I(p.Add(a, v(u(l0))+912))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i) i)(m, r, b, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+900))
	if K == 0 {
		d = c
		goto d
	}
	if 64 < u(o) {
		goto e
	}
	if u(o) <= u(c) {
		goto e
	}
	N = Fn64232(m, l0, b, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+900))
	if N != 0 {
		d = s
		goto d
	}
	*I(p.Add(a, v(u(l0))+908)) = s + 1
	P = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, v(u(l0))+904)) = P
	return 0
a:
	*I(p.Add(a, v(u(l0))+900)) = 0
	W = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, v(u(l0))+896)) = W + 1
	return 137
h:
	*I(p.Add(a, v(u(l0))+908)) = w + 1
	V = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, v(u(l0))+904)) = V
	return 0
b:
	x = 0
	*I(p.Add(a, v(u(l0))+900)) = x
	S = *I(p.Add(a, v(u(l0))+896))
	j = S + 1
	*I(p.Add(a, v(u(l0))+896)) = j
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(18576052), 4)))))
	if u(T) <= u(j) {
		goto a
	}
	f = j
	goto f
c:
	return 0
d:
	h = d + 1
	*I(p.Add(a, v(u(l0))+900)) = h
	if u(h) <= 64 {
		q = h
		goto g
	}
	goto b
e:
	if 64 < u(c) {
		d = c
		goto d
	}
	t = 64
	*I(p.Add(a, v(u(l0))+900)) = t
	Q = Fn64232(m, l0, b, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+900))
	if Q == 0 {
		goto h
	}
	d = w
	goto d
}
func Fn64560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, c, n, o, q, r, s, d, t, w, x, e, y, z i
	var A, C, D, E, F, G, H, K, L, N, f, O, P, Q, g, h i
	var R, S, T, U j
	_ = D
	k = m.G0
	b = k - 464
	m.G0 = b
	l = Fn9471(m, l0, 223539)
	a = m.M
	if l != 0 {
		goto d
	}
	c = 9359917
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = c
	n = Fn9478(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+36)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = n
	o = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(b))+40)) = o
	R = *J(p.Add(a, v(u(b))+44))
	*J(p.Add(a, v(u(b))+8)) = R
	S = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, u(b))) = S
	Fn22975(m, b+52, b+8, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+32)) = 11578856
	*I(p.Add(a, v(u(b))+28)) = 27835
	*I(p.Add(a, v(u(b))+24)) = l3
	*I(p.Add(a, v(u(b))+20)) = l2
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	d = 0
	Fn12352(m, b+462, b+52, s, b+20, 1, d, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 463, 1))))
	L = i(*B(p.Add(a, v(u(b))+462)))
	N = *I(p.Add(a, v(u(b))+32))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if f == 0 {
		goto g
	}
	O = *I(p.Add(a, v(u(b))+20))
	m.T0[f].(func(*base.Module, i))(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
g:
	if K != 0 {
		goto i
	}
	g = 1
j:
	h = g
k:
	m.G0 = b + 464
	return h
d:
	c = l0
	goto e
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto l
	}
	m.ExcPending = 1
	goto a
f:
	w = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if e == 0 {
		goto m
	}
	y = *I(p.Add(a, v(u(b))+20))
	m.T0[e].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = b
	D = Fn9042(m, i(U))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn52473(m, 419509)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 1
	goto k
c:
	return 0
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = L
	goto j
}
func Fn64764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, W, d, g, X, h, Y, q, Z, r, z, A, k, aa, C, ab i
	var ac, e, ad, ae, af, D, ag, ah, ai, aj, s, E, ak, F, G, H i
	var al, am, f, an, ao, ap, K, aq, t, L, ar, N, O, as, at, P i
	var au, Q, av, l, aw, w, n, ax, x, R, o, T, ay, U, V, y i
	var az, aA j
	_, _, _ = Y, ai, as
	c = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	Y = base.B2i32(h < c)
	if h < c {
		goto c
	}
	q = h
d:
	if u(q) <= u(c) {
		k = -1
		goto e
	}
	Z = *I(p.Add(a, u(g)))
	if h < c {
		goto f
	}
	r = g
g:
	z = Fn9462(m, r+c, l2, q-c)
	a = m.M
	if z != 0 {
		goto h
	}
	A = -1
i:
	k = A
e:
	if k == -1 {
		goto j
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	C = Fn7955(m, d, aa, 0, k, d+15)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, u(l0)))
	e = ac + l1*12
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, u(e)))
	af = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
k:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(e))) = az
	D = 8
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 4))) = ag
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = Fn16251(m, ah, 0, k+1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if au != 1 {
		y = 0
		goto b
	}
	Q = 0
	av = *I(p.Add(a, u(l0)))
	l = av + l1*12
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if w < Q {
		goto m
	}
	n = w
n:
	if n == 0 {
		y = Q
		goto b
	}
	ax = *I(p.Add(a, u(l)))
	if w < 0 {
		goto o
	}
	x = l
p:
	R = x + n
	o = x
	T = n
q:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if u((ay+-58)&255) < 246 {
		V = o
		goto r
	}
	U = T + -1
	if U != 0 {
		o = o + 1
		T = U
		goto q
	}
	V = R
r:
	y = base.B2i32(V == R)
b:
	*B(p.Add(a, u(P))) = b(y)
	m.G0 = d + 16
	return
j:
	s = *I(p.Add(a, v(u(l0))+4))
	E = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if F < E {
		goto s
	}
	G = F
t:
	H = Fn7955(m, d, s, E, G, d+15)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l0)))
	f = am + l1*12
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < an {
		goto u
	}
	ao = *I(p.Add(a, u(f)))
	ap = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
u:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(f))) = aA
	K = 8
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(H+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 4))) = aq
	t = *I(p.Add(a, v(u(l0))+4))
	L = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if N < L {
		goto v
	}
	O = N
w:
	as = Fn16251(m, t, L, O)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
c:
	q = X
	goto d
f:
	r = Z
	goto g
h:
	A = z - r
	goto i
a:
	return
s:
	G = ak
	goto t
v:
	O = ar
	goto w
m:
	n = aw
	goto n
o:
	x = ax
	goto p
}
func Fn64882(m *base.Module, l0 int32) {
	a := m.M
	var o, q, b, r, s, d, e, c, t, w, x, y, z, A, B, f i
	var C, D, g, E, F, G, H, K, L, h, N, O, P, Q, l, R i
	var T, U, V, W, X, Y, Z, aa, n, ab, ac i
	var ad j
	_, _ = O, U
	o = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	if r == o {
		goto c
	}
	s = m.G1
	d = s + 548
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == d {
		goto c
	}
	c = e
e:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if t < 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = w
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = ad
g:
	Fn7974(m, b+12, 1190943, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	f = *I(p.Add(a, k[41]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = f
	C = *I(p.Add(a, v(u(b))+12))
	D = i(*S(p.Add(a, v(u(b))+23)))
	if D < B {
		goto h
	}
	g = b + 12
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, g, b+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+24)) = 0
j:
	H = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < H {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	L = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, K, L&2147483647)
	a = m.M
k:
	h = *I(p.Add(a, v(u(b))+24))
	if h == 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = m.T0[N].(func(*base.Module) i)(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+24))
	if l == 0 {
		goto d
	}
	R = *I(p.Add(a, v(u(b))+28))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
d:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < X {
		goto m
	}
	Y = *I(p.Add(a, v(u(b))+32))
	Z = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
m:
	aa = m.G1
	n = *I(p.Add(a, v(u(c))+4))
	if n != aa+548 {
		c = n
		goto e
	}
c:
	ab = m.G1
	Fn43557(m, ab+548)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	m.G0 = b + 48
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *I(p.Add(a, v(u(c))+8))
	y = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, b+32, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	g = C
	goto i
b:
	return
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65077(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, k, A, e, l, n, B, C, f, o, d, g, D, q i
	var r, s, c, t, w, E, F, G, H, K, L, N, h i
	var x, O, P, Q, R, S, T, U, V j
	_ = H
	y = m.G0
	b = y - 48
	m.G0 = b
	if l0 != 0 {
		goto e
	}
	h = 0
a:
	m.G0 = b + 48
	return h
e:
	z = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 1 < u(k+-1) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e != 0 {
		goto g
	}
	c = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = e
	*I(p.Add(a, v(u(b))+40)) = c
	R = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(b))+16)) = R
	S = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(b))+32)) = S
	T = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(b))+24)) = T
	t = 12
	w = Fn65069(m, A, t, b+t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	if c == 0 {
		h = w
		goto a
	}
	Fn9016(m, c)
	a = m.M
	h = w
	goto a
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto k
	}
	m.ExcPending = 1
	goto b
g:
	x = base.I64_extend_i32_u(e) * 24
	if base.I32_wrap_i64(j(v(x)>>32)) != 0 {
		goto l
	}
	l = base.I32_wrap_i64(x)
m:
	n = Fn9014(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+32))
	f = 0
	o = e
n:
	d = n + f
	g = C + f
	O = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = O
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	switch D + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
d:
	s = o + -1
	if s != 0 {
		f = f + 24
		o = s
		goto n
	}
	c = n
	goto h
l:
	l = -1
	goto m
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = 1
	r = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 8))) = Q
	goto d
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = 0
	q = 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(g+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8))) = P
	goto d
i:
	F = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c != 0 {
		Fn9016(m, c)
		a = m.M
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto c
k:
	m.G0 = b
	H = Fn9042(m, i(V))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	h = 1
	goto a
j:
	return 0
}
func Fn65286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, f, g, j, k, l, n, o, q, r, s, t, c, d, w, x i
	a = l1
	if !(u(l2) < u(l3)) {
		return -101
	}
	if !(127 < u(a)) {
		*B(p.Add(e, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
		return 1
	}
	f = a + -161
	if 198 < u(f) {
		goto c
	}
	c = f<<1 + 12056624
a:
	d = i(*H(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 2))))
	if d == 0 {
		goto b
	}
	if u(l2+2) <= u(l3) {
		goto d
	}
	return -102
b:
	return 0
c:
	g = a + -711
	if !(394 < u(g)) {
		c = g<<1 + 12057024
		goto a
	}
	j = a + -8213
	if !(765 < u(j)) {
		c = j<<1 + 12057824
		goto a
	}
	k = a + -9312
	if !(525 < u(k)) {
		c = k<<1 + 12059360
		goto a
	}
	l = a + -12288
	if !(639 < u(l)) {
		c = l<<1 + 12060416
		goto a
	}
	n = a + -13184
	if !(93 < u(n)) {
		c = n<<1 + 12061696
		goto a
	}
	o = a + -19968
	if !(18047 < u(o)) {
		c = o<<1 + 12061888
		goto a
	}
	q = a + -38263
	if !(2597 < u(q)) {
		c = q<<1 + 12097984
		goto a
	}
	r = a + -44032
	if !(11171 < u(r)) {
		c = r<<1 + 12103184
		goto a
	}
	s = a + -63744
	if !(267 < u(s)) {
		c = s<<1 + 12125536
		goto a
	}
	t = a + -65281
	if 229 < u(t) {
		goto b
	}
	c = t<<1 + 12126080
	goto a
d:
	w = 8
	x = d<<(uint(w)%32) | i(u(d)>>(uint(w)%32))
	*H(p.Add(e, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(x)
	return 2
}
func Fn65375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	a := m.M
	var y, d, K, f, L, N, o, b, q, r, s, g, e, z, h, A i
	var C, k, D, E, F, t, G i
	var w, l, c, n, H, x, J j
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = y
	d = l1 + l2
	if l2 == y {
		b = l1
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = l1
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+1+L)), 0, 1))))
	if N&8 == 0 {
		b = f
		goto a
	}
	o = f + 1
	if u(o) < u(d) {
		f = o
		goto f
	}
	b = o
a:
	if b == d {
		goto b
	}
	w = base.I64_extend_i32_u(l3)
	l = base.I64_div_u_s(j(-1), w)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	r = b + (base.B2i32(q == 45) | base.B2i32(q == 43))
	if r != d {
		goto g
	}
	t = d
	G = 1
	x = 0
h:
	if t == r {
		goto b
	}
	if l4 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
i:
	if G != 0 {
		goto j
	}
	*I(p.Add(a, u(l5))) = 68
	return -1
b:
	*I(p.Add(a, u(l5))) = 18
	if l4 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l1
k:
	return 0
g:
	s = 0
	g = r
	c = 0
l:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	z = e + -48
	if u(z&255) < 10 {
		h = z
		goto c
	}
	if 25 < u((e+-65)&255) {
		goto m
	}
	h = e + -55
c:
	A = h & 255
	if l3 <= A {
		goto d
	}
	C = 1
	if v(c) <= v(l) {
		goto n
	}
	k = C
	n = c
e:
	D = g + 1
	if D != d {
		s = k
		g = D
		c = n
		goto l
	}
	E = b + (l1 + l2 - b)
	H = n
	F = k
o:
	t = E
	G = base.B2i32(F == 0)
	x = H
	goto h
d:
	E = g
	H = c
	F = s
	goto o
m:
	if 25 < u((e+-97)&255) {
		goto d
	}
	h = e + -87
	goto c
n:
	if c != l {
		goto p
	}
	if u(base.I32_wrap_i64(l*w)^-1) < u(A) {
		k = C
		n = l
		goto e
	}
p:
	k = s
	n = c*w + base.I64_extend_i32_u(h)&255
	goto e
j:
	if q == 45 {
		goto q
	}
	J = x
r:
	return J
q:
	J = 0 - x
	goto r
}
func Fn65601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, k, x, O, o, f, h, q, y, r, z, s, A, C, g, l i
	var P, Q, D, R, E, T, n, F i
	var U, V, b, c, G, K, t, L, N, W, X, d, e j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	k = l1 + l2
d:
	if u(k) <= u(l1) {
		goto e
	}
	x = k + -1
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if O == 32 {
		k = x
		goto d
	}
	o = k + 0
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = l1
	b = U
	c = V
f:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	q = h & 255
	if h <= -1 {
		goto g
	}
	g = q
	l = 1
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if u(P) < u(g) {
		n = 65533
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(g)>>6)&1020)), 0, 4)))
	if D != 0 {
		goto h
	}
	n = g
c:
	G = 63
	K = 8
	t = (b+c&G)*base.I64_extend_i32_u(n&255) + c<<(uint(K)%64) ^ c
	L = (b+t&G+3)*base.I64_extend_i32_u(i(u(n)>>8)) + t<<(uint(K)%64) ^ t
	N = b + 6
	F = f + l
	if u(F) < u(o) {
		f = F
		b = N
		c = L
		goto f
	}
	d = N
	e = L
a:
	*J(p.Add(a, u(l3))) = e
	*J(p.Add(a, u(l4))) = d
	return
e:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	d = W
	e = X
	goto a
g:
	if 4294967263 < u(h) {
		goto i
	}
	if u(h) < 4294967234 {
		d = b
		e = c
		goto a
	}
	if u(o) < u(f+2) {
		d = b
		e = c
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if y&192 != 128 {
		d = b
		e = c
		goto a
	}
	g = y&63 | q<<6&1984
	l = 2
	goto b
i:
	if 4294967279 < u(h) {
		d = b
		e = c
		goto a
	}
	if u(o) < u(f+3) {
		d = b
		e = c
		goto a
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	if r&49344 != 32896 {
		d = b
		e = c
		goto a
	}
	z = q << 12 & 61440
	s = z | r<<6&4032
	if u(s) < 2048 {
		d = b
		e = c
		goto a
	}
	A = s | i(u(r)>>8)&63
	C = 3
	if u(s) < 55296 {
		g = A
		l = C
		goto b
	}
	if u(z) < 57344 {
		d = b
		e = c
		goto a
	}
	g = A
	l = C
	goto b
h:
	R = *I(p.Add(a, v(u(l0))+12))
	if R&32768 != 0 {
		goto j
	}
	E = 8
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D+g&255*12+E)), 0, 4)))
	n = T
	goto c
j:
	E = 4
	goto k
}
func Fn66143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var W, e, X, Y, Z, s, aa, ab, c, ac, ad, t, w, x, y, f i
	var k, z, A, l, C, D, E, g, ae, F, G, n, o, J, af, q i
	var K, L, ag, N, h, b, ah, ai, aj, r, ak, al, O, P, Q, am i
	var R, T, an, ao, U, V, ap, d i
	_ = ae
	W = m.G0
	e = W - 16
	m.G0 = e
	if l3&255 == 0 {
		goto f
	}
	X = Fn66141(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = X
a:
	m.G0 = e + 16
	return d
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Z+l4+i(u(base.I32_wrap_i64(l3))>>21)&2040)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	c = l1
g:
	ac = Fn66144(m, l0+base.I32_wrap_i64(j(v(l3)>>48)), aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	w = t & 255
	if t < 0 {
		goto h
	}
	q = c + 2
	K = w
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	if L < 1 {
		goto c
	}
	*I(p.Add(a, v(u(l2))+68)) = L + -1
	ag = *I(p.Add(a, v(u(l2))+16))
	N = *I(p.Add(a, v(u(l2))+4))
	h = q - N + K
	*I(p.Add(a, v(u(l2))+16)) = h
	*I(p.Add(a, u(l2))) = N + h>>31&h
	b = Fn66136(m, ac, q, l2, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = ai + 1
	aj = *I(p.Add(a, v(u(l2))+16))
	r = aj + (ag - h)
	*I(p.Add(a, v(u(l2))+16)) = r
	ak = *I(p.Add(a, v(u(l2))+60))
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(l2))+4))
	O = al + r>>31&r
	*I(p.Add(a, u(l2))) = O
	if b != 0 {
		goto j
	}
c:
	P = i(*H(p.Add(a, u(l4))))
	if P == 0 {
		goto k
	}
	Q = l0 + P
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = am | base.I32_wrap_i64(l5)
k:
	d = 0
	goto a
b:
	return 0
d:
	U = i(*H(p.Add(a, u(l4))))
	if U == 0 {
		d = b
		goto a
	}
	V = l0 + U
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = ap | base.I32_wrap_i64(l5)
	d = b
	goto a
j:
	if u(b) < u(O) {
		goto l
	}
	R = i(*H(p.Add(a, u(l4))))
	if R == 0 {
		d = b
		goto a
	}
	T = l0 + R
	an = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = an | base.I32_wrap_i64(l5)
	d = b
	goto a
h:
	x = e + 8
	y = w
	f = c + 3
	k = 7
m:
	z = -1
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+z)), 0, 1))))
	l = i(j((A&255+z)<<(uint(k)%32)) + j(y))
	if 0 <= A {
		n = l
		o = f
		goto e
	}
	C = k + 7
	if C != 28 {
		y = l
		f = f + 1
		k = C
		goto m
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 4, 1))))
	if u(D) <= 7 {
		goto n
	}
	E = 0
	n = E
	o = E
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = n
	*I(p.Add(a, u(x))) = o
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if J == 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	q = J
	K = af
	goto i
n:
	g = l + D<<28 + -268435456
	ae = base.B2i32(2147483631 < u(g))
	if 2147483631 < u(g) {
		goto o
	}
	F = g
p:
	if 2147483631 < u(g) {
		goto q
	}
	G = c + 6
r:
	n = F
	o = G
	goto e
o:
	F = 0
	goto p
q:
	G = 0
	goto r
l:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ao == ab&255 {
		c = b
		goto g
	}
	goto d
	goto d
}
