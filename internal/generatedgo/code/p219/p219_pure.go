package p219

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p218"
	"sync/atomic"
	p "unsafe"
)

func Fn460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, x, y, e, z, A, C, D, E, F, G, f, g, H, K i
	var h, L, N, O, c, P, Q, k, R, S, l, T, U, V, n, W i
	var o i
	var q, X, d, r, s, t j
	b = Fn454(m)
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
	Fn2573(m, 523323, 442, 281637)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 524308, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 8)))
	if q != 0 {
		d = q
		goto f
	}
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	X = m.T0[D].(func(*base.Module) j)(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = X
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 680, 8))) = d
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 688, 8)))
	s = r + d
	if v(s) < v(r) {
		goto g
	}
	t = s
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 696, 8))) = t
	F = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, v(u(l0))+1880)) = f
	if l1 == f {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 1))))
	if K&8 != 0 {
		goto c
	}
	h = *I(p.Add(a, u(g)))
	if h < 772 {
		goto c
	}
	if h != 65536 {
		goto b
	}
c:
	L = Fn458(m, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	Fn456(m, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return 0
	}
a:
	return 0
g:
	t = -1
	goto h
d:
	c = *I(p.Add(a, v(u(l0))+1844))
	if u(c) < 33 {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 523323, 474, 281637)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn456(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, v(u(b))+584)) = 0
	goto d
i:
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, b+624, l0+1848, c)
j:
	l = 0
	*I(p.Add(a, v(u(b))+672)) = l
	T = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, u(b))) = T
	U = *I(p.Add(a, v(u(l0))+1844))
	*I(p.Add(a, v(u(b))+620)) = U
	*I(p.Add(a, v(u(l0))+1880)) = b
	V = i(*B(p.Add(a, v(u(l0))+221)))
	if V&2 == l {
		o = 1
		goto k
	}
	n = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 772, 4)))
	*I(p.Add(a, v(u(b))+772)) = W | n
	o = n
k:
	return o
}
func Fn926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, K, d, q, L, N, O, r, s, e, t, w, x, g, P, Q i
	var k, R, y, c, S, T, l, z, U, V, W, A, f, X, Y, Z i
	var C, aa, D, ab, E, ac, ad, ae, af, ag, F, ah, ai, aj, n, ak i
	var al, am, G i
	var an, ao, ap, aq j
	_, _ = ae, al
	o = l1
	K = m.G0
	d = K - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	*B(p.Add(a, v(u(d))+15)) = b(o)
	q = 8
	L = i(u(o) >> (uint(q) % 32))
	*B(p.Add(a, v(u(d))+14)) = b(L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 276, 4)))
	r = d + q
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if s != 0 {
		goto b
	}
	g = 0
c:
	if g != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 523650, 1205, 425694)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	G = k
e:
	m.G0 = d + 16
	return G
d:
	y = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if T != 0 {
		goto f
	}
	l = 12
g:
	z = S + l
	if z == 0 {
		goto h
	}
	U = *I(p.Add(a, v(u(l0))+168))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	base.MemoryCopy(m, V, W, z)
h:
	A = 0
	*I(p.Add(a, v(u(l0))+180)) = A
	f = *I(p.Add(a, v(u(l0))+924))
	X = i(*B(p.Add(a, u(c))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 1))) = b(X)
	Y = i(*H(p.Add(a, v(u(c))+8)))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 296, 2))) = h(Y)
	Z = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 304, 4))) = Z
	*I(p.Add(a, v(u(f))+300)) = A
	C = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+292)) = C
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2328, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(l0))+2328)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 372, 4))) = 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(l0))+2336)) = E
	*I(p.Add(a, v(u(l0))+176)) = C + l
	ac = *I(p.Add(a, v(u(l0))+44))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i) i)(m, E, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(c))+20))
	if ag != 0 {
		goto i
	}
	F = 22
j:
	ah = Fn916(m, l0, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2336)) = ab
	*I(p.Add(a, v(u(l0))+2328)) = aa
	aj = *I(p.Add(a, v(u(l0))+924))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 372, 4))) = n
	ak = *I(p.Add(a, v(u(l0))+44))
	al = Fn1277(m, ak, 11, n, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = ah
	goto e
b:
	e = s
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if t != 0 {
		goto l
	}
	w = 0
m:
	ap = *J(p.Add(a, u(e)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if ap == aq {
		goto n
	}
	x = w
o:
	g = x
	goto c
p:
	w = e
	goto m
l:
	an = *J(p.Add(a, u(e)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if an != ao {
		e = t
		goto k
	}
	goto p
n:
	x = e
	goto o
a:
	return 0
f:
	l = y
	goto g
i:
	F = 20
	goto j
}
func Fn3178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, b, d, e, n, o, q, r, s, t, w, x, y, z, A i
	var k, B, C, g, D, E, h, F, G, H, J, K, L, N, O, P i
	var j, Q, R, S, T, U, V, W, X, Y, Z, c i
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, v(u(l2))+24)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	e = Fn3247(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 920 {
		goto d
	}
	if e == 116 {
		goto e
	}
	if e == 408 {
		goto f
	}
	if e != 28 {
		goto g
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	switch q + -2 {
	case 0:
		goto h
	default:
		c = f
	case 3:
		goto i
	}
b:
	m.G0 = b + 16
	return c
c:
	W = Fn3145(m, l0, l1, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, Y, 529188, 1653)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = W
	goto b
i:
	R = Fn3253(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn1713(m, R, b+12, 0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+28)) = T
	V = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l2))+24)) = V
	goto c
g:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 529188, 1648, 27869)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 224, j, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = j
	goto b
f:
	k = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if C != 5 {
		c = k
		goto b
	}
	g = Fn3130(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	h = Fn1416(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(g))+12))
	H = *I(p.Add(a, v(u(g))+16))
	if h == 0 {
		c = k
		goto b
	}
	J = Fn2093(m, G, H, 2, b+12, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+28)) = J
	L = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l2))+24)) = L
	Fn1420(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x != 2 {
		c = 0
		goto b
	}
	y = Fn3241(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 64, 4)))
		*I(p.Add(a, v(u(l2))+24)) = A
		goto c
	}
a:
	return 0
h:
	r = Fn3253(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	*I(p.Add(a, v(u(l2))+24)) = t
	goto c
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var A, b, l, B, n, C, o, D, d, q, E, r, e, h, F, k i
	var s, f, G, c, g, t, H, w, K, L, N, O, x, P, Q, y i
	var R, S, T, U, V, W, z, X, Y j
	A = m.G0
	b = A - 144
	m.G0 = b
	l = Fn2817(m, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = Fn2934(m, l8, 1071613, l9)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	y = 0
c:
	m.G0 = b + 144
	return y
a:
	return 0
b:
	o = Fn2926(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	x = 0
e:
	Fn2927(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2939(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = x
	goto c
d:
	d = b + 32
	q = 0
	if l == q {
		r = q
		goto f
	}
	E = Fn9478(m, l)
	a = m.M
	r = E
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = r
	*I(p.Add(a, v(u(d))+8)) = l
	*I(p.Add(a, v(u(d))+4)) = 4
	*I(p.Add(a, u(d))) = 66308
	e = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = l3
	*I(p.Add(a, v(u(e))+8)) = l2
	*I(p.Add(a, v(u(e))+4)) = 5
	*I(p.Add(a, u(e))) = 30181
	h = b + 28
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = F
	k = b + 20
	R = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = S
	s = b + 72
	if l5 == 0 {
		c = s
		goto g
	}
	f = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = l6
	*I(p.Add(a, v(u(f))+8)) = l5
	*I(p.Add(a, v(u(f))+4)) = 5
	*I(p.Add(a, u(f))) = 300088
	G = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = G
	T = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = T
	U = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = U
	c = b + 92
g:
	g = b + 12
	t = 0
	if l4 == t {
		w = t
		goto h
	}
	H = Fn9478(m, l4)
	a = m.M
	w = H
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = w
	*I(p.Add(a, v(u(g))+8)) = l4
	*I(p.Add(a, v(u(g))+4)) = 4
	*I(p.Add(a, u(g))) = 354757
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = K
	V = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = V
	W = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = W
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = z
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = L
	X = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = Y
	N = Fn2931(m, o, l0, l1, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = base.B2i32(0 < N)
	goto e
}
func Fn3506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, d, k, l, n, c, g, h, y, e, z, A, B, C, o i
	var D, E, F, G, f, H, J, K, L, q, N, O, P, r, Q, R i
	var S, T, U, j, V, s, t, w i
	_ = S
	x = m.G0
	b = x - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = 1
	if u(k) < u(d) {
		goto g
	}
	l = k
h:
	if d != 0 {
		goto i
	}
	n = 22
j:
	c = l
	g = 1
k:
	if c <= n {
		goto l
	}
	w = g
m:
	m.G0 = b + 16
	return w
g:
	l = d
	goto h
i:
	n = d
	goto j
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	h = Fn3963(m, l0, c, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	A = *I(p.Add(a, v(u(l1))+12))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, e, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto n
	}
	j = -1
o:
	Fn3964(m, l0, c, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	if j < s {
		w = s
		goto m
	}
	if j != 0 {
		goto p
	}
	t = 0
q:
	c = c + 1
	g = t
	goto k
a:
	return 0
n:
	o = *I(p.Add(a, v(u(l1))+8))
	if o != 0 {
		goto r
	}
	*I(p.Add(a, v(u(b))+12)) = 1
s:
	if h == 0 {
		goto b
	}
	f = h
t:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if H == 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(l1))+28))
	K = *I(p.Add(a, v(u(l1))+16))
	m.T0[K].(func(*base.Module, i, i, i, i))(m, l0, f, e, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = f + 16
	goto t
c:
	Q = *I(p.Add(a, v(u(l1))+28))
	R = *I(p.Add(a, v(u(l1))+20))
	S = m.T0[R].(func(*base.Module, i) i)(m, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(b))+12))
	j = U
	goto o
d:
	*I(p.Add(a, v(u(b))+12)) = r
	goto c
e:
	r = 1
	goto d
f:
	r = -1
	goto d
r:
	D = *I(p.Add(a, v(u(l1))+28))
	E = m.T0[o].(func(*base.Module, i, i, i, i, i) i)(m, l0, c, e, D, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		goto e
	}
	goto s
b:
	q = *I(p.Add(a, v(u(l1))+24))
	if q == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(l1))+28))
	O = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l0, c, e, N, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	goto f
p:
	t = g
	goto q
}
func Fn3947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, d, h, A, C, D, E, F, c, G, H, J, K, L, N, O i
	var s, P, Q, k, R, t, S, T, V, w, W, l, x, y, e, n i
	var o, X, Y, Z, f, aa, ab, ac, ad, j, q, ae, af, ag, ah, ai i
	var aj, ak, al, r, am, an, ao, g i
	_, _, _, _, _, _, _ = O, P, ac, af, ah, ak, am
	z = m.G0
	d = z - 16
	m.G0 = d
	h = -1
	if l0 == 0 {
		g = h
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if A == 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+40))
	D = Fn4498(m, C, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		g = h
		goto b
	}
g:
	F = *I(p.Add(a, v(u(l0))+40))
	c = Fn3934(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	J = Fn9558(m, H)
	a = m.M
	if base.B2i32(J == 0) == 0 {
		g = h
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = Fn9564(m, K)
	a = m.M
	if L == 0 {
		goto d
	}
	N = *I(p.Add(a, v(u(c))+16))
	O = Fn9562(m, N)
	a = m.M
	g = h
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	s = -1
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0+16, i(0), 4))), base.Ui32(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = Q + s
	k = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if R < k {
		goto h
	}
	t = 0
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	j = base.B2i32(l1 == t) | base.B2i32(S&1 == t)
e:
	if c == 0 {
		r = j
		goto f
	}
	q = j
i:
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn9562(m, ae)
	a = m.M
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ah = Fn9562(m, ag)
	a = m.M
	ai = *I(p.Add(a, v(u(d))+12))
	if 0 < ai {
		r = q
		goto f
	}
	aj = *I(p.Add(a, v(u(l0))+40))
	ak = Fn2406(m, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = q
f:
	if r != 0 {
		goto j
	}
	am = Fn3915(m, l0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	ao = *I(p.Add(a, v(u(d))+12))
	g = ao
	goto b
h:
	T = i(*B(p.Add(a, u(l0))))
	V = T & 253
	*B(p.Add(a, u(l0))) = b(V)
	if l2 == 0 {
		j = k
		goto e
	}
	if c == 0 {
		j = k
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if w != 0 {
		goto k
	}
	l = -1
l:
	x = 0
	if x < l {
		goto m
	}
	y = x
n:
	e = 0
o:
	if y == e {
		q = 1
		goto i
	}
	n = *I(p.Add(a, v(u(c))+8))
	o = 0
	if n == o {
		f = o
		goto c
	}
	if e < 0 {
		f = o
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if X <= e {
		f = 0
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+e<<2)), 0, 4)))
	f = Z
c:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	ab = *I(p.Add(a, v(u(f))+8))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l0, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = e + 1
	goto o
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	l = W
	goto l
m:
	y = l
	goto n
}
func Fn3992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, w, c, D, b, E, F, G, H, x, j, J, K, L, N, y i
	var O, g, z, k, d, l, n, P, Q, R, e, S, T, U, V, W i
	var X, Y, o, Z, A, aa, f, q, r, ab, ac, ad, h, ae, af, ag i
	var C, ah, ai, s i
	_, _, _, _ = K, W, ae, ai
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn3934(m, w)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		s = t
		goto b
	}
	b = Fn3730(m, 20, 529502, 2178)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		s = t
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l4
	*I(p.Add(a, v(u(b))+12)) = l3
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	G = Fn9564(m, F)
	a = m.M
	if G == 0 {
		goto h
	}
	Fn3734(m, b, 529502, 2188)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
b:
	return s
a:
	return 0
h:
	x = 0
	j = Fn2764(m, w, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	K = m.T0[l3].(func(*base.Module, i, i) i)(m, j, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn3734(m, j, 529502, 2195)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	y = *I(p.Add(a, v(u(c))+4))
	if y != 0 {
		goto j
	}
	g = -1
k:
	z = 0
	if z < g {
		goto l
	}
	k = z
m:
	d = x
n:
	if k == d {
		o = k
		goto e
	}
	l = *I(p.Add(a, v(u(c))+4))
	n = 0
	if l == n {
		e = n
		goto c
	}
	if d < 0 {
		e = n
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if P <= d {
		e = 0
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+d<<2)), 0, 4)))
	e = R
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	T = Fn9558(m, S)
	a = m.M
	if base.B2i32(T == 0) == 0 {
		goto f
	}
	U = i(*B(p.Add(a, u(e))))
	V = *I(p.Add(a, v(u(e))+4))
	W = Fn9562(m, V)
	a = m.M
	if U&2 == 0 {
		goto o
	}
	X = m.T0[l1].(func(*base.Module, i, i) i)(m, e, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
o:
	d = d + 1
	goto n
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	g = O
	goto k
l:
	k = g
	goto m
e:
	if o != g {
		goto p
	}
	Z = *I(p.Add(a, v(u(c))+8))
	A = Fn4792(m, Z, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < A {
		C = A
		goto g
	}
p:
	f = o
q:
	if f < 0 {
		goto r
	}
	q = *I(p.Add(a, v(u(c))+4))
	r = 0
	if q == r {
		h = r
		goto d
	}
	if f < 0 {
		h = r
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ab <= f {
		h = 0
		goto d
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+f<<2)), 0, 4)))
	h = ad
d:
	ae = m.T0[l2].(func(*base.Module, i, i) i)(m, h, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = f + -1
	goto q
s:
	o = d
	goto e
f:
	goto s
g:
	ah = *I(p.Add(a, v(u(c))+16))
	ai = Fn9562(m, ah)
	a = m.M
	s = C
	goto b
r:
	Fn3734(m, b, 529502, 2229)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 0
	goto g
}
func Fn4203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, g, s, t, w, x, y, e, z, A, f, B, h, C, j i
	var D, E, c, F, k, G, H, J, K, L, l, n, N, O, P, Q i
	var R, o, S, q, T, U, V, d i
	r = m.G0
	b = r - 1104
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1100, 4))) = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s != 0 {
		goto d
	}
	d = 1
b:
	m.G0 = b + 1104
	return d
d:
	if l3 != 0 {
		goto e
	}
	t = Fn4194(m, b, 1024, 0, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = t
f:
	if -1 < e {
		goto g
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531341, 469, 235857)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 9, 104, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = f
	goto b
e:
	x = m.T0[l3].(func(*base.Module, i, i, i, i) i)(m, b, 1024, 0, l4)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto f
	}
a:
	return 0
g:
	h = 0
	C = *I(p.Add(a, u(l0)))
	j = l0 + 4
	D = Fn2778(m, C, 9490676, j, b, e, 1, b+1024, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = h
		goto b
	}
	c = Fn2713(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		d = h
		goto b
	}
	k = 0
	G = *I(p.Add(a, u(l0)))
	H = Fn2738(m, c, G, k, b+1024, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	K = Fn2726(m, c, l1, b+1100, l1, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(b))+1100))
	*I(p.Add(a, u(l2))) = l
	n = Fn2731(m, c, l1+l, b+1100)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	O = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, v(u(b))+1100))
	*I(p.Add(a, u(l2))) = O + P
	q = n
h:
	Fn2714(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn3737(m, b, 1024)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn3737(m, b+1024, 64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = q
	goto b
c:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 531341, 496, 235857)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 9, 101, o, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = k
	goto h
}
func Fn4240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, b, c, t, w, x, e, y, j, z, A, f, k, l, n, B i
	var C, D, E, F, g, G, H, J, o, K, q, L, N, O, P, h i
	var Q, R, r, S, T, U, V, W, d i
	s = m.G0
	b = s - 80
	m.G0 = b
	if l4 != 0 {
		goto d
	}
	d = 0
b:
	m.G0 = b + 80
	return d
d:
	c = Fn1098(m, 9493424, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 522284, 41, 38082)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 35, 101, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = e
	goto b
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if j == 0 {
		f = 1
		goto f
	}
	z = Fn1024(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
f:
	k = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = *I(p.Add(a, u(k)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	C = Fn4243(m, l1, l2, l, n, 1, f, B, b+16, l5, l7, l8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 522284, 55, 38082)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 35, 107, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn3104(m, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = g
		goto b
	}
a:
	return 0
g:
	if l4 != 0 {
		goto h
	}
	o = 0
i:
	if o < 1 {
		r = 0
		goto c
	}
	if l4 != 0 {
		goto j
	}
	q = 0
k:
	L = Fn4243(m, l1, l2, l, n, 2, f, q, b, l5, l7, l8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		r = b
		goto c
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 522284, 64, 38082)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 35, 106, h, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3104(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = h
	goto b
c:
	Fn3104(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn2723(m, l0, l4, 0, b+16, r, l6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn3737(m, b+16, 64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn3737(m, b, 16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = T
	goto b
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	o = J
	goto i
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	q = K
	goto k
}
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, o, b, q, r, s, t, w, e, x, f, y, z, A, B, C i
	var g, D, E, F, G, H, J, K, L, N, O, P, Q, R, h, S i
	var j, k, T, U, V, W, X, Y, Z, aa, ab, ac, l, c, ad, n i
	d = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+16)) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = Fn4149(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 912 {
		goto d
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 527326, 551, 33829)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 4, 155, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = -1
e:
	m.G0 = b + 32
	return n
d:
	f = Fn4570(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn4520(m, f, b+16, b+20, b+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 527326, 558, 33829)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 4, 149, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	c = -1
c:
	Fn4554(m, f)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		n = c
		goto e
	}
a:
	return 0
f:
	if l3 == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+16))
	F = Fn3059(m, l0, b+28, E, 0, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(b))+28))
	j = H
h:
	k = -1
	T = Fn4637(m, j, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 1 {
		c = k
		goto c
	}
	V = *I(p.Add(a, v(u(b))+28))
	W = *I(p.Add(a, v(u(b))+24))
	X = Fn4642(m, V, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		c = k
		goto c
	}
	Z = *I(p.Add(a, v(u(b))+28))
	aa = *I(p.Add(a, v(u(b))+20))
	ab = Fn4639(m, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 1 {
		goto i
	}
	l = 1
j:
	c = l
	goto c
g:
	J = Fn3367(m, l1, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 1 {
		goto b
	}
	L = *I(p.Add(a, v(u(b))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if N == P {
		j = l1
		goto h
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 527326, 571, 33829)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 4, 158, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	l = -1
	goto j
}
func Fn4691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, f, b, y, h, z, n, o, j, A, C, D, q, E, F, d i
	var G, H, r, s, g, J, K, k, L, N, O, P, Q, R, l, S i
	var T, U, t, V, W, X, Y, Z, e, w, c i
	x = m.G0
	f = x - 16
	m.G0 = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	y = *I(p.Add(a, v(u(l0))+72))
	h = Fn3127(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if o == 0 {
		goto e
	}
	j = -1
	switch n + j {
	case 0:
		goto f
	default:
		c = j
	case 4:
		goto g
	}
b:
	m.G0 = f + 16
	return c
a:
	return 0
c:
	w = 1
	if w <= e {
		goto h
	}
	c = e
	goto b
e:
	Y = Fn4594(m, l4, l3, l1, h, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	goto c
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	t = 0
	V = Fn4721(m, U, t, t, l1, f+12, l3, l4, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		c = 0
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	e = X
	goto c
g:
	A = Fn4689(m, b, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		c = j
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	q = Fn4594(m, l4, l3, D, h, 5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if !(1 <= q) {
		c = 0
		goto b
	}
	F = *I(p.Add(a, v(u(b))+40))
	d = q + -1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+d)), 0, 1))))
	H = *I(p.Add(a, v(u(b))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	switch r + -672 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if r == 64 {
		s = 51
		goto l
	}
	s = -1
l:
	g = s
d:
	if G == g {
		goto m
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 527191, 234, 225037)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 100, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = k
	goto b
m:
	N = *I(p.Add(a, v(u(b))+24))
	O = Fn2821(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == O {
		goto n
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 527191, 238, 225037)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 4, 143, l, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = l
	goto b
k:
	g = 53
	goto d
j:
	g = 54
	goto d
i:
	g = 52
	goto d
n:
	if l1 == 0 {
		e = d
		goto c
	}
	if d == 0 {
		e = d
		goto c
	}
	T = *I(p.Add(a, v(u(b))+40))
	base.MemoryCopy(m, l1, T, d)
	e = d
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	c = w
	goto b
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, t, c, f, w, b, x, j, y, z, A, d, k, e, n, o i
	var q, B, C, D, E, F, G, H, J, K, L, r, N, O, s, P i
	var Q, l, R, S, T, g i
	h = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	if 1073741824 < u(l2) {
		g = h
		goto c
	}
	if 1073741824 < u(l4) {
		g = h
		goto c
	}
	if u(l7+-1073741825) < 3221225472 {
		g = h
		goto c
	}
	f = Fn2821(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f < 1 {
		g = h
		goto c
	}
	b = Fn2607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = Fn2607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	z = Fn2613(m, j, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	d = 1
	k = l6
	e = l7
f:
	n = 24
	o = 65280
	q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = d<<(uint(n)%32) | d&o<<(uint(q)%32) | (i(u(d)>>(uint(q)%32))&o | i(u(d)>>(uint(n)%32)))
	B = Fn2621(m, b, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	if l5 != 0 {
		goto g
	}
	D = Fn2615(m, b, c+76, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
g:
	F = Fn2615(m, b, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	if l5 == 0 {
		goto h
	}
	H = Fn2615(m, b, c+76, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
h:
	K = Fn2615(m, b, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	if u(e) < u(f) {
		goto i
	}
	r = 0
	N = Fn2617(m, b, k, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		l = r
		goto d
	}
	if e != f {
		goto j
	}
e:
	l = 1
d:
	Fn2608(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2608(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn3737(m, c, 64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = l
c:
	m.G0 = c + 80
	return g
a:
	return 0
b:
	l = 0
	goto d
j:
	d = d + 1
	k = k + f
	e = e - f
	goto f
i:
	s = 0
	P = Fn2617(m, b, c, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		l = s
		goto d
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, k, c, e)
	goto e
}
func Fn7987(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var bG, c, d, bH, bI, Q, x, bJ, bK, bL, R, bM, bN, y, bO, S i
	var T, U, V, bP, bQ, z, bR, W, X, Y, Z, bS, bT, A, bU, aa i
	var ab, ac, C, bV, ad, ae, af, ag, bW, bX, r, bY, ah, ai, aj, bZ i
	var ak, al, am, an, b0, b1, D, b2, ao, ap, aq, s, b3, ar, as, at i
	var b4, au, av, aw, ax, b5, b6, n, b7, ay, az, aA, b8, aB, aC, aD i
	var b9, aE, aF, aG, aH, ca, cb, f, e, cc, cd, aI, E, ce, cf, cg i
	var aJ, ch, ci, F, cj, aK, aL, aM, aN, ck, cl, G, cm, aO, aP, aQ i
	var aR, cn, co, J, cp, aS, aT, aU, K, cq, aV, aW, aX, aY, cr, cs i
	var t, ct, aZ, a0, a1, cu, a2, a3, a4, a5, cv, cw, L, cx, a6, a7 i
	var a8, w, cy, a9, ba, bb, cz, bc, bd, be, bf, cA, cB, o, cC, bg i
	var bh, bi, cD, bj, bk, bl, cE, bm, bn, bo, bp, cF, cG, g, l, q i
	var cH, bq, br, bs, cI, bt, bu, bv, cJ, bw, bx, by, bz, cK, cL, N i
	var k, bA, bB, cM, O, cN, cO i
	var bC, bD, P, bE, bF j
	bG = m.G0
	c = bG - 32
	m.G0 = c
	if 4294967295 < v(l1) {
		goto d
	}
	d = base.I32_wrap_i64(l1)
	if 999999 < u(d) {
		goto e
	}
	if 9999 < u(d) {
		goto f
	}
	if 99 < u(d) {
		goto g
	}
	if 9 < u(d) {
		goto h
	}
	bH = d | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bH)
	f = c + 1
a:
	N = f
i:
	k = N - c
	if 2147483640 <= u(k) {
		goto j
	}
	if 10 < u(k) {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(k)
	O = l0
l:
	if N == c {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, O, c, k)
c:
	cN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+k)), 0, 1))) = b(cN)
	m.G0 = c + 32
	return
d:
	if v(l1) < 10000000000 {
		P = l1
		l = c
		goto m
	}
	bC = 10000000000
	bD = base.I64_div_u_s(l1, bC)
	e = base.I32_wrap_i64(bD)
	if 999999 < u(e) {
		goto n
	}
	if 9999 < u(e) {
		goto o
	}
	if 99 < u(e) {
		goto p
	}
	if 9 < u(e) {
		goto q
	}
	cc = e | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(cc)
	g = c + 1
b:
	P = l1 - bD*bC
	l = g
m:
	bE = 100000000
	bF = base.I64_div_u_s(P, bE)
	q = 1
	cH = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(bF)<<(uint(q)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(cH)
	bq = base.I32_wrap_i64(P - bF*bE)
	br = 1000000
	bs = base.I32_div_u_s(bq, br)
	cI = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs<<(uint(q)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))) = h(cI)
	bt = bq - bs*br
	bu = 10000
	bv = base.I32_div_u_s(bt, bu)
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv<<(uint(q)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 2))) = h(cJ)
	bw = bt - bv*bu
	bx = 65535
	by = 100
	bz = base.I32_div_u_s(bw&bx, by)
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(bz<<(uint(q)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 2))) = h(cK)
	cL = i(*H(p.Add(a, base.MemoryEA(m, v(u((bw-bz*by)&bx<<(uint(q)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 2))) = h(cL)
	N = l + 10
	goto i
e:
	if 99999999 < u(d) {
		goto r
	}
	A = base.I32_div_u_s(d, i(1000000))
	if 9999999 < u(d) {
		goto s
	}
	bU = A + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bU)
	aa = base.I32_rem_u_s(d, i(1000000))
	ab = 10000
	ac = base.I32_div_u_s(aa, ab)
	C = 1
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac<<(uint(C)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(bV)
	ad = aa - ac*ab
	ae = 65535
	af = 100
	ag = base.I32_div_u_s(ad&ae, af)
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag<<(uint(C)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 2))) = h(bW)
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u((ad-ag*af)&ae<<(uint(C)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))) = h(bX)
	f = c + 7
	goto a
f:
	y = base.I32_div_u_s(d, i(10000))
	if 99999 < u(d) {
		goto t
	}
	bO = y | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bO)
	S = base.I32_rem_u_s(d, i(10000))
	T = 100
	U = base.I32_div_u_s(S, T)
	V = 1
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(U<<(uint(V)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(bP)
	bQ = i(*H(p.Add(a, base.MemoryEA(m, v(u((S-U*T)&65535<<(uint(V)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 2))) = h(bQ)
	f = c + 5
	goto a
g:
	Q = d & 65535
	x = base.I32_div_u_s(Q, i(100))
	if 999 < u(d) {
		goto u
	}
	bJ = x | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bJ)
	bK = base.I32_rem_u_s(Q, i(100))
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(bK<<1)), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(bL)
	f = c + 3
	goto a
h:
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<1)), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bI)
	f = c + 2
	goto a
u:
	R = 1
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(x<<(uint(R)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bM)
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u((d-x*100)&65535<<(uint(R)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(bN)
	f = c + 4
	goto a
t:
	z = 1
	bR = i(*H(p.Add(a, base.MemoryEA(m, v(u(y<<(uint(z)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bR)
	W = d - y*10000
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z<<(uint(z)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(bS)
	bT = i(*H(p.Add(a, base.MemoryEA(m, v(u((W-Z*Y)&X<<(uint(z)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(bT)
	f = c + 6
	goto a
r:
	D = base.I32_div_u_s(d, i(100000000))
	if 999999999 < u(d) {
		goto v
	}
	b2 = D | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(b2)
	ao = base.I32_rem_u_s(d, i(100000000))
	ap = 1000000
	aq = base.I32_div_u_s(ao, ap)
	s = 1
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq<<(uint(s)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(b3)
	ar = ao - aq*ap
	as = 10000
	at = base.I32_div_u_s(ar, as)
	b4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(at<<(uint(s)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 2))) = h(b4)
	au = ar - at*as
	av = 65535
	aw = 100
	ax = base.I32_div_u_s(au&av, aw)
	b5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax<<(uint(s)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))) = h(b5)
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u((au-ax*aw)&av<<(uint(s)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 2))) = h(b6)
	f = c + 9
	goto a
s:
	r = 1
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(r)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bY)
	ah = d - A*1000000
	ai = 10000
	aj = base.I32_div_u_s(ah, ai)
	bZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj<<(uint(r)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(bZ)
	ak = ah - aj*ai
	al = 65535
	am = 100
	an = base.I32_div_u_s(ak&al, am)
	b0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(an<<(uint(r)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(b0)
	b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u((ak-an*am)&al<<(uint(r)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(b1)
	f = c + 8
	goto a
v:
	n = 1
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(D<<(uint(n)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(b7)
	ay = d - D*100000000
	az = 1000000
	aA = base.I32_div_u_s(ay, az)
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA<<(uint(n)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(b8)
	aB = ay - aA*az
	aC = 10000
	aD = base.I32_div_u_s(aB, aC)
	b9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aD<<(uint(n)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(b9)
	aE = aB - aD*aC
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	ca = i(*H(p.Add(a, base.MemoryEA(m, v(u(aH<<(uint(n)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(ca)
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u((aE-aH*aG)&aF<<(uint(n)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 2))) = h(cb)
	f = c + 10
	goto a
n:
	if 99999999 < u(e) {
		goto w
	}
	J = base.I32_div_u_s(e, i(1000000))
	if 9999999 < u(e) {
		goto x
	}
	cp = J + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(cp)
	aS = base.I32_rem_u_s(e, i(1000000))
	aT = 10000
	aU = base.I32_div_u_s(aS, aT)
	K = 1
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(aU<<(uint(K)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(cq)
	aV = aS - aU*aT
	aW = 65535
	aX = 100
	aY = base.I32_div_u_s(aV&aW, aX)
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY<<(uint(K)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 2))) = h(cr)
	cs = i(*H(p.Add(a, base.MemoryEA(m, v(u((aV-aY*aX)&aW<<(uint(K)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))) = h(cs)
	g = c + 7
	goto b
o:
	F = base.I32_div_u_s(e, i(10000))
	if 99999 < u(e) {
		goto y
	}
	cj = F | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(cj)
	aK = base.I32_rem_u_s(e, i(10000))
	aL = 100
	aM = base.I32_div_u_s(aK, aL)
	aN = 1
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM<<(uint(aN)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(ck)
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u((aK-aM*aL)&65535<<(uint(aN)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 2))) = h(cl)
	g = c + 5
	goto b
p:
	aI = e & 65535
	E = base.I32_div_u_s(aI, i(100))
	if 999 < u(e) {
		goto z
	}
	ce = E | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ce)
	cf = base.I32_rem_u_s(aI, i(100))
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf<<1)), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(cg)
	g = c + 3
	goto b
q:
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(e<<1)), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(cd)
	g = c + 2
	goto b
z:
	aJ = 1
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(E<<(uint(aJ)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(ch)
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u((e-E*100)&65535<<(uint(aJ)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(ci)
	g = c + 4
	goto b
y:
	G = 1
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(F<<(uint(G)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(cm)
	aO = e - F*10000
	aP = 65535
	aQ = 100
	aR = base.I32_div_u_s(aO&aP, aQ)
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(aR<<(uint(G)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(cn)
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u((aO-aR*aQ)&aP<<(uint(G)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(co)
	g = c + 6
	goto b
w:
	L = base.I32_div_u_s(e, i(100000000))
	if 999999999 < u(e) {
		goto A
	}
	cx = L | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(cx)
	a6 = base.I32_rem_u_s(e, i(100000000))
	a7 = 1000000
	a8 = base.I32_div_u_s(a6, a7)
	w = 1
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8<<(uint(w)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(cy)
	a9 = a6 - a8*a7
	ba = 10000
	bb = base.I32_div_u_s(a9, ba)
	cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb<<(uint(w)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 2))) = h(cz)
	bc = a9 - bb*ba
	bd = 65535
	be = 100
	bf = base.I32_div_u_s(bc&bd, be)
	cA = i(*H(p.Add(a, base.MemoryEA(m, v(u(bf<<(uint(w)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))) = h(cA)
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u((bc-bf*be)&bd<<(uint(w)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 2))) = h(cB)
	g = c + 9
	goto b
x:
	t = 1
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(J<<(uint(t)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(ct)
	aZ = e - J*1000000
	a0 = 10000
	a1 = base.I32_div_u_s(aZ, a0)
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(a1<<(uint(t)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(cu)
	a2 = aZ - a1*a0
	a3 = 65535
	a4 = 100
	a5 = base.I32_div_u_s(a2&a3, a4)
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(a5<<(uint(t)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(cv)
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u((a2-a5*a4)&a3<<(uint(t)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(cw)
	g = c + 8
	goto b
A:
	o = 1
	cC = i(*H(p.Add(a, base.MemoryEA(m, v(u(L<<(uint(o)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(cC)
	bg = e - L*100000000
	bh = 1000000
	bi = base.I32_div_u_s(bg, bh)
	cD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi<<(uint(o)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(cD)
	bj = bg - bi*bh
	bk = 10000
	bl = base.I32_div_u_s(bj, bk)
	cE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bl<<(uint(o)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(cE)
	bm = bj - bl*bk
	bn = 65535
	bo = 100
	bp = base.I32_div_u_s(bm&bn, bo)
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp<<(uint(o)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(cF)
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u((bm-bp*bo)&bn<<(uint(o)%32))), 9685504, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 2))) = h(cG)
	g = c + 10
	goto b
j:
	Fn9654(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bA = k | 7
	bB = Fn9012(m, bA+1)
	a = m.M
	cM = m.ExcPending
	if cM == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = bA + -2147483647
		*I(p.Add(a, u(l0))) = bB
		*I(p.Add(a, v(u(l0))+4)) = k
		O = bB
		goto l
	}
B:
	return
}
func Fn8157(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, d, f, r, g, k, l, s, t, w, x, y, z, e, n, A i
	var C, D, E, F, G, K, L, o, N, O, P, Q, R, S, T, V i
	var W, X, Y i
	var c, Z, aa j
	_, _, _, _, _, _, _ = s, y, A, F, K, T, X
	q = m.G0
	d = q - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686480
	f = Fn8421(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = c
	g = 0
	*I(p.Add(a, v(u(l0))+40)) = g
	*J(p.Add(a, v(u(l0))+32)) = c
	*I(p.Add(a, u(l0))) = 9686648
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(g)
	*H(p.Add(a, v(u(l0))+96)) = h(g)
	*I(p.Add(a, v(u(l0))+92)) = 32
	k = d + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = l
	if l == 17640232 {
		goto c
	}
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(i(1))))
c:
	t = Fn8426(m, k, 17640424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	y = Fn8423(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	e = d + 8
	n = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n
	if n == 17640232 {
		goto f
	}
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(i(1))))
f:
	C = Fn8427(m, e, 17640424)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+68)) = C
	K = Fn8423(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+68))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+98)) = b(P)
e:
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, l0, 0, 4096)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.G0 = d + 16
	return l0
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686480
	X = Fn8423(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
g:
	E = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	F = Fn8423(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
	goto a
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, S, c, n, s, t, w, o, d, x, y, f, T, U, z, A i
	var j, V, l, q, C, r, D, E, W, F, G, H, J, e, K, X i
	var L, g, Y, N, Z, O, aa, P, Q, h i
	_ = U
	R = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if n == R {
	} else {
		if n == -1 {
			t = 17643464
		} else {
			t = n
		}
		*I(p.Add(a, k[0])) = t
	}
	w = -1
	if s != 0 {
		o = s
	} else {
		o = w
	}
	if o == 17643464 {
		d = w
	} else {
		d = o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	x = c + 8
	y = 0
	if x == y {
		f = 1
	} else {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
		f = 1
	}
	if d == 0 {
	} else {
		T = 0
		U = *I(p.Add(a, k[0]))
		if d == T {
		} else {
			if d == -1 {
				z = 17643464
			} else {
				z = d
			}
			*I(p.Add(a, k[0])) = z
		}
	}
	A = 2
	if u(f+1) < u(A) {
		h = A
	} else {
		j = f + -1
		V = *I(p.Add(a, u(l4)))
		if u(l3-V) < u(j) {
			h = 1
		} else {
			l = 0
			if j == l {
				h = l
			} else {
				q = j & 3
				if q != 0 {
					C = q
					r = c + 8
					for {
						D = *I(p.Add(a, u(l4)))
						E = 1
						*I(p.Add(a, u(l4))) = D + E
						W = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
						*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(W)
						F = r + E
						G = C + -1
						if G != 0 {
							C = G
							r = F
							continue
						}
						break
						break
					}
					H = F
					J = q ^ -1 + f
				} else {
					H = c + 8
					J = j
				}
				if u(f+-2) < 3 {
					h = l
				} else {
					e = H
					K = J
					for {
						X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
						L = *I(p.Add(a, u(l4)))
						g = 1
						*I(p.Add(a, u(l4))) = L + g
						*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(X)
						Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 1))))
						N = *I(p.Add(a, u(l4)))
						*I(p.Add(a, u(l4))) = N + g
						*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(Y)
						Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
						O = *I(p.Add(a, u(l4)))
						*I(p.Add(a, u(l4))) = O + g
						*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(Z)
						aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
						P = *I(p.Add(a, u(l4)))
						*I(p.Add(a, u(l4))) = P + g
						*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(aa)
						Q = K + -4
						if Q != 0 {
							e = e + 4
							K = Q
							continue
						}
						break
						break
					}
					h = l
				}
			}
		}
	}
	m.G0 = c + 16
	return h
}
func Fn8613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, h, j, r, c, s, l, f, g, d, A, B, e, C, t i
	var n, o, q, D, w, x, y, E, F, G i
	z = m.G0
	b = z - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, v(u(l1))+8))
	r = (h - j) >> 2
	if u(r) < u(l2) {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	l = j + l2<<2
	f = h - l
	g = (f + 15) & -16
	if 4088 <= u(s+g) {
		goto d
	}
	n = s
	o = c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = n + g
	q = o + n + 8
f:
	if h == l {
		x = j
		y = r
		goto g
	}
	if f == 0 {
		goto h
	}
	base.MemoryCopy(m, q, l, f)
h:
	D = *I(p.Add(a, v(u(l1))+12))
	w = *I(p.Add(a, v(u(l1))+8))
	x = w
	y = (D - w) >> 2
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f >> 2
	if !(u(y) < u(l2)) {
		*I(p.Add(a, v(u(l1))+12)) = x + l2<<2
		m.G0 = b + 32
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 1506716
	*I(p.Add(a, v(u(b))+20)) = 134
	*I(p.Add(a, v(u(b))+16)) = 340370
	Fn8984(m, 196563, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 9359917
	*I(p.Add(a, v(u(b))+4)) = 2840
	*I(p.Add(a, u(b))) = 340370
	Fn8984(m, 196563, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if u(g) < 4089 {
		goto i
	}
	d = Fn9055(m, g|8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	B = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	*I(p.Add(a, u(c))) = d
	q = d + 8
	goto f
i:
	e = Fn9055(m, 4096)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = t
	*I(p.Add(a, u(e))) = c
	*I(p.Add(a, v(u(l1))+v(k[1]))) = e
	n = t
	o = e
	goto e
a:
	return
}
func Fn9252(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, F, e, G, f, H, J, g, K, c, t, L, w, N, O, P i
	var x, y, Q, z, R, k, S, b, l, n, o, af, ag, A, T, q i
	var C, U, D, d, E, h, V, W, X, Y, r, s, Z, aa, ah, ab i
	var ac, ai, ad, j i
	Fn9250(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto g
	}
	if l0&3 == 0 {
		c = l0
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if F != 0 {
		goto h
	}
	l = l0
e:
	if l != l0 {
		goto i
	}
	return 0
g:
	return 0
i:
	n = 0
	o = l - l0
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 1))))
	if af != 0 {
		j = n
		goto c
	}
	ag = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14761840, 4)))
	if A == ag {
		j = n
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if T == 0 {
		j = n
		goto c
	}
	q = T
	C = A + 4
j:
	if o != 0 {
		goto k
	}
	ab = 0
l:
	if ab != 0 {
		goto m
	}
	ac = q + o
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if ai == 61 {
		goto n
	}
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ad != 0 {
		q = ad
		C = C + 4
		goto j
	}
	j = n
c:
	return j
a:
	l = b
	goto e
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = -2139062144
	if (16843008-t|t)&L != L {
		z = c
		goto f
	}
	w = c
	N = t
o:
	O = N ^ 1027423549
	P = -2139062144
	if (16843008-O|O)&P != P {
		z = w
		goto f
	}
	x = w + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Q = -2139062144
	if (16843008-y|y)&Q == Q {
		w = x
		N = y
		goto o
	}
	z = x
f:
	R = z + -1
p:
	k = R + 1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if S == 0 {
		b = k
		goto a
	}
	if S != 61 {
		R = k
		goto p
	}
	b = k
	goto a
q:
	e = l0 + 1
	if e&3 != 0 {
		goto r
	}
	c = e
	goto b
h:
	if F != 61 {
		goto q
	}
	l = l0
	goto e
r:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if G == 0 {
		b = e
		goto a
	}
	if G == 61 {
		b = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if H == 0 {
		b = f
		goto a
	}
	if H == 61 {
		b = f
		goto a
	}
	J = 3
	g = l0 + J
	if g&J == 0 {
		c = g
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if K == 0 {
		b = g
		goto a
	}
	if K == 61 {
		b = g
		goto a
	}
	c = l0 + 4
	goto b
n:
	j = ac + 1
	goto c
k:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if U != 0 {
		goto s
	}
	Z = q
	aa = 0
t:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	ab = aa - ah
	goto l
s:
	D = l0 + 1
	d = q
	E = o + -1
	h = U
u:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h&255 != V {
		r = d
		s = h
		goto d
	}
	if V == 0 {
		r = d
		s = h
		goto d
	}
	if E == 0 {
		r = d
		s = h
		goto d
	}
	W = 1
	X = d + W
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if Y != 0 {
		D = D + W
		d = X
		E = E + -1
		h = Y
		goto u
	}
	r = X
	s = 0
d:
	Z = r
	aa = s & 255
	goto t
}
func Fn9639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, e, q, r, s, t, d, w, x, y, z, A, f, C, D i
	var E, g, F, G, H, J, K, L, N, h, k, l, O, P, Q, R i
	var n, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai i
	var aj, ak, al, am j
	_, _, _, _, _, _ = A, H, K, V, Y, ah
	o = m.G0
	c = o - 16
	m.G0 = c
	e = Fn8111(m, c+4, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 0, 1))))
	if r != 1 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA32(m, u(s+-12), 0, 4)))
	d = l0 + t
	w = *I(p.Add(a, base.MemoryEA32(m, u(d), 4, 8)))
	x = *I(p.Add(a, base.MemoryEA32(m, u(d), 24, 28)))
	y = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 80, 81))))
	if y != 1 {
		goto f
	}
	z = *I(p.Add(a, v(u(d))+76))
	h = z
g:
	k = l1 + l2
	if w&176 == 32 {
		goto h
	}
	l = l1
i:
	O = Fn9780(m, x, l1, l, k, d, base.I32_extend8_s(h))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA32(m, u(Q+-12), 0, 4)))
	n = l0 + R
	S = *I(p.Add(a, base.MemoryEA32(m, u(n), 16, 20)))
	Fn8069(m, n, S|5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	ah = Fn8112(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
j:
	m.G0 = c + 16
	return l0
c:
	X = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto k
	}
	m.ExcPending = 1
b:
	return 0
a:
	U = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn8112(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto c
f:
	A = Fn8422(m, c+12, d+28)
	a = m.M
	f = Fn8427(m, c+12, 17640416)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA32(m, u(D), 28, 32)))
	g = m.T0[E].(func(*base.Module, i, i) i)(m, f, 32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	K = Fn8423(m, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+76)) = g
	N = 1
	*B(p.Add(a, v(u(d))+80)) = b(N)
	h = g
	goto g
e:
	G = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = Fn8423(m, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
h:
	l = k
	goto i
k:
	m.G0 = c
	Y = Fn9042(m, i(al))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(aa+-12), 0, 4)))
	Fn8073(m, l0+ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
	Fn9043(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto j
l:
	ad = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		{
			m.ExcTag = u(ad)
			m.ExcVals[0] = v(am)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9893(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, c, s, d, k, t, w, x, y, z, A, C, D, E, e, F i
	var G, H, J, K, L, l, N, f, n, O, P, Q, R, S, T, U i
	var V, W, g, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, o i
	var aj, ak i
	var q, r j
	h = l0 + 236
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	s = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if c == k {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	x = Fn9471(m, t, w)
	a = m.M
	if x != 0 {
		goto c
	}
b:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, d, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = A
d:
	if e != 0 {
		goto e
	}
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8964, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 72, 4)))
	if J != 3 {
		goto f
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	return 0
c:
	D = Fn11996(m, c, d, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto d
	}
a:
	return 0
e:
	l = l0 + 256
	N = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if c == n {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	Q = Fn9471(m, O, P)
	a = m.M
	if Q != 0 {
		goto h
	}
g:
	R = *I(p.Add(a, u(f)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 144, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, f, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
i:
	if g != 0 {
		goto j
	}
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8964, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 72, 4)))
	if aa != 3 {
		goto k
	}
	ab = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ab)
	return 0
f:
	L = 1
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	return 0
h:
	V = Fn11996(m, c, f, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
	goto i
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	o = m.T0[ai].(func(*base.Module, i, i, i, i, i) i)(m, c, ad, ae, af, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	if -1 < o {
		goto l
	}
	q = -1
m:
	if o != 0 {
		goto n
	}
	r = 0
o:
	return r
k:
	ac = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	return 0
l:
	q = 1
	goto m
n:
	r = q
	goto o
}
func Fn10155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, w, x, y, z, A, B, C, D, E, b, c, F, d, e i
	var G, H, f, J, g, h, K, L, N, j, k, l, n, O, P, Q i
	var o, R, S, T, U, V, W, q, X, Y, Z, aa, ab, ac, ad, ae i
	var r, af, ag, ah, ai, aj i
	_, _, _, _, _, _, _, _, _, _, _, _ = s, w, z, B, D, O, S, U, Y, aa, ac, ai
	s = Fn28764(m, l2, 1017418, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28764(m, l2, 1476967, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	switch y {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
b:
	b = *I(p.Add(a, v(u(l0))+168))
	if b == 0 {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto g
	}
	F = *I(p.Add(a, v(u(l0))+172))
	d = 88
	e = c + F*d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	j = e
	k = c + H*d + 4
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	O = Fn28764(m, l2, 1476967, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 232, 4)))
	R = Fn9478(m, o)
	a = m.M
	S = Fn28764(m, l2, o, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if n == l {
		goto i
	}
	U = Fn28764(m, l2, 1378230, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 232, 4)))
	X = Fn9478(m, q)
	a = m.M
	Y = Fn28764(m, l2, q, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	aa = Fn28764(m, l2, 1475708, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	ac = Fn28764(m, l2, 1553880, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 220, 4)))
	m.T0[ag].(func(*base.Module, i, i, i, i))(m, r, l1, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn28764(m, l2, 1430395, 7)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		return
	}
a:
	return
e:
	D = Fn28764(m, l2, 307955, 23)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	B = Fn28764(m, l2, 335820, 11)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	z = Fn28764(m, l2, 305601, 17)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	J = *I(p.Add(a, v(u(l0))+172))
	g = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+J<<(uint(g)%32))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+L<<(uint(g)%32))), 0, 4)))
	j = h
	k = N + 4
	goto h
}
func Fn11620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, c, s, f, e, t, h, w, x, g, y, z, l, A, C i
	var D, E, F, G, H, K, L, N, O, P, Q, R, S, T, U, V i
	var W, X, n i
	var Y, o, q j
	d = 0
	r = m.G0
	c = r - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(d)
	*I(p.Add(a, v(u(c))+84)) = d
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = -2
	s = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if e == 0 {
		g = d
		goto b
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(t)
	h = *I(p.Add(a, v(u(f))+v(k[2])))
	w = *I(p.Add(a, base.MemoryEA(m, v(u((6-e)<<3)), 14720976, 4)))
	x = base.I32_rem_s(h, w)
	g = h - x
b:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 732, 4)))
	l = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i, i, j))(m, l, c, Y)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+88)) = b(e)
	F = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+16))
	H = *I(p.Add(a, v(u(c))+20))
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+4))
	N = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+24)) = g
	o = base.I64_extend_i32_u(H|(G<<6|F<<12))<<24 | base.I64_extend_i32_u(N|(L+K*13)<<5)<<41 + base.I64_extend_i32_u(g)
	O = i(*B(p.Add(a, v(u(c))+28)))
	if O != 0 {
		goto c
	}
	q = o
d:
	*J(p.Add(a, v(u(c))+40)) = q
	P = Fn65686(m, c, c+48, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = P
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 26 < u(R) {
		goto e
	}
	S = Fn28750(m, l1, 26)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		n = 0
		goto f
	}
e:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	U = *I(p.Add(a, u(l1)))
	V = i(*B(p.Add(a, v(u(l0))+104)))
	W = Fn65686(m, c, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = W
	n = l1
f:
	m.G0 = c + 96
	return n
a:
	return 0
c:
	q = 0 - o
	goto d
}
func Fn11988(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var n, B, C, o, g i
	var f, q j
	var r, b, h, e, s, a, k, c, t, u, w, x, y, l, z, A d
	n = 0
	f = base.I64_reinterpret_f64(l0)
	B = base.B2i32(v(f&9223372002495037440) < 4604249089280835585)
	if B == n {
		C = base.B2i32(-1 < f)
		if -1 < f {
			r = l1
		} else {
			r = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(d(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(d(3.061616997868383e-17), r))
		h = d(0)
		o = C
	} else {
		b = l0
		h = l1
		o = n
	}
	e = base.F64_mul(b, b)
	s = base.F64_mul(b, e)
	a = base.F64_mul(e, e)
	k = base.F64_add(base.F64_mul(s, d(0.3333333333333341)), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-1.8558637485527546e-05)), d(7.817944429395571e-05))), d(0.0005880412408202641))), d(0.0035920791075913124))), d(0.021869488294859542))), d(0.13333333333320124)), base.F64_mul(e, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(2.590730518636337e-05)), d(7.140724913826082e-05))), d(0.0002464631348184699))), d(0.0014562094543252903))), d(0.0088632398235993))), d(0.05396825397622605))))), h)), h))
	c = base.F64_add(b, k)
	if v(f&9223372002495037440) < 4604249089280835585 {
		if l2 == 0 {
			A = c
		} else {
			y = base.F64_div(d(-1), c)
			q = -4294967296
			l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(y) & q)
			z = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & q)
			A = base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(l, base.F64_sub(k, base.F64_sub(z, b))), base.F64_add(base.F64_mul(l, z), d(1)))), l)
		}
		return A
	}
	g = 1
	t = base.F64_convert_i32_s(g - l2<<(uint(g)%32))
	u = base.F64_add(b, base.F64_sub(k, base.F64_div(base.F64_mul(c, c), base.F64_add(c, t))))
	w = base.F64_sub(t, base.F64_add(u, u))
	if o&g != 0 {
		x = w
	} else {
		x = base.F64_neg(w)
	}
	return x
}
func Fn12067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, bZ, f, b0, aB, b1, b2, j, b3, b4, b5, aC, F, b6, b7, U i
	var b8, aD, aE, r, V, h, c, b9, aF, ca, aG, o, d, aH, y, s i
	var e, W, X, g, aI, aJ, Y, aK, Z, aL, aa, cb, cc, aM, aN, aO i
	var aP, aQ, cd, l, aR, n, aS, ab, aT, ac, ce, aU, aV, ad, cf, aW i
	var z, aX, cg, ae, af, ch, q, aY, ag, aZ, a0, a1, a2, a3, a4, a5 i
	var ah, w, G, ci, a6, a7, a8, cj, ai, a9, ba, bb, bc, aj, A, bd i
	var ck, ak, al, H, be, am, bf, an, ao, cl, K, bg, ap, bh, bi, bj i
	var bk, bl, bm, aq, C, D, x, bn, bo, cm, cn, bp, bq, L, N, O i
	var co, cp, br, bs, bt, cq, bu, bv, bw, bx, ar, cr, as, by, bz, bA i
	var bB, cs, at, E, bC, bD, ct, au, t, cu, P, Q, bE, bF, bG, cv i
	var av, bH, aw, bI, bJ, R, bK, bL, bM, bN, ax, bO, bP, bQ, cw, bR i
	var cx, bS, cy, cz, ay, az, S, bT, aA, cA, bU, cB, bV, bW, cC, bX i
	var cD, bY i
	_, _, _ = ci, cj, co
	T = 0
	bZ = m.G0
	f = bZ - 64
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = T
	*I(p.Add(a, v(u(f))+16)) = 9
	*B(p.Add(a, v(u(f))+20)) = b(T)
	*J(p.Add(a, v(u(f))+8)) = 1
	*I(p.Add(a, v(u(f))+24)) = f + 28
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 152, 4)))
	j = m.T0[b2].(func(*base.Module, i, i) i)(m, aB, f+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	b4 = *I(p.Add(a, v(u(l0))+116))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(aC)
	if aC != 0 {
		bY = T
		goto r
	}
	F = i(*B(p.Add(a, v(u(l0))+104)))
	if F < 1 {
		goto s
	}
	b6 = base.I32_div_u_s(F+8, i(9))
	U = b6
t:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	aD = 8
	aE = 9
	r = base.I32_div_s(b8+aD, aE)
	V = *I(p.Add(a, u(j)))
	h = base.I32_div_s(V+aD, aE)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch i(2) {
	case 0:
		goto u
	case 1, 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
		o = 0
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aH = c - h
	y = h + U
	s = base.B2i32(c < y)
	if c < y {
		goto y
	}
	e = F
z:
	if -1 < e+V {
		goto A
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = W
	*B(p.Add(a, v(u(l1))+12)) = b(W)
	*J(p.Add(a, u(l1))) = 1
	O = W
f:
	co = Fn28811(m, j, 30, O)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto e
	}
	br = i(*B(p.Add(a, v(u(l0))+107)))
	bs = i(*B(p.Add(a, v(u(l1))+12)))
	if br&bs&1 == 0 {
		goto B
	}
	bt = 0
	cq = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4))) = bt
	*J(p.Add(a, u(l1))) = 1
	bR = bt
C:
	*B(p.Add(a, v(u(l1))+12)) = b(bR)
	cx = m.G1
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(cx+384)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 1756, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 52, 4)))
	ay = 1264
	az = 0
	S = -40
D:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(k[3]))), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(k[4]))), 0, 4)))
	if ay < aA {
		goto j
	}
	if bT+aA <= ay {
		goto j
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 4, 4)))
	bU = 2
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA+(ay-aA)<<(uint(bU)%32)+az<<(uint(bU)%32))), 0, 4)))
	bW = cB
E:
	cC = *I(p.Add(a, v(u(l0))+56))
	bX = 1
	*I(p.Add(a, v(u(f))+4)) = bX
	*I(p.Add(a, u(f))) = cC
	Fn25222(m, bS, bX, 1264, bW, f)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto e
	}
F:
	bY = l1
r:
	m.G0 = f + 64
	return bY
e:
	return 0
s:
	b7 = base.I32_div_s(F+1, i(9))
	U = b7
	goto t
u:
	o = 10
	goto b
x:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if ca != 0 {
		goto G
	}
	aG = 10
H:
	o = aG
	goto b
w:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if b9 != 0 {
		goto I
	}
	aF = 0
J:
	o = aF
	goto b
v:
	o = 5
	goto b
I:
	aF = 10
	goto J
G:
	aG = 0
	goto H
A:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if c < y {
		goto K
	}
	g = U
L:
	if l1 == j {
		aN = X
		goto M
	}
	if g < r {
		goto N
	}
	aI = g
O:
	aJ = 2
	Y = aI<<(uint(aJ)%32) + h<<(uint(aJ)%32)
	if Y < 1 {
		goto P
	}
	aK = Y + X
	Z = Y + d + -4
Q:
	aL = -4
	aa = aK + aL
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = cb
	if u(X) < u(aa) {
		aK = aa
		Z = Z + aL
		goto Q
	}
P:
	cc = i(*B(p.Add(a, v(u(j))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(cc)
	if c < h {
		goto R
	}
	aM = h
S:
	*I(p.Add(a, u(l1))) = aM * 9
	aN = d
M:
	if g <= r {
		goto T
	}
	if c < y {
		goto U
	}
	aO = y
V:
	aP = (aO - (h + r)) << 2
	if aP == 0 {
		L = s
		N = e
		goto g
	}
	aQ = 2
	base.MemoryFill(m, d+h<<(uint(aQ)%32)+r<<(uint(aQ)%32), i(0), aP)
	L = s
	N = e
g:
	*I(p.Add(a, v(u(l1))+4)) = N
	O = L
	goto f
y:
	e = aH * 9
	goto z
K:
	g = aH
	goto L
N:
	aI = r
	goto O
R:
	aM = c
	goto S
T:
	cd = *I(p.Add(a, v(u(j))+4))
	if cd <= e {
		L = s
		N = e
		goto g
	}
	l = g + h
	aR = l<<2 + -4
	n = d + aR
	aS = g * 9
	if e != aS {
		goto W
	}
	ab = aN + aR
	if o == 5 {
		goto X
	}
	if o != 0 {
		goto c
	}
	aT = r - g
	if aT < 1 {
		goto c
	}
	ac = ab + aT<<2
Y:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ce != 0 {
		goto h
	}
	aU = ac + -4
	if u(aU) <= u(ab) {
		goto c
	}
	ac = aU
	goto Y
U:
	aO = c
	goto V
d:
	if r <= g {
		goto i
	}
	if u(V+16) < 17 {
		goto Z
	}
	aY = l
aa:
	if e != 0 {
		goto ab
	}
	ag = aY
ac:
	if c <= ag {
		goto i
	}
	aZ = 2
	a0 = ag << (uint(aZ) % 32)
	a1 = d + a0
	a2 = a1 + 4
	a3 = c<<(uint(aZ)%32) + d
	if u(a3) < u(a2) {
		goto ad
	}
	a4 = a3
ae:
	a5 = (d^-1-a0+a4)&-4 + 4
	if a5 == 0 {
		goto i
	}
	base.MemoryFill(m, a1, i(0), a5)
i:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if 999999999 < ah {
		goto af
	}
	if ah != 0 {
		C = q
		D = s
		x = e
		goto a
	}
	an = q
ag:
	if an == d {
		goto ah
	}
	ao = an + -4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if cl != 0 {
		C = ao
		D = s
		x = e
		goto a
	}
	an = ao
	goto ag
ai:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = ch + 1
	q = n
	goto d
h:
	if 1 <= l {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 1000000000
	q = n + 4
	goto d
W:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u((aS+(e^-1))<<2+i(k[5]))), 0, 4)))
	z = base.I32_div_s(cf, aW)
	aX = 10
	cg = base.I32_div_s(z, aX)
	ae = z - cg*aX
	if o < ae {
		goto aj
	}
	if o != 5 {
		af = z
		goto k
	}
	if ae != 5 {
		af = z
		goto k
	}
aj:
	af = z + 10
k:
	*I(p.Add(a, u(n))) = (af - ae) * aW
	q = n
	goto d
c:
	if g != 0-h {
		q = n
		goto d
	}
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ad
	*B(p.Add(a, v(u(l1))+12)) = b(ad)
	*J(p.Add(a, u(l1))) = 1
	O = ad
	goto f
X:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if 599999999 < aV {
		goto h
	}
	if 99999999 < u(aV+-500000000) {
		goto c
	}
	goto h
Z:
	aY = 1
	goto aa
ab:
	ag = l
	goto ac
ad:
	a4 = a2
	goto ae
a:
	bn = *I(p.Add(a, u(l1)))
	bo = base.I32_rem_s(bn, i(9))
	if bo == 0 {
		goto l
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bo<<2+i(k[5]))), 0, 4)))
	if cm < cn {
		goto l
	}
	*I(p.Add(a, u(l1))) = bn + 1
l:
	bp = 0
	if bp < x {
		goto ak
	}
	bq = bp
al:
	L = D
	N = bq
	goto g
af:
	*I(p.Add(a, u(q))) = ah + -1000000000
	w = q + -4
am:
	if u(w) < u(d) {
		goto an
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ci = base.B2i32(999999998 < G)
	if 999999998 < G {
		goto ao
	}
	a6 = 1
ap:
	*I(p.Add(a, u(w))) = a6 + G
	if 999999998 < G {
		w = w + -4
		goto am
	}
	C = w + 0
	D = s
	x = e
	goto a
an:
	a7 = h << 2
	a8 = g + -1
	cj = base.B2i32(l < c)
	if l < c {
		goto aq
	}
	ai = a8
ar:
	a9 = 0
	if a9 < ai {
		goto as
	}
	ba = a9
at:
	bb = ba << 2
	bc = d + a7 + bb
	if l < c {
		goto au
	}
	aj = 1
av:
	if 1 <= bb+a7 {
		goto aw
	}
	H = bc
	be = aj
ax:
	if l < c {
		goto ay
	}
	am = a8 * 9
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 1
	bf = *I(p.Add(a, u(l1)))
	if bf < c*9 {
		goto aA
	}
	C = H
	D = 2
	x = am
	goto a
ao:
	a6 = -999999999
	goto ap
aq:
	ai = g
	goto ar
as:
	ba = ai
	goto at
au:
	aj = s
	goto av
aw:
	A = bc
	bd = aj
aB:
	if u(d+c<<2) <= u(A) {
		ak = 2
		goto aC
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(A+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = ck
	ak = bd
aC:
	al = A + -4
	if u(d) < u(al) {
		A = al
		bd = ak
		goto aB
	}
	H = al
	be = ak
	goto ax
ay:
	am = e
	goto az
aA:
	*I(p.Add(a, u(l1))) = bf + 1
	C = H
	D = be
	x = am
	goto a
ah:
	K = 0
	*B(p.Add(a, v(u(l1))+12)) = b(K)
	*I(p.Add(a, u(l1))) = 1
	if K < e {
		goto aD
	}
	bg = K
aE:
	*I(p.Add(a, v(u(l1))+4)) = bg
	if g < 0 {
		aq = K
		goto m
	}
	ap = 0
	bh = 2
	bi = l << (uint(bh) % 32)
	bj = h << (uint(bh) % 32)
	bk = bi - bj
	if u(d-bj+bi) < u(bk) {
		goto aF
	}
	bl = bk
aG:
	bm = bl + 4
	if bm == 0 {
		aq = ap
		goto m
	}
	base.MemoryFill(m, d, i(0), bm)
	aq = ap
m:
	O = aq
	goto f
aD:
	bg = e
	goto aE
aF:
	bl = ap
	goto aG
ak:
	bq = x
	goto al
B:
	bu = *I(p.Add(a, v(u(l0))+80))
	bv = i(*B(p.Add(a, v(u(l0))+104)))
	bw = 0
	bx = 1
	ar = bu - base.B2i32(bv != bw) - base.B2i32(bu != bw)&(br^bx)
	cr = m.G0
	as = cr - 16
	m.G0 = as
	by = *I(p.Add(a, u(l1)))
	bz = by + 8
	bA = base.I32_rem_s(bz, i(9))
	bB = bz - bA
	if bB < bx {
		au = bB
		goto n
	}
	cs = *I(p.Add(a, v(u(l1))+16))
	at = cs
	E = bA ^ -1 + by
aH:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if bC != 0 {
		goto aI
	}
	bD = 9
	if bD < E+bD {
		at = at + 4
		E = E + -9
		goto aH
	}
	au = E + 0
n:
	m.G0 = as + 16
	if u(au) <= u(ar-bv) {
		goto F
	}
	t = i(*B(p.Add(a, v(u(l0))+104)))
	cu = 0
	*B(p.Add(a, v(u(l1))+12)) = b(cu)
	P = ar - t
	*I(p.Add(a, u(l1))) = P
	Q = *I(p.Add(a, v(u(l1))+16))
	if ar == t {
		R = Q
		goto o
	}
	bE = 9
	bF = base.I32_div_s(P, bE)
	bG = P - bF*bE
	if bG == 0 {
		av = Q
		goto aJ
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(bG<<2+i(k[5]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = cv + -1
	av = Q + 4
aJ:
	if u(P+8) < 17 {
		R = av
		goto o
	}
	bH = bF
	aw = av
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = 999999999
	bI = aw + 4
	bJ = bH + -1
	if bJ != 0 {
		bH = bJ
		aw = bI
		goto aK
	}
	R = bI
o:
	*I(p.Add(a, v(u(l1))+4)) = t
	if t == 0 {
		goto p
	}
	bK = 9
	bL = base.I32_div_s(t, bK)
	bM = t - bL*bK
	if u(t+8) < 17 {
		bQ = R
		goto aL
	}
	bN = bL
	ax = R
aM:
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = 999999999
	bO = ax + 4
	bP = bN + -1
	if bP != 0 {
		bN = bP
		ax = bO
		goto aM
	}
	bQ = bO
aL:
	if bM == 0 {
		goto p
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(bM<<2+i(k[6]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4))) = cw
p:
	bR = bs
	goto C
aI:
	ct = Fn52020(m, as+15, bC)
	a = m.M
	au = ct + E
	goto n
q:
	bW = 433701
	goto E
j:
	bV = S + 4
	if bV != 0 {
		az = bT + az
		S = bV
		goto D
	}
	goto q
	goto q
}
func Fn13286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, x, y, z, A, C, E, F, G, H, J, K, L, n, e i
	var o, q, f, j, N, O, g, r, s, P, t, l, h, Q i
	var R d
	_ = C
	w = m.G0
	c = w - 240
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, 108, 15060140, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 92, 4)))
	R = m.T0[y].(func(*base.Module, i, i, i, i, i) d)(m, 15060140, l1, l2, c+232, c+236)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = R
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4)))
	if A == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+20)) = l1
	C = Fn9423(m, c+32, 193, 172435, c+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 412659
	*I(p.Add(a, v(u(c))+4)) = c + 32
	Fn52178(m, 1367, 0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, l0+120, l1, l2, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, k[7]))
	Fn13055(m, l0+56, l1, l2, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 5
	*B(p.Add(a, v(u(l0))+98)) = b(L)
	n = l1 + l2
	e = 0
e:
	if l2 != e {
		goto f
	}
	h = 0
b:
	Q = 1
	*B(p.Add(a, v(u(l0))+103)) = b(Q)
	*I(p.Add(a, v(u(l0))+80)) = l2
	*B(p.Add(a, v(u(l0))+104)) = b(h)
	m.G0 = c + 240
	return
a:
	return
g:
	j = l1 + f
	if u(n) <= u(j) {
		l = j
		goto c
	}
	N = *I(p.Add(a, k[7]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 36, 4)))
	g = j
	r = l2 - f
h:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+1+s)), 0, 1))))
	if P&4 == 0 {
		goto i
	}
	t = r + -1
	if t != 0 {
		g = g + 1
		r = t
		goto h
	}
	l = n
c:
	h = l - l1 - f
	goto b
f:
	o = 31
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	if q|32 == 101 {
		h = o
		goto b
	}
	f = e + 1
	if q != 46 {
		e = f
		goto e
	}
	goto g
i:
	if s|32 == 101 {
		h = o
		goto b
	}
	l = g
	goto c
}
func Fn14838(m *base.Module, l0 int32) {
	a := m.M
	var C, c, D, d, E, q, r, k, l, F, e, G, s, n, H, K i
	var t, w, f, L, N, O, o, P, x, Q, g, y, h, R, z, A i
	var S i
	var T, U, V j
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18365608, 4)))
	d = Fn9012(m, 40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = 0
	q = base.I32_div_u_s(D, i(3))
	*I(p.Add(a, v(u(d))+16)) = q
	*I(p.Add(a, v(u(d))+12)) = q
	r = 18399584
	*I(p.Add(a, v(u(d))+8)) = r
	*I(p.Add(a, v(u(d))+4)) = r
	k = 0
	*I(p.Add(a, u(d))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = k
	*I(p.Add(a, v(u(d))+32)) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	l = Fn9012(m, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		o = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = d
	e = Fn9012(m, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = s
	*I(p.Add(a, v(u(e))+8)) = d
	*I(p.Add(a, v(u(e))+4)) = s
	*I(p.Add(a, u(e))) = e + 4
	*I(p.Add(a, v(u(c))+8)) = e
	n = Fn9012(m, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = e
	*I(p.Add(a, u(n))) = 9958176
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	*I(p.Add(a, v(u(l0))+8)) = e
	g = 0
	*I(p.Add(a, v(u(c))+12)) = g
	*I(p.Add(a, v(u(c))+8)) = g
	y = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = g
	if h == g {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn14970(m, h, R)
	a = m.M
	Fn9018(m, h, 16)
	a = m.M
e:
	z = *I(p.Add(a, v(u(c))+12))
	A = 0
	*I(p.Add(a, v(u(c))+12)) = A
	if z == A {
		goto f
	}
	Fn14840(m, c+12, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return
a:
	return
b:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	if o == x {
		goto g
	}
	Fn14840(m, c+12, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	N = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, l, 4)
	a = m.M
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	o = O
	goto b
d:
	K = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = c + 8
	w = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = w
	if f == w {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn14970(m, f, L)
	a = m.M
	Fn9018(m, f, 16)
	a = m.M
h:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
}
func Fn15087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, d, g, h, c, j, E, e, x, y, F, f, z, k, G, q i
	var l, H, r, J, s, t, n, K, o, L, w, A, N, C, O, P i
	var Q i
	_, _ = P, Q
	D = m.G0
	d = D - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto h
	}
	e = (c + -1) & g
a:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = F
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto i
	}
	if f == l0+8 {
		goto j
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto k
	}
	q = k & (c + -1)
b:
	if q == e {
		s = h
		goto l
	}
j:
	if h == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	r = l & (c + -1)
c:
	if r == e {
		t = h
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
	J = *I(p.Add(a, u(l1)))
	s = J
l:
	if s != 0 {
		t = s
		goto d
	}
	w = 0
e:
	*I(p.Add(a, u(f))) = w
	A = 0
	*I(p.Add(a, u(l1))) = A
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = N + -1
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(C)
	*I(p.Add(a, v(u(d))+8)) = l0
	*I(p.Add(a, v(u(d))+4)) = A
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if O != C {
		goto o
	}
	P = Fn15513(m, l1+44)
	a = m.M
	Q = Fn15513(m, l1+8)
	a = m.M
f:
	Fn9018(m, l1, 80)
	a = m.M
p:
	m.G0 = d + 16
	return
h:
	if u(g) < u(c) {
		e = g
		goto a
	}
	E = base.I32_rem_u_s(g, c)
	e = E
	goto a
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto q
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	L = *I(p.Add(a, u(l1)))
	w = L
	goto e
k:
	if u(k) < u(c) {
		q = k
		goto b
	}
	G = base.I32_rem_u_s(k, c)
	q = G
	goto b
n:
	if u(l) < u(c) {
		r = l
		goto c
	}
	H = base.I32_rem_u_s(l, c)
	r = H
	goto c
q:
	if u(n) < u(c) {
		o = n
		goto g
	}
	K = base.I32_rem_u_s(n, c)
	o = K
	goto g
o:
	if l1 == 0 {
		goto p
	}
	goto f
	goto f
}
func Fn15114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, e, D, N, r, g, d, h, f, an, s, ao, O, ap, t, aq i
	var P, ar, k, as, l, Q, R, T, w, U, V, at, x, au, W, av i
	var y, aw, X, ax, n, ay, o, Y, Z, aa, z, ab, ac, ad, ae, A i
	var C, c, az, af, ag, q, aA, aB, aC, aD, aE, aF, E, ah, F, aG i
	var ai, aH, aj, aI, aJ, G, H, K, aK, ak, al i
	var aL, aM, L j
	_, _, _, _ = ao, aq, au, aw
	am = m.G0
	e = am - 16
	m.G0 = e
	D = l1 + 4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if N != 0 {
		goto f
	}
	A = D
	C = D
a:
	c = Fn9012(m, 48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l1
	*I(p.Add(a, v(u(e))+4)) = c
	af = c + 16
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(ag)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if aA < ag {
		goto g
	}
	aL = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = aL
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aB
h:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = L
	*J(p.Add(a, v(u(c))+28)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+8)) = C
	*I(p.Add(a, v(u(c))+36)) = c + 40
	ai = 1
	*B(p.Add(a, v(u(e))+12)) = b(ai)
	aH = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if aj == 0 {
		goto i
	}
	*I(p.Add(a, u(l1))) = aj
i:
	aI = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, aI, c)
	a = m.M
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = aJ + 1
	G = 0
	*I(p.Add(a, v(u(e))+4)) = G
	H = e + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(H))) = G
	if K == G {
		goto j
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 1))))
	if aK != 1 {
		goto k
	}
	Fn15335(m, K+16)
	a = m.M
k:
	Fn9018(m, K, 48)
	a = m.M
j:
	ak = ai
	al = c
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ak)
	*I(p.Add(a, u(l0))) = al
	m.G0 = e + 16
	return
f:
	g = D
	h = N
	r = g
	d = h
c:
	f = d + 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	ao = base.B2i32(s < 0)
	if s < 0 {
		goto m
	}
	O = l2
n:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aq = base.B2i32(t < 0)
	if t < 0 {
		goto o
	}
	P = f
p:
	ar = *I(p.Add(a, v(u(f))+4))
	if t < 0 {
		goto q
	}
	k = t
r:
	as = *I(p.Add(a, v(u(l2))+4))
	if s < 0 {
		goto s
	}
	l = s
t:
	if u(k) < u(l) {
		goto u
	}
	Q = l
v:
	R = Fn9463(m, O, P, Q)
	a = m.M
	if R != 0 {
		w = R
		goto d
	}
	if l == k {
		w = 0
		goto d
	}
	if u(l) < u(k) {
		goto w
	}
	T = 1
x:
	w = T
d:
	U = 0
	if -1 < base.I32_extend8_s(base.B2i32(U < w)-base.B2i32(w < U)) {
		goto y
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if V != 0 {
		g = d
		h = V
		r = g
		d = h
		goto c
	}
	A = d
	C = d
	goto a
z:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ae != 0 {
		ak = 0
		al = ae
		goto l
	}
	A = r
	C = d
	goto a
y:
	at = *I(p.Add(a, u(f)))
	x = i(*S(p.Add(a, v(u(f))+11)))
	au = base.B2i32(x < 0)
	if x < 0 {
		goto A
	}
	W = f
B:
	av = *I(p.Add(a, u(l2)))
	y = i(*S(p.Add(a, v(u(l2))+11)))
	aw = base.B2i32(y < 0)
	if y < 0 {
		goto C
	}
	X = l2
D:
	ax = *I(p.Add(a, v(u(l2))+4))
	if y < 0 {
		goto E
	}
	n = y
F:
	ay = *I(p.Add(a, v(u(f))+4))
	if x < 0 {
		goto G
	}
	o = x
H:
	if u(n) < u(o) {
		goto I
	}
	Y = o
J:
	Z = Fn9463(m, W, X, Y)
	a = m.M
	if Z != 0 {
		z = Z
		goto e
	}
	if o == n {
		z = 0
		goto e
	}
	if u(o) < u(n) {
		goto K
	}
	aa = 1
L:
	z = aa
e:
	ab = 0
	if -1 < base.I32_extend8_s(base.B2i32(ab < z)-base.B2i32(z < ab)) {
		goto z
	}
	ac = d + 4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ad != 0 {
		g = ac
		h = ad
		r = g
		d = h
		goto c
	}
	A = ac
	C = d
	goto a
m:
	O = an
	goto n
o:
	P = ap
	goto p
q:
	k = ar
	goto r
s:
	l = as
	goto t
u:
	Q = k
	goto v
w:
	T = -1
	goto x
A:
	W = at
	goto B
C:
	X = av
	goto D
E:
	n = ax
	goto F
G:
	o = ay
	goto H
I:
	Y = n
	goto J
K:
	aa = -1
	goto L
b:
	return
g:
	aC = *I(p.Add(a, u(q)))
	aD = *I(p.Add(a, v(u(q))+4))
	Fn7948(m, af, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		goto h
	}
	aF = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	E = e + 4
	ah = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = ah
	if F == ah {
		goto M
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))))
	if aG != 1 {
		goto N
	}
	Fn15335(m, F+16)
	a = m.M
N:
	Fn9018(m, F, 48)
	a = m.M
M:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto b
}
func Fn15677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, F, t, G, H, J, K, L, N, j, ag, O, d, f, g, k i
	var ah, b, ai, aj, o, ak, P, Q, e, l, al, w, n, R, am, x i
	var y, an, z, T, ao, U, ap, V, aq, W, X, ar, q, as, r, at i
	var s, au, Y, av, Z, aw, aa, A, C, D, ab, ac, ad, ae, af, E i
	var ax, ay, c i
	_, _, _ = ai, as, au
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if F != 0 {
		goto h
	}
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t != 0 {
		goto i
	}
	return 1
b:
	return 0
a:
	return c
c:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if N != ag {
		goto b
	}
	O = h + 8
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	f = base.B2i32(d == 0)
	if d == 0 {
		c = f
		goto a
	}
	g = d + 8
	k = Fn12247(m, j, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto k
	}
	b = *I(p.Add(a, v(u(j))+4))
	if b == 0 {
		c = f
		goto a
	}
	ai = base.B2i32(1 < u(base.I32_popcnt(b)))
	if 1 < u(base.I32_popcnt(b)) {
		goto l
	}
	o = (b + -1) & k
d:
	ak = *I(p.Add(a, u(j)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ak+o<<2)), 0, 4)))
	if P == 0 {
		c = f
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if Q == 0 {
		c = f
		goto a
	}
	e = Q
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if k == l {
		goto n
	}
	if 1 < u(base.I32_popcnt(b)) {
		goto o
	}
	w = l & (b + -1)
e:
	if w != o {
		goto b
	}
p:
	X = *I(p.Add(a, u(e)))
	if X == 0 {
		goto b
	}
	e = X
	goto m
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if L == 0 {
		goto b
	}
	N = F
	j = L
	goto c
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	H = 0
	J = base.B2i32(G == H)
	if h == H {
		c = J
		goto a
	}
	if G == 0 {
		c = J
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if K != 0 {
		N = K
		j = t
		goto c
	}
	goto b
q:
	c = f
	goto a
k:
	return 0
l:
	if u(k) < u(b) {
		o = k
		goto d
	}
	aj = base.I32_rem_u_s(k, b)
	o = aj
	goto d
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	as = base.B2i32(q < 0)
	if q < 0 {
		goto s
	}
	r = q
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	au = base.B2i32(s < 0)
	if s < 0 {
		goto u
	}
	Y = s
v:
	if r != Y {
		c = f
		goto a
	}
	av = *I(p.Add(a, v(u(d))+8))
	if q < 0 {
		goto w
	}
	Z = g
x:
	aw = *I(p.Add(a, v(u(e))+8))
	if s < 0 {
		goto y
	}
	aa = n
z:
	A = 0
	if r == A {
		E = A
		goto f
	}
	C = Z
	D = aa
	ab = r
A:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ac != ad {
		goto B
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		C = C + ae
		D = D + ae
		ab = af
		goto A
	}
	E = A
f:
	if E != 0 {
		c = f
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if ax == ay {
		O = d
		goto j
	}
	goto q
n:
	n = e + 8
	R = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if x < R {
		goto C
	}
	y = x
D:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if z < 0 {
		goto E
	}
	T = z
F:
	if y != T {
		W = R
		goto G
	}
	ao = *I(p.Add(a, u(n)))
	if x < 0 {
		goto H
	}
	U = n
I:
	ap = *I(p.Add(a, u(g)))
	if z < 0 {
		goto J
	}
	V = g
K:
	aq = Fn9463(m, U, V, y)
	a = m.M
	W = base.B2i32(aq == 0)
G:
	if W != 0 {
		goto r
	}
	goto p
o:
	if u(l) < u(b) {
		w = l
		goto e
	}
	al = base.I32_rem_u_s(l, b)
	w = al
	goto e
C:
	y = am
	goto D
E:
	T = an
	goto F
H:
	U = ao
	goto I
J:
	V = ap
	goto K
s:
	r = ar
	goto t
u:
	Y = at
	goto v
w:
	Z = av
	goto x
y:
	aa = aw
	goto z
B:
	E = ac - ad
	goto f
}
func Fn15827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, k, J, K, L, c, N, l, f, O i
	var n, o, g, q, e, h, P, r, Q, R, S, T, b, j, U, V i
	var s, t, w, x, W, d, X, y, Y, z, A i
	_, _, _ = N, U, X
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if B < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if C <= -1 {
		goto a
	}
	k = l1 + 4
e:
	J = Fn15906(m, l0, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	N = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l == 0 {
		A = c
		goto h
	}
	f = l1 + 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto i
	}
	n = f
j:
	o = l0 + 8
	g = n
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto l
	}
	h = e
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < e {
		goto n
	}
	r = P
o:
	if h != r {
		b = e
		j = q
		goto p
	}
	Q = Fn15906(m, l0, h<<1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto q
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, v(u(l0))+4))
	b = T
	j = S
p:
	U = base.B2i32(b < 0)
	if b < 0 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if b < 0 {
		goto t
	}
	s = o
u:
	if b < 0 {
		goto v
	}
	t = b
w:
	w = 36
	base.MemoryCopy(m, s+t*w, g, w)
q:
	x = g + 36
	W = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	y = f
y:
	Y = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto z
	}
	z = d
A:
	if x != y+z*36 {
		g = x
		goto k
	}
	A = d
h:
	if A < 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return l0
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = H
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(D <= -1) {
		k = l1 + 4
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, E)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	l = L
	goto g
i:
	n = O
	goto j
l:
	h = q
	goto m
n:
	r = 10
	goto o
r:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto s
t:
	s = V
	goto u
v:
	t = j
	goto w
x:
	y = W
	goto y
z:
	z = Y
	goto A
B:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn15876(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, o, e, L, N, q, r, s, h, f, j, t, w, x i
	var y, z, O, A, P, Q, R, S, C, T, U, V, D, W, c, d i
	var g, E, X, Y, Z, aa, ab, F, G, ac, ad, ae, af, ag, H, ah i
	var ai, K, aj i
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if l == n {
		s = k
	} else {
		o = k
		e = l
		for {
			L = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
			q = o + L + N + 2
			r = e + 16
			if r != n {
				o = q
				e = r
				continue
			}
			break
			break
		}
		s = q
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	f = *I(p.Add(a, v(u(l3))+4))
	j = h + f
	t = j + 10
	w = t + s
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = w
	x = *I(p.Add(a, v(u(l3))+8))
	y = *I(p.Add(a, u(l3)))
	z = Fn52206(m, w, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = z
	if f == 0 {
	} else {
		if y != 0 {
			A = y
		} else {
			A = 9359917
		}
		base.MemoryCopy(m, z, A, f)
	}
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, v(u(l3))+4))
	R = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(R)
	if h == 0 {
	} else {
		S = *I(p.Add(a, u(l0)))
		if x != 0 {
			C = x
		} else {
			C = 9359917
		}
		base.MemoryCopy(m, S+f+1, C, h)
	}
	T = *I(p.Add(a, u(l0)))
	U = 96
	*B(p.Add(a, base.MemoryEA(m, v(u(T+j+1)), 0, 1))) = b(U)
	V = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V+j+2)), 0, 8))) = l2
	D = *I(p.Add(a, u(l4)))
	W = *I(p.Add(a, v(u(l4))+4))
	if D == W {
	} else {
		c = D
		d = t
		for {
			g = c + 4
			E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			if E == 0 {
			} else {
				X = *I(p.Add(a, u(l0)))
				Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				base.MemoryCopy(m, X+d, Y, E)
			}
			Z = *I(p.Add(a, u(l0)))
			aa = *I(p.Add(a, u(g)))
			ab = 64
			*B(p.Add(a, base.MemoryEA(m, v(u(Z+d+aa)), 0, 1))) = b(ab)
			F = c + 12
			G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
			if G == 0 {
			} else {
				ac = *I(p.Add(a, u(l0)))
				ad = *I(p.Add(a, u(g)))
				ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
				base.MemoryCopy(m, ac+d+ad+1, ae, G)
			}
			af = *I(p.Add(a, u(g)))
			ag = *I(p.Add(a, u(F)))
			H = d + af + ag
			ah = *I(p.Add(a, u(l0)))
			ai = 96
			*B(p.Add(a, base.MemoryEA(m, v(u(H+ah+1)), 0, 1))) = b(ai)
			K = c + 16
			aj = *I(p.Add(a, v(u(l4))+4))
			if K != aj {
				c = K
				d = H + 2
				continue
			}
			break
			break
		}
	}
	return 1
}
func Fn15905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, k, J, K, L, c, N, l, f, O i
	var n, o, g, q, e, h, P, r, Q, R, S, T, b, j, U, V i
	var s, t, w, x, W, d, X, y, Y, z, A i
	_, _, _ = N, U, X
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if B < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if C <= -1 {
		goto a
	}
	k = l1 + 4
e:
	J = Fn15909(m, l0, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	N = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l == 0 {
		A = c
		goto h
	}
	f = l1 + 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto i
	}
	n = f
j:
	o = l0 + 8
	g = n
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto l
	}
	h = e
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < e {
		goto n
	}
	r = P
o:
	if h != r {
		b = e
		j = q
		goto p
	}
	Q = Fn15909(m, l0, h<<1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto q
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, v(u(l0))+4))
	b = T
	j = S
p:
	U = base.B2i32(b < 0)
	if b < 0 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if b < 0 {
		goto t
	}
	s = o
u:
	if b < 0 {
		goto v
	}
	t = b
w:
	w = 60
	base.MemoryCopy(m, s+t*w, g, w)
q:
	x = g + 60
	W = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	y = f
y:
	Y = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto z
	}
	z = d
A:
	if x != y+z*60 {
		g = x
		goto k
	}
	A = d
h:
	if A < 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return l0
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = H
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(D <= -1) {
		k = l1 + 4
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, E)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	l = L
	goto g
i:
	n = O
	goto j
l:
	h = q
	goto m
n:
	r = 10
	goto o
r:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto s
t:
	s = V
	goto u
v:
	t = j
	goto w
x:
	y = W
	goto y
z:
	z = Y
	goto A
B:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn16191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, k, J, K, L, c, N, l, f, O i
	var n, o, g, q, e, h, P, r, Q, R, S, T, b, j, U, V i
	var s, t, w, x, W, d, X, y, Y, z, A i
	_, _, _ = N, U, X
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if B < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if C <= -1 {
		goto a
	}
	k = l1 + 4
e:
	J = Fn15935(m, l0, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	N = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l == 0 {
		A = c
		goto h
	}
	f = l1 + 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto i
	}
	n = f
j:
	o = l0 + 8
	g = n
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto l
	}
	h = e
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < e {
		goto n
	}
	r = P
o:
	if h != r {
		b = e
		j = q
		goto p
	}
	Q = Fn15935(m, l0, h<<1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto q
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = *I(p.Add(a, v(u(l0))+4))
	b = T
	j = S
p:
	U = base.B2i32(b < 0)
	if b < 0 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if b < 0 {
		goto t
	}
	s = o
u:
	if b < 0 {
		goto v
	}
	t = b
w:
	w = 232
	base.MemoryCopy(m, s+t*w, g, w)
q:
	x = g + 232
	W = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	y = f
y:
	Y = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto z
	}
	z = d
A:
	if x != y+z*232 {
		g = x
		goto k
	}
	A = d
h:
	if A < 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return l0
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = H
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(D <= -1) {
		k = l1 + 4
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, E)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	l = L
	goto g
i:
	n = O
	goto j
l:
	h = q
	goto m
n:
	r = 10
	goto o
r:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto s
t:
	s = V
	goto u
v:
	t = j
	goto w
x:
	y = W
	goto y
z:
	z = Y
	goto A
B:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn16203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, g, G, h, j, k, l, H, J, K, L, d, n, N, o i
	var q, r, s, O, P, Q, R, c, t, S, w, x, y, z, T, U i
	var V, W, e, A, X, B, C, D, E, Y, Z, aa, ab, f i
	F = m.G0
	b = F - 240
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if G == 0 {
		if g == 0 {
			K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			d = base.B2i32(u(L) < u(K))
		} else {
			d = 0
		}
	} else {
		if g != 0 {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			if h == j {
				k = *I(p.Add(a, v(u(l1))+12))
				l = *I(p.Add(a, v(u(l0))+12))
				if k != l {
					d = base.B2i32(l < k)
				} else {
					H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
					J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
					d = base.B2i32(u(J) < u(H))
				}
			} else {
				d = base.B2i32(h < j)
			}
		} else {
			d = 1
		}
	}
	n = *I(p.Add(a, v(u(l1))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if N == 0 {
		if n == 0 {
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
			R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
			c = base.B2i32(u(R) < u(Q))
		} else {
			c = 0
		}
	} else {
		if n != 0 {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
			if o == q {
				r = *I(p.Add(a, v(u(l2))+12))
				s = *I(p.Add(a, v(u(l1))+12))
				if r != s {
					c = base.B2i32(s < r)
				} else {
					O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
					P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
					c = base.B2i32(u(P) < u(O))
				}
			} else {
				c = base.B2i32(o < q)
			}
		} else {
			c = 1
		}
	}
	if d != 0 {
		if c == 0 {
			base.MemoryCopy(m, b+8, l0, i(232))
			base.MemoryCopy(m, l0, l1, i(232))
			base.MemoryCopy(m, l1, b+8, i(232))
			A = *I(p.Add(a, v(u(l1))+8))
			X = *I(p.Add(a, v(u(l2))+8))
			if X == 0 {
				if A == 0 {
					aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
					ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					f = base.B2i32(u(ab) < u(aa))
				} else {
					f = 0
				}
			} else {
				if A != 0 {
					B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
					C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					if B == C {
						D = *I(p.Add(a, v(u(l2))+12))
						E = *I(p.Add(a, v(u(l1))+12))
						if D != E {
							f = base.B2i32(E < D)
						} else {
							Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
							Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
							f = base.B2i32(u(Z) < u(Y))
						}
					} else {
						f = base.B2i32(B < C)
					}
				} else {
					f = 1
				}
			}
			if f == 0 {
			} else {
				base.MemoryCopy(m, b+8, l1, i(232))
				base.MemoryCopy(m, l1, l2, i(232))
				base.MemoryCopy(m, l2, b+8, i(232))
			}
		} else {
			base.MemoryCopy(m, b+8, l0, i(232))
			base.MemoryCopy(m, l0, l2, i(232))
			base.MemoryCopy(m, l2, b+8, i(232))
		}
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, b+8, l1, i(232))
			base.MemoryCopy(m, l1, l2, i(232))
			base.MemoryCopy(m, l2, b+8, i(232))
			t = *I(p.Add(a, v(u(l0))+8))
			S = *I(p.Add(a, v(u(l1))+8))
			if S == 0 {
				if t == 0 {
					V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
					e = base.B2i32(u(W) < u(V))
				} else {
					e = 0
				}
			} else {
				if t != 0 {
					w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
					if w == x {
						y = *I(p.Add(a, v(u(l1))+12))
						z = *I(p.Add(a, v(u(l0))+12))
						if y != z {
							e = base.B2i32(z < y)
						} else {
							T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
							U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
							e = base.B2i32(u(U) < u(T))
						}
					} else {
						e = base.B2i32(w < x)
					}
				} else {
					e = 1
				}
			}
			if e == 0 {
			} else {
				base.MemoryCopy(m, b+8, l0, i(232))
				base.MemoryCopy(m, l0, l1, i(232))
				base.MemoryCopy(m, l1, b+8, i(232))
			}
		}
	}
	m.G0 = b + 240
	return
}
func Fn16278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, c, q, r, s, t, w, x, y, z, A, C, D, E, F i
	var G, H, K, g, h, e, L, N, O, P, Q, R, S, T, U, l i
	var V, f, W, n, X i
	var Y j
	_ = H
	d = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	*B(p.Add(a, v(u(c))+20)) = b(d)
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*J(p.Add(a, v(u(c))+4)) = 0
	if l0 == d {
		goto c
	}
	*I(p.Add(a, v(u(c))+12)) = 16044116
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = l0
c:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, 441618, c+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(c))+24))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = m.T0[x].(func(*base.Module, i, i, i) i)(m, z, c+4, c+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	E = *I(p.Add(a, v(u(c))+24))
	F = *I(p.Add(a, k[8]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, E)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	g = D
f:
	f = g
b:
	W = i(*B(p.Add(a, v(u(c))+20)))
	if W != 1 {
		goto g
	}
	n = 0
	*I(p.Add(a, v(u(c))+16)) = n
	*B(p.Add(a, v(u(c))+20)) = b(n)
	X = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, X)
	a = m.M
g:
	m.G0 = c + 32
	return f
a:
	T = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if U != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(c))+16)) = l
	*B(p.Add(a, v(u(c))+20)) = b(l)
	V = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, V)
	a = m.M
h:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	return 0
d:
	h = 0
	e = Fn26321(m, h, 14771652, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		f = h
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn26325(m, 0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = Q
	goto b
e:
	g = 0
	goto f
}
func Fn16605(m *base.Module, l0 int32) {
	a := m.M
	var V, W, X, r, Y, Z, s, aa, t, w, c, ab, ac, ad, e, f i
	var g, x, ae, y, z, h, A, d, C, k, l, D, E, F, G, n i
	var H, K, L, af, N, ag, o, q, ah, O, P, Q, R, ai, aj i
	var S, ak, T, U j
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if V == -2147483648 {
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 1))))
	X = W + -1
	*B(p.Add(a, v(u(l0))+34)) = b(X)
	r = *I(p.Add(a, v(u(l0))+16))
	if r == 0 {
		goto d
	}
	Y = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, r, Y<<3)
	a = m.M
	*I(p.Add(a, v(u(l0))+16)) = 0
d:
	*J(p.Add(a, v(u(l0))+20)) = 0
	Fn16584(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+16))
	if s == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+20))
	t = aa << 3
	if t == 0 {
		goto b
	}
	base.MemoryFill(m, s, i(0), t)
b:
	w = *I(p.Add(a, v(u(l0))+12))
	if w == 0 {
		goto e
	}
	c = 0
f:
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(c)>>7)&33554428)), 0, 4)))
	S = Fn16589(m, ac+c&511<<3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = base.I32_wrap_i64(S)&255 | 256
	f = *I(p.Add(a, v(u(l0))+16))
	ak = j(*B(p.Add(a, v(u(l0))+34)))
	g = base.I32_wrap_i64(j(v(S) >> (uint(ak) % 64)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+g<<3)), 0, 4)))
	if u(x) <= u(e) {
		k = g
		l = e
		D = x
		goto g
	}
	ae = *I(p.Add(a, v(u(l0))+20))
	y = g
	z = e
h:
	h = z + 256
	A = y + 1
	if A == ae {
		goto i
	}
	d = A
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+d<<3)), 0, 4)))
	if u(h) < u(C) {
		y = d
		z = h
		goto h
	}
	k = d
	l = h
	D = C
g:
	E = f + k<<3
	if D != 0 {
		goto k
	}
	O = l
	P = E
	Q = c
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = base.I64_extend_i32_u(Q)<<32 | base.I64_extend_i32_u(O)
	R = c + 1
	if R != w {
		c = R
		goto f
	}
e:
	return
c:
	ai = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = ai + -1
	Fn16609(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	d = 0
	goto j
k:
	F = k
	G = l
	n = E
	H = c
m:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	U = 32
	*J(p.Add(a, u(n))) = base.I64_extend_i32_u(H)<<(uint(U)%64) | base.I64_extend_i32_u(G)
	K = base.I32_wrap_i64(T) + 256
	L = base.I32_wrap_i64(j(v(T) >> (uint(U) % 64)))
	af = *I(p.Add(a, v(u(l0))+16))
	N = F + 1
	ag = *I(p.Add(a, v(u(l0))+20))
	if N == ag {
		goto n
	}
	o = N
o:
	q = af + o<<3
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ah != 0 {
		F = o
		G = K
		n = q
		H = L
		goto m
	}
	O = K
	P = q
	Q = L
	goto l
n:
	o = 0
	goto o
}
func Fn16713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, K, L, N, O, P, Q, o, R, S, T, V, W, q i
	var r, X, Y, f, Z, s, aa, ab, ac, ad, g, ae, af, t, w, ag i
	var k, x, y, z, ah, A, C, d, D, l, e, n i
	var ai, E j
	c = 1
	F = Fn12006(m, l0, l1, 0, c, c, 5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		n = c
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	L = *I(p.Add(a, v(u(l0))+116))
	N = Fn12049(m, K, L, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		n = c
		goto c
	}
	P = 257
	*H(p.Add(a, v(u(l0))+105)) = h(P)
	Q = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 88, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	switch T + -1 {
	case 0:
		goto h
	case 1, 3:
		goto i
	default:
	}
	W = i(*B(p.Add(a, v(u(l0))+98)))
	d = W
d:
	D = 2
	switch d {
	case 0:
		goto e
	case 1, 2, 3, 8, 9, 13, 16:
		l = D
		goto f
	case 4, 5:
		goto j
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto g
	default:
	}
	switch d + -244 {
	case 0:
		l = D
		goto f
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto g
	case 2:
		goto e
	default:
	}
	l = -1
f:
	e = l
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = e
	n = 0
c:
	return n
a:
	return 0
i:
	Z = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 208, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4))) = g
	ae = *I(p.Add(a, v(u(l0))+116))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 104, 1))))
	w = (ac + 22) & 255
	ag = i(*B(p.Add(a, v(u(l0))+107)))
	k = 1
	x = base.B2i32(t != g) + w + base.B2i32(w != g)&(ag^k)
	if u(k) < u(x) {
		goto k
	}
	y = k
l:
	ai = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	E = base.I64_extend_i32_u(y) * ai
	if base.I32_wrap_i64(j(v(E)>>32)) != 0 {
		goto m
	}
	z = base.I32_wrap_i64(E)
n:
	*I(p.Add(a, v(u(l0))+80)) = z
	ah = *I(p.Add(a, v(u(l0))+240))
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = A
	C = 246
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*B(p.Add(a, v(u(l0))+236)) = b(A)
	*B(p.Add(a, v(u(l0))+104)) = b(t)
	*J(p.Add(a, v(u(l0))+224)) = 1
	d = C
	goto d
h:
	q = 31
	*B(p.Add(a, v(u(l0))+104)) = b(q)
	r = 5
	*B(p.Add(a, v(u(l0))+98)) = b(r)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	X = *I(p.Add(a, v(u(l0))+116))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 104, 1))))
	if f == q {
		goto o
	}
	*B(p.Add(a, v(u(l0))+104)) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = f + 17
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = 0
	d = r
	goto d
k:
	y = x
	goto l
m:
	z = -1
	goto n
g:
	e = 0
	goto b
j:
	e = 1
	goto b
e:
	e = 4
	goto b
}
func Fn16921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, G, H, f, g, l, n, o, J, K, L, N, h, q, O i
	var r, P, Q, R, d, s, t, w, S, x, y, T, U, z, V, W i
	var X, Y, A, C, j, Z, aa, ab, D, E, ac, ad, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c != 3 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+4)) = H
	g = 2
	l = G
d:
	*I(p.Add(a, v(u(l0))+128)) = g
	n = l
	o = g
e:
	J = *I(p.Add(a, v(u(l0))+116))
	K = Fn12008(m, l1, o, J, 15)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+128))
	h = n
	q = N
f:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if O != 0 {
		goto g
	}
	r = 356468
h:
	P = *I(p.Add(a, v(u(l0))+116))
	Q = Fn13018(m, l0, r, P, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	d = i(*B(p.Add(a, v(u(l0))+98)))
	s = d + -14
	t = s & 255
	if 5 < u(t) {
		goto i
	}
	if i(base.Ui32(i(57))>>(uint(t)%32))&1 != 0 {
		goto j
	}
i:
	if u(d) < 17 {
		goto k
	}
	w = d + -226
l:
	x = w
m:
	y = 2
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x<<(uint(y)%32)+i(k[9]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = T
	U = *I(p.Add(a, v(u(l0))+128))
	if U != y {
		C = 1
		goto n
	}
	z = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 105, 1))))
	if W != 0 {
		A = 1
		goto o
	}
	X = *I(p.Add(a, u(z)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 105, 1))))
	A = Y
o:
	C = A & 1
n:
	*B(p.Add(a, v(u(l0))+105)) = b(C)
	if c != 3 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+128)) = 3
	j = *I(p.Add(a, v(u(l0))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = Z
	*I(p.Add(a, v(u(j))+4)) = h
	D = h
q:
	E = 1
	ac = Fn9863(m, D, l1, 8, E, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		F = E
		goto r
	}
s:
	F = 0
r:
	return F
b:
	return 1
c:
	f = 0
	switch c {
	case 0:
		h = f
		q = c
		goto f
	default:
		n = f
		o = c
		goto e
	case 2:
		g = 1
		l = f
		goto d
	}
a:
	return 0
g:
	r = 492514
	goto h
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s&255<<2)), 10009592, 4)))
	x = S
	goto m
k:
	w = d
	goto l
p:
	*I(p.Add(a, v(u(l0))+128)) = c
	if u(c) < 2 {
		goto s
	}
	aa = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	D = ab
	goto q
}
func Fn18162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, D, E, F, e, G, k, f, l, K, n, L, g, N, O, P i
	var o, Q, q, R, r, S, T, s, U, d, V, W, X, Y, Z, t i
	var w, x, y, z, A, C j
	c = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if c != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4294967300
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 4)))
	if u(f) < 2063815452 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	K = 287
	*H(p.Add(a, v(u(l0))+104)) = h(K)
	w = base.I64_extend_i32_u(l) * 6827690988321067803
	x = 16777216
	if v(w) < v(x) {
		goto e
	}
	y = x
f:
	n = base.I32_wrap_i64(y)
	L = base.I32_rem_u_s(n, l)
	g = n - L
	*I(p.Add(a, v(u(l0))+80)) = g
	if 65535 < u(g) {
		goto g
	}
	N = 15
	*B(p.Add(a, v(u(l0))+98)) = b(N)
	return c
a:
	return c
c:
	return 0
d:
	if f != 0 {
		goto h
	}
	z = 0
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	A = z * base.I64_extend_i32_u(r)
	if v(A) < 16777217 {
		C = A
		goto j
	}
	S = 1
	*B(p.Add(a, v(u(l0))+105)) = b(S)
	C = 16777216
j:
	T = 31
	*B(p.Add(a, v(u(l0))+104)) = b(T)
	s = base.I32_wrap_i64(C)
	U = base.I32_rem_u_s(s, r)
	d = s - U
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto k
	}
	V = 15
	*B(p.Add(a, v(u(l0))+98)) = b(V)
b:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 105, 1))))
	if Y != 0 {
		t = 1
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	t = base.B2i32(u(Z) < u(d))
l:
	*B(p.Add(a, v(u(l0))+105)) = b(t)
	goto a
e:
	y = w
	goto f
g:
	if !(16777215 < u(g)) {
		O = 250
		*B(p.Add(a, v(u(l0))+98)) = b(O)
		return c
	}
	P = 251
	*B(p.Add(a, v(u(l0))+98)) = b(P)
	return c
h:
	o = 2
	Q = base.I32_div_u_s(f+o, i(3))
	q = Q << (uint(o) % 32)
	R = base.I32_div_u_s(q+-1, i(76))
	z = base.I64_extend_i32_u(R) + base.I64_extend_i32_u(q)
	goto i
k:
	if !(16777215 < u(d)) {
		W = 250
		*B(p.Add(a, v(u(l0))+98)) = b(W)
		goto b
	}
	X = 251
	*B(p.Add(a, v(u(l0))+98)) = b(X)
	goto b
}
func Fn18234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, G, J, f, K, L, N, O, P, Q, R, l, S, T, U, n i
	var V, W, X, Y, Z, aa, o, ab, ac, ad, ae, af, q, ag, ah, ai i
	var r, aj, ak, c, al, am, g, an, ao, ap, aq, ar, as, at, s, au i
	var t, av, aw, w, ax, k, ay, az, aA, aB, aC, aD, x, aE, aF, aG i
	var y, z, d i
	var aH, A, C, D, E, F j
	e = 1
	G = Fn12006(m, l0, l1, 0, e, e, 15)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		d = e
		goto b
	}
	f = 1
	K = Fn12006(m, l0, l1, f, 2, f, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = f
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 664, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 1
	S = Fn13022(m, l0+44, Q, N, l, 11, l, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		d = 1
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 188, 4)))
	aH = m.T0[W].(func(*base.Module, i) j)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 1022, 1))))
	if Z&2 == 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 196, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
e:
	af = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 132, 4)))
	A = m.T0[ah].(func(*base.Module, i) j)(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+116))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 106, 1))))
	if ak != 0 {
		goto c
	}
	C = 2147483647
	if v(A) < v(C) {
		goto f
	}
	D = C
g:
	c = *I(p.Add(a, u(r)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if am == 5 {
		goto h
	}
	g = al
i:
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 84, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		s = g
		goto j
	}
	ar = *I(p.Add(a, v(u(c))+44))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 88, 4)))
	at = base.I32_div_u_s(g, as)
	s = at
j:
	au = *I(p.Add(a, v(u(l0))+44))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 88, 4)))
	E = D * base.I64_extend_i32_u(s) * base.I64_extend_i32_u(t)
	if v(E) < 16777217 {
		F = E
		goto k
	}
	av = 1
	*B(p.Add(a, v(u(l0))+105)) = b(av)
	F = 16777216
k:
	aw = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aw)
	w = base.I32_wrap_i64(F)
	ax = base.I32_rem_u_s(w, t)
	k = w - ax
	*I(p.Add(a, v(u(l0))+80)) = k
	if 65535 < u(k) {
		goto l
	}
	ay = 15
	*B(p.Add(a, v(u(l0))+98)) = b(ay)
d:
	aB = i(*B(p.Add(a, v(u(l0))+105)))
	if aB != 0 {
		x = 1
		goto m
	}
	aC = *I(p.Add(a, v(u(l0))+80))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	x = base.B2i32(u(aD) < u(aC))
m:
	*B(p.Add(a, v(u(l0))+105)) = b(x)
n:
	d = 0
b:
	return d
a:
	return 0
c:
	aE = 287
	*H(p.Add(a, v(u(l0))+104)) = h(aE)
	aF = *I(p.Add(a, v(u(l0))+44))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 88, 4)))
	y = aG << 24
	*I(p.Add(a, v(u(l0))+80)) = y
	if y != 0 {
		goto o
	}
	z = 15
p:
	*B(p.Add(a, v(u(l0))+98)) = b(z)
	goto n
f:
	D = A
	goto g
h:
	g = 22
	goto i
l:
	if !(16777215 < u(k)) {
		az = 250
		*B(p.Add(a, v(u(l0))+98)) = b(az)
		goto d
	}
	aA = 251
	*B(p.Add(a, v(u(l0))+98)) = b(aA)
	goto d
o:
	z = -5
	goto p
}
func Fn18246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, H, d, J, K, t, L, N, f, O, P, Q, R, g, S, n i
	var T, c, h, j, U, V, W, o, q, X, Y, w, Z, x, aa, e i
	var ab, ac, ad, ae, af, y, ag, ah, ai, z, aj, ak, al, am, an, r i
	var A, C, ao, D, ap, E, aq, ar, F, as, G, at, l i
	s = 0
	H = m.G0
	d = H - 528
	m.G0 = d
	J = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(J)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	f = m.T0[N].(func(*base.Module, i, i) i)(m, t, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if f == 0 {
		l = s
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))))
	if R != 0 {
		l = s
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	n = l0 + 160
	T = m.G0
	c = T - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = n
	if n != 0 {
		goto g
	}
	h = 0
h:
	j = 1
	switch S + -32 {
	case 0:
		goto i
	default:
		e = j
	case 4:
		goto d
	case 6:
		goto j
	}
a:
	m.G0 = c + 16
	if e == 0 {
		goto k
	}
	ab = *I(p.Add(a, u(f)))
	ac = *I(p.Add(a, v(u(f))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ae = Fn25226(m, d+12, 512, ab, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 349238
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4))) = ae
	*I(p.Add(a, v(u(d))+8)) = 289762
	*I(p.Add(a, v(u(d))+4)) = d + 12
	y = 0
	Fn52178(m, 1411, y, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	l = y
c:
	m.G0 = d + 528
	return l
b:
	return 0
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if ah != 2 {
		goto e
	}
	ai = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 156, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	*I(p.Add(a, v(u(l0))+164)) = base.I32_rotl(an, i(16))
	r = 0
l:
	A = l0 + r
	C = A + 164
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	D = A + 160
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, u(C))) = b(ap)
	*B(p.Add(a, u(D))) = b(ao)
	E = r + 1
	if E != 4 {
		r = E
		goto l
	}
e:
	aq = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aq)
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if ar != 1 {
		goto m
	}
	F = 0
	*I(p.Add(a, v(u(l1))+12)) = F
	*B(p.Add(a, v(u(l1))+16)) = b(F)
	as = *I(p.Add(a, u(l1)))
	Fn9058(m, as)
	a = m.M
m:
	G = 16
	*I(p.Add(a, v(u(l1))+12)) = G
	*I(p.Add(a, u(l1))) = n
	at = 0
	*B(p.Add(a, v(u(l1))+16)) = b(at)
	*I(p.Add(a, v(u(l1))+4)) = G
	*I(p.Add(a, v(u(l1))+8)) = 15060140
	l = l1
	goto c
g:
	h = c + 8
	goto h
f:
	e = 0
	goto a
d:
	o = 1
	q = -16
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[10]))), 0, 4)))
	Y = Fn65746(m, X, c+12, h)
	a = m.M
	if Y != 0 {
		e = o
		goto a
	}
	w = *I(p.Add(a, v(u(c))+12))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if Z != 45 {
		e = o
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = w + 1
	x = q + 4
	if x != 0 {
		q = x
		goto n
	}
	aa = Fn65746(m, 6, c+12, h)
	a = m.M
	if aa != 0 {
		e = o
		goto a
	}
	goto f
j:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if V != 123 {
		e = j
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	if W != 125 {
		e = j
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = g + 1
	goto d
i:
	U = Fn65746(m, 16, c+12, h)
	a = m.M
	if U == 0 {
		goto f
	}
	e = j
	goto a
}
func Fn18588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, n, g, h, c, s, d, t, w, x, y, z, A, B, C i
	var D, E, F, G, H, K, L, N, O, o, P, Q, R, T, f, U i
	var q, V, k, e, W, l i
	var X, Y, Z j
	r = m.G0
	b = r - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, v(u(l1))+12))
	c = Fn11138(m, b+20, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn11138(m, b+8, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, n, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(d)))
	Fn9058(m, H)
	a = m.M
g:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(c)))
	Fn9058(m, L)
	a = m.M
h:
	if y != 0 {
		l = 0
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	N = Fn18589(m, l0, h, g, l2, l4, b+20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if N != 0 {
		q = 1
		goto e
	}
	o = *I(p.Add(a, v(u(b))+20))
	P = *I(p.Add(a, v(u(b))+24))
	if o != P {
		goto i
	}
	k = 0
	e = o
j:
	if e == 0 {
		l = k
		goto c
	}
	*I(p.Add(a, v(u(b))+24)) = e
	W = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, e, W-e)
	a = m.M
	l = k
c:
	m.G0 = b + 32
	return l
a:
	return 0
b:
	D = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto k
	}
	F = *I(p.Add(a, u(c)))
	Fn9058(m, F)
	a = m.M
k:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
f:
	A = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < B {
		goto l
	}
	C = *I(p.Add(a, u(d)))
	Fn9058(m, C)
	a = m.M
l:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
e:
	V = *I(p.Add(a, v(u(b))+20))
	k = q
	e = V
	goto j
d:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if f == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn9018(m, f, U-f)
	a = m.M
m:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
i:
	Q = Fn18590(m, l0, h, g, b+20, l2, l3, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	q = Q
	goto e
}
func Fn18806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, w, e, x, f, y, h, z, k, l, R, n, S i
	var T, U, A, B, c, V, C, o, E, q, r, W, s, g i
	var X, F, G, Y d
	var H, Z, t, aa, K, L, ab, N j
	O = m.G0
	b = O - 16
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if P == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
c:
	*I(p.Add(a, v(u(l0))+28)) = l2
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = X
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = Q
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	e = l1 + 80
	if w == e {
		goto d
	}
	x = l0 + 72
	f = w
	H = 0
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
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	t = Z + H
	if n != e {
		f = n
		H = t
		goto e
	}
	if base.B2i32(t == 0) == 0 {
		goto i
	}
d:
	aa = *J(p.Add(a, v(u(l1))+24))
	if aa == 0 {
		goto j
	}
	F = d(1)
k:
	*D(p.Add(a, v(u(l0))+16)) = F
	g = 0
a:
	m.G0 = b + 16
	return g
i:
	K = *J(p.Add(a, v(u(l1))+24))
	G = base.F64_convert_i64_u(K + t)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(K), G)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	T = Fn18804(m, x, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		g = 1
		goto a
	}
	A = 0
	B = *I(p.Add(a, v(u(l1))+76))
	if B == e {
		g = A
		goto a
	}
	L = 0
	c = B
l:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	Y = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = Y
	N = ab + L
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(base.F64_convert_i64_u(N), G)
	Fn18805(m, x, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+4))
	if C == 0 {
		goto m
	}
	o = C
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if E != 0 {
		o = E
		goto n
	}
	s = o
o:
	if s != e {
		L = N
		c = s
		goto l
	}
	g = A
	goto a
f:
	k = f
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != R {
		k = l
		goto p
	}
	n = l
	goto h
j:
	F = d(0)
	goto k
b:
	return 0
m:
	q = c
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != W {
		q = r
		goto q
	}
	s = r
	goto o
}
func Fn18836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, w, e, x, f, y, h, z, k, l, R, n, S i
	var T, U, A, B, c, V, C, o, E, q, r, W, s, g i
	var X, F, G d
	var H, Y, t, Z, K, L, aa, ab, N j
	O = m.G0
	b = O - 16
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if P == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
c:
	*I(p.Add(a, v(u(l0))+28)) = l2
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = X
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = Q
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	e = l1 + 80
	if w == e {
		goto d
	}
	x = l0 + 72
	f = w
	H = 0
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
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	t = Y + H
	if n != e {
		f = n
		H = t
		goto e
	}
	if base.B2i32(t == 0) == 0 {
		goto i
	}
d:
	Z = *J(p.Add(a, v(u(l1))+24))
	if Z == 0 {
		goto j
	}
	F = d(1)
k:
	*D(p.Add(a, v(u(l0))+16)) = F
	g = 0
a:
	m.G0 = b + 16
	return g
i:
	K = *J(p.Add(a, v(u(l1))+24))
	G = base.F64_convert_i64_u(K + t)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(K), G)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	T = Fn18834(m, x, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		g = 1
		goto a
	}
	A = 0
	B = *I(p.Add(a, v(u(l1))+76))
	if B == e {
		g = A
		goto a
	}
	L = 0
	c = B
l:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	ab = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ab
	N = aa + L
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(base.F64_convert_i64_u(N), G)
	Fn18835(m, x, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+4))
	if C == 0 {
		goto m
	}
	o = C
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if E != 0 {
		o = E
		goto n
	}
	s = o
o:
	if s != e {
		L = N
		c = s
		goto l
	}
	g = A
	goto a
f:
	k = f
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != R {
		k = l
		goto p
	}
	n = l
	goto h
j:
	F = d(0)
	goto k
b:
	return 0
m:
	q = c
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != W {
		q = r
		goto q
	}
	s = r
	goto o
}
func Fn18850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, w, e, x, f, y, h, z, k, l, R, n, S i
	var T, U, A, B, c, V, C, o, E, q, r, W, s, g i
	var X, F, G d
	var H, Y, t, Z, K, L, aa, ab, N j
	O = m.G0
	b = O - 16
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if P == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
c:
	*I(p.Add(a, v(u(l0))+28)) = l2
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = X
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = Q
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	e = l1 + 80
	if w == e {
		goto d
	}
	x = l0 + 72
	f = w
	H = 0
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
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	t = Y + H
	if n != e {
		f = n
		H = t
		goto e
	}
	if base.B2i32(t == 0) == 0 {
		goto i
	}
d:
	Z = *J(p.Add(a, v(u(l1))+24))
	if Z == 0 {
		goto j
	}
	F = d(1)
k:
	*D(p.Add(a, v(u(l0))+16)) = F
	g = 0
a:
	m.G0 = b + 16
	return g
i:
	K = *J(p.Add(a, v(u(l1))+24))
	G = base.F64_convert_i64_u(K + t)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(K), G)
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	T = Fn18848(m, x, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		g = 1
		goto a
	}
	A = 0
	B = *I(p.Add(a, v(u(l1))+76))
	if B == e {
		g = A
		goto a
	}
	L = 0
	c = B
l:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	ab = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ab
	N = aa + L
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(base.F64_convert_i64_u(N), G)
	Fn18849(m, x, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(c))+4))
	if C == 0 {
		goto m
	}
	o = C
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if E != 0 {
		o = E
		goto n
	}
	s = o
o:
	if s != e {
		L = N
		c = s
		goto l
	}
	g = A
	goto a
f:
	k = f
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != R {
		k = l
		goto p
	}
	n = l
	goto h
j:
	F = d(0)
	goto k
b:
	return 0
m:
	q = c
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != W {
		q = r
		goto q
	}
	s = r
	goto o
}
func Fn20214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, q, E, F, G, H, K, L, d, f, N, r, s, t i
	var h, w, k, l, n, O, P, c, e, Q, R, S, T, U, x, V i
	var y, W, z, X, o, Y, A, Z, aa, g, ab i
	var ac j
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 732, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, q, b+20)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = H
	K = *I(p.Add(a, v(u(b))+24))
	L = *I(p.Add(a, v(u(b))+20))
	d = L
e:
	if d != K {
		goto f
	}
	f = *I(p.Add(a, v(u(b))+20))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+24)) = f
	N = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, f, N-f)
	a = m.M
g:
	m.G0 = b + 32
	return
a:
	aa = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn9018(m, g, ab-g)
	a = m.M
h:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	return
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = t
	w = r
	k = s
	l = 0
i:
	n = 24
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	P = base.I32_div_s(O-k, n)
	c = k + h*n + n
	e = h + 1
j:
	if u(P) <= u(e) {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s+t*24)), 0, 4)))
	if u(Q) <= u(R) {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	T = *I(p.Add(a, u(d)))
	if S != T {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if U != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if V != 42 {
		goto k
	}
	o = 1
d:
	if o != 0 {
		goto l
	}
c:
	c = c + 24
	e = e + 1
	goto j
m:
	d = d + 12
	goto e
b:
	goto m
l:
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = l
	*I(p.Add(a, v(u(b))+8)) = e
	Fn20209(m, l1, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+160))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	h = e
	w = A
	k = Z
	l = l + 1
	goto i
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = *I(p.Add(a, v(u(c))+12))
	if y != W-z {
		o = 0
		goto d
	}
	X = Fn9463(m, x, z, y)
	a = m.M
	o = base.B2i32(X == 0)
	goto d
}
func Fn20218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, q, E, F, G, H, K, L, d, f, N, r, s, t i
	var h, w, k, l, n, O, P, c, e, Q, R, S, T, U, x, V i
	var y, W, z, X, o, Y, A, Z, aa, g, ab i
	var ac j
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 732, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, q, b+20)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = H
	K = *I(p.Add(a, v(u(b))+24))
	L = *I(p.Add(a, v(u(b))+20))
	d = L
e:
	if d != K {
		goto f
	}
	f = *I(p.Add(a, v(u(b))+20))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+24)) = f
	N = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, f, N-f)
	a = m.M
g:
	m.G0 = b + 32
	return
a:
	aa = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn9018(m, g, ab-g)
	a = m.M
h:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	return
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = t
	w = r
	k = s
	l = 0
i:
	n = 24
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	P = base.I32_div_s(O-k, n)
	c = k + h*n + n
	e = h + 1
j:
	if u(P) <= u(e) {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s+t*24)), 0, 4)))
	if u(Q) <= u(R) {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	T = *I(p.Add(a, u(d)))
	if S != T {
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if U != 1 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if V != 42 {
		goto k
	}
	o = 1
d:
	if o != 0 {
		goto l
	}
c:
	c = c + 24
	e = e + 1
	goto j
m:
	d = d + 12
	goto e
b:
	goto m
l:
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = l
	*I(p.Add(a, v(u(b))+8)) = e
	Fn20209(m, l1, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+160))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	h = e
	w = A
	k = Z
	l = l + 1
	goto i
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	z = *I(p.Add(a, v(u(c))+12))
	if y != W-z {
		o = 0
		goto d
	}
	X = Fn9463(m, x, z, y)
	a = m.M
	o = base.B2i32(X == 0)
	goto d
}
func Fn20857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, d, e, C, b, D, n, o, E, F, G, H, J, K, L i
	var N, O, P, Q, q, R, S, T, U, V, W, X, f, g, r, Y i
	var Z, h, k, s, aa, l, ab, t, w, x, y, z, ac, A, ad i
	var ae j
	_ = W
	c = 0
	B = m.G0
	d = B - 64
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4))) = l0 + 240
	*I(p.Add(a, v(u(e))+4)) = 3
	C = *I(p.Add(a, v(u(e))+76))
	b = Fn20689(m, d+4, l1, C, c, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = n
	o = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = o + 528
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	*I(p.Add(a, v(u(b))+48)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	K = Fn20855(m, b, F, G, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		f = c
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+220))
	O = Fn20765(m, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		f = c
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1048, 4))) = n
	q = *I(p.Add(a, v(u(l0))+220))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, q, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	f = T
c:
	g = *I(p.Add(a, v(u(b))+20))
	r = *I(p.Add(a, v(u(b))+24))
	if g == r {
		goto d
	}
	Y = *I(p.Add(a, v(u(b))+16))
	Z = *I(p.Add(a, v(u(b))+36))
	h = g
	k = g * 40
e:
	s = base.I32_div_u_s(h, i(25))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y+Z<<2+s<<2)), 0, 4)))
	l = aa + (k - s*1000)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4)))
	t = 1
	w = i(u(ab) >> (uint(t) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = w
	x = h + t
	if r != x {
		h = x
		k = k + 40
		goto e
	}
d:
	y = *I(p.Add(a, u(b)))
	z = 0
	*I(p.Add(a, u(b))) = z
	ac = *I(p.Add(a, v(u(b))+28))
	A = i(u(ac) >> 1)
	*I(p.Add(a, v(u(b))+24)) = A
	*I(p.Add(a, v(u(b))+20)) = A
	if y == z {
		goto f
	}
	Fn20692(m, b, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	m.G0 = d + 64
	return f
a:
	return 0
b:
	V = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	W = Fn20728(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
}
func Fn22562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, k, l, n, d, f, o, b, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, e, G, H, J, K, L, N, g, O, P, Q i
	var R, S, h, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, j i
	_, _, _, _, _, _, _ = r, C, E, V, X, ab, ad
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if k == 0 {
		goto e
	}
	l = i(*B(p.Add(a, v(u(c))+3)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	d = c
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if f != n {
		d = f
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = d
i:
	if l0 != 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(q) < 501 {
		goto f
	}
	r = Fn28764(m, l1, 1378229, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
e:
	return
f:
	t = *I(p.Add(a, u(l3)))
	switch t {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if e == 0 {
		goto c
	}
	if l5 != 0 {
		g = e
		goto m
	}
	G = i(*B(p.Add(a, v(u(b))+3)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 3, 1))))
	if G+1 != J {
		goto c
	}
	K = Fn22563(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(b))+40))
	g = N
m:
	Fn22562(m, l0, l1, l2, g, l4, l5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l2))+4)) = o
	j = *I(p.Add(a, v(u(b))+28))
	if j != 0 {
		b = j
		goto i
	}
	goto e
a:
	return
j:
	E = Fn28764(m, l2, 936251, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	C = Fn28764(m, l2, 756424, 9)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	y = i(*B(p.Add(a, v(u(b))+1)))
	z = i(*B(p.Add(a, u(b))))
	Fn22561(m, l2, l4+l*24, w, x, y|z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	if l0 == 0 {
		goto n
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if P != 1 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, v(u(l2))+4))
	h = 1
	Fn20661(m, Q, 0, R, S, h, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if U != 0 {
		goto o
	}
	V = Fn28764(m, l1, 1476967, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, v(u(l2))+4))
	ab = Fn28764(m, l1, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn28764(m, l1, 1475708, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
o:
	X = Fn28764(m, l1, 1476797, 5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn23114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, f, o, l, q, C, D, r, E, s, F, G, t, w, g, K i
	var L, N, O, c, P, Q, d, R, S, T, n, V, x, y, W, e i
	var z j
	A = m.G0
	f = A - 416
	m.G0 = f
	if l1 == 1 {
		goto f
	}
	o = 6344
g:
	l = l0 + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if q == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	r = Fn23186(m, q, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = r
	s = 0
	if l3 != 0 {
		e = s
		goto a
	}
	if r == 0 {
		goto e
	}
	Fn23188(m, l, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, u(l4)))
	if G != 0 {
		e = s
		goto a
	}
e:
	w = 0
	g = Fn23099(m, l0, l1, l2, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	switch g {
	case 0:
		goto i
	default:
	case 2:
		e = w
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if O != 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if P != 3 {
		goto j
	}
	if g != 7 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4)))
	if 4294967293 <= u(Q+-6003) {
		goto c
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = z
	d = 0
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*H(p.Add(a, v(u(c))+68)) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+72)) = d
	*I(p.Add(a, v(u(c))+600)) = d
	*I(p.Add(a, v(u(c))+588)) = d
	*B(p.Add(a, v(u(l0))+v(k[11]))) = b(d)
	R = *I(p.Add(a, v(u(l0))+v(k[12])))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 72, 4)))
	if S != 3 {
		goto d
	}
	e = 7
a:
	m.G0 = f + 416
	return e
h:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
	if l3 != 0 {
		e = t
		goto a
	}
	goto e
f:
	o = 6348
	goto g
b:
	return 0
i:
	L = *I(p.Add(a, u(l4)))
	Fn23181(m, l, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = w
	goto a
c:
	e = g
	goto a
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if n == 0 {
		goto k
	}
	V = *I(p.Add(a, v(u(l2))+16))
	base.MemoryCopy(m, f+16, V, n)
k:
	x = f + 16
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+n)), 0, 1))) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = x
	Fn52178(m, 3512, y, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
j:
	if g != 7 {
		goto d
	}
	T = 0
	*B(p.Add(a, v(u(l0))+v(k[11]))) = b(T)
	goto d
}
func Fn23153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, E, F, G, H, e, K, f, L, N, g, O, P, h, k i
	var Q, R, c, T, U, V, W, X, l, Y, Z, n, o, q, aa, ab i
	var ac, ad, r, ae, af, s, ag, ah, t, w, ai, aj, d, ak, al, am i
	var an, ao, x, ap, aq, y, z, A i
	var ar, as j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 88, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(E)
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	e = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(e+-2) < 3 {
		goto b
	}
	f = 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = f
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 104, 4)))
	g = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if h < 0 {
		goto d
	}
	k = h
e:
	if k == 0 {
		goto f
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 104, 4)))
	c = m.T0[R].(func(*base.Module, i) i)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 104, 4)))
	l = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if U < 0 {
		goto g
	}
	o = c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = o
	if n < 0 {
		goto i
	}
	q = n
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = q
k:
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 112, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 2 {
		goto l
	}
	r = 2
m:
	*I(p.Add(a, v(u(l1))+8)) = r
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 180, 4)))
	s = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if t < 0 {
		goto n
	}
	w = t
o:
	if w == 0 {
		goto p
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 180, 4)))
	d = m.T0[aj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	am = *I(p.Add(a, u(d)))
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 180, 4)))
	x = m.T0[ao].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if al < 0 {
		goto q
	}
	z = d
r:
	*I(p.Add(a, u(l1))) = z
	if y < 0 {
		goto s
	}
	A = y
t:
	*I(p.Add(a, v(u(l1))+4)) = A
	return
a:
	return
b:
	f = e
	goto c
f:
	ar = *J(p.Add(a, base.MemoryEA(m, 0, 10274656, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8))) = ar
	goto k
d:
	k = P
	goto e
g:
	o = V
	goto h
i:
	q = Z
	goto j
l:
	r = 1
	goto m
p:
	as = *J(p.Add(a, base.MemoryEA(m, 0, 10274656, 8)))
	*J(p.Add(a, u(l1))) = as
	return
n:
	w = ah
	goto o
q:
	z = am
	goto r
s:
	A = aq
	goto t
}
func Fn23239(m *base.Module, l0 int32) {
	a := m.M
	var g, t, b, w, x, y, o, z, A, d, C, h, D, E, F, c i
	var G, H, J, K, j, k, l, n, L, q, e, N, O, P, r, Q i
	var R, S, s, T, f i
	g = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = b + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1352, 4)))
	if w == g {
		o = g
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+1348))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	o = y
d:
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	if u(C-h) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(d))+4)) = h + 8
	c = h
f:
	if c != 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(b))+12))
	j = G
h:
	if j == 0 {
		goto i
	}
	k = j
j:
	l = *I(p.Add(a, v(u(b))+4))
	if l == 14814388 {
		f = k
		goto a
	}
	n = k + -1
	*I(p.Add(a, v(u(b))+12)) = n
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = L
	if n != 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = b + 4
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if q == 0 {
		f = n
		goto a
	}
	e = q
l:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	r = m.T0[P].(func(*base.Module, i, i, i) i)(m, e, l0, b+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+1352))
	if u(R) <= u(r) {
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+1348))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S+r<<2)), 0, 4)))
	if s != 0 {
		e = s
		goto l
	}
b:
	T = *I(p.Add(a, v(u(b))+12))
	f = T
a:
	if f != 0 {
		k = f
		goto j
	}
i:
	m.G0 = b + 16
	return
e:
	D = Fn52150(m, d, 8)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = D
		goto f
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
	H = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(c))) = H
	J = *I(p.Add(a, v(u(b))+8))
	if J != b+4 {
		goto m
	}
	*I(p.Add(a, v(u(b))+8)) = c
m:
	*I(p.Add(a, v(u(b))+4)) = c
	K = *I(p.Add(a, v(u(b))+12))
	j = K + 1
	goto h
}
func Fn23305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, ad, c, k, ae, x, af, ag, y, z, A, C, ah, D, l, E i
	var ai, F, G, aj, ak, al, J, am, K, an, ao, ap, aq, n, L, N i
	var ar, as, at, O, au, av, aw, P, Q, ax, o, ay, q, az, f, R i
	var d, S, aA, r, T, s, aB, aC, aD, aE, aF, U, V, W, X, aG i
	var aH, aI i
	var t, e, Y, Z, aa, w, ab, ac j
	_ = an
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	ad = *I(p.Add(a, v(u(l0))+32))
	c = ad
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if u(g) < u(k) {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(g) < u(ae+k) {
		goto c
	}
b:
	x = *I(p.Add(a, v(u(c))+12))
	if x != 0 {
		c = x
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+108))
	A = af + 16
d:
	D = 1
	l = 0
	E = A
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	F = *I(p.Add(a, v(u(l2))+4))
	G = F + E
	if u(G) <= u(ai) {
		J = F
		goto f
	}
	aj = Fn28751(m, l2, G, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto g
	}
	if aj != 0 {
		goto h
	}
	al = *I(p.Add(a, v(u(l2))+4))
	J = al
f:
	am = *I(p.Add(a, u(l2)))
	K = am + J
	an = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 1519771, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = ao
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 1519774, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+3)), 0, 4))) = ap
	aq = *I(p.Add(a, v(u(l2))+4))
	n = aq + 6
	*I(p.Add(a, v(u(l2))+4)) = n
	if D != 0 {
		Q = n
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	N = L + 1
	if N == 0 {
		goto j
	}
	ar = *I(p.Add(a, u(l2)))
	as = *I(p.Add(a, u(l)))
	base.MemoryCopy(m, ar+n, as, N)
j:
	at = *I(p.Add(a, v(u(l2))+4))
	O = at + L
	*I(p.Add(a, v(u(l2))+4)) = O
	au = *I(p.Add(a, u(l2)))
	av = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(au+O)), 0, 1))) = b(av)
	aw = *I(p.Add(a, v(u(l2))+4))
	P = aw + 1
	*I(p.Add(a, v(u(l2))+4)) = P
	Q = P
i:
	t = j(*I(p.Add(a, v(u(l0))+116)))
	ax = *I(p.Add(a, u(l2)))
	o = ax + Q
	ay = m.G0
	q = ay - 16
	m.G0 = q
	if -1 < t {
		e = t
		f = o
		goto k
	}
	az = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(az)
	e = 0 - t
	f = o + 1
k:
	R = Fn65655(m, q+15, e)
	a = m.M
	d = f + R
	if R&1 != 0 {
		goto l
	}
	r = d
	aa = e
m:
	if u(r) <= u(f) {
		goto n
	}
	T = r
	w = aa
o:
	s = T + -2
	ab = 100
	ac = base.I64_div_u_s(w, ab)
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(w-ac*ab)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(aB)
	if u(f) < u(s) {
		T = s
		w = ac
		goto o
	}
n:
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aC)
	m.G0 = q + 16
	aD = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - aD
	aE = 58
	*B(p.Add(a, u(d))) = b(aE)
	aF = *I(p.Add(a, v(u(l2))+4))
	U = 1
	V = aF + U
	*I(p.Add(a, v(u(l2))+4)) = V
	W = *I(p.Add(a, v(u(l0))+108))
	X = W + U
	if X == 0 {
		goto p
	}
	aG = *I(p.Add(a, u(l2)))
	aH = *I(p.Add(a, v(u(l0))+104))
	base.MemoryCopy(m, aG+V, aH, X)
p:
	aI = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = aI + W
h:
	return
q:
	C = z + (g-k)<<3
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = 0
	l = C
	E = ah + y
	goto e
c:
	ag = *I(p.Add(a, v(u(l0))+108))
	y = ag + 16
	z = *I(p.Add(a, v(u(c))+84))
	if z != 0 {
		goto q
	}
	A = y
	goto d
g:
	return
l:
	S = d + -1
	Y = 10
	Z = base.I64_div_u_s(e, Y)
	aA = base.I32_wrap_i64(e-Z*Y) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(aA)
	r = S
	aa = Z
	goto m
}
func Fn23446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, q, L, k, r, l, s, g, N, c, b, n, f, O, P, Q i
	var R, T, U, V, t, w, x, y, W, X, z, A, C, D, Y, Z i
	var E, F, G, H, J, d, e, aa, o, ab, j, K i
	h = l0
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
	if q == 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(h))+100))
	k = 0
	r = k
	l = k
	s = k
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L+l<<2)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	c = r
	b = s
	n = N
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if f == 0 {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch O {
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
	default:
		d = c
		e = b
	}
a:
	aa = *I(p.Add(a, u(n)))
	c = d
	b = e
	n = aa
	goto h
d:
	return K
o:
	K = 0
	goto d
c:
	o = h
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 140, 4)))
	j = *I(p.Add(a, v(u(o))+12))
	if ab != 1 {
		goto q
	}
	if j != 0 {
		o = j
		goto p
	}
e:
	goto o
b:
	d = g
	e = f
	goto a
i:
	J = l + 1
	if J != q {
		r = c
		l = J
		s = b
		goto g
	}
	if c != 0 {
		K = c
		goto d
	}
	goto c
n:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if Y != 48 {
		E = 1
		goto r
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	E = base.B2i32(50 < Z)
r:
	F = base.B2i32(l3 == 2) & E & base.B2i32(b == 0)
	if F != 0 {
		goto s
	}
	G = c
t:
	if F != 0 {
		goto u
	}
	H = b
v:
	d = G
	e = H
	goto a
m:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if W != 48 {
		z = 0
		goto w
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	z = base.B2i32(X == 50)
w:
	A = z & base.B2i32(b == 0)
	if A != 0 {
		goto x
	}
	C = c
y:
	if A != 0 {
		goto z
	}
	D = b
A:
	d = C
	e = D
	goto a
l:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if U != 48 {
		t = 0
		goto B
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	t = base.B2i32(V == 49)
B:
	w = (base.B2i32(l3 == 1) | t) & base.B2i32(b == 0)
	if w != 0 {
		goto C
	}
	x = c
D:
	if w != 0 {
		goto E
	}
	y = b
F:
	d = x
	e = y
	goto a
k:
	R = Fn9471(m, l1, f+4)
	a = m.M
	if R != 0 {
		d = c
		e = b
		goto a
	}
	if b == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 2 <= T {
		goto b
	}
	d = c
	e = b
	goto a
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if l2 != P {
		d = c
		e = b
		goto a
	}
	if b == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if Q < 1 {
		d = c
		e = b
		goto a
	}
	goto b
C:
	x = g
	goto D
E:
	y = f
	goto F
x:
	C = g
	goto y
z:
	D = f
	goto A
s:
	G = g
	goto t
u:
	H = f
	goto v
q:
	if j != 0 {
		h = j
		goto f
	}
	goto e
	goto e
}
func Fn25287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b6, b7, b8, b9, ca, d, cb, cc, cd, ce, cf, cg, ch, ci, cj i
	var ad, ae, ck, z, af, cl, ag, ah, ai, cm, A, aj, cn, ak, al, am i
	var co, C, an, cp, ao, n, ap, cq, cr, e, cs, ct, cu, cv, cw, cx i
	var cy, cz, cA, aq, ar, cB, D, as, cC, at, au, av, cD, E, aw, cE i
	var ax, ay, az, cF, F, aA, cG, aB, o, aC, cH, cI, f, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, aD, aE, cS, G, aF, cT, aG, aH, aI, cU i
	var H, aJ, cV, aK, aL, aM, cW, J, aN, cX, aO, q, aP, cY, cZ, g i
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, aQ, aR, c9, K, aS, da, aT i
	var aU, aV, db, L, aW, dc, aX, aY, aZ, dd, N, a0, de, a1, r, a2 i
	var df, dg, h, dh, di, dj, dk, dl, dm, dn, do, dp, a3, a4, dq, O i
	var a5, dr, a6, a7, a8, ds, P, a9, dt, ba, bb, bc, du, Q, bd, dv i
	var be, s, bf, dw, bg, bh, dx, R, bi, dy, j, dz, dA, dB, dC, dD i
	var dE, dF, dG, dH, bj, bk, dI, S, bl, dJ, bm, bn, bo, dK, T, bp i
	var dL, bq, br, bs, dM, U, bt, dN, bu, t, bv, dO, bw, bx, by, dP i
	var V, bz, dQ, k, dR, dS, dT, dU, dV, dW, dX, dY, dZ, bA, bB, d0 i
	var W, bC, d1, bD, bE, bF, d2, X, bG, d3, bH, bI, bJ, d4, Y, bK i
	var d5, bL, w, bM, d6, bN, bO, bP, d7, Z, bQ, d8, l, d9, ea, eb i
	var ec, ed, ee, ef, eg, eh, bR, bS, ei, aa, bT, ej, bU, bV, bW, ek i
	var ab, bX, el, bY, bZ, b0, em, ac, b1, en, b2, x, b3, eo, b4, y i
	var b5, ep i
	c = l0
K:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch b6 + -13 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	case 15:
		goto R
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		y = 96
		goto s
	case 17:
		goto S
	case 19:
		goto T
	case 22:
		goto U
	case 29:
		goto j
	}
i:
	return
B:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	c = ep
	goto K
s:
	b5 = c + y
	goto B
j:
	y = 100
	goto s
N:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	if bP == 0 {
		goto i
	}
	d7 = *I(p.Add(a, v(u(bO))+4))
	Z = d7
	bQ = bP << 2
V:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	l = d8
W:
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	switch d9 + -13 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	case 12:
		goto aa
	case 13:
		goto ab
	case 14:
		goto ac
	case 15:
		goto ad
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		x = 96
		goto t
	case 17:
		goto ae
	case 19:
		goto af
	case 22:
		goto ag
	case 29:
		goto k
	}
a:
	b4 = bQ + -4
	if b4 != 0 {
		Z = Z + 4
		bQ = b4
		goto V
	}
	goto i
M:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	if by == 0 {
		goto i
	}
	dP = *I(p.Add(a, v(u(bx))+4))
	V = dP
	bz = by << 2
ah:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	k = dQ
ai:
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	switch dR + -13 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	case 12:
		goto am
	case 13:
		goto an
	case 14:
		goto ao
	case 15:
		goto ap
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		w = 96
		goto u
	case 17:
		goto aq
	case 19:
		goto ar
	case 22:
		goto as
	case 29:
		goto l
	}
b:
	bN = bz + -4
	if bN != 0 {
		V = V + 4
		bz = bN
		goto ah
	}
	goto i
L:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	if bh == 0 {
		goto i
	}
	dx = *I(p.Add(a, v(u(bg))+4))
	R = dx
	bi = bh << 2
at:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	j = dy
au:
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	switch dz + -13 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	case 12:
		goto ay
	case 13:
		goto az
	case 14:
		goto aA
	case 15:
		goto aB
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		t = 96
		goto v
	case 17:
		goto aC
	case 19:
		goto aD
	case 22:
		goto aE
	case 29:
		goto m
	}
c:
	bw = bi + -4
	if bw != 0 {
		R = R + 4
		bi = bw
		goto at
	}
	goto i
U:
	b5 = c + 96
	goto B
T:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	h = dg
aF:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	switch dh + -13 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto aM
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		s = 96
		goto w
	case 17:
		goto aN
	case 19:
		goto aO
	case 22:
		goto aP
	case 29:
		goto n
	}
d:
	y = 108
	goto s
R:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	g = cZ
aQ:
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	switch c0 + -13 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
	case 12:
		goto aU
	case 13:
		goto aV
	case 14:
		goto aW
	case 15:
		goto aX
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		r = 96
		goto x
	case 17:
		goto aY
	case 19:
		goto aZ
	case 22:
		goto a0
	case 29:
		goto o
	}
e:
	goto j
Q:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	f = cI
a1:
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	switch cJ + -13 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	case 12:
		goto a5
	case 13:
		goto a6
	case 14:
		goto a7
	case 15:
		goto a8
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		q = 96
		goto y
	case 17:
		goto a9
	case 19:
		goto ba
	case 22:
		goto bb
	case 29:
		goto p
	}
f:
	goto j
P:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	e = cr
bc:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch cs + -13 {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	default:
	case 12:
		goto bg
	case 13:
		goto bh
	case 14:
		goto bi
	case 15:
		goto bj
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		o = 96
		goto z
	case 17:
		goto bk
	case 19:
		goto bl
	case 22:
		goto bm
	case 29:
		goto q
	}
g:
	goto j
O:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	d = ca
bn:
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch cb + -13 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	case 12:
		goto br
	case 13:
		goto bs
	case 14:
		goto bt
	case 15:
		goto bu
	case 16, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		n = 96
		goto A
	case 17:
		goto bv
	case 19:
		goto bw
	case 22:
		goto bx
	case 29:
		goto r
	}
h:
	goto j
S:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b7 != b8 {
		y = 96
		goto s
	}
	b9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 130, 1))) = b(b9)
	return
C:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	d = cq
	goto bn
A:
	ap = d + n
	goto C
r:
	n = 100
	goto A
bq:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if am == 0 {
		goto h
	}
	co = *I(p.Add(a, v(u(al))+4))
	C = co
	an = am << 2
by:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn25287(m, cp, l1)
	a = m.M
	ao = an + -4
	if ao != 0 {
		C = C + 4
		an = ao
		goto by
	}
	goto h
bp:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if ai == 0 {
		goto h
	}
	cm = *I(p.Add(a, v(u(ah))+4))
	A = cm
	aj = ai << 2
bz:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn25287(m, cn, l1)
	a = m.M
	ak = aj + -4
	if ak != 0 {
		A = A + 4
		aj = ak
		goto bz
	}
	goto h
bo:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	if ae == 0 {
		goto h
	}
	ck = *I(p.Add(a, v(u(ad))+4))
	z = ck
	af = ae << 2
bA:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn25287(m, cl, l1)
	a = m.M
	ag = af + -4
	if ag != 0 {
		z = z + 4
		af = ag
		goto bA
	}
	goto h
bx:
	ap = d + 96
	goto C
bw:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25287(m, cj, l1)
	a = m.M
	n = 108
	goto A
bu:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25287(m, ci, l1)
	a = m.M
	goto r
bt:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25287(m, ch, l1)
	a = m.M
	goto r
bs:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25287(m, cg, l1)
	a = m.M
	goto r
br:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25287(m, cf, l1)
	a = m.M
	goto r
bv:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cc != cd {
		n = 96
		goto A
	}
	ce = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 130, 1))) = b(ce)
	goto h
D:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	e = cH
	goto bc
z:
	aC = e + o
	goto D
q:
	o = 100
	goto z
bf:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	if az == 0 {
		goto g
	}
	cF = *I(p.Add(a, v(u(ay))+4))
	F = cF
	aA = az << 2
bB:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn25287(m, cG, l1)
	a = m.M
	aB = aA + -4
	if aB != 0 {
		F = F + 4
		aA = aB
		goto bB
	}
	goto g
be:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if av == 0 {
		goto g
	}
	cD = *I(p.Add(a, v(u(au))+4))
	E = cD
	aw = av << 2
bC:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn25287(m, cE, l1)
	a = m.M
	ax = aw + -4
	if ax != 0 {
		E = E + 4
		aw = ax
		goto bC
	}
	goto g
bd:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	if ar == 0 {
		goto g
	}
	cB = *I(p.Add(a, v(u(aq))+4))
	D = cB
	as = ar << 2
bD:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn25287(m, cC, l1)
	a = m.M
	at = as + -4
	if at != 0 {
		D = D + 4
		as = at
		goto bD
	}
	goto g
bm:
	aC = e + 96
	goto D
bl:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, cA, l1)
	a = m.M
	o = 108
	goto z
bj:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, cz, l1)
	a = m.M
	goto q
bi:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, cy, l1)
	a = m.M
	goto q
bh:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, cx, l1)
	a = m.M
	goto q
bg:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25287(m, cw, l1)
	a = m.M
	goto q
bk:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ct != cu {
		o = 96
		goto z
	}
	cv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 130, 1))) = b(cv)
	goto g
E:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	f = cY
	goto a1
y:
	aP = f + q
	goto E
p:
	q = 100
	goto y
a4:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if aM == 0 {
		goto f
	}
	cW = *I(p.Add(a, v(u(aL))+4))
	J = cW
	aN = aM << 2
bE:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn25287(m, cX, l1)
	a = m.M
	aO = aN + -4
	if aO != 0 {
		J = J + 4
		aN = aO
		goto bE
	}
	goto f
a3:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	if aI == 0 {
		goto f
	}
	cU = *I(p.Add(a, v(u(aH))+4))
	H = cU
	aJ = aI << 2
bF:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn25287(m, cV, l1)
	a = m.M
	aK = aJ + -4
	if aK != 0 {
		H = H + 4
		aJ = aK
		goto bF
	}
	goto f
a2:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	if aE == 0 {
		goto f
	}
	cS = *I(p.Add(a, v(u(aD))+4))
	G = cS
	aF = aE << 2
bG:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn25287(m, cT, l1)
	a = m.M
	aG = aF + -4
	if aG != 0 {
		G = G + 4
		aF = aG
		goto bG
	}
	goto f
bb:
	aP = f + 96
	goto E
ba:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25287(m, cR, l1)
	a = m.M
	q = 108
	goto y
a8:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25287(m, cQ, l1)
	a = m.M
	goto p
a7:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25287(m, cP, l1)
	a = m.M
	goto p
a6:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25287(m, cO, l1)
	a = m.M
	goto p
a5:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25287(m, cN, l1)
	a = m.M
	goto p
a9:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cK != cL {
		q = 96
		goto y
	}
	cM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 130, 1))) = b(cM)
	goto f
F:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	g = df
	goto aQ
x:
	a2 = g + r
	goto F
o:
	r = 100
	goto x
aT:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	if aZ == 0 {
		goto e
	}
	dd = *I(p.Add(a, v(u(aY))+4))
	N = dd
	a0 = aZ << 2
bH:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Fn25287(m, de, l1)
	a = m.M
	a1 = a0 + -4
	if a1 != 0 {
		N = N + 4
		a0 = a1
		goto bH
	}
	goto e
aS:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	if aV == 0 {
		goto e
	}
	db = *I(p.Add(a, v(u(aU))+4))
	L = db
	aW = aV << 2
bI:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn25287(m, dc, l1)
	a = m.M
	aX = aW + -4
	if aX != 0 {
		L = L + 4
		aW = aX
		goto bI
	}
	goto e
aR:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	if aR == 0 {
		goto e
	}
	c9 = *I(p.Add(a, v(u(aQ))+4))
	K = c9
	aS = aR << 2
bJ:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn25287(m, da, l1)
	a = m.M
	aT = aS + -4
	if aT != 0 {
		K = K + 4
		aS = aT
		goto bJ
	}
	goto e
a0:
	a2 = g + 96
	goto F
aZ:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25287(m, c8, l1)
	a = m.M
	r = 108
	goto x
aX:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25287(m, c7, l1)
	a = m.M
	goto o
aW:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25287(m, c6, l1)
	a = m.M
	goto o
aV:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25287(m, c5, l1)
	a = m.M
	goto o
aU:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25287(m, c4, l1)
	a = m.M
	goto o
aY:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c1 != c2 {
		r = 96
		goto x
	}
	c3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 130, 1))) = b(c3)
	goto e
G:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	h = dw
	goto aF
w:
	bf = h + s
	goto G
n:
	s = 100
	goto w
aI:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	if bc == 0 {
		goto d
	}
	du = *I(p.Add(a, v(u(bb))+4))
	Q = du
	bd = bc << 2
bK:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn25287(m, dv, l1)
	a = m.M
	be = bd + -4
	if be != 0 {
		Q = Q + 4
		bd = be
		goto bK
	}
	goto d
aH:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4)))
	if a8 == 0 {
		goto d
	}
	ds = *I(p.Add(a, v(u(a7))+4))
	P = ds
	a9 = a8 << 2
bL:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn25287(m, dt, l1)
	a = m.M
	ba = a9 + -4
	if ba != 0 {
		P = P + 4
		a9 = ba
		goto bL
	}
	goto d
aG:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	if a4 == 0 {
		goto d
	}
	dq = *I(p.Add(a, v(u(a3))+4))
	O = dq
	a5 = a4 << 2
bM:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn25287(m, dr, l1)
	a = m.M
	a6 = a5 + -4
	if a6 != 0 {
		O = O + 4
		a5 = a6
		goto bM
	}
	goto d
aP:
	bf = h + 96
	goto G
aO:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25287(m, dp, l1)
	a = m.M
	s = 108
	goto w
aM:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25287(m, do, l1)
	a = m.M
	goto n
aL:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25287(m, dn, l1)
	a = m.M
	goto n
aK:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25287(m, dm, l1)
	a = m.M
	goto n
aJ:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25287(m, dl, l1)
	a = m.M
	goto n
aN:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if di != dj {
		s = 96
		goto w
	}
	dk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 130, 1))) = b(dk)
	goto d
H:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	j = dO
	goto au
v:
	bv = j + t
	goto H
m:
	t = 100
	goto v
ax:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	if bs == 0 {
		goto c
	}
	dM = *I(p.Add(a, v(u(br))+4))
	U = dM
	bt = bs << 2
bN:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn25287(m, dN, l1)
	a = m.M
	bu = bt + -4
	if bu != 0 {
		U = U + 4
		bt = bu
		goto bN
	}
	goto c
aw:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	if bo == 0 {
		goto c
	}
	dK = *I(p.Add(a, v(u(bn))+4))
	T = dK
	bp = bo << 2
bO:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn25287(m, dL, l1)
	a = m.M
	bq = bp + -4
	if bq != 0 {
		T = T + 4
		bp = bq
		goto bO
	}
	goto c
av:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 4)))
	if bk == 0 {
		goto c
	}
	dI = *I(p.Add(a, v(u(bj))+4))
	S = dI
	bl = bk << 2
bP:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Fn25287(m, dJ, l1)
	a = m.M
	bm = bl + -4
	if bm != 0 {
		S = S + 4
		bl = bm
		goto bP
	}
	goto c
aE:
	bv = j + 96
	goto H
aD:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25287(m, dH, l1)
	a = m.M
	t = 108
	goto v
aB:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25287(m, dG, l1)
	a = m.M
	goto m
aA:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25287(m, dF, l1)
	a = m.M
	goto m
az:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25287(m, dE, l1)
	a = m.M
	goto m
ay:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25287(m, dD, l1)
	a = m.M
	goto m
aC:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if dA != dB {
		t = 96
		goto v
	}
	dC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 130, 1))) = b(dC)
	goto c
I:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	k = d6
	goto ai
u:
	bM = k + w
	goto I
l:
	w = 100
	goto u
al:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	if bJ == 0 {
		goto b
	}
	d4 = *I(p.Add(a, v(u(bI))+4))
	Y = d4
	bK = bJ << 2
bQ:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn25287(m, d5, l1)
	a = m.M
	bL = bK + -4
	if bL != 0 {
		Y = Y + 4
		bK = bL
		goto bQ
	}
	goto b
ak:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 8, 4)))
	if bF == 0 {
		goto b
	}
	d2 = *I(p.Add(a, v(u(bE))+4))
	X = d2
	bG = bF << 2
bR:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Fn25287(m, d3, l1)
	a = m.M
	bH = bG + -4
	if bH != 0 {
		X = X + 4
		bG = bH
		goto bR
	}
	goto b
aj:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	if bB == 0 {
		goto b
	}
	d0 = *I(p.Add(a, v(u(bA))+4))
	W = d0
	bC = bB << 2
bS:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn25287(m, d1, l1)
	a = m.M
	bD = bC + -4
	if bD != 0 {
		W = W + 4
		bC = bD
		goto bS
	}
	goto b
as:
	bM = k + 96
	goto I
ar:
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25287(m, dZ, l1)
	a = m.M
	w = 108
	goto u
ap:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25287(m, dY, l1)
	a = m.M
	goto l
ao:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25287(m, dX, l1)
	a = m.M
	goto l
an:
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25287(m, dW, l1)
	a = m.M
	goto l
am:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25287(m, dV, l1)
	a = m.M
	goto l
aq:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if dS != dT {
		w = 96
		goto u
	}
	dU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 130, 1))) = b(dU)
	goto b
J:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	l = eo
	goto W
t:
	b3 = l + x
	goto J
k:
	x = 100
	goto t
Z:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 8, 4)))
	if b0 == 0 {
		goto a
	}
	em = *I(p.Add(a, v(u(bZ))+4))
	ac = em
	b1 = b0 << 2
bT:
	en = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	Fn25287(m, en, l1)
	a = m.M
	b2 = b1 + -4
	if b2 != 0 {
		ac = ac + 4
		b1 = b2
		goto bT
	}
	goto a
Y:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	if bW == 0 {
		goto a
	}
	ek = *I(p.Add(a, v(u(bV))+4))
	ab = ek
	bX = bW << 2
bU:
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	Fn25287(m, el, l1)
	a = m.M
	bY = bX + -4
	if bY != 0 {
		ab = ab + 4
		bX = bY
		goto bU
	}
	goto a
X:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 4)))
	if bS == 0 {
		goto a
	}
	ei = *I(p.Add(a, v(u(bR))+4))
	aa = ei
	bT = bS << 2
bV:
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn25287(m, ej, l1)
	a = m.M
	bU = bT + -4
	if bU != 0 {
		aa = aa + 4
		bT = bU
		goto bV
	}
	goto a
ag:
	b3 = l + 96
	goto J
af:
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25287(m, eh, l1)
	a = m.M
	x = 108
	goto t
ad:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25287(m, eg, l1)
	a = m.M
	goto k
ac:
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25287(m, ef, l1)
	a = m.M
	goto k
ab:
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25287(m, ee, l1)
	a = m.M
	goto k
aa:
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25287(m, ed, l1)
	a = m.M
	goto k
ae:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ea != eb {
		x = 96
		goto t
	}
	ec = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 130, 1))) = b(ec)
	goto a
}
func Fn25562(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, D, E, F, G, H, J, K, L, N, f, g, h, O, P i
	var Q, R, j, S, k, l, T, U, n, V, c, W, X, o, q, Y i
	var Z, r, d, aa, ab, s, t, ac, ad, w, x, e, ae, af, y, z i
	var ag, ah, A, ai, B i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	b = Fn13247(m, C, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	J = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L + -1
	if u(f) < 3 {
		goto e
	}
	return 8
b:
	return B
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10758092, 4)))
	B = ai
	goto b
d:
	g = *I(p.Add(a, v(u(l0))+524))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	O = *I(p.Add(a, v(u(g))+8))
	if O != 0 {
		goto c
	}
	if h != l0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if P == 0 {
		goto f
	}
	return 1
a:
	return 0
c:
	if h != l0 {
		goto g
	}
	S = *I(p.Add(a, v(u(l0))+484))
	if S == 2 {
		goto h
	}
	k = 4
i:
	return k
f:
	Q = *I(p.Add(a, v(u(l0))+520))
	R = *I(p.Add(a, v(u(l0))+4))
	if Q|R != 0 {
		goto j
	}
	j = 2
k:
	return j
j:
	j = 1
	goto k
g:
	l = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	n = m.T0[U].(func(*base.Module, i) i)(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	switch n + -1 {
	case 0:
		B = n
		goto b
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	return 5
h:
	k = 3
	goto i
l:
	x = 6
	e = *I(p.Add(a, v(u(l0))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	y = 2
	z = *I(p.Add(a, v(u(e))+36))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae+af<<(uint(y)%32)+i(u(z)>>(uint(x)%32))&67108860)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+z&255<<(uint(y)%32))), 0, 4)))
	if ah == l0 {
		goto o
	}
	A = x
p:
	return A
n:
	d = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	s = 2
	t = *I(p.Add(a, v(u(d))+36))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa+ab<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+t&255<<(uint(s)%32))), 0, 4)))
	if ad == l0 {
		goto q
	}
	w = 5
r:
	return w
m:
	c = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	o = 2
	q = *I(p.Add(a, v(u(c))+36))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+X<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+q&255<<(uint(o)%32))), 0, 4)))
	if Z == l0 {
		goto s
	}
	r = 7
t:
	return r
s:
	r = 1
	goto t
q:
	w = 1
	goto r
o:
	A = 1
	goto p
}
func Fn25778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, E, F, G, k, H, J, K, c, L, l, f, N i
	var n, o, g, q, e, h, O, r, P, Q, R, S, b, j, T, U i
	var s, t, V, w, W, d, X, x, Y, y, z i
	_, _, _ = L, U, X
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if B <= -1 {
		goto a
	}
	k = l1 + 4
e:
	H = Fn25316(m, l0, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	L = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l == 0 {
		z = c
		goto h
	}
	f = l1 + 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto i
	}
	n = f
j:
	o = l0 + 8
	g = n
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto l
	}
	h = e
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < e {
		goto n
	}
	r = O
o:
	if h != r {
		b = e
		j = q
		goto p
	}
	P = Fn25316(m, l0, h<<1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, v(u(l0))+4))
	b = S
	j = R
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	U = base.B2i32(b < 0)
	if b < 0 {
		goto r
	}
	s = o
s:
	if b < 0 {
		goto t
	}
	t = b
u:
	if b < 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
w:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+t<<2)), 0, 4))) = V
q:
	w = g + 4
	W = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	x = f
y:
	Y = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto z
	}
	y = d
A:
	if w != x+y<<2 {
		g = w
		goto k
	}
	z = d
h:
	if z < 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return l0
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = G
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(C <= -1) {
		k = l1 + 4
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, D)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	l = K
	goto g
i:
	n = N
	goto j
l:
	h = q
	goto m
n:
	r = 4
	goto o
r:
	s = T
	goto s
t:
	t = j
	goto u
v:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto w
x:
	x = W
	goto y
z:
	y = Y
	goto A
B:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn25817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, cf, ad, cg, ch, ci, cj, ck, d, cl, ae, cm, cn, co, cp, cq i
	var cr, cs, ct, cu, af, ag, cv, n, ah, cw, ai, aj, ak, cx, o, al i
	var cy, am, an, ao, cz, q, ap, cA, aq, r, ar, cB, cC, e, cD, as i
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, at, au, cN, s, av, cO, aw i
	var ax, ay, cP, t, az, cQ, aA, aB, aC, cR, w, aD, cS, aE, x, aF i
	var cT, cU, f, cV, aG, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aH, aI i
	var c5, y, aJ, c6, aK, aL, aM, c7, z, aN, c8, aO, aP, aQ, c9, A i
	var aR, da, aS, C, aT, db, dc, g, dd, aU, de, df, dg, dh, di, dj i
	var dk, dl, dm, aV, aW, dn, D, aX, do, aY, aZ, a0, dp, E, a1, dq i
	var a2, a3, a4, dr, F, a5, ds, a6, G, a7, dt, du, h, dv, a8, dw i
	var dx, dy, dz, dA, dB, dC, dD, dE, a9, ba, dF, H, bb, dG, bc, bd i
	var be, dH, J, bf, dI, bg, bh, bi, dJ, K, bj, dK, bk, L, bl, dL i
	var bm, bn, dM, N, bo, dN, j, dO, bp, dP, dQ, dR, dS, dT, dU, dV i
	var dW, dX, bq, br, dY, O, bs, dZ, bt, bu, bv, d0, P, bw, d1, bx i
	var by, bz, d2, Q, bA, d3, bB, R, bC, d4, bD, bE, bF, d5, S, bG i
	var d6, k, d7, bH, d8, d9, ea, eb, ec, ed, ee, ef, eg, bI, bJ, eh i
	var T, bK, ei, bL, bM, bN, ej, U, bO, ek, bP, bQ, bR, el, V, bS i
	var em, bT, W, bU, en, bV, bW, bX, eo, X, bY, ep, l, eq, bZ, er i
	var es, et, eu, ev, ew, ex, ey, ez, b0, b1, eA, Y, b2, eB, b3, b4 i
	var b5, eC, Z, b6, eD, b7, b8, b9, eE, aa, ca, eF, cb, ab, cc, eG i
	var cd, ac, ce, eH i
	c = l0
K:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch cf + -13 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	case 4:
		goto O
	case 12:
		goto P
	case 13:
		goto Q
	case 14:
		goto R
	case 15:
		goto S
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		ac = 96
		goto s
	case 19:
		goto T
	case 22:
		goto U
	case 29:
		goto j
	}
i:
	return
B:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	c = eH
	goto K
s:
	ce = c + ac
	goto B
j:
	ac = 100
	goto s
N:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 8, 4)))
	if bX == 0 {
		goto i
	}
	eo = *I(p.Add(a, v(u(bW))+4))
	X = eo
	bY = bX << 2
V:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	l = ep
W:
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	switch eq + -13 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	case 4:
		goto aa
	case 12:
		goto ab
	case 13:
		goto ac
	case 14:
		goto ad
	case 15:
		goto ae
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		ab = 96
		goto t
	case 19:
		goto af
	case 22:
		goto ag
	case 29:
		goto k
	}
a:
	cd = bY + -4
	if cd != 0 {
		X = X + 4
		bY = cd
		goto V
	}
	goto i
M:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 8, 4)))
	if bF == 0 {
		goto i
	}
	d5 = *I(p.Add(a, v(u(bE))+4))
	S = d5
	bG = bF << 2
ah:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	k = d6
ai:
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	switch d7 + -13 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	case 4:
		goto am
	case 12:
		goto an
	case 13:
		goto ao
	case 14:
		goto ap
	case 15:
		goto aq
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		W = 96
		goto u
	case 19:
		goto ar
	case 22:
		goto as
	case 29:
		goto l
	}
b:
	bV = bG + -4
	if bV != 0 {
		S = S + 4
		bG = bV
		goto ah
	}
	goto i
L:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 8, 4)))
	if bn == 0 {
		goto i
	}
	dM = *I(p.Add(a, v(u(bm))+4))
	N = dM
	bo = bn << 2
at:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	j = dN
au:
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	switch dO + -13 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	case 4:
		goto ay
	case 12:
		goto az
	case 13:
		goto aA
	case 14:
		goto aB
	case 15:
		goto aC
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		R = 96
		goto v
	case 19:
		goto aD
	case 22:
		goto aE
	case 29:
		goto m
	}
c:
	bD = bo + -4
	if bD != 0 {
		N = N + 4
		bo = bD
		goto at
	}
	goto i
U:
	ce = c + 96
	goto B
T:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	h = du
aF:
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	switch dv + -13 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	case 4:
		goto aJ
	case 12:
		goto aK
	case 13:
		goto aL
	case 14:
		goto aM
	case 15:
		goto aN
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		L = 96
		goto w
	case 19:
		goto aO
	case 22:
		goto aP
	case 29:
		goto n
	}
d:
	ac = 108
	goto s
S:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	g = dc
aQ:
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	switch dd + -13 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
	case 4:
		goto aU
	case 12:
		goto aV
	case 13:
		goto aW
	case 14:
		goto aX
	case 15:
		goto aY
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		G = 96
		goto x
	case 19:
		goto aZ
	case 22:
		goto a0
	case 29:
		goto o
	}
e:
	goto j
R:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	f = cU
a1:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	switch cV + -13 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	case 4:
		goto a5
	case 12:
		goto a6
	case 13:
		goto a7
	case 14:
		goto a8
	case 15:
		goto a9
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		C = 96
		goto y
	case 19:
		goto ba
	case 22:
		goto bb
	case 29:
		goto p
	}
f:
	goto j
Q:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	e = cC
bc:
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch cD + -13 {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	default:
	case 4:
		goto bg
	case 12:
		goto bh
	case 13:
		goto bi
	case 14:
		goto bj
	case 15:
		goto bk
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		x = 96
		goto z
	case 19:
		goto bl
	case 22:
		goto bm
	case 29:
		goto q
	}
g:
	goto j
P:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	d = ck
bn:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch cl + -13 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	case 4:
		goto br
	case 12:
		goto bs
	case 13:
		goto bt
	case 14:
		goto bu
	case 15:
		goto bv
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		r = 96
		goto A
	case 19:
		goto bw
	case 22:
		goto bx
	case 29:
		goto r
	}
h:
	goto j
O:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 36, 4)))
	if cg != 0 {
		goto by
	}
	ch = i(*B(p.Add(a, v(u(ad))+32)))
	if ch != 0 {
		goto i
	}
by:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))) = b(cj)
	return
C:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	d = cB
	goto bn
A:
	ar = d + r
	goto C
r:
	r = 100
	goto A
bq:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	if ao == 0 {
		goto h
	}
	cz = *I(p.Add(a, v(u(an))+4))
	q = cz
	ap = ao << 2
bz:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn25817(m, cA, l1)
	a = m.M
	aq = ap + -4
	if aq != 0 {
		q = q + 4
		ap = aq
		goto bz
	}
	goto h
bp:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	if ak == 0 {
		goto h
	}
	cx = *I(p.Add(a, v(u(aj))+4))
	o = cx
	al = ak << 2
bA:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn25817(m, cy, l1)
	a = m.M
	am = al + -4
	if am != 0 {
		o = o + 4
		al = am
		goto bA
	}
	goto h
bo:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	if ag == 0 {
		goto h
	}
	cv = *I(p.Add(a, v(u(af))+4))
	n = cv
	ah = ag << 2
bB:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn25817(m, cw, l1)
	a = m.M
	ai = ah + -4
	if ai != 0 {
		n = n + 4
		ah = ai
		goto bB
	}
	goto h
bx:
	ar = d + 96
	goto C
bw:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25817(m, cu, l1)
	a = m.M
	r = 108
	goto A
bv:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25817(m, ct, l1)
	a = m.M
	goto r
bu:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25817(m, cs, l1)
	a = m.M
	goto r
bt:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25817(m, cr, l1)
	a = m.M
	goto r
bs:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25817(m, cq, l1)
	a = m.M
	goto r
br:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 36, 4)))
	if cm != 0 {
		goto bC
	}
	cn = i(*B(p.Add(a, v(u(ae))+32)))
	if cn != 0 {
		goto h
	}
bC:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cp = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))) = b(cp)
	goto h
D:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	e = cT
	goto bc
z:
	aF = e + x
	goto D
q:
	x = 100
	goto z
bf:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	if aC == 0 {
		goto g
	}
	cR = *I(p.Add(a, v(u(aB))+4))
	w = cR
	aD = aC << 2
bD:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn25817(m, cS, l1)
	a = m.M
	aE = aD + -4
	if aE != 0 {
		w = w + 4
		aD = aE
		goto bD
	}
	goto g
be:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	if ay == 0 {
		goto g
	}
	cP = *I(p.Add(a, v(u(ax))+4))
	t = cP
	az = ay << 2
bE:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn25817(m, cQ, l1)
	a = m.M
	aA = az + -4
	if aA != 0 {
		t = t + 4
		az = aA
		goto bE
	}
	goto g
bd:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	if au == 0 {
		goto g
	}
	cN = *I(p.Add(a, v(u(at))+4))
	s = cN
	av = au << 2
bF:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn25817(m, cO, l1)
	a = m.M
	aw = av + -4
	if aw != 0 {
		s = s + 4
		av = aw
		goto bF
	}
	goto g
bm:
	aF = e + 96
	goto D
bl:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25817(m, cM, l1)
	a = m.M
	x = 108
	goto z
bk:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25817(m, cL, l1)
	a = m.M
	goto q
bj:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25817(m, cK, l1)
	a = m.M
	goto q
bi:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25817(m, cJ, l1)
	a = m.M
	goto q
bh:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25817(m, cI, l1)
	a = m.M
	goto q
bg:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 36, 4)))
	if cE != 0 {
		goto bG
	}
	cF = i(*B(p.Add(a, v(u(as))+32)))
	if cF != 0 {
		goto g
	}
bG:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 1))) = b(cH)
	goto g
E:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	f = db
	goto a1
y:
	aT = f + C
	goto E
p:
	C = 100
	goto y
a4:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if aQ == 0 {
		goto f
	}
	c9 = *I(p.Add(a, v(u(aP))+4))
	A = c9
	aR = aQ << 2
bH:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn25817(m, da, l1)
	a = m.M
	aS = aR + -4
	if aS != 0 {
		A = A + 4
		aR = aS
		goto bH
	}
	goto f
a3:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if aM == 0 {
		goto f
	}
	c7 = *I(p.Add(a, v(u(aL))+4))
	z = c7
	aN = aM << 2
bI:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn25817(m, c8, l1)
	a = m.M
	aO = aN + -4
	if aO != 0 {
		z = z + 4
		aN = aO
		goto bI
	}
	goto f
a2:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	if aI == 0 {
		goto f
	}
	c5 = *I(p.Add(a, v(u(aH))+4))
	y = c5
	aJ = aI << 2
bJ:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn25817(m, c6, l1)
	a = m.M
	aK = aJ + -4
	if aK != 0 {
		y = y + 4
		aJ = aK
		goto bJ
	}
	goto f
bb:
	aT = f + 96
	goto E
ba:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25817(m, c4, l1)
	a = m.M
	C = 108
	goto y
a9:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25817(m, c3, l1)
	a = m.M
	goto p
a8:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25817(m, c2, l1)
	a = m.M
	goto p
a7:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25817(m, c1, l1)
	a = m.M
	goto p
a6:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25817(m, c0, l1)
	a = m.M
	goto p
a5:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 36, 4)))
	if cW != 0 {
		goto bK
	}
	cX = i(*B(p.Add(a, v(u(aG))+32)))
	if cX != 0 {
		goto f
	}
bK:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 1))) = b(cZ)
	goto f
F:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	g = dt
	goto aQ
x:
	a7 = g + G
	goto F
o:
	G = 100
	goto x
aT:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	if a4 == 0 {
		goto e
	}
	dr = *I(p.Add(a, v(u(a3))+4))
	F = dr
	a5 = a4 << 2
bL:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn25817(m, ds, l1)
	a = m.M
	a6 = a5 + -4
	if a6 != 0 {
		F = F + 4
		a5 = a6
		goto bL
	}
	goto e
aS:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	if a0 == 0 {
		goto e
	}
	dp = *I(p.Add(a, v(u(aZ))+4))
	E = dp
	a1 = a0 << 2
bM:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn25817(m, dq, l1)
	a = m.M
	a2 = a1 + -4
	if a2 != 0 {
		E = E + 4
		a1 = a2
		goto bM
	}
	goto e
aR:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	if aW == 0 {
		goto e
	}
	dn = *I(p.Add(a, v(u(aV))+4))
	D = dn
	aX = aW << 2
bN:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn25817(m, do, l1)
	a = m.M
	aY = aX + -4
	if aY != 0 {
		D = D + 4
		aX = aY
		goto bN
	}
	goto e
a0:
	a7 = g + 96
	goto F
aZ:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25817(m, dm, l1)
	a = m.M
	G = 108
	goto x
aY:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25817(m, dl, l1)
	a = m.M
	goto o
aX:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25817(m, dk, l1)
	a = m.M
	goto o
aW:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25817(m, dj, l1)
	a = m.M
	goto o
aV:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25817(m, di, l1)
	a = m.M
	goto o
aU:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 36, 4)))
	if de != 0 {
		goto bO
	}
	df = i(*B(p.Add(a, v(u(aU))+32)))
	if df != 0 {
		goto e
	}
bO:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dh = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 1))) = b(dh)
	goto e
G:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	h = dL
	goto aF
w:
	bl = h + L
	goto G
n:
	L = 100
	goto w
aI:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	if bi == 0 {
		goto d
	}
	dJ = *I(p.Add(a, v(u(bh))+4))
	K = dJ
	bj = bi << 2
bP:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn25817(m, dK, l1)
	a = m.M
	bk = bj + -4
	if bk != 0 {
		K = K + 4
		bj = bk
		goto bP
	}
	goto d
aH:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	if be == 0 {
		goto d
	}
	dH = *I(p.Add(a, v(u(bd))+4))
	J = dH
	bf = be << 2
bQ:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn25817(m, dI, l1)
	a = m.M
	bg = bf + -4
	if bg != 0 {
		J = J + 4
		bf = bg
		goto bQ
	}
	goto d
aG:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	if ba == 0 {
		goto d
	}
	dF = *I(p.Add(a, v(u(a9))+4))
	H = dF
	bb = ba << 2
bR:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn25817(m, dG, l1)
	a = m.M
	bc = bb + -4
	if bc != 0 {
		H = H + 4
		bb = bc
		goto bR
	}
	goto d
aP:
	bl = h + 96
	goto G
aO:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25817(m, dE, l1)
	a = m.M
	L = 108
	goto w
aN:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25817(m, dD, l1)
	a = m.M
	goto n
aM:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25817(m, dC, l1)
	a = m.M
	goto n
aL:
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25817(m, dB, l1)
	a = m.M
	goto n
aK:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25817(m, dA, l1)
	a = m.M
	goto n
aJ:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 36, 4)))
	if dw != 0 {
		goto bS
	}
	dx = i(*B(p.Add(a, v(u(a8))+32)))
	if dx != 0 {
		goto d
	}
bS:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dz = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 1))) = b(dz)
	goto d
H:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	j = d4
	goto au
v:
	bC = j + R
	goto H
m:
	R = 100
	goto v
ax:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 8, 4)))
	if bz == 0 {
		goto c
	}
	d2 = *I(p.Add(a, v(u(by))+4))
	Q = d2
	bA = bz << 2
bT:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn25817(m, d3, l1)
	a = m.M
	bB = bA + -4
	if bB != 0 {
		Q = Q + 4
		bA = bB
		goto bT
	}
	goto c
aw:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 4)))
	if bv == 0 {
		goto c
	}
	d0 = *I(p.Add(a, v(u(bu))+4))
	P = d0
	bw = bv << 2
bU:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn25817(m, d1, l1)
	a = m.M
	bx = bw + -4
	if bx != 0 {
		P = P + 4
		bw = bx
		goto bU
	}
	goto c
av:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 4)))
	if br == 0 {
		goto c
	}
	dY = *I(p.Add(a, v(u(bq))+4))
	O = dY
	bs = br << 2
bV:
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn25817(m, dZ, l1)
	a = m.M
	bt = bs + -4
	if bt != 0 {
		O = O + 4
		bs = bt
		goto bV
	}
	goto c
aE:
	bC = j + 96
	goto H
aD:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25817(m, dX, l1)
	a = m.M
	R = 108
	goto v
aC:
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25817(m, dW, l1)
	a = m.M
	goto m
aB:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25817(m, dV, l1)
	a = m.M
	goto m
aA:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25817(m, dU, l1)
	a = m.M
	goto m
az:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25817(m, dT, l1)
	a = m.M
	goto m
ay:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 36, 4)))
	if dP != 0 {
		goto bW
	}
	dQ = i(*B(p.Add(a, v(u(bp))+32)))
	if dQ != 0 {
		goto c
	}
bW:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 1))) = b(dS)
	goto c
I:
	en = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	k = en
	goto ai
u:
	bU = k + W
	goto I
l:
	W = 100
	goto u
al:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	if bR == 0 {
		goto b
	}
	el = *I(p.Add(a, v(u(bQ))+4))
	V = el
	bS = bR << 2
bX:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn25817(m, em, l1)
	a = m.M
	bT = bS + -4
	if bT != 0 {
		V = V + 4
		bS = bT
		goto bX
	}
	goto b
ak:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	if bN == 0 {
		goto b
	}
	ej = *I(p.Add(a, v(u(bM))+4))
	U = ej
	bO = bN << 2
bY:
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn25817(m, ek, l1)
	a = m.M
	bP = bO + -4
	if bP != 0 {
		U = U + 4
		bO = bP
		goto bY
	}
	goto b
aj:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	if bJ == 0 {
		goto b
	}
	eh = *I(p.Add(a, v(u(bI))+4))
	T = eh
	bK = bJ << 2
bZ:
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn25817(m, ei, l1)
	a = m.M
	bL = bK + -4
	if bL != 0 {
		T = T + 4
		bK = bL
		goto bZ
	}
	goto b
as:
	bU = k + 96
	goto I
ar:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25817(m, eg, l1)
	a = m.M
	W = 108
	goto u
aq:
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25817(m, ef, l1)
	a = m.M
	goto l
ap:
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25817(m, ee, l1)
	a = m.M
	goto l
ao:
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25817(m, ed, l1)
	a = m.M
	goto l
an:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25817(m, ec, l1)
	a = m.M
	goto l
am:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 36, 4)))
	if d8 != 0 {
		goto b0
	}
	d9 = i(*B(p.Add(a, v(u(bH))+32)))
	if d9 != 0 {
		goto b
	}
b0:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	eb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 1))) = b(eb)
	goto b
J:
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	l = eG
	goto W
t:
	cc = l + ab
	goto J
k:
	ab = 100
	goto t
Z:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	if b9 == 0 {
		goto a
	}
	eE = *I(p.Add(a, v(u(b8))+4))
	aa = eE
	ca = b9 << 2
b1:
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn25817(m, eF, l1)
	a = m.M
	cb = ca + -4
	if cb != 0 {
		aa = aa + 4
		ca = cb
		goto b1
	}
	goto a
Y:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 4)))
	if b5 == 0 {
		goto a
	}
	eC = *I(p.Add(a, v(u(b4))+4))
	Z = eC
	b6 = b5 << 2
b2:
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	Fn25817(m, eD, l1)
	a = m.M
	b7 = b6 + -4
	if b7 != 0 {
		Z = Z + 4
		b6 = b7
		goto b2
	}
	goto a
X:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 4)))
	if b1 == 0 {
		goto a
	}
	eA = *I(p.Add(a, v(u(b0))+4))
	Y = eA
	b2 = b1 << 2
b3:
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn25817(m, eB, l1)
	a = m.M
	b3 = b2 + -4
	if b3 != 0 {
		Y = Y + 4
		b2 = b3
		goto b3
	}
	goto a
ag:
	cc = l + 96
	goto J
af:
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25817(m, ez, l1)
	a = m.M
	ab = 108
	goto t
ae:
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25817(m, ey, l1)
	a = m.M
	goto k
ad:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25817(m, ex, l1)
	a = m.M
	goto k
ac:
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25817(m, ew, l1)
	a = m.M
	goto k
ab:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25817(m, ev, l1)
	a = m.M
	goto k
aa:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 36, 4)))
	if er != 0 {
		goto b4
	}
	es = i(*B(p.Add(a, v(u(bZ))+32)))
	if es != 0 {
		goto a
	}
b4:
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	eu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 1))) = b(eu)
	goto a
}
func Fn26478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, L, e, c, N, O, q, P, Q, l, d, R, S, r, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, s, ag, ah, n, ai i
	var aj, ak, al, t, am, w, x, g, y, z, an, ao, A, o, C, ap i
	var aq, ar, D, as, E i
	var F, G, K j
	_, _ = U, ap
	f = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8960, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = f
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = F
	*I(p.Add(a, v(u(c))+72)) = f
	*H(p.Add(a, v(u(c))+68)) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = f
	N = *I(p.Add(a, v(u(l0))+1024))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1096, 4)))
	if O != 2 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = q
	P = *I(p.Add(a, v(u(c))+632))
	Q = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = q + P + Q
d:
	l = 0
	*I(p.Add(a, v(u(c))+64)) = l
	*I(p.Add(a, v(u(c))+44)) = l
	*I(p.Add(a, v(u(c))+52)) = l
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	*I(p.Add(a, u(c))) = d
	*I(p.Add(a, v(u(l0))+v(k[12]))) = c
	R = *I(p.Add(a, v(u(l0))+1024))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1096, 4)))
	if l1 != 0 {
		goto e
	}
	r = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = r
	T = *I(p.Add(a, v(u(l0))+1032))
	U = Fn29157(m, l0, 2, 918857, e+12, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = i(*B(p.Add(a, v(u(e))+12)))
	if W&1 == 0 {
		goto g
	}
	X = *I(p.Add(a, v(u(l0))+1032))
	*I(p.Add(a, v(u(e))+4)) = X
	*I(p.Add(a, u(e))) = T
	Fn25222(m, l0, 0, 1105, 288389, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+1024))
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1040, 1))) = b(aa)
g:
	ab = *I(p.Add(a, v(u(c))+628))
	if ab == 0 {
		goto h
	}
	ac = *I(p.Add(a, v(u(l0))+1024))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if ad == 78 {
		goto b
	}
	if S == 3 {
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+1024))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 1096, 4)))
	if af != 2 {
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 648, 4))) = s
	ag = *I(p.Add(a, v(u(d))+632))
	ah = *I(p.Add(a, v(u(d))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 652, 4))) = s + ag + ah
i:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = n
	*I(p.Add(a, v(u(d))+44)) = n
	*I(p.Add(a, v(u(d))+52)) = n
	*I(p.Add(a, v(u(d))+56)) = 14814388
	*I(p.Add(a, v(u(d))+48)) = d + 52
	*I(p.Add(a, v(u(d))+60)) = d + 56
	Fn52153(m, d+4)
	a = m.M
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+636)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = 1
b:
	ai = *I(p.Add(a, v(u(c))+72))
	if ai != 3 {
		goto c
	}
	aj = *I(p.Add(a, v(u(c))+600))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if ak == 4 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4))) = aj
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4)))
	*I(p.Add(a, v(u(d))+592)) = al
	t = 596
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 1))) = b(am)
	w = 0
	*B(p.Add(a, v(u(d))+597)) = b(w)
	x = d + 76
	g = w
j:
	y = x + g
	if g == 511 {
		goto k
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+76+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(z)
	if z != 0 {
		g = g + 1
		goto j
	}
l:
	ao = Fn9478(m, x)
	a = m.M
	*I(p.Add(a, v(u(d))+72)) = 3
	*I(p.Add(a, v(u(d))+588)) = ao
c:
	A = *I(p.Add(a, v(u(c))+52))
	if A == 0 {
		goto m
	}
	o = A
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 236, 4)))
	ap = Fn25215(m, d, l0, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if C != 0 {
		o = C
		goto n
	}
m:
	ar = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 1096, 4))) = 3
h:
	D = *I(p.Add(a, v(u(l0))+v(k[12])))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = 0
	*I(p.Add(a, u(D))) = E
	*I(p.Add(a, v(u(l0))+v(k[12]))) = as
	m.G0 = e + 16
	return E
e:
	r = 2
	goto f
a:
	return 0
k:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(an)
	goto l
}
func Fn26991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, c, d, C, X, Y, r, s, Z, aa, ab, e, h, ac, D, E i
	var ad, ae, t, w, af, n, f, F, G, H, ag, x, J, ah, j, o i
	var y, K, L, N, O, g, ai, P, Q, aj, z, R, ak, k, q, A i
	var S, T, U, V, l, al, am, an, ao i
	W = m.G0
	c = W - 1056
	m.G0 = c
	if l5&3 == 0 {
		goto j
	}
	d = 0
k:
	if d == 512 {
		r = d
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+544+d)), 0, 1))) = b(C)
	if C != 0 {
		d = d + 1
		goto k
	}
	r = d
b:
	s = l0 + l1
	Z = Fn26990(m, l2, c+32, 512)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14770628, 4)))
	e = 0
m:
	h = l0 + e
	ac = base.B2i32(l1 == e)
	if l1 == e {
		goto n
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(D)
	if D != 0 {
		e = e + 1
		goto m
	}
n:
	E = h + -1
	if u(E) < u(l0) {
		goto c
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ad == 47 {
		goto c
	}
	if ac == 0 {
		goto o
	}
	n = 1
	f = h
a:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = F
	*I(p.Add(a, v(u(c))+16)) = 1089853
	G = c + 32
	H = 16
	ag = m.G0
	x = ag - H
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + H
	if G == F {
		g = f
		goto d
	}
	J = f + (s - f)
	ah = *I(p.Add(a, v(u(x))+12))
	j = f
	o = G
	y = ah
e:
	if j != J {
		goto p
	}
	g = J
d:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(ai)
	P = 0
	*I(p.Add(a, v(u(c))+4)) = P
	*I(p.Add(a, u(c))) = l4
	Q = c + 544
	aj = m.G0
	z = aj - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = c
	if Q == P {
		l = g
		goto f
	}
	R = g + (s - g)
	ak = *I(p.Add(a, v(u(z))+12))
	k = g
	q = Q
	A = ak
g:
	if k != R {
		goto q
	}
	l = R
f:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(al)
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(am)
	if l != s {
		goto h
	}
	an = Fn9478(m, l4)
	a = m.M
	if u(r+Z+n+an+2) <= u(l1) {
		goto h
	}
	ao = 1
	*B(p.Add(a, u(l6))) = b(ao)
h:
	m.G0 = c + 1056
	return l - l0
j:
	X = Fn26990(m, l3, c+544, 512)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		r = X
		goto b
	}
l:
	return 0
c:
	n = 0
	f = h
	goto a
o:
	ae = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ae)
	t = 1
	w = h + t
	if l1+-1 == e {
		n = t
		f = w
		goto a
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(af)
	n = t
	f = w
	goto a
r:
	g = j
	goto d
p:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(K)
	if K != 0 {
		L = 1
		j = j + L
		o = o + L
		goto e
	}
	N = y + 4
	*I(p.Add(a, v(u(x))+12)) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if O != 0 {
		o = O
		y = N
		goto e
	}
	goto r
i:
	l = k
	goto f
q:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(S)
	if S != 0 {
		T = 1
		k = k + T
		q = q + T
		goto g
	}
	U = A + 4
	*I(p.Add(a, v(u(z))+12)) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if V != 0 {
		q = V
		A = U
		goto g
	}
	goto i
	goto i
}
func Fn27147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, n, b, o, q, r, d, s, t, e, w, x, y, z, A, C i
	var D, E, F, G, H, K, L, f, N, O, P, Q, R, g, T, U i
	var V, W, X, Y, Z, aa, h, ab, ac, ad, ae, af, ag, l, ah, ai i
	var aj, c i
	var ak, al, am j
	k = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 193, 1))))
	if o&8 == k {
		c = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	d = Fn11138(m, b+16, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	e = Fn11138(m, b+4, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn46957(m, q, d, e, b+28)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, u(e)))
	Fn9058(m, H)
	a = m.M
e:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto f
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
f:
	if x != 0 {
		c = 1
		goto b
	}
	f = 1
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	P = *I(p.Add(a, v(u(b))+28))
	Q = Fn27082(m, l0, base.B2i32(am&67108864 == 0), N, O, l4, P, l3, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		c = f
		goto b
	}
	g = *I(p.Add(a, v(u(l2))+24))
	T = *I(p.Add(a, v(u(l2))+12))
	if g != T {
		goto g
	}
	U = *I(p.Add(a, v(u(l2))+28))
	V = *I(p.Add(a, v(u(l2))+16))
	if U == V {
		l = g
		goto h
	}
g:
	W = *I(p.Add(a, v(u(l1))+12))
	X = *I(p.Add(a, v(u(l1))+16))
	Y = *I(p.Add(a, v(u(l2))+32))
	Z = Fn27119(m, l0, W, X, l4, g, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = f
		goto b
	}
	h = 1
	ab = *I(p.Add(a, v(u(l2))+24))
	ac = *I(p.Add(a, v(u(l2))+32))
	ad = *I(p.Add(a, v(u(b))+28))
	ae = Fn27082(m, l0, h, ab, ac, l4, ad, 0, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		c = h
		goto b
	}
	ag = *I(p.Add(a, v(u(l2))+24))
	l = ag
h:
	ah = *I(p.Add(a, v(u(l2))+32))
	ai = Fn27024(m, l0, l, ah, 1, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
b:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	D = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < E {
		goto i
	}
	F = *I(p.Add(a, u(d)))
	Fn9058(m, F)
	a = m.M
i:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
d:
	z = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < A {
		goto j
	}
	C = *I(p.Add(a, u(e)))
	Fn9058(m, C)
	a = m.M
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto c
}
func Fn27696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var y u
	a := m.M
	var z, A, c, o, f, C, D, E, F, G, q, H, J, K, L, N i
	var O, g, P, Q, R, S, T, V, W, X, Y, r, e, d, Z, s i
	var h, t, l, aa, ab, ac, ad, ae, af, w, ag, n, ah, x, ai i
	var aj j
	_, _ = T, ab
	z = 0
	A = m.G0
	c = A - 192
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(z)
	o = 90
	*I(p.Add(a, v(u(c))+88)) = o
	*I(p.Add(a, v(u(c))+84)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = o
	*I(p.Add(a, v(u(c))+76)) = c + 96
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if f != 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	g = C
e:
	if g != 0 {
		goto f
	}
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+4)) = 878768
	*I(p.Add(a, u(c))) = P
	Fn52178(m, 1231, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 1
b:
	ah = i(*B(p.Add(a, v(u(c))+92)))
	if ah != 1 {
		goto h
	}
	x = 0
	*I(p.Add(a, v(u(c))+88)) = x
	*B(p.Add(a, v(u(c))+92)) = b(x)
	ai = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, ai)
	a = m.M
h:
	m.G0 = c + 192
	return n
a:
	ae = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if af != 1 {
		goto i
	}
	w = 0
	*I(p.Add(a, v(u(c))+88)) = w
	*B(p.Add(a, v(u(c))+92)) = b(w)
	ag = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, ag)
	a = m.M
i:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
f:
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	T = Fn9559(m, S+4, R)
	a = m.M
	V = *I(p.Add(a, k[13]))
	W = Fn44958(m, c+8, V, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto j
	}
	Y = 0
	r = *I(p.Add(a, k[14]))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(Y)
	e = r + 4
k:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = 0
	h = d & 2147483647
	if h == 1 {
		goto l
	}
	t = d + -1
m:
	if h == 2147483647 {
		goto n
	}
	l = t
o:
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(d), base.Ui32(l)))
	if d != aa {
		goto k
	}
	if l != 0 {
		goto c
	}
	if Z != 0 {
		goto p
	}
	if -1 < d {
		goto c
	}
p:
	ab = Fn9368(m, e, h)
	a = m.M
c:
	n = 1
	goto b
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, f, c+76)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	q = *I(p.Add(a, v(u(l2))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 144, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, q, c+76)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn11009(m, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto e
j:
	ac = Fn44831(m, l1, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = ac
	goto b
l:
	t = s
	goto m
n:
	l = s
	goto o
}
func Fn28656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, d, A, k, l, C, n, D, E, e, F, f, o, q i
	var G, H, r, J, s, K, L, N, t, O, P, h, Q, R, w, S i
	var T, U, V, W, X, g, Y, x, j i
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(y)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if A != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 896, 4)))
	if k != 0 {
		n = k
		goto e
	}
	l = Fn28607(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+896)) = l
	n = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 452, 4)))
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(F)
	f = e + 100
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if o != 0 {
		r = o
		goto f
	}
	q = Fn28700(m, l0, l1, l2, f, e+104)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*B(p.Add(a, v(u(c))+15)) = b(q)
	if q != 0 {
		t = 1
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = H
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	s = 0
	K = Fn28738(m, d, 34, r, J, s, s, c+15)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	N = i(*B(p.Add(a, v(u(c))+15)))
	t = N
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, O)
	a = m.M
	*I(p.Add(a, u(f))) = 0
	g = t
b:
	Y = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = Y + 1
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = x - g&255
	j = x
c:
	m.G0 = c + 16
	return j
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 888, 4)))
	if P != 0 {
		g = 1
		goto b
	}
	h = 0
	Q = Fn28738(m, d, 34, l1, l2, h, h, c+14)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		j = 1
		goto c
	}
	w = i(*B(p.Add(a, v(u(c))+14)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = w
	if w != 1 {
		g = h
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	T = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, u(c))) = 277218
	U = m.G4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = V
	Fn28603(m, T, 2013, 1081172, S, c)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = i(*B(p.Add(a, v(u(c))+14)))
		g = X
		goto b
	}
a:
	return 0
h:
	j = 1
	goto c
}
func Fn29013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, g, c, t, d, w, x, y, z, A, k, C, D, E, F, G i
	var H, K, L, N, l, O, P, Q, R, T, U, V, W, X, Y, Z i
	var aa, ab, ac, h, n, ad, o, e, q, r i
	var ae, af, ag, ah, ai, aj, f, ak j
	s = l5
	g = m.G0
	c = Fn29014(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = c + 12
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if w < 0 {
		goto d
	}
	ae = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ae
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = x
e:
	k = c + 24
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 23, 1))))
	if C < 0 {
		goto f
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l3+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = af
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = D
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l7
	*I(p.Add(a, v(u(c))+48)) = l6
	*B(p.Add(a, v(u(c))+44)) = b(s)
	*I(p.Add(a, v(u(c))+40)) = l4
	*I(p.Add(a, v(u(c))+36)) = l2
	l = c + 56
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if O < 0 {
		goto h
	}
	ah = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = ah
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = P
i:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = f
	r = 0
	*I(p.Add(a, v(u(c))+80)) = r
	*J(p.Add(a, v(u(c))+72)) = f
	*B(p.Add(a, v(u(c))+68)) = b(r)
	ak = *J(p.Add(a, base.MemoryEA(m, 0, 10839528, 8)))
	*J(p.Add(a, v(u(c))+84)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8))) = f
	return c
b:
	return 0
a:
	ab = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ac == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	h = *I(p.Add(a, v(u(c))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = n
	if h == c {
		goto c
	}
	e = h
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn9779(m, e+8)
	a = m.M
	Fn9018(m, e, 32)
	a = m.M
	if q != c {
		e = q
		goto j
	}
c:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
d:
	y = *I(p.Add(a, u(l3)))
	z = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, d, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	E = *I(p.Add(a, v(u(l3))+12))
	F = *I(p.Add(a, v(u(l3))+16))
	Fn7948(m, k, E, F)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto g
	}
	H = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < K {
		goto k
	}
	L = *I(p.Add(a, v(u(c))+12))
	N = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, L, N&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
h:
	Q = *I(p.Add(a, u(l8)))
	R = *I(p.Add(a, v(u(l8))+4))
	Fn7948(m, l, Q, R)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto i
	}
	U = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < V {
		goto l
	}
	W = *I(p.Add(a, v(u(d))+12))
	X = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, W, X&2147483647)
	a = m.M
l:
	Y = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < Y {
		goto m
	}
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
}
func Fn36770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, h, f, E, F, j, G, H, J, K, L, k, N, O, P i
	var l, Q, R, S, T, n, o, U, q, V, W, r, s, X, g, Y i
	var t, Z, aa, w, ab, ac, x, y, ad, ae, af, ag, ah, ai, aj, ak i
	var z, al, A, am, e i
	var an, ao d
	C = m.G0
	c = C - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	if E == 255 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 98, 1))))
	G = base.B2i32(j == 255)
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if j == 255 {
		goto c
	}
	H = *I(p.Add(a, u(f)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 128, 4)))
	an = m.T0[J].(func(*base.Module, i) d)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 128, 4)))
	ao = m.T0[O].(func(*base.Module, i) d)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))))
	if R != 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 106, 1))))
	if T != 0 {
		goto d
	}
	n = 0
	o = Fn28751(m, l1, 25, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 0 {
		e = n
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	V = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = q
	W = *I(p.Add(a, v(u(l1))+4))
	r = 4
	s = W + r
	*I(p.Add(a, v(u(l1))+4)) = s
	X = *I(p.Add(a, u(l1)))
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X+s)), 0, 1))) = b(g)
	Y = *I(p.Add(a, v(u(l1))+4))
	t = Y + g
	*I(p.Add(a, v(u(l1))+4)) = t
	Z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+t)), 0, 4))) = g
	aa = *I(p.Add(a, v(u(l1))+4))
	w = aa + r
	*I(p.Add(a, v(u(l1))+4)) = w
	ab = *I(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ab+w)), 0, 8))) = an
	ac = *I(p.Add(a, v(u(l1))+4))
	x = 8
	y = ac + x
	*I(p.Add(a, v(u(l1))+4)) = y
	ad = *I(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ad+y)), 0, 8))) = ao
	ae = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ae + x
	e = l1
b:
	m.G0 = c + 16
	return e
d:
	am = 1
	*B(p.Add(a, v(u(l0))+106)) = b(am)
	e = 0
	goto b
c:
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 664, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ai
	Fn52178(m, 1210, 0, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	if z != 0 {
		A = 0
		goto f
	}
	al = Fn9923(m, l0)
	a = m.M
	A = al
f:
	e = A
	goto b
e:
	af = 1
	*B(p.Add(a, v(u(l0))+106)) = b(af)
	goto c
a:
	return 0
}
func Fn37013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, c, B, C, h, k, D, l, E, n, d, F, G, o, q i
	var H, r, K, s, f, L, e, N, O, t, w, P, x, Q, y, g i
	var R, z i
	var S, T, U, V, W, X, Y, Z, aa j
	A = m.G0
	b = A - 80
	m.G0 = b
	c = Fn36671(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = S | 2199023255552
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	h = -1
	k = Fn36671(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	if l == 0 {
		n = h
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	n = E
b:
	d = Fn36670(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	*J(p.Add(a, v(u(d))+16)) = T | 2199023255552
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if G != 0 {
		goto c
	}
	o = -1
d:
	*I(p.Add(a, v(u(b))+48)) = o
	q = Fn36670(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	if r == 0 {
		s = h
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	s = K
e:
	*I(p.Add(a, v(u(b))+44)) = q
	*I(p.Add(a, v(u(b))+40)) = s
	f = Fn37014(m, b+56, b+48, b+40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = Fn36670(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = U | 2199023255552
	*I(p.Add(a, v(u(b))+12)) = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if O != 0 {
		goto f
	}
	t = -1
g:
	*I(p.Add(a, v(u(b))+8)) = t
	w = Fn36670(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	if x == 0 {
		y = -1
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = Q
h:
	*I(p.Add(a, v(u(b))+4)) = w
	*I(p.Add(a, u(b))) = y
	g = Fn37014(m, b+16, b+8, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l0))+4)) = c
	if C != 0 {
		goto i
	}
	z = -1
j:
	*I(p.Add(a, u(l0))) = z
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = aa
	m.G0 = b + 80
	return
a:
	return
c:
	o = 0
	goto d
f:
	t = 0
	goto g
i:
	z = 0
	goto j
}
func Fn37572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, c, t, w, x, y, z, A, l, C, g, E, F, G, H, h i
	var J, K, L, N, n, O, P, Q, R, S, T, U, V, W, X, Y i
	var k, o, Z, aa, ab, q i
	var r, ac, ad, e, f d
	var ae j
	_ = T
	s = m.G0
	c = s - 64
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	r = d(0)
	e = r
	f = r
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = f
	*D(p.Add(a, v(u(c))+48)) = e
	*D(p.Add(a, v(u(c))+40)) = f
	*D(p.Add(a, v(u(c))+32)) = e
	*D(p.Add(a, v(u(c))+24)) = f
	*D(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+8)) = 10845216
	l = Fn36079(m, c+8, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = l
	if g == 0 {
		h = l
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *I(p.Add(a, u(l4)))
	h = H
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 7 {
		goto d
	}
	n = *I(p.Add(a, u(l4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(Y)
	k = *I(p.Add(a, u(l4)))
	o = 0
	*I(p.Add(a, u(l4))) = o
	if k == o {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	m.T0[aa].(func(*base.Module, i))(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
d:
	q = 0
h:
	m.G0 = c + 64
	return q
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	S = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	if S == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	ac = m.T0[w].(func(*base.Module, i) d)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 120, 4)))
	ad = m.T0[z].(func(*base.Module, i) d)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = ac
	f = ad
	goto f
c:
	return 0
i:
	m.G0 = c
	T = Fn9042(m, i(ae))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn25233(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	q = 1
	goto h
}
func Fn40615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l j
	var e, c, X, Y, Z, aa, n, o, q, r, s, t, k, w, ab, f i
	var ac, ad, x, y, ae, g, af, ag, z, A, C, E, F, G, H, K i
	var L, N, O, P, Q, R, S, T, h, U, ah, V, W i
	var ai, aj, ak, al d
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	c = *I(p.Add(a, v(u(l3))+188))
	X = *I(p.Add(a, v(u(l3))+164))
	Y = *I(p.Add(a, v(u(l3))+168))
	if X|Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l3)))
	if Z != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	aa = i(*B(p.Add(a, v(u(l3))+153)))
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch c + 1 {
	case 0:
		goto d
	default:
	case 2:
		o = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	n = 1
g:
	o = n
e:
	q = o
h:
	r = 1
	if e == r {
		goto i
	}
	s = r
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = s
	*I(p.Add(a, v(u(l0))+12)) = q
	t = 8
	k = l3 + t
	w = 0
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ai
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, u(f))) = aj
	ac = Fn29370(m, f+t, f)
	a = m.M
	if ac == w {
		x = w
		goto k
	}
	ad = Fn29649(m, l1, k)
	a = m.M
	x = ad
k:
	m.G0 = f + 16
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	y = 0
	ae = m.G0
	g = ae - 16
	m.G0 = g
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ak
	al = *D(p.Add(a, u(k)))
	*D(p.Add(a, u(g))) = al
	af = Fn29370(m, g+8, g)
	a = m.M
	if af == y {
		z = y
		goto l
	}
	ag = Fn29649(m, l2, k)
	a = m.M
	z = ag
l:
	m.G0 = g + 16
	A = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(e != A))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(c != A))
	*B(p.Add(a, v(u(l0))+10)) = b(z)
	return l0
a:
	h = 1
	*I(p.Add(a, v(u(l0))+4)) = h
	U = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(e == U))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c == U))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(e == h))
	ah = base.B2i32(c == h)
	*B(p.Add(a, v(u(l0))+9)) = b(ah)
	if c == h {
		goto m
	}
	V = h
n:
	if l4 != 0 {
		goto o
	}
	W = 1
p:
	*I(p.Add(a, u(l0))) = W
	return l0
b:
	switch c + 1 {
	case 0:
		goto q
	default:
	case 2:
		O = 3
		goto r
	}
	if l4 != 0 {
		goto s
	}
	N = 1
t:
	O = N
r:
	P = O
u:
	Q = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(e == Q))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c == Q))
	*I(p.Add(a, u(l0))) = P
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(e == R))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(c == R))
	S = 1
	if e == S {
		goto v
	}
	T = S
w:
	*I(p.Add(a, v(u(l0))+4)) = T
	return l0
c:
	C = 1
	if e == C {
		goto x
	}
	E = C
y:
	*I(p.Add(a, v(u(l0))+4)) = E
	switch c + 1 {
	case 0:
		goto z
	default:
	case 2:
		G = 3
		goto A
	}
	if l4 != 0 {
		goto B
	}
	F = 1
C:
	G = F
A:
	H = G
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = H
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(c != K))
	L = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(c != L))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(e != L))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(e != K))
	return l0
d:
	q = 1
	goto h
f:
	n = 3
	goto g
i:
	s = 3
	goto j
x:
	E = 3
	goto y
z:
	H = 1
	goto D
B:
	F = 3
	goto C
q:
	P = 1
	goto u
s:
	N = 3
	goto t
v:
	T = 3
	goto w
m:
	V = 3
	goto n
o:
	W = V
	goto p
}
func Fn40865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h j
	var d, c, U, V, W, X, k, l, n, o, q, r, Y, s, e, t i
	var Z, aa, w, f, x, ab, y, z, A, C, D, E, F, G, H, K i
	var L, N, O, P, Q, g, R, ac, S, T i
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	c = *I(p.Add(a, v(u(l3))+188))
	U = *I(p.Add(a, v(u(l3))+164))
	V = *I(p.Add(a, v(u(l3))+168))
	if U|V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l3)))
	if W != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	X = i(*B(p.Add(a, v(u(l3))+153)))
	if X != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch c + 1 {
	case 0:
		goto d
	default:
	case 2:
		l = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	k = 1
g:
	l = k
e:
	n = l
h:
	o = 1
	if d == o {
		goto i
	}
	q = o
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = q
	*I(p.Add(a, v(u(l0))+12)) = n
	r = l3 + 8
	Y = m.G0
	s = 32
	e = Y - s
	m.G0 = e
	t = e + 16
	Fn29839(m, l1, t)
	a = m.M
	Fn29877(m, r, e)
	a = m.M
	Z = Fn29840(m, t, e)
	a = m.M
	m.G0 = e + s
	*B(p.Add(a, v(u(l0))+8)) = b(Z)
	aa = m.G0
	w = 32
	f = aa - w
	m.G0 = f
	x = f + 16
	Fn29839(m, l2, x)
	a = m.M
	Fn29877(m, r, f)
	a = m.M
	ab = Fn29840(m, x, f)
	a = m.M
	m.G0 = f + w
	y = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(d != y))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(c != y))
	*B(p.Add(a, v(u(l0))+10)) = b(ab)
	return l0
a:
	g = 1
	*I(p.Add(a, v(u(l0))+4)) = g
	R = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(d == R))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c == R))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(d == g))
	ac = base.B2i32(c == g)
	*B(p.Add(a, v(u(l0))+9)) = b(ac)
	if c == g {
		goto k
	}
	S = g
l:
	if l4 != 0 {
		goto m
	}
	T = 1
n:
	*I(p.Add(a, u(l0))) = T
	return l0
b:
	switch c + 1 {
	case 0:
		goto o
	default:
	case 2:
		K = 3
		goto p
	}
	if l4 != 0 {
		goto q
	}
	H = 1
r:
	K = H
p:
	L = K
s:
	N = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(d == N))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c == N))
	*I(p.Add(a, u(l0))) = L
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(d == O))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(c == O))
	P = 1
	if d == P {
		goto t
	}
	Q = P
u:
	*I(p.Add(a, v(u(l0))+4)) = Q
	return l0
c:
	z = 1
	if d == z {
		goto v
	}
	A = z
w:
	*I(p.Add(a, v(u(l0))+4)) = A
	switch c + 1 {
	case 0:
		goto x
	default:
	case 2:
		D = 3
		goto y
	}
	if l4 != 0 {
		goto z
	}
	C = 1
A:
	D = C
y:
	E = D
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = E
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(c != F))
	G = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(c != G))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(d != G))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d != F))
	return l0
d:
	n = 1
	goto h
f:
	k = 3
	goto g
i:
	q = 3
	goto j
v:
	A = 3
	goto w
x:
	E = 1
	goto B
z:
	C = 3
	goto A
o:
	L = 1
	goto s
q:
	H = 3
	goto r
t:
	Q = 3
	goto u
k:
	S = 3
	goto l
m:
	T = S
	goto n
}
func Fn41384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h j
	var d, c, U, V, W, X, k, l, n, o, q, r, Y, s, e, t i
	var Z, aa, w, f, x, ab, y, z, A, C, D, E, F, G, H, K i
	var L, N, O, P, Q, g, R, ac, S, T i
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 208, 4)))
	c = *I(p.Add(a, v(u(l3))+204))
	U = *I(p.Add(a, v(u(l3))+180))
	V = *I(p.Add(a, v(u(l3))+184))
	if U|V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l3)))
	if W != 2 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 2
	X = i(*B(p.Add(a, v(u(l3))+169)))
	if X != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 2
	switch c + 1 {
	case 0:
		goto d
	default:
	case 2:
		l = 3
		goto e
	}
	if l4 != 0 {
		goto f
	}
	k = 1
g:
	l = k
e:
	n = l
h:
	o = 1
	if d == o {
		goto i
	}
	q = o
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = q
	*I(p.Add(a, v(u(l0))+12)) = n
	r = l3 + 8
	Y = m.G0
	s = 32
	e = Y - s
	m.G0 = e
	t = e + 16
	Fn29839(m, l1, t)
	a = m.M
	Fn29839(m, r, e)
	a = m.M
	Z = Fn29840(m, t, e)
	a = m.M
	m.G0 = e + s
	*B(p.Add(a, v(u(l0))+8)) = b(Z)
	aa = m.G0
	w = 32
	f = aa - w
	m.G0 = f
	x = f + 16
	Fn29839(m, l2, x)
	a = m.M
	Fn29839(m, r, f)
	a = m.M
	ab = Fn29840(m, x, f)
	a = m.M
	m.G0 = f + w
	y = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(base.B2i32(d != y))
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(c != y))
	*B(p.Add(a, v(u(l0))+10)) = b(ab)
	return l0
a:
	g = 1
	*I(p.Add(a, v(u(l0))+4)) = g
	R = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(d == R))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c == R))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(d == g))
	ac = base.B2i32(c == g)
	*B(p.Add(a, v(u(l0))+9)) = b(ac)
	if c == g {
		goto k
	}
	S = g
l:
	if l4 != 0 {
		goto m
	}
	T = 1
n:
	*I(p.Add(a, u(l0))) = T
	return l0
b:
	switch c + 1 {
	case 0:
		goto o
	default:
	case 2:
		K = 3
		goto p
	}
	if l4 != 0 {
		goto q
	}
	H = 1
r:
	K = H
p:
	L = K
s:
	N = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))) = b(base.B2i32(d == N))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(c == N))
	*I(p.Add(a, u(l0))) = L
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(base.B2i32(d == O))
	*B(p.Add(a, v(u(l0))+9)) = b(base.B2i32(c == O))
	P = 1
	if d == P {
		goto t
	}
	Q = P
u:
	*I(p.Add(a, v(u(l0))+4)) = Q
	return l0
c:
	z = 1
	if d == z {
		goto v
	}
	A = z
w:
	*I(p.Add(a, v(u(l0))+4)) = A
	switch c + 1 {
	case 0:
		goto x
	default:
	case 2:
		D = 3
		goto y
	}
	if l4 != 0 {
		goto z
	}
	C = 1
A:
	D = C
y:
	E = D
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 2
	*I(p.Add(a, v(u(l0))+12)) = E
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))) = b(base.B2i32(c != F))
	G = -1
	*B(p.Add(a, v(u(l0))+21)) = b(base.B2i32(c != G))
	*B(p.Add(a, v(u(l0))+11)) = b(base.B2i32(d != G))
	*B(p.Add(a, v(u(l0))+8)) = b(base.B2i32(d != F))
	return l0
d:
	n = 1
	goto h
f:
	k = 3
	goto g
i:
	q = 3
	goto j
v:
	A = 3
	goto w
x:
	E = 1
	goto B
z:
	C = 3
	goto A
o:
	L = 1
	goto s
q:
	H = 3
	goto r
t:
	Q = 3
	goto u
k:
	S = 3
	goto l
m:
	T = S
	goto n
}
func Fn41578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, f, h, Q, R, c, x, y, g, z, A, S, B, T i
	var U j
	var C, E, k, l, V, W, X, Y, F, Z, aa, G, n, o, q, e d
	var r, H, s, K, t, ab, w, L, N, ac, O, ad, ae d
	P = m.G0
	b = P - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != h {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10890480
	*J(p.Add(a, v(u(b))+8)) = 249108103268
	*I(p.Add(a, v(u(b))+4)) = 742606
	*I(p.Add(a, u(b))) = 245681
	Fn40312(m, b+28, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = d(0)
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_le(E, C) != 0 {
		B = f
		goto a
	}
	c = f
	k = C
	l = E
	x = f + 16
	y = f + 8
f:
	g = c + 24
	if g == h {
		goto g
	}
	z = c + 40
	A = c + 32
	V = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	F = base.F64_sub(X, Y)
	Z = *D(p.Add(a, v(u(c))+8))
	aa = *D(p.Add(a, v(u(g))+8))
	G = base.F64_sub(Z, aa)
	n = base.F64_add(k, base.F64_sqrt(base.F64_add(base.F64_mul(F, F), base.F64_add(base.F64_mul(G, G), d(0)))))
	q = k
	r = l
	s = V
	t = W
	o = q
	e = r
	H = s
	K = t
h:
	if base.F64_ge(n, e) != 0 {
		goto i
	}
	c = g
	k = n
	l = e
	x = z
	y = A
	goto f
e:
	R = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
b:
	return
c:
	m.G0 = b + 32
	return
a:
	Fn41579(m, B, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto c
g:
	ae = *D(p.Add(a, u(l1)))
	if base.F64_ne(l, ae) != 0 {
		goto c
	}
	B = h + -24
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	w = base.F64_div(base.F64_sub(e, o), base.F64_sub(n, o))
	L = base.F64_sub(d(1), w)
	N = base.F64_add(base.F64_mul(ab, w), base.F64_mul(H, L))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = N
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	O = base.F64_add(base.F64_mul(ac, w), base.F64_mul(K, L))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = O
	Fn41579(m, b, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	ad = *D(p.Add(a, u(l1)))
	q = e
	r = base.F64_add(e, ad)
	s = N
	t = O
	o = q
	e = r
	H = s
	K = t
	goto h
}
func Fn41957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, h, r, c, s, g, d, t, k, l, w, x, y, z, A i
	var B, C, D, e, E, n, F, G, H, K, L, N, O, P, f, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var o, af, ag, ah, ai, aj j
	_ = ad
	q = m.G0
	b = q - 16
	m.G0 = b
	h = Fn9012(m, 408)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	c = Fn41958(m, h, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = o
	*I(p.Add(a, u(c))) = 10893924
	g = c + 352
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = o
	d = Fn9646(m, b+4, 1071258)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = c + 344
	l = Fn41899(m, l1, d, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < B {
		goto f
	}
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
f:
	e = Fn9646(m, b+4, 1062904)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = Fn41899(m, l1, e, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	if l&n != 0 {
		goto b
	}
	f = Fn9646(m, b+4, 140893)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn41898(m, l1, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Y {
		goto j
	}
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
j:
	if R != 0 {
		goto b
	}
	if l != 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 4628996729495093248
k:
	if n != 0 {
		goto b
	}
	*J(p.Add(a, u(g))) = 4631600373029666816
b:
	Fn41959(m, c+8, c+296)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 10893372
	m.G0 = b + 16
	return c
c:
	ae = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, h, 408)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
d:
	return 0
a:
	ac = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	ad = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto c
e:
	x = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < y {
		goto l
	}
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
g:
	G = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < H {
		goto m
	}
	K = *I(p.Add(a, u(e)))
	L = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
i:
	U = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto n
	}
	W = *I(p.Add(a, u(f)))
	X = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
}
func Fn42301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var T, g, N, U, n, F, V, W, o, G, X, Y, q, H, Z, t i
	var aa, ab, ac, ad, ae, af, r, K, ag i
	var c, s, ah, w, x, ai, aj, ak, al, e, am, y, z, an, ao, ap d
	var aq, f, ar, A, B, as, at, au, av, b, O, aw, ax, P, Q, ay d
	var k, R, l, az, C, E, aA, aB, aC, aD, h, aE, aF, aG, aH, S d
	var aI, L d
	var aJ j
	_, _ = ad, ae
	T = m.G0
	g = T - 32
	m.G0 = g
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	U = m.G0
	n = U - 16
	m.G0 = n
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto i
	}
	if u(F) < 1044816030 {
		e = d(1)
		goto a
	}
	ah = Fn11982(m, s, d(0))
	a = m.M
	e = ah
a:
	m.G0 = n + 16
	W = m.G0
	o = W - 16
	m.G0 = o
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto j
	}
	if u(G) < 1044816030 {
		f = d(1)
		goto b
	}
	am = Fn11982(m, c, d(0))
	a = m.M
	f = am
b:
	m.G0 = o + 16
	Y = m.G0
	q = Y - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto k
	}
	if u(H) < 1045430272 {
		b = c
		goto c
	}
	ar = Fn11985(m, c, d(0), 0)
	a = m.M
	b = ar
c:
	m.G0 = q + 16
	switch N {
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
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	k = ay
e:
	if base.F64_le(k, d(1e-10)) == 0 {
		goto p
	}
	t = Fn41819(m, g+16, -20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 412316860524
	*I(p.Add(a, v(u(g))+4)) = 582576
	*I(p.Add(a, u(g))) = 244569
	Fn41820(m, t, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if !(u(F) < 2146435072) {
		e = base.F64_sub(s, s)
		goto a
	}
	V = Fn11984(m, s, n)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	x = *D(p.Add(a, u(n)))
	switch V & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	ai = Fn11982(m, x, w)
	a = m.M
	e = ai
	goto a
t:
	al = Fn11985(m, x, w, 1)
	a = m.M
	e = al
	goto a
s:
	ak = Fn11982(m, x, w)
	a = m.M
	e = base.F64_neg(ak)
	goto a
r:
	aj = Fn11985(m, x, w, 1)
	a = m.M
	e = base.F64_neg(aj)
	goto a
j:
	if !(u(G) < 2146435072) {
		f = base.F64_sub(c, c)
		goto b
	}
	X = Fn11984(m, c, o)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	z = *D(p.Add(a, u(o)))
	switch X & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	an = Fn11982(m, z, y)
	a = m.M
	f = an
	goto b
w:
	aq = Fn11985(m, z, y, 1)
	a = m.M
	f = aq
	goto b
v:
	ap = Fn11982(m, z, y)
	a = m.M
	f = base.F64_neg(ap)
	goto b
u:
	ao = Fn11985(m, z, y, 1)
	a = m.M
	f = base.F64_neg(ao)
	goto b
k:
	if !(u(H) < 2146435072) {
		b = base.F64_sub(c, c)
		goto c
	}
	Z = Fn11984(m, c, q)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	B = *D(p.Add(a, u(q)))
	switch Z & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	as = Fn11985(m, B, A, 1)
	a = m.M
	b = as
	goto c
z:
	av = Fn11982(m, B, A)
	a = m.M
	b = base.F64_neg(av)
	goto c
y:
	au = Fn11985(m, B, A, 1)
	a = m.M
	b = base.F64_neg(au)
	goto c
x:
	at = Fn11982(m, B, A)
	a = m.M
	b = at
	goto c
l:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	k = b
	goto e
m:
	Q = base.F64_neg(b)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = Q
	k = Q
	goto e
o:
	aw = *D(p.Add(a, v(u(l0))+296))
	ax = *D(p.Add(a, v(u(l0))+304))
	P = base.F64_add(base.F64_mul(aw, b), base.F64_mul(e, base.F64_mul(f, ax)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = P
	k = P
	goto e
n:
	O = base.F64_mul(f, e)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = O
	k = O
	goto e
p:
	R = base.F64_div(d(1), k)
	*D(p.Add(a, u(l5))) = R
	l = *D(p.Add(a, u(l2)))
	af = m.G0
	r = af - 16
	m.G0 = r
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto A
	}
	if u(K) < 1045430272 {
		h = l
		goto d
	}
	az = Fn11985(m, l, d(0), 0)
	a = m.M
	h = az
d:
	m.G0 = r + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(f, R), h)
	switch N {
	case 0:
		goto B
	case 1:
		S = e
		goto h
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
E:
	m.G0 = g + 32
	return
g:
	return
q:
	ac = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 10891920
	ad = Fn8971(m, t+8)
	a = m.M
	ae = Fn8959(m, t)
	a = m.M
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto g
A:
	if !(u(K) < 2146435072) {
		h = base.F64_sub(l, l)
		goto d
	}
	ag = Fn11984(m, l, r)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	E = *D(p.Add(a, u(r)))
	switch ag & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	aA = Fn11985(m, E, C, 1)
	a = m.M
	h = aA
	goto d
H:
	aD = Fn11982(m, E, C)
	a = m.M
	h = base.F64_neg(aD)
	goto d
G:
	aC = Fn11985(m, E, C, 1)
	a = m.M
	h = base.F64_neg(aC)
	goto d
F:
	aB = Fn11982(m, E, C)
	a = m.M
	h = aB
	goto d
f:
	*D(p.Add(a, u(l5))) = L
	goto E
h:
	aI = *D(p.Add(a, u(l5)))
	L = base.F64_mul(aI, base.F64_mul(f, S))
	goto f
B:
	S = base.F64_neg(e)
	goto h
D:
	aF = *D(p.Add(a, u(l5)))
	aG = *D(p.Add(a, v(u(l0))+304))
	aH = *D(p.Add(a, v(u(l0))+296))
	L = base.F64_mul(aF, base.F64_sub(base.F64_mul(aG, b), base.F64_mul(base.F64_mul(f, aH), e)))
	goto f
C:
	aE = *D(p.Add(a, u(l5)))
	L = base.F64_mul(b, aE)
	goto f
}
func Fn42428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aJ, K, ai, aK, x, aL, y, X, aM, aN, aO, z, Y, aP, Z, aj i
	var ak, L, A, N, B, aa i
	var O, C, al, am, P, s, aQ, aR, k, l, an, c, ao, t, ap, aq d
	var E, ar, ab, as, at, F, g, aS, Q, R, aT, aU, aV, aW, n, au d
	var aX, S, T, aY, aZ, a0, a1, q, av, aw, U, ax, a2, a3, ay, az d
	var r, e, b, a4, a5, a6, G, a7, ac, h, o, aA, f, aB, w, aC d
	var aD, H, aE, ad, aF, aG, V, a8, ae, W, a9, ba, aH, bb, bc, bd d
	var af, aI, ag, ah j
	aJ = m.G0
	K = aJ - 16
	m.G0 = K
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	switch ai {
	case 0:
		goto l
	case 1:
		U = O
		goto g
	case 2, 3:
		goto m
	default:
		r = O
		e = C
		b = d(0)
	}
d:
	if base.F64_eq(r, r)&base.F64_eq(e, e) != 0 {
		goto n
	}
	h = base.F64_add(e, r)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = h
	ah = base.I64_reinterpret_f64(b)
	B = base.I32_wrap_i64(j(v(ah)>>32)) & 2147483647
	if u(B) < 1072693248 {
		goto o
	}
	if B+-1072693248|base.I32_wrap_i64(ah) != 0 {
		goto p
	}
	V = base.F64_add(base.F64_mul(b, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = V
	aa = l0 + 360
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8)))
	W = base.F64_add(ae, ae)
	a9 = Fn11987(m, W)
	a = m.M
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	aH = base.F64_add(W, W)
	bb = Fn11987(m, aH)
	a = m.M
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	bd = Fn11987(m, base.F64_add(W, aH))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(bc, bd), base.F64_add(base.F64_mul(ba, bb), base.F64_add(ae, base.F64_mul(a8, a9))))
h:
	m.G0 = K + 16
	return
g:
	ax = base.F64_add(base.F64_mul(C, C), base.F64_mul(U, U))
	if base.F64_ne(ax, d(0)) != 0 {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = a2
	goto h
l:
	U = base.F64_neg(O)
	goto g
m:
	al = *D(p.Add(a, v(u(l0))+344))
	am = base.F64_div(C, al)
	P = base.F64_mul(O, al)
	s = Fn33775(m, am, P)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto r
	}
	if base.F64_lt(s, d(1e-10)) != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
		aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aQ
		goto h
	}
	aR = *D(p.Add(a, v(u(l0))+352))
	k = base.F64_div(base.F64_mul(s, d(0.5)), aR)
	af = base.I64_reinterpret_f64(k)
	x = base.I32_wrap_i64(j(v(af)>>32)) & 2147483647
	if u(x) < 1072693248 {
		goto s
	}
	if x+-1072693248|base.I32_wrap_i64(af) != 0 {
		goto t
	}
	F = base.F64_add(base.F64_mul(k, d(1.5707963267948966)), d(7.52316384526264e-37))
f:
	g = base.F64_add(F, F)
	aL = m.G0
	y = aL - 16
	m.G0 = y
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto u
	}
	if u(X) < 1045430272 {
		n = g
		goto b
	}
	aS = Fn11985(m, g, d(0), 0)
	a = m.M
	n = aS
b:
	m.G0 = y + 16
	au = base.F64_mul(am, n)
	aN = *I(p.Add(a, v(u(l0))+384))
	aO = m.G0
	z = aO - 16
	m.G0 = z
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto v
	}
	if u(Y) < 1044816030 {
		q = d(1)
		goto c
	}
	aX = Fn11982(m, g, d(0))
	a = m.M
	q = aX
c:
	m.G0 = z + 16
	if aN != 3 {
		goto w
	}
	av = *D(p.Add(a, v(u(l0))+304))
	aw = *D(p.Add(a, v(u(l0))+296))
	r = base.F64_sub(base.F64_mul(base.F64_mul(s, av), q), base.F64_mul(base.F64_mul(P, aw), n))
	e = au
	b = base.F64_add(base.F64_mul(q, aw), base.F64_div(base.F64_mul(base.F64_mul(P, n), av), s))
	goto d
r:
	return
s:
	if 1071644671 < u(x) {
		goto x
	}
	if u(x+-1048576) < 1044381696 {
		at = k
		goto i
	}
	l = base.F64_mul(k, k)
	F = base.F64_add(base.F64_mul(k, base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), k)
	goto f
t:
	F = base.F64_div(d(0), base.F64_sub(k, k))
	goto f
i:
	F = at
	goto f
x:
	an = d(1)
	c = base.F64_mul(base.F64_sub(an, base.F64_abs(k)), d(0.5))
	ao = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), an))
	t = base.F64_sqrt(c)
	if u(x) < 1072640819 {
		goto y
	}
	ap = base.F64_add(base.F64_mul(t, ao), t)
	ab = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(ap, ap), d(-6.123233995736766e-17)))
z:
	if af < 0 {
		goto A
	}
	as = ab
B:
	at = as
	goto i
y:
	aq = d(0.7853981633974483)
	E = base.F64_reinterpret_i64(base.I64_reinterpret_f64(t) & -4294967296)
	ar = base.F64_div(base.F64_sub(c, base.F64_mul(E, E)), base.F64_add(t, E))
	ab = base.F64_add(base.F64_sub(base.F64_sub(aq, base.F64_add(E, E)), base.F64_sub(base.F64_mul(base.F64_add(t, t), ao), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ar, ar)))), aq)
	goto z
A:
	as = base.F64_neg(ab)
	goto B
u:
	if !(u(X) < 2146435072) {
		n = base.F64_sub(g, g)
		goto b
	}
	aM = Fn11984(m, g, y)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	R = *D(p.Add(a, u(y)))
	switch aM & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	aT = Fn11985(m, R, Q, 1)
	a = m.M
	n = aT
	goto b
E:
	aW = Fn11982(m, R, Q)
	a = m.M
	n = base.F64_neg(aW)
	goto b
D:
	aV = Fn11985(m, R, Q, 1)
	a = m.M
	n = base.F64_neg(aV)
	goto b
C:
	aU = Fn11982(m, R, Q)
	a = m.M
	n = aU
	goto b
v:
	if !(u(Y) < 2146435072) {
		q = base.F64_sub(g, g)
		goto c
	}
	aP = Fn11984(m, g, z)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	T = *D(p.Add(a, u(z)))
	switch aP & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	aY = Fn11982(m, T, S)
	a = m.M
	q = aY
	goto c
H:
	a1 = Fn11985(m, T, S, 1)
	a = m.M
	q = a1
	goto c
G:
	a0 = Fn11982(m, T, S)
	a = m.M
	q = base.F64_neg(a0)
	goto c
F:
	aZ = Fn11985(m, T, S, 1)
	a = m.M
	q = base.F64_neg(aZ)
	goto c
w:
	r = base.F64_mul(s, q)
	e = au
	b = base.F64_div(base.F64_mul(P, n), s)
	goto d
q:
	a3 = *D(p.Add(a, v(u(l0))+336))
	ay = base.F64_sub(d(1), base.F64_div(ax, a3))
	if ai == 1 {
		goto I
	}
	az = ay
J:
	r = U
	e = C
	b = az
	goto d
I:
	az = base.F64_neg(ay)
	goto J
n:
	aI = base.I64_reinterpret_f64(r)
	Z = base.I32_wrap_i64(j(v(aI) >> 32))
	aj = base.I32_wrap_i64(aI)
	if Z+-1072693248|aj == 0 {
		a4 = Fn11980(m, e)
		a = m.M
		h = a4
		goto a
	}
	ak = i(u(Z)>>30) & 2
	ag = base.I64_reinterpret_f64(e)
	L = ak | base.I32_wrap_i64(j(v(ag)>>63))
	A = base.I32_wrap_i64(j(v(ag)>>32)) & 2147483647
	if A|base.I32_wrap_i64(ag) != 0 {
		goto K
	}
	switch L {
	default:
		ac = e
	case 2:
		goto L
	case 3:
		goto M
	}
j:
	h = ac
	goto a
K:
	N = Z & 2147483647
	if N|aj != 0 {
		goto N
	}
	h = base.F64_copysign(d(1.5707963267948966), e)
	goto a
M:
	h = d(-3.141592653589793)
	goto a
L:
	h = d(3.141592653589793)
	goto a
N:
	if N != 2146435072 {
		goto O
	}
	if A == 2146435072 {
		a5 = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826144, 8)))
		h = a5
		goto a
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(L<<3)), 9826176, 8)))
	ac = a7
	goto j
O:
	if A == 2146435072 {
		goto P
	}
	if u(A) <= u(N+67108864) {
		goto Q
	}
P:
	h = base.F64_copysign(d(1.5707963267948966), e)
	goto a
Q:
	if ak == 0 {
		goto R
	}
	if u(A+67108864) < u(N) {
		G = d(0)
		goto S
	}
R:
	a6 = Fn11980(m, base.F64_abs(base.F64_div(e, r)))
	a = m.M
	G = a6
S:
	switch L {
	default:
		ac = G
		goto j
	case 1:
		goto T
	case 2:
		goto U
	case 3:
	}
	h = base.F64_add(base.F64_add(G, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
U:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(G, d(-1.2246467991473532e-16)))
	goto a
T:
	h = base.F64_neg(G)
	goto a
o:
	if 1071644671 < u(B) {
		goto V
	}
	if u(B+-1048576) < 1044381696 {
		aG = b
		goto k
	}
	o = base.F64_mul(b, b)
	V = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), b)
	goto e
p:
	V = base.F64_div(d(0), base.F64_sub(b, b))
	goto e
k:
	V = aG
	goto e
V:
	aA = d(1)
	f = base.F64_mul(base.F64_sub(aA, base.F64_abs(b)), d(0.5))
	aB = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aA))
	w = base.F64_sqrt(f)
	if u(B) < 1072640819 {
		goto W
	}
	aC = base.F64_add(base.F64_mul(w, aB), w)
	ad = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aC, aC), d(-6.123233995736766e-17)))
X:
	if ah < 0 {
		goto Y
	}
	aF = ad
Z:
	aG = aF
	goto k
W:
	aD = d(0.7853981633974483)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(w) & -4294967296)
	aE = base.F64_div(base.F64_sub(f, base.F64_mul(H, H)), base.F64_add(w, H))
	ad = base.F64_add(base.F64_sub(base.F64_sub(aD, base.F64_add(H, H)), base.F64_sub(base.F64_mul(base.F64_add(w, w), aB), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aE, aE)))), aD)
	goto X
Y:
	aF = base.F64_neg(ad)
	goto Z
}
func Fn42439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, c, L, N, O, P, Q, R, k, y, S, T, l, z, U, o i
	var V, W, X, Y, Z, aa, n, A, ab i
	var e, ac, ad, F, ae, q, r, af, ag, ah, ai, f, aj, B, ak, al d
	var C, G, am, b, an, s, t, ao, ap, aq, ar, h, E, as, w, x d
	var at, au, av, aw, g, H d
	var ax j
	_, _ = Y, Z
	K = m.G0
	c = K - 32
	m.G0 = c
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	L = base.AtomicLoad32_8u(m, i(0), i(18374624))
	if L&1 != 0 {
		goto e
	}
	N = Fn8947(m, 18374624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if N == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374616, 8))) = 4609753056924675352
	Fn8949(m, 18374624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
e:
	Q = 0
	ad = *D(p.Add(a, base.MemoryEA(m, 0, 18374616, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(e), ad)), d(1e-10)) == Q {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	if base.F64_lt(e, d(0)) != 0 {
		goto g
	}
	F = d(2)
h:
	H = F
i:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = H
	m.G0 = c + 32
	return
d:
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G0
	k = R - 16
	m.G0 = k
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto k
	}
	if u(y) < 1045430272 {
		f = e
		goto a
	}
	ae = Fn11985(m, e, d(0), 0)
	a = m.M
	f = ae
a:
	m.G0 = k + 16
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	B = d(1)
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	al = Fn9793(m, base.F64_div(base.F64_add(f, B), base.F64_sub(B, f)), ak)
	a = m.M
	C = base.F64_mul(aj, al)
	G = base.F64_div(B, C)
	am = *D(p.Add(a, v(u(l0))+304))
	b = base.F64_mul(ac, am)
	T = m.G0
	l = T - 16
	m.G0 = l
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto l
	}
	if u(z) < 1044816030 {
		h = d(1)
		goto b
	}
	an = Fn11982(m, b, d(0))
	a = m.M
	h = an
b:
	m.G0 = l + 16
	E = base.F64_add(base.F64_mul(base.F64_add(C, G), d(0.5)), h)
	if base.F64_lt(E, d(1e-10)) == 0 {
		goto m
	}
	o = Fn41819(m, c+16, -20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 429496729690
	*I(p.Add(a, v(u(c))+4)) = 572245
	*I(p.Add(a, u(c))) = 245343
	Fn41820(m, o, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto n
	}
	goto j
g:
	F = d(-2)
	goto h
k:
	if !(u(y) < 2146435072) {
		f = base.F64_sub(e, e)
		goto a
	}
	S = Fn11984(m, e, k)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	r = *D(p.Add(a, u(k)))
	switch S & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	af = Fn11985(m, r, q, 1)
	a = m.M
	f = af
	goto a
q:
	ai = Fn11982(m, r, q)
	a = m.M
	f = base.F64_neg(ai)
	goto a
p:
	ah = Fn11985(m, r, q, 1)
	a = m.M
	f = base.F64_neg(ah)
	goto a
o:
	ag = Fn11982(m, r, q)
	a = m.M
	f = ag
	goto a
m:
	aa = m.G0
	n = aa - 16
	m.G0 = n
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto r
	}
	if u(A) < 1045430272 {
		g = b
		goto c
	}
	as = Fn11985(m, b, d(0), 0)
	a = m.M
	g = as
c:
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_add(g, g), E)
	H = base.F64_div(base.F64_sub(C, G), E)
	goto i
l:
	if !(u(z) < 2146435072) {
		h = base.F64_sub(b, b)
		goto b
	}
	U = Fn11984(m, b, l)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	t = *D(p.Add(a, u(l)))
	switch U & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	ao = Fn11982(m, t, s)
	a = m.M
	h = ao
	goto b
u:
	ar = Fn11985(m, t, s, 1)
	a = m.M
	h = ar
	goto b
t:
	aq = Fn11982(m, t, s)
	a = m.M
	h = base.F64_neg(aq)
	goto b
s:
	ap = Fn11985(m, t, s, 1)
	a = m.M
	h = base.F64_neg(ap)
	goto b
n:
	X = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	Y = Fn8971(m, o+8)
	a = m.M
	Z = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto d
r:
	if !(u(A) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	ab = Fn11984(m, b, n)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	x = *D(p.Add(a, u(n)))
	switch ab & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	at = Fn11985(m, x, w, 1)
	a = m.M
	g = at
	goto c
x:
	aw = Fn11982(m, x, w)
	a = m.M
	g = base.F64_neg(aw)
	goto c
w:
	av = Fn11985(m, x, w, 1)
	a = m.M
	g = base.F64_neg(av)
	goto c
v:
	au = Fn11982(m, x, w)
	a = m.M
	g = au
	goto c
}
func Fn42464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, e, F, P, c, Q, l, k, r, R, S, T, U, V, W, X i
	var Y, Z, n, z, aa, ab, o, A, ac, ad, q, B, ae i
	var f, G, H, K, b, af, s, t, ag, ah, ai, aj, g, ak, w, x d
	var al, am, an, ao, h, ap, aq, C, ar, as, at, au, L, av, N, E d
	var aw, ax, ay, az, y, aA d
	var aB, aC, aD j
	_, _, _ = U, V, X
	O = m.G0
	e = O - 64
	m.G0 = e
	F = Fn9012(m, 368)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	c = Fn41958(m, F, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10934556
	l = e + 24
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	G = base.F64_mul(f, f)
	H = base.F64_mul(f, G)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(f, d(-0.005696614583333333)), d(0.3645833333333333)), H)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8))) = base.F64_mul(base.F64_mul(f, H), d(0.3076171875))
	*D(p.Add(a, v(u(l))+16)) = base.F64_mul(G, base.F64_sub(d(0.46875), base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.007120768229166667)), d(0.013020833333333334)))))
	K = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(l))+8)) = base.F64_mul(f, base.F64_sub(d(0.75), K))
	*D(p.Add(a, u(l))) = base.F64_sub(d(1), base.F64_mul(f, base.F64_add(K, d(0.25))))
	k = c + 296
	base.MemoryCopy(m, k, e+24, i(40))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	if base.F64_ne(b, d(0)) != 0 {
		goto g
	}
	r = Fn41819(m, e+24, -55)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 369367187641
	*I(p.Add(a, v(u(e))+12)) = 562654
	*I(p.Add(a, v(u(e))+8)) = 247864
	Fn41820(m, r, e+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = m.G0
	n = Z - 16
	m.G0 = n
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto i
	}
	if u(z) < 1045430272 {
		g = b
		goto a
	}
	af = Fn11985(m, b, d(0), 0)
	a = m.M
	g = af
a:
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = g
	ab = m.G0
	o = ab - 16
	m.G0 = o
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto j
	}
	if u(A) < 1044816030 {
		h = d(1)
		goto b
	}
	ak = Fn11982(m, b, d(0))
	a = m.M
	h = ak
b:
	m.G0 = o + 16
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
	C = base.F64_mul(g, g)
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	as = *D(p.Add(a, v(u(k))+24))
	at = *D(p.Add(a, v(u(k))+16))
	au = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 8))) = base.F64_sub(base.F64_mul(ap, aq), base.F64_mul(base.F64_mul(g, h), base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, ar), as)), at)), au)))
	*I(p.Add(a, u(c))) = 10934092
	L = d(1)
	av = *D(p.Add(a, v(u(c))+32))
	N = base.F64_div(L, base.F64_sub(L, base.F64_mul(av, base.F64_mul(g, g))))
	E = base.F64_sqrt(N)
	ad = m.G0
	q = ad - 16
	m.G0 = q
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto k
	}
	if u(B) < 1044381696 {
		y = b
		goto c
	}
	aw = Fn11988(m, b, d(0), 0)
	a = m.M
	y = aw
c:
	m.G0 = q + 16
	*D(p.Add(a, v(u(c))+336)) = base.F64_div(E, y)
	aA = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 8))) = base.F64_div(d(1), base.F64_mul(E, base.F64_mul(base.F64_mul(N, base.F64_mul(E, aA)), d(6))))
	m.G0 = e + 64
	return c
d:
	Y = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, F, 368)
	a = m.M
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
f:
	return 0
e:
	W = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	X = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto d
h:
	T = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10891920
	U = Fn8971(m, r+8)
	a = m.M
	V = Fn8959(m, r)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto e
i:
	if !(u(z) < 2146435072) {
		g = base.F64_sub(b, b)
		goto a
	}
	aa = Fn11984(m, b, n)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	t = *D(p.Add(a, u(n)))
	switch aa & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	ag = Fn11985(m, t, s, 1)
	a = m.M
	g = ag
	goto a
n:
	aj = Fn11982(m, t, s)
	a = m.M
	g = base.F64_neg(aj)
	goto a
m:
	ai = Fn11985(m, t, s, 1)
	a = m.M
	g = base.F64_neg(ai)
	goto a
l:
	ah = Fn11982(m, t, s)
	a = m.M
	g = ah
	goto a
j:
	if !(u(A) < 2146435072) {
		h = base.F64_sub(b, b)
		goto b
	}
	ac = Fn11984(m, b, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch ac & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	al = Fn11982(m, x, w)
	a = m.M
	h = al
	goto b
q:
	ao = Fn11985(m, x, w, 1)
	a = m.M
	h = ao
	goto b
p:
	an = Fn11982(m, x, w)
	a = m.M
	h = base.F64_neg(an)
	goto b
o:
	am = Fn11985(m, x, w, 1)
	a = m.M
	h = base.F64_neg(am)
	goto b
k:
	if !(u(B) < 2146435072) {
		y = base.F64_sub(b, b)
		goto c
	}
	ae = Fn11984(m, b, q)
	a = m.M
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	az = Fn11988(m, ax, ay, ae&1)
	a = m.M
	y = az
	goto c
}
func Fn42849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, ak, al, am, E, F, an, ao, ap, aq, q, aa, ar, as, t, at d
	var au, av, aw, G, ax, ab, ac, ay, az, h, k, e, S, f, ad, ae d
	var aA, aB, af, ag, T, H, aC, aD, b, aE, I, K, aF, aG, aH, aI d
	var l, aJ, aK, L, N, aL, aM, aN, aO, g, c, aP, O, P, aQ, aR d
	var aS, aT, n, aU, aV, aW, Q, R, aX, aY, aZ, a0, r, ah, a1, a2 d
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, w, U, bc, bd, x, V, be i
	var s, y, ai, bf, z, W, bg, bh, A, X, bi, bj, B, Y, bk, bl i
	var C, Z, bm i
	var aj j
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a3 = base.AtomicLoad32_8u(m, i(0), i(18376064))
	if a3&1 != 0 {
		goto j
	}
	a4 = Fn8947(m, 18376064)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto g
	}
	if a4 == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376056, 8))) = 4605249457297304856
	Fn8949(m, 18376064)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
j:
	a7 = base.AtomicLoad32_8u(m, i(0), i(18376080))
	if a7&1 != 0 {
		goto k
	}
	a8 = Fn8947(m, 18376080)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto g
	}
	if a8 == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18376072, 8))) = 4609753056924675352
	Fn8949(m, 18376080)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto g
	}
k:
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	bb = m.G0
	w = bb - 16
	m.G0 = w
	U = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(U) {
		goto m
	}
	if u(U) < 1045430272 {
		q = o
		goto a
	}
	am = Fn11985(m, o, d(0), 0)
	a = m.M
	q = am
a:
	m.G0 = w + 16
	aa = *D(p.Add(a, v(u(l0))+328))
	ar = *D(p.Add(a, v(u(l0))+336))
	as = *D(p.Add(a, base.MemoryEA(m, 0, 18376056, 8)))
	t = base.F64_add(base.F64_mul(o, d(0.5)), as)
	bd = m.G0
	x = bd - 16
	m.G0 = x
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto n
	}
	if u(V) < 1044381696 {
		G = t
		goto h
	}
	at = Fn11988(m, t, d(0), 0)
	a = m.M
	G = at
h:
	m.G0 = x + 16
	ax = Fn9793(m, G, aa)
	a = m.M
	ab = d(1)
	ac = base.F64_mul(q, al)
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	az = Fn9793(m, base.F64_div(base.F64_sub(ab, ac), base.F64_add(ac, ab)), ay)
	a = m.M
	h = base.F64_mul(base.F64_mul(ar, ax), az)
	aj = base.I64_reinterpret_f64(h)
	s = base.I32_wrap_i64(j(v(aj)>>32)) & 2147483647
	if u(s) < 1141899264 {
		goto o
	}
	if base.F64_ne(h, h) != 0 {
		T = h
		goto i
	}
	H = base.F64_copysign(d(1.5707963267948966), h)
l:
	aC = *D(p.Add(a, v(u(l0))+312))
	aD = *D(p.Add(a, base.MemoryEA(m, 0, 18376072, 8)))
	b = base.F64_sub(base.F64_add(H, H), aD)
	bf = m.G0
	z = bf - 16
	m.G0 = z
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto p
	}
	if u(W) < 1045430272 {
		l = b
		goto b
	}
	aE = Fn11985(m, b, d(0), 0)
	a = m.M
	l = aE
b:
	m.G0 = z + 16
	aJ = *D(p.Add(a, v(u(l0))+304))
	bh = m.G0
	A = bh - 16
	m.G0 = A
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto q
	}
	if u(X) < 1044816030 {
		g = d(1)
		goto c
	}
	aK = Fn11982(m, b, d(0))
	a = m.M
	g = aK
c:
	m.G0 = A + 16
	c = base.F64_mul(ak, aa)
	bj = m.G0
	B = bj - 16
	m.G0 = B
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto r
	}
	if u(Y) < 1044816030 {
		n = d(1)
		goto d
	}
	aP = Fn11982(m, c, d(0))
	a = m.M
	n = aP
d:
	m.G0 = B + 16
	aU = *D(p.Add(a, v(u(l0))+320))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	bl = m.G0
	C = bl - 16
	m.G0 = C
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto s
	}
	if u(Z) < 1045430272 {
		r = c
		goto e
	}
	aW = Fn11985(m, c, d(0), 0)
	a = m.M
	r = aW
e:
	m.G0 = C + 16
	ah = base.F64_div(base.F64_mul(aV, aU), base.F64_add(base.F64_mul(n, base.F64_mul(aJ, g)), base.F64_add(base.F64_mul(aC, l), d(1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(r, base.F64_mul(g, ah))
	a1 = *D(p.Add(a, v(u(l0))+304))
	a2 = *D(p.Add(a, v(u(l0))+312))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(ah, base.F64_sub(base.F64_mul(l, a1), base.F64_mul(n, base.F64_mul(g, a2))))
	return
g:
	return
m:
	if !(u(U) < 2146435072) {
		q = base.F64_sub(o, o)
		goto a
	}
	bc = Fn11984(m, o, w)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	F = *D(p.Add(a, u(w)))
	switch bc & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	an = Fn11985(m, F, E, 1)
	a = m.M
	q = an
	goto a
v:
	aq = Fn11982(m, F, E)
	a = m.M
	q = base.F64_neg(aq)
	goto a
u:
	ap = Fn11985(m, F, E, 1)
	a = m.M
	q = base.F64_neg(ap)
	goto a
t:
	ao = Fn11982(m, F, E)
	a = m.M
	q = ao
	goto a
n:
	if !(u(V) < 2146435072) {
		G = base.F64_sub(t, t)
		goto h
	}
	be = Fn11984(m, t, x)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	aw = Fn11988(m, au, av, be&1)
	a = m.M
	G = aw
	goto h
i:
	H = T
	goto l
o:
	if 1071382527 < u(s) {
		goto w
	}
	if 1044381696 <= u(s) {
		e = h
		y = -1
		goto f
	}
	T = h
	goto i
f:
	S = base.F64_mul(e, e)
	f = base.F64_mul(S, S)
	ad = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ae = base.F64_mul(S, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(s) {
		goto x
	}
	H = base.F64_sub(e, base.F64_mul(e, base.F64_add(ad, ae)))
	goto l
w:
	k = base.F64_abs(h)
	if 1072889855 < u(s) {
		goto y
	}
	if 1072037887 < u(s) {
		goto z
	}
	e = base.F64_div(base.F64_add(base.F64_add(k, k), d(-1)), base.F64_add(k, d(2)))
	y = 0
	goto f
y:
	if 1073971199 < u(s) {
		goto A
	}
	e = base.F64_div(base.F64_add(k, d(-1.5)), base.F64_add(base.F64_mul(k, d(1.5)), d(1)))
	y = 2
	goto f
z:
	e = base.F64_div(base.F64_add(k, d(-1)), base.F64_add(k, d(1)))
	y = 1
	goto f
A:
	e = base.F64_div(d(-1), k)
	y = 3
	goto f
x:
	ai = y << 3
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 9826080, 8)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 9826112, 8)))
	af = base.F64_sub(aA, base.F64_sub(base.F64_sub(base.F64_mul(e, base.F64_add(ad, ae)), aB), e))
	if aj < 0 {
		goto B
	}
	ag = af
C:
	T = ag
	goto i
B:
	ag = base.F64_neg(af)
	goto C
p:
	if !(u(W) < 2146435072) {
		l = base.F64_sub(b, b)
		goto b
	}
	bg = Fn11984(m, b, z)
	a = m.M
	I = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	K = *D(p.Add(a, u(z)))
	switch bg & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	aF = Fn11985(m, K, I, 1)
	a = m.M
	l = aF
	goto b
F:
	aI = Fn11982(m, K, I)
	a = m.M
	l = base.F64_neg(aI)
	goto b
E:
	aH = Fn11985(m, K, I, 1)
	a = m.M
	l = base.F64_neg(aH)
	goto b
D:
	aG = Fn11982(m, K, I)
	a = m.M
	l = aG
	goto b
q:
	if !(u(X) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	bi = Fn11984(m, b, A)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	N = *D(p.Add(a, u(A)))
	switch bi & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	aL = Fn11982(m, N, L)
	a = m.M
	g = aL
	goto c
I:
	aO = Fn11985(m, N, L, 1)
	a = m.M
	g = aO
	goto c
H:
	aN = Fn11982(m, N, L)
	a = m.M
	g = base.F64_neg(aN)
	goto c
G:
	aM = Fn11985(m, N, L, 1)
	a = m.M
	g = base.F64_neg(aM)
	goto c
r:
	if !(u(Y) < 2146435072) {
		n = base.F64_sub(c, c)
		goto d
	}
	bk = Fn11984(m, c, B)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	P = *D(p.Add(a, u(B)))
	switch bk & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	aQ = Fn11982(m, P, O)
	a = m.M
	n = aQ
	goto d
L:
	aT = Fn11985(m, P, O, 1)
	a = m.M
	n = aT
	goto d
K:
	aS = Fn11982(m, P, O)
	a = m.M
	n = base.F64_neg(aS)
	goto d
J:
	aR = Fn11985(m, P, O, 1)
	a = m.M
	n = base.F64_neg(aR)
	goto d
s:
	if !(u(Z) < 2146435072) {
		r = base.F64_sub(c, c)
		goto e
	}
	bm = Fn11984(m, c, C)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	R = *D(p.Add(a, u(C)))
	switch bm & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	aX = Fn11985(m, R, Q, 1)
	a = m.M
	r = aX
	goto e
O:
	a0 = Fn11982(m, R, Q)
	a = m.M
	r = base.F64_neg(a0)
	goto e
N:
	aZ = Fn11985(m, R, Q, 1)
	a = m.M
	r = base.F64_neg(aZ)
	goto e
M:
	aY = Fn11982(m, R, Q)
	a = m.M
	r = aY
	goto e
}
func Fn43547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, q, r, s, t, w, e, x, y, z, A, B i
	var C, D, f, E, F, c, G, H, K, L, N, g, O, d, P, Q i
	var R, h i
	var T j
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch l {
	case 0:
		h = 0
		goto d
	case 1, 2:
		goto e
	case 3, 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	default:
	}
a:
	h = 1
d:
	m.G0 = b + 96
	return h
j:
	d = b + 80
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto k
	}
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
k:
	goto a
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l1
	if N < 0 {
		goto l
	}
	g = l0 + 4
m:
	*I(p.Add(a, v(u(b))+64)) = g
	Fn52178(m, 3564, 0, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	Fn7959(m, b+80, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = i(*S(p.Add(a, v(u(l0))+16)))
	Fn7959(m, b+80, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(b))+80))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	*I(p.Add(a, v(u(b))+48)) = l1
	if D < 0 {
		goto n
	}
	f = b + 80
o:
	*I(p.Add(a, v(u(b))+52)) = f
	Fn52178(m, 3563, 0, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto j
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	*I(p.Add(a, v(u(b))+36)) = w
	if t < 0 {
		goto p
	}
	e = l0 + 4
q:
	*I(p.Add(a, v(u(b))+32)) = e
	Fn52178(m, 3560, 0, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
h:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = q
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn52178(m, 3562, 0, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	*I(p.Add(a, u(b))) = l1
	Fn52178(m, 3561, 0, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return 0
p:
	e = s
	goto q
c:
	F = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = b + 80
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto r
	}
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
n:
	f = C
	goto o
l:
	g = L
	goto m
}
func Fn43604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, c, y, d, ag, z, j, A, ah, C, D, E, F, G, k, l i
	var H, J, n, K, ai, L, N, O, P, Q, o, q, R, S, r, T i
	var aj, ak, al, U, am, an, e, s, g, V, W, ao, X, Y, Z, ap i
	var aa, ab, t, h, w, x, ac, ad, ae, f i
	af = m.G0
	c = af - 1552
	m.G0 = c
	if l2 != 0 {
		goto g
	}
	y = 17708548
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if d == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ag&255 == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	j = l1
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if A == 126 {
		goto j
	}
	if A != 47 {
		goto c
	}
	e = l1
d:
	s = 1
	g = Fn9478(m, e)
	a = m.M
	if g == 0 {
		f = s
		goto a
	}
	V = e + g
	W = V + -1
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if ao == 10 {
		goto k
	}
	t = g
e:
	h = l0
	w = e
	x = t
l:
	if x == 0 {
		goto m
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ac)
	ad = 1
	if ac == 0 {
		goto f
	}
	h = h + ad
	w = w + ad
	x = x + -1
	goto l
a:
	m.G0 = c + 1552
	return f
f:
	f = 0
	goto a
b:
	if l1 == 0 {
		goto f
	}
	e = l1
	goto d
g:
	y = 17708544
	goto h
c:
	C = c + 528
	D = 0
	E = i(*B(p.Add(a, u(d))))
	if E == D {
		n = D
		goto n
	}
	F = 0
	G = E
	k = d
o:
	if G&255 == 47 {
		goto p
	}
	l = F
q:
	H = k + 1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if J != 0 {
		F = l
		G = J
		k = H
		goto o
	}
	n = l
n:
	if n != 0 {
		goto r
	}
	K = 0
s:
	ai = Fn52068(m, C, d, d+K)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = ai - C
	L = c + 16
	N = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if O == N {
		r = N
		goto t
	}
	P = 0
	Q = O
	o = l1
u:
	if Q&255 == 47 {
		goto v
	}
	q = P
w:
	R = o + 1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if S != 0 {
		P = q
		Q = S
		o = R
		goto u
	}
	r = q
t:
	if r != 0 {
		goto x
	}
	T = 0
y:
	aj = Fn52068(m, L, l1, l1+T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = aj - L
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ak == 0 {
		e = l1
		goto d
	}
	al = *I(p.Add(a, v(u(c))+8))
	U = c + 1040
	am = Fn52070(m, U, l1+al, c+528, 9359917, 68)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto z
	}
	if am != 0 {
		e = U
		goto d
	}
	f = 1
	goto a
j:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if ah != 47 {
		goto c
	}
	if z != 0 {
		j = z
		goto i
	}
	goto c
p:
	l = k
	goto q
r:
	K = n - d + 1
	goto s
v:
	q = o
	goto w
x:
	T = r - l1 + 1
	goto y
z:
	return 0
k:
	X = 0
	*B(p.Add(a, u(W))) = b(X)
	Y = g + -1
	if Y == X {
		f = s
		goto a
	}
	Z = V + -2
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if ap != 13 {
		t = Y
		goto e
	}
	aa = 0
	*B(p.Add(a, u(Z))) = b(aa)
	ab = g + -2
	if ab == aa {
		f = s
		goto a
	}
	t = ab
	goto e
m:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ae)
	f = ae
	goto a
}
func Fn44033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, r, s, K, L, N, O, aB, P, Q, t, aC, R, w, n i
	var aD, l, x, S, aE, T, aF, y, z, aG, aH, V, aI, aJ, aK, aL i
	var aM, A, aN, aO, aP, aQ, aR, aS, W, X, Y, Z, aT, aa, ab, ac i
	var ad, ae, aU, d, af, C, aV, g, e, aW, f, ag, aX, aY, ah, aZ i
	var a0, ai, a1, a2, aj, a3, a4, ak, a5, a6, al, a7, a8, am, an, a9 i
	var ba, D, ao, o, E, ap, F, bb, bc, aq, ar, as, at i
	var au, av, aw, bd, be, bf, bg, bh, G, bi, ax, ay, az, q, bj j
	aA = m.G0
	c = aA - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = l2 + 19
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4))) = s
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		w = s
		n = r
		goto c
	}
	if L != 255 {
		goto f
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17711176, 4)))
	aB = *I(p.Add(a, v(u(l0))+24))
	P = base.B2i32(O != N) & base.B2i32(aB == 3)
	if P != 0 {
		goto g
	}
	Q = N
h:
	*I(p.Add(a, u(K))) = Q
	if P != 1 {
		w = s
		n = r
		goto c
	}
f:
	*I(p.Add(a, v(u(l0))+32)) = 0
	t = *I(p.Add(a, v(u(l0))+40))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	R = aC + 4
	*I(p.Add(a, v(u(t))+24)) = R
	w = R
	n = t
c:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	if au == 0 {
		goto i
	}
	*J(p.Add(a, v(u(n))+32)) = au + base.I64_extend_i32_u(w)
i:
	aD = m.G0
	l = aD - 16
	m.G0 = l
	x = *I(p.Add(a, v(u(l0))+40))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	if av != 0 {
		q = av
		goto a
	}
	aw = 0
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if bd != aw {
		q = aw
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if S != 0 {
		y = x
		z = S
		goto j
	}
	aE = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	if T == 0 {
		goto d
	}
	aF = *I(p.Add(a, v(u(l0))+40))
	y = aF
	z = T
j:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(z+i(k[2]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8))) = bf
	aG = *I(p.Add(a, v(u(l0))+40))
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	q = bg
a:
	m.G0 = l + 16
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = u(q)
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(aK)
	aM = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 4))) = aM
	A = *I(p.Add(a, v(u(l0))+40))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 4))) = aN
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 4))) = u(bj)
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 2))) = h(aO)
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, j) i)(m, l1, c, 19)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+44))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if X == 0 {
		goto b
	}
	if X != 255 {
		goto k
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17711176, 4)))
	aT = *I(p.Add(a, v(u(l0))+24))
	aa = base.B2i32(Z != Y) & base.B2i32(aT == 3)
	if aa != 0 {
		goto l
	}
	ab = Y
m:
	*I(p.Add(a, u(W))) = ab
	if aa != 1 {
		goto b
	}
k:
	ac = *I(p.Add(a, v(u(l0))+40))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 2))))
	if ad&1 == 0 {
		goto b
	}
	ae = ad & 65534
	*H(p.Add(a, v(u(ac))+40)) = h(ae)
	*H(p.Add(a, v(u(c))+17)) = h(ae)
b:
	aU = *I(p.Add(a, v(u(l0))+32))
	if c != 0 {
		goto n
	}
	at = 0
o:
	*I(p.Add(a, v(u(l0))+32)) = at
	m.G0 = c + 32
	return aR
g:
	Q = O
	goto h
d:
	aH = Fn9091(m, l, 0)
	a = m.M
	if aH != 0 {
		goto d
	}
	V = *I(p.Add(a, v(u(l0))+40))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	G = 1000000
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	ax = bh*G + bi
	ay = base.I64_div_u_s(ax, G)
	az = base.I64_extend32_s(ay)
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = ax - ay*G
	q = az
	goto a
e:
	return 0
l:
	ab = Z
	goto m
n:
	d = c
	af = 19
	C = aU ^ -1
p:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	g = 255
	e = 2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u((aV^C)&g<<(uint(e)%32))), 14736624, 4)))
	f = 8
	ag = aW ^ i(u(C)>>(uint(f)%32))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u((aX^ag)&g<<(uint(e)%32))), 14736624, 4)))
	ah = i(u(ag)>>(uint(f)%32)) ^ aY
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u((aZ^ah)&g<<(uint(e)%32))), 14736624, 4)))
	ai = i(u(ah)>>(uint(f)%32)) ^ a0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u((a1^ai)&g<<(uint(e)%32))), 14736624, 4)))
	aj = i(u(ai)>>(uint(f)%32)) ^ a2
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u((a3^aj)&g<<(uint(e)%32))), 14736624, 4)))
	ak = i(u(aj)>>(uint(f)%32)) ^ a4
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u((a5^ak)&g<<(uint(e)%32))), 14736624, 4)))
	al = i(u(ak)>>(uint(f)%32)) ^ a6
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+6)), 0, 1))))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u((a7^al)&g<<(uint(e)%32))), 14736624, 4)))
	am = i(u(al)>>(uint(f)%32)) ^ a8
	an = 7
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+an)), 0, 1))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u((a9^am)&g<<(uint(e)%32))), 14736624, 4)))
	D = i(u(am)>>(uint(f)%32)) ^ ba
	ao = d + f
	o = af + -8
	if u(an) < u(o) {
		d = ao
		af = o
		C = D
		goto p
	}
	if o == 0 {
		as = D
		goto q
	}
	E = ao
	ap = o
	F = D
r:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u((bb^F)&255<<2)), 14736624, 4)))
	aq = bc ^ i(u(F)>>8)
	ar = ap + -1
	if ar != 0 {
		E = E + 1
		ap = ar
		F = aq
		goto r
	}
	as = aq
q:
	at = as ^ -1
	goto o
}
func Fn44082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var k, w, x, l, f, y, n, o, z, c, e, A, C, q, D, E i
	var F, G, K, L, r, g, s, t, N, O i
	var d, P j
	k = 0
	w = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 2))) = h(k)
	*J(p.Add(a, v(u(l0))+72)) = d
	*I(p.Add(a, v(u(l0))+64)) = k
	*I(p.Add(a, v(u(l0))+56)) = 4
	*J(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = l1
	*I(p.Add(a, u(l0))) = 10997512
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	if l2 != 0 {
		l = l2
		goto a
	}
	x = Fn9478(m, l1)
	a = m.M
	l = x
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = l3
	*I(p.Add(a, v(u(l0))+100)) = l4
	*I(p.Add(a, v(u(l0))+96)) = l
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = f
	*I(p.Add(a, v(u(l0))+144)) = f
	*J(p.Add(a, v(u(l0))+136)) = 8589934595
	*I(p.Add(a, v(u(l0))+124)) = f
	y = 1
	*B(p.Add(a, v(u(l0))+120)) = b(y)
	*I(p.Add(a, v(u(l0))+116)) = f
	*I(p.Add(a, v(u(l0))+112)) = 11001448
	*I(p.Add(a, u(l0))) = 11001408
	*J(p.Add(a, v(u(l0))+104)) = l3
	*I(p.Add(a, v(u(l0))+92)) = l1
	*I(p.Add(a, v(u(l0))+156)) = l0 + 88
	n = l0 + 40
	*I(p.Add(a, v(u(l0))+152)) = n
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	*I(p.Add(a, v(u(l0))+128)) = o
	*I(p.Add(a, v(u(l0))+60)) = o
	if l2 != 0 {
		c = l2
		goto b
	}
	z = Fn9478(m, l1)
	a = m.M
	c = z
b:
	*I(p.Add(a, v(u(l0))+100)) = l4
	*I(p.Add(a, v(u(l0))+96)) = c
	if l4&2 != 0 {
		goto c
	}
	r = l4
	g = n
	s = l1
d:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))) = b(base.B2i32(s != t))
	if r&4 == t {
		goto e
	}
	N = i(*H(p.Add(a, v(u(g))+40)))
	O = N | 64
	*H(p.Add(a, v(u(g))+40)) = h(O)
e:
	return l0
c:
	e = Fn52206(m, c+1, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, e, l1, c)
h:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 1))) = b(G)
g:
	*I(p.Add(a, v(u(l0))+92)) = e
	K = *I(p.Add(a, v(u(l0))+100))
	L = *I(p.Add(a, v(u(l0))+152))
	r = K
	g = L
	s = e
	goto d
f:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 11011844
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if q == 0 {
		goto i
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))))
	if D != 1 {
		goto j
	}
	Fn9058(m, q)
	a = m.M
j:
	*I(p.Add(a, v(u(l0))+116)) = 0
i:
	*I(p.Add(a, u(l0))) = 10997512
	E = i(*B(p.Add(a, v(u(l0))+100)))
	if E&2 == 0 {
		goto k
	}
	F = *I(p.Add(a, v(u(l0))+92))
	Fn9058(m, F)
	a = m.M
k:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return 0
}
func Fn44188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, g, A, X, Y, C, Z, aa, c, ab, ac, n, D, E, ad, ae i
	var o, af, q, ag, ah, ai, F, G, aj, ak, al, am, an, r, d, K i
	var L, s, ao, ap, aq, e, ar, as, t, at, w, N, l, O, au, x i
	var P, y, av, aw, ax, ay, az, aA, Q i
	var aB, f, R, S, T, z, U, V j
	_, _ = aj, az
	W = m.G0
	g = W - 400
	m.G0 = g
	A = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+-12)), 0, 4)))
	C = l0 + Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 136, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	c = Fn52206(m, Z<<(uint(A)%32)+aa+42, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		Q = A
		goto d
	}
	ac = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-12)), 0, 4)))
	D = l0 + n
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 96, 4)))
	if E != 0 {
		goto e
	}
	r = n
	d = c
b:
	K = l0 + r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 92, 4)))
	if L == 0 {
		e = d
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	if s == 0 {
		e = d
		goto c
	}
	if s == 0 {
		goto f
	}
	base.MemoryCopy(m, d, L, s)
f:
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-12)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ap)), 144, 4)))
	e = d + aq
c:
	ar = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 1019417, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+7)), 0, 4))) = as
	aB = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aB
	f = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))))
	t = e + 10
	at = m.G0
	w = at - 16
	m.G0 = w
	if !(-1 < f) {
	}
	N = Fn65655(m, w+15, f)
	a = m.M
	l = t + N
	if N&1 != 0 {
		goto g
	}
	x = l
	T = f
h:
	if u(x) <= u(t) {
		goto i
	}
	P = x
	z = T
j:
	y = P + -2
	U = 100
	V = base.I64_div_u_s(z, U)
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(z-V*U)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))) = h(av)
	if u(t) < u(y) {
		P = y
		z = V
		goto j
	}
i:
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aw)
	m.G0 = w + 16
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i, i) i)(m, l1, c, l-c, 15060140)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Q = ar
d:
	m.G0 = g + 400
	return Q
a:
	return 0
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 4)))
	if ad == 0 {
		r = n
		d = c
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	o = Fn44141(m, ae, g, E, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = c + 4
	ag = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 1521667, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ah)
	ai = *I(p.Add(a, k[16]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ai
	if o == ag {
		goto k
	}
	base.MemoryCopy(m, q, g, o)
k:
	F = q + o
	G = F + 2
	aj = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 1536774, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ak)
	al = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))) = h(al)
	am = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+-12)), 0, 4)))
	r = an
	d = G
	goto b
g:
	O = l + -1
	R = 10
	S = base.I64_div_u_s(f, R)
	au = base.I32_wrap_i64(f-S*R) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(au)
	x = O
	T = S
	goto h
}
func Fn44830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, E, F, G, k, H, J, K, c, L, l, f, N i
	var n, o, g, q, e, h, O, r, P, Q, R, S, b, j, T, U i
	var s, t, V, w, W, d, X, x, Y, y, z i
	_, _, _ = L, U, X
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if B <= -1 {
		goto a
	}
	k = l1 + 4
e:
	H = Fn44829(m, l0, 16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	L = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l == 0 {
		z = c
		goto h
	}
	f = l1 + 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto i
	}
	n = f
j:
	o = l0 + 8
	g = n
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto l
	}
	h = e
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < e {
		goto n
	}
	r = O
o:
	if h != r {
		b = e
		j = q
		goto p
	}
	P = Fn44829(m, l0, h<<1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, v(u(l0))+4))
	b = S
	j = R
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	U = base.B2i32(b < 0)
	if b < 0 {
		goto r
	}
	s = o
s:
	if b < 0 {
		goto t
	}
	t = b
u:
	if b < 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
w:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+t<<2)), 0, 4))) = V
q:
	w = g + 4
	W = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	x = f
y:
	Y = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto z
	}
	y = d
A:
	if w != x+y<<2 {
		g = w
		goto k
	}
	z = d
h:
	if z < 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return l0
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = G
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(C <= -1) {
		k = l1 + 4
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, D)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	l = K
	goto g
i:
	n = N
	goto j
l:
	h = q
	goto m
n:
	r = 16
	goto o
r:
	s = T
	goto s
t:
	t = j
	goto u
v:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto w
x:
	x = W
	goto y
z:
	y = Y
	goto A
B:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn44833(m *base.Module, l0 int32) int32 {
	var Q u
	a := m.M
	var R, e, l, S, T, V, W, X, Y, x, Z, n, aa, y, z, o i
	var d, A, q, ab, r, C, g, D, ac, ad, E, F, ae, af, ag, ah i
	var ai, aj, ak, al, G, h, f, am, H, s, K, t, an, ao, ap, L i
	var N, w, O, aq, ar, as, P, at, c i
	var au j
	_, _, _ = ag, aj, ao
	R = m.G0
	e = R - 112
	m.G0 = e
	l = l0 + 1792
	S = Fn26103(m, l0, 64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if W != 61 {
		goto c
	}
h:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 1))))
	if X&1 == 0 {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if Y != 1 {
		goto c
	}
	x = 0
	Fn52178(m, 1778, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = e + 112
	return c
c:
	n = 0
	aa = *I(p.Add(a, v(u(l0))+1024))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	switch y + -52 {
	case 0, 2:
		c = n
		goto a
	case 1:
		goto i
	default:
	}
	if y == 61 {
		c = n
		goto a
	}
i:
	z = 0
	o = *I(p.Add(a, v(u(l0))+1024))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if d != 0 {
		g = z
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if A != 0 {
		goto j
	}
	g = 1
d:
	if d == 35 {
		goto e
	}
	if d == 79 {
		goto e
	}
	D = 2
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d<<(uint(D)%32))), 17905328, 1))))
	if (base.B2i32(d == 77)|(base.B2i32(d == 31)|base.B2i32(d == 144)|g)|base.B2i32(d != 117)&i(u(ac&4)>>(uint(D)%32)))&1 == 0 {
		E = z
		goto k
	}
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	E = base.B2i32(ad == 0)
k:
	if E != 0 {
		c = n
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F != 3 {
		goto l
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	ag = Fn9559(m, af+4, ae)
	a = m.M
	ah = 0
	ai = *I(p.Add(a, k[13]))
	aj = Fn44961(m, l, ai, e+16, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = 0
	G = *I(p.Add(a, k[14]))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(al)
	h = G + 4
m:
	Q++
	if Q&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	H = 0
	s = f & 2147483647
	if s == 1 {
		goto n
	}
	K = f + -1
o:
	if s == 2147483647 {
		goto p
	}
	t = K
q:
	an = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(f), base.Ui32(t)))
	if f != an {
		goto m
	}
	if t != 0 {
		goto f
	}
	if am != 0 {
		goto r
	}
	if -1 < f {
		goto f
	}
r:
	ao = Fn9368(m, h, s)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = e + 16
	Fn52178(m, 1837, 0, e)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		c = 1
		goto a
	}
b:
	return 0
j:
	q = A
s:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 436, 4)))
	r = base.B2i32(ab < 6)
	if r == 0 {
		g = r
		goto d
	}
	C = *I(p.Add(a, v(u(q))+4))
	if C != 0 {
		q = C
		goto s
	}
	g = r
	goto d
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1856, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1860, 1))))
	if N != 0 {
		goto t
	}
	w = 0
u:
	if F != 1 {
		goto g
	}
	O = 0
	if N^1|base.B2i32(L == O) == O {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6544, 4)))
	if aq == 0 {
		goto v
	}
g:
	c = base.B2i32(w != 0)
	goto a
n:
	K = H
	goto o
p:
	t = H
	goto q
t:
	w = L
	goto u
v:
	if w != 0 {
		c = 1
		goto a
	}
	ar = Fn44725(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	P = 2
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6856, 8)))
	if au&9223372036854775807 == 0 {
		c = P
		goto a
	}
	Fn44718(m, ar, l0, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[18]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[19]))), 0, 8))) = 0
	c = P
	goto a
}
func Fn44914(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var x, o, k, l, n, q, c, y, N, O, r, P, z, Q, R, S i
	var A, T, V, e, W, s, X, C, D, f, E, g, F, Y, Z, t i
	var aa, G, ab, ac, ad, ae, h, w, af, d i
	var H, K, L, ag, ah, ai, aj j
	_, _ = R, ac
	x = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = -1
	*B(p.Add(a, v(u(l0))+84)) = b(x)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if k == x {
		d = o
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if l2 < H {
		q = o
		c = k
		L = H
		goto b
	}
	l = k
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if n == 0 {
		goto g
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if l2 < K {
		goto h
	}
	l = n
	goto f
a:
	*I(p.Add(a, u(l1))) = d
	return
b:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if l2 <= ag {
		f = q
		E = c
		goto c
	}
	if L <= l3 {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if N == 0 {
		goto d
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 1))))
	if O != 0 {
		goto d
	}
	r = y + 4
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if P&15 != 0 {
		goto j
	}
	z = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(z), base.Ui32(i(10))))
	if Q == z {
		goto k
	}
j:
	R = Fn9547(m, r, 0)
	a = m.M
k:
	S = 1
	*B(p.Add(a, v(u(l4))+4)) = b(S)
d:
	A = *I(p.Add(a, v(u(l0))+76))
	if A != 0 {
		e = A
		goto l
	}
	Fn44907(m, l0, 8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto m
	}
	V = *I(p.Add(a, v(u(l0))+76))
	e = V
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(l0))+76)) = W
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = ah
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = X
	*J(p.Add(a, u(e))) = l3
	*J(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(s))+16)) = e
	d = s + 16
	goto a
h:
	q = l + 16
	c = n
	L = K
	goto b
g:
	d = l + 16
	goto a
c:
	g = E
n:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if l3 < ai {
		goto o
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if Y != 0 {
		goto p
	}
	h = g
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	af = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(h))+16)) = af
	*I(p.Add(a, v(u(l0))+76)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = w
	if w != 0 {
		g = w
		goto n
	}
	d = f
	goto a
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l2
	C = c + 16
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if D == 0 {
		d = C
		goto a
	}
	f = C
	E = D
	goto c
m:
	return
o:
	aj = *J(p.Add(a, u(g)))
	if l3 <= aj {
		d = f
		goto a
	}
	*J(p.Add(a, u(g))) = l3
	d = f
	goto a
p:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 1))))
	if Z != 0 {
		h = g
		goto e
	}
	t = F + 4
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aa&15 != 0 {
		goto q
	}
	G = 0
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if ab == G {
		goto r
	}
q:
	ac = Fn9547(m, t, 0)
	a = m.M
r:
	ad = 1
	*B(p.Add(a, v(u(l4))+4)) = b(ad)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = ae
	goto e
}
func Fn45072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, aK, aL, aa, b, aM, aN, y, aO, N, aP, ab, aQ, z, aR, ac i
	var aS, ad, f, O, A, P, C, ae, af, h, ag, e, o, D, ah, aT i
	var q, ai, r, aU, s, aj, ak, t, aV, w, al, am, an, x, aW, ao i
	var g, c, d, aX, E, Q, aY, ap, aq, ar, R, T, F, k, l, G i
	var as, aZ, at, n, U, V, W, au, av, aw, ax, ay, X, az, aA, H i
	var a0, J, a1, aB, a2, aC, a3, a4, a5, a6, a7, a8, a9, K, ba, aD i
	var bb, aE, bc, L, bd, aF, be, aG, aH, aI, bf, Y, Z i
	var bg j
	_, _, _, _, _, _ = aO, aR, a1, a3, ba, bd
	aJ = m.G0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aL < 0 {
		goto j
	}
	aa = l1
k:
	b = Fn9646(m, l0, aa)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	aO = base.B2i32(y < 0)
	if y < 0 {
		goto l
	}
	N = y
m:
	if N == 0 {
		goto b
	}
	aP = *I(p.Add(a, u(b)))
	if y < 0 {
		goto n
	}
	ab = b
o:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	aR = base.B2i32(z < 0)
	if z < 0 {
		goto p
	}
	ac = z
q:
	aS = *I(p.Add(a, u(l2)))
	if z < 0 {
		goto r
	}
	ad = l2
s:
	f = ac
	O = N
	A = ab
	P = ad
	C = 0
t:
	if f == 0 {
		H = C
		goto f
	}
	ae = O - C
	if ae < f {
		goto b
	}
	af = A + O
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	ag = ae
	e = A + C
u:
	o = ag - f
	D = o + 1
	ah = 0
	if e&3 == ah {
		goto g
	}
	if D == 0 {
		goto g
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aT != h&255 {
		goto v
	}
	k = e
	l = D
c:
	G = k
	as = l
w:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aZ != h&255 {
		goto x
	}
	n = G
y:
	if n == 0 {
		goto b
	}
	U = 0
	if f == U {
		X = U
		goto h
	}
	V = n
	W = P
	au = f
z:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if av != aw {
		goto A
	}
	ax = 1
	ay = au + -1
	if ay != 0 {
		V = V + ax
		W = W + ax
		au = ay
		goto z
	}
	X = U
h:
	if X == 0 {
		goto B
	}
	az = n + 1
	aA = af - az
	if f <= aA {
		ag = aA
		e = az
		goto u
	}
b:
	return
j:
	aa = aK
	goto k
e:
	return
l:
	N = aN
	goto m
n:
	ab = aP
	goto o
p:
	ac = aQ
	goto q
r:
	ad = aS
	goto s
f:
	if H == -1 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	a1 = base.B2i32(J < 0)
	if J < 0 {
		goto C
	}
	aB = l3
D:
	a2 = *I(p.Add(a, v(u(l3))+4))
	if J < 0 {
		goto E
	}
	aC = J
F:
	a3 = Fn7943(m, b, H, f, aB, aC)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto G
	}
	a9 = *I(p.Add(a, v(u(l2))+4))
	K = i(*S(p.Add(a, v(u(l2))+11)))
	ba = base.B2i32(K < 0)
	if K < 0 {
		goto H
	}
	aD = K
I:
	bb = *I(p.Add(a, u(l2)))
	if K < 0 {
		goto J
	}
	aE = l2
K:
	bc = *I(p.Add(a, u(b)))
	L = i(*S(p.Add(a, v(u(b))+11)))
	bd = base.B2i32(L < 0)
	if L < 0 {
		goto L
	}
	aF = b
M:
	be = *I(p.Add(a, v(u(l3))+4))
	aG = i(*S(p.Add(a, v(u(l3))+11)))
	if aG < 0 {
		goto N
	}
	aH = aG
O:
	aI = aH + H
	bf = *I(p.Add(a, v(u(b))+4))
	if L < 0 {
		goto P
	}
	Y = L
Q:
	if u(aI) <= u(Y) {
		f = aD
		O = Y
		A = aF
		P = aE
		C = aI
		goto t
	}
	goto b
B:
	if n == af {
		goto b
	}
	H = n - A
	goto f
d:
	n = 0
	goto y
a:
	if g == 0 {
		goto d
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aX == h&255 {
		T = c
		F = d
		goto i
	}
	if u(d) < 4 {
		T = c
		F = d
		goto i
	}
	E = c
	Q = d
R:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ap = aY ^ h&255*16843009
	aq = -2139062144
	if (16843008-ap|ap)&aq != aq {
		k = E
		l = Q
		goto c
	}
	ar = E + 4
	R = Q + -4
	if 3 < u(R) {
		E = ar
		Q = R
		goto R
	}
	T = ar
	F = R
i:
	if F == 0 {
		goto d
	}
	k = T
	l = F
	goto c
g:
	g = base.B2i32(D != ah)
	c = e
	d = D
	goto a
v:
	Z = 0
	q = o + Z
	ai = base.B2i32(q != Z)
	r = e + 1
	if r&3 == Z {
		g = ai
		c = r
		d = q
		goto a
	}
	if q == 0 {
		g = ai
		c = r
		d = q
		goto a
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aU == h&255 {
		k = r
		l = q
		goto c
	}
	s = o + -1
	aj = 0
	ak = base.B2i32(s != aj)
	t = e + 2
	if t&3 == aj {
		g = ak
		c = t
		d = s
		goto a
	}
	if s == 0 {
		g = ak
		c = t
		d = s
		goto a
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aV == h&255 {
		k = t
		l = s
		goto c
	}
	w = o + -2
	al = 0
	am = base.B2i32(w != al)
	an = 3
	x = e + an
	if x&an == al {
		g = am
		c = x
		d = w
		goto a
	}
	if w == 0 {
		g = am
		c = x
		d = w
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aW == h&255 {
		k = x
		l = w
		goto c
	}
	ao = o + -3
	g = base.B2i32(ao != 0)
	c = e + 4
	d = ao
	goto a
x:
	at = as + -1
	if at != 0 {
		G = G + 1
		as = at
		goto w
	}
	goto d
A:
	X = av - aw
	goto h
G:
	a5 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = aJ
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < a6 {
		goto S
	}
	a7 = *I(p.Add(a, u(b)))
	a8 = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto e
C:
	aB = a0
	goto D
E:
	aC = a2
	goto F
H:
	aD = a9
	goto I
J:
	aE = bb
	goto K
L:
	aF = bc
	goto M
N:
	aH = be
	goto O
P:
	Y = bf
	goto Q
}
func Fn45083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, E, F, G, k, H, J, K, c, L, l, f, N i
	var n, o, g, q, e, h, O, r, P, Q, R, S, b, j, T, U i
	var s, t, V, w, W, d, X, x, Y, y, z i
	_, _, _ = L, U, X
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if B <= -1 {
		goto a
	}
	k = l1 + 4
e:
	H = Fn45082(m, l0, 32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	L = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l == 0 {
		z = c
		goto h
	}
	f = l1 + 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto i
	}
	n = f
j:
	o = l0 + 8
	g = n
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto l
	}
	h = e
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < e {
		goto n
	}
	r = O
o:
	if h != r {
		b = e
		j = q
		goto p
	}
	P = Fn45082(m, l0, h<<1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, v(u(l0))+4))
	b = S
	j = R
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	U = base.B2i32(b < 0)
	if b < 0 {
		goto r
	}
	s = o
s:
	if b < 0 {
		goto t
	}
	t = b
u:
	if b < 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
w:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+t<<2)), 0, 4))) = V
q:
	w = g + 4
	W = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	x = f
y:
	Y = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto z
	}
	y = d
A:
	if w != x+y<<2 {
		g = w
		goto k
	}
	z = d
h:
	if z < 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return l0
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = G
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(C <= -1) {
		k = l1 + 4
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, D)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	l = K
	goto g
i:
	n = N
	goto j
l:
	h = q
	goto m
n:
	r = 32
	goto o
r:
	s = T
	goto s
t:
	t = j
	goto u
v:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto w
x:
	x = W
	goto y
z:
	y = Y
	goto A
B:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn45101(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, g, e, x, y, h, k, l, z, n, c, o, q, r, s i
	var A i
	var f, d, C, D, E, F j
	_ = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, u(l0))) = 11014072
	*I(p.Add(a, v(u(l0))+4)) = 14814388
	*I(p.Add(a, v(u(l0))+8)) = l0 + 4
	t = Fn45102(m, l0+52)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = f
	*J(p.Add(a, v(u(l0))+100)) = 4398046512128
	g = 18399584
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+92)) = g
	e = 0
	*I(p.Add(a, v(u(l0))+88)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = f
	*J(p.Add(a, v(u(l0))+132)) = f
	*I(p.Add(a, v(u(l0))+120)) = 4192
	*I(p.Add(a, v(u(l0))+140)) = l0 + 144
	*B(p.Add(a, v(u(l0))+128)) = b(e)
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17901656, 4)))
	*I(p.Add(a, v(u(l0))+124)) = x
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18381552, 1))))
	if y != 0 {
		h = 1
	} else {
		h = -1
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(h))
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4))), u(k))
	*I(p.Add(a, v(u(l0))+48)) = k
	l = 16
	z = m.G0
	n = 32
	c = z - n
	o = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	q = c + l
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	r = 24
	s = c + r
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	C = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8))) = C
	D = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = D
	E = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = E
	F = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = F
	A = 1
	*B(p.Add(a, v(u(l0))+128)) = b(A)
	return l0
}
func Fn45725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, E, F, G, k, H, J, K, c, L, l, f, N i
	var n, o, g, q, e, h, O, r, P, Q, R, S, b, j, T, U i
	var s, t, V, w, W, d, X, x, Y, y, z i
	_, _, _ = L, U, X
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A < 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if B <= -1 {
		goto a
	}
	k = l1 + 4
e:
	H = Fn45753(m, l0, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	L = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	l = c
g:
	if l == 0 {
		z = c
		goto h
	}
	f = l1 + 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c < 0 {
		goto i
	}
	n = f
j:
	o = l0 + 8
	g = n
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto l
	}
	h = e
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < e {
		goto n
	}
	r = O
o:
	if h != r {
		b = e
		j = q
		goto p
	}
	P = Fn45753(m, l0, h<<1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto q
	}
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, v(u(l0))+4))
	b = S
	j = R
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	U = base.B2i32(b < 0)
	if b < 0 {
		goto r
	}
	s = o
s:
	if b < 0 {
		goto t
	}
	t = b
u:
	if b < 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
w:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+t<<2)), 0, 4))) = V
q:
	w = g + 4
	W = *I(p.Add(a, v(u(l1))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto x
	}
	x = f
y:
	Y = *I(p.Add(a, v(u(l1))+12))
	if d < 0 {
		goto z
	}
	y = d
A:
	if w != x+y<<2 {
		g = w
		goto k
	}
	z = d
h:
	if z < 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 0
	return l0
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = G
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if !(C <= -1) {
		k = l1 + 4
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, D)
	a = m.M
	goto a
c:
	return l0
b:
	return 0
f:
	l = K
	goto g
i:
	n = N
	goto j
l:
	h = q
	goto m
n:
	r = 4
	goto o
r:
	s = T
	goto s
t:
	t = j
	goto u
v:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto w
x:
	x = W
	goto y
z:
	y = Y
	goto A
B:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto c
}
func Fn45987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, c, b, s, t, w, x, d, y, g, z, h, A, B, C, D i
	var E, e, F, k, G, l, H, J, K, L, N, f, O, n, P, o i
	var Q, R, T, U, V, W, X, Y, q, Z, aa, ab, ac, ad, ae, af i
	var ag, ah i
	var ai j
	_, _, _, _, _, _, _ = y, F, O, T, X, ae, ag
	r = m.G0
	c = r - 144
	m.G0 = c
	b = Fn15420(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn9639(m, b, 1519905, 13)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	g = l2
d:
	z = *I(p.Add(a, v(u(l2))+4))
	if d < 0 {
		goto e
	}
	h = d
f:
	A = Fn9639(m, t, g, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9639(m, A, 1520566, 10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	F = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	k = l1 + 20
h:
	G = *I(p.Add(a, v(u(l1))+24))
	if e < 0 {
		goto i
	}
	l = e
j:
	H = Fn9639(m, C, k, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9639(m, H, 1409169, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 43, 1))))
	O = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	n = l1 + 32
l:
	P = *I(p.Add(a, v(u(l1))+36))
	if f < 0 {
		goto m
	}
	o = f
n:
	Q = Fn9639(m, K, n, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn9639(m, Q, 1409169, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15195(m, l0, b+4, c+143)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = q
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+Z)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9686584
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < ab {
		goto o
	}
	ac = *I(p.Add(a, v(u(b))+36))
	ad = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
o:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	ae = Fn8423(m, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn8075(m, b+56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.G0 = c + 144
	return
a:
	W = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn15421(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
b:
	return
c:
	g = x
	goto d
e:
	h = z
	goto f
g:
	k = E
	goto h
i:
	l = G
	goto j
k:
	n = N
	goto l
m:
	o = P
	goto n
}
func Fn46699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, q, r, s, h, t, w, x, d, y, z, A, c, B i
	var C, k, D, E, F, G, H, J, l, n, K, L, N, O, P, Q i
	var R, T, U, V, W, e, X, Y, f, Z, aa i
	var ab, ac, ad j
	_, _ = V, Z
	o = m.G0
	b = o - 64
	m.G0 = b
	g = Fn46700(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-148)), 0, 4)))
	h = l1 + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	ab = m.T0[w].(func(*base.Module, i) j)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	base.MemoryFill(m, b+8, i(0), i(40))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = y
	*I(p.Add(a, v(u(d))+184)) = b + 4
	*I(p.Add(a, u(b))) = 0
	z = Fn46898(m, d, ab, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = *I(p.Add(a, u(b)))
	if z|base.B2i32(c == 0) != 0 {
		f = 1
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+-48)), 0, 4)))
	k = c + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn46688(m, b+52, l0, 420401, 5, l1, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if l < 0 {
		goto g
	}
	n = l
h:
	if n != 0 {
		goto i
	}
	e = 1
d:
	X = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < X {
		f = e
		goto c
	}
	Y = *I(p.Add(a, v(u(b))+52))
	Fn9058(m, Y)
	a = m.M
	f = e
c:
	Z = Fn46843(m, b+4)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 64
		return f
	}
a:
	return 0
b:
	U = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = Fn46843(m, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	if K == 0 {
		goto j
	}
	L = Fn46745(m, l0, g, b+52, l1, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = L
	goto d
g:
	n = J
	goto h
f:
	e = O
	goto d
e:
	Q = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < R {
		goto k
	}
	T = *I(p.Add(a, v(u(b))+52))
	Fn9058(m, T)
	a = m.M
k:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
j:
	O = Fn46734(m, b+52, l1, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn46836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, c, H, r, J, K, L, N, O, P, s, Q, R, S, t i
	var T, g, w, e, x, U, y, d, z, V, h, W, A, X, Y, B i
	var Z, aa, C, k, D, ab, l, ac, ad, ae, af, E, f, ag, n, o i
	var F, ah, ai, q, aj, ak, al, am, an, ao, ap i
	var aq, ar j
	_, _ = aj, ao
	G = m.G0
	b = G - 64
	m.G0 = b
	c = Fn46828(m, b+16, l0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	r = Fn48507(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn47144(m, c, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = Fn48507(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	t = m.T0[S].(func(*base.Module, i) i)(m, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = c + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if w == 0 {
		goto e
	}
	e = w
	x = g
h:
	U = Fn25398(m, e+16, t)
	a = m.M
	y = base.I32_extend8_s(U)
	if y < 0 {
		goto i
	}
	d = e
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(u(y)>>29)&4)), 0, 4)))
	if z != 0 {
		e = z
		x = d
		goto h
	}
	if d == g {
		goto e
	}
	V = Fn25398(m, t, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(V) {
		h = d
		goto k
	}
e:
	h = g
k:
	if h != c+16 {
		goto l
	}
	A = 0
m:
	X = Fn47146(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		q = 1
		goto f
	}
	B = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	Z = Fn48002(m, A, B, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(b))+12))
	if Z != 0 {
		n = 1
		o = C
		goto n
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = k
	if k != 0 {
		goto o
	}
	f = 0
d:
	ag = *I(p.Add(a, v(u(b))+12))
	n = f
	o = ag
n:
	F = 0
	*I(p.Add(a, v(u(b))+12)) = F
	if o == F {
		q = n
		goto f
	}
	ah = Fn47998(m, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	Fn9018(m, ah, 12)
	a = m.M
	q = n
f:
	aj = Fn46829(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	m.G0 = b + 64
	return q
c:
	return 0
a:
	an = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = Fn46829(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto c
i:
	d = x
	goto j
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	A = W
	goto m
b:
	al = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
o:
	D = k
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = m.T0[ab].(func(*base.Module, i, i) i)(m, l1, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if l != 0 {
		f = l
		goto d
	}
	ad = *I(p.Add(a, v(u(b))+12))
	ae = Fn47997(m, ad, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+8))
	if E == 0 {
		f = l
		goto d
	}
	D = E
	goto p
g:
	f = 1
	goto d
	goto g
}
func Fn46934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, n, d, g, e, o, q, h, r, f, s, t, w, x i
	var y, z, A, C, D, E, F, G, H i
	var K, L j
	_, _, _ = l, y, E
	k = m.G0
	c = k - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 0
	*I(p.Add(a, v(u(c))+56)) = 11027476
	*J(p.Add(a, v(u(c))+72)) = 1
	*J(p.Add(a, v(u(c))+60)) = 8589934593
	l = Fn12400(m, c+80, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 16044116
	*I(p.Add(a, v(u(c))+8)) = l0
	base.MemoryFill(m, c+12, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+52)) = q
	*I(p.Add(a, v(u(l0))+184)) = c + 8
	*I(p.Add(a, v(u(c))+4)) = e
	*B(p.Add(a, v(u(c))+3)) = b(e)
	*B(p.Add(a, v(u(c))+2)) = b(e)
	h = Fn46935(m, l0, c+56, c+4, c+3, c+2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	s = i(*B(p.Add(a, v(u(c))+3)))
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(c))+2)))
	if t&1 != 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	Fn46936(m, c+8, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	*I(p.Add(a, v(u(d))+1764)) = g
	E = Fn46843(m, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+56)) = 11027476
	G = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, H)
	a = m.M
e:
	m.G0 = c + 96
	return h
b:
	A = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 11027476
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < C {
		goto f
	}
	D = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, D)
	a = m.M
f:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
d:
	return 0
c:
	x = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = g
	y = Fn46843(m, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn47842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, e, r, l, s, t, f, w, x, n, y, z, A, C, g i
	var o, D, E, F, G, H, d, K, L, N, O, P, Q, h, R, T i
	var V, k, W, X, Y, Z, aa i
	var ab, ac j
	_, _, _, _ = t, A, P, aa
	q = m.G0
	c = q - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 219
	*I(p.Add(a, v(u(c))+56)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(c))+52)) = e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if r&15 != 0 {
		goto e
	}
	l = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if s == l {
		goto f
	}
e:
	t = Fn9547(m, e, 0)
	a = m.M
f:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027476
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-148)), 0, 4)))
	n = l2 + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, n, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		d = f
		goto b
	}
	o = Fn46846(m, g+64, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == g+68 {
		d = f
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	d = H
b:
	*I(p.Add(a, v(u(c))+8)) = 11027476
	K = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < K {
		goto g
	}
	L = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, L)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	Fn46849(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	m.T0[T].(func(*base.Module, i))(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 11027536
	k = 1
	*B(p.Add(a, v(u(d))+80)) = b(k)
	*B(p.Add(a, v(u(d))+32)) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(k)
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if -1 < W {
		goto j
	}
	X = *I(p.Add(a, v(u(d))+100))
	Fn9058(m, X)
	a = m.M
j:
	*I(p.Add(a, v(u(d))+40)) = 11027476
	Y = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < Y {
		goto k
	}
	Z = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, Z)
	a = m.M
k:
	Fn9018(m, d, 128)
	a = m.M
h:
	aa = Fn9550(m, e)
	a = m.M
	m.G0 = c + 64
	return
c:
	O = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn12971(m, c+52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
d:
	return
a:
	E = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < F {
		goto l
	}
	G = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, G)
	a = m.M
l:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
}
func Fn47864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, e, r, l, s, t, f, w, x, n, y, z, A, C, g i
	var o, D, E, F, G, H, d, K, L, N, O, P, Q, h, R, T i
	var V, k, W, X, Y, Z, aa i
	var ab, ac j
	_, _, _, _ = t, A, P, aa
	q = m.G0
	c = q - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 219
	*I(p.Add(a, v(u(c))+56)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(c))+52)) = e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if r&15 != 0 {
		goto e
	}
	l = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if s == l {
		goto f
	}
e:
	t = Fn9547(m, e, 0)
	a = m.M
f:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027476
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-148)), 0, 4)))
	n = l2 + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, n, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		d = f
		goto b
	}
	o = Fn46846(m, g+64, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == g+68 {
		d = f
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	d = H
b:
	*I(p.Add(a, v(u(c))+8)) = 11027476
	K = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < K {
		goto g
	}
	L = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, L)
	a = m.M
g:
	if d == 0 {
		goto h
	}
	Fn46849(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	m.T0[T].(func(*base.Module, i))(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 11027536
	k = 1
	*B(p.Add(a, v(u(d))+80)) = b(k)
	*B(p.Add(a, v(u(d))+32)) = b(k)
	*B(p.Add(a, v(u(d))+8)) = b(k)
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if -1 < W {
		goto j
	}
	X = *I(p.Add(a, v(u(d))+100))
	Fn9058(m, X)
	a = m.M
j:
	*I(p.Add(a, v(u(d))+40)) = 11027476
	Y = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < Y {
		goto k
	}
	Z = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, Z)
	a = m.M
k:
	Fn9018(m, d, 128)
	a = m.M
h:
	aa = Fn9550(m, e)
	a = m.M
	m.G0 = c + 64
	return
c:
	O = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn12971(m, c+52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
d:
	return
a:
	E = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027476
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < F {
		goto l
	}
	G = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, G)
	a = m.M
l:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
}
func Fn48919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, o, q, e, r, s, t, w, x, f, y, z, A, C, D i
	var E, g, F, G, H, K, L, N, O, P, Q, R, T, U, V, h i
	var W, X, Y, Z, aa, ab, ac, k, l, n i
	var ad, ae, af, ag, ah, ai, aj j
	_ = V
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11061968
	c = Fn48790(m, l0, 11061388, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 11061292
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11061100
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = q
	e = c + 40
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 51, 1))))
	if r < 0 {
		goto d
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ad
	k = 48
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4))) = s
e:
	f = c + 52
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 63, 1))))
	if y < 0 {
		goto f
	}
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = ae
	l = 60
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = z
g:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(E)
	g = c + 68
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 79, 1))))
	if F < 0 {
		goto h
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1+68)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = af
	n = 76
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 4))) = G
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = l2
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, v(u(c))+80)) = aj
	return c
a:
	return 0
b:
	U = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	V = 11061388
	h = *I(p.Add(a, base.MemoryEA(m, 11061388, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h+-24)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 11061388, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 4))) = X
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-20)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, 11061388, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 4))) = aa
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, ac)
	a = m.M
j:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
d:
	t = *I(p.Add(a, v(u(l1))+40))
	w = *I(p.Add(a, v(u(l1))+44))
	Fn16351(m, e, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto e
c:
	Q = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < R {
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, T)
	a = m.M
k:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto b
f:
	A = *I(p.Add(a, v(u(l1))+52))
	C = *I(p.Add(a, v(u(l1))+56))
	Fn16351(m, f, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto g
h:
	H = *I(p.Add(a, v(u(l1))+68))
	K = *I(p.Add(a, v(u(l1))+72))
	Fn16351(m, g, H, K)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
	N = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < O {
		goto l
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, P)
	a = m.M
l:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
}
func Fn49962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, k, l, n, o, c, q, r, d, s, e, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q i
	var R, T, U, V j
	_ = k
	f = m.G0
	b = f - 48
	m.G0 = b
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	k = Fn27607(m, h, b+40, 8589934591, 14840416, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	c = Fn18321(m, b+28, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn48047(m, b+4, 1476040, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = Fn12956(m, b+4, 876299, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	e = d + 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = t
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = R
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, u(e))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	m.T0[x].(func(*base.Module, i, i, i, i))(m, l0, l1, l2, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	K = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < K {
		goto e
	}
	L = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, L)
	a = m.M
e:
	N = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < N {
		goto f
	}
	O = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, O)
	a = m.M
f:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < P {
		goto g
	}
	Q = *I(p.Add(a, u(c)))
	Fn9058(m, Q)
	a = m.M
g:
	m.G0 = b + 48
	return
a:
	return
b:
	F = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < G {
		goto h
	}
	H = *I(p.Add(a, u(c)))
	Fn9058(m, H)
	a = m.M
h:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	C = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < D {
		goto i
	}
	E = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, E)
	a = m.M
i:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto b
d:
	z = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, B)
	a = m.M
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto c
}
func Fn51570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, n, f, o, h, C, al, q, r, D, am, s, E, F, G, H i
	var c, an, K, t, L, ao, w, k, l, ap, aq, N, d, e, O, P i
	var ar, Q, R, T, U, V, W, as, X, Y, Z, at, aa, ab, x, ac i
	var y, au, av, ad, ae, af, ag, ah, z, aw, A, ai, g, ax, ay, az i
	var aA, aB i
	var aC, aD, aj, aE, aF j
	ak = m.G0
	n = ak - 32
	m.G0 = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	h = base.I32_div_s(f-o, i(48))
	if u(l1) <= u(h) {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	al = base.I32_div_s(C-f, i(48))
	q = l1 - h
	if u(al) < u(q) {
		goto d
	}
	r = 48
	D = q*r + -48
	am = base.I32_rem_u_s(D, r)
	s = D - am + r
	if s == 0 {
		goto e
	}
	base.MemoryFill(m, f, i(0), s)
e:
	*I(p.Add(a, v(u(l0))+4)) = f + s
a:
	m.G0 = n + 32
	return
f:
	Fn51574(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if u(h) <= u(l1) {
		goto a
	}
	A = o + l1*48
	if A == f {
		goto g
	}
	ai = f
h:
	g = ai + -48
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 43, 1))))
	if -1 < ax {
		goto i
	}
	ay = *I(p.Add(a, v(u(g))+32))
	Fn9058(m, ay)
	a = m.M
i:
	az = i(*S(p.Add(a, v(u(g))+19)))
	if -1 < az {
		goto j
	}
	aA = *I(p.Add(a, v(u(g))+8))
	Fn9058(m, aA)
	a = m.M
j:
	if g != A {
		ai = g
		goto h
	}
g:
	*I(p.Add(a, v(u(l0))+4)) = A
	goto a
d:
	if 89478486 <= u(l1) {
		goto f
	}
	E = base.I32_div_s(C-o, i(48))
	F = E << 1
	if u(l1) < u(F) {
		goto k
	}
	G = l1
l:
	if u(E) < 44739242 {
		goto m
	}
	H = 89478485
n:
	c = Fn51571(m, n+12, H, h, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = 48
	L = q*t + -48
	ao = base.I32_rem_u_s(L, t)
	w = L - ao + t
	if w == 0 {
		goto o
	}
	base.MemoryFill(m, K, i(0), w)
o:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, v(u(c))+4))
	aq = base.I32_div_s(l-k, i(-48))
	N = ap + aq*48
	if k == l {
		goto p
	}
	d = N
	e = k
q:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = aC
	O = 16
	P = e + O
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 4))) = ar
	Q = 8
	R = e + Q
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+Q)), 0, 8))) = aD
	T = 0
	*I(p.Add(a, u(P))) = T
	aj = 0
	*J(p.Add(a, u(R))) = aj
	U = 24
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(e+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = aE
	V = 40
	W = e + V
	as = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 4))) = as
	X = 32
	Y = e + X
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 8))) = aF
	*J(p.Add(a, u(Y))) = aj
	*I(p.Add(a, u(W))) = T
	Z = 44
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+Z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 1))) = b(at)
	aa = 48
	ab = e + aa
	if ab != l {
		d = d + aa
		e = ab
		goto q
	}
	x = k
r:
	Fn27253(m, x)
	a = m.M
	ac = x + 48
	if ac != l {
		x = ac
		goto r
	}
p:
	*I(p.Add(a, v(u(l0))+4)) = K + w
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = y
	*I(p.Add(a, u(l0))) = N
	*I(p.Add(a, v(u(c))+8)) = y
	au = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = av
	*I(p.Add(a, v(u(c))+12)) = au
	*I(p.Add(a, u(c))) = y
	ad = *I(p.Add(a, v(u(c))+4))
	ae = *I(p.Add(a, v(u(c))+8))
	if ad == ae {
		goto s
	}
	af = ae
t:
	ag = af + -48
	*I(p.Add(a, v(u(c))+8)) = ag
	Fn27253(m, ag)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+8))
	if ad != ah {
		af = ah
		goto t
	}
s:
	z = *I(p.Add(a, u(c)))
	if z == 0 {
		goto u
	}
	aw = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, z, aw-z)
	a = m.M
u:
	goto a
k:
	G = F
	goto l
m:
	H = G
	goto n
b:
	return
}
func Fn52851(m *base.Module) int32 {
	a := m.M
	var s, t, b, g, w, h, x, y, z, A, C, l, D, E, n, F i
	var G, H, K, L, d, N, O, P, Q, R, S, o, T, q, V, c i
	var e, W, r, X, Y, Z, aa, f i
	var ab j
	_ = Z
	s = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = s
	g = 1
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if w != g {
		goto e
	}
	h = 0
	Fn52178(m, 1874, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
c:
	m.G0 = b + 32
	return f
e:
	*I(p.Add(a, v(u(b))+24)) = 4406
	*I(p.Add(a, v(u(b))+20)) = 518332
	ab = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = ab
	Fn52839(m, 18405580, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, k[20]))
	if A == z {
		goto f
	}
	Fn57667(m, b+16, b+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+28))
	if l == 0 {
		goto g
	}
	Fn9058(m, l)
	a = m.M
f:
	*I(p.Add(a, v(u(b))+28)) = 0
	Fn57665(m, b+28)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+28))
	if E != 0 {
		goto h
	}
	n = 0
	Fn52178(m, 3185, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	c = 1
d:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18405580), 4))), u(e))
	W = base.AtomicLoad32_8u(m, e, i(18405608))
	if W != 1 {
		f = c
		goto c
	}
	r = 0
	base.AtomicStore32_8(m, r, i(18405608), r)
	X = *I(p.Add(a, k[21]))
	Fn57688(m, X)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = 0
		aa = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
		*I(p.Add(a, k[22])) = aa + 1
		f = c
		goto c
	}
a:
	return 0
g:
	q = 0
	Fn52178(m, 3185, q, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	G = *I(p.Add(a, k[23]))
	H = Fn53514(m, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	L = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, L)
	a = m.M
	d = 0
	Fn52178(m, 3185, d, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
	goto d
i:
	O = 0
	P = *I(p.Add(a, k[24]))
	Q = Fn57198(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(b))+28))
	Fn9058(m, S)
	a = m.M
	if Q == 10 {
		c = O
		goto d
	}
	o = 0
	Fn52178(m, 3185, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn53698(m *base.Module, l0 int32) {
	a := m.M
	var t, b, e, w, l, x, y, f, g, n, o, c, h, z, A, B i
	var q, C, r, D, E, F, s, G i
	var H, d, K, L, N, O, P, Q, R, S, T, U, W, X, Y, Z j
	var aa, ab, ac j
	_, _, _, _, _ = N, P, R, T, W
	t = m.G0
	b = t - 32
	m.G0 = b
	e = 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4096, 4)))
	switch w + -3 {
	default:
	}
	H = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0+56+e, i(0), 8))), v(H))
	l = e + 64
	if l != 4096 {
		e = l
		goto b
	}
	d = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4104), 8))), v(d))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4112), 8))), v(d))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4120), 8))), v(d))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4128), 8))), v(d))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(4136), 8))), v(d))
	base.MemoryFill(m, l0+4144, i(0), i(40))
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if y == x {
		goto c
	}
	f = 504
	g = 0
d:
	n = 0
	o = *I(p.Add(a, k[25]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n
	*I(p.Add(a, v(u(b))+24)) = 11152584
	*I(p.Add(a, v(u(b))+20)) = 23096
	*I(p.Add(a, v(u(b))+12)) = l0
	c = o + g*9120
	*I(p.Add(a, v(u(b))+16)) = b + 28
	h = n
e:
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o+f+h, i(0), 8)))))
	z = *I(p.Add(a, v(u(b))+20))
	m.T0[z].(func(*base.Module, i, j))(m, b+12, K)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	q = h + 64
	if q != 4096 {
		h = q
		goto e
	}
	C = *I(p.Add(a, v(u(b))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if r == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+12))
	m.T0[r].(func(*base.Module, i))(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
g:
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4552), 8)))))
	N = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(4104), 8))), base.Ui64(L)))
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4560), 8)))))
	P = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(4112), 8))), base.Ui64(O)))
	Q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4568), 8)))))
	R = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(4120), 8))), base.Ui64(Q)))
	S = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4576), 8)))))
	T = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(4128), 8))), base.Ui64(S)))
	U = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4584), 8)))))
	W = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(4136), 8))), base.Ui64(U)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4144, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4592, 8)))
	*J(p.Add(a, v(u(l0))+v(k[26]))) = X + Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4152, 8)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4600, 8)))
	*J(p.Add(a, v(u(l0))+v(k[27]))) = Z + aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4160, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4608, 8)))
	*J(p.Add(a, v(u(l0))+v(k[28]))) = ab + ac
	s = g + 1
	G = *I(p.Add(a, k[29]))
	if u(s) < u(G) {
		f = f + 9120
		g = s
		goto d
	}
c:
	m.G0 = b + 32
	return
f:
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
a:
	return
h:
	m.ExcPending = 0
	m.G0 = b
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
func Fn54117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, c, x, y, h, k, z, l, n, A, C, D, E, d, F, o i
	var G, q, H, K, L, N, O, P, Q, R, e, T, r, U, s, V i
	var W, X, f, g, Y, t, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj i
	var ak j
	_, _, _, _, _, _, _, _, _ = A, F, H, L, O, T, V, Z, ab
	w = m.G0
	c = w - 16
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if -1 < x {
		goto b
	}
	y = *I(p.Add(a, u(l5)))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(h)
	*I(p.Add(a, v(u(l5))+4)) = h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if l < 0 {
		goto d
	}
	n = l
e:
	if n == 0 {
		goto f
	}
	A = Fn9696(m, c, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l4 == 0 {
		goto g
	}
	Fn54232(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	E = *I(p.Add(a, u(c)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	F = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	o = c
i:
	G = *I(p.Add(a, v(u(c))+4))
	if d < 0 {
		goto j
	}
	q = d
k:
	H = Fn7953(m, l5, o, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn7953(m, l5, 11153799, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = Fn9696(m, c, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l4 == 0 {
		goto l
	}
	Fn54232(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	R = *I(p.Add(a, u(c)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	T = base.B2i32(e < 0)
	if e < 0 {
		goto m
	}
	r = c
n:
	U = *I(p.Add(a, v(u(c))+4))
	if e < 0 {
		goto o
	}
	s = e
p:
	V = Fn7953(m, l5, r, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if f < 0 {
		goto q
	}
	g = f
r:
	if g == 0 {
		goto s
	}
	Y = *I(p.Add(a, u(l2)))
	if f < 0 {
		goto t
	}
	t = l2
u:
	Z = Fn7953(m, l5, t, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
s:
	if l3 == 0 {
		goto v
	}
	ab = Fn7953(m, l5, 11153819, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
v:
	ah = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ah {
		goto w
	}
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
w:
	m.G0 = c + 16
	return
b:
	k = 0
	*B(p.Add(a, v(u(l5))+11)) = b(k)
	*B(p.Add(a, u(l5))) = b(k)
	goto c
a:
	ad = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ae {
		goto x
	}
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	return
d:
	n = z
	goto e
h:
	o = E
	goto i
j:
	q = G
	goto k
m:
	r = R
	goto n
o:
	s = U
	goto p
q:
	g = X
	goto r
t:
	t = Y
	goto u
}
func Fn54158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, d, E, n, F, G, o, H, J, f, K, q, r, b, L, s i
	var g, h, t, N, O, w, P, Q, k, R, T, U, x, V, W, X i
	var Y, y, e, Z, z, A, aa, ab, ac, ad, ae, l, af, ag, ah, c i
	var ai, B, C, aj, ak, al, am, an, ao, ap, aq i
	var ar j
	_, _ = Z, ak
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-148)), 0, 4)))
	o = n + G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 4)))
	f = m.T0[J].(func(*base.Module, i) i)(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if q == r {
		goto b
	}
	b = q
c:
	L = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = g + 32
	if g != 0 {
		goto d
	}
	t = L
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	w = t + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	k = m.T0[Q].(func(*base.Module, i) i)(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if U < 0 {
		goto f
	}
	x = k
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, s, x, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto h
	}
	y = b + 4
	e = *I(p.Add(a, v(u(f))+4))
	Z = base.B2i32(b == e)
	if b == e {
		goto i
	}
	z = y
j:
	if b == e {
		goto k
	}
	A = y
l:
	if A != r {
		b = z
		goto c
	}
b:
	m.G0 = d + 16
	return
a:
	return
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 280, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	ag = *I(p.Add(a, v(u(l))+48))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	c = Fn11138(m, d+4, 124234)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ag&32768 != 0 {
		goto m
	}
	B = -72
n:
	C = 24
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah+B+i(u(af)>>10)&1023*C+l1*C+16)), 0, 4)))
	ak = Fn46345(m, ac, c, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto o
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ap {
		goto b
	}
	aq = *I(p.Add(a, u(c)))
	Fn9058(m, aq)
	a = m.M
	goto b
d:
	t = h
	goto e
f:
	x = T
	goto g
i:
	z = b
	goto j
k:
	A = e
	goto l
o:
	am = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < an {
		goto p
	}
	ao = *I(p.Add(a, u(c)))
	Fn9058(m, ao)
	a = m.M
p:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
m:
	B = -48
	goto n
}
func Fn54206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, T, U, e, d, V, o, s, W, X, g, t, w, x, Y i
	var y, Z, z, A, C, D, h, aa, f, E, q, r, j, F, G, J i
	var l, K, L, N, n, O, P, Q, ab, ac, ad, ae i
	_ = ac
	R = m.G0
	c = R - 32
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = T
	d = U
a:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(V)
	o = e + -1
	s = o & d
	if s&-5 != 112 {
		goto e
	}
	W = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	t = 24
	w = 65280
	x = 8
	if g<<(uint(t)%32)|g&w<<(uint(x)%32)|(i(u(g)>>(uint(x)%32))&w|i(u(g)>>(uint(t)%32))) != -1 {
		goto f
	}
	J = 1502
g:
	m.G0 = c + 32
	return J
h:
	l = *I(p.Add(a, v(u(h))+34))
	K = 24
	L = 65280
	N = 8
	n = *I(p.Add(a, v(u(h))+4))
	O = 24
	P = 65280
	Q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = n<<(uint(O)%32) | n&P<<(uint(Q)%32) | (i(u(n)>>(uint(Q)%32))&P | i(u(n)>>(uint(O)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l<<(uint(K)%32) | l&L<<(uint(N)%32) | (i(u(l)>>(uint(N)%32))&L | i(u(l)>>(uint(K)%32)))
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = s
	*I(p.Add(a, u(c))) = f
	ab = *I(p.Add(a, k[30]))
	ac = Fn9386(m, ab, 1557723, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = 10
	goto g
c:
	G = F & j
	switch G + -99 {
	case 0, 2:
		e = r
		d = j
		goto a
	default:
	}
	if G&-5 == 112 {
		e = r
		d = j
		goto a
	}
	goto i
e:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	A = 8
	C = z<<(uint(A)%32) | i(u(z)>>(uint(A)%32))
	D = C & 65535
	h = d & (0 - e)
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 42, 1))))
	if -1 < aa {
		f = D
		goto d
	}
	if C&65535 != 0 {
		goto j
	}
	f = 0
d:
	if u(e) <= u(f) {
		goto h
	}
	E = 0
	*B(p.Add(a, v(u(l0))+92)) = b(E)
	if f != 0 {
		goto k
	}
	q = E
l:
	*I(p.Add(a, v(u(l0))+8)) = q
	r = e
	j = q
	F = o
	goto c
f:
	Fn54336(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		y = *I(p.Add(a, k[31]))
		Z = *I(p.Add(a, v(u(l0))+8))
		r = y
		j = Z
		F = y + -1
		goto c
	}
b:
	return 0
j:
	f = o & (d + D)
	goto d
k:
	q = h + f
	goto l
}
func Fn54378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, z, A, h, C, j, D, k, b, l, n, E, f, F, c, o i
	var d, g, G, q, J, r, s, t, K, L, N, O, P, Q, w, x i
	var y, R, T, U, V i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		b = l1
		goto c
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if z&4 == 0 {
		b = l1
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	h = A + l1*12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 2))))
	if D&4095 != 0 {
		goto d
	}
	k = j & 32767
e:
	b = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = 0
	if b == n {
		f = n
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+b<<2)), 8, 4)))
	f = E & 268435455
f:
	F = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+b<<2+12)), 0, 4)))
	if 0 <= c {
		goto g
	}
	d = -1
b:
	g = F + f + d
	if l2 != 0 {
		goto h
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 1))))
	if G <= -1 {
		goto i
	}
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 4)))
	if J == 0 {
		goto j
	}
	r = g + -8
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if l2 != 0 {
		goto k
	}
	t = s | 128
l:
	Fn57541(m, r, t, 1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, v(u(l0))+16))
	P = *I(p.Add(a, u(l0)))
	Fn57764(m, q+64, L, N, O, l1, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
d:
	k = i(u(j) >> 16)
	goto e
i:
	Fn58989(m, 1466766, 340990, 744)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 909173, 340990, 738)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if c&536870912 != 0 {
		d = -2
		goto b
	}
	if c&268435456 != 0 {
		d = -5
		goto b
	}
	o = c&268435455 - f
	if u(o) <= 19 {
		goto m
	}
	d = o
	goto b
j:
	w = g + -8
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if l2 != 0 {
		goto n
	}
	y = x | 128
o:
	R = *I(p.Add(a, u(l0)))
	Fn57541(m, w, y, 1, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
k:
	t = s & 127
	goto l
a:
	return
n:
	y = x & 127
	goto o
}
func Fn54405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, d, l, f, n, o, q, r, e, s, t, w, x, y, z, A i
	var C, D, E, F, g, G, h, j, k, K, L, N, O i
	_ = N
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 140, 4))) = c
	*B(p.Add(a, v(u(l5))+92)) = b(c)
	*I(p.Add(a, v(u(l5))+84)) = c
	*I(p.Add(a, v(u(l5))+96)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 148, 8))) = 0
	*I(p.Add(a, v(u(l5))+76)) = c
	*I(p.Add(a, v(u(l5))+108)) = c
	*I(p.Add(a, v(u(l5))+132)) = l3
	*I(p.Add(a, v(u(l5))+88)) = l4 & -1048065
	d = Fn54406(m, c, c, l5, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l5))+76)) = d
	f = *I(p.Add(a, v(u(l5))+28))
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 904, 4))) = f
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 921, 1))) = b(n)
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	Fn54348(m, l0, l1, l2, l3, l4, l5, 0, o, q, l7)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l5))+136)) = 0
	*I(p.Add(a, v(u(l5))+128)) = 3
	e = *I(p.Add(a, v(u(l5))+8))
	s = *I(p.Add(a, v(u(l5))+48))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))))
	if s != t {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	switch (w+-1)&e + -99 {
	case 0, 2:
		goto b
	default:
	}
	if l4&655360 == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+y&1+-6)), 0, 1))))
	if z&32 == 0 {
		goto c
	}
b:
	if l4&524288 == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+C&1+-6)), 0, 1))))
	if D&32 == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l5))+48)) = 0
	E = *I(p.Add(a, v(u(l5))+76))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 924, 1))) = b(F)
d:
	if l4&2 == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(l5))+76))
	G = *I(p.Add(a, v(u(l5))+36))
	h = G + -1
	j = g + h<<2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	if k == 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g+h<<2)), 456, 4)))
	Fn54350(m, l7, K, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j+44)), 0, 4))) = 0
e:
	N = Fn54400(m, l2, l3, l5, l1, l4, base.B2i32(l4&16417 != 0), l7)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn54752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, q, r, b, s, t, w, x, y, z, f, A, d, C i
	var D, E, F, G, H, K, L, e, N, O, P, Q, R, S, T, W i
	var X, g, Y, Z, aa, ab i
	var ac, h, l, ad, ae, af j
	_, _, _, _ = A, H, R, ae
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 182
	*I(p.Add(a, v(u(c))+8)) = 501622
	ac = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ac
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, q, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = Fn54741(m, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 62, 1))))
	if t&16 == 0 {
		goto d
	}
	Fn53909(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	Fn52872(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if z&16 == y {
		goto b
	}
	f = 0
	A = 18427480
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(18427480), 8)))))
	l = h + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(18427480), 8))), v(l))
	ad = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if h < ad {
		goto b
	}
	*J(p.Add(a, k[32])) = l
b:
	ae = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(336), 8))), base.Ui64(j(1))))
	d = *I(p.Add(a, u(b)))
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(C))
	D = base.AtomicLoad32_8u(m, d, i(28))
	if D != 1 {
		goto e
	}
	E = 0
	base.AtomicStore32_8(m, d, i(28), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = K + 1
e:
	L = 0
	e = *I(p.Add(a, k[33]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(L))
	N = base.AtomicLoad32_8u(m, e, i(28))
	if N != 1 {
		goto f
	}
	O = 0
	base.AtomicStore32_8(m, e, i(28), O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = S + 1
f:
	T = *I(p.Add(a, v(u(b))+20))
	af = *J(p.Add(a, v(u(b))+8))
	W = Fn54751(m, l0, l1, T, af)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	Fn53890(m, b, g, g)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = c + 16
		return W
	}
a:
	return 0
c:
	Z = *I(p.Add(a, k[33]))
	Fn53247(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn58989(m, 206756, 505868, 2383)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54760(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var x, b, e, y, z, A, c, o, q, f, d, B, g, r, C, h i
	var s, D, E, F, l, t, G, n, w, H, K, L, N, O, P i
	var Q j
	_, _ = y, K
	x = m.G0
	b = x - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = Fn59005(m, e, b+16, b+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+20))
	if A != 0 {
		goto d
	}
	c = *I(p.Add(a, v(u(b))+16))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if 4 <= o {
		goto e
	}
	if 4 <= l2 {
		goto f
	}
	q = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o<<(uint(q)%32)+l2<<2+i(k[34]))), 0, 4)))
	if f == q {
		goto g
	}
	*I(p.Add(a, v(u(c))+24)) = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if f != 3 {
		goto h
	}
	if d == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn59059(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	h = r
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, g, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto i
	}
c:
	Fn59003(m, e, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
b:
	m.G0 = b + 32
	return
a:
	return
g:
	Fn58989(m, 969725, 505868, 2491)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 969747, 505868, 2488)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 969767, 505868, 2487)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, v(u(b))+12)) = l3
	*I(p.Add(a, v(u(b))+8)) = l2
	Q = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = Q
	K = Fn59001(m, e, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
h:
	if d == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	Fn59059(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	n = t
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn59057(m, l, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w != 0 {
		n = w
		goto k
	}
j:
	*I(p.Add(a, v(u(c))+28)) = l3
	goto b
}
func Fn54914(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S, T, U i
	var V j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	_ = T
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11157232), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	V = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = V
	e = Fn52780(m, 18408596, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23295, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18408616, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23296, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18408628, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23297, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18408640, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23298, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18408652, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 23299, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18408664, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 23300, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18408676, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 23301, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18408688, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 23302, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9255(m, 23303, 0, 1024)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn55012(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, e, s, t, w, x, y, f, z, A i
	var C, D, g, E, F, G, H, d, J, K, L, N, O, P, Q, R i
	var S, T, U, h i
	var V, W j
	_, _, _ = K, O, T
	k = m.G0
	c = k - 160
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18408952, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))) = b(e)
	*I(p.Add(a, v(u(c))+152)) = e
	*I(p.Add(a, v(u(c))+12)) = 11157636
	*I(p.Add(a, v(u(c))+8)) = 23315
	*I(p.Add(a, u(c))) = l0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	*I(p.Add(a, v(u(c))+4)) = c + 152
	t = Fn55003(m, 100, 1800, 5, c, s+88, c+159)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(c))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if g == 0 {
		goto e
	}
	E = *I(p.Add(a, u(c)))
	m.T0[g].(func(*base.Module, i))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
e:
	if t != 0 {
		goto g
	}
	H = i(*B(p.Add(a, v(u(c))+159)))
	if H != 1 {
		goto h
	}
	d = Fn52838(m, c, 2, 11847)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	K = Fn9639(m, d+4, 58225, 51)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	T = Fn59015(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	h = 0
j:
	m.G0 = c + 160
	return h
b:
	h = 1
	goto j
a:
	return 0
d:
	x = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if f == 0 {
		goto k
	}
	z = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
h:
	Q = *I(p.Add(a, v(u(l0))+8))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	goto b
i:
	N = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = Fn59015(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn55476(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, c, A, C, e, D, E, d, F, f, G, H, J, g, h, k i
	var K, l, n, L, N, O, o, P, Q, R, S, T, V, q, r, s i
	var t, W, X, w, Y, Z, aa, ab, x, ac, ad, ae, af, ag, ah, ai i
	var aj, ak i
	var al j
	_, _ = af, aj
	z = m.G0
	c = z - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	A = Fn8053(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	E = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E+376)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	f = F + D<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if G == e {
		goto e
	}
	*I(p.Add(a, u(f))) = e
	H = i(*B(p.Add(a, v(u(d))+38)))
	J = H | 1
	*B(p.Add(a, v(u(d))+38)) = b(J)
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		goto b
	}
	h = l0 + 4
	k = g
f:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if K != 1 {
		goto g
	}
	l = *I(p.Add(a, v(u(l0))+16))
	if l != 0 {
		k = l
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = *I(p.Add(a, v(u(l0))+16))
	ai = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), u(ai))
	aj = Fn55477(m, c+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	m.G0 = c + 16
	return 0
a:
	ae = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn55477(m, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
d:
	return 0
i:
	Fn53261(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto j
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if P != 0 {
		goto k
	}
j:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto b
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if L == 2 {
		goto i
	}
	goto b
k:
	R = *I(p.Add(a, v(u(l0))+16))
	S = 3
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(S))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = *I(p.Add(a, v(u(l0))+32))
	r = 1
	s = V + q>>(uint(r)%32)
	t = *I(p.Add(a, v(u(l0))+28))
	if q&r == T {
		w = t
		goto l
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+t)), 0, 4)))
	w = X
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	m.T0[w].(func(*base.Module, i, i, i, i, i))(m, s, Y, l0+44, l0+48, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn53262(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+16))
	if x == 0 {
		goto m
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if ac != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55499(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, c, A, C, e, D, E, d, F, f, G, H, J, g, h, k i
	var K, l, n, L, N, O, o, P, Q, R, S, T, V, q, r, s i
	var t, W, X, w, Y, Z, aa, ab, x, ac, ad, ae, af, ag, ah, ai i
	var aj, ak i
	var al j
	_, _ = af, aj
	z = m.G0
	c = z - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	A = Fn8053(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	E = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E+376)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	f = F + D<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if G == e {
		goto e
	}
	*I(p.Add(a, u(f))) = e
	H = i(*B(p.Add(a, v(u(d))+38)))
	J = H | 1
	*B(p.Add(a, v(u(d))+38)) = b(J)
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		goto b
	}
	h = l0 + 4
	k = g
f:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if K != 1 {
		goto g
	}
	l = *I(p.Add(a, v(u(l0))+16))
	if l != 0 {
		k = l
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = *I(p.Add(a, v(u(l0))+16))
	ai = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), u(ai))
	aj = Fn55500(m, c+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	m.G0 = c + 16
	return 0
a:
	ae = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn55500(m, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
d:
	return 0
i:
	Fn53261(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto j
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if P != 0 {
		goto k
	}
j:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto b
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if L == 2 {
		goto i
	}
	goto b
k:
	R = *I(p.Add(a, v(u(l0))+16))
	S = 3
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(S))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = *I(p.Add(a, v(u(l0))+32))
	r = 1
	s = V + q>>(uint(r)%32)
	t = *I(p.Add(a, v(u(l0))+28))
	if q&r == T {
		w = t
		goto l
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+t)), 0, 4)))
	w = X
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	m.T0[w].(func(*base.Module, i, i, i, i, i))(m, s, Y, l0+44, l0+48, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn53262(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+16))
	if x == 0 {
		goto m
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if ac != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55502(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, c, A, C, e, D, E, d, F, f, G, H, J, g, h, k i
	var K, l, n, L, N, O, o, P, Q, R, S, T, V, q, r, s i
	var t, W, X, w, Y, Z, aa, ab, x, ac, ad, ae, af, ag, ah, ai i
	var aj, ak i
	var al j
	_, _ = af, aj
	z = m.G0
	c = z - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	A = Fn8053(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	E = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E+376)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	f = F + D<<2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if G == e {
		goto e
	}
	*I(p.Add(a, u(f))) = e
	H = i(*B(p.Add(a, v(u(d))+38)))
	J = H | 1
	*B(p.Add(a, v(u(d))+38)) = b(J)
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		goto b
	}
	h = l0 + 4
	k = g
f:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if K != 1 {
		goto g
	}
	l = *I(p.Add(a, v(u(l0))+16))
	if l != 0 {
		k = l
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = *I(p.Add(a, v(u(l0))+16))
	ai = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), u(ai))
	aj = Fn55503(m, c+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	m.G0 = c + 16
	return 0
a:
	ae = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn55503(m, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
d:
	return 0
i:
	Fn53261(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto j
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if P != 0 {
		goto k
	}
j:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto b
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if L == 2 {
		goto i
	}
	goto b
k:
	R = *I(p.Add(a, v(u(l0))+16))
	S = 3
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(S))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = *I(p.Add(a, v(u(l0))+32))
	r = 1
	s = V + q>>(uint(r)%32)
	t = *I(p.Add(a, v(u(l0))+28))
	if q&r == T {
		w = t
		goto l
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+t)), 0, 4)))
	w = X
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	m.T0[w].(func(*base.Module, i, i, i, i, i))(m, s, Y, l0+44, l0+48, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn53262(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+16))
	if x == 0 {
		goto m
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	if ac != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55684(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	a := m.M
	var E, e, r, f, s, g, F, G, h, k, c, H, d, l, K, t i
	var w, x, L, N, O, y, z, P, n i
	var Q, o, A, q, C, R, D, S j
	E = m.G0
	e = E - 16
	m.G0 = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	Q = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(s)+160) <= v(Q) {
		h = f
		k = s
		goto c
	}
	g = Fn59052(m, r, 160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = g
	k = G
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = k + 160
	c = h + k
	H = 3
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(H))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), u(d))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = d
	*I(p.Add(a, v(u(c))+12)) = d
	*B(p.Add(a, v(u(c))+16)) = b(d)
	o = 0
	*J(p.Add(a, v(u(c))+72)) = o
	*J(p.Add(a, v(u(c))+20)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = o
	*J(p.Add(a, v(u(c))+56)) = 4294967295
	*B(p.Add(a, v(u(c))+44)) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = -4294967296
	base.MemoryFill(m, c+84, i(0), i(72))
	l = 0
	*I(p.Add(a, v(u(c))+68)) = l
	*I(p.Add(a, v(u(c))+52)) = l
	*I(p.Add(a, v(u(c))+45)) = l
	if l1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	*J(p.Add(a, v(u(c))+64)) = 4294967297
	n = c
b:
	m.G0 = e + 16
	return n
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 160
	z = 0
	Fn52178(m, 1037, z, e)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		n = z
		goto b
	}
a:
	return 0
e:
	A = -1
	K = 0
	q = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	C = 0
	R = base.I64_div_u_s((l2+(l3^A)+q)&(C-q), q)
	t = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	D = base.I64_extend_i32_u(t << (uint(w) % 32))
	S = j(v((R+D+A)&(C-D)) >> (uint(base.I64_extend_i32_u(w)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = u(S)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(c))+64)) = x + t
	*J(p.Add(a, v(u(c))+24)) = l2
	L = *I(p.Add(a, u(l4)))
	*I(p.Add(a, v(u(c))+68)) = x + L
	N = Fn55685(m, l0, c+24, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	y = K
g:
	n = y
	goto b
f:
	y = c
	goto g
}
func Fn55702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, c, f, T, V, W, X, w, Y, Z, l, x, aa, y, z, A i
	var C, ab, D, n, E, ac, ad, ae, af, ag, o, d, ah, F, ai, g i
	var q, r, G, K, aj, ak, al, am, e, L, an, N, ao, ap, aq, ar i
	var as, O, s i
	var t, P, at, au, Q, av, R, aw j
	_ = ak
	S = m.G0
	c = S - 176
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	T = base.AtomicLoad32_8u(m, f, i(32))
	if T != 0 {
		s = 10
		goto c
	}
	if l2 == 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if V != 3 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 212, 4)))
	if W == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = 0
	X = *I(p.Add(a, v(u(f))+20))
	*I(p.Add(a, v(u(c))+152)) = X
	w = c + 152
	Fn55695(m, c+16, l0+256, w, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	*I(p.Add(a, v(u(l0))+280)) = Z + 1
b:
	l = c + 168
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))))
	y = i(u(x)>>6) & 15
	if y != 0 {
		goto f
	}
	z = 16384
g:
	A = z & 130560
	C = aa<<16&-131072 | A
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = i(u(x)>>1) & 15
	if D != 0 {
		goto h
	}
	n = C & 16645632
	E = A
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 2))) = h(n)
	ac = i(u(n) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))) = b(ac)
	*I(p.Add(a, u(l))) = E | ab&-131072
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn57606(m, c+152, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8)))
	if t != -1 {
		goto j
	}
	af = *I(p.Add(a, v(u(l1))+4))
	ag = m.G4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	d = c + 16
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ah)
	F = o + -120
	if 89 < u(F) {
		goto k
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 11141184, 4)))
	g = d
	q = ai
	r = 127
l:
	if r == 0 {
		goto m
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(G)
	K = 1
	if G != 0 {
		g = g + K
		q = q + K
		r = r + -1
		goto l
	}
d:
	al = i(*B(p.Add(a, u(d))))
	if al == 0 {
		goto n
	}
	am = Fn9471(m, d, 276951)
	a = m.M
	if am != 0 {
		goto e
	}
n:
	e = 0
o:
	L = d + e
	if 127 == e {
		goto p
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[35]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(an)
	N = e + 1
	if N != 14 {
		e = N
		goto o
	}
e:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = o
	*I(p.Add(a, u(c))) = af
	Fn52178(m, 1016, 0, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = 11
c:
	m.G0 = c + 176
	return s
a:
	return 0
f:
	z = i(512) << (uint(y) % 32)
	goto g
h:
	n = C | 131072
	E = i(512) << (uint(D) % 32) & 130048
	goto i
j:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8)))
	if l2 != 0 {
		goto q
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, v(u(l0))+128)) = at + P
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8)))
	Q = au + t
	av = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))))
	R = Q & (0 - av)
	*J(p.Add(a, v(u(l0))+400)) = Q - R
	aw = *J(p.Add(a, v(u(l0))+376))
	*J(p.Add(a, v(u(l0))+376)) = j(v(R)>>20) + aw
q:
	aq = *I(p.Add(a, v(u(l1))+4))
	ar = Fn55683(m, l0, aq, t, P, l1, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto r
	}
	O = 10
s:
	s = O
	goto c
k:
	ak = Fn9475(m, o, d, 128)
	a = m.M
	goto d
m:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aj)
	goto d
p:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ao)
	goto e
r:
	O = 11
	goto s
}
func Fn56259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, g, o, K, L, c, b, z, h, A, d, k, B, q, r i
	var C, D, e, N, O, s, t, E, w, f, l, F, P, G, n, H i
	var Q, R, S i
	var T j
	_, _ = K, P
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, u(l2)))
	K = base.B2i32(g != o)
	if g != o {
		goto d
	}
	if x == y {
		goto e
	}
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = L
	b = x
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if z != 0 {
		goto f
	}
	h = 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if u(A) <= u(c) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	f = c + 4
c:
	*I(p.Add(a, v(u(l3))+4)) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	F = b + 4
	P = base.B2i32(b == l)
	if b == l {
		goto i
	}
	G = F
j:
	if b == l {
		goto k
	}
	n = F
l:
	if g != o {
		c = f
		b = n
		goto b
	}
	if G != y {
		c = f
		b = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = h
	*I(p.Add(a, v(u(l1))+4)) = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l3
	T = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = T
	H = 8
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 4))) = Q
	return
m:
	Fn9770(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn56281(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = z + 4
	goto g
h:
	d = *I(p.Add(a, u(l3)))
	k = c - d
	B = k >> 2
	q = B + 1
	if 1073741824 <= u(q) {
		goto n
	}
	r = A - d
	C = r >> 1
	if u(q) < u(C) {
		goto o
	}
	D = q
p:
	if u(r) < 2147483644 {
		goto q
	}
	e = 1073741823
r:
	if e != 0 {
		goto s
	}
	s = 0
t:
	t = s + k
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = h
	E = t - B<<2
	if k == 0 {
		goto u
	}
	base.MemoryCopy(m, E, d, k)
u:
	*I(p.Add(a, v(u(l3))+8)) = s + e<<2
	w = t + 4
	*I(p.Add(a, v(u(l3))+4)) = w
	*I(p.Add(a, u(l3))) = E
	if d == 0 {
		f = w
		goto c
	}
	Fn9018(m, d, r)
	a = m.M
	f = w
	goto c
s:
	if 1073741824 <= u(e) {
		goto m
	}
	N = Fn9012(m, e<<2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = N
	goto t
o:
	D = C
	goto p
q:
	e = D
	goto r
a:
	return
i:
	G = l
	goto j
k:
	n = b
	goto l
}
func Fn56260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, g, o, K, L, c, b, z, h, A, d, k, B, q, r i
	var C, D, e, N, O, s, t, E, w, f, l, F, P, G, n, H i
	var Q, R, S i
	var T j
	_, _ = K, P
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, u(l2)))
	K = base.B2i32(g != o)
	if g != o {
		goto d
	}
	if x == y {
		goto e
	}
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c = L
	b = x
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if z != 0 {
		goto f
	}
	h = 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if u(A) <= u(c) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	f = c + 4
c:
	*I(p.Add(a, v(u(l3))+4)) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	F = b + 4
	P = base.B2i32(b == l)
	if b == l {
		goto i
	}
	G = F
j:
	if b == l {
		goto k
	}
	n = F
l:
	if g != o {
		c = f
		b = n
		goto b
	}
	if G != y {
		c = f
		b = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = h
	*I(p.Add(a, v(u(l1))+4)) = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l3
	T = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = T
	H = 8
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 4))) = Q
	return
m:
	Fn9770(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn56282(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = z + 32
	goto g
h:
	d = *I(p.Add(a, u(l3)))
	k = c - d
	B = k >> 2
	q = B + 1
	if 1073741824 <= u(q) {
		goto n
	}
	r = A - d
	C = r >> 1
	if u(q) < u(C) {
		goto o
	}
	D = q
p:
	if u(r) < 2147483644 {
		goto q
	}
	e = 1073741823
r:
	if e != 0 {
		goto s
	}
	s = 0
t:
	t = s + k
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = h
	E = t - B<<2
	if k == 0 {
		goto u
	}
	base.MemoryCopy(m, E, d, k)
u:
	*I(p.Add(a, v(u(l3))+8)) = s + e<<2
	w = t + 4
	*I(p.Add(a, v(u(l3))+4)) = w
	*I(p.Add(a, u(l3))) = E
	if d == 0 {
		f = w
		goto c
	}
	Fn9018(m, d, r)
	a = m.M
	f = w
	goto c
s:
	if 1073741824 <= u(e) {
		goto m
	}
	N = Fn9012(m, e<<2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = N
	goto t
o:
	D = C
	goto p
q:
	e = D
	goto r
a:
	return
i:
	G = l
	goto j
k:
	n = b
	goto l
}
func Fn56406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, w, j, x, y, k, d, b, e, z, l, A, f, g, c i
	var B, n, C, D, o, E, h, F, G, H, q, r, J, K, L, N i
	var O, P, Q, R i
	s = m.G0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if t == -1 {
		goto e
	}
	Fn58989(m, 869620, 518209, 1681)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	y = *I(p.Add(a, v(u(l0))+96))
	if j+1 != (x-y)>>2 {
		goto g
	}
	k = l1
	d = j
	b = 0
	e = 10
h:
	if u(d) < u(b) {
		goto i
	}
	z = *I(p.Add(a, v(u(l0))+100))
	l = *I(p.Add(a, v(u(l0))+96))
	if u(b) < u((z-l)>>2) {
		goto j
	}
	Fn58989(m, 310831, 341038, 1457)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	Fn58989(m, 1468688, 518209, 1682)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+d<<2)), 0, 4)))
	*I(p.Add(a, u(l2))) = P
	return e
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+b<<2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	if c != 0 {
		goto k
	}
	n = 0
l:
	if k&1 != 0 {
		goto m
	}
	Fn56393(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+92))
	o = Fn56399(m, l0, g, 0, base.B2i32(b != D))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = base.B2i32(o != 10)
	r = o
n:
	if n == 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if J == K {
		goto c
	}
	Fn56371(m, l0+112, c, l0+304, l0+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *I(p.Add(a, v(u(l0))+92))
	k = q
	d = N
	b = b + 1
	e = r
	goto h
k:
	B = base.AtomicLoad32_8u(m, c, i(29))
	n = B
	goto l
m:
	h = *I(p.Add(a, v(u(f))+32))
	if h == 0 {
		goto d
	}
	F = base.AtomicLoad32_8u(m, h, i(100))
	if F != 0 {
		goto d
	}
	G = Fn56369(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9058(m, G)
	a = m.M
d:
	*I(p.Add(a, v(u(f))+32)) = 0
	q = 1
	r = e
	goto n
f:
	return 0
}
func Fn57012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, b, f, t, w, x, c, y, d, z, g, A, h, C, l, D i
	var n, E, F, G, H, K, L, N, O, P, Q, R, T, U, W, o i
	var X, Y, Z, aa, ab, ac, e i
	var ad, ae, q, r, af j
	_, _, _, _ = z, O, X, Y
	s = m.G0
	b = s - 32
	m.G0 = b
	f = 10
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if t != 0 {
		e = f
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 49, 1))))
	if x&1 != 0 {
		e = f
		goto b
	}
	c = 0
	y = *I(p.Add(a, k[31]))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u((c-y)&l2)), 42, 1))))
	z = base.B2i32(d < c)
	if d < c {
		goto d
	}
	g = -5
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 1))))
	if d < c {
		goto f
	}
	h = -4
g:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 1))))
	l = i(u(A<<8|C) >> 3)
	if l == 1 {
		goto h
	}
	Fn57006(m, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 5535
	*I(p.Add(a, v(u(b))+16)) = 512797
	ad = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = ad
	n = Fn54415(m, b+24, b+8, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l0 != 1 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 44, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	H = 1
	base.AtomicStore32_8(m, G, i(196), H)
i:
	K = Fn57009(m, 0, l5, l7|l6, l1, l, l3, l8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	U = 0
	W = i(*B(p.Add(a, k[36])))
	if W&32 == U {
		goto c
	}
	o = 0
	X = 18428344
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(18428344), 8)))))
	r = q + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(18428344), 8))), v(r))
	af = *J(p.Add(a, k[37]))
	if q < af {
		goto c
	}
	*J(p.Add(a, k[37])) = r
c:
	Y = Fn56864(m, n+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, k[38]))
	Fn56866(m, aa+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto k
	}
	e = K
b:
	m.G0 = b + 32
	return e
d:
	g = -4
	goto e
f:
	h = -3
	goto g
a:
	return 0
j:
	N = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn56864(m, n+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, Q+64)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		{
			m.ExcTag = u(N)
			m.ExcVals[0] = v(ae)
			m.ExcPending = 1
		}
		goto a
	}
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
k:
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
func Fn57101(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var t, d, w, x, e, b, y, g, k, f, l, z, n, c, o, A i
	var h, q, B, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T, V i
	var r, W, X, s, Y j
	t = m.G0
	d = t - 16
	m.G0 = d
	if v(l1) < 8192 {
		goto b
	}
	if u(base.I32_wrap_i64(l1)&508+-508) <= 4294966799 {
		goto b
	}
	if v(l2) < 8192 {
		goto c
	}
	if u(base.I32_wrap_i64(l2)&508+-508) <= 4294966799 {
		goto c
	}
	if v(l2) <= v(l1) {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if v(l1) < v(r) {
		goto f
	}
	x = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if e == x {
		s = r
		goto g
	}
	b = Fn9646(m, d+4, 300235)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e + 100
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+96)), 4, 4)))
	if k == 0 {
		goto d
	}
	f = k
	l = g
h:
	z = Fn15126(m, f+16, b)
	a = m.M
	n = base.I32_extend8_s(z)
	if n < 0 {
		goto i
	}
	c = f
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		f = o
		l = c
		goto h
	}
	if c == g {
		goto d
	}
	A = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(A) {
		h = c
		goto k
	}
d:
	h = g
k:
	if h == e+100 {
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	m.T0[C].(func(*base.Module, i))(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto m
	}
l:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < P {
		goto n
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
n:
	T = *I(p.Add(a, u(l0)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	s = X
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))))
	m.G0 = d + 16
	return base.B2i32(v(Y) <= v(l1-s))
f:
	Fn58989(m, 260681, 513793, 1297)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 259309, 513793, 1296)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1426788, 513793, 1294)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1426762, 513793, 1293)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	E = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < F {
		goto o
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
a:
	return 0
i:
	c = l
	goto j
}
func Fn57186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var o, h, q, r, s j
	var t, c, d, w, f, x, k, y, g, z, l, A, C, D, E, F i
	var G, H, K, L, N, O, P, e, Q, n, R, S, T, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af i
	_, _, _, _, _, _, _, _, _ = D, F, H, R, T, X, aa, ac, ae
	o = l1
	t = m.G0
	c = t - 208
	m.G0 = c
	d = Fn58867(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 1))) = b(f)
	*I(p.Add(a, v(u(d))+428)) = f
	Fn58903(m, d, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = 1
	*B(p.Add(a, v(u(d))+236)) = b(k)
	h = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 1))) = b(k)
	*I(p.Add(a, v(u(c))+200)) = 0
	*J(p.Add(a, v(u(c))+192)) = 0
	*U(p.Add(a, v(u(c))+160)) = u(o)
	*J(p.Add(a, v(u(c))+184)) = l3
	*I(p.Add(a, v(u(c))+164)) = 6
	*I(p.Add(a, v(u(c))+168)) = l2
	Fn57159(m, c+160, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn57161(m, c+8, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = Fn57164(m, g, c+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	F = Fn57162(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn58906(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = d
	Fn58874(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn58876(m, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l != 10 {
		goto c
	}
	O = 0
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459668, 1))))
	if P&1 == O {
		goto c
	}
	e = Fn52838(m, c+8, 3, 12477)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	n = e + 4
	R = Fn9639(m, n, 1549015, 17)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	T = Fn57160(m, c+160, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	ac = Fn59015(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	ae = Fn57157(m, c+160)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = c + 208
		return l
	}
b:
	return 0
a:
	Z = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = Fn57157(m, c+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto b
e:
	C = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = Fn57162(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
d:
	W = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = Fn59015(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn57350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) {
	a := m.M
	var s, t, w, b, c, l, e, n, g, x, d, o, q, y, f, z i
	var A, r, C, D, E, F, G, H, K, L i
	var h, N j
	_, _ = x, C
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if s == 1 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if t != 0 {
		goto b
	}
	w = 0
	b = *I(p.Add(a, k[24]))
	if b == w {
		goto f
	}
	c = b + 1656
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1656, 4)))
	if l == 0 {
		goto c
	}
	e = l
	n = c
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	x = base.B2i32(u(g) < u(l1))
	if u(g) < u(l1) {
		goto h
	}
	d = e
i:
	if u(g) < u(l1) {
		goto j
	}
	o = 0
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 4)))
	if q != 0 {
		e = q
		n = d
		goto g
	}
	if d == c {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(y) <= u(l1) {
		f = d
		goto l
	}
c:
	f = c
l:
	if l2 != 0 {
		goto m
	}
	if f == c {
		goto n
	}
	h = l4 + l3
	z = *I(p.Add(a, v(u(b))+1108))
	if l1 != z {
		goto o
	}
	if v(h) < 2049 {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if v(N) < v(h) {
		goto d
	}
b:
	C = 0
	D = *I(p.Add(a, k[39]))
	*I(p.Add(a, k[39])) = D + base.I32_wrap_i64(l4)
	return
p:
	Fn58989(m, 1470728, 513418, 1727)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 499363, 338546, 572)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 1470215, 513418, 1726)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1470246, 513418, 1721)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 205307, 513418, 1718)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 427958, 513418, 1716)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = n
	goto i
j:
	o = 4
	goto k
m:
	if f != c {
		goto r
	}
	r = *I(p.Add(a, v(u(b))+1108))
	if r == -1 {
		goto q
	}
	if l1 != r+1 {
		goto p
	}
	goto b
d:
	Fn58989(m, 907470, 513418, 1724)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if v(h) < 2049 {
		goto b
	}
	goto d
a:
	return
}
func Fn57388(m *base.Module, l0 int32) {
	a := m.M
	var C, c, o, D, d, q, r, s, t, e, f, w, x, y, z, g i
	var h, E, F, G, H, K, L, N, O, P, Q, R, S, A, T, V i
	var l, n, W, X, Y, Z, aa, ab, ac i
	var ad, ae j
	_, _ = R, ab
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 239
	*I(p.Add(a, v(u(c))+24)) = 518255
	ad = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ad
	o = l0 + 20
	Fn52839(m, o, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = 0
	*I(p.Add(a, v(u(l0))+16)) = q
	if d == q {
		goto e
	}
	r = d + -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = s * 4108
	if s == 0 {
		goto f
	}
	e = t
g:
	f = d + e
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 4))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 1))) = b(w)
	base.MemoryFill(m, f+-4108, i(0), i(4097))
	x = e + -4108
	if x != 0 {
		e = x
		goto g
	}
f:
	Fn9020(m, r, t+4)
	a = m.M
e:
	*I(p.Add(a, v(u(l0))+12)) = 0
	*J(p.Add(a, v(u(l0))+4)) = -1
	y = i(*B(p.Add(a, v(u(l0))+1)))
	z = i(*B(p.Add(a, u(l0))))
	if z != 0 {
		goto h
	}
	if y&1 == 0 {
		goto i
	}
h:
	g = y
	h = z
b:
	if h&1 == 0 {
		goto j
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(l0))+1)))
	if G != 0 {
		goto c
	}
d:
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(L))
	N = base.AtomicLoad32_8u(m, l0, i(48))
	if N != 1 {
		goto k
	}
	O = 0
	base.AtomicStore32_8(m, l0, i(48), O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = S + 1
k:
	A = Fn9143(m)
	a = m.M
	if A != 0 {
		goto l
	}
m:
	*I(p.Add(a, v(u(c))+20)) = 251
	*I(p.Add(a, v(u(c))+16)) = 518255
	ae = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = ae
	Fn52839(m, o, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+1)))
	n = i(*B(p.Add(a, u(l0))))
	if n != 0 {
		g = l
		h = n
		goto b
	}
	if l&1 != 0 {
		g = l
		h = n
		goto b
	}
i:
	W = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(W))
	X = base.AtomicLoad32_8u(m, l0, i(48))
	if X != 1 {
		goto n
	}
	Y = 0
	base.AtomicStore32_8(m, l0, i(48), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = ac + 1
n:
	m.G0 = c + 32
	return
a:
	return
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn57688(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
j:
	if g&1 == 0 {
		goto d
	}
	goto c
l:
	T = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+28)), 0, 4))) = A
	goto m
}
func Fn57484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, l, F, n, o, q, G, H, e, d, r, f, s, t, w i
	var K, x, g, L, N, O, h, y, P, Q, R, T, U, V, W, X i
	var Y, Z, z, c, A, aa, C, D, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am i
	var an, ao, ap, aq j
	_, _, _, _ = Q, aa, ab, ai
	E = m.G0
	b = E - 8224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	l = Fn15420(m, l0+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if o == n {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if G == 0 {
		goto b
	}
	H = Fn11504(m, q, l2)
	a = m.M
	g = H
c:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = L
	*J(p.Add(a, u(b))) = an
	N = Fn9423(m, b+32, 8192, g, b)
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
	h = 0
	z = h
	c = h
	A = h
f:
	aa = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	C = b + 16
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	D = c & 255
j:
	ab = Fn9639(m, l, C, D)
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
	e = n
	d = -40
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if l2 < f {
		goto n
	}
	if l2 < r+f {
		goto o
	}
n:
	s = d + 4
	if s != 0 {
		e = r + e
		d = s
		goto m
	}
	g = 0
	goto c
o:
	t = 0
	w = e + l2 - f
	if w < t {
		x = t
		goto p
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w*24+i(k[40]))), 0, 4)))
	x = K
p:
	g = x
	goto c
d:
	ah = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = Fn15421(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
e:
	y = b + 32
	P = Fn9478(m, y)
	a = m.M
	Q = Fn7953(m, b+16, y, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		X = *I(p.Add(a, v(u(b))+20))
		Y = *I(p.Add(a, v(u(b))+16))
		Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		z = X
		c = Z
		A = Y
		goto f
	}
	T = i(m.ExcTag)
	ao = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto d
k:
	ad = i(m.ExcTag)
	ap = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto d
g:
	C = A
	goto h
i:
	D = z
	goto j
}
func Fn57599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, b, f, o, c, q, d, r, s, t, w, x, y, z, k i
	var A, B, C, D, E, F, G, H, l, e, J, K, L, N, O, P i
	var Q, R, g i
	var S, T j
	_, _, _, _, _, _, _, _, _ = r, w, y, B, E, G, K, O, Q
	h = 0
	n = m.G0
	b = n - 160
	m.G0 = b
	f = m.Wasi_snapshot_preview1.Mysql_fd_lock_process(m, l0, i(2), h)
	a = m.M
	if -1 < f {
		goto d
	}
	o = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0 - f
e:
	c = Fn52838(m, b+8, 1, 12574)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	d = c + 4
	r = Fn9639(m, d, 1519164, 15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = Fn9478(m, l1)
	a = m.M
	w = Fn9639(m, d, l1, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn9639(m, d, 1539247, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = m.G4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	B = Fn8117(m, d, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	G = Fn59015(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *I(p.Add(a, u(k)))
	if l != 6 {
		goto f
	}
g:
	e = Fn52838(m, b+8, 3, 12575)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	K = Fn9639(m, e+4, 1160943, 98)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	Q = Fn59015(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = -1
c:
	m.G0 = b + 160
	return g
d:
	if f == 0 {
		g = h
		goto c
	}
	goto e
a:
	return 0
b:
	D = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn59015(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
f:
	if l != 2 {
		g = -1
		goto c
	}
	goto g
h:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn59015(m, e)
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
func Fn57955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, l, z, Q, R, T, U, V, W, X i
	var Y, Z, aa, c, A, C, ab, D, E, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an i
	var ao, ap, aq, ar j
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294981291
	d = 13995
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
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = N
	*J(p.Add(a, u(b))) = ao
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[40]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	ai = i(m.ExcTag)
	ar = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(ar)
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
	ap = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto d
k:
	ae = i(m.ExcTag)
	aq = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(aq)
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
func Fn58552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, l, z, R, T, U, V, W, X i
	var Y, Z, aa, ab, c, A, C, ac, D, E, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao i
	var ap, aq, ar j
	_, _, _, _ = T, ac, ad, ak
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 4294980248
	d = 12952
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
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18514980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = N
	P = Fn9423(m, b+32, 8192, h, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	if u(P+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ac = base.B2i32(base.I32_extend8_s(c) < 0)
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
	ad = Fn9639(m, n, D, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto k
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < am {
		goto l
	}
	an = *I(p.Add(a, v(u(b))+16))
	ao = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, an, ao&2147483647)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[4]))), 0, 4)))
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
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[40]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	aj = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn15421(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 32
	R = Fn9478(m, z)
	a = m.M
	T = Fn7953(m, b+16, z, R)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		Z = *I(p.Add(a, v(u(b))+20))
		aa = *I(p.Add(a, v(u(b))+16))
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		c = ab
		A = Z
		C = aa
		goto f
	}
	V = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, v(u(b))+16))
	Y = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto d
k:
	af = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < ag {
		goto r
	}
	ah = *I(p.Add(a, v(u(b))+16))
	ai = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aq)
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
func Fn58577(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, E, c, F, G, K, L, q, e, r, N, O, s, P, t, w i
	var Q, R, S, l, f, x, y, T, W, X, z, A, Y, Z, aa, C i
	var ab, ac, ad, k, ae, D, af, ag, ah, ai, aj, ak, al, am, an, n i
	var g, d, ao, ap, aq, ar, as, at j
	_, _, _, _, _, _, _, _, _, _, _, _ = N, Q, T, Y, ag, ak, am, ao, ap, aq, ar, as
	o = 0
	E = m.G0
	c = E - 1136
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if F != 1 {
		n = o
		goto c
	}
	G = *I(p.Add(a, u(l0)))
	K = Fn53455(m, G, 5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		n = o
		goto c
	}
	q = c + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = e
	r = c + 20
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = e
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, v(u(c))+4)) = r
	N = 12
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	s = 1
	P = O + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(P))
	t = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = e
	w = c + 564
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = e
	*J(p.Add(a, v(u(c))+1076)) = g
	*I(p.Add(a, v(u(c))+548)) = w
	Q = 556
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	S = R + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(S))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = e
	*B(p.Add(a, v(u(c))+1090)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = e
	l = 1
	f = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	x = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(l)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = d
	y = c + 564
	*I(p.Add(a, v(u(c))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(x))) = y
	T = 556
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	X = W + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(X))
	*J(p.Add(a, u(c))) = d
	z = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	A = c + 20
	*I(p.Add(a, v(u(c))+4)) = A
	*I(p.Add(a, u(z))) = A
	Y = 12
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aa = Z + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aa))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	C = *I(p.Add(a, v(u(c))+1100))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C<<2)), 14862258, 1))))
	if ab != 1 {
		goto e
	}
	*I(p.Add(a, v(u(c))+1100)) = 2
e:
	if C != 2 {
		goto f
	}
	ac = i(*B(p.Add(a, v(u(c))+1090)))
	if ac != 1 {
		goto g
	}
	ad = *I(p.Add(a, v(u(c))+1092))
	k = ad<<6&8128 + 18416584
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
	ao = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
b:
	D = 0
	*I(p.Add(a, v(u(c))+1092)) = D
	*B(p.Add(a, v(u(c))+1090)) = b(D)
g:
	*I(p.Add(a, v(u(c))+1100)) = 2
f:
	af = *I(p.Add(a, u(l0)))
	ag = Fn53285(m, af, 5, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	Fn57561(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	am = Fn53157(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 1
c:
	m.G0 = c + 1136
	return n
a:
	return 0
d:
	aj = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn53157(m, c)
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
k:
	as = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto b
j:
	ar = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto b
i:
	aq = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto b
h:
	ap = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, k, i(0), 8))), base.Ui64(j(1))))
	goto b
}
func Fn58801(m *base.Module, l0 int32) {
	a := m.M
	var F, G, H, f, n, K, b, d, L, N, O, o, P, Q, q, r i
	var R, s, g, h, t, S, c, e, T, W, X, w, Y, Z, x, y i
	var aa, z, l, ab, ac i
	var A, C, ad, D, E, ae j
	_, _ = P, Y
	Fn53150(m, l0+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	if G != 0 {
		goto d
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(92), 4)))))
	if H != 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if f == 0 {
		goto f
	}
	n = l0 + 72
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 236, 4)))
	b = f
	d = K
g:
	Fn58802(m, n, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427041, 1))))
	if O&2 == N {
		goto b
	}
	o = 0
	P = 18443320
	A = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(18443320), 8)))))
	C = A + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(18443320), 8))), v(C))
	ad = *J(p.Add(a, base.MemoryEA(m, 0, 18443336, 8)))
	if ad < A {
		goto b
	}
	*J(p.Add(a, k[41])) = C
b:
	Fn58976(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	q = n
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != b {
		s = d
		g = r
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4)))
	s = b
	g = R
j:
	if g != 0 {
		b = g
		d = s
		goto g
	}
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if h == 0 {
		goto k
	}
	t = l0 + 96
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 236, 4)))
	c = h
	e = S
l:
	Fn58802(m, t, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	W = 0
	X = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427041, 1))))
	if X&2 == W {
		goto c
	}
	w = 0
	Y = 18443320
	D = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(18443320), 8)))))
	E = D + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, w, i(18443320), 8))), v(E))
	ae = *J(p.Add(a, base.MemoryEA(m, 0, 18443336, 8)))
	if ae < D {
		goto c
	}
	*J(p.Add(a, k[41])) = E
c:
	Fn58976(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	x = t
n:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y != c {
		z = e
		l = y
		goto o
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4)))
	z = c
	l = aa
o:
	if l != 0 {
		c = l
		e = z
		goto l
	}
k:
	Fn9058(m, l0)
	a = m.M
	return
a:
	return
e:
	Fn58989(m, 1087361, 513647, 138)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1087406, 513647, 137)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = d + 240
	goto i
m:
	x = e + 240
	goto n
}
func Fn58803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, c, q, r, D, E, s, F, t, w, G, K, L, d, n i
	var g, x, y, N, O, P, z, A, Q, R, S, o, T, V, W, l i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var k, e, ah, ai j
	_, _, _, _, _, _ = D, G, N, Q, ad, af
	f = 0
	C = m.G0
	c = C - 1168
	m.G0 = c
	q = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	r = c + 36
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = r
	D = 28
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	s = 1
	F = E + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(F))
	t = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	w = c + 580
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = w
	G = 572
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	L = K + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(L))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	d = c + 16
	n = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	x = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(n)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	y = c + 580
	*I(p.Add(a, v(u(d))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(x))) = y
	N = 556
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	P = O + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(P))
	*J(p.Add(a, u(d))) = e
	z = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	A = c + 36
	*I(p.Add(a, v(u(d))+4)) = A
	*I(p.Add(a, u(z))) = A
	Q = 12
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	S = R + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(S))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = 3
	*I(p.Add(a, v(u(c))+1152)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 195
	*I(p.Add(a, v(u(c))+1160)) = 501370
	ah = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = ah
	o = 0
	T = Fn53750(m, c+1152, 18514668, 2, o, o, c+8, c+16, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	l = W + l1<<2
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 59, 1))))
	Y = i(*B(p.Add(a, v(u(l))+58)))
	Z = i(*B(p.Add(a, v(u(l))+57)))
	aa = i(*B(p.Add(a, v(u(l))+56)))
	Fn57561(m, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	af = Fn53157(m, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.G0 = c + 1168
	return Z<<16 | aa<<24 | Y<<8 | X
a:
	ac = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn53157(m, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn59662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ab, D, ac, ad, E, e, r, F, G, k, f, J, ae, af, K, L i
	var g, c, ag, ah, l, ai, N, aj, O, P, s, Q, R, ak, t, S i
	var U, al, V, am, W, X, an, d, n, o, ao, h, w, ap, aq, ar i
	var Y, as, at, j, q, x, b, y, z, au, Z, A, av, C, aa, aw i
	var ax, ay, az i
	_, _ = ac, ay
	Fn59663(m, l5, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l3 != 0 {
		goto g
	}
	if l1 != l2 {
		goto h
	}
	D = 0
	b = l1
	y = D
	z = D
e:
	if l2 != 0 {
		C = l2
		goto f
	}
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if au == 0 {
		C = b
		goto f
	}
	Z = b
i:
	A = Z + 2
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if av != 0 {
		Z = A
		goto i
	}
	C = A
f:
	aa = 255
	aw = Fn59634(m, l5, l1, (b-l1)>>1, 0, z&aa, y&aa, l6)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto j
	}
	ay = Fn59639(m, l5, b, C, l6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	return
a:
	return
h:
	E = 0
	e = l1
	r = E
	F = 1
	G = E
k:
	k = e + 2
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if f&63488 == 55296 {
		goto l
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae+i(u(f)>>5)&2046)), 0, 2))))
	d = k
	n = f&63 + af
	o = J
c:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao+n<<1)), 0, 2))))
	if u(h) < 64512 {
		goto m
	}
	j = i(u(h) >> 1)
b:
	q = j & 255
	if q != 0 {
		goto n
	}
	b = e
	y = G
	z = r
	goto e
g:
	ac = Fn59652(m, l0, l1, l2, l5, l6)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
o:
	b = d
	y = q
	z = x
	goto e
l:
	if f&1024 != 0 {
		goto d
	}
	if k == l2 {
		goto d
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if K&64512 != 56320 {
		goto d
	}
	L = e + 4
	g = f<<10 + K + -56613888
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if g < ag {
		goto p
	}
	ah = *I(p.Add(a, v(u(c))+12))
	d = L
	n = ah + -2
	o = c
	goto c
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	d = k
	n = an + -1
	o = X
	goto c
p:
	l = *I(p.Add(a, u(c)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))))
	if ai != 0 {
		goto q
	}
	N = 2040
r:
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+g>>14<<1+N)), 0, 2))))
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(l+i(u(g)>>8)&62+aj<<1)), 0, 2))))
	P = O & 65535
	s = i(u(g) >> 4)
	Q = s & 31
	if O < 0 {
		goto s
	}
	R = 1
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+Q<<(uint(R)%32)+P<<(uint(R)%32))), 0, 2))))
	W = ak
t:
	d = L
	n = W + g&15
	o = c
	goto c
q:
	N = 128
	goto r
s:
	t = 1
	S = 2
	U = l + P&32767<<(uint(t)%32) + s&24<<(uint(t)%32) + i(u(Q)>>(uint(S)%32))&6
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	V = s & 7 << (uint(t) % 32)
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+V)), 2, 2))))
	W = al<<(uint(V+S)%32)&196608 | am
	goto t
n:
	if F&1 != 0 {
		goto u
	}
	x = r
v:
	if d != l2 {
		e = d
		r = x
		F = 0
		G = q
		goto k
	}
	goto o
m:
	w = 0
	ap = i(*H(p.Add(a, v(u(l0))+14)))
	if u(h) < u(ap) {
		j = w
		goto b
	}
	aq = i(*H(p.Add(a, v(u(l0))+22)))
	if u(aq&65535) <= u(h) {
		j = w
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Y = ar + h&65534
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if as&128 == 0 {
		j = w
		goto b
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+-2)), 0, 1))))
	j = at
	goto b
u:
	x = q
	goto v
}
func Fn60509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, s, r, C, t, D, V, W, c, g, E, w, X i
	var F, Y, Z, aa, G, ab, x, ac, e, k, ad, ae, af, ag, ah, ai i
	var aj, ak, al, l, J, y, K, am, L, an, ao, n, N, z, O, ap i
	var aq, d, o, P, A, ar, Q, as, at, au, R, av, B, aw, f, q i
	var ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG j
	_, _, _ = ae, ay, aC
	S = m.G0
	b = S - 48
	m.G0 = b
	T = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(T)
	*I(p.Add(a, u(l0))) = 11515044
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < U {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	C = b + 44
	if r&-268435456 != 1610612736 {
		goto f
	}
	t = r & 268435455
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if D <= t {
		goto g
	}
	V = *I(p.Add(a, v(u(s))+24))
	c = V + t<<1
h:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if g&64512 == 56320 {
		goto i
	}
	if g == 0 {
		F = c
		goto j
	}
	E = c
k:
	w = E + 2
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if X != 0 {
		E = w
		goto k
	}
	F = w
j:
	e = c
	k = (F - c) >> 1
a:
	if C == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = k
l:
	if e == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = e
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	ae = Fn60346(m, l0, 1, b+40, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+12)) = e
c:
	m.G0 = b + 48
	return
o:
	*I(p.Add(a, v(u(b))+4)) = f
	goto c
e:
	*I(p.Add(a, u(l2))) = 17
	goto c
d:
	aB = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn60353(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto p
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
p:
	return
m:
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	m.T0[ai].(func(*base.Module, i, i, i))(m, b+24, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	ak = *I(p.Add(a, u(l2)))
	if 0 < ak {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if al < 1 {
		goto e
	}
	l = *I(p.Add(a, v(u(l1))+4))
	J = *I(p.Add(a, v(u(b))+24))
	if J == 0 {
		goto q
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if y < K {
		L = y
		goto r
	}
	am = *I(p.Add(a, v(u(l))+28))
	L = y - K + am
r:
	n = L | 1610612736
s:
	N = b + 44
	if n&-268435456 != 1610612736 {
		goto t
	}
	z = n & 268435455
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if O <= z {
		goto u
	}
	ap = *I(p.Add(a, v(u(l))+24))
	d = ap + z<<1
v:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if o&64512 == 56320 {
		goto w
	}
	if o == 0 {
		Q = d
		goto x
	}
	P = d
y:
	A = P + 2
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if ar != 0 {
		P = A
		goto y
	}
	Q = A
x:
	f = d
	q = (Q - d) >> 1
b:
	if N == 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = q
z:
	if f == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+20)) = f
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	ay = Fn60346(m, l0, 1, b+20, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto A
	}
	goto o
f:
	G = 0
	if 268435455 < u(r) {
		e = G
		k = G
		goto a
	}
	if r != 0 {
		goto B
	}
	x = 11533088
C:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	e = x + 4
	k = ac
	goto a
g:
	W = *I(p.Add(a, v(u(s))+8))
	c = W + (t-D)<<1
	goto h
i:
	if !(57326 < u(g)) {
		e = c + 2
		k = g & 1023
		goto a
	}
	if !(57342 < u(g)) {
		Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
		e = c + 4
		k = g<<16 | Y + 537985024
		goto a
	}
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	e = c + 6
	k = Z<<16 | aa
	goto a
B:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	x = ab + r<<2
	goto C
n:
	ag = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto d
q:
	an = *I(p.Add(a, v(u(b))+28))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	n = ao
	goto s
t:
	R = 0
	if 268435455 < u(n) {
		f = R
		q = R
		goto b
	}
	if n != 0 {
		goto D
	}
	B = 11533088
E:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	f = B + 4
	q = aw
	goto b
u:
	aq = *I(p.Add(a, v(u(l))+8))
	d = aq + (z-O)<<1
	goto v
w:
	if !(57326 < u(o)) {
		f = d + 2
		q = o & 1023
		goto b
	}
	if !(57342 < u(o)) {
		as = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
		f = d + 4
		q = o<<16 | as + 537985024
		goto b
	}
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	f = d + 6
	q = at<<16 | au
	goto b
D:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	B = av + n<<2
	goto E
A:
	aA = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto d
}
func Fn60718(m *base.Module, l0 int32, l1 int32, l2 int64) {
	c := m.M
	var a, k, l, n, o, q, r, s, Q, R, S, T, U, V, W j
	var d, t, w, x, e, y, z, A, f, C, D, E, g, F, G, K i
	var L, N, X, O, P, Y i
	a = l2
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
	}
i:
	return
a:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(a)
	goto i
b:
	O = base.I32_wrap_i64(a)
	P = 8
	Y = O<<(uint(P)%32) | i(u(O&65280)>>(uint(P)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(Y)
	return
c:
	W = j(v(a) >> 16)
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(W)
	L = base.I32_wrap_i64(a)
	N = 8
	X = L<<(uint(N)%32) | i(u(L&65280)>>(uint(N)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 2))) = h(X)
	return
d:
	g = base.I32_wrap_i64(a)
	F = 24
	G = 65280
	K = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4))) = g<<(uint(F)%32) | g&G<<(uint(K)%32) | (i(u(g)>>(uint(K)%32))&G | i(u(g)>>(uint(F)%32)))
	return
e:
	V = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(V)
	f = base.I32_wrap_i64(a)
	C = 24
	D = 65280
	E = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 4))) = f<<(uint(C)%32) | f&D<<(uint(E)%32) | (i(u(f)>>(uint(E)%32))&D | i(u(f)>>(uint(C)%32)))
	return
f:
	T = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(T)
	U = j(v(a) >> 40)
	*B(p.Add(c, u(l0))) = b(U)
	e = base.I32_wrap_i64(a)
	y = 24
	z = 65280
	A = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 4))) = e<<(uint(y)%32) | e&z<<(uint(A)%32) | (i(u(e)>>(uint(A)%32))&z | i(u(e)>>(uint(y)%32)))
	return
g:
	Q = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(Q)
	R = j(v(a) >> 40)
	*B(p.Add(c, v(u(l0))+1)) = b(R)
	S = j(v(a) >> 48)
	*B(p.Add(c, u(l0))) = b(S)
	d = base.I32_wrap_i64(a)
	t = 24
	w = 65280
	x = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 3, 4))) = d<<(uint(t)%32) | d&w<<(uint(x)%32) | (i(u(d)>>(uint(x)%32))&w | i(u(d)>>(uint(t)%32)))
	return
h:
	k = 56
	l = 65280
	n = 40
	o = 16711680
	q = 24
	r = 4278190080
	s = 8
	*J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8))) = a<<(uint(k)%64) | a&l<<(uint(n)%64) | (a&o<<(uint(q)%64) | a&r<<(uint(s)%64)) | (j(v(a)>>(uint(s)%64))&r | j(v(a)>>(uint(q)%64))&o | (j(v(a)>>(uint(n)%64))&l | j(v(a)>>(uint(k)%64))))
	return
}
func Fn61153(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var e, f, b, s i
	var d, g, h, k, l, n, o, q, t, w, x, y, z, A, C, D j
	var E, F, G, H, K, L, N, O, P, Q, R, S, T, V, W, X j
	var Y, Z, aa, c, ab, r j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 4)))
	b = l2 - (l1 + f)
	switch f + -2 {
	case 0:
		Z = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		aa = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		c = Z<<8 | aa
	case 1:
		W = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		X = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		Y = j(*B(p.Add(a, u(b))))
		c = W<<8 | X | Y<<16
	case 2:
		R = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		S = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		T = j(*B(p.Add(a, v(u(b))+1)))
		V = j(*B(p.Add(a, u(b))))
		c = R<<8 | S | T<<16 | V<<24
	case 3:
		L = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		N = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		O = j(*B(p.Add(a, v(u(b))+2)))
		P = j(*B(p.Add(a, v(u(b))+1)))
		Q = j(*B(p.Add(a, u(b))))
		c = L<<8 | N | O<<16 | P<<24 | Q<<32
	case 4:
		D = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		E = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
		F = j(*B(p.Add(a, v(u(b))+3)))
		G = j(*B(p.Add(a, v(u(b))+2)))
		H = j(*B(p.Add(a, v(u(b))+1)))
		K = j(*B(p.Add(a, u(b))))
		c = D<<8 | E | F<<16 | G<<24 | H<<32 | K<<40
	case 5:
		t = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
		w = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
		x = j(*B(p.Add(a, v(u(b))+4)))
		y = j(*B(p.Add(a, v(u(b))+3)))
		z = j(*B(p.Add(a, v(u(b))+2)))
		A = j(*B(p.Add(a, v(u(b))+1)))
		C = j(*B(p.Add(a, u(b))))
		c = t<<8 | w | x<<16 | y<<24 | z<<32 | A<<40 | C<<48
	case 6:
		d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		g = 56
		h = 65280
		k = 40
		l = 16711680
		n = 24
		o = 4278190080
		q = 8
		c = d<<(uint(g)%64) | d&h<<(uint(k)%64) | (d&l<<(uint(n)%64) | d&o<<(uint(q)%64)) | (j(v(d)>>(uint(q)%64))&o | j(v(d)>>(uint(n)%64))&l | (j(v(d)>>(uint(k)%64))&h | j(v(d)>>(uint(g)%64))))
	default:
		c = 0
	}
	s = i(*B(p.Add(a, v(u(e))+528)))
	if s&5 != 0 {
		r = c
	} else {
		ab = j(*U(p.Add(a, v(u(e))+272)))
		r = c * ab
	}
	return r
}
func Fn61465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, q, r, c, s, t, d, w, b, x, y, z, A, l, C, n i
	var D, e, f i
	var E, F, g, G, H, o j
	h = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if q != 1 {
		goto c
	}
	r = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r+544)), 0, 4)))
	if c == 0 {
		f = h
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if s != 1 {
		f = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if t != 1 {
		d = 2
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	d = 3
d:
	w = i(*B(p.Add(a, k[42])))
	if w != 1 {
		e = d
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4)))
	if u(b) < u(c+1360) {
		goto e
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18695404, 4)))
	*I(p.Add(a, k[43])) = y + 1
	return x
a:
	return f
b:
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+4)) = l2
	f = l0
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	l = 4
	*I(p.Add(a, v(u(b))+24)) = l
	*J(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, u(b))) = F
	*I(p.Add(a, v(u(b))+48)) = A
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = G
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b+-112)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = C
	H = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = H
	n = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<(uint(n)%32)+i(k[44]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = D
	o = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(b))+8)) = o
	*J(p.Add(a, v(u(c))+456)) = o + 1
	*I(p.Add(a, v(u(c))+448)) = b + 136
	*I(p.Add(a, v(u(b))+80)) = n
	*I(p.Add(a, v(u(b))+76)) = l4
	*I(p.Add(a, v(u(b))+72)) = l3
	e = d | l
	goto b
c:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if z == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
		e = 1
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, v(u(l1))+32)) = E + 1
	return 0
}
func Fn61562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, c, O, P, Q, R, w, h, o, x, q, y, z, A, C, r i
	var D, S, T, U, e, V, W, f, X, Y, E, s, F, Z, l, G i
	var aa, ab, ac, t, H, ad, g, ae, af, ag, d i
	var n, ah, ai, aj, K, ak, al, L, am j
	_ = ae
	N = m.G0
	c = N - 16
	m.G0 = c
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if O != 1 {
		goto a
	}
	P = 0
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700804, 1))))
	if Q&1 == P {
		goto a
	}
	R = 0
	w = *I(p.Add(a, k[45]))
	if w == R {
		goto a
	}
	if u(l0) < 1000 {
		A = 14892676
		goto f
	}
	h = -40
	o = 0
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[46]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[47]))), 0, 4)))
	if u(l0) < u(q) {
		goto c
	}
	if u(x+q) <= u(l0) {
		goto c
	}
	z = l0 + o - q + 1
h:
	A = z*24 + 14892676
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(C) < u(w) {
		goto i
	}
	r = 0
j:
	D = 18699968
	S = i(*B(p.Add(a, k[48])))
	if S != 1 {
		t = D
		goto d
	}
	T = *I(p.Add(a, k[49]))
	if u(T) <= u(r) {
		t = D
		goto d
	}
	U = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(U+544)), 0, 4)))
	if e == 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 436, 1))))
	if V != 1 {
		goto a
	}
	W = i(*B(p.Add(a, v(u(e))+5)))
	if W != 0 {
		goto k
	}
	f = *I(p.Add(a, v(u(e))+24))
	if f == 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if X == 0 {
		goto b
	}
	Y = *I(p.Add(a, u(f)))
	if Y == 0 {
		goto b
	}
	E = 0
	s = E
	F = E
l:
	Z = *I(p.Add(a, v(u(f))+4))
	l = Z + s
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = n
	G = F + 1
	aa = *I(p.Add(a, u(f)))
	if u(G) < u(aa) {
		s = s + 32
		F = G
		goto l
	}
b:
	ab = 1
	*B(p.Add(a, v(u(e))+5)) = b(ab)
k:
	ac = *I(p.Add(a, v(u(e))+24))
	t = ac
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if H == 0 {
		goto a
	}
	ad = m.G0
	g = ad - 16
	m.G0 = g
	if c == 0 {
		goto m
	}
	ae = Fn9092(m, 0, g)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ah
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ag = base.I32_div_s(af, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_extend_i32_s(ag)
m:
	m.G0 = g + 16
	d = H + r<<5
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	K = ai*1000000 + aj
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = K
	ak = *J(p.Add(a, v(u(d))+16))
	if ak != 0 {
		goto n
	}
	*J(p.Add(a, v(u(d))+16)) = K
n:
	switch l1 {
	case 0:
		L = 1
		goto e
	case 1:
		goto o
	default:
	}
a:
	m.G0 = c + 16
	return
p:
	z = 0
	goto h
c:
	y = h + 4
	if y != 0 {
		h = y
		o = x + o
		goto g
	}
	goto p
i:
	r = C
	goto j
e:
	am = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(d))) = am + L
	goto a
o:
	al = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(d))+8)) = al + 1
	L = -1
	goto e
}
func Fn61733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, C, l, c, n, d, D, E, g, o, q, e, F, G, H i
	var K, r, s, t, h, f, w, L, x, N, O, y i
	var P, Q, R, S j
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18695436, 4)))
	if A == z {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 4)))
		l = *I(p.Add(a, v(u(l0))+1388))
		c = C + l*1456
		base.MemoryCopy(m, c, l1, i(80))
		n = 80
		base.MemoryCopy(m, c+n, l1+n, i(796))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 880, 4)))
		if 1 <= d {
			if d == 0 {
				g = d
			} else {
				D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4)))
				E = *I(p.Add(a, v(u(l1))+876))
				base.MemoryCopy(m, D, E, d)
				g = d
			}
		} else {
			g = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 880, 4))) = g
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 932, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 888, 4)))
		if u(o) < u(q) {
			e = o
		} else {
			e = q
		}
		if e == 0 {
			h = 0
			*I(p.Add(a, v(u(c))+924)) = h
			*I(p.Add(a, v(u(c))+888)) = h
			*B(p.Add(a, v(u(c))+884)) = b(h)
		} else {
			*I(p.Add(a, v(u(c))+888)) = e
			F = i(*B(p.Add(a, v(u(l1))+884)))
			*B(p.Add(a, v(u(c))+884)) = b(F)
			G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 924, 4)))
			*I(p.Add(a, v(u(c))+924)) = G
			if e == 0 {
			} else {
				H = *I(p.Add(a, v(u(c))+928))
				K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 928, 4)))
				base.MemoryCopy(m, H, K, e)
			}
			r = 916
			P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = P
			s = 908
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = Q
			t = 900
			R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = R
			S = *J(p.Add(a, v(u(l1))+892))
			*J(p.Add(a, v(u(c))+892)) = S
		}
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 936, 4)))
		if f == 0 {
		} else {
			if f == 0 {
			} else {
				w = 940
				base.MemoryCopy(m, c+w, l1+w, f)
			}
		}
		L = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 940, 1))) = b(L)
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 936, 4))) = f
		x = l + 1
		N = *I(p.Add(a, k[50]))
		if u(x) < u(N) {
			y = x
		} else {
			O = 1
			*B(p.Add(a, v(u(l0))+1384)) = b(O)
			y = 0
		}
		*I(p.Add(a, v(u(l0))+1388)) = y
	}
	return
}
func Fn61901(m *base.Module) {
	a := m.M
	var d, h, j, l, e, n, o, q, r, s, t, u, v, w, f, x i
	var y, z, A, g, C, D, E, F, G, H, c, J, K, L, N, O i
	d = 0
	Fn61902(m, 18700032, 229971, 25, d, d, 9359917, 10)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18700052, 4))) = j
	Fn61903(m, 18700032)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	n = *I(p.Add(a, k[51]))
	o = *I(p.Add(a, k[52]))
	Fn61902(m, 18700224, n, o, e, e, 9359917, 11)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18700244, 4))) = 1
	Fn61903(m, 18700224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, k[53]))
	u = *I(p.Add(a, k[54]))
	Fn61902(m, 18700416, t, u, 64, s, 9359917, 12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18700436, 4))) = 2
	Fn61903(m, 18700416)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	x = *I(p.Add(a, k[55]))
	y = *I(p.Add(a, k[56]))
	Fn61902(m, 18700608, x, y, f, f, 9359917, 14)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18700628, 4))) = 3
	Fn61903(m, 18700608)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	C = *I(p.Add(a, k[57]))
	D = *I(p.Add(a, k[58]))
	Fn61902(m, 18700800, C, D, g, g, 9359917, 15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18700804, 1))) = b(G)
	*I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4))) = F
	Fn61903(m, 18700800)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18701456, 4))) = 1
	*B(p.Add(a, k[59])) = b(c)
	J = *I(p.Add(a, k[60]))
	K = *I(p.Add(a, k[61]))
	Fn61902(m, 18700992, J, K, c, c, 9359917, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	*I(p.Add(a, k[62])) = N
	Fn61903(m, 18700992)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*I(p.Add(a, k[63])) = 1
		return
	}
a:
	return
}
func Fn62056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, aa, c, C, D, ab, E, ac, ad, h, ae, af, ag, ah, ai, F i
	var G, q, H, aj, ak, al, J, l, am, f, an, K, ao, n, ap, aq i
	var ar, as, at, au, av, L, aw, N, ax, ay, az, o, aA, aB, O, P i
	var Q, R, g, r, s, t, aC, aD, aE, d, aF, w, S, aG, T, x i
	var V, W, e, aH, y, X, aI, Y, z, Z i
	var aJ j
	_, _, _, _, _, _ = ad, ae, ag, ay, aA, aB
	A = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = A
	C = c + 4
	*I(p.Add(a, v(u(c))+8)) = C
	*I(p.Add(a, v(u(c))+4)) = C
	D = 18667108
	ab = i(*B(p.Add(a, base.MemoryEA(m, 18667108, 0, 1))))
	if ab&15 != 0 {
		goto g
	}
	E = 0
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ac == E {
		goto h
	}
g:
	ad = Fn9547(m, D, 0)
	a = m.M
h:
	h = A
i:
	if u(h) < u(l1) {
		goto j
	}
	ae = Fn9550(m, 18667108)
	a = m.M
	af = *I(p.Add(a, v(u(c))+8))
	n = af
k:
	if n == c+4 {
		goto l
	}
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14892460, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 28, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	at = Fn9754(m, ap, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto m
	}
	av = *I(p.Add(a, v(u(n))+4))
	n = av
	goto k
b:
	e = c + 4
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aH == 0 {
		goto c
	}
	*I(p.Add(a, v(u(e))+8)) = 0
	y = *I(p.Add(a, v(u(e))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aI = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = X
	if y == e {
		goto c
	}
	z = y
n:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn9018(m, z, 12)
	a = m.M
	if Z != e {
		z = Z
		goto n
	}
c:
	m.G0 = c + 16
	return W
a:
	aE = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 4
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if aF == 0 {
		goto d
	}
	*I(p.Add(a, v(u(d))+8)) = 0
	w = *I(p.Add(a, v(u(d))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aG = *I(p.Add(a, u(d)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = S
	if w == d {
		goto d
	}
	x = w
o:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Fn9018(m, x, 12)
	a = m.M
	if V != d {
		x = V
		goto o
	}
d:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	return 0
j:
	ag = 18667096
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0+h<<2)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 60, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 18667096, 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, 18667096, 4, 4)))
	if F == G {
		goto e
	}
	q = F
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	al = Fn61658(m, ai, ak)
	a = m.M
	if al != 0 {
		goto q
	}
	l = H
r:
	if l == 0 {
		goto s
	}
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 1))) = b(am)
	f = Fn9012(m, 12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l
	K = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(f))) = K
	*I(p.Add(a, v(u(f))+4)) = c + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = f
	*I(p.Add(a, v(u(c))+4)) = f
	ao = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = ao + 1
s:
	h = h + 1
	goto i
e:
	l = 0
	goto r
q:
	J = q + 4
	if J != G {
		q = J
		goto p
	}
	goto e
l:
	L = 18667108
	aw = i(*B(p.Add(a, k[64])))
	if aw&15 != 0 {
		goto t
	}
	N = 0
	ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, L, i(4), 4))), base.Ui32(N), base.Ui32(i(10))))
	if ax == N {
		goto u
	}
t:
	ay = Fn9547(m, L, 0)
	a = m.M
u:
	az = *I(p.Add(a, v(u(c))+8))
	o = az
v:
	if o != c+4 {
		goto w
	}
	aA = Fn9550(m, 18667108)
	a = m.M
	W = 0
	goto b
m:
	W = 1
	goto b
w:
	aB = 18667096
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 18667096, 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, 18667096, 4, 4)))
	R = Fn9494(m, P, O, (Q-P)>>2)
	a = m.M
	if R != 0 {
		goto x
	}
	g = Q
y:
	r = *I(p.Add(a, k[65]))
	if g == r {
		goto z
	}
	s = g + 4
	t = r - s
	if r == s {
		goto f
	}
	if t == 0 {
		goto f
	}
	base.MemoryCopy(m, g, s, t)
f:
	*I(p.Add(a, k[65])) = g + t
z:
	Fn62054(m, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(o))+4))
	o = aD
	goto v
x:
	g = R
	goto y
}
func Fn63509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, k, c, l, d, n, o, e, f, K, L, N, q, O, r i
	var s, t, P, Q, w, R, x, y, S, T, z, V, A, W, X, Y i
	var Z, B, aa, ab, ac, C, D, E, ad, F, g, G, ae, H, h, j i
	J = m.G0
	b = J - 64
	m.G0 = b
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	c = l0 + 20
	l = l1 + 440
	if c == l {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if 95 < u(d+-1) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, c, l, d)
a:
	n = l0 + 120
	o = l1 + 540
	if n == o {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	if 254 < u(e+-1) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = e
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, n, o, e)
b:
	f = l2 + 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if K != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4))) = f
c:
	y = 128
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11545308
	T = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = T
	z = b + 8
	base.MemoryFill(m, z, i(0), i(56))
	Fn62236(m, l1, 1, 0, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	A = 134
	if k&3 != 2 {
		j = A
		goto d
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if k != W {
		j = A
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Y = *I(p.Add(a, v(u(b))+8))
	Z = *I(p.Add(a, v(u(b))+12))
	B = Y - Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = X + B
	aa = *I(p.Add(a, v(u(b))+32))
	ab = *I(p.Add(a, v(u(b))+16))
	ac = *I(p.Add(a, v(u(b))+20))
	C = ab - ac
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = aa + C
	D = 0
	E = *I(p.Add(a, v(u(b))+28))
	ad = *I(p.Add(a, v(u(b))+40))
	F = E - ad
	if u(E) < u(F) {
		goto j
	}
	g = F
k:
	*I(p.Add(a, v(u(b))+28)) = g
	*I(p.Add(a, v(u(b))+48)) = B - g
	G = *I(p.Add(a, v(u(b))+36))
	ae = *I(p.Add(a, v(u(b))+44))
	H = G - ae
	if u(G) < u(H) {
		goto l
	}
	h = H
m:
	*I(p.Add(a, v(u(b))+36)) = h
	*I(p.Add(a, v(u(b))+56)) = C - h
	base.MemoryCopy(m, l0+388, z, i(56))
	j = D
d:
	m.G0 = b + 64
	return j
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 0
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = 0
	goto b
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	N = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if q != 0 {
		goto n
	}
	r = 0
o:
	s = *I(p.Add(a, v(u(l2))+156))
	if u(r+-1) < u(L) {
		goto p
	}
	t = f
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4))) = t
	if s == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l2))+164))
	Q = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	if w != 0 {
		goto r
	}
	x = 0
s:
	if u(x+-1) < u(P) {
		y = 136
		goto h
	}
	goto c
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1968, 4)))
	r = O
	goto o
p:
	t = s
	goto q
r:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1968, 4)))
	x = R
	goto s
i:
	return 0
j:
	g = D
	goto k
l:
	h = 0
	goto m
}
func Fn63682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, z, c, l, L, N, O, n, P, A, Q, R, T, V i
	var W, X, Y, Z, g, aa, o, ab, C, ac, ad, ae, af, ag, ah, ai i
	var q, aj, ak, al, am, an, r, ao, ap, aq, ar, as, s, at, au, av i
	var k, aw, t, ax, D, ay, az, aA, aB, E, F, G, aC, aD, aE, aF i
	var aG, aH, aI, aJ, K i
	var aK, d, aL, aM, e, aN, aO, f, aP, aQ j
	_, _, _, _, _, _ = R, X, aa, ae, aw, aA
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if x == w {
		goto g
	}
	y = l0 + 236
	z = l0 + 260
	c = x
	l = l3 + 4
h:
	if l4 == 0 {
		goto i
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	A = L
j:
	switch A & 65535 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	default:
	}
a:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if K != 0 {
		c = K
		l = l + 4
		goto h
	}
g:
	return 0
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(u(n)>>3))), 0, 1))))
	if i(u(P)>>(uint(n&7)%32))&1 == 0 {
		goto a
	}
	A = n
	goto j
f:
	E = 0
	F = *I(p.Add(a, v(u(c))+12))
	if F == E {
		goto r
	}
	G = F + E
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	aE = aC | aD
	*B(p.Add(a, u(G))) = b(aE)
s:
	goto a
q:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 271, 1))))
	aw = base.B2i32(k < 0)
	if k < 0 {
		goto t
	}
	t = k
u:
	if t == 0 {
		goto f
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if k < 0 {
		goto v
	}
	D = z
w:
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 24, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i) i)(m, c, D, t, 16044356)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	goto a
p:
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aq + -1 {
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
b:
	goto a
o:
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4))))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch al + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
	case 7:
		goto G
	}
c:
	goto a
n:
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch ag + -1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	default:
	case 7:
		goto L
	}
d:
	goto a
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 247, 1))))
	aa = base.B2i32(g < 0)
	if g < 0 {
		goto M
	}
	o = g
N:
	if o == 0 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if g < 0 {
		goto O
	}
	C = y
P:
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	ae = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, c, C, o, 16044356)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	goto a
l:
	aK = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))))
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 4)))
	X = m.T0[W].(func(*base.Module, i, j, i) i)(m, c, aK, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	goto a
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	R = Fn10906(m, c, l0+24, Q, 16044356)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto a
	}
e:
	return 0
M:
	o = Z
	goto N
O:
	C = ab
	goto P
L:
	ak = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = d
	goto d
K:
	aj = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = u(d)
	goto d
J:
	q = *I(p.Add(a, v(u(c))+4))
	aL = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))) = b(aL)
	aM = j(v(d) >> 8)
	*B(p.Add(a, v(u(q))+1)) = b(aM)
	*B(p.Add(a, u(q))) = b(d)
	goto d
I:
	ai = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))) = h(d)
	goto d
H:
	ah = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(d)
	goto d
G:
	ap = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = e
	goto c
F:
	ao = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = u(e)
	goto c
E:
	r = *I(p.Add(a, v(u(c))+4))
	aN = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))) = b(aN)
	aO = j(v(e) >> 8)
	*B(p.Add(a, v(u(r))+1)) = b(aO)
	*B(p.Add(a, u(r))) = b(e)
	goto c
D:
	an = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))) = h(e)
	goto c
C:
	am = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(e)
	goto c
B:
	au = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = f
	goto b
A:
	at = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = u(f)
	goto b
z:
	s = *I(p.Add(a, v(u(c))+4))
	aP = j(v(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(aP)
	aQ = j(v(f) >> 8)
	*B(p.Add(a, v(u(s))+1)) = b(aQ)
	*B(p.Add(a, u(s))) = b(f)
	goto b
y:
	as = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))) = h(f)
	goto b
x:
	ar = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(f)
	goto b
t:
	t = av
	goto u
v:
	D = ax
	goto w
r:
	aF = i(*B(p.Add(a, v(u(c))+16)))
	if aF != 1 {
		goto Q
	}
	aG = 1
	*B(p.Add(a, v(u(c))+17)) = b(aG)
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = aJ
Q:
	goto s
}
func Fn64947(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, e, f, q, r, A, s, g, h, C, D, E, F, G, H, K i
	var L, c, N, O, P, Q, R, S, T, U, V, W, X, k, Y, Z i
	var l, aa, ab, d, t, w, x, ac, n, y, ad, ae, af, ag, ah, ai i
	var aj, ak, o i
	var al j
	_, _ = aa, ag
	z = m.G0
	e = z - 16
	m.G0 = e
	if l0 == 0 {
		goto g
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 896, 4)))
	if q != 0 {
		s = q
		goto h
	}
	r = Fn28607(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+896)) = r
	s = r
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(C)
	D = Fn64948(m, l0, 1041, e+15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		o = 1
		goto c
	}
	F = i(*B(p.Add(a, v(u(e))+15)))
	if F != 1 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17697880, 4)))
	Fn64949(m, h, g, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	if h == 0 {
		goto k
	}
	Fn9018(m, h, 48)
	a = m.M
k:
	c = *I(p.Add(a, u(g)))
	N = i(*B(p.Add(a, v(u(g))+4)))
	if N != 1 {
		goto l
	}
	if c == 0 {
		goto d
	}
	O = Fn29194(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9018(m, O, 792)
	a = m.M
d:
	d = *I(p.Add(a, v(u(f))+652))
	if d == 0 {
		goto m
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto n
	}
	w = 0
	*I(p.Add(a, u(d))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = w
	x = 18399584
	*I(p.Add(a, v(u(d))+8)) = x
	*I(p.Add(a, v(u(d))+4)) = x
	ac = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = ac
	n = t
o:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, n)
	a = m.M
	if y != 0 {
		n = y
		goto o
	}
n:
	ad = *I(p.Add(a, v(u(f))+652))
	Fn9058(m, ad)
	a = m.M
	*I(p.Add(a, v(u(f))+652)) = 0
m:
	Fn28622(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn9058(m, l0)
	a = m.M
g:
	o = 0
c:
	m.G0 = e + 16
	return o
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if af == 0 {
		goto q
	}
	m.ExcPending = 1
	goto b
i:
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	Fn64949(m, h, g, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
l:
	if c != 0 {
		goto r
	}
	l = 0
e:
	aa = Fn29272(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
r:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 772, 4)))
	if 5 < u(Q+-1) {
		l = c
		goto e
	}
	R = *I(p.Add(a, v(u(c))+772))
	if R == 2 {
		goto s
	}
f:
	Z = *I(p.Add(a, u(g)))
	l = Z
	goto e
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 6204, 4)))
	U = Fn9565(m)
	a = m.M
	V = Fn9535(m, T, U)
	a = m.M
	if V == 0 {
		goto f
	}
	W = *I(p.Add(a, v(u(c))+780))
	Fn24125(m, W)
	a = m.M
	X = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(X+544)), 0, 4)))
	if k == 0 {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 3752, 8))) = 0
	*I(p.Add(a, v(u(k))+520)) = 0
t:
	*I(p.Add(a, v(u(c))+772)) = 3
	Y = *I(p.Add(a, v(u(c))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 3380, 4))) = 0
	goto f
q:
	m.G0 = e
	ag = Fn9042(m, i(al))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn52473(m, 382715)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	o = 1
	goto c
p:
	return 0
}
func Fn65145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, e, n, o, q, r, f, s, t, w, h, x, y, z, A i
	var C, c, D, E, F, G, H, K, L, N, O, P, Q, k, R, T i
	var V, W, X, Y, Z, g i
	var aa, ab, ac j
	_ = G
	l = m.G0
	d = l - 208
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if e == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		g = 1
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+24))
	if f == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	m.T0[t].(func(*base.Module, i))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
f:
	*I(p.Add(a, v(u(l1))+24)) = 0
e:
	h = Fn9012(m, 224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn22747(m, h, z, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(L)
	*I(p.Add(a, u(c))) = 10271332
	*I(p.Add(a, v(u(l1))+24)) = c
	ac = j(*U(p.Add(a, u(l1))))
	*J(p.Add(a, v(u(c))+200)) = ac
	N = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+92)) = N
	O = i(*B(p.Add(a, v(u(l1))+8)))
	*B(p.Add(a, v(u(c))+88)) = b(O)
	P = *I(p.Add(a, v(u(l1))+12))
	Q = i(*S(p.Add(a, v(u(l1))+23)))
	base.MemoryFill(m, d+12, i(0), i(196))
	if Q < 0 {
		goto h
	}
	k = l1 + 12
i:
	R = Fn52009(m, k, 32, 0, d+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = R
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = X
b:
	m.G0 = d + 208
	return g
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
d:
	F = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	if F == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
g:
	E = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, h, 224)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto d
j:
	m.G0 = d
	G = Fn9042(m, i(ab))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 1
	goto b
h:
	k = P
	goto i
}
func Fn65303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, t, w, x, y, k, z, A, l, C, D, E, F, G, n, g i
	var h, H, J, o, f, q, c, r, e, j, s, K, L, N, O, b i
	d = 0
	switch l2 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	case 3:
		goto e
	}
a:
	return b
b:
	if f == 0 {
		b = d
		goto a
	}
	if l3 != 0 {
		goto f
	}
	q = 4
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if u(c) < 128 {
		b = c
		goto a
	}
	if u(c+-40960) < 16384 {
		b = c
		goto a
	}
	if 40959 < u(c) {
		goto h
	}
	e = c + -128
i:
	if 1587599 < u(e) {
		b = 0
		goto a
	}
	j = 10
	s = base.I32_div_u_s(e, j)
	K = base.I32_div_u_s(e, i(1260))
	L = base.I32_rem_u_s(K&65535, j)
	N = base.I32_div_u_s(e, i(12600))
	O = base.I32_rem_u_s(s, i(126))
	b = e - s*j | (L<<16 | N<<24 | (O<<8+33024)&65280 + -2127560704) | 48
	goto a
e:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	n = D*12600 + E*1260 + F*10 + G
	g = n + -1687218
	if 40831 < u(g) {
		goto j
	}
	h = n + -1687090
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(J+i(u(h)>>6)&67108860)), 0, 4)))
	if o == 0 {
		b = d
		goto a
	}
	f = o + h&255*12
	goto b
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((k+32)&255) < 192 {
		b = d
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A+k<<2)), 0, 4)))
	if l == 0 {
		b = d
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	f = l + C*12
	goto b
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	f = x + y*12
	goto b
j:
	if g&-256 != 189952 {
		b = d
		goto a
	}
	h = g & 59135
	goto k
f:
	q = 0
	goto g
h:
	if c&-256 == 58880 {
		goto l
	}
	r = c
m:
	e = r
	goto i
l:
	r = c | 131072
	goto m
}
func Fn65309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, S, T, U, h, y, z, A, C, b, D, E, k, F, l, G i
	var n, J, o, f, V, W, X, Y, K, Z, aa, L, ab, ac, ad, ae i
	var af, N, q, r, ag, ah, O, j, d, P, g, s, Q, ai, aj, ak i
	var al, c, e, t, R, w i
	x = -1
	switch l2 + x {
	case 0:
		goto g
	case 1:
		goto h
	default:
		o = 0
	case 3:
		goto i
	}
d:
	f = 0
	switch l2 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		c = f
	case 3:
		goto l
	}
a:
	if c != 0 {
		goto m
	}
	e = o
n:
	if u(e) < 65536 {
		w = e
		goto e
	}
	t = 255
	R = 10
	w = e&t + ((i(u(e)>>24)*R+i(u(e)>>16)&t)*126+i(u(e)>>8)&t)*R + -18464434
e:
	return w
b:
	if 32095 < u(b+-33088) {
		goto o
	}
	D = b & 255
	if 127 < u(D) {
		goto p
	}
	E = -64
q:
	n = (D+i(u(b)>>8)*190+E)<<1 + 12953588
f:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if J == 0 {
		o = b
		goto d
	}
	return J | -6291456
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = 24
	z = 65280
	A = 8
	C = h<<(uint(y)%32) | h&z<<(uint(A)%32) | (i(u(h)>>(uint(A)%32))&z | i(u(h)>>(uint(y)%32)))
	if C == -29753799 {
		w = x
		goto e
	}
	b = C
	goto b
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	b = T<<8 | U
	goto b
g:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	b = S
	goto b
o:
	if 16553210 < u(b+2126971592) {
		goto r
	}
	k = 255
	F = 10
	n = (b&k+((i(u(b)>>24)*F+i(u(b)>>16)&k)*126+i(u(b)>>8)&k)*F)<<1 + 9653212
	goto f
p:
	E = -65
	goto q
r:
	if 50796032 < u(b+1791851978) {
		o = b
		goto d
	}
	l = 255
	G = 10
	n = (b&l+((i(u(b)>>24)*G+i(u(b)>>16)&l)*126+i(u(b)>>8)&l)*G)<<1 + 9182300
	goto f
c:
	if j == 0 {
		c = f
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j+0)), 0, 4)))
	if u(d) < 128 {
		c = d
		goto a
	}
	if u(d+-40960) < 16384 {
		c = d
		goto a
	}
	if 40959 < u(d) {
		goto s
	}
	g = d + -128
t:
	if 1587599 < u(g) {
		c = 0
		goto a
	}
	s = 10
	Q = base.I32_div_u_s(g, s)
	ai = base.I32_div_u_s(g, i(1260))
	aj = base.I32_rem_u_s(ai&65535, s)
	ak = base.I32_div_u_s(g, i(12600))
	al = base.I32_rem_u_s(Q, i(126))
	c = g - Q*s | (aj<<16 | ak<<24 | (al<<8+33024)&65280 + -2127560704) | 48
	goto a
l:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	N = ac*12600 + ad*1260 + ae*10 + af
	q = N + -1687218
	if 40831 < u(q) {
		goto u
	}
	r = N + -1687090
v:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ah+i(u(r)>>6)&67108860)), 0, 4)))
	if O == 0 {
		c = f
		goto a
	}
	j = O + r&255*12
	goto c
k:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u((K+32)&255) < 192 {
		c = f
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aa+K<<2)), 0, 4)))
	if L == 0 {
		c = f
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	j = L + ab*12
	goto c
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	j = X + Y*12
	goto c
u:
	if q&-256 != 189952 {
		c = f
		goto a
	}
	r = q & 59135
	goto v
s:
	if d&-256 == 58880 {
		goto w
	}
	P = d
x:
	g = P
	goto t
w:
	P = d | 131072
	goto x
m:
	e = c
	goto n
}
func Fn65612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var s, j, k, d, l, f, n, g, a, o, L, t, q, w, x, y i
	var e, z, N, A, C, D, O, E, r, F, G, H, J, h, K i
	if l2 == 0 {
		return 0
	}
	s = 15
	if l6&s != 0 {
		goto g
	}
	j = l6 | s
h:
	k = 0
	d = k
	l = k
	f = l4
i:
	if f-l4 < l5 {
		goto j
	}
	if l5 < 1 {
		goto a
	}
	if l != 0 {
		goto a
	}
	n = 14719360
	g = 1
	a = l4
	o = 5
b:
	L = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	t = i(*B(p.Add(c, base.MemoryEA(m, v(u(n+L)), 0, 1))))
	if t != 255 {
		r = t
		F = a
		goto k
	}
	q = 0
l:
	w = q << 3
	x = *I(p.Add(c, base.MemoryEA(m, v(u(w)), 14719616, 4)))
	y = i(*B(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 1))))
	if y == 0 {
		D = a
		goto m
	}
	e = 0
	z = y
n:
	if l5 <= k-l4+a+e {
		goto c
	}
	N = i(*B(p.Add(c, base.MemoryEA(m, v(u(a+e)), 0, 1))))
	if z&255 != N {
		goto c
	}
	A = e + 1
	C = i(*B(p.Add(c, base.MemoryEA(m, v(u(x+1+e)), 0, 1))))
	if C != 0 {
		e = A
		z = C
		goto n
	}
	D = a + A
m:
	O = i(*B(p.Add(c, base.MemoryEA(m, v(u(w+14719616+o)), 0, 1))))
	r = O
	F = D + -1
k:
	if r&255 != 0 {
		H = r
		J = F
		goto d
	}
a:
	if j&128 == 0 {
		K = d
		goto e
	}
	G = l2 - d
	if G == 0 {
		goto o
	}
	base.MemoryFill(m, l1+d, i(0), G)
o:
	return l2
g:
	j = l6
	goto h
e:
	return K
p:
	K = h
	goto e
d:
	if i(u(j)>>(uint(g)%32))&1 == 0 {
		h = d
		goto q
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l1+d)), 0, 1))) = b(H)
	h = d + 1
q:
	if u(h) < u(l2) {
		d = h
		l = g
		f = J + 1
		goto i
	}
	goto p
j:
	if l == 0 {
		n = 14719104
		g = 0
		a = f
		o = 4
		goto b
	}
	n = 14719360
	g = 1
	a = f
	o = 5
	goto b
f:
	H = 255
	J = a
	goto d
c:
	E = q + 1
	if E != 40 {
		q = E
		goto l
	}
	goto f
	goto f
}
func Fn65685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, c, n, Z, o, q, aa, ab, r, ac, ad, s, t, ae, w, af i
	var x, ag, y, ah, z, ai, A, aj, C, ak, D, E, al, e, F, am i
	var an, G, J, K, L, N, O, f, P, Q, ao, g, R, j, k, S i
	var T, ap, U, d, aq, l, ar, V, W, as, at, au, av, aw, X i
	Y = m.G0
	c = Y - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = base.I32_div_u_s(n, i(100))
	if 9999 < u(n) {
		goto a
	}
	o = Z
b:
	q = 1
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(o<<(uint(q)%32))), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(aa)
	ab = *I(p.Add(a, u(l0)))
	r = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(r)
	ac = base.I32_rem_u_s(ab, i(100))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac<<(uint(q)%32))), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+2)) = h(ad)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(r)
	if 99 < u(s) {
		goto c
	}
	t = s
d:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(t<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+5)) = h(ae)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	af = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))) = b(af)
	if 99 < u(w) {
		goto e
	}
	x = w
f:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(x<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+8)) = h(ag)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ah = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))) = b(ah)
	if 99 < u(y) {
		goto g
	}
	z = y
h:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(z<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+11)) = h(ai)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aj = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))) = b(aj)
	if 99 < u(A) {
		goto i
	}
	C = A
j:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(C<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+14)) = h(ak)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 99 < u(D) {
		goto k
	}
	E = D
l:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(E<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 2))) = h(al)
	if l2 != 0 {
		goto m
	}
	d = 19
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if aq != 3 {
		goto o
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ar = base.I32_div_s(l, i(3600))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ar
	V = l >> 31
	W = 60
	as = base.I32_div_u_s(l^V-V, W)
	at = base.I32_rem_u_s(as, W)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = at
	au = Fn9424(m, l1+d, 328332, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto p
	}
	X = au + d
q:
	m.G0 = c + 16
	return X
a:
	o = 0
	goto b
c:
	t = 0
	goto d
e:
	x = 0
	goto f
g:
	z = 0
	goto h
i:
	C = 0
	goto j
k:
	E = 0
	goto l
m:
	e = l1 + 19
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	am = 0
	an = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(an)
	G = 1
	J = l2 + G
	*B(p.Add(a, base.MemoryEA(m, v(u(e+J)), 0, 1))) = b(am)
	if 6-l2 < G {
		f = F
		goto r
	}
	K = F
	L = 7 - l2
s:
	N = base.I32_div_u_s(K, i(10))
	O = L + -1
	if 1 < u(O) {
		K = N
		L = O
		goto s
	}
	f = N
r:
	if l2&1 != 0 {
		goto t
	}
	g = J
	R = f
u:
	if g < 2 {
		goto v
	}
	j = g + 2
	k = R
w:
	S = 100
	T = base.I32_div_u_s(k, S)
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u((k-T*S)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+j+-4)), 0, 2))) = h(ap)
	U = j + -2
	if 3 < u(U) {
		j = U
		k = T
		goto w
	}
v:
	d = l2 + 20
	goto n
t:
	P = 10
	Q = base.I32_div_u_s(f, P)
	ao = f - Q*P | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l2)), 0, 1))) = b(ao)
	g = l2
	R = Q
	goto u
o:
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))) = b(aw)
	X = d
	goto q
p:
	return 0
}
func Fn65707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, g, R, q, S, k, r, T, U, s, V, t, b, w, W, X i
	var x, Y, h, l, e, n, y, Z, aa, z, A, ab, ac, B, C, j i
	var ad, D, d, E, f, F, G, H, J, ae, af, K, L, o, N, O i
	var P, ag, Q i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g|a != 0 {
		goto f
	}
	t = 0
g:
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = a
	b = a + -1
	w = 4
	W = base.I32_div_s(b, w)
	X = base.I32_div_s(b, i(100))
	x = 3
	Y = base.I32_div_s(X*x+x, i(-4))
	h = 1
	l = a*365 + W + Y + h
	e = base.I32_rem_s(l-l1&h+6, i(7))
	n = l1 & w
	y = l1 & 2
	Z = *I(p.Add(c, v(u(l0))+4))
	if Z != h {
		goto b
	}
	aa = *I(p.Add(c, v(u(l0))+8))
	if u(7-e) < u(aa) {
		goto b
	}
	if y != 0 {
		goto h
	}
	z = 0
	if n != 0 {
		goto i
	}
	A = base.B2i32(u(e) < 4)
j:
	if A != 1 {
		Q = z
		goto c
	}
h:
	*I(p.Add(c, u(l2))) = b
	if b&3 == 0 {
		goto k
	}
	j = 365
d:
	ad = base.I32_rem_u_s(e-j+371, i(7))
	D = 1
	d = b
	E = l - j
	f = ad
l:
	F = f - E
	if n != 0 {
		goto m
	}
	G = base.B2i32(u(f) < 4)
n:
	if G != 0 {
		goto o
	}
	H = F + -7
p:
	J = H + t
	if D == 0 {
		goto a
	}
	if u(J) < 364 {
		goto a
	}
	if d&3 == 0 {
		goto q
	}
	o = 365
e:
	N = base.I32_rem_u_s((o+f)&65535, i(7))
	if n != 0 {
		goto r
	}
	O = base.B2i32(u(N) < 4)
s:
	if O != 1 {
		goto a
	}
	P = 1
	*I(p.Add(c, u(l2))) = d + P
	return P
f:
	q = a*365 + g*31 + R + -31
	if 2 < u(g) {
		goto t
	}
	k = a + -1
	r = q
u:
	T = base.I32_div_s(k, i(4))
	U = base.I32_div_s(k, i(100))
	s = 3
	V = base.I32_div_s(U*s+s, i(-4))
	t = T + r + V
	goto g
t:
	S = base.I32_div_s(g<<2+23, i(-10))
	k = a
	r = q + S
	goto u
c:
	return Q
b:
	D = i(u(y) >> (uint(h) % 32))
	d = a
	E = l
	f = e
	goto l
i:
	A = base.B2i32(e == z)
	goto j
k:
	ab = base.I32_rem_u_s(b, i(100))
	if ab != 0 {
		j = 366
		goto d
	}
	ac = base.I32_rem_u_s(b, i(400))
	if ac != 0 {
		goto v
	}
	B = 366
w:
	if b != 0 {
		goto x
	}
	C = 365
y:
	j = C
	goto d
v:
	B = 365
	goto w
x:
	C = B
	goto y
m:
	G = base.B2i32(f == 0)
	goto n
o:
	H = F
	goto p
a:
	ag = base.I32_div_u_s(J, i(7))
	Q = ag + 1
	goto c
q:
	ae = base.I32_rem_u_s(d, i(100))
	if ae != 0 {
		o = 366
		goto e
	}
	af = base.I32_rem_u_s(d, i(400))
	if af != 0 {
		goto z
	}
	K = 366
A:
	if d != 0 {
		goto B
	}
	L = 365
C:
	o = L
	goto e
z:
	K = 365
	goto A
B:
	L = K
	goto C
r:
	O = base.B2i32(N == 0)
	goto s
}
func Fn65793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.M
	var x, y, g, z, h, j, k, A, l, C, D, E, n, F, W, G i
	var H, J, o, a, b, c, q, K, L, r, s, N, O, X, Y, P i
	var Q, R, S, d, Z, T, U, t, f, V, w i
	_ = Z
	if l7&2 != 0 {
		goto c
	}
	x = 32 - base.I32_clz(l1)
	y = 33 - base.I32_clz(l2)
	if u(x) < u(y) {
		goto d
	}
	g = y
e:
	z = 30 - base.I32_clz(l1+-1)
	if l0 != 0 {
		goto f
	}
	h = 11
g:
	if u(z) < u(h) {
		goto h
	}
	j = h
i:
	if u(j) < u(g) {
		goto j
	}
	k = j
k:
	A = 5
	if u(A) < u(k) {
		goto l
	}
	l = A
m:
	C = 12
	if u(l) < u(C) {
		goto n
	}
	D = C
o:
	return D
c:
	if l2 != -1 {
		goto p
	}
	J = 0
q:
	o = 32 - base.I32_clz(J)
	if u(o) <= u(l0) {
		goto r
	}
	return l0
d:
	g = x
	goto e
f:
	h = l0
	goto g
h:
	j = z
	goto i
j:
	k = g
	goto k
l:
	l = k
	goto m
n:
	D = l
	goto o
p:
	E = 0
	n = l6
	F = l2 + 1
s:
	W = *I(p.Add(e, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = E + base.B2i32(W != 0)
	H = F + -1
	if H != 0 {
		E = G
		n = n + 4
		F = H
		goto s
	}
	J = G
	goto q
r:
	a = -2
	b = o
	c = l0
t:
	q = Fn65788(m, l5, l6, l2, b, l3, l4)
	e = m.M
	if 4294967176 < u(q) {
		t = a
		f = c
		goto a
	}
	if u(b) <= u(o) {
		goto u
	}
	if u(q) < u(b) {
		w = c
		goto b
	}
u:
	K = Fn65786(m, l3+748, l4+-748, l5, l2, q, l3, l4)
	e = m.M
	if 4294967176 < u(K) {
		t = a
		f = c
		goto a
	}
	L = 0
	if l2 < L {
		S = L
		goto v
	}
	r = l6
	s = l5 + 4
	N = 0
	O = l2 + 1
w:
	X = i(*B(p.Add(e, base.MemoryEA(m, v(u(s)), 0, 1))))
	Y = *I(p.Add(e, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = X*Y + N
	Q = 4
	R = O + -1
	if R != 0 {
		r = r + Q
		s = s + Q
		N = P
		O = R
		goto w
	}
	S = i(u(P) >> 3)
v:
	d = S + K
	if u(a+1) < u(d) {
		w = c
		goto b
	}
	Z = base.B2i32(u(d) < u(a))
	if u(d) < u(a) {
		goto x
	}
	T = c
y:
	if u(d) < u(a) {
		goto z
	}
	U = a
A:
	t = U
	f = T
a:
	V = b + 1
	if u(V) <= u(l0) {
		a = t
		b = V
		c = f
		goto t
	}
	w = f
b:
	return w
x:
	T = b
	goto y
z:
	U = d
	goto A
}
func Fn66025(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, N, s, O, t, d, w, e, P, x, Q, y, f, z, g i
	var R, A, T, B, h, C, k, V, D, W, E, l, F, n, o, c i
	var G, H, X, K, L, q i
	var Y, Z j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b&63 != 0 {
		r = 0
		if b&1 == r {
			e = r
		} else {
			N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			s = N & -4
			O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
			t = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
			if t < 0 {
				d = O
			} else {
				d = t
			}
			w = 1
			e = d + i(u((base.I32_clz(d|w)^31)*9+73)>>6) + w
		}
		if b&2 == 0 {
			g = e
		} else {
			P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			x = P & -4
			Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
			y = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
			if y < 0 {
				f = Q
			} else {
				f = y
			}
			z = 1
			g = e + f + i(u((base.I32_clz(f|z)^31)*9+73)>>6) + z
		}
		if b&4 == 0 {
			k = g
		} else {
			R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			A = R & -4
			T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
			B = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
			if B < 0 {
				h = T
			} else {
				h = B
			}
			C = 1
			k = g + h + i(u((base.I32_clz(h|C)^31)*9+73)>>6) + C
		}
		if b&8 == 0 {
			n = k
		} else {
			V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			D = V & -4
			W = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
			E = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
			if E < 0 {
				l = W
			} else {
				l = E
			}
			F = 1
			n = k + l + i(u((base.I32_clz(l|F)^31)*9+73)>>6) + F
		}
		if b&16 == 0 {
			o = n
		} else {
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
			o = i(u((base.I32_wrap_i64(base.I64_clz(Y|1))^63)*9+137)>>6) + n
		}
		if b&32 == 0 {
			c = o
		} else {
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
			c = i(u((base.I32_wrap_i64(base.I64_clz(Z|1))^63)*9+137)>>6) + o
		}
	} else {
		c = 0
	}
	G = *I(p.Add(a, v(u(l0))+4))
	if G&1 == 0 {
		q = c
	} else {
		H = G & -2
		X = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
		K = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 15, 1))))
		if K < 0 {
			L = X
		} else {
			L = K
		}
		q = L + c
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(q))
	return q
}
func Fn66027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, r, g, s, c, t, h, w, x, y, d, z, k, A, B, C i
	var e, D, l, E, F, G, f, H, n, K, L, o, q, N i
	var O, P j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if b&63 == 0 {
		goto b
	}
	if b&1 == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = 1
	*I(p.Add(a, v(u(l0))+8)) = r | g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c&g == 0 {
		h = c
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c&-2)), 0, 4)))
	h = t
d:
	Fn66129(m, l0+16, s&-4, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	if b&2 == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x | 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d&1 == 0 {
		k = d
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	k = z
f:
	Fn66129(m, l0+20, y&-4, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	if b&4 == 0 {
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = B | 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e&1 == 0 {
		l = e
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 0, 4)))
	l = D
h:
	Fn66129(m, l0+24, C&-4, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	if b&8 == 0 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = F | 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if f&1 == 0 {
		n = f
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f&-2)), 0, 4)))
	n = H
j:
	Fn66129(m, l0+28, G&-4, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	if b&16 == 0 {
		goto k
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = O
k:
	if b&32 == 0 {
		goto l
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = P
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L | b
b:
	o = *I(p.Add(a, v(u(l1))+4))
	if o&1 == 0 {
		goto m
	}
	q = 4
	Fn66281(m, l0+q, o&-2+q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
m:
	return
a:
	return
}
func Fn66179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, d, k, l, y, z, A, C, b, n, D, o, E, q, r i
	var F, h, e, s, f, t, G, H, K, L, N, O, w, P i
	var g, Q j
	x = m.G0
	c = x - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 1 {
		goto e
	}
	k = 8
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l != 0 {
		goto f
	}
	y = Fn9012(m, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = y
g:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+8)) = i(u(l0) >> 4)
	*I(p.Add(a, v(u(l0))+16)) = b
c:
	m.G0 = c + 16
	return
e:
	*I(p.Add(a, v(u(l0))+4)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = D
	o = Fn66219(m, c+8, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = l1 << 2
	if q == 0 {
		goto h
	}
	base.MemoryFill(m, o, i(0), q)
h:
	*I(p.Add(a, v(u(l0))+16)) = o
	r = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+12)) = F
	if u(d) <= u(r) {
		goto i
	}
	h = r
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+h<<2)), 0, 4)))
	s = e & 1
	if e == 0 {
		goto d
	}
	if s != 0 {
		goto d
	}
	f = e
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	G = Fn25781(m, c+15, Q&1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(l0))+8))
	Fn66180(m, l0, (K+-1)&base.I32_wrap_i64(j(v(base.I64_extend_i32_u(G^L)*-7046029254386353131)>>32)), f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		f = t
		goto k
	}
b:
	w = h + 1
	if w != d {
		h = w
		goto j
	}
i:
	P = *I(p.Add(a, v(u(l0))+20))
	if P != 0 {
		goto c
	}
	Fn9018(m, n, d<<2)
	a = m.M
	goto c
f:
	A = Fn66127(m, l, 32)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = A
		goto g
	}
a:
	return
d:
	if s == 0 {
		goto b
	}
	Fn66260(m, l0, e+-1, 28822)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn66183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, d, k, l, y, z, A, B, b, n, C, o, D, q, r i
	var E, h, e, s, f, t, F, G, H, K, L, N, w, O i
	var g, P j
	x = m.G0
	c = x - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 1 {
		goto e
	}
	k = 8
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l != 0 {
		goto f
	}
	y = Fn9012(m, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = y
g:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+8)) = i(u(l0) >> 4)
	*I(p.Add(a, v(u(l0))+16)) = b
c:
	m.G0 = c + 16
	return
e:
	*I(p.Add(a, v(u(l0))+4)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = C
	o = Fn66219(m, c+8, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = l1 << 2
	if q == 0 {
		goto h
	}
	base.MemoryFill(m, o, i(0), q)
h:
	*I(p.Add(a, v(u(l0))+16)) = o
	r = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+12)) = E
	if u(d) <= u(r) {
		goto i
	}
	h = r
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+h<<2)), 0, 4)))
	s = e & 1
	if e == 0 {
		goto d
	}
	if s != 0 {
		goto d
	}
	f = e
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))))
	F = Fn25781(m, c+15, P)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+8))
	Fn66184(m, l0, (H+-1)&base.I32_wrap_i64(j(v(base.I64_extend_i32_u(F^K)*-7046029254386353131)>>32)), f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t != 0 {
		f = t
		goto k
	}
b:
	w = h + 1
	if w != d {
		h = w
		goto j
	}
i:
	O = *I(p.Add(a, v(u(l0))+20))
	if O != 0 {
		goto c
	}
	Fn9018(m, n, d<<2)
	a = m.M
	goto c
f:
	A = Fn66127(m, l, 32)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		b = A
		goto g
	}
a:
	return
d:
	if s == 0 {
		goto b
	}
	Fn66260(m, l0, e+-1, 28823)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn66187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, d, k, l, y, z, A, B, b, n, C, o, D, q, r i
	var E, h, e, s, f, t, F, G, H, K, L, N, w, O i
	var g, P j
	x = m.G0
	c = x - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 1 {
		goto e
	}
	k = 8
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l != 0 {
		goto f
	}
	y = Fn9012(m, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = y
g:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+8)) = i(u(l0) >> 4)
	*I(p.Add(a, v(u(l0))+16)) = b
c:
	m.G0 = c + 16
	return
e:
	*I(p.Add(a, v(u(l0))+4)) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = C
	o = Fn66219(m, c+8, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = l1 << 2
	if q == 0 {
		goto h
	}
	base.MemoryFill(m, o, i(0), q)
h:
	*I(p.Add(a, v(u(l0))+16)) = o
	r = *I(p.Add(a, v(u(l0))+12))
	E = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+12)) = E
	if u(d) <= u(r) {
		goto i
	}
	h = r
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n+h<<2)), 0, 4)))
	s = e & 1
	if e == 0 {
		goto d
	}
	if s != 0 {
		goto d
	}
	f = e
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	F = Fn25781(m, c+15, P)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(l0))+8))
	Fn66188(m, l0, (H+-1)&base.I32_wrap_i64(j(v(base.I64_extend_i32_u(F^K)*-7046029254386353131)>>32)), f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t != 0 {
		f = t
		goto k
	}
b:
	w = h + 1
	if w != d {
		h = w
		goto j
	}
i:
	O = *I(p.Add(a, v(u(l0))+20))
	if O != 0 {
		goto c
	}
	Fn9018(m, n, d<<2)
	a = m.M
	goto c
f:
	A = Fn66127(m, l, 32)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		b = A
		goto g
	}
a:
	return
d:
	if s == 0 {
		goto b
	}
	Fn66260(m, l0, e+-1, 28824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn66229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, q, c, d, g, l, y, z, r, s, A, C, D, E, F i
	var h, f, k, t, w, G, n, H, K, o i
	var L, N, O, P j
	x = m.G0
	e = x - 16
	m.G0 = e
	q = l0 + 24
	c = l0 + 8
	d = l1
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == 0 {
		goto d
	}
	if u(d) <= u(g) {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if y != 0 {
		goto f
	}
	*I(p.Add(a, u(l0))) = q
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(z)
g:
	o = 0
a:
	m.G0 = e + 16
	return o
d:
	*I(p.Add(a, v(u(l0))+4)) = d
	o = g - d + 16
	goto a
e:
	n = d - c
	if n == 0 {
		goto h
	}
	base.MemoryCopy(m, l, c, n)
h:
	H = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = H + n
	K = *I(p.Add(a, u(l0)))
	o = K - d
	goto a
f:
	r = g - c
	if r == 0 {
		goto b
	}
	base.MemoryCopy(m, l, c, r)
b:
	s = *I(p.Add(a, v(u(l0))+40))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, s, e+8, e+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	if D != 0 {
		goto j
	}
	*I(p.Add(a, u(l0))) = q
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(F)
k:
	w = c
l:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if G == 0 {
		d = w + (d - g)
		goto c
	}
	goto g
m:
	f = *I(p.Add(a, v(u(e))+8))
	k = *I(p.Add(a, u(l0)))
	if h < 17 {
		goto n
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = L
	t = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8))) = N
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = f + h + -16
	w = f
	goto l
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if h == 0 {
		goto b
	}
	goto m
i:
	return 0
n:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = O
	*I(p.Add(a, v(u(l0))+4)) = f
	*I(p.Add(a, u(l0))) = c + h
	goto k
}
func Fn66424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, c, d, t, Z, aa, ab, ac, ad, e, ae, g, w, h, x, y i
	var z, A, af, o, q, C, k, D, l, E, F, G, H, ag, r, s i
	var K, n, f, L, ah, N, ai, aj, ak, al, O, am, an, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, P, aC, Q i
	var aD, aE, R, aF, S, T, V, aG, W, X j
	Y = m.G0
	c = Y - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = 8
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aE
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if aa == 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac == 0 {
		goto a
	}
	ad = i(*B(p.Add(a, u(c))))
	e = ad
g:
	if e&255 != 0 {
		goto h
	}
	ae = *I(p.Add(a, v(u(c))+4))
	if ae == 0 {
		goto a
	}
h:
	g = *I(p.Add(a, v(u(c))+4))
	if g != 0 {
		goto i
	}
	o = 0
d:
	q = base.I32_extend8_s(o)
	*B(p.Add(a, u(c))) = b(q)
	if q != 9 {
		n = q
		f = 0
		goto j
	}
	C = 0
k:
	k = *I(p.Add(a, v(u(c))+4))
	if k != 0 {
		goto l
	}
	r = 0
e:
	s = base.I32_extend8_s(r)
	*B(p.Add(a, u(c))) = b(s)
	K = C + 1
	if s == 9 {
		C = K
		goto k
	}
	n = s
	f = K
j:
	L = f + 1
	ah = *I(p.Add(a, v(u(d))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if u(L) < u(N) {
		goto m
	}
	if u(N) < u(L) {
		goto b
	}
	if 5 < u(n) {
		goto b
	}
	if n != 5 {
		goto f
	}
	ai = *I(p.Add(a, v(u(c))+4))
	if ai != 0 {
		goto b
	}
	if e&129 == 1 {
		goto b
	}
	if f == 0 {
		goto f
	}
b:
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	Fn66403(m, ak, 1, base.I32_extend8_s(e+49))
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(d))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = am + -1
a:
	m.G0 = c + 16
	return
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = g<<2 + w + -4
	R = 0
	x = g
n:
	aF = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))))
	S = aF*10 + R
	*U(p.Add(a, u(h))) = u(S)
	T = j(v(S) >> 32)
	y = x + -1
	if y != 0 {
		h = h + -4
		R = T
		x = y
		goto n
	}
	z = base.I32_wrap_i64(T)
	A = g + -1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w+A<<2)), 0, 4)))
	if af != 0 {
		o = z
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = A
	o = z
	goto d
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = k<<2 + D + -4
	V = 0
	E = k
o:
	aG = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
	W = aG*10 + V
	*U(p.Add(a, u(l))) = u(W)
	X = j(v(W) >> 32)
	F = E + -1
	if F != 0 {
		l = l + -4
		V = X
		E = F
		goto o
	}
	G = base.I32_wrap_i64(X)
	H = k + -1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D+H<<2)), 0, 4)))
	if ag != 0 {
		r = G
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = H
	r = G
	goto e
m:
	aw = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	Fn66403(m, ax, 1, base.I32_extend8_s(e+48))
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = *I(p.Add(a, u(d)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	Fn66403(m, aA, f, 57)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(d))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = aC + (f ^ -1)
	*I(p.Add(a, u(P))) = Q
	if Q != 0 {
		e = n
		goto g
	}
	goto a
f:
	an = *I(p.Add(a, u(d)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	Fn66403(m, ao, 1, base.I32_extend8_s(e+48))
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *I(p.Add(a, u(d)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = *I(p.Add(a, v(u(d))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	Fn66403(m, ar, at+-1, 57)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		av = *I(p.Add(a, v(u(d))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 0
		goto a
	}
c:
	return
}
