package p243

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p242"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, L, b, r, s, t, c, e, N, d, O, w, P, x, Q, y i
	var R, S, z, A, j, C, T, U, f, D, E, F, G, k, V, W i
	var g, H, l, J, K, n, X, Y, o, Z, aa, ab, h i
	q = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	if l0 != 2 {
		h = q
		goto b
	}
	if l2 < 0 {
		h = q
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l2
	*I(p.Add(a, v(u(b))+24)) = l1
	r = 1
	s = r
f:
	if s == 0 {
		h = r
		goto b
	}
	t = 0
	*I(p.Add(a, v(u(b))+20)) = t
	c = b + 24
	e = b + 20
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(N) < 4 {
		z = t
		goto g
	}
	d = *I(p.Add(a, u(c)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	w = O << 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = w
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	x = P<<16 | w
	*I(p.Add(a, u(e))) = x
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	y = Q<<8 | x
	*I(p.Add(a, u(e))) = y
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	*I(p.Add(a, u(e))) = y | R
	*I(p.Add(a, u(c))) = d + 4
	S = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = S + -4
	z = 1
g:
	if z == 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+28))
	if u(A) < 2 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A + -2
	j = *I(p.Add(a, v(u(b))+24))
	C = 2
	*I(p.Add(a, v(u(b))+24)) = j + C
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	f = b + 24
	D = b + 12
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(F) < u(C) {
		l = E
		goto c
	}
	G = F + -2
	k = *I(p.Add(a, u(f)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	g = V<<8 | W
	if u(G) < u(g) {
		l = E
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = G - g
	H = k + 2
	*I(p.Add(a, u(f))) = H + g
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = g
	*I(p.Add(a, u(D))) = H
	l = 1
c:
	if l == 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	J = T<<8 | U
	K = *I(p.Add(a, v(u(b))+20))
	if K != 464 {
		goto h
	}
	n = 0
	X = Fn807(m, l3, J, 105, n, n, 106, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	if X == 0 {
		goto a
	}
d:
	ab = *I(p.Add(a, v(u(b))+28))
	s = ab
	goto f
b:
	m.G0 = b + 32
	return h
a:
	h = 0
	goto b
h:
	o = 0
	Z = Fn808(m, l3, J, K, 107, o, o, 108, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	if Z != 0 {
		goto d
	}
	goto a
e:
	return 0
}
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, P, q, g, r, s, t, Q, e, h, R, S, T, w, c, b i
	var U, V, W, x, y, z, A, C, D, j, E, X, Y, Z, F, G i
	var J, K, L, N, O, k, aa, ab, ac, l, d, ad, ae, af, ag, ah i
	var f, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 848, 4)))
	q = P + 1
	g = 16
g:
	r = q + -1
	if r != 0 {
		goto h
	}
	e = 0
i:
	if l5 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
j:
	if e != 0 {
		goto k
	}
	return 0
l:
	e = s + t + -56
	goto i
h:
	s = *I(p.Add(a, v(u(o))+844))
	t = g + 40
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+g)), 0, 2))))
	if Q != l1 {
		q = r
		g = t
		goto g
	}
	goto l
k:
	h = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 116, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4)))
	w = e + T&8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if c < h {
		n = h
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if b < 0 {
		n = h
		goto c
	}
	if b != 0 {
		goto m
	}
	j = 1
n:
	if c == 0 {
		k = j
		goto o
	}
	E = 0
	if l3 == c {
		L = E
		goto d
	}
	X = *I(p.Add(a, v(u(l0))+12))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 1))))
	if Z&8 != 0 {
		goto p
	}
	if l3 < c {
		goto q
	}
	F = 1
r:
	N = F
s:
	if N < 0 {
		goto t
	}
	O = j
u:
	k = O
o:
	aa = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 116, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 1))))
	if ac&8 != 0 {
		goto a
	}
	if l5 == 0 {
		goto a
	}
	if l3 != 772 {
		goto a
	}
	if k == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = base.B2i32(u(b+-772) < 4294966525)
a:
	l = 1
	if l4 == 0 {
		f = l
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ad != 69 {
		goto e
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if ae != 67 {
		goto e
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	if af == 0 {
		f = l
		goto b
	}
e:
	ag = Fn9471(m, d, 1030762)
	a = m.M
	if ag == 0 {
		f = l
		goto b
	}
	ah = Fn9471(m, d, 1034541)
	a = m.M
	f = base.B2i32(ah == 0)
b:
	n = f & k
c:
	return n
m:
	if l2 == b {
		C = 0
		goto f
	}
	U = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 116, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 1))))
	if W&8 != 0 {
		goto v
	}
	if l2 < b {
		goto w
	}
	x = 1
x:
	D = x
y:
	j = base.B2i32(D < 1)
	goto n
f:
	D = C
	goto y
v:
	if l2 == 256 {
		goto z
	}
	y = l2
A:
	if b == 256 {
		goto B
	}
	z = b
C:
	if z < y {
		goto D
	}
	A = 1
E:
	C = A
	goto f
w:
	x = -1
	goto x
z:
	y = 65280
	goto A
B:
	z = 65280
	goto C
D:
	A = -1
	goto E
d:
	N = L
	goto s
p:
	if l3 == 256 {
		goto F
	}
	G = l3
G:
	if c == 256 {
		goto H
	}
	J = c
I:
	if J < G {
		goto J
	}
	K = 1
K:
	L = K
	goto d
q:
	F = -1
	goto r
F:
	G = 65280
	goto G
H:
	J = 65280
	goto I
J:
	K = -1
	goto K
t:
	O = E
	goto u
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, q, h, r, k, s, c, d, e, t, f, w, x, y, z i
	var A, g, B, l i
	var C, D, n, E, F j
	o = m.G0
	b = o - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	if l2 != 0 {
		goto c
	}
	h = 0
d:
	if h&2097152 != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2584, 4)))
	if r != 0 {
		goto b
	}
	k = Fn2821(m, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k < 1 {
		goto b
	}
	*I(p.Add(a, v(u(b))+28)) = k
b:
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = l0 + 12
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 283505
	d = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 28
	*I(p.Add(a, v(u(d))+4)) = 2
	*I(p.Add(a, u(d))) = 365938
	e = b + 24
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = t
	f = b + 16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = C
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = D
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = n
	*I(p.Add(a, u(e))) = 0
	*J(p.Add(a, u(f))) = n
	w = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = w
	E = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = E
	F = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = F
	x = Fn2720(m, l1, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		l = 1
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 525115, 86, 119171)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 786691, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = g
e:
	m.G0 = b + 96
	return l
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	h = q
	goto d
a:
	return 0
}
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, n, o, q, r, f, d, e, g, b, s, t, w, c, h, C i
	var D, E, F, x, y, z, j, k, l, A i
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if n != 65536 {
		goto d
	}
	r = 9375136
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	if l3 == f {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
f:
	d = r
	e = f
	g = 1
	b = 0
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if t != 0 {
		goto i
	}
	j = 0
	k = 1
	l = b
a:
	d = d + 12
	e = j
	g = k
	b = l
	goto g
d:
	if n == 131071 {
		goto j
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = o
	if l3 != 0 {
		goto k
	}
	q = 0
l:
	return q
j:
	r = 9375216
	goto e
k:
	q = 786691
	goto l
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	if b != 0 {
		goto m
	}
	A = 191
n:
	return A
i:
	if e != 0 {
		goto o
	}
	w = s
p:
	if g == 1 {
		goto q
	}
	c = e
r:
	h = m.T0[t].(func(*base.Module) i)(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = Fn935(m, l0, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		goto s
	}
	j = c
	k = 1
	l = b
	goto a
o:
	w = e
	goto p
q:
	c = w
	goto r
s:
	if g != 0 {
		goto t
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = F
	z = b
u:
	*I(p.Add(a, u(l1))) = y
	j = c
	k = 0
	l = z
	goto a
b:
	return 0
t:
	if l3 == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = x
	z = x
	goto u
m:
	A = 0
	goto n
}
func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, d, t, w, e, x, y, z, f, A, C, g, h, D, E, F i
	var G, H, K, b, L, N, c, O, k i
	var l, n, o, q, r j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 680, 8)))
	n = base.I64_div_u_s(l, j(1000000000))
	d = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 1))))
	if w&8 != 0 {
		goto b
	}
	e = *I(p.Add(a, u(d)))
	if e < 772 {
		goto b
	}
	if e == 65536 {
		goto b
	}
	if 604800000000000 < v(l) {
		goto e
	}
	o = n
f:
	r = o
g:
	y = Fn3788(m, l1, r&4294967295, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	b = 3989
c:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 523954, b, 311049)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = c
i:
	return k
b:
	x = *I(p.Add(a, v(u(l0))+936))
	if x != 0 {
		goto j
	}
	q = n
k:
	r = q
	goto g
e:
	o = 604800
	goto f
j:
	q = 0
	goto k
h:
	f = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 1))))
	if C&8 != 0 {
		goto d
	}
	g = *I(p.Add(a, u(f)))
	if g < 772 {
		goto d
	}
	if g == 65536 {
		goto d
	}
	h = 3996
	D = Fn3788(m, l1, base.I64_extend_i32_u(l2), 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = h
		goto c
	}
	F = Fn3793(m, l1, l3, 8, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = h
		goto c
	}
d:
	H = Fn3774(m, l1, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		k = 1
		goto i
	}
	b = 4003
	goto c
a:
	return 0
}
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, o, L, N, O, P, Q, q, R, g, d, S, r, s, t i
	var e, c, h, k, w, T, l, U, V, W, x, y, X, Y, Z, b i
	var z, aa, A, n, ab, ac, C, ad, ae, D, af, f, ag, E, ah, F i
	var ai, G, aj, H i
	_ = T
	if l0 != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 530238, 248, 248805)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 3, 786690, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if N != 0 {
		goto g
	}
	O = *I(p.Add(a, v(u(l1))+4))
	if base.B2i32(O == 0) == 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 530238, 253, 248805)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 3, 115, q, q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return 0
	}
a:
	return 0
h:
	g = *I(p.Add(a, v(u(l1))+4))
	d = g + -1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if S&4 == 0 {
		goto i
	}
	r = *I(p.Add(a, v(u(l1))+8))
	s = 0
	if s < r {
		goto j
	}
	t = s
k:
	e = 0
	c = e
	h = e
	k = e
	w = e
l:
	if t == c {
		goto m
	}
	T = base.B2i32(d == c)
	if d == c {
		goto n
	}
	l = w
o:
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+h)), 0, 4)))
	W = Fn1357(m, V)
	a = m.M
	if d == c {
		goto p
	}
	x = 0
q:
	c = c + 1
	h = h + 4
	k = (l^-1)&32 + k + x
	w = l
	goto l
d:
	return H
e:
	H = 1
	goto d
r:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = aa | 4
	A = -100
s:
	n = 0
	ab = Fn1676(m, 2, l0, b+1, n, n, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		H = n
		goto d
	}
	C = A + 1
	if C != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 530238, 271, 248805)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 3, 113, D, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 0
b:
	if b != 1 {
		goto r
	}
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = z
	goto e
i:
	if g != 0 {
		goto u
	}
	b = 0
	goto b
j:
	t = r
	goto k
m:
	if g != 0 {
		goto v
	}
	y = 0
w:
	b = y
	goto b
n:
	l = -1
	goto o
p:
	x = W
	goto q
v:
	y = k
	goto w
u:
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+d<<2)), 0, 4)))
	Z = Fn1357(m, Y)
	a = m.M
	b = Z + d<<5
	goto b
t:
	if b < 0 {
		goto c
	}
	f = i(u(b) >> 5)
	ag = *I(p.Add(a, v(u(l0))+4))
	if ag <= f {
		goto c
	}
	E = b & 31
	if E != 0 {
		goto x
	}
	*I(p.Add(a, v(u(l0))+4)) = f
y:
	aj = Fn1388(m, l0, l1)
	a = m.M
	if -1 < aj {
		A = C
		goto s
	}
	goto e
c:
	goto y
x:
	*I(p.Add(a, v(u(l0))+4)) = f + 1
	ah = *I(p.Add(a, u(l0)))
	F = ah + f<<2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = -1
	*I(p.Add(a, u(F))) = ai & i(j(G<<(uint(E)%32))^j(G))
	goto c
}
func Fn1823(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, k, b, l, f, n, o, q, c, g, r, s, t, w, h i
	var x, y, z, A, C, D, E, F, G, H, j, J i
	_ = k
	if l0 == 0 {
		return 1
	}
	d = 1
	e = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(d)))
	if e != d {
		goto e
	}
	k = base.AtomicFence(m)
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if l&4 != 0 {
		c = b
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if f == 0 {
		c = b
		goto c
	}
	n = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	q = *I(p.Add(a, u(l0)))
	c = q
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if g == 0 {
		goto d
	}
	r = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 531256, 70, 427559)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 37, 102, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	Fn2573(m, 531256, 64, 427559)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 37, 107, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
b:
	return 1
e:
	if 1 < e {
		goto b
	}
	goto f
a:
	return 0
d:
	y = *I(p.Add(a, v(u(l0))+4))
	Fn4778(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn3734(m, A, 531256, 75)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3734(m, D, 531256, 76)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn3734(m, l0, 531256, 78)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, e, r, s, t, w, f, x, j, y, c, z, k, A i
	var g, B, C, D, l, E, F, G, n, o, H, J, K, h i
	d = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	r = Fn1835(m, b+8, b+12, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 527305, 77, 433004)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 524304, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = f
b:
	m.G0 = b + 16
	return h
d:
	j = Fn1892(m, e, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j < 1 {
		g = d
		goto c
	}
	c = Fn3730(m, j, 527305, 83)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		g = d
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = c
	k = Fn1892(m, e, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 1 <= k {
		goto e
	}
	g = c
c:
	B = *I(p.Add(a, v(u(b))+8))
	n = B
	o = g
f:
	if n != 16 {
		goto g
	}
	H = *I(p.Add(a, v(u(b))+12))
	Fn1071(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	Fn3734(m, o, 527305, 96)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		h = 0
		goto b
	}
a:
	return 0
e:
	C = Fn4136(m, 408)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+8))
	E = *I(p.Add(a, v(u(b))+12))
	F = Fn5646(m, l0, C, l, E, c, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		h = 1
		goto b
	}
	n = l
	o = c
	goto f
}
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var d, n, b, o, q, h, r, s, t, e, w, f, x, y, j, k i
	var g, z, A, B, C, l, D, E, c i
	d = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = d
	if l2 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 526117, 106, 292061)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 786690, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
c:
	if l6 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 526117, 110, 292061)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 151, e, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	x = Fn2101(m, l4, f, b+8, b+4, l0, l1, l5, l6, l7, l8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = f
		goto b
	}
	j = *I(p.Add(a, v(u(b))+8))
	k = *I(p.Add(a, v(u(b))+4))
	g = Fn2106(m, l0, l1, j, k, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	l = 0
f:
	Fn1360(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn1360(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = l
	goto b
e:
	A = Fn1896(m, g, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = A
	Fn1894(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 1
	goto f
}
func Fn3311(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, x, P, Q, R, j, S, y, z, T, b, n, U, A, V, W i
	var d, o, e, X, C, D, E, k, c, q, r, F, Y, s, Z, aa i
	var ab, G, H, ac, ad, ae, t, af, ag, J, K, ah, f, ai, aj, L i
	var ak, N, w, g, l, h, al, am, an, ao, ap i
	_ = Y
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	if x == 0 {
		goto g
	}
	P = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	j = Fn1416(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+68))
	if y != 0 {
		b = y
		goto h
	}
	z = Fn1366(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	b = z
h:
	n = 0
	U = *I(p.Add(a, v(u(l0))+104))
	A = l0 + 8
	V = Fn3438(m, U, A, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		N = n
		goto e
	}
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = o + -1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if X&4 == 0 {
		goto i
	}
	C = *I(p.Add(a, v(u(d))+8))
	D = 0
	if D < C {
		goto j
	}
	E = D
k:
	k = 0
	c = k
	q = k
	r = k
	F = k
l:
	if E == c {
		goto m
	}
	Y = base.B2i32(e == c)
	if e == c {
		goto n
	}
	s = F
o:
	Z = *I(p.Add(a, u(d)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+q)), 0, 4)))
	ab = Fn1357(m, aa)
	a = m.M
	if e == c {
		goto p
	}
	G = 0
q:
	c = c + 1
	q = q + 4
	r = (s^-1)&32 + r + G
	F = s
	goto l
a:
	return 0
b:
	al = *I(p.Add(a, v(u(l0))+64))
	if h == al {
		goto r
	}
	Fn1363(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
r:
	an = *I(p.Add(a, v(u(l0))+68))
	if g == an {
		goto s
	}
	Fn1363(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
s:
	Fn1420(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return l
d:
	w = 0
	g = w
	l = w
	h = w
	goto b
e:
	g = b
	l = N
	h = 0
	goto b
f:
	N = 0
	goto e
c:
	af = Fn3407(m, j, A, t, 80, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+64))
	if J != 0 {
		f = J
		goto t
	}
	K = Fn1365(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	f = K
t:
	ai = Fn3312(m, j, l0, b, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto u
	}
	g = b
	l = 0
	h = f
	goto b
i:
	if o != 0 {
		goto v
	}
	t = 0
	goto c
j:
	E = C
	goto k
m:
	if o != 0 {
		goto w
	}
	H = 0
x:
	t = H
	goto c
n:
	s = -1
	goto o
p:
	G = ab
	goto q
w:
	H = r
	goto x
v:
	ac = *I(p.Add(a, u(d)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+e<<2)), 0, 4)))
	ae = Fn1357(m, ad)
	a = m.M
	t = ae + e<<5
	goto c
u:
	*I(p.Add(a, v(u(l0))+64)) = f
	*I(p.Add(a, v(u(l0))+68)) = b
	L = 1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, v(u(l0))+108)) = ak + L
	g = b
	l = L
	h = f
	goto b
}
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, q, r, s, t, c, w, f, x, y, z i
	var g, A, d i
	var h, B, C j
	k = m.G0
	b = k - 160
	m.G0 = b
	base.MemoryFill(m, b+32, i(0), i(80))
	if l0 == 0 {
		goto c
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if l&49648 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531420, 917, 447893)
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
	m.G0 = b + 160
	return d
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if r != 0 {
		goto e
	}
	s = Fn3368(m, l0, -1, 49648, 13, 0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = s
		goto b
	}
a:
	return 0
e:
	c = b + 112
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = 80
	*I(p.Add(a, v(u(c))+8)) = b + 32
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 66308
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+148)), 0, 4))) = w
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 8))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 8))) = C
	f = 0
	x = Fn3362(m, l0, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = f
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+4))
	g = Fn3099(m, z, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		d = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	d = 1
	goto b
}
func Fn3691(m *base.Module) {
	a := m.M
	var d, e, f, g, h, j, c, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U i
	_, _, _, _ = C, F, G, T
	d = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638216, 1))))
	if e == d {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638220, 1))))
	if f != 0 {
		goto b
	}
	g = 1
	*B(p.Add(a, k[0])) = b(g)
	Fn3722(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17638224, 4)))
	c = j
c:
	if c == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn3734(m, c, 522898, 411)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
	goto c
b:
	return
a:
	return
d:
	r = 0
	*I(p.Add(a, k[1])) = r
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17638228, 4)))
	Fn4029(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, k[2])) = w
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17638232, 4)))
	Fn4029(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*I(p.Add(a, k[3])) = z
	A = *I(p.Add(a, base.MemoryEA(m, 17638236, 0, 4)))
	C = Fn9541(m, A)
	a = m.M
	D = 0
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638240, 1))))
	if E != D {
		F = Fn4032(m, 17636696)
		a = m.M
		G = Fn4032(m, 17636700)
		a = m.M
	}
	Fn4470(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn1586(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2440(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn4803(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn3485(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn3717(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn1290(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn3101(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn4132(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2536(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn4043(m, 13, 0)
	a = m.M
	U = 0
	*B(p.Add(a, k[4])) = b(U)
	goto b
}
func Fn3930(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, d, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T, V i
	_, _, _, _, _ = f, k, w, z, T
	if l0 == 0 {
		goto b
	}
	c = 1
	e = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), base.Ui32(c)))
	if e != c {
		goto c
	}
	f = base.AtomicFence(m)
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if g&1 == 0 {
		goto d
	}
	Fn3938(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if d == 0 {
		goto e
	}
	j = *I(p.Add(a, v(u(l0))+48))
	k = Fn2548(m, j, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+52))
	Fn3734(m, n, 529502, 754)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Fn3734(m, q, 529502, 759)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = 0
	s = i(*B(p.Add(a, u(l0))))
	t = s & 254
	*B(p.Add(a, u(l0))) = b(t)
d:
	w = Fn3726(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	z = Fn1823(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, C, 529502, 774)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+24))
	Fn3734(m, E, 529502, 775)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn4796(m, G, 1127)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn4029(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+4))
	Fn4029(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Fn4029(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3734(m, l0, 529502, 781)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
b:
	return
c:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if S&1 == 0 {
		goto b
	}
	T = Fn3915(m, l0, 0)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return
}
func Fn3942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, n, c, o, q, r, s, d, t, e, w, f, x, g, y i
	var z, A, B, h, C, j, D, E, k i
	b = Fn3731(m, 116, 529502, 447)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		k = 0
		goto b
	}
	n = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), u(n))
	c = Fn4025(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if c != 0 {
		goto d
	}
	Fn3930(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 529502, 455, 41637)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 15, 524303, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	return k
a:
	return 0
d:
	e = Fn4025(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = e
	if e == 0 {
		goto c
	}
	f = Fn4025(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = f
	if f == 0 {
		goto c
	}
	g = Fn4779(m, l2, 1131, 1127)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = g
	if g != 0 {
		goto e
	}
c:
	Fn3930(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 529502, 466, 41637)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 15, 524303, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
e:
	j = Fn3747(m, l0, 529502, 469)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = j
	if j != 0 {
		goto f
	}
	Fn3930(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
f:
	*I(p.Add(a, v(u(b))+32)) = l1
	k = b
	goto b
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, R, b i
	var f, r, s, t, w, x, y, z, g, n, c, d, C, e, h, D j
	var G, k, l, H, K, o, L, A, N, E, B, O, P, F, Q j
	base.MemoryFill(m, l0, i(0), i(432))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4))) = l1
	*I(p.Add(a, v(u(l0))+372)) = l2
	q = l0 + 80
	m.T0[l2].(func(*base.Module, i, i, i))(m, q, q, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+360)) = 1187
	*I(p.Add(a, v(u(l0))+352)) = 1188
	*I(p.Add(a, v(u(l0))+356)) = 1189
	f = *J(p.Add(a, v(u(l0))+88))
	r = 56
	s = 65280
	t = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	*J(p.Add(a, v(u(l0))+88)) = f<<(uint(r)%64) | f&s<<(uint(t)%64) | (f&w<<(uint(x)%64) | f&y<<(uint(z)%64)) | (j(v(f)>>(uint(z)%64))&y | j(v(f)>>(uint(x)%64))&w | (j(v(f)>>(uint(t)%64))&s | j(v(f)>>(uint(r)%64))))
	g = *J(p.Add(a, v(u(l0))+80))
	*J(p.Add(a, v(u(l0))+80)) = g<<(uint(r)%64) | g&s<<(uint(t)%64) | (g&w<<(uint(x)%64) | g&y<<(uint(z)%64)) | (j(v(g)>>(uint(z)%64))&y | j(v(g)>>(uint(x)%64))&w | (j(v(g)>>(uint(t)%64))&s | j(v(g)>>(uint(r)%64))))
	b = l0 + 96
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	c = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = d
	*J(p.Add(a, v(u(b))+128)) = c
	C = 63
	e = 1
	h = c<<(uint(C)%64) | j(v(d)>>(uint(e)%64))
	*J(p.Add(a, v(u(b))+72)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = h ^ d
	D = -2233785415175766016
	G = j(v(c) >> (uint(e) % 64))
	k = (n-d&e)&D ^ G
	*J(p.Add(a, v(u(b))+64)) = k
	l = G<<(uint(C)%64) | j(v(h)>>(uint(e)%64))
	*J(p.Add(a, v(u(b))+40)) = l
	*J(p.Add(a, v(u(b))+192)) = k ^ c
	*J(p.Add(a, v(u(b))+168)) = l ^ d
	H = l ^ h
	*J(p.Add(a, v(u(b))+104)) = H
	K = j(v(k) >> (uint(e) % 64))
	o = K ^ (n-h&e)&D
	*J(p.Add(a, v(u(b))+32)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 8))) = H ^ d
	*J(p.Add(a, v(u(b))+160)) = o ^ c
	L = o ^ k
	*J(p.Add(a, v(u(b))+96)) = L
	A = K<<(uint(C)%64) | j(v(l)>>(uint(e)%64))
	*J(p.Add(a, v(u(b))+24)) = A
	*J(p.Add(a, v(u(b))+224)) = L ^ c
	*J(p.Add(a, v(u(b))+152)) = A ^ d
	N = A ^ h
	*J(p.Add(a, v(u(b))+88)) = N
	E = A ^ l
	*J(p.Add(a, v(u(b))+56)) = E
	B = j(v(o)>>(uint(e)%64)) ^ (n-l&e)&D
	*J(p.Add(a, v(u(b))+16)) = B
	*J(p.Add(a, v(u(b))+216)) = N ^ d
	*J(p.Add(a, v(u(b))+184)) = E ^ d
	*J(p.Add(a, v(u(b))+144)) = B ^ c
	O = E ^ h
	*J(p.Add(a, v(u(b))+120)) = O
	P = B ^ k
	*J(p.Add(a, v(u(b))+80)) = P
	F = B ^ o
	*J(p.Add(a, v(u(b))+48)) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = O ^ d
	*J(p.Add(a, v(u(b))+208)) = P ^ c
	*J(p.Add(a, v(u(b))+176)) = F ^ c
	Q = F ^ k
	*J(p.Add(a, v(u(b))+112)) = Q
	*J(p.Add(a, v(u(b))+240)) = Q ^ c
	return
}
func Fn4142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, y, H, z, J, A, K, L, N, O, P, l, Q, n, c i
	var R, o, C, q, r, s, D, g, h, T, E, t, U, j, f, w i
	var V, x, k, F, W, X, Y, Z, aa, ab, e i
	_ = X
	G = m.G0
	d = G - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	y = Fn4143(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if y != 0 {
		A = y
		goto f
	}
	z = Fn4144(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	A = z
f:
	K = Fn4136(m, A)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
b:
	m.G0 = d + 16
	return e
c:
	n = 0
	c = Fn1104(m, n, n, l0, -1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c < 1 {
		e = n
		goto b
	}
	o = 0
	if o <= c {
		goto h
	}
	g = -1
i:
	if g < 0 {
		e = o
		goto b
	}
	h = Fn3730(m, g, 523176, 450)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h == 0 {
		e = o
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = h
	E = d + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	U = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(U)
	j = t + 1
	if c < 128 {
		goto j
	}
	f = 0
	w = c
k:
	if w == 0 {
		goto l
	}
	f = f + 1
	w = i(u(w) >> 8)
	goto k
g:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if u(N+-48) < 10 {
		goto c
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 523176, 435, 322860)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 8, 103, l, l)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		e = l
		goto b
	}
a:
	return 0
h:
	C = 2
	if u(c) < 128 {
		s = C
		goto d
	}
	q = c
	r = C
m:
	if q < 1 {
		s = r
		goto d
	}
	q = i(u(q) >> 8)
	r = r + 1
	goto m
d:
	if s < c^2147483647 {
		goto n
	}
	D = -1
o:
	g = D
	goto i
n:
	D = s + c
	goto o
p:
	W = *I(p.Add(a, v(u(d))+12))
	X = Fn1104(m, W, c, l0, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = h
	Z = Fn1107(m, 0, d+8, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn3734(m, h, 523176, 461)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = Z
	goto b
e:
	*I(p.Add(a, u(E))) = F
	goto p
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(c)
	F = t + 2
	goto e
l:
	V = f | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(V)
	x = c
	k = f
q:
	if !(k < 1) {
		*B(p.Add(a, base.MemoryEA(m, v(u(j+k)), 0, 1))) = b(x)
		x = i(u(x) >> 8)
		k = k + -1
		goto q
	}
	F = j + f + 1
	goto e
}
func Fn4353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, c, d, q, r, s, t, w, j, x, y, z, A, k, b i
	var B, l, C, g, n, D, E, F, G, e, H, J, f i
	_, _ = t, H
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	d = Fn3499(m, l0, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		f = h
		goto c
	}
	if l1 != 0 {
		goto d
	}
	f = 1
c:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	r = Fn3480(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = h
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	if l2 != 0 {
		goto e
	}
	t = Fn3457(m, d, c+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 1
b:
	H = Fn3484(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = e
	goto c
e:
	j = Fn3458(m, d, c+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn4415(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, u(l2))) = A
	e = 1
	goto b
f:
	k = Fn9478(m, l1)
	a = m.M
	b = Fn3730(m, k+12, 529793, 120)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	l = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = C
	g = 1
	n = k + g
	if n == 0 {
		goto h
	}
	base.MemoryCopy(m, l, l1, n)
h:
	D = Fn3455(m, d, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		e = g
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if F == 0 {
		e = g
		goto b
	}
g:
	Fn3734(m, b, 529793, 132)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn4449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, c, o, b, q, r, d, s, t, w, x, e, f, y, g i
	var z, h, j, A, B, C, D, k, E, F, G, H, J i
	_, _ = s, B
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 530216, 346, 41854)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 6, 218, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	b = Fn3731(m, 20, 530216, 350)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	r = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(r))
	if l1 != 0 {
		goto d
	}
	d = 0
	e = d
	f = d
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, u(l0)))
	if g != 0 {
		goto f
	}
	h = 0
g:
	j = m.T0[y].(func(*base.Module, i, i, i) i)(m, h, e, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = j
	if j == 0 {
		goto h
	}
	B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, u(b))) = l0
	return b
a:
	return 0
b:
	return 0
d:
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(i(1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	e = t
	f = x
	goto e
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	h = z
	goto g
h:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 530216, 371, 41854)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 524294, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[F].(func(*base.Module, i))(m, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn3734(m, b, 530216, 374)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn4450(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, n, e, f, b, o, q, r, s, t, c, g, j, k, w i
	var x, y, z, A, l, B i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if u(l1) <= u(h-d) {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+8))
	if n != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+20))
	if u(e-d) < u(l1) {
		goto c
	}
	f = h
e:
	if u(f) < u(i(u(e)>>1)) {
		goto f
	}
	b = e
g:
	if u(b-d) < u(l1) {
		f = b
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+12))
	if o == 0 {
		goto h
	}
	q = Fn3740(m, b, 526336, 214)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
i:
	if c != 0 {
		goto j
	}
	return 0
c:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 526336, 205, 40303)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 36, 786691, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
b:
	return 1
f:
	b = f << 1
	goto g
h:
	s = Fn3731(m, b, 526336, 216)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto i
	}
a:
	return 0
j:
	g = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, v(u(l0))+4))
	if j == 0 {
		goto k
	}
	base.MemoryCopy(m, c, g, j)
k:
	k = *I(p.Add(a, v(u(l0))+24))
	w = *I(p.Add(a, v(u(l0))+12))
	if w == 0 {
		goto l
	}
	Fn3742(m, g, k, 526336, 221)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, u(l0))) = c
	goto b
l:
	Fn3736(m, g, k, 526336, 223)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, d, e, t, h, w, j, f, g, k, l, n, x, y, z i
	var A, B, C, o, D, E, F, G, q, r, b, H, J i
	s = m.G0
	c = s - 80
	m.G0 = c
	d = -1
	e = Fn2607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		b = d
		goto b
	}
	h = Fn2821(m, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h < 1 {
		b = d
		goto b
	}
	j = 0
	f = j
	g = j
c:
	if f < l1 {
		goto d
	}
	b = 0
b:
	Fn3737(m, c, 64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2608(m, e)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 80
		return b
	}
a:
	return 0
d:
	k = 24
	l = 65280
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = g<<(uint(k)%32) | g&l<<(uint(n)%32) | (i(u(g)>>(uint(n)%32))&l | i(u(g)>>(uint(k)%32)))
	x = Fn2614(m, e, l4, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		goto b
	}
	z = Fn2615(m, e, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = d
		goto b
	}
	B = Fn2615(m, e, c+76, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		b = d
		goto b
	}
	o = f + h
	if l1 < o {
		goto e
	}
	D = Fn2617(m, e, l0+f, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = d
		goto b
	}
	r = o
f:
	f = r
	g = g + 1
	goto c
e:
	F = Fn2617(m, e, c, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = d
		goto b
	}
	q = l1 - f
	if q == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+f, c, q)
g:
	r = l1
	goto f
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, r, b, h, s, t, w, j, x, k, y, z, e, A, B, f i
	var C, D, l, E, n, o, F, G, H, J, g, q, c i
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == d {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 527936, 188, 368615)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 128, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if k != 0 {
		goto e
	}
	e = -1
f:
	if l1 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	c = 1
	goto b
a:
	return 0
e:
	y = Fn1358(m, k)
	a = m.M
	z = base.I32_div_s(y+7, i(8))
	e = z
	goto f
g:
	if u(e) <= u(l3) {
		goto h
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 527936, 198, 368615)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 106, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = f
	goto b
h:
	D = *I(p.Add(a, v(u(l0))+8))
	l = b + 12
	if l == 0 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = E
i:
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(b))+12))
	if l4 == 0 {
		goto j
	}
	F = Fn1707(m, l1, o, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
k:
	q = 1
	if q <= g {
		goto l
	}
	c = 0
	goto b
j:
	H = Fn1706(m, l1, o, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = H
	goto k
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	c = q
	goto b
}
func Fn7475(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, t, c, e, w, x, f, d, y, z, A, g, h, k, B, l i
	var n, C, o, D, q, E, F, r i
	var s j
	_ = z
	b = Fn3750(m, l0, 352, 528368, 637)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		r = 0
		goto d
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = s
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = c
	*J(p.Add(a, v(u(b))+336)) = s
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == c {
		f = c
		goto e
	}
	w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(80), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < w) == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	f = x
e:
	*I(p.Add(a, v(u(b))+8)) = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if d == 0 {
		g = c
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if y != 0 {
		goto g
	}
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), base.Ui32(i(1))))
g:
	A = *I(p.Add(a, v(u(l0))+336))
	g = A
f:
	*I(p.Add(a, v(u(b))+336)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if h == 0 {
		goto h
	}
	k = Fn2620(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+340)) = k
	if k == 0 {
		goto b
	}
h:
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 0 {
		goto i
	}
	n = Fn3747(m, l, 528368, 658)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = n
	if n == 0 {
		goto b
	}
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	if o == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	q = Fn3750(m, o, D, 528368, 661)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+344)) = q
	if q != 0 {
		goto c
	}
b:
	Fn7474(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
d:
	return r
c:
	return b
a:
	return 0
}
func Fn7944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, r, h, j, e, k, f, d, c, s, l, g, n, o, t, w i
	if u(2147483638-l1) < u(l2) {
		goto e
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	r = *I(p.Add(a, u(l0)))
	if 1073741810 < u(l1) {
		f = 2147483639
		goto f
	}
	h = l2 + l1
	j = l1 << 1
	if u(j) < u(h) {
		goto g
	}
	e = j
h:
	if u(e) < 11 {
		goto i
	}
	k = e | 7 + 1
j:
	f = k
f:
	if q < 0 {
		goto k
	}
	d = l0
l:
	c = Fn9012(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	base.MemoryCopy(m, c, d, l4)
b:
	if l6 == 0 {
		goto c
	}
	if l6 == 0 {
		goto c
	}
	base.MemoryCopy(m, c+l4, l7, l6)
c:
	l = l5 + l4
	g = l3 - l
	if l3 == l {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, c+l4+l6, d+l4+l5, g)
d:
	n = l1 + 1
	if n == 11 {
		goto m
	}
	Fn9018(m, d, n)
	a = m.M
m:
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(l0))+8)) = f | -2147483648
	o = l6 + l4 + g
	*I(p.Add(a, v(u(l0))+4)) = o
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))) = b(t)
	return
e:
	Fn9654(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = h
	goto h
i:
	k = 11
	goto j
k:
	d = r
	goto l
a:
	return
}
func Fn8028(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, e, l, n, o, q, f, r, g, s, b, t, w, x, h i
	var y, z, A, C, D, E, F, d, G, H, K, L i
	var N j
	_, _, _, _ = o, y, C, E
	k = m.G0
	c = k - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 1))))
	if l&1 != 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	n = *I(p.Add(a, v(u(e))+8))
	o = Fn8010(m, c+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	if n != 0 {
		d = f
		goto b
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if r < 1 {
		d = f
		goto b
	}
	g = Fn8029(m, c+8, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	b = Fn9036(m, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4))) = 0
	w = Fn8953(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-72)), 0, 4))) = w
	x = Fn8956(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4))) = 4173
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-32)), 0, 8))) = 4849336966747728640
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-76)), 0, 4))) = 3558
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4))) = 9686140
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706780
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h+-4, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, u(b))) = 9686128
	N = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = b
	Fn9046(m, b)
	a = m.M
	Fn8021(m, f, c+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	C = Fn8010(m, c+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8968(m, g)
	a = m.M
	F = *I(p.Add(a, u(l0)))
	d = F
b:
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if G != 0 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	m.T0[K].(func(*base.Module, i))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return l0
a:
	return 0
d:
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
e:
	goto a
}
func Fn8872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, k, l, c, n, o, q, d, e, D, E, r, s, F, G, H i
	var J, t, f, w, x, y, g, h, K, L, z, A, N, O, P i
	var Q j
	C = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = 0
	l = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, v(u(l1))+8))
	if u(c+1) <= u(n) {
		r = l
		s = c
		goto c
	}
	o = n << 1
	q = c + 993
	if u(q) < u(o) {
		goto d
	}
	d = q
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, l, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	r = e
	s = E
c:
	F = 60
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(F)
	G = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = G + 1
	Fn8741(m, l0+8, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	t = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	if u(f+1) <= u(w) {
		z = t
		A = f
		goto g
	}
	x = w << 1
	y = f + 993
	if u(y) < u(x) {
		goto h
	}
	g = y
i:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, t, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l1))+4))
	z = h
	A = L
g:
	N = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(z+A)), 0, 1))) = b(N)
	*I(p.Add(a, v(u(l1))+20)) = k
	O = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = O + 1
	return
b:
	Fn9185(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = o
	goto e
a:
	return
f:
	J = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = k
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
h:
	g = x
	goto i
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, d, e, f, g, h, j, t, w, k, x, y, l, n, z i
	var o, A, B, C, q, D, r, E, F, G, c i
	s = m.G0
	b = s - 32
	m.G0 = b
	if l2 != 0 {
		g = l2
		goto d
	}
	d = l1 & -24577
	if d == 2 {
		goto e
	}
	e = 0
f:
	if d == 1 {
		goto g
	}
	f = e
h:
	g = f
d:
	h = 255
	j = Fn9172(m, l0&h, l1&h, g&65535, b+28)
	a = m.M
	if j == 0 {
		goto i
	}
	t = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = j
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	e = 17
	goto f
g:
	f = 6
	goto h
i:
	if l1&16384 == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	k = Fn9120(m, w, b)
	a = m.M
	if k != 0 {
		n = k
		goto j
	}
	x = *I(p.Add(a, v(u(b))+28))
	y = i(*H(p.Add(a, v(u(b))+2)))
	l = Fn9121(m, x, y|4)
	a = m.M
	if l == 0 {
		goto b
	}
	n = l
j:
	z = *I(p.Add(a, v(u(b))+28))
	o = Fn9118(m, z)
	a = m.M
	if o != 0 {
		goto k
	}
l:
	B = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = n
	c = -1
	goto a
b:
	if l1&8192 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	q = Fn9163(m, C, 1)
	a = m.M
	if q == 0 {
		goto c
	}
	D = *I(p.Add(a, v(u(b))+28))
	r = Fn9118(m, D)
	a = m.M
	if r != 0 {
		goto m
	}
n:
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = q
	c = -1
	goto a
k:
	A = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(A+28)), 0, 4))) = o
	goto l
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	c = G
	goto a
m:
	E = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4))) = r
	goto n
}
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) float64 {
	a := m.M
	var n, o, q, r, s, t, w, x, y, e, z, A, C, D, E, F i
	var G, H, g, K, L, N, c, O, P, Q, R, S i
	var T, h, U, k, V, b, l d
	var W, X, Y j
	var Z f
	_, _ = w, F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 97, 1))))
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	T = Fn9879(m, l0, q, 0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = T
b:
	if base.F64_ne(b, d(-1)) != 0 {
		l = b
		goto e
	}
	Z = Fn13329(m, l2, l3, f(0.1))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = base.F64_promote_f32(Z)
e:
	return l
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 668, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	W = m.T0[A].(func(*base.Module, i) j)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 668, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l1))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 188, 4)))
	X = m.T0[L].(func(*base.Module, i) j)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if X == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if Y != 0 {
		goto f
	}
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	h = Fn9879(m, l0, O, 0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_ne(h, d(-1)) != 0 {
		b = h
		goto b
	}
	Q = *I(p.Add(a, v(u(l2))+156))
	U = Fn9880(m, Q)
	a = m.M
	b = U
	goto b
a:
	return d(0)
f:
	k = Fn9880(m, c)
	a = m.M
	if base.F64_ne(k, d(-1)) != 0 {
		b = k
		goto b
	}
	V = Fn9879(m, l0, c, 0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = V
	goto b
}
func Fn9918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, s, t, w, d, x, y, z, e, A, f, g, C i
	var D, E, h, F, G, H, K, L, N, O, j, P, k, Q, R, l i
	var n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 152, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G1
	d = w + 384
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z != 3 {
		goto c
	}
	e = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = f
	*B(p.Add(a, v(u(l1))+12)) = b(f)
	*J(p.Add(a, u(l1))) = 1
	return l1
a:
	return 0
b:
	return 0
c:
	g = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	if D == 0 {
		E = 0
		*B(p.Add(a, v(u(l0))+106)) = b(E)
		return s
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 152, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8964, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	if O != 3 {
		goto d
	}
	j = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = k
	*B(p.Add(a, v(u(l1))+12)) = b(k)
	*J(p.Add(a, u(l1))) = 1
	return l1
d:
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		goto e
	}
	n = H
f:
	return n
e:
	n = 0
	goto f
}
func Fn9939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, f, c, y, g, z, A, C, D, h, E, F, G, H i
	var k, l, K, L, N, n, O, P, e, o, q, Q, R, S, T, U i
	var r, V, W, s, d i
	var X j
	t = Fn9841(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = 1
		goto b
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(x)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	*B(p.Add(a, v(u(l0))+98)) = b(y)
	g = 52
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = z
	X = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(l0))+44)) = X
	A = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = A
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(D)
	h = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 84, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = G
	k = 0
	l = i(*B(p.Add(a, v(u(l0))+98)))
	if 19 < u(l) {
		d = k
		goto b
	}
	if i(1)<<(uint(l)%32)&949376 == 0 {
		d = k
		goto b
	}
	K = 31
	*B(p.Add(a, v(u(l0))+104)) = b(K)
	L = *I(p.Add(a, v(u(l0))+44))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 88, 4)))
	n = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 80, 4)))
	e = N * P
	*I(p.Add(a, v(u(l0))+80)) = e
	if u(e) < 16777216 {
		goto c
	}
	o = -5
d:
	if u(e) < 65536 {
		goto e
	}
	q = o
f:
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	Q = *I(p.Add(a, v(u(l0))+128))
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 664, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 1
	V = Fn13022(m, l0+224, T, n, Q, 7, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		d = 1
		goto b
	}
	s = 0
	*I(p.Add(a, v(u(l0))+292)) = s
	d = s
b:
	return d
a:
	return 0
c:
	o = -6
	goto d
e:
	q = 15
	goto f
}
func Fn10625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, d, y, z, A, B, e, f, c, j, g, C, l, D i
	var n, o, E, F, G, H, q, J, K, L, N, r, s, t, O, P i
	var h i
	_ = O
	w = m.G0
	b = w - 544
	m.G0 = b
	if l2 == l4 {
		goto e
	}
	if l5 != 33 {
		goto f
	}
e:
	x = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = Fn25226(m, b+28, 512, l2, l3, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4))) = y
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	e = 1366
	f = 0
	c = -40
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[6]))), 0, 4)))
	if e < g {
		goto b
	}
	if j+g <= e {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	l = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+(e-g)<<(uint(l)%32)+f<<(uint(l)%32))), 0, 4)))
	o = D
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 644, 4)))
	*I(p.Add(a, v(u(b))+12)) = G
	*I(p.Add(a, v(u(b))+8)) = E
	*I(p.Add(a, u(b))) = 233789
	*I(p.Add(a, v(u(b))+4)) = b + 28
	Fn25222(m, d, 1, 1366, o, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 7
c:
	m.G0 = b + 544
	return h
f:
	q = l2 + l3
	if l1 == 15060140 {
		r = l4
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 104, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, l1, l4, q, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = l4 + L
i:
	if u(q) <= u(r) {
		h = 0
		goto c
	}
	s = 1
	t = 0
	O = Fn10626(m, l0, s, 1265, s, t, t)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		h = 4
		goto c
	}
a:
	return 0
d:
	o = 433701
	goto h
b:
	n = c + 4
	if n != 0 {
		f = j + f
		c = n
		goto g
	}
	goto d
	goto d
}
func Fn10696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, e, a8, a9, Q, ba, ai, y, f, aj, ak, bb, al, am, R, bc i
	var an, bd, z, T, be, r, bf, bg, c, bh, s, ao, ap, aq, h, ar i
	var A, U, as, C, V, bi, W, j, bj, bk, at, X, t, Y, l, d i
	var D, E, n, au, o, av, bl, aw, ax, bm, ay, az, aA, bn, bo, aB i
	var aC, F, aD, aE, aF, q, aG, bp, aH, bq, aI, Z, G, aJ, w, aa i
	var aK, K, aL, aM, aN, aO, br, ab, ac, ad, L, aP, ae, af, aQ, N i
	var aR, aS, aT, aU, aV, ag, aW, g, bs, bt, aX, aY, aZ, bu, bv, a0 i
	var a1, O, a2, a3, a4, x, bw, a5, bx, by, a6, bz, bA, bB, ah, P i
	_ = bB
	a7 = m.G0
	e = a7 - 304
	m.G0 = e
	if l3 != 0 {
		goto k
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 108, 4)))
	Q = m.T0[a9].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto l
	}
	if Q != 0 {
		ah = Q
		goto e
	}
	P = Q
d:
	m.G0 = e + 304
	return l2 + P
e:
	base.MemoryCopy(m, l1, l2, ah)
	P = ah
	goto d
k:
	ai = 255
	y = i(u(l3)>>8) & ai
	f = l3 & ai
	aj = y - f
	ak = 9
	bb = base.I32_div_s(aj, ak)
	al = base.I32_extend16_s(bb)
	am = -9
	R = 2
	bc = *I(p.Add(a, base.MemoryEA(m, v(u((al*am+aj)<<(uint(R)%32)+i(k[7]))), 0, 4)))
	an = base.I32_div_u_s(f, ak)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u((an*am+f)<<(uint(R)%32)+i(k[7]))), 0, 4)))
	z = bc + (al+an)<<(uint(R)%32) + bd
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	be = base.B2i32(u(z) < u(T))
	if u(z) < u(T) {
		goto m
	}
	r = T
n:
	if base.B2i32(z != 0)&be != 0 {
		goto f
	}
	bf = *I(p.Add(a, v(u(l0))+148))
	if u(y) < u(bf) {
		goto f
	}
	bg = i(*B(p.Add(a, v(u(l0))+145)))
	if u(bg) <= u(f) {
		goto o
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = e + 32
	c = e + 12
	bh = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	ap = y - f
	aq = 9
	h = base.I32_div_s(ap, aq)
	ar = -9
	A = h*ar + ap
	U = 2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(U)%32)+i(k[7]))), 0, 4)))
	C = base.I32_div_s(f, aq)
	V = C*ar + f
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(V<<(uint(U)%32)+i(k[7]))), 0, 4)))
	W = as + (h+C)<<(uint(U)%32) + bi
	j = bh - (W+15)&-16
	if W == 0 {
		goto p
	}
	base.MemoryCopy(m, j, l2, W)
p:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	bk = bj ^ 128
	*B(p.Add(a, u(j))) = b(bk)
	at = 0
	X = h + base.B2i32(at < A)
	t = *I(p.Add(a, v(u(c))+8))
	if C+base.B2i32(at < V)+X <= t {
		l = A
		d = j
		D = h
		E = C
		n = V
		goto g
	}
	if t < X {
		goto q
	}
	l = A
	d = j
	D = h
	E = t - X
	n = 0
g:
	au = -1
	o = ao>>7 ^ au
	av = 9
	*I(p.Add(a, v(u(c))+4)) = E*av + n
	*I(p.Add(a, u(c))) = D*av + l
	bl = i(u((ao^au)&128) >> 7)
	*B(p.Add(a, v(u(c))+12)) = b(bl)
	if l == 0 {
		aI = d
		goto h
	}
	aw = l << 2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+i(k[7]))), 0, 4)))
	switch ax + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		q = 0
	}
b:
	aG = q ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aG
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aw+i(k[8]))), 0, 4)))
	if u(bp) <= u(aG) {
		goto i
	}
	aH = d + ax
	if q == o {
		goto v
	}
	Z = s + 4
	G = aH
w:
	aJ = D << 2
	if aJ == 0 {
		ad = Z
		L = G
		goto x
	}
	w = Z
	aa = G
y:
	aK = 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aL = 24
	aM = 65280
	aN = K<<(uint(aL)%32) | K&aM<<(uint(aK)%32) | (i(u(K)>>(uint(aK)%32))&aM | i(u(K)>>(uint(aL)%32)))
	aO = aN ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = aO
	if 999999999 < u(aO) {
		goto a
	}
	if u(s) < u(w) {
		goto z
	}
	if aN == o {
		goto A
	}
z:
	ab = w + 4
B:
	ac = aa + 4
	if u(ac) < u(G+aJ) {
		w = ab
		aa = ac
		goto y
	}
	ad = ab
	L = ac
x:
	aP = E << 2
	if aP == 0 {
		aW = ad
		g = L
		goto C
	}
	ae = ad
	af = L
D:
	aQ = 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	aR = 24
	aS = 65280
	aT = N<<(uint(aR)%32) | N&aS<<(uint(aQ)%32) | (i(u(N)>>(uint(aQ)%32))&aS | i(u(N)>>(uint(aR)%32))) ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = aT
	if 999999999 < u(aT) {
		goto a
	}
	aU = 4
	aV = ae + aU
	ag = af + aU
	if u(ag) < u(L+aP) {
		ae = aV
		af = ag
		goto D
	}
	aW = aV
	g = ag
C:
	if n == 0 {
		goto E
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2+i(k[7]))), 0, 4)))
	switch bs + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		x = 0
	}
c:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u((9-n)<<2+i(k[9]))), 0, 4)))
	a5 = (x ^ o) * bw
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = a5
	if 999999999 < u(a5) {
		goto i
	}
E:
	bx = *I(p.Add(a, u(c)))
	if bx == 0 {
		goto J
	}
K:
	bz = *I(p.Add(a, v(u(l0))+148))
	bA = i(*B(p.Add(a, v(u(l0))+145)))
	bB = Fn52032(m, e+12, l1, bz, bA)
	a = m.M
	P = r
	goto d
l:
	return 0
m:
	r = z
	goto n
o:
	if r == 0 {
		P = r
		goto d
	}
	ah = r
	goto e
q:
	Y = 0
	l = Y
	d = j + as + (h-t)<<2
	D = t
	E = Y
	n = Y
	goto g
j:
	goto K
a:
	a6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = a6
	*B(p.Add(a, v(u(c))+12)) = b(a6)
	*J(p.Add(a, u(c))) = 1
	goto j
i:
	goto a
h:
	Z = s
	G = aI
	goto w
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aD = 24
	aE = 65280
	aF = 8
	q = F<<(uint(aD)%32) | F&aE<<(uint(aF)%32) | (i(u(F)>>(uint(aF)%32))&aE | i(u(F)>>(uint(aD)%32)))
	goto b
t:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bo = i(*B(p.Add(a, v(u(d))+1)))
	aB = aA&255<<16 | bn | bo<<8
	if aA < 0 {
		goto L
	}
	aC = aB
M:
	q = aC
	goto b
s:
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	az = 8
	q = base.I32_extend16_s(ay<<(uint(az)%32) | i(u(ay)>>(uint(az)%32)))
	goto b
r:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = bm
	goto b
L:
	aC = aB | -16777216
	goto M
v:
	bq = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = bq - l
	aI = aH
	goto h
A:
	br = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = br + -9
	ab = w
	goto B
I:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a2 = 24
	a3 = 65280
	a4 = 8
	x = O<<(uint(a2)%32) | O&a3<<(uint(a4)%32) | (i(u(O)>>(uint(a4)%32))&a3 | i(u(O)>>(uint(a2)%32)))
	goto c
H:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	bv = i(*B(p.Add(a, v(u(g))+1)))
	a0 = aZ&255<<16 | bu | bv<<8
	if aZ < 0 {
		goto N
	}
	a1 = a0
O:
	x = a1
	goto c
G:
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	aY = 8
	x = base.I32_extend16_s(aX<<(uint(aY)%32) | i(u(aX)>>(uint(aY)%32)))
	goto c
F:
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	x = bt
	goto c
N:
	a1 = a0 | -16777216
	goto O
J:
	by = *I(p.Add(a, v(u(c))+4))
	if by != 0 {
		goto j
	}
	goto a
	goto a
}
func Fn10769(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var n, b, o, q, r, H, h, s, j, t, w, c, e, x, f d
	var y, J, K, L, z, k, A, l, C, E, F, g, G i
	n = d(0)
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_ne(b, b) != 0 {
		g = 1
		f = n
		goto a
	}
	y = 2
	if base.F64_lt(b, d(0)) == 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if J&1 != 0 {
		g = y
		f = n
		goto a
	}
c:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	if K != 0 {
		c = l2
		e = b
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+96))
	z = i(*B(p.Add(a, v(u(l0))+145)))
	k = L - z
	if u(k) < 309 {
		C = k
		r = d(1)
		goto d
	}
	A = k
	o = d(1)
e:
	q = base.F64_mul(o, d(1e+308))
	l = A + -308
	if 308 < u(l) {
		A = l
		o = q
		goto e
	}
	C = l
	r = q
d:
	E = 3
	H = *D(p.Add(a, base.MemoryEA(m, v(u(C<<(uint(E)%32))), 9722720, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(z<<(uint(E)%32))), 9722720, 8)))
	s = base.F64_add(base.F64_mul(r, H), base.F64_div(d(-1), h))
	if base.F64_lt(l2, s) != 0 {
		goto f
	}
	j = s
g:
	if base.F64_eq(base.F64_abs(b), math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		c = j
		e = b
		goto b
	}
	t = base.F64_floor(b)
	w = base.F64_add(t, base.F64_div(base.F64_nearest(base.F64_mul(base.F64_sub(b, t), h)), h))
	*D(p.Add(a, u(l1))) = w
	c = j
	e = w
b:
	x = base.F64_neg(c)
	if base.F64_lt(e, x) != 0 {
		g = y
		f = x
		goto a
	}
	F = 0
	if base.F64_gt(e, c) == F {
		G = F
		goto h
	}
	g = 1
	f = c
a:
	*D(p.Add(a, u(l1))) = f
	G = g
h:
	return G
f:
	j = l2
	goto g
}
func Fn10935(m *base.Module, l0 int32) float64 {
	a := m.M
	var n, b, o, q, c, r, f, h, s, t, e, w, x, y, z, g i
	var j, k, l, A, C, D, E, F, G, J, K, L i
	var N d
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 308, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if h != 1 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	e = s
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 92, 4)))
	N = m.T0[x].(func(*base.Module, i, i, i, i, i) d)(m, c, f+h, e, b+8, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if z != 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(b))+8))
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+156))
	if e == g-j+k {
		goto b
	}
	l = j + k + e
	A = *I(p.Add(a, v(u(c))+108))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 104, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, c, g, l, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g+D == l {
		goto b
	}
e:
	F = *I(p.Add(a, v(u(l0))+156))
	G = *I(p.Add(a, v(u(l0))+4))
	J = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	Fn10936(m, K, G+F, e, c, 936065)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return N
a:
	return d(0)
c:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	e = t
	goto d
}
func Fn10938(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, b, o, q, c, r, e, g, s, t, d, w, x, y, z, f i
	var h, k, l, A, C, D, E, F, G, J, K, L i
	var N j
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 308, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if g != 1 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	d = s
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	N = m.T0[x].(func(*base.Module, i, i, i, i, i, i) j)(m, c, e+g, d, 10, b+8, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if z != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+8))
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+156))
	if d == f-h+k {
		goto b
	}
	l = h + k + d
	A = *I(p.Add(a, v(u(c))+108))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 104, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, c, f, l, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f+D == l {
		goto b
	}
e:
	F = *I(p.Add(a, v(u(l0))+156))
	G = *I(p.Add(a, v(u(l0))+4))
	J = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	Fn10936(m, K, G+F, d, c, 830398)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return N
a:
	return 0
c:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	d = t
	goto d
}
func Fn10971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, n, o, q, r, s, h, t, e, w, x, y, z, A i
	var d, C, D, E, F, G, j, J, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4)))
	if g != 0 {
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if s != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(l2))+12)) = h
	*B(p.Add(a, v(u(l2))+16)) = b(h)
	t = *I(p.Add(a, u(l2)))
	Fn9058(m, t)
	a = m.M
d:
	e = 0
	*B(p.Add(a, v(u(l2))+16)) = b(e)
	*I(p.Add(a, v(u(l2))+12)) = e
	*I(p.Add(a, v(u(l2))+4)) = e
	*I(p.Add(a, u(l2))) = 9767320
	l = q
e:
	*I(p.Add(a, v(u(l2))+8)) = l
	return l2
c:
	switch f + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		d = 0
	}
a:
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 308, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if G != 1 {
		goto j
	}
	j = 0
	*I(p.Add(a, v(u(l2))+12)) = j
	*B(p.Add(a, v(u(l2))+16)) = b(j)
	J = *I(p.Add(a, u(l2)))
	Fn9058(m, J)
	a = m.M
j:
	k = 0
	*B(p.Add(a, v(u(l2))+16)) = b(k)
	*I(p.Add(a, v(u(l2))+12)) = k
	*I(p.Add(a, v(u(l2))+4)) = d
	*I(p.Add(a, u(l2))) = g
	l = E
	goto e
b:
	return 0
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = A
	goto a
h:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	d = y | z<<16
	goto a
g:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	d = x
	goto a
f:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	d = w
	goto a
}
func Fn11547(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var P, c, Q, w, R, S, x, T, f, g, y, z, U, r, A, V i
	var W, C, X, D, h, E, F, Y, Z, s, t, G, aa, l, q, ab i
	var H, ac, J, d, n, ad, ae, K, L, N, O, af, ag i
	var o, e j
	P = m.G0
	c = P - 48
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 232, 4)))
	x = m.T0[S].(func(*base.Module, i, i, i) i)(m, w, c+8, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x != 0 {
		e = j(-9223372036854775807 - 1)
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if g|f != 0 {
		goto g
	}
	D = 0
h:
	h = c + 8
	E = 0
	if base.B2i32(g|f|y != E) == E {
		goto i
	}
	F = 32
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if Y == 0 {
		d = F
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if Z == 0 {
		d = F
		goto a
	}
	s = 0
	t = *I(p.Add(a, v(u(h))+4))
	if t == 0 {
		n = s
		goto e
	}
	G = *I(p.Add(a, v(u(h))+8))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[10]))), 0, 1))))
	if u(G) <= u(aa) {
		n = s
		goto e
	}
	l = 2
	if t != l {
		d = l
		goto a
	}
	q = *I(p.Add(a, u(h)))
	if q&3 != 0 {
		d = l
		goto a
	}
	ab = base.I32_rem_u_s(q, i(100))
	if ab != 0 {
		J = 1
		goto j
	}
	H = 0
	ac = base.I32_rem_u_s(q, i(400))
	J = base.B2i32(q != H) & base.B2i32(ac == H)
j:
	if G != 29 {
		d = l
		goto a
	}
	if J == 0 {
		d = l
		goto a
	}
	n = s
e:
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	o = base.I64_extend_i32_s(D)
	ad = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 98, 1))))
	if n == 0 {
		goto k
	}
	if K&255 != 10 {
		goto b
	}
	e = o
c:
	m.G0 = c + 48
	return e
f:
	return 0
g:
	z = f*365 + g*31 + y + -31
	if 2 < u(g) {
		goto l
	}
	r = f + -1
	A = z
m:
	V = base.I32_div_s(r, i(4))
	W = base.I32_div_s(r, i(100))
	C = 3
	X = base.I32_div_s(W*C+C, i(-4))
	D = V + A + X
	goto h
l:
	U = base.I32_div_s(g<<2+23, i(-10))
	r = f
	A = z + U
	goto m
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
	n = 1
	goto e
i:
	d = 8
	goto a
b:
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(ag)
	e = o
	goto c
k:
	if K&255 == 10 {
		e = o
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	N = *I(p.Add(a, v(u(c))+24))
	O = *I(p.Add(a, v(u(c))+20))
	if l1 != 0 {
		goto d
	}
	if O != 0 {
		goto d
	}
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if af == 0 {
		e = o
		goto c
	}
d:
	if l1 == 0 {
		goto b
	}
	if O != 23 {
		goto b
	}
	if N != 59 {
		goto b
	}
	if L == 59 {
		e = o
		goto c
	}
	goto b
	goto b
}
func Fn12958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, q, h, j, e, k, f, d, c, r, l, g, n, s, t i
	if u(2147483638-l1) < u(l2) {
		goto e
	}
	o = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 11, 12))))
	q = *I(p.Add(a, u(l0)))
	if 1073741810 < u(l1) {
		f = 2147483639
		goto f
	}
	h = l2 + l1
	j = l1 << 1
	if u(j) < u(h) {
		goto g
	}
	e = j
h:
	if u(e) < 11 {
		goto i
	}
	k = e | 7 + 1
j:
	f = k
f:
	if o < 0 {
		goto k
	}
	d = l0
l:
	c = Fn11139(m, l0, f, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	base.MemoryCopy(m, c, d, l4)
b:
	if l6 == 0 {
		goto c
	}
	if l6 == 0 {
		goto c
	}
	base.MemoryCopy(m, c+l4, l7, l6)
c:
	l = l5 + l4
	g = l3 - l
	if l3 == l {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, c+l4+l6, d+l4+l5, g)
d:
	if l1 == 10 {
		goto m
	}
	Fn9058(m, d)
	a = m.M
m:
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(l0))+8)) = f | -2147483648
	n = l6 + l4 + g
	*I(p.Add(a, v(u(l0))+4)) = n
	s = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c+n), 0, 1))) = b(s)
	return
e:
	Fn11140(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = h
	goto h
i:
	k = 11
	goto j
k:
	d = q
	goto l
a:
	return
}
func Fn13117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, r, f, s, c, g, h, t, w, x, j, y, z, A, d, k i
	var l, n, e, o, B, C, D, q, E i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = s
	if u(l3) < 2 {
		e = f
		goto b
	}
	c = l2 + l5<<2
	g = 1
	h = 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = Fn13115(m, l0, t+44, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = h
		goto c
	}
	j = 1
	y = *I(p.Add(a, v(u(l0))+4))
	if y != j {
		goto g
	}
	z = *I(p.Add(a, u(l0)))
	if z == 15060140 {
		d = j
		goto c
	}
g:
	Fn13118(m, l2, l3, l1, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 1
d:
	Fn13118(m, l2, l3, l1, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return q
b:
	if l4&4 == 0 {
		goto h
	}
	o = 1
	if e == o {
		q = o
		goto d
	}
h:
	if l4&8 == 0 {
		goto e
	}
	if e != 5 {
		goto e
	}
	*J(p.Add(a, v(u(l0))+4)) = 4294967300
	B = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+384)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1752, 4)))
	*I(p.Add(a, u(l0))) = D
e:
	return 0
i:
	l = 1
	n = *I(p.Add(a, v(u(l0))+4))
	if d&base.B2i32(n != 0) == l {
		q = l
		goto d
	}
	e = n
	goto b
c:
	k = g + 1
	if l3 != k {
		c = c + 4
		g = k
		h = d
		goto f
	}
	goto i
a:
	return 0
}
func Fn13199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, c, n, o, q, r, s, f, g, t, w, x, y, z i
	var A, C, E, F, G, H, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, e i
	var Y j
	var Z d
	_ = P
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if h != 1 {
		goto d
	}
	k = Fn13798(m, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto e
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	q = n & (o ^ -1)
	*B(p.Add(a, u(c))) = b(q)
c:
	f = 7
	g = *I(p.Add(a, v(u(l0))+240))
	switch g + -5 {
	case 0:
		goto f
	case 1, 2, 4, 8, 9:
		e = f
		goto b
	case 3:
		goto g
	case 5, 6, 7:
		goto h
	case 10:
		goto i
	default:
	}
	if g != 246 {
		e = f
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, l1, l0+136)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return K
	}
a:
	return 0
e:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if r != 1 {
		goto c
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(s)
	goto c
b:
	return e
i:
	R = *I(p.Add(a, v(u(l0))+24))
	S = *I(p.Add(a, v(u(l0))+28))
	T = *I(p.Add(a, v(u(l0))+32))
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i, i) i)(m, l1, R, S, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = W
	goto b
h:
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 44, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i) i)(m, l1, l0+192, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
f:
	Z = *D(p.Add(a, v(u(l0))+192))
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	E = m.T0[C].(func(*base.Module, i, d) i)(m, l1, Z)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
g:
	Y = *J(p.Add(a, v(u(l0))+192))
	t = i(*B(p.Add(a, v(u(l0))+244)))
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, l1, Y, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
}
func Fn13205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, c, e, o, q, r, s, t, f, w, x, g, y, z, h i
	var A, C, k, D i
	var l, E j
	d = 0
	n = m.G0
	c = n - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(d)
	*I(p.Add(a, v(u(c))+40)) = d
	e = 15060140
	*I(p.Add(a, v(u(c))+36)) = e
	l = 0
	*J(p.Add(a, v(u(c))+28)) = l
	*B(p.Add(a, v(u(c))+24)) = b(d)
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = e
	*J(p.Add(a, v(u(c))+8)) = l
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 1))))
	q = Fn17332(m, l0, 261967, c+28, c+8, l1, 0, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		s = i(m.ExcTag)
		E = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
		if t != 1 {
		} else {
			f = 0
			*I(p.Add(a, v(u(c))+20)) = f
			*B(p.Add(a, v(u(c))+24)) = b(f)
			w = *I(p.Add(a, v(u(c))+8))
			Fn9058(m, w)
			a = m.M
		}
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
		if x != 1 {
		} else {
			g = 0
			*I(p.Add(a, v(u(c))+40)) = g
			*B(p.Add(a, v(u(c))+44)) = b(g)
			y = *I(p.Add(a, v(u(c))+28))
			Fn9058(m, y)
			a = m.M
		}
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(E)
			m.ExcPending = 1
		}
		return 0
	}
	z = i(*B(p.Add(a, v(u(c))+24)))
	if z != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(c))+20)) = h
		*B(p.Add(a, v(u(c))+24)) = b(h)
		A = *I(p.Add(a, v(u(c))+8))
		Fn9058(m, A)
		a = m.M
	}
	C = i(*B(p.Add(a, v(u(c))+44)))
	if C != 1 {
	} else {
		k = 0
		*I(p.Add(a, v(u(c))+40)) = k
		*B(p.Add(a, v(u(c))+44)) = b(k)
		D = *I(p.Add(a, v(u(c))+28))
		Fn9058(m, D)
		a = m.M
	}
	m.G0 = c + 48
	return q
}
func Fn13293(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, e, w, g, x, f, y, k, z, l, A, C, D, E i
	var n, F, G, K, L, N, O, P, Q, o, R, q, S, T, U, V i
	var d, r, W j
	s = m.G0
	c = Fn9798(m, 120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	w = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(c))+44)) = g
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	x = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(x)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	f = 1
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = d
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		goto c
	}
	k = 3
d:
	*I(p.Add(a, v(u(c))+52)) = k
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = r
	z = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = A
	*I(p.Add(a, v(u(l))+8)) = c
	*I(p.Add(a, u(c))) = 9923272
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	Fn13290(m, c, 9359917, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	G = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	P = Fn52155(m, L, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+28))
	R = i(*B(p.Add(a, v(u(c))+40)))
	if R != 1 {
		goto f
	}
	q = 0
	*I(p.Add(a, v(u(c))+36)) = q
	*B(p.Add(a, v(u(c))+40)) = b(q)
	S = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, S)
	a = m.M
f:
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+24)) = P
	T = 0
	*B(p.Add(a, v(u(c))+40)) = b(T)
	*I(p.Add(a, v(u(c))+28)) = o
	*I(p.Add(a, v(u(c))+32)) = 15060140
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(c))+88)) = U
	V = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(c))+80)) = V
b:
	return c
a:
	return 0
c:
	k = f
	goto d
e:
	D = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if E != 1 {
		goto g
	}
	n = 0
	*I(p.Add(a, v(u(c))+36)) = n
	*B(p.Add(a, v(u(c))+40)) = b(n)
	F = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, F)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
g:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn13301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, f, D, E, d, F, g, h, G, H, c, r, s, t, j, k i
	var l, e, n, w, o, K, x, y, z, A, C, L i
	q = l2 + 7
	f = i(u(q) >> 3)
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = (f + 8) & 1073741816
	if u(F-g) < u(h) {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	c = g
b:
	if c != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	return
a:
	G = Fn52150(m, d, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = G
		goto b
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = c
	if u(q) < 8 {
		goto d
	}
	r = 0
	s = c + f
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(r)
	t = s + -1
	if l2 < 1 {
		A = r
		C = t
		goto e
	}
	j = 1
	k = 0
	l = l1 + l2 + -1
	e = t
f:
	if j == 256 {
		goto g
	}
	n = j
	w = k
	o = e
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if K == 49 {
		goto i
	}
	x = 0
j:
	y = x | w
	z = l + -1
	if u(l1) <= u(z) {
		j = n << 1
		k = y
		l = z
		e = o
		goto f
	}
	A = y
	C = o
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(A)
	return
d:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(L)
	return
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(k)
	n = 1
	w = 0
	o = e + -1
	goto h
i:
	x = n
	goto j
}
func Fn14595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, l, n, y, e, z, o, c, A, d, f, g, h, j i
	var B, q, r, C, D, E, F, G, H, J, s, k, t i
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	if u(l1) <= u((x-l)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	n = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n
	y = *I(p.Add(a, v(u(l0))+4))
	e = Fn14601(m, n, l1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = e
	o = e + (y - l)
	*I(p.Add(a, v(u(b))+20)) = o
	*I(p.Add(a, v(u(b))+24)) = e + l1<<2
	*I(p.Add(a, v(u(b))+16)) = o
	c = b + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, v(u(l0))+4))
	g = A + (d - f)
	if d == f {
		goto d
	}
	h = d
	j = g
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = B
	q = 4
	r = h + q
	if r != f {
		h = r
		j = j + q
		goto e
	}
d:
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, v(u(l0))+4)) = d
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(c))+4)) = C
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = E
	*I(p.Add(a, v(u(c))+8)) = D
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(c))+12)) = F
	H = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = H
	s = *I(p.Add(a, v(u(b))+16))
	k = *I(p.Add(a, v(u(b))+20))
	if s == k {
		goto f
	}
	*I(p.Add(a, v(u(b))+20)) = k + (s-k+3)&-4
f:
	t = *I(p.Add(a, v(u(b))+12))
	if t == 0 {
		goto a
	}
	Fn9058(m, t)
	a = m.M
a:
	m.G0 = b + 32
	return
c:
	Fn14603(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn14690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, Q, d, R, z, A, g, C, S, D, h, T, U, W, E, X i
	var e, Y, F, l, Z, aa, ab, c, ac, G, ad, n, r, s, H, K i
	var ae, af, ag, ah, f, L, ai, N, aj, ak, O, al, t i
	var w, am, an, o, x, ao, ap, q, aq, P, ar j
	_, _ = af, ar
	y = 0
	Q = m.G0
	d = Q - 528
	m.G0 = d
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	if l1 != 0 {
		goto h
	}
	z = y
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(R+z+16)), 0, 4)))
	if A == 0 {
		t = y
		goto c
	}
	g = A
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if S&1 != 0 {
		goto k
	}
	D = *I(p.Add(a, v(u(l0))+v(k[11])))
	h = D + 40
	w = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if T != 20 {
		o = w
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if U != 0 {
		o = w
		goto a
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8)))
	if am != 7235411361152596301 {
		o = w
		goto a
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	o = an
a:
	if o != 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 204, 4)))
	if W == 0 {
		goto d
	}
k:
	E = *I(p.Add(a, v(u(g))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	e = m.T0[X].(func(*base.Module, i, i, i) i)(m, E, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	if e != 0 {
		goto l
	}
	O = 0
m:
	aq = *J(p.Add(a, v(u(l0))+2144))
	P = 1
	*J(p.Add(a, v(u(l0))+2144)) = aq + P
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	ar = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, al&63*1680, i(17712792), 8))), base.Ui64(P)))
	if e != 0 {
		t = O
		goto c
	}
d:
	if C != 0 {
		g = C
		goto j
	}
	t = 0
c:
	m.G0 = d + 528
	return t
h:
	z = 16
	goto i
l:
	F = *I(p.Add(a, v(u(l0))+v(k[11])))
	l = F + 40
	x = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if Z != 20 {
		q = x
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if aa != 0 {
		q = x
		goto b
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8)))
	if ao != 7235411361152596301 {
		q = x
		goto b
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	q = ap
b:
	if q != 0 {
		goto n
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 204, 4)))
	if ab != 0 {
		goto o
	}
n:
	c = d + 16
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ac)
	G = e + -120
	if 89 < u(G) {
		goto p
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G<<2)), 11141184, 4)))
	n = c
	r = ad
	s = 511
q:
	if s == 0 {
		goto r
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(H)
	K = 1
	if H != 0 {
		n = n + K
		r = r + K
		s = s + -1
		goto q
	}
f:
	ag = i(*B(p.Add(a, u(c))))
	if ag == 0 {
		goto s
	}
	ah = Fn9471(m, c, 276951)
	a = m.M
	if ah != 0 {
		goto g
	}
s:
	f = 0
t:
	L = c + f
	if 511 == f {
		goto u
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ai)
	N = f + 1
	if N != 14 {
		f = N
		goto t
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	*I(p.Add(a, u(d))) = e
	Fn52178(m, 1180, 0, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
o:
	O = 1
	goto m
e:
	return 0
p:
	af = Fn9475(m, e, c, 512)
	a = m.M
	goto f
r:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ae)
	goto f
u:
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aj)
	goto g
}
func Fn14754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, k, D, b, c, l, E, n, d, o, q, e, f, r, F i
	var G, H, s, J, K, t, w, L, N, O, g, x, h, y, P, Q i
	var R, z, j, S, T, U, A i
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 184, 4)))
	k = m.T0[C].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		j = k
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if l1 == c {
		goto c
	}
	l = l1 - c
	*I(p.Add(a, v(u(b))+56)) = l1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	d = E + n*112
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	q = *I(p.Add(a, v(u(d))+12))
	e = o + q*24
	if q == 0 {
		t = b
		w = n
		goto d
	}
	f = o
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 256, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, r, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = f + 24
	if u(s) < u(e) {
		f = s
		goto e
	}
	J = *I(p.Add(a, v(u(l0))+276))
	K = *I(p.Add(a, v(u(l0))+8))
	t = K
	w = J
d:
	L = Fn16213(m, t, l2, w, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 56, 4))) = c
	if L != 0 {
		goto f
	}
	g = 0
g:
	x = *I(p.Add(a, v(u(d))+52))
	if u(e) <= u(x) {
		j = g
		goto b
	}
	h = x
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 256, 4)))
	m.T0[Q].(func(*base.Module, i, i))(m, y, 0-l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = h + 24
	if u(z) < u(e) {
		h = z
		goto h
	}
	j = g
b:
	return j
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	T = Fn16213(m, b, l2, S, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto i
	}
	A = 0
j:
	return A
a:
	return 0
f:
	g = 137
	goto g
i:
	A = 137
	goto j
}
func Fn14982(m *base.Module, l0 int32) {
	var b u
	a := m.M
	var c, B, ac, ad, g, l, ae, n, o, af, C, ag, D, E, F, G i
	var ah, d, H, ai, aj, h, q, ak, r, s, al, J, am, K, L, N i
	var O, an, e, P, ao, ap, j, t, aq, w, x, ar, Q, as, R, S i
	var T, V, at, f, W, au, av, k, y, aw, z, A, ax, X, ay, Y i
	var Z, aa, ab, az, aA i
	_, _, _, _, _, _, _, _ = ag, ah, am, an, as, at, ay, az
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if c == 0 {
	} else {
		B = c + 420
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
		if ac == 0 {
		} else {
			ad = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
			if ad == 0 {
			} else {
				g = c + 432
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
					ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(l), base.Ui32(l|-2147483648)))
					if l != ae {
						continue
					}
					break
					break
				}
				n = c + 428
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
					af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(o), base.Ui32(o+1)))
					if o != af {
						continue
					}
					break
					break
				}
				C = 2147483647
				ag = Fn9368(m, n, C)
				a = m.M
				D = *I(p.Add(a, u(g)))
				if D&C == 0 {
				} else {
					E = D
					for {
						F = 0
						Fn9503(m, g, F, E, F)
						a = m.M
						G = *I(p.Add(a, u(g)))
						if G&2147483647 != 0 {
							E = G
							continue
						}
						break
						break
					}
				}
			}
		}
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(c+396)), 0, 4)))
		Fn9018(m, c, 544)
		a = m.M
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == 0 {
	} else {
		H = d + 420
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
		if ai == 0 {
		} else {
			aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
			if aj == 0 {
			} else {
				h = d + 432
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					ak = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(q), base.Ui32(q|-2147483648)))
					if q != ak {
						continue
					}
					break
					break
				}
				r = d + 428
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
					al = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(s), base.Ui32(s+1)))
					if s != al {
						continue
					}
					break
					break
				}
				J = 2147483647
				am = Fn9368(m, r, J)
				a = m.M
				K = *I(p.Add(a, u(h)))
				if K&J == 0 {
				} else {
					L = K
					for {
						N = 0
						Fn9503(m, h, N, L, N)
						a = m.M
						O = *I(p.Add(a, u(h)))
						if O&2147483647 != 0 {
							L = O
							continue
						}
						break
						break
					}
				}
			}
		}
		an = *I(p.Add(a, base.MemoryEA(m, v(u(d+396)), 0, 4)))
		Fn9018(m, d, 544)
		a = m.M
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if e == 0 {
	} else {
		P = e + 420
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		if ao == 0 {
		} else {
			ap = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
			if ap == 0 {
			} else {
				j = e + 432
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
					aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(t), base.Ui32(t|-2147483648)))
					if t != aq {
						continue
					}
					break
					break
				}
				w = e + 428
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
					ar = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(x), base.Ui32(x+1)))
					if x != ar {
						continue
					}
					break
					break
				}
				Q = 2147483647
				as = Fn9368(m, w, Q)
				a = m.M
				R = *I(p.Add(a, u(j)))
				if R&Q == 0 {
				} else {
					S = R
					for {
						T = 0
						Fn9503(m, j, T, S, T)
						a = m.M
						V = *I(p.Add(a, u(j)))
						if V&2147483647 != 0 {
							S = V
							continue
						}
						break
						break
					}
				}
			}
		}
		at = *I(p.Add(a, base.MemoryEA(m, v(u(e+396)), 0, 4)))
		Fn9018(m, e, 544)
		a = m.M
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if f == 0 {
	} else {
		W = f + 420
		au = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
		if au == 0 {
		} else {
			av = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
			if av == 0 {
			} else {
				k = f + 432
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
					aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(y), base.Ui32(y|-2147483648)))
					if y != aw {
						continue
					}
					break
					break
				}
				z = f + 428
				for {
					b++
					if b&16383 == 0 {
						base.SpinRelax()
					}
					A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
					ax = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(A), base.Ui32(A+1)))
					if A != ax {
						continue
					}
					break
					break
				}
				X = 2147483647
				ay = Fn9368(m, z, X)
				a = m.M
				Y = *I(p.Add(a, u(k)))
				if Y&X == 0 {
				} else {
					Z = Y
					for {
						aa = 0
						Fn9503(m, k, aa, Z, aa)
						a = m.M
						ab = *I(p.Add(a, u(k)))
						if ab&2147483647 != 0 {
							Z = ab
							continue
						}
						break
						break
					}
				}
			}
		}
		az = *I(p.Add(a, base.MemoryEA(m, v(u(f+396)), 0, 4)))
		Fn9018(m, f, 544)
		a = m.M
	}
	Fn52056(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		return
	}
	return
}
func Fn15233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, r, c, s, t, w, x, y, z, b, A, B, C, e, f, d i
	var D, E, F, G, H, g, h, o, q, K, L, N, O, P, Q, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var l i
	var aj, ak, al, am j
	_ = X
	n = 0
	r = m.G0
	c = r - 64
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17821772, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if t == n {
		l = n
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = Fn15509(m, c+28, w, x, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *I(p.Add(a, k[13]))
	Fn15124(m, c+8, B, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = *I(p.Add(a, v(u(c))+8))
	d = f
f:
	if d == e {
		goto g
	}
	aj = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+8)) = aj
	ak = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ak
	D = Fn15177(m, l2, d+44, c+8, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	d = F
	goto f
a:
	m.G0 = c + 64
	return l
d:
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aa {
		goto h
	}
	ab = *I(p.Add(a, v(u(b))+24))
	ac = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
h:
	ad = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ad {
		goto i
	}
	ae = *I(p.Add(a, v(u(b))+12))
	af = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, ae, af&2147483647)
	a = m.M
i:
	ag = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ag {
		goto j
	}
	ah = *I(p.Add(a, u(b)))
	ai = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
j:
	l = base.B2i32(d != e)
	goto a
b:
	W = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	if W == 0 {
		goto k
	}
	m.ExcPending = 1
e:
	return 0
c:
	K = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < L {
		goto l
	}
	N = *I(p.Add(a, v(u(b))+24))
	O = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, N, O&2147483647)
	a = m.M
l:
	P = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < P {
		goto m
	}
	Q = *I(p.Add(a, v(u(b))+12))
	R = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, Q, R&2147483647)
	a = m.M
m:
	T = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < T {
		goto n
	}
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
g:
	G = *I(p.Add(a, k[13]))
	H = m.G0
	g = H - 16
	m.G0 = g
	if f == e {
		goto o
	}
	h = f
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = g + 4
	Fn15178(m, q, G, h)
	a = m.M
	Fn15179(m, q, 0)
	a = m.M
	if o != e {
		h = o
		goto p
	}
o:
	m.G0 = g + 16
	goto d
k:
	m.G0 = c
	X = Fn9042(m, i(am))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	Fn9043(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	l = 1
	goto a
}
func Fn15248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, ai, E, F, G, H, J, K, f, o, g, L, q, aj, N, h i
	var ak, O, P, r, b, s, d, Q, R, S, T, j, k, U, V, al i
	var W, t, X, w, c, x, e, Y, Z, aa, ab, l, n, ac, ad, am i
	var ae, af, y, ag, z, A, an, C, D i
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	F = E + l0*272
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = F + 4
	if G == H {
		D = ah
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = G
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	q = E + L*272
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	N = *I(p.Add(a, v(u(q))+24))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if h != 0 {
		goto f
	}
	O = 0
g:
	if o != O {
		goto a
	}
	if f != aj {
		goto a
	}
	if o != 0 {
		goto h
	}
	W = 0
i:
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	if N != 0 {
		goto k
	}
	t = 9359917
l:
	if f != 0 {
		goto m
	}
	ae = 0
n:
	if ae != 0 {
		goto a
	}
j:
	if l3 == 0 {
		D = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = L
	return 1
b:
	return D
o:
	D = 0
	goto b
f:
	ak = Fn9478(m, h)
	a = m.M
	O = ak
	goto g
a:
	af = *I(p.Add(a, v(u(g))+4))
	if af == 0 {
		goto p
	}
	y = af
q:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ag != 0 {
		y = ag
		goto q
	}
	C = y
r:
	if C != H {
		g = C
		goto e
	}
	goto o
h:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if P != 0 {
		goto s
	}
	U = h
	V = 0
t:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	W = V - al
	goto i
s:
	r = K + 1
	b = h
	s = o + -1
	d = P
u:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d&255 != Q {
		j = b
		k = d
		goto c
	}
	if Q == 0 {
		j = b
		k = d
		goto c
	}
	if s == 0 {
		j = b
		k = d
		goto c
	}
	R = 1
	S = b + R
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if T != 0 {
		r = r + R
		b = S
		s = s + -1
		d = T
		goto u
	}
	j = S
	k = 0
c:
	U = j
	V = k & 255
	goto t
k:
	t = N
	goto l
m:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if X != 0 {
		goto v
	}
	ac = t
	ad = 0
w:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	ae = ad - am
	goto n
v:
	w = J + 1
	c = t
	x = f + -1
	e = X
x:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != Y {
		l = c
		n = e
		goto d
	}
	if Y == 0 {
		l = c
		n = e
		goto d
	}
	if x == 0 {
		l = c
		n = e
		goto d
	}
	Z = 1
	aa = c + Z
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ab != 0 {
		w = w + Z
		c = aa
		x = x + -1
		e = ab
		goto x
	}
	l = aa
	n = 0
d:
	ac = l
	ad = n & 255
	goto w
p:
	z = g
y:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if z != an {
		z = A
		goto y
	}
	C = A
	goto r
}
func Fn15419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, b, l, n, o, q, r, s, d, t, e, w, f, x, g i
	var y, z, A, B, C, D, h, E, F, G, H, J, K, L, N, O i
	var P j
	_, _, _, _, _ = w, y, C, K, N
	k = m.G0
	c = k - 144
	m.G0 = c
	b = Fn15420(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn15418(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d = r + s*272
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 256, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 267, 1))))
	w = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	f = d + 256
d:
	x = *I(p.Add(a, v(u(d))+260))
	if e < 0 {
		goto e
	}
	g = e
f:
	y = Fn9639(m, b, f, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn15195(m, l0, b+4, c+143)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+E)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9686584
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, v(u(b))+36))
	J = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, H, J&2147483647)
	a = m.M
g:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	K = Fn8423(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn8075(m, b+56)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = c + 144
		return
	}
a:
	return
b:
	B = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = Fn15421(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
c:
	f = t
	goto d
e:
	g = x
	goto f
}
func Fn15655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, h, c, w, x, y, z, A, B, C, D i
	var k, d, E, F, G, H, K, L, N, O, l, e, P, Q, R, T i
	var U, n i
	var f, o, V, W j
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if r != 0 {
		goto c
	}
	n = 0
d:
	m.G0 = b + 80
	return n
c:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = o
	*J(p.Add(a, v(u(b))+16)) = f
	*J(p.Add(a, v(u(b))+40)) = o
	Fn15654(m, b+60, l0, b+16, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	g = base.I32_wrap_i64(f)
	if g != 0 {
		goto e
	}
	h = 9359917
f:
	c = Fn9646(m, b+28, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn15645(m, l0, t, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto h
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	l = b + 68
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if e == 0 {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15122(m, l, P)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn15122(m, l, Q)
	a = m.M
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < R {
		goto j
	}
	T = *I(p.Add(a, v(u(e))+16))
	U = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, T, U&2147483647)
	a = m.M
j:
	Fn9018(m, e, 32)
	a = m.M
i:
	n = x
	goto d
a:
	return 0
b:
	D = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = b + 68
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if d == 0 {
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn15122(m, k, E)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn15122(m, k, F)
	a = m.M
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < G {
		goto l
	}
	H = *I(p.Add(a, v(u(d))+16))
	K = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, H, K&2147483647)
	a = m.M
l:
	Fn9018(m, d, 32)
	a = m.M
k:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
e:
	h = g
	goto f
g:
	z = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto m
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto b
}
func Fn15711(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, w, x, y, g, z, A, B, d, C, h, j, k, e i
	var D, l, f, E, F, G, H, J, K, n, o, q, L, c, r i
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	w = *I(p.Add(a, v(u(l0))+80))
	if t != w {
		goto b
	}
	x = Fn15677(m, l0+96, l0+104)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto b
	}
	c = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = c
	r = c
f:
	m.G0 = b + 16
	return r
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if g == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if z == 0 {
		goto e
	}
	A = Fn15712(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		r = A
		goto f
	}
c:
	return 0
e:
	d = *I(p.Add(a, v(u(l0))+100))
	if d == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if C == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+84))
	j = d + 8
	k = j
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if e == 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if D&h != h {
		k = e
		goto g
	}
	l = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	G = *I(p.Add(a, v(u(l0))+4))
	H = i(*S(p.Add(a, v(u(l0))+15)))
	J = *I(p.Add(a, v(u(l0))+16))
	K = i(*S(p.Add(a, v(u(l0))+27)))
	if K < l {
		goto h
	}
	n = l0 + 16
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = n
	if H < 0 {
		goto j
	}
	o = l0 + 4
k:
	*I(p.Add(a, u(b))) = o
	if F < 0 {
		goto l
	}
	q = f + 8
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = q
	Fn52178(m, 3879, 0, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	c = l
	goto d
a:
	c = 2
	goto d
h:
	n = J
	goto i
j:
	o = G
	goto k
l:
	q = E
	goto m
}
func Fn15870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, ae, b, G, af, ag, ah, ai, o, aj, ak, H, al, am, K, L i
	var an, q, ao, N, e, r, O, P, f, c, s, g, ap, aq, Q, t i
	var R, S, T, h, w, U, V, x, y, W, X, z, j, ar, l, as i
	var d, at, Y, Z, au, n, A, C, aa, ab, ac, D, E, ad, av, aw i
	var ax i
	_, _ = as, aw
	F = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	if l0 == F {
		o = F
		goto c
	}
	G = 0
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if af == G {
		o = G
		goto c
	}
	ag = Fn9478(m, l0)
	a = m.M
	ah = Fn52155(m, 17822384, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = ah
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = o
	Fn15759(m, b+24, l1, 17822384)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9478(m, l2)
	a = m.M
	H = Fn52155(m, 17822384, l2, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+48)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = H
	*I(p.Add(a, v(u(b))+4)) = H
	am = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(b))+8)) = am
	K = *I(p.Add(a, v(u(b))+24))
	if K != 0 {
		goto h
	}
	L = 9359917
i:
	*I(p.Add(a, u(b))) = L
	an = m.G0
	q = an - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b
	ao = *I(p.Add(a, v(u(q))+12))
	N = 3
	e = 0
	r = ao
j:
	O = r + 4
	*I(p.Add(a, v(u(q))+12)) = O
	P = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if f == P {
		R = P
		goto d
	}
	c = f
	s = 0
k:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch g + -92 {
	case 0:
		goto l
	case 1, 2:
		t = c
		goto b
	case 3:
		goto m
	default:
	}
	if g == 0 {
		R = s
		goto d
	}
	if g != 37 {
		t = c
		goto b
	}
m:
	if c != f {
		goto n
	}
	if g != 37 {
		goto e
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if ap != 0 {
		goto e
	}
	h = 1
	w = e << 8
f:
	U = 127
	if u(h) < u(U) {
		goto o
	}
	V = U
p:
	x = V
	y = w
g:
	W = x + y
	X = N + -1
	if X != 0 {
		N = X
		e = W
		r = O
		goto j
	}
	*I(p.Add(a, v(u(b))+44)) = W
	z = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17822328, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	l = *I(p.Add(a, v(u(j))+4))
	as = base.B2i32(l < z)
	if l < z {
		goto q
	}
	d = j + 8
r:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if l < z {
		goto s
	}
	Y = l
t:
	Z = d + Y*36
	if Z == d {
		ad = d
		goto u
	}
	au = base.I32_div_s(Z-d, i(36))
	n = d
	A = au
v:
	C = i(u(A) >> 1)
	aa = 36
	ab = n + C*aa
	ac = Fn15884(m, n, b+24, ab)
	a = m.M
	if ac != 0 {
		goto w
	}
	D = ab + aa
x:
	if ac != 0 {
		goto y
	}
	E = A + (C ^ -1)
z:
	if E != 0 {
		n = D
		A = E
		goto v
	}
	ad = D
u:
	av = *I(p.Add(a, k[14]))
	aw = Fn15872(m, av, ad, b+24)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
h:
	L = K
	goto i
n:
	S = e << 8
	T = c - f + 2
	if T == 0 {
		x = s
		y = S
		goto g
	}
	h = T
	w = S
	goto f
e:
	h = 2
	w = e << 8
	goto f
d:
	x = R
	y = e << 8
	goto g
b:
	c = t + 1
	s = 128
	goto k
l:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if aq != 0 {
		goto A
	}
	Q = c
B:
	t = Q
	goto b
A:
	Q = c + 1
	goto B
o:
	V = h
	goto p
q:
	d = ar
	goto r
s:
	Y = at
	goto t
w:
	D = n
	goto x
y:
	E = C
	goto z
}
func Fn15880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, q, g, d, r, s, t, h, w, x, b, y, z, A i
	var B, C, D, E, F, G, k, H, K, L, N, O, P, Q, R, S i
	var l, T, W, X, Y, e i
	var f j
	_, _, _, _, _ = o, z, F, K, W
	n = m.G0
	c = n - 32
	m.G0 = c
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(0), 8)))))
	o = Fn15876(m, c+28, c+24, f, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = l0 + 8
	d = Fn52043(m, l0+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	t = *I(p.Add(a, v(u(c))+24))
	h = Fn52062(m, g, d, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 1 < u(h) {
		goto c
	}
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), u(x))
	b = Fn15881(m, c, f, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+16)) = b
	*J(p.Add(a, u(c))) = f
	A = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+8)) = A
	B = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+12)) = B
	C = Fn52057(m, g, d, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn52044(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C == 0 {
		e = b
		goto b
	}
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	G = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, G)
	a = m.M
	k = b + 116
	Fn15673(m, k)
	a = m.M
	Fn15673(m, k)
	a = m.M
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	Fn15220(m, b+104, H)
	a = m.M
	K = Fn15221(m, b+84)
	a = m.M
	L = *I(p.Add(a, v(u(b))+76))
	Fn15122(m, b+72, L)
	a = m.M
	N = *I(p.Add(a, v(u(b))+64))
	Fn15122(m, b+60, N)
	a = m.M
	O = *I(p.Add(a, v(u(b))+48))
	Fn15222(m, b+44, O)
	a = m.M
	P = *I(p.Add(a, v(u(b))+32))
	Fn15122(m, b+28, P)
	a = m.M
	Q = *I(p.Add(a, v(u(b))+20))
	Fn15122(m, b+16, Q)
	a = m.M
	Fn9058(m, b)
	a = m.M
	R = Fn15880(m, l0, l1, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
b:
	m.G0 = c + 32
	return e
a:
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	T = 0
	W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(i(1))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), u(T))
	Fn52044(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, Y)
	a = m.M
	e = l
	goto b
}
func Fn16055(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, d, l, c, n, o, q, f, r, s, t, w, x, g, h i
	var y, z, A, e, B, C, D, E, F j
	_, _ = n, t
	k = m.G0
	b = k - 80
	m.G0 = b
	d = b + 64
	l = m.G0
	c = l - 16
	m.G0 = c
	if d == 0 {
		goto b
	}
	n = Fn9092(m, 0, c)
	a = m.M
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = base.I32_div_s(o, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_extend_i32_s(q)
b:
	m.G0 = c + 16
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	e = z*1000000 + A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(e) < v(B) {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if 1 < u(f) {
		goto c
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	C = j(*U(p.Add(a, v(u(l0))+8)))
	*J(p.Add(a, u(l0))) = e + C
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = 1
	h = x + g
	*I(p.Add(a, v(u(l0))+12)) = h
	m.G0 = b + 80
	return base.B2i32(u(g) < u(h))
c:
	*I(p.Add(a, v(u(l0))+12)) = 0
	D = j(*U(p.Add(a, v(u(l0))+8)))
	*J(p.Add(a, u(l0))) = e + D
	E = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))))
	F = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = f + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 524288
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 2
	*J(p.Add(a, v(u(b))+8)) = E
	*I(p.Add(a, u(b))) = 65536
	t = Fn16056(m, b, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
	return 0
}
func Fn16261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, c, s, k, t, w, x, y, l, z, A, B, C, D i
	var E, F, G, H, K, f, d, L, N, O, P, Q, R, n, g, o i
	var q, r i
	var T, U, V, W j
	h = m.G0
	if l0 == l1 {
		return l2
	}
	b = l0
	e = 0
	c = l2
b:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if s < 0 {
		goto c
	}
	T = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = T
	k = 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4))) = t
d:
	l = c + 12
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if z < 0 {
		goto e
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = U
	r = 20
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 4))) = A
f:
	g = 24
	o = c + g
	q = b + g
	if q != l1 {
		b = q
		e = e + g
		c = o
		goto b
	}
	return o
a:
	K = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	if c == l2 {
		goto g
	}
	f = e
h:
	d = l2 + -24 + f
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < L {
		goto i
	}
	N = *I(p.Add(a, v(u(d))+12))
	O = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, N, O&2147483647)
	a = m.M
i:
	P = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < P {
		goto j
	}
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
j:
	n = f + -24
	if n != 0 {
		f = n
		goto h
	}
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return 0
c:
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, c, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	B = *I(p.Add(a, v(u(b))+12))
	C = *I(p.Add(a, v(u(b))+16))
	Fn7948(m, l, B, C)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto f
	}
	E = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto k
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn16373(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, k, x, e, f, b, c, g, l, y, n, z, A, C, D, h i
	var E, F, o, d, q, r, G, H, J, K, L, N, O, P, Q, R i
	var S, T, U, V, W, j, s, t i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch w + -245 {
	case 0, 6, 10:
		goto c
	default:
	case 2, 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 7:
		goto g
	}
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	return W
a:
	s = 765
	if u(j) < u(s) {
		goto i
	}
	t = s
j:
	return t
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 88, 4)))
	V = base.I32_div_u_s(i(-1), U)
	return V
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 88, 4)))
	S = base.I32_div_u_s(i(16777215), R)
	return S
g:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))))
	if L != 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(l0))+60))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 88, 4)))
	P = base.I32_div_u_s(i(65535), O)
	return P
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 88, 4)))
	K = base.I32_div_u_s(i(255), J)
	return K
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if x == 0 {
		j = 0
		goto a
	}
	e = 0
	f = k
	b = e
	c = e
	g = e
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	h = m.T0[D].(func(*base.Module, i, i, i) i)(m, l, n, n+A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	F = *I(p.Add(a, v(u(l0))+28))
	switch F + -247 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		d = b
	}
b:
	q = g + 1
	r = *I(p.Add(a, v(u(l0))+44))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if u(G) <= u(q) {
		j = d
		goto a
	}
	f = r
	b = d
	c = c + 4
	g = q
	goto k
l:
	return 0
n:
	d = b + base.B2i32(g != 0) + h
	goto b
m:
	if u(h) < u(b) {
		goto o
	}
	o = h
p:
	d = o
	goto b
o:
	o = b
	goto p
i:
	t = j
	goto j
}
func Fn16486(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, q, g, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, J, K, h, L, N, O, P, j, Q, R i
	var c, S, T, V, W, X, Y, Z, aa, d, ab i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	f = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	g = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(6288), 4)))))
	if t == 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	return 1
a:
	return 0
f:
	ab = 0
	*B(p.Add(a, v(u(l0))+32)) = b(ab)
	goto d
b:
	return d
g:
	j = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	c = m.T0[R].(func(*base.Module, i) i)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == -1 {
		goto f
	}
	if c == 1 {
		d = c
		goto b
	}
	T = 1
	*B(p.Add(a, v(u(l0))+32)) = b(T)
	V = *I(p.Add(a, v(u(l0))+24))
	W = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 4)))
	Y = *I(p.Add(a, v(u(l0))+20))
	Z = *I(p.Add(a, v(u(l0))+28))
	Fn16211(m, V, X, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = 0
	goto b
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if y != 1 {
		goto h
	}
	z = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	C = *I(p.Add(a, v(u(l0))+24))
	D = *I(p.Add(a, v(u(l0))+28))
	E = Fn16217(m, A, C, D, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
h:
	G = *I(p.Add(a, v(u(l0))+4))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(6288), 4)))))
	if H == 0 {
		goto i
	}
	J = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
i:
	h = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn16683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, f, t, g, e, c, w, x, y, z, A, C, h, D, E, k i
	var l, n, d, b, o i
	var F, G, H, q, K, r j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if s != l2 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+188)) = l1
d:
	*J(p.Add(a, v(u(l0))+144)) = 0
	f = *I(p.Add(a, v(u(l0))+128))
	if f == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+116))
	g = f << 2
	e = t
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	m.T0[x].(func(*base.Module, i, i, i))(m, c, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	F = m.T0[A].(func(*base.Module, i) j)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	G = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = F | G
	h = g + -4
	if h != 0 {
		g = h
		e = e + 4
		goto f
	}
e:
	Fn16682(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, v(u(l0))+108)))
	if E != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+188))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if k == l {
		goto b
	}
	n = k
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	if b == 0 {
		goto h
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	q = 4611686018427387904
	*J(p.Add(a, v(u(b))+136)) = H | q
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
	*J(p.Add(a, v(u(b))+144)) = K | q
c:
	o = *I(p.Add(a, v(u(d))+8))
	if o != l {
		n = o
		goto g
	}
b:
	return
a:
	return
h:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if r == 0 {
		goto c
	}
	*J(p.Add(a, v(u(d))+128)) = r | 4611686018427387904
	goto c
}
func Fn16990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, D, c, E, d, e, g, F, G, h, k, l, n, s, t, w i
	var x, y, o, H, K, L, N, f, O, P, q, Q, R, S, T, U i
	var V, W, z, A i
	var C, X, Y, Z, aa, ab j
	r = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	e = d + 56
	g = *I(p.Add(a, v(u(l0))+56))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if base.B2i32(g != r)^base.B2i32(F != r) != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+60))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	h = base.I32_wrap_i64(j(v(C) >> 32))
	if G != h {
		goto a
	}
	k = 0
	if h == k {
		o = k
		goto b
	}
	l = g
	n = base.I32_wrap_i64(C)
	s = h
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if t != w {
		goto f
	}
	x = 1
	y = s + -1
	if y != 0 {
		l = l + x
		n = n + x
		s = y
		goto e
	}
	o = k
b:
	if o != 0 {
		goto a
	}
d:
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 760, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	z = L
g:
	m.G0 = c + 16
	return z
a:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
	*J(p.Add(a, u(e))) = Y
	A = 64
	f = d + A
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 1))))
	*B(p.Add(a, u(f))) = b(P)
	q = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = X
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 760, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	ab = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(e))) = ab
	W = i(*B(p.Add(a, u(q))))
	*B(p.Add(a, u(f))) = b(W)
	z = S
	goto g
f:
	o = t - w
	goto b
c:
	return 0
h:
	U = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(V)
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto c
}
func Fn17268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, c, f, r, s, g, h, k, t, w, l, x, y, z, A i
	var d, C, D, E, F, n, e, G, H i
	var J j
	o = 0
	q = m.G0
	c = q - 800
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	f = 766
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 16044356
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = c + 32
	r = Fn17267(m, l0, c+12, c+8, c+4, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = 1
		goto b
	}
	g = *I(p.Add(a, v(u(c))+4))
	h = *I(p.Add(a, v(u(c))+8))
	if l1 != 0 {
		goto d
	}
	k = 0
	t = Fn28997(m, h, g, k, k, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = t ^ 1
b:
	G = i(*B(p.Add(a, v(u(c))+28)))
	if G != 1 {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, H)
	a = m.M
e:
	m.G0 = c + 800
	return e
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = l
	if d == 0 {
		n = l
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	F = *I(p.Add(a, u(l1)))
	n = F
f:
	e = base.B2i32(n == 0)
	goto b
a:
	y = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if z != 1 {
		goto h
	}
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
h:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
g:
	return 0
d:
	l = Fn28847(m, h, g, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17476(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10018796
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17477(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10018796
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17485(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10020360
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17486(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10020360
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17488(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10020360
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17489(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10020360
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17537(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10032988
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17538(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10032988
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17541(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10033768
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17542(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, l, n, d, o, q, e, r, s, f, t, w, g i
	var x i
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10033768
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 956, 1))))
	if h != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		j = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	k = Fn17278(m, l0+220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	n = i(*B(p.Add(a, v(u(l0))+216)))
	if n != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		o = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, o)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	q = i(*B(p.Add(a, v(u(l0))+196)))
	if q != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		r = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+176)))
	if s != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		t = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		x = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17710(m *base.Module, l0 int32) {
	a := m.M
	var q, r, k, s, c, g, l, f, h, t, n, e, A, C, j, w i
	var D, E, o, F, G, d, x, H, y, z, J i
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = Fn9478(m, r)
	a = m.M
	if k == q {
		y = q
		z = r
		goto c
	}
	s = 0
	c = s
	g = s
d:
	l = *I(p.Add(a, v(u(l0))+16))
	f = l + g
	h = 0
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 1))))
	if t == 47 {
		e = h
		goto f
	}
	n = h + 1
	if u(g+n) < u(k) {
		h = n
		goto e
	}
	e = n
f:
	switch e + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, l+c, f, e)
i:
	o = e + c
	if t != 47 {
		d = o
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+16))
	G = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(F+o)), 0, 1))) = b(G)
	d = o + 1
a:
	x = g + e + 1
	if u(x) < u(k) {
		c = d
		g = x
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+16))
	y = d
	z = H
c:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+y)), 0, 1))) = b(J)
	return
g:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if E == 46 {
		d = c
		goto a
	}
	goto b
h:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if A != 46 {
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	if C != 46 {
		goto b
	}
	if u(c) < 2 {
		d = c
		goto a
	}
	j = c
j:
	if j == 1 {
		d = 0
		goto a
	}
	w = j + -1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-2+j)), 0, 1))))
	if D != 47 {
		j = w
		goto j
	}
	d = w
	goto a
}
func Fn17730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, n, B, g, d, C, o, q, h, D, r, s, b, j, t, E i
	var F, c, e, f, w, G, H, J, K, k, x, l, L, y, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if A != 0 {
		goto d
	}
	n = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = n
	*I(p.Add(a, u(l0))) = n
d:
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d == g {
		b = g
		goto e
	}
	C = *I(p.Add(a, v(u(l1))+12))
	o = d
	q = d * 24
	h = C + 8
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = o + D
	s = q + -24
	if s != 0 {
		o = r
		q = s
		h = h + 24
		goto f
	}
	b = r
e:
	j = d + l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = j
	t = j*24 + l3 + b
	if t == 0 {
		c = g
		goto g
	}
	E = Fn9055(m, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
g:
	*I(p.Add(a, v(u(l0))+12)) = c
	e = c + j*24
	*I(p.Add(a, v(u(l0))+8)) = e
	f = *I(p.Add(a, v(u(l1))+16))
	if f == 0 {
		goto b
	}
	w = f * 24
	if w == 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l1))+12))
	base.MemoryCopy(m, c, G, w)
b:
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(l1))+8))
	base.MemoryCopy(m, e, H, b)
c:
	if f == 0 {
		goto h
	}
	J = *I(p.Add(a, v(u(l1))+8))
	K = *I(p.Add(a, v(u(l1))+12))
	k = c
	x = f
	l = K
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = e + (L - J)
	y = 24
	z = x + -1
	if z != 0 {
		k = k + y
		x = z
		l = l + y
		goto i
	}
h:
	return e + b
a:
	return 0
}
func Fn17914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, q, r, d, s, t, w, x, e, y, f, z, A, B, C i
	var D, E, F, G, H, g, K, h, L, N, k, O, l i
	var n, c, P, Q, R j
	_, _, _, _ = q, C, F, L
	o = m.G0
	b = o - 80
	m.G0 = b
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = n
	q = Fn17593(m, l2, b+40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = Fn17594(m, b+40)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+16)) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	x = *I(p.Add(a, v(u(b))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = base.I64_extend_i32_u(w - x)
	if d != 0 {
		goto c
	}
	e = 10036784
d:
	*I(p.Add(a, v(u(b))+64)) = e
	Fn17600(m, b+16, b+64, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn17918(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(b))) = A
	P = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = P
	B = *I(p.Add(a, v(u(l0))+4))
	C = Fn17708(m, l1, b, b+16, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	L = Fn17561(m, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	k = b + 40
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Fn9058(m, O)
	a = m.M
	l = *I(p.Add(a, v(u(k))+4))
	if l == 0 {
		goto f
	}
	Fn9018(m, l, 1)
	a = m.M
f:
	m.G0 = b + 80
	return
a:
	H = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = b + 40
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn9058(m, K)
	a = m.M
	h = *I(p.Add(a, v(u(g))+4))
	if h == 0 {
		goto g
	}
	Fn9018(m, h, 1)
	a = m.M
g:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
e:
	return
c:
	e = d
	goto d
b:
	E = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn17561(m, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn18727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, Z, aa, ab, ac, c, ad, ae, F, e, af, G, ag, ah, ai, aj i
	var ak, H, K, f, g, h, al, o, L, N, O, am, an, ao, ap, aq i
	var q, P, Q, k, l, n, ar, r, R, S, T, as, at, au, av, aw i
	var ax, ay, az, aA, s i
	var aB, t, V, aC, W, w, x, aD, y, X, aE, z, A, aF, C, Y j
	var aG j
	var aH d
	E = 1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 1 {
		goto d
	}
	c = l1 + 8
	if l2 == c {
		goto b
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = aB
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = ad
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(ae)
	F = 20
	e = F
e:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4))) = af
	G = e + 4
	if G != 56 {
		e = G
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = l2 + F
b:
	return 0
d:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 1))))
	if ag != 0 {
		s = E
		goto c
	}
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 2 {
		goto f
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	V = 63
	aC = j(v(t) >> (uint(V) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(aC)
	W = t >> (uint(V) % 64)
	w = t ^ W - W
	if base.B2i32(w == 0) == 0 {
		goto g
	}
	f = 1
h:
	*I(p.Add(a, v(u(l2))+4)) = 0
	g = *I(p.Add(a, v(u(l2))+8))
	if f < g {
		goto i
	}
	h = g
j:
	*I(p.Add(a, u(l2))) = h * 9
	if g == 0 {
		goto k
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	y = w
	o = h<<2 + al + -4
	L = h
l:
	X = base.I64_div_u_s(y, j(1000000000))
	aE = X*3294967296 + y
	*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = u(aE)
	N = L + -1
	if N != 0 {
		y = X
		o = o + -4
		L = N
		goto l
	}
k:
	if g < f {
		goto m
	}
	O = 0
n:
	if O == 0 {
		goto b
	}
	Fn18714(m, l3, l1, 27)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		return 1
	}
a:
	return 0
c:
	return s
f:
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 3 {
		goto o
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(q)
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.B2i32(z == 0) == q {
		goto p
	}
	k = 1
q:
	*I(p.Add(a, v(u(l2))+4)) = 0
	l = *I(p.Add(a, v(u(l2))+8))
	if k < l {
		goto r
	}
	n = l
s:
	*I(p.Add(a, u(l2))) = n * 9
	if l == 0 {
		goto t
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	C = z
	r = n<<2 + ar + -4
	R = n
u:
	Y = base.I64_div_u_s(C, j(1000000000))
	aG = Y*3294967296 + C
	*U(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = u(aG)
	S = R + -1
	if S != 0 {
		C = Y
		r = r + -4
		R = S
		goto u
	}
t:
	if l < k {
		goto v
	}
	T = 0
w:
	if T == 0 {
		s = q
		goto c
	}
	Fn18714(m, l3, l1, 27)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return 1
g:
	H = 0
	x = w
x:
	K = H + 1
	aD = base.I64_div_u_s(x, j(1000000000))
	if 999999999 < v(x) {
		H = K
		x = aD
		goto x
	}
	f = K
	goto h
i:
	h = f
	goto j
m:
	O = 2
	goto n
o:
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 4 {
		goto y
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	ax = Fn52026(m, aH, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	Fn18714(m, l3, l1, 27)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return 1
p:
	P = 0
	A = z
z:
	Q = P + 1
	aF = base.I64_div_u_s(A, j(1000000000))
	if 999999999 < v(A) {
		P = Q
		A = aF
		goto z
	}
	k = Q
	goto q
r:
	n = k
	goto s
v:
	T = 2
	goto w
y:
	Fn18714(m, l3, l1, 16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = E
	goto c
}
func Fn19407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, w, x, l, y, z, g, A, n, o, C, D, d, E, k, F i
	var G, K, L, q, N, c, r i
	var O, P, e, s, t, Q j
	f = 0
	w = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = O
	x = 12
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = f
	e = 0
	*J(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(l0))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(y)
	z = 256
	*H(p.Add(a, v(u(l0))+96)) = h(z)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = e
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		goto a
	}
	n = 3
b:
	*I(p.Add(a, v(u(l0))+52)) = n
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = s
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = t
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, u(l0))) = 9915788
	*I(p.Add(a, v(u(l0))+112)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = t
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	if u(E-k) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = k + 24
	c = k
d:
	if c != 0 {
		goto e
	}
	r = 0
f:
	*I(p.Add(a, v(u(l0))+128)) = r
	*I(p.Add(a, v(u(l0))+116)) = c
	return l0
a:
	n = g
	goto b
c:
	F = Fn52150(m, d, 24)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto d
	}
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if L != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(l0))+36)) = q
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	N = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, N)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l6
	*I(p.Add(a, v(u(c))+12)) = l5
	*I(p.Add(a, v(u(c))+8)) = l4
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, u(c))) = l2
	r = 5
	goto f
}
func Fn19569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, D, E, n, F, G, e, H, K, L, N, f, o, h i
	var q, r, O, s, P, k, t, Q, R, c, w, x, S, y, l i
	var g, T, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = n
b:
	m.G0 = d + 32
	return l
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		l = e
		goto b
	}
	K = 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	o = L + N<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	q = 6
	r = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(h)>>(uint(q)%32))&r)), 0, 4)))
	s = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+h&s<<(uint(f)%32))), 0, 4)))
	k = 1
	t = h + k
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(t)>>(uint(q)%32))&r)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t&s<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = f
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+124)) = R
	*I(p.Add(a, v(u(c))+120)) = P
	*B(p.Add(a, v(u(c))+98)) = b(K)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(w)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	T = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	z = T * 21
	if base.I32_wrap_i64(j(v(z)>>32)) != 0 {
		goto e
	}
	x = base.I32_wrap_i64(z)
f:
	*I(p.Add(a, v(u(c))+80)) = x
	S = 8
	*B(p.Add(a, v(u(c))+98)) = b(S)
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(y)
	*B(p.Add(a, v(u(c))+104)) = b(y)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10029764
	l = e
	goto b
a:
	return 0
e:
	x = -1
	goto f
}
func Fn19747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, n, o, q, E, F, c, G, r, K, L, s, t, N i
	var O, P, w, f, Q, R, g, S, x, k, y, l i
	var e, T, U, z, A j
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
	c = Fn9693(m, 168, F, 9685386)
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
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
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
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = y
	*I(p.Add(a, u(c))) = 10049244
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
func Fn19787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, l i
	var e, S, T, y, z j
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
	c = Fn9693(m, 168, E, 9685386)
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
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = S
	O = 12
	T = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = T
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
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 34
	*I(p.Add(a, u(c))) = 10858704
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, l i
	var e, S, T, y, z j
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
	c = Fn9693(m, 168, E, 9685386)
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
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = S
	O = 12
	T = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = T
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
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 35
	*I(p.Add(a, u(c))) = 10858704
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, l i
	var e, S, T, y, z j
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
	c = Fn9693(m, 168, E, 9685386)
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
	S = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = S
	O = 12
	T = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = T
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
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 33
	*I(p.Add(a, u(c))) = 10858704
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn20018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[15])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if y-z == 5 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9894916
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[15])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if y-z == 5 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9880732
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[15])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if y-z == 11 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9892528
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[15])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if y-z == 4 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9894116
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20341(m *base.Module, l0 int32) int64 {
	a := m.M
	var t, d, w, x, y, z, k, A, C, D, E, l, n, F, o, G i
	var H, q, K, c, L, e, f, N i
	var g, O, P, r, h, s j
	t = m.G0
	d = t - 16
	m.G0 = d
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 15041312, 1))))
	if w != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 456943
	Fn52179(m, 1683, 1330251, 0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(y)
a:
	s = 0
e:
	m.G0 = d + 16
	return s
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	g = m.T0[C].(func(*base.Module, i) j)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	if 9 < u(n) {
		goto f
	}
	if i(1)<<(uint(n)%32)&782 != 0 {
		goto g
	}
f:
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	goto a
b:
	return 0
g:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o == 1 {
		G = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(G)
		goto a
	}
	if !(-1 < g) {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		goto a
	}
	q = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
	if g == 0 {
		f = q
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, v(u(c))+4)) = 18574840
h:
	L = *I(p.Add(a, v(u(c))+4))
	e = Fn61826(m, L, c+8, c+12)
	a = m.M
	if e == 0 {
		f = e
		goto c
	}
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4))))
	if g != O {
		goto h
	}
	f = e
c:
	m.G0 = c + 16
	if f != 0 {
		goto i
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	h = P
j:
	if h != 0 {
		s = h
		goto e
	}
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	goto a
i:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = r
	h = r
	goto j
}
func Fn20483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, c, t, k, w, x, d, y, g, l, f, n, z, o, e i
	var q, A, h, C, D, E, F, G, H, J, K, L, r, N i
	var O j
	_, _, _ = x, K, N
	s = m.G0
	b = s - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 240
	*I(p.Add(a, v(u(b))+24)) = 509611
	c = l0 + 16
	*I(p.Add(a, v(u(b))+20)) = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	k = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if w == k {
		goto d
	}
c:
	x = Fn9547(m, c, 0)
	a = m.M
d:
	d = Fn20475(m, b+8, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = l0 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == 0 {
		goto b
	}
	f = l
	n = g
e:
	z = Fn20499(m, f+16, d)
	a = m.M
	o = base.I32_extend8_s(z)
	if o < 0 {
		goto f
	}
	e = f
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(o)>>29)&4)), 0, 4)))
	if q != 0 {
		f = q
		n = e
		goto e
	}
	if e == g {
		goto b
	}
	A = Fn20499(m, d, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(A) {
		h = e
		goto h
	}
b:
	h = g
h:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto i
	}
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
i:
	if h != l0+4 {
		goto j
	}
	r = 0
k:
	N = Fn9550(m, c)
	a = m.M
	m.G0 = b + 32
	return r
a:
	J = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn12971(m, b+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto l
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
l:
	return 0
f:
	e = n
	goto g
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	G = Fn15026(m, l1, F+4, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = G
	goto k
}
func Fn20669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, l, n, o, q, r, s, t, w, x, e, y, z, f i
	var A, C, g, D, E, F, h, G i
	var H j
	d = 0
	k = m.G0
	c = k - 288
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = 256
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = l
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	if l2 == 0 {
		goto c
	}
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, l2, o, c+12, 25)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, v(u(c))+16))
	e = 1
	Fn20661(m, t, l1, w, x, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(c))+28)))
	if z != 1 {
		goto b
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
b:
	m.G0 = c + 288
	return l0
a:
	E = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if F != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	G = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, G)
	a = m.M
d:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = 0
	Fn20661(m, C, l1, 308417, 4, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var f, n, d, c, o, e, q, g, r, s, t, h, k, l, w, x i
	var y, z, A i
	var C, D, E, F, G j
	_, _ = s, w
	f = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	c = Fn20766(m, l0, l1, 5, l2, 14776152, f, f, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10221804
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = D
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = l11
	*I(p.Add(a, v(u(c))+136)) = l10
	*I(p.Add(a, v(u(c))+132)) = l9
	e = 0
	*I(p.Add(a, v(u(c))+128)) = e
	*J(p.Add(a, v(u(c))+120)) = 0
	*I(p.Add(a, v(u(c))+116)) = l1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))) = b(base.B2i32(q != e))
	if l8 == e {
		goto b
	}
	g = c + 116
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4)))
	s = Fn20771(m, g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = l8
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l
	if l == 0 {
		goto b
	}
	w = Fn20772(m, g, d+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	h = k
	goto d
a:
	return 0
b:
	m.G0 = d + 16
	return c
c:
	y = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	if z == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+124)) = 0
e:
	*I(p.Add(a, u(c))) = 10222796
	A = *I(p.Add(a, v(u(c))+64))
	if A == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+64)) = 0
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn21355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, b, k, c, l, n, e, f, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H, K j
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, d+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn52206(m, 20, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9823728
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	f = c + 8
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if o < e {
		goto e
	}
	G = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = G
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q
b:
	x = Fn28845(m, h, b, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
f:
	m.G0 = d + 16
	return x
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto g
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
e:
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, f, r, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
	w = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto c
}
func Fn21382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, b, k, c, l, n, e, f, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H, K j
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, d+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn52206(m, 20, 16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9823728
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	f = c + 8
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if o < e {
		goto e
	}
	G = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = G
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q
b:
	x = Fn28845(m, h, b, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
f:
	m.G0 = d + 16
	return x
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto g
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
e:
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, f, r, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
	w = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto c
}
func Fn21465(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, o, g, h, q, j, k, r, s, c, t, w, d, x, f i
	var y, z, A, b, C, D, E, l i
	n = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if e == 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch o + -12 {
	case 0:
		g = 120
		goto b
	default:
	case 4, 5:
		goto d
	}
a:
	return 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4)))
	if h == 0 {
		goto a
	}
	q = m.G1
	j = h
e:
	k = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	c = m.T0[s].(func(*base.Module, i) i)(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(x-f) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	b = f
g:
	if b != 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 0
i:
	l = j + -1
	if l != 0 {
		j = l
		goto e
	}
	goto a
d:
	g = 104
	goto b
c:
	return 0
f:
	y = Fn52150(m, d, 8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		goto g
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 61807
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	*I(p.Add(a, v(u(c))+96)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	*I(p.Add(a, v(u(c))+100)) = E + 1
	goto i
}
func Fn21932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, C, q, D, g, h, E, F, G, H, c, r, K, L, l i
	var d, s, n, N, t, O, w, x, P, Q, b, R, S, o, T, V i
	var W, X, Y, Z, aa i
	var ab, e, y, ac, ad, z j
	_ = P
	A = m.G0
	f = A - 16
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = Fn16390(m, C, 20000, f+15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1084, 4)))
	if F != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	H = *I(p.Add(a, v(u(h))+68))
	if G == H {
		goto e
	}
c:
	c = 3125
	r = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1756, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	l = r
	d = -40
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 4)))
	if c < n {
		goto d
	}
	if s+n <= c {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	t = 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+(c-n)<<(uint(t)%32)+l<<(uint(t)%32))), 0, 4)))
	x = O
g:
	P = Fn24115(m, g, c, r, 1, x, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return q
a:
	return 0
e:
	b = Fn21925(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ab = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))))
	e = j(1) << (uint(ab) % 64)
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if e&y == 0 {
		goto h
	}
	S = *I(p.Add(a, v(u(l1))+4))
	o = 0
	T = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	m.T0[V].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, S, 3126, o, o, o, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	x = 433701
	goto g
d:
	w = d + 4
	if w != 0 {
		l = s + l
		d = w
		goto f
	}
	goto i
h:
	X = *I(p.Add(a, v(u(l1))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 1024, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 1172, 4))) = Z
	aa = i(*B(p.Add(a, v(u(l0))+24)))
	if aa != 1 {
		goto j
	}
	ac = *J(p.Add(a, v(u(b))+16))
	z = ac | e
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l0
	*J(p.Add(a, v(u(b))+16)) = z
	*J(p.Add(a, v(u(b))+24)) = e | y
	goto b
j:
	ad = *J(p.Add(a, v(u(b))+16))
	z = ad & (e ^ -1)
	goto k
}
func Fn21966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, F, l, G, e, H, K, L, n, N, O, f, P, d i
	var g, o, Q, R, q, S, r, c, h, s, T, V, t, W, k, w i
	var x, X, y, z, Y, A j
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 264, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		e = l1
		goto d
	}
	l = Fn10065(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	e = l
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 560, 4)))
	n = m.T0[L].(func(*base.Module, i, i, i) i)(m, e, H, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n != 0 {
		w = n
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn9693(m, 168, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l2 != 7 {
		goto e
	}
	if f == 0 {
		goto b
	}
	x = 0
	d = Fn12990(m, f)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = x
	g = 1
	*I(p.Add(a, v(u(d))+136)) = g
	*B(p.Add(a, v(u(d))+132)) = b(g)
	*I(p.Add(a, v(u(d))+128)) = g
	o = 0
	*I(p.Add(a, v(u(d))+112)) = o
	*I(p.Add(a, v(u(d))+120)) = e
	Q = 8
	*B(p.Add(a, v(u(d))+98)) = b(Q)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(o)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(R)
	X = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = X * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto f
	}
	q = base.I32_wrap_i64(y)
g:
	*I(p.Add(a, v(u(d))+80)) = q
	S = 8
	*B(p.Add(a, v(u(d))+98)) = b(S)
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(r)
	*B(p.Add(a, v(u(d))+104)) = b(r)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+80)) = 1
	*I(p.Add(a, u(d))) = 9734424
	return d
b:
	return 0
a:
	return 0
c:
	return w
e:
	if f == 0 {
		goto b
	}
	z = 0
	c = Fn12990(m, f)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	h = 1
	*I(p.Add(a, v(u(c))+136)) = h
	*B(p.Add(a, v(u(c))+132)) = b(h)
	*I(p.Add(a, v(u(c))+128)) = h
	s = 0
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+120)) = e
	T = 8
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(V)
	Y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	A = Y * 21
	if base.I32_wrap_i64(j(v(A)>>32)) != 0 {
		goto h
	}
	t = base.I32_wrap_i64(A)
i:
	*I(p.Add(a, v(u(c))+80)) = t
	W = 8
	*B(p.Add(a, v(u(c))+98)) = b(W)
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(k)
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = l2
	*I(p.Add(a, u(c))) = 9732520
	*B(p.Add(a, v(u(c))+132)) = b(k)
	w = c
	goto c
f:
	q = -1
	goto g
h:
	t = -1
	goto i
}
func Fn22271(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, c, h, j, k, l, d, n, o, q, r, e, s, t, w i
	var x, f, y, z, A, B, C, D, E, F, G i
	b = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+76))
	m.T0[c].(func(*base.Module, i))(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	l = *I(p.Add(a, v(u(l0))+72))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+60))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	r = *I(p.Add(a, v(u(l0))+56))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+44))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
f:
	x = *I(p.Add(a, v(u(l0))+40))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if f == 0 {
		goto h
	}
	y = *I(p.Add(a, v(u(l0))+28))
	m.T0[f].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
h:
	B = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	E = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < E {
		goto k
	}
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, F, G&2147483647)
	a = m.M
k:
	return l0
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22508(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, b, e, o, q, r, s, t, d, w, x, y i
	var z, A, C, D, E, c, f, F, G, H, J, K, L, g, N, O i
	var P, Q, R i
	_, _, _, _, _ = s, x, D, J, P
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10270352
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+l*112)), 6, 1))))
	if n&8 == 0 {
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+12))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4)))
	if e == 0 {
		goto e
	}
	Fn28420(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+468)) = 0
e:
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 260, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, b, 53)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(l0))+12))
	if d == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	if w == 0 {
		goto f
	}
	x = Fn13846(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if z != 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, v(u(l0))+4))
	D = Fn14789(m, A, C, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4)))
	if f == 0 {
		goto g
	}
	Fn28420(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+468)) = 0
g:
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 464, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
c:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	Fn9058(m, R)
	a = m.M
	return l0
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn22524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, x, y, c, l, b, z, A, d, e, f, C, n, D, o i
	var q, r, E, F, G, H, J, K, L, N, g, O, P, Q, R, S i
	var T, U, s, t, w, h i
	_ = R
	j = 0
	switch l2 {
	case 0:
		h = j
		goto b
	case 1:
		goto c
	default:
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if x == 0 {
		h = j
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	c = k
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if l != y {
		c = l
		goto f
	}
	b = c
g:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if A != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	f = *I(p.Add(a, v(u(b))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if C == 0 {
		q = d
		r = e
		goto h
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if n != D {
		goto a
	}
	if n != 0 {
		goto i
	}
	o = 1
	q = d + o
	r = e + o
h:
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 200, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i) i)(m, f, r, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	if K == 0 {
		goto j
	}
i:
	L = *I(p.Add(a, v(u(b))+16))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if N == 1 {
		goto a
	}
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if g == 0 {
		goto e
	}
	O = i(*B(p.Add(a, v(u(b))+3)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	if O+1 != Q {
		goto e
	}
	R = Fn22524(m, g, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = T
k:
	if u(l2) <= u(t) {
		goto c
	}
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if w != 0 {
		b = w
		goto g
	}
	h = 0
b:
	return h
c:
	return 1
d:
	return 0
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = U + 1
	*I(p.Add(a, u(l1))) = s
	t = s
	goto k
}
func Fn22615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, w, f, x, e, g, y, z, A, h, C, k, l, n i
	var o, q, r i
	var E, F, G, H, K, L, N, O, P, Q j
	var R d
	_ = z
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if w == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+8))
	e = x
	g = f << 2
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = y
	z = Fn22616(m, l0+4, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	h = g + -4
	if h != 0 {
		e = e + 4
		g = h
		goto c
	}
b:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(C)
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = E
	R = *D(p.Add(a, v(u(l1))+24))
	*D(p.Add(a, v(u(l0))+24)) = R
	F = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l0))+32)) = F
	k = 40
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = G
	l = 48
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8))) = H
	n = 56
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = N
	o = 104
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = O
	q = 96
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = P
	r = 88
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = Q
	m.G0 = c + 16
	return l0
d:
	return 0
}
func Fn22656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, d, r, s, t, c, w, e, x, f, y, z, A, C, D i
	var E, g, F, G, H, K, h, k, l i
	var n j
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	d = *I(p.Add(a, v(u(l2))+4))
	if u(q-d) < 56 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+4)) = d + 56
	c = d
b:
	if c == 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	e = 1
	x = (w ^ -1) << (uint(e) % 32) & 8
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = i(*B(p.Add(a, v(u(l0))+3)))
	C = *I(p.Add(a, v(u(l0))+8))
	D = i(*B(p.Add(a, v(u(l0))+2)))
	if D != 0 {
		g = e
		goto d
	}
	E = i(*B(p.Add(a, v(u(l1))+2)))
	g = E
d:
	F = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = y
	*I(p.Add(a, v(u(c))+12)) = z
	*I(p.Add(a, v(u(c))+8)) = C
	*B(p.Add(a, v(u(c))+3)) = b(A)
	G = g & 1
	*B(p.Add(a, v(u(c))+2)) = b(G)
	*B(p.Add(a, v(u(c))+1)) = b(x)
	*B(p.Add(a, u(c))) = b(f)
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = n
	K = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = K
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(H)
	k = -1
	if k < f {
		goto e
	}
	l = F
f:
	*I(p.Add(a, v(u(c))+4)) = l
c:
	return c
a:
	r = Fn52150(m, l2, 56)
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
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
e:
	l = k
	goto f
}
func Fn23146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, g, c, E, e, F, G, K, r, f, s, t, L i
	var l, j, w, x, y, N, O, P, Q, z, n, R, A, T, U, o i
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if D != 0 {
		goto b
	}
	o = 0
a:
	m.G0 = d + 16
	return o
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	q = *I(p.Add(a, v(u(l1))+12))
	if q == 0 {
		goto c
	}
	g = q
d:
	c = Fn16235(m, 424, l3, 9685386)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if c == 0 {
		o = 1
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	e = c + 20
	F = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if K < 0 {
		goto f
	}
	r = g + 8
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(F)
	f = 0
h:
	s = e + f
	if f == 192 {
		goto i
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+7)), 0, 1))) = b(t)
	if t != 0 {
		f = f + 1
		goto h
	}
j:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	l = 0
	j = f + 8
k:
	w = e + j
	if l == 192 {
		goto l
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(x)
	y = 1
	if x != 0 {
		l = l + y
		j = j + y
		goto k
	}
m:
	O = j + -5
	*H(p.Add(a, u(e))) = h(O)
	P = i(*H(p.Add(a, v(u(e))+2)))
	Q = j - P + -8
	*H(p.Add(a, v(u(e))+4)) = h(Q)
	*I(p.Add(a, v(u(c))+420)) = 809
	*I(p.Add(a, v(u(c))+416)) = 512845
	z = 0
	*I(p.Add(a, v(u(c))+16)) = z
	*J(p.Add(a, u(c))) = 4294967296
	n = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(c))+8)) = n
	if n == z {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = c + 8
n:
	*I(p.Add(a, v(u(c))+12)) = d + 12
	*I(p.Add(a, v(u(d))+12)) = c
	R = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = R + 1
	A = *I(p.Add(a, u(g)))
	if A != 0 {
		g = A
		goto d
	}
c:
	T = Fn15020(m, l0+776, d+8, base.I64_extend_i32_u(l2))
	a = m.M
	U = m.ExcPending
	if U == 0 {
		o = T
		goto a
	}
e:
	return 0
f:
	r = G
	goto g
i:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+7)), 0, 1))) = b(L)
	goto j
l:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(N)
	goto m
}
func Fn24256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var k, l, c, e, g, n, o i
	var q, r, d, f j
	k = l3
	l = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223024
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = r
	c = l0 + 24
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = e
	*I(p.Add(a, v(u(c))+108)) = e
	d = 0
	*J(p.Add(a, v(u(c))+100)) = d
	*I(p.Add(a, v(u(c))+96)) = l2
	*I(p.Add(a, v(u(c))+92)) = e
	*J(p.Add(a, v(u(c))+84)) = d
	*I(p.Add(a, v(u(c))+80)) = l2
	*I(p.Add(a, v(u(c))+76)) = e
	*J(p.Add(a, v(u(c))+68)) = d
	*I(p.Add(a, v(u(c))+64)) = l2
	*I(p.Add(a, v(u(c))+60)) = e
	*J(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = l2
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = e
	*I(p.Add(a, v(u(c))+116)) = l0 + 136
	g = 14814388
	*I(p.Add(a, v(u(c))+112)) = g
	*J(p.Add(a, v(u(c))+124)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+152)) = l0 + 172
	*I(p.Add(a, v(u(c))+148)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4))) = 0
	*J(p.Add(a, v(u(l0))+312)) = 0
	*I(p.Add(a, v(u(l0))+240)) = l10
	*I(p.Add(a, v(u(l0))+236)) = l9
	*I(p.Add(a, v(u(l0))+232)) = l8
	*I(p.Add(a, v(u(l0))+228)) = l7
	*I(p.Add(a, v(u(l0))+224)) = l6
	*I(p.Add(a, v(u(l0))+220)) = l5
	*B(p.Add(a, v(u(l0))+217)) = b(l)
	*B(p.Add(a, v(u(l0))+216)) = b(k)
	*I(p.Add(a, u(l0))) = 10222908
	base.MemoryFill(m, l0+260, i(0), i(49))
	base.MemoryFill(m, l0+328, i(0), i(60))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+249)), 0, 8))) = f
	*J(p.Add(a, v(u(l0))+244)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = f
	*I(p.Add(a, v(u(l0))+388)) = l0 + 384
	*J(p.Add(a, v(u(l0))+392)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = f
	n = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 2))) = h(n)
	*J(p.Add(a, v(u(l0))+420)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+428)), 0, 8))) = f
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 1))) = b(o)
	return l0
}
func Fn24257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, o, c, e, l, k, q, r i
	var s, t, d, g, f j
	n = l3
	o = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223024
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = t
	c = l0 + 24
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = e
	*I(p.Add(a, v(u(c))+108)) = e
	d = 0
	*J(p.Add(a, v(u(c))+100)) = d
	*I(p.Add(a, v(u(c))+96)) = l2
	*I(p.Add(a, v(u(c))+92)) = e
	*J(p.Add(a, v(u(c))+84)) = d
	*I(p.Add(a, v(u(c))+80)) = l2
	*I(p.Add(a, v(u(c))+76)) = e
	*J(p.Add(a, v(u(c))+68)) = d
	*I(p.Add(a, v(u(c))+64)) = l2
	*I(p.Add(a, v(u(c))+60)) = e
	*J(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = l2
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = e
	*I(p.Add(a, v(u(c))+116)) = l0 + 136
	l = 14814388
	*I(p.Add(a, v(u(c))+112)) = l
	*J(p.Add(a, v(u(c))+124)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+152)) = l0 + 172
	*I(p.Add(a, v(u(c))+148)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = d
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = g
	*I(p.Add(a, v(u(l0))+220)) = l5
	*B(p.Add(a, v(u(l0))+217)) = b(o)
	*B(p.Add(a, v(u(l0))+216)) = b(n)
	*I(p.Add(a, u(l0))) = 10222908
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = g
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4))) = k
	*J(p.Add(a, v(u(l0))+312)) = g
	*I(p.Add(a, v(u(l0))+244)) = l6
	*J(p.Add(a, v(u(l0))+248)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+256)), 0, 1))) = b(k)
	base.MemoryFill(m, l0+260, i(0), i(49))
	base.MemoryFill(m, l0+328, i(0), i(60))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = f
	*I(p.Add(a, v(u(l0))+388)) = l0 + 384
	*J(p.Add(a, v(u(l0))+392)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = f
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 2))) = h(q)
	*J(p.Add(a, v(u(l0))+420)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+428)), 0, 8))) = f
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 1))) = b(r)
	return l0
}
func Fn24356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, l, n, d, g, f, k i
	var e j
	a = Fn19406(m, l0, l1, l2, l3, l4)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = 8
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 98, 1))) = b(n)
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 1))) = b(d)
	*B(p.Add(c, v(u(a))+104)) = b(d)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	g = 1
	*I(p.Add(c, v(u(a))+80)) = g
	*I(p.Add(c, u(a))) = 9758276
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 176, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 8))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 288, 1))) = b(d)
	*I(p.Add(c, v(u(a))+284)) = -1
	*J(p.Add(c, v(u(a))+276)) = e
	*B(p.Add(c, v(u(a))+272)) = b(d)
	*I(p.Add(c, v(u(a))+268)) = d
	f = 15060140
	*I(p.Add(c, v(u(a))+264)) = f
	*J(p.Add(c, v(u(a))+256)) = e
	*B(p.Add(c, v(u(a))+252)) = b(d)
	*I(p.Add(c, v(u(a))+248)) = d
	*I(p.Add(c, v(u(a))+244)) = f
	*J(p.Add(c, v(u(a))+236)) = e
	*J(p.Add(c, v(u(a))+228)) = 12884901889
	*I(p.Add(c, v(u(a))+224)) = f
	*I(p.Add(c, v(u(a))+220)) = d
	*B(p.Add(c, v(u(a))+216)) = b(g)
	k = *I(p.Add(c, v(u(a))+116))
	*I(p.Add(c, v(u(a))+168)) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a+184)), 0, 8))) = e
	*H(p.Add(c, base.MemoryEA(m, v(u(a+192)), 0, 2))) = h(d)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 8))) = e
	*I(p.Add(c, v(u(a))+172)) = k + 4
	return a
}
func Fn24786(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var o, c, g, q, r, s, k, d, t, w, x, y, z, A, e, C i
	var f, D, l, E, n, F, G, H, K, L, N, O, P, h, Q i
	var R j
	_, _, _, _ = z, D, H, Q
	o = m.G0
	c = o - 672
	m.G0 = c
	g = Fn22698(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if s == 1 {
		goto c
	}
	k = 24
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+k)), 0, 4)))
	base.MemoryFill(m, c+16, i(0), i(656))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, 0, l1, c+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	z = Fn22739(m, d+20, R)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	D = base.B2i32(f < e)
	if f < e {
		goto e
	}
	l = d
f:
	E = *I(p.Add(a, v(u(d))+4))
	if f < e {
		goto g
	}
	n = f
h:
	F = *I(p.Add(a, v(u(g))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = m.T0[G].(func(*base.Module, i, j, i, i, i) i)(m, e, l1, l, n, 0)
	a = m.M
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 660, 1))))
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+8)) = L
	*I(p.Add(a, v(u(c))+4)) = 10213128
	N = 0
	*B(p.Add(a, v(u(c))+12)) = b(N)
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20564(m, c, O, c+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *I(p.Add(a, u(c)))
	if h != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 1080, 4))) = 0
		Q = Fn9550(m, h+3128)
		a = m.M
	}
b:
	m.G0 = c + 672
	return
a:
	return
c:
	k = 28
	goto d
e:
	l = C
	goto f
g:
	n = E
	goto h
}
func Fn25201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, e, z, k, l, A, C, f, D, n, g, o, d, q, E, c i
	var h, F, r, G, s, t, H, w, K, x, L i
	var N, O, P, Q j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(y) {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *I(p.Add(a, v(u(e))+4))
	l = (l1*36 + 7) & -8
	if u(z-k) < u(l) {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = k + l
	f = k
c:
	if f != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	A = Fn52150(m, e, l)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = A
		goto c
	}
	return 0
d:
	D = *I(p.Add(a, v(u(l0))+8))
	if D == 0 {
		goto e
	}
	n = 0
	g = n
	o = n
f:
	d = f + g
	q = 16
	E = *I(p.Add(a, v(u(l0))+4))
	c = E + g
	h = c + q
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 1))) = b(F)
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = N
	r = 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 8))) = O
	G = 0
	*B(p.Add(a, u(h))) = b(G)
	s = 28
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 8))) = P
	t = 20
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 8))) = Q
	H = i(*B(p.Add(a, u(h))))
	if H != 1 {
		goto g
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = w
	*B(p.Add(a, u(h))) = b(w)
	K = *I(p.Add(a, u(c)))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, u(c))) = 0
g:
	x = o + 1
	L = *I(p.Add(a, v(u(l0))+8))
	if u(x) < u(L) {
		g = g + 36
		o = x
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = f
	goto a
}
func Fn25892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, d, e, f, o, q, r, g, h, s, c, k, t, w, l i
	var x, y, z, A i
	var B, C, D j
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 100 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if e == 0 {
		g = d
		goto c
	}
	B = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, v(u(l1))+60)) = 0
	f = l1 + 68
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*J(p.Add(a, u(b))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	Fn25896(m, b+16, l0, b, l1, 1, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l1+56 == b+16 {
		goto d
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(l1))+56)) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = D
d:
	r = *I(p.Add(a, u(l1)))
	g = r
c:
	if g != 102 {
		goto e
	}
	h = *I(p.Add(a, v(u(l1))+48))
	if h == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+44))
	c = s
	k = h << 2
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn25892(m, l0, t, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = k + -4
	if l != 0 {
		c = c + 4
		k = l
		goto f
	}
a:
	m.G0 = b + 32
	return
b:
	return
e:
	x = *I(p.Add(a, v(u(l1))+32))
	Fn25892(m, l0, x, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l1))+36))
	Fn25892(m, l0, z, l2, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, d, n, o, q, r, f, s, G, b, c, H, t, K, w, x i
	var L, N, O, g, h, k, y, z, A, C, D, l, E, P, Q, R i
	var S, T, e i
	var U j
	_ = R
	F = m.G0
	d = F - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if n == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	q = o << 2
	r = *I(p.Add(a, v(u(l2))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, v(u(l0))+56))
	b = G
	c = 0
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if H != s {
		goto a
	}
	if s != 2 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if w != x {
		goto h
	}
	if t == f {
		e = c
		goto b
	}
h:
	if t != x {
		goto a
	}
	if w != f {
		goto a
	}
	e = c
b:
	m.G0 = d + 16
	return e
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn25990(m, d+8, l2+4, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 8))) = U
	R = Fn25985(m, l0+52, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	T = *I(p.Add(a, v(u(l0))+60))
	e = T + -1
	goto b
a:
	E = c + 1
	if n != E {
		b = b + 20
		c = E
		goto f
	}
	goto c
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if L != f {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if N != o {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	g = 0
	if q == g {
		l = g
		goto e
	}
	h = O
	k = r
	y = q
i:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z != A {
		goto j
	}
	C = 1
	D = y + -1
	if D != 0 {
		h = h + C
		k = k + C
		y = D
		goto i
	}
	l = g
e:
	if l == 0 {
		e = c
		goto b
	}
	goto a
j:
	l = z - A
	goto e
d:
	return 0
}
func Fn26018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, h, t, w, x, k, f, y, d, z, c, A, l, B, C i
	var D, E, F, n, G, e, o, H, q, g, r, J i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	b = s + l2<<6
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if h == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+20))
	w = *I(p.Add(a, v(u(l0))+36))
	x = *I(p.Add(a, v(u(l0))+72))
	k = h << 2
	f = t
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = x + y*48
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if z != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if 63 < c {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(w+c*40)), 12, 4)))
	if A != 2 {
		goto a
	}
	if 64 <= u(c) {
		goto e
	}
	l = b + 40 + i(u(c)>>3)&536870908
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = i(j(B) | j(i(1)<<(uint(c)%32)))
a:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, v(u(b))+48)) = C | D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, v(u(b))+52)) = E | F
	n = k + -4
	if n != 0 {
		k = n
		f = f + 4
		goto d
	}
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, v(u(l0))+60))
	o = Fn25991(m, G, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = e
	*I(p.Add(a, v(u(b))+32)) = o
	if e < 1 {
		goto f
	}
	q = e + 1
	g = o
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l2
	r = q + -1
	if 1 < u(r) {
		q = r
		g = g + 4
		goto g
	}
f:
	return
e:
	Fn12960(m, 424179)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn26197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, r, e, y, z, A, s, C, D, E, F, t, G, w, H, b i
	var f, g, h, K, c, k, l, L, n i
	var N, o, O, d, q, P j
	_ = K
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	r = *I(p.Add(a, v(u(l0))+168))
	e = *I(p.Add(a, v(u(l0))+120))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	N = m.T0[z].(func(*base.Module, i) j)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	s = 160
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8964, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	if F == 3 {
		n = s
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+120))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	if G != 1 {
		goto d
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = w
	return w
c:
	return 0
a:
	return n
d:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	if H != 0 {
		goto e
	}
	o = N
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = o
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 107, 1))))
	d = o ^ O<<63
	b = x + -1
	if b != 0 {
		goto g
	}
	l = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	if l != b {
		goto b
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(r+b<<3)), 0, 8)))
	if d < P {
		goto b
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 301, 1))))
	if L != 1 {
		n = s
		goto a
	}
b:
	n = 0
	goto a
e:
	o = j(-9223372036854775807 - 1)
	goto f
g:
	f = 0
	g = b
i:
	h = i(u(g+f) >> 1)
	q = *J(p.Add(a, base.MemoryEA(m, v(u(r+h<<3)), 0, 8)))
	K = base.B2i32(d < q)
	if d < q {
		goto j
	}
	c = g
k:
	if d < q {
		goto l
	}
	k = h + 1
m:
	if u(k) < u(c) {
		f = k
		g = c
		goto i
	}
	l = c
	goto h
j:
	c = h
	goto k
l:
	k = f
	goto m
}
func Fn26231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, c, b, e, r, s, t, w, x, y, d, z, f, g, A, B i
	var C, k, D, E, F, G, h, j, H, J, K, l, n, o i
	q = m.G0
	c = q - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	e = *I(p.Add(a, v(u(l0))+56))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn16212(m, l1, r, l2, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != l1 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, b, l4, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = o
	if n == 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = o + 1
d:
	m.G0 = c + 16
	return
a:
	return
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = z
	g = d + 4
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 256, 4)))
	m.T0[B].(func(*base.Module, i, i))(m, f, l1-e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k != 0 {
		f = k
		g = g + 4
		goto e
	}
	D = *I(p.Add(a, v(u(b))+48))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, b, l4, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(d)))
	h = G
	j = d + 4
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 256, 4)))
	m.T0[J].(func(*base.Module, i, i))(m, h, e-l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if l != 0 {
		h = l
		j = j + 4
		goto f
	}
	n = E
	goto c
}
func Fn26739(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, C, b, D, E, k, d, e, l, n, c, F, o i
	var G, H, f, q, J, r, g, s, t, K, h, L, N, j, O, P i
	var Q, R, w, S, T, U, V, W, X, Y i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 488, 1))))
	if y != 0 {
		b = 0
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1024, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1168, 4)))
	b = base.B2i32(C == 0)
d:
	Fn26740(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 528, 4)))
	if k != 0 {
		goto e
	}
	t = b
f:
	if t&1 == 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	if K == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4)))
	if L == 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	if N != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 555, 1))))
	if O&16 != 0 {
		goto a
	}
	P = i(*B(p.Add(a, v(u(j))+497)))
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 40, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if j != U {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, v(u(l0))+376))
	Fn23141(m, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+376)) = 0
a:
	return
b:
	return
e:
	d = k
	e = b
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l == 0 {
		g = e
		goto h
	}
	n = e
	c = l
i:
	if b != 0 {
		goto j
	}
	f = 0
c:
	q = n & f
	Fn27423(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if r != 0 {
		n = q
		c = r
		goto i
	}
	g = q
h:
	s = *I(p.Add(a, u(d)))
	if s != 0 {
		d = s
		e = g
		goto g
	}
	t = g
	goto f
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	if o == 0 {
		f = 1
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 26, 1))))
	f = H
	goto c
}
func Fn27037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var P, b, r, s, Q, R, S, t, T, U, V, W, X, Y, j, e i
	var w, l, Z, x, aa, y, z, A, ab, ac, C, n, D, E, o, c i
	var q, d, F, G, H, J, f, g, K, L, ad, N, O, ae, af, h i
	_ = ae
	P = m.G0
	b = P - 544
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	h = 0
a:
	m.G0 = b + 544
	return h
e:
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	t = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, s, l1, l1+Q, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, u(l2)))
	if u(U) <= u(t) {
		h = r
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1434, 1))))
	if V&96 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l3
	*I(p.Add(a, v(u(b))+16)) = l5
	Fn52178(m, l4, 0, b+16)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		h = 1
		goto a
	}
b:
	return 0
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	j = 0
	e = -40
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	if l4 < l {
		goto d
	}
	if w+l <= l4 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	x = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+(l4-l)<<(uint(x)%32)+j<<(uint(x)%32))), 0, 4)))
	z = aa
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l3
	*I(p.Add(a, u(b))) = l5
	A = Fn9423(m, b+32, 512, z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	C = ac + 52
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if n == 0 {
		goto j
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 200, 4)))
	if A != 0 {
		goto k
	}
	N = 0
l:
	if N != 0 {
		C = n + 236
		goto i
	}
m:
	*I(p.Add(a, u(l2))) = t
	h = r
	goto a
n:
	z = 433701
	goto h
d:
	y = e + 4
	if y != 0 {
		j = w + j
		e = y
		goto g
	}
	goto n
j:
	O = 0
	ae = Fn24115(m, l0, l4, O, 1, b+32, O)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto m
k:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 1))))
	if E != 0 {
		goto o
	}
	K = D
	L = 0
p:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	N = L - ad
	goto l
o:
	o = b + 33
	c = D
	q = A + -1
	d = E
q:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != F {
		f = c
		g = d
		goto c
	}
	if F == 0 {
		f = c
		g = d
		goto c
	}
	if q == 0 {
		f = c
		g = d
		goto c
	}
	G = 1
	H = c + G
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if J != 0 {
		o = o + G
		c = H
		q = q + -1
		d = J
		goto q
	}
	f = H
	g = 0
c:
	K = f
	L = g & 255
	goto p
}
func Fn27118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, k, c, l, d, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, g, D, E, f, F, G, H, J, K, e i
	var L, N j
	h = m.G0
	b = h - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	c = Fn11138(m, b+16, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn11138(m, b+4, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = Fn46957(m, k, c, d, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(d)))
	Fn9058(m, A)
	a = m.M
e:
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < B {
		goto f
	}
	C = *I(p.Add(a, u(c)))
	Fn9058(m, C)
	a = m.M
f:
	g = 1
	if o != 0 {
		e = g
		goto b
	}
	D = Fn27119(m, l0, l1, l2, l5, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		e = g
		goto b
	}
	f = 1
	F = *I(p.Add(a, v(u(b))+28))
	G = Fn27082(m, l0, f, l3, l4, l5, F, 0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = f
		goto b
	}
	J = Fn27024(m, l0, l3, l4, 1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	w = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto g
	}
	y = *I(p.Add(a, u(c)))
	Fn9058(m, y)
	a = m.M
g:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
d:
	r = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto h
	}
	t = *I(p.Add(a, u(d)))
	Fn9058(m, t)
	a = m.M
h:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto c
}
func Fn27289(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var o, C, c, e, f, q, D, E, g, h, F, r, s, G, H, K i
	var L, N, O, P, t, Q, R, S, T, V, W, w i
	var x d
	var y, k, X, Y, Z, l, n, z, A j
	_, _ = L, N
	o = 0
	C = m.G0
	c = C - 560
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = o
	e = c + 544
	if base.F64_gt(l0, d(1e+18)) == o {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	*J(p.Add(a, u(e))) = 1000000000000000000
	f = 2
a:
	if f == 0 {
		goto e
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	t = 1
f:
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	S = Fn65639(m, l0, 1, 511, c+24, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+536)) = S
	V = Fn27278(m, R, 1, c+24, 2, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	w = t | V
g:
	m.G0 = c + 560
	return w
e:
	q = c + 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8)))
	*J(p.Add(a, v(u(c))+8)) = Y
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	g = c + 540
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	h = Fn65677(m, Z, l1, g)
	a = m.M
	if h != 0 {
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	r = F | base.I32_wrap_i64(j(v(l)>>63))
	*B(p.Add(a, v(u(l1))+28)) = b(r)
	if r != 0 {
		goto h
	}
	n = l
i:
	z = 1000
	A = base.I64_div_s(n, z)
	*U(p.Add(a, v(u(l1))+24)) = u(A)
	s = base.I32_wrap_i64(n - A*z)
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1436, 1))))
	if K&1 == 0 {
		goto j
	}
	L = Fn65695(m, l1, s, g)
	a = m.M
k:
	Fn27277(m, E, c+540)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(c))+540))
	if P == 0 {
		w = h
		goto g
	}
	t = h
	goto f
d:
	if base.F64_lt(l0, d(-1e+18)) != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
		*J(p.Add(a, u(e))) = -1000000000000000000
		f = 2
		goto a
	}
	if base.F64_gt(l0, d(0)) != 0 {
		goto l
	}
	x = base.F64_ceil(l0)
m:
	y = base.I64_trunc_sat_f64_s(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = y
	k = base.I64_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(base.F64_sub(l0, base.F64_convert_i64_s(y)), d(1e+09))))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = k
	if k < 1000000000 {
		goto n
	}
	*J(p.Add(a, v(u(e))+8)) = 999999999
	f = 0
	goto a
l:
	x = base.F64_floor(l0)
	goto m
n:
	if -1000000000 < k {
		goto o
	}
	*J(p.Add(a, v(u(e))+8)) = -999999999
o:
	f = 0
	goto a
c:
	goto k
h:
	n = 0 - l
	goto i
j:
	N = Fn65693(m, l1, s, g)
	a = m.M
	goto c
b:
	return 0
}
func Fn27652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, b, w, x, Q, y, R, S, T, j, l, d, z, n, U, A i
	var V, C, D, W, X, Y, Z, o, q, e, E, r, aa, F, ab, G i
	var H, ac, ad, J, ae, c, f, af, ag, s, g, K, t, ah, L, ai i
	var N, O, aj, ak, h i
	_ = aj
	P = m.G0
	b = P - 32
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if w != 0 {
		goto h
	}
	h = 1
b:
	m.G0 = b + 32
	return h
h:
	x = Fn64581(m, w, 1, b+28)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l2))+16))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if R != 0 {
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 52, 4)))
	j = 3702
	l = 0
	d = -40
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 4)))
	if j < n {
		goto d
	}
	if z+n <= j {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	A = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+(j-n)<<(uint(A)%32)+l<<(uint(A)%32))), 0, 4)))
	D = V
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = W
	Fn25222(m, l1, 1, 3702, D, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	h = 0
	goto b
a:
	return 0
c:
	f = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	s = f
	g = -40
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[5]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[6]))), 0, 4)))
	if c < t {
		goto e
	}
	if K+t <= c {
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	L = 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+(c-t)<<(uint(L)%32)+s<<(uint(L)%32))), 0, 4)))
	O = ai
n:
	aj = Fn24115(m, l1, c, f, f, O, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = f
	goto b
o:
	c = 4001
	goto c
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	o = 3701
	q = 0
	e = -40
q:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[5]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[6]))), 0, 4)))
	if o < r {
		goto f
	}
	if E+r <= o {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	F = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+(o-r)<<(uint(F)%32)+q<<(uint(F)%32))), 0, 4)))
	H = ab
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, v(u(b))+20)) = y + ad
	J = 1
	Fn25222(m, l1, J, 3701, H, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = J
	goto b
s:
	c = 4003
	goto c
i:
	switch x + 52 {
	case 0:
		goto s
	case 1:
		goto o
	case 2:
		c = 4002
		goto c
	default:
	}
	if x != 0 {
		goto p
	}
	goto l
t:
	D = 433701
	goto k
d:
	C = d + 4
	if C != 0 {
		l = z + l
		d = C
		goto j
	}
	goto t
u:
	H = 433701
	goto r
f:
	G = e + 4
	if G != 0 {
		q = E + q
		e = G
		goto q
	}
	goto u
g:
	O = 433701
	goto n
e:
	N = g + 4
	if N != 0 {
		s = K + s
		g = N
		goto m
	}
	goto g
	goto g
}
func Fn27681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, r, s, t, w, g, x, y, z, h, A, C, D, E, F i
	var G, e, H, J, j, K, L, N, l, n, O, o, P, Q, q, R i
	var S, f i
	_, _, _, _ = t, G, Q, R
	c = 0
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 17707657, 1))))
	if d == c {
		goto c
	}
	r = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708380, 1))))
	if s&255 == r {
		goto d
	}
c:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 17708380, 1))) = b(d)
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708381, 1))))
	if w != 1 {
		f = c
		goto b
	}
	if d != 0 {
		f = c
		goto b
	}
	g = 0
	*B(p.Add(a, k[17])) = b(g)
	*B(p.Add(a, k[18])) = b(g)
	Fn27682(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	return f
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if y != 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if z&1 == 0 {
		goto f
	}
e:
	h = 0
	Fn52178(m, 1192, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 1
g:
	R = 0
	S = i(*B(p.Add(a, k[19])))
	*B(p.Add(a, k[20])) = b(S)
	f = q
	goto b
a:
	return 0
f:
	C = *I(p.Add(a, v(u(l1))+v(k[21])))
	if C != 0 {
		D = 0
		E = 1
		*B(p.Add(a, k[19])) = b(E)
		return D
	}
	F = 0
	*B(p.Add(a, k[20])) = b(F)
	G = Fn9550(m, 17820852)
	a = m.M
	e = l1 + 5852
	H = Fn23149(m, e, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		l = 1
		goto h
	}
	j = Fn23151(m, e, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto i
	}
	L = 1
	*B(p.Add(a, k[19])) = b(L)
i:
	Fn23150(m, e, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = j
h:
	n = 17820852
	O = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if O&15 != 0 {
		goto j
	}
	o = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if P == o {
		goto k
	}
j:
	Q = Fn9547(m, n, 0)
	a = m.M
k:
	q = l
	goto g
}
func Fn27778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, d, c, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, e, D, E, F, f i
	var G j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if h&-2 != 2 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	c = Fn9646(m, b+20, 9359917)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 825, 1))))
	if l&128 != 0 {
		goto c
	}
	Fn15659(m, b+18, d, 859373, 23)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 1))))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
e:
	e = 1
	if y&e != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 859364
	Fn52178(m, 1227, 0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	f = e
f:
	m.G0 = b + 32
	return f
a:
	E = Fn27625(m, l0, l1, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = E
		goto f
	}
b:
	return 0
c:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto a
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
	goto a
d:
	o = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
}
func Fn27819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, g, r, h, s, t, d, w, x, y, z, e, A, k i
	var C, D, E, F, G, H, l, J, f, K, n, L i
	var N j
	o = 0
	q = m.G0
	c = q - 1056
	m.G0 = c
	g = 1024
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = r
	*I(p.Add(a, v(u(c))+12)) = c + 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	d = m.T0[t].(func(*base.Module, i, i) i)(m, h, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		f = 1
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = Fn52155(m, x, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = e
	if e != 0 {
		goto d
	}
	k = 0
	Fn52178(m, 1041, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 1
b:
	K = i(*B(p.Add(a, v(u(c))+28)))
	if K != 1 {
		goto e
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	L = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, L)
	a = m.M
e:
	m.G0 = c + 1056
	return f
c:
	f = E ^ 1
	goto b
a:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if H != 1 {
		goto f
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	J = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, J)
	a = m.M
f:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return 0
d:
	D = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = D
	E = Fn44916(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn28120(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, E, o, b, F, G, H, q, r, g, s, h, t i
	var J, w, c, K, L, N, x, y, j, z, A, k, O, B, d, P i
	var Q, R, C, D i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if e == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l == 0 {
		goto b
	}
	f = e
	n = l
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if o == 0 {
		goto f
	}
	b = o
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 392, 4)))
	m.T0[G].(func(*base.Module, i))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if q != 0 {
		b = q
		goto g
	}
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if r != 0 {
		f = f + 4
		n = r
		goto e
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if g == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if s == 0 {
		goto c
	}
	h = g
	t = s
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 140, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if w == 0 {
		goto i
	}
	c = w
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 392, 4)))
	m.T0[L].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if x != 0 {
		c = x
		goto j
	}
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if y != 0 {
		h = h + 4
		t = y
		goto h
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1684, 4)))
	if j == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if z == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(j))+4))
	k = A
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if B == 0 {
		goto l
	}
	d = B
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 392, 4)))
	m.T0[Q].(func(*base.Module, i))(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if C != 0 {
		d = C
		goto m
	}
l:
	D = k + 28
	if D != A+z*28 {
		k = D
		goto k
	}
d:
	return
a:
	return
}
func Fn28126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, w, e, x, y, z, f, c, A, g, B, C, D, b, r, E i
	var k, F, G, K, L, l, N, s, O, t i
	var d, n, o j
	q = m.G0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(w-e) < 1200 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 1200
	f = e
c:
	if f != 0 {
		goto d
	}
	return 0
b:
	x = Fn52150(m, l0, 1200)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = x
		goto c
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	c = Fn12388(m, f)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, v(u(l0))+4))
	if u(A-g) < 280 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = g + 280
	b = g
f:
	if b != 0 {
		goto g
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4))) = r
	return r
e:
	B = Fn52150(m, l0, 280)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = B
		goto f
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E+380)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 2))) = h(G)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = d
	*I(p.Add(a, v(u(b))+28)) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+45)), 0, 8))) = d
	base.MemoryFill(m, b+56, i(0), i(40))
	K = *I(p.Add(a, u(k)))
	L = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 2))) = h(L)
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = K
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 2))) = h(l)
	*I(p.Add(a, v(u(b))+160)) = l
	N = *I(p.Add(a, u(k)))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 2))) = h(l)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = o
	*J(p.Add(a, v(u(b))+128)) = o
	*I(p.Add(a, v(u(b))+156)) = N
	base.MemoryFill(m, b+168, i(0), i(108))
	s = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4))) = b
	*J(p.Add(a, v(u(c))+480)) = 0
	*I(p.Add(a, v(u(c))+16)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4))) = l3
	*I(p.Add(a, v(u(c))+524)) = l2
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+168)) = l4
	*I(p.Add(a, v(u(b))+48)) = -2
	O = *I(p.Add(a, v(u(b))+12))
	t = i(u(O) >> 1)
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+4)) = t
	return c
}
func Fn28541(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, q, r, c, e, s, t, w, x, y, z, f i
	var A, B, g, C, D, E, F, G, h, k, H, J, K, L, N i
	var O j
	_, _ = E, K
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, 275229, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = 0
c:
	c = l
d:
	if 4 < u(c) {
		goto e
	}
	e = c << 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 10834240, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 10834272, 4)))
	w = *I(p.Add(a, v(u(b))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, s, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = 1
	if y == 0 {
		c = c + f
		goto d
	}
	h = f
f:
	k = *I(p.Add(a, v(u(b))+8))
	if k == 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(b))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
g:
	m.G0 = b + 16
	return h
a:
	return 0
b:
	B = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g == 0 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
e:
	Fn64921(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = 0
	goto f
j:
	m.ExcPending = 0
	m.G0 = b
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
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28595(m *base.Module) {
	a := m.M
	var y, b, z, c, A, f, d, h, l, n, e, B, C, o, D, E i
	var q, g, r, s, t, F, G, w i
	var x, H j
	y = m.G0
	b = y - 32
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18366152, 4)))
	if z != 0 {
		goto b
	}
	c = Fn9013(m, 20, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = x
	f = 17904752
	d = 0
d:
	if d != 21 {
		e = f
		goto e
	}
	h = *I(p.Add(a, k[22]))
	if h < 2 {
		goto f
	}
	l = 17905004
g:
	if h != 0 {
		goto h
	}
	n = 17905004
i:
	e = n
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if C < 0 {
		goto j
	}
	o = e
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b + 12
	Fn28596(m, b+24, c, b+12, 9958345, b+20, b+19)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4))) = d
	w = d + 1
	if w != 34 {
		f = f + 12
		d = w
		goto d
	}
c:
	*I(p.Add(a, k[23])) = c
b:
	m.G0 = b + 32
	return
a:
	return
f:
	l = 17905172
	goto g
h:
	n = l
	goto i
j:
	o = B
	goto k
l:
	E = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if q == 0 {
		goto m
	}
	g = q
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, g, 16)
	a = m.M
	if r != 0 {
		g = r
		goto n
	}
m:
	s = *I(p.Add(a, u(c)))
	t = 0
	*I(p.Add(a, u(c))) = t
	if s == t {
		goto o
	}
	F = *I(p.Add(a, v(u(c))+4))
	Fn9018(m, s, F<<2)
	a = m.M
o:
	Fn9016(m, c)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn28778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, j, c, f, k, l, d, b, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, E, g i
	_, _, _, _, _, _, _ = n, q, s, w, y, A, D
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = j + c
	if u(f) <= u(h) {
		goto f
	}
	k = Fn28751(m, l1, f, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if k == 0 {
		goto d
	}
c:
	return
d:
	d = e
g:
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 25 < b {
		goto h
	}
	switch b + -10 {
	case 0:
		goto i
	case 1, 2:
		goto e
	case 3:
		goto j
	default:
	}
	if b == 0 {
		goto k
	}
e:
	A = Fn9813(m, l1, base.I32_extend8_s(b))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	g = d + 1
	if u(g) < u(e+c) {
		d = g
		goto g
	}
	goto c
f:
	if c == 0 {
		goto c
	}
	goto d
a:
	return
k:
	D = Fn28764(m, l1, 1077673, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	y = Fn28764(m, l1, 747609, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	w = Fn28764(m, l1, 238497, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	s = Fn28764(m, l1, 297997, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	if b == 26 {
		goto l
	}
	if b == 39 {
		goto m
	}
	if b != 92 {
		goto e
	}
	n = Fn28764(m, l1, 747388, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
m:
	q = Fn28764(m, l1, 1493093, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn28779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, w, o, q, c, e, r, x, z, A, C, y, D, E, F, d i
	var l, n, f, g, j, G, s i
	t = 0
	if l1 == 1 {
		s = t
		goto b
	}
	if l2 == 0 {
		s = t
		goto b
	}
	if l1 < 2 {
		f = l0
		g = l2
		j = l0
		goto a
	}
	if u(l5) < u(l3) {
		goto d
	}
	w = l3
e:
	if l5 != 0 {
		goto f
	}
	o = l3
g:
	if o == 0 {
		f = l0
		g = l2
		j = l0
		goto a
	}
	q = l0 + l1 + -1
	c = l0
	e = l2
	r = l0
h:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if x < 32 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	if z != 1 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(x)
	d = c + 1
i:
	if 2 < q-d {
		goto j
	}
	l = r
k:
	n = e + 1
	if u(q) <= u(d) {
		f = d
		g = n
		j = l
		goto a
	}
	if u(n) < u(l2+o) {
		c = d
		e = n
		r = l
		goto h
	}
	f = d
	g = n
	j = l
a:
	if u(l2+l3) <= u(g) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 3026478
m:
	s = f - l0
b:
	return s
d:
	w = l5
	goto e
f:
	o = w
	goto g
c:
	if q-c < 4 {
		f = c
		g = e
		j = r
		goto a
	}
	A = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(A)
	C = i(*B(p.Add(a, u(e))))
	y = 4
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(C)>>(uint(y)%32)))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(D)
	E = i(*B(p.Add(a, u(e))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E&15+i(k[24]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = c + y
	goto i
j:
	l = d
	goto k
l:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(G)
	goto m
}
func Fn29101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, l, n, y, e, z, o, c, A, d, f, g, h, j i
	var B, q, r, C, D, E, F, G, H, J, s, k, t i
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	if u(l1) <= u((x-l)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	n = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n
	y = *I(p.Add(a, v(u(l0))+4))
	e = Fn29118(m, n, l1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = e
	o = e + (y - l)
	*I(p.Add(a, v(u(b))+20)) = o
	*I(p.Add(a, v(u(b))+24)) = e + l1<<2
	*I(p.Add(a, v(u(b))+16)) = o
	c = b + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, v(u(l0))+4))
	g = A + (d - f)
	if d == f {
		goto d
	}
	h = d
	j = g
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = B
	q = 4
	r = h + q
	if r != f {
		h = r
		j = j + q
		goto e
	}
d:
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, v(u(l0))+4)) = d
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(c))+4)) = C
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = E
	*I(p.Add(a, v(u(c))+8)) = D
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(c))+12)) = F
	H = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = H
	s = *I(p.Add(a, v(u(b))+16))
	k = *I(p.Add(a, v(u(b))+20))
	if s == k {
		goto f
	}
	*I(p.Add(a, v(u(b))+20)) = k + (s-k+3)&-4
f:
	t = *I(p.Add(a, v(u(b))+12))
	if t == 0 {
		goto a
	}
	Fn9058(m, t)
	a = m.M
a:
	m.G0 = b + 32
	return
c:
	Fn29120(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn36540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, k, l, n, o, e, q, c, r, s, t, f, w, x i
	var y, z, A, g, B, C i
	var D j
	_, _ = s, z
	h = m.G0
	b = h - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto c
	}
	k = Fn16390(m, d, 20000, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844076
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	*J(p.Add(a, v(u(l0))+4)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = o
	e = Fn36599(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	c = 0
f:
	if u(e) <= u(c) {
		goto g
	}
	Fn36602(m, b+8, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn34728(m, l0+4, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 1
	goto f
d:
	g = Fn9036(m, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706668
	Fn9040(m, g, 9706680, 3542)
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
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn34986(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	f = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto h
g:
	m.G0 = b + 32
	return
	goto a
}
func Fn36549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, k, l, n, o, e, q, c, r, s, t, f, w, x i
	var y, z, A, g, B, C i
	var D j
	_, _ = s, z
	h = m.G0
	b = h - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto c
	}
	k = Fn16390(m, d, 20000, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844232
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	*J(p.Add(a, v(u(l0))+4)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = o
	e = Fn36606(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	c = 0
f:
	if u(e) <= u(c) {
		goto g
	}
	Fn36609(m, b+8, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn34734(m, l0+4, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = c + 1
	goto f
d:
	g = Fn9036(m, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706668
	Fn9040(m, g, 9706680, 3542)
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
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn35000(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	f = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto h
g:
	m.G0 = b + 32
	return
	goto a
}
func Fn37372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, P, d, b, c, g, Q, f, h, R, t, e, w, x, y, C i
	var z, D, S, T, k, U, E, A, V, F, l, G, W, n, H, X i
	var K, o, L, Y, B, q, Z, N, O, aa, ab, r i
	var ac, ad, ae, af j
	s = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c != b {
		goto d
	}
	f = b
e:
	if b == f {
		r = s
		goto a
	}
	if f != b {
		goto f
	}
	t = b
g:
	if t == b {
		r = s
		goto a
	}
	w = t
	y = f
	z = c
	e = w
	x = y
	C = z
h:
	if e == b {
		goto i
	}
	D = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ad
	S = Fn33583(m, C, e, x, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto j
	}
	r = 1
a:
	m.G0 = d + 16
	return r
d:
	g = c + 24
k:
	if g == b {
		goto l
	}
	Q = Fn29296(m, g, c)
	a = m.M
	if Q != 0 {
		g = g + 24
		goto k
	}
l:
	f = g
	goto e
f:
	h = f + 24
m:
	if h == b {
		goto n
	}
	R = Fn29296(m, h, f)
	a = m.M
	if R != 0 {
		h = h + 24
		goto m
	}
n:
	t = h
	goto g
i:
	A = b + -24
	V = m.G0
	F = 32
	l = V - F
	m.G0 = l
	G = l + 16
	Fn29839(m, c, G)
	a = m.M
	Fn29839(m, A, l)
	a = m.M
	W = Fn29840(m, G, l)
	a = m.M
	m.G0 = l + F
	if W == 0 {
		r = s
		goto a
	}
	if b == c {
		B = c
		goto c
	}
	n = A
o:
	if n == c {
		B = n
		goto c
	}
	H = n + -24
	X = m.G0
	K = 32
	o = X - K
	m.G0 = o
	L = o + 16
	Fn29839(m, H, L)
	a = m.M
	Fn29839(m, A, o)
	a = m.M
	Y = Fn29840(m, L, o)
	a = m.M
	m.G0 = o + K
	if Y != 0 {
		n = H
		goto o
	}
	B = n
c:
	if c != b {
		goto p
	}
	N = b
q:
	O = 8
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+O)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = af
	aa = Fn33583(m, B+-24, N, c, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	r = aa
	goto a
j:
	if e != b {
		goto r
	}
	E = b
s:
	w = E
	y = e
	z = x
	e = w
	x = y
	C = z
	goto h
b:
	return 0
r:
	k = e + 24
t:
	if k == b {
		goto u
	}
	U = Fn29296(m, k, e)
	a = m.M
	if U != 0 {
		k = k + 24
		goto t
	}
u:
	E = k
	goto s
p:
	q = c + 24
v:
	if q == b {
		goto w
	}
	Z = Fn29296(m, q, c)
	a = m.M
	if Z != 0 {
		q = q + 24
		goto v
	}
w:
	N = q
	goto q
}
func Fn38068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, n, d, o, q, r, s, t, w, x, y, z, e, f, A, g i
	var C, D, E, F, G, J, K, L, N, O, P, Q, R, S, T, j i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, k, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var c, az i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if l != 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if d == 70 {
		goto f
	}
	if d != 48 {
		goto g
	}
f:
	o = 1
	*B(p.Add(a, v(u(l1))+9)) = b(o)
h:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if s != 1 {
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+12))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 5, 1))))
	if w != 70 {
		goto i
	}
	x = 1
	*B(p.Add(a, v(u(l1))+9)) = b(x)
b:
	e = i(*B(p.Add(a, v(u(l0))+36)))
	f = *I(p.Add(a, v(u(l0))+28))
	if f != 1 {
		goto e
	}
	if e&1 != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	if g == 70 {
		goto j
	}
	if g != 48 {
		goto k
	}
j:
	C = 1
	*B(p.Add(a, v(u(l1))+9)) = b(C)
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	G = *I(p.Add(a, v(u(l0))+24))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F+J*20)), 8, 4)))
	L = Fn29384(m, l6, K+-24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 5, 1))))
	if P != 70 {
		goto m
	}
	Q = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Q)
a:
	aj = *I(p.Add(a, v(u(l0))+28))
	if aj != 4 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 2, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	al = 1
	*B(p.Add(a, v(u(l1))+9)) = b(al)
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ap = *I(p.Add(a, v(u(l0))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ao+aq*20)), 8, 4)))
	as = Fn29384(m, l6, ar+-24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if as == 0 {
		goto d
	}
	au = *I(p.Add(a, v(u(l1))+12))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 5, 1))))
	if av != 70 {
		goto q
	}
	aw = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aw)
d:
	c = 0
	*I(p.Add(a, u(l0))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	az = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = az
	return
g:
	q = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((q+-58)&255) {
		goto r
	}
	r = 49
	*B(p.Add(a, v(u(l1))+2)) = b(r)
r:
	goto h
i:
	y = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((y+-58)&255) {
		goto s
	}
	z = 48
	*B(p.Add(a, v(u(l1))+5)) = b(z)
s:
	goto b
e:
	if f == 2 {
		goto t
	}
	if e&1 == 0 {
		goto a
	}
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if j == 70 {
		goto u
	}
	if j != 48 {
		goto v
	}
u:
	U = 1
	*B(p.Add(a, v(u(l1))+9)) = b(U)
w:
	X = 0
	*B(p.Add(a, v(u(l0))+36)) = b(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Z = *I(p.Add(a, v(u(l0))+24))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Y+aa*20)), 8, 4)))
	ac = Fn29384(m, l6, ab+-24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac == 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l1))+12))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 3, 1))))
	if af != 70 {
		goto x
	}
	ag = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ag)
y:
	goto a
k:
	D = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((D+-58)&255) {
		goto z
	}
	E = 49
	*B(p.Add(a, v(u(l1))+2)) = b(E)
z:
	goto l
c:
	return
m:
	R = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((R+-58)&255) {
		goto A
	}
	S = 48
	*B(p.Add(a, v(u(l1))+5)) = b(S)
A:
	goto a
v:
	V = i(*B(p.Add(a, u(l1))))
	if 246 < u((V+-58)&255) {
		goto B
	}
	W = 49
	*B(p.Add(a, u(l1))) = b(W)
B:
	goto w
x:
	ah = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ah+-58)&255) {
		goto C
	}
	ai = 48
	*B(p.Add(a, v(u(l1))+3)) = b(ai)
C:
	goto y
o:
	am = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((am+-58)&255) {
		goto D
	}
	an = 49
	*B(p.Add(a, v(u(l1))+2)) = b(an)
D:
	goto p
q:
	ax = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((ax+-58)&255) {
		goto E
	}
	ay = 48
	*B(p.Add(a, v(u(l1))+5)) = b(ay)
E:
	goto d
}
func Fn38377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, n, d, o, q, r, s, t, w, x, y, z, e, f, A, g i
	var C, D, E, F, G, J, K, L, N, O, P, Q, R, S, T, j i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, k, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var c, az i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if l != 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if d == 70 {
		goto f
	}
	if d != 48 {
		goto g
	}
f:
	o = 1
	*B(p.Add(a, v(u(l1))+9)) = b(o)
h:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if s != 1 {
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+12))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 5, 1))))
	if w != 70 {
		goto i
	}
	x = 1
	*B(p.Add(a, v(u(l1))+9)) = b(x)
b:
	e = i(*B(p.Add(a, v(u(l0))+36)))
	f = *I(p.Add(a, v(u(l0))+28))
	if f != 1 {
		goto e
	}
	if e&1 != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	if g == 70 {
		goto j
	}
	if g != 48 {
		goto k
	}
j:
	C = 1
	*B(p.Add(a, v(u(l1))+9)) = b(C)
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	G = *I(p.Add(a, v(u(l0))+24))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F+J*20)), 8, 4)))
	L = Fn29337(m, l6, K+-24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 5, 1))))
	if P != 70 {
		goto m
	}
	Q = 1
	*B(p.Add(a, v(u(l1))+9)) = b(Q)
a:
	aj = *I(p.Add(a, v(u(l0))+28))
	if aj != 4 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 2, 1))))
	if k == 70 {
		goto n
	}
	if k != 48 {
		goto o
	}
n:
	al = 1
	*B(p.Add(a, v(u(l1))+9)) = b(al)
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ap = *I(p.Add(a, v(u(l0))+24))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ao+aq*20)), 8, 4)))
	as = Fn29337(m, l6, ar+-24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if as == 0 {
		goto d
	}
	au = *I(p.Add(a, v(u(l1))+12))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 5, 1))))
	if av != 70 {
		goto q
	}
	aw = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aw)
d:
	c = 0
	*I(p.Add(a, u(l0))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	az = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = az
	return
g:
	q = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((q+-58)&255) {
		goto r
	}
	r = 49
	*B(p.Add(a, v(u(l1))+2)) = b(r)
r:
	goto h
i:
	y = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((y+-58)&255) {
		goto s
	}
	z = 48
	*B(p.Add(a, v(u(l1))+5)) = b(z)
s:
	goto b
e:
	if f == 2 {
		goto t
	}
	if e&1 == 0 {
		goto a
	}
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if j == 70 {
		goto u
	}
	if j != 48 {
		goto v
	}
u:
	U = 1
	*B(p.Add(a, v(u(l1))+9)) = b(U)
w:
	X = 0
	*B(p.Add(a, v(u(l0))+36)) = b(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Z = *I(p.Add(a, v(u(l0))+24))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Y+aa*20)), 8, 4)))
	ac = Fn29337(m, l6, ab+-24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac == 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l1))+12))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 3, 1))))
	if af != 70 {
		goto x
	}
	ag = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ag)
y:
	goto a
k:
	D = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((D+-58)&255) {
		goto z
	}
	E = 49
	*B(p.Add(a, v(u(l1))+2)) = b(E)
z:
	goto l
c:
	return
m:
	R = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((R+-58)&255) {
		goto A
	}
	S = 48
	*B(p.Add(a, v(u(l1))+5)) = b(S)
A:
	goto a
v:
	V = i(*B(p.Add(a, u(l1))))
	if 246 < u((V+-58)&255) {
		goto B
	}
	W = 49
	*B(p.Add(a, u(l1))) = b(W)
B:
	goto w
x:
	ah = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ah+-58)&255) {
		goto C
	}
	ai = 48
	*B(p.Add(a, v(u(l1))+3)) = b(ai)
C:
	goto y
o:
	am = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((am+-58)&255) {
		goto D
	}
	an = 49
	*B(p.Add(a, v(u(l1))+2)) = b(an)
D:
	goto p
q:
	ax = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((ax+-58)&255) {
		goto E
	}
	ay = 48
	*B(p.Add(a, v(u(l1))+5)) = b(ay)
E:
	goto d
}
func Fn39417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, A, C, n, D, o, q, g, E, F, G i
	var H, h, r, s, J, K, L, t, w, j, N, O, x, y, P, Q i
	var z, R i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch A + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((E+-58)&255) {
		h = g
		r = d
		goto h
	}
	F = 50
	*B(p.Add(a, u(g))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l0))+20))
	h = G
	r = H
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((J+-58)&255) {
		t = s
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(h))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	t = L
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		y = j
		goto j
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	x = j | 2
	*I(p.Add(a, v(u(l0))+20)) = x
	y = x
j:
	if y == 7 {
		z = 1
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	z = Q
k:
	R = z & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn39441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, A, C, n, D, o, q, g, E, F, G i
	var H, h, r, s, J, K, L, t, w, j, N, O, x, y, P, Q i
	var z, R i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch A + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((E+-58)&255) {
		h = g
		r = d
		goto h
	}
	F = 50
	*B(p.Add(a, u(g))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l0))+20))
	h = G
	r = H
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((J+-58)&255) {
		t = s
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(h))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	t = L
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		y = j
		goto j
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	x = j | 2
	*I(p.Add(a, v(u(l0))+20)) = x
	y = x
j:
	if y == 7 {
		z = 1
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	z = Q
k:
	R = z & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn39549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, A, C, n, D, o, q, g, E, F, G i
	var H, h, r, s, J, K, L, t, w, j, N, O, x, y, P, Q i
	var z, R i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch A + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((E+-58)&255) {
		h = g
		r = d
		goto h
	}
	F = 50
	*B(p.Add(a, u(g))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l0))+20))
	h = G
	r = H
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((J+-58)&255) {
		t = s
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(h))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	t = L
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		y = j
		goto j
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	x = j | 2
	*I(p.Add(a, v(u(l0))+20)) = x
	y = x
j:
	if y == 7 {
		z = 1
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	z = Q
k:
	R = z & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn39573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, A, C, n, D, o, q, g, E, F, G i
	var H, h, r, s, J, K, L, t, w, j, N, O, x, y, P, Q i
	var z, R i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch A + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((E+-58)&255) {
		h = g
		r = d
		goto h
	}
	F = 50
	*B(p.Add(a, u(g))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, v(u(l0))+20))
	h = G
	r = H
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	if 246 < u((J+-58)&255) {
		t = s
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(h))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	t = L
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		y = j
		goto j
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	x = j | 2
	*I(p.Add(a, v(u(l0))+20)) = x
	y = x
j:
	if y == 7 {
		z = 1
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	z = Q
k:
	R = z & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if C == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn39793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var g, a, e, d, f, h, k, l, n, o, q, r, s i
	var t, w, c, x j
	_, _ = o, r
	g = m.G0
	a = g - 112
	m.G0 = a
	e = 16
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l6+e)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = t
	d = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = d
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l6)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 8))) = w
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	*I(p.Add(b, v(u(a))+40)) = d
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = d
	f = Fn40032(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, l2+24, l2, a+88, 1, l3, a+4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn40031(m, l0, a+4, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn29799(m, a+4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = a + 112
	return f
a:
	return 0
b:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+4)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn39798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var g, a, e, d, f, h, k, l, n, o, q, r, s i
	var t, w, c, x j
	_, _ = o, r
	g = m.G0
	a = g - 112
	m.G0 = a
	e = 16
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l6+e)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = t
	d = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = d
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l6)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 8))) = w
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	*I(p.Add(b, v(u(a))+40)) = d
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = d
	f = Fn40049(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, l2+24, l2, a+88, 1, l3, a+4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn40031(m, l0, a+4, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn29799(m, a+4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = a + 112
	return f
a:
	return 0
b:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+4)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn39837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var g, a, e, d, f, h, k, l, n, o, q, r, s i
	var t, w, c, x j
	_, _ = o, r
	g = m.G0
	a = g - 112
	m.G0 = a
	e = 16
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l6+e)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = t
	d = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = d
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l6)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 8))) = w
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	*I(p.Add(b, v(u(a))+40)) = d
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = d
	f = Fn40032(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, l2+24, l2, a+88, 1, l3, a+4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn40031(m, l0, a+4, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn29799(m, a+4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = a + 112
	return f
a:
	return 0
b:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+4)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn39842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var g, a, e, d, f, h, k, l, n, o, q, r, s i
	var t, w, c, x j
	_, _ = o, r
	g = m.G0
	a = g - 112
	m.G0 = a
	e = 16
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l6+e)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 8))) = t
	d = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4))) = d
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l6)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 8))) = w
	c = 9221120237041090560
	*J(p.Add(b, v(u(a))+56)) = c
	*J(p.Add(b, v(u(a))+48)) = c
	*I(p.Add(b, v(u(a))+40)) = d
	*J(p.Add(b, v(u(a))+32)) = c
	*J(p.Add(b, v(u(a))+24)) = c
	*I(p.Add(b, v(u(a))+16)) = d
	f = Fn40049(m, l0, l1, l2, l3, l4, l5, l6, a+64, a+40, a+e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	*I(p.Add(b, v(u(a))+12)) = 0
	*J(p.Add(b, v(u(a))+4)) = 0
	Fn40030(m, l5, l2+24, l2, a+88, 1, l3, a+4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn40031(m, l0, a+4, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	r = Fn29799(m, a+4)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = a + 112
	return f
a:
	return 0
b:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn29799(m, a+4)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn40703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, ag, ah, k, ai, c, aj, y, z, o, A, ak, al, am, an, ao i
	var C, q, ap, e, aq, E, F, r, G, ar, as, at, au, av, s, aw i
	var ax, ay, g, H, az, aA, aB, h, aC, aD, aE, j, aF, f, aG, J i
	var K, t, L, aH, aI, aJ, aK, aL, w, N, O, x, P, Q, R i
	var aM, aN, S, aO, aP, T, aQ, aR, aS, aT, aU, aV, U, aW, aX, V d
	var W, aY, aZ, a0, a1, a2, X, Y, a3, Z, a4, a5, a6, a7, l, aa d
	var a8, a9, ba, bb, ab, ac, bc, ad, bd, be, bf, bg, n, ae d
	switch l2 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = af
a:
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	S = base.F64_sub(aM, aN)
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	T = base.F64_sub(aO, aP)
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 80, 8))) = base.F64_add(base.F64_mul(S, S), base.F64_mul(T, T))
	ai = m.G0
	c = ai - 32
	m.G0 = c
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aj != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l1))+12))
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = aQ
	aR = *D(p.Add(a, v(u(y))+8))
	*D(p.Add(a, v(u(c))+16)) = aR
	z = l1 + 16
	o = 0
r:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 8)))
	*D(p.Add(a, v(u(c))+8)) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(A+-16)), 0, 8)))
	*D(p.Add(a, u(c))) = aT
	ak = Fn29651(m, c+16, c)
	a = m.M
	if ak == 0 {
		goto c
	}
	al = *I(p.Add(a, u(l1)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 68, 4)))
	if u(am) <= u(o) {
		goto c
	}
	Fn30872(m, z)
	a = m.M
	o = o + 1
	goto r
q:
	ah = Fn40605(m, l0)
	a = m.M
	k = ah
	goto a
p:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = ag
	goto a
s:
	aU = *D(p.Add(a, u(l3)))
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	U = base.F64_sub(aU, aV)
	aW = *D(p.Add(a, v(u(l3))+8))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	V = base.F64_sub(aW, aX)
	W = base.F64_add(base.F64_mul(U, U), base.F64_mul(V, V))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 136, 8))) = W
	aY = *D(p.Add(a, v(u(l3))+80))
	if base.F64_lt(aY, W) == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(l1))+12))
	ap = m.G0
	e = ap - 32
	m.G0 = e
	aq = i(*B(p.Add(a, v(u(l1))+32)))
	if aq != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l1))+12))
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aZ
	a0 = *D(p.Add(a, v(u(E))+8))
	*D(p.Add(a, v(u(e))+16)) = a0
	F = l1 + 16
	r = 0
u:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(G+-8)), 0, 8)))
	*D(p.Add(a, v(u(e))+8)) = a1
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(G+-16)), 0, 8)))
	*D(p.Add(a, u(e))) = a2
	ar = Fn29651(m, e+16, e)
	a = m.M
	if ar == 0 {
		goto e
	}
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 68, 4)))
	if u(at) <= u(r) {
		goto e
	}
	Fn30872(m, F)
	a = m.M
	r = r + 1
	goto u
b:
	ao = *I(p.Add(a, v(u(l1))+16))
	m.G0 = c + 32
	C = ao + -24
	goto s
c:
	an = 1
	*B(p.Add(a, v(u(l1))+32)) = b(an)
	goto b
f:
	*I(p.Add(a, v(u(l3))+88)) = R
	return
g:
	if x != 0 {
		goto v
	}
	P = 2
w:
	*I(p.Add(a, v(u(l3))+32)) = P
	if x != 0 {
		goto x
	}
	Q = 1
y:
	R = Q
	goto f
h:
	O = 4
	*I(p.Add(a, v(u(l3))+32)) = O
	R = O
	goto f
t:
	switch l2 + -1 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = az
i:
	switch l2 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = aC
j:
	aF = m.G0
	f = aF - 32
	m.G0 = f
	aG = i(*B(p.Add(a, v(u(l1))+32)))
	if aG != 0 {
		goto k
	}
	J = *I(p.Add(a, v(u(l1))+12))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = a8
	a9 = *D(p.Add(a, v(u(J))+8))
	*D(p.Add(a, v(u(f))+16)) = a9
	K = l1 + 16
	t = 0
D:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(L+-8)), 0, 8)))
	*D(p.Add(a, v(u(f))+8)) = ba
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(L+-16)), 0, 8)))
	*D(p.Add(a, u(f))) = bb
	aH = Fn29651(m, f+16, f)
	a = m.M
	if aH == 0 {
		goto l
	}
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 68, 4)))
	if u(aJ) <= u(t) {
		goto l
	}
	Fn30872(m, K)
	a = m.M
	t = t + 1
	goto D
E:
	switch l2 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = aw
m:
	X = d(0)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	Z = *D(p.Add(a, v(u(g))+8))
	if base.F64_ne(a3, Z) != 0 {
		goto H
	}
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	if base.F64_eq(a4, Y) != 0 {
		l = X
		goto n
	}
H:
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	if base.F64_ne(a5, Z) != 0 {
		goto I
	}
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	if base.F64_eq(a6, Y) != 0 {
		l = X
		goto n
	}
I:
	a7 = Fn30740(m, q, s, g)
	a = m.M
	l = a7
n:
	aa = d(0)
	H = base.F64_gt(l, aa)
	if H|base.F64_lt(l, aa) != 1 {
		goto h
	}
	x = H
	goto g
d:
	av = *I(p.Add(a, v(u(l1))+16))
	m.G0 = e + 32
	s = av + -24
	goto E
e:
	au = 1
	*B(p.Add(a, v(u(l1))+32)) = b(au)
	goto d
G:
	ay = Fn40605(m, l0)
	a = m.M
	g = ay
	goto m
F:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = ax
	goto m
A:
	aB = Fn40605(m, l0)
	a = m.M
	h = aB
	goto i
z:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = aA
	goto i
C:
	aE = Fn40605(m, l0)
	a = m.M
	j = aE
	goto j
B:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = aD
	goto j
J:
	ab = d(0)
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	ad = *D(p.Add(a, v(u(w))+8))
	if base.F64_ne(bc, ad) != 0 {
		goto K
	}
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(bd, ac) != 0 {
		n = ab
		goto o
	}
K:
	be = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_ne(be, ad) != 0 {
		goto L
	}
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	if base.F64_eq(bf, ac) != 0 {
		n = ab
		goto o
	}
L:
	bg = Fn30740(m, h, j, w)
	a = m.M
	n = bg
o:
	ae = d(0)
	N = base.F64_lt(n, ae)
	if base.F64_gt(n, ae)|N == 1 {
		x = N
		goto g
	}
	goto h
k:
	aL = *I(p.Add(a, v(u(l1))+16))
	m.G0 = f + 32
	w = aL + -24
	goto J
l:
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
	goto k
v:
	P = 1
	goto w
x:
	Q = 2
	goto y
}
func Fn42208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, e, aH, aI, O, ae, bh, B, af, bi, t, C, aJ, bj, E, ag i
	var bk, bl, F, ah, bm, bn, G, ai, bo, bp, aj, aK, aL, P, H, Q i
	var aM, R, ak, al, aN, aO, S, I, T i
	var bq, aP, U, br, bs, am, an, aQ, ao, aR, aS, aT, aU, aV, aW, bt d
	var y, ap, z, aq, aX, ar, aY, as, bu, aZ, a0, bv, bw, f, bx, V d
	var W, by, bz, bA, bB, w, at, X, au, q, bC, a1, k, r, l, av d
	var n, a2, a3, bD, bE, a4, a5, aw, c, bF, Y, Z, bG, bH, bI, bJ d
	var s, bK, aa, ab, bL, bM, bN, bO, x, o, bP, ac, ad, bQ, bR, bS d
	var bT, b, A, K, bU, bV, bW, L, bX, ax, g, a6, bY, ay, a7, a8 d
	var az, aA, a9, aB, ba, aC, bZ, bb, b0, b1, b2, b3, N, b4, aD, h d
	var aE, bc, bd, aF, be, aG, bf j
	bg = m.G0
	e = bg - 32
	m.G0 = e
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	U = base.F64_div(bq, aP)
	if base.F64_le(base.F64_abs(U), d(2.623395162778)) == 0 {
		goto o
	}
	br = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	am = base.F64_div(base.F64_sub(br, bs), aP)
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_add(am, am)
	*D(p.Add(a, u(e))) = base.F64_add(U, U)
	aH = l0 + 112
	aI = e + 24
	an = d(0)
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	ao = Fn11986(m, aQ)
	a = m.M
	aR = *D(p.Add(a, u(e)))
	aS = Fn41795(m, aR)
	a = m.M
	aT = base.F64_mul(base.F64_add(ao, ao), aS)
	aU = Fn11987(m, aQ)
	a = m.M
	aV = Fn41796(m, aR)
	a = m.M
	aW = base.F64_mul(base.F64_mul(aU, d(-2)), aV)
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 8)))
	ae = 32
	ap = bt
	aq = an
	ar = an
	as = an
	O = ae
	y = ap
	z = aq
	aX = ar
	aY = as
p:
	if O == -8 {
		goto q
	}
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(aH+O)), 0, 8)))
	ae = O + -8
	ap = base.F64_add(base.F64_add(base.F64_mul(base.F64_neg(aW), z), base.F64_sub(base.F64_mul(aT, y), aY)), bu)
	aq = base.F64_add(base.F64_sub(base.F64_mul(aW, y), aX), base.F64_mul(aT, z))
	ar = z
	as = y
	O = ae
	y = ap
	z = aq
	aX = ar
	aY = as
	goto p
i:
	m.G0 = e + 32
	return
o:
	bf = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = bf
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bf
	goto i
r:
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = base.F64_add(am, bv)
	bh = m.G0
	B = bh - 16
	m.G0 = B
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto s
	}
	if u(af) < 1045430272 {
		w = f
		goto c
	}
	bx = Fn11985(m, f, d(0), 0)
	a = m.M
	w = bx
c:
	m.G0 = B + 16
	at = base.F64_add(U, bw)
	X = base.F64_copysign(d(0.5), at)
	au = base.F64_abs(at)
	aE = base.I64_reinterpret_f64(au)
	if 4649454526309335039 < v(aE) {
		goto t
	}
	q = Fn41793(m, au)
	a = m.M
	if 4607182418800017407 < v(aE) {
		goto u
	}
	if v(aE) < 4490088828488384512 {
		a1 = at
		goto j
	}
	k = base.F64_mul(X, base.F64_sub(base.F64_add(q, q), base.F64_div(base.F64_mul(q, q), base.F64_add(q, d(1)))))
k:
	bc = base.I64_reinterpret_f64(k)
	t = base.I32_wrap_i64(j(v(bc)>>32)) & 2147483647
	if u(t) < 1141899264 {
		goto v
	}
	if base.F64_ne(k, k) != 0 {
		aw = k
		goto h
	}
	c = base.F64_copysign(d(1.5707963267948966), k)
l:
	bj = m.G0
	E = bj - 16
	m.G0 = E
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto w
	}
	if u(ag) < 1044816030 {
		s = d(1)
		goto d
	}
	bF = Fn11982(m, c, d(0))
	a = m.M
	s = bF
d:
	m.G0 = E + 16
	bl = m.G0
	F = bl - 16
	m.G0 = F
	ah = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ah) {
		goto x
	}
	if u(ah) < 1044816030 {
		x = d(1)
		goto e
	}
	bK = Fn11982(m, f, d(0))
	a = m.M
	x = bK
e:
	m.G0 = F + 16
	o = base.F64_mul(w, s)
	bn = m.G0
	G = bn - 16
	m.G0 = G
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		goto y
	}
	if u(ai) < 1045430272 {
		b = c
		goto f
	}
	bP = Fn11985(m, c, d(0), 0)
	a = m.M
	b = bP
f:
	m.G0 = G + 16
	A = base.F64_mul(x, s)
	K = Fn33775(m, b, A)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto z
	}
	if base.F64_eq(K, K)&base.F64_eq(o, o) != 0 {
		goto A
	}
	g = base.F64_add(o, K)
a:
	*D(p.Add(a, v(u(e))+8)) = g
	aM = l0 + 16
	a6 = d(0)
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 40, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	a7 = base.F64_add(ay, ay)
	a8 = Fn11986(m, a7)
	a = m.M
	ak = 32
	aA = bY
	aB = a6
	aC = a6
	R = ak
	az = aA
	a9 = aB
	ba = aC
B:
	if R == -8 {
		goto C
	}
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(aM+R)), 0, 8)))
	bb = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(a8, a8), az), ba), bZ)
	ak = R + -8
	aA = bb
	aB = bb
	aC = az
	R = ak
	az = aA
	a9 = aB
	ba = aC
	goto B
q:
	aZ = base.F64_mul(aU, aS)
	a0 = base.F64_mul(ao, aV)
	*D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = base.F64_sub(base.F64_mul(aZ, y), base.F64_mul(a0, z))
	*D(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = base.F64_add(base.F64_mul(aZ, z), base.F64_mul(a0, y))
	bv = *D(p.Add(a, u(aI)))
	goto r
s:
	if !(u(af) < 2146435072) {
		w = base.F64_sub(f, f)
		goto c
	}
	bi = Fn11984(m, f, B)
	a = m.M
	V = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	W = *D(p.Add(a, u(B)))
	switch bi & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	by = Fn11985(m, W, V, 1)
	a = m.M
	w = by
	goto c
F:
	bB = Fn11982(m, W, V)
	a = m.M
	w = base.F64_neg(bB)
	goto c
E:
	bA = Fn11985(m, W, V, 1)
	a = m.M
	w = base.F64_neg(bA)
	goto c
D:
	bz = Fn11982(m, W, V)
	a = m.M
	w = bz
	goto c
j:
	k = a1
	goto k
t:
	bC = Fn41794(m, au)
	a = m.M
	a1 = base.F64_mul(base.F64_add(X, X), bC)
	goto j
u:
	k = base.F64_mul(X, base.F64_add(q, base.F64_div(q, base.F64_add(q, d(1)))))
	goto k
h:
	c = aw
	goto l
v:
	if 1071382527 < u(t) {
		goto G
	}
	if 1044381696 <= u(t) {
		l = k
		C = -1
		goto g
	}
	aw = k
	goto h
g:
	av = base.F64_mul(l, l)
	n = base.F64_mul(av, av)
	a2 = base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	a3 = base.F64_mul(av, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(t) {
		goto H
	}
	c = base.F64_sub(l, base.F64_mul(l, base.F64_add(a2, a3)))
	goto l
G:
	r = base.F64_abs(k)
	if 1072889855 < u(t) {
		goto I
	}
	if 1072037887 < u(t) {
		goto J
	}
	l = base.F64_div(base.F64_add(base.F64_add(r, r), d(-1)), base.F64_add(r, d(2)))
	C = 0
	goto g
I:
	if 1073971199 < u(t) {
		goto K
	}
	l = base.F64_div(base.F64_add(r, d(-1.5)), base.F64_add(base.F64_mul(r, d(1.5)), d(1)))
	C = 2
	goto g
J:
	l = base.F64_div(base.F64_add(r, d(-1)), base.F64_add(r, d(1)))
	C = 1
	goto g
K:
	l = base.F64_div(d(-1), r)
	C = 3
	goto g
H:
	aJ = C << 3
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 9826080, 8)))
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 9826112, 8)))
	a4 = base.F64_sub(bD, base.F64_sub(base.F64_sub(base.F64_mul(l, base.F64_add(a2, a3)), bE), l))
	if bc < 0 {
		goto L
	}
	a5 = a4
M:
	aw = a5
	goto h
L:
	a5 = base.F64_neg(a4)
	goto M
w:
	if !(u(ag) < 2146435072) {
		s = base.F64_sub(c, c)
		goto d
	}
	bk = Fn11984(m, c, E)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	Z = *D(p.Add(a, u(E)))
	switch bk & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bG = Fn11982(m, Z, Y)
	a = m.M
	s = bG
	goto d
P:
	bJ = Fn11985(m, Z, Y, 1)
	a = m.M
	s = bJ
	goto d
O:
	bI = Fn11982(m, Z, Y)
	a = m.M
	s = base.F64_neg(bI)
	goto d
N:
	bH = Fn11985(m, Z, Y, 1)
	a = m.M
	s = base.F64_neg(bH)
	goto d
x:
	if !(u(ah) < 2146435072) {
		x = base.F64_sub(f, f)
		goto e
	}
	bm = Fn11984(m, f, F)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	ab = *D(p.Add(a, u(F)))
	switch bm & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	bL = Fn11982(m, ab, aa)
	a = m.M
	x = bL
	goto e
S:
	bO = Fn11985(m, ab, aa, 1)
	a = m.M
	x = bO
	goto e
R:
	bN = Fn11982(m, ab, aa)
	a = m.M
	x = base.F64_neg(bN)
	goto e
Q:
	bM = Fn11985(m, ab, aa, 1)
	a = m.M
	x = base.F64_neg(bM)
	goto e
y:
	if !(u(ai) < 2146435072) {
		b = base.F64_sub(c, c)
		goto f
	}
	bo = Fn11984(m, c, G)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ad = *D(p.Add(a, u(G)))
	switch bo & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	bQ = Fn11985(m, ad, ac, 1)
	a = m.M
	b = bQ
	goto f
V:
	bT = Fn11982(m, ad, ac)
	a = m.M
	b = base.F64_neg(bT)
	goto f
U:
	bS = Fn11985(m, ad, ac, 1)
	a = m.M
	b = base.F64_neg(bS)
	goto f
T:
	bR = Fn11982(m, ad, ac)
	a = m.M
	b = bR
	goto f
z:
	return
A:
	bd = base.I64_reinterpret_f64(K)
	aj = base.I32_wrap_i64(j(v(bd) >> 32))
	aK = base.I32_wrap_i64(bd)
	if aj+-1072693248|aK == 0 {
		bU = Fn11980(m, o)
		a = m.M
		g = bU
		goto a
	}
	aL = i(u(aj)>>30) & 2
	aF = base.I64_reinterpret_f64(o)
	P = aL | base.I32_wrap_i64(j(v(aF)>>63))
	H = base.I32_wrap_i64(j(v(aF)>>32)) & 2147483647
	if H|base.I32_wrap_i64(aF) != 0 {
		goto W
	}
	switch P {
	default:
		ax = o
	case 2:
		goto X
	case 3:
		goto Y
	}
m:
	g = ax
	goto a
W:
	Q = aj & 2147483647
	if Q|aK != 0 {
		goto Z
	}
	g = base.F64_copysign(d(1.5707963267948966), o)
	goto a
Y:
	g = d(-3.141592653589793)
	goto a
X:
	g = d(3.141592653589793)
	goto a
Z:
	if Q != 2146435072 {
		goto aa
	}
	if H == 2146435072 {
		bV = *D(p.Add(a, base.MemoryEA(m, v(u(P<<3)), 9826144, 8)))
		g = bV
		goto a
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(P<<3)), 9826176, 8)))
	ax = bX
	goto m
aa:
	if H == 2146435072 {
		goto ab
	}
	if u(H) <= u(Q+67108864) {
		goto ac
	}
ab:
	g = base.F64_copysign(d(1.5707963267948966), o)
	goto a
ac:
	if aL == 0 {
		goto ad
	}
	if u(H+67108864) < u(Q) {
		L = d(0)
		goto ae
	}
ad:
	bW = Fn11980(m, base.F64_abs(base.F64_div(o, K)))
	a = m.M
	L = bW
ae:
	switch P {
	default:
		ax = L
		goto m
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
	}
	g = base.F64_add(base.F64_add(L, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ag:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(L, d(-1.2246467991473532e-16)))
	goto a
af:
	g = base.F64_neg(L)
	goto a
ah:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(base.F64_mul(a9, b0), ay)
	if base.F64_eq(A, A)&base.F64_eq(b, b) != 0 {
		goto ai
	}
	h = base.F64_add(b, A)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = h
	goto i
C:
	b0 = Fn11987(m, a7)
	a = m.M
	goto ah
ai:
	be = base.I64_reinterpret_f64(A)
	al = base.I32_wrap_i64(j(v(be) >> 32))
	aN = base.I32_wrap_i64(be)
	if al+-1072693248|aN == 0 {
		b1 = Fn11980(m, b)
		a = m.M
		h = b1
		goto b
	}
	aO = i(u(al)>>30) & 2
	aG = base.I64_reinterpret_f64(b)
	S = aO | base.I32_wrap_i64(j(v(aG)>>63))
	I = base.I32_wrap_i64(j(v(aG)>>32)) & 2147483647
	if I|base.I32_wrap_i64(aG) != 0 {
		goto aj
	}
	switch S {
	default:
		aD = b
	case 2:
		goto ak
	case 3:
		goto al
	}
n:
	h = aD
	goto b
aj:
	T = al & 2147483647
	if T|aN != 0 {
		goto am
	}
	h = base.F64_copysign(d(1.5707963267948966), b)
	goto b
al:
	h = d(-3.141592653589793)
	goto b
ak:
	h = d(3.141592653589793)
	goto b
am:
	if T != 2146435072 {
		goto an
	}
	if I == 2146435072 {
		b2 = *D(p.Add(a, base.MemoryEA(m, v(u(S<<3)), 9826144, 8)))
		h = b2
		goto b
	}
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(S<<3)), 9826176, 8)))
	aD = b4
	goto n
an:
	if I == 2146435072 {
		goto ao
	}
	if u(I) <= u(T+67108864) {
		goto ap
	}
ao:
	h = base.F64_copysign(d(1.5707963267948966), b)
	goto b
ap:
	if aO == 0 {
		goto aq
	}
	if u(I+67108864) < u(T) {
		N = d(0)
		goto ar
	}
aq:
	b3 = Fn11980(m, base.F64_abs(base.F64_div(b, A)))
	a = m.M
	N = b3
ar:
	switch S {
	default:
		aD = N
		goto n
	case 1:
		goto as
	case 2:
		goto at
	case 3:
	}
	h = base.F64_add(base.F64_add(N, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
at:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(N, d(-1.2246467991473532e-16)))
	goto b
as:
	h = base.F64_neg(N)
	goto b
}
func Fn42322(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var ae, k, q, t, N, E, af, w, F, ag, r, x, O, P, y, ah i
	var ai, aj, ak, al i
	var Q, g, l, b, G, c, R, S, am, an, T, U, H, z, h, ao d
	var A, B, ap, aq, ar, as, s, V, at, n, o, e, K, f, W, X d
	var au, av, Y, Z, L, C, aa, ab d
	var ac, ad, aw j
	_, _ = ak, al
	ae = m.G0
	k = ae - 32
	m.G0 = k
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ac = base.I64_reinterpret_f64(g)
	q = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(q) < 1141899264 {
		goto i
	}
	if base.F64_ne(g, g) != 0 {
		H = g
		goto d
	}
	z = base.F64_copysign(d(1.5707963267948966), g)
f:
	E = 15
	h = base.F64_sub(d(1.5707963267948966), base.F64_add(z, z))
j:
	af = m.G0
	w = af - 16
	m.G0 = w
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto k
	}
	if u(F) < 1045430272 {
		s = h
		goto a
	}
	ao = Fn11985(m, h, d(0), 0)
	a = m.M
	s = ao
a:
	m.G0 = w + 16
	V = base.F64_mul(Q, s)
	at = Fn9793(m, base.F64_div(base.F64_sub(d(1), V), base.F64_add(V, d(1))), base.F64_mul(Q, d(0.5)))
	a = m.M
	n = base.F64_mul(g, at)
	ad = base.I64_reinterpret_f64(n)
	r = base.I32_wrap_i64(j(v(ad)>>32)) & 2147483647
	if u(r) < 1141899264 {
		goto l
	}
	if base.F64_ne(n, n) != 0 {
		L = n
		goto e
	}
	C = base.F64_copysign(d(1.5707963267948966), n)
g:
	aa = base.F64_sub(base.F64_sub(d(1.5707963267948966), base.F64_add(C, C)), h)
	ab = base.F64_add(h, aa)
	if base.F64_gt(base.F64_abs(aa), d(1e-10)) == 0 {
		goto m
	}
	P = E + -1
	if P != 0 {
		E = P
		h = ab
		goto j
	}
n:
	y = Fn41819(m, k+16, -18)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = 330712481860
	*I(p.Add(a, v(u(k))+4)) = 560526
	*I(p.Add(a, u(k))) = 248113
	Fn41820(m, y, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = H
	goto f
i:
	if 1071382527 < u(q) {
		goto p
	}
	if 1044381696 <= u(q) {
		b = g
		t = -1
		goto b
	}
	H = g
	goto d
b:
	G = base.F64_mul(b, b)
	c = base.F64_mul(G, G)
	R = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	S = base.F64_mul(G, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(q) {
		goto q
	}
	z = base.F64_sub(b, base.F64_mul(b, base.F64_add(R, S)))
	goto f
p:
	l = base.F64_abs(g)
	if 1072889855 < u(q) {
		goto r
	}
	if 1072037887 < u(q) {
		goto s
	}
	b = base.F64_div(base.F64_add(base.F64_add(l, l), d(-1)), base.F64_add(l, d(2)))
	t = 0
	goto b
r:
	if 1073971199 < u(q) {
		goto t
	}
	b = base.F64_div(base.F64_add(l, d(-1.5)), base.F64_add(base.F64_mul(l, d(1.5)), d(1)))
	t = 2
	goto b
s:
	b = base.F64_div(base.F64_add(l, d(-1)), base.F64_add(l, d(1)))
	t = 1
	goto b
t:
	b = base.F64_div(d(-1), l)
	t = 3
	goto b
q:
	N = t << 3
	am = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 9826080, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 9826112, 8)))
	T = base.F64_sub(am, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(R, S)), an), b))
	if ac < 0 {
		goto u
	}
	U = T
v:
	H = U
	goto d
u:
	U = base.F64_neg(T)
	goto v
w:
	m.G0 = k + 32
	return ab
m:
	if 0 < E {
		goto w
	}
	goto n
k:
	if !(u(F) < 2146435072) {
		s = base.F64_sub(h, h)
		goto a
	}
	ag = Fn11984(m, h, w)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	B = *D(p.Add(a, u(w)))
	switch ag & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	ap = Fn11985(m, B, A, 1)
	a = m.M
	s = ap
	goto a
z:
	as = Fn11982(m, B, A)
	a = m.M
	s = base.F64_neg(as)
	goto a
y:
	ar = Fn11985(m, B, A, 1)
	a = m.M
	s = base.F64_neg(ar)
	goto a
x:
	aq = Fn11982(m, B, A)
	a = m.M
	s = aq
	goto a
e:
	C = L
	goto g
l:
	if 1071382527 < u(r) {
		goto A
	}
	if 1044381696 <= u(r) {
		e = n
		x = -1
		goto c
	}
	L = n
	goto e
c:
	K = base.F64_mul(e, e)
	f = base.F64_mul(K, K)
	W = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	X = base.F64_mul(K, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(r) {
		goto B
	}
	C = base.F64_sub(e, base.F64_mul(e, base.F64_add(W, X)))
	goto g
A:
	o = base.F64_abs(n)
	if 1072889855 < u(r) {
		goto C
	}
	if 1072037887 < u(r) {
		goto D
	}
	e = base.F64_div(base.F64_add(base.F64_add(o, o), d(-1)), base.F64_add(o, d(2)))
	x = 0
	goto c
C:
	if 1073971199 < u(r) {
		goto E
	}
	e = base.F64_div(base.F64_add(o, d(-1.5)), base.F64_add(base.F64_mul(o, d(1.5)), d(1)))
	x = 2
	goto c
D:
	e = base.F64_div(base.F64_add(o, d(-1)), base.F64_add(o, d(1)))
	x = 1
	goto c
E:
	e = base.F64_div(d(-1), o)
	x = 3
	goto c
B:
	O = x << 3
	au = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 9826080, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 9826112, 8)))
	Y = base.F64_sub(au, base.F64_sub(base.F64_sub(base.F64_mul(e, base.F64_add(W, X)), av), e))
	if ad < 0 {
		goto F
	}
	Z = Y
G:
	L = Z
	goto e
F:
	Z = base.F64_neg(Y)
	goto G
h:
	return d(0)
o:
	aj = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 10891920
	ak = Fn8971(m, y+8)
	a = m.M
	al = Fn8959(m, y)
	a = m.M
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto h
}
func Fn43250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, s, t, w, x, y, z, A, C, E, F, G, H, J, K, L i
	var N, O, P, Q, R, S, f, T, g, h, U, c, V, W, j, k i
	var X, Y, Z, aa, l, ab, n, o, ac, e, ad, ae, q i
	var af, ag, ah, ai d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	switch r {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if L != 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((N+-58)&255) {
		goto g
	}
	O = 48
	*B(p.Add(a, u(l1))) = b(O)
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R != 2 {
		k = 1
		goto h
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	g = T + -24
	h = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	af = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = af
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(c))) = ag
	V = Fn29370(m, c+8, c)
	a = m.M
	if V == h {
		j = h
		goto i
	}
	W = Fn29440(m, f, g)
	a = m.M
	j = W
i:
	m.G0 = c + 16
	k = j ^ 1
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	n = ab + -24
	o = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(e))) = ai
	ad = Fn29370(m, e+8, e)
	a = m.M
	if ad == o {
		q = o
		goto j
	}
	ae = Fn29440(m, l, n)
	a = m.M
	q = ae
j:
	m.G0 = e + 16
	if k&q != 1 {
		goto a
	}
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 2 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if H != 0 {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((J+-58)&255) {
		goto a
	}
	K = 48
	*B(p.Add(a, u(l1))) = b(K)
	return
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 2 {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if y != 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((z+-58)&255) {
		goto b
	}
	A = 48
	*B(p.Add(a, u(l1))) = b(A)
	goto b
c:
	return
}
func Fn43251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, s, t, w, x, y, z, A, C, E, F, G, H, J, K, L i
	var N, O, P, Q, R, S, f, T, g, h, U, c, V, W, j, k i
	var X, Y, Z, aa, l, ab, n, o, ac, e, ad, ae, q i
	var af, ag, ah, ai d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	switch r {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	goto a
d:
	L = *I(p.Add(a, v(u(l2))+88))
	if L != 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((N+-58)&255) {
		goto g
	}
	O = 48
	*B(p.Add(a, u(l1))) = b(O)
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R != 2 {
		k = 1
		goto h
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	g = T + -24
	h = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	af = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = af
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(c))) = ag
	V = Fn29370(m, c+8, c)
	a = m.M
	if V == h {
		j = h
		goto i
	}
	W = Fn29440(m, f, g)
	a = m.M
	j = W
i:
	m.G0 = c + 16
	k = j ^ 1
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	n = ab + -24
	o = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(e))) = ai
	ad = Fn29370(m, e+8, e)
	a = m.M
	if ad == o {
		q = o
		goto j
	}
	ae = Fn29440(m, l, n)
	a = m.M
	q = ae
j:
	m.G0 = e + 16
	if k&q != 1 {
		goto a
	}
	goto b
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 2 {
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if H != 0 {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((J+-58)&255) {
		goto a
	}
	K = 48
	*B(p.Add(a, u(l1))) = b(K)
	return
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 2 {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if y != 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 245 < u((z+-58)&255) {
		goto b
	}
	A = 48
	*B(p.Add(a, u(l1))) = b(A)
	goto b
c:
	return
}
func Fn43633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, c, g, e, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H i
	var K, L j
	_, _ = r, A
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn15194(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 8))) = 0
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4))) = e
	h = Fn9478(m, l1)
	a = m.M
	k = Fn9639(m, c+8, l1, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9639(m, k, 1550077, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9478(m, l4)
	a = m.M
	r = Fn9639(m, n, l4, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15195(m, d, c+12, d+15)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = i(*S(p.Add(a, v(u(c))+159)))
	if -1 < D {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+148))
	F = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, E, F&2147483647)
	a = m.M
c:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+148)), 0, 8))) = L
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4))) = G
	H = 1
	*B(p.Add(a, v(u(c))+164)) = b(H)
	*I(p.Add(a, v(u(c))+160)) = l4
	m.G0 = d + 16
	return c
b:
	return 0
a:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 159, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(c))+148))
	z = *I(p.Add(a, v(u(c))+156))
	Fn9018(m, y, z&2147483647)
	a = m.M
d:
	A = Fn15197(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn43965(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, r, s, t, f, w, x, y, z, A, C, D, g, h, E i
	var F, k, l, n, G, H, J, K, c, L, N, O, d, P, Q, R i
	var o, b i
	e = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i, j) i)(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if f == -1 {
		goto e
	}
	w = Fn52168(m, f, 0, 0, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		b = e
		goto b
	}
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380704, 1))))
	if y != 1 {
		goto c
	}
	z = 0
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380706, 1))))
	if A&1 == z {
		goto c
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18380716, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380723, 1))))
	if g < C {
		goto f
	}
	h = g
g:
	if h == 0 {
		goto c
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18380728, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if k < E {
		goto h
	}
	l = k
i:
	if l == 0 {
		goto c
	}
	n = 1
	G = Fn43960(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		b = n
		goto b
	}
	J = Fn43962(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	b = n
b:
	return b
a:
	return 0
d:
	o = 0
	*I(p.Add(a, v(u(l0))+120)) = o
	b = o
	goto b
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if c == 0 {
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+172)) = 0
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if d == 0 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+176)) = 0
	goto d
f:
	h = D
	goto g
h:
	l = F
	goto i
}
func Fn43967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, r, h, j, e, k, f, d, c, s, l, g, n, o, t, w i
	if u(2147483638-l1) < u(l2) {
		goto e
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	r = *I(p.Add(a, u(l0)))
	if 1073741810 < u(l1) {
		f = 2147483639
		goto f
	}
	h = l2 + l1
	j = l1 << 1
	if u(j) < u(h) {
		goto g
	}
	e = j
h:
	if u(e) < 11 {
		goto i
	}
	k = e | 7 + 1
j:
	f = k
f:
	if q < 0 {
		goto k
	}
	d = l0
l:
	c = Fn9012(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	base.MemoryCopy(m, c, d, l4)
b:
	if l6 == 0 {
		goto c
	}
	if l6 == 0 {
		goto c
	}
	base.MemoryCopy(m, c+l4, l7, l6)
c:
	l = l5 + l4
	g = l3 - l
	if l3 == l {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, c+l4+l6, d+l4+l5, g)
d:
	n = l1 + 1
	if n == 11 {
		goto m
	}
	Fn9018(m, d, n)
	a = m.M
m:
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, v(u(l0))+8)) = f | -2147483648
	o = l6 + l4 + g
	*I(p.Add(a, v(u(l0))+4)) = o
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))) = b(t)
	return
e:
	Fn20479(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = h
	goto h
i:
	k = 11
	goto j
k:
	d = r
	goto l
a:
	return
}
func Fn44052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, L, e, N, g, O, s, P, Q, n, R, S, t, f, T, w i
	var x, V, W, y, X, z, Y, o, A, Z, C, D, E, q, F, aa i
	var d, l, ab, G, ac, ad, r, ae, af i
	var K j
	_, _, _, _ = Q, R, ad, ae
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if L != 3 {
		goto c
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = e
	*I(p.Add(a, v(u(c))+588)) = e
	*B(p.Add(a, v(u(c))+76)) = b(e)
	*H(p.Add(a, v(u(c))+68)) = h(e)
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = K
	*I(p.Add(a, v(u(c))+72)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = e
c:
	N = 0
	*B(p.Add(a, v(u(l0))+v(k[25]))) = b(N)
	g = l1 + 4
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if O&15 != 0 {
		goto d
	}
	s = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if P == s {
		goto e
	}
d:
	Q = Fn9547(m, g, 0)
	a = m.M
e:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1060, 1))) = b(n)
	*B(p.Add(a, v(u(l1))+36)) = b(n)
	*I(p.Add(a, v(u(l1))+32)) = n
	R = Fn9550(m, g)
	a = m.M
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8412, 1))))
	if S != 1 {
		goto b
	}
	t = 1
	f = 0
f:
	if t&1 == 0 {
		goto g
	}
	T = *I(p.Add(a, v(u(l1))+v(k[26])))
	w = *I(p.Add(a, v(u(l1))+v(k[27])))
	if w < 0 {
		goto h
	}
	x = w
i:
	y = x
j:
	if u(y) <= u(f) {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l1))+v(k[28]))))
	if X != 1 {
		goto k
	}
	z = 0
	Y = *I(p.Add(a, v(u(l1))+v(k[26])))
	o = *I(p.Add(a, v(u(l1))+v(k[27])))
	if o < z {
		goto l
	}
	A = o
m:
	if u(A) <= u(f) {
		d = z
		goto a
	}
	Z = *I(p.Add(a, v(u(l1))+v(k[29])))
	if o < 0 {
		goto n
	}
	C = l1 + 8272
o:
	F = C
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F+f<<2)), 0, 4)))
	d = aa
a:
	l = d + 4
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ab&15 != 0 {
		goto q
	}
	G = 0
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(G), base.Ui32(i(10))))
	if ac == G {
		goto r
	}
q:
	ad = Fn9547(m, l, 0)
	a = m.M
r:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1060, 1))) = b(r)
	*B(p.Add(a, v(u(d))+36)) = b(r)
	*I(p.Add(a, v(u(d))+32)) = r
	ae = Fn9550(m, l)
	a = m.M
	af = i(*B(p.Add(a, v(u(l1))+v(k[28]))))
	t = af
	f = f + 1
	goto f
b:
	return
g:
	V = *I(p.Add(a, v(u(l1))+v(k[30])))
	W = *I(p.Add(a, v(u(l1))+v(k[31])))
	y = (V - W) >> 2
	goto j
h:
	x = T
	goto i
k:
	D = 0
	E = *I(p.Add(a, v(u(l1))+v(k[30])))
	q = *I(p.Add(a, v(u(l1))+v(k[31])))
	if E == q {
		d = D
		goto a
	}
	if u((E-q)>>2) <= u(f) {
		d = D
		goto a
	}
	F = q
	goto p
l:
	A = Y
	goto m
n:
	C = Z
	goto o
}
func Fn44176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, l, n, o, q, c, r, s, t, w, d, x, y, z, A i
	var C, e, D, E, F, G, K, L, N, O, P, Q, R, f, S, T i
	var U, V j
	_, _, _, _, _ = n, E, N, Q, S
	g = m.G0
	b = g - 1520
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	n = Fn25475(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+168))
	c = Fn45684(m, b+28, l1, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 1))))
	if s != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 928, 4))) = 512
	*I(p.Add(a, v(u(b))+20)) = b + 928
	U = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = U
	t = Fn45687(m, c, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	d = 0
	Fn45662(m, l1, 1, 9, d, d, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 4117
d:
	S = Fn45685(m, c)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		m.G0 = b + 1520
		return f
	}
b:
	return 0
a:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn45685(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto b
c:
	y = *I(p.Add(a, v(u(l0))+168))
	Fn26107(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+92))
	C = *I(p.Add(a, v(u(l0))+120))
	e = Fn44168(m, b+928, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn52175(m, b+928, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	K = i(*H(p.Add(a, base.MemoryEA(m, 0, 256032, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 2))) = h(K)
	L = *I(p.Add(a, k[32]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = L
	N = Fn52175(m, b+928, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = G
	goto d
	goto b
}
func Fn44926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, q, r, c, E, d, e, F, s, G, t, w, x, f, y i
	var b, H, z, K, A, B, C, g, D, h, k, L, l i
	var N, O j
	_ = E
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = n + 52
	if o == q {
		goto b
	}
	r = l0 + 44
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	E = base.B2i32(c < 0)
	d = o
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if c < 0 {
		goto d
	}
	s = c
e:
	if s < e {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if c < 0 {
		goto f
	}
	t = r
g:
	w = t + e<<2 + -4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == 0 {
		goto a
	}
	f = x
	y = w
h:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	b = Fn9012(m, 32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = O + -1
	*J(p.Add(a, v(u(b))+16)) = N
	*I(p.Add(a, v(u(b))+8)) = e
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = b
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(b))) = z
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if B != 0 {
		f = B
		y = A + 16
		goto h
	}
a:
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto j
	}
	g = C
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if D != 0 {
		g = D
		goto k
	}
	l = g
l:
	if l != q {
		d = l
		goto c
	}
b:
	return
d:
	s = F
	goto e
f:
	t = G
	goto g
i:
	return
j:
	h = d
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if h != L {
		h = k
		goto m
	}
	l = k
	goto l
}
func Fn44941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, n, o, z, e, A, q, c, B, d, f, g, h, j i
	var C, r, s, D, k, E, F, G, H, J, K, t, l, w i
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, u(l0)))
	if u(l1) <= u((y-n)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	o = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = o
	z = *I(p.Add(a, v(u(l0))+4))
	e = Fn44944(m, o, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = e
	q = e + (z - n)
	*I(p.Add(a, v(u(b))+20)) = q
	*I(p.Add(a, v(u(b))+24)) = e + l1<<2
	*I(p.Add(a, v(u(b))+16)) = q
	c = b + 12
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, v(u(l0))+4))
	g = B + (d - f)
	if d == f {
		k = d
		goto d
	}
	h = d
	j = g
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = C
	r = 4
	s = h + r
	if s != f {
		h = s
		j = j + r
		goto e
	}
	D = *I(p.Add(a, u(l0)))
	k = D
d:
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(c))+4)) = k
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = F
	*I(p.Add(a, v(u(c))+8)) = E
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = H
	*I(p.Add(a, v(u(c))+12)) = G
	J = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = J
	t = *I(p.Add(a, v(u(b))+16))
	l = *I(p.Add(a, v(u(b))+20))
	if t == l {
		goto f
	}
	*I(p.Add(a, v(u(b))+20)) = l + (t-l+3)&-4
f:
	w = *I(p.Add(a, v(u(b))+12))
	if w == 0 {
		goto a
	}
	Fn9058(m, w)
	a = m.M
a:
	m.G0 = b + 32
	return
c:
	Fn44946(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn44960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, s, t, d, c, w, x, y, z, A, e, f, C, g i
	var l, D, E, F, n i
	var G, K, L, N, O, P, Q j
	_, _, _ = x, z, E
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch o {
	case 0:
		goto b
	case 1, 3:
		goto c
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
		n = 0
	}
g:
	return n
a:
	return 9
f:
	E = 0
	F = i(*H(p.Add(a, base.MemoryEA(m, 0, 968952, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 2))) = h(F)
	P = *J(p.Add(a, k[35]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = P
	Q = *J(p.Add(a, k[36]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = Q
	n = 17
	goto g
c:
	e = Fn65738(m, l1, l2, 1028868)
	a = m.M
	f = l2 + e
	C = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(C)
	g = 1
	l = f + g
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 8, 8)))
	D = Fn65654(m, O, l, 10)
	a = m.M
	return e - l + D + g
d:
	z = 0
	A = i(*H(p.Add(a, base.MemoryEA(m, 0, 791124, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 2))) = h(A)
	N = *J(p.Add(a, k[34]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = N
	goto a
e:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 982844, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+15)), 0, 4))) = y
	K = *J(p.Add(a, k[37]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = K
	L = *J(p.Add(a, k[38]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = L
	return 18
b:
	q = 0
	r = i(*H(p.Add(a, base.MemoryEA(m, 0, 1003787, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 2))) = h(r)
	G = *J(p.Add(a, k[33]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = G
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if s == q {
		goto a
	}
	t = 58
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 2))) = h(t)
	d = l0 + 24
	c = Fn9478(m, d)
	a = m.M
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, l2+10, d, c)
h:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+c+10)), 0, 1))) = b(w)
	return c + 11
}
func Fn45002(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F, G j
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn45010(m, a+20)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if e < 0 {
		goto c
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 4))) = f
	E = *J(p.Add(b, v(u(a))+20))
	*J(p.Add(b, v(u(a))+8)) = E
d:
	Fn45013(m, l0, a, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	y = i(*S(p.Add(b, v(u(a))+19)))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(b, v(u(a))+8))
	A = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, z, A&2147483647)
	b = m.M
f:
	B = i(*S(p.Add(b, v(u(a))+31)))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(b, v(u(a))+20))
	D = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, C, D&2147483647)
	b = m.M
g:
	m.G0 = a + 32
	return
a:
	return
b:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	t = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(b, v(u(a))+20))
	x = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, w, x&2147483647)
	b = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
c:
	g = *I(p.Add(b, v(u(a))+20))
	h = *I(p.Add(b, v(u(a))+24))
	Fn7948(m, a+8, g, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto d
e:
	n = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < o {
		goto i
	}
	q = *I(p.Add(b, v(u(a))+8))
	r = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, q, r&2147483647)
	b = m.M
i:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto b
}
func Fn45171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, f, o, q, r, s, g, t, e, h, w, x i
	var y, j, z, A, C, D, E, F, G, H i
	_, _, _ = o, A, F
	k = m.G0
	c = k - 32
	m.G0 = c
	l = m.G1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+468)), 0, 1))))
	if n != 0 {
		goto d
	}
	d = m.G1
	f = d + 456
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	*I(p.Add(a, u(f))) = d + 460
	o = Fn9051(m, 18842, 0, 1024)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d+468)), 0, 1))) = b(r)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	s = m.G1
	g = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	Fn45182(m, c+24, s+456, g, 9958345, c+20, c+19)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if h != 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = base.AtomicLoad32_8u(m, w, i(0))
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+16))
	j = 1
	z = 0
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(j)))
	C = *I(p.Add(a, v(u(l0))+32))
	D = base.AtomicLoad32_8u(m, C, z)
	if D != j {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+16))
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), base.Ui32(i(1))))
c:
	m.G0 = c + 32
	return l0
b:
	return 0
a:
	H = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = H + 1
	goto c
e:
	if h < 0 {
		goto c
	}
	goto a
f:
	Fn45183(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn45216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, h, f, n, o, q, r, c, s, e, t, w, x, y, z i
	var k, A, B, d, C, D, E, F, G, H, g, K i
	var L j
	_, _ = A, K
	l = m.G0
	b = l - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1660, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	if f == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == h {
		goto b
	}
c:
	c = Fn52706(m, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	if c != 0 {
		goto d
	}
	k = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	A = Fn43787(m, l1+176, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto b
	}
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	m.T0[E].(func(*base.Module, i))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *I(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	if g == 0 {
		goto f
	}
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
f:
	m.G0 = b + 16
	return
a:
	return
d:
	e = Fn9012(m, 16)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
		*I(p.Add(a, u(e))) = 11014928
		*J(p.Add(a, v(u(e))+4)) = 0
		k = e
		goto e
	}
	w = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn45495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, d, e, f, A, g, B, h, l, C, D, E, n, o, q i
	var F, G, k, K, L, N, O, P, Q, R, S, T, r, U, V, s i
	var W, X, Y, Z, t, w, aa, x, y, c i
	var ab j
	_ = S
	z = m.G0
	b = z - 3072
	m.G0 = b
	d = 3
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 444, 4)))
	if 63 < u(f) {
		c = d
		goto b
	}
	ab = *J(p.Add(a, v(u(e))+256))
	if j(v(ab)>>(uint(base.I64_extend_i32_u(f))%64))&1 == 0 {
		c = d
		goto b
	}
	A = *I(p.Add(a, v(u(e))+120))
	g = A + f*112
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if B == 0 {
		goto c
	}
	h = 16
	l = 0
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+h)), 0, 2))))
	n = E + -1
	o = n * 20
	q = C + o
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G+n<<2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	if u(K) < u(F) {
		c = d
		goto b
	}
	L = Fn11009(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l1))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+o)), 4, 4)))
	Q = *I(p.Add(a, u(k)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, k, L, P, 15060140)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = l + 1
	U = *I(p.Add(a, v(u(g))+12))
	if u(r) < u(U) {
		h = h + 24
		l = r
		goto d
	}
c:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn16211(m, b, V, s, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l2))+4))
	Z = *I(p.Add(a, v(u(l2))+56))
	t = 0
	w = Fn14721(m, Y, Z, t, b, -1, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	x = 1
f:
	if w == 120 {
		goto g
	}
	y = x
h:
	c = y
b:
	m.G0 = b + 3072
	return c
a:
	return 0
e:
	x = 3
	goto f
g:
	y = 2
	goto h
}
func Fn45510(m *base.Module, l0 int32) int32 {
	var H u
	a := m.M
	var K, t, b, c, L, w, N, O, P, x, Q, f, R, S, T, l i
	var n, V, W, y, X, z, d, Y, o, Z, A, aa, ab, ac, ad, ae i
	var af, ag, ah, e, ai, aj, ak, C, q, g, al, am, an, D i
	var r, ao, ap, aq, s, h, E, ar, as, F, G, at j
	_, _, _, _, _, _, _, _, _, _, _, _ = O, Q, S, W, ab, af, ai, aj, ak, al, am, an
	K = m.G0
	t = 16
	b = K - t
	m.G0 = b
	c = l0 + t
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if L&15 != 0 {
		goto c
	}
	w = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if N == w {
		goto d
	}
c:
	O = Fn9547(m, c, 0)
	a = m.M
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	x = -4
	if u(x) < u(P+x) {
		goto e
	}
	Q = Fn9550(m, c)
	a = m.M
f:
	D = 0
g:
	m.G0 = b + 16
	return D
e:
	f = l0 + 44
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if R != 0 {
		goto h
	}
	S = Fn9521(m, f, -1)
	a = m.M
i:
	y = *I(p.Add(a, v(u(l0))+100))
	if 2 < u(y+-1) {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 14770564, 4)))
	z = y
	d = X
j:
	if u(z) < 2 {
		goto k
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	o = Y + 3128
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if Z&15 != 0 {
		goto l
	}
	A = 0
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(A), base.Ui32(i(10))))
	if aa == A {
		goto m
	}
l:
	ab = Fn9547(m, o, 0)
	a = m.M
m:
	ac = *I(p.Add(a, v(u(l0))+4))
	Fn24131(m, ac, 1053)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto n
	}
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn9550(m, ae+3128)
	a = m.M
k:
	ag = base.B2i32(d != 1)
	r = base.I64_extend_i32_u(i(1000000000) << (uint(ag) % 32))
	ah = m.G0
	e = ah - 16
	m.G0 = e
	if r != -2 {
		goto o
	}
	ai = 0
	ao = *J(p.Add(a, k[39]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = ao
	ap = *J(p.Add(a, k[40]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ap
p:
	m.G0 = e + 16
	ak = Fn9520(m, f, c, b)
	a = m.M
	if d != 1 {
		goto q
	}
	C = -1
r:
	if d != 0 {
		goto s
	}
	q = 0
t:
	g = *I(p.Add(a, v(u(l0))+100))
	al = base.B2i32(2 < u(g+-1))
	if 2 < u(g+-1) {
		goto u
	}
	if q == 0 {
		goto b
	}
u:
	if 2 < u(g+-1) {
		goto a
	}
	z = g
	d = q
	goto j
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if T == 0 {
		goto v
	}
	l = l0 + 52
w:
	H++
	if H&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != V {
		goto w
	}
	W = Fn9368(m, l, 2147483647)
	a = m.M
v:
	goto i
a:
	an = Fn9550(m, c)
	a = m.M
	goto f
b:
	am = Fn9550(m, c)
	a = m.M
	D = 1
	goto g
n:
	return 0
o:
	aj = Fn9092(m, 0, e)
	a = m.M
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	s = 10000000
	h = 100
	E = base.I64_div_u_s(r, h)
	ar = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))))
	as = base.I64_div_u_s(ar, h)
	F = aq*s + E + as
	G = base.I64_div_u_s(F, s)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = G
	at = (F-G*s)*h + (r - E*h)
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(at)
	goto p
q:
	C = -2
	goto r
s:
	q = C + d
	goto t
	goto b
}
func Fn45599(m *base.Module, l0 int32) {
	var E u
	a := m.M
	var g, q, d, r, F, s, G, t, w, c, H, K, L, N, O, P i
	var x, Q, R, y, T, f, e, V, z, h, A, j, W, X, C, k i
	var D, l, n, Y, o i
	_, _ = L, X
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == q {
		goto b
	}
	d = q + -20
c:
	r = d + 16
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if F != 1 {
		goto d
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = s
	*B(p.Add(a, u(r))) = b(s)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, G)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
d:
	if d+-12 != g {
		d = d + -32
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+16)) = g
	t = *I(p.Add(a, u(l0)))
	w = l0 + 4
	if t == w {
		goto e
	}
	c = t
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 180, 4)))
	L = Fn9559(m, K+4, 0)
	a = m.M
	N = *I(p.Add(a, v(u(c))+28))
	O = *I(p.Add(a, v(u(c))+16))
	P = i(*S(p.Add(a, v(u(c))+27)))
	if P < 0 {
		goto g
	}
	x = c + 16
h:
	Fn44816(m, N, l0+12, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	R = *I(p.Add(a, v(u(c))+28))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 180, 4)))
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(T)
	f = y + 4
j:
	E++
	if E&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	z = 0
	h = e & 2147483647
	if h == 1 {
		goto k
	}
	A = e + -1
l:
	if h == 2147483647 {
		goto m
	}
	j = A
n:
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(e), base.Ui32(j)))
	if e != W {
		goto j
	}
	if j != 0 {
		goto a
	}
	if V != 0 {
		goto o
	}
	if -1 < e {
		goto a
	}
o:
	X = Fn9368(m, f, h)
	a = m.M
a:
	C = *I(p.Add(a, v(u(c))+4))
	if C == 0 {
		goto p
	}
	k = C
q:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if D != 0 {
		k = D
		goto q
	}
	o = k
r:
	if o != w {
		c = o
		goto f
	}
e:
	return
g:
	x = O
	goto h
i:
	return
k:
	A = z
	goto l
m:
	j = z
	goto n
p:
	l = c
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != Y {
		l = n
		goto s
	}
	o = n
	goto r
}
func Fn45687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, k, q, r, l, s, e, f, c, n, g, t, w, x, y i
	var z, A, C, D, h, E, F, G, d i
	var H j
	o = m.G0
	b = o - 16
	m.G0 = b
	k = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 1))))
	if q != 0 {
		d = k
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+888))
	if r != 0 {
		goto c
	}
	d = 0
a:
	m.G0 = b + 16
	return d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l == 0 {
		d = k
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	e = l<<2 + -4
	f = s
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, v(u(l0))+888))
	g = Fn9646(m, b+4, 9359917)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c&233258047 == 0 {
		goto e
	}
	w = Fn15645(m, n, c, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if w != c {
		h = 0
		goto g
	}
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 824, 4)))
	h = base.B2i32(D&c != 0)
g:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, F, G&2147483647)
	a = m.M
h:
	if h&base.B2i32(e != 0) != 0 {
		e = e + -4
		f = f + 4
		goto d
	}
	d = h
	goto a
b:
	return 0
f:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, A, C&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto b
}
func Fn47935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, h, k, l, n, o, q, d, r, e, s, f, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H, K j
	_, _, _, _, _ = r, t, z, D, F
	g = m.G0
	c = g - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	k = Fn8127(m, b+8, H)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn9639(m, k, 1028868, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	r = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = l1 + 24
d:
	s = *I(p.Add(a, v(u(l1))+28))
	if d < 0 {
		goto e
	}
	f = d
f:
	t = Fn9639(m, n, e, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	B = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, C)
	a = m.M
g:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	D = Fn8423(m, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn8075(m, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn23160(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return
c:
	e = q
	goto d
e:
	f = s
	goto f
}
func Fn47937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, h, k, d, l, e, n, f, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H, K j
	_, _, _, _, _ = l, t, z, D, F
	g = m.G0
	c = g - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	l = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = l1 + 12
d:
	n = *I(p.Add(a, v(u(l1))+16))
	if d < 0 {
		goto e
	}
	f = d
f:
	o = Fn9639(m, b+8, e, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn9639(m, o, 1028868, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	t = Fn8127(m, r, H)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	B = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, C)
	a = m.M
g:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	D = Fn8423(m, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn8075(m, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn23160(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return
c:
	e = k
	goto d
e:
	f = n
	goto f
}
func Fn47958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, h, k, l, n, o, q, r, d, s, e, t, f, w i
	var x, y, z, A, B, C, D, E, F, G, H i
	var J j
	_, _, _, _, _ = s, w, A, E, G
	g = m.G0
	c = g - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = Fn8119(m, b+8, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn9639(m, l, 1028868, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	s = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = l1 + 20
d:
	t = *I(p.Add(a, v(u(l1))+24))
	if d < 0 {
		goto e
	}
	f = d
f:
	w = Fn9639(m, o, e, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	C = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, D)
	a = m.M
g:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	E = Fn8423(m, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn8075(m, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	z = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn23160(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return
c:
	e = r
	goto d
e:
	f = t
	goto f
}
func Fn49257(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, d, h, t, w, x, e, y, z, A, k, B, C, D, E i
	var l, F, G, c, H, f, J, n, K, L, N, O, o, P, Q, g i
	var R, T, U, q, V, r i
	var W j
	_ = H
	s = m.G0
	b = s - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d != 0 {
		goto b
	}
	h = Fn48396(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = m.T0[x].(func(*base.Module, i) i)(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1137732
	if A < 0 {
		goto c
	}
	k = e
d:
	*I(p.Add(a, u(b))) = k
	Fn52178(m, 3506, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	r = 1
f:
	m.G0 = b + 32
	return r
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 108, 4)))
	W = m.T0[D].(func(*base.Module, i) j)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = Fn52007(m, base.I32_wrap_i64(W), 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+8))
	c = i(*S(p.Add(a, v(u(l0))+19)))
	H = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	f = l0 + 8
h:
	J = *I(p.Add(a, v(u(l0))+12))
	if c < 0 {
		goto i
	}
	n = c
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, l, f, f+n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u(N) < 256 {
		r = 0
		goto f
	}
	o = *I(p.Add(a, v(u(l0))+24))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	g = m.T0[Q].(func(*base.Module, i) i)(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if U < 0 {
		goto k
	}
	q = g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = q
	Fn52178(m, 3505, 0, b+16)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto e
	}
a:
	return 0
c:
	k = z
	goto d
g:
	f = G
	goto h
i:
	n = J
	goto j
k:
	q = T
	goto l
}
func Fn49981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, e, h, k, l, n, o, q, r, s, f, t, w, x, y i
	var z, A, C i
	var c, D j
	_, _, _ = h, n, s
	d = 0
	g = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	*J(p.Add(a, v(u(l0))+8)) = -1
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = d
	*J(p.Add(a, v(u(l0))+68)) = c
	*I(p.Add(a, v(u(l0))+48)) = 4
	*B(p.Add(a, v(u(l0))+44)) = b(d)
	*I(p.Add(a, v(u(l0))+40)) = e
	*B(p.Add(a, v(u(l0))+36)) = b(d)
	*I(p.Add(a, v(u(l0))+32)) = 11074816
	*I(p.Add(a, u(l0))) = 11074528
	*J(p.Add(a, v(u(l0))+52)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+92)) = d
	*B(p.Add(a, v(u(l0))+88)) = b(e)
	*I(p.Add(a, v(u(l0))+84)) = d
	*B(p.Add(a, v(u(l0))+80)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+58)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 8))) = c
	h = Fn49979(m, l0+124, 18389772)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		D = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		n = Fn49980(m, l0+100)
		a = m.M
		o = m.ExcPending
		if o != 0 {
		} else {
			q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 63, 1))))
			if -1 < q {
			} else {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4)))
				Fn9058(m, r)
				a = m.M
			}
			s = 11074996
			f = *I(p.Add(a, base.MemoryEA(m, 11074996, 0, 4)))
			*I(p.Add(a, u(l0))) = f
			t = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
			w = *I(p.Add(a, base.MemoryEA(m, 11074996, 12, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 4))) = w
			x = *I(p.Add(a, u(l0)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-20)), 0, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, 11074996, 16, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4))) = z
			A = i(*S(p.Add(a, v(u(l0))+27)))
			if -1 < A {
			} else {
				C = *I(p.Add(a, v(u(l0))+16))
				Fn9058(m, C)
				a = m.M
			}
			{
				m.ExcTag = u(l)
				m.ExcVals[0] = v(D)
				m.ExcPending = 1
			}
		}
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = -1
	*I(p.Add(a, v(u(l0))+156)) = l1
	return l0
}
func Fn50089(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, d, h, t, w, x, e, y, z, A, k, B, C, D, E i
	var l, F, G, c, H, f, J, n, K, L, N, O, o, P, Q, g i
	var R, T, U, q, V, r i
	var W j
	_ = H
	s = m.G0
	b = s - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d != 0 {
		goto b
	}
	h = Fn48485(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = m.T0[x].(func(*base.Module, i) i)(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1137690
	if A < 0 {
		goto c
	}
	k = e
d:
	*I(p.Add(a, u(b))) = k
	Fn52178(m, 3506, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	r = 1
f:
	m.G0 = b + 32
	return r
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 200, 4)))
	W = m.T0[D].(func(*base.Module, i) j)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = Fn52007(m, base.I32_wrap_i64(W), 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+8))
	c = i(*S(p.Add(a, v(u(l0))+19)))
	H = base.B2i32(c < 0)
	if c < 0 {
		goto g
	}
	f = l0 + 8
h:
	J = *I(p.Add(a, v(u(l0))+12))
	if c < 0 {
		goto i
	}
	n = c
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, l, f, f+n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u(N) < 256 {
		r = 0
		goto f
	}
	o = *I(p.Add(a, v(u(l0))+24))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	g = m.T0[Q].(func(*base.Module, i) i)(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if U < 0 {
		goto k
	}
	q = g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = q
	Fn52178(m, 3505, 0, b+16)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto e
	}
a:
	return 0
c:
	k = z
	goto d
g:
	f = G
	goto h
i:
	n = J
	goto j
k:
	q = T
	goto l
}
func Fn50722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 1039
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn50787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, e, c, x, f i
	var d, y i
	var z j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn50690(m, l0, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn50694(m, l1, l2, a+20)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	y = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, y-d)
	b = m.M
b:
	m.G0 = a + 32
	return q | s
a:
	w = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	x = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, x-c)
	b = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn51150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, c, h, d, G, w, j, H, x, k, y, J, K, z, L, e i
	var N, A, C, O, l, P, f, g, n, o, Q, D, R, q, T, U i
	var V, W, X, r, Y, s, Z, aa, ab, E, ac, ad, ae, af, ag, t i
	_ = N
	F = m.G0
	c = F - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	w = c + 12
	*I(p.Add(a, v(u(c))+16)) = w
e:
	j = 11089750
	H = Fn51155(m, l4, w, l2, j, j, j)
	a = m.M
	if H != 0 {
		goto e
	}
	x = 12
	k = d + x
	y = c + x
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if K < 0 {
		goto f
	}
	z = k
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	N = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	A = d
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	O = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto j
	}
	l = e
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = l
	g = C
	n = z
	o = A
l:
	if f == 0 {
		goto m
	}
	if g == P {
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if Q == D {
		goto n
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if R != D {
		goto c
	}
n:
	q = 1
	f = f + -1
	g = g + q
	n = n + q
	o = o + q
	goto l
d:
	m.G0 = c + 32
	return t
a:
	t = 0
	goto d
o:
	if base.B2i32(f == 0) == 0 {
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(T)
	U = Fn51153(m, c+16, d+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto a
	}
	W = Fn51154(m, c+16, d+32, h+4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto a
	}
p:
	r = 11089750
	Y = Fn51155(m, l4, c+12, l2, r, r, r)
	a = m.M
	if Y != 0 {
		goto p
	}
	s = *I(p.Add(a, v(u(c))+12))
	Z = *I(p.Add(a, u(l2)))
	if s == Z {
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aa != ab {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = s + 1
	E = 16
	ac = Fn51154(m, c+E, d+40, h+E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto a
	}
	ae = Fn51153(m, c+16, d+44)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		t = 0
		goto d
	}
	ag = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = ag
	t = 1
	goto d
f:
	z = J
	goto g
h:
	A = L
	goto i
j:
	l = O
	goto k
c:
	goto o
m:
	*I(p.Add(a, u(y))) = C + l
	goto c
b:
	return 0
}
func Fn51503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q j
	var r, s, c, k, t, w, x, y, z, A, C, D, e, f, E, F i
	var G, H, J, K, L, N, n, O, P, Q, R, S, d, l, T, V i
	var W, X, Y, Z, aa, ab, g, ac, ad, ae, af, h i
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if k == 0 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	x = t & (w ^ -1)
	*B(p.Add(a, u(k))) = b(x)
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	e = A
c:
	f = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	G = m.T0[F].(func(*base.Module, i, j, i) i)(m, e, o, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		h = f
		goto b
	}
	J = Fn47988(m, l1, 2, l0+12, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		h = f
		goto b
	}
	L = Fn47990(m, l1, 3, l0+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		h = f
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	q = m.T0[P].(func(*base.Module, i) j)(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l == 0 {
		goto f
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	W = T & (V ^ -1)
	*B(p.Add(a, u(l))) = b(W)
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	g = Z
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 32, 4)))
	ae = m.T0[ad].(func(*base.Module, i, j, i) i)(m, g, q, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = base.B2i32(ae != 0)
b:
	return h
e:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if C != 1 {
		e = c
		goto c
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(D)
	e = c
	goto c
a:
	return 0
f:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aa != 1 {
		g = d
		goto d
	}
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))) = b(ab)
	g = d
	goto d
}
func Fn51544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, B, C, n, D, E, F, o, G, e, q, d, r, H, s, b i
	var t, K, f, L, w, N, O, P, c, Q, R, S, g, x, h, k i
	var T, U, V, y, W, z, X, Y, A i
	var Z j
	l = l0 + 136
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if B == C {
		goto c
	}
	n = Fn48559(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	o = m.T0[F].(func(*base.Module, i) i)(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = l1 + 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if q == 0 {
		goto b
	}
	d = q
	r = e
d:
	H = Fn25398(m, d+16, o)
	a = m.M
	s = base.I32_extend8_s(H)
	if s < 0 {
		goto e
	}
	b = d
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(s)>>29)&4)), 0, 4)))
	if t != 0 {
		d = t
		r = b
		goto d
	}
	if b == e {
		goto b
	}
	K = Fn25398(m, o, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(K) {
		f = b
		goto g
	}
b:
	f = e
g:
	if f != l1+16 {
		goto h
	}
	w = 0
i:
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 60, 4)))
	Z = m.T0[O].(func(*base.Module, i) j)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = Z
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
j:
	R = Fn46165(m, l, l1, w, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		A = 1
		goto k
	}
	g = *I(p.Add(a, v(u(l0))+148))
	x = *I(p.Add(a, v(u(l0))+152))
	if g == x {
		z = g
		goto l
	}
	h = g
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		goto n
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	m.T0[U].(func(*base.Module, i))(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
n:
	y = h + 4
	if y != x {
		h = y
		goto m
	}
	W = *I(p.Add(a, v(u(l0))+148))
	z = W
l:
	*I(p.Add(a, v(u(l0))+152)) = z
c:
	X = Fn46149(m, l, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = X
k:
	return A
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	w = L
	goto i
a:
	return 0
e:
	b = r
	goto f
}
func Fn52168(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var h, J, c, K, t, w, L, x, N, O, P, Q, R, S, T, y i
	var d, U, l, V, z, W, g, n, o, A, C, X, Y, Z, aa, e i
	var D, ab, E, ac, ad, f, F i
	var q, r, G, s, H j
	_ = Y
	h = 0
	J = m.G0
	c = J - 4240
	m.G0 = c
	q = Fn52220(m, l0, 0, 2, 24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l1 == q {
		f = h
		goto b
	}
	if v(q) <= v(l1) {
		goto f
	}
	if 0 <= l1 {
		goto g
	}
	w = 28
h:
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = w
	x = -1
i:
	if x == 0 {
		f = h
		goto b
	}
	N = m.G1
	O = m.G4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+496)), 0, 4))) = P
c:
	y = 1
	if l3&16 == 0 {
		f = y
		goto b
	}
	F = c + i(k[41])
	d = c + 4112
	U = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(U+496)), 0, 4)))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(V)
	z = l + -120
	if 89 < u(z) {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 11141184, 4)))
	g = d
	n = W
	o = 127
k:
	if o == 0 {
		goto l
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(A)
	C = 1
	if A != 0 {
		g = g + C
		n = n + C
		o = o + -1
		goto k
	}
d:
	Z = i(*B(p.Add(a, u(F))))
	if Z == 0 {
		goto m
	}
	aa = Fn9471(m, d, 276951)
	a = m.M
	if aa != 0 {
		goto e
	}
m:
	e = 0
n:
	D = d + e
	if 127 == e {
		goto o
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ab)
	E = e + 1
	if E != 14 {
		e = E
		goto n
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	*I(p.Add(a, u(c))) = l
	Fn52178(m, 14, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = y
b:
	m.G0 = c + 4240
	return f
a:
	return 0
f:
	base.MemoryFill(m, c+16, l2, i(4096))
	r = l1 - q
	if v(r) < 4097 {
		H = r
		goto p
	}
	G = r
q:
	Q = Fn52246(m, l0, c+16, 4096, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	s = G + -4096
	if 4097 <= v(s) {
		G = s
		goto q
	}
	H = s
p:
	S = Fn52246(m, l0, c+16, base.I32_wrap_i64(H), 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = h
		goto b
	}
	goto c
g:
	t = Fn9123(m, l0, l1)
	a = m.M
	if t != 0 {
		w = t
		goto h
	}
	x = 0
	goto i
j:
	Y = Fn9475(m, l, d, 128)
	a = m.M
	goto d
l:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(X)
	goto d
o:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ac)
	goto e
}
func Fn52422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, af, c, H, ag, o, d, e, q, g, ah, J, r, s, t, K i
	var L, N, O, P, w, Q, x, R, y, h, ai, S, z, A, C, T i
	var U, V, W, X, D, Y, Z, b, j, k, aa, aj, ak, E, F, ab i
	var G, ac, ad, f, ae, l, al i
	n = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if H == n {
		G = n
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, u(l1)))
	d = ag - o
	e = l0
	q = 0
	g = H
h:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	J = *I(p.Add(a, v(u(g))+4))
	if ah-J != d {
		goto b
	}
	r = 0
	if d == r {
		w = r
		goto c
	}
	s = J
	t = o
	K = d
i:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if L != N {
		goto j
	}
	O = 1
	P = K + -1
	if P != 0 {
		s = s + O
		t = t + O
		K = P
		goto i
	}
	w = r
c:
	if w != 0 {
		goto b
	}
	Q = q + 1
	x = 0
	R = *I(p.Add(a, u(g)))
	if R == x {
		b = x
		j = Q
		goto d
	}
	y = Q
	h = R
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	S = *I(p.Add(a, v(u(h))+4))
	if ai-S != d {
		goto e
	}
	z = 0
	if d == z {
		D = z
		goto f
	}
	A = S
	C = o
	T = d
l:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if U != V {
		goto m
	}
	W = 1
	X = T + -1
	if X != 0 {
		A = A + W
		C = C + W
		T = X
		goto l
	}
	D = z
f:
	if D != 0 {
		goto e
	}
	Y = y + 1
	Z = *I(p.Add(a, u(h)))
	if Z != 0 {
		y = Y
		h = Z
		goto k
	}
	b = x
	j = Y
d:
	if e == b {
		goto g
	}
	k = e
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if aa != b {
		k = aa
		goto n
	}
	if e == k {
		goto g
	}
	aj = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(k))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = ak
	*I(p.Add(a, u(e))) = b
g:
	if b == 0 {
		G = j
		goto a
	}
	E = b
	F = j
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ab != 0 {
		e = E
		q = F
		g = ab
		goto h
	}
	G = F
a:
	ac = c + 12
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == 0 {
		goto p
	}
	f = ad
q:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if l == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	Fn9018(m, l, al-l)
	a = m.M
r:
	Fn9018(m, f, 16)
	a = m.M
	if ae != 0 {
		f = ae
		goto q
	}
p:
	*I(p.Add(a, u(ac))) = 0
	m.G0 = c + 16
	return G
b:
	E = g
	F = q
	goto o
j:
	w = L - N
	goto c
e:
	b = h
	j = y
	goto d
m:
	D = U - V
	goto f
}
func Fn52693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, c, r, s, t, l, w, d, x, n, y, z, g i
	var A, e, h, k, C, o j
	q = m.G0
	f = q - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l1
	c = Fn52576(m, l0, f+12, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11147720
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))))
	if s != 1 {
	} else {
		t = *I(p.Add(a, v(u(c))+12))
		l = *I(p.Add(a, v(u(c))+8))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		A = j(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 1))))
		e = base.I64_extend_i32_s(t-l) + A
		h = *J(p.Add(a, v(u(c))+24))
		if v(e) < v(h) {
			d = l + base.I32_wrap_i64(e)
			*I(p.Add(a, v(u(c))+12)) = d
			x = *I(p.Add(a, v(u(c))+32))
			if x != 0 {
				g = 0
			} else {
				if h != base.I64_extend32_s(e) {
					y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
					*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(y)
					*I(p.Add(a, v(u(c))+12)) = d + 1
					k = 32
					z = base.B2i32(7 < v(h-(e<<(uint(k)%64)+4294967296)>>(uint(k)%64)))
					if 7 < v(h-(e<<(uint(k)%64)+4294967296)>>(uint(k)%64)) {
						C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8)))
						*I(p.Add(a, v(u(c))+12)) = d + 9
						o = C
					} else {
						*I(p.Add(a, v(u(c))+32)) = 163899
						o = 0
					}
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = o
					g = z
				} else {
					n = 0
					*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(n)
					*I(p.Add(a, v(u(c))+32)) = 163899
					g = n
				}
			}
		} else {
			*I(p.Add(a, v(u(c))+32)) = 163862
			g = 0
		}
		*B(p.Add(a, v(u(c))+82)) = b(g)
	}
	m.G0 = f + 16
	return c
}
func Fn52694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, c, r, s, t, l, w, d, n, x, y, g i
	var z, e, h, A, k, C, o j
	q = m.G0
	f = q - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l1
	c = Fn52576(m, l0, f+12, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11147736
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))))
	if s != 1 {
	} else {
		t = *I(p.Add(a, v(u(c))+12))
		l = *I(p.Add(a, v(u(c))+8))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		z = j(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))))
		e = base.I64_extend_i32_s(t-l) + z
		h = *J(p.Add(a, v(u(c))+24))
		if v(e) < v(h) {
			d = l + base.I32_wrap_i64(e)
			*I(p.Add(a, v(u(c))+12)) = d
			n = 0
			x = *I(p.Add(a, v(u(c))+32))
			if x != 0 {
				g = n
			} else {
				if 7 < v(h-base.I64_extend32_s(e)) {
					A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = A
					*I(p.Add(a, v(u(c))+12)) = d + 8
					k = 32
					y = base.B2i32(7 < v(h-(e<<(uint(k)%64)+34359738368)>>(uint(k)%64)))
					if 7 < v(h-(e<<(uint(k)%64)+34359738368)>>(uint(k)%64)) {
						C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
						*I(p.Add(a, v(u(c))+12)) = d + 16
						o = C
					} else {
						*I(p.Add(a, v(u(c))+32)) = 163899
						o = 0
					}
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = o
					g = y
				} else {
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = 0
					*I(p.Add(a, v(u(c))+32)) = 163899
					g = n
				}
			}
		} else {
			*I(p.Add(a, v(u(c))+32)) = 163862
			g = 0
		}
		*B(p.Add(a, v(u(c))+82)) = b(g)
	}
	m.G0 = f + 16
	return c
}
func Fn52699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a0, k, ad, b, ae, af, J, d, K, l, ag, ah, ai, aj, q, r i
	var ak, al, a1, am, an, ao, L, e, N, n, ap, aq, ar, as, s, t i
	var at, au, a2, av, aw, ax, O, f, P, o, ay, az, aA, aB, w, x i
	var aC, aD, a3, aE, aF, aG, Q, g, R, S, y, T, a4, a5, aH, aI i
	var aJ, aK, z, A, a6, a7, a8, aL, aM, U, h, V, W, C, X, a9 i
	var ba, aN, aO, aP, aQ, D, E, bb, bc, bd, aR, aS, Y, j, Z, aa i
	var F, ab, be, bf, aT, aU, aV, aW, G, H, bg, bh, bi, aX, aY, ac i
	var aZ, bj, bk, bl, c i
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch a0 + -2 {
	case 0:
		goto h
	case 1, 2, 5, 9, 13, 25, 33, 34, 39:
		goto i
	case 3, 11, 12:
		goto j
	default:
	case 7, 15, 16, 17, 27, 28, 29, 30, 35, 37:
		goto k
	case 14, 36:
		goto l
	case 24:
		goto m
	case 31, 32, 40:
		c = 0
		goto a
	case 38:
		goto n
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if aY != 0 {
		goto o
	}
	ac = -1
p:
	if l2 == 0 {
		c = ac
		goto a
	}
	if aY != 0 {
		c = ac
		goto a
	}
	aZ = 0
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 4)))
	m.T0[bk].(func(*base.Module, i, i, i))(m, l0, aZ, aZ)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto q
	}
r:
	c = -1
a:
	return c
n:
	return 8
i:
	return 7
m:
	return 6
k:
	return 5
j:
	return 4
l:
	return 2
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k == 0 {
		goto r
	}
	ad = 1
	b = *I(p.Add(a, v(u(l1))+4))
	ae = 860367
	if k != 0 {
		goto s
	}
	am = 0
t:
	if am == 0 {
		c = ad
		goto a
	}
	an = 772564
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ao != 0 {
		goto u
	}
	at = an
	au = 0
v:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if au-a2 == 0 {
		c = ad
		goto a
	}
	av = 2
	aw = 781868
	if k != 0 {
		goto w
	}
	aE = 0
x:
	if aE == 0 {
		c = av
		goto a
	}
	aF = 886421
	aG = i(*B(p.Add(a, u(b))))
	if aG == 0 {
		aK = aF
		goto y
	}
	Q = b + 1
	g = aF
	R = 7
	S = aG
z:
	y = S & 255
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if T == 0 {
		z = g
		A = y
		goto b
	}
	if R == 0 {
		z = g
		A = y
		goto b
	}
	if S&255 == T {
		goto A
	}
	a4 = Fn9245(m, y)
	a = m.M
	a5 = Fn9245(m, T)
	a = m.M
	if a4 != a5 {
		z = g
		A = y
		goto b
	}
A:
	aH = 1
	aI = g + aH
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aJ != 0 {
		Q = Q + aH
		g = aI
		R = R + -1
		S = aJ
		goto z
	}
	aK = aI
y:
	z = aK
	A = 0
b:
	a6 = Fn9245(m, A)
	a = m.M
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	a8 = Fn9245(m, a7)
	a = m.M
	if a6-a8 != 0 {
		goto B
	}
	aL = 1531645
	aM = i(*B(p.Add(a, u(b))))
	if aM == 0 {
		aQ = aL
		goto C
	}
	U = b + 1
	h = aL
	V = 11
	W = aM
D:
	C = W & 255
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if X == 0 {
		D = h
		E = C
		goto c
	}
	if V == 0 {
		D = h
		E = C
		goto c
	}
	if W&255 == X {
		goto E
	}
	a9 = Fn9245(m, C)
	a = m.M
	ba = Fn9245(m, X)
	a = m.M
	if a9 != ba {
		D = h
		E = C
		goto c
	}
E:
	aN = 1
	aO = h + aN
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aP != 0 {
		U = U + aN
		h = aO
		V = V + -1
		W = aP
		goto D
	}
	aQ = aO
C:
	D = aQ
	E = 0
c:
	bb = Fn9245(m, E)
	a = m.M
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bd = Fn9245(m, bc)
	a = m.M
	if bb-bd != 0 {
		c = av
		goto a
	}
B:
	aR = 886418
	aS = i(*B(p.Add(a, u(b))))
	if aS == 0 {
		aW = aR
		goto F
	}
	Y = b + 1
	j = aR
	Z = 10
	aa = aS
G:
	F = aa & 255
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if ab == 0 {
		G = j
		H = F
		goto d
	}
	if Z == 0 {
		G = j
		H = F
		goto d
	}
	if aa&255 == ab {
		goto H
	}
	be = Fn9245(m, F)
	a = m.M
	bf = Fn9245(m, ab)
	a = m.M
	if be != bf {
		G = j
		H = F
		goto d
	}
H:
	aT = 1
	aU = j + aT
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if aV != 0 {
		Y = Y + aT
		j = aU
		Z = Z + -1
		aa = aV
		goto G
	}
	aW = aU
F:
	G = aW
	H = 0
d:
	bg = Fn9245(m, H)
	a = m.M
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bi = Fn9245(m, bh)
	a = m.M
	if bg-bi != 0 {
		goto I
	}
	aX = 3
J:
	return aX
s:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if af != 0 {
		goto K
	}
	ak = ae
	al = 0
L:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	am = al - a1
	goto t
K:
	J = b + 1
	d = ae
	K = k + -1
	l = af
M:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l&255 != ag {
		q = d
		r = l
		goto e
	}
	if ag == 0 {
		q = d
		r = l
		goto e
	}
	if K == 0 {
		q = d
		r = l
		goto e
	}
	ah = 1
	ai = d + ah
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if aj != 0 {
		J = J + ah
		d = ai
		K = K + -1
		l = aj
		goto M
	}
	q = ai
	r = 0
e:
	ak = q
	al = r & 255
	goto L
u:
	L = b + 1
	e = an
	N = 7
	n = ao
N:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if n&255 != ap {
		s = e
		t = n
		goto f
	}
	if ap == 0 {
		s = e
		t = n
		goto f
	}
	if N == 0 {
		s = e
		t = n
		goto f
	}
	aq = 1
	ar = e + aq
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if as != 0 {
		L = L + aq
		e = ar
		N = N + -1
		n = as
		goto N
	}
	s = ar
	t = 0
f:
	at = s
	au = t & 255
	goto v
w:
	ax = i(*B(p.Add(a, u(b))))
	if ax != 0 {
		goto O
	}
	aC = aw
	aD = 0
P:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	aE = aD - a3
	goto x
O:
	O = b + 1
	f = aw
	P = k + -1
	o = ax
Q:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if o&255 != ay {
		w = f
		x = o
		goto g
	}
	if ay == 0 {
		w = f
		x = o
		goto g
	}
	if P == 0 {
		w = f
		x = o
		goto g
	}
	az = 1
	aA = f + az
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aB != 0 {
		O = O + az
		f = aA
		P = P + -1
		o = aB
		goto Q
	}
	w = aA
	x = 0
g:
	aC = w
	aD = x & 255
	goto P
I:
	aX = 5
	goto J
o:
	ac = 7
	goto p
q:
	return 0
}
func Fn52875(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, b, l, n, e, o, c, q, r, s, t, w, d, x, g, y i
	var z, A, B, C, D, E, F, G, f, H, K i
	var L, N, O, h j
	k = m.G0
	b = k - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 192, 4)))
	e = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = Fn11138(m, b+12, 284586)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, e, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		f = 1
		goto c
	}
	d = Fn11138(m, b, 284586)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = Fn46407(m, e, d, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		f = g
		goto c
	}
	G = *I(p.Add(a, u(d)))
	Fn9058(m, G)
	a = m.M
	f = g
c:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto e
	}
	K = *I(p.Add(a, u(c)))
	Fn9058(m, K)
	a = m.M
e:
	O = *J(p.Add(a, v(u(b))+24))
	m.G0 = b + 32
	if f != 0 {
		goto f
	}
	h = O
g:
	return h
a:
	C = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, u(c)))
	Fn9058(m, E)
	a = m.M
h:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
i:
	return 0
b:
	goto i
d:
	z = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, u(d)))
	Fn9058(m, B)
	a = m.M
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
f:
	h = 0
	goto g
}
func Fn53593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, f, x, e, y, g, h, n, o, z, q, r, s, t, j i
	var d, A, l, C, D, E, F, G, H, K, L i
	_ = K
	w = m.G0
	c = w - 48
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = x + l0&3<<2 + 256
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn53366(m, d, 11899)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l
	*J(p.Add(a, v(u(c))+36)) = 0
	*I(p.Add(a, v(u(c))+20)) = l
	*B(p.Add(a, v(u(c))+16)) = b(l)
	*J(p.Add(a, v(u(c))+8)) = 8589935104
	Fn53403(m, d, l1, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(88), 4))), u(D))
	E = base.AtomicLoad32_8u(m, d, i(116))
	if E != 1 {
		goto d
	}
	F = 0
	base.AtomicStore32_8(m, d, i(116), F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[42])) = L + 1
d:
	m.G0 = c + 48
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if e == 0 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		j = y + l0&63<<2
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	h = *I(p.Add(a, u(e)))
	if g != h {
		goto e
	}
	q = 0
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = 2
	if q != 0 {
		goto g
	}
	t = r + l0&63<<(uint(s)%32)
h:
	j = t
	goto b
e:
	n = Fn9494(m, h, l0, (g-h)>>2)
	a = m.M
	if n != 0 {
		goto i
	}
	o = g
j:
	z = *I(p.Add(a, v(u(e))+4))
	q = base.B2i32(o != z)
	goto f
i:
	o = n
	goto j
g:
	t = r + l0&3<<(uint(s)%32) + 256
	goto h
a:
	return
}
func Fn53842(m *base.Module, l0 int32) {
	var x u
	a := m.M
	var y, c, z, A, n, C, D, E, o, f, F, q, G, r, d, g i
	var e, K, L, s, k, l, t, N, w, O i
	var P j
	_ = C
	y = m.G0
	c = y - 272
	m.G0 = c
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(108), 4)))))
	if z == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	n = i(u(A)>>1) & 15
	if n != 0 {
		goto d
	}
	P = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = P
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if r == 0 {
		goto c
	}
	d = r
	g = 0
	e = c + 16
e:
	x++
	if x&16383 == 0 {
		base.SpinRelax()
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 352, 4)))
	L = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4)))))
	if s == L {
		k = g
		l = e
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
	k = s + g
	l = e + 4
f:
	t = *I(p.Add(a, v(u(d))+348))
	if t != 0 {
		d = t
		g = k
		e = l
		goto e
	}
	if k == 0 {
		goto c
	}
	Fn53843(m, c+8, c+16, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	w = Fn9143(m)
	a = m.M
	if w != 0 {
		goto h
	}
i:
	goto b
a:
	m.G0 = c + 272
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(n) % 32) & 130048
	C = 0
	D = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	o = (D | E<<16) & 131071
	if o != 0 {
		goto j
	}
	f = 147456
k:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(f)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))))
	q = 16
	G = i(u(F<<(uint(q)%32)&16515072|f) >> (uint(q) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(G)
	goto b
j:
	f = o | 131072
	goto k
c:
	goto a
g:
	return
h:
	O = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(O+28)), 0, 4))) = w
	goto i
}
func Fn53933(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, t, g, w, x, h, j, y, z, k, l, c, d, e i
	var A, C, D, n, o, q, E, F, G, H, J, r i
	s = m.G0
	b = s - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f&512 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = 3
	r = i(u(t)>>(uint(g)%32))*g + 512
b:
	m.G0 = b + 16
	return r
a:
	w = *I(p.Add(a, v(u(l0))+20))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 1))))
	h = x & 1
	if h != 0 {
		goto c
	}
	j = 12
d:
	if h == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	k = i(u(y&1023+7) >> 3)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k + j
	l = 0
	c = f
	d = l
	e = l
g:
	if c&4096 != 0 {
		q = 1
		goto h
	}
	if c&64 == 0 {
		goto i
	}
	A = *I(p.Add(a, v(u(l0))+36))
	o = i(u(A) >> 13)
j:
	q = o & 1023
h:
	if u(q) <= u(d) {
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn53934(m, E, l0, F+e, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	H = *I(p.Add(a, v(u(l0))+32))
	c = H
	d = d + 1
	e = e + 12
	goto g
c:
	j = 10
	goto d
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = i(u(z)>>9) & 2046
	goto f
k:
	J = *I(p.Add(a, v(u(b))+12))
	r = J
	goto b
i:
	C = *I(p.Add(a, v(u(l0))+40))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if D&4 != 0 {
		goto m
	}
	n = 10
n:
	o = i(u(C) >> (uint(n) % 32))
	goto j
m:
	n = 20
	goto n
l:
	return 0
}
func Fn53963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, j, k, d, l, f, x, c, n, o, y, q, g, z, h i
	var A, e, B, r, s, C, D, t, E, F i
	_ = x
	w = m.G0
	b = w - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j == 0 {
		goto b
	}
	k = l0 + 4
	d = j
	l = k
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	x = base.B2i32(f < l1)
	if f < l1 {
		goto e
	}
	c = d
f:
	if f < l1 {
		goto g
	}
	n = 0
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4)))
	if o != 0 {
		d = o
		l = c
		goto d
	}
	if c == k {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l1 < y {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if q != 0 {
		r = q
		goto i
	}
b:
	switch l1 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		e = 0
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	*I(p.Add(a, u(b))) = l1
	Fn53964(m, b+8, l0, b, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = e
i:
	m.G0 = b + 16
	return r
l:
	t = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706628
	Fn9040(m, t, 9706744, 3542)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9706628
	Fn9040(m, s, 9706744, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l
	goto f
g:
	n = 4
	goto h
k:
	h = Fn9055(m, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11153248
	e = h
	goto c
j:
	g = Fn9055(m, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11153156
	e = g
	goto c
a:
	return 0
}
func Fn54000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var h, F, d, k, l, n, o, e, q, f, r, s, t, G, w, g i
	var a, x, y, z, A, C, D, E j
	h = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*B(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(h)
	if u(l3) < 2 {
		g = h
		goto a
	}
	k = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if 191 < u((k+-65)&255) {
		goto b
	}
	l = 1
	*B(p.Add(c, u(l4))) = b(l)
	g = l
a:
	m.G0 = d + 16
	return g
b:
	n = l2 + 1
	o = k * 12
	if u(l2+l3) < u(n+o) {
		g = h
		goto a
	}
	e = n
	q = k
c:
	a = *J(p.Add(c, base.MemoryEA(m, v(u(e+4)), 0, 8)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = 24
	s = 65280
	t = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = f<<(uint(r)%32) | f&s<<(uint(t)%32) | (i(u(f)>>(uint(t)%32))&s | i(u(f)>>(uint(r)%32)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	C = 24
	D = 4278190080
	E = 8
	*J(p.Add(c, base.MemoryEA(m, v(u(d)), 8, 8))) = a<<(uint(x)%64) | a&y<<(uint(z)%64) | (a&A<<(uint(C)%64) | a&D<<(uint(E)%64)) | (j(v(a)>>(uint(E)%64))&D | j(v(a)>>(uint(C)%64))&A | (j(v(a)>>(uint(z)%64))&y | j(v(a)>>(uint(x)%64))))
	Fn53975(m, l1+16, d)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	w = q + -1
	if w != 0 {
		e = e + 12
		q = w
		goto c
	}
	g = o | 1
	goto a
d:
	return 0
}
func Fn54120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, T, q, U, V, c, W, X, g, r, Y, s, h, j, t i
	var w, x, y, z, A, Z, C, b, aa, ab, D, ac, ad, d, ae, E i
	var e, af, f, ag, F, ah, ai, aj, G, k, l, n, H, J, K, L i
	var N, o, ak, O, P i
	_ = ag
	Q = m.G0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	q = l1 + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	c = m.T0[V].(func(*base.Module, i) i)(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if g < 0 {
		goto e
	}
	r = g
f:
	if r != 7 {
		goto g
	}
	Y = *I(p.Add(a, u(c)))
	if g < 0 {
		goto h
	}
	s = c
i:
	h = s
	j = 752205
	t = 7
j:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if w != x {
		goto k
	}
	y = 1
	z = t + -1
	if z != 0 {
		h = h + y
		j = j + y
		t = z
		goto j
	}
	A = 0
l:
	if A == 0 {
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		return Z
	}
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if C == 0 {
		P = 0
		goto c
	}
	b = C
m:
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-48)), 0, 4)))
	D = l1 + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	d = m.T0[ad].(func(*base.Module, i) i)(m, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = Fn9478(m, E)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	F = f
o:
	if e != F {
		goto b
	}
	if e != -1 {
		goto p
	}
	Fn12959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	r = X
	goto f
h:
	s = Y
	goto i
k:
	A = w - x
	goto l
c:
	return P
r:
	P = 0
	goto c
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
	if O != 0 {
		b = O
		goto m
	}
	goto r
n:
	F = af
	goto o
p:
	aj = *I(p.Add(a, u(d)))
	if f < 0 {
		goto s
	}
	G = d
t:
	k = 0
	if e == k {
		o = k
		goto d
	}
	l = G
	n = E
	H = e
u:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if J != K {
		goto v
	}
	L = 1
	N = H + -1
	if N != 0 {
		l = l + L
		n = n + L
		H = N
		goto u
	}
	o = k
d:
	if o != 0 {
		goto b
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if ak&1 != 0 {
		goto b
	}
	return b
q:
	m.ExcPending = 0
	m.G0 = Q
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	G = aj
	goto t
v:
	o = J - K
	goto d
}
func Fn54179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K i
	var L, N j
	_, _ = y, G
	e = m.G0
	b = e - 16
	m.G0 = b
	c = Fn11138(m, b+4, 375309)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	k = m.T0[h].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(c)))
	Fn9058(m, s)
	a = m.M
d:
	if k == 0 {
		goto e
	}
	d = Fn11138(m, b+4, 375309)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, l0, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < J {
		goto b
	}
	K = *I(p.Add(a, u(d)))
	Fn9058(m, K)
	a = m.M
b:
	m.G0 = b + 16
	return
c:
	n = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < o {
		goto g
	}
	q = *I(p.Add(a, u(c)))
	Fn9058(m, q)
	a = m.M
g:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
a:
	return
e:
	D = Fn54215(m, l0, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 11153744, 4)))
	G = Fn23156(m, l1, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	A = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, u(d)))
	Fn9058(m, C)
	a = m.M
h:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, f, q, G, n, H, K, r, c, L, d, s, N, o, O, t i
	var P, w, Q, R, h, S, k, T, V, x, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, l i
	var e, aj, ak, al, am, y, g, z, A, C, D, E, an, ao, ap, aq j
	_, _, _, _, _, _ = T, X, Z, ac, af, ah
	F = m.G0
	f = F - 160
	m.G0 = f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if q != 0 {
		goto e
	}
	l = 11
c:
	m.G0 = f + 160
	return l
e:
	*I(p.Add(a, v(u(l0))+12)) = 51
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14862276, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	n = Fn9209(m, q, 67108864, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = n
	if n == -1 {
		goto f
	}
	K = 1
	*B(p.Add(a, v(u(l0))+44)) = b(K)
	r = 64
	c = l0 + r
	L = m.G0
	d = L - r
	m.G0 = d
	s = Fn9122(m, n, d)
	a = m.M
	if s == 0 {
		goto g
	}
	N = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(N+28)), 0, 4))) = s
d:
	m.G0 = d + 64
	l = 10
	goto c
a:
	return 0
f:
	w = 65
	if l1 == 0 {
		l = w
		goto c
	}
	Q = Fn57611(m, 1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = Q
	h = Fn52838(m, f+8, 1, 12216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	k = h + 4
	T = Fn9639(m, k, 1498672, 37)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+56))
	W = Fn9478(m, x)
	a = m.M
	X = Fn9639(m, k, x, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn9639(m, k, 1539243, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l0))+60))
	ac = Fn8123(m, k, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ah = Fn59015(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = w
	goto c
g:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = e
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, v(u(c))+16)) = aj
	ak = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(c))+8)) = ak
	al = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	am = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, v(u(c))+48)) = am
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = o
	*I(p.Add(a, v(u(c))+84)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = e
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	g = 1000000000
	z = base.I64_div_u_s(y, g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = z
	A = *J(p.Add(a, v(u(d))+48))
	C = base.I64_div_u_s(A, g)
	*J(p.Add(a, v(u(c))+88)) = C
	D = *J(p.Add(a, v(u(d))+40))
	E = base.I64_div_u_s(D, g)
	*J(p.Add(a, v(u(c))+72)) = E
	an = D - E*g
	*U(p.Add(a, v(u(c))+80)) = u(an)
	ao = A - C*g
	*U(p.Add(a, v(u(c))+96)) = u(ao)
	ap = y - z*g
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = u(ap)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = e
	O = i(*B(p.Add(a, v(u(d))+16)))
	t = (O + -1) & 255
	if 8 < u(t) {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 9708236, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 4))) = P
	goto d
b:
	ae = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	af = Fn59015(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn55318(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, c, e, o, q, r, s, t, f, h, k, d, w, g, x i
	var l, y, z, A i
	var B j
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c != e {
		goto d
	}
	Fn58989(m, 1464835, 509275, 422)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = A + -4
	m.G0 = b + 16
	return f
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if q == 0 {
		goto f
	}
	Fn58989(m, 203901, 509275, 423)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
f:
	s = *I(p.Add(a, v(u(l0))+8))
	if s == 10 {
		goto g
	}
	Fn58989(m, 795220, 509275, 424)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	h = 2
	k = (e - c) >> (uint(h) % 32)
	if k < h {
		goto b
	}
	d = Fn55319(m, c, b+8, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = e + -4
	if d == g {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = f
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	*I(p.Add(a, u(g))) = f
	l = d + 4
	Fn55316(m, c, l, b+8, (l-c)>>2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	return 0
}
func Fn55553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, f, c, d, r, o, g, s, t, w, e, x, y i
	var q, z j
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4))) = l1
	*I(p.Add(a, v(u(l0))+64)) = l
	*J(p.Add(a, v(u(l0))+56)) = 4294967296
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, v(u(l0))+v(k[43]))) = n
	*I(p.Add(a, v(u(l0))+v(k[44]))) = base.B2i32(n != 1)
	f = l
	for {
		c = l0 + f
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = 1
		*J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8))) = 0
		r = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 1))) = b(r)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = 4294967295
		*B(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 1))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 4))) = d
		*H(p.Add(a, base.MemoryEA(m, v(u(c+105)), 0, 2))) = h(d)
		o = f + 52
		if o != 6656 {
			f = o
			continue
		}
		break
		break
	}
	g = 0
	*I(p.Add(a, v(u(l0))+v(k[45]))) = g
	*I(p.Add(a, v(u(l0))+v(k[46]))) = g
	*H(p.Add(a, v(u(l0))+v(k[47]))) = h(g)
	q = 0
	*J(p.Add(a, v(u(l0))+v(k[48]))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[49]))), 0, 8))) = q
	s = i(*S(p.Add(a, v(u(l0))+v(k[50]))))
	if -1 < s {
		w = 10
		*B(p.Add(a, v(u(l0))+v(k[50]))) = b(w)
		e = l0 + 6760
	} else {
		*I(p.Add(a, v(u(l0))+v(k[51]))) = 10
		t = *I(p.Add(a, v(u(l0))+v(k[52])))
		e = t
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(x)
	y = i(*H(p.Add(a, base.MemoryEA(m, 0, 412266, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 2))) = h(y)
	z = *J(p.Add(a, k[53]))
	*J(p.Add(a, u(e))) = z
	return
}
func Fn56234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, b, D, e, n, o, f, q, c, E, F, G, g, H, r, J i
	var h, K, s, L, j, t, w, N, O, P, x, y, Q, R, S, k i
	var T, z, U, l, A, V, W, X, d i
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if D == 0 {
		goto h
	}
	e = 0
	n = *I(p.Add(a, u(l2)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		d = e
		goto b
	}
	f = l4
	q = n
	c = o
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if g == 0 {
		goto j
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if H != 0 {
		j = g
		goto d
	}
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if r == 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if J != 0 {
		goto e
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if h == 0 {
		goto k
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if K != 0 {
		j = h
		goto d
	}
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	if s == 0 {
		goto l
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if L != 0 {
		goto e
	}
l:
	j = G
d:
	t = j
m:
	w = Fn56235(m, l0, l3, f, l5, t, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = w
	if w == 0 {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = O + 1
	Fn56236(m, l1, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y != 0 {
		f = f + 1
		q = x
		c = y
		goto i
	}
	d = e
b:
	m.G0 = b + 16
	return d
f:
	d = 1
	goto b
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if k == 0 {
		goto n
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if T != 0 {
		l = k
		goto g
	}
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	if z == 0 {
		goto o
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if U != 0 {
		l = 0
		goto g
	}
o:
	l = S
g:
	A = Fn56235(m, l0, l3, l4, l5, l, l6)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = A
	if A == 0 {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = W + 1
	Fn56236(m, l1, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = 0
	goto b
e:
	t = 0
	goto m
a:
	return 0
}
func Fn56673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, c, r, s, t, w, x, y, z, A, B, C, D, E, b i
	var e, f, g, F, G, H, J, K, L, N, O, h, P, j, Q, R i
	var S, T, d, k, U, V, l, W, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	c = Fn56804(m, o, q, -1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	if c != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, s+24, 22, 2, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 184, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, y+38, 0, 1, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 184, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	e = 24
	f = 65280
	g = 8
	F = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, C+12, b<<(uint(e)%32)|b&f<<(uint(g)%32)|(i(u(b)>>(uint(g)%32))&f|i(u(b)>>(uint(e)%32))), 4, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 184, 4)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn57541(m, J+12, L, 4, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	j = P + -47
	if u(j) < 60 {
		n = h
		goto c
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 184, 4)))
	S = base.I32_div_u_s(j, i(60))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	d = T + 39
	k = S
d:
	U = *I(p.Add(a, v(u(l0))+4))
	Fn54500(m, R+80, d, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = k + -1
	if l != 0 {
		d = d + 60
		k = l
		goto d
	}
	W = *I(p.Add(a, u(l0)))
	n = W
c:
	return n
}
func Fn57087(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var P, Q, R, g, d, h, S, l, n, T, W, X, Y, Z, aa, ab j
	var ac, ad j
	var ae, e, c, af, o, ag, ah, q, r, ai, aj, s, ak, t, al, w i
	var am, f, an, ao, x, y, ap, aq, z, ar, A, as, C, at, au, av i
	var D, E, aw, ax, F, ay, G, az, H, aA, aB, aC, K, L, N, aD i
	var aE, aF, aG, aH, aI, O i
	_ = aH
	P = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	if v(l1) < v(P) {
		goto a
	}
	ae = m.G1
	e = ae + 528
	c = 0
c:
	af = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14870656, 4)))
	if o == af {
		goto b
	}
	ag = m.G1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+536)), 0, 1))))
	if ah != 0 {
		goto d
	}
	q = m.G1
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q+536)), 0, 1))) = b(r)
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+512)), 0, 1))))
	if ai&r == 0 {
		goto e
	}
	aj = m.G1
	w = aj + 508
f:
	am = m.G1
	Fn53267(m)
	a = m.M
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(am+528)), 0, 8))) = Q
d:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	g = 0
	d = g
	f = 14870720
	h = g
g:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(j(v(R)>>(uint(d)%64)))&255<<6)), 0, 8)))
	l = S ^ h
	n = d + 8
	if n != 64 {
		d = n
		f = f + 8
		h = l
		goto g
	}
	an = m.G1
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+536)), 0, 1))))
	if ao != 0 {
		goto h
	}
	x = m.G1
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x+536)), 0, 1))) = b(y)
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+512)), 0, 1))))
	if ap&y == 0 {
		goto i
	}
	aq = m.G1
	C = aq + 508
j:
	at = m.G1
	Fn53267(m)
	a = m.M
	T = j(*U(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(at+528)), 0, 8))) = T
h:
	*J(p.Add(a, u(e))) = l
	au = m.G1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+536)), 0, 1))))
	if av != 0 {
		goto k
	}
	D = m.G1
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D+536)), 0, 1))) = b(E)
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+512)), 0, 1))))
	if aw&E == 0 {
		goto l
	}
	ax = m.G1
	H = ax + 508
m:
	aA = m.G1
	Fn53267(m)
	a = m.M
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA+528)), 0, 8))) = W
k:
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	X = *J(p.Add(a, u(e)))
	Y = base.I64_rem_u_s(X, base.I64_extend_i32_u(o))
	K = aC * base.I32_wrap_i64(Y)
	if K == aB {
		goto b
	}
	L = K
n:
	N = L + -1
	if N != 0 {
		L = N
		goto n
	}
b:
	aD = *I(p.Add(a, k[54]))
	if u(aD) <= u(c) {
		goto o
	}
	O = c + 1
p:
	ac = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < ac {
		goto a
	}
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	if v(ad) <= v(l1) {
		c = O
		goto c
	}
a:
	return
e:
	s = m.G1
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s+512)), 0, 1))) = b(ak)
	t = s + 508
	al = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = al
	w = t
	goto f
i:
	z = m.G1
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z+512)), 0, 1))) = b(ar)
	A = z + 508
	as = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = as
	C = A
	goto j
l:
	F = m.G1
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F+512)), 0, 1))) = b(ay)
	G = F + 508
	az = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = az
	H = G
	goto m
o:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = Fn57690(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto q
	}
	aa = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < aa {
		goto a
	}
	ab = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	if v(l1) < v(ab) {
		goto a
	}
	aG = *I(p.Add(a, u(l0)))
	aH = Fn57683(m, aG, 1000000, Z)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		O = c
		goto p
	}
q:
	return
}
func Fn57398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, h, l, e, n, o, f, q, r, b i
	var s, t, w, x, y, z, A, B, C, D, E, F j
	_, _, _ = g, o, r
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = -3
	if u(d) < u(c+d) {
		goto c
	}
	g = 0
	s = *J(p.Add(a, base.MemoryEA(m, 0, 1142728, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = s
	t = *J(p.Add(a, k[61]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = t
	w = *J(p.Add(a, k[62]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = w
	x = *J(p.Add(a, k[63]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = x
a:
	b = 1
b:
	return b
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if l == 0 {
		base.MemoryCopy(m, l2, i(1234024), i(33))
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n != 0 {
		o = 0
		y = *J(p.Add(a, base.MemoryEA(m, 0, 1273726, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+21)), 0, 8))) = y
		z = *J(p.Add(a, k[58]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = z
		A = *J(p.Add(a, k[59]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = A
		B = *J(p.Add(a, k[60]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = B
		goto a
	}
	f = 0
	if c != 2 {
		b = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if q == 0 {
		b = f
		goto b
	}
	r = 0
	C = *J(p.Add(a, base.MemoryEA(m, 0, 1273756, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+22)), 0, 8))) = C
	D = *J(p.Add(a, k[55]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8))) = D
	E = *J(p.Add(a, k[56]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = E
	F = *J(p.Add(a, k[57]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = F
	goto a
}
func Fn57450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_, _, _, _ = k, q, A, C
	e = m.G0
	c = e - 144
	m.G0 = c
	if 100 <= u(l1) {
		goto c
	}
	b = Fn15420(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9639(m, b, 408017, 10)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = Fn8123(m, g, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn15195(m, l0, b+4, c+143)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9686584
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+36))
	z = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, y, z&2147483647)
	a = m.M
d:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	A = Fn8423(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn8075(m, b+56)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 144
	return
c:
	Fn58989(m, 964680, 519098, 95)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = Fn15421(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn58555(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, q, e, r, s, t, f, w, x, y, z, A, B, C, D i
	var g, E, F, G, H i
	var K, L, c, d, h, l, n j
	_, _ = s, x
	o = m.G0
	b = o - 320
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 1728, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = j(v(K) >> 20)
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, v(u(b))+152)) = L
	e = Fn57215(m, b+168, 3, 13888, b+160, b+152)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	s = Fn59015(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn52838(m, b, 3, 12968)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	x = Fn59015(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, k[64]))
	Fn57254(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn57354(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, k[64]))
	if C != 0 {
		goto b
	}
	c = *J(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 96, 8)))
	if v(d) < v(c) {
		goto c
	}
	h = d
d:
	if d == 0 {
		goto e
	}
	l = h
f:
	n = (l+511)&-512 | 12
	*J(p.Add(a, u(l0))) = n
	g = Fn57347(m, 1, n, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g != 10 {
		goto g
	}
	F = *I(p.Add(a, k[65]))
	Fn53418(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	m.G0 = b + 320
	return g
a:
	return 0
b:
	Fn58989(m, 203374, 504676, 1527)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = c
	goto d
e:
	l = c
	goto f
}
func Fn58604(m *base.Module, l0 int32) {
	a := m.M
	var w, x, b, y, d, z, c, j, A, B, C, D, l, n, o, e i
	var q, f, r, E, F, s, G, H, J, g, h, K, t, L, N, O i
	var P, Q i
	_, _ = C, O
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515156, 4)))
	if y == w {
		goto b
	}
	d = 0
c:
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z+d<<2)), 0, 4)))
	j = c + 12
	Fn53125(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = B
	C = Fn9386(m, l0, 1557258, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, u(c)))
	if l == 0 {
		goto d
	}
	n = 0
	o = l
	e = n
	q = -1
	f = n
e:
	r = q + 1
	E = *I(p.Add(a, v(u(c))+4))
	if u(E) <= u(r) {
		goto f
	}
	F = *I(p.Add(a, v(u(c))+8))
	s = F + e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if G == 0 {
		g = o
		h = f
		goto g
	}
	Fn58597(m, l0, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(c)))
	g = J
	h = f + 1
g:
	if u(h) < u(g) {
		o = g
		e = e + 48
		q = r
		f = h
		goto e
	}
d:
	Fn53127(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = d + 1
	L = *I(p.Add(a, k[66]))
	if u(t) < u(L) {
		d = t
		goto c
	}
b:
	N = *I(p.Add(a, k[42]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = N
	O = Fn9386(m, l0, 1557301, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = b + 32
	return
f:
	Fn58989(m, 134276, 507439, 148)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58875(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, k, l, n i
	var d, o j
	_ = o
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 453, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+56)) = -1
	d = 0
	*J(p.Add(a, v(u(l0))+48)) = d
	e = 1
	*B(p.Add(a, v(u(l0))+226)) = b(e)
	*B(p.Add(a, v(u(l0))+224)) = b(e)
	*I(p.Add(a, v(u(l0))+220)) = 2
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	*B(p.Add(a, v(u(l0))+208)) = b(c)
	*B(p.Add(a, v(u(l0))+68)) = b(c)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(192), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), u(c))
	*I(p.Add(a, v(u(l0))+428)) = c
	*H(p.Add(a, v(u(l0))+424)) = h(c)
	*I(p.Add(a, v(u(l0))+396)) = c
	*I(p.Add(a, v(u(l0))+384)) = c
	*J(p.Add(a, v(u(l0))+360)) = d
	*I(p.Add(a, v(u(l0))+304)) = -1
	*I(p.Add(a, v(u(l0))+296)) = 10
	*B(p.Add(a, v(u(l0))+236)) = b(c)
	*I(p.Add(a, v(u(l0))+232)) = c
	base.AtomicStore32_8(m, l0, i(196), c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4))) = 91118598
	*B(p.Add(a, v(u(l0))+238)) = b(c)
	*B(p.Add(a, v(u(l0))+452)) = b(c)
	*J(p.Add(a, v(u(l0))+376)) = d
	*I(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, v(u(l0))+300)) = c
	*J(p.Add(a, v(u(l0))+164)) = d
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(212), 4)))))
	g = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+376)), 0, 4)))
	if f == k {
	} else {
		l = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(212), 4))), u(l))
		n = *I(p.Add(a, v(u(l0))+36))
		*I(p.Add(a, v(u(l0))+36)) = n & 536870911
	}
	*I(p.Add(a, v(u(l0))+496)) = 0
	o = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(464), 8))), base.Ui64(j(1))))
	return
}
func Fn59469(m *base.Module, l0 int32, l1 int32) int32 {
	t := m.M
	var g, h, e, j, a, l, c, k, f, b, n, d, o, q, r, s i
	g = l0
	h = l1
c:
	e = 256
	j = g
d:
	a = i(*B(p.Add(t, base.MemoryEA(m, v(u(j)), 0, 1))))
	if a == 32 {
		goto a
	}
	if a == 45 {
		goto a
	}
	if a == 95 {
		goto a
	}
	if 4 < u((a+-9)&255) {
		goto e
	}
a:
	e = e + 256
	j = j + 1
	goto d
f:
	return s
e:
	if a == 0 {
		c = e
		goto g
	}
	if u((a+-65)&255) < 26 {
		goto h
	}
	l = a
i:
	c = l + e
g:
	k = h
	f = 256
j:
	b = i(*B(p.Add(t, base.MemoryEA(m, v(u(k)), 0, 1))))
	if b == 32 {
		goto b
	}
	if b == 45 {
		goto b
	}
	if b == 95 {
		goto b
	}
	if 4 < u((b+-9)&255) {
		goto k
	}
b:
	k = k + 1
	f = f + 256
	goto j
h:
	l = a | 32
	goto i
k:
	if b == 0 {
		d = f
		goto l
	}
	if u((b+-65)&255) < 26 {
		goto m
	}
	n = b
n:
	d = n + f
l:
	if (d|c)&255 != 0 {
		goto o
	}
	s = 0
p:
	goto f
m:
	n = b | 32
	goto n
o:
	if c == d {
		goto q
	}
	o = 255
	q = c&o - d&o
	if q != 0 {
		s = q
		goto p
	}
q:
	r = 8
	g = g + c>>(uint(r)%32)
	h = h + d>>(uint(r)%32)
	goto c
}
func Fn59576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, q, b, g, r, l, s, t, c, n, w, o, x, e, d, y i
	var z, A, B, C, D, E, F, G, J, K, L, N, O i
	var P, Q, R j
	_, _, _ = B, G, N
	f = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	g = Fn60464(m, f, 207467, 9359917, f, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = Fn60466(m, g, 298882, g, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(t)
	*I(p.Add(a, u(l0))) = 11515044
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	c = 0
	n = Fn59470(m, 4106)
	a = m.M
	if n == c {
		e = c
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2+i(k[67]))), 0, 4)))
	o = Fn59471(m, w, l1)
	a = m.M
	if o == 0 {
		e = c
		goto c
	}
	x = Fn59472(m, o+11230288, c)
	a = m.M
	e = x
c:
	d = Fn60471(m, l, e, b+28, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+20)) = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < z {
		goto d
	}
	*I(p.Add(a, v(u(b))+24)) = d
	A = *I(p.Add(a, v(u(b))+28))
	B = Fn60346(m, l0, 1, b+24, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+12)) = d
f:
	Fn60451(m, l, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	m.G0 = b + 32
	return
a:
	return
b:
	F = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn60353(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
d:
	Fn60339(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto f
e:
	D = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto b
g:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn60353(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn59678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, d, x, P, Q, o, y, e, g, R, S, j, U, z, V i
	var A, C, q, D, E, W, r, F, G, X, J, Y, K, L, Z, f i
	var k, l, n, aa, N, b, O, ab, ac, ad, ae, s, t, af, ag, ah i
	var ai, w i
	c = l2
d:
	if c == l1 {
		w = c
		goto e
	}
	h = c + -2
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	if d&63488 == 55296 {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+i(u(d)>>5)&2046)), 0, 2))))
	f = h
	k = d
	l = x
	n = d&63 + Q
a:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	N = 1
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa+n<<(uint(N)%32))), 0, 2))))
	O = 0
	if b&N == O {
		s = O
		goto b
	}
	if b != 1 {
		goto i
	}
	t = 1
f:
	if t != 0 {
		w = c
		goto e
	}
	af = i(*H(p.Add(a, v(u(l0))+6)))
	if u(k) < u(af) {
		goto g
	}
	ag = i(*H(p.Add(a, v(u(l0))+18)))
	if u(b) < u(ag&65535) {
		goto g
	}
	ah = i(*H(p.Add(a, v(u(l0))+26)))
	ai = i(*H(p.Add(a, v(u(l0))+22)))
	if u(b) < u(ai) {
		c = f
		goto d
	}
	if u(ah&65535) <= u(b) {
		c = f
		goto d
	}
	w = f
e:
	return w
g:
	return f
h:
	if h == l1 {
		goto c
	}
	if d&1024 == 0 {
		goto c
	}
	o = c + -4
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if y&64512 != 55296 {
		goto c
	}
	e = d + y<<10 + -56613888
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if e < R {
		goto j
	}
	S = *I(p.Add(a, v(u(g))+12))
	f = o
	k = e
	l = g
	n = S + -2
	goto a
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	f = h
	k = d
	l = L
	n = Z + -1
	goto a
j:
	j = *I(p.Add(a, u(g)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 1))))
	if U != 0 {
		goto k
	}
	z = 2040
l:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+e>>14<<1+z)), 0, 2))))
	A = i(*T(p.Add(a, base.MemoryEA(m, v(u(j+i(u(e)>>8)&62+V<<1)), 0, 2))))
	C = A & 65535
	q = i(u(e) >> 4)
	D = q & 31
	if A < 0 {
		goto m
	}
	E = 1
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+D<<(uint(E)%32)+C<<(uint(E)%32))), 0, 2))))
	K = W
n:
	f = o
	k = e
	l = g
	n = K + e&15
	goto a
k:
	z = 128
	goto l
m:
	r = 1
	F = 2
	G = j + C&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + i(u(D)>>(uint(F)%32))&6
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	J = q & 7 << (uint(r) % 32)
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+J)), 2, 2))))
	K = X<<(uint(J+F)%32)&196608 | Y
	goto n
b:
	t = s
	goto f
i:
	if l3 == 0 {
		s = 1
		goto b
	}
	ab = i(*H(p.Add(a, v(u(l0))+22)))
	if u(b) < u(ab) {
		goto o
	}
	ac = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(ac&65535) <= u(b)) {
		t = base.B2i32(u(b&6) < 3)
		goto f
	}
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad+b&65534)), 0, 2))))
	s = base.B2i32(u(ae) < 512)
	goto b
}
func Fn60056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, s, t, h, w, j, k, f, l, c, n, g, B, x, C i
	var D, E, o, d, e, F, q, y, r, z, G i
	A = m.G0
	b = A - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = l2 & 2147483647
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = base.I32_rem_s(h^67108864, w)
	k = 0
	f = j
	l = w
	c = -1
d:
	n = t + f*12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if g != h {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = s
	B = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, u(b))) = x
	*I(p.Add(a, v(u(b))+4)) = s
	*I(p.Add(a, v(u(b))+8)) = x
	C = m.T0[B].(func(*base.Module, i, i) i)(m, b+4, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		z = n
		goto f
	}
	E = *I(p.Add(a, v(u(l0))+28))
	d = E
	e = c
b:
	if k != 0 {
		q = k
		goto g
	}
	F = base.I32_rem_s(h, d+-1)
	q = F + 1
g:
	y = base.I32_rem_s(q+f, d)
	if y != j {
		k = q
		f = y
		l = d
		c = e
		goto d
	}
	if -1 < e {
		r = e
		goto c
	}
	if g != -2147483647 {
		goto h
	}
	r = j
c:
	z = t + r*12
f:
	m.G0 = b + 16
	return z
h:
	Fn9185(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if -1 < g {
		d = l
		e = c
		goto b
	}
	if c < 0 {
		goto i
	}
	o = c
j:
	if g == -2147483647 {
		r = o
		goto c
	}
	d = l
	e = o
	goto b
a:
	return 0
i:
	o = f
	goto j
}
func Fn60363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var q, r, F, g, e, s, h, t, w, a, x, j, f, G, d, J i
	var k, l, K, y, z, n, o, A, B, C, D, E, b i
	q = i(*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if q&1 != 0 {
		b = 255
		goto a
	}
	r = 0
	F = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = base.I32_extend16_s(q)
	if g < r {
		goto b
	}
	e = g >> 5
c:
	if l1 < e {
		goto d
	}
	s = e
e:
	if l1 < 0 {
		goto f
	}
	h = s
g:
	t = e - h
	if l2 < t {
		goto h
	}
	w = t
i:
	if l2 < 0 {
		goto j
	}
	a = w
k:
	if l3 != 0 {
		goto l
	}
	b = base.B2i32(a != 0)
a:
	return base.I32_extend8_s(b)
b:
	e = F
	goto c
d:
	s = l1
	goto e
f:
	h = 0
	goto g
h:
	w = l2
	goto i
j:
	a = r
	goto k
l:
	x = l4 << 1
	j = l3 + x
	if -1 < l5 {
		d = l5
		goto m
	}
	f = 0
n:
	G = i(*H(p.Add(c, base.MemoryEA(m, v(u(j+x+f)), 0, 2))))
	if G != 0 {
		f = f + 2
		goto n
	}
	d = (f + 0) >> 1
m:
	J = base.B2i32(a < d)
	k = base.B2i32(d < a) - J
	if a < d {
		goto o
	}
	l = d
p:
	if l < 1 {
		b = k
		goto a
	}
	K = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g&2 != 0 {
		goto q
	}
	y = K
r:
	z = y + h<<1
	if z == j {
		b = k
		goto a
	}
	n = j
	o = z
	A = l + 1
s:
	B = i(*H(p.Add(c, base.MemoryEA(m, v(u(o)), 0, 2))))
	C = i(*H(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 2))))
	if B != C {
		goto t
	}
	D = 2
	E = A + -1
	if 1 < E {
		n = n + D
		o = o + D
		A = E
		goto s
	}
	b = k
	goto a
o:
	l = a
	goto p
q:
	y = l0 + 6
	goto r
t:
	b = i(u(B-C)>>15) | 1
	goto a
}
func Fn60451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, c, l, e, n, o, b, q, f, r, s, g, t, w, x i
	var h, y, z i
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto e
	}
	Fn60452(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto d
	}
	if c == 11206224 {
		goto d
	}
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if e == l {
		goto f
	}
	n = *I(p.Add(a, k[68]))
	m.T0[e].(func(*base.Module, i, i))(m, n, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 11206224 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b == l0+20 {
		goto c
	}
	q = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if f == q {
		goto g
	}
	r = *I(p.Add(a, k[68]))
	m.T0[f].(func(*base.Module, i, i))(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = g
	*I(p.Add(a, v(u(l0))+16)) = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if t != 19700503 {
		goto a
	}
	if l0 == 11206224 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if w != 19641227 {
		goto a
	}
	x = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if h == x {
		goto h
	}
	y = *I(p.Add(a, k[68]))
	m.T0[h].(func(*base.Module, i, i))(m, y, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return
a:
	return
b:
	return
f:
	Fn9058(m, c)
	a = m.M
	goto d
g:
	Fn9058(m, b)
	a = m.M
	goto c
h:
	Fn9058(m, l0)
	a = m.M
	goto a
}
func Fn60508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, e, z, A, B, C, D, E, l, F, k, r, n, s, G i
	var J, b, f, t, o, K, w, L, N, O, x, P, q, Q, d, g i
	var R, S, T, U, h i
	var V j
	_ = S
	y = m.G0
	c = y - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e&-2 != 8 {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	m.T0[B].(func(*base.Module, i, i, i))(m, c+16, l0, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = Fn60507(m, z, c+16, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	h = D
a:
	m.G0 = c + 32
	return h
e:
	l = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l < F {
		h = l
		goto a
	}
	if l1 != 0 {
		goto f
	}
	if l2 != 0 {
		goto d
	}
g:
	*I(p.Add(a, u(l3))) = 15
	h = 1
	goto a
c:
	return 0
h:
	k = *I(p.Add(a, v(u(l0))+4))
	r = c + 16
	if e&-268435456 != 1610612736 {
		goto i
	}
	n = e & 268435455
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	if s <= n {
		goto j
	}
	G = *I(p.Add(a, v(u(k))+24))
	b = G + n<<1
k:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if f&64512 == 56320 {
		goto l
	}
	if f == 0 {
		w = b
		goto m
	}
	t = b
n:
	o = t + 2
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if K != 0 {
		t = o
		goto n
	}
	w = o
m:
	d = b
	g = (w - b) >> 1
b:
	if r == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = g
o:
	if d == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	S = Fn60346(m, l1, 1, c+12, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+4)) = d
	h = 1
	goto a
r:
	if l2 != 0 {
		goto h
	}
	goto g
d:
	*I(p.Add(a, u(l3))) = 1
	h = l
	goto a
f:
	if -1 < l2 {
		goto r
	}
	goto d
p:
	*I(p.Add(a, u(l3))) = 17
	h = 0
	goto a
i:
	x = 0
	if 268435455 < u(e) {
		d = x
		g = x
		goto b
	}
	if e != 0 {
		goto s
	}
	q = 11533088
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	d = q + 4
	g = Q
	goto b
j:
	J = *I(p.Add(a, v(u(k))+8))
	b = J + (n-s)<<1
	goto k
l:
	if !(57326 < u(f)) {
		d = b + 2
		g = f & 1023
		goto b
	}
	if !(57342 < u(f)) {
		L = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		d = b + 4
		g = f<<16 | L + 537985024
		goto b
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	d = b + 6
	g = N<<16 | O
	goto b
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	q = P + e<<2
	goto t
q:
	U = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto c
}
func Fn61029(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, c i
	_, _ = e, t
	d = m.G0
	a = d - 656
	m.G0 = a
	e = Fn52070(m, a, l0, 9359917, 886735, 260)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9214(m, a, a+512)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 536, 4)))
	if j&57344 != 40960 {
		goto b
	}
	k = *I(p.Add(b, base.MemoryEA(m, 0, 14890256, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn52175(m, a, 16)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
c:
	J = m.G1
	K = *I(p.Add(b, base.MemoryEA(m, v(u(J+496)), 0, 4)))
	c = K
f:
	m.G0 = a + 656
	return c
a:
	return 0
e:
	t = Fn52070(m, a, l0, 9359917, 954014, 260)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9214(m, a, a+512)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 536, 4)))
	if z&57344 != 40960 {
		goto d
	}
	A = 0
	B = *I(p.Add(b, base.MemoryEA(m, 0, 14890256, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, a)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	E = Fn52175(m, a, 16)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	c = A
	goto f
b:
	r = Fn52231(m, a, 16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	goto e
d:
	G = Fn52231(m, a, 16)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	c = 0
	goto f
}
func Fn61795(m *base.Module) {
	a := m.M
	var f, aO, aP, D, aQ, E, ah, aR, g, aS, aT, aU, aV, aW, ai, aj i
	var aX, aY, aZ, h, a0, a1, F, a2, G, ak, a3, j, a4, a5, a6, a7 i
	var a8, al, am, a9, ba, bb, H, bc, bd, J, be, K, an, bf, l, bg i
	var bh, bi, bj, bk, ao, ap, bl, bm, bn, L, bo, bp, N, bq, O, aq i
	var br, n, bs, bt, bu, bv, ar, as, bw, bx, by, P, bz, bA, Q, bB i
	var R, at, bC, o, bD, bE, bF, bG, au, av, bH, bI, bJ, b, bK, bL i
	var aw, t, bM, bN, w, bO, bP, bQ, bR, bS, bT, ax, S, bU, bV, T i
	var bW, V, ay, bX, q, bY, bZ, b0, b1, az, aA, b2, b3, b4, W, b5 i
	var b6, X, b7, Y, aB, b8, r, b9, ca, cb, cc, aC, aD, cd, ce, cf i
	var Z, cg, ch, aa, ci, ab, aE, cj, s, ck, cl, cm, cn, aF, aG, co i
	var cp, cq, ac, cr, cs, ad, ct, ae, aH, cu, af, cv, aI, cw, cx, cy i
	var c, cz, cA, aJ, x, cB, cC, y, cD, cE, cF, cG, cH, cI, aK, d i
	var cJ, aL, z, cK, cL, A, cM, cN, cO, cP, cQ, cR, ag, e, cS, aM i
	var B, cT, cU, C, cV, cW, cX, cY, cZ, c0, aN i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aV, aX, aY, a2, a7, a9, ba, be, bj, bl, bm, bq, bu, bw, bx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bF, bH, bI, bM, bN, bO, bP, bR, bW, b0, b2, b3, b7, cb, cd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ce, ci, cm, co, cp, ct, cw, cx, cB, cC, cD, cE, cG, cK, cL, cM
	_, _, _, _, _, _, _ = cN, cP, cT, cU, cV, cW, cY
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18543032, 4)))
	aO = base.AtomicLoad32_8u(m, f, i(4))
	if aO != 1 {
	} else {
		aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4244), 4)))))
		D = f + 4248
		aQ = Fn9546(m, D)
		a = m.M
		E = 0
		for {
			ah = f + 148 + E
			aR = 0
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4)))))
			if g == aR {
			} else {
				aS = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
				aT = 72
				aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
				aV = 68
				aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
				Fn61770(m, aS, aU, aT, aW)
				a = m.M
				ai = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4))), u(ai))
				Fn9018(m, g, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), u(ai))
			}
			aj = E + 4
			if aj != 4096 {
				E = aj
				continue
			}
			break
			break
		}
		aX = Fn9550(m, D)
		a = m.M
		aY = Fn9544(m, D)
		a = m.M
		aZ = 0
		base.AtomicStore32_8(m, f, i(4), aZ)
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18543036, 4)))
	a0 = base.AtomicLoad32_8u(m, h, i(4))
	if a0 != 1 {
	} else {
		a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(4244), 4)))))
		F = h + 4248
		a2 = Fn9546(m, F)
		a = m.M
		G = 0
		for {
			ak = h + 148 + G
			a3 = 0
			j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ak, i(0), 4)))))
			if j == a3 {
			} else {
				a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
				a5 = 72
				a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
				a7 = 68
				a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
				Fn61770(m, a4, a6, a5, a8)
				a = m.M
				al = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4))), u(al))
				Fn9018(m, j, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ak, i(0), 4))), u(al))
			}
			am = G + 4
			if am != 4096 {
				G = am
				continue
			}
			break
			break
		}
		a9 = Fn9550(m, F)
		a = m.M
		ba = Fn9544(m, F)
		a = m.M
		bb = 0
		base.AtomicStore32_8(m, h, i(4), bb)
	}
	H = 18543040
	bc = base.AtomicLoad32_8u(m, H, i(4))
	if bc != 1 {
	} else {
		bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H, i(4244), 4)))))
		J = 18547288
		be = Fn9546(m, J)
		a = m.M
		K = 0
		for {
			an = 18543188 + K
			bf = 0
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, an, i(0), 4)))))
			if l == bf {
			} else {
				bg = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
				bh = 72
				bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
				bj = 68
				bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
				Fn61770(m, bg, bi, bh, bk)
				a = m.M
				ao = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4))), u(ao))
				Fn9018(m, l, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(0), 4))), u(ao))
			}
			ap = K + 4
			if ap != 4096 {
				K = ap
				continue
			}
			break
			break
		}
		bl = Fn9550(m, J)
		a = m.M
		bm = Fn9544(m, J)
		a = m.M
		bn = 0
		base.AtomicStore32_8(m, H, i(4), bn)
	}
	L = 18547316
	bo = base.AtomicLoad32_8u(m, L, i(4))
	if bo != 1 {
	} else {
		bp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(1172), 4)))))
		N = 18548492
		bq = Fn9546(m, N)
		a = m.M
		O = 0
		for {
			aq = 18547464 + O
			br = 0
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aq, i(0), 4)))))
			if n == br {
			} else {
				bs = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
				bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
				bu = 68
				bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
				Fn61770(m, bs, bt, 64, bv)
				a = m.M
				ar = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4))), u(ar))
				Fn9018(m, n, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aq, i(0), 4))), u(ar))
			}
			as = O + 4
			if as != 1024 {
				O = as
				continue
			}
			break
			break
		}
		bw = Fn9550(m, N)
		a = m.M
		bx = Fn9544(m, N)
		a = m.M
		by = 0
		base.AtomicStore32_8(m, L, i(4), by)
	}
	P = 18548520
	bz = base.AtomicLoad32_8u(m, P, i(4))
	if bz != 1 {
	} else {
		bA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(16532), 4)))))
		Q = 18565056
		bB = Fn9546(m, Q)
		a = m.M
		R = 0
		for {
			at = 18548668 + R
			bC = 0
			o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, at, i(0), 4)))))
			if o == bC {
			} else {
				bD = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
				bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
				bF = 68
				bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
				Fn61770(m, bD, bE, 704, bG)
				a = m.M
				au = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4))), u(au))
				Fn9018(m, o, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, at, i(0), 4))), u(au))
			}
			av = R + 4
			if av != 16384 {
				R = av
				continue
			}
			break
			break
		}
		bH = Fn9550(m, Q)
		a = m.M
		bI = Fn9544(m, Q)
		a = m.M
		bJ = 0
		base.AtomicStore32_8(m, P, i(4), bJ)
	}
	b = 18647936
	bK = 0
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 18695392, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18695400, 4)))
	if aw == bK {
	} else {
		Fn9058(m, aw)
		a = m.M
		t = 1
		base.AtomicStore32_8(m, b, i(192), t)
		bM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(t)))
		bN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(t)))
		w = 4 * bL
		bO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(w)))
		bP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(w)))
		bQ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(t)))
		if bQ != 0 {
		} else {
			bR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		bS = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(w)))
		if u(w) <= u(bS) {
		} else {
			bT = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(bT))
		}
	}
	ax = 0
	*I(p.Add(a, k[69])) = ax
	*I(p.Add(a, k[70])) = ax
	S = 18565084
	bU = base.AtomicLoad32_8u(m, S, i(4))
	if bU != 1 {
	} else {
		bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(4244), 4)))))
		T = 18569332
		bW = Fn9546(m, T)
		a = m.M
		V = 0
		for {
			ay = 18565232 + V
			bX = 0
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ay, i(0), 4)))))
			if q == bX {
			} else {
				bY = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
				bZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
				b0 = 68
				b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
				Fn61770(m, bY, bZ, 9216, b1)
				a = m.M
				az = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4))), u(az))
				Fn9018(m, q, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ay, i(0), 4))), u(az))
			}
			aA = V + 4
			if aA != 4096 {
				V = aA
				continue
			}
			break
			break
		}
		b2 = Fn9550(m, T)
		a = m.M
		b3 = Fn9544(m, T)
		a = m.M
		b4 = 0
		base.AtomicStore32_8(m, S, i(4), b4)
	}
	W = 18569360
	b5 = base.AtomicLoad32_8u(m, W, i(4))
	if b5 != 1 {
	} else {
		b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(1172), 4)))))
		X = 18570536
		b7 = Fn9546(m, X)
		a = m.M
		Y = 0
		for {
			aB = 18569508 + Y
			b8 = 0
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aB, i(0), 4)))))
			if r == b8 {
			} else {
				b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
				ca = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
				cb = 68
				cc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
				Fn61770(m, b9, ca, 224, cc)
				a = m.M
				aC = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4))), u(aC))
				Fn9018(m, r, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(0), 4))), u(aC))
			}
			aD = Y + 4
			if aD != 1024 {
				Y = aD
				continue
			}
			break
			break
		}
		cd = Fn9550(m, X)
		a = m.M
		ce = Fn9544(m, X)
		a = m.M
		cf = 0
		base.AtomicStore32_8(m, W, i(4), cf)
	}
	Z = 18570564
	cg = base.AtomicLoad32_8u(m, Z, i(4))
	if cg != 1 {
	} else {
		ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Z, i(4244), 4)))))
		aa = 18574812
		ci = Fn9546(m, aa)
		a = m.M
		ab = 0
		for {
			aE = 18570712 + ab
			cj = 0
			s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aE, i(0), 4)))))
			if s == cj {
			} else {
				ck = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
				cl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(72), 4)))))
				cm = 68
				cn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
				Fn61770(m, ck, cl, 512, cn)
				a = m.M
				aF = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4))), u(aF))
				Fn9018(m, s, 80)
				a = m.M
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aE, i(0), 4))), u(aF))
			}
			aG = ab + 4
			if aG != 4096 {
				ab = aG
				continue
			}
			break
			break
		}
		co = Fn9550(m, aa)
		a = m.M
		cp = Fn9544(m, aa)
		a = m.M
		cq = 0
		base.AtomicStore32_8(m, Z, i(4), cq)
	}
	ac = 18574840
	cr = base.AtomicLoad32_8u(m, ac, i(4))
	if cr != 1 {
	} else {
		cs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(1172), 4)))))
		ad = 18576016
		ct = Fn9546(m, ad)
		a = m.M
		ae = 0
		for {
			aH = 18574988 + ae
			cu = 0
			af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aH, i(0), 4)))))
			if af == cu {
			} else {
				Fn61640(m, cs, af)
				a = m.M
				Fn9018(m, af, 144)
				a = m.M
				cv = 0
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aH, i(0), 4))), u(cv))
			}
			aI = ae + 4
			if aI != 1024 {
				ae = aI
				continue
			}
			break
			break
		}
		cw = Fn9550(m, ad)
		a = m.M
		cx = Fn9544(m, ad)
		a = m.M
		cy = 0
		base.AtomicStore32_8(m, ac, i(4), cy)
	}
	c = 18649984
	cz = 0
	cA = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	aJ = *I(p.Add(a, k[71]))
	if aJ == cz {
	} else {
		Fn9058(m, aJ)
		a = m.M
		x = 1
		base.AtomicStore32_8(m, c, i(192), x)
		cB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(200), 4))), base.Ui32(x)))
		cC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(212), 4))), base.Ui32(x)))
		y = 32 * cA
		cD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(208), 4))), base.Ui32(y)))
		cE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), base.Ui32(y)))
		cF = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(x)))
		if cF != 0 {
		} else {
			cG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(216), 4))), base.Ui32(i(1))))
		}
		cH = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), base.Ui32(y)))
		if u(y) <= u(cH) {
		} else {
			cI = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(224), 4))), u(cI))
		}
	}
	aK = 0
	*I(p.Add(a, k[71])) = aK
	d = 18650240
	cJ = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	aL = *I(p.Add(a, k[72]))
	if aL == aK {
	} else {
		Fn9058(m, aL)
		a = m.M
		z = 1
		base.AtomicStore32_8(m, d, i(192), z)
		cK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(200), 4))), base.Ui32(z)))
		cL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(212), 4))), base.Ui32(z)))
		A = 216 * cJ
		cM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(208), 4))), base.Ui32(A)))
		cN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(220), 4))), base.Ui32(A)))
		cO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(z)))
		if cO != 0 {
		} else {
			cP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4))), base.Ui32(i(1))))
		}
		cQ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(A)))
		if u(A) <= u(cQ) {
		} else {
			cR = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(cR))
		}
	}
	ag = 0
	*I(p.Add(a, k[72])) = ag
	e = 18650496
	cS = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(18695460), 4)))))
	if aM == ag {
	} else {
		Fn9058(m, aM)
		a = m.M
		B = 1
		base.AtomicStore32_8(m, e, i(192), B)
		cT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(200), 4))), base.Ui32(B)))
		cU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(212), 4))), base.Ui32(B)))
		C = 36 * cS
		cV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(208), 4))), base.Ui32(C)))
		cW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(220), 4))), base.Ui32(C)))
		cX = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(B)))
		if cX != 0 {
		} else {
			cY = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(216), 4))), base.Ui32(i(1))))
		}
		cZ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), base.Ui32(C)))
		if u(C) <= u(cZ) {
		} else {
			c0 = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(224), 4))), u(c0))
		}
	}
	aN = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aN, i(18695460), 4))), u(aN))
	return
}
func Fn61856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, d, c, o, q, r, s, t, w, e, x, y, z, f, g, A i
	var C, D, E i
	var F, l j
	_ = q
	n = m.G0
	d = n - 16
	m.G0 = d
	c = Fn61857(m, 18570564, d+12, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = F
	q = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700613, 1))))
	*B(p.Add(a, v(u(c))+5)) = b(r)
	s = i(*B(p.Add(a, k[73])))
	t = i(*B(p.Add(a, k[74])))
	w = s & t
	*B(p.Add(a, v(u(c))+4)) = b(w)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if u(e+-5) < 4 {
		goto c
	}
	if e != 15 {
		goto d
	}
c:
	x = i(*H(p.Add(a, u(l1))))
	y = i(*H(p.Add(a, v(u(l1))+4)))
	f = x + y + 1
e:
	g = f & 65535
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, c+30, l1+6, g)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4))) = l6
	*I(p.Add(a, v(u(c))+432)) = l5
	*I(p.Add(a, v(u(c))+428)) = l4
	*I(p.Add(a, v(u(c))+424)) = l3
	*I(p.Add(a, v(u(c))+420)) = l2
	A = i(*H(p.Add(a, v(u(l1))+4)))
	C = *I(p.Add(a, u(l1)))
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+448)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = l
	*I(p.Add(a, v(u(c))+24)) = C
	*H(p.Add(a, v(u(c))+28)) = h(A)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	E = D&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(E))
b:
	m.G0 = d + 16
	return c
a:
	return 0
d:
	z = i(*H(p.Add(a, u(l1))))
	f = z
	goto e
}
func Fn61923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, n, e, c, o, q, l, f, h, r, s, t i
	var d, g j
	k = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	c = Fn61924(m, 18609172, e+12, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if c == 0 {
	} else {
		if l1 == 64 {
			h = k
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(q+l1*112)), 56, 4)))
			f = Fn9478(m, l)
			a = m.M
			if f == 0 {
				h = f
			} else {
				base.MemoryCopy(m, c+4, l, f)
				h = f
			}
		}
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = d
		r = 0
		*B(p.Add(a, v(u(c))+200)) = b(r)
		*I(p.Add(a, v(u(c))+196)) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = d
		g = -1
		*J(p.Add(a, v(u(c))+224)) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = d
		*J(p.Add(a, v(u(c))+256)) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = d
		*J(p.Add(a, v(u(c))+288)) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 8))) = d
		*J(p.Add(a, v(u(c))+320)) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = d
		s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
		t = s&-4 + 6
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(t))
	}
	m.G0 = e + 16
	return c
}
func Fn63565(m *base.Module, l0 int32) int32 {
	var P u
	a := m.M
	var g, Q, h, q, r, c, s, t, w, d, R, b, j, S, T, V i
	var x, y, W, X, z, Y, Z, aa, ab, A, ac, ad, ae, C, D, af i
	var E, k, F, G, ag, H, l, K, ah, ai, L, aj, N, O, ak, al i
	var e, n, o, f i
	g = 137
	Q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if Q != 1 {
		f = g
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+84)) = h
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, v(u(l0))+88)) = q
	if 2 < u(h) {
		f = g
		goto b
	}
	r = h
	c = q
e:
	P++
	if P&4095 == 0 {
		base.SpinRelax()
	}
	switch r + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		e = 0
	}
a:
	n = 1
	*I(p.Add(a, v(u(l0))+88)) = n
	o = e + n
	*I(p.Add(a, v(u(l0))+84)) = o
	if u(o) < 3 {
		r = o
		c = n
		goto e
	}
	f = g
b:
	return f
c:
	f = 0
	goto b
g:
	if c != 0 {
		goto h
	}
	*J(p.Add(a, v(u(l0))+84)) = 4294967299
	return 137
f:
	s = 1
	if c == 0 {
		e = s
		goto a
	}
	t = c + -1
	if t == 79 {
		e = s
		goto a
	}
	w = 1
	*I(p.Add(a, v(u(l0))+92)) = w
	*I(p.Add(a, v(u(l0))+96)) = c + w
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11541360, 4)))
	R = m.G0
	b = R - 64
	m.G0 = b
	j = d + 24
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if S != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = j
d:
	z = 128
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(j+z)), 0, 4)))
	*I(p.Add(a, v(u(l0))+24)) = Y
	base.MemoryFill(m, b+8, i(0), i(56))
	Fn61605(m, d+192, b+8)
	a = m.M
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aa = *I(p.Add(a, v(u(b))+8))
	ab = *I(p.Add(a, v(u(b))+12))
	A = aa - ab
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = Z + A
	ac = *I(p.Add(a, v(u(b))+32))
	ad = *I(p.Add(a, v(u(b))+16))
	ae = *I(p.Add(a, v(u(b))+20))
	C = ad - ae
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = ac + C
	D = *I(p.Add(a, v(u(b))+36))
	af = *I(p.Add(a, v(u(b))+44))
	E = D - af
	if u(D) < u(E) {
		goto k
	}
	k = E
l:
	*I(p.Add(a, v(u(b))+36)) = k
	F = C - k
	*I(p.Add(a, v(u(b))+56)) = F
	G = *I(p.Add(a, v(u(b))+28))
	ag = *I(p.Add(a, v(u(b))+40))
	H = G - ag
	if u(G) < u(H) {
		goto m
	}
	l = H
n:
	*I(p.Add(a, v(u(b))+28)) = l
	K = A - l
	*I(p.Add(a, v(u(b))+48)) = K
	if -1 < K {
		goto o
	}
	*I(p.Add(a, v(u(b))+48)) = 0
o:
	if -1 < F {
		goto p
	}
	*I(p.Add(a, v(u(b))+56)) = 0
p:
	base.MemoryCopy(m, l0+28, b+8, i(56))
	m.G0 = b + 64
	goto c
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4)))
	V = Fn27273(m)
	a = m.M
	x = *I(p.Add(a, v(u(d))+156))
	if u(V+-1) < u(T) {
		goto q
	}
	y = j
r:
	*I(p.Add(a, v(u(l0))+20)) = y
	if x == 0 {
		goto d
	}
	W = *I(p.Add(a, v(u(d))+164))
	X = Fn27273(m)
	a = m.M
	if u(X+-1) < u(W) {
		z = 136
		goto j
	}
	goto d
q:
	y = x
	goto r
k:
	k = 0
	goto l
m:
	l = 0
	goto n
h:
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if !(u(c) <= u(ah)) {
		ai = *I(p.Add(a, v(u(l0))+84))
		e = ai
		goto a
	}
	L = 0
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(18701436), 4)))))
	N = *I(p.Add(a, v(u(l0))+84))
	O = aj + c*192 + -192
	if O == L {
		e = N
		goto a
	}
	*I(p.Add(a, v(u(l0))+92)) = N
	ak = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+96)) = ak + 1
	Fn63567(m, l0, O)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto c
	}
	return 0
}
func Fn63597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, e, y, z, A, f, C, n, D, E, F, G, g, K i
	var L, o, N, O, P, Q, q, R, S, T, V, r, W, X, Y, Z i
	var s, t, w, aa, ab, ac, ad, ae, af, ag, ah, x i
	var d, ai, aj, ak, al, am, an, ao, ap j
	_, _, _ = P, T, Y
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l == k {
		goto e
	}
	c = l
	e = l3 + 4
f:
	if l4 == 0 {
		goto g
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	n = y
h:
	switch n & 65535 {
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
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if x != 0 {
		c = x
		e = e + 4
		goto f
	}
e:
	return 0
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(u(f)>>3))), 0, 1))))
	if i(u(C)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	n = f
	goto h
c:
	s = 0
	t = *I(p.Add(a, v(u(c))+12))
	if t == s {
		goto m
	}
	w = t + s
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ac = aa | ab
	*B(p.Add(a, u(w))) = b(ac)
n:
	goto a
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if ao == 0 {
		goto c
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, j, i) i)(m, c, ap, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto a
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if am == 0 {
		goto c
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8)))
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i, j, i) i)(m, c, an, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	goto a
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if ak == 0 {
		goto c
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, c, al, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	goto a
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch E + -1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	case 7:
		goto s
	}
b:
	goto a
s:
	L = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = d
	goto b
r:
	K = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = u(d)
	goto b
q:
	g = *I(p.Add(a, v(u(c))+4))
	ai = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(ai)
	aj = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(aj)
	*B(p.Add(a, u(g))) = b(d)
	goto b
p:
	G = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))) = h(d)
	goto b
o:
	F = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(d)
	goto b
d:
	return 0
m:
	ad = i(*B(p.Add(a, v(u(c))+16)))
	if ad != 1 {
		goto t
	}
	ae = 1
	*B(p.Add(a, v(u(c))+17)) = b(ae)
	af = m.G1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+384)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = ah
t:
	goto n
}
func Fn65313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, s, g, P, ah, c, t, Q, w, R, x, ai, aj, ak, al, l i
	var n, f, am, an, ao, T, ap, aq, ar, o, U, V, W, X, b, Y i
	var Z, y, aa, z, ab, A, ac, C, ad, d, D, ae, E, af, h, F i
	var as, at, e, G, k, K, q, r, L, N, O j
	ag = m.G0
	s = ag - 16
	m.G0 = s
	g = l1 + l2
h:
	if u(g) <= u(l1) {
		goto i
	}
	P = g + -1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ah == 32 {
		g = P
		goto h
	}
i:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	t = l1
	G = as
	K = at
	c = t
	e = G
	k = K
j:
	if u(g) <= u(c) {
		f = 0
		goto c
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = Q & 255
	R = 0
	if R <= Q {
		goto d
	}
	x = Fn65293(m, c, c, g)
	a = m.M
	switch x {
	case 0:
		f = x
		goto c
	case 1:
		goto d
	case 2:
		goto k
	default:
		l = x
		n = R
	case 4:
		goto l
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 4))) = n
	f = l
c:
	switch f {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	T = -1
	switch f + T {
	case 0:
		goto o
	case 1:
		goto p
	default:
		C = 0
	case 3:
		goto q
	}
e:
	ad = Fn65303(m, l0, c, f, 1)
	a = m.M
	if ad != 0 {
		goto r
	}
	d = C
s:
	if u(d) < 65536 {
		E = d
		goto f
	}
	D = 255
	ae = 10
	E = d&D + ((i(u(d)>>24)*ae+i(u(d)>>16)&D)*126+i(u(d)>>8)&D)*ae + -18464434
f:
	af = E
t:
	h = af
u:
	q = 63
	F = 255
	r = 8
	L = (e+k&q)*base.I64_extend_i32_u(h&F) + k<<(uint(r)%64) ^ k
	N = (e+L&q+3)*base.I64_extend_i32_u(i(u(h)>>8)&F) + L<<(uint(r)%64) ^ L
	O = (e+N&q+6)*base.I64_extend_i32_u(i(u(h)>>16)&F) + N<<(uint(r)%64) ^ N
	t = c + f
	G = e + 12
	K = (e+O&q+9)*base.I64_extend_i32_u(i(u(h)>>24)) + O<<(uint(r)%64) ^ O
	c = t
	e = G
	k = K
	goto j
m:
	*J(p.Add(a, u(l3))) = k
	*J(p.Add(a, u(l4))) = e
	m.G0 = s + 16
	return
n:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+an)), 0, 1))))
	h = ao
	goto u
d:
	l = 1
	n = w
	goto a
l:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	l = 4
	n = aj<<16 | w<<24 | ak<<8 | al
	goto a
k:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	l = 2
	n = w<<8 | ai
	goto a
b:
	if 32095 < u(b+-33088) {
		goto v
	}
	Y = b & 255
	if 127 < u(Y) {
		goto w
	}
	Z = -64
x:
	A = (Y+i(u(b)>>8)*190+Z)<<1 + 12953588
g:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if ac == 0 {
		C = b
		goto e
	}
	af = ac | -6291456
	goto t
q:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	U = 24
	V = 65280
	W = 8
	X = o<<(uint(U)%32) | o&V<<(uint(W)%32) | (i(u(o)>>(uint(W)%32))&V | i(u(o)>>(uint(U)%32)))
	if X == -29753799 {
		E = T
		goto f
	}
	b = X
	goto b
p:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	b = aq<<8 | ar
	goto b
o:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	b = ap
	goto b
v:
	if 16553210 < u(b+2126971592) {
		goto y
	}
	y = 255
	aa = 10
	A = (b&y+((i(u(b)>>24)*aa+i(u(b)>>16)&y)*126+i(u(b)>>8)&y)*aa)<<1 + 9653212
	goto g
w:
	Z = -65
	goto x
y:
	if 50796032 < u(b+1791851978) {
		C = b
		goto e
	}
	z = 255
	ab = 10
	A = (b&z+((i(u(b)>>24)*ab+i(u(b)>>16)&z)*126+i(u(b)>>8)&z)*ab)<<1 + 9182300
	goto g
r:
	d = ad
	goto s
}
func Fn65591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, j, k, f, l, g, n, o, e, q, r, s, b i
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	d = c & 255
	if !(c < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
		return 1
	}
	if 4294967263 < u(c) {
		goto b
	}
	h = 0
	if u(c) < 4294967234 {
		b = h
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if j&192 != 128 {
		b = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = j&63 | d<<6&1984
	return 2
a:
	return b
b:
	if 4294967279 < u(c) {
		goto c
	}
	k = 0
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 2))))
	if f&49344 != 32896 {
		b = k
		goto a
	}
	l = d << 12 & 61440
	g = l | f<<6&4032
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g | i(u(f)>>8)&63
	if u(g) < 2048 {
		b = k
		goto a
	}
	if u(l) < 57344 {
		goto d
	}
	n = 3
e:
	if 55295 < u(g) {
		goto f
	}
	o = 3
g:
	return o
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e&-1061109512 != -2139062032 {
		b = 0
		goto a
	}
	q = 4
	r = e<<(uint(q)%32)&258048 | d<<18&1835008
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = i(u(e)>>10)&4032 | i(u(e)>>24)&63 | r
	if u(r+-1114112) < 4293918720 {
		goto h
	}
	s = q
i:
	b = s
	goto a
d:
	n = 0
	goto e
f:
	o = n
	goto g
h:
	s = 0
	goto i
}
func Fn65689(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var n, b, o, q, d, r, e, s, t, w, x, f, y, g, z, h i
	var A, B, C, D, E, F, k, G, l, H, J, K, L i
	var c j
	_ = D
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if 499999 < u(o) {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+4))
	d = 100
	r = *I(p.Add(a, u(l0)))
	e = 10000
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+16))
	w = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, v(u(l0))+20))
	c = base.I64_extend_i32_u(q*d+r*e+s)*1000000 + base.I64_extend_i32_u(t*d+w*e+x)
a:
	m.G0 = b + 48
	return c
b:
	f = *I(p.Add(a, v(u(l0))+20))
	if !(58 < u(f)) {
		y = *I(p.Add(a, v(u(l0))+12))
		g = 10000
		z = *I(p.Add(a, v(u(l0))+16))
		h = 100
		A = *I(p.Add(a, v(u(l0))+4))
		B = *I(p.Add(a, u(l0)))
		C = *I(p.Add(a, v(u(l0))+8))
		c = base.I64_extend_i32_u(y*g+f+z*h) + base.I64_extend_i32_u(A*h+B*g+C)*1000000 + 1
		goto a
	}
	base.MemoryCopy(m, b+8, l0, i(40))
	D = Fn65690(m, b+8, 500000000, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		k = 100
		G = *I(p.Add(a, v(u(b))+8))
		l = 10000
		H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		K = *I(p.Add(a, v(u(b))+20))
		L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		c = base.I64_extend_i32_u(F*k+G*l+H)*1000000 + base.I64_extend_i32_u(J*k+K*l+L)
		goto a
	}
	return 0
}
func Fn65792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, l, T, b, gp, c, s, bf, gq, ot, bg, gr, gs, gt, gu, ah i
	var bh, bi, ax, ou, gv, bj, bk, gw, ov, bl, gx, gy, gz, gA, gB, bm i
	var bn, bo, bp, bq, gC, gD, br, ay, ow, gE, bs, bt, ox, bu, gF, gG i
	var gH, gI, bv, oy, gJ, gK, oz, bw, bx, gL, by, gM, gN, gO, bz, gP i
	var gQ, gR, oA, bA, gS, gT, ai, bB, bC, az, oB, gU, bD, bE, gV, oC i
	var bF, gW, gX, gY, bG, bH, bI, bJ, bK, gZ, g0, bL, aA, oD, aB, bM i
	var U, oE, bN, g1, g2, g3, g4, g5, g6, g7, oF, g8, oG, bO, g9, bP i
	var ha, hb, hc, hd, he, hf, hg, oH, bQ, hh, hi, aj, bR, bS, aC, oI i
	var hj, bT, bU, hk, oJ, bV, hl, hm, hn, bW, bX, bY, bZ, b0, ho, hp i
	var b1, aD, oK, aE, b2, V, oL, b3, hq, hr, hs, ht, hu, hv, oM, hw i
	var oN, b4, hx, b5, hy, hz, hA, hB, hC, hD, W, hE, hF, b6, hG, hH i
	var hI, oO, b7, b8, hJ, b9, hK, hL, ca, cb, aF, aG, oP, cc, hM, hN i
	var oQ, cd, hO, hP, hQ, hR, oR, ce, hS, hT, hU, hV, cf, cg, ch, aH i
	var hW, hX, hY, ci, cj, ck, ak, cl, hZ, h0, oS, cm, h1, h2, h3, oT i
	var cn, h4, h5, h6, h7, co, cp, h8, h9, oU, cq, ia, ib, ic, id, ie i
	var oV, cr, cs, ig, ct, ih, ii, ij, ik, il, cu, E, F, y, im, in i
	var io, cv, z, n, cw, g, ip, d, t, cx, iq, oW, cy, ir, is, it i
	var iu, al, cz, cA, aI, oX, iv, cB, cC, iw, oY, cD, ix, iy, iz, iA i
	var iB, cE, cF, cG, cH, cI, iC, iD, cJ, aJ, oZ, iE, cK, cL, o0, cM i
	var iF, iG, iH, iI, cN, o1, iJ, iK, o2, cO, cP, iL, cQ, iM, iN, iO i
	var cR, iP, iQ, iR, o3, cS, iS, iT, am, cT, cU, aK, o4, iU, cV, cW i
	var iV, o5, cX, iW, iX, iY, cY, cZ, c0, c1, c2, iZ, i0, c3, aL, o6 i
	var aM, c4, X, o7, c5, i1, i2, i3, i4, i5, i6, i7, o8, i8, o9, c6 i
	var i9, c7, ja, jb, jc, jd, je, jf, jg, pa, c8, jh, ji, an, c9, da i
	var aN, pb, jj, db, dc, jk, pc, dd, jl, jm, jn, de, df, dg, dh, di i
	var jo, jp, dj, aO, pd, aP, dk, Y, pe, dl, jq, jr, js, jt, ju, jv i
	var pf, jw, pg, dm, jx, dn, jy, jz, jA, jB, jC, jD, Z, jE, jF, do i
	var jG, jH, jI, ph, dp, dq, jJ, dr, jK, jL, ds, dt, aQ, aR, pi, du i
	var jM, jN, pj, dv, jO, jP, jQ, jR, pk, dw, jS, jT, jU, jV, dx, dy i
	var dz, aS, jW, jX, jY, dA, dB, dC, ao, dD, jZ, j0, pl, dE, j1, j2 i
	var j3, pm, dF, j4, j5, j6, j7, dG, dH, j8, j9, pn, dI, ka, kb, kc i
	var kd, ke, po, dJ, dK, kf, dL, kg, kh, ki, kj, kk, dM, G, J, A i
	var kl, km, kn, dN, K, o, ko, dO, j, kp, e, w, dP, kq, pp, dQ i
	var kr, ks, kt, ku, ap, dR, dS, aT, pq, kv, dT, dU, kw, pr, dV, kx i
	var ky, kz, kA, kB, dW, dX, dY, dZ, d0, kC, kD, d1, aU, ps, kE, d2 i
	var d3, pt, d4, kF, kG, kH, kI, d5, pu, kJ, kK, pv, d6, d7, kL, d8 i
	var kM, kN, kO, d9, kP, kQ, kR, pw, ea, kS, kT, aq, eb, ec, aV, px i
	var kU, ed, ee, kV, py, ef, kW, kX, kY, eg, eh, ei, ej, ek, kZ, k0 i
	var el, aW, pz, aX, em, aa, pA, en, k1, k2, k3, k4, k5, k6, k7, pB i
	var k8, pC, eo, k9, ep, la, lb, lc, ld, le, lf, lg, pD, eq, lh, li i
	var ar, er, es, aY, pE, lj, et, eu, lk, pF, ev, ll, lm, ln, ew, ex i
	var ey, ez, eA, lo, lp, eB, aZ, pG, a0, eC, ab, pH, eD, lq, lr, ls i
	var lt, lu, lv, pI, lw, pJ, eE, lx, eF, ly, lz, lA, lB, lC, lD, ac i
	var lE, lF, eG, lG, lH, lI, pK, eH, eI, lJ, eJ, lK, lL, eK, eL, a1 i
	var a2, pL, eM, lM, lN, pM, eN, lO, lP, lQ, lR, pN, eO, lS, lT, lU i
	var lV, eP, eQ, eR, a3, lW, lX, lY, eS, eT, eU, as, eV, lZ, l5, pO i
	var eW, l6, l7, l8, pP, eX, l9, ma, mb, mc, eY, eZ, md, me, pQ, e0 i
	var mf, mg, mh, mi, mj, pR, e1, e2, mk, e3, ml, mm, mn, mo, mp, e4 i
	var L, N, C, mq, mr, ms, e5, O, r, mt, e6, k, q, mu, f, x i
	var e7, mv, pS, e8, mw, mx, my, mz, at, e9, fa, a4, pT, mA, fb, fc i
	var mB, pU, fd, mC, mD, mE, mF, mG, fe, ff, fg, fh, fi, mH, mI, fj i
	var a5, pV, mJ, fk, fl, pW, fm, mK, mL, mM, mN, fn, pX, mO, mP, pY i
	var fo, fp, mQ, fq, mR, mS, mT, fr, mU, mV, mW, pZ, fs, mX, mY, au i
	var ft, fu, a6, p0, mZ, fv, fw, m0, p1, fx, m1, m2, m3, fy, fz, fA i
	var fB, fC, m4, m5, fD, a7, p2, a8, fE, ad, p3, fF, m6, m7, m8, m9 i
	var na, nb, nc, p4, nd, p5, fG, ne, fH, nf, ng, nh, ni, nj, nk, nl i
	var p6, fI, nm, nn, av, fJ, fK, a9, p7, no, fL, fM, np, p8, fN, nq i
	var nr, ns, fO, fP, fQ, fR, fS, nt, nu, fT, ba, p9, bb, fU, ae, qa i
	var fV, nv, nw, nx, ny, nz, nA, qb, nB, qc, fW, nC, fX, nD, nE, nF i
	var nG, nH, nI, af, nJ, nK, fY, nL, nM, nN, qd, fZ, f0, nO, f1, nP i
	var nQ, f2, f3, bc, bd, qe, f4, nR, nS, qf, f5, nT, nU, nV, nW, qg i
	var f6, nX, nY, nZ, n0, f7, f8, f9, be, n1, n2, n3, ga, gb, gc, aw i
	var gd, n4, n5, qh, ge, n6, n7, n8, qi, gf, n9, oa, ob, oc, gg, gh i
	var od, oe, qj, gi, of, og, oh, oi, oj, qk, gj, gk, ok, gl, ol, om i
	var on, oo, op, gm, P, Q, D, oq, or, os, gn, ag, R i
	S = 0
	if u(l1) < 17 {
		R = S
		goto a
	}
	if u(l3) < 12 {
		R = S
		goto a
	}
	l = l0 + 6
	T = l1 + -6
	b = i(u(l3+3) >> 2)
	gp = 0
	if u(T) < 8 {
		z = gp
		goto f
	}
	c = l4 + 4
	s = l + T + -4
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if u(T) < u(i(u(bf*b)>>3)+8) {
		goto j
	}
	if u(bf) < 12 {
		goto k
	}
j:
	if b&-2147483647 == 1 {
		goto l
	}
	ah = b
	bh = 0
	bi = 0
	ax = l
m:
	if ah&3 == 0 {
		bm = ah
		bn = bh
		bo = bi
		bp = ax
		goto n
	}
	ou = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+ah+-1)), 0, 1))))
	gv = 2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c+ou<<(uint(gv)%32))), 0, 4)))
	bk = 255
	gw = ah + -2
	ov = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+gw)), 0, 1))))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c+ov<<(uint(gv)%32))), 0, 4)))
	gx = i(u(i(u(bh)>>(uint(bj&bk)%32))|bj)>>(uint(bl&bk)%32)) | bl&-256
	gy = bj + bi + bl
	gz = gy & bk
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = i(u(gx) >> (uint(32-gz) % 32))
	gA = ax + i(u(gz)>>3)
	if u(s) < u(gA) {
		goto o
	}
	gB = gA
p:
	bm = gw
	bn = gx
	bo = gy & 7
	bp = gB
n:
	if bm < 1 {
		E = bn
		F = bo
		y = bp
		goto b
	}
	bq = bm + 4
	gC = bn
	gD = bo
	br = bp
q:
	ay = l2 + bq
	ow = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+-5)), 0, 1))))
	gE = 2
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c+ow<<(uint(gE)%32))), 0, 4)))
	bt = 255
	ox = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+-6)), 0, 1))))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c+ox<<(uint(gE)%32))), 0, 4)))
	gF = i(u(i(u(gC)>>(uint(bs&bt)%32))|bs)>>(uint(bu&bt)%32)) | bu&-256
	gG = bs + gD + bu
	gH = gG & bt
	*I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4))) = i(u(gF) >> (uint(32-gH) % 32))
	gI = br + i(u(gH)>>3)
	if u(s) < u(gI) {
		goto r
	}
	bv = gI
s:
	oy = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+-7)), 0, 1))))
	gJ = 2
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(c+oy<<(uint(gJ)%32))), 0, 4)))
	oz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+-8)), 0, 1))))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c+oz<<(uint(gJ)%32))), 0, 4)))
	bx = 255
	gL = bw + gK
	by = i(u(gK)>>(uint(bw&bx)%32)) | bw&-256 | i(u(gF)>>(uint(gL&bx)%32))
	gM = gL + gG&7
	gN = gM & bx
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4))) = i(u(by) >> (uint(32-gN) % 32))
	gO = bv + i(u(gN)>>3)
	if u(s) < u(gO) {
		goto t
	}
	bz = gO
u:
	gP = gM & 7
	gQ = bq + -4
	if 4 < u(gQ) {
		bq = gQ
		gC = by
		gD = gP
		br = bz
		goto q
	}
	E = by
	F = gP
	y = bz
b:
	im = F + -2147483647
	in = im & 15
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = i(u(i(u(E)>>1)|-2147483648) >> (uint(32-in) % 32))
	io = y + i(u(in)>>3)
	if u(s) < u(io) {
		goto v
	}
	cv = io
w:
	if u(s) <= u(cv) {
		z = gp
		goto f
	}
	z = base.B2i32(im&7 != 0) - l + cv
f:
	if u(z) <= 4294967176 {
		goto x
	}
	return z
a:
	return R
x:
	if u(z+-65536) < 4294901761 {
		R = S
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(z)
	n = l + z
	cw = T - z
	g = l2 + b
	ip = 0
	if u(cw) < 8 {
		K = ip
		goto g
	}
	d = l4 + 4
	t = n + cw + -4
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if u(cw) < u(i(u(cx*b)>>3)+8) {
		goto y
	}
	if u(cx) < 12 {
		goto z
	}
y:
	if b&-2147483647 == 1 {
		goto A
	}
	al = b
	cz = 0
	cA = 0
	aI = n
B:
	if al&3 == 0 {
		cE = al
		cF = cz
		cG = cA
		cH = aI
		goto C
	}
	oX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+al+-1)), 0, 1))))
	iv = 2
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(d+oX<<(uint(iv)%32))), 0, 4)))
	cC = 255
	iw = al + -2
	oY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+iw)), 0, 1))))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(d+oY<<(uint(iv)%32))), 0, 4)))
	ix = i(u(i(u(cz)>>(uint(cB&cC)%32))|cB)>>(uint(cD&cC)%32)) | cD&-256
	iy = cB + cA + cD
	iz = iy & cC
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = i(u(ix) >> (uint(32-iz) % 32))
	iA = aI + i(u(iz)>>3)
	if u(t) < u(iA) {
		goto D
	}
	iB = iA
E:
	cE = iw
	cF = ix
	cG = iy & 7
	cH = iB
C:
	if cE < 1 {
		G = cF
		J = cG
		A = cH
		goto c
	}
	cI = cE + 4
	iC = cF
	iD = cG
	cJ = cH
F:
	aJ = g + cI
	oZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+-5)), 0, 1))))
	iE = 2
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(d+oZ<<(uint(iE)%32))), 0, 4)))
	cL = 255
	o0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+-6)), 0, 1))))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(d+o0<<(uint(iE)%32))), 0, 4)))
	iF = i(u(i(u(iC)>>(uint(cK&cL)%32))|cK)>>(uint(cM&cL)%32)) | cM&-256
	iG = cK + iD + cM
	iH = iG & cL
	*I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4))) = i(u(iF) >> (uint(32-iH) % 32))
	iI = cJ + i(u(iH)>>3)
	if u(t) < u(iI) {
		goto G
	}
	cN = iI
H:
	o1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+-7)), 0, 1))))
	iJ = 2
	iK = *I(p.Add(a, base.MemoryEA(m, v(u(d+o1<<(uint(iJ)%32))), 0, 4)))
	o2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+-8)), 0, 1))))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(d+o2<<(uint(iJ)%32))), 0, 4)))
	cP = 255
	iL = cO + iK
	cQ = i(u(iK)>>(uint(cO&cP)%32)) | cO&-256 | i(u(iF)>>(uint(iL&cP)%32))
	iM = iL + iG&7
	iN = iM & cP
	*I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4))) = i(u(cQ) >> (uint(32-iN) % 32))
	iO = cN + i(u(iN)>>3)
	if u(t) < u(iO) {
		goto I
	}
	cR = iO
J:
	iP = iM & 7
	iQ = cI + -4
	if 4 < u(iQ) {
		cI = iQ
		iC = cQ
		iD = iP
		cJ = cR
		goto F
	}
	G = cQ
	J = iP
	A = cR
c:
	kl = J + -2147483647
	km = kl & 15
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = i(u(i(u(G)>>1)|-2147483648) >> (uint(32-km) % 32))
	kn = A + i(u(km)>>3)
	if u(t) < u(kn) {
		goto K
	}
	dN = kn
L:
	if u(t) <= u(dN) {
		K = ip
		goto g
	}
	K = base.B2i32(kl&7 != 0) - n + dN
g:
	if u(K) <= 4294967176 {
		goto M
	}
	return K
k:
	switch bf + -8 {
	case 0, 1, 2:
		goto N
	case 3:
		goto O
	default:
	}
	W = base.I32_rem_s(b, i(3))
	if 1 <= W {
		goto P
	}
	hE = 0
	ca = hE
	cb = hE
	aF = l
	aG = b
Q:
	oP = base.I32_rem_s(aG, i(6))
	if oP == 0 {
		cf = ca
		cg = cb
		ch = aF
		aH = aG
		goto R
	}
	cc = 0
	hM = ca
	hN = cb
S:
	oQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+(W^-1+(b+W>>31&W))+cc)), 0, 1))))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(c+oQ<<2)), 0, 4)))
	hO = i(u(hM)>>(uint(cd&255)%32)) | cd
	hP = cd + hN
	hQ = cc + -1
	if hQ != -2 {
		cc = hQ
		hM = hO
		hN = hP
		goto S
	}
	hR = aG + -3
	oR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+hR)), 0, 1))))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c+oR<<2)), 0, 4)))
	hS = 255
	hT = i(u(hO)>>(uint(ce&hS)%32)) | ce
	hU = ce + hP
	hV = hU & hS
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = i(u(hT) >> (uint(32-hV) % 32))
	cf = hT
	cg = hU & 7
	ch = aF + i(u(hV)>>3)
	aH = hR
R:
	if aH < 1 {
		E = cf
		F = cg
		y = ch
		goto b
	}
	hW = aH + l2
	hX = cf
	hY = cg
	ci = ch
	cj = hW + -4
	ck = hW + -1
	ak = aH
T:
	cl = 0
	hZ = hX
	h0 = hY
U:
	oS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck+cl)), 0, 1))))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c+oS<<2)), 0, 4)))
	h1 = i(u(hZ)>>(uint(cm&255)%32)) | cm
	h2 = cm + h0
	h3 = cl + -1
	if h3 != -2 {
		cl = h3
		hZ = h1
		h0 = h2
		goto U
	}
	oT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+l2+-3)), 0, 1))))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c+oT<<2)), 0, 4)))
	h4 = 255
	h5 = i(u(h1)>>(uint(cn&h4)%32)) | cn
	h6 = cn + h2
	h7 = h6 & h4
	*I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4))) = i(u(h5) >> (uint(32-h7) % 32))
	co = 0
	cp = co
	h8 = co
	h9 = co
V:
	oU = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj+cp)), 0, 1))))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(c+oU<<2)), 0, 4)))
	ia = i(u(h9)>>(uint(cq&255)%32)) | cq
	ib = cq + h8
	ic = cp + -1
	if ic != -2 {
		cp = ic
		h8 = ib
		h9 = ia
		goto V
	}
	id = 3
	ie = ci + i(u(h7)>>(uint(id)%32))
	oV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+-6+ak)), 0, 1))))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c+oV<<2)), 0, 4)))
	cs = 255
	ig = cr + ib
	ct = i(u(ia)>>(uint(cr&cs)%32)) | i(u(h5)>>(uint(ig&cs)%32)) | cr
	ih = 7
	ii = ig + h6&ih
	ij = ii & cs
	*I(p.Add(a, base.MemoryEA(m, v(u(ie)), 0, 4))) = i(u(ct) >> (uint(32-ij) % 32))
	ik = ii & ih
	il = ie + i(u(ij)>>(uint(id)%32))
	cu = -6
	if 6 < ak {
		hX = ct
		hY = ik
		ci = il
		cj = cj + cu
		ck = ck + cu
		ak = ak + cu
		goto T
	}
	E = ct
	F = ik
	y = il
	goto b
l:
	gq = b + -1
	ot = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+gq)), 0, 1))))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c+ot<<2)), 0, 4)))
	gr = bg & -256
	gs = bg & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = i(u(gr) >> (uint(32-gs) % 32))
	gt = l + i(u(gs)>>3)
	if u(s) < u(gt) {
		goto W
	}
	gu = gt
X:
	ah = gq
	bh = gr
	bi = bg & 7
	ax = gu
	goto m
W:
	gu = s
	goto X
o:
	gB = s
	goto p
r:
	bv = s
	goto s
t:
	bz = s
	goto u
N:
	if b&-2147483647 == 1 {
		goto Y
	}
	aj = b
	bR = 0
	bS = 0
	aC = l
Z:
	if aj&3 == 0 {
		bW = aj
		bX = bR
		bY = bS
		bZ = aC
		goto aa
	}
	oI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+aj+-1)), 0, 1))))
	hj = 2
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(c+oI<<(uint(hj)%32))), 0, 4)))
	bU = 255
	hk = aj + -2
	oJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+hk)), 0, 1))))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(c+oJ<<(uint(hj)%32))), 0, 4)))
	hl = i(u(i(u(bR)>>(uint(bT&bU)%32))|bT)>>(uint(bV&bU)%32)) | bV
	hm = bT + bS + bV
	hn = hm & bU
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = i(u(hl) >> (uint(32-hn) % 32))
	bW = hk
	bX = hl
	bY = hm & 7
	bZ = aC + i(u(hn)>>3)
aa:
	if bW < 1 {
		E = bX
		F = bY
		y = bZ
		goto b
	}
	b0 = bW + 4
	ho = bX
	hp = bY
	b1 = bZ
ab:
	aD = l2 + b0
	oK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+-5)), 0, 1))))
	aE = 2
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c+oK<<(uint(aE)%32))), 0, 4)))
	V = 255
	oL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+-6)), 0, 1))))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+oL<<(uint(aE)%32))), 0, 4)))
	hq = i(u(i(u(ho)>>(uint(b2&V)%32))|b2)>>(uint(b3&V)%32)) | b3
	hr = 32
	hs = b2 + hp + b3
	ht = hs & V
	*I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4))) = i(u(hq) >> (uint(hr-ht) % 32))
	hu = 3
	hv = b1 + i(u(ht)>>(uint(hu)%32))
	oM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+-7)), 0, 1))))
	hw = *I(p.Add(a, base.MemoryEA(m, v(u(c+oM<<(uint(aE)%32))), 0, 4)))
	oN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+-8)), 0, 1))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c+oN<<(uint(aE)%32))), 0, 4)))
	hx = b4 + hw
	b5 = i(u(hw)>>(uint(b4&V)%32)) | i(u(hq)>>(uint(hx&V)%32)) | b4
	hy = 7
	hz = hx + hs&hy
	hA = hz & V
	*I(p.Add(a, base.MemoryEA(m, v(u(hv)), 0, 4))) = i(u(b5) >> (uint(hr-hA) % 32))
	hB = hz & hy
	hC = hv + i(u(hA)>>(uint(hu)%32))
	hD = b0 + -4
	if 4 < u(hD) {
		b0 = hD
		ho = b5
		hp = hB
		b1 = hC
		goto ab
	}
	E = b5
	F = hB
	y = hC
	goto b
O:
	if b&-2147483647 == 1 {
		goto ac
	}
	ai = b
	bB = 0
	bC = 0
	az = l
ad:
	if ai&3 == 0 {
		bG = ai
		bH = bB
		bI = bC
		bJ = az
		goto ae
	}
	oB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+ai+-1)), 0, 1))))
	gU = 2
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c+oB<<(uint(gU)%32))), 0, 4)))
	bE = 255
	gV = ai + -2
	oC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+gV)), 0, 1))))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c+oC<<(uint(gU)%32))), 0, 4)))
	gW = i(u(i(u(bB)>>(uint(bD&bE)%32))|bD)>>(uint(bF&bE)%32)) | bF&-256
	gX = bD + bC + bF
	gY = gX & bE
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = i(u(gW) >> (uint(32-gY) % 32))
	bG = gV
	bH = gW
	bI = gX & 7
	bJ = az + i(u(gY)>>3)
ae:
	if bG < 1 {
		E = bH
		F = bI
		y = bJ
		goto b
	}
	bK = bG + 4
	gZ = bH
	g0 = bI
	bL = bJ
af:
	aA = l2 + bK
	oD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+-5)), 0, 1))))
	aB = 2
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c+oD<<(uint(aB)%32))), 0, 4)))
	U = 255
	oE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+-6)), 0, 1))))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(c+oE<<(uint(aB)%32))), 0, 4)))
	g1 = -256
	g2 = i(u(i(u(gZ)>>(uint(bM&U)%32))|bM)>>(uint(bN&U)%32)) | bN&g1
	g3 = 32
	g4 = bM + g0 + bN
	g5 = g4 & U
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = i(u(g2) >> (uint(g3-g5) % 32))
	g6 = 3
	g7 = bL + i(u(g5)>>(uint(g6)%32))
	oF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+-7)), 0, 1))))
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+oF<<(uint(aB)%32))), 0, 4)))
	oG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+-8)), 0, 1))))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c+oG<<(uint(aB)%32))), 0, 4)))
	g9 = bO + g8
	bP = i(u(g8)>>(uint(bO&U)%32)) | bO&g1 | i(u(g2)>>(uint(g9&U)%32))
	ha = 7
	hb = g9 + g4&ha
	hc = hb & U
	*I(p.Add(a, base.MemoryEA(m, v(u(g7)), 0, 4))) = i(u(bP) >> (uint(g3-hc) % 32))
	hd = hb & ha
	he = g7 + i(u(hc)>>(uint(g6)%32))
	hf = bK + -4
	if 4 < u(hf) {
		bK = hf
		gZ = bP
		g0 = hd
		bL = he
		goto af
	}
	E = bP
	F = hd
	y = he
	goto b
ac:
	gR = b + -1
	oA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+gR)), 0, 1))))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(c+oA<<2)), 0, 4)))
	gS = bA & -256
	gT = bA & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = i(u(gS) >> (uint(32-gT) % 32))
	ai = gR
	bB = gS
	bC = bA & 7
	az = l + i(u(gT)>>3)
	goto ad
Y:
	hg = b + -1
	oH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+hg)), 0, 1))))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+oH<<2)), 0, 4)))
	hh = bQ & -256
	hi = bQ & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = i(u(hh) >> (uint(32-hi) % 32))
	aj = hg
	bR = hh
	bS = bQ & 7
	aC = l + i(u(hi)>>3)
	goto Z
P:
	hF = 0
	b6 = b + l2 + -1
	hG = hF
	hH = hF
	hI = W + 1
ag:
	oO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c+oO<<2)), 0, 4)))
	b8 = i(u(hG)>>(uint(b7&255)%32)) | b7&-256
	hJ = -1
	b9 = b7 + hH
	hK = hI + hJ
	if 1 < u(hK) {
		b6 = b6 + hJ
		hG = b8
		hH = b9
		hI = hK
		goto ag
	}
	hL = b9 & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = i(u(b8) >> (uint(32-hL) % 32))
	ca = b8
	cb = b9 & 7
	aF = l + i(u(hL)>>3)
	aG = b - W
	goto Q
v:
	cv = s
	goto w
M:
	if u(K+-65536) < 4294901761 {
		R = S
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(K)
	o = n + K
	ko = K + z
	dO = T - ko
	j = g + b
	kp = 0
	if u(dO) < 8 {
		O = kp
		goto h
	}
	e = l4 + 4
	w = o + dO + -4
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if u(dO) < u(i(u(dP*b)>>3)+8) {
		goto ah
	}
	if u(dP) < 12 {
		goto ai
	}
ah:
	if b&-2147483647 == 1 {
		goto aj
	}
	ap = b
	dR = 0
	dS = 0
	aT = o
ak:
	if ap&3 == 0 {
		dW = ap
		dX = dR
		dY = dS
		dZ = aT
		goto al
	}
	pq = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+ap+-1)), 0, 1))))
	kv = 2
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(e+pq<<(uint(kv)%32))), 0, 4)))
	dU = 255
	kw = ap + -2
	pr = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+kw)), 0, 1))))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(e+pr<<(uint(kv)%32))), 0, 4)))
	kx = i(u(i(u(dR)>>(uint(dT&dU)%32))|dT)>>(uint(dV&dU)%32)) | dV&-256
	ky = dT + dS + dV
	kz = ky & dU
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = i(u(kx) >> (uint(32-kz) % 32))
	kA = aT + i(u(kz)>>3)
	if u(w) < u(kA) {
		goto am
	}
	kB = kA
an:
	dW = kw
	dX = kx
	dY = ky & 7
	dZ = kB
al:
	if dW < 1 {
		L = dX
		N = dY
		C = dZ
		goto d
	}
	d0 = dW + 4
	kC = dX
	kD = dY
	d1 = dZ
ao:
	aU = j + d0
	ps = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+-5)), 0, 1))))
	kE = 2
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(e+ps<<(uint(kE)%32))), 0, 4)))
	d3 = 255
	pt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+-6)), 0, 1))))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+pt<<(uint(kE)%32))), 0, 4)))
	kF = i(u(i(u(kC)>>(uint(d2&d3)%32))|d2)>>(uint(d4&d3)%32)) | d4&-256
	kG = d2 + kD + d4
	kH = kG & d3
	*I(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 4))) = i(u(kF) >> (uint(32-kH) % 32))
	kI = d1 + i(u(kH)>>3)
	if u(w) < u(kI) {
		goto ap
	}
	d5 = kI
aq:
	pu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+-7)), 0, 1))))
	kJ = 2
	kK = *I(p.Add(a, base.MemoryEA(m, v(u(e+pu<<(uint(kJ)%32))), 0, 4)))
	pv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU+-8)), 0, 1))))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(e+pv<<(uint(kJ)%32))), 0, 4)))
	d7 = 255
	kL = d6 + kK
	d8 = i(u(kK)>>(uint(d6&d7)%32)) | d6&-256 | i(u(kF)>>(uint(kL&d7)%32))
	kM = kL + kG&7
	kN = kM & d7
	*I(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 4))) = i(u(d8) >> (uint(32-kN) % 32))
	kO = d5 + i(u(kN)>>3)
	if u(w) < u(kO) {
		goto ar
	}
	d9 = kO
as:
	kP = kM & 7
	kQ = d0 + -4
	if 4 < u(kQ) {
		d0 = kQ
		kC = d8
		kD = kP
		d1 = d9
		goto ao
	}
	L = d8
	N = kP
	C = d9
d:
	mq = N + -2147483647
	mr = mq & 15
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = i(u(i(u(L)>>1)|-2147483648) >> (uint(32-mr) % 32))
	ms = C + i(u(mr)>>3)
	if u(w) < u(ms) {
		goto at
	}
	e5 = ms
au:
	if u(w) <= u(e5) {
		O = kp
		goto h
	}
	O = base.B2i32(mq&7 != 0) - o + e5
h:
	if u(O) <= 4294967176 {
		goto av
	}
	return O
z:
	switch cx + -8 {
	case 0, 1, 2:
		goto aw
	case 3:
		goto ax
	default:
	}
	Z = base.I32_rem_s(b, i(3))
	if 1 <= Z {
		goto ay
	}
	jE = 0
	ds = jE
	dt = jE
	aQ = n
	aR = b
az:
	pi = base.I32_rem_s(aR, i(6))
	if pi == 0 {
		dx = ds
		dy = dt
		dz = aQ
		aS = aR
		goto aA
	}
	du = 0
	jM = ds
	jN = dt
aB:
	pj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+(Z^-1+(b+Z>>31&Z))+du)), 0, 1))))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(d+pj<<2)), 0, 4)))
	jO = i(u(jM)>>(uint(dv&255)%32)) | dv
	jP = dv + jN
	jQ = du + -1
	if jQ != -2 {
		du = jQ
		jM = jO
		jN = jP
		goto aB
	}
	jR = aR + -3
	pk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+jR)), 0, 1))))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(d+pk<<2)), 0, 4)))
	jS = 255
	jT = i(u(jO)>>(uint(dw&jS)%32)) | dw
	jU = dw + jP
	jV = jU & jS
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4))) = i(u(jT) >> (uint(32-jV) % 32))
	dx = jT
	dy = jU & 7
	dz = aQ + i(u(jV)>>3)
	aS = jR
aA:
	if aS < 1 {
		G = dx
		J = dy
		A = dz
		goto c
	}
	jW = aS + g
	jX = dx
	jY = dy
	dA = dz
	dB = jW + -4
	dC = jW + -1
	ao = aS
aC:
	dD = 0
	jZ = jX
	j0 = jY
aD:
	pl = i(*B(p.Add(a, base.MemoryEA(m, v(u(dC+dD)), 0, 1))))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(d+pl<<2)), 0, 4)))
	j1 = i(u(jZ)>>(uint(dE&255)%32)) | dE
	j2 = dE + j0
	j3 = dD + -1
	if j3 != -2 {
		dD = j3
		jZ = j1
		j0 = j2
		goto aD
	}
	pm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+g+-3)), 0, 1))))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(d+pm<<2)), 0, 4)))
	j4 = 255
	j5 = i(u(j1)>>(uint(dF&j4)%32)) | dF
	j6 = dF + j2
	j7 = j6 & j4
	*I(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 4))) = i(u(j5) >> (uint(32-j7) % 32))
	dG = 0
	dH = dG
	j8 = dG
	j9 = dG
aE:
	pn = i(*B(p.Add(a, base.MemoryEA(m, v(u(dB+dH)), 0, 1))))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(d+pn<<2)), 0, 4)))
	ka = i(u(j9)>>(uint(dI&255)%32)) | dI
	kb = dI + j8
	kc = dH + -1
	if kc != -2 {
		dH = kc
		j8 = kb
		j9 = ka
		goto aE
	}
	kd = 3
	ke = dA + i(u(j7)>>(uint(kd)%32))
	po = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-6+ao)), 0, 1))))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(d+po<<2)), 0, 4)))
	dK = 255
	kf = dJ + kb
	dL = i(u(ka)>>(uint(dJ&dK)%32)) | i(u(j5)>>(uint(kf&dK)%32)) | dJ
	kg = 7
	kh = kf + j6&kg
	ki = kh & dK
	*I(p.Add(a, base.MemoryEA(m, v(u(ke)), 0, 4))) = i(u(dL) >> (uint(32-ki) % 32))
	kj = kh & kg
	kk = ke + i(u(ki)>>(uint(kd)%32))
	dM = -6
	if 6 < ao {
		jX = dL
		jY = kj
		dA = kk
		dB = dB + dM
		dC = dC + dM
		ao = ao + dM
		goto aC
	}
	G = dL
	J = kj
	A = kk
	goto c
A:
	iq = b + -1
	oW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+iq)), 0, 1))))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(d+oW<<2)), 0, 4)))
	ir = cy & -256
	is = cy & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = i(u(ir) >> (uint(32-is) % 32))
	it = n + i(u(is)>>3)
	if u(t) < u(it) {
		goto aF
	}
	iu = it
aG:
	al = iq
	cz = ir
	cA = cy & 7
	aI = iu
	goto B
aF:
	iu = t
	goto aG
D:
	iB = t
	goto E
G:
	cN = t
	goto H
I:
	cR = t
	goto J
aw:
	if b&-2147483647 == 1 {
		goto aH
	}
	an = b
	c9 = 0
	da = 0
	aN = n
aI:
	if an&3 == 0 {
		de = an
		df = c9
		dg = da
		dh = aN
		goto aJ
	}
	pb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+an+-1)), 0, 1))))
	jj = 2
	db = *I(p.Add(a, base.MemoryEA(m, v(u(d+pb<<(uint(jj)%32))), 0, 4)))
	dc = 255
	jk = an + -2
	pc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+jk)), 0, 1))))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(d+pc<<(uint(jj)%32))), 0, 4)))
	jl = i(u(i(u(c9)>>(uint(db&dc)%32))|db)>>(uint(dd&dc)%32)) | dd
	jm = db + da + dd
	jn = jm & dc
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = i(u(jl) >> (uint(32-jn) % 32))
	de = jk
	df = jl
	dg = jm & 7
	dh = aN + i(u(jn)>>3)
aJ:
	if de < 1 {
		G = df
		J = dg
		A = dh
		goto c
	}
	di = de + 4
	jo = df
	jp = dg
	dj = dh
aK:
	aO = g + di
	pd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO+-5)), 0, 1))))
	aP = 2
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(d+pd<<(uint(aP)%32))), 0, 4)))
	Y = 255
	pe = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO+-6)), 0, 1))))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(d+pe<<(uint(aP)%32))), 0, 4)))
	jq = i(u(i(u(jo)>>(uint(dk&Y)%32))|dk)>>(uint(dl&Y)%32)) | dl
	jr = 32
	js = dk + jp + dl
	jt = js & Y
	*I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4))) = i(u(jq) >> (uint(jr-jt) % 32))
	ju = 3
	jv = dj + i(u(jt)>>(uint(ju)%32))
	pf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO+-7)), 0, 1))))
	jw = *I(p.Add(a, base.MemoryEA(m, v(u(d+pf<<(uint(aP)%32))), 0, 4)))
	pg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO+-8)), 0, 1))))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d+pg<<(uint(aP)%32))), 0, 4)))
	jx = dm + jw
	dn = i(u(jw)>>(uint(dm&Y)%32)) | i(u(jq)>>(uint(jx&Y)%32)) | dm
	jy = 7
	jz = jx + js&jy
	jA = jz & Y
	*I(p.Add(a, base.MemoryEA(m, v(u(jv)), 0, 4))) = i(u(dn) >> (uint(jr-jA) % 32))
	jB = jz & jy
	jC = jv + i(u(jA)>>(uint(ju)%32))
	jD = di + -4
	if 4 < u(jD) {
		di = jD
		jo = dn
		jp = jB
		dj = jC
		goto aK
	}
	G = dn
	J = jB
	A = jC
	goto c
ax:
	if b&-2147483647 == 1 {
		goto aL
	}
	am = b
	cT = 0
	cU = 0
	aK = n
aM:
	if am&3 == 0 {
		cY = am
		cZ = cT
		c0 = cU
		c1 = aK
		goto aN
	}
	o4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+am+-1)), 0, 1))))
	iU = 2
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(d+o4<<(uint(iU)%32))), 0, 4)))
	cW = 255
	iV = am + -2
	o5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+iV)), 0, 1))))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(d+o5<<(uint(iU)%32))), 0, 4)))
	iW = i(u(i(u(cT)>>(uint(cV&cW)%32))|cV)>>(uint(cX&cW)%32)) | cX&-256
	iX = cV + cU + cX
	iY = iX & cW
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = i(u(iW) >> (uint(32-iY) % 32))
	cY = iV
	cZ = iW
	c0 = iX & 7
	c1 = aK + i(u(iY)>>3)
aN:
	if cY < 1 {
		G = cZ
		J = c0
		A = c1
		goto c
	}
	c2 = cY + 4
	iZ = cZ
	i0 = c0
	c3 = c1
aO:
	aL = g + c2
	o6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+-5)), 0, 1))))
	aM = 2
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(d+o6<<(uint(aM)%32))), 0, 4)))
	X = 255
	o7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+-6)), 0, 1))))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+o7<<(uint(aM)%32))), 0, 4)))
	i1 = -256
	i2 = i(u(i(u(iZ)>>(uint(c4&X)%32))|c4)>>(uint(c5&X)%32)) | c5&i1
	i3 = 32
	i4 = c4 + i0 + c5
	i5 = i4 & X
	*I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4))) = i(u(i2) >> (uint(i3-i5) % 32))
	i6 = 3
	i7 = c3 + i(u(i5)>>(uint(i6)%32))
	o8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+-7)), 0, 1))))
	i8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+o8<<(uint(aM)%32))), 0, 4)))
	o9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+-8)), 0, 1))))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(d+o9<<(uint(aM)%32))), 0, 4)))
	i9 = c6 + i8
	c7 = i(u(i8)>>(uint(c6&X)%32)) | c6&i1 | i(u(i2)>>(uint(i9&X)%32))
	ja = 7
	jb = i9 + i4&ja
	jc = jb & X
	*I(p.Add(a, base.MemoryEA(m, v(u(i7)), 0, 4))) = i(u(c7) >> (uint(i3-jc) % 32))
	jd = jb & ja
	je = i7 + i(u(jc)>>(uint(i6)%32))
	jf = c2 + -4
	if 4 < u(jf) {
		c2 = jf
		iZ = c7
		i0 = jd
		c3 = je
		goto aO
	}
	G = c7
	J = jd
	A = je
	goto c
aL:
	iR = b + -1
	o3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+iR)), 0, 1))))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(d+o3<<2)), 0, 4)))
	iS = cS & -256
	iT = cS & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = i(u(iS) >> (uint(32-iT) % 32))
	am = iR
	cT = iS
	cU = cS & 7
	aK = n + i(u(iT)>>3)
	goto aM
aH:
	jg = b + -1
	pa = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+jg)), 0, 1))))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+pa<<2)), 0, 4)))
	jh = c8 & -256
	ji = c8 & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = i(u(jh) >> (uint(32-ji) % 32))
	an = jg
	c9 = jh
	da = c8 & 7
	aN = n + i(u(ji)>>3)
	goto aI
ay:
	jF = 0
	do = b + g + -1
	jG = jF
	jH = jF
	jI = Z + 1
aP:
	ph = i(*B(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 1))))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(d+ph<<2)), 0, 4)))
	dq = i(u(jG)>>(uint(dp&255)%32)) | dp&-256
	jJ = -1
	dr = dp + jH
	jK = jI + jJ
	if 1 < u(jK) {
		do = do + jJ
		jG = dq
		jH = dr
		jI = jK
		goto aP
	}
	jL = dr & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = i(u(dq) >> (uint(32-jL) % 32))
	ds = dq
	dt = dr & 7
	aQ = n + i(u(jL)>>3)
	aR = b - Z
	goto az
K:
	dN = t
	goto L
av:
	if u(O+-65536) < 4294901761 {
		R = S
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(O)
	r = o + O
	mt = ko + O
	e6 = T - mt
	k = j + b
	q = b*-3 + l3
	mu = 0
	if u(e6) < 8 {
		ag = mu
		goto i
	}
	f = l4 + 4
	x = r + e6 + -4
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if u(e6) < u(i(u(e7*q)>>3)+8) {
		goto aQ
	}
	if u(e7) < 12 {
		goto aR
	}
aQ:
	if q&-2147483647 == 1 {
		goto aS
	}
	at = q
	e9 = 0
	fa = 0
	a4 = r
aT:
	if at&3 == 0 {
		fe = at
		ff = e9
		fg = fa
		fh = a4
		goto aU
	}
	pT = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+at+-1)), 0, 1))))
	mA = 2
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(f+pT<<(uint(mA)%32))), 0, 4)))
	fc = 255
	mB = at + -2
	pU = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+mB)), 0, 1))))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(f+pU<<(uint(mA)%32))), 0, 4)))
	mC = i(u(i(u(e9)>>(uint(fb&fc)%32))|fb)>>(uint(fd&fc)%32)) | fd&-256
	mD = fb + fa + fd
	mE = mD & fc
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = i(u(mC) >> (uint(32-mE) % 32))
	mF = a4 + i(u(mE)>>3)
	if u(x) < u(mF) {
		goto aV
	}
	mG = mF
aW:
	fe = mB
	ff = mC
	fg = mD & 7
	fh = mG
aU:
	if fe < 1 {
		P = ff
		Q = fg
		D = fh
		goto e
	}
	fi = fe + 4
	mH = ff
	mI = fg
	fj = fh
aX:
	a5 = k + fi
	pV = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5+-5)), 0, 1))))
	mJ = 2
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(f+pV<<(uint(mJ)%32))), 0, 4)))
	fl = 255
	pW = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5+-6)), 0, 1))))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(f+pW<<(uint(mJ)%32))), 0, 4)))
	mK = i(u(i(u(mH)>>(uint(fk&fl)%32))|fk)>>(uint(fm&fl)%32)) | fm&-256
	mL = fk + mI + fm
	mM = mL & fl
	*I(p.Add(a, base.MemoryEA(m, v(u(fj)), 0, 4))) = i(u(mK) >> (uint(32-mM) % 32))
	mN = fj + i(u(mM)>>3)
	if u(x) < u(mN) {
		goto aY
	}
	fn = mN
aZ:
	pX = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5+-7)), 0, 1))))
	mO = 2
	mP = *I(p.Add(a, base.MemoryEA(m, v(u(f+pX<<(uint(mO)%32))), 0, 4)))
	pY = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5+-8)), 0, 1))))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(f+pY<<(uint(mO)%32))), 0, 4)))
	fp = 255
	mQ = fo + mP
	fq = i(u(mP)>>(uint(fo&fp)%32)) | fo&-256 | i(u(mK)>>(uint(mQ&fp)%32))
	mR = mQ + mL&7
	mS = mR & fp
	*I(p.Add(a, base.MemoryEA(m, v(u(fn)), 0, 4))) = i(u(fq) >> (uint(32-mS) % 32))
	mT = fn + i(u(mS)>>3)
	if u(x) < u(mT) {
		goto a0
	}
	fr = mT
a1:
	mU = mR & 7
	mV = fi + -4
	if 4 < u(mV) {
		fi = mV
		mH = fq
		mI = mU
		fj = fr
		goto aX
	}
	P = fq
	Q = mU
	D = fr
e:
	oq = Q + -2147483647
	or = oq & 15
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = i(u(i(u(P)>>1)|-2147483648) >> (uint(32-or) % 32))
	os = D + i(u(or)>>3)
	if u(x) < u(os) {
		goto a2
	}
	gn = os
a3:
	if u(x) <= u(gn) {
		ag = mu
		goto i
	}
	ag = base.B2i32(oq&7 != 0) - r + gn
i:
	if u(ag) <= 4294967176 {
		goto a4
	}
	return ag
ai:
	switch dP + -8 {
	case 0, 1, 2:
		goto a5
	case 3:
		goto a6
	default:
	}
	ac = base.I32_rem_s(b, i(3))
	if 1 <= ac {
		goto a7
	}
	lE = 0
	eK = lE
	eL = lE
	a1 = o
	a2 = b
a8:
	pL = base.I32_rem_s(a2, i(6))
	if pL == 0 {
		eP = eK
		eQ = eL
		eR = a1
		a3 = a2
		goto a9
	}
	eM = 0
	lM = eK
	lN = eL
ba:
	pM = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+(ac^-1+(b+ac>>31&ac))+eM)), 0, 1))))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(e+pM<<2)), 0, 4)))
	lO = i(u(lM)>>(uint(eN&255)%32)) | eN
	lP = eN + lN
	lQ = eM + -1
	if lQ != -2 {
		eM = lQ
		lM = lO
		lN = lP
		goto ba
	}
	lR = a2 + -3
	pN = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+lR)), 0, 1))))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(e+pN<<2)), 0, 4)))
	lS = 255
	lT = i(u(lO)>>(uint(eO&lS)%32)) | eO
	lU = eO + lP
	lV = lU & lS
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = i(u(lT) >> (uint(32-lV) % 32))
	eP = lT
	eQ = lU & 7
	eR = a1 + i(u(lV)>>3)
	a3 = lR
a9:
	if a3 < 1 {
		L = eP
		N = eQ
		C = eR
		goto d
	}
	lW = a3 + j
	lX = eP
	lY = eQ
	eS = eR
	eT = lW + -4
	eU = lW + -1
	as = a3
bb:
	eV = 0
	lZ = lX
	l5 = lY
bc:
	pO = i(*B(p.Add(a, base.MemoryEA(m, v(u(eU+eV)), 0, 1))))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(e+pO<<2)), 0, 4)))
	l6 = i(u(lZ)>>(uint(eW&255)%32)) | eW
	l7 = eW + l5
	l8 = eV + -1
	if l8 != -2 {
		eV = l8
		lZ = l6
		l5 = l7
		goto bc
	}
	pP = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+j+-3)), 0, 1))))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(e+pP<<2)), 0, 4)))
	l9 = 255
	ma = i(u(l6)>>(uint(eX&l9)%32)) | eX
	mb = eX + l7
	mc = mb & l9
	*I(p.Add(a, base.MemoryEA(m, v(u(eS)), 0, 4))) = i(u(ma) >> (uint(32-mc) % 32))
	eY = 0
	eZ = eY
	md = eY
	me = eY
bd:
	pQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(eT+eZ)), 0, 1))))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+pQ<<2)), 0, 4)))
	mf = i(u(me)>>(uint(e0&255)%32)) | e0
	mg = e0 + md
	mh = eZ + -1
	if mh != -2 {
		eZ = mh
		md = mg
		me = mf
		goto bd
	}
	mi = 3
	mj = eS + i(u(mc)>>(uint(mi)%32))
	pR = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+-6+as)), 0, 1))))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(e+pR<<2)), 0, 4)))
	e2 = 255
	mk = e1 + mg
	e3 = i(u(mf)>>(uint(e1&e2)%32)) | i(u(ma)>>(uint(mk&e2)%32)) | e1
	ml = 7
	mm = mk + mb&ml
	mn = mm & e2
	*I(p.Add(a, base.MemoryEA(m, v(u(mj)), 0, 4))) = i(u(e3) >> (uint(32-mn) % 32))
	mo = mm & ml
	mp = mj + i(u(mn)>>(uint(mi)%32))
	e4 = -6
	if 6 < as {
		lX = e3
		lY = mo
		eS = mp
		eT = eT + e4
		eU = eU + e4
		as = as + e4
		goto bb
	}
	L = e3
	N = mo
	C = mp
	goto d
aj:
	kq = b + -1
	pp = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+kq)), 0, 1))))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(e+pp<<2)), 0, 4)))
	kr = dQ & -256
	ks = dQ & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = i(u(kr) >> (uint(32-ks) % 32))
	kt = o + i(u(ks)>>3)
	if u(w) < u(kt) {
		goto be
	}
	ku = kt
bf:
	ap = kq
	dR = kr
	dS = dQ & 7
	aT = ku
	goto ak
be:
	ku = w
	goto bf
am:
	kB = w
	goto an
ap:
	d5 = w
	goto aq
ar:
	d9 = w
	goto as
a5:
	if b&-2147483647 == 1 {
		goto bg
	}
	ar = b
	er = 0
	es = 0
	aY = o
bh:
	if ar&3 == 0 {
		ew = ar
		ex = er
		ey = es
		ez = aY
		goto bi
	}
	pE = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+ar+-1)), 0, 1))))
	lj = 2
	et = *I(p.Add(a, base.MemoryEA(m, v(u(e+pE<<(uint(lj)%32))), 0, 4)))
	eu = 255
	lk = ar + -2
	pF = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+lk)), 0, 1))))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(e+pF<<(uint(lj)%32))), 0, 4)))
	ll = i(u(i(u(er)>>(uint(et&eu)%32))|et)>>(uint(ev&eu)%32)) | ev
	lm = et + es + ev
	ln = lm & eu
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = i(u(ll) >> (uint(32-ln) % 32))
	ew = lk
	ex = ll
	ey = lm & 7
	ez = aY + i(u(ln)>>3)
bi:
	if ew < 1 {
		L = ex
		N = ey
		C = ez
		goto d
	}
	eA = ew + 4
	lo = ex
	lp = ey
	eB = ez
bj:
	aZ = j + eA
	pG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ+-5)), 0, 1))))
	a0 = 2
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(e+pG<<(uint(a0)%32))), 0, 4)))
	ab = 255
	pH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ+-6)), 0, 1))))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(e+pH<<(uint(a0)%32))), 0, 4)))
	lq = i(u(i(u(lo)>>(uint(eC&ab)%32))|eC)>>(uint(eD&ab)%32)) | eD
	lr = 32
	ls = eC + lp + eD
	lt = ls & ab
	*I(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 4))) = i(u(lq) >> (uint(lr-lt) % 32))
	lu = 3
	lv = eB + i(u(lt)>>(uint(lu)%32))
	pI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ+-7)), 0, 1))))
	lw = *I(p.Add(a, base.MemoryEA(m, v(u(e+pI<<(uint(a0)%32))), 0, 4)))
	pJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ+-8)), 0, 1))))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(e+pJ<<(uint(a0)%32))), 0, 4)))
	lx = eE + lw
	eF = i(u(lw)>>(uint(eE&ab)%32)) | i(u(lq)>>(uint(lx&ab)%32)) | eE
	ly = 7
	lz = lx + ls&ly
	lA = lz & ab
	*I(p.Add(a, base.MemoryEA(m, v(u(lv)), 0, 4))) = i(u(eF) >> (uint(lr-lA) % 32))
	lB = lz & ly
	lC = lv + i(u(lA)>>(uint(lu)%32))
	lD = eA + -4
	if 4 < u(lD) {
		eA = lD
		lo = eF
		lp = lB
		eB = lC
		goto bj
	}
	L = eF
	N = lB
	C = lC
	goto d
a6:
	if b&-2147483647 == 1 {
		goto bk
	}
	aq = b
	eb = 0
	ec = 0
	aV = o
bl:
	if aq&3 == 0 {
		eg = aq
		eh = eb
		ei = ec
		ej = aV
		goto bm
	}
	px = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+aq+-1)), 0, 1))))
	kU = 2
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(e+px<<(uint(kU)%32))), 0, 4)))
	ee = 255
	kV = aq + -2
	py = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+kV)), 0, 1))))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(e+py<<(uint(kU)%32))), 0, 4)))
	kW = i(u(i(u(eb)>>(uint(ed&ee)%32))|ed)>>(uint(ef&ee)%32)) | ef&-256
	kX = ed + ec + ef
	kY = kX & ee
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = i(u(kW) >> (uint(32-kY) % 32))
	eg = kV
	eh = kW
	ei = kX & 7
	ej = aV + i(u(kY)>>3)
bm:
	if eg < 1 {
		L = eh
		N = ei
		C = ej
		goto d
	}
	ek = eg + 4
	kZ = eh
	k0 = ei
	el = ej
bn:
	aW = j + ek
	pz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW+-5)), 0, 1))))
	aX = 2
	em = *I(p.Add(a, base.MemoryEA(m, v(u(e+pz<<(uint(aX)%32))), 0, 4)))
	aa = 255
	pA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW+-6)), 0, 1))))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(e+pA<<(uint(aX)%32))), 0, 4)))
	k1 = -256
	k2 = i(u(i(u(kZ)>>(uint(em&aa)%32))|em)>>(uint(en&aa)%32)) | en&k1
	k3 = 32
	k4 = em + k0 + en
	k5 = k4 & aa
	*I(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 4))) = i(u(k2) >> (uint(k3-k5) % 32))
	k6 = 3
	k7 = el + i(u(k5)>>(uint(k6)%32))
	pB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW+-7)), 0, 1))))
	k8 = *I(p.Add(a, base.MemoryEA(m, v(u(e+pB<<(uint(aX)%32))), 0, 4)))
	pC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW+-8)), 0, 1))))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(e+pC<<(uint(aX)%32))), 0, 4)))
	k9 = eo + k8
	ep = i(u(k8)>>(uint(eo&aa)%32)) | eo&k1 | i(u(k2)>>(uint(k9&aa)%32))
	la = 7
	lb = k9 + k4&la
	lc = lb & aa
	*I(p.Add(a, base.MemoryEA(m, v(u(k7)), 0, 4))) = i(u(ep) >> (uint(k3-lc) % 32))
	ld = lb & la
	le = k7 + i(u(lc)>>(uint(k6)%32))
	lf = ek + -4
	if 4 < u(lf) {
		ek = lf
		kZ = ep
		k0 = ld
		el = le
		goto bn
	}
	L = ep
	N = ld
	C = le
	goto d
bk:
	kR = b + -1
	pw = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+kR)), 0, 1))))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(e+pw<<2)), 0, 4)))
	kS = ea & -256
	kT = ea & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = i(u(kS) >> (uint(32-kT) % 32))
	aq = kR
	eb = kS
	ec = ea & 7
	aV = o + i(u(kT)>>3)
	goto bl
bg:
	lg = b + -1
	pD = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+lg)), 0, 1))))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(e+pD<<2)), 0, 4)))
	lh = eq & -256
	li = eq & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = i(u(lh) >> (uint(32-li) % 32))
	ar = lg
	er = lh
	es = eq & 7
	aY = o + i(u(li)>>3)
	goto bh
a7:
	lF = 0
	eG = b + j + -1
	lG = lF
	lH = lF
	lI = ac + 1
bo:
	pK = i(*B(p.Add(a, base.MemoryEA(m, v(u(eG)), 0, 1))))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(e+pK<<2)), 0, 4)))
	eI = i(u(lG)>>(uint(eH&255)%32)) | eH&-256
	lJ = -1
	eJ = eH + lH
	lK = lI + lJ
	if 1 < u(lK) {
		eG = eG + lJ
		lG = eI
		lH = eJ
		lI = lK
		goto bo
	}
	lL = eJ & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = i(u(eI) >> (uint(32-lL) % 32))
	eK = eI
	eL = eJ & 7
	a1 = o + i(u(lL)>>3)
	a2 = b - ac
	goto a8
at:
	e5 = w
	goto au
a4:
	if u(ag+-65536) < 4294901761 {
		R = S
		goto a
	}
	R = mt + ag + 6
	goto a
aR:
	switch e7 + -8 {
	case 0, 1, 2:
		goto bp
	case 3:
		goto bq
	default:
	}
	af = base.I32_rem_s(q, i(3))
	if 1 <= af {
		goto br
	}
	nJ = 0
	f2 = nJ
	f3 = nJ
	bc = r
	bd = q
bs:
	qe = base.I32_rem_s(bd, i(6))
	if qe == 0 {
		f7 = f2
		f8 = f3
		f9 = bc
		be = bd
		goto bt
	}
	f4 = 0
	nR = f2
	nS = f3
bu:
	qf = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+(af^-1+(q+af>>31&af))+f4)), 0, 1))))
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(f+qf<<2)), 0, 4)))
	nT = i(u(nR)>>(uint(f5&255)%32)) | f5
	nU = f5 + nS
	nV = f4 + -1
	if nV != -2 {
		f4 = nV
		nR = nT
		nS = nU
		goto bu
	}
	nW = bd + -3
	qg = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+nW)), 0, 1))))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(f+qg<<2)), 0, 4)))
	nX = 255
	nY = i(u(nT)>>(uint(f6&nX)%32)) | f6
	nZ = f6 + nU
	n0 = nZ & nX
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4))) = i(u(nY) >> (uint(32-n0) % 32))
	f7 = nY
	f8 = nZ & 7
	f9 = bc + i(u(n0)>>3)
	be = nW
bt:
	if be < 1 {
		P = f7
		Q = f8
		D = f9
		goto e
	}
	n1 = be + k
	n2 = f7
	n3 = f8
	ga = f9
	gb = n1 + -4
	gc = n1 + -1
	aw = be
bv:
	gd = 0
	n4 = n2
	n5 = n3
bw:
	qh = i(*B(p.Add(a, base.MemoryEA(m, v(u(gc+gd)), 0, 1))))
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(f+qh<<2)), 0, 4)))
	n6 = i(u(n4)>>(uint(ge&255)%32)) | ge
	n7 = ge + n5
	n8 = gd + -1
	if n8 != -2 {
		gd = n8
		n4 = n6
		n5 = n7
		goto bw
	}
	qi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+k+-3)), 0, 1))))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(f+qi<<2)), 0, 4)))
	n9 = 255
	oa = i(u(n6)>>(uint(gf&n9)%32)) | gf
	ob = gf + n7
	oc = ob & n9
	*I(p.Add(a, base.MemoryEA(m, v(u(ga)), 0, 4))) = i(u(oa) >> (uint(32-oc) % 32))
	gg = 0
	gh = gg
	od = gg
	oe = gg
bx:
	qj = i(*B(p.Add(a, base.MemoryEA(m, v(u(gb+gh)), 0, 1))))
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(f+qj<<2)), 0, 4)))
	of = i(u(oe)>>(uint(gi&255)%32)) | gi
	og = gi + od
	oh = gh + -1
	if oh != -2 {
		gh = oh
		od = og
		oe = of
		goto bx
	}
	oi = 3
	oj = ga + i(u(oc)>>(uint(oi)%32))
	qk = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6+aw)), 0, 1))))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(f+qk<<2)), 0, 4)))
	gk = 255
	ok = gj + og
	gl = i(u(of)>>(uint(gj&gk)%32)) | i(u(oa)>>(uint(ok&gk)%32)) | gj
	ol = 7
	om = ok + ob&ol
	on = om & gk
	*I(p.Add(a, base.MemoryEA(m, v(u(oj)), 0, 4))) = i(u(gl) >> (uint(32-on) % 32))
	oo = om & ol
	op = oj + i(u(on)>>(uint(oi)%32))
	gm = -6
	if 6 < aw {
		n2 = gl
		n3 = oo
		ga = op
		gb = gb + gm
		gc = gc + gm
		aw = aw + gm
		goto bv
	}
	P = gl
	Q = oo
	D = op
	goto e
aS:
	mv = q + -1
	pS = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+mv)), 0, 1))))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(f+pS<<2)), 0, 4)))
	mw = e8 & -256
	mx = e8 & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = i(u(mw) >> (uint(32-mx) % 32))
	my = r + i(u(mx)>>3)
	if u(x) < u(my) {
		goto by
	}
	mz = my
bz:
	at = mv
	e9 = mw
	fa = e8 & 7
	a4 = mz
	goto aT
by:
	mz = x
	goto bz
aV:
	mG = x
	goto aW
aY:
	fn = x
	goto aZ
a0:
	fr = x
	goto a1
bp:
	if q&-2147483647 == 1 {
		goto bA
	}
	av = q
	fJ = 0
	fK = 0
	a9 = r
bB:
	if av&3 == 0 {
		fO = av
		fP = fJ
		fQ = fK
		fR = a9
		goto bC
	}
	p7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+av+-1)), 0, 1))))
	no = 2
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(f+p7<<(uint(no)%32))), 0, 4)))
	fM = 255
	np = av + -2
	p8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+np)), 0, 1))))
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(f+p8<<(uint(no)%32))), 0, 4)))
	nq = i(u(i(u(fJ)>>(uint(fL&fM)%32))|fL)>>(uint(fN&fM)%32)) | fN
	nr = fL + fK + fN
	ns = nr & fM
	*I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4))) = i(u(nq) >> (uint(32-ns) % 32))
	fO = np
	fP = nq
	fQ = nr & 7
	fR = a9 + i(u(ns)>>3)
bC:
	if fO < 1 {
		P = fP
		Q = fQ
		D = fR
		goto e
	}
	fS = fO + 4
	nt = fP
	nu = fQ
	fT = fR
bD:
	ba = k + fS
	p9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+-5)), 0, 1))))
	bb = 2
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(f+p9<<(uint(bb)%32))), 0, 4)))
	ae = 255
	qa = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+-6)), 0, 1))))
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(f+qa<<(uint(bb)%32))), 0, 4)))
	nv = i(u(i(u(nt)>>(uint(fU&ae)%32))|fU)>>(uint(fV&ae)%32)) | fV
	nw = 32
	nx = fU + nu + fV
	ny = nx & ae
	*I(p.Add(a, base.MemoryEA(m, v(u(fT)), 0, 4))) = i(u(nv) >> (uint(nw-ny) % 32))
	nz = 3
	nA = fT + i(u(ny)>>(uint(nz)%32))
	qb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+-7)), 0, 1))))
	nB = *I(p.Add(a, base.MemoryEA(m, v(u(f+qb<<(uint(bb)%32))), 0, 4)))
	qc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+-8)), 0, 1))))
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(f+qc<<(uint(bb)%32))), 0, 4)))
	nC = fW + nB
	fX = i(u(nB)>>(uint(fW&ae)%32)) | i(u(nv)>>(uint(nC&ae)%32)) | fW
	nD = 7
	nE = nC + nx&nD
	nF = nE & ae
	*I(p.Add(a, base.MemoryEA(m, v(u(nA)), 0, 4))) = i(u(fX) >> (uint(nw-nF) % 32))
	nG = nE & nD
	nH = nA + i(u(nF)>>(uint(nz)%32))
	nI = fS + -4
	if 4 < u(nI) {
		fS = nI
		nt = fX
		nu = nG
		fT = nH
		goto bD
	}
	P = fX
	Q = nG
	D = nH
	goto e
bq:
	if q&-2147483647 == 1 {
		goto bE
	}
	au = q
	ft = 0
	fu = 0
	a6 = r
bF:
	if au&3 == 0 {
		fy = au
		fz = ft
		fA = fu
		fB = a6
		goto bG
	}
	p0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+au+-1)), 0, 1))))
	mZ = 2
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(f+p0<<(uint(mZ)%32))), 0, 4)))
	fw = 255
	m0 = au + -2
	p1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+m0)), 0, 1))))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(f+p1<<(uint(mZ)%32))), 0, 4)))
	m1 = i(u(i(u(ft)>>(uint(fv&fw)%32))|fv)>>(uint(fx&fw)%32)) | fx&-256
	m2 = fv + fu + fx
	m3 = m2 & fw
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = i(u(m1) >> (uint(32-m3) % 32))
	fy = m0
	fz = m1
	fA = m2 & 7
	fB = a6 + i(u(m3)>>3)
bG:
	if fy < 1 {
		P = fz
		Q = fA
		D = fB
		goto e
	}
	fC = fy + 4
	m4 = fz
	m5 = fA
	fD = fB
bH:
	a7 = k + fC
	p2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+-5)), 0, 1))))
	a8 = 2
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(f+p2<<(uint(a8)%32))), 0, 4)))
	ad = 255
	p3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+-6)), 0, 1))))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(f+p3<<(uint(a8)%32))), 0, 4)))
	m6 = -256
	m7 = i(u(i(u(m4)>>(uint(fE&ad)%32))|fE)>>(uint(fF&ad)%32)) | fF&m6
	m8 = 32
	m9 = fE + m5 + fF
	na = m9 & ad
	*I(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 4))) = i(u(m7) >> (uint(m8-na) % 32))
	nb = 3
	nc = fD + i(u(na)>>(uint(nb)%32))
	p4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+-7)), 0, 1))))
	nd = *I(p.Add(a, base.MemoryEA(m, v(u(f+p4<<(uint(a8)%32))), 0, 4)))
	p5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7+-8)), 0, 1))))
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(f+p5<<(uint(a8)%32))), 0, 4)))
	ne = fG + nd
	fH = i(u(nd)>>(uint(fG&ad)%32)) | fG&m6 | i(u(m7)>>(uint(ne&ad)%32))
	nf = 7
	ng = ne + m9&nf
	nh = ng & ad
	*I(p.Add(a, base.MemoryEA(m, v(u(nc)), 0, 4))) = i(u(fH) >> (uint(m8-nh) % 32))
	ni = ng & nf
	nj = nc + i(u(nh)>>(uint(nb)%32))
	nk = fC + -4
	if 4 < u(nk) {
		fC = nk
		m4 = fH
		m5 = ni
		fD = nj
		goto bH
	}
	P = fH
	Q = ni
	D = nj
	goto e
bE:
	mW = q + -1
	pZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+mW)), 0, 1))))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(f+pZ<<2)), 0, 4)))
	mX = fs & -256
	mY = fs & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = i(u(mX) >> (uint(32-mY) % 32))
	au = mW
	ft = mX
	fu = fs & 7
	a6 = r + i(u(mY)>>3)
	goto bF
bA:
	nl = q + -1
	p6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+nl)), 0, 1))))
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(f+p6<<2)), 0, 4)))
	nm = fI & -256
	nn = fI & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = i(u(nm) >> (uint(32-nn) % 32))
	av = nl
	fJ = nm
	fK = fI & 7
	a9 = r + i(u(nn)>>3)
	goto bB
br:
	nK = 0
	fY = q + k + -1
	nL = nK
	nM = nK
	nN = af + 1
bI:
	qd = i(*B(p.Add(a, base.MemoryEA(m, v(u(fY)), 0, 1))))
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(f+qd<<2)), 0, 4)))
	f0 = i(u(nL)>>(uint(fZ&255)%32)) | fZ&-256
	nO = -1
	f1 = fZ + nM
	nP = nN + nO
	if 1 < u(nP) {
		fY = fY + nO
		nL = f0
		nM = f1
		nN = nP
		goto bI
	}
	nQ = f1 & 255
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = i(u(f0) >> (uint(32-nQ) % 32))
	f2 = f0
	f3 = f1 & 7
	bc = r + i(u(nQ)>>3)
	bd = q - af
	goto bs
a2:
	gn = x
	goto a3
}
func Fn66120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, w, x, c, d, y, z, A, B, C, D, E, h, j, F, G i
	var k, l, e, H, n, J, K, L, b, o, q, N, O, r, f, P i
	var Q, R, s, t i
	_, _ = B, J
	g = 0
	w = m.G0
	x = 16
	c = w - x
	m.G0 = c
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if y == g {
		h = g
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, v(u(d))+4)) = z
		A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
		B = 20
		C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
		D = A - d + C + -16
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(D))
		E = *I(p.Add(a, v(u(d))+8))
		h = E
	}
	j = 8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if l3 != 0 {
		k = j
	} else {
		k = 0
	}
	l = -8
	if u(l2) < 9 {
		e = (l1 + 7) & l
	} else {
		e = l1 + l2 + l
	}
	Fn66116(m, c+j, G&-8, h, k+e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		return 0
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	J = 24
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	L = n + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), u(L))
	b = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = n
	o = 0
	*I(p.Add(a, v(u(b))+4)) = o
	*I(p.Add(a, u(b))) = d
	q = 16
	N = b + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(N))
	O = *I(p.Add(a, v(u(b))+8))
	r = -8
	f = b + O&r
	*I(p.Add(a, v(u(l0))+4)) = f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(b))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	R = Q + e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(R))
	s = f + r
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4))) = l3
	t = (l2 + P + -1) & (o - l2)
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = t
	m.G0 = c + q
	return t
}
func Fn66546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, n, o, e, f, c, q, r, g, s, t, w, x, F, G i
	var d, y, z, j, A, J, K, C, D, l, E i
	b = l0 + 2908
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+l2<<2)), 0, 4)))
	n = l2 << 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5200, 4)))
	if o < n {
		l = l2
		goto a
	}
	e = l0 + 5208
	f = l2
	c = n
	q = o
d:
	if q <= c {
		goto b
	}
	r = c | 1
	g = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+r<<(uint(g)%32))), 0, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+s<<(uint(g)%32))), 0, 2))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<(uint(g)%32))), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+w<<(uint(g)%32))), 0, 2))))
	if u(t) < u(x) {
		goto e
	}
	if t != x {
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+s)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 1))))
	if u(G) < u(F) {
		d = c
		goto c
	}
e:
	d = r
c:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+h<<2)), 0, 2))))
	z = 2
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<(uint(z)%32))), 0, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+j<<(uint(z)%32))), 0, 2))))
	if u(y) < u(A) {
		l = f
		goto a
	}
	if y != A {
		goto f
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+j)), 0, 1))))
	if u(J) <= u(K) {
		l = f
		goto a
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f<<2)), 0, 4))) = j
	C = d << 1
	D = *I(p.Add(a, v(u(l0))+v(k[75])))
	if C <= D {
		f = d
		c = C
		q = D
		goto d
	}
	E = d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+E<<2)), 0, 4))) = h
	return
a:
	E = l
	goto g
b:
	d = c
	goto c
}
