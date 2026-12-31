package p191

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p190"
	"sync/atomic"
	p "unsafe"
)

func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var C, b, D, o, E, d, q, F, G, H, K, L, N, g, O, h i
	var P, Q, R, S, r, T, U, f, k, V, s, W, t, X, Y, Z i
	var aa, ab, w, ac, e, ad, ae, af, x, ag, ah, y, l, z, ai, aj i
	var ak, al, am, an, n, ao, ap, aq, ar, A, as, c i
	var B, at, au j
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = Fn3730(m, l5, 527678, 33)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2596, 4))) = o
	d = -2
	if o == 0 {
		c = d
		goto b
	}
	q = Fn3730(m, l5, 527678, 37)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2600, 4))) = q
	if q == 0 {
		c = d
		goto b
	}
	if l5 == 0 {
		goto f
	}
	G = *I(p.Add(a, v(u(l0))+2596))
	base.MemoryCopy(m, G, l4, l5)
f:
	H = Fn2786(m, l8, 878768)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l11 == 0 {
		goto c
	}
	if l10 != 855 {
		goto c
	}
	if H == 0 {
		goto c
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	g = Fn3080(m, L, 1005045, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	h = Fn3066(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2480)) = h
	if h != 0 {
		goto h
	}
g:
	Fn3085(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 527678, 49, 374497)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 20, 786691, r, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 80
	return c
a:
	return 0
e:
	c = 1
	goto b
c:
	e = Fn2713(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2476)) = e
	if e != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 527678, 65, 374497)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 20, 786691, x, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = d
	goto b
h:
	Fn3085(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = b + 32
	k = Fn2817(m, l11)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	if k == s {
		t = s
		goto j
	}
	W = Fn9478(m, k)
	a = m.M
	t = W
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = t
	*I(p.Add(a, v(u(f))+8)) = k
	*I(p.Add(a, v(u(f))+4)) = 4
	*I(p.Add(a, u(f))) = 66308
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = B
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = X
	at = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = au
	Y = Fn3072(m, h, l2, l3, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 527678, 57, 374497)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 20, 786691, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = d
	goto b
i:
	if l8 != 0 {
		goto k
	}
	y = 0
l:
	l = 0
	z = base.B2i32(D == 1)
	ai = Fn2723(m, e, l8, l, l, l, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 1 {
		goto d
	}
	ak = Fn2721(m, e, 9, l5, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 1 {
		goto d
	}
	if y != 7 {
		goto m
	}
	am = Fn2721(m, e, 17, l9, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 1 {
		goto d
	}
m:
	n = 0
	ao = Fn2723(m, e, n, n, l2, n, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if 0 < ao {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 527678, 80, 374497)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 20, 786691, A, A)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = d
	goto b
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	y = ah & 983047
	goto l
}
func Fn912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, z, b, l, n, A, o, C, q, D, E, h, F, G, H, J i
	var r, d, K, e, L, N, s, O, P, Q, R, S, T, U, j, V i
	var f, W, X, Y, Z, aa, ab, ac, ad, ae, k, af, ag, t, ah, ai i
	var w, aj, ak, x, al, am, y, an, c i
	_, _ = L, ad
	g = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = g
	switch l1 + -4 {
	case 0:
		goto i
	case 1:
		goto f
	default:
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 522379, 3810, 378448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 0
	Fn863(m, l0, 80, 786691, y, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 16
	return c
f:
	d = Fn914(m, l0, b+12, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if -1 < d {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 4
	c = 5
	goto b
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	if n == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if -1 < o {
		goto k
	}
	q = 4
	*I(p.Add(a, v(u(l0))+52)) = q
	c = q
	goto b
g:
	G = Fn913(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if J == 4 {
		goto l
	}
	r = 2
m:
	c = r
	goto b
k:
	if o != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 522379, 3744, 378448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 234, h, h)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = h
		goto b
	}
a:
	return 0
n:
	*I(p.Add(a, v(u(l0))+52)) = 1
	goto g
l:
	r = 1
	goto m
j:
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = e
	L = base.B2i32(d != e)
	if d != e {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+8))
	if N == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	if s == 0 {
		goto c
	}
	O = Fn427(m, l0, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto o
	}
	Q = *I(p.Add(a, v(u(b))+8))
	R = Fn429(m, l0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = 1
		goto d
	}
o:
	f = 0
d:
	W = *I(p.Add(a, v(u(b))+12))
	Fn5659(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(b))+8))
	Fn3229(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	aa = Fn913(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
p:
	ac = *I(p.Add(a, v(u(l0))+36))
	if ac != 768 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4))) = 0
	ad = Fn178(m, l0, 1, 41)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = 2
	goto b
c:
	if d != e {
		f = d
		goto d
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 522379, 3778, 378448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 20, 106, j, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = j
	goto d
h:
	t = *I(p.Add(a, v(u(l0))+12))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 1))))
	if ai&8 != 0 {
		goto e
	}
	w = *I(p.Add(a, u(t)))
	if w < 772 {
		goto e
	}
	if w == 65536 {
		goto e
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1988, 1))))
	if aj&1 == 0 {
		goto r
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2232, 4))) = 0
r:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if ak == 4 {
		goto s
	}
	x = 2
t:
	c = x
	goto b
q:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2232, 4))) = k
	*I(p.Add(a, v(u(l0))+640)) = 2
	af = Fn139(m, l0, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		c = k
		goto b
	}
	goto h
s:
	x = 1
	goto t
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var s, c, f, t, w, h, x, y, z, A, C, D, E, e, F, j i
	var G, H, J, K, k, L, N, l, O, d, P, Q, n, R, S, T i
	var U, o, V, W, X, Y, Z, aa, ab, ac, q, ad, r, g i
	s = m.G0
	c = s - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	if 0 < l6 {
		goto h
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 530909, 1191, 294258)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 13, 224, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	if l10 != 0 {
		goto f
	}
	g = 0
b:
	m.G0 = c + 16
	return g
f:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 1))) = b(r)
	g = r
	goto b
h:
	if l10 == 0 {
		goto g
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 1))))
	if y == 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = A
	C = *I(p.Add(a, v(u(l10))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	*I(p.Add(a, u(c))) = f + D
	E = *I(p.Add(a, v(u(l10))+4))
	d = E
c:
	if d&128 == 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 530909, 1221, 294258)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 13, 102, n, n)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto e
	}
a:
	return 0
g:
	e = Fn1062(m, c, c+4, c+12, c+8, l6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l10 == 0 {
		d = e
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4))) = e
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 8, 4))) = j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 16, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l10))+12)) = H
	J = 1
	*B(p.Add(a, u(l10))) = b(J)
	K = *I(p.Add(a, u(c)))
	k = K - f
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4))) = k
	if e&129 != 0 {
		d = e
		goto c
	}
	if k+j <= l6 {
		d = e
		goto c
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 530909, 1214, 294258)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 13, 155, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
i:
	if l7 < 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if l7 != S {
		goto j
	}
	T = *I(p.Add(a, v(u(c))+8))
	if l8 == T {
		goto k
	}
j:
	if l9 != 0 {
		g = -1
		goto b
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 530909, 1231, 294258)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 13, 168, q, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
d:
	o = d & 1
	if o == 0 {
		goto l
	}
	V = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l6 + f - V
l:
	if l3 == 0 {
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(o)
m:
	if l4 == 0 {
		goto n
	}
	W = d & 32
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(W)
n:
	if l0 == 0 {
		goto o
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = X
o:
	if l2 == 0 {
		goto p
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(Y)
p:
	if l1 == 0 {
		goto q
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = Z
q:
	aa = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(l5))) = aa
	g = 1
	goto b
k:
	if l10 == 0 {
		goto d
	}
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 1))) = b(U)
	goto d
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, x, e, f, g, j, h, y, z, A, B, C, D, E, F, G i
	var H, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, k, ar, as, at, au, av, aw, d, ax, ay, az, aA, aB, aC i
	var l, n, o, aD, aE, q, aF, aG, aH, aI, aJ, r, s, aK, aL, aM i
	var aN, t, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, w, b i
	c = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	if x == c {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	h = *I(p.Add(a, v(u(l2))+8))
	y = *I(p.Add(a, v(u(l3))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, h, y, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		b = c
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	E = *I(p.Add(a, v(u(l0))+40))
	F = Fn1446(m, f, h, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		b = c
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 132, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, l0, f, f, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = c
		goto a
	}
	N = *I(p.Add(a, v(u(l3))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 128, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i, i, i) i)(m, l0, e, N, O, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		b = c
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+40))
	U = Fn1450(m, e, e, 3, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		b = c
		goto a
	}
	W = *I(p.Add(a, v(u(l1))+8))
	X = *I(p.Add(a, v(u(l0))+40))
	Y = Fn1446(m, W, f, e, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		b = c
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+68))
	ab = *I(p.Add(a, v(u(l0))+40))
	ac = Fn1443(m, j, h, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		b = c
		goto a
	}
	ae = *I(p.Add(a, v(u(l3))+8))
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 128, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i, i) i)(m, l0, g, ae, j, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		b = c
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+72))
	ak = *I(p.Add(a, v(u(l0))+40))
	al = Fn1443(m, g, aj, g, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		b = c
		goto a
	}
	an = *I(p.Add(a, v(u(l1))+16))
	ao = *I(p.Add(a, v(u(l0))+40))
	ap = Fn1450(m, an, g, 2, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		b = c
		goto a
	}
c:
	k = 0
	ar = *I(p.Add(a, v(u(l1))+12))
	as = *I(p.Add(a, v(u(l0))+40))
	at = Fn1679(m, ar, as, k, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		b = k
		goto a
	}
	av = *I(p.Add(a, v(u(l1))+12))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	if aw == 0 {
		goto c
	}
d:
	d = 0
	ax = *I(p.Add(a, v(u(l2))+16))
	ay = *I(p.Add(a, v(u(l0))+40))
	az = Fn1679(m, ax, ay, d, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		b = d
		goto a
	}
	aB = *I(p.Add(a, v(u(l2))+16))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	if aC == 0 {
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 4)))
	if n == 0 {
		r = l
		goto e
	}
	o = *I(p.Add(a, v(u(l1))+12))
	aD = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, o, o, l4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		b = d
		goto a
	}
	q = *I(p.Add(a, v(u(l2))+16))
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, l0, q, q, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		b = d
		goto a
	}
	aJ = *I(p.Add(a, u(l0)))
	r = aJ
e:
	s = *I(p.Add(a, v(u(l1))+16))
	aK = *I(p.Add(a, v(u(l1))+12))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i, i, i) i)(m, l0, s, s, aK, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		b = d
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+8))
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = *I(p.Add(a, u(l0)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 128, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i, i) i)(m, l0, t, t, aO, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR == 0 {
		b = d
		goto a
	}
	aT = *I(p.Add(a, v(u(l2))+8))
	aU = *I(p.Add(a, v(u(l3))+8))
	aV = *I(p.Add(a, v(u(l2))+16))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 128, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i, i, i) i)(m, l0, aT, aU, aV, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 0 {
		b = d
		goto a
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = w
	b = 1
a:
	return b
b:
	return 0
}
func Fn3286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, r, s, J, t, e, K, L, N, w, O, c, f, x, y i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, z, A, ab, ac i
	var ad, C, ae, af, D, ag, ah, ai, aj, ak, al, am, an, ao, ap, k i
	var aq, ar, E, as, at, au, l, av, aw, ax, F, ay, G, n, az, aA i
	var d, g, h, o, q, aB, j i
	H = m.G0
	b = H - 16
	m.G0 = b
	r = -1
	if l1 == 0 {
		j = r
		goto b
	}
	s = 0
	if l0 == s {
		k = s
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if J&6 == 0 {
		goto i
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if t != 0 {
		c = 0
		f = t
		goto h
	}
	e = Fn3230(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e != 0 {
		c = e
		f = e
		goto h
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 525369, 146, 375510)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 524294, w, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = r
b:
	m.G0 = b + 16
	return j
d:
	Fn3229(m, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = o
	goto b
e:
	if h != 0 {
		goto j
	}
	o = g
	q = 0
	goto d
f:
	if 0 < d {
		j = d
		goto b
	}
	g = d
	h = c
	goto e
g:
	az = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = aA
	d = n
	goto f
k:
	G = 0
	*I(p.Add(a, v(u(l0))+52)) = G
	n = G
	goto g
l:
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 525369, 250, 375510)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 6, 204, F, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = -1
	h = c
	goto e
i:
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 525369, 245, 375510)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 151, l, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = -1
	q = l
	goto d
c:
	Fn2571(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2573(m, 525369, 241, 375510)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 6, 150, E, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = -2
	h = k
	goto e
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if x == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 2
	*I(p.Add(a, v(u(l0))+52)) = b + 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if y == 0 {
		z = f
		A = x
		goto n
	}
	P = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = P
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+8))
	S = Fn3228(m, y, Q, b+4, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(b))+4))
	if U == 0 {
		k = c
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+20))
	X = Fn2990(m, V, W, S)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto k
	}
	Z = *I(p.Add(a, v(u(l0))+20))
	aa = *I(p.Add(a, u(l1)))
	z = aa
	A = Z
n:
	ab = *I(p.Add(a, v(u(l0))+16))
	ac = Fn2970(m, z, ab, A, 987, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = 0
	*I(p.Add(a, v(u(l0))+52)) = C
	if ac == C {
		n = 0
		goto g
	}
	ae = *I(p.Add(a, u(l1)))
	Fn3274(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		n = 1
		goto g
	}
a:
	return 0
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if D == 0 {
		goto o
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	if ag != 0 {
		goto l
	}
o:
	ah = *I(p.Add(a, u(l0)))
	switch ah + -2 {
	case 0:
		goto p
	default:
		k = c
		goto c
	case 2:
	}
	am = *I(p.Add(a, v(u(l0))+64))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto f
p:
	ai = *I(p.Add(a, v(u(l0))+64))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, l0, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto f
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	o = g
	q = h
	goto d
}
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, d, C, e, k, D, r, E, l, F, G, H, K, c, n i
	var L, N, s, O, t, w, P, Q, R, S, T, U, x, V, h, y i
	var z, W, X, Y, Z, aa, ab, ac, o, f, ad, ae, q, af, ag, ah i
	var ai, aj, ak, g i
	var A, al, am, an, ao j
	_, _ = R, T
	B = m.G0
	b = B - 32
	m.G0 = b
	d = Fn3934(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	if l2 != 0 {
		goto g
	}
	e = 9515024
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k == 0 {
		goto i
	}
	D = Fn9471(m, k, l1)
	a = m.M
	if D != 0 {
		goto j
	}
	r = 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = E
	al = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = am
i:
	l = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	G = Fn9558(m, F)
	a = m.M
	if base.B2i32(G == l) == 0 {
		g = l
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	K = *I(p.Add(a, v(u(d))+24))
	c = K
	n = H
k:
	if n == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = Fn9471(m, L, l1)
	a = m.M
	if N != 0 {
		goto l
	}
	if k != 0 {
		goto m
	}
	s = 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = O
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = ao
m:
	if l3 != 0 {
		goto n
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	if t != 0 {
		goto o
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
d:
	S = *I(p.Add(a, v(u(d))+16))
	T = Fn9562(m, S)
	a = m.M
p:
	if l3 == 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if U != 0 {
		goto q
	}
	x = Fn4780(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = x
	if x == 0 {
		goto c
	}
q:
	h = l3
r:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if y == 0 {
		goto e
	}
	z = 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h+z)), 0, 4)))
	if W != z {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	Y = Fn3941(m, b+20, y, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	aa = *I(p.Add(a, v(u(b))+20))
	Fn4796(m, aa, 1127)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	g = 0
b:
	m.G0 = b + 32
	return g
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	goto p
j:
	e = e + 20
	goto h
l:
	c = c + 20
	n = n + -1
	goto k
o:
	w = Fn4779(m, t, 1131, 1127)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = w
	if w != 0 {
		goto d
	}
	Q = *I(p.Add(a, v(u(d))+16))
	R = Fn9562(m, Q)
	a = m.M
	g = l
	goto b
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = Fn3942(m, l1, ac, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o == 0 {
		goto s
	}
	Fn4796(m, o, 1127)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
s:
	q = 0
	if f == q {
		g = q
		goto b
	}
	af = *I(p.Add(a, v(u(b))+12))
	ag = Fn3943(m, f, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto t
	}
	Fn3930(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = q
	goto b
f:
	h = h + 20
	goto r
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = l0
	aj = Fn2566(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4))) = aj
	g = f
	goto b
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, z, c, A, U, k, l, C, V, W, d, e, n, o, X, D i
	var E, Y, Z, aa, F, ab, ac, ad, ae, af, G, q, H, f, ag, ah i
	var ai, r, s, t, w, aj, ak, al, x, K, am, L i
	var N, g, h, y, an, ao, O, ap, aq, P, Q, ar, R, as, at, au j
	var av, aw, ax, ay, az, aA, S, aB, aC, aD, aE j
	T = m.G0
	z = 16
	c = T - z
	m.G0 = c
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	A = i(u(l3) >> 4)
	g = N + base.I64_extend_i32_u(A)
	if u(l3) < u(z) {
		goto b
	}
	if 4294967295 < v(g) {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+16))
	if U == 0 {
		goto b
	}
	k = base.I32_wrap_i64(g)
	l = 0
h:
	if u(k) < 2 {
		goto i
	}
	C = 1
	k = i(u(k) >> (uint(C) % 32))
	l = l + C
	goto h
c:
	m.G0 = c + 16
	return L
d:
	L = 0
	goto c
e:
	f = l3 & 15
	if f == 0 {
		goto f
	}
	ax = *J(p.Add(a, v(u(l0))+32))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	*J(p.Add(a, v(u(l0))+120)) = ax ^ ay
	az = *J(p.Add(a, v(u(l0))+40))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, v(u(l0))+128)) = az ^ aA
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = *I(p.Add(a, u(l0)))
	m.T0[ah].(func(*base.Module, i, i, i))(m, l0+120, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = q
	s = c
	t = f
	w = H
j:
	if t == 0 {
		goto g
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	al = aj ^ ak
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(al)
	x = 1
	r = r + x
	s = s + x
	t = t + -1
	w = w + x
	goto j
k:
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, v(u(l0))+80))
	ad = *I(p.Add(a, v(u(l0))+64))
	ae = *I(p.Add(a, v(u(l0))+16))
	m.T0[ae].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, l2, A, ab, ac+1, l0+120, ad, l0+136)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = l3 & -16
	q = l1 + G
	H = l2 + G
	goto e
b:
	d = l1
	e = l2
	h = N + 1
l:
	if v(g) < v(h) {
		q = d
		H = e
		goto e
	}
	y = h
	n = 0
m:
	if base.I32_wrap_i64(y)&1 != 0 {
		goto n
	}
	y = j(v(y) >> 1)
	n = n + 1
	goto m
i:
	V = Fn4100(m, l0, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto k
	}
	goto d
a:
	return 0
n:
	o = Fn4100(m, l0, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	O = an ^ ao
	*J(p.Add(a, v(u(l0))+120)) = O
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	P = ap ^ aq
	*J(p.Add(a, v(u(l0))+128)) = P
	D = 8
	E = c + D
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = Q ^ P
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(l0))+136)) = ar ^ R
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, v(u(l0))+144)) = Q ^ as
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R ^ O
	Y = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, u(l0)))
	m.T0[Z].(func(*base.Module, i, i, i))(m, c, c, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	at = *J(p.Add(a, v(u(l0))+120))
	au = *J(p.Add(a, u(E)))
	av = *J(p.Add(a, v(u(l0))+128))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = au ^ av
	aw = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = at ^ aw
	F = 16
	d = d + F
	e = e + F
	h = h + 1
	goto l
f:
	*J(p.Add(a, v(u(l0))+80)) = g
	L = 1
	goto c
g:
	K = c + 8
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = S
	if f == 0 {
		goto o
	}
	base.MemoryCopy(m, c, q, f)
o:
	am = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(am)
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	aC = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l0))+136)) = aB ^ aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	aE = *J(p.Add(a, u(K)))
	*J(p.Add(a, v(u(l0))+144)) = aD ^ aE
	goto f
	goto g
}
func Fn4566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, G, r, e, c, f, s, aa, ab, g, ac, H, ad, ae, K i
	var af, L, ag, ah, ai, N, h, t, aj, w, ak, O, P, al, Q, x i
	var y, am, R, an, ao, ap, T, l, aq, ar, as, z, d, A, at, U i
	var au, av, aw, V, n, ax, ay, az, o, q, W, aA, aB, aC, X, C i
	var D, E, F, aD, aE, Y i
	var aF, aG j
	_ = ad
	Z = m.G0
	b = Z - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	G = 0
	r = Fn3819(m, l2, 155499)
	a = m.M
	e = Fn3819(m, l2, 66308)
	a = m.M
	c = Fn3819(m, l2, 357878)
	a = m.M
	f = Fn3819(m, l2, 66041)
	a = m.M
	s = Fn3819(m, l2, 294250)
	a = m.M
	if r == 0 {
		g = G
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if aa != 4 {
		g = G
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	g = ab
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ac != 0 {
		goto f
	}
	if e != 0 {
		goto c
	}
	if c != 0 {
		goto c
	}
	if f != 0 {
		goto c
	}
	if s != 0 {
		goto c
	}
	H = 0
	D = H
	E = 1
	F = H
g:
	Fn2603(m, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2603(m, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = E
l:
	m.G0 = b + 16
	return Y
b:
	Y = 0
	goto l
f:
	if c == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if af != 4 {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = L
	N = L
o:
	h = N
	t = 1071631
p:
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	w = Fn3556(m, aj)
	a = m.M
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	O = Fn3556(m, ak)
	a = m.M
	if w != O {
		Q = O
		goto q
	}
	P = 1
	al = i(*B(p.Add(a, u(h))))
	if al != 0 {
		h = h + P
		t = t + P
		goto p
	}
	Q = w
q:
	if w-Q != 0 {
		goto b
	}
m:
	x = 0
	if e == x {
		d = x
		goto h
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = y
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if am != 4 {
		goto r
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = R
	T = R
s:
	l = Fn2612(m, l3, T, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l == 0 {
		z = y
		goto i
	}
	ar = Fn4715(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l0 != 0 {
		goto t
	}
u:
	if l0 != 0 {
		goto v
	}
	z = l
i:
	o = 0
	q = z
d:
	D = o
	E = 0
	F = q
	goto g
c:
	if l0 != 0 {
		goto w
	}
	K = 0
x:
	if K == 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 1
	goto f
w:
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 9588264, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = ae
	aF = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = aF
	aG = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aG
	K = 1
	goto x
n:
	ag = Fn3864(m, c, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	N = ai
	goto o
a:
	return 0
j:
	if s != 0 {
		goto y
	}
	C = 1
k:
	D = W
	E = C
	F = d
	goto g
h:
	if f == 0 {
		W = x
		goto j
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if at != 4 {
		goto z
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(b))+12)) = U
	V = U
A:
	n = Fn2612(m, l3, V, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if n == 0 {
		o = A
		q = d
		goto d
	}
	ay = Fn4715(m, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l0 != 0 {
		goto B
	}
C:
	if l0 != 0 {
		W = n
		goto j
	}
	o = n
	q = d
	goto d
v:
	d = l
	goto h
r:
	an = Fn3864(m, c, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		z = y
		goto i
	}
	ap = *I(p.Add(a, v(u(b))+12))
	T = ap
	goto s
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = ar
	goto u
z:
	au = Fn3864(m, c, b+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		o = A
		q = d
		goto d
	}
	aw = *I(p.Add(a, v(u(b))+12))
	V = aw
	goto A
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = ay
	goto C
y:
	aA = Fn3822(m, s, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		C = 0
		goto k
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if l0 != 0 {
		goto D
	}
	X = 0
E:
	C = base.B2i32(X != 0)
	goto k
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = aC
	X = 1
	goto E
}
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var G, c, k, H, J, K, L, N, O, P, n, Q, o, x, R, S i
	var y, T, U, q, V, d, W, X, r, Y, Z, z, aa, ab, ac, ad i
	var A, ae, C, l, af, ag, f, D, ah, ai, aj, ak, al, am, an, ao i
	var e, ap, aq, ar, as, at, au, av, aw, E, ax, F, g, h, ay, az i
	var s, t, w, aA, aB, j i
	_, _, _, _, _ = Y, ac, al, at, ay
	G = m.G0
	c = G - 80
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if H != 0 {
		goto f
	}
	J = Fn5651(m, l0, l0, l8, l9)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
f:
	L = Fn5652(m, l0)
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
	Fn2573(m, 520594, 144, 38285)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 13, 524299, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = n
b:
	m.G0 = c + 80
	return j
d:
	j = 0
	goto b
a:
	return 0
g:
	o = 0
	x = Fn1114(m, l0, l1, l2, 9604104, l4, l5, l6, l7, o, o, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < x {
		goto h
	}
	Fn5626(m, l0, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = x
	goto b
h:
	y = *I(p.Add(a, u(l1)))
	if y != k {
		goto i
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 520594, 160, 38285)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 13, 786691, q, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = q
	goto b
i:
	d = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn3229(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, v(u(d))+8)) = r
	Y = Fn2576(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = d + 8
	aa = Fn5627(m, z, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	switch aa + 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		g = 0
		h = r
	}
c:
	ay = Fn2578(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	s = g
	t = h
	w = 1
e:
	Fn2384(m, t)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn3734(m, s, 520594, 237)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = w
	goto b
k:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))))
	if ae&1 != 0 {
		g = 0
		h = r
		goto c
	}
	C = y - k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C
	if l5 != 0 {
		goto l
	}
	f = 0
	D = k
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = D
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aj = Fn4148(m, c+16, 50, ai, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 < aj {
		goto n
	}
	al = Fn2580(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
o:
	s = f
	t = F
	w = 0
	goto e
j:
	ac = Fn2580(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = 0
	s = A
	t = A
	w = -1
	goto e
l:
	l = Fn3750(m, k, C, 520594, 196)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	ag = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ag)
	f = l
	D = l
	goto m
n:
	an = *I(p.Add(a, v(u(d))+12))
	ao = *I(p.Add(a, v(u(d))+16))
	e = Fn2407(m, z, 831768, 257349, c+16, 134, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		g = f
		h = e
		goto c
	}
	aq = Fn2340(m, e, c+76, c+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		g = f
		h = e
		goto c
	}
	as = *I(p.Add(a, v(u(c))+12))
	if as == 0 {
		g = f
		h = e
		goto c
	}
	at = Fn2580(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 520594, 227, 38285)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 13, 110, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = e
	goto o
}
func Fn6886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, z, X, A, C, Y, Z, D, aa, ab, E, ac, F, G, ad i
	var ae, j, af, c, ag, ah, e, k, ai, l, aj, H, J, ak, K, al i
	var f, n, am, o, an, L, N, ao, O, ap, g, q, aq, r, ar, P i
	var Q, as, R, at, au, s, av, aw, ax, T, ay, az, t, aA, aB, aC i
	var w, aD, h, U, aE, aF, aG, x, aH, aI, V, aJ, aK, y, aL, aM i
	var b i
	W = m.G0
	d = W - 16
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z != 0 {
		goto e
	}
	A = 0
f:
	C = 1
	if l1 == 0 {
		b = C
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if Y == 0 {
		b = C
		goto b
	}
	Z = Fn3819(m, l1, 66308)
	a = m.M
	if Z == 0 {
		goto d
	}
	D = l0 + 8
	aa = Fn5717(m, D, l1, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto g
	}
	b = 0
b:
	m.G0 = d + 16
	return b
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = X
	goto f
d:
	c = Fn3819(m, l1, 429435)
	a = m.M
	if c == 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ag != 4 {
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = ah
	k = 963095
j:
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = Fn3556(m, ai)
	a = m.M
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	H = Fn3556(m, aj)
	a = m.M
	if l != H {
		K = H
		goto k
	}
	J = 1
	ak = i(*B(p.Add(a, u(e))))
	if ak != 0 {
		e = e + J
		k = k + J
		goto j
	}
	K = l
k:
	if l-K != 0 {
		goto l
	}
	h = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
h:
	U = Fn3819(m, l1, 30181)
	a = m.M
	if U == 0 {
		goto m
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn3736(m, aE, aF, 528873, 302)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, v(u(l0))+28)) = x
	aH = Fn3858(m, U, l0+28, x, l0+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = x
		goto b
	}
m:
	V = Fn3819(m, l1, 84770)
	a = m.M
	if V == 0 {
		goto n
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3734(m, aJ, 528873, 310)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	y = 0
	*I(p.Add(a, v(u(l0))+20)) = y
	aL = Fn3858(m, V, l0+20, y, l0+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		b = y
		goto b
	}
n:
	b = 1
	goto b
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E != 0 {
		goto o
	}
	G = 0
p:
	if G == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 528873, 270, 132430)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 183, j, j)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		b = j
		goto b
	}
a:
	return 0
o:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	F = 1
	G = i(u(ac)>>(uint(F)%32)) & F
	goto p
i:
	aw = Fn3822(m, c, d+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto q
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(T) < 3 {
		h = T
		goto c
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 528873, 291, 132430)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 125, t, t)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = t
	goto b
l:
	al = *I(p.Add(a, v(u(c))+8))
	f = al
	n = 753032
r:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = Fn3556(m, am)
	a = m.M
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	L = Fn3556(m, an)
	a = m.M
	if o != L {
		O = L
		goto s
	}
	N = 1
	ao = i(*B(p.Add(a, u(f))))
	if ao != 0 {
		f = f + N
		n = n + N
		goto r
	}
	O = o
s:
	if o-O == 0 {
		h = 1
		goto c
	}
	ap = *I(p.Add(a, v(u(c))+8))
	g = ap
	q = 753067
t:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	r = Fn3556(m, aq)
	a = m.M
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	P = Fn3556(m, ar)
	a = m.M
	if r != P {
		R = P
		goto u
	}
	Q = 1
	as = i(*B(p.Add(a, u(g))))
	if as != 0 {
		g = g + Q
		q = q + Q
		goto t
	}
	R = r
u:
	if r-R == 0 {
		h = 2
		goto c
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 528873, 284, 132430)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 125, s, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = s
	goto b
q:
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 528873, 296, 132430)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 125, w, w)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b = w
	goto b
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	c := m.M
	var F, a, g, e, o, G, d, H, h, q, k, l, r, s, t, w i
	var x, y, z, n, K, L, N, O, P, Q, R, S, A, T, C, U i
	var D, V, E, W, f, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj j
	_, _, _ = X, aa, ac
	F = m.G0
	a = F - 112
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 8))) = 37
	g = a + 104 | 1
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&2048 == 0 {
		d = g
		goto b
	}
	o = e & 74
	if o == 8 {
		d = g
		goto b
	}
	if o == 64 {
		d = g
		goto b
	}
	G = 43
	*B(p.Add(c, v(u(a))+105)) = b(G)
	d = a + 104 | 2
b:
	if e&512 == 0 {
		h = d
		goto g
	}
	H = 35
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(H)
	h = d + 1
g:
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if q == 0 {
		x = h
		goto h
	}
	k = l5 + 1
	l = h
	r = q
i:
	*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))) = b(r)
	s = 1
	t = l + s
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	if w != 0 {
		k = k + s
		l = t
		r = w
		goto i
	}
	x = t
h:
	y = e & 74
	if y != 64 {
		goto j
	}
	n = 111
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))) = b(n)
	K = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if K&1 != 0 {
		goto f
	}
	L = Fn8947(m, 17640228)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	O = Fn9273(m, 2147483647, 1005282, 0)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4))) = O
	Fn8949(m, 17640228)
	c = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*J(p.Add(c, u(a))) = l4
	A = a + 80
	T = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	C = Fn8261(m, A, 24, T, a+104, a)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = A + C
	V = *I(p.Add(c, v(u(l2))+4))
	switch V&176 + -16 {
	case 0:
		goto l
	default:
	case 16:
		f = D
		goto c
	}
d:
	f = a + 80
c:
	X = Fn8422(m, a+20, l2+28)
	c = m.M
	Fn8262(m, a+80, f, D, a+32, a+28, a+24, a+20)
	c = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto m
	}
	ac = Fn8423(m, a+20)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(c, v(u(a))+28))
	af = *I(p.Add(c, v(u(a))+24))
	ag = Fn9780(m, l1, a+32, ae, af, l2, l3)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = a + 112
	return ag
j:
	if y != 8 {
		goto n
	}
	if e&16384 != 0 {
		goto o
	}
	z = 120
p:
	n = z
	goto e
n:
	n = 100
	goto e
o:
	z = 88
	goto p
a:
	return 0
k:
	Q = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640228)
	c = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
l:
	E = i(*B(p.Add(c, v(u(a))+80)))
	switch E + -43 {
	case 0, 2:
		goto q
	default:
	}
	if C < 2 {
		goto d
	}
	if E != 48 {
		goto d
	}
	W = i(*B(p.Add(c, v(u(a))+81)))
	if W|32 != 120 {
		goto d
	}
	f = a + 80 | 2
	goto c
q:
	f = a + 80 | 1
	goto c
m:
	Z = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aa = Fn8423(m, a+20)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var F, a, g, e, o, G, d, H, h, q, k, l, r, s, t, w i
	var x, y, z, n, K, L, N, O, P, Q, R, S, A, T, C, U i
	var D, V, E, W, f, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj j
	_, _, _ = X, aa, ac
	F = m.G0
	a = F - 144
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 136, 8))) = 37
	g = a + 136 | 1
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&2048 == 0 {
		d = g
		goto b
	}
	o = e & 74
	if o == 8 {
		d = g
		goto b
	}
	if o == 64 {
		d = g
		goto b
	}
	G = 43
	*B(p.Add(c, v(u(a))+137)) = b(G)
	d = a + 136 | 2
b:
	if e&512 == 0 {
		h = d
		goto g
	}
	H = 35
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(H)
	h = d + 1
g:
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if q == 0 {
		x = h
		goto h
	}
	k = l5 + 1
	l = h
	r = q
i:
	*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))) = b(r)
	s = 1
	t = l + s
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(k)), 0, 1))))
	if w != 0 {
		k = k + s
		l = t
		r = w
		goto i
	}
	x = t
h:
	y = e & 74
	if y != 64 {
		goto j
	}
	n = 111
e:
	*B(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))) = b(n)
	K = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if K&1 != 0 {
		goto f
	}
	L = Fn8947(m, 17640228)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	O = Fn9273(m, 2147483647, 1005282, 0)
	c = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4))) = O
	Fn8949(m, 17640228)
	c = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*I(p.Add(c, u(a))) = l4
	A = a + 123
	T = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	C = Fn8261(m, A, 13, T, a+136, a)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = A + C
	V = *I(p.Add(c, v(u(l2))+4))
	switch V&176 + -16 {
	case 0:
		goto l
	default:
	case 16:
		f = D
		goto c
	}
d:
	f = a + 123
c:
	X = Fn8422(m, a+4, l2+28)
	c = m.M
	Fn8279(m, a+123, f, D, a+16, a+12, a+8, a+4)
	c = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto m
	}
	ac = Fn8423(m, a+4)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(c, v(u(a))+12))
	af = *I(p.Add(c, v(u(a))+8))
	ag = Fn8280(m, l1, a+16, ae, af, l2, l3)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = a + 144
	return ag
j:
	if y != 8 {
		goto n
	}
	if e&16384 != 0 {
		goto o
	}
	z = 120
p:
	n = z
	goto e
n:
	n = 100
	goto e
o:
	z = 88
	goto p
a:
	return 0
k:
	Q = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640228)
	c = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
l:
	E = i(*B(p.Add(c, v(u(a))+123)))
	switch E + -43 {
	case 0, 2:
		goto q
	default:
	}
	if C < 2 {
		goto d
	}
	if E != 48 {
		goto d
	}
	W = i(*B(p.Add(c, v(u(a))+124)))
	if W|32 != 120 {
		goto d
	}
	f = a + 125
	goto c
q:
	f = a + 124
	goto c
m:
	Z = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aa = Fn8423(m, a+4)
	c = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
}
func Fn8596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, L, N j
	var g, h, x, b, c, k, y, z, O, P, Q, A, l, B, C, e i
	var n, o, R, q, f, D, E, S, T, U, F, r, G, s, V, W i
	var X, Y, Z, aa, ab, t, w, H, K i
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	g = l0 + 16
	*I(p.Add(a, v(u(l0))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = d
	*I(p.Add(a, u(l0))) = l1
	h = l0 + 32
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, v(u(l0))+8)) = g
	x = l0 + 76
	*I(p.Add(a, v(u(l0))+40)) = x
	b = l0 + 44
	*I(p.Add(a, v(u(l0))+36)) = b
	*I(p.Add(a, v(u(l0))+32)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 332, 4)))
	k = l1 + 344
	if c != k {
		*I(p.Add(a, v(u(l0))+4)) = c
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 336, 8)))
		*J(p.Add(a, v(u(l0))+8)) = L
		*I(p.Add(a, v(u(l1))+332)) = k
		*I(p.Add(a, v(u(l1))+340)) = l1 + 360
		*I(p.Add(a, v(u(l1))+336)) = k
		C = k
		e = b
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 336, 4)))
		if y != c {
			z = y - c
			if z == 0 {
			} else {
				base.MemoryCopy(m, g, c, z)
			}
			O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			P = *I(p.Add(a, v(u(l1))+332))
			Q = *I(p.Add(a, v(u(l1))+336))
			A = Q
			l = P
			B = O
		} else {
			A = c
			l = c
			B = b
		}
		*I(p.Add(a, v(u(l0))+8)) = g + (A - l)
		*I(p.Add(a, v(u(l1))+336)) = l
		C = l
		e = B
	}
	n = *I(p.Add(a, v(u(l1))+288))
	o = l1 + 300
	if n != o {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = n
		if e != b {
			*I(p.Add(a, v(u(l1))+288)) = e
			X = *I(p.Add(a, v(u(l0))+36))
			Y = *I(p.Add(a, v(u(l1))+292))
			*I(p.Add(a, v(u(l0))+36)) = Y
			*I(p.Add(a, v(u(l1))+292)) = X
			Z = *I(p.Add(a, v(u(l0))+40))
			aa = *I(p.Add(a, v(u(l1))+296))
			*I(p.Add(a, v(u(l0))+40)) = aa
			*I(p.Add(a, v(u(l1))+296)) = Z
			ab = *I(p.Add(a, v(u(l1))+288))
			t = ab
		} else {
			N = *J(p.Add(a, v(u(l1))+292))
			*J(p.Add(a, v(u(l0))+36)) = N
			*I(p.Add(a, v(u(l1))+288)) = o
			*I(p.Add(a, v(u(l1))+296)) = l1 + 332
			t = o
		}
		*I(p.Add(a, v(u(l1))+292)) = t
		w = l1
		H = t
		K = C
	} else {
		if e != b {
			Fn9058(m, e)
			a = m.M
			*I(p.Add(a, v(u(l0))+32)) = b
			*I(p.Add(a, v(u(l0))+40)) = x
			*I(p.Add(a, v(u(l0))+36)) = b
			R = *I(p.Add(a, v(u(l1))+288))
			q = b
			f = R
		} else {
			q = e
			f = n
		}
		D = *I(p.Add(a, v(u(l1))+292))
		if D != f {
			E = D - f
			if E == 0 {
			} else {
				base.MemoryCopy(m, q, f, E)
			}
			S = *I(p.Add(a, v(u(l1))+288))
			T = *I(p.Add(a, v(u(l1))+292))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			F = U
			r = S
			G = T
		} else {
			F = q
			r = f
			G = f
		}
		*I(p.Add(a, v(u(l0))+36)) = F + (G - r)
		*I(p.Add(a, v(u(l1))+292)) = r
		s = *I(p.Add(a, u(l0)))
		V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 288, 4)))
		W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 332, 4)))
		w = s
		H = V
		K = W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 292, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 336, 4))) = K
	return l0
}
func Fn8774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, d, aj, y, f, z, A, C, g, k, ak, al, D, E, am, an i
	var F, l, G, J, K, n, o, ao, ap, L, N, aq, ar, O, q, P i
	var Q, R, r, s, as, at, S, T, U, au, av, aw, ax, V, t, ay i
	var c, W, X, Y, Z, aa, ab, w, x, az, aA, ac, ad, ae, af, aB i
	var aC i
	var e, ag, ah j
	_ = au
	ai = m.G0
	d = ai - 32
	m.G0 = d
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch aj {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
c:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if V == 0 {
		goto g
	}
	t = 0
	e = base.I64_extend_i32_u(V + -1)
h:
	ag = 10
	ah = base.I64_div_u_s(e, ag)
	ay = base.I32_wrap_i64(e-ah*ag) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(d+11+t+20)), 0, 1))) = b(ay)
	c = t + -1
	if 9 < v(e) {
		t = c
		e = ah
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Y = X - c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(Y) <= u(Z) {
		ac = W
		ad = X
		goto i
	}
	aa = Z << 1
	ab = Y + 992
	if u(ab) < u(aa) {
		goto j
	}
	w = ab
k:
	*I(p.Add(a, v(u(l1))+8)) = w
	x = Fn9061(m, W, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = x
	if x == 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l1))+4))
	ac = x
	ad = aA
i:
	ae = 0
	af = ae - c
	if af == ae {
		goto l
	}
	base.MemoryCopy(m, ac+ad, d+11+c+21, af)
l:
	aB = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aB - c
g:
	m.G0 = d + 32
	return
b:
	Fn9185(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(q+3) <= u(P) {
		S = O
		T = q
		goto m
	}
	Q = P << 1
	R = q + 995
	if u(R) < u(Q) {
		goto n
	}
	r = R
o:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, O, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(l1))+4))
	S = s
	T = at
m:
	U = S + T
	au = 0
	av = i(*H(p.Add(a, base.MemoryEA(m, 0, 767931, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))) = h(av)
	aw = i(*B(p.Add(a, base.MemoryEA(m, 0, 767933, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U+2)), 0, 1))) = b(aw)
	ax = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ax + 3
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(l+2) <= u(G) {
		L = F
		N = l
		goto p
	}
	J = G << 1
	K = l + 994
	if u(K) < u(J) {
		goto q
	}
	n = K
r:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, F, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	ap = *I(p.Add(a, v(u(l1))+4))
	L = o
	N = ap
p:
	aq = 20004
	*H(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 2))) = h(aq)
	ar = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ar + 2
	goto c
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+2) <= u(z) {
		D = y
		E = f
		goto s
	}
	A = z << 1
	C = f + 994
	if u(C) < u(A) {
		goto t
	}
	g = C
u:
	*I(p.Add(a, v(u(l1))+8)) = g
	k = Fn9061(m, y, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l1))+4))
	D = k
	E = al
s:
	am = 21540
	*H(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 2))) = h(am)
	an = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = an + 2
	goto c
t:
	g = A
	goto u
a:
	return
q:
	n = J
	goto r
n:
	r = Q
	goto o
j:
	w = aa
	goto k
}
func Fn8811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, t, w, e, x, y, z, A, f, g, am, C, D, E, F, an i
	var c, ao, ap, aq, ar, as, at, au, av, G, h, J, K, L, N, j i
	var k, aw, O, P, Q, R, ax, ay, S, T, l, U, V, W, X, n i
	var o, az, Y, Z, aa, ab, aA, d, aB, aC, aD, aE, aF, aG, aH, aI i
	var ac, q, ad, ae, af, ag, r, s, aJ, ah, ai, aj, ak, aK, aL i
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	t = 1
	*I(p.Add(a, v(u(l1))+20)) = al + t
	w = *I(p.Add(a, u(l1)))
	e = *I(p.Add(a, v(u(l1))+4))
	x = e + t
	y = *I(p.Add(a, v(u(l1))+8))
	if u(x) <= u(y) {
		D = w
		E = e
		F = x
		goto c
	}
	z = y << 1
	A = e + 993
	if u(A) < u(z) {
		goto d
	}
	f = A
e:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, w, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l1))+4))
	D = g
	E = C
	F = C + 1
c:
	*I(p.Add(a, v(u(l1))+4)) = F
	an = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 1))) = b(an)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if ar&192 == 64 {
		goto f
	}
	as = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	m.T0[at].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	av = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = av + -1
	G = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	J = h + 1
	K = *I(p.Add(a, v(u(l1))+8))
	if u(J) <= u(K) {
		P = G
		Q = h
		R = J
		goto g
	}
	L = K << 1
	N = h + 993
	if u(N) < u(L) {
		goto h
	}
	j = N
i:
	*I(p.Add(a, v(u(l1))+8)) = j
	k = Fn9061(m, G, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(l1))+4))
	P = k
	Q = O
	R = O + 1
g:
	*I(p.Add(a, v(u(l1))+4)) = R
	ax = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(ax)
	ay = *I(p.Add(a, v(u(l1))+20))
	S = 1
	*I(p.Add(a, v(u(l1))+20)) = ay + S
	T = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	U = l + S
	V = *I(p.Add(a, v(u(l1))+8))
	if u(U) <= u(V) {
		Z = T
		aa = l
		ab = U
		goto j
	}
	W = V << 1
	X = l + 993
	if u(X) < u(W) {
		goto k
	}
	n = X
l:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, T, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	Z = o
	aa = Y
	ab = Y + 1
j:
	*I(p.Add(a, v(u(l1))+4)) = ab
	aA = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+aa)), 0, 1))) = b(aA)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	m.T0[aC].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if aE&192 == 64 {
		goto m
	}
	aF = *I(p.Add(a, u(d)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 20, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aI + -1
	ac = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	ad = q + 1
	ae = *I(p.Add(a, v(u(l1))+8))
	if u(ad) <= u(ae) {
		ai = ad
		aj = ac
		ak = q
		goto n
	}
	af = ae << 1
	ag = q + 993
	if u(ag) < u(af) {
		goto o
	}
	r = ag
p:
	*I(p.Add(a, v(u(l1))+8)) = r
	s = Fn9061(m, ac, r)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = s
	if s == 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l1))+4))
	ai = ah + 1
	aj = s
	ak = ah
n:
	*I(p.Add(a, v(u(l1))+4)) = ai
	aK = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+ak)), 0, 1))) = b(aK)
	return
b:
	Fn9185(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = z
	goto e
a:
	return
h:
	j = L
	goto i
k:
	n = W
	goto l
o:
	r = af
	goto p
}
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, e, H, K, f, t, w, x, y, z, A, C, D, L, N, O i
	var P, Q, R, S, T, U, b, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, g, h, k, l, n, o, q, r, ak, s i
	var c, d, E, F j
	G = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(G+376)), 0, 4)))
	if u(l0) < 3 {
		goto c
	}
	if l1 != 0 {
		s = 28
		goto a
	}
c:
	if l2 == 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H & 2147483647
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = K & -4
d:
	f = 0
	if l1 == f {
		s = f
		goto a
	}
	c = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 8)))
	t = base.I32_wrap_i64(j(v(c) >> 56))
	w = base.I32_wrap_i64(j(v(c) >> 48))
	x = base.I32_wrap_i64(j(v(c) >> 40))
	y = base.I32_wrap_i64(j(v(c) >> 32))
	z = base.I32_wrap_i64(j(v(c) >> 24))
	A = base.I32_wrap_i64(j(v(c) >> 16))
	C = base.I32_wrap_i64(j(v(c) >> 8))
	D = base.I32_wrap_i64(c)
	switch l0 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		g = t
		h = w
		k = x
		l = y
		n = z
		o = A
		q = C
		r = D
	}
b:
	d = 255
	E = 16
	F = 8
	*J(p.Add(a, v(u(e))+108)) = (base.I64_extend_i32_u(h)&d<<(uint(E)%64)|base.I64_extend_i32_u(g<<24)|base.I64_extend_i32_u(k)&d<<(uint(F)%64)|base.I64_extend_i32_u(l)&252)<<32 | (base.I64_extend_i32_u(n)&127<<24 | base.I64_extend_i32_u(o)&d<<(uint(E)%64) | base.I64_extend_i32_u(q)&d<<(uint(F)%64) | base.I64_extend_i32_u(r)&d)
	if l0 == 0 {
		s = f
		goto a
	}
	Fn9339(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	s = f
a:
	return s
g:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
	ad = i(*B(p.Add(a, v(u(l1))+6)))
	ae = i(*B(p.Add(a, v(u(l1))+5)))
	af = i(*B(p.Add(a, v(u(l1))+4)))
	ag = i(*B(p.Add(a, v(u(l1))+3)))
	ah = i(*B(p.Add(a, v(u(l1))+2)))
	ai = i(*B(p.Add(a, v(u(l1))+1)))
	aj = i(*B(p.Add(a, u(l1))))
	g = ac
	h = ad
	k = ae
	l = af
	n = ag
	o = ah
	q = ai
	r = aj
	goto b
f:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
	b = -1
	V = i(*B(p.Add(a, v(u(l1))+6)))
	W = i(*B(p.Add(a, v(u(l1))+5)))
	X = i(*B(p.Add(a, v(u(l1))+4)))
	Y = i(*B(p.Add(a, v(u(l1))+3)))
	Z = i(*B(p.Add(a, v(u(l1))+2)))
	aa = i(*B(p.Add(a, v(u(l1))+1)))
	ab = i(*B(p.Add(a, u(l1))))
	g = (U ^ b) & t
	h = (V ^ b) & w
	k = (W ^ b) & x
	l = (X ^ b) & y
	n = (Y ^ b) & z
	o = (Z ^ b) & A
	q = (aa ^ b) & C
	r = (ab ^ b) & D
	goto b
e:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
	N = i(*B(p.Add(a, v(u(l1))+6)))
	O = i(*B(p.Add(a, v(u(l1))+5)))
	P = i(*B(p.Add(a, v(u(l1))+4)))
	Q = i(*B(p.Add(a, v(u(l1))+3)))
	R = i(*B(p.Add(a, v(u(l1))+2)))
	S = i(*B(p.Add(a, v(u(l1))+1)))
	T = i(*B(p.Add(a, u(l1))))
	g = L | t
	h = N | w
	k = O | x
	l = P | y
	n = Q | z
	o = R | A
	q = S | C
	r = T | D
	goto b
h:
	return 0
}
func Fn9681(m *base.Module) {
	a := m.M
	var T, V, b, g, W, z, d, A, C, D, E, X, Y, Z, aa, F i
	var ab, ac, G, H, ad, K, ae, af, L, ag, N, ah, c, ai, aj, h i
	var O, ak, l, P, al, n, o, am, q, Q, e, R, r, S, s, an i
	var t, w, ao, x, y, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB i
	var f, aC, aD, aE, aF, aG j
	_, _, _, _, _, _ = af, ar, au, aw, ax, ay
	T = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	g = b + 28
	W = m.G0
	z = 48
	d = W - z
	m.G0 = d
	A = d + 16
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = f
	C = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = f
	D = d + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = f
	E = d + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = f
	aC = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aC
	aD = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = aD
	aE = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = aE
	aF = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = aF
	X = *I(p.Add(a, u(E)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4))) = X
	Fn9507(m)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 14762284, 4)))
	*I(p.Add(a, u(g))) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14762288, 4)))
	*I(p.Add(a, v(u(g))+4)) = Z
	Fn9508(m)
	a = m.M
	m.G0 = d + z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 12, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aa
	F = b + 28
	ab = *I(p.Add(a, v(u(b))+24))
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 14844572, 4)))
	G = ab + ac
	if u(G+-1073743872) < 3221225472 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4))) = 0
c:
	H = 17697072
	ad = i(*B(p.Add(a, base.MemoryEA(m, 17697072, 0, 1))))
	if ad&15 != 0 {
		goto d
	}
	K = 0
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(4), 4))), base.Ui32(K), base.Ui32(i(10))))
	if ae == K {
		goto e
	}
d:
	af = Fn9547(m, H, 0)
	a = m.M
e:
	L = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17703600, 4)))
	N = Fn61424(m, ag, L, 17696872, b+28, 4223, L)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if N == 0 {
		goto f
	}
	c = Fn9626(m, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = 0
	O = Fn64572(m, aj, 65536, h, h)
	a = m.M
	if O == h {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
g:
	ak = *I(p.Add(a, u(c)))
	l = 0
	P = Fn64572(m, ak, 2, l, l)
	a = m.M
	if P == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 10106
h:
	al = *I(p.Add(a, u(c)))
	n = 0
	o = Fn64572(m, al, 512, n, n)
	a = m.M
	if o == n {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 6
	*I(p.Add(a, u(o))) = 224781
i:
	am = *I(p.Add(a, u(c)))
	q = 0
	Q = Fn64572(m, am, 128, q, q)
	a = m.M
	if Q == q {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 3778
j:
	e = 26
k:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 1))))
	if R == 47 {
		goto b
	}
	if R == 92 {
		goto b
	}
	r = -1
	S = e + r
	if S != r {
		e = S
		goto k
	}
	s = r
l:
	an = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, an, 64, t, t)
	a = m.M
	if w == t {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 25 - s
	*I(p.Add(a, u(w))) = s + 517038
m:
	ao = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ao, 256, x, x)
	a = m.M
	if y == x {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 20
	*I(p.Add(a, u(y))) = 229938
n:
	ap = m.G4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = aq
	*I(p.Add(a, u(b))) = N
	ar = Fn9627(m, c, 10106, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto o
	}
	ay = Fn9629(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn16059(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9259(m, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = Fn9520(m, 17697100, 17697072, 0)
	a = m.M
	ax = Fn9550(m, 17697072)
	a = m.M
	m.G0 = b + 64
	return
a:
	return
b:
	s = e
	goto l
o:
	at = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = Fn9629(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
}
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, T, U, V, W, X, c, d, w, x, Y, Z, aa, ab, ac i
	var ad, y, ae, af, ag, ah, ai, e, f, z, A, aj, ak, al, am, an i
	var ao, g, ap, aq, ar, as, at, h, j, C, D, au, av, aw, ax, ay i
	var az, E, aA, aB, aC, aD, aE, k, l, F, G, aF, aG, aH, aI, aJ i
	var aK, H, aL, aM, aN, aO, aP, n, o, J, K, aQ, aR, aS, aT, aU i
	var aV, L, aW, aX, aY, aZ, a0, q, r, N, O, a1, a2, a3, a4, a5 i
	var a6, P, a7, a8, a9, ba, bb, s, t, Q, R, bc, bd, be, bf, bg i
	var bh, S i
	bi = m.G0
	b = bi - 80
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if (U|W)&255 == 0 {
		goto b
	}
	X = 1
	c = U
	d = W
	w = T + X
	x = V + X
x:
	Y = base.I32_extend8_s(c)
	Z = base.I32_extend8_s(d)
	if Z <= Y {
		goto y
	}
	aa = 1
	if d&255 != 95 {
		y = aa
		goto q
	}
	if c&255 == 45 {
		goto j
	}
	y = aa
q:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	ag = *I(p.Add(a, u(l1)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if (af|ah)&255 == 0 {
		goto c
	}
	ai = 1
	e = af
	f = ah
	z = ae + ai
	A = ag + ai
z:
	aj = base.I32_extend8_s(e)
	ak = base.I32_extend8_s(f)
	if ak <= aj {
		goto A
	}
	al = 1
	if f&255 != 95 {
		g = al
		goto r
	}
	if e&255 == 45 {
		goto k
	}
	g = al
r:
	if y != 0 {
		goto B
	}
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(72))
	base.MemoryCopy(m, l1, l2, i(72))
	base.MemoryCopy(m, l2, b+8, i(72))
	ap = *I(p.Add(a, u(l1)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	ar = *I(p.Add(a, u(l0)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if (aq|as)&255 == 0 {
		goto d
	}
	at = 1
	h = aq
	j = as
	C = ap + at
	D = ar + at
C:
	au = base.I32_extend8_s(h)
	av = base.I32_extend8_s(j)
	if av <= au {
		goto D
	}
	aw = 1
	if j&255 != 95 {
		E = aw
		goto s
	}
	if h&255 == 45 {
		goto l
	}
	E = aw
s:
	if E == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, l1, i(72))
	base.MemoryCopy(m, l1, b+8, i(72))
a:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	aN = *I(p.Add(a, u(l2)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if (aM|aO)&255 == 0 {
		goto e
	}
	aP = 1
	n = aM
	o = aO
	J = aL + aP
	K = aN + aP
E:
	aQ = base.I32_extend8_s(n)
	aR = base.I32_extend8_s(o)
	if aR <= aQ {
		goto F
	}
	aS = 1
	if o&255 != 95 {
		L = aS
		goto t
	}
	if n&255 == 45 {
		goto m
	}
	L = aS
t:
	if L == 0 {
		goto n
	}
	base.MemoryCopy(m, b+8, l2, i(72))
	base.MemoryCopy(m, l2, l3, i(72))
	base.MemoryCopy(m, l3, b+8, i(72))
	aW = *I(p.Add(a, u(l2)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	aY = *I(p.Add(a, u(l1)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	if (aX|aZ)&255 == 0 {
		goto f
	}
	a0 = 1
	q = aX
	r = aZ
	N = aW + a0
	O = aY + a0
G:
	a1 = base.I32_extend8_s(q)
	a2 = base.I32_extend8_s(r)
	if a2 <= a1 {
		goto H
	}
	a3 = 1
	if r&255 != 95 {
		P = a3
		goto u
	}
	if q&255 == 45 {
		goto o
	}
	P = a3
u:
	if P == 0 {
		goto n
	}
	base.MemoryCopy(m, b+8, l1, i(72))
	base.MemoryCopy(m, l1, l2, i(72))
	base.MemoryCopy(m, l2, b+8, i(72))
	a7 = *I(p.Add(a, u(l1)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	a9 = *I(p.Add(a, u(l0)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	if (a8|ba)&255 == 0 {
		goto g
	}
	bb = 1
	s = a8
	t = ba
	Q = a7 + bb
	R = a9 + bb
I:
	bc = base.I32_extend8_s(s)
	bd = base.I32_extend8_s(t)
	if bd <= bc {
		goto J
	}
	be = 1
	if t&255 != 95 {
		S = be
		goto v
	}
	if s&255 == 45 {
		goto h
	}
	S = be
v:
	if S == 0 {
		goto n
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, l1, i(72))
	base.MemoryCopy(m, l1, b+8, i(72))
n:
	m.G0 = b + 80
	return
b:
	y = 0
	goto q
j:
	ab = 1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if (ac|ad)&255 != 0 {
		c = ac
		d = ad
		w = w + ab
		x = x + ab
		goto x
	}
	goto b
y:
	if Y <= Z {
		goto j
	}
	if d&255 != 45 {
		goto b
	}
	if c&255 != 95 {
		goto b
	}
	goto j
c:
	g = 0
	goto r
k:
	am = 1
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if (an|ao)&255 != 0 {
		e = an
		f = ao
		z = z + am
		A = A + am
		goto z
	}
	goto c
A:
	if aj <= ak {
		goto k
	}
	if f&255 != 45 {
		goto c
	}
	if e&255 != 95 {
		goto c
	}
	goto k
B:
	if g == 0 {
		goto K
	}
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, l2, i(72))
	base.MemoryCopy(m, l2, b+8, i(72))
	goto a
d:
	E = 0
	goto s
l:
	ax = 1
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if (ay|az)&255 != 0 {
		h = ay
		j = az
		C = C + ax
		D = D + ax
		goto C
	}
	goto d
D:
	if au <= av {
		goto l
	}
	if j&255 != 45 {
		goto d
	}
	if h&255 != 95 {
		goto d
	}
	goto l
K:
	base.MemoryCopy(m, b+8, l0, i(72))
	base.MemoryCopy(m, l0, l1, i(72))
	base.MemoryCopy(m, l1, b+8, i(72))
	aA = *I(p.Add(a, u(l2)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	aC = *I(p.Add(a, u(l1)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if (aB|aD)&255 == 0 {
		goto i
	}
	aE = 1
	k = aB
	l = aD
	F = aA + aE
	G = aC + aE
L:
	aF = base.I32_extend8_s(k)
	aG = base.I32_extend8_s(l)
	if aG <= aF {
		goto M
	}
	aH = 1
	if l&255 != 95 {
		H = aH
		goto w
	}
	if k&255 == 45 {
		goto p
	}
	H = aH
w:
	if H == 0 {
		goto a
	}
	base.MemoryCopy(m, b+8, l1, i(72))
	base.MemoryCopy(m, l1, l2, i(72))
	base.MemoryCopy(m, l2, b+8, i(72))
	goto a
i:
	H = 0
	goto w
p:
	aI = 1
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if (aJ|aK)&255 != 0 {
		k = aJ
		l = aK
		F = F + aI
		G = G + aI
		goto L
	}
	goto i
M:
	if aF <= aG {
		goto p
	}
	if l&255 != 45 {
		goto i
	}
	if k&255 != 95 {
		goto i
	}
	goto p
e:
	L = 0
	goto t
m:
	aT = 1
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if (aU|aV)&255 != 0 {
		n = aU
		o = aV
		J = J + aT
		K = K + aT
		goto E
	}
	goto e
F:
	if aQ <= aR {
		goto m
	}
	if o&255 != 45 {
		goto e
	}
	if n&255 != 95 {
		goto e
	}
	goto m
f:
	P = 0
	goto u
o:
	a4 = 1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if (a5|a6)&255 != 0 {
		q = a5
		r = a6
		N = N + a4
		O = O + a4
		goto G
	}
	goto f
H:
	if a1 <= a2 {
		goto o
	}
	if r&255 != 45 {
		goto f
	}
	if q&255 != 95 {
		goto f
	}
	goto o
g:
	S = 0
	goto v
h:
	bf = 1
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if (bg|bh)&255 != 0 {
		s = bg
		t = bh
		Q = Q + bf
		R = R + bf
		goto I
	}
	goto g
J:
	if bc <= bd {
		goto h
	}
	if t&255 != 45 {
		goto g
	}
	if s&255 != 95 {
		goto g
	}
	goto h
	goto h
}
func Fn10975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, C, g, D, E, F, G, K, L, w, c, N, O, e i
	var o, P, x, q, Q, R, S, T, y, U, V, W, X, Y, r, Z i
	var aa, ab, ac, ad, ae, s, f, z, d, af, ag, t i
	var k, ah, l j
	_, _, _ = R, X, af
	n = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = C + n
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch D + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		w = n
	}
j:
	c = w
a:
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, v(u(l0))+156))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(N+O)), 0, 4)))
	if l3 != 1 {
		goto k
	}
	if 3 < u(c) {
		goto l
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = k
	t = 32
c:
	m.G0 = b + 64
	return t
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = L
	goto j
h:
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	c = G | K<<16
	goto a
g:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	c = F
	goto a
f:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	c = E
	goto a
m:
	if U == 0 {
		goto n
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = l
n:
	af = Fn46843(m, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	t = 32
	goto c
k:
	if e == 0 {
		s = n
		goto o
	}
	r = *I(p.Add(a, v(u(l0))+144))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	aa = base.I32_div_u_s(l2, Z)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i, i) i)(m, r, e, e+c, aa)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	s = ad
o:
	if u(s) < u(c) {
		goto p
	}
	f = c
q:
	if u(f) < u(l2) {
		goto r
	}
	d = l2
d:
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(d)
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, l1+2, e, d)
e:
	t = d + 2
	goto c
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = o
	*I(p.Add(a, v(u(b))+56)) = 0
	P = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1028, 4)))
	*I(p.Add(a, v(u(b))+8)) = q
	base.MemoryFill(m, b+12, i(0), i(40))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 184, 4)))
	*I(p.Add(a, v(u(b))+52)) = Q
	*I(p.Add(a, v(u(q))+184)) = b + 8
	*I(p.Add(a, v(u(b))+4)) = x
	if o != 0 {
		goto s
	}
	y = 0
t:
	U = Fn35223(m, y, e, c, 2, l1, b+60)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto m
	}
u:
	W = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn46843(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
b:
	return 0
s:
	R = Fn43026(m, b+4, o, b+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto u
	}
	T = *I(p.Add(a, v(u(b))+56))
	y = T
	goto t
r:
	z = l2 - f
	if z == 0 {
		d = f
		goto d
	}
	base.MemoryFill(m, l1+f+2, i(0), z)
	d = f
	goto d
p:
	f = s
	goto q
}
func Fn12434(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, H, c, K, o, L, N, e, O, q, P, r, Q, R, f, S i
	var T, s, U, V, t, W, X, Y, Z, aa, ab, w, ac, ad, g, h i
	var d, x, l, ae, y, af, z, A, ag, ah, ai, C, aj, ak, al, D i
	var am, an, E, ao, ap, F, aq i
	var ar, as, at, au, av, G j
	n = 0
	H = m.G0
	c = H - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(n)
	*I(p.Add(a, v(u(c))+88)) = n
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	e = m.T0[N].(func(*base.Module, i, i) i)(m, o, c+76)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	q = 0
	*B(p.Add(a, v(u(c))+72)) = b(q)
	*I(p.Add(a, v(u(c))+68)) = q
	*I(p.Add(a, v(u(c))+64)) = 15060140
	*J(p.Add(a, v(u(c))+56)) = 0
	P = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 144, 4)))
	f = m.T0[R].(func(*base.Module, i, i) i)(m, r, c+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	if f != 0 {
		goto g
	}
f:
	T = 1
	*B(p.Add(a, v(u(l0))+106)) = b(T)
	G = 0
h:
	an = i(*B(p.Add(a, v(u(c))+72)))
	if an != 1 {
		goto i
	}
	E = 0
	*I(p.Add(a, v(u(c))+68)) = E
	*B(p.Add(a, v(u(c))+72)) = b(E)
	ao = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, ao)
	a = m.M
i:
	ap = i(*B(p.Add(a, v(u(c))+92)))
	if ap != 1 {
		goto j
	}
	F = 0
	*I(p.Add(a, v(u(c))+88)) = F
	*B(p.Add(a, v(u(c))+92)) = b(F)
	aq = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, aq)
	a = m.M
j:
	m.G0 = c + 96
	return G
c:
	av = j(*B(p.Add(a, v(u(c))+55)))
	G = av
	goto h
b:
	ak = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if al != 1 {
		goto k
	}
	D = 0
	*I(p.Add(a, v(u(c))+88)) = D
	*B(p.Add(a, v(u(c))+92)) = b(D)
	am = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, am)
	a = m.M
k:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	return 0
a:
	ah = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if ai != 1 {
		goto l
	}
	C = 0
	*I(p.Add(a, v(u(c))+68)) = C
	*B(p.Add(a, v(u(c))+72)) = b(C)
	aj = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, aj)
	a = m.M
	*J(p.Add(a, v(u(c))+56)) = 0
l:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto b
g:
	s = Fn11009(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = Fn11009(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = V
	*I(p.Add(a, v(u(c))+44)) = s
	*I(p.Add(a, v(u(c))+36)) = t
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+40)) = X
	Y = 0
	*B(p.Add(a, v(u(c))+55)) = b(Y)
	ar = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+24)) = ar
	as = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+16)) = as
	Z = Fn15267(m, c+24, c+16, c+55)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	ab = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1756, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 52, 4)))
	g = 3946
	h = 0
	d = -40
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if g < l {
		goto d
	}
	if x+l <= g {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	y = 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+(g-l)<<(uint(y)%32)+h<<(uint(y)%32))), 0, 4)))
	A = af
n:
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, u(c))) = s
	Fn25222(m, w, 1, 3946, A, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
e:
	A = 433701
	goto n
d:
	z = d + 4
	if z != 0 {
		h = x + h
		d = z
		goto m
	}
	goto e
	goto e
}
func Fn13243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, P, g, Q, R, S, T, U, V, W, n, X, o, Y, Z i
	var aa, ab, ac, d, ad, t, ae, h, af, ag, w, k, q, x, ah, r i
	var ai, aj, ak, al, y, am, an, e, z, ao, ap, A, aq, C, l, ar i
	var D, as, at, au, E, av, F, aw, ax, ay, az, aA, f, G, aB, H i
	var aC, aD, aE, aF, s, aG, aH, aI, aJ, aK, K, L i
	var N, aL, aM j
	_, _ = as, az
	O = m.G0
	c = O - 32
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if g == 0 {
		goto d
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 103, 1))))
	if Q != 0 {
		goto d
	}
	R = *I(p.Add(a, u(g)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 44, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, g, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
d:
	V = Fn13245(m, l0, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
	n = l0 + 168
	X = *I(p.Add(a, v(u(l0))+160))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if Y != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = o
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ab != 1 {
		goto i
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4)))
	*I(p.Add(a, v(u(l0))+136)) = ad
i:
	t = *I(p.Add(a, v(u(l0))+160))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if ae != 0 {
		f = t
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+164))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	ag = *I(p.Add(a, v(u(h))+36))
	if af == ag {
		C = 0
		l = h
		goto e
	}
	w = 0
	k = w
	q = h
	x = w
j:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 364, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ah+k)), 0, 4)))
	if r == 0 {
		e = q
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, r, d, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+164))
	if ak == 0 {
		e = y
		goto f
	}
	am = 1
	*B(p.Add(a, v(u(l0))+176)) = b(am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 364, 4)))
	f = an + k
b:
	G = Fn9798(m, 164)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	H = 0
	aC = *I(p.Add(a, v(u(l0))+128))
	aD = *I(p.Add(a, v(u(l0))+132))
	aE = *I(p.Add(a, v(u(l0))+136))
	aF = *I(p.Add(a, v(u(l0))+140))
	s = Fn13049(m, G, aC, f, aD, aE, aF, H)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+160)) = n
	*I(p.Add(a, v(u(l0))+168)) = s
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 4)))
	*I(p.Add(a, v(u(s))+92)) = aH + 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 188, 4)))
	aL = m.T0[aJ].(func(*base.Module, i) j)(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+164))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 240, 8)))
	*J(p.Add(a, v(u(K))+240)) = aL | aM
	L = H
k:
	m.G0 = c + 32
	return L
c:
	L = 1
	goto k
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 364, 4)))
	D = C << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+D)), 0, 4))) = d
	as = Fn9897(m, l+32, c+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(c))+24))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 109, 1))) = b(E)
	av = *I(p.Add(a, v(u(l))+364))
	F = av + D
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if aw != E {
		f = F
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 4294967296
	N = 4294967668
	*J(p.Add(a, v(u(c))+16)) = N
	ax = *I(p.Add(a, u(d)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 300, 4)))
	*J(p.Add(a, v(u(c))+8)) = N
	az = m.T0[ay].(func(*base.Module, i, i, i, i) i)(m, d, c+8, 2, c+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = F
	goto b
g:
	aq = i(*B(p.Add(a, v(u(l0))+176)))
	if aq != 0 {
		f = t
		goto b
	}
	C = A
	l = e
	goto e
f:
	z = x + 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	ap = *I(p.Add(a, v(u(e))+36))
	A = ao - ap
	if u(z) < u(A) {
		k = k + 4
		q = e
		x = z
		goto j
	}
	goto g
	goto g
}
func Fn14685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, ak, g, c, E, F, G, al, am, K, L, an, N, ao, ap, aq i
	var d, O, ar, as, P, at, au, av, aw, ax, x, ay, l, az, aA, aB i
	var aC, Q, o, R, S, T, aD, s, aE, e, aF, W, aG, t, y, z i
	var X, Y, aH, aI, aJ, aK, q, Z, aL, aa, aM, aN, r, aO, aP, aQ i
	var ab, ac, aR, A, w, ad, ae, aS, aT, aU, C, aV, af, aW, n, aX i
	var D, ag, aY, aZ, ah, a0, a1, a2, a3 i
	var a4, ai, a5, aj j
	_, _, _ = aI, a1, a5
	f = 0
	ak = m.G0
	g = ak - 528
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	if l1 != 0 {
		goto o
	}
	E = f
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+E+16)), 0, 4)))
	if l1 == 0 {
		d = f
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+1180))
	if G == 0 {
		goto q
	}
	al = i(*B(p.Add(a, v(u(l0))+1784)))
	if al&1 != 0 {
		L = G
		goto r
	}
q:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if am != 1 {
		d = f
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+1184))
	if K == 0 {
		d = f
		goto b
	}
	L = K
r:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 14232, 1))))
	if an != 1 {
		d = f
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+1024))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if ao != 109 {
		d = f
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 932, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 4)))
	d = base.B2i32(aq == 3)
b:
	if F == 0 {
		goto s
	}
	O = 0
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6049, 1))))
	if ar != 0 {
		l = O
		goto c
	}
	as = i(*B(p.Add(a, v(u(l0))+v(k[5]))))
	if as != 0 {
		l = O
		goto c
	}
	P = 1
	at = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if at != P {
		goto e
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if au != 1 {
		goto t
	}
	av = 0
	aw = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711089, 1))))
	if aw&1 == av {
		goto e
	}
t:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if ax == 1 {
		goto e
	}
	x = i(*B(p.Add(a, v(u(l0))+v(k[6]))))
	if l1 != 0 {
		l = x
		goto c
	}
	if x&1 != 0 {
		goto g
	}
	l = x
c:
	if l&1 != 0 {
		goto h
	}
	az = Fn45885(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto h
	}
	Q = 0
u:
	o = F
	R = 0
v:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	s = m.T0[aD].(func(*base.Module, i, i, i) i)(m, T, l0, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if s == 0 {
		r = R
		goto w
	}
	e = g + 16
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aF)
	W = s + -120
	if 89 < u(W) {
		goto x
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(W<<2)), 11141184, 4)))
	t = e
	y = aG
	z = 511
y:
	if z == 0 {
		goto z
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(X)
	Y = 1
	if X != 0 {
		t = t + Y
		y = y + Y
		z = z + -1
		goto y
	}
i:
	aJ = i(*B(p.Add(a, u(e))))
	if aJ == 0 {
		goto A
	}
	aK = Fn9471(m, e, 276951)
	a = m.M
	if aK != 0 {
		goto j
	}
A:
	q = 0
B:
	Z = e + q
	if 511 == q {
		goto C
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aL)
	aa = q + 1
	if aa != 14 {
		q = aa
		goto B
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e
	*I(p.Add(a, u(g))) = s
	Fn52178(m, 1180, 0, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = 1
w:
	a4 = *J(p.Add(a, v(u(l0))+2040))
	ai = 1
	*J(p.Add(a, v(u(l0))+2040)) = a4 + ai
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	a5 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aO&63*1680, i(17712752), 8))), base.Ui64(ai)))
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 1))) = b(aP)
	*J(p.Add(a, u(o))) = 0
	if S != 0 {
		o = S
		R = r
		goto v
	}
	if d == 0 {
		goto D
	}
	Fn24168(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
D:
	ab = c + l1<<4
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 1))) = b(ac)
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 8))) = 0
	if Q == ac {
		goto f
	}
	if r == 0 {
		goto k
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	A = aR + 52
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if w == 0 {
		goto k
	}
	ad = w + 236
	ae = 1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 232, 4)))
	if aS != ae {
		A = ad
		goto l
	}
	aT = *I(p.Add(a, v(u(w))+220))
	if aT&-2 != 1296 {
		A = ad
		goto l
	}
	n = ae
d:
	if l1 == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if aX != 0 {
		goto F
	}
	*I(p.Add(a, v(u(c))+40)) = -1
F:
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = aj
	D = 0
	*I(p.Add(a, v(u(c))+308)) = D
	*J(p.Add(a, v(u(c))+296)) = aj
	*H(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 2))) = h(D)
	Fn22830(m, c+320)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))) = b(D)
	Fn52153(m, c+220)
	a = m.M
E:
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 263, 1))) = b(ag)
	if l2 == ag {
		goto m
	}
	aY = *I(p.Add(a, v(u(l0))+v(k[8])))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 264, 1))))
	if aZ != 1 {
		goto m
	}
	if n != 0 {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if a0 == 14814388 {
		goto n
	}
	a1 = Fn45129(m, ah, l0, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
n:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 1))) = b(a3)
m:
	m.G0 = g + 528
	return n
o:
	E = 16
	goto p
f:
	n = r
	goto d
G:
	af = 1
	Fn45884(m, l0, af)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = af
	goto d
s:
	C = 0
	if d == C {
		n = C
		goto d
	}
	Fn24168(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = C
	goto d
h:
	aB = Fn45883(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto G
	}
	Q = 1
	goto u
g:
	ay = i(*B(p.Add(a, v(u(l0))+1442)))
	l = base.B2i32(ay&24 == 0)
	goto c
e:
	if l1 != 0 {
		l = P
		goto c
	}
	goto g
a:
	return 0
x:
	aI = Fn9475(m, s, e, 512)
	a = m.M
	goto i
z:
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aH)
	goto i
C:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aM)
	goto j
k:
	Fn45884(m, l0, base.B2i32(r != 0))
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn15173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, d, au, av, g, aw, ax, ay, az, aA, c, aB, aC, aD, aE, aF i
	var aG, W, X, aH, q, aI, Y, aJ, r, e, aK, s, aL, Z, aM, aa i
	var D, E, F, ab, ac, ad, ae, af, G, ag, aN, aO, aP, H, h, t i
	var f, w, aQ, l, ah, ai, aR, n, aj, x, aS, K, ak, y, aT, L i
	var al, N, z, aU, A, aV, O, aW, aX, P, am, Q, aY, an, aZ, ao i
	var a0, a1, R, T, C, ap, U, a2, aq, a3, ar, as, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var o, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, V i
	var bA, bB, bC, bD, bE j
	_, _, _ = aI, aL, bl
	at = m.G0
	d = at - 80
	m.G0 = d
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = Fn9782(m, d+68, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = Fn15509(m, d+32, ax, ay, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	aC = Fn15171(m, 17823784, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto q
	}
	aE = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17821772, 4)))
	Fn15124(m, d+16, aF, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if W == X {
		o = aE
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	aI = base.B2i32(q < 0)
	if q < 0 {
		goto r
	}
	Y = g
s:
	aJ = *I(p.Add(a, v(u(g))+4))
	if q < 0 {
		goto t
	}
	r = q
u:
	e = W
v:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	aL = base.B2i32(s < 0)
	if s < 0 {
		goto w
	}
	Z = s
x:
	if Z != r {
		goto e
	}
	aM = *I(p.Add(a, v(u(e))+44))
	if s < 0 {
		goto y
	}
	aa = e + 44
z:
	D = 0
	if r == D {
		G = D
		goto f
	}
	E = aa
	F = Y
	ab = r
A:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ac != ad {
		goto B
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		E = E + ae
		F = F + ae
		ab = af
		goto A
	}
	G = D
f:
	if G != 0 {
		goto e
	}
	bA = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(d))+16)) = bA
	bB = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = bB
	ag = 1
	aN = Fn15177(m, l3, g, d+16, 0, ag)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		o = ag
		goto b
	}
	aP = 0
	H = d + 16
	h = *I(p.Add(a, k[9]))
	t = *I(p.Add(a, v(u(e))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	w = base.I32_popcnt(f)
	if 1 < u(w) {
		goto C
	}
	l = (f + -1) & t
g:
	ah = *I(p.Add(a, u(h)))
	ai = ah + l<<2
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	n = aR
D:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aj != e {
		n = aj
		goto D
	}
	if n == h+8 {
		goto E
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(w) {
		goto F
	}
	K = x & (f + -1)
h:
	if K == l {
		goto i
	}
E:
	ak = *I(p.Add(a, u(e)))
	if ak == 0 {
		goto G
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if 1 < u(w) {
		goto H
	}
	L = y & (f + -1)
j:
	if L == l {
		goto i
	}
G:
	*I(p.Add(a, u(ai))) = 0
i:
	al = 0
	N = *I(p.Add(a, u(e)))
	if N == al {
		O = al
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if 1 < u(w) {
		goto I
	}
	A = z & (f + -1)
l:
	if A == l {
		O = N
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+A<<2)), 0, 4))) = n
	aV = *I(p.Add(a, u(e)))
	O = aV
k:
	*I(p.Add(a, u(n))) = O
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 1))) = b(aW)
	*I(p.Add(a, v(u(H))+4)) = h
	*I(p.Add(a, u(H))) = e
	*I(p.Add(a, u(e))) = 0
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(h))+12)) = aX + -1
	P = d + 16
	am = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = am
	if Q == am {
		goto J
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 1))))
	if aY != 1 {
		goto K
	}
	Fn15499(m, Q+8)
	a = m.M
K:
	Fn9018(m, Q, 60)
	a = m.M
J:
	o = aP
b:
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bo {
		goto L
	}
	bp = *I(p.Add(a, v(u(c))+24))
	bq = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
L:
	br = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < br {
		goto M
	}
	bs = *I(p.Add(a, v(u(c))+12))
	bt = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
M:
	bu = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bu {
		goto N
	}
	bv = *I(p.Add(a, u(c)))
	bw = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
N:
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bx {
		V = o
		goto m
	}
	by = *I(p.Add(a, u(g)))
	bz = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
	V = o
m:
	m.G0 = d + 80
	return V
n:
	o = 0
	goto b
c:
	bk = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	if bk == 0 {
		goto O
	}
	m.ExcPending = 1
o:
	return 0
d:
	bg = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bh {
		goto P
	}
	bi = *I(p.Add(a, u(g)))
	bj = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto c
a:
	a6 = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < a7 {
		goto Q
	}
	a8 = *I(p.Add(a, v(u(c))+24))
	a9 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
Q:
	ba = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ba {
		goto R
	}
	bb = *I(p.Add(a, v(u(c))+12))
	bc = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
R:
	bd = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bd {
		goto S
	}
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto d
q:
	aZ = m.G1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+384)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 1756, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 52, 4)))
	R = 3929
	T = 0
	C = -40
T:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[3]))), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[4]))), 0, 4)))
	if R < U {
		goto p
	}
	if ap+U <= R {
		goto p
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	aq = 2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+(R-U)<<(uint(aq)%32)+T<<(uint(aq)%32))), 0, 4)))
	as = a3
U:
	a4 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = a4
	Fn25222(m, ao, 1, 3929, as, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto n
r:
	Y = aH
	goto s
t:
	r = aJ
	goto u
e:
	an = *I(p.Add(a, u(e)))
	if an != X {
		e = an
		goto v
	}
	goto n
w:
	Z = aK
	goto x
y:
	aa = aM
	goto z
B:
	G = ac - ad
	goto f
C:
	if u(t) < u(f) {
		l = t
		goto g
	}
	aQ = base.I32_rem_u_s(t, f)
	l = aQ
	goto g
F:
	if u(x) < u(f) {
		K = x
		goto h
	}
	aS = base.I32_rem_u_s(x, f)
	K = aS
	goto h
H:
	if u(y) < u(f) {
		L = y
		goto j
	}
	aT = base.I32_rem_u_s(y, f)
	L = aT
	goto j
I:
	if u(z) < u(f) {
		A = z
		goto l
	}
	aU = base.I32_rem_u_s(z, f)
	A = aU
	goto l
V:
	as = 433701
	goto U
p:
	ar = C + 4
	if ar != 0 {
		T = ap + T
		C = ar
		goto T
	}
	goto V
O:
	m.G0 = d
	bl = Fn9042(m, i(bE))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto o
	}
	Fn9043(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto o
	}
	V = 1
	goto m
}
func Fn16247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, d, s, t, w, an, x, y, z, ao, A, B, ap, o, C i
	var D, E, q, F, G, aq, H, K, ar, L, N, O, as, f, l, k i
	var at, P, Q, R, e, g, T, U, au, V, W, X, av, Y, Z, aa i
	var ab, c, aw, ax, ay, az, aA, aB, ac, aC, n, aD, h, ad, ae, af i
	var ag, ah, r, aE, ai, aF, aG i
	var aH, aj, aI, aJ, ak, aK, aL, al, aM j
	am = m.G0
	b = am - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto b
	}
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aH
	t = 8
	w = l1 + t
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 4))) = an
	aj = 0
	*J(p.Add(a, u(l1))) = aj
	x = 0
	*I(p.Add(a, u(w))) = x
	y = 20
	z = l1 + y
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 4))) = ao
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = aI
	*J(p.Add(a, v(u(l1))+12)) = aj
	*I(p.Add(a, u(z))) = x
	ai = d + 24
c:
	*I(p.Add(a, v(u(l0))+4)) = ai
	m.G0 = b + 32
	return
d:
	Fn9770(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn16249(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *I(p.Add(a, u(l0)))
	B = d - A
	ap = base.I32_div_s(B, i(24))
	o = ap + 1
	if 178956971 <= u(o) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	C = base.I32_div_s(s-A, i(24))
	D = C << 1
	if u(o) < u(D) {
		goto f
	}
	E = o
g:
	if u(C) < 89478485 {
		goto h
	}
	q = 178956970
i:
	if 178956971 <= u(q) {
		goto d
	}
	F = q * 24
	G = Fn9012(m, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = 8
	K = l1 + H
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = 0
	*I(p.Add(a, u(K))) = L
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ak = 0
	*J(p.Add(a, u(l1))) = ak
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, v(u(l1))+12)) = ak
	N = 20
	O = l1 + N
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = L
	f = G + B
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8))) = aK
	*I(p.Add(a, base.MemoryEA(m, v(u(f+H)), 0, 4))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(f+N)), 0, 4))) = as
	l = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	at = base.I32_div_s(l-k, i(-24))
	P = 24
	Q = f + at*P
	R = f + P
	if l == k {
		n = k
		goto j
	}
	e = k
	g = Q
k:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aL
	T = 8
	U = e + T
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 4))) = au
	al = 0
	*J(p.Add(a, u(e))) = al
	V = 0
	*I(p.Add(a, u(U))) = V
	W = 20
	X = e + W
	av = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 4))) = av
	Y = 12
	Z = e + Y
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Y)), 0, 8))) = aM
	*J(p.Add(a, u(Z))) = al
	*I(p.Add(a, u(X))) = V
	aa = 24
	ab = e + aa
	if ab != l {
		e = ab
		g = g + aa
		goto k
	}
	c = k
l:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aw {
		goto m
	}
	ax = *I(p.Add(a, v(u(c))+12))
	ay = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
m:
	az = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < az {
		goto n
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
n:
	ac = c + 24
	if ac != l {
		c = ac
		goto l
	}
	aC = *I(p.Add(a, u(l0)))
	n = aC
j:
	*I(p.Add(a, u(l0))) = Q
	*I(p.Add(a, v(u(l0))+4)) = R
	aD = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = G + F
	*I(p.Add(a, v(u(b))+16)) = n
	*I(p.Add(a, v(u(b))+20)) = n
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, v(u(b))+24)) = aD
	h = b + 12
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if ad == ae {
		goto o
	}
	af = ae
p:
	ag = af + -24
	*I(p.Add(a, v(u(h))+8)) = ag
	Fn16156(m, ag)
	a = m.M
	ah = *I(p.Add(a, v(u(h))+8))
	if ad != ah {
		af = ah
		goto p
	}
o:
	r = *I(p.Add(a, u(h)))
	if r == 0 {
		goto q
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn9018(m, r, aE-r)
	a = m.M
q:
	ai = R
	goto c
f:
	E = D
	goto g
h:
	q = E
	goto i
a:
	return
}
func Fn16382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, z, X, g, Y, A, C, l, n, Z, t, aa, D, o, q i
	var ab, w, ac, ad, d, E, ae, G, H, K, af, h, L, ag, k, r i
	var N, O, x, ah, P, s, Q, ai, y, aj, R, ak, S, T, U, al i
	var am i
	var an j
	var V, W f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	w = *I(p.Add(a, v(u(q))+4))
	if u(ab-w) < 16 {
		goto i
	}
	*I(p.Add(a, v(u(q))+4)) = w + 16
	d = w
j:
	if d == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	E = 0
	*I(p.Add(a, u(d))) = E
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = an
	V = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ae = *I(p.Add(a, v(u(l1))+20))
	W = base.F32_convert_i32_u(ae + 1)
	if c == E {
		goto l
	}
	if base.F32_lt(base.F32_mul(V, base.F32_convert_i32_u(c)), W) == 0 {
		k = c
		r = o
		goto b
	}
l:
	G = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	H = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(W, V)))
	if u(H) < u(G) {
		goto m
	}
	K = H
n:
	Fn16380(m, l1, K)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l1))+4))
	L = h + -1
	if h&L != 0 {
		goto o
	}
	k = h
	r = L & e
b:
	N = *I(p.Add(a, u(l1)))
	O = N + r<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if x != 0 {
		goto p
	}
	ah = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = ah
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(O))) = l1 + 12
	P = *I(p.Add(a, u(d)))
	if P == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = k + -1
	if k&Q != 0 {
		goto q
	}
	y = s & Q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+y<<2)), 0, 4))) = d
d:
	R = 1
	ak = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ak + R
	S = d
	T = R
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(T)
	*I(p.Add(a, u(l0))) = S
	return
k:
	U = Fn9036(m, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 9706628
	Fn9040(m, U, 9706744, 3542)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = base.I32_popcnt(c)
	if 1 < u(z) {
		goto s
	}
	g = (c + -1) & e
f:
	Y = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y+g<<2)), 0, 4)))
	if A == 0 {
		o = g
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		o = g
		goto a
	}
	l = C
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto u
	}
	if 1 < u(z) {
		goto v
	}
	t = n & (c + -1)
g:
	if t != g {
		o = g
		goto a
	}
w:
	D = *I(p.Add(a, u(l)))
	if D != 0 {
		l = D
		goto t
	}
	o = g
	goto a
s:
	if u(e) < u(c) {
		g = e
		goto f
	}
	X = base.I32_rem_u_s(e, c)
	g = X
	goto f
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if aa != e {
		goto w
	}
	S = l
	T = 0
	goto r
v:
	if u(n) < u(c) {
		t = n
		goto g
	}
	Z = base.I32_rem_u_s(n, c)
	t = Z
	goto g
i:
	ac = Fn52150(m, q, 16)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		d = ac
		goto j
	}
c:
	return
m:
	K = G
	goto n
o:
	if !(u(h) <= u(e)) {
		k = h
		r = e
		goto b
	}
	ag = base.I32_rem_u_s(e, h)
	k = h
	r = ag
	goto b
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(d))) = aj
	*I(p.Add(a, u(x))) = d
	goto d
q:
	if u(s) < u(k) {
		y = s
		goto e
	}
	ai = base.I32_rem_u_s(s, k)
	y = ai
	goto e
}
func Fn16632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, s, t, w, x, X, Y, Z, k, l, y, aa, g, ab, z, d i
	var ac, ad, ae, A, af, n, ag, ah, ai, aj, c, C, ak, al, am, an i
	var D, E, ao, h, F, ap, o, aq, ar, as, at, G, H, K, q, L i
	var N, e, au, av, O i
	var aw, ax, ay, az, aA, P, Q, R, r, T, U, f, V j
	_ = as
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if W == 0 {
		goto h
	}
	s = l0 + 488
	t = l0 + 12
	w = 1
	x = *I(p.Add(a, v(u(l0))+4))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 493, 1))))
	if X != w {
		goto i
	}
	Y = Fn16591(m, s, x, t, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		e = w
		goto b
	}
h:
	k = 0
	l = *I(p.Add(a, v(u(l0))+104))
	if l == k {
		e = k
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if y == 0 {
		e = k
		goto b
	}
	aa = *I(p.Add(a, u(l)))
	g = 0
j:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ax = *J(p.Add(a, v(u(l0))+56))
	if v(ax) <= v(aw) {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(g)>>7)&33554428)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ab+g&511<<3)), 4, 4)))
	if z == 0 {
		goto c
	}
	d = z
k:
	Fn18651(m, l0+136, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	A = Fn14820(m, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		goto l
	}
	ay = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = ay + 1
e:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	P = base.I64_extend_i32_u(H)
	if H < 0 {
		goto m
	}
	f = P & 255
f:
	if f == 0 {
		goto c
	}
	V = 1
	d = d + base.I32_wrap_i64(j(v(f)>>(uint(V)%64))^(0-f&V))
	goto k
n:
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = O
	*B(p.Add(a, v(u(c))+177)) = b(O)
	return 1
i:
	au = Fn16592(m, s, x, t, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return au
b:
	return e
a:
	return 0
d:
	e = 0
	goto b
c:
	N = g + 1
	if N != y {
		g = N
		goto j
	}
	goto d
l:
	n = 1
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn27328(m, ag, l1, A, n, n, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		e = n
		goto b
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 493, 1))))
	if aj != 1 {
		goto o
	}
	c = *I(p.Add(a, v(u(l1))+4))
	C = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 468, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, c, C, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto n
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = D
	*B(p.Add(a, v(u(c))+177)) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
o:
	az = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = az + 1
	E = *I(p.Add(a, v(u(l0))+20))
	if E == 0 {
		goto e
	}
	ao = *I(p.Add(a, v(u(l0))+16))
	h = ao + 44
	F = E * 56
p:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 1))))
	if ap != 1 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if aq != 1 {
		goto g
	}
	ar = *I(p.Add(a, v(u(o))+8))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	as = Fn27329(m, ar, aA)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	G = F + -56
	if G != 0 {
		h = h + 56
		F = G
		goto p
	}
	goto e
m:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	Q = base.I64_extend_i32_u(K)&255<<7 | P&127
	if -1 < K {
		f = Q
		goto f
	}
	q = d + 2
	R = Q
	r = 14
q:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	T = (base.I64_extend_i32_u(L)&255+-1)<<(uint(r)%64) + R
	if 0 <= L {
		f = T
		goto f
	}
	U = r + 7
	if U == 70 {
		goto c
	}
	q = q + 1
	R = T
	r = U
	goto q
}
func Fn16908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, C, D, E, F, G, H, K, L, l, d, n, N, o, e i
	var O, P, Q, R, S, T, U, h, q, V, W, X, Y, r, Z, aa i
	var s, ab, ac, ad, ae, t, af, ag, ah, ai, w, aj, ak, al, am, an i
	var x, ao, ap, aq, ar, as, y, at, au, av, aw, ax, ay, az, aA, aB i
	var z, aC, aD, aE, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, f, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, g i
	var aY, aZ, a0, a1 j
	_ = aT
	A = m.G0
	c = A - 16
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if C == 0 {
		goto d
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if D != 0 {
		goto d
	}
	E = Fn13831(m, l1, l0, l0+164)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	G = 1
	*B(p.Add(a, v(u(l0))+168)) = b(G)
d:
	H = Fn16660(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+128))
	if L == 0 {
		goto h
	}
	l = 0
	d = l
	n = l
i:
	N = *I(p.Add(a, v(u(l0))+116))
	o = N + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if O != 0 {
		h = e
		goto j
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	R = m.T0[Q].(func(*base.Module, i, i, i) i)(m, e, l1, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+116))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+d)), 0, 4)))
	h = U
j:
	q = 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 544, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, h, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		g = q
		goto c
	}
	r = n + 1
	Z = *I(p.Add(a, v(u(l0))+128))
	if u(r) < u(Z) {
		d = d + 4
		n = r
		goto i
	}
h:
	aa = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 188, 4)))
	aY = m.T0[ac].(func(*base.Module, i) j)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if aY&-2305843009213693953 == 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 188, 4)))
	aZ = m.T0[ag].(func(*base.Module, i) j)(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if aZ != 0 {
		goto f
	}
	ai = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 244, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto g
	}
	an = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 84, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 2 {
		goto f
	}
	as = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 132, 4)))
	a0 = m.T0[au].(func(*base.Module, i) j)(m, y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < a0 {
		goto g
	}
f:
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 664, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ay
	Fn52178(m, 1210, 0, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
a:
	return 0
e:
	*I(p.Add(a, v(u(l0))+112)) = 0
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 660, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 84, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = Fn13322(m, k, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = f
	if f == 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(l0))+116))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 664, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, f, aQ)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn16661(m, l0, l1, l2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		g = 1
		goto c
	}
	aX = 1
	*B(p.Add(a, v(u(l0))+103)) = b(aX)
	g = 0
	goto c
g:
	aB = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 132, 4)))
	a1 = m.T0[aD].(func(*base.Module, i) j)(m, z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = a1
	goto e
}
func Fn17593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, y, Q, R, l, z, S, T, U, e, V, A, W, X i
	var n, Y, d, Z, o, aa, C, ab, ac, q, ad, ae, D, af, ag, r i
	var ah, ai, E, aj, ak, s, al, am, F, an, ao, t, ap, f, h, g i
	var aq, G, ar, as, at, au, av, H, aw, ax, w, k, K, L, N, ay i
	var az, x i
	var aA, aB j
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = *I(p.Add(a, v(u(l1))+12))
	if 0 < P-y {
		l = y
		goto e
	}
	Fn17613(m, l1, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l1))+12))
	l = R
e:
	z = 1
	*I(p.Add(a, v(u(l1))+12)) = l + z
	S = 35
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(S)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if T == 0 {
		x = z
		goto d
	}
	U = *I(p.Add(a, v(u(l0))+12))
	e = U
f:
	V = *I(p.Add(a, v(u(l1))+16))
	A = *I(p.Add(a, v(u(l1))+12))
	if 0 < V-A {
		n = A
		goto g
	}
	Fn17613(m, l1, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(l1))+12))
	n = X
g:
	*I(p.Add(a, v(u(l1))+12)) = n + 1
	Y = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(Y)
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if aA == 0 {
		goto h
	}
	d = 0
i:
	Z = *I(p.Add(a, u(e)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+d)), 0, 1))))
	if o == 47 {
		goto j
	}
	if o != 126 {
		goto k
	}
	aa = *I(p.Add(a, v(u(l1))+16))
	C = *I(p.Add(a, v(u(l1))+12))
	if 0 < aa-C {
		q = C
		goto l
	}
	Fn17613(m, l1, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l1))+12))
	q = ac
l:
	*I(p.Add(a, v(u(l1))+12)) = q + 1
	ad = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ad)
	ae = *I(p.Add(a, v(u(l1))+16))
	D = *I(p.Add(a, v(u(l1))+12))
	if 0 < ae-D {
		r = D
		goto m
	}
	Fn17613(m, l1, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l1))+12))
	r = ag
m:
	*I(p.Add(a, v(u(l1))+12)) = r + 1
	ah = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ah)
	k = d
c:
	aB = *J(p.Add(a, v(u(e))+8))
	K = k + 1
	if v(base.I64_extend_i32_u(K)) < v(aB) {
		d = K
		goto i
	}
h:
	L = 24
	N = e + L
	ay = *I(p.Add(a, v(u(l0))+12))
	az = *I(p.Add(a, v(u(l0))+16))
	if N != ay+az*L {
		e = N
		goto f
	}
	x = 1
d:
	m.G0 = c + 16
	return x
a:
	return 0
n:
	x = 0
	goto d
k:
	f = base.I32_extend8_s(o)
	h = 0
	if u((f+-48)&255) < 10 {
		g = h
		goto b
	}
	if u((f&-33+-65)&255) < 26 {
		g = h
		goto b
	}
	if u(f+-45) < 2 {
		g = h
		goto b
	}
	if f == 95 {
		g = h
		goto b
	}
	if f == 126 {
		g = h
		goto b
	}
	g = 1
b:
	if g == 0 {
		goto o
	}
	aq = *I(p.Add(a, u(e)))
	G = aq + d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G
	*I(p.Add(a, v(u(c))+8)) = G
	*I(p.Add(a, v(u(c))+4)) = l1
	ar = Fn18135(m, c+8, c+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto n
	}
	at = *I(p.Add(a, v(u(c))+8))
	au = *I(p.Add(a, v(u(c))+12))
	k = d + at + (au ^ -1)
	goto c
j:
	ai = *I(p.Add(a, v(u(l1))+16))
	E = *I(p.Add(a, v(u(l1))+12))
	if 0 < ai-E {
		s = E
		goto p
	}
	Fn17613(m, l1, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l1))+12))
	s = ak
p:
	*I(p.Add(a, v(u(l1))+12)) = s + 1
	al = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(al)
	am = *I(p.Add(a, v(u(l1))+16))
	F = *I(p.Add(a, v(u(l1))+12))
	if 0 < am-F {
		t = F
		goto q
	}
	Fn17613(m, l1, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l1))+12))
	t = ao
q:
	*I(p.Add(a, v(u(l1))+12)) = t + 1
	ap = 49
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ap)
	k = d
	goto c
o:
	av = *I(p.Add(a, v(u(l1))+16))
	H = *I(p.Add(a, v(u(l1))+12))
	if 0 < av-H {
		w = H
		goto r
	}
	Fn17613(m, l1, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l1))+12))
	w = ax
r:
	*I(p.Add(a, v(u(l1))+12)) = w + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(f)
	k = d
	goto c
}
func Fn19625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, e, Y, Z, aa, z, A, ab, ac, f, ad, ae, af, l, C, r i
	var s, D, E, F, ag, G, ah, ai, aj, c, H, ak, K, n, L, al i
	var am, g, t, o, N, w, x, an, y, ao, ap, aq, O, ar, as, d i
	var at, h, au, P, Q, k i
	var q, av, R, S, T, V, aw, W j
	X = m.G0
	e = X - 32
	m.G0 = e
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	aa = *I(p.Add(a, v(u(l3))+24))
	z = Z - aa
	if z&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = Y
	A = 0
	Fn52178(m, 1582, A, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	k = A
a:
	m.G0 = e + 32
	return k
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn9693(m, 200, ac, 9685386)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if z != 2 {
		goto e
	}
	if f == 0 {
		k = f
		goto a
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = q
	ae = *I(p.Add(a, v(u(l3))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	C = ae + af<<(uint(l)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	s = 1
	D = r + s
	E = 6
	F = 67108860
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(D)>>(uint(E)%32))&F)), 0, 4)))
	G = 255
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+D&G<<(uint(l)%32))), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(r)>>(uint(E)%32))&F)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+r&G<<(uint(l)%32))), 0, 4)))
	c = Fn12992(m, f, e+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = q
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = l
	H = 0
	*I(p.Add(a, v(u(c))+112)) = H
	*I(p.Add(a, v(u(c))+124)) = aj
	*I(p.Add(a, v(u(c))+120)) = ah
	ak = 8
	*B(p.Add(a, v(u(c))+98)) = b(ak)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(H)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = q
	av = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	R = av * 21
	if base.I32_wrap_i64(j(v(R)>>32)) != 0 {
		goto f
	}
	K = base.I32_wrap_i64(R)
g:
	*I(p.Add(a, v(u(c))+80)) = K
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(n)
	*I(p.Add(a, v(u(c))+192)) = n
	L = 15060140
	*I(p.Add(a, v(u(c))+188)) = L
	S = 0
	*J(p.Add(a, v(u(c))+180)) = S
	*B(p.Add(a, v(u(c))+176)) = b(n)
	*I(p.Add(a, v(u(c))+172)) = n
	*I(p.Add(a, v(u(c))+168)) = L
	*J(p.Add(a, v(u(c))+160)) = S
	*I(p.Add(a, u(c))) = 9860396
	k = f
	goto a
b:
	return 0
e:
	if f == 0 {
		k = f
		goto a
	}
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = T
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	t = al + am<<(uint(g)%32)
	o = *I(p.Add(a, v(u(l3))+24))
	N = o + 1
	w = 6
	x = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(N)>>(uint(w)%32))&x)), 0, 4)))
	y = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+N&y<<(uint(g)%32))), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(o)>>(uint(w)%32))&x)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+o&y<<(uint(g)%32))), 0, 4)))
	O = o + g
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(O)>>(uint(w)%32))&x)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+O&y<<(uint(g)%32))), 0, 4)))
	d = Fn19406(m, f, e+16, ao, aq, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(h)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	au = 8
	*B(p.Add(a, v(u(d))+98)) = b(au)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 1))) = b(h)
	*I(p.Add(a, v(u(d))+192)) = h
	P = 15060140
	*I(p.Add(a, v(u(d))+188)) = P
	V = 0
	*J(p.Add(a, v(u(d))+180)) = V
	*B(p.Add(a, v(u(d))+176)) = b(h)
	*I(p.Add(a, v(u(d))+172)) = h
	*I(p.Add(a, v(u(d))+168)) = P
	*J(p.Add(a, v(u(d))+160)) = V
	*I(p.Add(a, u(d))) = 9860396
	aw = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	W = aw * 21
	if base.I32_wrap_i64(j(v(W)>>32)) != 0 {
		goto h
	}
	Q = base.I32_wrap_i64(W)
i:
	*I(p.Add(a, v(u(d))+80)) = Q
	k = f
	goto a
f:
	K = -1
	goto g
h:
	Q = -1
	goto i
}
func Fn20156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, D, q, E, F, e, G, H, J, K, L, N, r, O i
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, f, s, ab, ac i
	var ad, ae, af, ag, ah, ai, g, h, t, aj, ak, al, am, an, k, l i
	var w, ao, ap, aq, ar, as, at, au, av, aw, ax, x, ay, az, aA, n i
	var aB, aC, y, aD, o, aE, aF, aG, d i
	var z j
	A = m.G0
	c = A - 16
	m.G0 = c
	C = Fn20142(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	q = 1
	E = Fn12006(m, l0, l1, 2, 3, q, 15)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = q
		goto b
	}
	e = 1
	G = Fn12006(m, l0, l1, 3, 5, e, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = e
		goto b
	}
	J = Fn12007(m, l0, 5, 6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		d = e
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 296, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = Fn20143(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto h
	}
	W = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	Y = Fn20143(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
h:
	aa = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	switch s + -252 {
	case 0, 2:
		goto i
	case 1:
		goto d
	default:
	}
	if s != 15 {
		goto d
	}
i:
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 296, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 15060140 {
		goto e
	}
d:
	af = *I(p.Add(a, v(u(l0))+116))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	ah = Fn20143(m, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 98, 1))))
	switch t + -252 {
	case 0, 2:
		goto j
	case 1:
		k = g
		goto f
	default:
	}
	if t != 15 {
		k = g
		goto f
	}
j:
	aj = *I(p.Add(a, u(h)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 296, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 15060140 {
		goto e
	}
	an = *I(p.Add(a, v(u(l0))+116))
	k = an
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	switch w + -252 {
	case 0, 2:
		goto k
	case 1:
		goto c
	default:
	}
	if w != 15 {
		goto c
	}
k:
	ao = *I(p.Add(a, u(l)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 296, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 15060140 {
		goto c
	}
e:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 664, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aw
	*I(p.Add(a, v(u(c))+4)) = at
	*I(p.Add(a, u(c))) = as
	x = 0
	Fn52178(m, 3995, x, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(az)
	d = x
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	aA = *I(p.Add(a, v(u(l0))+44))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 88, 4)))
	if 2 <= u(n) {
		goto l
	}
	z = base.I64_extend_i32_u(n) << 24
m:
	aC = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aC)
	y = base.I32_wrap_i64(z)
	aD = base.I32_rem_u_s(y, n)
	o = y - aD
	*I(p.Add(a, v(u(l0))+80)) = o
	if 65535 < u(o) {
		goto n
	}
	aE = 15
	*B(p.Add(a, v(u(l0))+98)) = b(aE)
g:
	d = 0
	goto b
l:
	aB = 1
	*B(p.Add(a, v(u(l0))+105)) = b(aB)
	z = 16777216
	goto m
n:
	if !(16777215 < u(o)) {
		aF = 250
		*B(p.Add(a, v(u(l0))+98)) = b(aF)
		goto g
	}
	aG = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aG)
	goto g
}
func Fn20249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, U, V, W, x, X, Y, Z, aa, d, ab, n, e, o, y i
	var z, A, C, D, q, ac, f, g, ad, ae, af, E, ag, F, G, H i
	var ah, h, r, K, s, ai, aj, ak, al, am, L, N, an, ao, ap, aq i
	var O, ar, P, as, t, w, Q, R, at, au, S, av, k, aw, ax, l i
	var ay i
	var az, aA j
	_, _ = al, ao
	T = m.G0
	c = T - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 732, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, l0, c+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Z = 0
	*B(p.Add(a, v(u(c))+7)) = b(Z)
	aa = base.I32_div_s(Y-X, i(24))
	d = Fn13838(m, c+8, aa, c+7)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+160))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	y = *I(p.Add(a, v(u(c))+20))
	z = *I(p.Add(a, v(u(c))+24))
	if y == z {
		goto d
	}
	A = base.I32_div_s(o-e, i(24))
	C = 1
	if u(C) < u(A) {
		goto e
	}
	D = C
f:
	q = y
g:
	if o == e {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = e + 8
	g = 0
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	if ad != 2 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ae != af {
		goto b
	}
	E = ac + i(u(g)>>3)&536870908
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = i(j(ag) | j(i(1)<<(uint(g)%32)))
b:
	F = g + 1
	if D != F {
		f = f + 24
		g = F
		goto i
	}
h:
	G = q + 12
	if G != z {
		q = G
		goto g
	}
d:
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = H
	ah = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = ah
	if o == e {
		goto j
	}
	h = H
	r = 16
	K = n
	s = e
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+i(u(h)>>3)&536870908)), 0, 4)))
	if i(u(aj)>>(uint(h)%32))&1 == 0 {
		t = K
		w = s
		goto l
	}
	ak = *I(p.Add(a, v(u(l1))+4))
	if ak == 0 {
		goto m
	}
	al = Fn28767(m, l1, 1555618, 1, 15078284)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
m:
	L = s + r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-4)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ao = Fn28764(m, l1, N, an-N)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+160))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	t = P
	w = as
l:
	Q = 24
	R = h + 1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	au = base.I32_div_s(at-w, Q)
	if u(R) < u(au) {
		h = R
		r = r + Q
		K = t
		s = w
		goto k
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if S == 0 {
		goto n
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, S, av<<2)
	a = m.M
n:
	k = *I(p.Add(a, v(u(c))+20))
	if k == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+24)) = k
	aw = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, k, aw-k)
	a = m.M
o:
	m.G0 = c + 32
	return l1
a:
	ax = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if l == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Fn9018(m, l, ay-l)
	a = m.M
p:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	return 0
e:
	D = A
	goto f
c:
	aq = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if O == 0 {
		goto q
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, O, ar<<2)
	a = m.M
q:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn20344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, n, G, H, J, K, L, o, q, N, O, r, P, h i
	var e, s, Q, R, S, T, U, V, g, W, t, X, Y, j i
	var k, w, Z, x, aa, y, ab, z, ac, A, ad, C, ae, f, l d
	E = m.G0
	c = E - 64
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 128, 4)))
	k = m.T0[H].(func(*base.Module, i) d)(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 1 {
		goto e
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		j = 0
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+44))
	O = i(*B(p.Add(a, v(u(l0))+40)))
	if O != 1 {
		goto f
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	P = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, P)
	a = m.M
f:
	h = 0
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = N
	j = l0 + 24
c:
	m.G0 = c + 64
	return j
b:
	return 0
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = base.F64_abs(k)
	w = d(1.152921504606847e+18)
	Z = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(Z, w) == 0 {
		goto g
	}
	e = 1006130
	f = w
a:
	s = l0 + 180
	l = base.F64_div(k, f)
	if base.F64_ge(base.F64_abs(l), d(100000)) == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+40)) = e
	*D(p.Add(a, v(u(c))+32)) = l
	Q = Fn9424(m, s, 184173, c+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	g = Q
d:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if W != 1 {
		goto i
	}
	t = 0
	*I(p.Add(a, v(u(l0))+172)) = t
	*B(p.Add(a, v(u(l0))+176)) = b(t)
	X = *I(p.Add(a, v(u(l0))+160))
	Fn9058(m, X)
	a = m.M
i:
	*I(p.Add(a, v(u(l0))+172)) = g
	*I(p.Add(a, v(u(l0))+160)) = l0 + 180
	Y = 0
	*B(p.Add(a, v(u(l0))+176)) = b(Y)
	*I(p.Add(a, v(u(l0))+164)) = g
	*I(p.Add(a, v(u(l0))+168)) = 16043876
	j = l0 + 160
	goto c
j:
	*I(p.Add(a, v(u(c))+4)) = 143607
	*I(p.Add(a, u(c))) = base.I32_trunc_sat_f64_s(k)
	U = Fn9424(m, l0+180, 184370, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	g = U
	goto d
g:
	x = d(1.125899906842624e+15)
	aa = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(aa, x) != 0 {
		e = 1005362
		f = x
		goto a
	}
	y = d(1.099511627776e+12)
	ab = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ab, y) != 0 {
		e = 1005358
		f = y
		goto a
	}
	z = d(1.073741824e+09)
	ac = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ac, z) != 0 {
		e = 1006126
		f = z
		goto a
	}
	A = d(1.048576e+06)
	ad = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ad, A) != 0 {
		e = 1006118
		f = A
		goto a
	}
	C = d(1024)
	ae = *D(p.Add(a, v(u(c))+56))
	if base.F64_ge(ae, C) == 0 {
		goto j
	}
	e = 1006122
	f = C
	goto a
h:
	*I(p.Add(a, v(u(c))+24)) = e
	*D(p.Add(a, v(u(c))+16)) = l
	S = Fn9424(m, s, 182971, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	g = S
	goto d
}
func Fn20455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, e, d, ah, c, H, ai, g, aj, J, K, o, q, ak, x, s i
	var L, al, y, z, am, A, N, an, O, ao, P, ap, Q, R, r, aq i
	var ar, T, U, V, as, at, l, W, au, av, aw, ax, h, ay, k, t i
	var X, Y, C, n, az, Z, w, aa, aA, D, E, aB, G, ab, aC, ac i
	var ad i
	var ae, af f
	var aD j
	ag = m.G0
	e = ag - 16
	m.G0 = e
	d = Fn12247(m, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto j
	}
	r = 0
a:
	Fn20463(m, e+4, l1, d, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ae = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ar = *I(p.Add(a, v(u(l1))+12))
	af = base.F32_convert_i32_u(ar + 1)
	if c == 0 {
		goto k
	}
	if base.F32_lt(base.F32_mul(ae, base.F32_convert_i32_u(c)), af) == 0 {
		k = c
		t = r
		goto c
	}
k:
	T = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	U = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(af, ae)))
	if u(U) < u(T) {
		goto l
	}
	V = U
m:
	Fn15406(m, l1, V)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto n
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto o
	}
	k = h
	t = (h + -1) & d
c:
	X = *I(p.Add(a, u(l1)))
	Y = X + t<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if C != 0 {
		goto p
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	az = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = az
	*I(p.Add(a, v(u(l1))+8)) = n
	*I(p.Add(a, u(Y))) = l1 + 8
	Z = *I(p.Add(a, u(n)))
	if Z == 0 {
		G = n
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = k + -1
	if k&aa != 0 {
		goto q
	}
	D = w & aa
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(X+D<<2)), 0, 4))) = n
	G = n
d:
	ab = 1
	aC = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = aC + ab
	ac = ab
	ad = G
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ac)
	*I(p.Add(a, u(l0))) = ad
	m.G0 = e + 16
	return
b:
	return
j:
	H = base.I32_popcnt(c)
	if 1 < u(H) {
		goto s
	}
	g = (c + -1) & d
f:
	aj = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(aj+g<<2)), 0, 4)))
	if J == 0 {
		r = g
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if K == 0 {
		r = g
		goto a
	}
	o = K
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == d {
		goto u
	}
	if 1 < u(H) {
		goto v
	}
	x = q & (c + -1)
g:
	if x != g {
		r = g
		goto a
	}
w:
	R = *I(p.Add(a, u(o)))
	if R != 0 {
		o = R
		goto t
	}
	r = g
	goto a
s:
	if u(d) < u(c) {
		g = d
		goto f
	}
	ai = base.I32_rem_u_s(d, c)
	g = ai
	goto f
u:
	s = o + 8
	L = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if y < L {
		goto x
	}
	z = y
y:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if A < 0 {
		goto z
	}
	N = A
A:
	if z != N {
		Q = L
		goto B
	}
	an = *I(p.Add(a, u(s)))
	if y < 0 {
		goto C
	}
	O = s
D:
	ao = *I(p.Add(a, u(l2)))
	if A < 0 {
		goto E
	}
	P = l2
F:
	ap = Fn9463(m, O, P, z)
	a = m.M
	Q = base.B2i32(ap == 0)
B:
	if Q == 0 {
		goto w
	}
	ac = 0
	ad = o
	goto r
v:
	if u(q) < u(c) {
		x = q
		goto g
	}
	ak = base.I32_rem_u_s(q, c)
	x = ak
	goto g
x:
	z = al
	goto y
z:
	N = am
	goto A
C:
	O = an
	goto D
E:
	P = ao
	goto F
n:
	at = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	W = 0
	*I(p.Add(a, v(u(e))+4)) = W
	if l == W {
		goto h
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8)), 4, 1))))
	if au != 1 {
		goto G
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	if -1 < av {
		goto i
	}
	aw = *I(p.Add(a, v(u(l))+8))
	ax = *I(p.Add(a, v(u(l))+16))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
i:
	Fn9018(m, l, 20)
	a = m.M
h:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
l:
	V = T
	goto m
G:
	if l == 0 {
		goto h
	}
	goto i
o:
	if !(u(h) <= u(d)) {
		k = h
		t = d
		goto c
	}
	ay = base.I32_rem_u_s(d, h)
	k = h
	t = ay
	goto c
p:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = aB
	*I(p.Add(a, u(C))) = E
	G = E
	goto d
q:
	if u(w) < u(k) {
		D = w
		goto e
	}
	aA = base.I32_rem_u_s(w, k)
	D = aA
	goto e
}
func Fn20457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, s, c, d, e, t, w, x, f, k, y, l, z, A, C, D i
	var E, F, G, H, K, L, N, O, P, Q, R, g, n, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, q, ao, ap, aq, r i
	var ar, as, at, au j
	_, _, _, _, _, _, _ = A, L, O, T, aa, ae, am
	h = 0
	s = m.G0
	c = s - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	d = l0
	e = h
e:
	if u(e) < u(l1) {
		goto f
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	if w == t {
		goto g
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	x = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = f
	if f != 0 {
		l = f
		goto h
	}
	k = Fn27255(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+28)) = k
	l = k
h:
	z = 0
	*B(p.Add(a, v(u(c))+20)) = b(z)
	*I(p.Add(a, v(u(c))+16)) = 2
	*I(p.Add(a, v(u(c))+12)) = l
	A = Fn15792(m, c+12, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	ae = Fn20458(m, 17823804, c+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn20458(m, 17823784, c+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = i(*B(p.Add(a, v(u(c))+20)))
	if ai != 1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 9969724
	aj = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, aj+776, c+44)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto k
	}
j:
	am = Fn20456(m, c+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = ag
l:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < ao {
		goto m
	}
	ap = *I(p.Add(a, v(u(c))+32))
	aq = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
m:
	r = q ^ 1
n:
	m.G0 = c + 48
	return r
o:
	o = 1
	d = d + o
	e = e + o
	goto e
b:
	V = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < W {
		goto p
	}
	X = *I(p.Add(a, v(u(c))+32))
	Y = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, X, Y&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	Z = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto q
	}
	m.ExcPending = 1
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u(g+-97) < 26 {
		goto r
	}
	n = g
s:
	T = Fn7960(m, c+32, 1, base.I32_extend8_s(n))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto o
g:
	O = Fn20458(m, 17823804, c+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn20458(m, 17823784, c+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	q = Q
	goto l
c:
	K = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = Fn20456(m, c+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto b
i:
	D = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if E != 1 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 9969724
	F = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, F+776, c+44)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto u
	}
t:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto c
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n = g & 95
	goto s
q:
	m.G0 = c
	aa = Fn9042(m, i(au))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	r = 1
	goto n
a:
	return 0
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, D, E, w, k, d, q, x, F, G, H, r, K, f i
	var L, N, l, O, s, P, Q, R, e, y, S, z, n, T, U, V i
	var W, X, o, Y, t, Z, aa, ab, g, ac, ad, ae, af, ag, ah, ai i
	var aj, h i
	var ak j
	A = m.G0
	c = A - 32
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = Fn16390(m, C, 20000, c+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = 1
		goto b
	}
	w = 1
	k = *I(p.Add(a, v(u(l1))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1094, 1))) = b(w)
	q = *I(p.Add(a, v(u(d))+1084))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1108, 4)))
	if x == 0 {
		goto c
	}
	F = Fn23435(m, x, 441931, 8, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 441931
	Fn52178(m, 1453, 0, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 1
b:
	m.G0 = c + 32
	return h
a:
	return 0
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4260, 4)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = ak
	*I(p.Add(a, v(u(c))+16)) = r + 564
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 820, 4)))
	*I(p.Add(a, v(u(c))+20)) = K
	f = Fn28189(m, k, c+24, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		h = w
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 29, 1))))
	if N != 1 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
d:
	l = *I(p.Add(a, v(u(k))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	s = *I(p.Add(a, v(u(l))+4))
	if u(O-s) < 24 {
		goto e
	}
	*I(p.Add(a, v(u(l))+4)) = s + 24
	e = s
f:
	y = 1
	if e == 0 {
		h = y
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = f
	*I(p.Add(a, u(e))) = 10272984
	S = i(*B(p.Add(a, v(u(l0))+29)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(S)
	z = i(*B(p.Add(a, v(u(l0))+28)))
	*B(p.Add(a, v(u(e))+16)) = b(z)
	n = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(e))+12)) = n
	T = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(e))+8)) = T
	if n == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = n
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))) = b(U)
	V = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, v(u(f))+20)) = V
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 25, 1))) = b(z)
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	t = *I(p.Add(a, v(u(o))+4))
	if u(Y-t) < 8 {
		goto h
	}
	*I(p.Add(a, v(u(o))+4)) = t + 8
	g = t
i:
	if g != 0 {
		goto j
	}
	ac = *I(p.Add(a, v(u(d))+412))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 0
	h = y
	goto b
e:
	P = Fn52150(m, l, 24)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		e = P
		goto f
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = Fn52150(m, o, 8)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		g = Z
		goto i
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
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e
	*I(p.Add(a, v(u(d))+4)) = 138
	ad = *I(p.Add(a, v(u(d))+412))
	*I(p.Add(a, v(u(d))+412)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = g
	ae = *I(p.Add(a, v(u(d))+416))
	*I(p.Add(a, v(u(d))+416)) = ae + 1
	if q == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(q))+4)) = af | 64
k:
	ag = *I(p.Add(a, v(u(l1))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ai = Fn21342(m, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = ai
	goto b
}
func Fn22219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, g, r, J, K, e, L, c, N, s, O, t, P, w, Q, x i
	var R, y, S, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, f, A, h, ap, aq i
	var ar, C, D, as, at, au, E, av, aw, ax, ay, az, j, aA, aB, aC i
	var aD, aE, k, F, G, aF, aG, aH, aI, l, n, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if g != r {
		goto h
	}
	e = 0
i:
	L = i(*B(p.Add(a, v(u(l0))+74)))
	if L == 0 {
		goto j
	}
	return 131
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	e = J + K
	goto i
j:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if N != 1 {
		goto b
	}
	if l2 == 0 {
		goto k
	}
	s = 0
	*B(p.Add(a, v(u(l0))+108)) = b(s)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = i(u(O+31)>>3) & 536870908
	if t == s {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+112))
	base.MemoryFill(m, P, i(0), t)
b:
	T = *I(p.Add(a, v(u(l0))+20))
	if u(c) < u(T) {
		goto l
	}
	return 137
c:
	return o
d:
	*I(p.Add(a, v(u(l0))+84)) = l
	o = n
	goto c
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	aF = *I(p.Add(a, v(u(l0))+88))
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 132, 4)))
	m.T0[aH].(func(*base.Module, i, i, i))(m, l0, l1, F+aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = G
	l = G
	n = 0
	goto d
k:
	w = Fn22220(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		o = w
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+80))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	y = *I(p.Add(a, v(u(x))+16))
	if r-g == R-y {
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+84))
	if c != S {
		k = y
		goto e
	}
	goto b
a:
	return 0
l:
	U = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 300, 4)))
	if V == 0 {
		d = e
		goto m
	}
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	d = X
m:
	if l2 == 0 {
		goto n
	}
	Y = *I(p.Add(a, v(u(l0))+48))
	Z = *I(p.Add(a, v(u(l0))+52))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 96, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i, i) i)(m, l0, c, d, Y, Z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
f:
	if f == 0 {
		goto o
	}
	if f != 137 {
		o = f
		goto c
	}
	A = -1
	h = *I(p.Add(a, v(u(l0))+80))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if ap != aq {
		goto p
	}
	l = A
	n = 137
	goto d
n:
	ae = *I(p.Add(a, v(u(l0))+64))
	if ae != 6 {
		goto q
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 56, 4)))
	if d == ag {
		goto r
	}
	z = d
s:
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 112, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, l0, c, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto f
q:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 92, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i) i)(m, l0, c, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = an
	goto f
r:
	z = 0
	goto s
o:
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 300, 4)))
	if au == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(l0))+68))
	if E == 0 {
		goto g
	}
	base.MemoryCopy(m, e, d, E)
g:
	av = *I(p.Add(a, v(u(l0))+104))
	if av == 0 {
		goto t
	}
	*I(p.Add(a, v(u(l0))+24)) = c
	aw = *I(p.Add(a, v(u(l0))+88))
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 76, 4)))
	m.T0[ay].(func(*base.Module, i, i, i))(m, l0, e-aw+2, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
t:
	j = *I(p.Add(a, v(u(l0))+80))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	aB = *I(p.Add(a, v(u(j))+16))
	Fn22213(m, j, 0, (aA-aB)>>2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(l0))+80))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 4)))
	k = aE
	goto e
p:
	Fn22221(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+80))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if D != as {
		k = D
		goto e
	}
	l = A
	n = 137
	goto d
}
func Fn22255(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, f, g, w, x, y, z, A, C, D, E, F, G, H, d i
	var K, h, l, L, N, O, P, n, Q, R, T, U, o, V, W, X i
	var Y, Z, aa, ab, q, e, ac, ad, ae, af, r, ag, ah, ai, aj, s i
	var ak, al, am, an, ao, ap, aq, ar i
	var as, at j
	_, _ = x, K
	t = m.G0
	c = t - 4144
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4128, 8))) = 0
	base.MemoryFill(m, c+32, i(0), i(4096))
c:
	g = c + 32
	w = Fn9478(m, g)
	a = m.M
	x = Fn7953(m, c+4128, g, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+32)) = b(z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 332, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = Fn9382(m, c+32, 4095, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	Fn22253(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+v(k[11])))
	H = *I(p.Add(a, v(u(c))+v(k[12])))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4139, 1))))
	*I(p.Add(a, v(u(c))+28)) = 10267296
	*I(p.Add(a, v(u(c))+24)) = 13270
	*I(p.Add(a, v(u(c))+12)) = 9780912
	*I(p.Add(a, v(u(c))+8)) = 5069
	*I(p.Add(a, u(c))) = 5070
	K = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	h = c + 4128
e:
	if d < 0 {
		goto f
	}
	l = d
g:
	L = Fn28847(m, h, l, c+16, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = L
	if e == 0 {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
i:
	af = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if r == 0 {
		goto j
	}
	ag = *I(p.Add(a, u(c)))
	m.T0[r].(func(*base.Module, i))(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto k
	}
j:
	aj = *I(p.Add(a, v(u(c))+28))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if s == 0 {
		goto l
	}
	ak = *I(p.Add(a, v(u(c))+16))
	m.T0[s].(func(*base.Module, i))(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto m
	}
l:
	an = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = i(*S(p.Add(a, v(u(c))+v(k[13]))))
	if -1 < ap {
		goto n
	}
	aq = *I(p.Add(a, v(u(c))+v(k[11])))
	ar = *I(p.Add(a, v(u(c))+v(k[10])))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
n:
	m.G0 = c + 4144
	return base.B2i32(ao == 0)
a:
	Y = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4139, 1))))
	if -1 < Z {
		goto o
	}
	aa = *I(p.Add(a, v(u(c))+v(k[11])))
	ab = *I(p.Add(a, v(u(c))+v(k[10])))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
b:
	return 0
h:
	O = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if n == 0 {
		goto p
	}
	Q = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto q
	}
p:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if o == 0 {
		goto r
	}
	V = *I(p.Add(a, v(u(c))+16))
	m.T0[o].(func(*base.Module, i))(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
d:
	h = G
	goto e
f:
	l = H
	goto g
q:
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
s:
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
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
}
func Fn23256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, d, N, O, w, P, Q, R, x, y, S, z, T, U, V, A i
	var W, e, f, g, h, c, X, Y, Z, l, C, aa, n, o, ab, ac i
	var ad, D, ae, af, ag, ah, E, F, ai, aj, ak, q, al, r, am, G i
	var s, an, H, t, ao, ap, K, aq, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD j
	_, _, _, _ = T, U, aq, ar
	L = m.G0
	d = L - 32
	m.G0 = d
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 1))))
	if N&1 == 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if O != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if w != 0 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6940, 4)))
	*I(p.Add(a, v(u(l0))+v(k[14]))) = P + 1
a:
	m.G0 = d + 32
	return
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if Q == 0 {
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6940, 4)))
		*I(p.Add(a, v(u(l0))+v(k[14]))) = R + 1
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+v(k[15])))
	y = l0 + 3384
	S = *I(p.Add(a, v(u(l0))+v(k[15])))
	if y == S {
		goto h
	}
	z = l0 + 3240
	T = Fn9546(m, z)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[15]))) = y
	U = Fn9550(m, z)
	a = m.M
h:
	V = *I(p.Add(a, v(u(l0))+1024))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if A != 0 {
		goto i
	}
	e = 0
j:
	if l1 == 0 {
		goto b
	}
	if l1 == e {
		goto b
	}
	f = d + 24
	g = d + 16
	h = d + 8
	c = l1
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if X == 0 {
		goto l
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	if Y == 0 {
		goto d
	}
l:
	Z = *I(p.Add(a, v(u(c))+120))
	if Z != 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	C = 0
	*I(p.Add(a, v(u(c))+204)) = C
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+468)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aa
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+460)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c+452)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = au
	n = c + 444
	o = 1
	ab = Fn15133(m, l0, o, c, C, o, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	if ab != 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 452, 4)))
	D = ad & 1
	ae = *I(p.Add(a, v(u(c))+172))
	if ae == 0 {
		goto n
	}
	E = base.B2i32(D == 0)
o:
	F = 1
	ai = Fn15133(m, l0, 4194304, c, 0, F, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+204)) = l
	aB = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = aB
	aC = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+452)), 0, 8))) = aC
	aD = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+460)), 0, 8))) = aD
	ak = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+468)), 0, 4))) = ak
	if E != 0 {
		goto c
	}
	if ai != 0 {
		goto c
	}
d:
	q = *I(p.Add(a, v(u(c))+4))
	if q == 0 {
		goto b
	}
	if q != e {
		c = q
		goto k
	}
b:
	ap = *I(p.Add(a, v(u(l0))+v(k[15])))
	if x == ap {
		goto p
	}
	K = l0 + 3240
	aq = Fn9546(m, K)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[15]))) = x
	ar = Fn9550(m, K)
	a = m.M
p:
	goto a
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	e = W
	goto j
c:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[16]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 1))))
	if am != 0 {
		goto e
	}
	G = 1
	*B(p.Add(a, v(u(r))+8)) = b(G)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, v(u(s))+4)) = an + G
	H = *I(p.Add(a, u(s)))
	if H == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if t == 0 {
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(t))+4)) = ao + 1
e:
	goto b
n:
	*I(p.Add(a, v(u(c))+204)) = l
	ay = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = ay
	az = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+452)), 0, 8))) = az
	aA = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+460)), 0, 8))) = aA
	ah = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+468)), 0, 4))) = ah
	if D != 0 {
		goto d
	}
	goto c
m:
	af = *I(p.Add(a, v(u(c))+172))
	if af != 0 {
		E = 1
		goto o
	}
	*I(p.Add(a, v(u(c))+204)) = l
	av = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+452)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+460)), 0, 8))) = ax
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+468)), 0, 4))) = ag
	goto c
f:
	return
}
func Fn24358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, r, k, s, l, t, d, f, n, o i
	var w, q, e, g j
	c = Fn19406(m, l0, l1, l2, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	s = 8
	*B(p.Add(a, v(u(c))+98)) = b(s)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 2))) = h(k)
	w = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = w * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(q)
	}
	*I(p.Add(a, v(u(c))+80)) = l
	if l5 == 0 {
	} else {
		t = 1
		*B(p.Add(a, v(u(c))+160)) = b(t)
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 242, 1))) = b(d)
	*H(p.Add(a, v(u(c))+240)) = h(d)
	*B(p.Add(a, v(u(c))+236)) = b(d)
	*I(p.Add(a, v(u(c))+232)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+228)) = f
	e = 0
	*J(p.Add(a, v(u(c))+220)) = e
	*B(p.Add(a, v(u(c))+216)) = b(d)
	*I(p.Add(a, v(u(c))+212)) = d
	*I(p.Add(a, v(u(c))+208)) = f
	*J(p.Add(a, v(u(c))+200)) = e
	*B(p.Add(a, v(u(c))+196)) = b(d)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+188)) = f
	*J(p.Add(a, v(u(c))+180)) = e
	g = 12884901889
	*J(p.Add(a, v(u(c))+168)) = g
	*I(p.Add(a, v(u(c))+164)) = f
	*I(p.Add(a, u(c))) = 9743136
	*H(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = d
	n = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = n
	*J(p.Add(a, v(u(c))+308)) = g
	*J(p.Add(a, v(u(c))+316)) = e
	*J(p.Add(a, v(u(c))+336)) = e
	*J(p.Add(a, v(u(c))+356)) = e
	*B(p.Add(a, v(u(c))+352)) = b(d)
	*B(p.Add(a, v(u(c))+332)) = b(d)
	o = 1
	*B(p.Add(a, v(u(c))+296)) = b(o)
	*H(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+376)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 1))) = b(d)
	*B(p.Add(a, v(u(c))+452)) = b(d)
	*B(p.Add(a, v(u(c))+416)) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 8))) = e
	*J(p.Add(a, v(u(c))+456)) = e
	*J(p.Add(a, v(u(c))+436)) = e
	*J(p.Add(a, v(u(c))+428)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 484, 4))) = n
	*I(p.Add(a, v(u(c))+468)) = d
	*I(p.Add(a, v(u(c))+464)) = f
	*I(p.Add(a, v(u(c))+448)) = d
	*I(p.Add(a, v(u(c))+444)) = f
	*I(p.Add(a, v(u(c))+424)) = f
	*I(p.Add(a, v(u(c))+420)) = d
	return c
}
func Fn25242(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var ac, e, l, C, ad, ae, af, ag, D, E, F, G, r, n, ah, ai i
	var o, K, aj, ak, al, am, an, ao, L, N, s, O, ap, P, f, Q i
	var aq, ar, as, R, S, T, t, w, at, au, x, av, aw, ax, ay, az i
	var U, y, V, g, W, h, aA, aB, aC, X, aD, Y, aE, c i
	var aF, aG, q, z, Z, A, aa, ab, k j
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if base.F64_le(l1, d(1)) != 0 {
		c = 0
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	l = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 532, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, C, e+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		c = l
		goto a
	}
	aF = *J(p.Add(a, v(u(e))+8))
	if aF == 0 {
		c = l
		goto a
	}
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if aG == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = 0
f:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))) = b(Y)
	aE = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 220, 4))) = l0 + 72
	c = Y
a:
	m.G0 = e + 16
	return c
b:
	return 0
e:
	D = *I(p.Add(a, v(u(l0))+56))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 364, 4)))
	if F == 0 {
		P = E
		f = D
		goto g
	}
	G = *I(p.Add(a, v(u(l0))+48))
	r = G
	n = D
h:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 2))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+i(u(K)>>3))), 0, 1))))
	if i(u(aj)>>(uint(K&7)%32))&1 == 0 {
		s = n
		goto i
	}
	ak = *I(p.Add(a, v(u(o))+4))
	al = *I(p.Add(a, u(o)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 108, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	L = ak + an
	if u(n) < u(L) {
		goto j
	}
	N = n
k:
	s = N
i:
	O = r + 4
	if u(O) < u(G+F<<2) {
		r = O
		n = s
		goto h
	}
	ap = *I(p.Add(a, u(l0)))
	P = ap
	f = s
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 444, 4)))
	if Q == 64 {
		g = f
		goto c
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 18, 1))))
	if ar&1 == 0 {
		g = f
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	R = as + Q*112
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	if S == 0 {
		g = f
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 52, 4)))
	t = T
	w = f
l:
	at = *I(p.Add(a, v(u(l0))+48))
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 2))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(at+au<<2+-4)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aw = *I(p.Add(a, u(x)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 108, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, x)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	U = av + ay
	if u(w) < u(U) {
		goto m
	}
	y = w
n:
	V = t + 24
	if u(V) < u(T+S*24) {
		t = V
		w = y
		goto l
	}
	g = y
c:
	W = *I(p.Add(a, v(u(l0))+56))
	h = g - W
	if 131072 < u(h) {
		c = l
		goto a
	}
	q = base.I64_trunc_sat_f64_u(base.F64_ceil(l1))
	if g == W {
		k = q
		goto d
	}
	z = base.I64_trunc_sat_f64_u(base.F64_ceil(base.F64_div(d(4096), base.F64_convert_i32_u(h))))
	if v(q) < v(z) {
		k = q
		goto d
	}
	aA = base.I32_div_u_s(i(131072), h)
	Z = base.I64_extend_i32_u(aA)
	A = base.I64_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i64_u(q), d(0.10000000149011612))))
	if v(Z) < v(A) {
		goto o
	}
	aa = A
p:
	if v(A) < v(z) {
		goto q
	}
	ab = aa
r:
	k = ab
d:
	if v(k) < 2 {
		c = l
		goto a
	}
	aB = m.G1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+384)), 0, 4)))
	X = Fn13858(m, aC+4, h*base.I32_wrap_i64(k))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if X != 0 {
		goto s
	}
	c = 1
	goto a
j:
	N = L
	goto k
m:
	y = U
	goto n
o:
	aa = Z
	goto p
q:
	ab = z
	goto r
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = X
	*J(p.Add(a, v(u(l0))+88)) = 0
	*I(p.Add(a, v(u(l0))+80)) = h
	*J(p.Add(a, v(u(l0))+72)) = k
	goto f
}
func Fn25283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, e, g, A, k, C, E, F, c, G, f, K, L, s, l, N i
	var O, P, t, Q, R, S, T, U, V, W, X, Y, Z, aa i
	var n, o, w, q, ab, x, ac j
	var r, ad, ae, af, y, ag, ah, ai, aj d
	_ = Z
	z = m.G0
	e = z - 80
	m.G0 = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	k = *I(p.Add(a, v(u(g))+4))
	if u(A-k) < 136 {
		goto b
	}
	*I(p.Add(a, v(u(g))+4)) = k + 136
	c = k
c:
	if c != 0 {
		goto d
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	l = G & -3
e:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(N)
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	O = 29
	*B(p.Add(a, u(c))) = b(O)
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	t = 2
	Q = P&t | l
	*B(p.Add(a, v(u(c))+2)) = b(Q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*D(p.Add(a, v(u(c))+56)) = r
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*D(p.Add(a, v(u(c))+64)) = ad
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, v(u(c))+72)) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*D(p.Add(a, v(u(c))+80)) = af
	ab = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(c))+40)) = ab
	R = i(*B(p.Add(a, v(u(l1))+1)))
	*B(p.Add(a, v(u(c))+1)) = b(R)
	S = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+4)) = S
	T = i(*B(p.Add(a, v(u(l1))+2)))
	U = T&t | l
	*B(p.Add(a, v(u(c))+2)) = b(U)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 97, 1))))
	if W != 1 {
		goto f
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = x
	y = base.F64_mul(r, d(0.1))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = y
	*D(p.Add(a, v(u(e))+8)) = y
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = r
	*I(p.Add(a, v(u(e))+40)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = e + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4))) = e + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4))) = 0
	*I(p.Add(a, v(u(e))+72)) = 7831
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 300, 4)))
	ac = *J(p.Add(a, v(u(e))+72))
	*J(p.Add(a, u(e))) = ac
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, l2, e, 2, e+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ag = *D(p.Add(a, v(u(c))+64))
	ah = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(ag, ah)
	ai = *D(p.Add(a, v(u(c))+72))
	aj = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(c))+72)) = base.F64_add(ai, aj)
f:
	m.G0 = e + 80
	return c
b:
	C = Fn52150(m, g, 136)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = C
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
a:
	return 0
d:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = f
	n = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = n
	o = 0
	*J(p.Add(a, v(u(c))+80)) = o
	*J(p.Add(a, v(u(c))+72)) = n
	*J(p.Add(a, v(u(c))+64)) = n
	w = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = w
	*I(p.Add(a, v(u(c))+48)) = f
	*J(p.Add(a, v(u(c))+40)) = o
	q = 1
	*J(p.Add(a, v(u(c))+32)) = q
	*J(p.Add(a, v(u(c))+24)) = q
	*J(p.Add(a, v(u(c))+16)) = w
	*J(p.Add(a, v(u(c))+4)) = o
	K = 255
	*B(p.Add(a, v(u(c))+3)) = b(K)
	*I(p.Add(a, v(u(c))+104)) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(f)
	L = i(*B(p.Add(a, v(u(c))+2)))
	s = L & -4
	*B(p.Add(a, v(u(c))+2)) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = q
	l = s
	goto e
}
func Fn26295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aT, b, z, W, n, f, X, A, q, g, aU, aV, Y, aW, r, Z i
	var aa, o, aX, aY, ab, e, h, aZ, a0, k, ac, l, a1, a2, ad, a3 i
	var s, ae, a4, a5, a6, c, af, B, ag, ah, a7, a8, t, ai, aj, ak i
	var C, D, al, am, E, a9, an, ao, F, G, ba, H, K, ap, aq, bb i
	var bc, L, w, ar, x, bd, be, as, N, bf, bg, at, bh, au, bi, av i
	var O, aw, d, ax, P, ay, az, bj, bk, y, aA, aB, aC, Q, R, aD i
	var aE, S, bl, aF, aG, T, U, bm i
	var aH, bn, aI, bo, bp, aJ, bq, aK, aL, aM, V, aN, br, aO, bs, bt j
	var aP, bu, aQ, aR, aS, bv j
	aT = m.G0
	b = aT - 32
	m.G0 = b
	z = (l1 - l0) >> 2
	if 4 < u(z) {
		goto s
	}
	W = l0 + 4
	if u(l1) <= u(W) {
		goto f
	}
	n = W
t:
	if u(n) <= u(l0) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	A = n
u:
	q = A + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	if aU != l2 {
		goto v
	}
	if X == l2 {
		goto g
	}
b:
	aa = n + 4
	if u(aa) < u(l1) {
		n = aa
		goto t
	}
f:
	m.G0 = b + 32
	return
s:
	o = l0 + z<<1&-4
	Fn26295(m, l0, o, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	Fn26295(m, o, l1, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = V
	ab = z
	e = o
	h = l0
w:
	if h != o {
		goto x
	}
	Fn26305(m, b+8, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = e + 4
	K = o
h:
	ap = ab + -1
	if ap != 0 {
		ab = ap
		e = H
		h = K
		goto w
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if aq == 0 {
		goto y
	}
	bb = *I(p.Add(a, v(u(b))+24))
	bc = *I(p.Add(a, v(u(b))+12))
	L = l0
	w = bc
	ar = aq
	x = bb
z:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(x)>>8)&16777212)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+x&1023<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = be
	as = ar + -1
	*I(p.Add(a, v(u(b))+28)) = as
	N = x + 1
	*I(p.Add(a, v(u(b))+24)) = N
	if u(N) < 2048 {
		av = w
		O = as
		aw = N
		goto A
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9018(m, bf, 4096)
	a = m.M
	bg = *I(p.Add(a, v(u(b))+12))
	at = bg + 4
	*I(p.Add(a, v(u(b))+12)) = at
	bh = *I(p.Add(a, v(u(b))+24))
	au = bh + -1024
	*I(p.Add(a, v(u(b))+24)) = au
	bi = *I(p.Add(a, v(u(b))+28))
	av = at
	O = bi
	aw = au
A:
	if O != 0 {
		L = L + 4
		w = av
		ar = O
		x = aw
		goto z
	}
y:
	d = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	ax = *I(p.Add(a, v(u(d))+8))
	P = *I(p.Add(a, v(u(d))+4))
	ay = (ax - P) >> 2
	if u(ay) < 3 {
		Q = ax
		R = P
		aD = ay
		goto B
	}
	az = P
C:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	Fn9018(m, bj, 4096)
	a = m.M
	bk = *I(p.Add(a, v(u(d))+4))
	y = bk + 4
	*I(p.Add(a, v(u(d))+4)) = y
	aA = *I(p.Add(a, v(u(d))+8))
	aB = 2
	aC = (aA - y) >> (uint(aB) % 32)
	if u(aB) < u(aC) {
		az = y
		goto C
	}
	Q = aA
	R = y
	aD = aC
B:
	switch aD + -1 {
	case 0:
		aE = 512
		goto i
	case 1:
		goto D
	default:
	}
E:
	if R == Q {
		goto j
	}
	S = R
F:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Fn9018(m, bl, 4096)
	a = m.M
	aF = S + 4
	if aF != Q {
		S = aF
		goto F
	}
	aG = *I(p.Add(a, v(u(d))+4))
	T = *I(p.Add(a, v(u(d))+8))
	if aG == T {
		goto j
	}
	*I(p.Add(a, v(u(d))+8)) = T + (aG-T+3)&-4
j:
	U = *I(p.Add(a, u(d)))
	if U == 0 {
		goto G
	}
	bm = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, U, bm-U)
	a = m.M
G:
	goto f
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = g
	*I(p.Add(a, u(q))) = f
	if u(l0) < u(q) {
		A = q
		goto u
	}
	goto b
g:
	aV = *I(p.Add(a, v(u(f))+4))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 48, 8)))
	bn = *J(p.Add(a, v(u(g))+88))
	if aH&bn != 0 {
		goto l
	}
	Y = 1
	aW = *I(p.Add(a, v(u(g))+4))
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 48, 8)))
	bo = *J(p.Add(a, v(u(f))+88))
	if aI&bo != 0 {
		r = Y
		goto d
	}
	bp = *J(p.Add(a, v(u(f))+96))
	aJ = bp & aI
	bq = *J(p.Add(a, v(u(g))+96))
	aK = bq & aH
	if aK == 0 {
		goto H
	}
	if aJ == 0 {
		goto l
	}
H:
	if aK != 0 {
		goto I
	}
	if aJ != 0 {
		r = Y
		goto d
	}
I:
	aL = *J(p.Add(a, v(u(g))+72))
	aM = *J(p.Add(a, v(u(f))+72))
	if v(aM) < v(aL) {
		r = 0
		goto d
	}
	r = base.B2i32(u(g) < u(f)) | base.B2i32(v(aL) < v(aM))
d:
	Z = r
J:
	if Z != 0 {
		goto b
	}
	goto k
v:
	if X == l2 {
		goto k
	}
	goto g
l:
	Z = 0
	goto J
c:
	return
m:
	H = e
	K = h + 4
	goto h
K:
	H = e + 4
	K = h
	goto h
a:
	a6 = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	af = *I(p.Add(a, v(u(c))+8))
	B = *I(p.Add(a, v(u(c))+4))
	ag = (af - B) >> 2
	if u(ag) < 3 {
		C = af
		D = B
		al = ag
		goto L
	}
	ah = B
M:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	Fn9018(m, a7, 4096)
	a = m.M
	a8 = *I(p.Add(a, v(u(c))+4))
	t = a8 + 4
	*I(p.Add(a, v(u(c))+4)) = t
	ai = *I(p.Add(a, v(u(c))+8))
	aj = 2
	ak = (ai - t) >> (uint(aj) % 32)
	if u(aj) < u(ak) {
		ah = t
		goto M
	}
	C = ai
	D = t
	al = ak
L:
	switch al + -1 {
	case 0:
		am = 512
		goto n
	case 1:
		goto N
	default:
	}
O:
	if D == C {
		goto o
	}
	E = D
P:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9018(m, a9, 4096)
	a = m.M
	an = E + 4
	if an != C {
		E = an
		goto P
	}
	ao = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, v(u(c))+8))
	if ao == F {
		goto o
	}
	*I(p.Add(a, v(u(c))+8)) = F + (ao-F+3)&-4
o:
	G = *I(p.Add(a, u(c)))
	if G == 0 {
		goto Q
	}
	ba = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, G, ba-G)
	a = m.M
Q:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto c
x:
	if e != l1 {
		goto R
	}
	Fn26305(m, b+8, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto m
R:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	if a1 != l2 {
		goto S
	}
	if ac == l2 {
		goto p
	}
T:
	Fn26305(m, b+8, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto m
q:
	Fn26305(m, b+8, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto K
p:
	a2 = *I(p.Add(a, v(u(k))+4))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 48, 8)))
	br = *J(p.Add(a, v(u(l))+88))
	if aN&br != 0 {
		goto r
	}
	ad = 1
	a3 = *I(p.Add(a, v(u(l))+4))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 48, 8)))
	bs = *J(p.Add(a, v(u(k))+88))
	if aO&bs != 0 {
		s = ad
		goto e
	}
	bt = *J(p.Add(a, v(u(k))+96))
	aP = bt & aO
	bu = *J(p.Add(a, v(u(l))+96))
	aQ = bu & aN
	if aQ == 0 {
		goto U
	}
	if aP == 0 {
		goto r
	}
U:
	if aQ != 0 {
		goto V
	}
	if aP != 0 {
		s = ad
		goto e
	}
V:
	aR = *J(p.Add(a, v(u(l))+72))
	aS = *J(p.Add(a, v(u(k))+72))
	if v(aS) < v(aR) {
		s = 0
		goto e
	}
	s = base.B2i32(u(l) < u(k)) | base.B2i32(v(aR) < v(aS))
e:
	ae = s
W:
	if ae == 0 {
		goto q
	}
	goto T
S:
	if ac == l2 {
		goto q
	}
	goto p
r:
	ae = 0
	goto W
n:
	*I(p.Add(a, v(u(c))+16)) = am
	goto O
N:
	am = 1024
	goto n
i:
	*I(p.Add(a, v(u(d))+16)) = aE
	goto E
D:
	aE = 1024
	goto i
}
func Fn26469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, r, c, f, g, s, h, k, t, w, x, y, l, n, z, o i
	var d, q, A, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj j
	_, _ = t, x
	e = 0
	r = m.G0
	c = r - 48
	m.G0 = c
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 612, 8)))
	f = 18399584
	*I(p.Add(a, v(u(l0))+616)) = f
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 8)))
	*I(p.Add(a, v(u(l0))+620)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	*I(p.Add(a, v(u(l0))+624)) = g
	*I(p.Add(a, v(u(l0))+612)) = e
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 632, 8)))
	*I(p.Add(a, v(u(l0))+636)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = ac
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(s)
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 644, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = ad
	h = 612
	k = l1 + h
	t = Fn15824(m, l0+h, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn15824(m, k, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+8))
	if l == 0 {
		goto b
	}
	n = 0
	*I(p.Add(a, v(u(c))+8)) = n
	z = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+20)) = z
	*I(p.Add(a, v(u(c))+32)) = n
	o = 18399584
	*I(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, v(u(c))+12)) = o
	d = l
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	if q != 0 {
		d = q
		goto c
	}
b:
	A = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = C
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = E
	F = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = G
	H = *I(p.Add(a, v(u(l0))+560))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 560, 4)))
	*I(p.Add(a, v(u(l0))+560)) = K
	*I(p.Add(a, v(u(l1))+12)) = A
	*I(p.Add(a, v(u(l1))+8)) = D
	*I(p.Add(a, v(u(l1))+20)) = F
	*I(p.Add(a, v(u(l1))+560)) = H
	ae = *J(p.Add(a, v(u(l0))+564))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 564, 8)))
	*J(p.Add(a, v(u(l0))+564)) = af
	*J(p.Add(a, v(u(l1))+564)) = ae
	L = *I(p.Add(a, v(u(l0))+24))
	N = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+24)) = N
	O = *I(p.Add(a, v(u(l0))+12))
	P = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = P
	Q = *I(p.Add(a, v(u(l0))+36))
	R = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l0))+36)) = R
	*I(p.Add(a, v(u(l1))+24)) = L
	*I(p.Add(a, v(u(l1))+12)) = O
	*I(p.Add(a, v(u(l1))+36)) = Q
	ag = *J(p.Add(a, v(u(l0))+596))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 596, 8)))
	*J(p.Add(a, v(u(l0))+596)) = ah
	*J(p.Add(a, v(u(l1))+596)) = ag
	ai = *J(p.Add(a, v(u(l0))+604))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 604, 8)))
	*J(p.Add(a, v(u(l0))+604)) = aj
	*J(p.Add(a, v(u(l1))+604)) = ai
	S = *I(p.Add(a, v(u(l0))+584))
	T = *I(p.Add(a, v(u(l1))+584))
	*I(p.Add(a, v(u(l0))+584)) = T
	*I(p.Add(a, v(u(l1))+584)) = S
	U = *I(p.Add(a, v(u(l0))+580))
	V = *I(p.Add(a, v(u(l1))+580))
	*I(p.Add(a, v(u(l0))+580)) = V
	*I(p.Add(a, v(u(l1))+580)) = U
	W = *I(p.Add(a, v(u(l0))+28))
	X = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+28)) = X
	Y = *I(p.Add(a, v(u(l0))+588))
	Z = *I(p.Add(a, v(u(l1))+588))
	*I(p.Add(a, v(u(l0))+588)) = Z
	*I(p.Add(a, v(u(l1))+28)) = W
	*I(p.Add(a, v(u(l1))+588)) = Y
	m.G0 = c + 48
	return
a:
	return
}
func Fn26489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, az, N, w, l, x, O, P, y, Q, R, S, z, A, T, aA i
	var U, aB, V, aC, W, X, Y, Z, aa, ab, e, c, ac, aD, g, aE i
	var ad, ae, n, o, aF, C, af, aG, D, E, G, ag, ah, ai, aj, ak i
	var J, al, q, d, aH, am, aI, aJ, an, ao, ap, aK, aL, h, aM, k i
	var s, aq, ar, K, aN, as, t, at, aO, L, aP, au, aQ, av, aw i
	var ax, ay f
	var aR j
	r = 0
	az = m.G0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = N + 654
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 648, 2))))
	x = l & -4
	if x == r {
		z = r
		goto l
	}
	O = r
	P = x
	y = w
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = base.I32_rotl((i(u(Q*-862048943)>>17)|Q*380141568)*461845907^O, i(13))*5 + -430675100
	S = P + -4
	if S != 0 {
		O = R
		P = S
		y = y + 4
		goto m
	}
	z = R
l:
	A = w + x
	T = 0
	switch l & 3 {
	default:
		X = z
	case 1:
		V = T
		goto c
	case 2:
		U = T
		goto d
	case 3:
		goto n
	}
o:
	Y = X ^ l
	Z = 16
	aa = (i(u(Y)>>(uint(Z)%32)) ^ Y) * -2048144789
	ab = (i(u(aa)>>13) ^ aa) * -1028477387
	e = i(u(ab)>>(uint(Z)%32)) ^ ab
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	q = r
a:
	d = Fn23952(m, l1+16, 1, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	am = 0
	*I(p.Add(a, u(d))) = am
	aI = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = aI
	ax = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aJ = *I(p.Add(a, v(u(l1))+20))
	ay = base.F32_convert_i32_u(aJ + 1)
	if c == am {
		goto q
	}
	if base.F32_lt(base.F32_mul(ax, base.F32_convert_i32_u(c)), ay) == 0 {
		k = c
		s = q
		goto b
	}
q:
	an = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ao = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ay, ax)))
	if u(ao) < u(an) {
		goto r
	}
	ap = ao
s:
	Fn26493(m, l1, ap)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto t
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto u
	}
	k = h
	s = (h + -1) & e
b:
	aq = *I(p.Add(a, u(l1)))
	ar = aq + s<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if K != 0 {
		goto v
	}
	aN = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = aN
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(ar))) = l1 + 12
	as = *I(p.Add(a, u(d)))
	if as == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	at = k + -1
	if k&at != 0 {
		goto w
	}
	L = t & at
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+L<<2)), 0, 4))) = d
f:
	au = 1
	aQ = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aQ + au
	av = d
	aw = au
x:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aw)
	*I(p.Add(a, u(l0))) = av
	return
c:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	W = V ^ aC
	X = (i(u(W*-862048943)>>17)|W*380141568)*461845907 ^ z
	goto o
d:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	V = aB<<8 | U
	goto c
n:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	U = aA << 16
	goto d
p:
	ac = base.I32_popcnt(c)
	if 1 < u(ac) {
		goto y
	}
	g = (c + -1) & e
h:
	aE = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aE+g<<2)), 0, 4)))
	if ad == 0 {
		q = g
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ae == 0 {
		q = g
		goto a
	}
	n = ae
z:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto A
	}
	if 1 < u(ac) {
		goto B
	}
	C = o & (c + -1)
i:
	if C != g {
		q = g
		goto a
	}
j:
	al = *I(p.Add(a, u(n)))
	if al != 0 {
		n = al
		goto z
	}
	q = g
	goto a
y:
	if u(e) < u(c) {
		g = e
		goto h
	}
	aD = base.I32_rem_u_s(e, c)
	g = aD
	goto h
A:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 648, 2))))
	if aG != l {
		goto j
	}
	D = 0
	if l == D {
		J = D
		goto k
	}
	E = af + 654
	G = w
	ag = l
C:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ah != ai {
		goto D
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		E = E + aj
		G = G + aj
		ag = ak
		goto C
	}
	J = D
k:
	if J != 0 {
		goto j
	}
	av = n
	aw = 0
	goto x
B:
	if u(o) < u(c) {
		C = o
		goto i
	}
	aF = base.I32_rem_u_s(o, c)
	C = aF
	goto i
D:
	J = ah - ai
	goto k
e:
	return
t:
	aL = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = az
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto e
r:
	ap = an
	goto s
u:
	if !(u(h) <= u(e)) {
		k = h
		s = e
		goto b
	}
	aM = base.I32_rem_u_s(e, h)
	k = h
	s = aM
	goto b
v:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(d))) = aP
	*I(p.Add(a, u(K))) = d
	goto f
w:
	if u(t) < u(k) {
		L = t
		goto g
	}
	aO = base.I32_rem_u_s(t, k)
	L = aO
	goto g
}
func Fn28403(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) float64 {
	a := m.M
	var b, j, c, ae, af, y, k, ag, ah, ai, l, z, n, A, o, B i
	var C, q, r, f, E, F, g, G, H, J, K, L i
	var N, O, P, s, aj, Q, R, S, T, e, h, U, V, W, X, ak d
	var Y, Z, aa, al, t, w, x, ab, ac, ad d
	b = base.I32_div_u_s(base.I32_wrap_i64(l2), (l1+19)&-8)
	j = base.I32_div_u_s(l0, b)
	c = l0 - j*b
	if c != 0 {
		N = base.F64_convert_i32_u(c + 1)
		O = Fn11974(m, N)
		a = m.M
		P = base.F64_add(base.F64_mul(N, base.F64_add(O, d(-1.4426950408889634))), base.F64_add(base.F64_mul(O, d(0.5)), d(1.3257480647361595)))
		s = base.F64_add(P, P)
	} else {
		s = d(0)
	}
	if u(b) <= u(l0) {
		Q = d(0)
		y = b + 1
		if u(y) < 2 {
			T = Q
		} else {
			R = base.F64_convert_i32_u(y)
			S = Fn11974(m, R)
			a = m.M
			T = base.F64_add(base.F64_mul(R, base.F64_add(S, d(-1.4426950408889634))), base.F64_add(base.F64_mul(S, d(0.5)), d(1.3257480647361595)))
		}
		if c != 0 {
			k = c
		} else {
			k = b
		}
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		e = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8)))
		ah = *I(p.Add(a, u(l3)))
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
		h = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
		l = j - base.B2i32(c == 0)
		z = l + 1
		if 16 <= u(z) {
			n = l
			U = d(0)
			A = k
			o = b
			for {
				B = n + -10
				C = 7
				q = base.I32_div_u_s(B, C)
				r = q + 1
				f = o * C
				V = d(0.000244140625)
				W = base.F64_mul(e, base.F64_mul(base.F64_convert_i32_u(f*l1), V))
				E = -7
				F = n + q*E
				g = (F+E)*o + A
				X = base.F64_mul(e, base.F64_mul(base.F64_convert_i32_u(g*l1), V))
				ak = Fn11974(m, base.F64_convert_i32_u(F+-6))
				a = m.M
				Y = base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(r), base.F64_add(base.F64_add(W, W), base.F64_mul(h, base.F64_mul(base.F64_convert_i32_u(f), d(2.807354922057604))))), U), base.F64_add(base.F64_add(X, X), base.F64_mul(h, base.F64_mul(ak, base.F64_convert_i32_u(g)))))
				if 97 < u(B) {
					n = r
					U = Y
					A = g
					o = f
					continue
				}
				break
				break
			}
			Z = Y
			G = g
			H = q + 2
			J = f
			K = r
		} else {
			Z = Q
			G = k
			H = z
			J = b
			K = l
		}
		L = K*J + G
		aa = base.F64_mul(e, base.F64_mul(base.F64_convert_i32_u(L*l1), d(0.000244140625)))
		al = Fn11974(m, base.F64_convert_i32_u(H))
		a = m.M
		t = base.F64_add(Z, base.F64_add(base.F64_add(aa, aa), base.F64_mul(h, base.F64_mul(al, base.F64_convert_i32_u(L)))))
		if base.F64_lt(t, d(0)) != 0 {
			ad = t
		} else {
			w = base.F64_convert_i32_u(l1)
			x = d(0.000244140625)
			ab = base.F64_mul(e, d(0.9))
			ac = base.F64_convert_i32_s(j)
			ad = base.F64_add(base.F64_mul(base.F64_ceil(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(l0), w), x)), e), base.F64_add(base.F64_add(base.F64_mul(ab, base.F64_ceil(base.F64_mul(base.F64_mul(w, base.F64_convert_i32_u(c)), x))), base.F64_add(base.F64_mul(base.F64_mul(ab, ac), base.F64_ceil(base.F64_mul(base.F64_mul(w, base.F64_convert_i32_u(b)), x))), base.F64_mul(base.F64_add(base.F64_mul(ac, T), s), h))), t))
		}
		return ad
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	return base.F64_mul(s, aj)
}
func Fn28609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, E, F, G, g, J, K, L, N, O, d, j, P, r, s i
	var Q, R, e, t, w, S, T, U, V, x, y, z, f, l, n, A i
	var C, W, X, Y, Z, aa, ab, ac, ad, ae, o, af, ag, ah, c, ai i
	_, _, _, _, _ = K, L, T, Y, Z
	q = 1
	if u(q) < u(l3+q) {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if D == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if E == 1159 {
		c = -1
		goto a
	}
g:
	Fn28610(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if G == 1153 {
		goto h
	}
	g = 2013
i:
	*I(p.Add(a, v(u(l0))+80)) = g
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2+i(k[17]))), 0, 4)))
	K = Fn9465(m, l0+85, J)
	a = m.M
	L = 0
	N = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081176, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(N)
	O = *I(p.Add(a, k[18]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 597, 4))) = O
	return -1
c:
	Fn28604(m, l0, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	return l3
a:
	return c
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j != 255 {
		goto j
	}
	if u(l3) < 4 {
		goto k
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = P
	r = l3 + -2
	s = d + 3
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 697, 1))))
	if Q&2 == 0 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if R != 35 {
		goto d
	}
	e = 0
l:
	t = l0 + 597 + e
	if e == 5 {
		goto m
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	if w != 0 {
		e = e + 1
		goto l
	}
n:
	x = d + 9
o:
	y = 511
	if u(r) < u(y) {
		goto p
	}
	z = y
q:
	f = l0 + 85
	l = z
	n = x
r:
	if l == 0 {
		goto s
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(A)
	C = 1
	if A != 0 {
		f = f + C
		l = l + -1
		n = n + C
		goto r
	}
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	*I(p.Add(a, v(u(l0))+708)) = ac & -9
	return -1
b:
	return 0
h:
	g = 2020
	goto i
j:
	if l1 == 0 {
		goto t
	}
	if j == 0 {
		goto c
	}
t:
	if l2 == 0 {
		o = j
		goto u
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ad)
	ae = i(*B(p.Add(a, u(d))))
	o = ae
u:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 699, 1))))
	if af&1 == 0 {
		goto v
	}
	if 16777215 < u(l3) {
		c = l3
		goto a
	}
	if o&255 != 254 {
		c = l3
		goto a
	}
	if l2 == 0 {
		goto w
	}
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ag)
w:
	if l1 != 0 {
		goto c
	}
	c = l3
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 2000
	X = *I(p.Add(a, base.MemoryEA(m, 0, 14841824, 4)))
	Y = Fn9465(m, l0+85, X)
	a = m.M
	Z = 0
	aa = i(*H(p.Add(a, k[19])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aa)
	ab = *I(p.Add(a, k[18]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 597, 4))) = ab
	goto e
d:
	T = 0
	U = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081176, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(U)
	V = *I(p.Add(a, k[18]))
	*I(p.Add(a, v(u(l0))+597)) = V
	x = s
	goto o
m:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(S)
	goto n
p:
	z = r
	goto q
s:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(W)
	goto e
v:
	if l2 == 0 {
		c = l3
		goto a
	}
	if 7 < u(l3) {
		c = l3
		goto a
	}
	if o&255 != 254 {
		c = l3
		goto a
	}
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ah)
	c = l3
	goto a
}
func Fn28820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, n, z, A, o, C, D, E, F, G, H, q, r, J i
	var K, L, N, O, P, Q, R, f, S, T, U, e, V, W, g, X i
	var Y, Z, h, aa, ab, k, ac, ad, ae, af, s, ag, ah, ai, t, aj i
	var d, ak, w, al, l i
	var am, an j
	x = m.G0
	c = x - 160
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))) = b(y)
	n = 1
	z = Fn28764(m, l1, c+159, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		l = n
		goto f
	}
	o = 0
	*B(p.Add(a, v(u(c))+72)) = b(o)
	*I(p.Add(a, v(u(c))+68)) = 80
	*I(p.Add(a, v(u(c))+64)) = 15060140
	*I(p.Add(a, v(u(c))+60)) = o
	*I(p.Add(a, v(u(c))+56)) = c + 73
	C = Fn28991(m, l0, c+56)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C != 0 {
		d = 1
		goto a
	}
	E = Fn28821(m, l1, c+56)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		d = 1
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+84))
	if G == 2 {
		goto g
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	H = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	r = 1
	*B(p.Add(a, v(u(c))+48)) = b(r)
	*B(p.Add(a, v(u(c))+28)) = b(r)
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(c))+24)) = J
	*I(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, v(u(c))+16)) = 10839184
	K = Fn28890(m, c+24, c+16, c+56)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	if K != 0 {
		goto i
	}
	N = Fn28821(m, l1, c+56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	h = 1
	aa = i(*B(p.Add(a, v(u(c))+48)))
	if aa != h {
		goto d
	}
	ab = i(*B(p.Add(a, v(u(c))+28)))
	if ab&1 != 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(c))+24))
	if k == 0 {
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	m.T0[ad].(func(*base.Module, i))(m, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
d:
	if N != 0 {
		d = h
		goto a
	}
	af = *I(p.Add(a, v(u(c))+60))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1504, 4)))
	if u(af) <= u(s) {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = s
	*I(p.Add(a, u(c))) = 367165
	Fn52178(m, 1301, 0, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	d = h
a:
	ak = i(*B(p.Add(a, v(u(c))+72)))
	if ak != 1 {
		l = d
		goto f
	}
	w = 0
	*I(p.Add(a, v(u(c))+68)) = w
	*B(p.Add(a, v(u(c))+72)) = b(w)
	al = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, al)
	a = m.M
	l = d
f:
	m.G0 = c + 160
	return l
b:
	return 0
g:
	d = 0
	goto a
c:
	ah = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if ai != 1 {
		goto j
	}
	t = 0
	*I(p.Add(a, v(u(c))+68)) = t
	*B(p.Add(a, v(u(c))+72)) = b(t)
	aj = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, aj)
	a = m.M
j:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto b
i:
	e = 1
	V = i(*B(p.Add(a, v(u(c))+48)))
	if V != e {
		d = e
		goto a
	}
	W = i(*B(p.Add(a, v(u(c))+28)))
	if W&1 != 0 {
		d = e
		goto a
	}
	g = *I(p.Add(a, v(u(c))+24))
	if g == 0 {
		d = e
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	m.T0[Y].(func(*base.Module, i))(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	d = e
	goto a
h:
	P = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))))
	if Q != 1 {
		goto e
	}
	R = i(*B(p.Add(a, v(u(c))+28)))
	if R&1 != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(c))+24))
	if f == 0 {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	m.T0[T].(func(*base.Module, i))(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
e:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto c
	goto b
}
func Fn29081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, R, T, g, U, V, b, W, X, h, Y, s, Z, t, aa, ab i
	var ac, w, x, ad, ae, c, af, ag, k, ah, y, ai, z, aj, ak, al i
	var A, B, am, an, ao, ap, d, aq, ar, l, as, C, at, D, au, av i
	var aw, E, F, ax, ay, e, az, aA, n, aB, G, aC, H, aD, aE, aF i
	var K, L, aG, aH, aI, aJ, aK, aL, aM, aN, f, aO, aP, o, aQ, N i
	var aR, O, aS, aT, aU, P, Q, aV, aW, aX, q i
	var aY, aZ, a0 j
	_, _, _, _, _ = Y, ah, as, aB, aQ
	r = 1
	R = Fn29080(m, l0, l1, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R != 0 {
		q = r
		goto b
	}
	g = l0 + 4
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 76, 4)))
	b = m.T0[V].(func(*base.Module, i) i)(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	Y = base.B2i32(h < 0)
	if h < 0 {
		goto c
	}
	s = b
d:
	Z = *I(p.Add(a, v(u(b))+4))
	if h < 0 {
		goto e
	}
	t = h
f:
	aa = Fn52155(m, g, s, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(b))+4))
	w = i(*S(p.Add(a, v(u(b))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = aa
	if w < 0 {
		goto g
	}
	x = w
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = x
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 84, 4)))
	c = m.T0[ae].(func(*base.Module, i) i)(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ah = base.B2i32(k < 0)
	if k < 0 {
		goto i
	}
	y = c
j:
	ai = *I(p.Add(a, v(u(c))+4))
	if k < 0 {
		goto k
	}
	z = k
l:
	aj = Fn52155(m, g, y, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(c))+4))
	A = i(*S(p.Add(a, v(u(c))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = aj
	if A < 0 {
		goto m
	}
	B = A
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = B
	Fn29073(m, l2, l0+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+208))
	if an == 0 {
		q = r
		goto b
	}
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 56, 4)))
	d = m.T0[ap].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	as = base.B2i32(l < 0)
	if l < 0 {
		goto o
	}
	C = d
p:
	at = *I(p.Add(a, v(u(d))+4))
	if l < 0 {
		goto q
	}
	D = l
r:
	au = Fn52155(m, g, C, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(d))+4))
	E = i(*S(p.Add(a, v(u(d))+11)))
	*I(p.Add(a, v(u(l0))+156)) = au
	if E < 0 {
		goto s
	}
	F = E
t:
	*I(p.Add(a, v(u(l0))+160)) = F
	ax = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 60, 4)))
	e = m.T0[ay].(func(*base.Module, i) i)(m, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aB = base.B2i32(n < 0)
	if n < 0 {
		goto u
	}
	G = e
v:
	aC = *I(p.Add(a, v(u(e))+4))
	if n < 0 {
		goto w
	}
	H = n
x:
	aD = Fn52155(m, g, G, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(e))+4))
	K = i(*S(p.Add(a, v(u(e))+11)))
	*I(p.Add(a, v(u(l0))+164)) = aD
	if K < 0 {
		goto y
	}
	L = K
z:
	*I(p.Add(a, v(u(l0))+168)) = L
	aG = *I(p.Add(a, u(l2)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 204, 4)))
	aY = m.T0[aH].(func(*base.Module, i, i) j)(m, l2, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+184)) = aY
	aJ = *I(p.Add(a, u(l2)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 212, 4)))
	aZ = m.T0[aK].(func(*base.Module, i, i) j)(m, l2, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+192)) = aZ
	aM = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 236, 4)))
	f = m.T0[aN].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aQ = base.B2i32(o < 0)
	if o < 0 {
		goto A
	}
	N = f
B:
	aR = *I(p.Add(a, v(u(f))+4))
	if o < 0 {
		goto C
	}
	O = o
D:
	aS = Fn52155(m, g, N, O)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(f))+4))
	P = i(*S(p.Add(a, v(u(f))+11)))
	*I(p.Add(a, v(u(l0))+172)) = aS
	if P < 0 {
		goto E
	}
	Q = P
F:
	*I(p.Add(a, v(u(l0))+176)) = Q
	aV = *I(p.Add(a, u(l2)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 140, 4)))
	a0 = m.T0[aW].(func(*base.Module, i) j)(m, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+200)) = a0
	q = 0
b:
	return q
a:
	return 0
c:
	s = X
	goto d
e:
	t = Z
	goto f
g:
	x = ac
	goto h
i:
	y = ag
	goto j
k:
	z = ai
	goto l
m:
	B = al
	goto n
o:
	C = ar
	goto p
q:
	D = at
	goto r
s:
	F = aw
	goto t
u:
	G = aA
	goto v
w:
	H = aC
	goto x
y:
	L = aF
	goto z
A:
	N = aP
	goto B
C:
	O = aR
	goto D
E:
	Q = aU
	goto F
}
func Fn29544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, aq, b, E, ar, as, at, F, au, av, aw, w, G, ax, ay, az i
	var H, aA, aB, J, aC, aD, x, K, c, d, L, N, g, h, t, aE i
	var e, O, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, P, aW, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, S, be, T, j, U, V, k, l i
	var bf, f, W, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, X, bx, Y, Z, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, aa, bP, ab, bQ, ac, n, ad i
	var o, ae, bR, af, ag, bS, q, bT, A, bU, y, bV, bW, bX, ah, ai i
	var bY, aj, bZ, b0, b1, b2, r, b3, ak, b4, b5, b6, b7, b8, C, b9 i
	var z, ca, cb, cc, al, am, cd, an, ce, cf, cg, ch, s, ao, ci, cj i
	var ck, cl, cm, cn, ap, co i
	D = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 1))))
	if ar != 1 {
		F = D
		goto o
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = *I(p.Add(a, v(u(E))+56))
	F = base.B2i32(as == at)
o:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	av = Fn29563(m, l0)
	a = m.M
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	w = base.B2i32(av == 2) & aw
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 1))))
	if ax != 1 {
		H = D
		goto p
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	az = *I(p.Add(a, v(u(G))+56))
	H = base.B2i32(ay == az)
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	aB = Fn29563(m, l1)
	a = m.M
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	aC = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aC
	aD = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = aD
	x = base.B2i32(aB == 2) & J
	K = (w | x) & 1
	if K == 0 {
		goto f
	}
	c = F & au
	d = H & aA
	L = i(*B(p.Add(a, v(u(l2))+10)))
	N = J & 1
	g = b + 12
	h = b + 8
	t = 0
	aE = m.G0
	e = aE - 16
	m.G0 = e
	if d != 0 {
		j = t
		goto c
	}
	if x != 0 {
		j = t
		goto c
	}
	if c == 0 {
		goto q
	}
	if L == 0 {
		goto r
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = O
b:
	j = 1
c:
	m.G0 = e + 16
	if j != 0 {
		goto s
	}
	U = i(*B(p.Add(a, v(u(l2))+8)))
	V = i(*B(p.Add(a, v(u(l2))+9)))
	k = b + 8
	l = b + 12
	bf = m.G0
	f = bf - 16
	m.G0 = f
	if c != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	if U == 0 {
		goto u
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = W
a:
	m.G0 = f + 16
s:
	bQ = *I(p.Add(a, v(u(b))+12))
	if bQ == 0 {
		goto f
	}
	if x != 0 {
		goto v
	}
	ac = 0
w:
	if d != 0 {
		goto x
	}
	n = ac
y:
	if w != 0 {
		goto z
	}
	ad = 0
A:
	if c != 0 {
		goto B
	}
	o = ad
C:
	ae = i(*B(p.Add(a, v(u(l2))+11)))
	bR = i(*B(p.Add(a, v(u(l2))+10)))
	if (ae|bR)&1 != 0 {
		goto D
	}
	af = 4
E:
	ag = i(*B(p.Add(a, v(u(l2))+9)))
	bS = i(*B(p.Add(a, v(u(l2))+8)))
	if (ag|bS)&1 != 0 {
		goto F
	}
	q = 4
G:
	if ag != 1 {
		goto i
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if bT != 2 {
		goto i
	}
	A = 0
	bU = Fn29551(m, l4)
	a = m.M
	if bU != 0 {
		r = A
		goto d
	}
	y = l4 + 8
	bV = Fn29550(m, y)
	a = m.M
	if bV != 0 {
		r = A
		goto d
	}
	bW = Fn29552(m, l4)
	a = m.M
	if bW == 0 {
		r = A
		goto d
	}
	bX = Fn29553(m, l4)
	a = m.M
	if bX != 0 {
		goto H
	}
	ah = 0
	ai = Fn29522(m, y)
	a = m.M
	bY = Fn29526(m, y)
	a = m.M
	if ai != ah-bY {
		r = ah
		goto d
	}
	if ai != 0 {
		r = 1
		goto d
	}
H:
	aj = *I(p.Add(a, v(u(l4))+12))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	b1 = Fn29554(m, y)
	a = m.M
	b2 = Fn29555(m, bZ, b0, b1)
	a = m.M
	r = base.B2i32(b2 == -1)
d:
	if r != 0 {
		goto I
	}
	b3 = i(*B(p.Add(a, v(u(l2))+11)))
	if b3 != 0 {
		goto j
	}
h:
	cm = *I(p.Add(a, v(u(b))+12))
	cn = *I(p.Add(a, v(u(b))+8))
	ap = 0
	Fn29635(m, l4+32, l5, q, cm, cn, o, n, c, d, ap, ap, l3, l6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto g
	}
f:
	m.G0 = b + 16
	return K
q:
	if w == 0 {
		j = t
		goto c
	}
	if L == 0 {
		goto J
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = R
	goto b
r:
	if N == 0 {
		j = t
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aG = Fn29560(m, l1)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aI = Fn29558(m, aF, aG, aH)
	a = m.M
	aJ = *I(p.Add(a, v(u(l1))+8))
	aK = *I(p.Add(a, v(u(l1))+12))
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = Fn29558(m, aJ, aK, aL)
	a = m.M
	aN = *I(p.Add(a, v(u(l1))+8))
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = Fn29560(m, l1)
	a = m.M
	aQ = Fn29558(m, aN, aO, aP)
	a = m.M
	Fn29636(m, e+8, aI, aM, aQ)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aR != 4 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aS != 4 {
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aT != 1 {
		goto k
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aU != 1 {
		goto k
	}
	aV = Fn29521(m, l4)
	a = m.M
	if aV != 0 {
		goto b
	}
k:
	P = 2
	*I(p.Add(a, u(g))) = P
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if aW != 0 {
		goto K
	}
	Q = P
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = Q
	goto b
K:
	Q = 1
	goto L
J:
	if N == 0 {
		j = t
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aY = Fn29560(m, l1)
	a = m.M
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a0 = Fn29558(m, aX, aY, aZ)
	a = m.M
	a1 = *I(p.Add(a, v(u(l1))+8))
	a2 = *I(p.Add(a, v(u(l1))+12))
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = Fn29558(m, a1, a2, a3)
	a = m.M
	a5 = *I(p.Add(a, v(u(l1))+8))
	a6 = *I(p.Add(a, v(u(l1))+12))
	a7 = Fn29560(m, l1)
	a = m.M
	a8 = Fn29558(m, a5, a6, a7)
	a = m.M
	Fn29636(m, e+8, a0, a4, a8)
	a = m.M
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if a9 != 4 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ba != 4 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if bb != 3 {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bc != 1 {
		goto l
	}
	bd = Fn29521(m, l4)
	a = m.M
	if bd != 0 {
		goto b
	}
l:
	*I(p.Add(a, u(g))) = 3
	S = 1
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(S) < u(be) {
		goto M
	}
	T = 2
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = T
	goto b
M:
	T = S
	goto N
t:
	if x == 0 {
		goto a
	}
	if U == 0 {
		goto O
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Z
	goto a
u:
	if V == 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bh = Fn29560(m, l0)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bj = Fn29558(m, bg, bh, bi)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+8))
	bl = *I(p.Add(a, v(u(l0))+12))
	bm = *I(p.Add(a, v(u(l1))+12))
	bn = Fn29558(m, bk, bl, bm)
	a = m.M
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, v(u(l0))+12))
	bq = Fn29560(m, l0)
	a = m.M
	br = Fn29558(m, bo, bp, bq)
	a = m.M
	Fn29636(m, f+8, bj, bn, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bs != 4 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bt != 4 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bu != 1 {
		goto m
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bv != 1 {
		goto m
	}
	bw = Fn29520(m, l4)
	a = m.M
	if bw != 0 {
		goto a
	}
m:
	X = 2
	*I(p.Add(a, u(k))) = X
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if bx != 0 {
		goto P
	}
	Y = X
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Y
	goto a
P:
	Y = 1
	goto Q
O:
	if V == 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bz = Fn29560(m, l0)
	a = m.M
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bB = Fn29558(m, by, bz, bA)
	a = m.M
	bC = *I(p.Add(a, v(u(l0))+8))
	bD = *I(p.Add(a, v(u(l0))+12))
	bE = *I(p.Add(a, v(u(l1))+8))
	bF = Fn29558(m, bC, bD, bE)
	a = m.M
	bG = *I(p.Add(a, v(u(l0))+8))
	bH = *I(p.Add(a, v(u(l0))+12))
	bI = Fn29560(m, l0)
	a = m.M
	bJ = Fn29558(m, bG, bH, bI)
	a = m.M
	Fn29636(m, f+8, bB, bF, bJ)
	a = m.M
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bK != 4 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bL != 4 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bM != 3 {
		goto n
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bN != 1 {
		goto n
	}
	bO = Fn29520(m, l4)
	a = m.M
	if bO != 0 {
		goto a
	}
n:
	*I(p.Add(a, u(k))) = 3
	aa = 1
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(aa) < u(bP) {
		goto R
	}
	ab = 2
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
	goto a
R:
	ab = aa
	goto S
v:
	ac = 2
	goto w
x:
	n = 1
	goto y
z:
	ad = 2
	goto A
B:
	o = 1
	goto C
D:
	af = 3
	goto E
F:
	q = af
	goto G
j:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if b8 != 2 {
		goto h
	}
	C = 0
	b9 = Fn29553(m, l4)
	a = m.M
	if b9 != 0 {
		s = C
		goto e
	}
	z = l4 + 8
	ca = Fn29524(m, z)
	a = m.M
	if ca != 0 {
		s = C
		goto e
	}
	cb = Fn29556(m, l4)
	a = m.M
	if cb == 0 {
		s = C
		goto e
	}
	cc = Fn29551(m, l4)
	a = m.M
	if cc != 0 {
		goto T
	}
	al = 0
	am = Fn29523(m, z)
	a = m.M
	cd = Fn29525(m, z)
	a = m.M
	if am != al-cd {
		s = al
		goto e
	}
	if am != 0 {
		s = 1
		goto e
	}
T:
	an = *I(p.Add(a, v(u(l4))+16))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	cg = Fn29557(m, z)
	a = m.M
	ch = Fn29555(m, ce, cf, cg)
	a = m.M
	s = base.B2i32(ch == -1)
e:
	if s == 0 {
		goto h
	}
	ao = l4 + 32
	ci = *I(p.Add(a, v(u(b))+12))
	Fn29635(m, ao, l5, q, ci, 3, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto g
	}
	ck = *I(p.Add(a, v(u(b))+12))
	Fn29635(m, ao, l5, q, ck, 2, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto g
	}
	goto f
i:
	if ae&1 == 0 {
		goto h
	}
	goto j
I:
	ak = l4 + 32
	b4 = *I(p.Add(a, v(u(b))+8))
	Fn29635(m, ak, l5, q, 3, b4, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto g
	}
	b6 = *I(p.Add(a, v(u(b))+8))
	Fn29635(m, ak, l5, q, 2, b6, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto f
	}
g:
	return 0
}
func Fn30025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, E, b, l, F, G, H, n, J, K, L, h, o, N, O, P i
	var q, Q, R, r, S, T, j, s, c, d, U, V, W, X, Y, Z i
	var aa, ab, t, e, w, f, x, ac, y, z, ad, g, ae, af, ag, ah i
	var A, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at, au, D i
	var av i
	_ = Z
	k = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 1))))
	if F != 1 {
		n = k
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, v(u(l))+56))
	n = base.B2i32(G == H)
f:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	K = Fn30044(m, l0)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	h = base.B2i32(K == 2) & L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 1))))
	if N != 1 {
		q = k
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, v(u(o))+56))
	q = base.B2i32(O == P)
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	R = Fn30044(m, l1)
	a = m.M
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	T = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = T
	j = base.B2i32(R == 2) & r
	s = (h | j) & 1
	if s == 0 {
		goto b
	}
	c = n & J
	d = q & Q
	U = i(*B(p.Add(a, v(u(l2))+10)))
	V = Fn30098(m, l0, l1, c, h, d, j, U, r&1, l3, l4, l5, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto h
	}
	X = i(*B(p.Add(a, v(u(l2))+8)))
	Y = i(*B(p.Add(a, v(u(l2))+9)))
	Z = Fn30099(m, l1, l0, d, j, c, h, X, Y, l3, l4, l5, b+8, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *I(p.Add(a, v(u(b))+12))
	if ab == 0 {
		goto b
	}
	if j != 0 {
		goto i
	}
	t = 0
j:
	if d != 0 {
		goto k
	}
	e = t
l:
	if h != 0 {
		goto m
	}
	w = 0
n:
	if c != 0 {
		goto o
	}
	f = w
p:
	x = i(*B(p.Add(a, v(u(l2))+11)))
	ac = i(*B(p.Add(a, v(u(l2))+10)))
	if (x|ac)&1 != 0 {
		goto q
	}
	y = 4
r:
	z = i(*B(p.Add(a, v(u(l2))+9)))
	ad = i(*B(p.Add(a, v(u(l2))+8)))
	if (z|ad)&1 != 0 {
		goto s
	}
	g = 4
t:
	if z != 1 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if ae != 2 {
		goto d
	}
	af = Fn30003(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto u
	}
	ah = i(*B(p.Add(a, v(u(l2))+11)))
	if ah != 0 {
		goto e
	}
c:
	at = *I(p.Add(a, v(u(b))+12))
	au = *I(p.Add(a, v(u(b))+8))
	D = 0
	Fn30100(m, l4+56, l5, g, at, au, f, e, c, d, D, D, l3, l6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return s
a:
	return 0
i:
	t = 2
	goto j
k:
	e = 1
	goto l
m:
	w = 2
	goto n
o:
	f = 1
	goto p
q:
	y = 3
	goto r
s:
	g = y
	goto t
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if am != 2 {
		goto c
	}
	an = Fn30004(m, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	C = l4 + 56
	ap = *I(p.Add(a, v(u(b))+12))
	Fn30100(m, C, l5, g, ap, 3, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+12))
	Fn30100(m, C, l5, g, ar, 2, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if x&1 == 0 {
		goto c
	}
	goto e
u:
	A = l4 + 56
	ai = *I(p.Add(a, v(u(b))+8))
	Fn30100(m, A, l5, g, 3, ai, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+8))
	Fn30100(m, A, l5, g, 2, ak, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn35226(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aP, b, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, z, S, a8, a9, A, T, ba, bb, af, U, bc, ag i
	var ah, r, B, ai, s, C, aj i
	var bd, be, bf, bg, ak, al, am, t, w, bh, bi, an, ao, bj, F, G d
	var bk, bl, bm, bn, c, bo, H, K, bp, bq, br, bs, e, ap, L, E d
	var aq, ar, N, as, O, x, at, au, av, bt, V, aw, W, y, ax, ay d
	var az, bu, X, aA, aB, f, aC, g, o, h, Y, k, aD, aE, bv, bw d
	var aF, aG, Z, aa, ab, q, l, ac, n, aH, aI, bx, by, aJ, aK, ad d
	var ae, P, Q, R d
	var aL, aM, aN, aO j
	aP = m.G0
	b = aP - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = bd
	aU = *I(p.Add(a, u(l1)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	be = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = be
	aY = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = bf
	a2 = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 20, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(a4)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = bg
	Fn29900(m, b+32, b+24, b+16, b+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	ak = d(0)
	al = *D(p.Add(a, v(u(b))+32))
	am = *D(p.Add(a, v(u(b))+16))
	if base.F64_eq(al, am) != 0 {
		R = ak
		goto f
	}
	t = *D(p.Add(a, v(u(b))+8))
	w = *D(p.Add(a, v(u(b))+24))
	if base.F64_eq(t, w) != 0 {
		R = ak
		goto f
	}
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	bi = *D(p.Add(a, u(l0)))
	an = base.F64_div(bh, bi)
	*D(p.Add(a, u(b))) = base.F64_sub(d(1), base.F64_mul(an, an))
	ao = base.F64_sub(am, al)
	a7 = m.G0
	z = a7 - 16
	m.G0 = z
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto l
	}
	if u(S) < 1045430272 {
		c = t
		goto a
	}
	bj = Fn11985(m, t, d(0), 0)
	a = m.M
	c = bj
a:
	m.G0 = z + 16
	a9 = m.G0
	A = a9 - 16
	m.G0 = A
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto m
	}
	if u(T) < 1045430272 {
		e = w
		goto b
	}
	bo = Fn11985(m, w, d(0), 0)
	a = m.M
	e = bo
b:
	m.G0 = A + 16
	bb = m.G0
	af = 16
	U = bb - af
	m.G0 = U
	bc = Fn29441(m, b, b+40, U+15)
	a = m.M
	m.G0 = U + af
	if bc == 0 {
		goto n
	}
	ap = *D(p.Add(a, u(l0)))
	R = base.F64_mul(ap, base.F64_mul(ap, base.F64_mul(ao, base.F64_sub(c, e))))
f:
	m.G0 = b + 48
	return R
c:
	return d(0)
l:
	if !(u(S) < 2146435072) {
		c = base.F64_sub(t, t)
		goto a
	}
	a8 = Fn11984(m, t, z)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	G = *D(p.Add(a, u(z)))
	switch a8 & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	bk = Fn11985(m, G, F, 1)
	a = m.M
	c = bk
	goto a
q:
	bn = Fn11982(m, G, F)
	a = m.M
	c = base.F64_neg(bn)
	goto a
p:
	bm = Fn11985(m, G, F, 1)
	a = m.M
	c = base.F64_neg(bm)
	goto a
o:
	bl = Fn11982(m, G, F)
	a = m.M
	c = bl
	goto a
m:
	if !(u(T) < 2146435072) {
		e = base.F64_sub(w, w)
		goto b
	}
	ba = Fn11984(m, w, A)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	K = *D(p.Add(a, u(A)))
	switch ba & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	bp = Fn11985(m, K, H, 1)
	a = m.M
	e = bp
	goto b
t:
	bs = Fn11982(m, K, H)
	a = m.M
	e = base.F64_neg(bs)
	goto b
s:
	br = Fn11985(m, K, H, 1)
	a = m.M
	e = base.F64_neg(br)
	goto b
r:
	bq = Fn11982(m, K, H)
	a = m.M
	e = bq
	goto b
n:
	L = d(1)
	E = *D(p.Add(a, u(b)))
	aq = *D(p.Add(a, v(u(l0))+8))
	if base.F64_gt(E, d(0)) == 0 {
		goto u
	}
	ar = base.F64_sqrt(E)
	N = base.F64_mul(c, ar)
	as = d(1)
	O = base.F64_mul(e, ar)
	if base.F64_eq(O, d(0)) != 0 {
		W = as
		goto v
	}
	x = base.F64_abs(O)
	aL = base.I64_reinterpret_f64(O)
	ag = base.I32_wrap_i64(j(v(aL)>>52)) & 2047
	if 1021 < u(ag) {
		goto w
	}
	if u(ag) < 991 {
		V = x
		goto x
	}
	at = base.F64_add(x, x)
	av = base.F64_add(at, base.F64_div(base.F64_mul(x, at), base.F64_sub(d(1), x)))
y:
	bt = Fn9284(m, av)
	a = m.M
	V = base.F64_mul(bt, d(0.5))
x:
	if aL < 0 {
		goto z
	}
	aw = V
A:
	W = base.F64_div(aw, O)
v:
	if base.F64_eq(N, d(0)) != 0 {
		P = as
		Q = W
		goto g
	}
	y = base.F64_abs(N)
	aM = base.I64_reinterpret_f64(N)
	ah = base.I32_wrap_i64(j(v(aM)>>52)) & 2047
	if 1021 < u(ah) {
		goto B
	}
	if u(ah) < 991 {
		X = y
		goto C
	}
	ax = base.F64_add(y, y)
	az = base.F64_add(ax, base.F64_div(base.F64_mul(y, ax), base.F64_sub(d(1), y)))
D:
	bu = Fn9284(m, az)
	a = m.M
	X = base.F64_mul(bu, d(0.5))
C:
	if aM < 0 {
		goto E
	}
	aA = X
F:
	P = base.F64_div(aA, N)
	Q = W
g:
	R = base.F64_mul(base.F64_mul(base.F64_mul(ao, base.F64_mul(aq, aq)), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_div(L, base.F64_sub(L, base.F64_mul(base.F64_mul(E, c), c))), P)), base.F64_mul(e, base.F64_add(base.F64_div(L, base.F64_sub(L, base.F64_mul(base.F64_mul(E, e), e))), Q)))), d(0.5))
	goto f
u:
	aB = base.F64_sqrt(base.F64_neg(E))
	f = base.F64_mul(c, aB)
	aC = d(1)
	g = base.F64_mul(e, aB)
	if base.F64_eq(g, d(0)) != 0 {
		ab = aC
		goto G
	}
	aN = base.I64_reinterpret_f64(g)
	r = base.I32_wrap_i64(j(v(aN)>>32)) & 2147483647
	if u(r) < 1141899264 {
		goto H
	}
	if base.F64_ne(g, g) != 0 {
		Z = g
		goto h
	}
	aa = base.F64_copysign(d(1.5707963267948966), g)
j:
	ab = base.F64_div(aa, g)
G:
	if base.F64_eq(f, d(0)) != 0 {
		P = aC
		Q = ab
		goto g
	}
	aO = base.I64_reinterpret_f64(f)
	s = base.I32_wrap_i64(j(v(aO)>>32)) & 2147483647
	if u(s) < 1141899264 {
		goto I
	}
	if base.F64_ne(f, f) != 0 {
		ad = f
		goto i
	}
	ae = base.F64_copysign(d(1.5707963267948966), f)
k:
	P = base.F64_div(ae, f)
	Q = ab
	goto g
w:
	au = base.F64_div(x, base.F64_sub(d(1), x))
	av = base.F64_add(au, au)
	goto y
z:
	aw = base.F64_neg(V)
	goto A
B:
	ay = base.F64_div(y, base.F64_sub(d(1), y))
	az = base.F64_add(ay, ay)
	goto D
E:
	aA = base.F64_neg(X)
	goto F
h:
	aa = Z
	goto j
H:
	if 1071382527 < u(r) {
		goto J
	}
	if 1044381696 <= u(r) {
		h = g
		B = -1
		goto d
	}
	Z = g
	goto h
d:
	Y = base.F64_mul(h, h)
	k = base.F64_mul(Y, Y)
	aD = base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aE = base.F64_mul(Y, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(r) {
		goto K
	}
	aa = base.F64_sub(h, base.F64_mul(h, base.F64_add(aD, aE)))
	goto j
J:
	o = base.F64_abs(g)
	if 1072889855 < u(r) {
		goto L
	}
	if 1072037887 < u(r) {
		goto M
	}
	h = base.F64_div(base.F64_add(base.F64_add(o, o), d(-1)), base.F64_add(o, d(2)))
	B = 0
	goto d
L:
	if 1073971199 < u(r) {
		goto N
	}
	h = base.F64_div(base.F64_add(o, d(-1.5)), base.F64_add(base.F64_mul(o, d(1.5)), d(1)))
	B = 2
	goto d
M:
	h = base.F64_div(base.F64_add(o, d(-1)), base.F64_add(o, d(1)))
	B = 1
	goto d
N:
	h = base.F64_div(d(-1), o)
	B = 3
	goto d
K:
	ai = B << 3
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 9826080, 8)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 9826112, 8)))
	aF = base.F64_sub(bv, base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_add(aD, aE)), bw), h))
	if aN < 0 {
		goto O
	}
	aG = aF
P:
	Z = aG
	goto h
O:
	aG = base.F64_neg(aF)
	goto P
i:
	ae = ad
	goto k
I:
	if 1071382527 < u(s) {
		goto Q
	}
	if 1044381696 <= u(s) {
		l = f
		C = -1
		goto e
	}
	ad = f
	goto i
e:
	ac = base.F64_mul(l, l)
	n = base.F64_mul(ac, ac)
	aH = base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aI = base.F64_mul(ac, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(s) {
		goto R
	}
	ae = base.F64_sub(l, base.F64_mul(l, base.F64_add(aH, aI)))
	goto k
Q:
	q = base.F64_abs(f)
	if 1072889855 < u(s) {
		goto S
	}
	if 1072037887 < u(s) {
		goto T
	}
	l = base.F64_div(base.F64_add(base.F64_add(q, q), d(-1)), base.F64_add(q, d(2)))
	C = 0
	goto e
S:
	if 1073971199 < u(s) {
		goto U
	}
	l = base.F64_div(base.F64_add(q, d(-1.5)), base.F64_add(base.F64_mul(q, d(1.5)), d(1)))
	C = 2
	goto e
T:
	l = base.F64_div(base.F64_add(q, d(-1)), base.F64_add(q, d(1)))
	C = 1
	goto e
U:
	l = base.F64_div(d(-1), q)
	C = 3
	goto e
R:
	aj = C << 3
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 9826080, 8)))
	by = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 9826112, 8)))
	aJ = base.F64_sub(bx, base.F64_sub(base.F64_sub(base.F64_mul(l, base.F64_add(aH, aI)), by), l))
	if aO < 0 {
		goto V
	}
	aK = aJ
W:
	ad = aK
	goto i
V:
	aK = base.F64_neg(aJ)
	goto W
}
func Fn35356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, aq, b, E, ar, as, at, F, au, av, aw, w, G, ax, ay, az i
	var H, aA, aB, J, aC, aD, x, K, c, d, L, N, g, h, t, aE i
	var e, O, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, P, aW, Q, R, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, S, be, T, j, U, V, k, l i
	var bf, f, W, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, X, bx, Y, Z, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, aa, bP, ab, bQ, ac, n, ad i
	var o, ae, bR, af, ag, bS, q, bT, A, bU, y, bV, bW, bX, ah, ai i
	var bY, aj, bZ, b0, b1, b2, r, b3, ak, b4, b5, b6, b7, b8, C, b9 i
	var z, ca, cb, cc, al, am, cd, an, ce, cf, cg, ch, s, ao, ci, cj i
	var ck, cl, cm, cn, ap, co i
	D = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 1))))
	if ar != 1 {
		F = D
		goto o
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = *I(p.Add(a, v(u(E))+56))
	F = base.B2i32(as == at)
o:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	av = Fn29563(m, l0)
	a = m.M
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	w = base.B2i32(av == 2) & aw
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 1))))
	if ax != 1 {
		H = D
		goto p
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	az = *I(p.Add(a, v(u(G))+56))
	H = base.B2i32(ay == az)
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	aB = Fn29563(m, l1)
	a = m.M
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	aC = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aC
	aD = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = aD
	x = base.B2i32(aB == 2) & J
	K = (w | x) & 1
	if K == 0 {
		goto f
	}
	c = F & au
	d = H & aA
	L = i(*B(p.Add(a, v(u(l2))+10)))
	N = J & 1
	g = b + 12
	h = b + 8
	t = 0
	aE = m.G0
	e = aE - 16
	m.G0 = e
	if d != 0 {
		j = t
		goto c
	}
	if x != 0 {
		j = t
		goto c
	}
	if c == 0 {
		goto q
	}
	if L == 0 {
		goto r
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = O
b:
	j = 1
c:
	m.G0 = e + 16
	if j != 0 {
		goto s
	}
	U = i(*B(p.Add(a, v(u(l2))+8)))
	V = i(*B(p.Add(a, v(u(l2))+9)))
	k = b + 8
	l = b + 12
	bf = m.G0
	f = bf - 16
	m.G0 = f
	if c != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	if U == 0 {
		goto u
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = W
a:
	m.G0 = f + 16
s:
	bQ = *I(p.Add(a, v(u(b))+12))
	if bQ == 0 {
		goto f
	}
	if x != 0 {
		goto v
	}
	ac = 0
w:
	if d != 0 {
		goto x
	}
	n = ac
y:
	if w != 0 {
		goto z
	}
	ad = 0
A:
	if c != 0 {
		goto B
	}
	o = ad
C:
	ae = i(*B(p.Add(a, v(u(l2))+11)))
	bR = i(*B(p.Add(a, v(u(l2))+10)))
	if (ae|bR)&1 != 0 {
		goto D
	}
	af = 4
E:
	ag = i(*B(p.Add(a, v(u(l2))+9)))
	bS = i(*B(p.Add(a, v(u(l2))+8)))
	if (ag|bS)&1 != 0 {
		goto F
	}
	q = 4
G:
	if ag != 1 {
		goto i
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if bT != 2 {
		goto i
	}
	A = 0
	bU = Fn29551(m, l4)
	a = m.M
	if bU != 0 {
		r = A
		goto d
	}
	y = l4 + 8
	bV = Fn29550(m, y)
	a = m.M
	if bV != 0 {
		r = A
		goto d
	}
	bW = Fn29552(m, l4)
	a = m.M
	if bW == 0 {
		r = A
		goto d
	}
	bX = Fn29553(m, l4)
	a = m.M
	if bX != 0 {
		goto H
	}
	ah = 0
	ai = Fn29522(m, y)
	a = m.M
	bY = Fn29526(m, y)
	a = m.M
	if ai != ah-bY {
		r = ah
		goto d
	}
	if ai != 0 {
		r = 1
		goto d
	}
H:
	aj = *I(p.Add(a, v(u(l4))+12))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	b1 = Fn29554(m, y)
	a = m.M
	b2 = Fn29555(m, bZ, b0, b1)
	a = m.M
	r = base.B2i32(b2 == -1)
d:
	if r != 0 {
		goto I
	}
	b3 = i(*B(p.Add(a, v(u(l2))+11)))
	if b3 != 0 {
		goto j
	}
h:
	cm = *I(p.Add(a, v(u(b))+12))
	cn = *I(p.Add(a, v(u(b))+8))
	ap = 0
	Fn35360(m, l4+32, l5, q, cm, cn, o, n, c, d, ap, ap, l3, l6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto g
	}
f:
	m.G0 = b + 16
	return K
q:
	if w == 0 {
		j = t
		goto c
	}
	if L == 0 {
		goto J
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = R
	goto b
r:
	if N == 0 {
		j = t
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aG = Fn29560(m, l1)
	a = m.M
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aI = Fn29558(m, aF, aG, aH)
	a = m.M
	aJ = *I(p.Add(a, v(u(l1))+8))
	aK = *I(p.Add(a, v(u(l1))+12))
	aL = *I(p.Add(a, v(u(l0))+12))
	aM = Fn29558(m, aJ, aK, aL)
	a = m.M
	aN = *I(p.Add(a, v(u(l1))+8))
	aO = *I(p.Add(a, v(u(l1))+12))
	aP = Fn29560(m, l1)
	a = m.M
	aQ = Fn29558(m, aN, aO, aP)
	a = m.M
	Fn29636(m, e+8, aI, aM, aQ)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aR != 4 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aS != 4 {
		goto b
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aT != 1 {
		goto k
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aU != 1 {
		goto k
	}
	aV = Fn29521(m, l4)
	a = m.M
	if aV != 0 {
		goto b
	}
k:
	P = 2
	*I(p.Add(a, u(g))) = P
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if aW != 0 {
		goto K
	}
	Q = P
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = Q
	goto b
K:
	Q = 1
	goto L
J:
	if N == 0 {
		j = t
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aY = Fn29560(m, l1)
	a = m.M
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a0 = Fn29558(m, aX, aY, aZ)
	a = m.M
	a1 = *I(p.Add(a, v(u(l1))+8))
	a2 = *I(p.Add(a, v(u(l1))+12))
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = Fn29558(m, a1, a2, a3)
	a = m.M
	a5 = *I(p.Add(a, v(u(l1))+8))
	a6 = *I(p.Add(a, v(u(l1))+12))
	a7 = Fn29560(m, l1)
	a = m.M
	a8 = Fn29558(m, a5, a6, a7)
	a = m.M
	Fn29636(m, e+8, a0, a4, a8)
	a = m.M
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if a9 != 4 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if ba != 4 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if bb != 3 {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bc != 1 {
		goto l
	}
	bd = Fn29521(m, l4)
	a = m.M
	if bd != 0 {
		goto b
	}
l:
	*I(p.Add(a, u(g))) = 3
	S = 1
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(S) < u(be) {
		goto M
	}
	T = 2
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = T
	goto b
M:
	T = S
	goto N
t:
	if x == 0 {
		goto a
	}
	if U == 0 {
		goto O
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Z
	goto a
u:
	if V == 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bh = Fn29560(m, l0)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bj = Fn29558(m, bg, bh, bi)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+8))
	bl = *I(p.Add(a, v(u(l0))+12))
	bm = *I(p.Add(a, v(u(l1))+12))
	bn = Fn29558(m, bk, bl, bm)
	a = m.M
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, v(u(l0))+12))
	bq = Fn29560(m, l0)
	a = m.M
	br = Fn29558(m, bo, bp, bq)
	a = m.M
	Fn29636(m, f+8, bj, bn, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bs != 4 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bt != 4 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bu != 1 {
		goto m
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bv != 1 {
		goto m
	}
	bw = Fn29520(m, l4)
	a = m.M
	if bw != 0 {
		goto a
	}
m:
	X = 2
	*I(p.Add(a, u(k))) = X
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 185, 1))))
	if bx != 0 {
		goto P
	}
	Y = X
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Y
	goto a
P:
	Y = 1
	goto Q
O:
	if V == 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bz = Fn29560(m, l0)
	a = m.M
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bB = Fn29558(m, by, bz, bA)
	a = m.M
	bC = *I(p.Add(a, v(u(l0))+8))
	bD = *I(p.Add(a, v(u(l0))+12))
	bE = *I(p.Add(a, v(u(l1))+8))
	bF = Fn29558(m, bC, bD, bE)
	a = m.M
	bG = *I(p.Add(a, v(u(l0))+8))
	bH = *I(p.Add(a, v(u(l0))+12))
	bI = Fn29560(m, l0)
	a = m.M
	bJ = Fn29558(m, bG, bH, bI)
	a = m.M
	Fn29636(m, f+8, bB, bF, bJ)
	a = m.M
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if bK != 4 {
		goto a
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if bL != 4 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bM != 3 {
		goto n
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bN != 1 {
		goto n
	}
	bO = Fn29520(m, l4)
	a = m.M
	if bO != 0 {
		goto a
	}
n:
	*I(p.Add(a, u(k))) = 3
	aa = 1
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if u(aa) < u(bP) {
		goto R
	}
	ab = 2
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
	goto a
R:
	ab = aa
	goto S
v:
	ac = 2
	goto w
x:
	n = 1
	goto y
z:
	ad = 2
	goto A
B:
	o = 1
	goto C
D:
	af = 3
	goto E
F:
	q = af
	goto G
j:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if b8 != 2 {
		goto h
	}
	C = 0
	b9 = Fn29553(m, l4)
	a = m.M
	if b9 != 0 {
		s = C
		goto e
	}
	z = l4 + 8
	ca = Fn29524(m, z)
	a = m.M
	if ca != 0 {
		s = C
		goto e
	}
	cb = Fn29556(m, l4)
	a = m.M
	if cb == 0 {
		s = C
		goto e
	}
	cc = Fn29551(m, l4)
	a = m.M
	if cc != 0 {
		goto T
	}
	al = 0
	am = Fn29523(m, z)
	a = m.M
	cd = Fn29525(m, z)
	a = m.M
	if am != al-cd {
		s = al
		goto e
	}
	if am != 0 {
		s = 1
		goto e
	}
T:
	an = *I(p.Add(a, v(u(l4))+16))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	cg = Fn29557(m, z)
	a = m.M
	ch = Fn29555(m, ce, cf, cg)
	a = m.M
	s = base.B2i32(ch == -1)
e:
	if s == 0 {
		goto h
	}
	ao = l4 + 32
	ci = *I(p.Add(a, v(u(b))+12))
	Fn35360(m, ao, l5, q, ci, 3, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto g
	}
	ck = *I(p.Add(a, v(u(b))+12))
	Fn35360(m, ao, l5, q, ck, 2, o, n, c, d, 0, 1, l3, l6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto g
	}
	goto f
i:
	if ae&1 == 0 {
		goto h
	}
	goto j
I:
	ak = l4 + 32
	b4 = *I(p.Add(a, v(u(b))+8))
	Fn35360(m, ak, l5, q, 3, b4, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto g
	}
	b6 = *I(p.Add(a, v(u(b))+8))
	Fn35360(m, ak, l5, q, 2, b6, o, n, c, d, 1, 0, l3, l6)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto f
	}
g:
	return 0
}
func Fn35755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, E, b, l, F, G, H, n, J, K, L, h, o, N, O, P i
	var q, Q, R, r, S, T, j, s, c, d, U, V, W, X, Y, Z i
	var aa, ab, t, e, w, f, x, ac, y, z, ad, g, ae, af, ag, ah i
	var A, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at, au, D i
	var av i
	_ = Z
	k = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 1))))
	if F != 1 {
		n = k
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, v(u(l))+56))
	n = base.B2i32(G == H)
f:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	K = Fn30044(m, l0)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	h = base.B2i32(K == 2) & L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 1))))
	if N != 1 {
		q = k
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, v(u(o))+56))
	q = base.B2i32(O == P)
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	R = Fn30044(m, l1)
	a = m.M
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	T = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = T
	j = base.B2i32(R == 2) & r
	s = (h | j) & 1
	if s == 0 {
		goto b
	}
	c = n & J
	d = q & Q
	U = i(*B(p.Add(a, v(u(l2))+10)))
	V = Fn30098(m, l0, l1, c, h, d, j, U, r&1, l3, l4, l5, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto h
	}
	X = i(*B(p.Add(a, v(u(l2))+8)))
	Y = i(*B(p.Add(a, v(u(l2))+9)))
	Z = Fn30099(m, l1, l0, d, j, c, h, X, Y, l3, l4, l5, b+8, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *I(p.Add(a, v(u(b))+12))
	if ab == 0 {
		goto b
	}
	if j != 0 {
		goto i
	}
	t = 0
j:
	if d != 0 {
		goto k
	}
	e = t
l:
	if h != 0 {
		goto m
	}
	w = 0
n:
	if c != 0 {
		goto o
	}
	f = w
p:
	x = i(*B(p.Add(a, v(u(l2))+11)))
	ac = i(*B(p.Add(a, v(u(l2))+10)))
	if (x|ac)&1 != 0 {
		goto q
	}
	y = 4
r:
	z = i(*B(p.Add(a, v(u(l2))+9)))
	ad = i(*B(p.Add(a, v(u(l2))+8)))
	if (z|ad)&1 != 0 {
		goto s
	}
	g = 4
t:
	if z != 1 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if ae != 2 {
		goto d
	}
	af = Fn30003(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto u
	}
	ah = i(*B(p.Add(a, v(u(l2))+11)))
	if ah != 0 {
		goto e
	}
c:
	at = *I(p.Add(a, v(u(b))+12))
	au = *I(p.Add(a, v(u(b))+8))
	D = 0
	Fn35759(m, l4+56, l5, g, at, au, f, e, c, d, D, D, l3, l6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return s
a:
	return 0
i:
	t = 2
	goto j
k:
	e = 1
	goto l
m:
	w = 2
	goto n
o:
	f = 1
	goto p
q:
	y = 3
	goto r
s:
	g = y
	goto t
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if am != 2 {
		goto c
	}
	an = Fn30004(m, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	C = l4 + 56
	ap = *I(p.Add(a, v(u(b))+12))
	Fn35759(m, C, l5, g, ap, 3, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+12))
	Fn35759(m, C, l5, g, ar, 2, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if x&1 == 0 {
		goto c
	}
	goto e
u:
	A = l4 + 56
	ai = *I(p.Add(a, v(u(b))+8))
	Fn35759(m, A, l5, g, 3, ai, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+8))
	Fn35759(m, A, l5, g, 2, ak, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn36768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, F, c, G, n, H, K, h, L, N, O, P, Q, o, R, q i
	var S, r, T, U, V, W, X, Y, Z, s, aa, t, w, ab, ac, ad i
	var x, d, ae, af, ag, ah, ai, aj, y, ak, z, al, am, an, A, ao i
	var C, ap, aq, k, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, f, aJ, D, aK, aL, aM, e, g, aN, E i
	var aO i
	var aP, aQ j
	l = 0
	F = m.G0
	c = F - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(l)
	*I(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 144, 4)))
	h = m.T0[K].(func(*base.Module, i, i) i)(m, n, c+44)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	if Q != 3 {
		goto f
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 0 {
		q = 0
		goto g
	}
	R = Fn9923(m, l0)
	a = m.M
	q = R
g:
	e = q
b:
	g = c + 44
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aN != 1 {
		goto h
	}
	E = 0
	*I(p.Add(a, v(u(g))+12)) = E
	*B(p.Add(a, v(u(g))+16)) = b(E)
	aO = *I(p.Add(a, u(g)))
	Fn9058(m, aO)
	a = m.M
	*J(p.Add(a, u(g))) = 0
h:
	m.G0 = c + 64
	return e
d:
	e = 0
	goto b
c:
	aM = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aM)
	goto d
i:
	if aG == 0 {
		e = l1
		goto b
	}
	goto c
e:
	aL = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aL)
	goto d
a:
	aI = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 44
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aJ != 1 {
		goto j
	}
	D = 0
	*I(p.Add(a, v(u(f))+12)) = D
	*B(p.Add(a, v(u(f))+16)) = b(D)
	aK = *I(p.Add(a, u(f)))
	Fn9058(m, aK)
	a = m.M
	*J(p.Add(a, u(f))) = 0
j:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	return 0
f:
	S = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 132, 4)))
	aP = m.T0[U].(func(*base.Module, i) j)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8964, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 72, 4)))
	if Z != 3 {
		goto k
	}
	s = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	if s != 0 {
		t = 0
		goto l
	}
	aa = Fn9923(m, l0)
	a = m.M
	t = aa
l:
	e = t
	goto b
k:
	if h == 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 106, 1))))
	if ac != 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x != 0 {
		goto d
	}
	d = Fn36690(m, c+8, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 664, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = ah
	Fn52178(m, 3037, 0, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y != 0 {
		z = 0
		goto n
	}
	ak = Fn9923(m, l0)
	a = m.M
	z = ak
n:
	e = z
	goto b
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	am = Fn36655(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	if A != 0 {
		C = 0
		goto p
	}
	ao = Fn9923(m, l0)
	a = m.M
	C = ao
p:
	e = C
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	ap = Fn28774(m, l1, 4, 512)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	k = base.I32_wrap_i64(aP)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, v(u(l1))+4)) = 0
	at = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = as
	au = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = au + 4
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch av + -36 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
	default:
		goto c
	}
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 88, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, d, k, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
r:
	aA = *I(p.Add(a, u(d)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 92, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i) i)(m, d, k, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto c
	}
	e = l1
	goto b
q:
	aw = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 84, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i) i)(m, d, k, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto c
	}
	e = l1
	goto b
}
func Fn39677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, E, b, l, F, G, H, n, J, K, L, h, o, N, O, P i
	var q, Q, R, r, S, T, j, s, c, d, U, V, W, X, Y, Z i
	var aa, ab, t, e, w, f, x, ac, y, z, ad, g, ae, af, ag, ah i
	var A, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at, au, D i
	var av i
	_ = Z
	k = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 1))))
	if F != 1 {
		n = k
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, v(u(l))+56))
	n = base.B2i32(G == H)
f:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	K = Fn39690(m, l0)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	h = base.B2i32(K == 2) & L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 1))))
	if N != 1 {
		q = k
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, v(u(o))+56))
	q = base.B2i32(O == P)
g:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 10, 1))))
	R = Fn39690(m, l1)
	a = m.M
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	S = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	T = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(b))+8)) = T
	j = base.B2i32(R == 2) & r
	s = (h | j) & 1
	if s == 0 {
		goto b
	}
	c = n & J
	d = q & Q
	U = i(*B(p.Add(a, v(u(l2))+10)))
	V = Fn39694(m, l0, l1, c, h, d, j, U, r&1, l3, l4, l5, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto h
	}
	X = i(*B(p.Add(a, v(u(l2))+8)))
	Y = i(*B(p.Add(a, v(u(l2))+9)))
	Z = Fn39695(m, l1, l0, d, j, c, h, X, Y, l3, l4, l5, b+8, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *I(p.Add(a, v(u(b))+12))
	if ab == 0 {
		goto b
	}
	if j != 0 {
		goto i
	}
	t = 0
j:
	if d != 0 {
		goto k
	}
	e = t
l:
	if h != 0 {
		goto m
	}
	w = 0
n:
	if c != 0 {
		goto o
	}
	f = w
p:
	x = i(*B(p.Add(a, v(u(l2))+11)))
	ac = i(*B(p.Add(a, v(u(l2))+10)))
	if (x|ac)&1 != 0 {
		goto q
	}
	y = 4
r:
	z = i(*B(p.Add(a, v(u(l2))+9)))
	ad = i(*B(p.Add(a, v(u(l2))+8)))
	if (z|ad)&1 != 0 {
		goto s
	}
	g = 4
t:
	if z != 1 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if ae != 2 {
		goto d
	}
	af = Fn39659(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto u
	}
	ah = i(*B(p.Add(a, v(u(l2))+11)))
	if ah != 0 {
		goto e
	}
c:
	at = *I(p.Add(a, v(u(b))+12))
	au = *I(p.Add(a, v(u(b))+8))
	D = 0
	Fn30100(m, l4+56, l5, g, at, au, f, e, c, d, D, D, l3, l6)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return s
a:
	return 0
i:
	t = 2
	goto j
k:
	e = 1
	goto l
m:
	w = 2
	goto n
o:
	f = 1
	goto p
q:
	y = 3
	goto r
s:
	g = y
	goto t
e:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	if am != 2 {
		goto c
	}
	an = Fn39660(m, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	C = l4 + 56
	ap = *I(p.Add(a, v(u(b))+12))
	Fn30100(m, C, l5, g, ap, 3, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+12))
	Fn30100(m, C, l5, g, ar, 2, f, e, c, d, 0, 1, l3, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
d:
	if x&1 == 0 {
		goto c
	}
	goto e
u:
	A = l4 + 56
	ai = *I(p.Add(a, v(u(b))+8))
	Fn30100(m, A, l5, g, 3, ai, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(b))+8))
	Fn30100(m, A, l5, g, 2, ak, f, e, c, d, 1, 0, l3, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn40415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var H, c, g, h, k, K, L, l, N, n, O, P, o, q, r, e i
	var Q, s, R, t, S, w, T, x, U, y, V, W, z, f, X, Y i
	var Z, A, C i
	var aa, ab, ac, ad, ae, af, E, ag, ah, ai, aj, ak, al, am j
	var an, F, ao, ap, G d
	H = m.G0
	c = H - 192
	m.G0 = c
	g = 8
	h = l0 + g
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ab
	k = l1 + g
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+40)) = ad
	K = Fn40916(m, c+56, c+40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if N != 0 {
		goto e
	}
	n = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = l + n
	an = Fn40918(m, c+152, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	G = an
g:
	m.G0 = c + 192
	return G
d:
	Fn34223(m, c+72, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(q)
	*I(p.Add(a, v(u(c))+104)) = q
	*I(p.Add(a, v(u(c))+100)) = o
	*I(p.Add(a, v(u(c))+96)) = o
	r = 8
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = ae
	af = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = af
	E = 0
	*J(p.Add(a, v(u(c))+88)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = E
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l3+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(c))+136)) = ah
	ai = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = ai
	aj = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+24)) = aj
	ak = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(c))+8)) = al
	e = Fn40917(m, c+152, c+24, c+r, c+136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+128)) = 0
	s = 1
h:
	R = Fn34202(m, c+112, c+96)
	a = m.M
	if R^1 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+144)) = 1
	t = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+136)) = t
	S = i(*B(p.Add(a, v(u(c))+124)))
	if S != 0 {
		goto i
	}
	w = 24
j:
	*I(p.Add(a, v(u(c))+140)) = t + w
	Fn40758(m, e, c+136, c+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+136)) = x
	U = i(*B(p.Add(a, v(u(c))+124)))
	if U != 0 {
		goto k
	}
	y = 24
l:
	*I(p.Add(a, v(u(c))+140)) = x + y
	F = Fn40759(m, c+128, c+136, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	ao = *D(p.Add(a, v(u(c))+88))
	if (s|base.F64_lt(F, ao))&1 == 0 {
		goto m
	}
	*D(p.Add(a, v(u(c))+88)) = F
	W = m.G0
	z = 16
	f = W - z
	m.G0 = f
	X = Fn29441(m, c+88, c+184, f+15)
	a = m.M
	m.G0 = f + z
	if X != 0 {
		goto c
	}
m:
	Fn34189(m, c+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	s = 0
	goto h
a:
	return d(0)
e:
	n = 0
	goto f
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if C == 0 {
		goto n
	}
	Fn40786(m, C, e)
	a = m.M
	*I(p.Add(a, v(u(e))+24)) = 0
n:
	*J(p.Add(a, v(u(e))+16)) = 0
	ap = *D(p.Add(a, v(u(c))+88))
	G = ap
	goto g
b:
	Z = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if A == 0 {
		goto o
	}
	Fn40786(m, A, e)
	a = m.M
	*I(p.Add(a, v(u(e))+24)) = 0
o:
	*J(p.Add(a, v(u(e))+16)) = 0
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
i:
	w = 0
	goto j
k:
	y = 0
	goto l
}
func Fn40585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ab, c, C, f, l, ac, ad, ae, af, ag, E, F, G, ah, ai, aj i
	var H, ak, g, n, al, o, K, am, L, h, q, an, e, ao, ap, N i
	var O, P, Q, R, aq, r, S, ar, as, at, T, au, k, s, t, w i
	var x, y, U, av, aw, ax, ay, V, W, az, aA, X, Y, aB, Z i
	var z, A, aC, aD, aE, aF, aG, aH, aa d
	var aI j
	_ = al
	ab = m.G0
	c = ab - 144
	m.G0 = c
	base.MemoryCopy(m, c+96, l0, i(48))
	base.MemoryCopy(m, c+8, l1, i(48))
	C = 0
	f = C
	l = C
c:
	ac = Fn40499(m, c+96, c+8)
	a = m.M
	if ac^1 == 0 {
		goto d
	}
	Fn40498(m, c+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	f = f + 1
	l = l + 64
	goto c
d:
	if f != 0 {
		goto e
	}
	Z = 0
f:
	m.G0 = c + 144
	return Z
b:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 0
	*J(p.Add(a, v(u(c))+80)) = 0
	if u(f) < 33554432 {
		goto g
	}
	Fn40532(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = *I(p.Add(a, v(u(c))+40))
	X = c + 80
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if Y == 0 {
		goto i
	}
	aB = *I(p.Add(a, u(X)))
	Fn9018(m, aB, Y<<6)
	a = m.M
i:
	Z = aA
	goto f
a:
	ay = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = c + 80
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if W == 0 {
		goto j
	}
	az = *I(p.Add(a, u(V)))
	Fn9018(m, az, W<<6)
	a = m.M
j:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto b
g:
	af = Fn9012(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = f
	E = 0
	*I(p.Add(a, v(u(c))+8)) = E
	*I(p.Add(a, v(u(c))+88)) = f
	*I(p.Add(a, v(u(c))+80)) = af
	*I(p.Add(a, v(u(c))+12)) = c + 80
	F = c + 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G == E {
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9018(m, G, ah<<6)
	a = m.M
k:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 129, 1))) = b(ai)
l:
	aj = Fn40499(m, l0, l1)
	a = m.M
	if aj^1 == 0 {
		goto m
	}
	H = c + 72
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+8))
	al = base.B2i32(g == n)
	if g == n {
		goto n
	}
	o = g
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = o
	if g == n {
		goto p
	}
	K = l0 + 4
q:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if am&1 != 0 {
		goto r
	}
	L = 24
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = o + L
	h = c + 96
	q = c + 72
	an = m.G0
	e = an - 80
	m.G0 = e
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 33, 1))))
	if ao != 0 {
		goto t
	}
	Fn40539(m, q, h)
	a = m.M
	ap = 1
	*B(p.Add(a, v(u(h))+33)) = b(ap)
u:
	m.G0 = e + 80
	Q = *I(p.Add(a, v(u(c))+76))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	R = *I(p.Add(a, v(u(c))+72))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	aa = d(0.5)
	*D(p.Add(a, v(u(c))+16)) = base.F64_mul(base.F64_add(aG, aH), aa)
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(base.F64_add(aF, aE), aa)
	base.MemoryCopy(m, c+24, l0, i(48))
	aq = *I(p.Add(a, v(u(c))+80))
	r = *I(p.Add(a, v(u(c))+84))
	S = aq + r<<6
	ar = *I(p.Add(a, v(u(c))+88))
	if r == ar {
		goto v
	}
	base.MemoryCopy(m, S, c+8, i(64))
	*I(p.Add(a, v(u(c))+84)) = r + 1
w:
	Fn40498(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
m:
	T = c + 72
	au = *I(p.Add(a, u(l2)))
	s = 8
	w = 0
	y = 1
	k = s
	t = w
	x = y
x:
	if u(au) <= u(k) {
		goto y
	}
	s = k << 3
	w = t + 1
	y = k
	k = s
	t = w
	x = y
	goto x
n:
	o = ak
	goto o
p:
	K = l0 + 44
	goto q
r:
	L = 0
	goto s
t:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = A
	O = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = O
	*I(p.Add(a, v(u(e))+32)) = O
	*D(p.Add(a, u(e))) = z
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = aC
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = z
	*D(p.Add(a, v(u(e))+24)) = A
	*D(p.Add(a, v(u(e))+8)) = A
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = aD
	Fn32292(m, e, e+56)
	a = m.M
	Fn29477(m, h, e)
	a = m.M
	goto u
v:
	Fn40624(m, c+92, c+80, S, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto w
z:
	U = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(c))+4)) = U
	av = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, u(c))) = U + av<<6
	aw = *I(p.Add(a, u(l2)))
	Fn40625(m, c+8, c+4, c, c+96, aw, c+72, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = i(u(x) >> 2)
	goto z
}
func Fn42432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ak, b, al, am, an, ao, X, ap, s, Y, aq, ar, t, Z, as, at i
	var w, aa, au, C, av, aw, ax, ay, az, aA, x, ab, aB, E, aC, aD i
	var aE, aF, aG, aH, y, ac, aI, aJ, z, ad, aK, aL, A, ae, aM i
	var c, B, aN, F, G, aO, aP, aQ, aR, f, aS, H, K, aT, aU, aV d
	var aW, g, aX, L, N, aY, aZ, a0, a1, h, a2, a3, O, ah, q, a4 d
	var P, Q, a5, a6, a7, a8, k, a9, ba, ai, bb, bc, e, bd, R, S d
	var be, bf, bg, bh, l, bi, T, U, bj, bk, bl, bm, n, af, aj, r d
	var bn, V, W, bo, bp, bq, br, o, ag, bs d
	var bt, bu j
	_, _, _, _ = ay, az, aF, aG
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = base.AtomicLoad32_8u(m, i(0), i(18374592))
	if al&1 != 0 {
		goto j
	}
	am = Fn8947(m, 18374592)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374584, 8))) = 4605249457297304856
	Fn8949(m, 18374592)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ap = m.G0
	s = ap - 16
	m.G0 = s
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(B))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto n
	}
	if u(Y) < 1044816030 {
		f = d(1)
		goto b
	}
	aN = Fn11982(m, B, d(0))
	a = m.M
	f = aN
b:
	m.G0 = s + 16
	ar = m.G0
	t = ar - 16
	m.G0 = t
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto o
	}
	if u(Z) < 1044816030 {
		g = d(1)
		goto c
	}
	aS = Fn11982(m, c, d(0))
	a = m.M
	g = aS
c:
	m.G0 = t + 16
	at = m.G0
	w = at - 16
	m.G0 = w
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto p
	}
	if u(aa) < 1045430272 {
		h = c
		goto d
	}
	aX = Fn11985(m, c, d(0), 0)
	a = m.M
	h = aX
d:
	m.G0 = w + 16
	switch X {
	case 0:
		goto q
	case 1:
		ai = f
		goto k
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
t:
	m.G0 = b + 32
	return
a:
	return
n:
	if !(u(Y) < 2146435072) {
		f = base.F64_sub(B, B)
		goto b
	}
	aq = Fn11984(m, B, s)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	G = *D(p.Add(a, u(s)))
	switch aq & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aO = Fn11982(m, G, F)
	a = m.M
	f = aO
	goto b
w:
	aR = Fn11985(m, G, F, 1)
	a = m.M
	f = aR
	goto b
v:
	aQ = Fn11982(m, G, F)
	a = m.M
	f = base.F64_neg(aQ)
	goto b
u:
	aP = Fn11985(m, G, F, 1)
	a = m.M
	f = base.F64_neg(aP)
	goto b
o:
	if !(u(Z) < 2146435072) {
		g = base.F64_sub(c, c)
		goto c
	}
	as = Fn11984(m, c, t)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	K = *D(p.Add(a, u(t)))
	switch as & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aT = Fn11982(m, K, H)
	a = m.M
	g = aT
	goto c
z:
	aW = Fn11985(m, K, H, 1)
	a = m.M
	g = aW
	goto c
y:
	aV = Fn11982(m, K, H)
	a = m.M
	g = base.F64_neg(aV)
	goto c
x:
	aU = Fn11985(m, K, H, 1)
	a = m.M
	g = base.F64_neg(aU)
	goto c
p:
	if !(u(aa) < 2146435072) {
		h = base.F64_sub(c, c)
		goto d
	}
	au = Fn11984(m, c, w)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	N = *D(p.Add(a, u(w)))
	switch au & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aY = Fn11985(m, N, L, 1)
	a = m.M
	h = aY
	goto d
C:
	a1 = Fn11982(m, N, L)
	a = m.M
	h = base.F64_neg(a1)
	goto d
B:
	a0 = Fn11985(m, N, L, 1)
	a = m.M
	h = base.F64_neg(a0)
	goto d
A:
	aZ = Fn11982(m, N, L)
	a = m.M
	h = aZ
	goto d
l:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(ag, bs)
	goto t
k:
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	if base.F64_lt(base.F64_abs(base.F64_add(c, bb)), d(1e-10)) == 0 {
		goto D
	}
	E = Fn41819(m, b+16, -20)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729844
	*I(p.Add(a, v(u(b))+4)) = 584429
	*I(p.Add(a, u(b))) = 247699
	Fn41820(m, E, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto E
	}
	goto l
q:
	ai = base.F64_neg(f)
	goto k
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = O
	if base.F64_le(O, d(1e-10)) == 0 {
		goto F
	}
	C = Fn41819(m, b+16, -20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729832
	*I(p.Add(a, v(u(b))+4)) = 584429
	*I(p.Add(a, u(b))) = 247699
	Fn41820(m, C, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto G
	}
	goto l
s:
	a2 = *D(p.Add(a, v(u(l0))+304))
	a3 = *D(p.Add(a, v(u(l0))+296))
	O = base.F64_add(base.F64_mul(base.F64_mul(g, a2), f), base.F64_add(base.F64_mul(a3, h), d(1)))
	goto m
r:
	O = base.F64_add(base.F64_mul(g, f), d(1))
	goto m
F:
	ah = base.F64_sqrt(base.F64_div(d(2), O))
	*D(p.Add(a, u(l5))) = ah
	q = *D(p.Add(a, u(l2)))
	aA = m.G0
	x = aA - 16
	m.G0 = x
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto H
	}
	if u(ab) < 1045430272 {
		k = q
		goto e
	}
	a4 = Fn11985(m, q, d(0), 0)
	a = m.M
	k = a4
e:
	m.G0 = x + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(g, ah), k)
	if X != 2 {
		goto I
	}
	ag = h
	goto i
G:
	ax = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 10891920
	ay = Fn8971(m, C+8)
	a = m.M
	az = Fn8959(m, C)
	a = m.M
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
H:
	if !(u(ab) < 2146435072) {
		k = base.F64_sub(q, q)
		goto e
	}
	aB = Fn11984(m, q, x)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	Q = *D(p.Add(a, u(x)))
	switch aB & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	a5 = Fn11985(m, Q, P, 1)
	a = m.M
	k = a5
	goto e
L:
	a8 = Fn11982(m, Q, P)
	a = m.M
	k = base.F64_neg(a8)
	goto e
K:
	a7 = Fn11985(m, Q, P, 1)
	a = m.M
	k = base.F64_neg(a7)
	goto e
J:
	a6 = Fn11982(m, Q, P)
	a = m.M
	k = a6
	goto e
I:
	a9 = *D(p.Add(a, v(u(l0))+304))
	ba = *D(p.Add(a, v(u(l0))+296))
	ag = base.F64_sub(base.F64_mul(a9, h), base.F64_mul(base.F64_mul(g, ba), f))
	goto i
D:
	bc = *D(p.Add(a, base.MemoryEA(m, 0, 18374584, 8)))
	e = base.F64_add(bc, base.F64_mul(c, d(-0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = e
	if X != 1 {
		goto M
	}
	aH = m.G0
	y = aH - 16
	m.G0 = y
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto N
	}
	if u(ac) < 1044816030 {
		l = d(1)
		goto f
	}
	bd = Fn11982(m, e, d(0))
	a = m.M
	l = bd
f:
	m.G0 = y + 16
	af = l
O:
	aj = base.F64_add(af, af)
	*D(p.Add(a, u(l5))) = aj
	r = *D(p.Add(a, u(l2)))
	aL = m.G0
	A = aL - 16
	m.G0 = A
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		goto P
	}
	if u(ae) < 1045430272 {
		o = r
		goto g
	}
	bn = Fn11985(m, r, d(0), 0)
	a = m.M
	o = bn
g:
	m.G0 = A + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(aj, o)
	ag = ai
	goto i
E:
	aE = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 10891920
	aF = Fn8971(m, E+8)
	a = m.M
	aG = Fn8959(m, E)
	a = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
M:
	aJ = m.G0
	z = aJ - 16
	m.G0 = z
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto Q
	}
	if u(ad) < 1045430272 {
		n = e
		goto h
	}
	bi = Fn11985(m, e, d(0), 0)
	a = m.M
	n = bi
h:
	m.G0 = z + 16
	af = n
	goto O
N:
	if !(u(ac) < 2146435072) {
		l = base.F64_sub(e, e)
		goto f
	}
	aI = Fn11984(m, e, y)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	S = *D(p.Add(a, u(y)))
	switch aI & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	be = Fn11982(m, S, R)
	a = m.M
	l = be
	goto f
T:
	bh = Fn11985(m, S, R, 1)
	a = m.M
	l = bh
	goto f
S:
	bg = Fn11982(m, S, R)
	a = m.M
	l = base.F64_neg(bg)
	goto f
R:
	bf = Fn11985(m, S, R, 1)
	a = m.M
	l = base.F64_neg(bf)
	goto f
Q:
	if !(u(ad) < 2146435072) {
		n = base.F64_sub(e, e)
		goto h
	}
	aK = Fn11984(m, e, z)
	a = m.M
	T = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	U = *D(p.Add(a, u(z)))
	switch aK & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	bj = Fn11985(m, U, T, 1)
	a = m.M
	n = bj
	goto h
W:
	bm = Fn11982(m, U, T)
	a = m.M
	n = base.F64_neg(bm)
	goto h
V:
	bl = Fn11985(m, U, T, 1)
	a = m.M
	n = base.F64_neg(bl)
	goto h
U:
	bk = Fn11982(m, U, T)
	a = m.M
	n = bk
	goto h
P:
	if !(u(ae) < 2146435072) {
		o = base.F64_sub(r, r)
		goto g
	}
	aM = Fn11984(m, r, A)
	a = m.M
	V = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	W = *D(p.Add(a, u(A)))
	switch aM & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	bo = Fn11985(m, W, V, 1)
	a = m.M
	o = bo
	goto g
Z:
	br = Fn11982(m, W, V)
	a = m.M
	o = base.F64_neg(br)
	goto g
Y:
	bq = Fn11985(m, W, V, 1)
	a = m.M
	o = base.F64_neg(bq)
	goto g
X:
	bp = Fn11982(m, W, V)
	a = m.M
	o = bp
	goto g
}
func Fn42489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ar, b, as, at, au, av, aw, ax, ay, az, C, aA, aB, aC, aD, aE i
	var t, aF, w, O, aG, aH, x, P, aI, E, aJ, aK, aL, aM, aN, y i
	var aO, c, V, W, X, h, Y, f, Z, q, aa, ab, z, ac, Q, ad d
	var ae, F, R, aP, aQ, af, A, aR, G, H, aS, aT, aU, aV, n, r d
	var aW, K, L, aX, aY, aZ, a0, o, e, ag, ah, ai, l, aj, g, ak d
	var s, al, am, B, an, S, ao, ap, N, aq d
	var a1, T, a2, U j
	_, _, _, _ = aD, aE, aM, aN
	ar = m.G0
	b = ar - 32
	m.G0 = b
	as = base.AtomicLoad32_8u(m, i(0), i(18374992))
	if as&1 != 0 {
		goto f
	}
	at = Fn8947(m, 18374992)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374984, 8))) = 4609753056924675352
	Fn8949(m, 18374992)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = base.AtomicLoad32_8u(m, i(0), i(18375008))
	if aw&1 != 0 {
		goto g
	}
	ax = Fn8947(m, 18375008)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375000, 8))) = 4604180019048437077
	Fn8949(m, 18375008)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_div(aO, d(3.401680257083045))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	V = base.F64_abs(c)
	if base.F64_ge(V, d(1)) == 0 {
		goto l
	}
	if base.F64_gt(V, d(1.0000001)) == 0 {
		goto m
	}
	C = Fn41819(m, b+16, -20)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729691
	*I(p.Add(a, v(u(b))+4)) = 578563
	*I(p.Add(a, u(b))) = 243812
	Fn41820(m, C, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto n
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*D(p.Add(a, u(l5))) = R
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aQ = *D(p.Add(a, base.MemoryEA(m, 0, 18375000, 8)))
	af = base.F64_mul(R, d(3))
	*D(p.Add(a, u(l5))) = af
	A = base.F64_mul(af, aQ)
	aF = m.G0
	w = aF - 16
	m.G0 = w
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(A))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto p
	}
	if u(O) < 1044816030 {
		n = d(1)
		goto b
	}
	aR = Fn11982(m, A, d(0))
	a = m.M
	n = aR
b:
	m.G0 = w + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(aP, base.F64_mul(base.F64_add(base.F64_add(n, n), d(-1)), d(0.9258200997725514)))
	r = *D(p.Add(a, u(l5)))
	aH = m.G0
	x = aH - 16
	m.G0 = x
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto q
	}
	if u(P) < 1045430272 {
		o = r
		goto c
	}
	aW = Fn11985(m, r, d(0), 0)
	a = m.M
	o = aW
c:
	m.G0 = x + 16
	e = base.F64_div(o, d(0.9525793444156804))
	*D(p.Add(a, u(l5))) = e
	ag = base.F64_abs(e)
	if base.F64_ge(ag, d(1)) == 0 {
		goto r
	}
	if base.F64_gt(ag, d(1.0000001)) == 0 {
		goto s
	}
	E = Fn41819(m, b+16, -20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729701
	*I(p.Add(a, v(u(b))+4)) = 578563
	*I(p.Add(a, u(b))) = 243812
	Fn41820(m, E, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto t
	}
	goto o
l:
	T = base.I64_reinterpret_f64(c)
	t = base.I32_wrap_i64(j(v(T)>>32)) & 2147483647
	if u(t) < 1072693248 {
		goto u
	}
	if t+-1072693248|base.I32_wrap_i64(T) != 0 {
		goto v
	}
	F = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
d:
	R = F
	goto h
m:
	W = *D(p.Add(a, base.MemoryEA(m, 0, 18374984, 8)))
	if base.F64_lt(c, d(0)) != 0 {
		goto w
	}
	X = W
x:
	R = X
	goto h
n:
	aC = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 10891920
	aD = Fn8971(m, C+8)
	a = m.M
	aE = Fn8959(m, C)
	a = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
w:
	X = base.F64_neg(W)
	goto x
u:
	if 1071644671 < u(t) {
		goto y
	}
	if u(t+-1048576) < 1044381696 {
		ae = c
		goto i
	}
	h = base.F64_mul(c, c)
	F = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto d
v:
	F = base.F64_div(d(0), base.F64_sub(c, c))
	goto d
i:
	F = ae
	goto d
y:
	Y = d(1)
	f = base.F64_mul(base.F64_sub(Y, base.F64_abs(c)), d(0.5))
	Z = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), Y))
	q = base.F64_sqrt(f)
	if u(t) < 1072640819 {
		goto z
	}
	aa = base.F64_add(base.F64_mul(q, Z), q)
	Q = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aa, aa), d(-6.123233995736766e-17)))
A:
	if T < 0 {
		goto B
	}
	ad = Q
C:
	ae = ad
	goto i
z:
	ab = d(0.7853981633974483)
	z = base.F64_reinterpret_i64(base.I64_reinterpret_f64(q) & -4294967296)
	ac = base.F64_div(base.F64_sub(f, base.F64_mul(z, z)), base.F64_add(q, z))
	Q = base.F64_add(base.F64_sub(base.F64_sub(ab, base.F64_add(z, z)), base.F64_sub(base.F64_mul(base.F64_add(q, q), Z), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ac, ac)))), ab)
	goto A
B:
	ad = base.F64_neg(Q)
	goto C
p:
	if !(u(O) < 2146435072) {
		n = base.F64_sub(A, A)
		goto b
	}
	aG = Fn11984(m, A, w)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	H = *D(p.Add(a, u(w)))
	switch aG & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	aS = Fn11982(m, H, G)
	a = m.M
	n = aS
	goto b
F:
	aV = Fn11985(m, H, G, 1)
	a = m.M
	n = aV
	goto b
E:
	aU = Fn11982(m, H, G)
	a = m.M
	n = base.F64_neg(aU)
	goto b
D:
	aT = Fn11985(m, H, G, 1)
	a = m.M
	n = base.F64_neg(aT)
	goto b
q:
	if !(u(P) < 2146435072) {
		o = base.F64_sub(r, r)
		goto c
	}
	aI = Fn11984(m, r, x)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	L = *D(p.Add(a, u(x)))
	switch aI & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	aX = Fn11985(m, L, K, 1)
	a = m.M
	o = aX
	goto c
I:
	a0 = Fn11982(m, L, K)
	a = m.M
	o = base.F64_neg(a0)
	goto c
H:
	aZ = Fn11985(m, L, K, 1)
	a = m.M
	o = base.F64_neg(aZ)
	goto c
G:
	aY = Fn11982(m, L, K)
	a = m.M
	o = aY
	goto c
j:
	*D(p.Add(a, u(l5))) = aq
	m.G0 = b + 32
	return
r:
	U = base.I64_reinterpret_f64(e)
	y = base.I32_wrap_i64(j(v(U)>>32)) & 2147483647
	if u(y) < 1072693248 {
		goto J
	}
	if y+-1072693248|base.I32_wrap_i64(U) != 0 {
		goto K
	}
	N = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	aq = N
	goto j
s:
	ah = *D(p.Add(a, k[20]))
	if base.F64_lt(e, d(0)) != 0 {
		goto L
	}
	ai = ah
M:
	aq = ai
	goto j
t:
	aL = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 10891920
	aM = Fn8971(m, E+8)
	a = m.M
	aN = Fn8959(m, E)
	a = m.M
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
L:
	ai = base.F64_neg(ah)
	goto M
J:
	if 1071644671 < u(y) {
		goto N
	}
	if u(y+-1048576) < 1044381696 {
		ap = e
		goto k
	}
	l = base.F64_mul(e, e)
	N = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto e
K:
	N = base.F64_div(d(0), base.F64_sub(e, e))
	goto e
k:
	N = ap
	goto e
N:
	aj = d(1)
	g = base.F64_mul(base.F64_sub(aj, base.F64_abs(e)), d(0.5))
	ak = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aj))
	s = base.F64_sqrt(g)
	if u(y) < 1072640819 {
		goto O
	}
	al = base.F64_add(base.F64_mul(s, ak), s)
	S = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(al, al), d(-6.123233995736766e-17)))
P:
	if U < 0 {
		goto Q
	}
	ao = S
R:
	ap = ao
	goto k
O:
	am = d(0.7853981633974483)
	B = base.F64_reinterpret_i64(base.I64_reinterpret_f64(s) & -4294967296)
	an = base.F64_div(base.F64_sub(g, base.F64_mul(B, B)), base.F64_add(s, B))
	S = base.F64_add(base.F64_sub(base.F64_sub(am, base.F64_add(B, B)), base.F64_sub(base.F64_mul(base.F64_add(s, s), ak), base.F64_sub(d(6.123233995736766e-17), base.F64_add(an, an)))), am)
	goto P
Q:
	ao = base.F64_neg(S)
	goto R
}
func Fn42663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, s, aR, aS, aT, aU, aV, H, aW, aX, aY, aZ, a0, ah, K, L i
	var z, Y, ai, aj, N, A, O i
	var x, B, t, b, a1, Z, ak, o, al, k, am, an, ao, e, aa, P d
	var ap, aq, C, ar, q, as, l, at, au, av, f, ab, Q, aw, ax, E d
	var ay, a2, a3, ac, a4, a5, az, aA, c, aB, aC, aD, aE, r, aF, g d
	var aG, y, aH, aI, F, aJ, ad, aK, aL, R, S, T, U, w, h, aM d
	var aN, aO, a6, a7, a8, G, a9, ae, n, V d
	var ba, W, X, af, aP, ag j
	_, _ = aZ, a0
	aQ = m.G0
	s = aQ - 32
	m.G0 = s
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aR = base.AtomicLoad32_8u(m, i(0), i(18375568))
	if aR&1 != 0 {
		goto h
	}
	aS = Fn8947(m, 18375568)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375560, 8))) = 4609753056924675352
	Fn8949(m, 18375568)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
h:
	t = Fn33775(m, B, x)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if base.F64_gt(t, d(1)) == 0 {
		b = t
		goto i
	}
	if base.F64_gt(base.F64_add(t, d(-1)), d(1e-10)) == 0 {
		b = d(1)
		goto i
	}
	H = Fn41819(m, s+16, -20)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = 429496729730
	*I(p.Add(a, v(u(s))+4)) = 571496
	*I(p.Add(a, u(s))) = 244066
	Fn41820(m, H, s)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
i:
	if base.F64_le(base.F64_abs(t), d(1e-10)) == 0 {
		goto q
	}
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = a1
	V = d(0)
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = V
	m.G0 = s + 32
	return
p:
	aY = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 10891920
	aZ = Fn8971(m, H+8)
	a = m.M
	a0 = Fn8959(m, H)
	a = m.M
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto b
q:
	Z = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(b, b)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	switch ah {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		w = x
		h = B
	}
v:
	if ah&-2 != 2 {
		goto j
	}
	aM = d(0)
	if base.F64_ne(w, aM) != 0 {
		goto j
	}
	if base.F64_eq(h, d(0)) != 0 {
		V = aM
		goto f
	}
	aN = *D(p.Add(a, base.MemoryEA(m, 0, 18375560, 8)))
	if base.F64_lt(h, d(0)) != 0 {
		goto w
	}
	aO = aN
x:
	V = aO
	goto f
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = U
	w = S
	h = T
	goto v
k:
	aB = base.F64_mul(t, aA)
	aC = base.F64_mul(B, az)
	if base.F64_ge(base.F64_abs(c), d(1)) == 0 {
		goto y
	}
	aD = *D(p.Add(a, base.MemoryEA(m, 0, 18375560, 8)))
	if base.F64_lt(c, d(0)) != 0 {
		goto z
	}
	aE = aD
A:
	S = aB
	T = aC
	U = aE
	goto c
u:
	a2 = *D(p.Add(a, v(u(l0))+296))
	a3 = *D(p.Add(a, v(u(l0))+304))
	ac = base.F64_add(base.F64_mul(Z, a2), base.F64_div(base.F64_mul(base.F64_mul(x, b), a3), t))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ac
	a4 = *D(p.Add(a, v(u(l0))+296))
	a5 = *D(p.Add(a, v(u(l0))+304))
	az = base.F64_mul(b, a5)
	aA = base.F64_sub(Z, base.F64_mul(a4, ac))
	c = ac
	goto k
t:
	ay = base.F64_div(base.F64_mul(x, b), t)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ay
	az = b
	aA = Z
	c = ay
	goto k
s:
	X = base.I64_reinterpret_f64(b)
	L = base.I32_wrap_i64(j(v(X)>>32)) & 2147483647
	if u(L) < 1072693248 {
		goto B
	}
	if L+-1072693248|base.I32_wrap_i64(X) != 0 {
		goto C
	}
	if -1 < X {
		goto D
	}
	ar = d(3.141592653589793)
E:
	E = ar
d:
	S = x
	T = B
	U = base.F64_neg(E)
	goto c
r:
	W = base.I64_reinterpret_f64(b)
	K = base.I32_wrap_i64(j(v(W)>>32)) & 2147483647
	if u(K) < 1072693248 {
		goto F
	}
	if K+-1072693248|base.I32_wrap_i64(W) != 0 {
		goto G
	}
	if -1 < W {
		goto H
	}
	ak = d(3.141592653589793)
I:
	C = ak
e:
	S = base.F64_neg(x)
	T = B
	U = C
	goto c
F:
	if 1071644671 < u(K) {
		goto J
	}
	if u(K) < 1012924417 {
		aq = d(1.5707963267948966)
		goto l
	}
	o = base.F64_mul(b, b)
	C = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), b), d(1.5707963267948966))
	goto e
G:
	C = base.F64_div(d(0), base.F64_sub(b, b))
	goto e
H:
	ak = d(0)
	goto I
l:
	C = aq
	goto e
J:
	if !(-1 < W) {
		al = d(1)
		k = base.F64_mul(base.F64_add(b, al), d(0.5))
		am = base.F64_sqrt(k)
		an = base.F64_sub(d(1.5707963267948966), base.F64_add(am, base.F64_add(base.F64_mul(am, base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), al))), d(-6.123233995736766e-17))))
		C = base.F64_add(an, an)
		goto e
	}
	ao = d(1)
	e = base.F64_mul(base.F64_sub(ao, b), d(0.5))
	aa = base.F64_sqrt(e)
	P = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aa) & -4294967296)
	ap = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ao)), aa), base.F64_div(base.F64_sub(e, base.F64_mul(P, P)), base.F64_add(aa, P))), P)
	aq = base.F64_add(ap, ap)
	goto l
B:
	if 1071644671 < u(L) {
		goto K
	}
	if u(L) < 1012924417 {
		ax = d(1.5707963267948966)
		goto m
	}
	q = base.F64_mul(b, b)
	E = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), b), d(1.5707963267948966))
	goto d
C:
	E = base.F64_div(d(0), base.F64_sub(b, b))
	goto d
D:
	ar = d(0)
	goto E
m:
	E = ax
	goto d
K:
	if !(-1 < X) {
		as = d(1)
		l = base.F64_mul(base.F64_add(b, as), d(0.5))
		at = base.F64_sqrt(l)
		au = base.F64_sub(d(1.5707963267948966), base.F64_add(at, base.F64_add(base.F64_mul(at, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), as))), d(-6.123233995736766e-17))))
		E = base.F64_add(au, au)
		goto d
	}
	av = d(1)
	f = base.F64_mul(base.F64_sub(av, b), d(0.5))
	ab = base.F64_sqrt(f)
	Q = base.F64_reinterpret_i64(base.I64_reinterpret_f64(ab) & -4294967296)
	aw = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), av)), ab), base.F64_div(base.F64_sub(f, base.F64_mul(Q, Q)), base.F64_add(ab, Q))), Q)
	ax = base.F64_add(aw, aw)
	goto m
y:
	af = base.I64_reinterpret_f64(c)
	z = base.I32_wrap_i64(j(v(af)>>32)) & 2147483647
	if u(z) < 1072693248 {
		goto L
	}
	if z+-1072693248|base.I32_wrap_i64(af) != 0 {
		goto M
	}
	R = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
g:
	S = aB
	T = aC
	U = R
	goto c
z:
	aE = base.F64_neg(aD)
	goto A
L:
	if 1071644671 < u(z) {
		goto N
	}
	if u(z+-1048576) < 1044381696 {
		aL = c
		goto n
	}
	r = base.F64_mul(c, c)
	R = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto g
M:
	R = base.F64_div(d(0), base.F64_sub(c, c))
	goto g
n:
	R = aL
	goto g
N:
	aF = d(1)
	g = base.F64_mul(base.F64_sub(aF, base.F64_abs(c)), d(0.5))
	aG = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aF))
	y = base.F64_sqrt(g)
	if u(z) < 1072640819 {
		goto O
	}
	aH = base.F64_add(base.F64_mul(y, aG), y)
	ad = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aH, aH), d(-6.123233995736766e-17)))
P:
	if af < 0 {
		goto Q
	}
	aK = ad
R:
	aL = aK
	goto n
O:
	aI = d(0.7853981633974483)
	F = base.F64_reinterpret_i64(base.I64_reinterpret_f64(y) & -4294967296)
	aJ = base.F64_div(base.F64_sub(g, base.F64_mul(F, F)), base.F64_add(y, F))
	ad = base.F64_add(base.F64_sub(base.F64_sub(aI, base.F64_add(F, F)), base.F64_sub(base.F64_mul(base.F64_add(y, y), aG), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aJ, aJ)))), aI)
	goto P
Q:
	aK = base.F64_neg(ad)
	goto R
j:
	if base.F64_eq(w, w)&base.F64_eq(h, h) != 0 {
		goto S
	}
	n = base.F64_add(h, w)
a:
	V = n
	goto f
w:
	aO = base.F64_neg(aN)
	goto x
S:
	aP = base.I64_reinterpret_f64(w)
	Y = base.I32_wrap_i64(j(v(aP) >> 32))
	ai = base.I32_wrap_i64(aP)
	if Y+-1072693248|ai == 0 {
		a6 = Fn11980(m, h)
		a = m.M
		n = a6
		goto a
	}
	aj = i(u(Y)>>30) & 2
	ag = base.I64_reinterpret_f64(h)
	N = aj | base.I32_wrap_i64(j(v(ag)>>63))
	A = base.I32_wrap_i64(j(v(ag)>>32)) & 2147483647
	if A|base.I32_wrap_i64(ag) != 0 {
		goto T
	}
	switch N {
	default:
		ae = h
	case 2:
		goto U
	case 3:
		goto V
	}
o:
	n = ae
	goto a
T:
	O = Y & 2147483647
	if O|ai != 0 {
		goto W
	}
	n = base.F64_copysign(d(1.5707963267948966), h)
	goto a
V:
	n = d(-3.141592653589793)
	goto a
U:
	n = d(3.141592653589793)
	goto a
W:
	if O != 2146435072 {
		goto X
	}
	if A == 2146435072 {
		a7 = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826144, 8)))
		n = a7
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826176, 8)))
	ae = a9
	goto o
X:
	if A == 2146435072 {
		goto Y
	}
	if u(A) <= u(O+67108864) {
		goto Z
	}
Y:
	n = base.F64_copysign(d(1.5707963267948966), h)
	goto a
Z:
	if aj == 0 {
		goto aa
	}
	if u(A+67108864) < u(O) {
		G = d(0)
		goto ab
	}
aa:
	a8 = Fn11980(m, base.F64_abs(base.F64_div(h, w)))
	a = m.M
	G = a8
ab:
	switch N {
	default:
		ae = G
		goto o
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
	}
	n = base.F64_add(base.F64_add(G, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ad:
	n = base.F64_sub(d(3.141592653589793), base.F64_add(G, d(-1.2246467991473532e-16)))
	goto a
ac:
	n = base.F64_neg(G)
	goto a
}
func Fn42747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, G, V, W, ak, q, H, al, am, r, K, an, X, Y, Z i
	var aa, L, N, ao, s, O, ap, aq, t, P, ar, w, as, at, au, av i
	var aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, ab, Q, k, aG, f, aH, aI d
	var aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, R, aS, S, ac, e, aT d
	var x, y, aU, aV, aW, aX, g, aY, z, A, aZ, a0, a1, a2, l, ad d
	var a3, a4, ae, a5, a6, T, af, U, a7, ag, ah, c, ai, a8, a9, B d
	var C, ba, bb, bc, bd, h, be, E, F, bf, bg, bh, bi, n d
	var bj j
	_, _ = av, aw
	aj = m.G0
	b = aj - 48
	m.G0 = b
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8)))
	ay = *D(p.Add(a, v(u(l0))+456))
	az = *D(p.Add(a, v(u(l0))+464))
	aA = *D(p.Add(a, v(u(l0))+448))
	aB = *D(p.Add(a, v(u(l0))+440))
	aC = *D(p.Add(a, v(u(l0))+432))
	aD = *D(p.Add(a, v(u(l0))+424))
	aE = *D(p.Add(a, v(u(l0))+416))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	Q = base.F64_div(aF, ab)
	k = base.F64_mul(Q, Q)
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = base.F64_div(aG, ab)
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	aI = *D(p.Add(a, v(u(l0))+520))
	aJ = *D(p.Add(a, v(u(l0))+504))
	aK = *D(p.Add(a, v(u(l0))+544))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 8)))
	aM = *D(p.Add(a, v(u(l0))+528))
	aN = *D(p.Add(a, v(u(l0))+512))
	aO = *D(p.Add(a, v(u(l0))+496))
	aP = *D(p.Add(a, v(u(l0))+480))
	o = base.F64_mul(f, f)
	aQ = *D(p.Add(a, v(u(l0))+536))
	aR = *D(p.Add(a, v(u(l0))+488))
	R = d(1)
	aS = *D(p.Add(a, v(u(l0))+296))
	S = base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_sub(base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, aH), aI)), aJ), base.F64_mul(k, aK))), base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(f, aL), aM)), aN)), aO)), aP))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(o, base.F64_sub(base.F64_mul(o, aQ), aR)), R)), aS))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = S
	G = l0 + 568
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 8)))
	V = -21
	e = S
f:
	W = V + 1
	if W == 0 {
		goto g
	}
	ak = m.G0
	q = ak - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto h
	}
	if u(H) < 1045430272 {
		g = e
		goto a
	}
	aT = Fn11985(m, e, d(0), 0)
	a = m.M
	g = aT
a:
	m.G0 = q + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = g
	am = m.G0
	r = am - 16
	m.G0 = r
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto i
	}
	if u(K) < 1044816030 {
		l = d(1)
		goto b
	}
	aY = Fn11982(m, e, d(0))
	a = m.M
	l = aY
b:
	m.G0 = r + 16
	*D(p.Add(a, v(u(b))+16)) = l
	ad = base.F64_sub(d(1), base.F64_mul(g, base.F64_mul(ac, g)))
	X = 16
	Y = l0 + 576
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 176, 4)))
	aa = Z << 3
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(G+aa+X)), 0, 8)))
	ae = *D(p.Add(a, u(G)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	af = base.F64_mul(T, T)
	L = Z
	N = Y + aa
	U = a4
j:
	if L == 0 {
		goto k
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	L = L + -1
	N = N + -8
	U = base.F64_add(base.F64_mul(af, U), a7)
	goto j
g:
	w = Fn41819(m, b+16, -17)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	*J(p.Add(a, v(u(b))+8)) = 356482285713
	*I(p.Add(a, v(u(b))+4)) = 561057
	*I(p.Add(a, u(b))) = 242245
	Fn41820(m, w, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	ai = d(1)
	a8 = *D(p.Add(a, v(u(l1))+24))
	ao = m.G0
	s = ao - 16
	m.G0 = s
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto n
	}
	if u(O) < 1045430272 {
		h = c
		goto c
	}
	a9 = Fn11985(m, c, d(0), 0)
	a = m.M
	h = a9
c:
	m.G0 = s + 16
	aq = m.G0
	t = aq - 16
	m.G0 = t
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto o
	}
	if u(P) < 1044816030 {
		n = d(1)
		goto d
	}
	be = Fn11982(m, c, d(0))
	a = m.M
	n = be
d:
	m.G0 = t + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(base.F64_mul(Q, base.F64_add(base.F64_mul(o, base.F64_sub(base.F64_mul(ay, o), base.F64_mul(base.F64_mul(k, ax), f))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(base.F64_mul(az, base.F64_neg(k)), f), base.F64_add(base.F64_mul(aA, o), base.F64_sub(base.F64_add(base.F64_mul(aC, f), aD), base.F64_mul(aB, k))))), base.F64_sub(ai, base.F64_mul(aE, o))))), base.F64_sqrt(base.F64_sub(ai, base.F64_mul(base.F64_mul(a8, h), h)))), n)
	m.G0 = b + 48
	return
h:
	if !(u(H) < 2146435072) {
		g = base.F64_sub(e, e)
		goto a
	}
	al = Fn11984(m, e, q)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	y = *D(p.Add(a, u(q)))
	switch al & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	aU = Fn11985(m, y, x, 1)
	a = m.M
	g = aU
	goto a
r:
	aX = Fn11982(m, y, x)
	a = m.M
	g = base.F64_neg(aX)
	goto a
q:
	aW = Fn11985(m, y, x, 1)
	a = m.M
	g = base.F64_neg(aW)
	goto a
p:
	aV = Fn11982(m, y, x)
	a = m.M
	g = aV
	goto a
i:
	if !(u(K) < 2146435072) {
		l = base.F64_sub(e, e)
		goto b
	}
	an = Fn11984(m, e, r)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	A = *D(p.Add(a, u(r)))
	switch an & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	aZ = Fn11982(m, A, z)
	a = m.M
	l = aZ
	goto b
u:
	a2 = Fn11985(m, A, z, 1)
	a = m.M
	l = a2
	goto b
t:
	a1 = Fn11982(m, A, z)
	a = m.M
	l = base.F64_neg(a1)
	goto b
s:
	a0 = Fn11985(m, A, z, 1)
	a = m.M
	l = base.F64_neg(a0)
	goto b
v:
	ah = base.F64_mul(base.F64_div(R, base.F64_sub(R, ac)), base.F64_mul(base.F64_mul(ad, base.F64_sqrt(ad)), base.F64_sub(base.F64_add(base.F64_mul(ag, U), base.F64_sub(base.F64_mul(a5, a3), base.F64_div(base.F64_mul(ae, ag), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(ae, af)))))), S)))
	c = base.F64_sub(e, ah)
	*D(p.Add(a, v(u(b))+32)) = c
	if base.F64_lt(base.F64_abs(ah), d(1e-14)) == 0 {
		V = W
		e = c
		goto f
	}
	goto m
k:
	ag = base.F64_mul(T, a6)
	goto v
n:
	if !(u(O) < 2146435072) {
		h = base.F64_sub(c, c)
		goto c
	}
	ap = Fn11984(m, c, s)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	C = *D(p.Add(a, u(s)))
	switch ap & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	ba = Fn11985(m, C, B, 1)
	a = m.M
	h = ba
	goto c
y:
	bd = Fn11982(m, C, B)
	a = m.M
	h = base.F64_neg(bd)
	goto c
x:
	bc = Fn11985(m, C, B, 1)
	a = m.M
	h = base.F64_neg(bc)
	goto c
w:
	bb = Fn11982(m, C, B)
	a = m.M
	h = bb
	goto c
o:
	if !(u(P) < 2146435072) {
		n = base.F64_sub(c, c)
		goto d
	}
	ar = Fn11984(m, c, t)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	F = *D(p.Add(a, u(t)))
	switch ar & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	bf = Fn11982(m, F, E)
	a = m.M
	n = bf
	goto d
B:
	bi = Fn11985(m, F, E, 1)
	a = m.M
	n = bi
	goto d
A:
	bh = Fn11982(m, F, E)
	a = m.M
	n = base.F64_neg(bh)
	goto d
z:
	bg = Fn11985(m, F, E, 1)
	a = m.M
	n = base.F64_neg(bg)
	goto d
e:
	return
l:
	au = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 10891920
	av = Fn8971(m, w+8)
	a = m.M
	aw = Fn8959(m, w)
	a = m.M
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto e
}
func Fn42907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, A, L, c, N, f, O, B, P, Q, R, T, U, V, W i
	var X, Y, q, Z, aa, ab, ac, ad, r, ae, af, ag, ah, ai, g, aj i
	var ak, al, am, an, ao, ap, aq, ar, h, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, n, y, aF, aG, o, z, aH i
	var aI, aJ, aK, aL, aM, aN, aO j
	var C, aP, e, E, aQ, s, t, aR, aS, aT, aU, k, aV, w, x, aW d
	var aX, aY, aZ, l, F, G, H d
	_, _, _, _, _ = ac, ad, ah, ai, az
	K = m.G0
	b = K - 32
	m.G0 = b
	A = Fn9012(m, 328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	c = Fn41958(m, A, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10974404
	f = Fn9646(m, b+16, 298090)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	B = c + 320
	P = Fn41895(m, l1, f, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto g
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
g:
	if P == 0 {
		goto h
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	if base.F64_le(C, d(0)) != 0 {
		goto i
	}
	if base.F64_gt(C, d(1)) == 0 {
		goto j
	}
i:
	q = Fn41819(m, b+16, -40)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 390842024032
	*I(p.Add(a, v(u(b))+4)) = 568143
	*I(p.Add(a, u(b))) = 247947
	Fn41820(m, q, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aB {
		goto n
	}
	aC = *I(p.Add(a, u(h)))
	aD = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
n:
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, u(c))) = 10974404
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 8)))
	aE = m.G0
	n = aE - 16
	m.G0 = n
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto o
	}
	if u(y) < 1045430272 {
		k = e
		goto b
	}
	aQ = Fn11985(m, e, d(0), 0)
	a = m.M
	k = aQ
b:
	m.G0 = n + 16
	aG = m.G0
	o = aG - 16
	m.G0 = o
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto p
	}
	if u(z) < 1044816030 {
		l = d(1)
		goto c
	}
	aV = Fn11982(m, e, d(0))
	a = m.M
	l = aV
c:
	m.G0 = o + 16
	F = d(1)
	G = base.F64_mul(k, E)
	H = base.F64_div(l, base.F64_sqrt(base.F64_sub(F, base.F64_mul(G, G))))
	*D(p.Add(a, v(u(c))+296)) = H
	*D(p.Add(a, v(u(c))+304)) = base.F64_div(F, base.F64_mul(E, H))
	m.G0 = b + 32
	return c
d:
	aA = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, A, 328)
	a = m.M
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
e:
	return 0
a:
	ay = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	az = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto d
f:
	R = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < T {
		goto q
	}
	U = *I(p.Add(a, u(f)))
	V = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
j:
	g = Fn9646(m, b+16, 239128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aP = Fn41896(m, l1, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = base.F64_div(aP, d(3))
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ap {
		goto s
	}
	aq = *I(p.Add(a, u(g)))
	ar = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
s:
	h = Fn9646(m, b+16, 543483)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = Fn41900(m, l1, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto t
	}
	goto m
h:
	r = Fn41819(m, b+16, -40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 373662154850
	*I(p.Add(a, v(u(b))+4)) = 568143
	*I(p.Add(a, u(b))) = 247947
	Fn41820(m, r, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto u
	}
	goto l
k:
	ab = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10891920
	ac = Fn8971(m, q+8)
	a = m.M
	ad = Fn8959(m, q)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
u:
	ag = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10891920
	ah = Fn8971(m, r+8)
	a = m.M
	ai = Fn8959(m, r)
	a = m.M
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
r:
	al = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto v
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
t:
	au = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < av {
		goto w
	}
	aw = *I(p.Add(a, u(h)))
	ax = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
o:
	if !(u(y) < 2146435072) {
		k = base.F64_sub(e, e)
		goto b
	}
	aF = Fn11984(m, e, n)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	t = *D(p.Add(a, u(n)))
	switch aF & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aR = Fn11985(m, t, s, 1)
	a = m.M
	k = aR
	goto b
z:
	aU = Fn11982(m, t, s)
	a = m.M
	k = base.F64_neg(aU)
	goto b
y:
	aT = Fn11985(m, t, s, 1)
	a = m.M
	k = base.F64_neg(aT)
	goto b
x:
	aS = Fn11982(m, t, s)
	a = m.M
	k = aS
	goto b
p:
	if !(u(z) < 2146435072) {
		l = base.F64_sub(e, e)
		goto c
	}
	aH = Fn11984(m, e, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch aH & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aW = Fn11982(m, x, w)
	a = m.M
	l = aW
	goto c
C:
	aZ = Fn11985(m, x, w, 1)
	a = m.M
	l = aZ
	goto c
B:
	aY = Fn11982(m, x, w)
	a = m.M
	l = base.F64_neg(aY)
	goto c
A:
	aX = Fn11985(m, x, w, 1)
	a = m.M
	l = base.F64_neg(aX)
	goto c
}
func Fn42944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, K, L, N, O, P, Q, R, S i
	var k, r, s, t, g, T, w, x, y, z, c, l, b, e, n, f d
	var h, A, o, B, C, E, F, G, H, j, U, V, W, X, q d
	I = base.AtomicLoad32_8u(m, i(0), i(18376352))
	if I&1 != 0 {
		goto b
	}
	K = Fn8947(m, 18376352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376344, 8))) = 4609753056924675352
	Fn8949(m, 18376352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = base.AtomicLoad32_8u(m, i(0), i(18376368))
	if O&1 != 0 {
		goto c
	}
	P = Fn8947(m, 18376368)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376360, 8))) = 4603909380684499075
	Fn8949(m, 18376368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	s = base.F64_abs(r)
	if base.F64_lt(s, d(1e-10)) == 0 {
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
	q = d(0)
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = q
f:
	return
a:
	return
e:
	t = base.F64_abs(k)
	if base.F64_lt(t, d(1e-10)) != 0 {
		goto g
	}
	S = 0
	g = *D(p.Add(a, base.MemoryEA(m, 0, 18376344, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(s, g)), d(1e-10)) == S {
		goto h
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	T = *D(p.Add(a, u(l3)))
	q = T
	goto d
h:
	w = *D(p.Add(a, base.MemoryEA(m, 0, 18376360, 8)))
	x = base.F64_mul(k, w)
	y = base.F64_add(x, base.F64_div(d(1), x))
	z = base.F64_sqrt(base.F64_add(base.F64_mul(y, y), d(-4)))
	if base.F64_lt(t, g) != 0 {
		goto i
	}
	c = z
j:
	l = base.F64_mul(r, w)
	b = base.F64_abs(l)
	e = base.F64_mul(l, l)
	n = d(-1)
	f = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(b, base.F64_sub(d(8), base.F64_mul(b, base.F64_add(e, d(2))))), d(-5)), d(0.5)), base.F64_mul(e, base.F64_add(b, n)))
	h = base.F64_mul(f, f)
	A = base.F64_add(b, f)
	o = base.F64_mul(A, A)
	B = base.F64_mul(c, c)
	C = d(1)
	E = base.F64_add(base.F64_mul(f, d(3)), b)
	F = d(4)
	G = base.F64_mul(h, F)
	H = base.F64_sqrt(base.F64_add(base.F64_mul(o, base.F64_add(base.F64_add(base.F64_mul(h, B), e), n)), base.F64_mul(base.F64_sub(C, e), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(E, E), G)), base.F64_mul(h, base.F64_add(base.F64_mul(base.F64_mul(b, d(12)), f), G))))))
	j = base.F64_div(base.F64_add(base.F64_mul(c, base.F64_add(base.F64_add(h, o), n)), base.F64_add(H, H)), base.F64_add(base.F64_mul(o, F), B))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, j)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(g, base.F64_sqrt(base.F64_sub(base.F64_add(base.F64_mul(c, base.F64_abs(j)), C), base.F64_mul(j, j))))
	U = *D(p.Add(a, u(l2)))
	if base.F64_lt(U, d(0)) == 0 {
		goto k
	}
	V = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_neg(V)
k:
	W = *D(p.Add(a, u(l3)))
	if base.F64_lt(W, d(0)) == 0 {
		goto f
	}
	X = *D(p.Add(a, u(l5)))
	q = base.F64_neg(X)
	goto d
i:
	c = base.F64_neg(z)
	goto j
}
func Fn43666(m *base.Module, l0 int32) {
	a := m.M
	var L, c, N, O, P, Q, R, S, g, T, V, d, W, X, h, z i
	var Y, l, A, n, C, Z, o, D, f, E, q, F, r, aa, s, t i
	var ab, w, x, ac, ad, ae, af, ag, ah, e, ai, y, G, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au i
	var av, H, aw, ax, K, ay j
	_, _, _, _, _, _, _, _ = ac, af, ai, aj, al, ap, ar, at
	L = m.G0
	c = L - 32
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 14770652, 1))))
	if N != 1 {
		goto c
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17709712, 4)))
	if P == O {
		goto c
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3336), 4)))))
	if Q == 1 {
		goto c
	}
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	g = Fn23880(m, c+20, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch V {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	ah = m.G0
	e = ah - 16
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	H = 1000000000
	ai = Fn9115(m, 0, H, e+8)
	a = m.M
	aw = *J(p.Add(a, v(u(e))+8))
	ax = base.I64_div_u_s(aw, H)
	m.G0 = e + 16
	y = 0
	G = *I(p.Add(a, k[21]))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(y)
	*I(p.Add(a, v(u(c))+8)) = y
	*I(p.Add(a, v(u(c))+4)) = 15016
	aj = Fn26360(m, y, c+4, 1, 8, c+31)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	K = 0
h:
	al = Fn43684(m, l0, K, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	at = Fn23882(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
c:
	m.G0 = c + 32
	return
j:
	ar = Fn9629(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto i
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn23882(m, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
b:
	return
f:
	Fn43709(m, 440022)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto k
e:
	d = Fn9626(m, c+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = 0
	z = Fn64572(m, X, 65536, h, h)
	a = m.M
	if z == h {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 2
l:
	Y = *I(p.Add(a, u(d)))
	l = 0
	A = Fn64572(m, Y, 2, l, l)
	a = m.M
	if A == l {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 14054
m:
	n = 513253
n:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if C == 47 {
		goto o
	}
	if C != 92 {
		n = n + -1
		goto n
	}
o:
	Z = *I(p.Add(a, u(d)))
	o = 0
	D = Fn64572(m, Z, 128, o, o)
	a = m.M
	if D == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 7413
p:
	f = 26
q:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	if E == 47 {
		goto d
	}
	if E == 92 {
		goto d
	}
	q = -1
	F = f + q
	if F != q {
		f = F
		goto q
	}
	r = q
r:
	aa = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, aa, 64, s, s)
	a = m.M
	if t == s {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 25 - r
	*I(p.Add(a, u(t))) = r + 513228
s:
	ab = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, ab, 256, w, w)
	a = m.M
	if x == w {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 10
	*I(p.Add(a, u(x))) = 422843
t:
	ac = Fn9627(m, d, 14054, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto u
	}
	goto j
d:
	r = f
	goto r
u:
	ae = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn9629(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
g:
	K = ax - base.I64_extend_i32_u(G)
	goto h
}
func Fn44138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, C, D, E, F, s, G, t, H, K, w, L, N, n, f i
	var O, x, g, o, P, h, Q, q, R, S, T, j, U, r, V, W i
	var X, d, y, Y, Z, aa, ab, e, z, ac, ad, ae, af, l i
	A = m.G0
	c = A - 144
	m.G0 = c
	C = Fn44833(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	switch C {
	default:
	case 1:
		goto e
	case 2:
		l = 0
		goto b
	}
	E = Fn44835(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 600, 4)))
	t = *I(p.Add(a, v(u(l1))+1184))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = s + 76
	w = 1
	m.T0[K].(func(*base.Module, i, i, i, i, i))(m, t, w, G, 1490012, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 1
	*B(p.Add(a, v(u(l1))+v(k[23]))) = b(N)
	l = w
b:
	m.G0 = c + 144
	return l
f:
	n = c + 16
	base.MemoryFill(m, n, i(0), i(128))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	O = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(c))+4)) = O
	x = l0 + 104
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, n, x, f)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	if g < 1 {
		goto c
	}
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, n+f, x+f, g)
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 1))))
	if P != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 108
	h = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	q = *I(p.Add(a, v(u(h))+4))
	if u(Q-q) < 24 {
		goto i
	}
	*I(p.Add(a, v(u(h))+4)) = q + 24
	e = q
	z = o
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	*J(p.Add(a, v(u(e))+4)) = 281474976710656
	*I(p.Add(a, u(e))) = 10833404
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 932, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 4
	ac = Fn28486(m, e, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto d
	}
k:
	l = 1
	goto b
a:
	return 0
d:
	ae = Fn43617(m, 18376512, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = ae
	goto b
l:
	ab = *I(p.Add(a, v(u(l1))+1024))
	e = R
	z = ab
	goto j
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 109
	j = *I(p.Add(a, v(u(l1))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	r = *I(p.Add(a, v(u(j))+4))
	if u(U-r) < 48 {
		goto m
	}
	*I(p.Add(a, v(u(j))+4)) = r + 48
	d = r
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = 0
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+35)), 0, 4))) = y
	*I(p.Add(a, v(u(d))+12)) = y
	*J(p.Add(a, v(u(d))+4)) = 281474976710656
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 3
	*I(p.Add(a, u(d))) = 10832576
	Y = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 932, 4))) = d
	*I(p.Add(a, v(u(d))+16)) = c + 4
	Z = Fn28451(m, d, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
	goto d
i:
	R = Fn52150(m, h, 24)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto l
	}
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
m:
	V = Fn52150(m, j, 48)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		d = V
		goto n
	}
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
}
func Fn44210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, n, ap, F, G, aq, ar, o, K, as, q, at, au, L, N, O i
	var P, Q, av, c, k, R, aw, S, ax, T, r, V, ay, az, W, aA i
	var X, aB, aC, s, Y, aD, t, aE, aF, Z, aa, w, d, ab, f, ac i
	var aG, aH, aI, x, e, g, aJ, aK, aL, ad, y, aM, aN, aO, aP, aQ i
	var ae, aR, z, af, ag, aS, aT, ah, aU, ai, aV, aW, A, aj, aX, C i
	var aY, aZ, ak, al, D, b, am, h i
	var l, a0, a1, an, a2, ao, a3 j
	if l2&2 == 0 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 444, 4)))
	if 63 < u(n) {
		goto e
	}
	ap = *I(p.Add(a, v(u(E))+120))
	F = ap + n*112
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	if G == 0 {
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 52, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = aq + 16
	K = G
q:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	q = as + -1
	if u(ar) <= u(q) {
		goto g
	}
	at = *I(p.Add(a, u(l1)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+i(u(q)>>3))), 0, 1))))
	if i(u(au)>>(uint(q&7)%32))&1 == 0 {
		goto g
	}
	L = K + -1
	if L == 0 {
		goto f
	}
	o = o + 24
	K = L
	goto q
b:
	return h
e:
	O = 64
	if l2&4 == 0 {
		f = O
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 372, 4)))
	if Q == 0 {
		f = O
		goto d
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = av
	k = 0
r:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if R&65 != 1 {
		d = 64
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 444, 4)))
	if k == aw {
		d = 64
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if S == 0 {
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	T = S
	r = ax
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if ay != 3 {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 132, 4)))
	if az != 0 {
		goto u
	}
t:
	W = T + -1
	if W == 0 {
		goto h
	}
	T = W
	r = r + 24
	goto s
i:
	if N != 0 {
		h = n
		goto b
	}
	goto e
f:
	N = 1
	goto i
g:
	N = 0
	goto i
d:
	if u(l2) < 8 {
		h = f
		goto b
	}
	if f != 64 {
		h = f
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 372, 4)))
	if aG == 0 {
		h = f
		goto b
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	x = ac
	e = aI
	l = 0
v:
	g = 64
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 256, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 264, 8)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 1394, 1))))
	if aK&8 != 0 {
		goto w
	}
	an = a1
x:
	if a0&(j(1)<<(uint(l)%64))&an == 0 {
		b = g
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aL&65 == 1 {
		b = g
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_wrap_i64(l)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 328, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i, i, i) i)(m, ad, y, 0, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto y
	}
	if aO&1 == 0 {
		b = g
		goto a
	}
	aQ = *I(p.Add(a, u(l0)))
	a2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(aQ)), 444, 4))))
	if l == a2 {
		b = g
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if ae == 0 {
		goto z
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	z = aR
	af = ae
A:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	if aS != 3 {
		goto B
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 132, 4)))
	if aT != 0 {
		b = g
		goto a
	}
B:
	ah = af + -1
	if ah != 0 {
		z = z + 24
		af = ah
		goto A
	}
z:
	aU = i(*B(p.Add(a, v(u(e))+6)))
	if aU&8 != 0 {
		b = g
		goto a
	}
	ai = *I(p.Add(a, v(u(e))+16))
	if ai == 0 {
		goto j
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = aV + 16
	aj = ai
C:
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	C = aX + -1
	if u(aW) <= u(C) {
		goto k
	}
	aY = *I(p.Add(a, u(l1)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY+i(u(C)>>3))), 0, 1))))
	if i(u(aZ)>>(uint(C&7)%32))&1 == 0 {
		goto k
	}
	ak = aj + -1
	if ak == 0 {
		goto j
	}
	A = A + 24
	aj = ak
	goto C
D:
	f = d
	goto d
c:
	ab = k + 1
	if u(Q) <= u(ab) {
		f = d
		goto d
	}
	if d == 64 {
		c = c + 112
		k = ab
		goto r
	}
	goto D
h:
	if R&524288 != 0 {
		d = 64
		goto c
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if aA != 1 {
		d = 64
		goto c
	}
	X = *I(p.Add(a, v(u(c))+16))
	if X == 0 {
		goto l
	}
	aB = *I(p.Add(a, v(u(c))+52))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = aB + 16
	Y = X
E:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	t = aD + -1
	if u(aC) <= u(t) {
		goto m
	}
	aE = *I(p.Add(a, u(l1)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE+i(u(t)>>3))), 0, 1))))
	if i(u(aF)>>(uint(t&7)%32))&1 == 0 {
		goto m
	}
	Z = Y + -1
	if Z == 0 {
		goto l
	}
	s = s + 24
	Y = Z
	goto E
u:
	d = 64
	goto c
n:
	if aa != 0 {
		goto F
	}
	w = 64
G:
	if 64 <= u(w) {
		d = w
		goto c
	}
	return k
l:
	aa = 1
	goto n
m:
	aa = 0
	goto n
F:
	w = k
	goto G
o:
	h = b
	goto b
a:
	if b == 64 {
		goto H
	}
	return b
w:
	an = -1
	goto x
y:
	return 0
p:
	if al != 0 {
		goto I
	}
	D = 64
J:
	if u(D) < 64 {
		h = y
		goto b
	}
	b = D
	goto a
j:
	al = 1
	goto p
k:
	al = 0
	goto p
I:
	D = y
	goto J
H:
	ao = l + 1
	am = *I(p.Add(a, u(l0)))
	a3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(am)), 372, 4))))
	if v(ao) < v(a3) {
		x = am
		e = e + 112
		l = ao
		goto v
	}
	goto o
	goto o
}
func Fn44422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, s, t, w, g, h, k, d, x, y, e, z, l, A i
	var n, B, C, D, E, F, G, H, K, L, N, O, P, Q, R, T i
	var o, U, V, W, f, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, q, aq, ar, as, at, au, av, aw i
	var ax, ay i
	var az, aA, aB, aC j
	_, _, _, _, _, _, _, _, _, _ = t, z, B, N, R, aa, ae, al, av, ax
	r = m.G0
	b = r - 160
	m.G0 = b
	c = Fn15420(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn9639(m, c, 1493912, 13)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if g == 255 {
		goto d
	}
	h = 1015176
e:
	if g != 0 {
		goto f
	}
	k = 954070
g:
	d = Fn9646(m, b+4, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	z = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	l = d
i:
	A = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto j
	}
	n = e
k:
	B = Fn9639(m, c, l, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto l
	}
	H = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < H {
		goto m
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
m:
	N = Fn9639(m, c, 1019108, 21)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	P = Fn8127(m, c, aA)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9639(m, P, 143606, 6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 4
	Fn15195(m, b+o, c+o, b+159)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if W < 0 {
		goto n
	}
	f = b + 4
o:
	if f == 0 {
		goto p
	}
	X = Fn9478(m, f)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, l1, f, X, 15060140)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
q:
	an = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < an {
		goto r
	}
	ao = *I(p.Add(a, v(u(b))+4))
	ap = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
r:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = q
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aq)), 0, 4))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < as {
		goto s
	}
	at = *I(p.Add(a, v(u(c))+36))
	au = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, at, au&2147483647)
	a = m.M
s:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	av = Fn8423(m, c+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = Fn8075(m, c+56)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	m.G0 = b + 160
	return 0
a:
	ak = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = Fn15421(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
b:
	return 0
d:
	h = 925420
	goto e
f:
	k = h
	goto g
l:
	D = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto t
	}
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
h:
	l = y
	goto i
j:
	n = A
	goto k
c:
	ag = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < ah {
		goto u
	}
	ai = *I(p.Add(a, v(u(b))+4))
	aj = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	goto q
n:
	f = V
	goto o
}
func Fn44958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, d, l, o, f, q, E, F, G, r, s, t, w, x, H i
	var K, L, N, c, O, P, Q, R, T, U, V, g, e, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, y, ah, z, A, C, ai, aj, ak i
	var al, am, h i
	var an, ao j
	n = 0
	D = m.G0
	d = D - 32
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(n)
	l = l0 + 24
	o = *I(p.Add(a, base.MemoryEA(m, 40, 16043876, 4)))
	f = n
f:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 1))))
	if q == 0 {
		goto d
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+E)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 1))))
	if F != G {
		goto d
	}
	r = 10
	s = f + 1
	if s != r {
		f = s
		goto f
	}
	t = 0
	w = r
g:
	*J(p.Add(a, v(u(l0))+16)) = 0
	x = 0
	*I(p.Add(a, v(u(l0))+8)) = x
	H = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, 15078284, l2, 1003779)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	h = x
c:
	m.G0 = d + 32
	return h
d:
	t = 1
	w = 0
	goto g
h:
	if t != 0 {
		goto i
	}
	*I(p.Add(a, u(l0))) = 0
	c = Fn9646(m, d+20, 9359917)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn44836(m, d+4, l2, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Q {
		goto j
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
j:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8)))
	*J(p.Add(a, u(c))) = an
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = U
	V = *I(p.Add(a, v(u(c))+4))
	g = i(*S(p.Add(a, v(u(c))+11)))
	if g < 0 {
		goto k
	}
	e = g
l:
	if e == 0 {
		goto m
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+W)), 0, 1))))
	if X == 0 {
		goto n
	}
m:
	*I(p.Add(a, u(d))) = l2
	Fn52178(m, 1774, 0, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	ak = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ak {
		goto o
	}
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
o:
	h = 1
	goto c
a:
	return 0
b:
	h = 0
	goto c
n:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(z)
	A = *I(p.Add(a, u(c)))
	if e == z {
		goto p
	}
	if g < 0 {
		goto q
	}
	C = c
r:
	base.MemoryCopy(m, l, C, e)
p:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+e)), 0, 1))) = b(ai)
	if -1 < g {
		goto b
	}
	aj = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, aj&2147483647)
	a = m.M
	goto b
i:
	ad = *I(p.Add(a, k[25]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, 15078284, l2, 791116)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto s
	}
	*I(p.Add(a, u(l0))) = 2
	goto b
e:
	Z = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aa {
		goto t
	}
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
k:
	e = V
	goto l
s:
	y = Fn44839(m, l0+8, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto c
	}
	*I(p.Add(a, u(l0))) = 1
	goto b
q:
	C = A
	goto r
}
func Fn45409(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, d, N, O, P, Q, h, R, S, T, U, f, V, W, X, Y i
	var b, Z, aa, l, C, ab, n, D, c, E, o, ac, ad, ae, F, e i
	var af, q, r, ag, ah, s, G, g, H, t, K, w, ai, x, y, aj i
	var z, A, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au j
	_, _, _ = am, ap, as
	L = m.G0
	d = L - 32
	m.G0 = d
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if P != 1 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if h == 0 {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if f == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1508, 4))) = 0
	V = *I(p.Add(a, u(f)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	m.T0[W].(func(*base.Module, i))(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 0
i:
	b = Fn9626(m, d+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = 0
	C = Fn64572(m, aa, 65536, l, l)
	a = m.M
	if C == l {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 1
j:
	ab = *I(p.Add(a, u(b)))
	n = 0
	D = Fn64572(m, ab, 2, n, n)
	a = m.M
	if D == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 10418
k:
	c = 36
l:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[26]))), 0, 1))))
	if E == 47 {
		goto e
	}
	if E == 92 {
		goto e
	}
	c = c + -1
	goto l
b:
	m.G0 = d + 32
	return l0
a:
	return 0
m:
	as = Fn9629(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = 0
	if c == 30 {
		goto n
	}
	if c != 16 {
		e = o
		goto d
	}
n:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[27]))), 0, 1))))
	if ac != 112 {
		e = o
		goto d
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[28]))), 0, 1))))
	if ad != 108 {
		e = o
		goto d
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[29]))), 0, 1))))
	if ae == 95 {
		goto o
	}
	F = 0
p:
	e = F
d:
	if e == 0 {
		goto f
	}
	af = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, af, 512, q, q)
	a = m.M
	if r == q {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	ag = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ag
f:
	ah = *I(p.Add(a, u(b)))
	s = 0
	G = Fn64572(m, ah, 128, s, s)
	a = m.M
	if G == s {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 180
q:
	g = 36
r:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[26]))), 0, 1))))
	if H == 47 {
		goto g
	}
	if H == 92 {
		goto g
	}
	t = -1
	K = g + t
	if K != t {
		g = K
		goto r
	}
	w = t
s:
	ai = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, ai, 64, x, x)
	a = m.M
	if y == x {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 35 - w
	*I(p.Add(a, u(y))) = w + 503060
t:
	aj = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, aj, 256, z, z)
	a = m.M
	if A == z {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 10
	*I(p.Add(a, u(A))) = 1466707
u:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = al
	am = Fn9627(m, b, 10418, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto v
	}
	goto m
o:
	F = 305676
	goto p
v:
	ao = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ap = Fn9629(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto c
g:
	w = g
	goto s
}
func Fn45412(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, d, N, O, P, Q, h, R, S, T, U, f, V, W, X, Y i
	var b, Z, aa, l, C, ab, n, D, c, E, o, ac, ad, ae, F, e i
	var af, q, r, ag, ah, s, G, g, H, t, K, w, ai, x, y, aj i
	var z, A, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au j
	_, _, _ = am, ap, as
	L = m.G0
	d = L - 32
	m.G0 = d
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if P != 1 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if h == 0 {
		goto h
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if f == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1508, 4))) = 0
	V = *I(p.Add(a, u(f)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	m.T0[W].(func(*base.Module, i))(m, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 0
i:
	b = Fn9626(m, d+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = 0
	C = Fn64572(m, aa, 65536, l, l)
	a = m.M
	if C == l {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 1
j:
	ab = *I(p.Add(a, u(b)))
	n = 0
	D = Fn64572(m, ab, 2, n, n)
	a = m.M
	if D == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 10418
k:
	c = 36
l:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[26]))), 0, 1))))
	if E == 47 {
		goto e
	}
	if E == 92 {
		goto e
	}
	c = c + -1
	goto l
b:
	m.G0 = d + 32
	return l0
a:
	return 0
m:
	as = Fn9629(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = 0
	if c == 30 {
		goto n
	}
	if c != 16 {
		e = o
		goto d
	}
n:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[27]))), 0, 1))))
	if ac != 112 {
		e = o
		goto d
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[28]))), 0, 1))))
	if ad != 108 {
		e = o
		goto d
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[29]))), 0, 1))))
	if ae == 95 {
		goto o
	}
	F = 0
p:
	e = F
d:
	if e == 0 {
		goto f
	}
	af = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, af, 512, q, q)
	a = m.M
	if r == q {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	ag = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ag
f:
	ah = *I(p.Add(a, u(b)))
	s = 0
	G = Fn64572(m, ah, 128, s, s)
	a = m.M
	if G == s {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 324
q:
	g = 36
r:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[26]))), 0, 1))))
	if H == 47 {
		goto g
	}
	if H == 92 {
		goto g
	}
	t = -1
	K = g + t
	if K != t {
		g = K
		goto r
	}
	w = t
s:
	ai = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, ai, 64, x, x)
	a = m.M
	if y == x {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 35 - w
	*I(p.Add(a, u(y))) = w + 503060
t:
	aj = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, aj, 256, z, z)
	a = m.M
	if A == z {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 10
	*I(p.Add(a, u(A))) = 1466707
u:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = al
	am = Fn9627(m, b, 10418, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto v
	}
	goto m
o:
	F = 305676
	goto p
v:
	ao = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ap = Fn9629(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto c
g:
	w = g
	goto s
}
func Fn45826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, c, X, Y, Z, aa, ab, n, o, q, ac, ad, ae, af, r, s i
	var ag, ah, t, ai, D, aj, ak, e, al, am, f, an, ao, g, ap, E i
	var aq, ar, F, as, at, au, av, aw, ax, ay, az, aA, w, x, h, G i
	var y, aB, H, aC, K, L, aD, aE, N, aF, aG, aH, z, A, l, O i
	var C, aI, P, aJ, Q, R, aK, aL, aM, aN, S i
	var aO, T, aP, aQ, V, aR, aS, aT j
	_, _ = an, ap
	W = m.G0
	c = W - 704
	m.G0 = c
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14169, 1))))
	if X != 0 {
		S = 1
		goto j
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if Y != 0 {
		goto e
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if Z != 0 {
		goto e
	}
	aa = base.AtomicLoad32_8u(m, l1, i(1497))
	if aa != 1 {
		goto a
	}
e:
	ab = 1
	*B(p.Add(a, v(u(l1))+v(k[30]))) = b(ab)
	n = *I(p.Add(a, v(u(l1))+v(k[31])))
	o = *I(p.Add(a, v(u(l1))+v(k[32])))
	if o == 0 {
		r = n
		s = o
		goto f
	}
	if n != 0 {
		r = n
		s = o
		goto f
	}
	q = 1
	ac = *I(p.Add(a, v(u(l1))+v(k[33])))
	if ac == q {
		e = q
		goto b
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if ad != 0 {
		e = q
		goto b
	}
	ae = *I(p.Add(a, v(u(l1))+v(k[31])))
	af = *I(p.Add(a, v(u(l1))+v(k[32])))
	r = ae
	s = af
f:
	if s == 0 {
		goto k
	}
	if r == 0 {
		goto a
	}
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+36)), 0, 4)))
	if ah == 0 {
		goto a
	}
	t = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14200, 1))))
	if ai&1 != 0 {
		e = t
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+1492))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1442, 1))))
	if aj&16 != 0 {
		e = t
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6544, 4)))
	if ak == 0 {
		goto a
	}
	e = t
b:
	base.MemoryCopy(m, c+384, i(11018208), i(311))
	base.MemoryCopy(m, c+32, i(11018528), i(338))
	al = base.AtomicLoad32_8u(m, l1, i(1497))
	if al != 1 {
		goto c
	}
	aO = *J(p.Add(a, v(u(l1))+v(k[34])))
	if aO != 0 {
		goto l
	}
	am = m.G0
	f = am - 16
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	T = 1000000000
	an = Fn9115(m, 0, T, f+8)
	a = m.M
	aP = *J(p.Add(a, v(u(f))+8))
	aQ = base.I64_div_u_s(aP, T)
	m.G0 = f + 16
	*J(p.Add(a, v(u(l1))+v(k[34]))) = aQ
l:
	ao = m.G0
	g = ao - 16
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	V = 1000000000
	ap = Fn9115(m, 0, V, g+8)
	a = m.M
	aR = *J(p.Add(a, v(u(g))+8))
	aS = base.I64_div_u_s(aR, V)
	m.G0 = g + 16
	aT = *J(p.Add(a, v(u(l1))+v(k[34])))
	E = base.F64_le(base.F64_convert_i64_s(aS-aT), d(60))
	aq = E ^ 1
	*B(p.Add(a, v(u(l1))+v(k[30]))) = b(aq)
	if E == 0 {
		goto c
	}
	ar = i(*B(p.Add(a, v(u(l1))+v(k[35]))))
	if ar != 0 {
		goto c
	}
	if e != 0 {
		goto m
	}
	F = 1553069
n:
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	m.T0[at].(func(*base.Module, i, i, i, i, i))(m, l1, 2, 0, F, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	av = 1
	*B(p.Add(a, v(u(l1))+v(k[35]))) = b(av)
c:
	aw = i(*B(p.Add(a, v(u(l1))+v(k[30]))))
	if aw != 1 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+v(k[34]))) = 0
	ax = *I(p.Add(a, v(u(l1))+v(k[33])))
	if ax != 1 {
		goto o
	}
	*I(p.Add(a, v(u(l1))+v(k[33]))) = 3
o:
	if e == 0 {
		goto p
	}
	ay = *I(p.Add(a, v(u(l1))+32))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	w = 1756
	x = 0
	h = -40
q:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[4]))), 0, 4)))
	if w < y {
		goto g
	}
	if G+y <= w {
		goto g
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	H = 2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+(w-y)<<(uint(H)%32)+x<<(uint(H)%32))), 0, 4)))
	L = aC
r:
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 32
	if ay != 0 {
		goto s
	}
	N = 1
t:
	m.T0[aE].(func(*base.Module, i, i, i, i, i))(m, l1, N, 1756, L, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
a:
	aN = i(*B(p.Add(a, v(u(l1))+v(k[30]))))
	S = aN
j:
	m.G0 = c + 704
	return S & 1
m:
	F = 1553213
	goto n
d:
	return 0
p:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 52, 4)))
	z = 13117
	A = 0
	l = -40
u:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[4]))), 0, 4)))
	if z < C {
		goto h
	}
	if O+C <= z {
		goto h
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	P = 2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+(z-C)<<(uint(P)%32)+A<<(uint(P)%32))), 0, 4)))
	R = aJ
v:
	aK = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 384
	m.T0[aL].(func(*base.Module, i, i, i, i, i))(m, l1, 1, 13117, R, c+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	goto a
w:
	L = 433701
	goto r
g:
	K = h + 4
	if K != 0 {
		x = G + x
		h = K
		goto q
	}
	goto w
s:
	N = 2
	goto t
i:
	R = 433701
	goto v
h:
	Q = l + 4
	if Q != 0 {
		A = O + A
		l = Q
		goto u
	}
	goto i
	goto i
}
func Fn46028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, e, s, t, F, G, H, g, J, w, l, K, c, n, L, N i
	var O, o, q, P, Q, x, R, y, T, f, U, r, z, d, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, A, aj, ak, al i
	var am, C, an, ao, ap, aq, D, h i
	var ar j
	E = m.G0
	e = E - 32
	m.G0 = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1 < u(s) {
		goto i
	}
	base.MemoryCopy(m, l2, i(1142480), i(62))
a:
	h = 1
d:
	m.G0 = e + 32
	return h
i:
	if s != 2 {
		base.MemoryCopy(m, l2, i(1142592), i(49))
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if F != 0 {
		base.MemoryCopy(m, l2, i(1278261), i(51))
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if G != 0 {
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if g == 0 {
		goto f
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if w != 0 {
		goto j
	}
f:
	base.MemoryCopy(m, l2, i(1277699), i(51))
	goto a
j:
	l = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = l
	n = 1
	switch w + -32 {
	case 0:
		goto k
	default:
		f = n
	case 4:
		goto g
	case 6:
		goto l
	}
b:
	m.G0 = c + 16
	if f != 0 {
		base.MemoryCopy(m, l2, i(1278972), i(57))
		goto a
	}
	U = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(U+384)), 0, 4)))
	if r != 0 {
		goto m
	}
	base.MemoryCopy(m, l2, i(1185512), i(90))
	goto a
h:
	f = 0
	goto b
g:
	o = 1
	q = -16
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[36]))), 0, 4)))
	Q = Fn65746(m, P, c+12, l)
	a = m.M
	if Q != 0 {
		f = o
		goto b
	}
	x = *I(p.Add(a, v(u(c))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if R != 45 {
		f = o
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = x + 1
	y = q + 4
	if y != 0 {
		q = y
		goto n
	}
	T = Fn65746(m, 6, c+12, l)
	a = m.M
	if T != 0 {
		f = o
		goto b
	}
	goto h
l:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if N != 123 {
		f = n
		goto b
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	if O != 125 {
		f = n
		goto b
	}
	*I(p.Add(a, v(u(c))+12)) = g + 1
	goto g
k:
	L = Fn65746(m, 16, c+12, l)
	a = m.M
	if L == 0 {
		goto h
	}
	f = n
	goto b
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4260, 4)))
	d = Fn9646(m, e+20, 9359917)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 825, 1))))
	if W&128 != 0 {
		goto o
	}
	Fn15659(m, e+18, z, 859448, 23)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 18, 1))))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ag {
		goto q
	}
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
q:
	A = 1
	if af&A != 0 {
		goto e
	}
	*I(p.Add(a, u(e))) = 859439
	Fn52178(m, 1227, 0, e)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		h = A
		goto d
	}
c:
	return 0
e:
	ak = *I(p.Add(a, v(u(r))+64))
	if ak == 0 {
		goto r
	}
	base.MemoryCopy(m, l2, i(1162721), i(73))
	goto a
o:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ac {
		goto e
	}
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
	goto e
p:
	Y = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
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
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto c
r:
	al = Fn23824(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al != 0 {
		base.MemoryCopy(m, l2, i(1193392), i(75))
		goto a
	}
	C = 1
	an = Fn46041(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an != 0 {
		h = C
		goto d
	}
	ap = Fn46042(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap != 0 {
		h = C
		goto d
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(D)
	h = D
	goto d
}
func Fn46045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, g, c, B, C, n, o, D, E, F, G i
	var d, e, H, J, K, L, N, O, P, Q, R, h, k, q, r, S i
	var T, U, V, W, X, Y, s, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var f, t, w, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at j
	_ = T
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12))) = 0
	y = Fn48002(m, l3, l4, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto c
	}
	A = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA32(m, u(A), 8, 12)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 328, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	T = Fn49011(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
g:
	W = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	X = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 52, 56))) = (W-X)>>2 + 1
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = c
	Fn46048(m, l0, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	Z = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA32(m, u(Z), 24, 28)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(b))+8))
	ae = Fn47997(m, ad, b+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto j
	}
i:
	Fn46046(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto k
	}
	ai = Fn47998(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9018(m, ai, 12)
	a = m.M
k:
	if l4 == 0 {
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA32(m, u(ak), 12, 16)))
	m.T0[al].(func(*base.Module, i))(m, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
l:
	m.G0 = b + 16
	return f
a:
	an = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if l4 == 0 {
		goto m
	}
	ap = *I(p.Add(a, base.MemoryEA32(m, u(l4), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA32(m, u(ap), 12, 16)))
	m.T0[aq].(func(*base.Module, i))(m, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
m:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto n
	}
	D = Fn47998(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9018(m, D, 12)
	a = m.M
n:
	F = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	G = *I(p.Add(a, u(l0)))
	d = G
o:
	if d == F {
		goto p
	}
	e = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA32(m, u(H), 32, 36)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto q
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, base.MemoryEA32(m, u(N), 16, 20)))
	P = m.T0[O].(func(*base.Module, i) i)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = d + 4
		goto o
	}
q:
	Fn46046(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = l5
	q = 0
	if h == k {
		goto r
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
s:
	Fn46047(m, k, h, b+12, r, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = q
	goto c
r:
	r = q
	goto s
h:
	V = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
j:
	ah = *I(p.Add(a, v(u(b))+4))
	g = ah
	goto d
	goto b
}
func Fn46078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, y, z, A, l, g, c, B, C, n, o, D, E, F, G i
	var d, e, H, J, K, L, N, O, P, Q, R, h, k, q, r, S i
	var T, U, V, W, X, Y, s, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var f, t, w, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at j
	_ = T
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	y = Fn48002(m, l3, l4, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = 1
		goto c
	}
	A = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = l
	g = l
d:
	if g == 0 {
		goto e
	}
	c = Fn52206(m, 168, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	T = Fn49981(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = (W-X)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn46081(m, l0, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, s, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(b))+8))
	ae = Fn47997(m, ad, b+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto j
	}
i:
	Fn46079(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 1
c:
	t = *I(p.Add(a, v(u(b))+8))
	w = 0
	*I(p.Add(a, v(u(b))+8)) = w
	if t == w {
		goto k
	}
	ai = Fn47998(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9018(m, ai, 12)
	a = m.M
k:
	if l4 == 0 {
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	m.T0[al].(func(*base.Module, i))(m, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
l:
	m.G0 = b + 16
	return f
a:
	an = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+8, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if l4 == 0 {
		goto m
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	m.T0[aq].(func(*base.Module, i))(m, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
m:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = *I(p.Add(a, v(u(b))+8))
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	if n == o {
		goto n
	}
	D = Fn47998(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9018(m, D, 12)
	a = m.M
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, u(l0)))
	d = G
o:
	if d == F {
		goto p
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto q
	}
	N = *I(p.Add(a, u(e)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = d + 4
		goto o
	}
q:
	Fn46079(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 1
	goto c
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l5
	q = 0
	if h == k {
		goto r
	}
	r = 62 - base.I32_clz((h-k)>>2)<<1
s:
	Fn46080(m, k, h, b+12, r, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = q
	goto c
r:
	r = q
	goto s
h:
	V = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
j:
	ah = *I(p.Add(a, v(u(b))+4))
	g = ah
	goto d
	goto b
}
func Fn46281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, f, r, R, S, s, T, U, V, W, X, Y, Z, t, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, w, ak, x, y, z, g, b i
	var h, j, k, l, n, A, B, al, am, C, an, ao, ap, aq, ar, as i
	var at, D, au, av, aw, ax, ay, E, F, c, o, az, G, H, aA, aB i
	var J, aC, aD, aE, aF, aG, aH, aI, K, aJ, aK, aL, aM, aN, L, N i
	var O, P, Q, d i
	e = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		d = e
		goto b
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
	w = l0 + 8
	Fn46280(m, l0, l0+4, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = l0 + 12
	if x == l1 {
		d = e
		goto b
	}
	y = 0
	g = w
	h = x
	k = y
	n = y
	z = g
	b = h
	j = k
	l = n
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	C = m.T0[am].(func(*base.Module, i) i)(m, B+4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 176, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	D = m.T0[at].(func(*base.Module, i) i)(m, A+4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 176, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if u(ax) <= u(aq) {
		O = l
		goto c
	}
	E = *I(p.Add(a, u(b)))
	F = E + 4
	c = j
j:
	o = l0 + c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 4))) = az
	if c != -8 {
		goto k
	}
	L = l0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = E
	N = l + 1
	if N != 8 {
		O = N
		goto c
	}
	return base.B2i32(b+4 == l1)
b:
	return d
h:
	Fn46279(m, l0, l0+4, l0+8, l0+12, l1+-4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return 1
g:
	Fn46278(m, l0, l0+4, l0+8, l1+-4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 1
f:
	Fn46280(m, l0, l0+4, l1+-4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 1
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = l1 + -4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	s = m.T0[S].(func(*base.Module, i) i)(m, r+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 176, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	t = m.T0[Z].(func(*base.Module, i) i)(m, q+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 176, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u(ad) <= u(W) {
		d = e
		goto b
	}
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = ag
	*I(p.Add(a, u(f))) = af
	return 1
a:
	return 0
m:
	d = 1
	goto b
c:
	P = 4
	Q = b + P
	if Q != l1 {
		g = b
		h = Q
		k = j + P
		n = O
		z = g
		b = h
		j = k
		l = n
		goto i
	}
	goto m
d:
	L = l0 + H + 12
	goto l
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	H = c + -4
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	J = m.T0[aB].(func(*base.Module, i) i)(m, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 176, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 20, 4)))
	K = m.T0[aI].(func(*base.Module, i) i)(m, G+4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 176, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, K)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if u(aF) < u(aM) {
		c = H
		goto j
	}
	goto d
	goto d
}
func Fn46356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, c, g, l, e, w, x, d, y, n, z, A, C, D, E, F i
	var G, H, h, K, L, N, O, P, Q, R, T, U, V, W, X, o i
	var Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, k, aj, ak, al i
	var am, an, ao, ap, aq, q, ar, as, r, at, au, av, aw, s, ax, ay i
	var az i
	var aA, aB j
	_, _, _, _ = P, W, ak, ay
	t = m.G0
	c = t - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = l0 + 24
	e = 0
f:
	if u(g) <= u(e) {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	d = m.T0[x].(func(*base.Module, i) i)(m, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, d, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, d, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = A + e*20
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if K != 1 {
		goto g
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, d, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn28764(m, l6, 913602, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	if e == g+-1 {
		goto h
	}
	ay = Fn28764(m, l6, 1409934, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	l = n
	e = e + 1
	goto f
i:
	au = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < au {
		goto j
	}
	av = *I(p.Add(a, u(f)))
	Fn9058(m, av)
	a = m.M
j:
	aw = i(*B(p.Add(a, v(u(c))+28)))
	if aw != 1 {
		goto c
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	ax = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ax)
	a = m.M
	goto c
b:
	m.G0 = c + 32
	return base.B2i32(u(e) < u(g))
a:
	return 0
g:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))))
	if R != 1 {
		goto k
	}
	T = *I(p.Add(a, u(d)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 56, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, d, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn28764(m, l6, 878768, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
k:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	*I(p.Add(a, v(u(c))+24)) = o
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	Y = *I(p.Add(a, v(u(h))+4))
	Z = Fn26213(m, c+12, Y, 0, z, l4, l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if Z != 0 {
		goto l
	}
	ab = *I(p.Add(a, v(u(c))+12))
	ac = *I(p.Add(a, v(u(c))+16))
	f = Fn18321(m, c, ab, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	m.T0[af].(func(*base.Module, i, i))(m, d, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ai = i(*S(p.Add(a, v(u(c))+11)))
	if ai < 0 {
		goto m
	}
	k = f
n:
	aj = Fn9478(m, k)
	a = m.M
	ak = Fn28764(m, l6, k, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	goto i
l:
	as = i(*B(p.Add(a, v(u(c))+28)))
	if as != 1 {
		goto b
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	at = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, at)
	a = m.M
	goto b
d:
	ap = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aq != 1 {
		goto o
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	ar = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ar)
	a = m.M
o:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
e:
	am = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < an {
		goto p
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, ao)
	a = m.M
p:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto d
m:
	k = ah
	goto n
}
func Fn46839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, n, o, y, z, A, q, C, D, r, E, F, f, G, H i
	var s, K, L, N, O, P, Q, e, t, R, w, g, h, T, l, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, d, ai, aj i
	var ak, al i
	var am, an, ao, ap j
	_, _, _, _, _ = P, ac, ae, ai, ak
	x = m.G0
	c = x - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 108, 112))) = 0
	n = *I(p.Add(a, base.MemoryEA32(m, u(l0), 132, 136)))
	*I(p.Add(a, v(u(c))+104)) = n
	*I(p.Add(a, v(u(c))+56)) = l0
	base.MemoryFill(m, c+60, i(0), i(40))
	o = 0
	*I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4))) = o
	y = *I(p.Add(a, base.MemoryEA32(m, u(l0), 184, 188)))
	*I(p.Add(a, v(u(c))+100)) = y
	*I(p.Add(a, v(u(l0))+184)) = c + 56
	*I(p.Add(a, v(u(c))+52)) = o
	z = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	if A < 0 {
		goto g
	}
	q = l1
h:
	C = Fn46334(m, n, q, 2, c+108)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	r = 1
	if C != 0 {
		d = r
		goto b
	}
	E = Fn46840(m, l0, l1, c+52)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		d = r
		goto b
	}
	f = *I(p.Add(a, v(u(c))+52))
	if f != 0 {
		goto i
	}
	d = 0
b:
	ai = Fn46843(m, c+56)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = Fn46335(m, c+104)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	m.G0 = c + 112
	return d
a:
	*I(p.Add(a, v(u(e))+1764)) = t
	*I(p.Add(a, v(u(c))+8)) = 11027476
	ag = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ag {
		d = h
		goto b
	}
	ah = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, ah)
	a = m.M
	d = h
	goto b
d:
	ab = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = Fn46843(m, c+56)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = Fn46335(m, c+104)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
c:
	return 0
g:
	q = z
	goto h
i:
	*I(p.Add(a, base.MemoryEA32(m, u(c+40), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027476
	G = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA32(m, u(G+-48), 0, 4)))
	s = f + H
	K = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA32(m, u(K), 12, 16)))
	am = m.T0[L].(func(*base.Module, i) j)(m, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	*J(p.Add(a, v(u(c))+24)) = am
	*J(p.Add(a, v(u(c))+12)) = 8589934593
	O = *I(p.Add(a, base.MemoryEA32(m, 0, 17820812, 17820816)))
	P = Fn12400(m, c+32, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+132))
	t = *I(p.Add(a, base.MemoryEA32(m, u(e), 1764, 1768)))
	R = *I(p.Add(a, k[37]))
	*I(p.Add(a, v(u(e))+1764)) = R
	if O != 0 {
		goto j
	}
	w = 16044116
k:
	*I(p.Add(a, v(u(c))+44)) = w
	g = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*B(p.Add(a, v(u(c))+3)) = b(g)
	*B(p.Add(a, v(u(c))+2)) = b(g)
	h = Fn46841(m, l0, c+8, c+4, c+3, c+2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l3))) = l
	U = i(*B(p.Add(a, v(u(c))+3)))
	if U != 0 {
		goto a
	}
	V = i(*B(p.Add(a, v(u(c))+2)))
	if V&1 != 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	Fn46842(m, c+56, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	goto a
e:
	Y = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12))) = 11027476
	Z = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 43, 44))))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aa)
	a = m.M
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto d
j:
	w = 16043996
	goto k
f:
	X = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(e), 1764, 1768))) = t
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto e
}
func Fn47103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, E, F, q, G, H, K, c, L, d, N, O, P, r, Q i
	var R, T, s, U, h, t, g, w, V, x, e, y, W, k, X, z i
	var Y, Z, aa, ab, A, B, f, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, l, n, C, ar, as, o, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL j
	_, _ = at, aB
	D = m.G0
	b = D - 80
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	q = l1 + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aH = m.T0[H].(func(*base.Module, i) j)(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if c == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aH
	*J(p.Add(a, v(u(c))+4)) = 4294967297
	*I(p.Add(a, u(c))) = 11027352
j:
	d = Fn46828(m, b+32, l0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	Fn51272(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn51702(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = Fn48549(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	s = m.T0[T].(func(*base.Module, i) i)(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = d + 16
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 4, 4)))
	if t == 0 {
		goto f
	}
	g = t
	w = h
k:
	V = Fn25398(m, g+16, s)
	a = m.M
	x = base.I32_extend8_s(V)
	if x < 0 {
		goto l
	}
	e = g
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(x)>>29)&4)), 0, 4)))
	if y != 0 {
		g = y
		w = e
		goto k
	}
	if e == h {
		goto f
	}
	W = Fn25398(m, s, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(W) {
		k = e
		goto n
	}
f:
	k = h
n:
	if k != d+16 {
		goto o
	}
	z = 0
p:
	Y = Fn47146(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		o = 1
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	aa = Fn48002(m, z, c, b+28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(b))+28))
	if aa != 0 {
		l = A
		n = 1
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(b))+24)) = B
	f = B
q:
	if f == 0 {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i) i)(m, l3, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto i
	}
	Fn47992(m, b+12, f, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	Fn46373(m, l2, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto r
	}
	ak = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ak {
		goto i
	}
	al = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, al)
	a = m.M
i:
	am = *I(p.Add(a, v(u(b))+28))
	an = Fn47997(m, am, b+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		goto h
	}
	ap = *I(p.Add(a, v(u(b))+24))
	f = ap
	goto q
c:
	return 0
d:
	aD = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto s
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	m.T0[aF].(func(*base.Module, i))(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
s:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto c
a:
	aA = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = Fn46829(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto d
l:
	e = w
	goto m
o:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	z = X
	goto p
b:
	ay = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+28, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
e:
	at = Fn46829(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if c == 0 {
		goto t
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	m.T0[aw].(func(*base.Module, i))(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
t:
	m.G0 = b + 80
	return o
g:
	C = 0
	*I(p.Add(a, v(u(b))+28)) = C
	if l == C {
		o = n
		goto e
	}
	ar = Fn47998(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	Fn9018(m, ar, 12)
	a = m.M
	o = n
	goto e
h:
	aq = *I(p.Add(a, v(u(b))+28))
	l = aq
	n = base.B2i32(f != 0)
	goto g
r:
	ah = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < ai {
		goto u
	}
	aj = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, aj)
	a = m.M
u:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto b
	goto c
}
func Fn49475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, w, x, e, y, z, A, f, C, D, E, F, G, H, K i
	var d, L, N, O, P, Q, g, R, T, V, h, W, X, Y, Z, k i
	var aa, ab, ac, ad, ae, l, af, ag, ah, ai, aj, n, ak, al, am, an i
	var o, ao, ap, q, aq, ar, r, as, at, au, av, s, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	t = m.G0
	c = t - 32
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	az = Fn47993(m, l1, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn51879(m, l0, w, az)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	aA = m.T0[D].(func(*base.Module, i) j)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = aA
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 56, 4)))
	m.T0[G].(func(*base.Module, i))(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = Fn11138(m, c+8, 9359917)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 4, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	g = l0 + 48
	R = i(*S(p.Add(a, v(u(l0))+59)))
	if -1 < R {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, T)
	a = m.M
d:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aC
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 4))) = V
	h = 0
	*B(p.Add(a, v(u(c))+20)) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(h)
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto e
	}
	X = *I(p.Add(a, u(d)))
	Fn9058(m, X)
	a = m.M
e:
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	aD = m.T0[ab].(func(*base.Module, i) j)(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+36)) = u(aD)
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	aE = m.T0[ag].(func(*base.Module, i) j)(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+40)) = u(aE)
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	aF = m.T0[al].(func(*base.Module, i) j)(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+44)) = u(aF)
	Fn47992(m, c+20, l1, 8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = l0 + 60
	ao = i(*S(p.Add(a, v(u(l0))+71)))
	if -1 < ao {
		goto f
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, ap)
	a = m.M
f:
	aG = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = aG
	q = c + 28
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 4))) = aq
	Fn47992(m, c+20, l1, 9)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = l0 + 72
	as = i(*S(p.Add(a, v(u(l0))+83)))
	if -1 < as {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, at)
	a = m.M
g:
	aH = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = aH
	au = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 4))) = au
	Fn47992(m, c+20, l1, 10)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = l0 + 84
	aw = i(*S(p.Add(a, v(u(l0))+95)))
	if -1 < aw {
		goto h
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, ax)
	a = m.M
h:
	aI = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aI
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 4))) = ay
b:
	m.G0 = c + 32
	return e
a:
	return 0
c:
	O = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
i:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn50423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, z, k, A, C, D, E, d, q, F, G, H, K, L i
	var N, O, P, l, Q, R, T, U, V, W, e, r, X, Y, Z, aa i
	var ab, ac, ad, ae, n, af, ag, ah, ai, aj, ak, al, w, h, am, an i
	var ao, ap, aq, f, s, ar, as, at, au, av, aw, ax, ay, o, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, t, aK, aL, aM, aN, aO, g i
	var aP, aQ, aR, aS, aT, aU j
	x = m.G0
	c = x - 32
	m.G0 = c
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	y = Fn47984(m, l1, 0, aP)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		g = 1
		goto b
	}
	k = 1
	A = Fn47988(m, l1, k, l0+16, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		g = k
		goto b
	}
	aQ = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if q == 0 {
		goto h
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	H = F & (G ^ -1)
	*B(p.Add(a, u(q))) = b(H)
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	l = N
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	T = m.T0[R].(func(*base.Module, i, j, i) i)(m, l, aQ, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		g = k
		goto b
	}
	aR = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if r == 0 {
		goto i
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	Z = X & (Y ^ -1)
	*B(p.Add(a, u(r))) = b(Z)
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	n = ac
d:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, j, i) i)(m, n, aR, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		g = k
		goto b
	}
	Fn50424(m, c+8, l0+56)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if al < 0 {
		goto j
	}
	w = c + 8
k:
	h = Fn11138(m, c+20, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	an = Fn47988(m, l1, 4, h, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	if an != 0 {
		t = 1
		goto l
	}
	aS = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if s == 0 {
		goto m
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	at = ar & (as ^ -1)
	*B(p.Add(a, u(s))) = b(at)
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	o = aw
g:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = m.T0[aA].(func(*base.Module, i, j, i) i)(m, o, aS, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	t = base.B2i32(aB != 0)
l:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aK {
		goto n
	}
	aL = *I(p.Add(a, u(h)))
	Fn9058(m, aL)
	a = m.M
n:
	aM = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aM {
		g = t
		goto b
	}
	aN = *I(p.Add(a, v(u(c))+8))
	aO = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
	g = t
b:
	m.G0 = c + 32
	return g
a:
	return 0
h:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if O != 1 {
		l = d
		goto c
	}
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(P)
	l = d
	goto c
i:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ad != 1 {
		n = e
		goto d
	}
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ae)
	n = e
	goto d
e:
	aG = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aH {
		goto o
	}
	aI = *I(p.Add(a, v(u(c))+8))
	aJ = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
j:
	w = ak
	goto k
f:
	aD = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aE {
		goto p
	}
	aF = *I(p.Add(a, u(h)))
	Fn9058(m, aF)
	a = m.M
p:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto e
m:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if ax != 1 {
		o = f
		goto g
	}
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(ay)
	o = f
	goto g
}
func Fn51638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, t, b, w, g, h, d, x, y, z, A, B, e, C, D i
	var E, F, G, f, H, K, L, N, O, k, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, l, ag, ah, ai, aj, ak i
	var al, am, n, o, q, r i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC j
	var aD, aE j
	_ = af
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11107588
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-160)), 0, 4)))
	b = Fn48790(m, l0+144, 11107136, l1+t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11106768
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11107032
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = an
	ao = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, v(u(l0))+4)) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ap
	g = 40
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = ar
	h = 56
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = at
	d = l0 + 64
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 75, 1))))
	if x < 0 {
		goto e
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = au
	n = 72
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 4))) = y
f:
	e = l0 + 76
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 87, 1))))
	if C < 0 {
		goto g
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1+76)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = av
	o = 84
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 4))) = D
h:
	f = l0 + 88
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 99, 1))))
	if H < 0 {
		goto i
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aw
	q = 96
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = K
j:
	k = l0 + 100
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	if P < 0 {
		goto k
	}
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ax
	r = 108
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4))) = Q
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = l2
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = aE
	return l0
a:
	return 0
b:
	ae = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = 11107136
	l = *I(p.Add(a, base.MemoryEA(m, 11107136, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l+-24)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, 11107136, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ag)), 0, 4))) = ah
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-20)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, 11107136, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+aj)), 0, 4))) = ak
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < al {
		goto m
	}
	am = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, am)
	a = m.M
m:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
e:
	z = *I(p.Add(a, v(u(l1))+64))
	A = *I(p.Add(a, v(u(l1))+68))
	Fn16351(m, d, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto f
c:
	ab = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 75, 1))))
	if -1 < ac {
		goto n
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, ad)
	a = m.M
n:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto b
g:
	E = *I(p.Add(a, v(u(l1))+76))
	F = *I(p.Add(a, v(u(l1))+80))
	Fn16351(m, e, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto h
d:
	Y = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 87, 1))))
	if -1 < Z {
		goto o
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
o:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto c
i:
	L = *I(p.Add(a, v(u(l1))+88))
	N = *I(p.Add(a, v(u(l1))+92))
	Fn16351(m, f, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	goto j
k:
	R = *I(p.Add(a, v(u(l1))+100))
	T = *I(p.Add(a, v(u(l1))+104))
	Fn16351(m, k, R, T)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto l
	}
	V = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 1))))
	if -1 < W {
		goto p
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, X)
	a = m.M
p:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto d
}
func Fn52575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, f, T, E, r, F, G, K, V, d, W, s, L, X, N j
	var O j
	var t, g, c, w, k, Y, x, l, y, Z, z, n, P, Q, e, A i
	var o, R, S, aa, q i
	C = 0
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = t
	*B(p.Add(a, v(u(l0))+42)) = b(t)
	*J(p.Add(a, v(u(l0))+32)) = C
	*I(p.Add(a, v(u(l0))+24)) = t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	D = base.I64_extend_i32_s(g - c)
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if u(g) < u(c) {
		goto b
	}
	if 3 < v(f-D) {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 163899
	E = C
	k = g
	r = D
d:
	*J(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = E
	if u(k) < u(c) {
		goto e
	}
	if f != r {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 163899
	l = k
	F = r
	y = 0
g:
	*I(p.Add(a, v(u(l0))+16)) = y
	G = f - F
	if u(l) < u(c) {
		goto h
	}
	if 3 < v(G) {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 163899
	n = l
	K = G
	P = 0
j:
	*I(p.Add(a, v(u(l0))+20)) = P
	if u(n) < u(c) {
		goto k
	}
	if 3 < v(K) {
		goto l
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 163899
	e = n
	d = 0
m:
	*U(p.Add(a, v(u(l0))+24)) = u(d)
	W = *J(p.Add(a, v(u(l1))+8))
	if v(W) <= v(d) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 316485
	s = f
o:
	L = s - base.I64_extend_i32_s(e-c)
	if u(e) < u(c) {
		goto p
	}
	if 3 < v(L) {
		goto q
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 163899
	N = 0
	o = e
	O = L
r:
	*J(p.Add(a, v(u(l0))+32)) = N
	if u(o) < u(c) {
		goto s
	}
	if 1 < v(O) {
		goto t
	}
s:
	R = 0
	*H(p.Add(a, v(u(l0))+40)) = h(R)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 163899
	q = R
a:
	*B(p.Add(a, v(u(l0))+42)) = b(q)
	return l0
c:
	T = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	w = g + 4
	*I(p.Add(a, v(u(l1))+4)) = w
	E = T
	k = w
	r = base.I64_extend_i32_s(w - c)
	goto d
f:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	x = k + 1
	*I(p.Add(a, v(u(l1))+4)) = x
	l = x
	F = base.I64_extend_i32_s(x - c)
	y = Y
	goto g
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = l + 4
	*I(p.Add(a, v(u(l1))+4)) = z
	n = z
	K = f - base.I64_extend_i32_s(z-c)
	P = Z
	goto j
l:
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	Q = n + 4
	*I(p.Add(a, v(u(l1))+4)) = Q
	e = Q
	d = V
	goto m
n:
	*J(p.Add(a, v(u(l1))+16)) = d
	*J(p.Add(a, v(u(l1))+8)) = d
	s = d
	goto o
q:
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	A = e + 4
	*I(p.Add(a, v(u(l1))+4)) = A
	N = X
	o = A
	O = s - base.I64_extend_i32_s(A-c)
	goto r
t:
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	*I(p.Add(a, v(u(l1))+4)) = o + 2
	*H(p.Add(a, v(u(l0))+40)) = h(S)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if aa != 0 {
		q = 0
		goto a
	}
	if !(43 <= u(y)) {
		q = 1
		goto a
	}
	q = i(u(S&128) >> 7)
	goto a
}
func Fn54154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, K, L, c, N, d, O, P, Q, R, T, U, V, W, X i
	var Y, l, e, Z, aa, ab, ac, ad, ae, af, ag, ah, w, ai, aj, f i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, g, ay i
	var h, az, x, aA, y, aB, aC, z, n, aD, aE, o, q, r, A, C i
	var D, E, F, s, t, G, aF, aG, k i
	var aH, aI, aJ, aK j
	_, _ = ac, az
	H = m.G0
	b = H - 48
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 276, 4)))
	c = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	d = Fn11138(m, b+32, 84561)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, c, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < X {
		goto g
	}
	Y = *I(p.Add(a, u(d)))
	Fn9058(m, Y)
	a = m.M
g:
	if R == 0 {
		goto h
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	*I(p.Add(a, v(u(b))+24)) = l
	e = Fn11138(m, b+12, 84561)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		w = l
		goto d
	}
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, c, e, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto i
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aw {
		goto j
	}
	ax = *I(p.Add(a, u(e)))
	Fn9058(m, ax)
	a = m.M
j:
	g = 0
	ay = *I(p.Add(a, v(u(b))+32))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	az = base.B2i32(h < g)
	if h < g {
		goto k
	}
	x = b + 32
l:
	aA = *I(p.Add(a, v(u(b))+36))
	if h < g {
		goto m
	}
	y = h
n:
	aB = Fn54097(m, b+24, x, y, b+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	aD = *I(p.Add(a, v(u(b))+28))
	if n != aD {
		t = g
		goto o
	}
	aE = *I(p.Add(a, v(u(z))+4))
	o = 0
	if n == o {
		s = o
		goto e
	}
	q = aE
	r = aB
	A = n
p:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if C != D {
		goto q
	}
	E = 1
	F = A + -1
	if F != 0 {
		q = q + E
		r = r + E
		A = F
		goto p
	}
	s = o
e:
	t = base.B2i32(s == 0)
o:
	G = *I(p.Add(a, v(u(b))+24))
	if G == 0 {
		goto r
	}
	Fn9058(m, G+-16)
	a = m.M
r:
	aF = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aF {
		k = t
		goto b
	}
	aG = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, aG)
	a = m.M
	k = t
b:
	m.G0 = b + 48
	return k
f:
	U = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < V {
		goto s
	}
	W = *I(p.Add(a, u(d)))
	Fn9058(m, W)
	a = m.M
s:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
a:
	return 0
c:
	goto a
h:
	f = Fn11138(m, b+32, 307979)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, u(c)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 40, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, c, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto t
	}
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < as {
		goto u
	}
	at = *I(p.Add(a, u(f)))
	Fn9058(m, at)
	a = m.M
u:
	if an == 0 {
		k = 1
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	k = base.B2i32(av == -1)
	goto b
d:
	ai = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if -1 < base.I32_extend8_s(w) {
		goto v
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	Fn9058(m, aj)
	a = m.M
v:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
i:
	ae = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < af {
		goto w
	}
	ag = *I(p.Add(a, u(e)))
	Fn9058(m, ag)
	a = m.M
w:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	w = ah
	goto d
t:
	ap = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aq {
		goto x
	}
	ar = *I(p.Add(a, u(f)))
	Fn9058(m, ar)
	a = m.M
x:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
k:
	x = ay
	goto l
m:
	y = aA
	goto n
q:
	s = C - D
	goto e
}
func Fn54763(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, d, q, r, s, t, b, w, x, y, z, A, g, C, D, E i
	var F, G, H, K, L, N, O, P, Q, h, R, S, T, V, W, f i
	var c, X, Y, Z, aa, ab, ac, l, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq i
	var ar, as, n, at, au, e j
	_, _, _, _, _, _, _, _, _, _ = F, K, P, Q, R, V, ag, aj, an, ao
	o = m.G0
	d = o - 32
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 4971
	*I(p.Add(a, v(u(d))+24)) = 505868
	ar = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(d))+8)) = ar
	Fn58611(m, r, 0, d+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+320))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8)))
	if as == 0 {
		goto d
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if w != 0 {
		goto e
	}
	x = 0
	base.AtomicStore32_8(m, b, i(5), x)
e:
	y = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if z == y {
		goto f
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if A != -268435456 {
		goto g
	}
f:
	g = 536870912
	C = 0
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(g)))
	if D+g <= C {
		goto h
	}
	n = 0
	E = base.AtomicLoad32_8u(m, b, i(4))
	if E != 1 {
		e = n
		goto b
	}
	F = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	G = *I(p.Add(a, v(u(b))+24))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = L + 1
	e = n
b:
	m.G0 = d + 32
	return e
a:
	return 0
i:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 0
	R = Fn54764(m, l0, 0, h, d+16, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*B(p.Add(a, v(u(l0))+49)))
	if T&8 != 0 {
		goto j
	}
	V = Fn54765(m, l0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	f = *I(p.Add(a, v(u(l0))+320))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	at = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = at
	X = *I(p.Add(a, v(u(f))+36))
	*I(p.Add(a, v(u(f))+36)) = X | 8
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if Y != 0 {
		goto k
	}
	Z = 0
	base.AtomicStore32_8(m, c, i(5), Z)
k:
	aa = 0
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ab == aa {
		goto l
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ac != -268435456 {
		goto m
	}
l:
	l = 536870912
	ad = 0
	ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(l)))
	if ae+l <= ad {
		goto i
	}
	af = base.AtomicLoad32_8u(m, c, i(4))
	if af != 1 {
		goto c
	}
	ag = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ah = *I(p.Add(a, v(u(c))+24))
	Fn57688(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = ak + 1
c:
	au = *J(p.Add(a, v(u(d))+16))
	e = au
	goto b
g:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if N == -536870912 {
		goto n
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if O != -805306368 {
		goto o
	}
n:
	P = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	e = 0
	goto b
o:
	Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	e = 0
	goto b
m:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if al == -536870912 {
		goto p
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if am != -805306368 {
		goto q
	}
p:
	an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto c
q:
	ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto c
}
func Fn54903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, h, e, d, t, k, w, x, y, z, A, C, l, D, E i
	var F, G, n, H, K, L, N, O, o, c, P, Q, R, T, U, V i
	var W, X, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, q, ai, aj i
	var ak, al, am, an, r, ao, ap, g i
	var aq, ar, as, at, au j
	_, _, _, _ = z, D, am, ao
	s = m.G0
	b = s - 80
	m.G0 = b
	h = 1
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if aq != -1 {
		g = h
		goto c
	}
	e = *I(p.Add(a, v(u(l1))+36))
	if e != 0 {
		goto h
	}
	*J(p.Add(a, v(u(l1))+40)) = 2
	g = h
c:
	m.G0 = b + 80
	return g
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	base.MemoryFill(m, b+4, i(0), i(40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = t
	*I(p.Add(a, v(u(d))+184)) = b
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	*I(p.Add(a, v(u(b))+60)) = k
	if u(e+51200015) < 399999 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if e == w {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 1))))
	if x&128 != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l1))+20))
	z = Fn7951(m, b+64, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn54122(m, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	F = *I(p.Add(a, v(u(b))+64))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if G < 0 {
		goto j
	}
	n = b + 64
k:
	H = Fn54125(m, n, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto l
	}
	Fn58989(m, 0, 516190, 202)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = Fn46843(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	g = r
	goto c
f:
	r = 0
	goto d
n:
	*J(p.Add(a, v(u(l1))+40)) = at
	r = 1
	goto d
g:
	al = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn46843(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
e:
	return 0
o:
	f = *I(p.Add(a, v(u(b))+60))
	ad = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < ad {
		goto p
	}
	ae = *I(p.Add(a, v(u(b))+64))
	af = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, ae, af&2147483647)
	a = m.M
p:
	if f == 0 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-48)), 0, 4)))
	q = f + ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	at = m.T0[aj].(func(*base.Module, i) j)(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto g
	}
	goto n
a:
	Z = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < aa {
		goto q
	}
	ab = *I(p.Add(a, v(u(b))+64))
	ac = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto g
b:
	l = *I(p.Add(a, v(u(l1))+32))
	if l == 0 {
		goto f
	}
	D = Fn7951(m, b+64, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	n = F
	goto k
l:
	N = *I(p.Add(a, v(u(b))+64))
	O = i(*S(p.Add(a, v(u(b))+75)))
	if O < 0 {
		goto r
	}
	o = b + 64
s:
	c = Fn11138(m, b+48, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn46974(m, d, c, b+60)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto t
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto u
	}
	X = *I(p.Add(a, u(c)))
	Fn9058(m, X)
	a = m.M
u:
	if Q == 0 {
		goto o
	}
	Fn58989(m, 0, 516190, 208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
r:
	o = N
	goto s
t:
	T = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < U {
		goto v
	}
	V = *I(p.Add(a, u(c)))
	Fn9058(m, V)
	a = m.M
v:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
}
func Fn55351(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, w, x, y, z, A, C, d, D, E, c, F, G i
	var H, g, J, K, h, j, k, L, N, O, P, Q, R, S, T, V i
	var W, X, Y, Z, aa, ab, ac, l, ad, n, e, ae, af, ag, ah, o i
	var ai, aj, ak, al, q, am, an, ao, ap, f, aq, ar, as, at, au, av i
	var aw, ax, ay, az, aA i
	_, _ = ao, at
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if t != 10 {
		goto b
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	if w == 0 {
		goto g
	}
	Fn58989(m, 1085164, 509275, 2061)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn55332(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+8))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, az, i(0), 4)))))
	m.G0 = b + 32
	return aA
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))))
	if T != 0 {
		goto i
	}
	Fn58989(m, 216467, 509275, 1967)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto e
d:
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
g:
	y = base.AtomicLoad32_8u(m, l0, i(4))
	if y == 6 {
		goto j
	}
	Fn58989(m, 889277, 509275, 2062)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto e
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	C = *I(p.Add(a, v(u(l0))+24))
	d = C
k:
	if d != A {
		goto l
	}
	D = *I(p.Add(a, v(u(l0))+8))
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4)))))
	if E != 10 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+8))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if F != 1 {
		goto b
	}
	G = *I(p.Add(a, v(u(c))+28))
	H = *I(p.Add(a, v(u(c))+32))
	if G == H {
		goto h
	}
	g = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 356, 4)))
	if J == 0 {
		goto m
	}
	Fn58989(m, 342580, 509275, 2073)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto e
m:
	N = i(*B(p.Add(a, v(u(g))+46)))
	if N&192 == 0 {
		goto n
	}
	Fn58989(m, 914952, 509275, 2074)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	goto e
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if j == -1 {
		goto o
	}
	k = Fn9118(m, j)
	a = m.M
	if k != 0 {
		goto p
	}
q:
	*I(p.Add(a, v(u(h))+16)) = -1
o:
	d = d + 4
	goto k
p:
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = k
	goto q
n:
	P = *I(p.Add(a, v(u(c))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 496, 4)))
	Fn54960(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto b
a:
	return 0
f:
	aq = *I(p.Add(a, v(u(l0))+8))
	ar = *I(p.Add(a, u(l0)))
	Fn55203(m, aq, f, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn55506(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+8))
	aw = *I(p.Add(a, u(l0)))
	Fn55203(m, av, f, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
r:
	if q != 10 {
		f = q
		goto f
	}
	ao = Fn55506(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	W = base.AtomicLoad32_8u(m, l0, i(4))
	if W == 6 {
		goto s
	}
	Fn58989(m, 889277, 509275, 1968)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto e
s:
	Y = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 496, 4)))
	Fn54960(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	if l != 0 {
		goto t
	}
	n = -1
u:
	e = Fn55504(m, b+12, 8, n, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if af != 0 {
		f = 11
		goto f
	}
	ag = *I(p.Add(a, v(u(l0))+16))
	Fn55347(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	aj = *I(p.Add(a, v(u(l0))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = Fn58163(m, ai, aj, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	goto r
t:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	n = ad
	goto u
}
func Fn55618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, g, d, f, Y, Z, h, aa, ab, s, o, t, ac, w, ad, x i
	var q, y, z, ae, af, A, r, ag, ah, C, ai, D, aj, E, F, ak i
	var G, H, J, K, e, L, al, am, k, an, l, ao, n, ap, N, aq i
	var O, ar, as, at, au, av, aw, ax, P, ay, az, aA, Q, R, T, V i
	var W, aB, c i
	var aC j
	_, _, _, _ = ap, ar, au, aw
	X = m.G0
	g = X - 160
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	switch Z {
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
	default:
	}
d:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(K)
	c = K
a:
	m.G0 = g + 160
	return c
b:
	L = 3024
	if l1&e != 0 {
		c = L
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if am&1 != 0 {
		c = L
		goto a
	}
	if l1 == 0 {
		goto m
	}
	k = Fn52838(m, g+8, 3, 11975)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150376
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	ap = base.B2i32(n < 0)
	if n < 0 {
		goto n
	}
	N = l
o:
	aq = *I(p.Add(a, v(u(l))+4))
	if n < 0 {
		goto p
	}
	O = n
q:
	ar = Fn9639(m, k+4, N, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto r
	}
	aw = Fn59015(m, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
m:
	P = 0
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if az != 1 {
		c = P
		goto a
	}
	aA = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aA+384)), 0, 4)))
	if Q == 0 {
		c = P
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(6288), 4)))))
	T = 0
	if e|base.B2i32(R == T) == T {
		goto s
	}
	if R != 0 {
		goto t
	}
	V = 0
u:
	c = V
	goto a
e:
	e = 1
	goto b
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	switch aj + -2 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		goto d
	}
k:
	r = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(8), 4)))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(C != r))
	if C != 0 {
		e = r
		goto b
	}
	c = r
	goto a
j:
	z = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(A != z))
	if A != 0 {
		goto e
	}
	c = z
	goto a
i:
	q = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(y != q))
	if y != 0 {
		e = q
		goto b
	}
	c = q
	goto a
h:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	if ac == 1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	ad = base.B2i32(w == 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ad)
	x = 0
	if w == 3 {
		e = x
		goto b
	}
	c = x
	goto a
g:
	o = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(t != o))
	if t != 0 {
		e = o
		goto b
	}
	c = o
	goto a
f:
	h = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	ab = *I(p.Add(a, v(u(f))+64))
	s = base.B2i32(aa == h) & base.B2i32(ab != h)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(s)
	if s == h {
		c = h
		goto a
	}
	goto e
w:
	G = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4)))))
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(H == J))
	if H != J {
		c = G
		goto a
	}
	e = G
	goto b
v:
	E = 0
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4)))))
	ak = base.B2i32(u(F+-1) < 2)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ak)
	if u(F+-1) < 2 {
		e = E
		goto b
	}
	c = E
	goto a
c:
	return 0
r:
	at = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	au = Fn59015(m, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto c
n:
	N = ao
	goto o
p:
	O = aq
	goto q
s:
	W = 0
	Fn52178(m, 1317, W, W)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	c = 1317
	goto a
t:
	V = 1317
	goto u
}
func Fn56000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, d, r, A, B, s, g, C, t, w, x, y, e, D, c, E i
	var F, h, G, k, H, J, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, l, n, f, am, b, an, ao, ap, aq, ar, as, at, o, au, av i
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var q i
	var aM, aN j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, J, L, O, Q, U, W, Z, af, an, ap, ar, av, ax, aB, aD
	_, _, _ = aF, aI, aK
	z = m.G0
	d = z - 160
	m.G0 = d
	if l2 == 64 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 372, 4)))
	if B == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if u(C) <= u(l1) {
		goto d
	}
	t = *I(p.Add(a, v(u(g))+36))
	if t == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if u(w) <= u(l2) {
		goto d
	}
	x = 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(t+w*l1<<(uint(x)%32)+l2<<(uint(x)%32))), 0, 4)))
	if y != 0 {
		q = y
		goto f
	}
d:
	e = Fn52838(m, d+8, 2, 12417)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	c = e + 4
	E = Fn9639(m, c, 1510897, 28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	h = s + l2*112
	if s != 0 {
		goto g
	}
	k = 878768
h:
	H = Fn9478(m, k)
	a = m.M
	J = Fn9639(m, c, k, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = Fn9639(m, c, 1516169, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = Fn8119(m, c, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = Fn9639(m, c, 1523956, 11)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+504))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = Fn54262(m, c, T+20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = Fn9639(m, c, 416257, 36)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	af = Fn59015(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+504))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	ak = Fn53981(m, ai, aj, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = ak
	n = h
i:
	if l != 0 {
		q = l
		goto f
	}
	f = Fn52838(m, d+8, 1, 12418)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	b = f + 4
	an = Fn9639(m, b, 1516239, 30)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn8119(m, b, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = Fn9639(m, b, 1522186, 11)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if n != 0 {
		goto j
	}
	o = 878768
k:
	au = Fn9478(m, o)
	a = m.M
	av = Fn9639(m, b, o, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = Fn9639(m, b, 1523813, 27)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, v(u(l0))+504))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	aB = Fn54262(m, b, aA+20)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = Fn9639(m, b, 1516270, 15)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn8119(m, b, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aK = Fn59015(m, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = 0
f:
	m.G0 = d + 160
	return q
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+l1<<2)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 100, 4)))
	l = ae
	n = 0
	goto i
a:
	return 0
c:
	Y = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Z = Fn59015(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	k = G
	goto h
b:
	aH = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aI = Fn59015(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
j:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	o = at
	goto k
}
func Fn56900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, q, N, O, r, f, P, Q, R, S, s, c, t, T, U i
	var h, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, w, ai i
	var x, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB i
	var aC, l, n, y, e, d, z, g, A, B, C, D, E, F, G, o j
	var aD, H, K, aE j
	_, _ = ar, ax
	L = m.G0
	b = L - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 546
	*I(p.Add(a, v(u(b))+36)) = 505535
	aC = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+24)) = aC
	q = Fn56901(m, b+44, b+24, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if l4&8192 == 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	f = O + 98392
d:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn52871(m, b+56, P+16, b+79)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	y = 0
	e = 4294967295
	d = 32
	z = j(v(l) >> (uint(d) % 64))
	g = l&e*1048577 + z ^ 1653893711
	A = j(v(g) >> (uint(d) % 64))
	B = j(v(n) >> (uint(d) % 64))
	C = g & e
	D = n & e
	E = C * D
	F = j(v(E)>>(uint(d)%64)) + C*B
	G = F&e + A*D
	*J(p.Add(a, v(u(b))+8)) = y*n + y*g + A*B + j(v(F)>>(uint(d)%64)) + j(v(G)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = G<<(uint(d)%64) | E&e
	R = *I(p.Add(a, u(f)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	o = *J(p.Add(a, v(u(b))+56))
	aD = *J(p.Add(a, v(u(b))+8))
	H = g - o*aD
	if v(H) < v(o) {
		goto f
	}
	K = o
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S+base.I32_wrap_i64(H-K)<<2)), 0, 4)))
	if s == 0 {
		goto h
	}
	c = s
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if T != base.I32_wrap_i64(l) {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if U != base.I32_wrap_i64(z) {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if h&16384 == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(c))+12))
	W = *I(p.Add(a, u(c)))
	Fn56899(m, h, l1, V, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	if t != 0 {
		c = t
		goto i
	}
h:
	ar = Fn56872(m, q+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, k[39]))
	Fn56866(m, at+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto k
	}
	m.G0 = b + 80
	return
c:
	return
e:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if !(u(l4) < 16384) {
		f = r + 98408
		goto d
	}
	f = r + 98376
	goto d
a:
	aw = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = Fn56872(m, q+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, az+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto l
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto c
f:
	K = 0
	goto g
j:
	if h&15 == 3 {
		goto b
	}
	Y = *I(p.Add(a, v(u(c))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = Fn35214(m, Z, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(c))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 56, 4)))
	ag = *I(p.Add(a, v(u(c))+60))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	w = Fn35214(m, af, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = c + 60
	if ac == 0 {
		goto m
	}
	if w != 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(c))+48))
	ak = *I(p.Add(a, v(u(c))+12))
	al = *I(p.Add(a, u(c)))
	Fn56899(m, aj, l1, ak, al, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	if w != 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(c))+48))
	ao = *I(p.Add(a, v(u(c))+12))
	ap = *I(p.Add(a, u(c)))
	Fn56899(m, an, l1, ao, ap, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57027(m *base.Module, l0 int32) {
	a := m.M
	var x, b, y, g, z, A, B, C, D, E, F, G, H, h, l, K i
	var c, n, L, o, N, d, q, e, r, O, P, f, s, Q, R, S i
	var T, V, t, w, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj i
	var ak, al, am, an j
	_, _, _, _ = F, ab, ad, ai
	x = m.G0
	b = x - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 5885
	*I(p.Add(a, v(u(b))+48)) = 512797
	ak = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = ak
	Fn52839(m, l0, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if g == 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(A))
	B = base.AtomicLoad32_8u(m, l0, i(28))
	if B != 1 {
		goto g
	}
	C = 0
	base.AtomicStore32_8(m, l0, i(28), C)
	D = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = G + 1
g:
	if z == 0 {
		goto d
	}
	H = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	if l == H {
		goto i
	}
	K = *I(p.Add(a, v(u(h))+64))
	c = K
	n = l * 136
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 5894
	*I(p.Add(a, v(u(b))+56)) = 512797
	al = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+16)) = al
	Fn58611(m, c, 0, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	o = n + -136
	if o != 0 {
		c = c + 136
		n = o
		goto j
	}
i:
	*I(p.Add(a, v(u(b))+40)) = 5895
	*I(p.Add(a, v(u(b))+36)) = 512797
	am = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+8)) = am
	Fn52839(m, l0, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+188))
	if d == 0 {
		goto k
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if q == 0 {
		goto e
	}
	e = d
	r = q
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(O+P*(r+-1))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	if s&15 == 4 {
		goto m
	}
	Fn58989(m, 1003302, 512797, 5617)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	ah = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn56859(m, b+47)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto b
k:
	Fn58989(m, 205447, 512797, 5647)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
f:
	Fn58989(m, 205447, 512797, 5633)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto b
d:
	m.G0 = b + 64
	return
e:
	W = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(W))
	X = base.AtomicLoad32_8u(m, l0, i(28))
	if X != 1 {
		goto n
	}
	Y = 0
	base.AtomicStore32_8(m, l0, i(28), Y)
	Z = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = ac + 1
n:
	ad = Fn56859(m, b+47)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
m:
	if s&240 == 16 {
		goto o
	}
	Fn58989(m, 939149, 512797, 5618)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
o:
	S = *I(p.Add(a, v(u(f))+20))
	if S != 0 {
		goto p
	}
	Fn58989(m, 206741, 512797, 5620)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
p:
	Fn57023(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+188))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if w != 0 {
		e = t
		r = w
		goto l
	}
	goto e
	goto b
}
func Fn57333(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var F, d, h, A, G, e, f, H, l, J, K, L, n, N, O, B i
	var P, Q, g, R, o, S, T, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag i
	var C, q, ah, b, c, r, s, ai, t, aj, D, w, ak, E, x, y j
	var z, al, am, an j
	_, _, _, _, _, _ = H, S, X, Z, ac, af
	F = m.G0
	d = F - 160
	m.G0 = d
	C = -512
	q = (l2 + 511) & C
	ah = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	b = ah & C
	if q == b {
		goto f
	}
	c = q
g:
	r = c - b
	s = base.I64_extend_i32_u(l1)
	if v(s) < v(r) {
		goto h
	}
	h = base.I32_wrap_i64(r)
	A = Fn9055(m, h|16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = A + 16
	if c == b {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, e, i(0), h)
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	H = base.B2i32(v(c) <= v(b))
	if v(c) <= v(b) {
		goto i
	}
	ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))))
	t = b
	l = e
j:
	aj = base.I64_rem_u_s(t, ai)
	base.MemoryCopy(m, l, f+base.I32_wrap_i64(aj), i(512))
	D = t + 512
	if v(D) < v(c) {
		t = D
		l = l + 512
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18469264, 4))) = l1
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
	Fn9058(m, f-K)
	a = m.M
	*I(p.Add(a, v(u(l0))+128)) = 0
	Fn57334(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v(c) <= v(b) {
		goto d
	}
	w = b
	n = e
l:
	ak = base.I64_rem_u_s(w, s)
	N = *I(p.Add(a, v(u(l0))+128))
	base.MemoryCopy(m, N+base.I32_wrap_i64(ak), n, i(512))
	E = w + 512
	if v(E) < v(c) {
		w = E
		n = n + 512
		goto l
	}
d:
	if e == 0 {
		goto m
	}
	Fn9058(m, A)
	a = m.M
m:
	Fn57335(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	y = j(v(x)>>9) * 496
	B = base.I32_wrap_i64(x) & 511
	if u(B) < 12 {
		z = y
		goto e
	}
	if u(B) < 509 {
		goto n
	}
	z = y + 496
e:
	al = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(136), 8)))))
	am = z + al + -1024
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(512), 8))), v(am))
	P = *I(p.Add(a, k[40]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if P != Q {
		goto o
	}
	g = Fn52838(m, d+8, 3, 13085)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	o = g + 4
	S = Fn9639(m, o, 1516091, 36)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+144))
	X = Fn8123(m, o, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn9639(m, o, 1409169, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	af = Fn59015(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	m.G0 = d + 160
	return base.B2i32(v(r) <= v(s))
f:
	c = q + 512
	goto g
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, 0, 18469264, 4))) = l1
	if f != 0 {
		goto k
	}
	Fn57334(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
n:
	z = x&511 + y + -12
	goto e
o:
	Fn58989(m, 361911, 513418, 1293)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ac = Fn59015(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
}
func Fn58600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, W, b, X, y, n, o, z, q, Y, d, L, Z, N, aa, ab i
	var A, r, C, s, D, ac, ad, e, O, ae, af, E, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, F, P, aq, f, g, Q, ar, h, t, as i
	var R, at, au, av, S, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, c i
	var aG, aH, aI, T, aJ, aK, aL, G i
	var aM, l, aN, aO, w, aP, x, H, V, aQ j
	_, _, _, _, _, _, _, _ = ah, ak, an, au, ay, aB, aJ, aK
	K = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if X == K {
		G = K
		goto c
	}
	y = 0
	n = *I(p.Add(a, k[41]))
	o = y
	z = y
	q = y
f:
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Y+z<<2)), 0, 4)))
	L = d + 12
	Fn53125(m, L)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	N = 0
	aM = j(*U(p.Add(a, k[42])))
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(18514324), 4)))))
	if N < aa {
		h = o
		t = q
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if ab == 0 {
		h = o
		t = q
		goto d
	}
	A = 0
	r = q
	l = 0
	C = A
	s = A
	D = A
g:
	ac = *I(p.Add(a, v(u(d))+4))
	if u(ac) <= u(D) {
		goto h
	}
	ad = *I(p.Add(a, v(u(d))+8))
	e = ad + C
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if O == 0 {
		f = r
		x = l
		g = s
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 1))))
	if ae != 1 {
		f = r
		x = l
		g = s
		goto b
	}
	aN = Fn7923(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8)))
	w = aN - aO
	if w < 240000000001 {
		F = r
		goto i
	}
	E = Fn52838(m, b+8, 2, 12985)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150336
	ah = Fn9639(m, b+12, 1026990, 22)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto j
	}
	an = Fn59015(m, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn58597(m, n, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = 1
i:
	P = base.B2i32(aM*1000000000 < w) | s
	if w <= l {
		f = F
		x = l
		g = P
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = O
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = aq
	f = F
	x = w
	g = P
b:
	Q = D + 1
	ar = *I(p.Add(a, v(u(d))+60))
	if u(Q) < u(ar) {
		r = f
		l = x
		C = C + 48
		s = g
		D = Q
		goto g
	}
	h = g | o
	t = f
d:
	Fn53127(m, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	R = z + 1
	at = *I(p.Add(a, k[43]))
	if u(R) < u(at) {
		o = h
		z = R
		q = t
		goto f
	}
	if t&1 == 0 {
		G = h
		goto c
	}
	au = Fn9405(m, 9325230, 75, 1, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	S = 0
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(18424832), 4)))))
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(18424836), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = ax
	*I(p.Add(a, u(b))) = aw
	ay = Fn9386(m, n, 1557464, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aA, i(18514320), 4))), base.Ui32(i(1))))
	aC = *I(p.Add(a, k[39]))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 98544, 4)))
	Fn57688(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 30000000000
	aF = m.G0
	c = aF - 16
	m.G0 = c
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if H < 1 {
		goto e
	}
	V = base.I64_div_u_s(H, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
	aQ = V*3294967296 + H
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(aQ)
	aG = m.G1
k:
	aH = Fn9094(m, c, c)
	a = m.M
	if aH != -1 {
		goto e
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aG+28)), 0, 4)))
	if aI == 27 {
		goto k
	}
e:
	m.G0 = c + 16
	T = 1
	aJ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18514320), 4))), base.Ui32(T)))
	aK = Fn9405(m, 1563174, 68, T, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	G = h
c:
	m.G0 = b + 160
	return G & 1
a:
	return 0
h:
	Fn58989(m, 134276, 507439, 148)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn59015(m, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
}
func Fn59763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var av, b, Q, R, aw, ax, ay, az, aA, aB, S, q, d, c, C, T i
	var U, V, k, D, W, X, E, r, s, g, t, aC, Y, Z, aa, ab i
	var h, ac, F, ad, ae, aD, af, G, H, ag, ah, l, w, ai, K, aE i
	var L, aj, ak, al, aF, N, x, y, am, aG, aH, aI, aJ, n, an, ao i
	var ap, e, aK, f, aL, aM, aN, aq, ar, as, aO, o, O, P, aP, aQ i
	var aR, aS, aT, z, A, aU, aV i
	var aW, aX, at, aY, aZ, au, a0 j
	_, _ = aS, aU
	av = m.G0
	b = av - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	*I(p.Add(a, u(b))) = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = Q
	*I(p.Add(a, v(u(b))+4)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aw = *I(p.Add(a, v(u(l1))+28))
	if aw < R {
		goto o
	}
	aW = *J(p.Add(a, v(u(l1))+32))
	at = aW + base.I64_extend_i32_u(R)
p:
	aA = Fn60581(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = 0
	q = S
	d = aA
	c = S
q:
	if d < 0 {
		z = q
		A = c
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = C & 2130706432
	if q != 0 {
		goto r
	}
	if T == 16777216 {
		goto s
	}
	k = d
d:
	*I(p.Add(a, v(u(b))+12)) = -1
	D = *I(p.Add(a, v(u(b))+4))
	W = i(u(k)>>23)&256 + k
	X = D + 1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if u(E) < 16 {
		ad = X
		ae = E
		goto j
	}
	r = D
	s = X
	g = E
t:
	t = g & 255
	if 31 < u(t) {
		goto u
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if W != aC {
		goto k
	}
	Y = r + 2
	*I(p.Add(a, v(u(b))+8)) = Y
	*I(p.Add(a, v(u(b))+12)) = g + -17
	Z = 1
	if g&255 != 16 {
		G = Z
		goto e
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if u(aa) < 32 {
		G = Z
		goto e
	}
	H = aa&1 ^ 3
l:
	y = H
v:
	am = *I(p.Add(a, v(u(l1))+40))
	aG = *I(p.Add(a, v(u(l1))+28))
	if aG < am {
		goto w
	}
	aY = *J(p.Add(a, v(u(l1))+32))
	au = aY + base.I64_extend_i32_u(am)
x:
	n = q + 1
	an = base.I32_wrap_i64(au) - base.I32_wrap_i64(at)
	if u(y) < 2 {
		goto y
	}
	if l3 <= c {
		O = c
		goto z
	}
	if l6 == 0 {
		goto A
	}
	ao = *I(p.Add(a, v(u(b))+8))
	ap = 1
	e = ao + ap
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	f = i(u(aK) >> (uint(ap) % 32))
	if 80 < f {
		goto B
	}
	o = f + -16
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+c<<2)), 0, 4))) = o
A:
	if l4 == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4+c<<2)), 0, 4))) = an
C:
	if l5 == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+c<<2)), 0, 4))) = n
D:
	O = c + 1
z:
	if y != 2 {
		P = O
		goto m
	}
	z = n
	A = O
c:
	if l7 == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = z
E:
	aU = Fn59458(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto n
	}
	m.G0 = b + 16
	return A
a:
	aR = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = Fn59458(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto n
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
n:
	return 0
o:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 40, 4)))
	aX = m.T0[ay].(func(*base.Module, i) j)(m, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	at = aX
	goto p
r:
	if T == 16777216 {
		goto F
	}
	l = d
f:
	w = *I(p.Add(a, v(u(b))+8))
	if w != 0 {
		goto G
	}
	x = 0
g:
	y = x
	goto v
s:
	switch d + -8204 {
	case 0:
		goto H
	case 1:
		k = 255
		goto d
	default:
	}
	U = d - C&2097151
	if 253 < u(U) {
		goto I
	}
	V = U
J:
	k = V
	goto d
H:
	k = 254
	goto d
I:
	V = -1
	goto J
e:
	H = G
	goto l
k:
	af = 0
	*I(p.Add(a, v(u(b))+8)) = af
	G = af
	goto e
j:
	aD = Fn59460(m, b, ad, ae, W)
	a = m.M
	H = aD
	goto l
K:
	ad = ac
	ae = F
	goto j
u:
	if g&1 != 0 {
		goto k
	}
	if 162 <= u(t) {
		goto L
	}
	h = s
h:
	ac = h + 1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if 16 <= u(F) {
		r = h
		s = ac
		g = F
		goto t
	}
	goto K
L:
	if !(215 < u(t)) {
		h = r + 2
		goto h
	}
	if !(251 < u(t)) {
		h = r + 3
		goto h
	}
	ab = 1
	h = s + i(u(g)>>(uint(ab)%32))&ab + 3
	goto h
F:
	switch d + -8204 {
	case 0:
		goto M
	case 1:
		l = 255
		goto f
	default:
	}
	ag = d - C&2097151
	if 253 < u(ag) {
		goto N
	}
	ah = ag
O:
	l = ah
	goto f
M:
	l = 254
	goto f
N:
	ah = -1
	goto O
G:
	ai = i(u(l)>>23)&256 + l
	K = *I(p.Add(a, v(u(b))+12))
	if K < 0 {
		goto P
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ai != aE {
		goto Q
	}
	L = 1
	aj = w + L
	*I(p.Add(a, v(u(b))+8)) = aj
	*I(p.Add(a, v(u(b))+12)) = K + -1
	if K != 0 {
		N = L
		goto i
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if u(ak) < 32 {
		N = L
		goto i
	}
	x = ak&1 ^ 3
	goto g
i:
	x = N
	goto g
P:
	aF = Fn59461(m, b, w, ai)
	a = m.M
	N = aF
	goto i
Q:
	al = 0
	*I(p.Add(a, v(u(b))+8)) = al
	x = al
	goto g
w:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	aZ = m.T0[aI].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	au = aZ
	goto x
m:
	if l2 <= an {
		z = n
		A = P
		goto c
	}
	aP = Fn60581(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = n
	d = aP
	c = P
	goto q
y:
	if y == 0 {
		z = n
		A = c
		goto c
	}
	P = c
	goto m
B:
	if !(107 < u(f)) {
		aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		o = f<<8 | aL + -20736
		goto b
	}
	if !(125 < u(f)) {
		aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
		aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		o = f<<16 | aM<<8 | aN + -7077888
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	ar = i(*B(p.Add(a, v(u(e))+1)))
	as = i(*B(p.Add(a, u(e))))
	if f == 126 {
		o = ar<<8 | as<<16 | aq
		goto b
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	o = ar<<16 | as<<24 | aq<<8 | aO
	goto b
}
func Fn60292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, U, b, V, W, X, g, j, Y, Z, A, aa, ab, B, ac, ad i
	var d, c, e, C, l, D, E, F, k, n, o, q, G, J, ae, r i
	var s, af, K, L, ag, ah, t, w, N, x, ai, O, aj, ak, al, P i
	var am, an, y, Q, ao, R, z, S, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, T, az, aA, aB, aC, aD i
	_, _, _, _ = W, ac, aq, ax
	f = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	V = 91
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 2))) = h(V)
	W = Fn60342(m, l1, b+6, f, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = g & -2
	if g < 4 {
		d = f
		c = j
		goto b
	}
	if j != g {
		d = f
		c = j
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z != 0 {
		d = f
		c = j
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if A == 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if aa == 0 {
		goto c
	}
	d = f
	c = g
b:
	if c <= d {
		goto f
	}
	e = d
g:
	C = *I(p.Add(a, v(u(l0))+8))
	l = e << 2
	D = C + l
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+4)), 0, 4)))
	if 1023 < u(E+-55297) {
		goto h
	}
	F = l + 8
	k = e
	n = F + C
	o = F
i:
	q = k + 2
	if c <= q {
		goto j
	}
	G = 8
	J = k + 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ae < 56320 {
		k = J
		n = n + G
		o = o + G
		goto i
	}
	r = o
	s = J
k:
	af = *I(p.Add(a, v(u(l0))+8))
	K = af + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if 57343 < L {
		w = s
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K+4)), 0, 4)))
	Fn60290(m, l1, L, ag+-1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	t = s + 2
	if t < c {
		r = r + 8
		s = t
		goto k
	}
	w = t
d:
	if q <= e {
		goto l
	}
	N = e + -2
	x = l
m:
	ai = *I(p.Add(a, v(u(l0))+8))
	O = ai + x
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O+4)), 0, 4)))
	Fn60290(m, l1, aj, ak+-1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	P = N + 2
	if P < k {
		N = P
		x = x + 8
		goto m
	}
l:
	y = w
n:
	if y < c {
		e = y
		goto g
	}
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if Q == 0 {
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if ao < 1 {
		goto e
	}
	R = 0
	z = R
	S = R
o:
	ap = 123
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 2))) = h(ap)
	aq = Fn60342(m, l1, b+10, 0, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+44))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+z)), 0, 4)))
	Fn60288(m, l1, au, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 125
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(aw)
	ax = Fn60342(m, l1, b+12, 0, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = S + 1
	az = *I(p.Add(a, v(u(l0))+44))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if T < aA {
		z = z + 4
		S = T
		goto o
	}
e:
	aB = 93
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(aB)
	aC = Fn60342(m, l1, b+14, 0, 1)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		m.G0 = b + 16
		return aC
	}
a:
	return 0
c:
	ab = 94
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 2))) = h(ab)
	B = 1
	ac = Fn60342(m, l1, b+8, 0, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = B
	c = g + -1
	goto b
h:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn60290(m, l1, am, E+-1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = e + 2
	goto n
j:
	w = q
	goto d
}
func Fn61842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, w, x, e, y, z, A, C, f, D, g i
	var h, E, F, G, H, k, K, l, L, N, n, O, P, Q, R, o j
	var S, q, T, V, r, W, X, Y, Z, s, aa, t, ab, ac, c, d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 540, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 552, 8)))
	if h == 0 {
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
	*J(p.Add(a, v(u(b))+184)) = E + h
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 560, 8)))
	*J(p.Add(a, v(u(b))+192)) = F + G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 568, 8)))
	if v(H) <= v(k) {
		goto b
	}
	*J(p.Add(a, v(u(b))+200)) = k
b:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 576, 8)))
	if v(l) <= v(K) {
		goto c
	}
	*J(p.Add(a, v(u(b))+208)) = l
c:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 584, 8)))
	*J(p.Add(a, v(u(b))+216)) = L + N
a:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 592, 8)))
	if n == 0 {
		goto d
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8)))
	*J(p.Add(a, v(u(b))+224)) = O + n
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 600, 8)))
	*J(p.Add(a, v(u(b))+232)) = P + Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 8)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 608, 8)))
	if v(R) <= v(o) {
		goto e
	}
	*J(p.Add(a, v(u(b))+240)) = o
e:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 8)))
	if v(q) <= v(S) {
		goto f
	}
	*J(p.Add(a, v(u(b))+248)) = q
f:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 624, 8)))
	*J(p.Add(a, v(u(b))+256)) = T + V
d:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 632, 8)))
	if r == 0 {
		goto g
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8)))
	*J(p.Add(a, v(u(b))+264)) = W + r
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 640, 8)))
	*J(p.Add(a, v(u(b))+272)) = X + Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 8)))
	if v(Z) <= v(s) {
		goto h
	}
	*J(p.Add(a, v(u(b))+280)) = s
h:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 656, 8)))
	if v(t) <= v(aa) {
		goto i
	}
	*J(p.Add(a, v(u(b))+288)) = t
i:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 664, 8)))
	*J(p.Add(a, v(u(b))+296)) = ab + ac
g:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+552)), 0, 8))) = c
	*J(p.Add(a, v(u(l1))+576)) = c
	d = -1
	*J(p.Add(a, v(u(l1))+568)) = d
	*J(p.Add(a, v(u(l1))+616)) = c
	*J(p.Add(a, v(u(l1))+608)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 656, 8))) = c
	*J(p.Add(a, v(u(l1))+648)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+560)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+584)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+592)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+600)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+624)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+632)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+640)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+664)), 0, 8))) = c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if w&1 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4))) = 0
j:
	if l2 == 0 {
		goto k
	}
	Fn61841(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto l
	}
k:
	e = *I(p.Add(a, v(u(l1))+8))
	y = 0
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	A = z & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(A))
	C = base.AtomicLoad32_8u(m, e, y)
	if C != 1 {
		goto m
	}
	f = 0
	base.AtomicStore32_8(m, e, f, f)
m:
	D = base.AtomicLoad32_8u(m, i(0), i(18548525))
	if D != 1 {
		goto n
	}
	g = 0
	base.AtomicStore32_8(m, g, i(18548525), g)
n:
	return
l:
	return
}
func Fn64797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, d, P, Q, h, C, R, l, D, e, E, n, S, T, U i
	var F, f, V, o, q, W, X, r, G, g, H, s, K, t, Y, w i
	var x, Z, y, z, aa, ab, ac, ad, ae, af, ag, L, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, A, N, as i
	var at, au j
	_, _, _, _, _, _, _ = aa, ad, af, aj, al, am, ao
	O = m.G0
	c = O - 32
	m.G0 = c
	if l0 != 0 {
		N = 1
		goto e
	}
	d = Fn9626(m, c+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = 0
	C = Fn64572(m, Q, 65536, h, h)
	a = m.M
	if C == h {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 0
i:
	R = *I(p.Add(a, u(d)))
	l = 0
	D = Fn64572(m, R, 2, l, l)
	a = m.M
	if D == l {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 13172
j:
	e = 64
k:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[44]))), 0, 1))))
	if E == 47 {
		goto f
	}
	if E == 92 {
		goto f
	}
	e = e + -1
	goto k
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	return N
c:
	N = A
	goto e
a:
	an = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	if an == 0 {
		goto m
	}
	m.ExcPending = 1
	goto b
f:
	n = 0
	switch e + -18 {
	case 0, 3:
		goto n
	default:
		f = n
	}
d:
	if f == 0 {
		goto g
	}
	V = *I(p.Add(a, u(d)))
	o = 0
	q = Fn64572(m, V, 512, o, o)
	a = m.M
	if q == o {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = f
	W = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = W
g:
	X = *I(p.Add(a, u(d)))
	r = 0
	G = Fn64572(m, X, 128, r, r)
	a = m.M
	if G == r {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 57
o:
	g = 64
p:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[44]))), 0, 1))))
	if H == 47 {
		goto h
	}
	if H == 92 {
		goto h
	}
	s = -1
	K = g + s
	if K != s {
		g = K
		goto p
	}
	t = s
q:
	Y = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, Y, 64, w, w)
	a = m.M
	if x == w {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 63 - t
	*I(p.Add(a, u(x))) = t + 509950
r:
	Z = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, Z, 256, y, y)
	a = m.M
	if z == y {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 6
	*I(p.Add(a, u(z))) = 313773
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 262799
	*I(p.Add(a, v(u(c))+4)) = 17818768
	*I(p.Add(a, u(c))) = 1017558
	aa = Fn9627(m, d, 13172, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto t
	}
	af = Fn9629(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818920, 1))))
	if ah != 0 {
		goto u
	}
	ai = 1
	*B(p.Add(a, k[45])) = b(ai)
	A = L
	goto c
n:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[46]))), 0, 1))))
	if S != 112 {
		f = n
		goto d
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[47]))), 0, 1))))
	if T != 108 {
		f = n
		goto d
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[48]))), 0, 1))))
	if U == 95 {
		goto v
	}
	F = 0
w:
	f = F
	goto d
v:
	F = 305676
	goto w
t:
	ac = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn9629(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
h:
	t = g
	goto q
u:
	aj = Fn9546(m, 17697072)
	a = m.M
	ak = *I(p.Add(a, k[49]))
	if ak != 0 {
		goto x
	}
	*I(p.Add(a, k[49])) = 15
x:
	al = Fn9514(m, 17697100)
	a = m.M
	am = Fn9550(m, 17697072)
	a = m.M
	A = L
	goto c
m:
	m.G0 = c
	ao = Fn9042(m, i(au))
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	Fn52473(m, 313773)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	A = 0
	goto c
l:
	return 0
}
func Fn64853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, g, e, ag, r, L, ah, d, ai, aj, ak, al, am, f, N, an i
	var ao, ap, aq, ar, s, as, at, au, c, l, av, aw, O, ax, n, t i
	var P, w, x, y, o, Q, R, ay, S, z, T, A, C, D, q, U i
	var V, az, W, aA, E, aB, X, aC, aD, aE, aF, aG, F, aH, aI, aJ i
	var aK, aL, aM, aN, Y, G, aO, K, aP, Z, aa, aQ, aR, aS, ab i
	var aT, aU, aV, ac, ad, ae, aW j
	af = m.G0
	g = af - 16
	m.G0 = g
	if l1 != 0 {
		goto g
	}
	ab = 0
h:
	m.G0 = g + 16
	return ab
g:
	e = Fn9012(m, 28)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = l0
	r = 0
	*B(p.Add(a, v(u(e))+18)) = b(r)
	*H(p.Add(a, v(u(e))+16)) = h(r)
	*I(p.Add(a, v(u(e))+12)) = l1
	*I(p.Add(a, v(u(e))+8)) = r
	L = Fn9012(m, 9272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = Fn24075(m, L, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = d
	if l0 == 0 {
		goto j
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3380, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3380, 4))) = ak
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5172, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5172, 1))) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6228, 4))) = am
	aU = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(d))+1440)) = aU & 262144
k:
	aE = m.G1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+376)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6204, 4))) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	F = Fn20551(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+3120)) = F
	*I(p.Add(a, v(u(d))+1712)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6208, 4))) = F
	*I(p.Add(a, v(u(d))+3124)) = d + 4444
	aI = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+384)), 0, 4))) = d
	aJ = 1
	*B(p.Add(a, v(u(d))+v(k[50]))) = b(aJ)
	aK = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aK+380)), 0, 4))) = d + 12
	aL = Fn9565(m)
	a = m.M
	*I(p.Add(a, v(u(d))+v(k[51]))) = aL
	aM = *I(p.Add(a, k[52]))
	Fn20544(m, aM, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ac = base.I64_extend_i32_u(l1)
	ad = ac * 1200
	if base.I32_wrap_i64(j(v(ad)>>32)) != 0 {
		goto l
	}
	Y = base.I32_wrap_i64(ad)
m:
	G = Fn9014(m, Y)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	K = G
n:
	aP = Fn12388(m, K)
	a = m.M
	Z = 1200
	if aP+Z != G+l1*1200 {
		K = K + Z
		goto n
	}
	*I(p.Add(a, u(e))) = G
	ae = ac * 400
	if base.I32_wrap_i64(j(v(ae)>>32)) != 0 {
		goto o
	}
	aa = base.I32_wrap_i64(ae)
p:
	aQ = Fn9014(m, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = aQ
	ab = e
	goto h
b:
	return 0
a:
	aS = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, e, 28)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
i:
	aj = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, L, 9272)
	a = m.M
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3380, 4))) = g + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4260, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if N == 116115 {
		goto c
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if 12 < u(ao) {
		s = N
		goto q
	}
	ap = Fn28750(m, f, 12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	ar = *I(p.Add(a, u(f)))
	s = ar
q:
	*I(p.Add(a, v(u(f))+4)) = 12
	as = 0
	at = *I(p.Add(a, k[53]))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 4))) = at
	aV = *J(p.Add(a, k[54]))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = aV
	au = *I(p.Add(a, u(f)))
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 1))) = b(as)
	*I(p.Add(a, v(u(f))+8)) = an
c:
	c = *I(p.Add(a, v(u(d))+v(k[15])))
	l = 9359917
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if aw != 1 {
		goto r
	}
	O = 0
	*I(p.Add(a, v(u(c))+72)) = O
	*B(p.Add(a, v(u(c))+76)) = b(O)
	ax = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, ax)
	a = m.M
r:
	n = 0
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*I(p.Add(a, v(u(c))+72)) = n
	*I(p.Add(a, v(u(c))+64)) = n
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = av
	t = Fn9478(m, l)
	a = m.M
	if t == n {
		goto s
	}
	P = 95
	if u(t) < u(P) {
		goto t
	}
	w = P
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = w
	x = l
	y = w
	o = c + 100
v:
	if y == 0 {
		goto w
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(Q)
	R = 1
	if Q != 0 {
		x = x + R
		y = y + -1
		o = o + R
		goto v
	}
d:
	z = Fn9478(m, l)
	a = m.M
	if z == 0 {
		goto x
	}
	T = 255
	if u(z) < u(T) {
		goto y
	}
	A = T
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = A
	C = A
	D = l
	q = c + 564
A:
	if C == 0 {
		goto B
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(U)
	V = 1
	if U != 0 {
		C = C + -1
		D = D + V
		q = q + V
		goto A
	}
e:
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(aA)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if E == 0 {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4260, 4)))
	if aB != c {
		goto f
	}
	X = 1
	base.AtomicStore32_8(m, E, i(9081), X)
	aC = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, aC, i(9082), X)
f:
	aD = 0
	*B(p.Add(a, v(u(e))+18)) = b(aD)
	goto k
s:
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = S
	*B(p.Add(a, v(u(c))+100)) = b(S)
	goto d
t:
	w = t
	goto u
w:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ay)
	goto d
x:
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = W
	*B(p.Add(a, v(u(c))+564)) = b(W)
	goto e
y:
	A = z
	goto z
B:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(az)
	goto e
l:
	Y = -1
	goto m
o:
	aa = -1
	goto p
}
func Fn64926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, d, D, Q, R, S, T, E, f, l, U, V, W, b, X, Y i
	var n, F, Z, o, G, c, H, q, aa, ab, ac, ad, K, e, ae, r i
	var s, af, ag, t, L, g, N, w, O, x, ah, y, z, ai, A, C i
	var aj, ak, al, am, an, ao, ap, aq, ar, h i
	var as j
	_, _, _ = al, ao, aq
	P = m.G0
	d = P - 32
	m.G0 = d
	D = 2
	if l1 == 0 {
		f = D
		goto b
	}
	Q = Fn9471(m, l1, 883437)
	a = m.M
	if Q == 0 {
		f = D
		goto b
	}
	R = Fn9471(m, l1, 854480)
	a = m.M
	if R == 0 {
		goto i
	}
	S = Fn9471(m, l1, 769183)
	a = m.M
	if S != 0 {
		goto j
	}
	f = 3
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	l = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 4)))
	if U == l {
		h = l
		goto c
	}
	V = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 1500, 4))) = 5
	h = l
c:
	m.G0 = d + 32
	return h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 4)))
	if W != 0 {
		goto k
	}
	h = 0
	goto c
j:
	T = Fn9471(m, l1, 753007)
	a = m.M
	if T != 0 {
		goto l
	}
	E = 4
m:
	f = E
	goto b
l:
	E = 2
	goto m
k:
	b = Fn9626(m, d+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = 0
	F = Fn64572(m, Y, 65536, n, n)
	a = m.M
	if F == n {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
n:
	Z = *I(p.Add(a, u(b)))
	o = 0
	G = Fn64572(m, Z, 2, o, o)
	a = m.M
	if G == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 13931
o:
	c = 510087
p:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 1))))
	if H == 47 {
		goto e
	}
	if H == 92 {
		goto e
	}
	c = c + -1
	goto p
a:
	return 0
e:
	q = 0
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-3)), 0, 1))))
	if aa != 114 {
		e = q
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	if ab != 112 {
		e = q
		goto d
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	if ac != 108 {
		e = q
		goto d
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ad == 95 {
		goto q
	}
	K = 0
r:
	e = K
d:
	if e == 0 {
		goto f
	}
	ae = *I(p.Add(a, u(b)))
	r = 0
	s = Fn64572(m, ae, 512, r, r)
	a = m.M
	if s == r {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	af = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = af
f:
	ag = *I(p.Add(a, u(b)))
	t = 0
	L = Fn64572(m, ag, 128, t, t)
	a = m.M
	if L == t {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 93
s:
	g = 69
t:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[55]))), 0, 1))))
	if N == 47 {
		goto g
	}
	if N == 92 {
		goto g
	}
	w = -1
	O = g + w
	if O != w {
		g = O
		goto t
	}
	x = w
u:
	ah = *I(p.Add(a, u(b)))
	y = 0
	z = Fn64572(m, ah, 64, y, y)
	a = m.M
	if z == y {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 68 - x
	*I(p.Add(a, u(z))) = x + 510015
v:
	ai = *I(p.Add(a, u(b)))
	A = 0
	C = Fn64572(m, ai, 256, A, A)
	a = m.M
	if C == A {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 27
	*I(p.Add(a, u(C))) = 378030
w:
	aj = Fn11009(m, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aj
	al = Fn9627(m, b, 13931, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	aq = Fn9629(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = 1
	goto c
q:
	K = 305676
	goto r
h:
	an = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ao = Fn9629(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
g:
	x = g
	goto u
}
func Fn65841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, A, C, D, E, q, ah, F, G, ai, r, s, K, aj, t i
	var ak, L, al, N, c, O, P, am, Q, R, S, T, U, d, V, e i
	var w, an, ao, W, X, o, Y, x, Z, aa, ab, f, k, ap, aq, ac i
	var g, y, ar, as, ad, h, l, ae, af, z i
	var ag, at, au j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 - n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	C = i(1) << (uint(A) % 32)
	D = b - C
	if u(b) < u(D) {
		goto f
	}
	E = D
g:
	q = *I(p.Add(a, v(u(l0))+16))
	ah = *I(p.Add(a, v(u(l0))+184))
	F = i(1) << (uint(ah) % 32)
	if u(F) < u(b-q) {
		goto h
	}
	G = q
i:
	ai = *I(p.Add(a, v(u(l0))+24))
	if ai != 0 {
		goto j
	}
	r = G
k:
	s = *I(p.Add(a, v(u(l0))+28))
	if u(b) < u(s) {
		goto l
	}
	K = b
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	t = -1
	ak = *I(p.Add(a, v(u(l0))+192))
	ag = base.I64_extend_i32_u(64 - ak)
	L = *I(p.Add(a, v(u(l0))+92))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	N = *I(p.Add(a, v(u(l0))+100))
	c = s
n:
	if K == c {
		goto o
	}
	O = 2
	at = *J(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 8)))
	P = L + base.I32_wrap_i64(j(v(at*-3523014627271114752)>>(uint(ag)%64)))<<(uint(O)%32)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+c&i(j(t<<(uint(A)%32))^j(t))<<(uint(O)%32))), 0, 4))) = am
	*I(p.Add(a, u(P))) = c
	if al == 0 {
		c = c + 1
		goto n
	}
o:
	*I(p.Add(a, v(u(l0))+28)) = b
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(L+base.I32_wrap_i64(j(v(au*-3523014627271114752)>>(uint(ag)%64)))<<2)), 0, 4)))
	if u(Q) < u(r) {
		z = 3
		goto a
	}
	R = -3
	S = 4
	T = 3
	U = l2 + R
	d = Q
	V = i(1) << (uint(aj) % 32)
	e = T
p:
	w = n + d
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w+e+-3)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1+R+e)), 0, 4)))
	if an != ao {
		l = e
		goto b
	}
	if u(l1) < u(U) {
		goto q
	}
	f = l1
	k = w
r:
	if u(l2+-1) <= u(f) {
		g = f
		y = k
		goto c
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if ap != aq {
		g = f
		y = k
		goto c
	}
	ac = 2
	g = f + ac
	y = k + ac
c:
	if u(l2) <= u(g) {
		ad = g
		goto s
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ad = g + base.B2i32(ar == as)
s:
	h = ad - l1
d:
	if u(h) <= u(e) {
		l = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + T - d
	if l1+h == l2 {
		z = h
		goto a
	}
	l = h
b:
	if u(d) <= u(E) {
		goto e
	}
	ae = V + -1
	if ae == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(N+d&i(j(C)+j(t))<<2)), 0, 4)))
	if u(r) <= u(af) {
		d = af
		V = ae
		e = l
		goto p
	}
	z = l
a:
	return z
f:
	E = 0
	goto g
h:
	G = b - F
	goto i
j:
	r = q
	goto k
l:
	K = s
	goto m
e:
	return l
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	X = *I(p.Add(a, u(l1)))
	if W != X {
		goto t
	}
	o = 0
u:
	Y = n + S + d + o
	x = l1 + S + o
	if u(U) <= u(x) {
		f = x
		k = Y
		goto r
	}
	Z = o + 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aa == ab {
		o = Z
		goto u
	}
	h = i(u(base.I32_ctz(ab^aa))>>3) + Z
	goto d
t:
	h = i(u(base.I32_ctz(X^W)) >> 3)
	goto d
}
func Fn65842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, A, C, D, E, q, ah, F, G, ai, r, s, K, aj, t i
	var ak, L, al, N, c, O, P, am, Q, R, S, T, U, d, V, e i
	var w, an, ao, W, X, o, Y, x, Z, aa, ab, f, k, ap, aq, ac i
	var g, y, ar, as, ad, h, l, ae, af, z i
	var ag, at, au j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 - n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	C = i(1) << (uint(A) % 32)
	D = b - C
	if u(b) < u(D) {
		goto f
	}
	E = D
g:
	q = *I(p.Add(a, v(u(l0))+16))
	ah = *I(p.Add(a, v(u(l0))+184))
	F = i(1) << (uint(ah) % 32)
	if u(F) < u(b-q) {
		goto h
	}
	G = q
i:
	ai = *I(p.Add(a, v(u(l0))+24))
	if ai != 0 {
		goto j
	}
	r = G
k:
	s = *I(p.Add(a, v(u(l0))+28))
	if u(b) < u(s) {
		goto l
	}
	K = b
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	t = -1
	ak = *I(p.Add(a, v(u(l0))+192))
	ag = base.I64_extend_i32_u(64 - ak)
	L = *I(p.Add(a, v(u(l0))+92))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	N = *I(p.Add(a, v(u(l0))+100))
	c = s
n:
	if K == c {
		goto o
	}
	O = 2
	at = *J(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 8)))
	P = L + base.I32_wrap_i64(j(v(at*-3523014627193847808)>>(uint(ag)%64)))<<(uint(O)%32)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+c&i(j(t<<(uint(A)%32))^j(t))<<(uint(O)%32))), 0, 4))) = am
	*I(p.Add(a, u(P))) = c
	if al == 0 {
		c = c + 1
		goto n
	}
o:
	*I(p.Add(a, v(u(l0))+28)) = b
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(L+base.I32_wrap_i64(j(v(au*-3523014627193847808)>>(uint(ag)%64)))<<2)), 0, 4)))
	if u(Q) < u(r) {
		z = 3
		goto a
	}
	R = -3
	S = 4
	T = 3
	U = l2 + R
	d = Q
	V = i(1) << (uint(aj) % 32)
	e = T
p:
	w = n + d
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w+e+-3)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1+R+e)), 0, 4)))
	if an != ao {
		l = e
		goto b
	}
	if u(l1) < u(U) {
		goto q
	}
	f = l1
	k = w
r:
	if u(l2+-1) <= u(f) {
		g = f
		y = k
		goto c
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	if ap != aq {
		g = f
		y = k
		goto c
	}
	ac = 2
	g = f + ac
	y = k + ac
c:
	if u(l2) <= u(g) {
		ad = g
		goto s
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ad = g + base.B2i32(ar == as)
s:
	h = ad - l1
d:
	if u(h) <= u(e) {
		l = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + T - d
	if l1+h == l2 {
		z = h
		goto a
	}
	l = h
b:
	if u(d) <= u(E) {
		goto e
	}
	ae = V + -1
	if ae == 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(N+d&i(j(C)+j(t))<<2)), 0, 4)))
	if u(r) <= u(af) {
		d = af
		V = ae
		e = l
		goto p
	}
	z = l
a:
	return z
f:
	E = 0
	goto g
h:
	G = b - F
	goto i
j:
	r = q
	goto k
l:
	K = s
	goto m
e:
	return l
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	X = *I(p.Add(a, u(l1)))
	if W != X {
		goto t
	}
	o = 0
u:
	Y = n + S + d + o
	x = l1 + S + o
	if u(U) <= u(x) {
		f = x
		k = Y
		goto r
	}
	Z = o + 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aa == ab {
		o = Z
		goto u
	}
	h = i(u(base.I32_ctz(ab^aa))>>3) + Z
	goto d
t:
	h = i(u(base.I32_ctz(X^W)) >> 3)
	goto d
}
func Fn66273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, ag, h, ah, l, z, A, C, e, f, D, E, F, G, H, ai i
	var K, L, n, c, o, g, N, q, d, O, aj, P, Q, r, R, s i
	var ak, S, T, U, t, V, W, X, w, Y, al, am, an, Z, ao, k i
	var aa, x, ab, ac, ad, y, ae, ap i
	var aq, ar, as, at, au, av, aw, ax, ay j
	if l1 != 10 {
		if l1 != 0 {
			ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
			h = i(u(ag) >> 1)
		} else {
			af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
			h = af + -1
		}
	} else {
		h = 0
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 1))) = b(h)
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	l = ah - h
	*B(p.Add(a, v(u(l0))+6)) = b(l)
	z = l0 + 8
	A = i(*B(p.Add(a, v(u(l2))+6)))
	if A == 0 {
		K = l
	} else {
		C = 24
		e = z + l&255*C
		f = l2 + 8
		D = A * C
		for {
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aq
			E = 16
			ar = *J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 8))) = ar
			F = 8
			as = *J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+F)), 0, 8))) = as
			G = 24
			H = D + -24
			if H != 0 {
				e = e + G
				f = f + G
				D = H
				continue
			}
			break
			break
		}
		ai = i(*B(p.Add(a, v(u(l0))+6)))
		K = ai
	}
	L = K + -1
	*B(p.Add(a, v(u(l0))+6)) = b(L)
	n = z + L&255*24
	c = *I(p.Add(a, u(l0)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	g = i(*B(p.Add(a, v(u(l0))+4)))
	if u(o) <= u(g) {
		P = o
	} else {
		N = 24
		q = (o - g) & 255 * N
		for {
			d = c + g*N + q
			at = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = at
			au = *J(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = au
			av = *J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = av
			O = q + -24
			if O != 0 {
				q = O
				continue
			}
			break
			break
		}
		aj = i(*B(p.Add(a, v(u(c))+6)))
		P = aj
	}
	Q = 24
	r = c + g*Q
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	R = 16
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(n+R)), 0, 8)))
	s = P + 1
	*B(p.Add(a, v(u(c))+6)) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(r+Q)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(r+R)), 0, 8))) = ax
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if ak != 0 {
	} else {
		S = g + 1
		T = s & 255
		if u(T) <= u(S) {
		} else {
			U = c + 248
			t = s
			V = T
			for {
				W = 2
				X = t + -1
				w = X & 255
				Y = *I(p.Add(a, base.MemoryEA(m, v(u(U+w<<(uint(W)%32))), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(U+V<<(uint(W)%32))), 0, 4))) = Y
				*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))) = b(t)
				if u(S) < u(w) {
					t = X
					V = w
					continue
				}
				break
				break
			}
		}
	}
	al = *I(p.Add(a, u(l0)))
	am = i(*B(p.Add(a, v(u(l0))+4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(al+(am+1)&255<<2+248)), 0, 4))) = l2
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if an != 0 {
	} else {
		Z = 248
		ao = i(*B(p.Add(a, v(u(l0))+6)))
		k = 0
		aa = ao
		for {
			x = 255
			ab = 2
			ac = 1
			ad = aa + ac
			y = *I(p.Add(a, base.MemoryEA(m, v(u(l0+Z+ad&x<<(uint(ab)%32))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l2+Z+k&x<<(uint(ab)%32))), 0, 4))) = y
			*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l2
			*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))) = b(k)
			ae = k + ac
			ap = i(*B(p.Add(a, v(u(l2))+6)))
			if u(ae&x) <= u(ap) {
				k = ae
				aa = ad
				continue
			}
			break
			break
		}
	}
	return
}
