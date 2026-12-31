package p249

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p248"
	"sync/atomic"
	p "unsafe"
)

func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, s, d, c, e, N, t, b, h, O, P, w, Q, R, T, U i
	var g, k, l, x, V, W, X, Y, y, z, Z, A, n, aa, o, f i
	var C, q, D, E, F, G, H, K i
	var r, ab, ac j
	if l0 == 0 {
		return 0
	}
	if l1 != -1 {
		goto h
	}
	d = l0
	c = -1
	e = 1
a:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	t = 0
	b = N
	h = t
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	if u(O) <= u(h) {
		K = t
		goto e
	}
	P = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if P&w&12 == 0 {
		goto b
	}
	if c != -1 {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	R = Fn9471(m, Q, d)
	a = m.M
	if R == 0 {
		o = w
		goto f
	}
b:
	b = b + 24
	h = h + 1
	goto i
h:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch L + -43 {
	case 0:
		goto k
	default:
		d = l0
		c = l1
		e = 1
		goto a
	case 2:
	}
	d = l0 + 1
	c = l1 + -1
	e = 0
	goto a
k:
	s = 1
	d = l0 + s
	c = l1 + -1
	e = s
	goto a
e:
	return K
f:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	f = *I(p.Add(a, v(u(l2))+20))
	if f == 0 {
		goto c
	}
	C = o & 1
	q = o & 3840
	if q == 0 {
		goto l
	}
	if q != 256 {
		goto m
	}
	D = 32
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2+D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = base.I32_wrap_i64(r)
	if e == C {
		goto o
	}
	H = F | G
p:
	*I(p.Add(a, u(E))) = H
g:
	K = 1
	goto e
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	if T != c {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = U
	k = d
	l = c
q:
	x = 0
	if l == x {
		n = x
		goto d
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	W = Fn3556(m, V)
	a = m.M
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	Y = Fn3556(m, X)
	a = m.M
	y = W - Y
	if y != 0 {
		n = y
		goto d
	}
	z = 0
	Z = i(*B(p.Add(a, u(g))))
	if Z == z {
		n = z
		goto d
	}
	A = 1
	g = g + A
	k = k + A
	l = l + -1
	goto q
r:
	if n != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	o = aa
	goto f
d:
	goto r
c:
	goto g
l:
	if e == C {
		goto s
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = ab | r
	goto g
m:
	if q != 512 {
		goto c
	}
	D = 36
	goto n
o:
	H = F & (G ^ -1)
	goto p
s:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = ac & (r ^ -1)
	goto c
}
func Fn612(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, n, o, q, r, s, t, w, x, f, g, y, z, A, C i
	var h, D, E, F, G, H, K, L, k, N, O i
	var c, l j
	_, _, _, _ = w, A, F, K
	d = 1
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	n = *I(p.Add(a, v(u(l0))+88))
	if u(n) <= u(e) {
		goto c
	}
	*I(p.Add(a, v(u(l0))+92)) = e + 1
	o = *I(p.Add(a, u(l0)))
	q = Fn613(m, o, l0+96+e*40, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q & d
	goto b
c:
	c = 0
	*J(p.Add(a, v(u(l0))+88)) = c
	*J(p.Add(a, v(u(l0))+60)) = c
	*J(p.Add(a, v(u(l0))+40)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = c
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 1))) = b(s)
	t = *I(p.Add(a, v(u(l0))+28))
	w = Fn1260(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	g = *I(p.Add(a, v(u(l0))+12))
	if g == f {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	h = *I(p.Add(a, v(u(l0))+16))
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *I(p.Add(a, v(u(l0))+28))
	K = Fn1260(m, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = k
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = l
	N = *I(p.Add(a, v(u(l0))+68))
	if N == k {
		goto f
	}
	Fn605(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	return d
a:
	return 0
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, G, c, H, J, K, r, h, e, L, s, t, w, f, d, j i
	var k, x, N, l, O, P, Q, y, z, R, S, T, g, U, n, V i
	var W, A, o, C, X, Y, D, Z, aa, ab, E, ac, ad, F i
	_ = N
	if l1 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	c = l1
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if base.B2i32(H != 0) == 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(l0))+4))
	if J == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = K | 258
c:
	r = 0
	h = *I(p.Add(a, v(u(l0))+4))
	e = h + -1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if L&4 == r {
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = 0
	if t < s {
		goto h
	}
	w = t
i:
	f = 0
	d = f
	j = f
	k = f
	x = f
j:
	if w == d {
		goto k
	}
	N = base.B2i32(e == d)
	if e == d {
		goto l
	}
	l = x
m:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+j)), 0, 4)))
	Q = Fn1357(m, P)
	a = m.M
	if e == d {
		goto n
	}
	y = 0
o:
	d = d + 1
	j = j + 4
	k = (l^-1)&32 + k + y
	x = l
	goto j
p:
	ab = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if base.B2i32(ab == 0) == 0 {
		goto q
	}
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ac)
	F = n
r:
	*I(p.Add(a, u(c))) = F
	return c
d:
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 522427, C, 349033)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 13, A, D, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if o == l1 {
		goto s
	}
	Fn1151(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
s:
	return 0
e:
	q = Fn1072(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto f
	}
	A = 524554
	o = 0
	C = 479
	goto d
a:
	return 0
b:
	U = base.I32_div_s(g+7, i(8))
	if u(g+14) < 15 {
		goto t
	}
	n = U
u:
	V = Fn1068(m, c, r, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto p
	}
	A = 524301
	o = c
	C = 492
	goto d
g:
	if h != 0 {
		goto v
	}
	g = 0
	goto b
h:
	w = s
	goto i
k:
	if h != 0 {
		goto w
	}
	z = 0
x:
	g = z
	goto b
l:
	l = -1
	goto m
n:
	y = Q
	goto o
w:
	z = k
	goto x
v:
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+e<<2)), 0, 4)))
	T = Fn1357(m, S)
	a = m.M
	g = T + e<<5
	goto b
t:
	n = 1
	goto u
q:
	ad = Fn1378(m, l0, E, -1, 0, 1)
	a = m.M
	F = ad
	goto r
}
func Fn1421(m *base.Module, l0 int32) {
	a := m.M
	var f, n, o, b, q, r, d, c, s, g, h, j, t, w, e, k i
	var x, y, l, z, A i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if f != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if n == 0 {
		goto d
	}
c:
	*I(p.Add(a, v(u(l0))+36)) = f + 1
	return
d:
	o = *I(p.Add(a, v(u(l0))+32))
	b = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+28))
	if b == q {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+20))
	e = b
	k = r
f:
	*I(p.Add(a, v(u(l0))+24)) = e + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k+e<<2)), 0, 4))) = o
	return
g:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 521005, 193, 69735)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 3, 109, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = A + 1
	return
e:
	if b != 0 {
		goto h
	}
	d = 32
i:
	c = Fn3730(m, d<<2, 521005, 273)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, v(u(l0))+24))
	if h == 0 {
		goto b
	}
	j = h << 2
	if j == 0 {
		goto b
	}
	base.MemoryCopy(m, c, g, j)
b:
	Fn3734(m, g, 521005, 277)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+20)) = c
	w = *I(p.Add(a, v(u(l0))+24))
	e = w
	k = c
	goto f
h:
	d = i(u(b*3) >> 1)
	goto i
a:
	return
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, l, n, o, q, r, s, t, w, x, e, y, z, f i
	var g, h, A, B, d, C, j, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T i
	_, _ = w, F
	c = Fn1719(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	b = Fn1645(m, 0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn1721(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	return 0
a:
	return 0
d:
	if l0 == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1721(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = Fn1729(m, c, r, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = c + 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn3415(m, e, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if f == 0 {
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h <= 1 {
		goto g
	}
	d = -1
b:
	C = *I(p.Add(a, v(u(b))+16))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	E = *I(p.Add(a, u(j)))
	F = Fn3422(m, e, D, E, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+16))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn1157(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn1363(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+16))
	Fn3734(m, P, 532289, 125)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = 0
f:
	Fn3734(m, b, 532289, 129)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = S & -61441
	T = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = T | 4096
	return c
g:
	if h != 1 {
		d = 0
		goto b
	}
	A = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	d = B
	goto b
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, n, o, q, r, s, t, b, w, x, y i
	var e, z, c, A, B, C, D, E, F, G, H, d, J i
	if 1 < u(l3) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if base.B2i32(j == 0) == 0 {
		goto f
	}
b:
	k = Fn2085(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
f:
	if l2 == 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	n = Fn2084(m, l0, l1, l2, 0, l6)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
c:
	if l2 != 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	s = Fn2084(m, l0, l1, q, r, l6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
d:
	b = Fn2036(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 526315, 902, 304372)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 524304, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
g:
	c = 0
	A = Fn2084(m, l0, b, l2, c, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = c
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	E = Fn2084(m, l0, l1, C, D, l6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = c
		goto e
	}
	G = Fn2070(m, l0, l1, b, l1, l6)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = base.B2i32(G != 0)
e:
	Fn2033(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return d
}
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, G, H, l, J, n, r, s, t, w, e, x, y, z, K i
	var X, o, L, N, Y, c, q, A, f, O, Z, d, P, g, C, h i
	var Q, aa, ab, ac i
	var ad, D, ae, af, R, E, ag, ah, S, ai, T, aj, ak, F, al, am j
	var V j
	_, _ = aj, ak
	W = m.G0
	b = W - 128
	m.G0 = b
	if l2 != 0 {
		goto d
	}
	base.MemoryFill(m, l0, i(0), i(56))
b:
	m.G0 = b + 128
	return
d:
	G = base.I32_rem_u_s(l2, i(56))
	H = l2 - G
	if G != 0 {
		goto e
	}
	l = H + -56
f:
	J = 0
	n = J
	r = J
g:
	if n == 14 {
		goto h
	}
	s = 0
	w = s
	x = s
	z = s
	t = w
	e = x
	y = z
i:
	K = r + e
	if 3 < u(e) {
		goto c
	}
	if u(l2-l) <= u(K) {
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l+r+e)), 0, 1))))
	w = t + 8
	x = e + 1
	z = i(j(X<<(uint(t)%32)) | j(y))
	t = w
	e = x
	y = z
	goto i
e:
	l = H
	goto f
h:
	if l2 == 56 {
		goto j
	}
	o = l
k:
	if o == 0 {
		goto l
	}
	L = 64
	N = b + L
	Y = m.G0
	c = Y - L
	m.G0 = c
	base.MemoryFill(m, c, i(0), i(60))
	q = 0
	A = 0
m:
	if q == 14 {
		goto n
	}
	ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(N+q<<2)), 0, 4))))
	D = 0
	f = 0
o:
	if f == 56 {
		goto p
	}
	O = c + f
	ae = j(*U(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))))
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(f+i(k[0]))), 0, 4))))
	R = D + ae + af*ad
	*U(p.Add(a, u(O))) = u(R)
	D = j(v(R) >> 32)
	f = f + 4
	goto o
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64+n<<2)), 0, 4))) = y
	n = n + 1
	r = K
	goto g
j:
	Fn2210(m, l0, b+64, 9451632)
	a = m.M
	Fn2210(m, l0, l0, 9451760)
	a = m.M
	Fn2216(m, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	base.MemoryCopy(m, l0, b+64, i(56))
	Fn2216(m, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2216(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
q:
	Fn2215(m, b, l1+-56+o, 56)
	a = m.M
	g = 0
r:
	if g == 56 {
		goto s
	}
	aj = j(*U(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4))))
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 4))))
	g = g + 4
	goto r
n:
	Fn2211(m, N, c, 9451824, A)
	a = m.M
	m.G0 = c + 64
	goto q
p:
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = u(D)
	Z = *I(p.Add(a, u(c)))
	E = 0
	d = 0
t:
	if d == 56 {
		goto u
	}
	P = c + d
	ag = j(*U(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))))
	ah = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4))))
	S = E + ag + ah*base.I64_extend_i32_u(Z*-1366193211)
	if d == 0 {
		goto v
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(P+-4)), 0, 4))) = u(S)
v:
	E = j(v(S) >> 32)
	d = d + 4
	goto t
u:
	ai = j(*U(p.Add(a, v(u(c))+56)))
	T = E + base.I64_extend_i32_u(A) + ai
	*U(p.Add(a, v(u(c))+52)) = u(T)
	q = q + 1
	A = base.I32_wrap_i64(j(v(T) >> 32))
	goto m
w:
	C = b + 64
	F = 0
	h = 0
x:
	if h == 56 {
		goto y
	}
	Q = C + h
	al = j(*U(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))))
	am = j(*U(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4))))
	V = F + al + am
	*U(p.Add(a, u(Q))) = u(V)
	F = j(v(V) >> 32)
	h = h + 4
	goto x
s:
	Fn2209(m, b, b, 9451632)
	a = m.M
	goto w
z:
	o = o + -56
	goto k
y:
	Fn2211(m, C, C, 9451824, base.I32_wrap_i64(F))
	a = m.M
	goto z
a:
	return
}
func Fn2865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, j, k, b, l, e, n, o, f, q, r, s, g, t, w i
	var x, y, d i
	h = m.G0
	c = h - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	j = Fn1302(m, l0, 1562899, c+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 1 {
		goto c
	}
	b = 0
d:
	l = base.I32_div_u_s(b, i(15))
	if l3 == b {
		goto e
	}
	if l*15 != b {
		goto f
	}
	if b == 0 {
		goto g
	}
	e = 0
	n = Fn1302(m, l0, 9359890, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 1 {
		d = e
		goto b
	}
g:
	f = 0
	q = Fn1302(m, l0, 1555537, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		d = f
		goto b
	}
f:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 1))))
	if l3+-1 == b {
		goto h
	}
	g = 1028868
i:
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = s
	t = Fn1302(m, l0, 172533, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t < 1 {
		goto c
	}
	b = b + 1
	goto d
b:
	m.G0 = c + 32
	return d
c:
	d = 0
	goto b
a:
	return 0
e:
	x = Fn1302(m, l0, 9359890, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(0 < x)
	goto b
h:
	g = 9359917
	goto i
}
func Fn4150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, b, g, h, r, j, s, t, w, x, y, z, A, d, B i
	var k, l, n, C, o, D, E, F, e, G, H, c i
	_ = H
	f = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	if l0 == f {
		c = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != 0 {
		c = g
		goto a
	}
	h = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r == h {
		c = h
		goto a
	}
	j = Fn4146(m, b+12, 9575136, 1344, 4, 1207)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t*24)), 9518088, 4)))
	c = w
a:
	m.G0 = b + 16
	return c
d:
	x = Fn4137(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn2573(m, 523176, 400, 453004)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	Fn2574(m, 8, 786703, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = d
		goto a
	}
b:
	return 0
e:
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17638420, 4)))
	if l == k {
		e = k
		goto c
	}
	n = 0
	*I(p.Add(a, v(u(b))+4)) = n
	C = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+8)) = C
	o = Fn3458(m, l, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if o == 0 {
		e = n
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	e = F
c:
	if l1 == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	H = Fn4028(m, G)
	a = m.M
f:
	c = e
	goto a
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, n, f, k, o, g, q, l, r, s, t, w, c, h, d, j i
	var x, y, z, A, B, C, D, E, F, G, H, J, e, K i
	b = Fn2898(m, l1, 135, 865851, 256934, l8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if b == f {
		g = f
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if k == 0 {
		g = f
		goto c
	}
	o = Fn4797(m, k)
	a = m.M
	g = o
c:
	if g != 0 {
		goto g
	}
	Fn2885(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l == 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if r == 0 {
		goto d
	}
h:
	s = Fn4221(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
b:
	Fn2885(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return e
d:
	H = Fn4233(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return H
g:
	if l3|l5 != 0 {
		c = l3
		h = l4
		d = l5
		goto e
	}
	if l6 != 0 {
		goto i
	}
	c = 0
	h = l4
	d = 1223
e:
	if l2 == 0 {
		goto f
	}
	j = 0
	x = Fn2799(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn2895(m, b, x, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = j
		goto b
	}
	if c == 0 {
		goto j
	}
	B = Fn2896(m, b, c, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		e = j
		goto b
	}
j:
	if d == 0 {
		goto f
	}
	D = Fn2897(m, b, d, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = j
		goto b
	}
f:
	F = Fn2849(m, b, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = F
		goto b
	}
a:
	return 0
i:
	w = Fn9478(m, l6)
	a = m.M
	c = l6
	h = w
	d = 0
	goto e
}
func Fn4246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, k, b, l, n, d, o, q, r, s, t, e, g, h, w, x i
	var y, z, j, A, B, f i
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+4)) = c
	if l4 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 524406, 151, 38307)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 35, 786690, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = d
b:
	m.G0 = b + 16
	return f
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	r = *I(p.Add(a, u(l4)))
	s = Fn4244(m, l0, l2, l3, q, r, b+12, b+4, 0, l6, l7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		f = c
		goto b
	}
	e = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+8)) = e
	g = *I(p.Add(a, v(u(b))+4))
	h = Fn1116(m, 0, b+8, g, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l5 == 0 {
		goto d
	}
	Fn3737(m, e, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	if h != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 524406, 170, 38307)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 35, 101, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	Fn3734(m, e, 524406, 171)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = h
		goto b
	}
a:
	return 0
}
func Fn5095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, W, b, t, w, x, g, X, y, h, Y, Z, aa, c, z, k i
	var ab, A, ac, ad, ae, af, B, l, C, f, ag, D, n, ah, ai, aj i
	var d, E, o, ak, F, al, am, an, ao, G, q, H, ap, J, r, aq i
	var K, L, N, O, P, Q, ar, R, s, as, S, T, U, V, e i
	j = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	*I(p.Add(a, v(u(b))+8)) = j
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(b))) = j
	t = 1
	if l1 == j {
		e = t
		goto a
	}
	if l0 == l1 {
		e = t
		goto a
	}
	if l0 != 0 {
		goto h
	}
	e = 0
a:
	m.G0 = b + 16
	return e
h:
	w = 0
	x = w
	g = w
i:
	if l1 != 0 {
		goto j
	}
	y = -1
k:
	if !(g < y) {
		e = 1
		goto a
	}
	h = 0
	if l1 == h {
		c = h
		goto b
	}
	if g < 0 {
		c = h
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if Y <= g {
		c = 0
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+g<<2)), 0, 4)))
	c = aa
b:
	z = b + 4
	k = 0
	if c == k {
		l = k
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch ab {
	case 0:
		goto l
	case 1:
		goto m
	default:
		l = k
	}
d:
	if l == 0 {
		e = h
		goto a
	}
	C = *I(p.Add(a, u(b)))
	f = x
n:
	if l0 != 0 {
		goto o
	}
	D = -1
p:
	if D <= f {
		e = h
		goto a
	}
	n = 0
	if l0 == n {
		d = n
		goto c
	}
	if f < 0 {
		d = n
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ah <= f {
		d = 0
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+f<<2)), 0, 4)))
	d = aj
c:
	E = b + 12
	o = 0
	if d == o {
		q = o
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch ak {
	case 0:
		goto q
	case 1:
		goto r
	default:
		q = o
	}
e:
	if q == 0 {
		e = h
		goto a
	}
	H = *I(p.Add(a, v(u(b))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	J = 256
	r = ap & J
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if r == aq&J {
		goto s
	}
	if r != 0 {
		goto t
	}
	K = 1
u:
	O = K
v:
	if O < 0 {
		goto w
	}
	P = *I(p.Add(a, v(u(b))+12))
	Q = *I(p.Add(a, v(u(b))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	R = 256
	s = ar & R
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if s == as&R {
		goto x
	}
	if s != 0 {
		goto y
	}
	S = 1
z:
	V = S
A:
	if V <= 0 {
		x = f
		g = g + 1
		goto i
	}
	e = 0
	goto a
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = X
	goto k
f:
	*I(p.Add(a, u(b))) = B
	l = 1
	goto d
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = ad
	ae = *I(p.Add(a, v(u(c))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	B = af
	goto f
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = A
	B = A
	goto f
o:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = ag
	goto p
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = G
	q = 1
	goto e
r:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = am
	an = *I(p.Add(a, v(u(d))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	G = ao
	goto g
q:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = F
	G = F
	goto g
w:
	f = f + 1
	goto n
s:
	L = Fn1076(m, H, C)
	a = m.M
	if r != 0 {
		goto B
	}
	N = L
C:
	O = N
	goto v
t:
	K = -1
	goto u
B:
	N = 0 - L
	goto C
x:
	T = Fn1076(m, P, Q)
	a = m.M
	if s != 0 {
		goto D
	}
	U = T
E:
	V = U
	goto A
y:
	S = -1
	goto z
D:
	U = 0 - T
	goto E
}
func Fn5185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, d, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, c, e, A, B, C i
	_, _, _, _, _, _, _ = g, j, l, o, r, x, B
	f = m.G0
	b = f - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 9359917
	*I(p.Add(a, v(u(b))+32)) = l3
	g = Fn1302(m, l2, 1537489, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		goto d
	}
	j = Fn4516(m, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	o = Fn1278(m, l2, 9359890)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l3
	r = Fn1302(m, l2, 1545557, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = Fn1106(m, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if c == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if e == 0 {
		goto c
	}
	A = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(b))+12)) = e
	*I(p.Add(a, v(u(b))+8)) = A
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = l3
	B = Fn1302(m, l2, 172374, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return 1
a:
	return 0
d:
	l = Fn1302(m, l2, 373745, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, n, c, o, d, q, r, s, t, w, k, e, x, f, y, z i
	var g, A, C, D, h, E, F, l i
	j = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = o
	if l3 != 0 {
		goto c
	}
	if l4 != 0 {
		goto c
	}
	if l5 == 0 {
		k = j
		goto d
	}
c:
	d = Fn3731(m, 24, 520594, 508)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = d
	if d != 0 {
		goto f
	}
	l = 0
g:
	m.G0 = c + 16
	return l
b:
	E = *I(p.Add(a, v(u(c))+12))
	Fn5624(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = h
	goto g
e:
	h = 0
	goto b
d:
	e = Fn5621(m, k, c+8, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	f = Fn5630(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn5624(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(c))+12)) = g
	if f == g {
		h = g
		goto b
	}
	A = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(l1))) = A
	if l0 == 0 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3229(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = f
h:
	h = f
	goto b
a:
	return 0
f:
	r = Fn5625(m, d, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))))
	w = t&254 | l5
	*B(p.Add(a, v(u(d))+20)) = b(w)
	k = c + 12
	goto d
}
func Fn5677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, T, b, c, d, e i
	var f, g, h, j, l, n, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, o, q, r, s, t, w, x, y, z, A, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, U, B, C, D, E, F, G, H, J, au, Y, Z i
	var aa, ab, ac, ad, ae, af, K, L, N, O, P, Q, R, S, av, aw i
	var V, W, X, a0, a1, a2, ag, ah, ax, a3, ay, az, a4, ai, aA, a5 i
	var aB, a6, a7, aC, aD, aE, a8, aF i
	_ = aR
	aG = 0
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 17639696, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 17639700, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 17639704, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 17639708, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 17639712, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17639716, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 17639720, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17639724, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 17639728, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 17639732, 4)))
	T = l1
	b = aH
	c = aI
	d = aJ
	e = aK
	f = aL
	g = aM
	h = aN
	j = aO
	l = aP
	n = aQ
g:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	switch aj + -40 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	default:
	}
	if aj != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	aR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 17639736, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 17639740, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 17639744, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17639748, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 17639752, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17639756, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 17639760, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 17639764, 4)))
	U = l1
	B = aS
	C = aT
	D = aU
	E = aV
	F = aW
	G = aX
	H = aY
	J = aZ
r:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	switch au + -96 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		K = B
		L = C
		N = D
		O = E
		P = F
		Q = G
		R = H
		S = J
		goto b
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	default:
	}
	if au != 0 {
		K = B
		L = C
		N = D
		O = E
		P = F
		Q = G
		R = H
		S = J
		goto b
	}
	av = 1
A:
	if av == 0 {
		aF = aG
		goto e
	}
	aw = 0
	V = l1
	W = aw
	X = aw
B:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	switch a0 {
	case 0:
		goto C
	default:
		ag = W
		ah = X
	case 2:
		goto D
	case 4:
		goto E
	}
f:
	V = V + 8
	W = ag
	X = ah
	goto B
e:
	return aF
a:
	T = T + 8
	b = o
	c = q
	d = r
	e = s
	f = t
	g = w
	h = x
	j = y
	l = z
	n = A
	goto g
n:
	if n != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[2])) = at
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = at
	goto a
m:
	if l != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[3])) = as
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = as
	A = n
	goto a
l:
	if j != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[4])) = ar
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = ar
	z = l
	A = n
	goto a
q:
	if h != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[5])) = aq
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = aq
	y = j
	z = l
	A = n
	goto a
o:
	if g != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[6])) = ap
	o = b
	q = c
	r = d
	s = e
	t = f
	w = ap
	x = h
	y = j
	z = l
	A = n
	goto a
p:
	if f != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[7])) = ao
	o = b
	q = c
	r = d
	s = e
	t = ao
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
k:
	if e != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[8])) = an
	o = b
	q = c
	r = d
	s = an
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
j:
	if d != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[9])) = am
	o = b
	q = c
	r = am
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
i:
	if c != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[10])) = al
	o = b
	q = al
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
h:
	if b != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(T+4)), 0, 4)))
	*I(p.Add(a, k[11])) = ak
	o = ak
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
c:
	av = 0
	goto A
b:
	U = U + 8
	B = K
	C = L
	D = N
	E = O
	F = P
	G = Q
	H = R
	J = S
	goto r
t:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if J != 0 {
		goto F
	}
	*I(p.Add(a, k[12])) = af
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = af
	goto b
z:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if H != 0 {
		goto G
	}
	*I(p.Add(a, k[13])) = ae
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = ae
	S = J
	goto b
v:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if G != 0 {
		goto H
	}
	*I(p.Add(a, k[14])) = ad
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = ad
	R = H
	S = J
	goto b
y:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if F != 0 {
		goto I
	}
	*I(p.Add(a, k[15])) = ac
	K = B
	L = C
	N = D
	O = E
	P = ac
	Q = G
	R = H
	S = J
	goto b
s:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if E != 0 {
		goto J
	}
	*I(p.Add(a, k[16])) = ab
	K = B
	L = C
	N = D
	O = ab
	P = F
	Q = G
	R = H
	S = J
	goto b
x:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if D != 0 {
		goto K
	}
	*I(p.Add(a, k[17])) = aa
	K = B
	L = C
	N = aa
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
u:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if C != 0 {
		goto L
	}
	*I(p.Add(a, k[18])) = Z
	K = B
	L = Z
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(U+4)), 0, 4)))
	if B == 0 {
		*I(p.Add(a, k[19])) = Y
		K = Y
		L = C
		N = D
		O = E
		P = F
		Q = G
		R = H
		S = J
		goto b
	}
	if B == Y {
		K = B
		L = C
		N = D
		O = E
		P = F
		Q = G
		R = H
		S = J
		goto b
	}
	goto c
L:
	if C != Z {
		goto c
	}
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
K:
	if D != aa {
		goto c
	}
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
J:
	if E != ab {
		goto c
	}
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
I:
	if F != ac {
		goto c
	}
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
H:
	if G != ad {
		goto c
	}
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
G:
	if H != ae {
		goto c
	}
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
F:
	if J != af {
		goto c
	}
	K = B
	L = C
	N = D
	O = E
	P = F
	Q = G
	R = H
	S = J
	goto b
C:
	if W != 0 {
		goto M
	}
	return 0
E:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(V+4)), 0, 4)))
	ag = a2
	ah = X
	goto f
D:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(V+4)), 0, 4)))
	ag = W
	ah = a1
	goto f
M:
	ax = Fn7847(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ax
	ay = 0
	if ax == ay {
		aA = ay
		goto N
	}
	az = Fn5693(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	ai = *I(p.Add(a, u(l3)))
	if az != 0 {
		goto O
	}
	aA = ai
N:
	Fn7848(m, aA)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		aB = 0
		*I(p.Add(a, u(l3))) = aB
		return aB
	}
d:
	return 0
O:
	a6 = m.T0[W].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	if ai == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = a6
P:
	aC = *I(p.Add(a, u(l3)))
	if aC == 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = l0
Q:
	aD = *I(p.Add(a, u(l3)))
	if aD == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4))) = az
R:
	aE = *I(p.Add(a, u(l3)))
	if aE == 0 {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4))) = X
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9607248
	Fn5723(m, 9607296, 17638576)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	aF = 1
	goto e
}
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, e, n, t, w, f, g, d, o, c, h, j, q, r, x, y i
	var z, A, C, D, E, k, F, l, G i
	s = m.G0
	e = s - 16
	m.G0 = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if t != 0 {
		f = 0
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+20))
	f = w << 3
d:
	g = f
	d = 0
e:
	if g == 0 {
		goto c
	}
	if 3 < u(d) {
		goto c
	}
	g = i(u(g) >> 8)
	d = d + 1
	goto e
f:
	m.G0 = e + 16
	return l
b:
	G = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G
	goto f
g:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 521300, 538, 429740)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 202, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = k
	goto b
h:
	if 3 < u(c) {
		goto g
	}
	h = f
	j = c
i:
	if j < 1 {
		goto j
	}
	q = j + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(q+(e+12))), 0, 1))) = b(h)
	h = i(u(h) >> 8)
	j = q
	goto i
c:
	o = 1
	if u(o) < u(d) {
		goto k
	}
	c = o
l:
	goto h
k:
	c = d
	goto l
j:
	r = e + 12
	*B(p.Add(a, base.MemoryEA(m, v(u(r+c)), 0, 1))) = b(c)
	x = Fn2615(m, n, r, c+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		l = 0
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+20))
	A = Fn2618(m, n, l1, z)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		l = base.B2i32(A != 0)
		goto b
	}
a:
	return 0
}
func Fn7366(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, k, c, d, e, f, l, n, o, q, r, h, j, s i
	_ = s
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		goto b
	}
	k = Fn9558(m, g)
	a = m.M
	if k != 0 {
		return 0
	}
b:
	c = 0
c:
	if c != 32 {
		goto d
	}
	d = 0
e:
	if d != 16 {
		goto f
	}
	e = 0
g:
	if e != 16 {
		goto h
	}
	f = 0
i:
	if f == 48 {
		goto j
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+96+f)), 0, 1))))
	if l == 0 {
		f = f + 1
		goto i
	}
a:
	h = 0
k:
	j = *I(p.Add(a, u(l0)))
	if j != 0 {
		s = Fn9562(m, j)
		a = m.M
	}
	return h
d:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+28+c)), 0, 1))))
	if r == 0 {
		c = c + 1
		goto c
	}
	goto a
f:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+60+d)), 0, 1))))
	if q == 0 {
		d = d + 1
		goto e
	}
	goto a
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	h = base.B2i32(o == 0)
	goto k
h:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+76+e)), 0, 1))))
	if n == 0 {
		e = e + 1
		goto g
	}
	goto a
	goto a
}
func Fn7957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, d, k, l, n, f, o, g, r, h, s, q, e, t, w i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = j & 2147483647
	if u(c) <= u(l2) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	d = *I(p.Add(a, u(l0)))
	if l2 == 0 {
		e = d
		goto a
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+l2)), 0, 1))) = b(t)
	return l0
e:
	Fn9654(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = 2147483639
	if u(k-c) < u(l2-c+1) {
		goto e
	}
	l = c + -1
	if 1073741810 < u(l) {
		g = k
		goto f
	}
	n = l << 1
	if u(n) < u(l2) {
		goto g
	}
	f = n
h:
	if u(f) < 11 {
		goto i
	}
	o = f | 7 + 1
j:
	g = o
f:
	r = *I(p.Add(a, u(l0)))
	h = Fn9012(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, h, l1, l2)
c:
	if c == 11 {
		goto k
	}
	if j < 0 {
		goto l
	}
	q = l0
m:
	Fn9018(m, q, c)
	a = m.M
k:
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, v(u(l0))+8)) = g | -2147483648
	e = h
	goto a
g:
	f = l2
	goto h
i:
	o = 11
	goto j
b:
	return 0
l:
	q = r
	goto m
}
func Fn8001(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d i
	var e j
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 14761780
	*I(p.Add(b, v(u(a))+8)) = l0
	e = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = e
	Fn8002(m, a, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, l, d, r, n, f, g, s, t, w, x, y, z, c, A, o i
	var q, C, D, E i
	var F j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4040) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 48
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	c = g + f
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = w
	A = 19
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = s
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9704424
	q = c + 13
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	D = C&61440 | 256
	*H(p.Add(a, u(q))) = h(D)
	return o
d:
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = n
	*I(p.Add(a, u(d))) = e
	*I(p.Add(a, v(u(l0))+v(k[20]))) = d
	f = n
	g = d
	goto c
a:
	return 0
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, r, s, t, e, w, x, f, y, d, z i
	var g, A, C, D, E, F, c, G, H, h, J i
	_ = q
	j = m.G0
	k = base.AtomicLoad32_8u(m, i(0), i(17642596))
	if k&1 != 0 {
		goto b
	}
	l = Fn8947(m, 17642596)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn9052(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9255(m, 4174, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn8949(m, 17642596)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G1
	e = t + 20
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if w != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17642600, 4)))
	f = 17642600
	y = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y+376)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	g = z + x<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == f {
		goto e
	}
	*I(p.Add(a, u(g))) = f
	C = i(*B(p.Add(a, v(u(d))+38)))
	D = C | 1
	*B(p.Add(a, v(u(d))+38)) = b(D)
e:
	F = 1
	*B(p.Add(a, u(e))) = b(F)
d:
	c = Fn9055(m, 12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if c != 0 {
		goto f
	}
	return -1
g:
	return 0
a:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = l0
	H = m.G1
	h = H + 24
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = J
	goto g
}
func Fn9267(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var w, k, d, l, b, n, o, e, q, f, h, r, x, s, t, j i
	var g, y, z, A, a i
	if l0 != 14 {
		goto e
	}
	w = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w != 0 {
		goto f
	}
	k = 886955
g:
	return k
e:
	d = l0 >> 16
	l = 65535
	b = l0 & l
	if b != l {
		goto c
	}
	if 5 < d {
		goto c
	}
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l1+d<<2)), 0, 4)))
	if n != 0 {
		goto h
	}
	o = 1005282
i:
	return o
f:
	k = 1036456
	goto g
c:
	e = 9359917
	switch d + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		a = e
	case 3:
		goto l
	case 4:
		goto m
	}
a:
	return a
h:
	o = n + 8
	goto i
d:
	y = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))))
	if y == 0 {
		a = g
		goto a
	}
	z = *I(p.Add(c, base.MemoryEA(m, v(u(l1+d<<2)), 0, 4)))
	A = Fn9270(m, g, z)
	c = m.M
	a = A
	goto a
b:
	if b == 0 {
		j = f
		goto n
	}
	h = f
	r = b
o:
	x = Fn9478(m, h)
	c = m.M
	s = h + x + 1
	t = r + -1
	if t != 0 {
		h = s
		r = t
		goto o
	}
	j = s
n:
	if d == 1 {
		a = j
		goto a
	}
	g = j
	goto d
m:
	if 3 < u(b) {
		a = e
		goto a
	}
	f = 9715472
	goto b
l:
	q = 9359917
	if b == 0 {
		g = q
		goto d
	}
	a = q
	goto a
k:
	if 49 < u(b) {
		a = e
		goto a
	}
	f = 9715152
	goto b
j:
	if 1 < u(b) {
		a = e
		goto a
	}
	f = 9715136
	goto b
}
func Fn9519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, c, R, q, S, r, T, s, V, t, k, W, f, w, X, x i
	var y, Y, Z, g, z, A, C, aa, d, D, ab, E, ac, ad, ae, af i
	var e, F, G, H, h, K, ag, ah i
	var L, N, O, ai, aj, ak, l, P, n, o j
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = 1
	q = c + 12
	S = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S+376)), 0, 4)))
	if q == 0 {
		goto c
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = T
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))) = b(R)
	if l3 != 0 {
		goto d
	}
	o = -1
e:
	C = 0
	aa = m.G0
	d = aa - 32
	m.G0 = d
	if l0&3 != 0 {
		e = -28
		goto a
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))) = b(D)
	if o < 1 {
		goto f
	}
	*J(p.Add(a, v(u(d))+16)) = o
	E = 1
g:
	*B(p.Add(a, v(u(d))+8)) = b(E)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ac == l1 {
		goto h
	}
	e = -6
a:
	m.G0 = d + 32
	F = C - e
	if e&-17 != -27 {
		goto i
	}
	G = F
j:
	if e != -73 {
		goto k
	}
	H = F
l:
	h = H
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 2 < u(K) {
		goto m
	}
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 36, 1))) = b(K)
m:
	m.G0 = c + 32
	return h
d:
	s = 28
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if 999999999 < u(V) {
		h = s
		goto b
	}
	t = 16
	k = c + t
	W = m.G0
	f = W - t
	m.G0 = f
	w = Fn9115(m, l2, 1, f+8)
	a = m.M
	if w == 0 {
		goto n
	}
	X = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(X+28)), 0, 4))) = w
	y = -1
o:
	m.G0 = f + 16
	if y != 0 {
		h = s
		goto b
	}
	aj = *J(p.Add(a, u(l3)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	l = aj - ak
	*J(p.Add(a, v(u(c))+16)) = l
	Y = *I(p.Add(a, v(u(l3))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	g = Y - Z
	*I(p.Add(a, v(u(c))+24)) = g
	if -1 < g {
		A = g
		n = l
		goto p
	}
	z = g + 1000000000
	*I(p.Add(a, v(u(c))+24)) = z
	P = l + -1
	*J(p.Add(a, v(u(c))+16)) = P
	A = z
	n = P
p:
	if 0 <= n {
		goto q
	}
	h = 73
	goto b
n:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = x
	L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*J(p.Add(a, u(k))) = O
	ai = L - O*N
	*U(p.Add(a, v(u(k))+8)) = u(ai)
	y = x
	goto o
q:
	o = n*1000000000 + base.I64_extend_i32_s(A)
	goto e
r:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = 0
	*B(p.Add(a, v(u(d))+16)) = b(ab)
	E = D
	goto g
h:
	ad = Fn9157(m, l0, l1, d+8, d+31)
	a = m.M
	if ad != 0 {
		goto r
	}
	ae = i(*B(p.Add(a, v(u(d))+31)))
	if ae != 0 {
		goto s
	}
	af = *I(p.Add(a, u(l0)))
	if af == l1 {
		e = -73
		goto a
	}
s:
	e = 0
	goto a
i:
	G = C
	goto j
k:
	H = G
	goto l
}
func Fn9837(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, e, q, r, s, f, t, g, w, x, y, z, A, C, D, h i
	var E, F, G, H, J, K, L, N, O, k, P, Q, R, l, S, T i
	var U, c i
	var n, d j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	n = m.T0[r].(func(*base.Module, i) j)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = 0
	t = m.G1
	g = t + 384
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if y == 3 {
		c = f
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	if C != 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 132, 4)))
	d = m.T0[F].(func(*base.Module, i) j)(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, u(g)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8964, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 72, 4)))
	if K == 3 {
		c = f
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))))
	if O != 0 {
		goto c
	}
	k = 1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if P != k {
		goto d
	}
	Q = *I(p.Add(a, v(u(l0))+16))
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))) = b(R)
d:
	if d < 0 {
		c = k
		goto a
	}
	if v(n) < v(d) {
		c = -1
		goto a
	}
	return base.B2i32(n != d)
b:
	return 0
a:
	return c
c:
	l = -1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if S != 1 {
		c = l
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+16))
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 106, 1))) = b(U)
	c = l
	goto a
}
func Fn9840(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, h, q, r, s, e, t, j, w, x, y, z, A, C, E, k i
	var F, G, H, J, K, L, N, O, P, Q, R, S, l, n, T, U i
	var V, c i
	var f, g, W d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	f = m.T0[r].(func(*base.Module, i) d)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 0
	t = m.G1
	j = t + 384
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if y == 3 {
		c = e
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	if C != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 128, 4)))
	g = m.T0[G].(func(*base.Module, i) d)(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	J = *I(p.Add(a, u(j)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L == 3 {
		c = e
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))))
	if P != 0 {
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if Q != 1 {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+16))
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))) = b(S)
d:
	if base.F64_eq(f, g) != 0 {
		c = e
		goto a
	}
	W = *D(p.Add(a, v(u(l0))+32))
	if base.F64_lt(base.F64_abs(base.F64_sub(f, g)), W) != 0 {
		c = e
		goto a
	}
	if base.F64_lt(f, g) != 0 {
		goto e
	}
	l = 1
f:
	return l
b:
	return 0
a:
	return c
c:
	n = -1
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if T != 1 {
		c = n
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+16))
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 106, 1))) = b(V)
	c = n
	goto a
e:
	l = -1
	goto f
}
func Fn10074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, t, w, x, y, z, c, d, b, e, A, C, D, E, F i
	var G, H, K, L, N, O, P, Q, R, f, g i
	var S, T, h, U, V, k, l, n, o, q j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 692, 4)))
	S = m.T0[s].(func(*base.Module, i) j)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = S
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if y == 14 {
		goto b
	}
	h = -1
c:
	*J(p.Add(a, v(u(l0))+152)) = h
	c = *I(p.Add(a, v(u(l0))+164))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d == 0 {
		goto d
	}
	b = d
	e = c
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	m.T0[C].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 188, 4)))
	U = m.T0[F].(func(*base.Module, i) j)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	V = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = U | V
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 672, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, v(u(l0))+176)))
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 192, 4)))
	k = m.T0[Q].(func(*base.Module, i) j)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *J(p.Add(a, v(u(l0))+152))
	n = l & k
	if O&1 != 0 {
		goto f
	}
	o = n
g:
	if L == 14 {
		goto h
	}
	q = n
i:
	*J(p.Add(a, v(u(l0))+152)) = q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g != 0 {
		b = g
		e = f
		goto e
	}
d:
	return
a:
	return
b:
	h = 0 - (T ^ 1)
	goto c
f:
	o = k | l
	goto g
h:
	q = o
	goto i
}
func Fn10081(m *base.Module, l0 int32) {
	a := m.M
	var s, t, w, x, y, d, e, c, f, z, A, C, D, E, F, G i
	var H, K, L, N, O, P, Q, R, S, T, g, h i
	var U, k, V, W, l, n, o, q, r j
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 0
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 672, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = j(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if x == 14 {
		goto b
	}
	k = -1
c:
	*J(p.Add(a, v(u(l0))+152)) = k
	d = *I(p.Add(a, v(u(l0))+164))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
		goto d
	}
	c = e
	f = d
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 224, 4)))
	m.T0[A].(func(*base.Module, i))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 188, 4)))
	V = m.T0[E].(func(*base.Module, i) j)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = V | W
	G = i(*B(p.Add(a, v(u(l0))+111)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	K = G | H
	*B(p.Add(a, v(u(l0))+111)) = b(K)
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 672, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(l0))+176)))
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 192, 4)))
	l = m.T0[S].(func(*base.Module, i) j)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *J(p.Add(a, v(u(l0))+152))
	o = n & l
	if Q&1 != 0 {
		goto f
	}
	q = o
g:
	if O == 14 {
		goto h
	}
	r = o
i:
	*J(p.Add(a, v(u(l0))+152)) = r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h != 0 {
		c = h
		f = g
		goto e
	}
d:
	return
a:
	return
b:
	k = 0 - (U ^ 1)
	goto c
f:
	q = l | n
	goto g
h:
	r = q
	goto i
}
func Fn10151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, q, r, s, t, w, x, y, z, c, d, h, A, B, C, D i
	var E, F, j, G, k, e, H, J, K, l, n, f, L, N, O, P i
	var Q, R, o, b i
	g = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 2 {
		b = g
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 19 {
		b = g
		goto a
	}
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	if base.B2i32(d != c) == base.B2i32(h == c) {
		b = c
		goto a
	}
	if d == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 80, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i) i)(m, d, h, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		b = c
		goto a
	}
c:
	E = *I(p.Add(a, v(u(l0))+172))
	F = *I(p.Add(a, v(u(l1))+172))
	if E != F {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+164))
	G = *I(p.Add(a, v(u(l0))+168))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if j == k {
		goto d
	}
	e = j
e:
	H = *I(p.Add(a, v(u(l1))+168))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 156, 4)))
	n = l1 + 164
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if f == J {
		b = c
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 156, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 100, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l, N)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		n = f
		goto f
	}
	o = *I(p.Add(a, u(e)))
	if o != k {
		e = o
		goto e
	}
d:
	b = 1
a:
	return b
b:
	return 0
}
func Fn10593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, B, f, g, C, D, b, E, o, h, k, l, q, c, r i
	var n, s, F, t, w, e, G, x, y, z, H i
	var K, L j
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(A) {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	g = l1 * 56
	if u(B-f) < u(g) {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = f + g
	b = f
c:
	if b != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	C = Fn52150(m, d, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		b = C
		goto c
	}
	return 0
d:
	E = *I(p.Add(a, v(u(l0))+8))
	if E == 0 {
		goto e
	}
	o = 0
	h = b
	k = o
	l = o
f:
	q = l * 56
	c = b + q
	r = *I(p.Add(a, v(u(l0))+4))
	n = r + q
	K = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = K
	s = 16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4))) = F
	t = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(n+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = L
	w = 20
	e = w
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r+k+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 4))) = G
	x = e + 4
	if x != 56 {
		e = x
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + w
	y = 56
	z = l + 1
	H = *I(p.Add(a, v(u(l0))+8))
	if u(z) < u(H) {
		h = h + y
		k = k + y
		l = z
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = b
	goto a
}
func Fn10641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var bN, d, bO, at, au, bP, bQ, bR, O, c, av, bS, aw, ax, s, P i
	var l, f, bT, ay, bU, az, o, e, aA, y, bV, g, aB, Q, h, aC i
	var aD, R, aE, S, aF, T, bW, bX, aG, aH, aI, aJ, aK, bY, q, aL i
	var n, aM, U, aN, V, bZ, aO, aP, aQ, b0, aR, z, aS, b1, W, X i
	var b2, r, aT, Y, aU, aV, aW, aX, aY, aZ, a0, Z, t, D, b3, a1 i
	var a2, a3, b4, aa, a4, a5, a6, a7, A, b5, ab, E, ac, a8, ad, ae i
	var b6, af, a9, ba, bb, bc, bd, be, bf, C, w, bg, bh, b7, b8, bi i
	var bj, F, G, b9, bk, bl, ag, bm, bn, bo, bp, bq, br, ah, bs, ca i
	var bt, ai, bu, x, bv, bw, aj, bx, ak, by, al, cb, cc, am, an, bz i
	var bA, ao, bB, cd, bC, ap, bD, bE, ce, cf, cg, ch, ci, cj i
	var H, bF, ck, aq, bG, ar, as, bH, bI, K, bJ, bK, L, bL, bM, cl j
	var N j
	_, _, _, _ = bP, bV, b3, b4
	bN = m.G0
	d = bN - 64
	m.G0 = d
	if l2 == 0 {
		goto n
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if bO != 1 {
		goto n
	}
	at = 1
	au = 0
	bP = Fn10626(m, l0, at, 1264, at, au, au)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto e
	}
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bR)
	N = 0
f:
	m.G0 = d + 64
	return N
n:
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = O
	*I(p.Add(a, v(u(d))+24)) = d + 28
	*I(p.Add(a, v(u(d))+16)) = 9
	*B(p.Add(a, v(u(d))+20)) = b(O)
	*J(p.Add(a, v(u(d))+8)) = 1
	c = d + 8
	av = base.I32_div_s(i(1), i(9))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = 8
	ax = 9
	s = base.I32_div_s(bS+aw, ax)
	P = *I(p.Add(a, u(l1)))
	l = base.I32_div_s(P+aw, ax)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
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
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aA = f - l
	y = l + av
	bV = base.B2i32(f < y)
	if f < y {
		goto y
	}
	g = O
z:
	if -1 < g+P {
		goto A
	}
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aB
	*B(p.Add(a, v(u(c))+12)) = b(aB)
	*J(p.Add(a, u(c))) = 1
g:
	if l2 == 0 {
		goto B
	}
	G = d + 8
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 1))))
	if b9 != 0 {
		ar = 0
		goto h
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	bl = *I(p.Add(a, u(G)))
	if 1 <= bl {
		goto C
	}
	bp = bk
	bG = 0
D:
	*J(p.Add(a, u(d))) = bG
	bq = 0
	br = *I(p.Add(a, v(u(G))+4))
	if br < 1 {
		ai = bq
		goto i
	}
	ah = bp
	bs = br + 9
E:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ca == 0 {
		goto F
	}
	bu = 1
G:
	bE = bu
H:
	ce = Fn28811(m, l1, 28, bE)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto e
	}
	cg = Fn10630(m, l0, ce)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto e
	}
	if cg == 0 {
		goto I
	}
	ci = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ci)
	if l2 != 0 {
		N = -1
		goto f
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if cj != 0 {
		goto J
	}
	bM = 9223372036854775807
K:
	N = bM
	goto f
e:
	return 0
u:
	o = 10
	goto b
x:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if bU != 0 {
		goto L
	}
	az = 10
M:
	o = az
	goto b
w:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if bT != 0 {
		goto N
	}
	ay = 0
O:
	o = ay
	goto b
v:
	o = 5
	goto b
N:
	ay = 10
	goto O
L:
	az = 0
	goto M
A:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if f < y {
		goto P
	}
	h = av
Q:
	if c == l1 {
		aH = Q
		goto R
	}
	if h < s {
		goto S
	}
	aC = h
T:
	aD = 2
	R = aC<<(uint(aD)%32) + l<<(uint(aD)%32)
	if R < 1 {
		goto U
	}
	aE = R + Q
	S = R + e + -4
V:
	aF = -4
	T = aE + aF
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bW
	if u(Q) < u(T) {
		aE = T
		S = S + aF
		goto V
	}
U:
	bX = i(*B(p.Add(a, v(u(l1))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(bX)
	if f < l {
		goto W
	}
	aG = l
X:
	*I(p.Add(a, u(c))) = aG * 9
	aH = e
R:
	if h <= s {
		goto Y
	}
	if f < y {
		goto Z
	}
	aI = y
aa:
	aJ = (aI - (l + s)) << 2
	if aJ == 0 {
		F = g
		goto j
	}
	aK = 2
	base.MemoryFill(m, e+l<<(uint(aK)%32)+s<<(uint(aK)%32), i(0), aJ)
	F = g
j:
	*I(p.Add(a, v(u(c))+4)) = F
	goto g
y:
	g = aA * 9
	goto z
P:
	h = aA
	goto Q
S:
	aC = s
	goto T
W:
	aG = f
	goto X
Y:
	bY = *I(p.Add(a, v(u(l1))+4))
	if bY <= g {
		F = g
		goto j
	}
	q = h + l
	aL = q<<2 + -4
	n = e + aL
	aM = h * 9
	if g != aM {
		goto ab
	}
	U = aH + aL
	if o == 5 {
		goto ac
	}
	if o != 0 {
		goto c
	}
	aN = s - h
	if aN < 1 {
		goto c
	}
	V = U + aN<<2
ad:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if bZ != 0 {
		goto k
	}
	aO = V + -4
	if u(aO) <= u(U) {
		goto c
	}
	V = aO
	goto ad
Z:
	aI = f
	goto aa
d:
	if s <= h {
		goto l
	}
	if u(P+16) < 17 {
		goto ae
	}
	aT = q
af:
	if g != 0 {
		goto ag
	}
	Y = aT
ah:
	if f <= Y {
		goto l
	}
	aU = 2
	aV = Y << (uint(aU) % 32)
	aW = e + aV
	aX = aW + 4
	aY = f<<(uint(aU)%32) + e
	if u(aY) < u(aX) {
		goto ai
	}
	aZ = aY
aj:
	a0 = (e^-1-aV+aZ)&-4 + 4
	if a0 == 0 {
		goto l
	}
	base.MemoryFill(m, aW, i(0), a0)
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 999999999 < Z {
		goto ak
	}
	if Z != 0 {
		C = r
		w = g
		goto a
	}
	ad = r
al:
	if ad == e {
		goto am
	}
	ae = ad + -4
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if b6 != 0 {
		C = ae
		w = g
		goto a
	}
	ad = ae
	goto al
an:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = b2 + 1
	r = n
	goto d
k:
	if 1 <= q {
		goto an
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 1000000000
	r = n + 4
	goto d
ab:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u((aM+(g^-1))<<2+i(k[21]))), 0, 4)))
	z = base.I32_div_s(b0, aR)
	aS = 10
	b1 = base.I32_div_s(z, aS)
	W = z - b1*aS
	if o < W {
		goto ao
	}
	if o != 5 {
		X = z
		goto o
	}
	if W != 5 {
		X = z
		goto o
	}
ao:
	X = z + 10
o:
	*I(p.Add(a, u(n))) = (X - W) * aR
	r = n
	goto d
c:
	if h != 0-l {
		r = n
		goto d
	}
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aQ
	*B(p.Add(a, v(u(c))+12)) = b(aQ)
	*J(p.Add(a, u(c))) = 1
	goto g
ac:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if 599999999 < aP {
		goto k
	}
	if 99999999 < u(aP+-500000000) {
		goto c
	}
	goto k
ae:
	aT = 1
	goto af
ag:
	Y = q
	goto ah
ai:
	aZ = aX
	goto aj
a:
	bg = *I(p.Add(a, u(c)))
	bh = base.I32_rem_s(bg, i(9))
	if bh == 0 {
		goto p
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(bh<<2+i(k[21]))), 0, 4)))
	if b7 < b8 {
		goto p
	}
	*I(p.Add(a, u(c))) = bg + 1
p:
	bi = 0
	if bi < w {
		goto ap
	}
	bj = bi
aq:
	F = bj
	goto j
ak:
	*I(p.Add(a, u(r))) = Z + -1000000000
	t = r + -4
ar:
	if u(t) < u(e) {
		goto as
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	b3 = base.B2i32(999999998 < D)
	if 999999998 < D {
		goto at
	}
	a1 = 1
au:
	*I(p.Add(a, u(t))) = a1 + D
	if 999999998 < D {
		t = t + -4
		goto ar
	}
	C = t + 0
	w = g
	goto a
as:
	a2 = l << 2
	a3 = h + -1
	b4 = base.B2i32(q < f)
	if q < f {
		goto av
	}
	aa = a3
aw:
	a4 = 0
	if a4 < aa {
		goto ax
	}
	a5 = a4
ay:
	a6 = a5 << 2
	a7 = e + a2 + a6
	if 1 <= a6+a2 {
		goto az
	}
	E = a7
aA:
	if q < f {
		goto aB
	}
	ac = a3 * 9
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 1
	a8 = *I(p.Add(a, u(c)))
	if a8 < f*9 {
		goto aD
	}
	C = E
	w = ac
	goto a
at:
	a1 = -999999999
	goto au
av:
	aa = h
	goto aw
ax:
	a5 = aa
	goto ay
az:
	A = a7
aE:
	if u(e+f<<2) <= u(A) {
		goto aF
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(A+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = b5
aF:
	ab = A + -4
	if u(e) < u(ab) {
		A = ab
		goto aE
	}
	E = ab
	goto aA
aB:
	ac = g
	goto aC
aD:
	*I(p.Add(a, u(c))) = a8 + 1
	C = E
	w = ac
	goto a
am:
	af = 0
	*B(p.Add(a, v(u(c))+12)) = b(af)
	*I(p.Add(a, u(c))) = 1
	if af < g {
		goto aG
	}
	a9 = af
aH:
	*I(p.Add(a, v(u(c))+4)) = a9
	if h < 0 {
		goto q
	}
	ba = 2
	bb = q << (uint(ba) % 32)
	bc = l << (uint(ba) % 32)
	bd = bb - bc
	if u(e-bc+bb) < u(bd) {
		goto aI
	}
	be = bd
aJ:
	bf = be + 4
	if bf == 0 {
		goto q
	}
	base.MemoryFill(m, e, i(0), bf)
q:
	goto g
aG:
	a9 = g
	goto aH
aI:
	be = 0
	goto aJ
ap:
	bj = w
	goto aq
B:
	x = d + 8
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bw = *I(p.Add(a, u(x)))
	if bw < 1 {
		goto aK
	}
	aj = bv
	bx = bw + 9
	as = 0
aL:
	if as < -9223372036 {
		goto r
	}
	bH = as * 1000000000
	bI = j(*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))))
	if bH < bI|j(-9223372036854775807-1) {
		goto r
	}
	K = bH - bI
	ak = aj + 4
	by = bx + -9
	if 9 < by {
		aj = ak
		bx = by
		as = K
		goto aL
	}
	al = i(*B(p.Add(a, v(u(x))+12)))
	if al != 0 {
		am = ak
		an = al
		L = K
		goto s
	}
	if K == j(-9223372036854775807-1) {
		bK = 9223372036854775807
		goto t
	}
	am = ak
	an = al
	L = K
s:
	if an&1 != 0 {
		goto aM
	}
	bL = 0 - L
aN:
	*J(p.Add(a, u(d))) = bL
	bz = 0
	bA = *I(p.Add(a, v(u(x))+4))
	if bA < 1 {
		ap = bz
		goto m
	}
	ao = am
	bB = bA + 9
aO:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if cd == 0 {
		goto aP
	}
	bD = 1
aQ:
	bE = bD
	goto H
i:
	bu = ai
	goto G
h:
	*J(p.Add(a, u(d))) = ar
	ai = 2
	goto i
C:
	ag = bk
	bm = bl + 9
	H = 0
aR:
	bF = -1
	if 18446744073 < v(H) {
		ar = bF
		goto h
	}
	ck = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))))
	aq = H*1000000000 + ck
	if v(aq) < v(H) {
		ar = bF
		goto h
	}
	bn = ag + 4
	bo = bm + -9
	if 9 < bo {
		ag = bn
		bm = bo
		H = aq
		goto aR
	}
	bp = bn
	bG = aq
	goto D
F:
	bt = bs + -9
	if 9 < bt {
		ah = ah + 4
		bs = bt
		goto E
	}
	ai = bq
	goto i
m:
	bD = ap
	goto aQ
aK:
	cc = i(*B(p.Add(a, v(u(x))+12)))
	am = bv
	an = cc
	L = 0
	goto s
t:
	*J(p.Add(a, u(d))) = bK
	ap = 2
	goto m
r:
	cb = i(*B(p.Add(a, v(u(x))+12)))
	if cb != 0 {
		goto aS
	}
	bJ = 9223372036854775807
aT:
	bK = bJ
	goto t
aS:
	bJ = j(-9223372036854775807 - 1)
	goto aT
aM:
	bL = L
	goto aN
aU:
	ap = bz
	goto m
aP:
	bC = bB + -9
	if 9 < bC {
		ao = ao + 4
		bB = bC
		goto aO
	}
	goto aU
I:
	cl = *J(p.Add(a, u(d)))
	N = cl
	goto f
J:
	bM = j(-9223372036854775807 - 1)
	goto K
}
func Fn10665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, y, n, d, e, g, h, b, c, z, A, o, q, r, s, f i
	var j, t, w, x, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if l == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	n = y + 1
	d = l1
	e = l2
	g = l
	h = 0
e:
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if b == c {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 1))))
	if z&8 != 0 {
		goto d
	}
	switch b + -43 {
	case 0, 5:
		goto d
	default:
	case 2:
		k = -1
		goto b
	}
f:
	if c != 45 {
		goto g
	}
	return 1
c:
	return 0
b:
	return k
h:
	if b != 45 {
		goto f
	}
	return -1
a:
	if b == 45 {
		goto i
	}
	o = h
j:
	q = 1
	r = g + -1
	if r == 0 {
		goto c
	}
	d = d + q
	e = e + q
	g = r
	h = o
	goto e
d:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 1))))
	if A&8 != 0 {
		goto a
	}
	if c == 48 {
		goto a
	}
	if c != 43 {
		goto h
	}
	goto a
i:
	o = -2
	goto j
g:
	s = 0
	f = s
	j = g
k:
	if j == 0 {
		k = s
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))))
	if t == w {
		f = f + 1
		j = j + -1
		goto k
	}
	if u(t) < u(w) {
		goto l
	}
	x = 1
m:
	k = x ^ h
	goto b
l:
	x = -1
	goto m
}
func Fn10787(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var q, L, c, N, O, g, P, Q, R, S, T, r, U, V, W, s i
	var t, X, w, x, y, Y, k, Z, e, z, f, A, aa, l, C, n i
	var ab, ac, ad, ae, af, D i
	var d, E, F, G, o, J, K j
	q = 0
	L = m.G0
	c = L - 560
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = q
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 404, 4)))
	g = m.T0[O].(func(*base.Module, i, j, i, i, i, i) i)(m, l0, l1, l2, q, c+516, c+556)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g&-3 != 0 {
		goto c
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 392, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, l0, c+516, c+556)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = S
d:
	X = *I(p.Add(a, v(u(c))+556))
	w = t
	x = X
e:
	if x == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	y = -10
h:
	Y = m.G0
	k = Y - 16
	m.G0 = k
	if -1 < l1 {
		d = l1
		e = c
		goto b
	}
	if -1 < y {
		d = l1
		e = c
		goto b
	}
	Z = 45
	*B(p.Add(a, u(c))) = b(Z)
	d = 0 - l1
	e = c + 1
b:
	z = Fn65655(m, k+15, d)
	a = m.M
	f = e + z
	if z&1 != 0 {
		goto i
	}
	l = f
	G = d
j:
	if u(l) <= u(e) {
		goto k
	}
	C = l
	o = G
l:
	n = C + -2
	J = 100
	K = base.I64_div_u_s(o, J)
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-K*J)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(ab)
	if u(e) < u(n) {
		C = n
		o = K
		goto l
	}
k:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ac)
	m.G0 = k + 16
	*I(p.Add(a, v(u(c))+512)) = f - c
	ad = *I(p.Add(a, v(u(c))+556))
	ae = Fn10785(m, l0, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		D = 7
		goto m
	}
f:
	D = w
m:
	m.G0 = c + 560
	return D
c:
	r = *I(p.Add(a, v(u(c))+556))
	if r&40 == 0 {
		w = g
		x = r
		goto e
	}
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+384)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1434, 1))))
	if W&96 != 0 {
		goto n
	}
	s = 1
o:
	t = s
	goto d
a:
	return 0
n:
	s = g
	goto o
g:
	y = 10
	goto h
i:
	A = f + -1
	E = 10
	F = base.I64_div_u_s(d, E)
	aa = base.I32_wrap_i64(d-F*E) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aa)
	l = A
	G = F
	goto j
}
func Fn10860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, f, E, F, q, G, r, H, J, K, e, s, L, N, O, P i
	var t, Q, R, c, h, w, S, T, V, x, W, X, Y, g, y, z i
	var A, Z, aa, ab, ac, k i
	var ad, C, d, l, ae, n, af, ag, o, ah, ai, aj j
	D = m.G0
	f = D - 48
	m.G0 = f
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if E != 3 {
		e = l1
		goto c
	}
	base.MemoryCopy(m, f+8, l1, i(40))
	F = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6328, 1))) = b(G)
	r = f + 8
	H = *I(p.Add(a, v(u(q))+1764))
	J = Fn28349(m, H, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 0 {
		k = 7
		goto b
	}
	e = r
c:
	s = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	N = *I(p.Add(a, v(u(e))+16))
	O = *I(p.Add(a, v(u(e))+8))
	P = *I(p.Add(a, v(u(e))+4))
	if P != 0 {
		goto e
	}
	t = O * 24
f:
	Q = *I(p.Add(a, v(u(e))+12))
	ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))))
	C = base.I64_extend_i32_s(L|N<<6|(t+Q)<<12)<<24 + ad
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if R != 0 {
		goto g
	}
	d = C
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if 6 < u(h) {
		goto i
	}
	w = i(1) << (uint(h) % 32)
	if w&6 != 0 {
		goto j
	}
	if w&24 != 0 {
		goto k
	}
	if i(1)<<(uint(h)%32)&96 != 0 {
		goto l
	}
i:
	l = d >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(l)
	ae = j(v(l) >> 8)
	*B(p.Add(a, v(u(c))+1)) = b(ae)
	S = i(u(base.I32_wrap_i64(l))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(S)
a:
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, v(u(l1))+4))
	if Z|aa != 0 {
		goto m
	}
	ab = *I(p.Add(a, v(u(l1))+8))
	if ab == 0 {
		k = s
		goto b
	}
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = ac | 16
	k = 1
b:
	m.G0 = f + 48
	return k
d:
	return 0
e:
	t = s
	goto f
g:
	d = 0 - C
	goto h
l:
	aj = j(v(d) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(aj)
	Y = base.I32_wrap_i64(j(v(d)>>40)) ^ 128
	*B(p.Add(a, u(c))) = b(Y)
	g = base.I32_wrap_i64(d)
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 4))) = g<<(uint(y)%32) | g&z<<(uint(A)%32) | (i(u(g)>>(uint(A)%32))&z | i(u(g)>>(uint(y)%32)))
	goto a
k:
	o = d >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(o)
	ah = j(v(o) >> 8)
	*B(p.Add(a, v(u(c))+1)) = b(ah)
	ai = base.I64_rem_s(d, j(16777216))
	x = base.I32_div_s(base.I32_wrap_i64(ai), i(100))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(x)
	W = i(u(base.I32_wrap_i64(o))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(W)
	X = i(u(x) >> 8)
	*B(p.Add(a, v(u(c))+3)) = b(X)
	goto a
j:
	n = d >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(n)
	af = j(v(n) >> 8)
	*B(p.Add(a, v(u(c))+1)) = b(af)
	ag = base.I64_rem_s(d, j(16777216))
	T = base.I32_div_s(base.I32_wrap_i64(ag), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(T)
	V = i(u(base.I32_wrap_i64(n))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(V)
	goto a
}
func Fn11006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, c, e, l, n, o, q, r, f, s, t, w, x, y, z i
	var A, C, g, D, E, h, F i
	var G j
	_, _, _ = n, q, t
	d = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = Fn9478(m, e)
	a = m.M
	n = Fn28764(m, c+12, e, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9813(m, c+12, 46)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = Fn9478(m, f)
	a = m.M
	t = Fn28764(m, c+12, f, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn11009(m, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = x
	*I(p.Add(a, v(u(c))+4)) = l2
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, 3140, 0, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	E = i(*B(p.Add(a, v(u(c))+28)))
	if E != 1 {
		goto b
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	F = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, F)
	a = m.M
b:
	m.G0 = c + 32
	return
a:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if C != 1 {
		goto c
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
c:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	return
}
func Fn12058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, k, l, c, n, o, q, r, d, s, t, w, x, e i
	var y, z, A, C, D, E, F, G, b i
	var H j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch f + -7 {
	case 0, 5:
		goto c
	default:
	case 3:
		goto d
	case 4:
		goto e
	case 6:
		goto f
	}
	F = Fn13076(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
b:
	return b
f:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	H = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if C != 1 {
		goto g
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
c:
	d = 1
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 232, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, l0, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		b = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	e = 0
	*I(p.Add(a, v(u(l1))+8)) = e
	*J(p.Add(a, u(l1))) = 0
	return e
d:
	c = 1
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 232, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, l0, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = c
		goto b
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 0
e:
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 756, 4)))
	k = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
g:
	D = Fn27290(m, H, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
}
func Fn12136(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, c, l, n, o, q, d, r, s, t, w, e, x, y, z, f i
	var A, C, D, E, F, G, H, J, K, L, N, O i
	var P, g, h j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	P = m.T0[n].(func(*base.Module, i) j)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = m.G1
	d = q + 384
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8964, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	if t != 3 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	return 0
a:
	return 0
b:
	e = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if y == 1 {
		z = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(z)
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	g = m.T0[C].(func(*base.Module, i) j)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G == 3 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		return 0
	}
	J = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	if L == 1 {
		N = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(N)
		return 0
	}
	O = 0
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if v(g) < 64 {
		goto c
	}
	h = 0
d:
	return h
c:
	h = P << (uint(g) % 64)
	goto d
}
func Fn12137(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, c, l, n, o, q, d, r, s, t, w, e, x, y, z, f i
	var A, C, D, E, F, G, H, J, K, L, N, O i
	var P, g, h j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	P = m.T0[n].(func(*base.Module, i) j)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = m.G1
	d = q + 384
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8964, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	if t != 3 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	return 0
a:
	return 0
b:
	e = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if y == 1 {
		z = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(z)
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	g = m.T0[C].(func(*base.Module, i) j)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G == 3 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		return 0
	}
	J = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	if L == 1 {
		N = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(N)
		return 0
	}
	O = 0
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if v(g) < 64 {
		goto c
	}
	h = 0
d:
	return h
c:
	h = j(v(P) >> (uint(g) % 64))
	goto d
}
func Fn12198(m *base.Module, l0 int32) int64 {
	a := m.M
	var q, r, c, e, s, t, f, w, x, g, y, z, A, h, k, C i
	var D, E, F, G, l, H, J, n, K i
	var o, L, d j
	q = 0
	r = m.G0
	c = r - 112
	m.G0 = c
	e = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
	*I(p.Add(a, v(u(c))+16)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = s
	*I(p.Add(a, v(u(c))+12)) = c + 32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	g = m.T0[x].(func(*base.Module, i, i) i)(m, f, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	o = 0
	if h != 0 {
		d = o
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		d = o
		goto b
	}
	C = *I(p.Add(a, u(g)))
	D = Fn16278(m, C, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = base.I64_extend_i32_s(D)
b:
	J = i(*B(p.Add(a, v(u(c))+28)))
	if J != 1 {
		goto c
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
c:
	m.G0 = c + 112
	return d
a:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if G != 1 {
		goto d
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	H = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, H)
	a = m.M
d:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return 0
}
func Fn13025(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, w, x, y, b, z, A, C, D, E, F, G, c, H i
	var h, J, d, j, e, k, l, n, K, L, N, O, f, P, Q, R i
	var S, T, U, V, g, o, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	switch t + -2 {
	case 0, 2:
		goto b
	default:
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch n + -7 {
	case 0, 5:
		goto c
	default:
	case 3:
		goto d
	case 4:
		goto e
	}
	O = *I(p.Add(a, v(u(l0))+80))
	if n == 5 {
		goto f
	}
	f = O
g:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 84, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		g = f
		goto h
	}
	T = *I(p.Add(a, v(u(l0))+44))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 88, 4)))
	V = base.I32_div_u_s(f, U)
	g = V
h:
	o = 65
	if u(g) < u(o) {
		goto i
	}
	q = o
j:
	return q
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if y == 5 {
		goto k
	}
	b = x
l:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = b
		goto m
	}
	E = *I(p.Add(a, v(u(l0))+44))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 88, 4)))
	G = base.I32_div_u_s(b, F)
	c = G
m:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	h = 0
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	d = 1
	j = c - base.B2i32(H != h) - base.B2i32(c != h)&(J^d)
	if u(d) < u(j) {
		goto n
	}
	e = d
o:
	k = 65
	if u(e) < u(k) {
		goto p
	}
	l = k
q:
	return l
a:
	return 0
k:
	b = 22
	goto l
n:
	e = j
	goto o
p:
	l = e
	goto q
d:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	return N + 8
c:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	return L + 14
e:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	return K + 7
f:
	f = 22
	goto g
i:
	q = g
	goto j
}
func Fn13121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, o, q, r, s, d, t, w, x, y, z, A, e, C, D i
	var E, F, f, G, H, J, K, g, L, N, O, P, h, Q, R, S i
	var T, V, W, k i
	var X, l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*B(p.Add(a, v(u(l0))+105)) = b(base.B2i32(n != 0))
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 208, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+104)) = b(r)
	d = *I(p.Add(a, v(u(l0))+112))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 1))))
	w = i(u(t)>>5) & 1
	*B(p.Add(a, v(u(l0))+107)) = b(w)
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 308, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+112))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 324, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+112))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 328, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = J
	*I(p.Add(a, v(u(l0))+48)) = E
	*I(p.Add(a, v(u(l0))+44)) = z
	g = *I(p.Add(a, v(u(l0))+112))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 168, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+98)) = b(O)
	h = *I(p.Add(a, v(u(l0))+112))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 348, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = 1
	*B(p.Add(a, v(u(l0))+103)) = b(V)
	W = *I(p.Add(a, v(u(l0))+44))
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(W)), 88, 4))))
	l = base.I64_extend_i32_u(S) * X
	if base.I32_wrap_i64(j(v(l)>>32)) != 0 {
		goto b
	}
	k = base.I32_wrap_i64(l)
c:
	*I(p.Add(a, v(u(l0))+80)) = k
	return 0
a:
	return 0
b:
	k = -1
	goto c
}
func Fn13193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, f, r, g, s, h, e, j, t, k, w, l, n, x, o i
	var y, z, d, A, C i
	q = m.G0
	c = q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1 + l2
	f = l0 + 136
	r = Fn52023(m, l1, f, c+12)
	a = m.M
	g = Fn28811(m, f, 30, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g&2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = 65
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 99
	e = 4
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 4))) = 999999999
	j = e + 4
	if j != 32 {
		e = j
		goto d
	}
	*I(p.Add(a, v(u(l0))+140)) = 0
c:
	if g == 4 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 1))))
	if t != 1 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	w = *I(p.Add(a, v(u(l0))+136))
	l = 8
	n = 9
	x = base.I32_div_s(w+l, n)
	o = 2
	y = *I(p.Add(a, v(u(l0))+140))
	z = base.I32_div_s(y+l, n)
	d = k
e:
	if u(k+x<<(uint(o)%32)+z<<(uint(o)%32)) <= u(d) {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if A == 0 {
		d = d + 4
		goto e
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 7
	*I(p.Add(a, v(u(l0))+240)) = 246
	m.G0 = c + 16
	return
b:
	return
f:
	C = 0
	*B(p.Add(a, v(u(l0))+148)) = b(C)
	goto a
}
func Fn13360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, j, k, g, l, c, n, o, d, q, e, r, s, t, b i
	var w, x, y i
	h = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f != l0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
a:
	if f != 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if k == g {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if l != g {
		goto d
	}
c:
	c = *I(p.Add(a, v(u(l1))+4))
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 8 {
		goto e
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
f:
	if b == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = x + 1
d:
	*I(p.Add(a, u(l1))) = l0
b:
	return 0
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 0
	return 1
e:
	r = Fn52150(m, d, 8)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto f
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
}
func Fn13394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, c, d, g, h, r, s, k, t, w, e, x, y, z, A i
	var l, n, B, C, o, D, E, f i
	var F j
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if l2&1 == 0 {
		goto d
	}
	g = 1
	h = l0 + c>>(uint(g)%32)
	if c&g == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 4)))
	k = s
f:
	t = m.T0[k].(func(*base.Module, i, i) i)(m, h, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if e == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 300, 4)))
	F = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = F
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, e, b, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
g:
	if l2&2 != 0 {
		goto h
	}
	f = 0
c:
	m.G0 = b + 16
	return f
b:
	f = 1
	goto c
e:
	k = d
	goto f
a:
	return 0
h:
	l = 1
	n = l0 + c>>(uint(l)%32)
	if c&l == 0 {
		o = d
		goto i
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+d)), 0, 4)))
	o = C
i:
	D = m.T0[o].(func(*base.Module, i, i) i)(m, n, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto c
}
func Fn13444(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, y, z, A, f, C, D, E, F, G, H, J, l, n, K i
	var o, d, q, g, r, e, h, L, N, O, P, s, Q, R, S, j i
	var t, w, T, U, x i
	_ = O
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		goto b
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(k)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 552, 4)))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+120))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 15 {
		l = k
		goto c
	}
	H = *I(p.Add(a, v(u(l0))+120))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 160, 1))))
	l = J
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if n == 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+144))
	o = 0
	d = o
	q = n
	g = K
	r = o
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 4)))
	if l&1 != 0 {
		goto e
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 1))) = b(h)
	j = q
	t = g
	w = h
f:
	T = i(*B(p.Add(a, v(u(l0))+106)))
	U = T | w
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	x = r + 1
	if u(x) < u(j) {
		d = d + 4
		q = j
		g = t
		r = x
		goto d
	}
b:
	return base.B2i32(c != 0)
a:
	return 0
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 672, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+144))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))))
	S = *I(p.Add(a, v(u(l0))+148))
	j = S
	t = s
	w = R
	goto f
}
func Fn13645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, c, d, g, h, r, s, k, t, w, e, x, y, z, A i
	var l, n, B, C, o, D, E, f i
	var F j
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if l2&1 == 0 {
		goto d
	}
	g = 1
	h = l0 + c>>(uint(g)%32)
	if c&g == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 4)))
	k = s
f:
	t = m.T0[k].(func(*base.Module, i, i) i)(m, h, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if e == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 300, 4)))
	F = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = F
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, e, b, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
g:
	if l2&2 != 0 {
		goto h
	}
	f = 0
c:
	m.G0 = b + 16
	return f
b:
	f = 1
	goto c
e:
	k = d
	goto f
a:
	return 0
h:
	l = 1
	n = l0 + c>>(uint(l)%32)
	if c&l == 0 {
		o = d
		goto i
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+d)), 0, 4)))
	o = C
i:
	D = m.T0[o].(func(*base.Module, i, i) i)(m, n, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto c
}
func Fn13653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, f, c, d, g, h, s, t, k, w, x, l, y, z, A i
	var B, n, o, C, D, q, E, F, e i
	var G j
	r = m.G0
	b = r - 16
	m.G0 = b
	f = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, u(l1)))
	if l2&f == 0 {
		goto c
	}
	g = 1
	h = l0 + c>>(uint(g)%32)
	if c&g == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 4)))
	k = t
e:
	w = m.T0[k].(func(*base.Module, i, i) i)(m, h, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	e = 1
b:
	m.G0 = b + 16
	return e
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 300, 4)))
	G = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = G
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l, b, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		e = f
		goto b
	}
	if l2&2 != 0 {
		goto f
	}
	e = 0
	goto b
d:
	k = d
	goto e
a:
	return 0
f:
	n = 1
	o = l0 + c>>(uint(n)%32)
	if c&n == 0 {
		q = d
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+d)), 0, 4)))
	q = D
g:
	E = m.T0[q].(func(*base.Module, i, i) i)(m, o, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto b
}
func Fn13892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, d, l, n, o, q, r, e, s, t, w, x, f i
	var y, z, A, C, D, E, F i
	var G j
	_ = n
	g = l3
	h = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = 9951200
	*I(p.Add(a, v(u(c))+20)) = 7822
	d = Fn9012(m, 12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(d))+4)) = l2
	*I(p.Add(a, u(d))) = c + 31
	*I(p.Add(a, v(u(c))+12)) = d
	n = Fn26530(m, l0, l1, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+24))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if f == 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(c))+12))
	m.T0[f].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
c:
	C = i(*B(p.Add(a, v(u(c))+31)))
	if C != 1 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 224, 4)))
	m.T0[E].(func(*base.Module, i))(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	return
a:
	return
b:
	q = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto f
	}
	s = *I(p.Add(a, v(u(c))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
}
func Fn13915(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var n, d, o, f, q, r, s, c, t, w, x, y i
	var e, g, l, k j
	n = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 136
	c = f
b:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = e
	t = 44
	*H(p.Add(a, u(c))) = h(t)
	g = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = g
	*J(p.Add(a, v(u(c))+80)) = e
	*J(p.Add(a, v(u(c))+72)) = g
	*J(p.Add(a, v(u(c))+64)) = g
	l = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+48)) = 0
	*J(p.Add(a, v(u(c))+40)) = e
	k = 1
	*J(p.Add(a, v(u(c))+32)) = k
	*J(p.Add(a, v(u(c))+24)) = k
	*J(p.Add(a, v(u(c))+16)) = l
	*J(p.Add(a, v(u(c))+4)) = e
	w = 255
	*B(p.Add(a, v(u(c))+3)) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = k
	*J(p.Add(a, v(u(c))+112)) = l3
	*J(p.Add(a, v(u(c))+104)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	x = i(*B(p.Add(a, v(u(c))+2)))
	y = x & 252
	*B(p.Add(a, v(u(c))+2)) = b(y)
	return c
a:
	q = Fn52150(m, d, 136)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13916(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var n, d, o, f, q, r, s, c, t, w, x, y i
	var e, g, l, k j
	n = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 136
	c = f
b:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = e
	t = 45
	*H(p.Add(a, u(c))) = h(t)
	g = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = g
	*J(p.Add(a, v(u(c))+80)) = e
	*J(p.Add(a, v(u(c))+72)) = g
	*J(p.Add(a, v(u(c))+64)) = g
	l = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = l
	*I(p.Add(a, v(u(c))+48)) = 0
	*J(p.Add(a, v(u(c))+40)) = e
	k = 1
	*J(p.Add(a, v(u(c))+32)) = k
	*J(p.Add(a, v(u(c))+24)) = k
	*J(p.Add(a, v(u(c))+16)) = l
	*J(p.Add(a, v(u(c))+4)) = e
	w = 255
	*B(p.Add(a, v(u(c))+3)) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = k
	*J(p.Add(a, v(u(c))+112)) = l3
	*J(p.Add(a, v(u(c))+104)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	x = i(*B(p.Add(a, v(u(c))+2)))
	y = x & 252
	*B(p.Add(a, v(u(c))+2)) = b(y)
	return c
a:
	q = Fn52150(m, d, 136)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, c, j, k, e, t, l, w, f, x, y, z, g, n, A, h i
	var C, o, q, d, D, E, F, G, r, b i
	s = m.G0
	c = s - 16
	m.G0 = c
	if l1 == 0 {
		b = l3
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if j == k {
		b = l3
		goto a
	}
	e = j
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 1))))
	if t == 0 {
		goto e
	}
	l = e + 40
	if l == k {
		b = l3
		goto a
	}
	e = l
	goto d
a:
	m.G0 = c + 16
	return b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if u(w-f) < 16 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+4)) = f + 16
	g = f
g:
	if g == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	h = Fn13923(m, g, l0, n, n+A<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	if o == q {
		b = h
		goto a
	}
	d = o
h:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 1))))
	if D != 0 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = E
	F = Fn13924(m, h, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
i:
	r = d + 40
	if r != q {
		d = r
		goto h
	}
	b = h
	goto a
f:
	x = Fn52150(m, l0, 16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = x
		goto g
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
	b = 0
	goto a
}
func Fn14614(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, d, K, L, b, N, c, s, O, P, Q, R, t, w, l, S i
	var n, x, g, T, y, h, e, z, A, k, B, C, D, U, o, E i
	var V, q, F, W, X, Y, Z, r, G, aa, ab, ac, ad i
	var f j
	_, _ = Y, ac
	H = m.G0
	d = H - 16
	m.G0 = d
	Fn14615(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = l0 + 20
	N = m.G0
	c = N - 16
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	O = *I(p.Add(a, v(u(b))+28))
	P = *I(p.Add(a, v(u(b))+20))
	Q = *I(p.Add(a, v(u(b))+40))
	R = *I(p.Add(a, v(u(b))+44))
	t = O - P + Q + R
	if u(t) < u(s) {
		goto c
	}
	w = t
d:
	*I(p.Add(a, v(u(b))+48)) = w
	Fn16432(m, l0+40)
	a = m.M
	l = 0
	*I(p.Add(a, v(u(b))+28)) = l
	f = 0
	*J(p.Add(a, v(u(b))+20)) = f
	Fn16433(m, l0+28)
	a = m.M
	*I(p.Add(a, v(u(b))+16)) = l
	*J(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l
	*J(p.Add(a, u(c))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c
	Fn14616(m, c+12)
	a = m.M
	*J(p.Add(a, u(b))) = f
	*J(p.Add(a, v(u(b))+40)) = f
	m.G0 = c + 16
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn9058(m, S)
	a = m.M
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = n
	*J(p.Add(a, v(u(l0))+72)) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, v(u(l0))+104)) = n
	if x == n {
		goto e
	}
	Fn9058(m, x)
	a = m.M
e:
	g = *I(p.Add(a, v(u(l0))+40))
	if g == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+44)) = g
	T = *I(p.Add(a, v(u(l0))+48))
	Fn9018(m, g, T-g)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 28
	y = d + 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if e == z {
		o = e
		E = h
		goto h
	}
	A = z
i:
	k = A + -4
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = 0
	*I(p.Add(a, u(k))) = C
	if B == C {
		goto j
	}
	Fn9058(m, B)
	a = m.M
j:
	if k != e {
		A = k
		goto i
	}
	D = *I(p.Add(a, u(y)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	o = U
	E = D
h:
	*I(p.Add(a, v(u(h))+4)) = e
	V = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, o, V-o)
	a = m.M
g:
	q = *I(p.Add(a, v(u(l0))+16))
	F = 0
	*I(p.Add(a, v(u(l0))+16)) = F
	if q == F {
		goto k
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	r = *I(p.Add(a, v(u(l0))+12))
	G = 0
	*I(p.Add(a, v(u(l0))+12)) = G
	if r == G {
		goto l
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	m.G0 = d + 16
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	w = s
	goto d
}
func Fn15251(m *base.Module, l0 int32) {
	a := m.M
	var F, b, G, H, K, c, L, f, N, r, O, s, P, g, Q, t i
	var R, w, T, U, x, h, d, y, l, V, z, W, n, A, X, Y i
	var B, k, e, C, o, Z, D, aa, q, E, ab i
	var ac, ad, ae j
	_, _, _ = N, Q, T
	F = m.G0
	b = F - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	Fn15062(m, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+36))
	K = *I(p.Add(a, v(u(b))+32))
	c = K
b:
	if c == H {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	N = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	r = f
e:
	*I(p.Add(a, v(u(b))+28)) = r
	O = *I(p.Add(a, u(c)))
	if f < 0 {
		goto f
	}
	s = c
g:
	*I(p.Add(a, v(u(b))+24)) = s
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	Q = base.B2i32(g < 0)
	if g < 0 {
		goto h
	}
	t = g
i:
	*I(p.Add(a, v(u(b))+20)) = t
	R = *I(p.Add(a, v(u(c))+12))
	if g < 0 {
		goto j
	}
	w = c + 12
k:
	*I(p.Add(a, v(u(b))+16)) = w
	ac = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = ac
	ad = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = ad
	T = Fn15646(m, l0, b+8, b, 0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = c + 36
		goto b
	}
a:
	Y = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = b + 32
	B = b + 44
	k = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if e == 0 {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if e == C {
		q = e
		E = k
		goto m
	}
	o = C + -36
n:
	Z = Fn15513(m, o)
	a = m.M
	if e != Z {
		o = o + -36
		goto n
	}
	D = *I(p.Add(a, u(B)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	q = aa
	E = D
m:
	*I(p.Add(a, v(u(k))+4)) = e
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, q, ab-q)
	a = m.M
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = b + 32
	x = b + 44
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if d == 0 {
		goto o
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if d == y {
		n = d
		A = h
		goto p
	}
	l = y + -36
q:
	V = Fn15513(m, l)
	a = m.M
	if d != V {
		l = l + -36
		goto q
	}
	z = *I(p.Add(a, u(x)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	n = W
	A = z
p:
	*I(p.Add(a, v(u(h))+4)) = d
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn9018(m, n, X-n)
	a = m.M
o:
	m.G0 = b + 48
	return
d:
	r = L
	goto e
f:
	s = O
	goto g
h:
	t = P
	goto i
j:
	w = R
	goto k
}
func Fn15267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, r, E, F, G, H, K, L, N, O, g, c, P, Q, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, s, h, e, t, l, an, w, ao, n, x, ap, aq i
	var y, k, f, z, o, ar, A, as, q, C, at i
	var au, av j
	D = m.G0
	d = D - 64
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = 0
	*J(p.Add(a, v(u(d))+48)) = 0
	r = Fn15257(m, d+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(d))+52))
	O = *I(p.Add(a, v(u(d))+48))
	g = O
c:
	if g == N {
		goto b
	}
	c = Fn15509(m, d+12, L, K, H, G)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn15110(m, g, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ad {
		goto e
	}
	ae = *I(p.Add(a, v(u(c))+24))
	af = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ae, af&2147483647)
	a = m.M
e:
	ag = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ag {
		goto f
	}
	ah = *I(p.Add(a, v(u(c))+12))
	ai = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
f:
	aj = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aj {
		goto g
	}
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
g:
	if Q == 0 {
		g = g + 36
		goto c
	}
	am = 1
	*B(p.Add(a, u(l2))) = b(am)
b:
	*I(p.Add(a, v(u(d))+12)) = d + 48
	s = d + 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if e == t {
		n = e
		x = h
		goto i
	}
	l = t + -36
j:
	an = Fn15513(m, l)
	a = m.M
	if e != an {
		l = l + -36
		goto j
	}
	w = *I(p.Add(a, u(s)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	n = ao
	x = w
i:
	*I(p.Add(a, v(u(h))+4)) = e
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9018(m, n, ap-n)
	a = m.M
h:
	m.G0 = d + 64
	return r
a:
	aq = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = d + 48
	y = d + 60
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if f == z {
		q = f
		C = k
		goto l
	}
	o = z + -36
m:
	ar = Fn15513(m, o)
	a = m.M
	if f != ar {
		o = o + -36
		goto m
	}
	A = *I(p.Add(a, u(y)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	q = as
	C = A
l:
	*I(p.Add(a, v(u(k))+4)) = f
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn9018(m, q, at-q)
	a = m.M
k:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	return 0
d:
	T = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < U {
		goto n
	}
	V = *I(p.Add(a, v(u(c))+24))
	W = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, V, W&2147483647)
	a = m.M
n:
	X = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < X {
		goto o
	}
	Y = *I(p.Add(a, v(u(c))+12))
	Z = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
o:
	aa = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aa {
		goto p
	}
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
}
func Fn16180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, H, d, J, w, K, L, q, N, x, O, y, P, Q, R, S i
	var T, U, V, W, r, X, Y, Z, f, aa, z, g, c, ab, A, ac i
	var h, s, t, C, D, ad, ae, af, ag, e, E, ah, F, ai, G, aj i
	var j, l, n i
	_ = ae
	o = 0
	H = m.G0
	d = H - 528
	m.G0 = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch J {
	case 0:
		goto g
	case 1:
		goto h
	default:
		j = 1
		l = o
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	n = j
c:
	m.G0 = d + 528
	return n
d:
	c = d + 16
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ab)
	A = g + -120
	if 89 < u(A) {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A<<2)), 11141184, 4)))
	h = c
	s = ac
	t = 511
j:
	if t == 0 {
		goto k
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(C)
	D = 1
	if C != 0 {
		h = h + D
		s = s + D
		t = t + -1
		goto j
	}
e:
	af = i(*B(p.Add(a, u(c))))
	if af == 0 {
		goto l
	}
	ag = Fn9471(m, c, 276951)
	a = m.M
	if ag != 0 {
		goto f
	}
l:
	e = 0
m:
	E = c + e
	if 511 == e {
		goto n
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[22]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ah)
	F = e + 1
	if F != 14 {
		e = F
		goto m
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	*I(p.Add(a, u(d))) = g
	G = 0
	Fn52178(m, 3501, G, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = G
	l = -1
	goto b
h:
	U = *I(p.Add(a, v(u(l0))+8))
	V = Fn27429(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		n = 1
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	Z = *I(p.Add(a, v(u(r))+56))
	f = Fn14821(m, X, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	z = 1
	if f == 0 {
		j = z
		l = o
		goto b
	}
	if f == 169 {
		j = z
		l = o
		goto b
	}
	g = f
	goto d
g:
	w = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	q = Fn14820(m, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	x = 1
	if q == 0 {
		n = x
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, y, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		n = x
		goto c
	}
	T = *I(p.Add(a, u(l1)))
	g = T
	goto d
a:
	return 0
i:
	ae = Fn9475(m, g, c, 512)
	a = m.M
	goto e
k:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ad)
	goto e
n:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(ai)
	goto f
}
func Fn16780(m *base.Module, l0 int32) float64 {
	a := m.M
	var k, c, l, e, n, o, q, r, s, t, w, x, y, z, A, C i
	var D, E, F, f, G, h, H, K i
	var L j
	var N, g d
	k = m.G0
	c = k - 16
	m.G0 = c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if l != 1 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 369, 1))))
	if n != 0 {
		goto f
	}
	o = i(*B(p.Add(a, v(u(e))+272)))
	if o != 1 {
		goto c
	}
	q = i(*B(p.Add(a, v(u(e))+57)))
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 776, 4)))
	m.T0[s].(func(*base.Module, i))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 780, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
d:
	g = d(0)
e:
	m.G0 = c + 16
	return g
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h + H
	N = Fn65650(m, h, c+8, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = N
	goto e
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if D != 2 {
		goto h
	}
	L = *J(p.Add(a, v(u(l0))+224))
	g = base.F64_convert_i64_u(L)
	goto e
f:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	goto b
a:
	return d(0)
h:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 144, 4)))
	f = m.T0[F].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	goto d
	goto d
}
func Fn16899(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, l j
	var c, n, o, d, q, r, s, t, f, w, x, y, z, A, C, g i
	var D, E, F, G, H, h i
	_ = y
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	*J(p.Add(a, v(u(l0))+224)) = e + 1
	c = *I(p.Add(a, v(u(l0))+164))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 370, 1))))
	if n != 0 {
		g = 1
		goto d
	}
	o = i(*B(p.Add(a, v(u(c))+57)))
	if o != 1 {
		goto e
	}
	d = i(*B(p.Add(a, v(u(l0))+211)))
	k = *J(p.Add(a, v(u(c))+296))
	if k != 1 {
		goto f
	}
	if d&1 != 0 {
		goto a
	}
f:
	q = i(*B(p.Add(a, v(u(c))+368)))
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(c))+24))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	if s != 0 {
		goto b
	}
	if d&1 != 0 {
		goto b
	}
a:
	f = *I(p.Add(a, v(u(l0))+220))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+220))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	g = C
d:
	*B(p.Add(a, v(u(l0))+106)) = b(g)
c:
	D = i(*B(p.Add(a, v(u(l0))+106)))
	if D != 0 {
		h = 1
		goto i
	}
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	h = base.B2i32(H == 3)
i:
	return h
e:
	t = i(*B(p.Add(a, v(u(l0))+211)))
	if t != 1 {
		goto a
	}
	if e != 0 {
		goto c
	}
	goto a
b:
	l = *J(p.Add(a, v(u(c))+288))
	if l == 0 {
		goto a
	}
	goto c
g:
	if d&1 == 0 {
		goto a
	}
	goto b
h:
	return 0
}
func Fn17255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, q, g, r, s, t j
	var e, w, x, h, f, k, y, b, z, A, C, D, E, F, G, H i
	var l, K, L, N, O, c, n i
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if o == -1 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	if w != 0 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 596, 1))))
	if x&1 == 0 {
		goto a
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	if h == 0 {
		goto e
	}
	f = h
	d = 0
	k = 0
f:
	q = *J(p.Add(a, v(u(l0))+16))
	g = j(1) << (uint(d) % 64)
	if q&g != 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 416, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, b, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 2 {
		goto h
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 188, 4)))
	r = m.T0[G].(func(*base.Module, i) j)(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if r&(s^-1) == 0 {
		goto i
	}
h:
	l = 1
	if l1 == 0 {
		c = l
		goto c
	}
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, b, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		c = l
		goto c
	}
i:
	t = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = t | g
g:
	c = k
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != 0 {
		f = n
		d = d + 1
		k = c
		goto f
	}
	if c&1 != 0 {
		goto a
	}
e:
	*J(p.Add(a, v(u(l0))+16)) = -1
a:
	return
b:
	return
}
func Fn17615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, q, r, b, s, e, t, f, w, x, y, z, A, c, B i
	var g, C, h, D, E, F, G, H, d, K, k, L, l, N, O, P i
	var Q, R, T, U, V i
	var W j
	_, _, _, _, _, _, _, _, _, _ = o, s, w, y, B, D, F, K, N, P
	n = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	o = Fn7953(m, l0, 1496215, 28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
	s = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	e = l1 + 24
c:
	t = *I(p.Add(a, v(u(l1))+28))
	if b < 0 {
		goto d
	}
	f = b
e:
	w = Fn7953(m, l0, e, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn7953(m, l0, 1494943, 22)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+12))
	c = i(*S(p.Add(a, v(u(l1))+23)))
	B = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	g = l1 + 12
g:
	C = *I(p.Add(a, v(u(l1))+16))
	if c < 0 {
		goto h
	}
	h = c
i:
	D = Fn7953(m, l0, g, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn7953(m, l0, 1496244, 27)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l1)))
	d = i(*S(p.Add(a, v(u(l1))+11)))
	K = base.B2i32(d < 0)
	if d < 0 {
		goto j
	}
	k = l1
k:
	L = *I(p.Add(a, v(u(l1))+4))
	if d < 0 {
		goto l
	}
	l = d
m:
	N = Fn7953(m, l0, k, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn7953(m, l0, 1498852, 1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return
	}
a:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < T {
		goto n
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return
b:
	e = r
	goto c
d:
	f = t
	goto e
f:
	g = A
	goto g
h:
	h = C
	goto i
j:
	k = H
	goto k
l:
	l = L
	goto m
}
func Fn17777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, h, d, n, f, o, c, q, r, k, g, s, t, w, e, x i
	var y, z, A i
	var C, D j
	l = l6
	h = m.G0
	d = Fn9012(m, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = o
	*I(p.Add(a, u(d))) = 10037816
	*I(p.Add(a, v(u(f))+4)) = 0
	c = Fn9012(m, 36)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		e = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(l)
	*I(p.Add(a, v(u(c))+28)) = l5
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, u(c))) = 10039120
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = r
	k = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+20)) = k
	*I(p.Add(a, v(u(l3))+4)) = 0
	g = Fn9012(m, 8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	*I(p.Add(a, v(u(f))+4)) = g
	*I(p.Add(a, u(g))) = 10039244
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+20)) = k + 1
	*I(p.Add(a, v(u(l3))+4)) = c
	return
a:
	return
b:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	if e == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
c:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn17885(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		e = d
		goto b
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	e = 0
	goto b
}
func Fn18148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, A, d, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T, U, V, W, o, c, X, q, r, Y, Z, h, aa, ab, s i
	var ac, ad, ae, t, af, ag, ah, ai, j, l, g, w, n, aj, x, ak i
	var y, z, al, e i
	f = 0
	A = m.G0
	d = A - 48
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(f)
	switch l1 {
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
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	default:
		o = f
	}
x:
	c = o
a:
	if c != 0 {
		goto y
	}
	q = 0
z:
	if q == 0 {
		goto A
	}
	if u(l2) < 3 {
		goto B
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 144, 4)))
	h = m.T0[Z].(func(*base.Module, i, i) i)(m, r, l0+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if h == 0 {
		goto C
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 15 < u(ab) {
		goto D
	}
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = 16
	*I(p.Add(a, v(u(d))+16)) = l4
	s = 0
	Fn52178(m, 1882, s, d+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = 1
	*B(p.Add(a, u(l6))) = b(ad)
	e = s
c:
	m.G0 = d + 48
	return e
A:
	if l2 != 3 {
		e = f
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 1756, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 52, 4)))
	j = 1618
	l = 0
	g = -40
E:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[23]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[24]))), 0, 4)))
	if j < n {
		goto d
	}
	if w+n <= j {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	x = 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+(j-n)<<(uint(x)%32)+l<<(uint(x)%32))), 0, 4)))
	z = ak
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 765742
	Fn25222(m, l5, 1, 1618, z, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = f
	goto c
w:
	W = Fn2658(m)
	a = m.M
	o = W
	goto x
t:
	V = Fn2659(m)
	a = m.M
	c = V
	goto a
q:
	U = Fn2661(m)
	a = m.M
	c = U
	goto a
n:
	T = Fn2660(m)
	a = m.M
	c = T
	goto a
k:
	S = Fn2656(m)
	a = m.M
	c = S
	goto a
h:
	R = Fn2657(m)
	a = m.M
	c = R
	goto a
v:
	Q = Fn2651(m)
	a = m.M
	c = Q
	goto a
s:
	P = Fn2652(m)
	a = m.M
	c = P
	goto a
p:
	O = Fn2654(m)
	a = m.M
	c = O
	goto a
m:
	N = Fn2653(m)
	a = m.M
	c = N
	goto a
j:
	L = Fn2649(m)
	a = m.M
	c = L
	goto a
g:
	K = Fn2650(m)
	a = m.M
	c = K
	goto a
u:
	H = Fn2644(m)
	a = m.M
	c = H
	goto a
r:
	G = Fn2645(m)
	a = m.M
	c = G
	goto a
o:
	F = Fn2647(m)
	a = m.M
	c = F
	goto a
l:
	E = Fn2646(m)
	a = m.M
	c = E
	goto a
i:
	D = Fn2642(m)
	a = m.M
	c = D
	goto a
f:
	C = Fn2643(m)
	a = m.M
	c = C
	goto a
y:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = X
	goto z
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = l4
	t = 0
	Fn52178(m, 1582, t, d+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = 1
	*B(p.Add(a, u(l6))) = b(ag)
	e = t
	goto c
D:
	ae = *I(p.Add(a, u(h)))
	e = ae
	goto c
b:
	return 0
e:
	z = 433701
	goto F
d:
	y = g + 4
	if y != 0 {
		l = w + l
		g = y
		goto E
	}
	goto e
	goto e
}
func Fn18952(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, q, f, g, h, r, c, s, B, C, E, F, G, H, k, K i
	var L, l, n, N, O, t, w, b, x, P, Q, R, S, T, U, V i
	var W, X i
	var y, z, Y, A, o d
	var Z j
	_ = L
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if q != 0 {
		goto c
	}
	t = e
	w = 0
	b = e
d:
	y = d(0)
	if b == t+w*56 {
		o = y
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i, i) i)(m, x, P, Q, R, S)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V < 0 {
		o = y
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	X = *I(p.Add(a, v(u(l0))+76))
	if b == X {
		A = z
		goto e
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	A = base.F64_sub(z, Y)
e:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	o = base.F64_div(A, base.F64_convert_i64_u(Z))
a:
	return o
c:
	f = q
	g = e
f:
	h = i(u(f) >> 1)
	r = 56
	c = g + h*r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	B = *I(p.Add(a, v(u(c))+20))
	C = *I(p.Add(a, v(u(c))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	k = m.T0[H].(func(*base.Module, i, i, i, i, i) i)(m, s, B, C, E, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	l = g
h:
	if k < 0 {
		goto i
	}
	n = h
j:
	if n != 0 {
		f = n
		g = l
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+76))
	t = O
	w = N
	b = l
	goto d
b:
	return d(0)
g:
	l = c + r
	goto h
i:
	n = f + (h ^ -1)
	goto j
}
func Fn19046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, l, n, o, d, q, r, s, t, w, x i
	var e i
	var y, z, A, B j
	f = m.G0
	b = f - 128
	m.G0 = b
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10836984
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = 0
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = z
	c = b + 92
	base.MemoryCopy(m, c, l0+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(a, v(u(l2))+8))
	k = Fn28951(m, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28843(m, l2, (g-h)>>2, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = 1
		goto b
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = A
	*I(p.Add(a, u(b))) = 10836984
	*I(p.Add(a, v(u(b))+4)) = 0
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = B
	d = b + 28
	base.MemoryCopy(m, d, l1+20, i(36))
	*I(p.Add(a, v(u(b))+24)) = d
	q = *I(p.Add(a, v(u(l2))+12))
	r = *I(p.Add(a, v(u(l2))+8))
	s = Fn28951(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28843(m, l2, (q-r)>>2, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
b:
	m.G0 = b + 128
	return e
a:
	return 0
}
func Fn19070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, l, d, n, o, e, q, r, s, t, w, x, y, z, A i
	var f, C, D, E, F, G, H, K, c i
	var L, g, N j
	h = m.G0
	b = h - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	d = 1
	n = Fn16390(m, l1, 20000, b+15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	s = Fn27393(m, e, l1, r, 0, 268435456, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
c:
	Fn19064(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+120))
	y = Fn27419(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if u(y) <= u(A) {
		goto d
	}
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	Fn52178(m, 1241, 0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 660, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = d
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+120))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 56, 1))))
	if K&2 == 0 {
		goto e
	}
	L = *J(p.Add(a, v(u(l0))+144))
	g = j(-9223372036854775807 - 1)
	*J(p.Add(a, v(u(l0))+144)) = L | g
	N = *J(p.Add(a, v(u(l0))+136))
	*J(p.Add(a, v(u(l0))+136)) = N | g
e:
	*I(p.Add(a, v(u(l1))+v(k[25]))) = l
	c = 0
	goto b
}
func Fn19672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, E, F, o, G, K, c, L, q, N, O, g, r, k i
	var f, s, t, w, P, x, Q, R, S, T, y, l, U, V, W, z i
	var X, n i
	var e, Y, Z, A j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	F = *I(p.Add(a, v(u(l3))+24))
	if E-F == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 124, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto b
	}
	q = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	N = *I(p.Add(a, v(u(l3))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = N + O<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	f = 1
	s = k + f
	t = 6
	w = 67108860
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(s)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+s&x<<(uint(g)%32))), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(t)%32))&w)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&x<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Y
	T = 12
	Z = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	U = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(U)
	V = 256
	*H(p.Add(a, v(u(c))+96)) = h(V)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	W = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if W&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = S
	*I(p.Add(a, v(u(c))+112)) = Q
	*I(p.Add(a, u(c))) = 9920536
	X = 1
	*B(p.Add(a, v(u(c))+105)) = b(X)
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn20281(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, b, l, g, n, o, q, r, s, e, t, w, x, y, f, z i
	var A, B, C, D, c, E, h i
	var F j
	var G d
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if q != 22 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 732, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, e, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	D = *I(p.Add(a, v(u(b))+8))
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = c
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, c, E-c)
	a = m.M
d:
	h = base.B2i32(D-c == 12)
e:
	m.G0 = b + 16
	return base.I64_extend_i32_u(h)
a:
	return 0
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 128, 4)))
	G = m.T0[B].(func(*base.Module, i) d)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = base.F64_ne(G, d(0))
	goto e
c:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, f, z-f)
	a = m.M
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn20711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, o, h, j, q, r, e, s, t, w, x, y, z, A, C i
	var D, E, k, F, d, G, H, f, J, K, l, L, c i
	n = m.G0
	g = n - 208
	m.G0 = g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if o != 0 {
		c = 0
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+44))
	j = h & 16
	if j == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+24)) = r
	*I(p.Add(a, v(u(l0))+48)) = q
	*I(p.Add(a, v(u(l0))+44)) = h&-25 | 8
c:
	e = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = Fn16390(m, s, 20000, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		c = e
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+24))
	y = Fn10178(m, x, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		c = e
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+48))
	C = Fn10178(m, A, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		c = e
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+24))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	*I(p.Add(a, v(u(l0))+52)) = k
	F = *I(p.Add(a, v(u(l0))+48))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = d
	if k == 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
d:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn24163(m, G, l0+28, 1149, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = e
a:
	m.G0 = g + 208
	return c
b:
	return 0
e:
	f = 0
	J = i(*B(p.Add(a, v(u(l0))+44)))
	if J&8 == f {
		c = f
		goto a
	}
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 1))) = b(K)
	if j == 0 {
		c = f
		goto a
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 473, 1))) = b(l)
	L = *I(p.Add(a, v(u(d))+168))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 594, 1))) = b(l)
	c = f
	goto a
}
func Fn21346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, A, C, o, c, D, f, g, h, E, q, F, G, H i
	var J, j, l, d, r, n, K, s, L, t, w, N, x, e i
	_ = D
	y = m.G0
	b = y - 48
	m.G0 = b
	z = Fn22698(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 1))))
	if C != 1 {
		goto e
	}
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = base.B2i32(c == 2)
	if c == 2 {
		goto f
	}
	f = o
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 2 {
		goto h
	}
	h = -20
i:
	if g < h {
		goto j
	}
	if g <= f {
		e = o
		goto b
	}
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = E
	*I(p.Add(a, u(b))) = g
	if c == 2 {
		goto k
	}
	q = 302373
l:
	*I(p.Add(a, v(u(b))+4)) = q
	Fn52178(m, 3654, 0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = b + 48
	return e
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if G != 0 {
		goto m
	}
	e = 0
	goto b
a:
	return 0
f:
	f = 19
	goto g
h:
	h = 0
	goto i
k:
	q = 228628
	goto l
m:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	j = 3659
	l = 0
	d = -40
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[23]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[24]))), 0, 4)))
	if j < n {
		goto c
	}
	if r+n <= j {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	s = 2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+(j-n)<<(uint(s)%32)+l<<(uint(s)%32))), 0, 4)))
	w = L
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 370201
	*I(p.Add(a, v(u(b))+32)) = 12181
	Fn25222(m, l0, 1, 3659, w, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, u(l1))) = x
	e = x
	goto b
d:
	w = 433701
	goto o
c:
	t = d + 4
	if t != 0 {
		l = r + l
		d = t
		goto n
	}
	goto d
	goto d
}
func Fn21850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, f, g, t, w, x, d, y, z i
	var h, A, C, D, E, F, G, H, K, L, k, N, O, P, e i
	var Q j
	_ = D
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if n != 10231658 {
		goto d
	}
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	m.G0 = b + 16
	return e
d:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g == f {
		d = c
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t == 0 {
		d = c
		goto c
	}
	Fn20658(m, b, l1, 1, 10231658, 128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+316))
	d = x
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	h = m.T0[z].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	F = i(*B(p.Add(a, u(b))))
	if F&1 == 0 {
		e = h
		goto b
	}
	G = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = i(*B(p.Add(a, v(u(b))+2)))
	L = i(*B(p.Add(a, v(u(b))+1)))
	if L != 0 {
		goto f
	}
	k = 2
g:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 10214465, 1))))
	Fn20663(m, G, H, K, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	e = h
	goto b
a:
	return 0
e:
	C = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn10058(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
h:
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
f:
	k = 3
	goto g
}
func Fn22213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, h, j, e, f, H, k, l, J, n, K, L, o, N, q i
	var O, r, s, d, P, t, w, Q, x, R, S, y, T, z, U, A i
	var C, c, D, E, F, V, G, W i
	b = l1
	g = l1
b:
	h = 1
	j = b << (uint(h) % 32)
	e = j + 2
	f = j | h
	if u(l2) <= u(f) {
		d = g
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = 2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k+b<<(uint(l)%32))), 0, 4)))
	n = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k+f<<(uint(l)%32))), 0, 4)))
	L = *I(p.Add(a, v(u(l0))+4))
	o = m.T0[L].(func(*base.Module, i, i, i) i)(m, H, J+n, K+n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	O = i(*B(p.Add(a, v(u(l0))+12)))
	if O != 0 {
		goto d
	}
	r = base.B2i32(q < o)
e:
	if r != 0 {
		goto f
	}
	s = b
g:
	d = s
c:
	if u(l2) <= u(e) {
		c = d
		goto h
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t+d<<(uint(w)%32))), 0, 4)))
	x = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t+e<<(uint(w)%32))), 0, 4)))
	S = *I(p.Add(a, v(u(l0))+4))
	y = m.T0[S].(func(*base.Module, i, i, i) i)(m, P, Q+x, R+x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = 0
	U = i(*B(p.Add(a, v(u(l0))+12)))
	if U != 0 {
		goto i
	}
	A = base.B2i32(z < y)
j:
	if A != 0 {
		goto k
	}
	C = d
l:
	c = C
h:
	if c != b {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		E = 2
		F = D + b<<(uint(E)%32)
		V = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
		G = D + c<<(uint(E)%32)
		W = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
		*I(p.Add(a, u(F))) = W
		*I(p.Add(a, u(G))) = V
		b = c
		g = c
		goto b
	}
m:
	return
a:
	return
d:
	r = base.B2i32(o < q)
	goto e
f:
	s = f
	goto g
i:
	A = base.B2i32(y < z)
	goto j
k:
	C = e
	goto l
	goto m
}
func Fn22459(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, w, x, y, e, z, k, f, A, g, B, c, C i
	var D, E, F, G, K, l, L, n, h, o, N, q, O, P, d i
	var Q, R j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	b = r
d:
	if b == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 2))))
	e = Fn14724(m, s, w, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 137 {
		goto c
	}
	if e != 0 {
		goto e
	}
	k = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if f == k {
		d = k
		goto b
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(f))) = Q + 1
	return 0
b:
	return d
e:
	O = Fn18612(m, l0, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto b
c:
	A = *I(p.Add(a, v(u(l0))+44))
	g = *I(p.Add(a, v(u(l0))+52))
	B = *I(p.Add(a, v(u(l0))+40))
	if A != (g-B)>>2 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+56)) = 0
	return -1
a:
	return 0
f:
	*I(p.Add(a, v(u(l0))+52)) = g + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(l0))+56)) = c
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	K = *I(p.Add(a, v(u(c))+16))
	l = Fn14719(m, C, E, F, G, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
	n = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if h == n {
		d = n
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(h))) = R + 1
	return 0
g:
	o = Fn18612(m, l0, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o != -1 {
		d = o
		goto b
	}
	q = 0
	*I(p.Add(a, v(u(l0))+56)) = q
	b = q
	goto d
}
func Fn22625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, C, o, D, E, q, e j
	var f, r, g, s, t, w, x, h, c, y, b, z, A, B, k, l i
	var n i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if d&1 != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
		*I(p.Add(a, v(u(l0))+16)) = 0
		*I(p.Add(a, u(l0))) = l1 + 16
		C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = j(v(C&d) >> 1)
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1 + 16
	f = base.I32_wrap_i64(d)
	r = f + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = g << 3
	t = r + s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = 0
	if g != 0 {
		goto b
	}
	k = -64
	l = w + 8
	n = r
	e = o
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = k
	*I(p.Add(a, v(u(l0))+20)) = l
	*I(p.Add(a, v(u(l0))+16)) = n
	*J(p.Add(a, v(u(l0))+8)) = e
	return
b:
	x = 16
	h = 0
	c = f + x
	y = s
	b = w + x
c:
	z = -8
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8)))
	q = D & E
	if base.B2i32(q == 0) == 0 {
		goto d
	}
	A = 8
	B = y + -8
	if B != 0 {
		h = h + 64
		c = c + A
		y = B
		b = b + A
		goto c
	}
	k = g<<6 + -64
	l = b
	n = t
	e = o
	goto a
d:
	k = h
	l = b
	n = c
	e = q
	goto a
}
func Fn23061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, y, E, F, G, H, K, L, N, O, P, c, d, e i
	var Q, t, R, S, T, U, q, V, W, z, X, Y, Z, aa, ab, ac i
	var ad, ae, af, f, g, h, ag, w, ah, ai, aj, ak, r, al, am, A i
	var an, ao, ap, aq, ar, as, at, au, B, av, l, n, o, aw, x, ax i
	var ay, az, aA, s, aB, aC i
	var aD, aE, aF, aG, aH, aI j
	_, _, _ = V, al, aB
	C = m.G0
	b = C - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	*I(p.Add(a, v(u(b))+4)) = l2
	*I(p.Add(a, u(b))) = l3
	Fn23063(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = Fn22967(m, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn22967(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, y, E, G)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if -1 < N {
		goto h
	}
	P = m.G0
	c = P - 416
	m.G0 = c
	d = *I(p.Add(a, u(b)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4))) = Q
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = aD
	t = *I(p.Add(a, u(e)))
	switch t {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
		q = 0
	}
b:
	if d == e {
		goto m
	}
	V = Fn22966(m, e, d)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	aE = *J(p.Add(a, v(u(c))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aE
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = W
	switch t {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
c:
	m.G0 = c + 416
	z = *I(p.Add(a, k[26]))
	X = Fn22967(m, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn22967(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, z, X, Z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if -1 < ad {
		goto h
	}
	af = m.G0
	f = af - 416
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 4))) = ag
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 400, 8))) = aF
	w = *I(p.Add(a, u(h)))
	switch w {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		r = 0
	}
d:
	if g == h {
		goto v
	}
	al = Fn22966(m, h, g)
	a = m.M
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = w
	aG = *J(p.Add(a, v(u(f))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = aG
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = am
	switch w {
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
e:
	m.G0 = f + 416
	A = *I(p.Add(a, k[26]))
	an = Fn22967(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn22967(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i) i)(m, A, an, ap)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if -1 < at {
		goto h
	}
	B = 12
	av = m.G0
	l = av - 416
	m.G0 = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(o+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 4))) = aw
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 400, 8))) = aH
	x = *I(p.Add(a, u(o)))
	switch x {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
		s = 0
	}
f:
	if n == o {
		goto E
	}
	aB = Fn22966(m, o, n)
	a = m.M
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = x
	aI = *J(p.Add(a, v(u(l))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = aI
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = aC
	switch x {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
g:
	m.G0 = l + 416
h:
	m.G0 = b + 16
	return
a:
	return
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(388))
	q = U
	goto b
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(196))
	q = T
	goto b
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(224))
	q = S
	goto b
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	q = R
	goto b
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = q
	base.MemoryCopy(m, d+20, c+12, i(388))
	goto c
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = q
	base.MemoryCopy(m, d+20, c+12, i(196))
	goto c
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = q
	base.MemoryCopy(m, d+20, c+12, i(224))
	goto c
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = q
	goto c
u:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(388))
	r = ak
	goto d
t:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(196))
	r = aj
	goto d
s:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	base.MemoryCopy(m, f+12, h+20, i(224))
	r = ai
	goto d
r:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	r = ah
	goto d
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = r
	base.MemoryCopy(m, g+20, f+12, i(388))
	goto e
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = r
	base.MemoryCopy(m, g+20, f+12, i(196))
	goto e
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = r
	base.MemoryCopy(m, g+20, f+12, i(224))
	goto e
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = r
	goto e
D:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(388))
	s = aA
	goto f
C:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(196))
	s = az
	goto f
B:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	base.MemoryCopy(m, l+12, o+20, i(224))
	s = ay
	goto f
A:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	s = ax
	goto f
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = s
	base.MemoryCopy(m, n+20, l+12, i(388))
	goto g
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = s
	base.MemoryCopy(m, n+20, l+12, i(196))
	goto g
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = s
	base.MemoryCopy(m, n+20, l+12, i(224))
	goto g
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = s
	goto g
}
func Fn23183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, k, l, c, n, o, q, d, e, r, s, t, w, x, f i
	var g, y, z, A, B, C i
	var D j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	c = Fn9782(m, b+12, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	Fn23185(m, b+24, l0, c, c, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+8))
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if f == g {
		goto c
	}
	Fn23201(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
c:
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto e
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
e:
	m.G0 = b + 32
	return 0
a:
	return 0
b:
	q = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = 0
	*I(p.Add(a, v(u(b))+8)) = e
	if d == e {
		goto f
	}
	Fn23201(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
f:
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
		m.ExcTag = u(q)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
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
func Fn23283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, y, z, ad, ae, af, A, ag, C, ah, ai, D, aj, g, ak, l i
	var E, d, F, al, n, G, o, am, an, ao, ap, aq, K, ar, q, as i
	var r, L, c, N, at, s, O, t, au, av, aw, P, ax, ay, az, aA i
	var Q, aB, aC, aD i
	var aE, aF, e, R, S, T, w, V, W, f, X, Y, Z, x, aa, ab j
	_ = ah
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	y = *I(p.Add(a, v(u(l2))+4))
	z = y + 62
	if u(z) <= u(ac) {
		A = y
		goto b
	}
	ad = Fn28751(m, l2, z, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto c
	}
	af = *I(p.Add(a, v(u(l2))+4))
	A = af
b:
	ag = *I(p.Add(a, u(l2)))
	C = ag + A
	ah = 0
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 1511595, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, 0, 1511600, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+5)), 0, 8))) = aF
	ai = *I(p.Add(a, v(u(l2))+4))
	D = ai + 12
	*I(p.Add(a, v(u(l2))+4)) = D
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))))
	aj = *I(p.Add(a, u(l2)))
	g = aj + D
	ak = m.G0
	l = ak - 16
	m.G0 = l
	if !(-1 < e) {
	}
	E = Fn65655(m, l+15, e)
	a = m.M
	d = g + E
	if E&1 != 0 {
		goto d
	}
	n = d
	T = e
e:
	if u(n) <= u(g) {
		goto f
	}
	G = n
	w = T
g:
	o = G + -2
	V = 100
	W = base.I64_div_u_s(w, V)
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(w-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(am)
	if u(g) < u(o) {
		G = o
		w = W
		goto g
	}
f:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(an)
	m.G0 = l + 16
	ao = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - ao
	ap = 40
	*B(p.Add(a, u(d))) = b(ap)
	aq = *I(p.Add(a, v(u(l2))+4))
	K = aq + 1
	*I(p.Add(a, v(u(l2))+4)) = K
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))))
	ar = *I(p.Add(a, u(l2)))
	q = ar + K
	as = m.G0
	r = as - 16
	m.G0 = r
	if !(-1 < f) {
	}
	L = Fn65655(m, r+15, f)
	a = m.M
	c = q + L
	if L&1 != 0 {
		goto h
	}
	s = c
	Z = f
i:
	if u(s) <= u(q) {
		goto j
	}
	O = s
	x = Z
k:
	t = O + -2
	aa = 100
	ab = base.I64_div_u_s(x, aa)
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(x-ab*aa)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(au)
	if u(q) < u(t) {
		O = t
		x = ab
		goto k
	}
j:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(av)
	m.G0 = r + 16
	aw = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = c - aw
	P = 2
	ax = 0
	ay = i(*B(p.Add(a, base.MemoryEA(m, 0, 1554750, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 1))) = b(ay)
	az = i(*H(p.Add(a, k[27])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(az)
	aA = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = aA + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 220, 4)))
	m.T0[aC].(func(*base.Module, i, i, i, i))(m, Q, l1, l2, ax)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	F = d + -1
	R = 10
	S = base.I64_div_u_s(e, R)
	al = base.I32_wrap_i64(e-S*R) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(al)
	n = F
	T = S
	goto e
h:
	N = c + -1
	X = 10
	Y = base.I64_div_u_s(f, X)
	at = base.I32_wrap_i64(f-Y*X) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(at)
	s = N
	Z = Y
	goto i
}
func Fn23316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, y, z, ad, ae, af, A, ag, C, ah, ai, D, aj, g, ak, l i
	var E, c, F, al, n, G, o, am, an, ao, K, ap, aq, ar, as, L i
	var at, q, au, r, N, d, O, av, s, P, t, aw, ax, ay, az, aA i
	var Q, aB, aC, aD i
	var aE, aF, e, R, S, T, w, V, W, f, X, Y, Z, x, aa, ab j
	_, _, _ = ad, ah, ap
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	y = *I(p.Add(a, v(u(l2))+4))
	z = y + 66
	if u(z) <= u(ac) {
		A = y
		goto a
	}
	ad = Fn28751(m, l2, z, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(l2))+4))
	A = af
a:
	ag = *I(p.Add(a, u(l2)))
	C = ag + A
	ah = 0
	aE = *J(p.Add(a, base.MemoryEA(m, 0, 1476419, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, 0, 1476427, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8))) = aF
	ai = *I(p.Add(a, v(u(l2))+4))
	D = ai + 15
	*I(p.Add(a, v(u(l2))+4)) = D
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))))
	aj = *I(p.Add(a, u(l2)))
	g = aj + D
	ak = m.G0
	l = ak - 16
	m.G0 = l
	if !(-1 < e) {
	}
	E = Fn65655(m, l+15, e)
	a = m.M
	c = g + E
	if E&1 != 0 {
		goto c
	}
	n = c
	T = e
d:
	if u(n) <= u(g) {
		goto e
	}
	G = n
	w = T
f:
	o = G + -2
	V = 100
	W = base.I64_div_u_s(w, V)
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(w-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(am)
	if u(g) < u(o) {
		G = o
		w = W
		goto f
	}
e:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(an)
	m.G0 = l + 16
	ao = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = c - ao
	K = 2
	ap = 0
	aq = i(*B(p.Add(a, base.MemoryEA(m, 0, 1554750, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 1))) = b(aq)
	ar = i(*H(p.Add(a, k[27])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(ar)
	as = *I(p.Add(a, v(u(l2))+4))
	L = as + K
	*I(p.Add(a, v(u(l2))+4)) = L
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))))
	at = *I(p.Add(a, u(l2)))
	q = at + L
	au = m.G0
	r = au - 16
	m.G0 = r
	if !(-1 < f) {
	}
	N = Fn65655(m, r+15, f)
	a = m.M
	d = q + N
	if N&1 != 0 {
		goto g
	}
	s = d
	Z = f
h:
	if u(s) <= u(q) {
		goto i
	}
	P = s
	x = Z
j:
	t = P + -2
	aa = 100
	ab = base.I64_div_u_s(x, aa)
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(x-ab*aa)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(aw)
	if u(q) < u(t) {
		P = t
		x = ab
		goto j
	}
i:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ax)
	m.G0 = r + 16
	ay = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - ay
	az = 32
	*B(p.Add(a, u(d))) = b(az)
	aA = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = aA + 1
	Q = *I(p.Add(a, v(u(l0))+124))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 220, 4)))
	m.T0[aC].(func(*base.Module, i, i, i, i))(m, Q, l1, l2, 0)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		return
	}
b:
	return
c:
	F = c + -1
	R = 10
	S = base.I64_div_u_s(e, R)
	al = base.I32_wrap_i64(e-S*R) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(al)
	n = F
	T = S
	goto d
g:
	O = d + -1
	X = 10
	Y = base.I64_div_u_s(f, X)
	av = base.I32_wrap_i64(f-Y*X) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(av)
	s = O
	Z = Y
	goto h
}
func Fn23579(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, y, z, A, B, c, d, q, h, r, k, e, s, l, n, t i
	var w, o, a i
	var f, x j
	g = -1
	y = m.G1
	z = *I(p.Add(b, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = Fn16390(m, z, 20000, 0)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		a = g
		goto a
	}
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	c = base.I32_wrap_i64(j(v(f)>>9)) & 1073741823
	if f&4398046511104 == 0 {
		goto c
	}
	return c
a:
	return a
b:
	return 0
c:
	if u(c) < 4 {
		a = g
		goto a
	}
	d = *I(p.Add(b, v(u(l0))+8))
	q = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q == 0 {
		a = g
		goto a
	}
	h = d + c
	r = q
	k = d + 4
d:
	e = -1
	s = k + 5
	if u(h) < u(s) {
		a = e
		goto a
	}
	l = k + 9
	if u(h) < u(l) {
		a = e
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 4)))
	if n == 0 {
		a = e
		goto a
	}
	if u(i(u(h-l)>>4)) < u(n) {
		a = e
		goto a
	}
	t = l + n<<4
	w = r + -1
	if w != 0 {
		r = w
		k = t
		goto d
	}
	o = t - d
	if o == c {
		x = f
		goto e
	}
	x = base.I64_extend_i32_u(o&1073741823)<<9 | f&-4947802324481
e:
	*J(p.Add(b, v(u(l0))+16)) = x | 4398046511104
	a = o
	goto a
}
func Fn23601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, r, g, h, s, b, t, k, w, l, x, y, z, A i
	var B, n, c i
	var o, q j
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = e + 5
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(r) < u(f) {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = e + 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
	*I(p.Add(a, u(l0))) = f
	if u(g+-32) < 4294967265 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 17902240, 4)))
	if h == 0 {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	b = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if b == 0 {
		c = d
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	w = *I(p.Add(a, v(u(l0))+4))
	l = w - k
	if base.I32_wrap_i64(j(v(o)>>9))&1073741823 == l {
		goto d
	}
	*J(p.Add(a, v(u(b))+16)) = base.I64_extend_i32_u(l&1073741823)<<9 | o&-4947802324481
d:
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if B != 1 {
		goto c
	}
	q = *J(p.Add(a, v(u(b))+16))
	n = base.I32_wrap_i64(j(v(q)>>9)) & 1073741823
	if u(n) < 16 {
		c = d
		goto a
	}
	if n == 16 {
		goto c
	}
	*J(p.Add(a, v(u(b))+16)) = q&-4947802324481 | 8192
c:
	c = b
a:
	return c
b:
	return 0
}
func Fn23758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, c, r, s, d, t, w, l, x, y, n, z, e, A, C i
	var g, D, E, F, G, H, K, f, h, L, o i
	var N j
	k = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	t = Fn15133(m, l1, 3, d, k, -1, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		o = 1
		goto c
	}
	l = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818736, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6335, 1))) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, v(u(l1))+1024))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	*I(p.Add(a, v(u(c))+8)) = 13975
	N = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = N
	e = 1
	A = Fn23748(m, l1, d, n+512, 215244, 11, e, z&e, 32, 13977, c, l, y, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+1024))
	if A != 0 {
		f = g
		h = e
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1029, 1))))
	if D != 0 {
		f = g
		h = 0
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+1032))
	F = *I(p.Add(a, v(u(l1))+1036))
	G = Fn26993(m, l1, 1, E, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l1))+1024))
	f = K
	h = base.B2i32(G != 0)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 132, 4))) = d
	o = h
c:
	m.G0 = c + 16
	return o
a:
	return 0
}
func Fn23986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, j, L, N, w, O, P, n, o, b, q, g, r, x, s, Q i
	var R, y, S, T, z, h, A, U, V, W, X, Y, Z, aa, ab, C i
	var k, ac, ad, D, ae, E, af, c, ag, ah, ai, F, d, aj, ak, al i
	var am, G, l, an, ao, H, ap, J, aq, e, ar, as, at, K, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4324, 4))) = 381043
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, v(u(l1))+4))
	if t == j {
		goto d
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	w = 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<(uint(w)%32)+i(u(j)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+j&255<<(uint(w)%32))), 0, 4)))
	o = t
	q = P
	r = j + 1
	s = 0
	n = o
	b = q
	g = r
	x = s
f:
	if g == n {
		z = n
		h = 0
		goto g
	}
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l1))+20))
	y = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(y)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+g&255<<(uint(y)%32))), 0, 4)))
	z = g + 1
	h = T
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if A == 0 {
		goto c
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 1))))
	if U != 0 {
		goto c
	}
	V = Fn23987(m, l0, b, h, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	if V == 0 {
		goto c
	}
	return 1
d:
	return 0
e:
	ak = *I(p.Add(a, v(u(b))+144))
	if ak != 0 {
		f = b
		goto a
	}
	al = i(*B(p.Add(a, v(u(b))+76)))
	if al&1 != 0 {
		f = b
		goto a
	}
	am = i(*B(p.Add(a, v(u(b))+88)))
	if am&1 != 0 {
		f = b
		goto a
	}
	G = *I(p.Add(a, v(u(b))+520))
	if G == 0 {
		f = b
		goto a
	}
	l = G
i:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	H = 2
	ap = *I(p.Add(a, v(u(l))+8))
	J = ap + -1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<(uint(H)%32)+i(u(J)>>6)&67108860)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aq+J&255<<(uint(H)%32))), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	if ar != 0 {
		f = e
		goto a
	}
	as = i(*B(p.Add(a, v(u(e))+76)))
	if as&1 != 0 {
		f = e
		goto a
	}
	at = i(*B(p.Add(a, v(u(e))+88)))
	if at&1 != 0 {
		f = e
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	if K != 0 {
		l = K
		goto i
	}
	f = e
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = f
	goto d
c:
	if h == 0 {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 489, 1))))
	if Y != 1 {
		goto j
	}
	Z = *I(p.Add(a, v(u(b))+144))
	if Z != 0 {
		d = b
		goto b
	}
	aa = i(*B(p.Add(a, v(u(b))+76)))
	if aa&1 != 0 {
		d = b
		goto b
	}
	ab = i(*B(p.Add(a, v(u(b))+88)))
	if ab&1 != 0 {
		d = b
		goto b
	}
	C = *I(p.Add(a, v(u(b))+520))
	if C == 0 {
		d = b
		goto b
	}
	k = C
k:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	D = 2
	ae = *I(p.Add(a, v(u(k))+8))
	E = ae + -1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad<<(uint(D)%32)+i(u(E)>>6)&67108860)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(af+E&255<<(uint(D)%32))), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if ag != 0 {
		d = c
		goto b
	}
	ah = i(*B(p.Add(a, v(u(c))+76)))
	if ah&1 != 0 {
		d = c
		goto b
	}
	ai = i(*B(p.Add(a, v(u(c))+88)))
	if ai&1 != 0 {
		d = c
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if F != 0 {
		k = F
		goto k
	}
	d = c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4))) = d
j:
	aj = *I(p.Add(a, v(u(l1))+8))
	o = aj
	q = h
	r = z
	s = b
	n = o
	b = q
	g = r
	x = s
	goto f
h:
	return 0
	goto e
}
func Fn24288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n j
	var c, d, o, e, f, g, q, r, h, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 17901812
	*I(p.Add(a, u(l0))) = 10225708
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = c
	*B(p.Add(a, v(u(l0))+52)) = b(c)
	*I(p.Add(a, v(u(l0))+44)) = c
	*B(p.Add(a, v(u(l0))+32)) = b(c)
	d = 17901852
	*I(p.Add(a, v(u(l0))+40)) = d
	*I(p.Add(a, v(u(l0))+36)) = 17901772
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = l3
	*I(p.Add(a, v(u(l0))+24)) = 17901792
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(l0))+48)) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if e == c {
	} else {
		*I(p.Add(a, v(u(l0))+20)) = e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if f == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+24)) = f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+28)) = g
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))))
	if q != 1 {
	} else {
		r = 1
		*B(p.Add(a, v(u(l0))+32)) = b(r)
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if h == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+36)) = h
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if k == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = k
	}
	return l0
}
func Fn24802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, b, h, e, k, l, d, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _ = q, t
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g == 0 {
		goto b
	}
	b = Fn9646(m, c+4, 399431)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+44))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	l = *I(p.Add(a, v(u(e))+56))
	d = Fn52206(m, 20, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	q = Fn9782(m, d+8, l, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
e:
	t = Fn28845(m, l1, b, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < B {
		goto b
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
f:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto c
}
func Fn25169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, e, h, k, f, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F i
	var G, H, K, L j
	_ = h
	if l0 == l1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+4))
	c = g
	e = d * 36
c:
	h = Fn25170(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	f = e + -36
	if f != 0 {
		c = c + 36
		e = f
		goto c
	}
b:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = H
	K = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l0))+16)) = K
	l = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+24)) = l
	L = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l0))+32)) = L
	n = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l0))+40)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = o
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = r
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = t
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 81, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 1))) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 82, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 82, 1))) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 83, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))) = b(A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 85, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 85, 1))) = b(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 86, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 86, 1))) = b(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 87, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 87, 1))) = b(E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = F
a:
	return l0
d:
	return 0
}
func Fn25257(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var o, d, q, r, s, t, w, x, y, z, g, A, C, D, E, F i
	var G, H, h, k, e, l, J, K, L, n, N, O, P, c i
	var f j
	o = m.G0
	d = o - 16
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 2 {
		goto c
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1 {
		goto c
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(g)
	Fn10173(m, l0, l1, l2, g, d+15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, v(u(d))+15)))
	c = C
b:
	m.G0 = d + 16
	return c & 1
c:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 12 {
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	k = l0 + 164
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = base.B2i32(e == h)
	if e == h {
		c = l
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	K = Fn25257(m, J, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		k = e
		goto e
	}
	c = l
	goto b
a:
	return 0
d:
	n = 0
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 188, 4)))
	f = m.T0[O].(func(*base.Module, i) j)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f&l1 == 0 {
		c = n
		goto b
	}
	if f&l2 == 0 {
		c = n
		goto b
	}
	c = base.B2i32(f&(l2|l1) == f)
	goto b
}
func Fn25421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, g, h, e, k, f i
	var d j
	c = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*B(p.Add(a, v(u(l0))+36)) = b(c)
	*I(p.Add(a, v(u(l0))+32)) = l3
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l1
	*I(p.Add(a, u(l0))) = 10757220
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = l6
	*I(p.Add(a, v(u(l0))+68)) = c
	*I(p.Add(a, v(u(l0))+60)) = c
	*I(p.Add(a, v(u(l0))+56)) = l2
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+48)) = 10757760
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	h = *I(p.Add(a, v(u(l2))+4))
	*B(p.Add(a, v(u(l0))+64)) = b(base.B2i32(g != h))
	base.MemoryFill(m, l0+80, i(0), i(60))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 8))) = 0
	e = 1
	*B(p.Add(a, v(u(l0))+160)) = b(e)
	*I(p.Add(a, v(u(l0))+156)) = 0
	*I(p.Add(a, v(u(l0))+152)) = l4
	*I(p.Add(a, v(u(l0))+148)) = e
	*I(p.Add(a, v(u(l0))+144)) = 10757760
	base.MemoryFill(m, l0+176, i(0), i(56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = l5
	if l1 == 0 {
		f = c
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
		f = base.B2i32(k != 0)
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))) = b(f)
	return l0
}
func Fn25582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, C, q, d, r, e, f, g, D, h, s, j, t, k, w, x i
	var y, E, z, l, n, o, F, G, A, H, J, b i
	c = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(C) <= u(l2+-1) {
		b = c
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+l2<<2+-4)), 0, 4)))
	r = d & 255
	if r != 0 {
		goto c
	}
	k = l1
	w = d
d:
	x = i(u(w) >> 16)
	if x == 823 {
		b = c
		goto a
	}
	y = x << 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 10793792, 4)))
	z = k - l1
	l = k
	n = l2 - z
	o = E + z
e:
	if n != 0 {
		goto f
	}
	b = y + 10793792
a:
	return b
c:
	e = l1
	f = d
	g = r
g:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 10806960, 1))))
	if u(h) < u(g) {
		b = c
		goto a
	}
	if u(i(u(f)>>8)&255) < u(h) {
		b = c
		goto a
	}
	s = e + 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q+(i(u(f)>>16)-g+h)<<2)), 0, 4)))
	t = j & 255
	if t != 0 {
		e = s
		f = j
		g = t
		goto g
	}
	k = s
	w = j
	goto d
b:
	b = c
	goto a
f:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	A = 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 10806960, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 10806960, 1))))
	if H == J {
		l = l + A
		n = n + -1
		o = o + A
		goto e
	}
	goto b
	goto b
}
func Fn25603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, k, a, f, l, n, o, q, r, s, t, w, x i
	var g, d j
	_ = q
	e = 0
	k = m.G0
	a = k - 736
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a+528)), 0, 1))) = b(e)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 592, 4))) = e
	g = 0
	*J(p.Add(c, v(u(a))+584)) = g
	*J(p.Add(c, v(u(a))+520)) = g
	base.MemoryFill(m, a+532, i(0), i(49))
	base.MemoryFill(m, a+600, i(0), i(60))
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+672)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+680)), 0, 8))) = d
	f = 0
	*H(p.Add(c, base.MemoryEA(m, v(u(a+688)), 0, 2))) = h(f)
	*J(p.Add(c, base.MemoryEA(m, v(u(a+700)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 712, 8))) = d
	*I(p.Add(c, v(u(a))+660)) = a + 656
	*J(p.Add(c, v(u(a))+664)) = d
	*J(p.Add(c, v(u(a))+692)) = d
	l = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 720, 1))) = b(l)
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = Fn26991(m, a, 512, n, o, 9359917, f, a+735)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(c, v(u(l1))+12))
	t = *I(p.Add(c, v(u(l1))+16))
	w = Fn14755(m, l0, a, s, t, a+520, 1, 0, l2)
	c = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 736
		return base.B2i32(w != 0)
	}
a:
	return 0
}
func Fn26052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, J, K, L, s, t, c, w, x, h, j, y, N, O, z, f i
	var A, P, Q, B, e, C, k, E, F, R, S, l, T, n, g, G i
	var o, q, r, H i
	var U, V, W, X, Y, Z, aa, ab d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+l1<<2)), 0, 4)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 8)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+(l1<<1+-2)&-4)), 0, 4)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	if base.F64_lt(U, V) == 0 {
		goto c
	}
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = (L - b) >> 2
	t = l1
	c = l1
d:
	w = 1
	x = c << (uint(w) % 32)
	h = x + 2
	j = x | w
	if u(s) <= u(j) {
		f = t
		goto e
	}
	y = 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<(uint(y)%32))), 0, 4)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+j<<(uint(y)%32))), 0, 4)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	if base.F64_lt(W, X) != 0 {
		goto f
	}
	z = c
g:
	f = z
e:
	if u(s) <= u(h) {
		e = f
		goto h
	}
	A = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b+f<<(uint(A)%32))), 0, 4)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b+h<<(uint(A)%32))), 0, 4)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	if base.F64_lt(Y, Z) != 0 {
		goto i
	}
	B = f
j:
	e = B
h:
	if e != c {
		C = 2
		k = b + c<<(uint(C)%32)
		E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		F = b + e<<(uint(C)%32)
		R = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
		*I(p.Add(a, u(k))) = R
		*I(p.Add(a, u(F))) = E
		S = *I(p.Add(a, u(k)))
		*I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4))) = c
		*I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4))) = e
		t = e
		c = e
		goto d
	}
k:
	return
c:
	if l1 == 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	n = T
	g = l1
l:
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	G = g + -1
	o = i(u(G) >> 1)
	q = l + o<<2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if base.F64_lt(aa, ab) != 0 {
		goto a
	}
	*I(p.Add(a, u(q))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l+g<<2)), 0, 4))) = r
	H = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4))) = g
	if 1 < u(G) {
		n = H
		g = o
		goto l
	}
a:
	goto k
f:
	z = j
	goto g
i:
	B = h
	goto j
}
func Fn26145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, N, s, O, g, P, t, l, n, w, d, Q, e, o, x i
	var R, y, z, S, A, T, C, D, h, U, V, E, W, q, X, j i
	var k, r, F, G, H, J, K, Y, f i
	_ = Q
	L = m.G0
	c = L - 1040
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if N != 0 {
		goto g
	}
	f = 0
a:
	m.G0 = c + 1040
	return f
g:
	s = Fn26990(m, l2, c+528, 512)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l1)))
	P = Fn9478(m, g)
	a = m.M
	if !(u(s+P) <= 510) {
		f = 1680
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	l = g
h:
	n = 1525
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if w == 126 {
		goto i
	}
	if w != 47 {
		f = n
		goto a
	}
	d = c + 16
	Q = Fn9465(m, d, g)
	a = m.M
	e = 0
j:
	o = d + e
	if g+510-g == e {
		goto k
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(x)
	if x != 0 {
		e = e + 1
		goto j
	}
l:
	if e == 0 {
		C = d
		goto m
	}
	y = d + e
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-1)), 0, 1))))
	if z == 0 {
		goto c
	}
	if z == 47 {
		goto c
	}
	S = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(S)
	A = y + 1
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(T)
	C = A
m:
	D = C
n:
	h = Fn13858(m, l0+4, s-d+D+1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if h != 0 {
		goto o
	}
	f = 1037
	goto a
b:
	return 0
o:
	*I(p.Add(a, u(l1))) = h
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = E
	*I(p.Add(a, u(c))) = c + 528
	W = m.G0
	q = W - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c
	if d == E {
		K = h
		goto d
	}
	X = *I(p.Add(a, v(u(q))+12))
	j = h
	k = d
	r = X
e:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(F)
	if F == 0 {
		goto p
	}
	G = 1
	j = j + G
	k = k + G
	goto e
i:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if V != 47 {
		f = n
		goto a
	}
	if t != 0 {
		l = t
		goto h
	}
	f = n
	goto a
k:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(R)
	goto l
c:
	D = o
	goto n
q:
	f = 0
	goto a
d:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(Y)
	goto q
f:
	K = j
	goto d
p:
	H = r + 4
	*I(p.Add(a, v(u(q))+12)) = H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if J != 0 {
		k = J
		r = H
		goto e
	}
	goto f
	goto f
}
func Fn26182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, h, t, c, w, d, e, x, y, z, k, A, l, B i
	var C, f, g, D, E, F, n, o, q i
	var G j
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 != l1 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	h = m.T0[s].(func(*base.Module, i, i, i) i)(m, l2, l3, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		o = h
		goto b
	}
d:
	q = 0
e:
	m.G0 = b + 16
	return q
b:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 8))) = G
	q = o
	goto e
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = c + 4
	e = w
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 256, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, e, l0-l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = d + 4
		e = k
		goto f
	}
	A = *I(p.Add(a, v(u(l2))+48))
	l = m.T0[A].(func(*base.Module, i, i, i) i)(m, l2, l3, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(c)))
	f = c + 4
	g = C
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 256, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, g, l1-l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != 0 {
		f = f + 4
		g = n
		goto g
	}
	if l == 0 {
		goto d
	}
	o = l
	goto b
a:
	return 0
}
func Fn26210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var f, l, c, n, o, q, r, s, b, t, g, h, j, w, x, y i
	var k, z, A, d, e i
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	switch l + -1 {
	case 0:
		goto d
	default:
		c = f
	case 2:
		goto e
	}
b:
	if l7&1 != 0 {
		b = f
		goto f
	}
	n = *I(p.Add(a, v(u(l0))+68))
	o = Fn26260(m, n, l2, l3, l3+l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, 1, base.B2i32(l7&4 == 0), o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4))) = b
	if l7&2 == 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+244))
	if t != 1 {
		goto h
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = g
	d = g
	e = b
c:
	return base.B2i32(e != d)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 32, 4))) = l0
	*I(p.Add(a, u(l8))) = 14923
	c = 14924
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = 14765
	c = 14922
	goto b
a:
	return 0
g:
	j = 0
	w = *I(p.Add(a, v(u(l0))+68))
	x = Fn26260(m, w, l2, l4, l4+l6)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, j, base.B2i32(l7&8 == j), x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = k
	A = *I(p.Add(a, v(u(l8))+8))
	d = k
	e = A
	goto c
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = h
	d = h
	e = b
	goto c
}
func Fn26508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, l, n, z, A, B, c, o, q, e, r, C, s, b i
	var D, E, F, G, H, J, K, L, N, O, P, Q, d, t, w, x i
	var R, y, S, f i
	var T j
	g = l0 + 160
	h = -1
d:
	k = h + 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l != 0 {
		g = l
		h = k
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if n == z {
		f = 0
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	B = *I(p.Add(a, v(u(l0))+32))
	c = n
	o = A
	q = B
e:
	e = 2
	r = i(u(c)>>8) << (uint(e) % 32)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q+o<<(uint(e)%32)+r)), 0, 4)))
	s = c & 255 << (uint(e) % 32)
	b = *I(p.Add(a, base.MemoryEA(m, v(u(C+s)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 3 {
		goto b
	}
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 188, 4)))
	T = m.T0[J].(func(*base.Module, i) j)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4)))
	if L != l0 {
		goto b
	}
	N = Fn26517(m, l1, l0, b, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
f:
	t = base.B2i32(d == 0)
	if d == 0 {
		f = t
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+32))
	x = *I(p.Add(a, v(u(l0))+52))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w+x<<2+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+s)), 0, 4))) = d
	y = c + 1
	S = *I(p.Add(a, v(u(l0))+40))
	if y != S {
		c = y
		o = x
		q = w
		goto e
	}
	f = t
c:
	return f
b:
	P = Fn26509(m, l0, l1, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		d = P
		goto f
	}
a:
	return 0
}
func Fn26579(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, s, b, n, f, g, c, H, K, t, w, L, N, O, d, x i
	var P, Q, R, o, y, S, z, A, T, U, C, D, h, k, V, W i
	var q, e, X, Y, Z, l, r i
	var E, F j
	G = m.G0
	s = 32
	b = G - s
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0 + s
	n = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	E = 32
	F = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(E)%64) | F
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(n))) = base.I64_extend_i32_u(c)<<(uint(E)%64) | F
	if c == g {
		goto b
	}
	H = *I(p.Add(a, u(f)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	t = 2
	w = H + K<<(uint(t)%32)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(c)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+c&255<<(uint(t)%32))), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 109, 1))))
	if O != 1 {
		o = c
		goto a
	}
	d = c + 1
e:
	if g == d {
		goto f
	}
	x = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(d)>>6)&67108860)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+d&255<<2)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 109, 1))))
	if R != x {
		goto g
	}
	d = d + x
	goto e
h:
	y = *I(p.Add(a, v(u(b))+16))
	S = *I(p.Add(a, v(u(b))+28))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	if y == z {
		r = 0
		goto c
	}
	A = *I(p.Add(a, v(u(b))+12))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = T + U<<2
	D = *I(p.Add(a, v(u(b))+24))
	h = y
	k = 0
i:
	if k == 0 {
		goto j
	}
	r = 0
c:
	m.G0 = b + 32
	return r
b:
	goto h
a:
	*I(p.Add(a, v(u(n))+4)) = o
	goto b
g:
	o = d + 0
	goto a
f:
	o = g
	goto a
k:
	r = q
	goto c
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(h)>>6)&67108860)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+h&255<<2)), 0, 4)))
	if k != 0 {
		goto l
	}
	q = W
m:
	e = h + 1
n:
	if D != e {
		goto o
	}
	l = D
p:
	*I(p.Add(a, v(u(b))+16)) = l
	if l != z {
		h = l
		k = q
		goto i
	}
	goto k
l:
	q = k
	goto m
d:
	l = e + 0
	goto p
o:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(e)>>6)&67108860)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+e&255<<2)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 109, 1))))
	if Z != 0 {
		e = e + 1
		goto n
	}
	goto d
	goto d
}
func Fn26591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, f, n, x, y, j, o, z, q, d, A, C, D, E, F i
	var G, H, K, L, c, N, O, P, Q, R, S, T, g, r, U, h i
	var s, V, t, e, w i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if k == l {
		goto c
	}
	f = k
	n = l
d:
	x = *I(p.Add(a, v(u(l0))+32))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	j = 2
	o = i(u(f)>>8) << (uint(j) % 32)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<(uint(j)%32)+o)), 0, 4)))
	q = f & 255 << (uint(j) % 32)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z+q)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 1))))
	if A != 0 {
		e = n
		goto a
	}
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 116, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 3 {
		goto e
	}
	G = *I(p.Add(a, v(u(l0))+40))
	e = G
a:
	w = f + 1
	if w != e {
		f = w
		n = e
		goto d
	}
c:
	return
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	K = Fn9693(m, 128, H, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = Fn12990(m, K)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_s(i(0))
	*I(p.Add(a, u(c))) = 9948728
	N = 8
	*B(p.Add(a, v(u(c))+98)) = b(N)
	*I(p.Add(a, v(u(c))+80)) = 11
	O = i(*B(p.Add(a, v(u(c))+107)))
	if O&1 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+80)) = 12
f:
	P = 1
	*B(p.Add(a, v(u(c))+103)) = b(P)
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 109, 1))))
	*B(p.Add(a, v(u(c))+109)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+32))
	S = *I(p.Add(a, v(u(l0))+52))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<2+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T+q)), 0, 4))) = c
	g = *I(p.Add(a, v(u(l0))+40))
	r = *I(p.Add(a, v(u(l0))+36))
	if g == r {
		e = g
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	h = U
	s = r
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if V != d {
		goto h
	}
	*I(p.Add(a, u(h))) = c
h:
	t = s + 1
	if g != t {
		h = h + 4
		s = t
		goto g
	}
	e = g
	goto a
b:
	return
}
func Fn27315(m *base.Module, l0 int32) {
	a := m.M
	var e, l, c, n, o, f, q, r, g, s, t, w, x, y i
	var k, d j
	e = 0
	l = m.G0
	c = l - 208
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = e
	k = 0
	*J(p.Add(a, v(u(c))+64)) = k
	*J(p.Add(a, u(c))) = k
	base.MemoryFill(m, c+12, i(0), i(49))
	base.MemoryFill(m, c+80, i(0), i(60))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = d
	n = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 2))) = h(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = d
	*I(p.Add(a, v(u(c))+140)) = c + 136
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(o)
	*I(p.Add(a, v(u(c))+156)) = 9
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 324, 4)))
	*I(p.Add(a, v(u(c))+148)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 432, 4)))
	*I(p.Add(a, v(u(c))+104)) = r
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 140, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, g, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return
	}
	y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 328, 4))) = w
	m.G0 = c + 208
	return
}
func Fn27414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d, e, n, o, q, r, s, f, h, c, t, w, x i
	var y, z, A, B, C, D, E, j, g, F, G, H i
	_, _ = q, D
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if l1 != 0 {
		goto d
	}
	d = 1
e:
	if d <= l {
		goto b
	}
	*I(p.Add(a, v(u(l0))+60)) = d
	if l1 == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = 0
	if e == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, v(u(l0))+48))
	if s == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+48)) = 0
f:
	f = *I(p.Add(a, v(u(l0))+16))
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = f
	if f == h {
		goto g
	}
	c = f
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	z = *I(p.Add(a, v(u(l0))+12))
	if z == 0 {
		goto j
	}
i:
	A = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	m.T0[B].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	D = Fn19128(m, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+8))
	if j != 0 {
		c = j
		goto h
	}
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if g == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	m.T0[G].(func(*base.Module, i))(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	d = 2
	goto e
a:
	return
}
func Fn27683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, r, s, t, f, c, w, x, y, z, A, C, D, E, d i
	var F, G, g, H, J, K, h, j, L, l, N, O, n, P, Q, o i
	_, _, _, _ = C, E, O, P
	q = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 17707658, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708381, 1))))
	if e == r {
		o = q
		goto b
	}
	if e != 0 {
		goto d
	}
	s = 0
	*B(p.Add(a, k[29])) = b(s)
	Fn27682(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	return o
d:
	f = i(*B(p.Add(a, k[28])))
	if f != 0 {
		goto e
	}
	c = 1
	*B(p.Add(a, k[31])) = b(c)
	w = Fn27681(m, c, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		n = c
		goto c
	}
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5852, 4)))
	if y == 0 {
		goto f
	}
	z = 0
	A = i(*B(p.Add(a, k[30])))
	*B(p.Add(a, k[29])) = b(A)
	return z
a:
	return 0
c:
	P = 0
	Q = i(*B(p.Add(a, k[29])))
	*B(p.Add(a, k[30])) = b(Q)
	o = n
	goto b
f:
	C = 0
	D = i(*B(p.Add(a, k[29])))
	*B(p.Add(a, k[30])) = b(D)
	E = Fn9550(m, 17820852)
	a = m.M
	d = l1 + 5852
	F = Fn23149(m, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		h = f
		goto g
	}
	g = Fn23151(m, d, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	J = 1
	*B(p.Add(a, k[29])) = b(J)
h:
	Fn23150(m, d, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = g
g:
	j = 17820852
	L = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if L&15 != 0 {
		goto i
	}
	l = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if N == l {
		goto j
	}
i:
	O = Fn9547(m, j, 0)
	a = m.M
j:
	n = h
	goto c
}
func Fn27885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, h, D, f, E, d, F, G, q, H, r, K, k, s, l i
	var t, c, L, g, N, w, O, x, P, y, Q, e, z, R, n, T i
	var U, V, W, X, o i
	var A, Y, Z j
	_, _ = D, N
	C = m.G0
	b = C - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	D = base.B2i32(h == 1)
	if h == 1 {
		goto f
	}
	f = 0
g:
	A = *J(p.Add(a, v(u(l2))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 260, 4)))
	if h == 1 {
		goto h
	}
	d = 0
i:
	if d == 0 {
		goto j
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = F
	*I(p.Add(a, v(u(b))+20)) = f
	*I(p.Add(a, v(u(b))+16)) = d
	Fn25222(m, l1, 1, 1287, 383769, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = f
	Y = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = Y
	q = b + 8
	H = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14775900, 4)))
	if r == 14775904 {
		e = H
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if k != 0 {
		goto k
	}
	s = 84561
l:
	if k != 0 {
		goto m
	}
	l = 7
n:
	t = 0
	c = r
o:
	if c == 0 {
		e = t
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	N = base.B2i32(g < 0)
	if g < 0 {
		goto p
	}
	w = g
q:
	if l != w {
		goto r
	}
	O = *I(p.Add(a, v(u(c))+8))
	if g < 0 {
		goto s
	}
	x = c + 8
t:
	P = Fn9463(m, x, s, l)
	a = m.M
	if P == 0 {
		goto u
	}
r:
	y = *I(p.Add(a, v(u(c))+4))
	if y != 14775904 {
		c = y
		goto o
	}
	e = t
b:
	if e != 0 {
		n = e
		goto c
	}
	if base.B2i32(A == 0) == 0 {
		goto v
	}
	o = 0
d:
	m.G0 = b + 48
	return o
f:
	f = l2 + 40
	goto g
h:
	d = E
	goto i
a:
	return 0
e:
	o = 1
	goto d
c:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1260, 1))))
	if T != 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i, j) i)(m, l1, n, U, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
k:
	s = K
	goto l
m:
	l = k
	goto n
u:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = Q
	goto b
p:
	w = L
	goto q
s:
	x = O
	goto t
v:
	*I(p.Add(a, v(u(b))+36)) = d
	*I(p.Add(a, v(u(b))+32)) = f
	Z = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, u(b))) = Z
	z = Fn20466(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
	n = z
	goto c
}
func Fn28121(m *base.Module, l0 int32) {
	a := m.M
	var f, n, o, q, r, g, s, t, w, x, c, y, z, k, d, A i
	var e, l j
	_ = w
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1690, 1))) = b(f)
	n = 768
	*H(p.Add(a, v(u(l0))+1688)) = h(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1692, 4))) = f
	e = 0
	*J(p.Add(a, v(u(l0))+104)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = e
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1697, 1))))
	if o != 1 {
		goto a
	}
	q = 0
	*B(p.Add(a, v(u(l0))+1697)) = b(q)
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if r != 1 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 260, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, g, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1804, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+1698)) = b(c)
	*H(p.Add(a, v(u(l0))+1720)) = h(c)
	*I(p.Add(a, v(u(l0))+1708)) = c
	*B(p.Add(a, v(u(l0))+100)) = b(c)
	*I(p.Add(a, v(u(l0))+96)) = c
	l = 0
	*J(p.Add(a, v(u(l0))+88)) = l
	*I(p.Add(a, v(u(l0))+80)) = c
	*J(p.Add(a, v(u(l0))+72)) = l
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 372, 4)))
	k = z << 2
	if k == c {
		goto c
	}
	base.MemoryFill(m, l0+888, i(0), k)
c:
	d = 0
	*B(p.Add(a, v(u(l0))+1701)) = b(d)
	*I(p.Add(a, v(u(l0))+68)) = d
	*I(p.Add(a, v(u(l0))+220)) = d
	A = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 284, 4))) = d
	return
b:
	return
}
func Fn28242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, e, c, f, g, h, l, n, r, s, t i
	var o j
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = 10830956
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	e = d
	for {
		c = l0 + e
		o = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = o
		*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = o
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+580)), 0, 1))) = b(f)
		g = 568
		h = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))) = b(h)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+548)), 0, 1))) = b(h)
		*I(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 4))) = f
		l = e + g
		if l != 9088 {
			e = l
			continue
		}
		break
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9116, 4))) = l3
	*I(p.Add(a, v(u(l0))+v(k[32]))) = 14814388
	*I(p.Add(a, v(u(l0))+v(k[33]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[34]))) = l0 + 9104
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9144, 4))) = l2
	n = 0
	*B(p.Add(a, v(u(l0))+v(k[35]))) = b(n)
	*I(p.Add(a, v(u(l0))+v(k[36]))) = l1
	*I(p.Add(a, v(u(l0))+v(k[37]))) = n
	*J(p.Add(a, v(u(l0))+v(k[38]))) = 0
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	*I(p.Add(a, v(u(l0))+v(k[39]))) = t
	return l0
}
func Fn28542(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, d, q, r, s, e, c, t, w, x, y, z, A, f i
	var B, C, D, E, F, g, h, l, G, H, J, K, L i
	var N j
	_, _ = D, J
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, 275229, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = 0
b:
	e = n
	c = -20
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[40]))), 0, 4)))
	w = *I(p.Add(a, v(u(b))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	g = y | e
	h = c + 4
	if h != 0 {
		e = g
		c = h
		goto c
	}
	l = *I(p.Add(a, v(u(b))+8))
	if l == 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
e:
	m.G0 = b + 16
	return g
a:
	return 0
d:
	A = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if f == 0 {
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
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
f:
	m.ExcPending = 0
	m.G0 = b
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
func Fn28635(m *base.Module, l0 int32) {
	a := m.M
	var k, l, c, b, N, O, P, n, d, o, Q, R, q, r, s, e i
	var t, w, x, y, z, f, g, A, C, D, E, h, F, G, S, T i
	var U, H, j, K, V, W, L, X, Y i
	if l0 == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 0 {
		goto c
	}
	Fn9058(m, k)
	a = m.M
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == 0 {
		goto d
	}
	Fn9058(m, l)
	a = m.M
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if c == 0 {
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if b == 0 {
		e = c
		goto f
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 448, 1))))
	if N != 1 {
		d = b
		goto g
	}
	O = *I(p.Add(a, v(u(b))+444))
	Fn9058(m, O)
	a = m.M
	P = *I(p.Add(a, v(u(l0))+56))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 444, 4))) = 0
	d = n
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 468, 4)))
	if o == 0 {
		r = d
		goto h
	}
	Fn263(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	R = *I(p.Add(a, v(u(l0))+56))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 468, 4))) = 0
	r = q
h:
	Fn9058(m, r)
	a = m.M
	s = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = 0
	e = s
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if t == 0 {
		x = e
		goto j
	}
	Fn9058(m, t)
	a = m.M
	w = *I(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 8))) = 0
	x = w
j:
	Fn9058(m, x)
	a = m.M
	*I(p.Add(a, v(u(l0))+56)) = 0
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if y == 0 {
		goto k
	}
	Fn9058(m, y)
	a = m.M
k:
	if l0 == 0 {
		goto l
	}
	z = l0 + 8
	f = 0
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+f<<3)), 0, 4)))
	if g == 0 {
		goto a
	}
	A = 0
	C = g
n:
	D = A + -1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if E != 0 {
		A = D
		C = E
		goto n
	}
	if D == 0 {
		goto a
	}
	h = g
o:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn9058(m, h)
	a = m.M
	if F != 0 {
		h = F
		goto o
	}
a:
	G = f + 1
	if G != 6 {
		f = G
		goto m
	}
	base.MemoryFill(m, z, i(0), i(48))
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if S == 0 {
		goto p
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn9058(m, T)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+68))
	if U == 0 {
		goto q
	}
	H = 0
	j = H
	K = H
r:
	V = *I(p.Add(a, v(u(l0))+72))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+j)), 0, 4)))
	Fn9058(m, W)
	a = m.M
	L = K + 1
	X = *I(p.Add(a, v(u(l0))+68))
	if u(L) < u(X) {
		j = j + 4
		K = L
		goto r
	}
q:
	Y = *I(p.Add(a, v(u(l0))+72))
	Fn9058(m, Y)
	a = m.M
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 4))) = 0
	Fn9058(m, l0)
	a = m.M
b:
	return
i:
	return
}
func Fn28922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, c, s, t, f, g, w, x, e, h, y, z, A, C, D, E i
	var F, G, H, K, k i
	var d, l, L, n, o, q j
	r = m.G0
	c = r - 64
	m.G0 = c
	s = Fn28892(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch s + -5 {
	case 0:
		goto e
	default:
	case 4, 6, 7:
		goto f
	}
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[H].(func(*base.Module, i, i, i))(m, l1, 836655, 3156)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 1
g:
	m.G0 = c + 64
	return k
b:
	k = 0
	goto g
e:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = q
	y = Fn28897(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn28898(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn65674(m, y, A, l3, l4, c)
	a = m.M
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, u(c)))
	if E != 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l2, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	base.MemoryFill(m, l3, i(0), i(40))
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if w != f {
		goto h
	}
	base.MemoryCopy(m, l3, g+8, i(40))
	goto b
a:
	return 0
h:
	x = *I(p.Add(a, v(u(l0))+16))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	switch x + -7 {
	case 0, 5:
		goto i
	default:
	case 3:
		goto j
	case 4:
		goto k
	}
	base.MemoryFill(m, l3, i(0), i(40))
	*I(p.Add(a, v(u(l3))+32)) = -1
c:
	goto b
i:
	Fn65700(m, l3, d)
	a = m.M
	goto c
j:
	Fn65700(m, l3, d)
	a = m.M
	*I(p.Add(a, v(u(l3))+32)) = 0
	goto c
k:
	*I(p.Add(a, v(u(l3))+32)) = 2
	*I(p.Add(a, v(u(l3))+8)) = 0
	*J(p.Add(a, u(l3))) = 0
	l = 63
	L = j(v(d) >> (uint(l) % 64))
	*B(p.Add(a, v(u(l3))+28)) = b(L)
	n = d >> (uint(l) % 64)
	o = d ^ n - n
	*I(p.Add(a, v(u(l3))+24)) = base.I32_wrap_i64(o) & 16777215
	e = base.I32_wrap_i64(j(v(o) >> 24))
	h = 63
	*I(p.Add(a, v(u(l3))+20)) = e & h
	*I(p.Add(a, v(u(l3))+16)) = i(u(e)>>6) & h
	*I(p.Add(a, v(u(l3))+12)) = i(u(e)>>12) & 1023
	goto c
}
func Fn29902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, r, b, F, c, G, H, I, e, K, L, N, O, s, h, P i
	var Q, R, t, k, S, T, w, l, U, V, x, n, W, X i
	var Y, y, f, Z, aa, o, ab, z, g, ac, ad, q, ae, af, ag, ah d
	var A d
	var B, C j
	E = m.G0
	r = 16
	b = E - r
	m.G0 = b
	F = m.G0
	c = F - r
	m.G0 = c
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(Y)
	*J(p.Add(a, u(c))) = 4614256656552045848
	G = Fn29370(m, c+8, c)
	a = m.M
	if G != 0 {
		o = d(3.141592653589793)
		goto b
	}
	y = d(3.141592653589793)
	f = *D(p.Add(a, u(l0)))
	if base.F64_gt(f, y) == 0 {
		goto h
	}
	Z = Fn11973(m, base.F64_add(f, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(l0))) = base.F64_add(Z, d(-3.141592653589793))
	*J(p.Add(a, v(u(c))+8)) = -4609115380302729960
	H = Fn29370(m, l0, c+8)
	a = m.M
	if H != 0 {
		o = y
		goto b
	}
e:
	m.G0 = c + 16
	I = m.G0
	e = I - 16
	m.G0 = e
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_abs(ab)
	*J(p.Add(a, u(e))) = 4614256656552045848
	K = Fn29370(m, e+8, e)
	a = m.M
	if K != 0 {
		q = d(3.141592653589793)
		goto c
	}
	z = d(3.141592653589793)
	g = *D(p.Add(a, u(l2)))
	if base.F64_gt(g, z) == 0 {
		goto i
	}
	ac = Fn11973(m, base.F64_add(g, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(l2))) = base.F64_add(ac, d(-3.141592653589793))
	*J(p.Add(a, v(u(e))+8)) = -4609115380302729960
	L = Fn29370(m, l2, e+8)
	a = m.M
	if L != 0 {
		q = z
		goto c
	}
f:
	m.G0 = e + 16
	ae = Fn29898(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ae
	O = m.G0
	s = 16
	h = O - s
	m.G0 = h
	P = Fn29441(m, l1, b+8, h+15)
	a = m.M
	m.G0 = h + s
	if P == 0 {
		goto g
	}
	af = Fn29898(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*D(p.Add(a, u(b))) = af
	R = m.G0
	t = 16
	k = R - t
	m.G0 = k
	S = Fn29441(m, l3, b, k+15)
	a = m.M
	m.G0 = k + t
	if S == 0 {
		goto g
	}
	B = 0
	*J(p.Add(a, u(l2))) = B
	*J(p.Add(a, u(l0))) = B
a:
	m.G0 = b + 16
	return
b:
	*D(p.Add(a, u(l0))) = o
	goto e
h:
	if base.F64_lt(f, d(-3.141592653589793)) == 0 {
		goto e
	}
	aa = Fn11973(m, base.F64_add(f, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	o = base.F64_add(aa, d(3.141592653589793))
	goto b
c:
	*D(p.Add(a, u(l2))) = q
	goto f
i:
	if base.F64_lt(g, d(-3.141592653589793)) == 0 {
		goto f
	}
	ad = Fn11973(m, base.F64_add(g, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	q = base.F64_add(ad, d(3.141592653589793))
	goto c
d:
	return
g:
	*J(p.Add(a, v(u(b))+8)) = 4609753056924675352
	T = m.G0
	w = 16
	l = T - w
	m.G0 = l
	U = Fn29441(m, l1, b+8, l+15)
	a = m.M
	m.G0 = l + w
	if U == 0 {
		goto j
	}
	*J(p.Add(a, u(b))) = 4609753056924675352
	V = m.G0
	x = 16
	n = V - x
	m.G0 = n
	W = Fn29441(m, l3, b, n+15)
	a = m.M
	m.G0 = n + x
	if W != 0 {
		C = 0
		*J(p.Add(a, u(l2))) = C
		*J(p.Add(a, u(l0))) = C
		goto a
	}
j:
	if l4 == 0 {
		goto k
	}
	ag = Fn29895(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	*D(p.Add(a, u(l0))) = ag
	*J(p.Add(a, u(l2))) = 4614256656552045848
	goto a
k:
	ah = *D(p.Add(a, u(l0)))
	A = *D(p.Add(a, u(l2)))
	if base.F64_gt(ah, A) == 0 {
		goto a
	}
	*D(p.Add(a, u(l2))) = base.F64_add(A, d(6.283185307179586))
	goto a
}
func Fn30993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, K, L, h, N, k, aD, c, aE, aF, aG, aH, aI, aJ, aK i
	var O, P, Q, R, S, aL, aM, aN, x, aO, d, l, T, n, U, V i
	var W, X, Y, Z, aa, ab, ac, aP, aQ, aR, y, aS, e, o, ad, q i
	var ae, af, ag, ah, ai, aj, ak, al, am, aT, aU, aV, z, aW, f, r i
	var an, s, ao, ap, aq, ar, as, at, au, av, aw, aX, aY, aZ, A, a0 i
	var g, t, ax, w, ay, az, aA, aB i
	var B, C, D, E, F, G, H, a1, a2, a3, a4, a5, a6, a7, a8, a9 j
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo j
	_ = aE
	aC = m.G0
	b = aC - 64
	m.G0 = b
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = E
	*J(p.Add(a, u(b))) = D
	*J(p.Add(a, v(u(b))+24)) = B
	*J(p.Add(a, v(u(b))+8)) = C
	*J(p.Add(a, v(u(b))+48)) = E
	*J(p.Add(a, v(u(b))+40)) = C
	*J(p.Add(a, v(u(b))+32)) = D
	K = b + 24
	L = 16
	h = b + L
	N = 8
	k = b + N
	aD = m.G0
	c = aD - 48
	m.G0 = c
	F = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = H
	*J(p.Add(a, v(u(c))+16)) = F
	*J(p.Add(a, u(c))) = G
	*J(p.Add(a, v(u(c))+32)) = H
	*J(p.Add(a, v(u(c))+24)) = G
	aE = Fn30991(m, c+L, c+N, c, l5)
	a = m.M
	aF = *I(p.Add(a, v(u(b))+4))
	aG = Fn30988(m, l5, aF, base.I32_wrap_i64(j(v(G)>>32)))
	a = m.M
	if aG == 0 {
	} else {
		Fn30989(m, k, b)
		a = m.M
		aH = *I(p.Add(a, v(u(k))+4))
		aI = Fn30988(m, l5, aH, base.I32_wrap_i64(j(v(H)>>32)))
		a = m.M
		if aI == 0 {
		} else {
			Fn30989(m, h, k)
			a = m.M
			aJ = *I(p.Add(a, v(u(h))+4))
			aK = Fn30988(m, l5, aJ, base.I32_wrap_i64(j(v(F)>>32)))
			a = m.M
			if aK == 0 {
			} else {
				Fn30989(m, K, h)
				a = m.M
			}
		}
	}
	m.G0 = c + 48
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	P = base.I32_wrap_i64(j(v(D) >> 32))
	Q = 44
	R = O + Q
	S = P + Q
	aL = Fn29683(m, R, S)
	a = m.M
	if aL == 0 {
		aM = Fn29684(m, R, S)
		a = m.M
		if aM != 0 {
			aN = Fn31003(m, O, P)
			a = m.M
			x = aN
		} else {
			x = 0
		}
	} else {
		x = 1
	}
	if x == 0 {
	} else {
		aO = m.G0
		d = aO - 176
		m.G0 = d
		l = *I(p.Add(a, v(u(l4))+4))
		T = d + 168
		n = *I(p.Add(a, v(u(l3))+4))
		U = n + 16
		a1 = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = a1
		a2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = a2
		V = n + 24
		base.MemoryCopy(m, d+8, V, i(144))
		W = l + 16
		a3 = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
		*J(p.Add(a, u(U))) = a3
		a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
		*J(p.Add(a, v(u(n))+8)) = a4
		X = l + 24
		base.MemoryCopy(m, V, X, i(144))
		a5 = *J(p.Add(a, u(T)))
		*J(p.Add(a, u(W))) = a5
		a6 = *J(p.Add(a, v(u(d))+160))
		*J(p.Add(a, v(u(l))+8)) = a6
		base.MemoryCopy(m, X, d+8, i(144))
		m.G0 = d + 176
		Y = *I(p.Add(a, v(u(l3))+4))
		Z = base.I32_wrap_i64(j(v(C) >> 32))
		aa = 44
		ab = Y + aa
		ac = Z + aa
		aP = Fn29683(m, ab, ac)
		a = m.M
		if aP == 0 {
			aQ = Fn29684(m, ab, ac)
			a = m.M
			if aQ != 0 {
				aR = Fn31003(m, Y, Z)
				a = m.M
				y = aR
			} else {
				y = 0
			}
		} else {
			y = 1
		}
		if y == 0 {
		} else {
			aS = m.G0
			e = aS - 176
			m.G0 = e
			o = *I(p.Add(a, v(u(l3))+4))
			ad = e + 168
			q = *I(p.Add(a, v(u(l2))+4))
			ae = q + 16
			a7 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = a7
			a8 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = a8
			af = q + 24
			base.MemoryCopy(m, e+8, af, i(144))
			ag = o + 16
			a9 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
			*J(p.Add(a, u(ae))) = a9
			ba = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			*J(p.Add(a, v(u(q))+8)) = ba
			ah = o + 24
			base.MemoryCopy(m, af, ah, i(144))
			bb = *J(p.Add(a, u(ad)))
			*J(p.Add(a, u(ag))) = bb
			bc = *J(p.Add(a, v(u(e))+160))
			*J(p.Add(a, v(u(o))+8)) = bc
			base.MemoryCopy(m, ah, e+8, i(144))
			m.G0 = e + 176
			ai = *I(p.Add(a, v(u(l2))+4))
			aj = base.I32_wrap_i64(j(v(E) >> 32))
			ak = 44
			al = ai + ak
			am = aj + ak
			aT = Fn29683(m, al, am)
			a = m.M
			if aT == 0 {
				aU = Fn29684(m, al, am)
				a = m.M
				if aU != 0 {
					aV = Fn31003(m, ai, aj)
					a = m.M
					z = aV
				} else {
					z = 0
				}
			} else {
				z = 1
			}
			if z == 0 {
			} else {
				aW = m.G0
				f = aW - 176
				m.G0 = f
				r = *I(p.Add(a, v(u(l2))+4))
				an = f + 168
				s = *I(p.Add(a, v(u(l1))+4))
				ao = s + 16
				bd = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = bd
				be = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = be
				ap = s + 24
				base.MemoryCopy(m, f+8, ap, i(144))
				aq = r + 16
				bf = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
				*J(p.Add(a, u(ao))) = bf
				bg = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
				*J(p.Add(a, v(u(s))+8)) = bg
				ar = r + 24
				base.MemoryCopy(m, ap, ar, i(144))
				bh = *J(p.Add(a, u(an)))
				*J(p.Add(a, u(aq))) = bh
				bi = *J(p.Add(a, v(u(f))+160))
				*J(p.Add(a, v(u(r))+8)) = bi
				base.MemoryCopy(m, ar, f+8, i(144))
				m.G0 = f + 176
				as = *I(p.Add(a, v(u(l1))+4))
				at = base.I32_wrap_i64(j(v(B) >> 32))
				au = 44
				av = as + au
				aw = at + au
				aX = Fn29683(m, av, aw)
				a = m.M
				if aX == 0 {
					aY = Fn29684(m, av, aw)
					a = m.M
					if aY != 0 {
						aZ = Fn31003(m, as, at)
						a = m.M
						A = aZ
					} else {
						A = 0
					}
				} else {
					A = 1
				}
				if A == 0 {
				} else {
					a0 = m.G0
					g = a0 - 176
					m.G0 = g
					t = *I(p.Add(a, v(u(l1))+4))
					ax = g + 168
					w = *I(p.Add(a, v(u(l0))+4))
					ay = w + 16
					bj = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = bj
					bk = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = bk
					az = w + 24
					base.MemoryCopy(m, g+8, az, i(144))
					aA = t + 16
					bl = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
					*J(p.Add(a, u(ay))) = bl
					bm = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
					*J(p.Add(a, v(u(w))+8)) = bm
					aB = t + 24
					base.MemoryCopy(m, az, aB, i(144))
					bn = *J(p.Add(a, u(ax)))
					*J(p.Add(a, u(aA))) = bn
					bo = *J(p.Add(a, v(u(g))+160))
					*J(p.Add(a, v(u(t))+8)) = bo
					base.MemoryCopy(m, aB, g+8, i(144))
					m.G0 = g + 176
				}
			}
		}
	}
	m.G0 = b + 64
	return
}
func Fn31484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn31489(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn31489(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn31656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn31704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, o, q, ab, ac, r, s, t, ad, ae, w, x, y, z, A i
	var B, af, ag, ah, ai, f, C, D, E, F, G, aj, ak, H, K, L i
	var N, O, P, al, am, an, ao, g, d, ap, h, aq, ar, e, Q, R i
	var S, as, T, U, V, W, at, X, Y, au, c, av, aw, k, ax, ay i
	var az, aA, aB, aC, aD, aE, l, n, aF, Z i
	var aG, aH, aI j
	_, _ = ax, aC
	aa = m.G0
	b = aa - 32
	m.G0 = b
	o = b + 24
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = ab + ac
	s = base.I32_div_u_s(r, i(170))
	t = q + s<<2
	ad = *I(p.Add(a, v(u(l0))+8))
	if ad != q {
		goto b
	}
	w = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = w
	*I(p.Add(a, u(o))) = t
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(b))+16)) = aG
	x = b + 16
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y != z {
		goto d
	}
	f = 0
e:
	if f < 1 {
		goto f
	}
	C = b + 16
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+16))
	F = base.I32_div_u_s(E, i(170))
	G = D + F<<2
	aj = *I(p.Add(a, v(u(l0))+8))
	if aj != D {
		goto g
	}
	H = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = H
	*I(p.Add(a, u(C))) = G
	aH = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = aH
	K = b + 8
	L = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if L != N {
		goto i
	}
	g = 0
j:
	aI = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = aI
	d = b + 8
	if g == 0 {
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = *I(p.Add(a, u(d)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ar = base.I32_div_s(ap-aq, i(24))
	e = ar + g
	if e < 1 {
		goto l
	}
	Q = 170
	R = base.I32_div_u_s(e, Q)
	S = h + R<<2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	X = as + (e-R*Q)*24
	Y = S
m:
	*I(p.Add(a, v(u(d))+4)) = X
	*I(p.Add(a, u(d))) = Y
k:
	au = *I(p.Add(a, v(u(b))+12))
	c = au
a:
	av = *I(p.Add(a, v(u(b))+28))
	if c != av {
		goto n
	}
	aw = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aw - f
o:
	k = Fn31789(m, l0)
	a = m.M
	ax = base.B2i32(1 < u(k))
	if 1 < u(k) {
		goto p
	}
q:
	if 1 < u(k) {
		goto o
	}
f:
	m.G0 = b + 32
	return
b:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = ae + (r-s*170)*24
	goto c
d:
	A = *I(p.Add(a, u(x)))
	B = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ag = base.I32_div_s(y-af, i(24))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ai = base.I32_div_s(z-ah, i(-24))
	f = (A-B)>>2*170 + ag + ai
	goto e
g:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = ak + (E-F*170)*24
	goto h
i:
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, u(K)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	am = base.I32_div_s(L-al, i(24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ao = base.I32_div_s(N-an, i(-24))
	g = (O-P)>>2*170 + am + ao
	goto j
l:
	T = 169 - e
	U = 170
	V = base.I32_div_u_s(T, U)
	W = h - V<<2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = (V*U-T)*24 + at + 4056
	Y = W
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto r
	}
	aE = *I(p.Add(a, v(u(b))+12))
	l = aE + 24
	*I(p.Add(a, v(u(b))+12)) = l
	n = *I(p.Add(a, v(u(b))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l-aF != 4080 {
		c = l
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = n + 4
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = Z
	c = Z
	goto a
p:
	ay = *I(p.Add(a, v(u(l0))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+-4)), 0, 4)))
	Fn9018(m, az, 4080)
	a = m.M
	Fn31790(m, l0)
	a = m.M
	goto q
r:
	return
}
func Fn31991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn31996(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn31996(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn32080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn32482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn32487(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn32487(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn32570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn32629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn32634(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn32634(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn32715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn33025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aC, b, K, L, h, N, k, aD, c, aE, aF, aG, aH, aI, aJ, aK i
	var O, P, Q, R, S, aL, aM, aN, x, aO, d, l, T, n, U, V i
	var W, X, Y, Z, aa, ab, ac, aP, aQ, aR, y, aS, e, o, ad, q i
	var ae, af, ag, ah, ai, aj, ak, al, am, aT, aU, aV, z, aW, f, r i
	var an, s, ao, ap, aq, ar, as, at, au, av, aw, aX, aY, aZ, A, a0 i
	var g, t, ax, w, ay, az, aA, aB i
	var B, C, D, E, F, G, H, a1, a2, a3, a4, a5, a6, a7, a8, a9 j
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo j
	_ = aE
	aC = m.G0
	b = aC - 64
	m.G0 = b
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = E
	*J(p.Add(a, u(b))) = D
	*J(p.Add(a, v(u(b))+24)) = B
	*J(p.Add(a, v(u(b))+8)) = C
	*J(p.Add(a, v(u(b))+48)) = E
	*J(p.Add(a, v(u(b))+40)) = C
	*J(p.Add(a, v(u(b))+32)) = D
	K = b + 24
	L = 16
	h = b + L
	N = 8
	k = b + N
	aD = m.G0
	c = aD - 48
	m.G0 = c
	F = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = H
	*J(p.Add(a, v(u(c))+16)) = F
	*J(p.Add(a, u(c))) = G
	*J(p.Add(a, v(u(c))+32)) = H
	*J(p.Add(a, v(u(c))+24)) = G
	aE = Fn33023(m, c+L, c+N, c, l5)
	a = m.M
	aF = *I(p.Add(a, v(u(b))+4))
	aG = Fn33020(m, l5, aF, base.I32_wrap_i64(j(v(G)>>32)))
	a = m.M
	if aG == 0 {
	} else {
		Fn33021(m, k, b)
		a = m.M
		aH = *I(p.Add(a, v(u(k))+4))
		aI = Fn33020(m, l5, aH, base.I32_wrap_i64(j(v(H)>>32)))
		a = m.M
		if aI == 0 {
		} else {
			Fn33021(m, h, k)
			a = m.M
			aJ = *I(p.Add(a, v(u(h))+4))
			aK = Fn33020(m, l5, aJ, base.I32_wrap_i64(j(v(F)>>32)))
			a = m.M
			if aK == 0 {
			} else {
				Fn33021(m, K, h)
				a = m.M
			}
		}
	}
	m.G0 = c + 48
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	P = base.I32_wrap_i64(j(v(D) >> 32))
	Q = 44
	R = O + Q
	S = P + Q
	aL = Fn29683(m, R, S)
	a = m.M
	if aL == 0 {
		aM = Fn29684(m, R, S)
		a = m.M
		if aM != 0 {
			aN = Fn33035(m, O, P)
			a = m.M
			x = aN
		} else {
			x = 0
		}
	} else {
		x = 1
	}
	if x == 0 {
	} else {
		aO = m.G0
		d = aO - 176
		m.G0 = d
		l = *I(p.Add(a, v(u(l4))+4))
		T = d + 168
		n = *I(p.Add(a, v(u(l3))+4))
		U = n + 16
		a1 = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = a1
		a2 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = a2
		V = n + 24
		base.MemoryCopy(m, d+8, V, i(144))
		W = l + 16
		a3 = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
		*J(p.Add(a, u(U))) = a3
		a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
		*J(p.Add(a, v(u(n))+8)) = a4
		X = l + 24
		base.MemoryCopy(m, V, X, i(144))
		a5 = *J(p.Add(a, u(T)))
		*J(p.Add(a, u(W))) = a5
		a6 = *J(p.Add(a, v(u(d))+160))
		*J(p.Add(a, v(u(l))+8)) = a6
		base.MemoryCopy(m, X, d+8, i(144))
		m.G0 = d + 176
		Y = *I(p.Add(a, v(u(l3))+4))
		Z = base.I32_wrap_i64(j(v(C) >> 32))
		aa = 44
		ab = Y + aa
		ac = Z + aa
		aP = Fn29683(m, ab, ac)
		a = m.M
		if aP == 0 {
			aQ = Fn29684(m, ab, ac)
			a = m.M
			if aQ != 0 {
				aR = Fn33035(m, Y, Z)
				a = m.M
				y = aR
			} else {
				y = 0
			}
		} else {
			y = 1
		}
		if y == 0 {
		} else {
			aS = m.G0
			e = aS - 176
			m.G0 = e
			o = *I(p.Add(a, v(u(l3))+4))
			ad = e + 168
			q = *I(p.Add(a, v(u(l2))+4))
			ae = q + 16
			a7 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = a7
			a8 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = a8
			af = q + 24
			base.MemoryCopy(m, e+8, af, i(144))
			ag = o + 16
			a9 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
			*J(p.Add(a, u(ae))) = a9
			ba = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			*J(p.Add(a, v(u(q))+8)) = ba
			ah = o + 24
			base.MemoryCopy(m, af, ah, i(144))
			bb = *J(p.Add(a, u(ad)))
			*J(p.Add(a, u(ag))) = bb
			bc = *J(p.Add(a, v(u(e))+160))
			*J(p.Add(a, v(u(o))+8)) = bc
			base.MemoryCopy(m, ah, e+8, i(144))
			m.G0 = e + 176
			ai = *I(p.Add(a, v(u(l2))+4))
			aj = base.I32_wrap_i64(j(v(E) >> 32))
			ak = 44
			al = ai + ak
			am = aj + ak
			aT = Fn29683(m, al, am)
			a = m.M
			if aT == 0 {
				aU = Fn29684(m, al, am)
				a = m.M
				if aU != 0 {
					aV = Fn33035(m, ai, aj)
					a = m.M
					z = aV
				} else {
					z = 0
				}
			} else {
				z = 1
			}
			if z == 0 {
			} else {
				aW = m.G0
				f = aW - 176
				m.G0 = f
				r = *I(p.Add(a, v(u(l2))+4))
				an = f + 168
				s = *I(p.Add(a, v(u(l1))+4))
				ao = s + 16
				bd = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = bd
				be = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = be
				ap = s + 24
				base.MemoryCopy(m, f+8, ap, i(144))
				aq = r + 16
				bf = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
				*J(p.Add(a, u(ao))) = bf
				bg = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
				*J(p.Add(a, v(u(s))+8)) = bg
				ar = r + 24
				base.MemoryCopy(m, ap, ar, i(144))
				bh = *J(p.Add(a, u(an)))
				*J(p.Add(a, u(aq))) = bh
				bi = *J(p.Add(a, v(u(f))+160))
				*J(p.Add(a, v(u(r))+8)) = bi
				base.MemoryCopy(m, ar, f+8, i(144))
				m.G0 = f + 176
				as = *I(p.Add(a, v(u(l1))+4))
				at = base.I32_wrap_i64(j(v(B) >> 32))
				au = 44
				av = as + au
				aw = at + au
				aX = Fn29683(m, av, aw)
				a = m.M
				if aX == 0 {
					aY = Fn29684(m, av, aw)
					a = m.M
					if aY != 0 {
						aZ = Fn33035(m, as, at)
						a = m.M
						A = aZ
					} else {
						A = 0
					}
				} else {
					A = 1
				}
				if A == 0 {
				} else {
					a0 = m.G0
					g = a0 - 176
					m.G0 = g
					t = *I(p.Add(a, v(u(l1))+4))
					ax = g + 168
					w = *I(p.Add(a, v(u(l0))+4))
					ay = w + 16
					bj = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = bj
					bk = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = bk
					az = w + 24
					base.MemoryCopy(m, g+8, az, i(144))
					aA = t + 16
					bl = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
					*J(p.Add(a, u(ay))) = bl
					bm = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
					*J(p.Add(a, v(u(w))+8)) = bm
					aB = t + 24
					base.MemoryCopy(m, az, aB, i(144))
					bn = *J(p.Add(a, u(ax)))
					*J(p.Add(a, u(aA))) = bn
					bo = *J(p.Add(a, v(u(g))+160))
					*J(p.Add(a, v(u(t))+8)) = bo
					base.MemoryCopy(m, aB, g+8, i(144))
					m.G0 = g + 176
				}
			}
		}
	}
	m.G0 = b + 64
	return
}
func Fn33425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn33430(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn33430(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn33576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, U, b, e, V, W, X, Y, Z, aa, w, A, C, ab, E, x i
	var f, c, y, h, F, G, H, K, k, l, ac, ad, n, o, q, L i
	var ae, af, N, ag, ah, O, r, P, ai, Q, s i
	var aj, R, S, ak, al j
	var g, T, t d
	z = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = aj
	R = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = R
	*J(p.Add(a, v(u(b))+24)) = R
	*I(p.Add(a, v(u(b))+8)) = z
	S = 0
	*J(p.Add(a, u(b))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = S
	*I(p.Add(a, v(u(b))+16)) = 10841392
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ak
	e = z
f:
	if u(e) < 2 {
		goto g
	}
	V = *I(p.Add(a, v(u(b))+40))
	if V != 0 {
		goto h
	}
	P = 0
i:
	ai = m.G0
	Q = 16
	s = ai - Q
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b
	Fn33451(m, s+12)
	a = m.M
	m.G0 = s + Q
	m.G0 = b + 64
	return P
b:
	ag = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = m.G0
	O = 16
	r = ah - O
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b
	Fn33451(m, r+12)
	a = m.M
	m.G0 = r + O
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	return 0
h:
	Fn33327(m, b, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	w = Fn33593(m, l0, b)
	a = m.M
	if w < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, u(b)))
	ab = base.I32_div_s(A-C, i(80))
	E = 0
	x = A
	f = C
	c = ab
	g = d(0)
	y = E
	h = E
j:
	F = base.I32_div_s(x-f, i(80))
	if u(F) <= u(h) {
		goto d
	}
	G = f + y
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+24)), 0, 4)))
	if w < H {
		goto d
	}
	if H != w {
		n = x
		o = f
		q = c
		t = g
		goto a
	}
	K = Fn33594(m, l0, G)
	a = m.M
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, v(u(b))+4))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if ac != 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
	T = *D(p.Add(a, v(u(K))+48))
	ad = base.I32_div_s(l-k, i(80))
	if c == ad {
		goto k
	}
	if base.F64_lt(T, g) == 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
k:
	n = l
	o = k
	q = h
	t = T
a:
	x = n
	f = o
	c = q
	g = t
	y = y + 80
	h = h + 1
	goto j
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn33585(m, b, l3, l3+40+e*104, W, e, l4, X, Y, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = e + 1
	goto f
e:
	P = N
	goto i
c:
	N = 0
	goto e
d:
	if c == F {
		goto c
	}
	L = f + c*80
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = af
	N = 1
	goto e
}
func Fn33591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn33632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, o, q, ab, ac, r, s, t, ad, ae, w, x, y, z, A i
	var B, af, ag, ah, ai, f, C, D, E, F, G, aj, ak, H, K, L i
	var N, O, P, al, am, an, ao, g, d, ap, h, aq, ar, e, Q, R i
	var S, as, T, U, V, W, at, X, Y, au, c, av, aw, k, ax, ay i
	var az, aA, aB, aC, aD, aE, l, n, aF, Z i
	var aG, aH, aI j
	_, _ = ax, aC
	aa = m.G0
	b = aa - 32
	m.G0 = b
	o = b + 24
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = ab + ac
	s = base.I32_div_u_s(r, i(170))
	t = q + s<<2
	ad = *I(p.Add(a, v(u(l0))+8))
	if ad != q {
		goto b
	}
	w = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = w
	*I(p.Add(a, u(o))) = t
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(b))+16)) = aG
	x = b + 16
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y != z {
		goto d
	}
	f = 0
e:
	if f < 1 {
		goto f
	}
	C = b + 16
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, v(u(l0))+16))
	F = base.I32_div_u_s(E, i(170))
	G = D + F<<2
	aj = *I(p.Add(a, v(u(l0))+8))
	if aj != D {
		goto g
	}
	H = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = H
	*I(p.Add(a, u(C))) = G
	aH = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = aH
	K = b + 8
	L = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if L != N {
		goto i
	}
	g = 0
j:
	aI = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = aI
	d = b + 8
	if g == 0 {
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = *I(p.Add(a, u(d)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ar = base.I32_div_s(ap-aq, i(24))
	e = ar + g
	if e < 1 {
		goto l
	}
	Q = 170
	R = base.I32_div_u_s(e, Q)
	S = h + R<<2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	X = as + (e-R*Q)*24
	Y = S
m:
	*I(p.Add(a, v(u(d))+4)) = X
	*I(p.Add(a, u(d))) = Y
k:
	au = *I(p.Add(a, v(u(b))+12))
	c = au
a:
	av = *I(p.Add(a, v(u(b))+28))
	if c != av {
		goto n
	}
	aw = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aw - f
o:
	k = Fn33704(m, l0)
	a = m.M
	ax = base.B2i32(1 < u(k))
	if 1 < u(k) {
		goto p
	}
q:
	if 1 < u(k) {
		goto o
	}
f:
	m.G0 = b + 32
	return
b:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = ae + (r-s*170)*24
	goto c
d:
	A = *I(p.Add(a, u(x)))
	B = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ag = base.I32_div_s(y-af, i(24))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ai = base.I32_div_s(z-ah, i(-24))
	f = (A-B)>>2*170 + ag + ai
	goto e
g:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = ak + (E-F*170)*24
	goto h
i:
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, u(K)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	am = base.I32_div_s(L-al, i(24))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ao = base.I32_div_s(N-an, i(-24))
	g = (O-P)>>2*170 + am + ao
	goto j
l:
	T = 169 - e
	U = 170
	V = base.I32_div_u_s(T, U)
	W = h - V<<2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = (V*U-T)*24 + at + 4056
	Y = W
	goto m
n:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto r
	}
	aE = *I(p.Add(a, v(u(b))+12))
	l = aE + 24
	*I(p.Add(a, v(u(b))+12)) = l
	n = *I(p.Add(a, v(u(b))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l-aF != 4080 {
		c = l
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = n + 4
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = Z
	c = Z
	goto a
p:
	ay = *I(p.Add(a, v(u(l0))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+-4)), 0, 4)))
	Fn9018(m, az, 4080)
	a = m.M
	Fn33705(m, l0)
	a = m.M
	goto q
r:
	return
}
func Fn33808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, y, n, e, f, z, o, g, A, B, q, h, C, E, r i
	var j, F, k, G, l, H, s, t, c i
	var I, K, L, N, O, P, Q, R, w, S d
	x = m.G0
	b = x - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 0
	*J(p.Add(a, v(u(b))+48)) = 4614256656552045848
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+40)) = I
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+32)) = K
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+24)) = L
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = N
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = O
	y = m.G0
	n = 16
	e = y - n
	m.G0 = e
	P = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(P, Q)
	Fn29844(m, e+8)
	a = m.M
	R = *D(p.Add(a, v(u(e))+8))
	m.G0 = e + n
	*D(p.Add(a, u(b))) = R
	f = 0
	z = m.G0
	o = 16
	g = z - o
	m.G0 = g
	A = Fn29441(m, b, b+56, g+15)
	a = m.M
	m.G0 = g + o
	if A != 0 {
		c = f
	} else {
		B = m.G0
		q = 16
		h = B - q
		m.G0 = h
		C = Fn29441(m, b, b+48, h+15)
		a = m.M
		m.G0 = h + q
		if C != 0 {
			c = f
		} else {
			E = m.G0
			r = 16
			j = E - r
			m.G0 = j
			F = Fn29441(m, b+8, b+32, j+15)
			a = m.M
			m.G0 = j + r
			if F != 0 {
				c = f
			} else {
				k = 16
				G = m.G0
				l = G - k
				m.G0 = l
				H = Fn29441(m, b+8, b+k, l+15)
				a = m.M
				m.G0 = l + k
				if H != 0 {
					c = f
				} else {
					w = *D(p.Add(a, u(b)))
					S = *D(p.Add(a, v(u(b))+8))
					if base.F64_ge(S, d(0)) == 0 {
						if base.F64_gt(w, d(0)) != 0 {
							t = -1
						} else {
							t = 1
						}
						c = t
					} else {
						if base.F64_lt(w, d(0)) != 0 {
							s = -1
						} else {
							s = 1
						}
						c = s
					}
				}
			}
		}
	}
	m.G0 = b + 64
	return c
}
func Fn33941(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn33946(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn33946(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn34023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, U, b, e, V, W, X, Y, Z, aa, w, A, C, ab, E, x i
	var f, c, y, h, F, G, H, K, k, l, ac, ad, n, o, q, L i
	var ae, af, N, ag, ah, O, r, P, ai, Q, s i
	var aj, R, S, ak, al j
	var g, T, t d
	z = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = aj
	R = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = R
	*J(p.Add(a, v(u(b))+24)) = R
	*I(p.Add(a, v(u(b))+8)) = z
	S = 0
	*J(p.Add(a, u(b))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = S
	*I(p.Add(a, v(u(b))+16)) = 10841392
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ak
	e = z
f:
	if u(e) < 2 {
		goto g
	}
	V = *I(p.Add(a, v(u(b))+40))
	if V != 0 {
		goto h
	}
	P = 0
i:
	ai = m.G0
	Q = 16
	s = ai - Q
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b
	Fn33451(m, s+12)
	a = m.M
	m.G0 = s + Q
	m.G0 = b + 64
	return P
b:
	ag = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = m.G0
	O = 16
	r = ah - O
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b
	Fn33451(m, r+12)
	a = m.M
	m.G0 = r + O
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	return 0
h:
	Fn33327(m, b, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	w = Fn34032(m, l0, b)
	a = m.M
	if w < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, u(b)))
	ab = base.I32_div_s(A-C, i(80))
	E = 0
	x = A
	f = C
	c = ab
	g = d(0)
	y = E
	h = E
j:
	F = base.I32_div_s(x-f, i(80))
	if u(F) <= u(h) {
		goto d
	}
	G = f + y
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+24)), 0, 4)))
	if w < H {
		goto d
	}
	if H != w {
		n = x
		o = f
		q = c
		t = g
		goto a
	}
	K = Fn34033(m, l0, G)
	a = m.M
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, v(u(b))+4))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if ac != 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
	T = *D(p.Add(a, v(u(K))+48))
	ad = base.I32_div_s(l-k, i(80))
	if c == ad {
		goto k
	}
	if base.F64_lt(T, g) == 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
k:
	n = l
	o = k
	q = h
	t = T
a:
	x = n
	f = o
	c = q
	g = t
	y = y + 80
	h = h + 1
	goto j
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn34027(m, b, l3, l3+40+e*104, W, e, l4, X, Y, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = e + 1
	goto f
e:
	P = N
	goto i
c:
	N = 0
	goto e
d:
	if c == F {
		goto c
	}
	L = f + c*80
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = af
	N = 1
	goto e
}
func Fn34030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn34466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn34471(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn34471(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn34547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, U, b, e, V, W, X, Y, Z, aa, w, A, C, ab, E, x i
	var f, c, y, h, F, G, H, K, k, l, ac, ad, n, o, q, L i
	var ae, af, N, ag, ah, O, r, P, ai, Q, s i
	var aj, R, S, ak, al j
	var g, T, t d
	z = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = aj
	R = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = R
	*J(p.Add(a, v(u(b))+24)) = R
	*I(p.Add(a, v(u(b))+8)) = z
	S = 0
	*J(p.Add(a, u(b))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = S
	*I(p.Add(a, v(u(b))+16)) = 10841392
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ak
	e = z
f:
	if u(e) < 2 {
		goto g
	}
	V = *I(p.Add(a, v(u(b))+40))
	if V != 0 {
		goto h
	}
	P = 0
i:
	ai = m.G0
	Q = 16
	s = ai - Q
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b
	Fn33451(m, s+12)
	a = m.M
	m.G0 = s + Q
	m.G0 = b + 64
	return P
b:
	ag = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = m.G0
	O = 16
	r = ah - O
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b
	Fn33451(m, r+12)
	a = m.M
	m.G0 = r + O
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	return 0
h:
	Fn33327(m, b, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	w = Fn34556(m, l0, b)
	a = m.M
	if w < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, u(b)))
	ab = base.I32_div_s(A-C, i(80))
	E = 0
	x = A
	f = C
	c = ab
	g = d(0)
	y = E
	h = E
j:
	F = base.I32_div_s(x-f, i(80))
	if u(F) <= u(h) {
		goto d
	}
	G = f + y
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+24)), 0, 4)))
	if w < H {
		goto d
	}
	if H != w {
		n = x
		o = f
		q = c
		t = g
		goto a
	}
	K = Fn34557(m, l0, G)
	a = m.M
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, v(u(b))+4))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if ac != 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
	T = *D(p.Add(a, v(u(K))+48))
	ad = base.I32_div_s(l-k, i(80))
	if c == ad {
		goto k
	}
	if base.F64_lt(T, g) == 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
k:
	n = l
	o = k
	q = h
	t = T
a:
	x = n
	f = o
	c = q
	g = t
	y = y + 80
	h = h + 1
	goto j
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn34551(m, b, l3, l3+40+e*104, W, e, l4, X, Y, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = e + 1
	goto f
e:
	P = N
	goto i
c:
	N = 0
	goto e
d:
	if c == F {
		goto c
	}
	L = f + c*80
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = af
	N = 1
	goto e
}
func Fn34554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn34613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn34618(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn34618(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn34692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, U, b, e, V, W, X, Y, Z, aa, w, A, C, ab, E, x i
	var f, c, y, h, F, G, H, K, k, l, ac, ad, n, o, q, L i
	var ae, af, N, ag, ah, O, r, P, ai, Q, s i
	var aj, R, S, ak, al j
	var g, T, t d
	z = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = aj
	R = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = R
	*J(p.Add(a, v(u(b))+24)) = R
	*I(p.Add(a, v(u(b))+8)) = z
	S = 0
	*J(p.Add(a, u(b))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = S
	*I(p.Add(a, v(u(b))+16)) = 10841392
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = ak
	e = z
f:
	if u(e) < 2 {
		goto g
	}
	V = *I(p.Add(a, v(u(b))+40))
	if V != 0 {
		goto h
	}
	P = 0
i:
	ai = m.G0
	Q = 16
	s = ai - Q
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b
	Fn33451(m, s+12)
	a = m.M
	m.G0 = s + Q
	m.G0 = b + 64
	return P
b:
	ag = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = m.G0
	O = 16
	r = ah - O
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b
	Fn33451(m, r+12)
	a = m.M
	m.G0 = r + O
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	return 0
h:
	Fn33327(m, b, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	w = Fn34701(m, l0, b)
	a = m.M
	if w < 1 {
		goto c
	}
	A = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, u(b)))
	ab = base.I32_div_s(A-C, i(80))
	E = 0
	x = A
	f = C
	c = ab
	g = d(0)
	y = E
	h = E
j:
	F = base.I32_div_s(x-f, i(80))
	if u(F) <= u(h) {
		goto d
	}
	G = f + y
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+24)), 0, 4)))
	if w < H {
		goto d
	}
	if H != w {
		n = x
		o = f
		q = c
		t = g
		goto a
	}
	K = Fn34702(m, l0, G)
	a = m.M
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, v(u(b))+4))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 101, 1))))
	if ac != 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
	T = *D(p.Add(a, v(u(K))+48))
	ad = base.I32_div_s(l-k, i(80))
	if c == ad {
		goto k
	}
	if base.F64_lt(T, g) == 0 {
		n = l
		o = k
		q = c
		t = g
		goto a
	}
k:
	n = l
	o = k
	q = h
	t = T
a:
	x = n
	f = o
	c = q
	g = t
	y = y + 80
	h = h + 1
	goto j
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn34696(m, b, l3, l3+40+e*104, W, e, l4, X, Y, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = e + 1
	goto f
e:
	P = N
	goto i
c:
	N = 0
	goto e
d:
	if c == F {
		goto c
	}
	L = f + c*80
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = af
	N = 1
	goto e
}
func Fn34699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, F, c, e, f, s, G, J, t, K, L, w, g, l, x, N i
	var O, y, P, n, Q, z, A, C, j, o, R, E, S, q, r i
	var T, U d
	k = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(k)
	*H(p.Add(a, v(u(c))+12)) = h(k)
	e = k
	f = l1 + 100
e:
	if e != 2 {
		goto f
	}
	s = i(*B(p.Add(a, v(u(c))+12)))
	G = i(*B(p.Add(a, v(u(c))+13)))
	if s != G {
		goto g
	}
	J = i(*B(p.Add(a, v(u(c))+14)))
	if J == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	t = 1
	K = i(*B(p.Add(a, v(u(c))+15)))
	if K != t {
		goto c
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	U = *D(p.Add(a, v(u(l1))+88))
	if base.F64_lt(T, U) != 0 {
		q = t
		goto a
	}
	r = 1
d:
	m.G0 = c + 16
	return r
c:
	r = 1
	goto d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	goto c
h:
	E = 1
	S = i(*B(p.Add(a, v(u(c))+15)))
	if S != E {
		r = 0
		goto d
	}
	q = E
	goto a
g:
	q = s ^ 1
	goto a
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if w == -1 {
		goto i
	}
	g = w
j:
	if g != -1 {
		goto k
	}
	o = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14+e)), 0, 1))) = b(o)
	R = o & base.B2i32(g == l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(R)
	e = e + 1
	f = f + 104
	goto e
i:
	g = L
	goto j
k:
	l = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = O + g
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(u(y)>>2)&1073741820)), 0, 4)))
	n = P + y&15*248
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if 0 < Q {
		j = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == 2 {
		j = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	if A == 2 {
		j = l
		goto b
	}
	C = 4
	j = base.B2i32(z == C) | base.B2i32(A == C)
b:
	o = j
	goto l
}
func Fn36202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn36207(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn36207(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn36293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn36298(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn36298(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn36334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn36339(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn36339(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn36376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn36381(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn36381(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn36467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn36472(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn36472(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn36508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, e, c, q, d, aD, z, aE, aF, A, B, C, aG, D, aH, aI i
	var E, aJ, aK, F, G, H, K, L, r, N, aL, O, P, s, Q, R i
	var aM, t, aN, aO, aP, S, n, T, U, V, W, X, h, Y, Z, aa i
	var f, ab, aQ, ac, b, aR, k, aS, ad, aT, aU, ae, af, ag, aV, ah i
	var aW, aX, ai, aY, aZ, aj, ak, al, am, an, w, ao, a0, ap, aq, x i
	var ar, as, a1, y, a2, a3, a4, at, o, au, av, aw, ax, ay, l, az i
	var aA, aB, g, a5 i
	var a6, a7, a8, a9, ba, bb j
	aC = m.G0
	e = aC - 32
	m.G0 = e
	if l0 == l1 {
		goto c
	}
	c = l0
	q = l0 + -20
d:
	d = c + 20
	if d == l1 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = 4
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aF = Fn29684(m, aD+z, aE+z)
	a = m.M
	A = *I(p.Add(a, v(u(c))+16))
	B = *I(p.Add(a, v(u(d))+16))
	if aF != 0 {
		goto e
	}
	C = 4
	aG = Fn29683(m, B+C, A+C)
	a = m.M
	f = aG
a:
	if f == 0 {
		goto f
	}
	ab = e + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aQ
	ac = e + 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = a6
	a7 = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a7
	b = q
g:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = aR
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = a9
	k = e + 8
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ad = 4
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	aU = Fn29684(m, aS+ad, aT+ad)
	a = m.M
	ae = *I(p.Add(a, v(u(b))+16))
	af = *I(p.Add(a, v(u(k))+16))
	if aU != 0 {
		goto h
	}
	ag = 4
	aV = Fn29683(m, af+ag, ae+ag)
	a = m.M
	g = aV
b:
	if g != 0 {
		b = b + -20
		goto g
	}
	ba = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ba
	a5 = *I(p.Add(a, u(ab)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = a5
	bb = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bb
f:
	c = d
	q = q + 20
	goto d
c:
	m.G0 = e + 32
	return
e:
	D = 24
	aH = Fn29687(m, B+D, A+D)
	a = m.M
	if aH == 0 {
		aI = *I(p.Add(a, v(u(d))+16))
		E = 24
		aJ = *I(p.Add(a, v(u(c))+16))
		aK = Fn29606(m, aI+E, aJ+E)
		a = m.M
		f = aK
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	r = 2
	N = 1073741820
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(r)%32))&N)), 0, 4)))
	O = 15
	P = 248
	s = aL + L&O*P
	Q = *I(p.Add(a, u(d)))
	R = K + Q
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(r)%32))&N)), 0, 4)))
	t = aM + R&O*P
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if aN != r {
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if aO == 2 {
		aP = Fn36513(m, l2, d, c)
		a = m.M
		f = aP
		goto a
	}
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	n = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	U = base.B2i32(S == n) & base.B2i32(T == n)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	X = base.B2i32(V != n) | base.B2i32(W != n)
	if X != 0 {
		goto j
	}
	if U == 0 {
		f = 1
		goto a
	}
j:
	if X&U != 0 {
		f = 0
		goto a
	}
	h = 1
	Y = base.B2i32(S == h) & base.B2i32(T == h)
	Z = base.B2i32(V != h) | base.B2i32(W != h)
	if Z != 0 {
		goto k
	}
	if Y == 0 {
		aa = h
		goto l
	}
k:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
l:
	f = aa
	goto a
h:
	ah = 24
	aW = Fn29687(m, af+ah, ae+ah)
	a = m.M
	if aW == 0 {
		aX = *I(p.Add(a, v(u(k))+16))
		ai = 24
		aY = *I(p.Add(a, v(u(b))+16))
		aZ = Fn29606(m, aX+ai, aY+ai)
		a = m.M
		g = aZ
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	an = al + am
	w = 2
	ao = 1073741820
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(an)>>(uint(w)%32))&ao)), 0, 4)))
	ap = 15
	aq = 248
	x = a0 + an&ap*aq
	ar = *I(p.Add(a, u(k)))
	as = am + ar
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(u(as)>>(uint(w)%32))&ao)), 0, 4)))
	y = a1 + as&ap*aq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if a2 != w {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if a3 == 2 {
		a4 = Fn36513(m, l2, k, b)
		a = m.M
		g = a4
		goto b
	}
m:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	o = 3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	av = base.B2i32(at == o) & base.B2i32(au == o)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	ay = base.B2i32(aw != o) | base.B2i32(ax != o)
	if ay != 0 {
		goto n
	}
	if av == 0 {
		g = 1
		goto b
	}
n:
	if ay&av != 0 {
		g = 0
		goto b
	}
	l = 1
	az = base.B2i32(at == l) & base.B2i32(au == l)
	aA = base.B2i32(aw != l) | base.B2i32(ax != l)
	if aA != 0 {
		goto o
	}
	if az == 0 {
		aB = l
		goto p
	}
o:
	aB = base.B2i32(u(ar) < u(al)) & (aA&az ^ 1)
p:
	g = aB
	goto b
}
func Fn36783(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, n, g, o, q, h, r, s, t, k, e, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, O i
	var f, P, d j
	l = m.G0
	c = l - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	h = m.T0[q].(func(*base.Module, i, i) i)(m, g, l0+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	f = 0
	if k != 0 {
		d = f
		goto b
	}
	e = Fn36690(m, c+8, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 664, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = z
	Fn52178(m, 3037, 0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	d = f
b:
	m.G0 = c + 48
	return d
c:
	O = 1
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	d = 0
	goto b
a:
	return 0
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	F = Fn36655(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		d = f
		goto b
	}
	J = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 56, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, e, c+44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(L != 0))
	P = j(*U(p.Add(a, v(u(c))+44)))
	d = P
	goto b
}
func Fn36784(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, n, g, o, q, h, r, s, t, k, e, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, O i
	var f, P, d j
	l = m.G0
	c = l - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	h = m.T0[q].(func(*base.Module, i, i) i)(m, g, l0+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	f = 0
	if k != 0 {
		d = f
		goto b
	}
	e = Fn36690(m, c+8, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 664, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = z
	Fn52178(m, 3037, 0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	d = f
b:
	m.G0 = c + 48
	return d
c:
	O = 1
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	d = 0
	goto b
a:
	return 0
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	F = Fn36655(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		d = f
		goto b
	}
	J = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 64, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, e, c+44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(L != 0))
	P = j(*U(p.Add(a, v(u(c))+44)))
	d = P
	goto b
}
func Fn36785(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, n, g, o, q, h, r, s, t, k, e, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, O i
	var f, P, d j
	l = m.G0
	c = l - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	h = m.T0[q].(func(*base.Module, i, i) i)(m, g, l0+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	f = 0
	if k != 0 {
		d = f
		goto b
	}
	e = Fn36690(m, c+8, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 664, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = z
	Fn52178(m, 3037, 0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	d = f
b:
	m.G0 = c + 48
	return d
c:
	O = 1
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	d = 0
	goto b
a:
	return 0
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	F = Fn36655(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		H = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(H)
		d = f
		goto b
	}
	J = *I(p.Add(a, u(e)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 60, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, e, c+44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(L != 0))
	P = j(*U(p.Add(a, v(u(c))+44)))
	d = P
	goto b
}
func Fn37667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, L, z, d, b, c, N, e, O, n, P, f, Q, s, g, t i
	var w, x, A, y, B, R, S, T, h, U, C, V, D, o, E, W i
	var X, k, F, Y, G, Z, l, aa, H, K, ab, ac, q i
	var ad, ae, af, ag, ah, ai, aj, ak, al j
	r = 0
	L = m.G0
	z = 16
	d = L - z
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	N = m.G0
	e = N - z
	m.G0 = e
	if c == b {
		n = b
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l2
	*I(p.Add(a, v(u(e))+8)) = c
	ad = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = ad
	O = Fn37364(m, c+24, b, e)
	a = m.M
	n = O
c:
	m.G0 = e + 16
	if b == n {
		q = r
		goto a
	}
	P = m.G0
	f = P - 16
	m.G0 = f
	if n == b {
		s = b
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l2
	*I(p.Add(a, v(u(f))+8)) = n
	ae = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(f))) = ae
	Q = Fn37364(m, n+24, b, f)
	a = m.M
	s = Q
d:
	m.G0 = f + 16
	if s == b {
		q = r
		goto a
	}
	t = s
	x = n
	y = c
	g = t
	w = x
	A = y
e:
	if g == b {
		goto f
	}
	B = 8
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l2+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+B)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ag
	R = Fn33583(m, A, g, w, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto g
	}
	q = 1
a:
	m.G0 = d + 16
	return q
f:
	V = m.G0
	D = 32
	o = V - D
	m.G0 = o
	E = o + 16
	Fn29839(m, c, E)
	a = m.M
	Fn29839(m, b+-24, o)
	a = m.M
	W = Fn29840(m, E, o)
	a = m.M
	m.G0 = o + D
	if W == 0 {
		q = r
		goto a
	}
	X = m.G0
	k = X - 16
	m.G0 = k
	if b == c {
		G = c
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = l2
	F = b + -24
	*I(p.Add(a, v(u(k))+8)) = F
	ai = *J(p.Add(a, v(u(k))+8))
	*J(p.Add(a, u(k))) = ai
	Y = Fn37366(m, F, c, k)
	a = m.M
	G = Y
h:
	m.G0 = k + 16
	Z = m.G0
	l = Z - 16
	m.G0 = l
	if c == b {
		H = b
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l2
	*I(p.Add(a, v(u(l))+8)) = c
	aj = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, u(l))) = aj
	aa = Fn37364(m, c+24, b, l)
	a = m.M
	H = aa
i:
	m.G0 = l + 16
	K = 8
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l2+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+K)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = al
	ab = Fn33583(m, G+-24, H, c, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	q = ab
	goto a
g:
	T = m.G0
	h = T - 16
	m.G0 = h
	if g == b {
		C = b
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l2
	*I(p.Add(a, v(u(h))+8)) = g
	ah = *J(p.Add(a, v(u(h))+8))
	*J(p.Add(a, u(h))) = ah
	U = Fn37364(m, g+24, b, h)
	a = m.M
	C = U
j:
	m.G0 = h + 16
	t = C
	x = g
	y = w
	g = t
	w = x
	A = y
	goto e
b:
	return 0
}
func Fn37802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, r, j, s, e, k, t, w, x, y, z, A, l, n i
	var f, C, D, E, o, F, g, G, H, q, J i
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn29357(m, k, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	A = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = A | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	C = i(*B(p.Add(a, v(u(f))+3)))
	if 246 < u((C+-58)&255) {
		o = n
		goto j
	}
	D = 49
	*B(p.Add(a, v(u(f))+3)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	o = E
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	q = H
l:
	J = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = s + d
	goto g
i:
	F = *I(p.Add(a, v(u(l0))+20))
	g = F | 2
	goto k
h:
	return
}
func Fn37806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, r, j, s, e, k, t, w, x, y, z, A, l, n i
	var f, C, D, E, o, F, g, G, H, q, J i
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn29357(m, k, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	A = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = A | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	C = i(*B(p.Add(a, v(u(f))+1)))
	if 246 < u((C+-58)&255) {
		o = n
		goto j
	}
	D = 49
	*B(p.Add(a, v(u(f))+1)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	o = E
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	q = H
l:
	J = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = s + d
	goto g
i:
	F = *I(p.Add(a, v(u(l0))+20))
	g = F | 2
	goto k
h:
	return
}
func Fn37839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, r, j, s, e, k, t, w, x, y, z, A, l, n i
	var f, C, D, E, o, F, g, G, H, q, J i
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30703(m, k, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	A = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = A | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	C = i(*B(p.Add(a, v(u(f))+3)))
	if 246 < u((C+-58)&255) {
		o = n
		goto j
	}
	D = 49
	*B(p.Add(a, v(u(f))+3)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	o = E
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	q = H
l:
	J = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = s + d
	goto g
i:
	F = *I(p.Add(a, v(u(l0))+20))
	g = F | 2
	goto k
h:
	return
}
func Fn37843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, r, j, s, e, k, t, w, x, y, z, A, l, n i
	var f, C, D, E, o, F, g, G, H, q, J i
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30703(m, k, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	A = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = A | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	C = i(*B(p.Add(a, v(u(f))+1)))
	if 246 < u((C+-58)&255) {
		o = n
		goto j
	}
	D = 49
	*B(p.Add(a, v(u(f))+1)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	o = E
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	q = H
l:
	J = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = s + d
	goto g
i:
	F = *I(p.Add(a, v(u(l0))+20))
	g = F | 2
	goto k
h:
	return
}
func Fn37939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 6, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 5, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 2, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+3)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+3)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+6)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+5)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+5)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+2)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+2)) = b(aj)
z:
	goto t
}
func Fn37945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 6, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+1)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+2)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+7)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+7)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+6)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+6)) = b(aj)
z:
	goto t
}
func Fn38275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 6, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 5, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 2, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+3)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+3)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+6)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+5)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+5)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+2)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+2)) = b(aj)
z:
	goto t
}
func Fn38281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 6, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+1)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+2)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+7)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+7)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+6)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+6)) = b(aj)
z:
	goto t
}
func Fn38589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 6, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 5, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 2, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+3)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+3)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+6)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+5)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+5)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+2)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+2)) = b(aj)
z:
	goto t
}
func Fn38595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 6, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+1)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+2)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+7)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+7)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+6)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+6)) = b(aj)
z:
	goto t
}
func Fn38856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, g, C, D, d, E, F, G, H, s, h, J, t, c, e, f i
	var K, L, w, N, j, x, O, k, y, l, n, o, z, P, Q, R i
	var S, T, q, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, r, aj, ak i
	_ = aj
	A = m.G0
	g = A - 16
	m.G0 = g
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = Fn29796(m, g+4, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	H = m.G0
	s = 16
	h = H - s
	m.G0 = h
	Fn29801(m, F, G, h+15)
	a = m.M
	m.G0 = h + s
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = 0
	c = J
	e = t
	f = t
a:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c == K {
		goto d
	}
	L = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, v(u(d))+4))
	N = m.G0
	j = N - 16
	m.G0 = j
	x = Fn29802(m, L, w, c, j+15)
	a = m.M
	if x != w {
		goto e
	}
	k = 0
f:
	m.G0 = j + 16
	y = c + 24
	l = 1
	n = k ^ l | e
	o = f | k
	if o&l == 0 {
		c = y
		e = n
		f = o
		goto a
	}
	if n&1 == 0 {
		c = y
		e = n
		f = o
		goto a
	}
	z = l
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q != 70 {
		goto h
	}
	R = 1
	*B(p.Add(a, v(u(l2))+9)) = b(R)
i:
	q = 0
	if z&1 == q {
		r = q
		goto b
	}
	U = *I(p.Add(a, v(u(l2))+12))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 6, 1))))
	if V != 70 {
		goto j
	}
	W = 1
	*B(p.Add(a, v(u(l2))+9)) = b(W)
k:
	r = q
b:
	aj = Fn29799(m, d)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		m.G0 = g + 16
		return r
	}
c:
	return 0
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 2, 1))))
	if aa != 70 {
		goto m
	}
	ab = 1
	*B(p.Add(a, v(u(l2))+9)) = b(ab)
n:
	ae = *I(p.Add(a, v(u(l2))+12))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 6, 1))))
	if af != 70 {
		goto o
	}
	ag = 1
	*B(p.Add(a, v(u(l2))+9)) = b(ag)
p:
	r = 1
	goto b
d:
	if f&1 == 0 {
		goto l
	}
	z = e
	goto g
e:
	O = Fn29593(m, c, x)
	a = m.M
	k = O ^ 1
	goto f
h:
	S = i(*B(p.Add(a, u(l2))))
	if 245 < u((S+-58)&255) {
		goto q
	}
	T = 48
	*B(p.Add(a, u(l2))) = b(T)
q:
	goto i
j:
	X = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((X+-58)&255) {
		goto r
	}
	Y = 48
	*B(p.Add(a, v(u(l2))+6)) = b(Y)
r:
	goto k
m:
	ac = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((ac+-58)&255) {
		goto s
	}
	ad = 48
	*B(p.Add(a, v(u(l2))+2)) = b(ad)
s:
	goto n
o:
	ah = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((ah+-58)&255) {
		goto t
	}
	ai = 48
	*B(p.Add(a, v(u(l2))+6)) = b(ai)
t:
	goto p
}
func Fn38857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, g, C, D, d, E, F, G, H, s, h, J, t, c, e, f i
	var K, L, w, N, j, x, O, k, y, l, n, o, z, P, Q, R i
	var S, T, q, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, r, aj, ak i
	_ = aj
	A = m.G0
	g = A - 16
	m.G0 = g
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = Fn29796(m, g+4, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	H = m.G0
	s = 16
	h = H - s
	m.G0 = h
	Fn29801(m, F, G, h+15)
	a = m.M
	m.G0 = h + s
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = 0
	c = J
	e = t
	f = t
a:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c == K {
		goto d
	}
	L = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, v(u(d))+4))
	N = m.G0
	j = N - 16
	m.G0 = j
	x = Fn29802(m, L, w, c, j+15)
	a = m.M
	if x != w {
		goto e
	}
	k = 0
f:
	m.G0 = j + 16
	y = c + 24
	l = 1
	n = k ^ l | e
	o = f | k
	if o&l == 0 {
		c = y
		e = n
		f = o
		goto a
	}
	if n&1 == 0 {
		c = y
		e = n
		f = o
		goto a
	}
	z = l
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q != 70 {
		goto h
	}
	R = 1
	*B(p.Add(a, v(u(l2))+9)) = b(R)
i:
	q = 0
	if z&1 == q {
		r = q
		goto b
	}
	U = *I(p.Add(a, v(u(l2))+12))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 2, 1))))
	if V != 70 {
		goto j
	}
	W = 1
	*B(p.Add(a, v(u(l2))+9)) = b(W)
k:
	r = q
b:
	aj = Fn29799(m, d)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		m.G0 = g + 16
		return r
	}
c:
	return 0
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 6, 1))))
	if aa != 70 {
		goto m
	}
	ab = 1
	*B(p.Add(a, v(u(l2))+9)) = b(ab)
n:
	ae = *I(p.Add(a, v(u(l2))+12))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 2, 1))))
	if af != 70 {
		goto o
	}
	ag = 1
	*B(p.Add(a, v(u(l2))+9)) = b(ag)
p:
	r = 1
	goto b
d:
	if f&1 == 0 {
		goto l
	}
	z = e
	goto g
e:
	O = Fn29593(m, c, x)
	a = m.M
	k = O ^ 1
	goto f
h:
	S = i(*B(p.Add(a, u(l2))))
	if 245 < u((S+-58)&255) {
		goto q
	}
	T = 48
	*B(p.Add(a, u(l2))) = b(T)
q:
	goto i
j:
	X = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((X+-58)&255) {
		goto r
	}
	Y = 48
	*B(p.Add(a, v(u(l2))+2)) = b(Y)
r:
	goto k
m:
	ac = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((ac+-58)&255) {
		goto s
	}
	ad = 48
	*B(p.Add(a, v(u(l2))+6)) = b(ad)
s:
	goto n
o:
	ah = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((ah+-58)&255) {
		goto t
	}
	ai = 48
	*B(p.Add(a, v(u(l2))+2)) = b(ai)
t:
	goto p
}
func Fn39101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 6, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 5, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 2, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+3)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+3)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+6)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+5)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+5)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+2)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+2)) = b(aj)
z:
	goto t
}
func Fn39107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, c, j, k, G, H, q, J, r, s, d, K, L, t i
	var N, O, P, Q, e, R, w, S, T, U, f, V, W, x, X, Y i
	var Z, aa, y, z, g, ab, A, ac, ad, ae, h, af, ag, C, ah, ai i
	var aj, ak, D, E, al, am, F, an i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 6
	if l&n == n {
		goto a
	}
	o = 0
	c = l1
	j = o
	k = o
f:
	if c == l2 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	return
g:
	if j&1 == 0 {
		z = l
		goto j
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	t = L + -48
	if 22 < u(t) {
		goto b
	}
	if i(1)<<(uint(t)%32)&4194307 == 0 {
		goto b
	}
	N = 1
	*B(p.Add(a, v(u(d))+9)) = b(N)
k:
	Q = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = Q | 1
	e = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	if w == 70 {
		goto l
	}
	if w != 48 {
		goto m
	}
l:
	S = 1
	*B(p.Add(a, v(u(e))+9)) = b(S)
n:
	f = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	x = W + -48
	if 22 < u(x) {
		goto c
	}
	if i(1)<<(uint(x)%32)&4194307 == 0 {
		goto c
	}
	X = 1
	*B(p.Add(a, v(u(f))+9)) = b(X)
o:
	aa = *I(p.Add(a, v(u(l0))+20))
	y = aa | 4
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if k&1 == 0 {
		E = z
		goto p
	}
	g = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 7, 1))))
	if A == 70 {
		goto q
	}
	if A != 48 {
		goto r
	}
q:
	ac = 1
	*B(p.Add(a, v(u(g))+9)) = b(ac)
s:
	h = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 6, 1))))
	C = ag + -48
	if 22 < u(C) {
		goto d
	}
	if i(1)<<(uint(C)%32)&4194307 == 0 {
		goto d
	}
	ah = 1
	*B(p.Add(a, v(u(h))+9)) = b(ah)
t:
	ak = *I(p.Add(a, v(u(l0))+20))
	D = ak | 2
	*I(p.Add(a, v(u(l0))+20)) = D
	E = D
p:
	if E == 7 {
		F = 1
		goto u
	}
	al = *I(p.Add(a, v(u(l0))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 9, 1))))
	F = am
u:
	an = F & 1
	*B(p.Add(a, v(u(l0))+8)) = b(an)
	goto a
e:
	c = c + 144
	j = r
	k = s
	goto f
h:
	q = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if J != q {
		goto a
	}
	r = j
	s = q
	goto e
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if H == 2 {
		r = 1
		s = k
		goto e
	}
	goto a
b:
	O = i(*B(p.Add(a, u(d))))
	if 247 < u((O+-58)&255) {
		goto v
	}
	P = 50
	*B(p.Add(a, u(d))) = b(P)
v:
	goto k
m:
	T = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((T+-58)&255) {
		goto w
	}
	U = 49
	*B(p.Add(a, v(u(e))+1)) = b(U)
w:
	goto n
c:
	Y = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((Y+-58)&255) {
		goto x
	}
	Z = 50
	*B(p.Add(a, v(u(f))+2)) = b(Z)
x:
	goto o
r:
	ad = i(*B(p.Add(a, v(u(g))+7)))
	if 246 < u((ad+-58)&255) {
		goto y
	}
	ae = 49
	*B(p.Add(a, v(u(g))+7)) = b(ae)
y:
	goto s
d:
	ai = i(*B(p.Add(a, v(u(h))+6)))
	if 247 < u((ai+-58)&255) {
		goto z
	}
	aj = 50
	*B(p.Add(a, v(u(h))+6)) = b(aj)
z:
	goto t
}
func Fn39117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, e, x, y, c, z, A, C, D, E, q, d, f, g, F, G i
	var H, r, J, s, h, k, l, t, K, L, N, O, P, n, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var o, ai, aj i
	var ak j
	_, _ = ag, ai
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, e+4, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = 0
	d = E
	f = q
	g = q
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == F {
		goto e
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+4))
	r = Fn30376(m, G, H, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	s = d + 24
	h = 1
	k = r ^ h | f
	l = g | r
	if l&h == 0 {
		d = s
		f = k
		g = l
		goto c
	}
	if k&1 == 0 {
		d = s
		f = k
		g = l
		goto c
	}
	t = h
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if L != 70 {
		goto g
	}
	N = 1
	*B(p.Add(a, v(u(l2))+9)) = b(N)
h:
	n = 0
	if t&1 == n {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l2))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 6, 1))))
	if R != 70 {
		goto i
	}
	S = 1
	*B(p.Add(a, v(u(l2))+9)) = b(S)
j:
	o = n
d:
	ai = Fn30377(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = e + 16
	return o
b:
	af = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ag = Fn30377(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
a:
	return 0
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	if W != 70 {
		goto l
	}
	X = 1
	*B(p.Add(a, v(u(l2))+9)) = b(X)
m:
	aa = *I(p.Add(a, v(u(l2))+12))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 6, 1))))
	if ab != 70 {
		goto n
	}
	ac = 1
	*B(p.Add(a, v(u(l2))+9)) = b(ac)
o:
	o = 1
	goto d
e:
	if g&1 == 0 {
		goto k
	}
	t = f
	goto f
g:
	O = i(*B(p.Add(a, u(l2))))
	if 245 < u((O+-58)&255) {
		goto p
	}
	P = 48
	*B(p.Add(a, u(l2))) = b(P)
p:
	goto h
i:
	T = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((T+-58)&255) {
		goto q
	}
	U = 48
	*B(p.Add(a, v(u(l2))+6)) = b(U)
q:
	goto j
l:
	Y = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((Y+-58)&255) {
		goto r
	}
	Z = 48
	*B(p.Add(a, v(u(l2))+2)) = b(Z)
r:
	goto m
n:
	ad = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((ad+-58)&255) {
		goto s
	}
	ae = 48
	*B(p.Add(a, v(u(l2))+6)) = b(ae)
s:
	goto o
}
func Fn39118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, e, x, y, c, z, A, C, D, E, q, d, f, g, F, G i
	var H, r, J, s, h, k, l, t, K, L, N, O, P, n, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var o, ai, aj i
	var ak j
	_, _ = ag, ai
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn30374(m, e+4, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, A, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = 0
	d = E
	f = q
	g = q
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == F {
		goto e
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+4))
	r = Fn30376(m, G, H, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	s = d + 24
	h = 1
	k = r ^ h | f
	l = g | r
	if l&h == 0 {
		d = s
		f = k
		g = l
		goto c
	}
	if k&1 == 0 {
		d = s
		f = k
		g = l
		goto c
	}
	t = h
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if L != 70 {
		goto g
	}
	N = 1
	*B(p.Add(a, v(u(l2))+9)) = b(N)
h:
	n = 0
	if t&1 == n {
		o = n
		goto d
	}
	Q = *I(p.Add(a, v(u(l2))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 2, 1))))
	if R != 70 {
		goto i
	}
	S = 1
	*B(p.Add(a, v(u(l2))+9)) = b(S)
j:
	o = n
d:
	ai = Fn30377(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = e + 16
	return o
b:
	af = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ag = Fn30377(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
a:
	return 0
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 6, 1))))
	if W != 70 {
		goto l
	}
	X = 1
	*B(p.Add(a, v(u(l2))+9)) = b(X)
m:
	aa = *I(p.Add(a, v(u(l2))+12))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	if ab != 70 {
		goto n
	}
	ac = 1
	*B(p.Add(a, v(u(l2))+9)) = b(ac)
o:
	o = 1
	goto d
e:
	if g&1 == 0 {
		goto k
	}
	t = f
	goto f
g:
	O = i(*B(p.Add(a, u(l2))))
	if 245 < u((O+-58)&255) {
		goto p
	}
	P = 48
	*B(p.Add(a, u(l2))) = b(P)
p:
	goto h
i:
	T = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((T+-58)&255) {
		goto q
	}
	U = 48
	*B(p.Add(a, v(u(l2))+2)) = b(U)
q:
	goto j
l:
	Y = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((Y+-58)&255) {
		goto r
	}
	Z = 48
	*B(p.Add(a, v(u(l2))+6)) = b(Z)
r:
	goto m
n:
	ad = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((ad+-58)&255) {
		goto s
	}
	ae = 48
	*B(p.Add(a, v(u(l2))+2)) = b(ae)
s:
	goto o
}
func Fn39157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, r, j, s, e, k, t, w, x, y, z, A, l, n i
	var f, C, D, E, o, F, g, G, H, q, J i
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30711(m, k, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	A = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = A | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	C = i(*B(p.Add(a, v(u(f))+3)))
	if 246 < u((C+-58)&255) {
		o = n
		goto j
	}
	D = 49
	*B(p.Add(a, v(u(f))+3)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	o = E
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	q = H
l:
	J = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = s + d
	goto g
i:
	F = *I(p.Add(a, v(u(l0))+20))
	g = F | 2
	goto k
h:
	return
}
func Fn39216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, r, j, s, e, k, t, w, x, y, z, A, l, n i
	var f, C, D, E, o, F, g, G, H, q, J i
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == t {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = Fn30373(m, k, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if y < 1 {
		goto i
	}
	A = *I(p.Add(a, v(u(l0))+20))
	l = 1
	n = A | l
	*I(p.Add(a, v(u(l0))+20)) = n
	f = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(l)
	C = i(*B(p.Add(a, v(u(f))+3)))
	if 246 < u((C+-58)&255) {
		o = n
		goto j
	}
	D = 49
	*B(p.Add(a, v(u(f))+3)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	o = E
j:
	g = o | 4
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		q = 1
		goto l
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	q = H
l:
	J = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = s + d
	goto g
i:
	F = *I(p.Add(a, v(u(l0))+20))
	g = F | 2
	goto k
h:
	return
}
func Fn39396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, o, c, d, q, r, s, j, t, e, k, w, x, y, z, A i
	var f, C, D, E, l, F, G, H, g, J, K, n, L i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	j = s + o*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == w {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	z = Fn30703(m, k, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	if z < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((C+-58)&255) {
		l = f
		goto j
	}
	D = 50
	*B(p.Add(a, u(f))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	l = E
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(F)
	G = *I(p.Add(a, v(u(l0))+20))
	g = G | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	J = *I(p.Add(a, v(u(l0))+12))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 9, 1))))
	n = K
l:
	L = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(L)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = t + d
	goto g
i:
	H = *I(p.Add(a, v(u(l0))+20))
	g = H | 2
	goto k
h:
	return
}
func Fn39497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, o, c, d, q, r, s, j, t, e, k, w, x, y, z, A i
	var f, C, D, E, l, F, G, H, g, J, K, n, L i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	j = s + o*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == w {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	z = Fn30711(m, k, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	if z < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((C+-58)&255) {
		l = f
		goto j
	}
	D = 50
	*B(p.Add(a, u(f))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	l = E
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(F)
	G = *I(p.Add(a, v(u(l0))+20))
	g = G | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	J = *I(p.Add(a, v(u(l0))+12))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 9, 1))))
	n = K
l:
	L = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(L)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = t + d
	goto g
i:
	H = *I(p.Add(a, v(u(l0))+20))
	g = H | 2
	goto k
h:
	return
}
func Fn39528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, o, c, d, q, r, s, j, t, e, k, w, x, y, z, A i
	var f, C, D, E, l, F, G, H, g, J, K, n, L i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	j = s + o*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == w {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	z = Fn29357(m, k, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	if z < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((C+-58)&255) {
		l = f
		goto j
	}
	D = 50
	*B(p.Add(a, u(f))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	l = E
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(F)
	G = *I(p.Add(a, v(u(l0))+20))
	g = G | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	J = *I(p.Add(a, v(u(l0))+12))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 9, 1))))
	n = K
l:
	L = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(L)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = t + d
	goto g
i:
	H = *I(p.Add(a, v(u(l0))+20))
	g = H | 2
	goto k
h:
	return
}
func Fn39629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, o, c, d, q, r, s, j, t, e, k, w, x, y, z, A i
	var f, C, D, E, l, F, G, H, g, J, K, n, L i
	if l2 < l3 {
		goto b
	}
	h = l2
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	d = l2 * 24
d:
	if h == c {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	j = s + o*44
	if -1 < c {
		goto f
	}
	e = j + 4
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == w {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	z = Fn30373(m, k, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	if z < 1 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((C+-58)&255) {
		l = f
		goto j
	}
	D = 50
	*B(p.Add(a, u(f))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	l = E
j:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(F)
	G = *I(p.Add(a, v(u(l0))+20))
	g = G | 5
k:
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 7 {
		n = 1
		goto l
	}
	J = *I(p.Add(a, v(u(l0))+12))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 9, 1))))
	n = K
l:
	L = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(L)
a:
	c = c + 1
	d = d + 24
	goto d
b:
	h = l3
	goto c
e:
	return
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = t + d
	goto g
i:
	H = *I(p.Add(a, v(u(l0))+20))
	g = H | 2
	goto k
h:
	return
}
func Fn42272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, k, t, e, w, x, l, y, f, z, A, h, g, n i
	var B, b, o, q, r d
	var C, E j
	s = m.G0
	c = s - 48
	m.G0 = c
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	if base.F64_eq(B, d(0)) != 0 {
		goto b
	}
	k = Fn9012(m, 336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = Fn41958(m, k, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10919936
	g = c + 8
	b = *D(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8)))
	o = base.F64_mul(b, b)
	q = base.F64_mul(b, o)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(b, d(-0.005696614583333333)), d(0.3645833333333333)), q)
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = base.F64_mul(base.F64_mul(b, q), d(0.3076171875))
	*D(p.Add(a, v(u(g))+16)) = base.F64_mul(o, base.F64_sub(d(0.46875), base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.007120768229166667)), d(0.013020833333333334)))))
	r = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(g))+8)) = base.F64_mul(b, base.F64_sub(d(0.75), r))
	*D(p.Add(a, u(g))) = base.F64_sub(d(1), base.F64_mul(b, base.F64_add(r, d(0.25))))
	base.MemoryCopy(m, e+296, c+8, i(40))
	*I(p.Add(a, u(e))) = 10919464
	n = e
d:
	m.G0 = c + 48
	return n
b:
	l = Fn9012(m, 328)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn41958(m, l, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10920328
	h = f + 296
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 4607182418800017408
	Fn42263(m, f+8, h)
	a = m.M
	*I(p.Add(a, u(f))) = 10919960
	n = f
	goto d
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, k, 336)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return 0
e:
	A = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, l, 328)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn43728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, b, j, k, l, d, e, n, o, f, q, r, z, A, C i
	var D, c, E, s, F, G, t, H, w, K, L, g, N, x i
	_, _, _ = G, L, N
	h = 0
	y = m.G0
	b = y - 1072
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1068, 4))) = h
	*J(p.Add(a, v(u(b))+1060)) = 0
	base.MemoryFill(m, b+520, i(0), i(537))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if j == 0 {
		f = h
		goto c
	}
	k = 0
	l = j
	d = l1
d:
	if l&255 == 47 {
		goto e
	}
	e = k
f:
	n = d + 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if o != 0 {
		k = e
		l = o
		d = n
		goto d
	}
	f = e
c:
	q = 1
	if f != 0 {
		goto g
	}
	r = 0
h:
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14770628, 4)))
	C = Fn52070(m, b, l1+r, A, 9359917, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		x = q
		goto i
	}
	c = l0 + 844
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if E&15 != 0 {
		goto j
	}
	s = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if F == s {
		goto k
	}
j:
	G = Fn9547(m, c, 0)
	a = m.M
k:
	t = Fn43631(m, l0, b+520, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		g = t
		goto b
	}
	w = Fn43632(m, l0, b+520, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		g = w
		goto b
	}
	L = Fn9465(m, l1, b+520)
	a = m.M
	g = 0
b:
	N = Fn9550(m, c)
	a = m.M
	x = g
i:
	m.G0 = b + 1072
	return x
e:
	e = d
	goto f
g:
	r = f - l1 + q
	goto h
a:
	return 0
}
func Fn43851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, e, c, o, f, C, q, r, s, t, g, h, d, D i
	var E, w, F, x, G, y, H, z, A i
	var K j
	_ = C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k != 0 {
		goto c
	}
	l = l1 + 4
	g = l
	h = l
a:
	d = Fn9012(m, 28)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = K
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = w
	*I(p.Add(a, v(u(d))+8)) = g
	F = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if x == w {
		goto e
	}
	*I(p.Add(a, u(l1))) = x
e:
	G = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, G, d)
	a = m.M
	y = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = H + y
	z = y
	A = d
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(z)
	*I(p.Add(a, u(l0))) = A
	return
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = *I(p.Add(a, u(l2)))
	c = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	f = *I(p.Add(a, v(u(c))+16))
	C = base.B2i32(e == f)
	if e == f {
		goto g
	}
	q = base.B2i32(u(e) < u(f))
h:
	if q != 1 {
		goto i
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		c = r
		goto b
	}
	g = c
	h = c
	goto a
j:
	g = c
	h = c + 4
	goto a
i:
	if e == f {
		goto k
	}
	s = base.B2i32(u(f) < u(e))
l:
	if s == 1 {
		goto m
	}
	z = 0
	A = c
	goto f
g:
	q = base.B2i32(u(n) < u(o))
	goto h
m:
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		c = t
		goto b
	}
	goto j
k:
	s = base.B2i32(u(o) < u(n))
	goto l
d:
	return
}
func Fn44192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, c, d, b, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, e, D, E i
	_, _, _, _, _, _, _, _, _, _ = f, h, k, n, q, s, w, y, A, D
	f = Fn9813(m, l0, 39)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	c = l1
	d = l2
e:
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 38 < b {
		goto f
	}
	switch b + -8 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3, 4:
		goto c
	case 5:
		goto j
	default:
	}
	if b == 0 {
		goto k
	}
c:
	y = Fn9813(m, l0, base.I32_extend8_s(b))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	e = d + -1
	if e != 0 {
		c = c + 1
		d = e
		goto e
	}
d:
	D = Fn9813(m, l0, 39)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
k:
	A = Fn28764(m, l0, 1077673, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
l:
	w = Fn28764(m, l0, 1493093, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	s = Fn28764(m, l0, 100521, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	q = Fn28764(m, l0, 535527, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
j:
	n = Fn28764(m, l0, 238497, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	k = Fn28764(m, l0, 297997, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	if b == 39 {
		goto l
	}
	if b != 92 {
		goto c
	}
	h = Fn28764(m, l0, 747388, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn44664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11007740
	*I(p.Add(a, v(u(c))+8)) = 18246
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11007856
	*I(p.Add(a, v(u(c))+8)) = 18247
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11007972
	*I(p.Add(a, v(u(c))+8)) = 18248
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11008108
	*I(p.Add(a, v(u(c))+8)) = 18249
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11008248
	*I(p.Add(a, v(u(c))+8)) = 18250
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11008364
	*I(p.Add(a, v(u(c))+8)) = 18251
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11008480
	*I(p.Add(a, v(u(c))+8)) = 18252
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11008660
	*I(p.Add(a, v(u(c))+8)) = 18253
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11008840
	*I(p.Add(a, v(u(c))+8)) = 18254
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11008956
	*I(p.Add(a, v(u(c))+8)) = 18255
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11009156
	*I(p.Add(a, v(u(c))+8)) = 18256
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11009272
	*I(p.Add(a, v(u(c))+8)) = 18257
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44846(m *base.Module, l0 int32) {
	a := m.M
	var n, h, o, k, q, r, c, e, d, f, s, t i
	var g, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n != 0 {
	} else {
		h = 0
		o = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(h), base.Ui32(i(1))))
		if o == h {
		} else {
			for {
				k = Fn9143(m)
				a = m.M
				if k != 0 {
					q = m.G1
					*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = k
				} else {
				}
				r = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
				if r != 0 {
					continue
				}
				break
				break
			}
		}
	}
	c = *I(p.Add(a, u(l0)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 1))) = b(e)
	*I(p.Add(a, v(u(c))+1088)) = e
	*J(p.Add(a, v(u(c))+1080)) = 0
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, u(c))) = e
	base.MemoryFill(m, c+8, i(0), i(42))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+1096)) = 255
	d = *I(p.Add(a, v(u(l0))+4))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1092, 1))) = b(f)
	*I(p.Add(a, v(u(d))+1088)) = f
	*J(p.Add(a, v(u(d))+1080)) = g
	*I(p.Add(a, v(u(d))+52)) = f
	*I(p.Add(a, u(d))) = f
	*B(p.Add(a, v(u(d))+56)) = b(f)
	base.MemoryFill(m, d+8, i(0), i(42))
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1104, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+1112)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+1096)) = 255
	s = *I(p.Add(a, v(u(l0))+8))
	if s != 0 {
	} else {
		t = 0
		base.AtomicStore32_8(m, l0, i(12), t)
	}
	return
}
func Fn44908(m *base.Module, l0 int32, l1 int32) int32 {
	var j u
	a := m.M
	var w, K, e, L, x, k, y, f, N, z, g, c, O, A, l, C i
	var n, P, Q, D, R, S, o, E, T, V, F, G, W, q, X, h i
	var d, Y, H, r, J, s, Z, aa, ab, ac, t i
	_, _, _, _ = Q, R, aa, ac
	w = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	x = *I(p.Add(a, v(u(l0))+40))
	if x < w {
		goto e
	}
	k = x
f:
	if l1 <= k {
		t = w
		goto a
	}
	y = 0
	f = *I(p.Add(a, u(l0)))
	if f == y {
		o = y
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if N != 0 {
		o = 1
		goto b
	}
	z = 0
	*B(p.Add(a, u(f))) = b(z)
	g = f + 4
g:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	A = 0
	l = c & 2147483647
	if l == 1 {
		goto h
	}
	C = c + -1
i:
	if l == 2147483647 {
		goto j
	}
	n = C
k:
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(c), base.Ui32(n)))
	if c != P {
		goto g
	}
	if n != 0 {
		goto c
	}
	if O != 0 {
		goto l
	}
	if -1 < c {
		goto c
	}
l:
	Q = Fn9368(m, g, l)
	a = m.M
c:
	D = *I(p.Add(a, u(l0)))
	R = Fn9563(m, D+4, 0)
	a = m.M
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(S)
	o = z
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	E = l1 - k
m:
	T = Fn44911(m, l0+36, e+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto n
	}
	if T != 0 {
		goto o
	}
	F = E + -1
	if F == 0 {
		goto p
	}
	E = F
	goto m
a:
	m.G0 = e + 16
	return t
e:
	k = L
	goto f
h:
	C = A
	goto i
j:
	n = A
	goto k
p:
	q = *I(p.Add(a, u(l0)))
	if o|base.B2i32(q == 0) != 0 {
		goto q
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(X)
	h = q + 4
r:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	H = 0
	r = d & 2147483647
	if r == 1 {
		goto s
	}
	J = d + -1
t:
	if r == 2147483647 {
		goto u
	}
	s = J
v:
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(d), base.Ui32(s)))
	if d != Z {
		goto r
	}
	if s != 0 {
		goto d
	}
	if Y != 0 {
		goto w
	}
	if -1 < d {
		goto d
	}
w:
	aa = Fn9368(m, h, r)
	a = m.M
d:
	ab = *I(p.Add(a, u(l0)))
	ac = Fn9559(m, ab+4, 0)
	a = m.M
q:
	t = 0
	goto a
o:
	G = 0
	Fn52178(m, 1041, G, G)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		t = 2
		goto a
	}
n:
	return 0
s:
	J = H
	goto t
u:
	s = H
	goto v
}
func Fn45771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, d, r, s, t, w, x, y, z, A, C, D, E, c, F i
	var e, G, h, f, l, H, K, n, g, L, N, O, o i
	var P j
	_ = F
	q = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1492, 4)))
	P = *J(p.Add(a, base.MemoryEA(m, 0, 14769140, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4316, 8))) = P
	d = *I(p.Add(a, v(u(b))+v(k[41])))
	if d == q {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(3300), 4))), u(t))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 6096, 4))) = 0
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if u(x) <= u(y) {
		goto a
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(6288), 4)))))
	if z != 0 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if A&1 != 0 {
		goto a
	}
	C = Fn45843(m, l1, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto d
	}
e:
	return -1
b:
	return 0
a:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8276, 4)))
	c = *I(p.Add(a, v(u(l1))+v(k[42])))
	F = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	e = c
g:
	if e == 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(l1))+v(k[43])))
	if c < 0 {
		goto i
	}
	h = l1 + 8272
j:
	f = h
	l = e << 2
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16080, 4)))
	if K != 1 {
		goto e
	}
	n = l + -4
	if n != 0 {
		f = f + 4
		l = n
		goto k
	}
h:
	g = 0
	*I(p.Add(a, v(u(b))+v(k[44]))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12972, 4))) = g
	L = *I(p.Add(a, v(u(l1))+v(k[45])))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 288, 8))) = 0
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(6288), 4)))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if N != 0 {
		goto l
	}
	o = g - O
m:
	return o
f:
	e = E
	goto g
i:
	h = G
	goto j
l:
	o = -1
	goto m
}
func Fn47932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_, _, _, _ = n, s, y, A
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = Fn8117(m, b+8, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = Fn9639(m, g, 1028868, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	n = Fn8127(m, k, C)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	w = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, x)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	y = Fn8423(m, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn8075(m, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	r = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = Fn23160(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C, D j
	_, _, _, _ = l, r, x, z
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	f = Fn8127(m, b+8, B)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = Fn9639(m, f, 1028868, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	l = Fn8127(m, h, C)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	t = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, w)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	x = Fn8423(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn8075(m, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	q = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn23160(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn48544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, e, d, o, q, r, s, t, f, w, x, y, z, A, g i
	var C, D, E, F, G, h, H, K, L, N, k, c, O, l, P, Q i
	var R, S, T j
	_, _, _ = y, E, L
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = n + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = e
	*I(p.Add(a, v(u(b))+340)) = e
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if o&1 == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 152, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(b))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, f, R, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+48))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	S = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, g, S, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+48))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	T = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	L = m.T0[K].(func(*base.Module, i, j, i) i)(m, h, T, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+160))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(c))+3076)) = l
	P = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, P, k, l)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return c
	}
a:
	return 0
}
func Fn48869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, l, n, o, q, c, r, s, t, w, x, y, d, e i
	var z, A, f, B, C, D, g, E i
	var F, G, H j
	_ = z
	h = m.G0
	b = h - 1072
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	F = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 68, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	y = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = G
	if x < 0 {
		goto b
	}
	d = l0 + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	if t < 0 {
		goto d
	}
	e = c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	z = Fn9424(m, b+48, 184869, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = Fn11138(m, b+36, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < C {
		goto f
	}
	D = *I(p.Add(a, u(l1)))
	Fn9058(m, D)
	a = m.M
f:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(l1))) = H
	g = 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4))) = E
	m.G0 = b + 1072
	return
a:
	return
b:
	d = w
	goto c
d:
	e = s
	goto e
}
func Fn49204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, w, c, x, e, y, f, z, A, B, C, d i
	var D, g, h, E, k, l, F, G, H, K, L, n, o, N, O, P i
	var Q, R i
	var T j
	_, _, _, _, _, _ = r, x, z, D, H, N
	q = m.G0
	b = q - 208
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	r = Fn12400(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23174(m, l0, 31)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	x = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	e = l2
c:
	y = *I(p.Add(a, v(u(l2))+4))
	if c < 0 {
		goto d
	}
	f = c
e:
	z = Fn12956(m, l0, e, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn23174(m, l0, 31)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	D = base.B2i32(d < 0)
	if d < 0 {
		goto f
	}
	g = d
g:
	h = g + 1
	if h == 0 {
		goto h
	}
	E = *I(p.Add(a, u(l3)))
	if d < 0 {
		goto i
	}
	k = l3
j:
	base.MemoryCopy(m, b, k, h)
h:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l3))+4))
	n = i(*S(p.Add(a, v(u(l3))+11)))
	if n < 0 {
		goto k
	}
	o = n
l:
	N = Fn12956(m, l0, b, o)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 208
		return
	}
a:
	P = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < Q {
		goto m
	}
	R = *I(p.Add(a, u(l0)))
	Fn9058(m, R)
	a = m.M
m:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	return
b:
	e = w
	goto c
d:
	f = y
	goto e
f:
	g = C
	goto g
i:
	k = E
	goto j
k:
	o = L
	goto l
}
func Fn50786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, e, h, f, k, l, n, o, q, r, s, t, w, x, y i
	var z, c, A, B, C, E, F, G, H, J, K, L, N, O, P, Q i
	var R, T, U i
	var V, W, X j
	var Y d
	_, _, _, _, _ = k, o, L, Q, T
	g = m.G0
	b = g - 160
	m.G0 = b
	e = Fn15194(m, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = e + 8
	k = Fn29411(m, f, 298872)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn50702(m, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn41845(m, f, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
d:
	c = Fn9646(m, b, 1019157)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn50683(m, e, c, l1+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto f
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
f:
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	if base.F64_ne(Y, d(1e+07)) != 0 {
		goto g
	}
	L = Fn29411(m, f, 328659)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	Fn29412(m, l0, e+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	T = Fn15197(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.G0 = b + 160
	return
a:
	P = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn15197(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
b:
	return
c:
	r = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto h
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
e:
	C = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto i
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
}
func Fn52058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, r, f, g, c, s, t, w, x, y, h, j, d, z, k i
	var A, l, C, D, E, F, n, G, o, H, J, q i
	_ = J
	e = 16
	b = Fn52206(m, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		q = -1
		goto d
	}
	if l2 != 0 {
		goto e
	}
	f = 0
f:
	g = f ^ l2
	c = Fn52052(m, l0, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	t = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if l2 == t {
		goto c
	}
	if w != 0 {
		goto c
	}
	x = Fn52058(m, l0, c, g, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
c:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = 9359917
	j = 8
	d = 255
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l2)>>(uint(j)%32))&d)), 11140576, 1))))
	k = 16
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2&d)), 11140576, 1))))
	l = 24
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l2)>>(uint(k)%32))&d)), 11140576, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l2)>>(uint(l)%32)))), 11140576, 1))))
	*I(p.Add(a, v(u(b))+4)) = z<<(uint(k)%32) | A<<(uint(l)%32) | C<<(uint(j)%32) | D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	F = *I(p.Add(a, v(u(l0))+84))
	n = Fn52059(m, c, E, F, b, l3, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	o = b
h:
	H = 0
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), base.Ui32(H), base.Ui32(o)))
	q = h
d:
	return q
b:
	Fn9058(m, b)
	a = m.M
	return -1
a:
	return 0
e:
	f = i(base.Ui32(i(-2147483648)) >> (uint(base.I32_clz(l2)) % 32))
	goto f
g:
	Fn9058(m, b)
	a = m.M
	o = n
	goto h
}
func Fn52306(m *base.Module, l0 int32, l1 int32) {
	var j u
	a := m.M
	var d, C, w, D, E, x, b, F, G, H, e, J, K, L, k, l i
	var N, O, y, n, f, o, z, c, P, Q, R, g, S, T, V, q i
	var r, W, X, A, s, h, t, Y, Z i
	_, _, _, _, _, _ = E, K, O, T, X, Z
	d = l0 + 12
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if C&15 != 0 {
		goto c
	}
	w = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if D == w {
		goto d
	}
c:
	E = Fn9547(m, d, 0)
	a = m.M
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if x == 0 {
		goto a
	}
	b = x
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G == l1 {
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = H
g:
	if o != 0 {
		b = o
		goto e
	}
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if z == 0 {
		goto b
	}
	c = z
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if Q == l1 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	t = R
j:
	if t != 0 {
		c = t
		goto h
	}
b:
	Fn52301(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
	Z = Fn9550(m, d)
	a = m.M
	return
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = n
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	e = *I(p.Add(a, v(u(b))+16))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if J != 0 {
		goto m
	}
	K = Fn9521(m, e, 1)
	a = m.M
n:
	y = 0
	*I(p.Add(a, v(u(b))+16)) = y
	n = *I(p.Add(a, v(u(b))+8))
	f = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
	if f == y {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = n
	o = f
	goto g
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if L == 0 {
		goto o
	}
	k = e + 8
p:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(l), base.Ui32(l+1)))
	if l != N {
		goto p
	}
	O = Fn9368(m, k, 1)
	a = m.M
o:
	goto n
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = s
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	g = *I(p.Add(a, v(u(c))+16))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if S != 0 {
		goto r
	}
	T = Fn9521(m, g, 1)
	a = m.M
s:
	A = 0
	*I(p.Add(a, v(u(c))+16)) = A
	s = *I(p.Add(a, v(u(c))+8))
	h = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = h
	if h == A {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = s
	t = h
	goto j
r:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if V == 0 {
		goto t
	}
	q = g + 8
u:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(r), base.Ui32(r+1)))
	if r != W {
		goto u
	}
	X = Fn9368(m, q, 1)
	a = m.M
t:
	goto s
k:
	return
}
func Fn52309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, c, d, e, g, h i
	f = l4
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4))) = l5
	*I(p.Add(a, v(u(l0))+284)) = l1
	c = 0
	*I(p.Add(a, v(u(l0))+288)) = c
	*I(p.Add(a, v(u(l0))+296)) = l6
	*I(p.Add(a, v(u(l0))+276)) = c
	*I(p.Add(a, v(u(l0))+12)) = -2147483648
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4))) = c
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l0 + 4
	if c < l2 {
		goto b
	}
	d = c
c:
	*I(p.Add(a, v(u(l0))+280)) = d
	if l2 < 0 {
		goto a
	}
	if l5 != 0 {
		goto a
	}
	if u(l2) < 5 {
		goto d
	}
	if l2&3 == 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+272)) = 12
e:
	*B(p.Add(a, v(u(l0))+340)) = b(f)
	if f != 0 {
		goto f
	}
	e = 0
	*I(p.Add(a, v(u(l0))+332)) = e
	*J(p.Add(a, v(u(l0))+312)) = 35184372097024
	g = 18399584
	*I(p.Add(a, v(u(l0))+308)) = g
	*I(p.Add(a, v(u(l0))+304)) = g
	*I(p.Add(a, v(u(l0))+300)) = e
	*J(p.Add(a, v(u(l0))+320)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+328)), 0, 1))) = b(e)
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18399624, 4)))
	*I(p.Add(a, v(u(l0))+336)) = h
f:
	return
b:
	d = l2
	goto c
a:
	*I(p.Add(a, v(u(l0))+272)) = 0
	*I(p.Add(a, v(u(l0))+280)) = d + 4
	goto e
}
func Fn52373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, l, n, o, q, r, s, t, w, d, x, y i
	var z, A, C, D, E, F, G, H, J, K, L, c i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 369366)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		c = e
		goto b
	}
	l = *I(p.Add(a, k[46]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 286652)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = e
		goto b
	}
	r = *I(p.Add(a, k[46]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 1077466)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = e
		goto b
	}
	d = 0
	x = *I(p.Add(a, k[46]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 383293)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = d
		goto b
	}
	C = *I(p.Add(a, k[46]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 358247)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = d
		goto b
	}
	G = *I(p.Add(a, k[46]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 1089314)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = d
		goto b
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(L)
	c = d
b:
	return c
a:
	return 0
}
func Fn52602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11146064
	*I(p.Add(a, v(u(c))+8)) = 22668
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11146176
	*I(p.Add(a, v(u(c))+8)) = 22669
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11146648
	*I(p.Add(a, v(u(c))+8)) = 22670
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11146760
	*I(p.Add(a, v(u(c))+8)) = 22671
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, k, c, l, e, n, o, q, r, s, t, w, d, x, f i
	var y, z, A, B, g, C, D, E i
	var F, G, H j
	_, _ = o, s
	h = m.G0
	b = h - 16
	m.G0 = b
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l2))+8)) = 18245
	*I(p.Add(a, v(u(l2))+12)) = 9916788
c:
	e = Fn52605(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		d = c
		goto a
	}
	o = Fn52650(m, e+24, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	B = *I(p.Add(a, v(u(b))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if g == 0 {
		goto e
	}
	C = *I(p.Add(a, u(b)))
	m.T0[g].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
e:
	m.G0 = b + 16
	return
a:
	x = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	m.T0[f].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
b:
	return
d:
	r = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn52612(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		d = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	d = w
	goto a
h:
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
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, e, n, o, q, r, s, t, f, w i
	var x, y i
	_, _ = j, r
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	d = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = d
	*I(p.Add(a, v(u(l0))+32)) = 18245
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+16)) = 18233
	*B(p.Add(a, v(u(l0))+4)) = b(g)
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11146956
	*I(p.Add(a, v(u(c))+8)) = 22672
	j = Fn44697(m, l0+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, u(c)))
	m.T0[e].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(c))+12)) = 11147068
	*I(p.Add(a, v(u(c))+8)) = 22673
	r = Fn44699(m, l0+24, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if f == 0 {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	m.T0[f].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = c + 16
	return l0
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53009(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var g, b, h, c, l, e, n, o, q, r, s, t, w, x, y, z i
	var d, A, B, C, D, E, F, G i
	var f, H j
	_, _, _, _, _ = n, q, t, y, F
	g = m.G0
	b = g - 160
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	Fn53896(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8)))
	if l1 == 0 {
		goto b
	}
	if f != 0 {
		goto b
	}
	c = Fn52838(m, b+8, 3, 12394)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	e = c + 4
	n = Fn9639(m, e, 1514830, 46)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = Fn54262(m, e, l0+20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	y = Fn59015(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(l0))+284))
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(A))
	B = base.AtomicLoad32_8u(m, d, i(28))
	if B != 1 {
		goto e
	}
	C = 0
	base.AtomicStore32_8(m, d, i(28), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = G + 1
e:
	m.G0 = b + 160
	return f
d:
	Fn58989(m, 206662, 518332, 17366)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	s = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn59015(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn53435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, j, l, n, o, c, q, r, s, t, w i
	var x, y, z, A, B, C i
	_ = B
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn53366(m, l0, 831)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn53438(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn53394(m, l0, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	j = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(b))+8)) = j
	Fn53439(m, l0+44, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn53392(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	c = *I(p.Add(a, v(u(l1))+76))
	if o-c == 96 {
		goto c
	}
	Fn58989(m, 1076812, 512239, 841)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return
e:
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = C + 1
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if r == 0 {
		goto g
	}
	Fn58989(m, 1085124, 512239, 842)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
g:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(116))
	if w != 1 {
		goto b
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(116), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	return
}
func Fn53522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, q, d, r, g, s, k, e, l, t, f, c, w, n, x i
	var y, z, A, C, h, D, E i
	var F, G, H j
	_ = r
	o = m.G0
	b = o - 32
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	r = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	g = d
d:
	if g == 0 {
		f = -1
		goto a
	}
	s = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto e
	}
	k = l1
f:
	e = g
g:
	if e != 0 {
		goto h
	}
	f = -1
a:
	c = Fn7955(m, b+16, l1, 0, f, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	n = Fn7955(m, b+4, l1, f, -1, b+31)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = H
	h = 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = E
	m.G0 = b + 32
	return
c:
	g = q
	goto d
e:
	k = s
	goto f
j:
	f = l
	goto a
h:
	l = e + -1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-1+e)), 0, 1))))
	if t != 47 {
		e = l
		goto g
	}
	goto j
b:
	return
i:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto k
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto b
}
func Fn53576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, g, q, r, s, t, w, d, x, f, y, h, e, k i
	var z, A, l, C, D, E, F, G, H, K, L i
	var N, O j
	_ = x
	n = m.G0
	c = n - 16
	m.G0 = c
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto a
	}
	g = 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4))) = q
	N = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	x = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if f == 0 {
		goto e
	}
	y = *I(p.Add(a, u(c)))
	if d < 0 {
		goto f
	}
	h = c
g:
	e = h
	k = f
h:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if z != 92 {
		goto i
	}
	A = 47
	*B(p.Add(a, u(e))) = b(A)
i:
	l = k + -1
	if l != 0 {
		e = e + 1
		k = l
		goto h
	}
e:
	Fn53561(m, l0, c, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	H = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < H {
		goto k
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
k:
	m.G0 = c + 16
	return
a:
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c, r, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
l:
	return
c:
	f = w
	goto d
f:
	h = y
	goto g
j:
	D = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto m
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto l
}
func Fn53705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, k, e, f, l, n, d, o, b, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, g i
	var N j
	_, _, _, _, _, _, _, _ = q, s, w, y, A, E, H, K
	h = m.G0
	c = h - 160
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	k = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18516940, 4)))
	f = (l1 + e + -1) & (k - e)
	l = Fn7885(m, l0, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto d
	}
	g = 1
e:
	m.G0 = c + 160
	return g
c:
	g = 0
	goto e
d:
	d = Fn52838(m, c+8, 1, 12683)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	b = d + 4
	q = Fn9639(m, b, 1475846, 31)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn8133(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9639(m, b, 1553880, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn8123(m, b, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, b, 1516152, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = Fn8117(m, b, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	K = Fn59015(m, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto c
	}
b:
	return 0
a:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = Fn59015(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
}
func Fn53777(m *base.Module) int32 {
	a := m.M
	var e, w, b, x, f, g, d, h, y, c, l, z, A, B, C, n i
	var o, D, q, E, F, G, H, r, s, K, t i
	var L j
	_ = G
	e = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if x == e {
		t = e
		goto b
	}
	f = 0
	g = f
	d = 8896
	h = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 6940
	*I(p.Add(a, v(u(b))+8)) = 513838
	L = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = L
	y = *I(p.Add(a, k[48]))
	c = y + d
	l = c + -8736
	Fn52839(m, l, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(n))
	o = c + -8708
	D = base.AtomicLoad32_8u(m, o, n)
	if D != 1 {
		goto d
	}
	q = 0
	base.AtomicStore32_8(m, o, q, q)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[49]))), 0, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = H + 1
d:
	r = B + (C + g) + A
	s = h + 1
	K = *I(p.Add(a, k[50]))
	if u(s) < u(K) {
		g = r
		d = d + 9120
		h = s
		goto c
	}
	t = r
b:
	m.G0 = b + 16
	return t
a:
	return 0
}
func Fn53827(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, N, O, f, r, P, s, t, w, g, x, Q, y, z, h, A j
	var c, e, b, B, C, D, E, F, G, H, l, R, K, L j
	var S, d, n, o, T, V, W, X i
	_ = T
	q = 0
	S = m.G0
	d = S - 16
	m.G0 = d
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	n = 14870720
	f = q
	r = q
	for {
		P = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(O)>>(uint(f)%64)))&255<<6)), 0, 8)))
		s = P ^ r
		t = f + 8
		if t != 64 {
			n = n + 8
			f = t
			r = s
			continue
		}
		break
		break
	}
	w = 0
	o = 14870720
	g = w
	x = w
	for {
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(s^N)>>(uint(g)%64)))&255<<6)), 0, 8)))
		y = Q ^ x
		z = g + 8
		if z != 64 {
			o = o + 8
			g = z
			x = y
			continue
		}
		break
		break
	}
	h = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	A = 0
	c = 4294967295
	e = y & c
	b = 32
	B = j(v(e) >> (uint(b) % 64))
	C = j(v(h) >> (uint(b) % 64))
	D = e & c
	E = h & c
	F = D * E
	G = j(v(F)>>(uint(b)%64)) + D*C
	H = G&c + B*E
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = A*h + A*e + B*C + j(v(G)>>(uint(b)%64)) + j(v(H)>>(uint(b)%64))
	*J(p.Add(a, u(d))) = H<<(uint(b)%64) | F&c
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	l = *J(p.Add(a, k[51]))
	R = *J(p.Add(a, v(u(d))+8))
	K = e - l*R
	if v(K) < v(l) {
		L = 0
	} else {
		L = l
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+base.I32_wrap_i64(K-L)*192)), 128, 4)))
	m.G0 = d + 16
	return X
}
func Fn53975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, n, o, q, e, r, s, t, f, w, z, c, x, A, d i
	var g, y, h, k, B i
	var C, D, E, F j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(b) {
		goto c
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
	n = 8
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = D
	k = b + 16
a:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	Fn54026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *I(p.Add(a, u(l0)))
	q = b - o
	e = q>>4 + 1
	if 268435456 <= u(e) {
		goto d
	}
	r = l - o
	s = r >> 3
	if u(e) < u(s) {
		goto e
	}
	t = e
f:
	if u(r) < 2147483632 {
		goto g
	}
	f = 268435455
h:
	w = Fn54025(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = w + q
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	x = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = F
	A = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, u(l0)))
	g = A - d
	y = c - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, y, d, g)
i:
	*I(p.Add(a, v(u(l0))+8)) = w + f<<4
	h = c + 16
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = y
	if d == 0 {
		k = h
		goto a
	}
	Fn9058(m, d)
	a = m.M
	k = h
	goto a
e:
	t = s
	goto f
g:
	f = t
	goto h
b:
	return
}
func Fn54566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var j, a, k, l, n, f, g, o, e, h, q, d, r, s, t i
	j = m.G0
	a = j - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 4))) = 0
	if l2 != 0 {
		goto d
	}
	Fn54556(m, l0, a+40, a+44)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(c, v(u(a))+40))
	f = a + 44
	g = l
e:
	o = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 4)))
	e = 0
	*I(p.Add(c, v(u(a))+32)) = e
	*I(p.Add(c, v(u(a))+12)) = e
	*B(p.Add(c, v(u(a))+8)) = b(e)
	*I(p.Add(c, u(a))) = 512
	*I(p.Add(c, v(u(a))+28)) = l2
	if l1 != 0 {
		goto f
	}
	h = 2
g:
	*I(p.Add(c, v(u(a))+4)) = h
	q = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(c, v(u(a))+36)) = q & 131071
	d = Fn53428(m, a, l1, l0, l0+8, 0, o, g, l0)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if d == 10 {
		goto a
	}
	if d == 43 {
		goto a
	}
	if d == 122 {
		goto a
	}
	Fn58989(m, 942998, 507107, 1646)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = l2 + 4
	g = (n + 511) & -512
	goto e
b:
	return 0
f:
	h = 66
	goto g
a:
	m.G0 = a + 48
	return d
c:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, l, n, c, f, d, e, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = w
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 512
	*I(p.Add(a, v(u(b))+8)) = 504916
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	Fn52839(m, l0+20, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l != 1 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	if n&-2 != 4 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if 12 < u(c) {
		goto c
	}
	if c == 12 {
		goto a
	}
	f = *I(p.Add(a, k[52]))
	if u(l1) <= u(f<<(uint(c)%32)) {
		goto a
	}
	d = c
d:
	e = d + 1
	if d == 11 {
		goto e
	}
	if u(f<<(uint(e)%32)) < u(l1) {
		d = e
		goto d
	}
e:
	*I(p.Add(a, v(u(l0))+84)) = e
a:
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l0, i(48))
	if q != 1 {
		goto f
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(48), r)
	s = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[47])) = x + 1
f:
	m.G0 = b + 16
	return
b:
	return
c:
	Fn58989(m, 1063271, 338043, 900)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, d, e, n, c, o, y, z, q, A, r, f, s, b, t, w i
	var B, C, g, h, k, D, l i
	var E j
	_, _ = z, D
	x = m.G0
	d = x - 16
	m.G0 = d
	e = 1
	n = Fn9478(m, l2)
	a = m.M
	c = n + e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if u(o) < u(c) {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	z = Fn9465(m, y, l2)
	a = m.M
	*I(p.Add(a, v(u(l1))+48)) = c
	l = e
a:
	m.G0 = d + 16
	return l
c:
	if u(c) < 4001 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 931480
	q = 0
	Fn52178(m, 1680, q, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = q
	goto a
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if o != 0 {
		goto e
	}
	b = c
f:
	t = (b + 7) & -8
	E = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(s)+base.I64_extend_i32_u(t)) <= v(E) {
		g = f
		h = s
		goto g
	}
	w = Fn59052(m, r, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	g = w
	h = C
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = h + t
	k = g + h
	if b == 0 {
		goto h
	}
	base.MemoryFill(m, k, i(0), b)
h:
	D = Fn9465(m, k, l2)
	a = m.M
	*I(p.Add(a, v(u(l1))+52)) = b
	*I(p.Add(a, v(u(l1))+48)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))) = k
	l = e
	goto a
b:
	return 0
e:
	b = n&-256 + 256
	goto f
}
func Fn55790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, y, z, A, B, C, D, E, c, e, f, g, d, h, k, l i
	var b, n, o, q, r, s, t, w j
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+l2*12)), 0, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 2))))
	switch C & 1023 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	}
f:
	return
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = 24
	k = 65280
	l = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d<<(uint(h)%32) | d&k<<(uint(l)%32) | (i(u(d)>>(uint(l)%32))&k | i(u(d)>>(uint(h)%32)))
	goto f
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = 24
	f = 65280
	g = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c<<(uint(e)%32) | c&f<<(uint(g)%32) | (i(u(c)>>(uint(g)%32))&f | i(u(c)>>(uint(e)%32)))
	return
c:
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = 56
	o = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	w = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b<<(uint(n)%64) | b&o<<(uint(q)%64) | (b&r<<(uint(s)%64) | b&t<<(uint(w)%64)) | (j(v(b)>>(uint(w)%64))&t | j(v(b)>>(uint(s)%64))&r | (j(v(b)>>(uint(q)%64))&o | j(v(b)>>(uint(n)%64))))
	return
b:
	Fn55789(m, l0, l1, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	return
a:
	Fn55788(m, l0, l1, l3)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
g:
	return
}
func Fn55862(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, l, b, c, n, G, d, o, J, q, r, K, e, s, t i
	var w, f, L, g, x, N, y, z, O, A, C, D, E, F i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	l = *I(p.Add(a, v(u(l0))+36))
	if u(l) <= u(j) {
		F = h
	} else {
		b = h
		c = j
		for {
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			if n == 0 {
				d = 1
			} else {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11166912, 4)))
				d = G
			}
			if i(1)<<(uint(b)%32)&294913 != 0 {
			} else {
				*I(p.Add(a, v(u(l0))+68)) = c
				*I(p.Add(a, v(u(l0))+64)) = b
			}
			o = 1
			J = i(*T(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(o)%32)+i(k[53]))), 0, 2))))
			q = d & 255
			r = J + q
			K = i(*T(p.Add(a, base.MemoryEA(m, v(u(r<<(uint(o)%32)+i(k[54]))), 0, 2))))
			if b == K {
				A = r
			} else {
				e = b
				s = d
				t = q
				for {
					w = 1
					f = i(*T(p.Add(a, base.MemoryEA(m, v(u(e<<(uint(w)%32)+i(k[55]))), 0, 2))))
					if w<<(uint(e)%32)&55728 == 0 {
						g = s
					} else {
						L = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11168144, 4)))
						g = L
					}
					x = 1
					N = i(*T(p.Add(a, base.MemoryEA(m, v(u(f<<(uint(x)%32)+i(k[53]))), 0, 2))))
					y = g & 255
					z = N + y
					O = i(*H(p.Add(a, base.MemoryEA(m, v(u(z<<(uint(x)%32)+i(k[54]))), 0, 2))))
					if f&65535 != O {
						e = f
						s = g
						t = y
						continue
					}
					break
					break
				}
				A = z
			}
			C = 1
			D = i(*T(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(C)%32))), 11168192, 2))))
			E = c + C
			if E != l {
				b = D
				c = E
				continue
			}
			break
			break
		}
		F = D
	}
	return F
}
func Fn55875(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, l, b, c, n, G, d, o, J, q, r, K, e, s, t i
	var w, f, L, g, x, N, y, z, O, A, C, D, E, F i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	l = *I(p.Add(a, v(u(l0))+36))
	if u(l) <= u(j) {
		F = h
	} else {
		b = h
		c = j
		for {
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
			if n == 0 {
				d = 1
			} else {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11168256, 4)))
				d = G
			}
			if i(1)<<(uint(b)%32)&81921 != 0 {
			} else {
				*I(p.Add(a, v(u(l0))+68)) = c
				*I(p.Add(a, v(u(l0))+64)) = b
			}
			o = 1
			J = i(*T(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(o)%32)+i(k[56]))), 0, 2))))
			q = d & 255
			r = J + q
			K = i(*T(p.Add(a, base.MemoryEA(m, v(u(r<<(uint(o)%32)+i(k[57]))), 0, 2))))
			if b == K {
				A = r
			} else {
				e = b
				s = d
				t = q
				for {
					w = 1
					f = i(*T(p.Add(a, base.MemoryEA(m, v(u(e<<(uint(w)%32)+i(k[58]))), 0, 2))))
					if w<<(uint(e)%32)&28080 == 0 {
						g = s
					} else {
						L = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11169488, 4)))
						g = L
					}
					x = 1
					N = i(*T(p.Add(a, base.MemoryEA(m, v(u(f<<(uint(x)%32)+i(k[56]))), 0, 2))))
					y = g & 255
					z = N + y
					O = i(*H(p.Add(a, base.MemoryEA(m, v(u(z<<(uint(x)%32)+i(k[57]))), 0, 2))))
					if f&65535 != O {
						e = f
						s = g
						t = y
						continue
					}
					break
					break
				}
				A = z
			}
			C = 1
			D = i(*T(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(C)%32))), 11169520, 2))))
			E = c + C
			if E != l {
				b = D
				c = E
				continue
			}
			break
			break
		}
		F = D
	}
	return F
}
func Fn56022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, a4, al, am, an, q, a5, ao, r, a6, ap, s, aq, ar, a7, t i
	var a8, w, a9, k, as, x, at, y, z, au, A, C, av, D, aw, E i
	var ax, ay, az, aA, aB, ba, bb, aC, F, G, aD, K, aE, L, aF, aG i
	var l, aH, N, O, bc, P, bd, e, be, c, f, bf, Q, bg, R, S i
	var bh, aI, n, aJ, bi, bj, T, bk, aK, U, V, aL, W, aM, X, aN i
	var aO, aP, o, Y, aQ, Z, aa, aR, ab, aS, ac, aT, aU, bl, bm, ad i
	var ae, aV, af, aW, ag, aX, aY, ah, ai, aZ, aj, a0, ak, a1, a2, d i
	var bn, g i
	var bo j
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 720, 8))) = bo
	a4 = *I(p.Add(a, v(u(l0))+648))
	if a4 != 0 {
		goto j
	}
	al = 1
	am = *I(p.Add(a, v(u(l0))+456))
	if am != 0 {
		goto k
	}
	an = 160
l:
	q = Fn9060(m, al, an*l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	if q == 0 {
		g = al
		goto c
	}
	*I(p.Add(a, v(u(l0))+708)) = q
	if am != 0 {
		ap = q
		goto e
	}
m:
	s = 1
	aq = *I(p.Add(a, v(u(l0))+572))
	ar = Fn9060(m, s, aq<<(uint(s)%32))
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	if ar == 0 {
		g = s
		goto c
	}
	*I(p.Add(a, v(u(l0))+716)) = ar
	t = 0
	a8 = *I(p.Add(a, v(u(l0))+564))
	w = a8 + 132
	a9 = m.G0
	k = a9 - 16
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if u(x) <= u(as) {
		aB = t
		goto f
	}
	at = 0
	y = as
	z = -1
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if au == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = au
	A = 0
	C = k + 8
p:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if av == 0 {
		goto q
	}
	D = 0
	aw = z - A
r:
	E = 1
	ax = aw + E
	if i(u(av)>>(uint(D)%32))&E == 0 {
		D = D + E
		aw = ax
		goto r
	}
	l = ax
g:
	if u(aq) <= u(l) {
		g = t
		goto c
	}
	aH = 0
	N = l
	O = aH
s:
	bc = *I(p.Add(a, v(u(l0))+716))
	P = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(bc+N<<(uint(P)%32))), 0, 2))) = h(O)
	bd = *I(p.Add(a, v(u(l0))+564))
	e = bd + 132
	be = m.G0
	c = be - 16
	f = N + P
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(bf) <= u(f) {
		d = -1
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	bg = *I(p.Add(a, u(e)))
	R = i(u(f) >> 5)
	S = bg + R<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bh
	aI = 3
	n = i(u(f)>>(uint(aI)%32)) & aI
	if n == 0 {
		goto h
	}
	if n == 0 {
		goto h
	}
	base.MemoryFill(m, c+8, i(0), n)
h:
	aJ = c + 8 | n
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	bj = bi & (i(255) << (uint(f&7) % 32))
	*B(p.Add(a, u(aJ))) = b(bj)
	T = *I(p.Add(a, v(u(c))+8))
	if S != Q {
		goto t
	}
	bk = *I(p.Add(a, v(u(e))+8))
	aK = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = T & (bk ^ aK)
	U = 0
	V = f&-32 + aK
u:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+U)), 0, 1))))
	if aL == 0 {
		goto v
	}
	W = 0
	aM = V
w:
	X = 1
	aN = aM + X
	if i(u(aL)>>(uint(W)%32))&X == 0 {
		W = W + X
		aM = aN
		goto w
	}
	d = aN
a:
	bn = *I(p.Add(a, v(u(l0))+572))
	if u(d) < u(bn) {
		N = d
		O = O + P
		goto s
	}
	g = aH
c:
	return g
e:
	*I(p.Add(a, v(u(l0))+712)) = ap + l1*160
	goto m
j:
	ao = 1
	r = Fn9060(m, ao, l1*320)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	if r == 0 {
		g = ao
		goto c
	}
	*I(p.Add(a, v(u(l0))+708)) = r
	ap = r
	goto e
k:
	an = 320
	goto l
d:
	return 0
i:
	l = -1
	goto g
f:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bb = *I(p.Add(a, v(u(w))+8))
	aC = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = ba & (bb ^ aC)
	F = t
	G = aB + aC
x:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+12+F)), 0, 1))))
	if aD == 0 {
		goto y
	}
	K = 0
	aE = G
z:
	L = 1
	aF = aE + L
	if i(u(aD)>>(uint(K)%32))&L == 0 {
		K = K + L
		aE = aF
		goto z
	}
	l = aF
	goto g
A:
	aB = az << 5
	goto f
o:
	az = at + 1
	aA = y + 4
	if u(aA) < u(x) {
		at = az
		y = aA
		z = z + 32
		goto n
	}
	goto A
q:
	ay = A + -8
	if ay != -32 {
		A = ay
		C = C + 1
		goto p
	}
	goto i
y:
	aG = F + 1
	if aG != 4 {
		F = aG
		G = G + 8
		goto x
	}
	goto i
b:
	d = -1
	goto a
t:
	if T != 0 {
		goto B
	}
	aP = S
	o = R<<5 | 31
C:
	Y = aP + 4
	if u(Q) <= u(Y) {
		goto D
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aQ == 0 {
		aP = Y
		o = o + 32
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aQ
	Z = 0
	aa = o
E:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+Z)), 0, 1))))
	if aR == 0 {
		goto F
	}
	ab = 0
	aS = aa
G:
	ac = 1
	aT = aS + ac
	if i(u(aR)>>(uint(ab)%32))&ac == 0 {
		ab = ab + ac
		aS = aT
		goto G
	}
	d = aT
	goto a
v:
	aO = U + 1
	if aO != 4 {
		U = aO
		V = V + 8
		goto u
	}
	goto b
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = T
	ah = 0
	ai = R<<5 + -1
H:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+ah)), 0, 1))))
	if aZ == 0 {
		goto I
	}
	aj = 0
	a0 = ai
J:
	ak = 1
	a1 = a0 + ak
	if i(u(aZ)>>(uint(aj)%32))&ak == 0 {
		aj = aj + ak
		a0 = a1
		goto J
	}
	d = a1
	goto a
D:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bm = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bl & (bm ^ -1)
	ad = 0
	ae = c + 12
K:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if aV == 0 {
		goto L
	}
	af = 0
	aW = o - ad
M:
	ag = 1
	aX = aW + ag
	if i(u(aV)>>(uint(af)%32))&ag == 0 {
		af = af + ag
		aW = aX
		goto M
	}
	d = aX
	goto a
F:
	aU = Z + 1
	if aU != 4 {
		Z = aU
		aa = aa + 8
		goto E
	}
	goto b
L:
	aY = ad + -8
	if aY != -32 {
		ad = aY
		ae = ae + 1
		goto K
	}
	goto b
I:
	a2 = ah + 1
	if a2 != 4 {
		ah = a2
		ai = ai + 8
		goto H
	}
	goto b
	goto b
}
func Fn56129(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, h, e, A, k, l, n, B, C, o, q, b, D i
	var r, E, s, t, w, F, x, G, y, H, z i
	var K j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	if f == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+564))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
		if u(d) <= u(g) {
			n = 0
		} else {
			h = 0
			e = g
			for {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				k = base.I32_popcnt(A) + h
				l = e + 4
				if u(l) < u(d) {
					h = k
					e = l
					continue
				}
				break
				break
			}
			n = k
		}
		B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		C = *I(p.Add(a, v(u(c))+140))
		o = base.I32_popcnt(B&(C^-1)) + n
		if o == 0 {
			y = f
		} else {
			q = o
			b = 140
			for {
				D = *I(p.Add(a, v(u(l0))+708))
				r = D + b
				E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
				Fn9058(m, E)
				a = m.M
				s = 0
				*I(p.Add(a, u(r))) = s
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
				if t == s {
				} else {
					w = t + b
					F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
					Fn9058(m, F)
					a = m.M
					*I(p.Add(a, u(w))) = 0
				}
				x = q + -1
				if x != 0 {
					q = x
					b = b + 160
					continue
				}
				break
				break
			}
			G = *I(p.Add(a, v(u(l0))+708))
			y = G
		}
		Fn9058(m, y)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 8))) = 0
		H = *I(p.Add(a, v(u(l0))+504))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 720, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(H)), 72, 8))) = K
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	if z == 0 {
	} else {
		Fn9058(m, z)
		a = m.M
		*I(p.Add(a, v(u(l0))+716)) = 0
	}
	return
}
func Fn56144(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, d, h, e, A, k, l, n, B, C, o, q, b, D i
	var r, E, s, t, w, F, x, G, y, H, z i
	var K j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if f == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
		if u(d) <= u(g) {
			n = 0
		} else {
			h = 0
			e = g
			for {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				k = base.I32_popcnt(A) + h
				l = e + 4
				if u(l) < u(d) {
					h = k
					e = l
					continue
				}
				break
				break
			}
			n = k
		}
		B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		C = *I(p.Add(a, v(u(c))+140))
		o = base.I32_popcnt(B&(C^-1)) + n
		if o == 0 {
			y = f
		} else {
			q = o
			b = 140
			for {
				D = *I(p.Add(a, v(u(l0))+156))
				r = D + b
				E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
				Fn9058(m, E)
				a = m.M
				s = 0
				*I(p.Add(a, u(r))) = s
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
				if t == s {
				} else {
					w = t + b
					F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
					Fn9058(m, F)
					a = m.M
					*I(p.Add(a, u(w))) = 0
				}
				x = q + -1
				if x != 0 {
					q = x
					b = b + 160
					continue
				}
				break
				break
			}
			G = *I(p.Add(a, v(u(l0))+156))
			y = G
		}
		Fn9058(m, y)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 8))) = 0
		H = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-48)), 0, 4)))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(H)), 72, 8))) = K
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if z == 0 {
	} else {
		Fn9058(m, z)
		a = m.M
		*I(p.Add(a, v(u(l0))+164)) = 0
	}
	return
}
func Fn56195(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, c, d, e, l, f, n, o, q, r, g, s, t, w i
	var x, h, y, z, A i
	_ = j
	b = m.G0
	j = Fn58181(m, l0+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	Fn9058(m, c)
	a = m.M
b:
	d = *I(p.Add(a, v(u(l0))+76))
	if d == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+80)) = d
	Fn9058(m, d)
	a = m.M
c:
	e = *I(p.Add(a, v(u(l0))+64))
	if e == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+68)) = e
	Fn9058(m, e)
	a = m.M
d:
	l = *I(p.Add(a, v(u(l0))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if f == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+36))
	m.T0[f].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
e:
	r = *I(p.Add(a, v(u(l0))+32))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if g == 0 {
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+20))
	m.T0[g].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
g:
	x = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if h == 0 {
		goto i
	}
	y = *I(p.Add(a, v(u(l0))+4))
	m.T0[h].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto j
	}
i:
	return l0
a:
	return 0
f:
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
h:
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
j:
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
func Fn56651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, r, s, k, t, l, n, w, x, y, z, A, e i
	var o, q i
	var d j
	_, _ = r, w
	c = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	g = l0 + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4))) = c
	*I(p.Add(a, v(u(l0))+4)) = 10
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, v(u(l0))+540)) = d
	h = l0 + 28
	*I(p.Add(a, v(u(l0))+12)) = h
	f = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = c
	*I(p.Add(a, u(g))) = h
	r = 20
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	k = 1
	t = s + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(t))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8))) = d
	l = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1092, 4))) = c
	*J(p.Add(a, v(u(l0))+1084)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = c
	n = l0 + 572
	*I(p.Add(a, v(u(l0))+556)) = n
	*I(p.Add(a, u(l))) = n
	w = 564
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(564), 4)))))
	y = x + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(564), 4))), u(y))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1100, 4))) = c
	*B(p.Add(a, v(u(l0))+1098)) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1112, 4))) = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1148, 8))) = -4294967296
	o = 65280
	q = 8
	*I(p.Add(a, v(u(l0))+1144)) = e<<(uint(f)%32) | e&o<<(uint(q)%32) | (i(u(e)>>(uint(q)%32))&o | i(u(e)>>(uint(f)%32)))
	return l0
}
func Fn56822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, z, l, c, n, o, A, e, f, C, D, E, g, F, h i
	var G, H, K, L, q, N, O, d, k, r, s, t, P, Q, R, w i
	var S, x, T, U, V, W, X, Y i
	var Z j
	_, _ = G, N
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	c = l0 + 8
	n = 1
	Fn57558(m, c, n)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	A = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1100, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o<<2+f)), 14862256, 1))))
	if C != n {
		goto c
	}
	*I(p.Add(a, v(u(l0))+1108)) = f
c:
	if f != 2 {
		g = e
		goto b
	}
	if o != 2 {
		g = e
		goto b
	}
	Fn57556(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+1108)) = 2
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	g = E
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1116, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 241
	*I(p.Add(a, v(u(b))+8)) = 506617
	Z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = Z
	h = 0
	G = Fn53750(m, l, l+8, 2, h, h, b, c, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn56777(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 184, 4)))
	N = Fn56823(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	k = 24
	r = 65280
	s = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1144, 4))) = d<<(uint(k)%32) | d&r<<(uint(s)%32) | (i(u(d)>>(uint(s)%32))&r | i(u(d)>>(uint(k)%32)))
	if l2 != 0 {
		goto d
	}
	t = 11
e:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 32, 4)))
	if R&16384 != 0 {
		goto f
	}
	w = t
g:
	Fn57541(m, q+k, w, 2, l0+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = Fn56819(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	Fn56821(m, l0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1148, 4)))
	Fn56666(m, W, X, 0, c)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 16
		return x
	}
a:
	return 0
d:
	t = 12
	goto e
f:
	w = 19
	goto g
}
func Fn56938(m *base.Module) {
	a := m.M
	var x, f, y, z, A, B, C, D, E, F, g, G, H, J, b, h i
	var j, K, L, N, c, l, O, n, d, P, o, Q, R, q, e, r i
	var s, t, w, S, T, U, V, W, X i
	_, _, _ = y, Q, U
	x = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18411420, 4)))
	if f == x {
		goto c
	}
	y = Fn9373(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	*I(p.Add(a, k[59])) = A
c:
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn57691(m, B+98544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, k[60]))
	Fn53150(m, D+98492)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18517128, 4)))
	if g == F {
		goto d
	}
	G = 0
	H = *I(p.Add(a, k[60]))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 98524, 4)))
	b = J + 32
	h = g
	j = G
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if K == 0 {
		c = h
		goto f
	}
	Fn57691(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, k[61]))
	c = N
f:
	l = j + 1
	if u(l) < u(c) {
		b = b + 40
		h = c
		j = l
		goto e
	}
d:
	O = 0
	n = *I(p.Add(a, k[62]))
	if n == O {
		goto g
	}
	d = n
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9058(m, P)
	a = m.M
	o = *I(p.Add(a, u(d)))
	if o != 0 {
		d = o
		goto h
	}
g:
	Q = 18411376
	R = *I(p.Add(a, base.MemoryEA(m, 18411376, 12, 4)))
	if R == 0 {
		goto i
	}
	q = *I(p.Add(a, k[62]))
	if q == 0 {
		goto j
	}
	e = q
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9018(m, e, 16)
	a = m.M
	if r != 0 {
		e = r
		goto k
	}
j:
	s = 0
	*I(p.Add(a, k[62])) = s
	t = *I(p.Add(a, k[63]))
	if t == s {
		goto b
	}
	w = t << 2
	if w == 0 {
		goto b
	}
	S = *I(p.Add(a, k[64]))
	base.MemoryFill(m, S, i(0), w)
b:
	*I(p.Add(a, k[65])) = 0
i:
	T = *I(p.Add(a, k[60]))
	U = Fn56940(m, T)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		W = 0
		X = *I(p.Add(a, k[60]))
		Fn9058(m, X)
		a = m.M
		*I(p.Add(a, k[60])) = W
		return
	}
a:
	return
}
func Fn57094(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var q, c, r, s, t, b, w, x, y, z, A, h, C, D i
	var E, F, d, G, H, l, n, e, o, K, L, N, f, O, g, P j
	_, _ = r, C
	q = m.G0
	c = q - 16
	m.G0 = c
	if v(l1) < 8192 {
		goto b
	}
	if u(base.I32_wrap_i64(l1)&508+-508) < 4294966800 {
		goto b
	}
	E = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	F = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))))
	if v(l1) < v(E+F) {
		goto a
	}
	d = 0
e:
	r = Fn57092(m, l0+384, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	H = j(*U(p.Add(a, v(u(l0))+384)))
	if v(l1) < v(G+H) {
		f = d
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 20000
	l = 1
	n = d + l
	t = m.G0
	b = t - 16
	m.G0 = b
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if e < l {
		goto d
	}
	o = base.I64_div_u_s(e, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	K = o*3294967296 + e
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(K)
	w = m.G1
g:
	x = Fn9094(m, b, b)
	a = m.M
	if x != -1 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4)))
	if y == 27 {
		goto g
	}
d:
	m.G0 = b + 16
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	N = j(*U(p.Add(a, v(u(l0))+384)))
	if v(L+N) <= v(l1) {
		d = n
		goto e
	}
	f = n
f:
	if f == 0 {
		goto a
	}
	z = 0
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427049, 1))))
	if A&2 == z {
		goto a
	}
	h = 0
	C = 18449464
	O = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, h, i(18449464), 8)))))
	g = O + f
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, h, i(18449464), 8))), v(g))
	P = *J(p.Add(a, base.MemoryEA(m, 0, 18449472, 8)))
	if g <= P {
		goto a
	}
	*J(p.Add(a, k[66])) = g
a:
	m.G0 = c + 16
	return
b:
	Fn58989(m, 1427081, 513793, 1126)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn57718(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var b, y, z, A, c, B, C i
	var d, e, f, g, h, k, l, n, o, q, r, s, t, w, x j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if l1 == 0 {
		goto b
	}
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	n = l2<<(uint(d)%64) | l2&e<<(uint(f)%64) | (l2&g<<(uint(h)%64) | l2&k<<(uint(l)%64)) | (j(v(l2)>>(uint(l)%64))&k | j(v(l2)>>(uint(h)%64))&g | (j(v(l2)>>(uint(f)%64))&e | j(v(l2)>>(uint(d)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	c = b + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(y+(A+-1)&c)), 0, 8))) = n
	if l3 == z {
		goto a
	}
	Fn57774(m, c, 8, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	return
a:
	return
b:
	if l3 == 0 {
		goto d
	}
	Fn57542(m, b+56, l2, l3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
c:
	return
d:
	o = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	w = 4278190080
	x = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l2<<(uint(o)%64) | l2&q<<(uint(r)%64) | (l2&s<<(uint(t)%64) | l2&w<<(uint(x)%64)) | (j(v(l2)>>(uint(x)%64))&w | j(v(l2)>>(uint(t)%64))&s | (j(v(l2)>>(uint(r)%64))&q | j(v(l2)>>(uint(o)%64))))
	goto a
}
func Fn57987(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, f, g, d, r, s, t, w, h, x, y, z, A, C i
	var k, l, c, D, E, e, F, G, H, K, n, L i
	var N j
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 93, 1))))
	g = q - f
	d = *I(p.Add(a, v(u(l0))+88))
	if f != 1 {
		k = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 308
	*I(p.Add(a, v(u(b))+8)) = 505635
	N = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = N
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	h = Fn54006(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn53884(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = C
	k = d + 72
b:
	if g == 0 {
		goto c
	}
	l = g
	c = k + 16
d:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	e = Fn53981(m, D, E, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = K
	n = l + -1
	if n != 0 {
		l = n
		c = c + 72
		goto d
	}
c:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn58989(m, 205156, 504628, 1641)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58357(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, N, O, f, r, P, s, t, w, g, x, Q, y, z, h, A j
	var c, e, b, B, C, D, E, F, G, H, l, R, K, L j
	var S, d, n, o, T, V, W i
	_ = T
	q = 0
	S = m.G0
	d = S - 16
	m.G0 = d
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	n = 14870720
	f = q
	r = q
	for {
		P = *J(p.Add(a, base.MemoryEA(m, v(u(n+base.I32_wrap_i64(j(v(O)>>(uint(f)%64)))&255<<6)), 0, 8)))
		s = P ^ r
		t = f + 8
		if t != 64 {
			n = n + 8
			f = t
			r = s
			continue
		}
		break
		break
	}
	w = 0
	o = 14870720
	g = w
	x = w
	for {
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(s^N)>>(uint(g)%64)))&255<<6)), 0, 8)))
		y = Q ^ x
		z = g + 8
		if z != 64 {
			o = o + 8
			g = z
			x = y
			continue
		}
		break
		break
	}
	h = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	A = 0
	c = 4294967295
	e = y & c
	b = 32
	B = j(v(e) >> (uint(b) % 64))
	C = j(v(h) >> (uint(b) % 64))
	D = e & c
	E = h & c
	F = D * E
	G = j(v(F)>>(uint(b)%64)) + D*C
	H = G&c + B*E
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = A*h + A*e + B*C + j(v(G)>>(uint(b)%64)) + j(v(H)>>(uint(b)%64))
	*J(p.Add(a, u(d))) = H<<(uint(b)%64) | F&c
	T = 0
	l = *J(p.Add(a, k[51]))
	R = *J(p.Add(a, v(u(d))+8))
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	m.G0 = d + 16
	K = e - l*R
	if v(K) < v(l) {
		L = 0
	} else {
		L = l
	}
	return W + base.I32_wrap_i64(K-L)*192
}
func Fn58672(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, g, h, b, j, k, c, l, B, d, n, C, e i
	var o, q, r, f, s, t, w i
	_ = y
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = Fn58607(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l0)))
	Fn9058(m, A)
	a = m.M
	g = 0
	*I(p.Add(a, u(l0))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if b == g {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = 0
	*I(p.Add(a, v(u(b))+40)) = k
	if j == k {
		goto c
	}
	Fn9058(m, j+-16)
	a = m.M
c:
	Fn9058(m, b)
	a = m.M
b:
	c = *I(p.Add(a, u(h)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	d = l
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto e
	}
d:
	e = 36
f:
	o = l0 + e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		goto g
	}
	Fn9058(m, q)
	a = m.M
	*I(p.Add(a, u(o))) = 0
g:
	r = e + 12
	if r != 504 {
		e = r
		goto f
	}
	f = 0
h:
	s = l0 + 516 + f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		goto i
	}
	Fn9058(m, t)
	a = m.M
	*I(p.Add(a, u(s))) = 0
i:
	w = f + 12
	if w != 468 {
		f = w
		goto h
	}
	return
a:
	return
}
func Fn59285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var a, k, c, l, n, g, h, j, o, e, q, f, r, s, t, w i
	a = l1
	k = m.G0
	c = k - 16
	m.G0 = c
	if 127 < u(a) {
		goto b
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(c)), 12, 1))) = b(a)
	f = 1
c:
	if l3 == 0 {
		goto d
	}
	Fn59315(m, l3, l0, f)
	d = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *I(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(d, base.MemoryEA(m, v(u(s)), 8, 4)))
	m.T0[t].(func(*base.Module, i, i, i))(m, l2, c+12, f)
	d = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 16
	return
b:
	if 2047 < u(a) {
		goto e
	}
	l = i(u(a)>>6) | 192
	*B(p.Add(d, base.MemoryEA(m, v(u(c)), 12, 1))) = b(l)
	e = 1
f:
	q = a&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(c+12+e)), 0, 1))) = b(q)
	f = e + 1
	goto c
e:
	if 65535 < u(a) {
		goto g
	}
	g = 2
	h = c + 13
	j = i(u(a)>>12) | -32
h:
	o = i(u(a)>>6)&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(h)), 0, 1))) = b(o)
	*B(p.Add(d, base.MemoryEA(m, v(u(c)), 12, 1))) = b(j)
	e = g
	goto f
g:
	n = i(u(a)>>12)&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(c)), 13, 1))) = b(n)
	g = 3
	h = c + 14
	j = i(u(a)>>18) | -16
	goto h
a:
	return
}
func Fn59667(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, f, n, o, q, r, s, g, h, j, t, w, x, a, d, y i
	var k, l, z, A, B, b i
	if 13311 < l1 {
		goto d
	}
	e = l1 << 1 & 65534
	f = i(*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if u(e) <= u(f) {
		h = l0
		j = f
		goto e
	}
	n = l0
	o = f
f:
	q = 1
	r = n + o&q<<(uint(q)%32)
	s = r + 4
	g = i(*H(p.Add(c, base.MemoryEA(m, v(u(r)), 4, 2))))
	if u(g) < u(e) {
		n = s
		o = g
		goto f
	}
	h = s
	j = g
e:
	if e != j&32766 {
		b = -1
		goto a
	}
	t = i(*H(p.Add(c, base.MemoryEA(m, v(u(h)), 2, 2))))
	if j&1 == 0 {
		b = t
		goto a
	}
	z = h
	A = t << 16
g:
	B = i(*H(p.Add(c, base.MemoryEA(m, v(u(z)), 4, 2))))
	b = A | B
a:
	return b
d:
	w = l1 << 6 & 65472
	x = (i(u(l1)>>9) + 13312) & 65534
	a = l0
b:
	d = i(*H(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 2))))
	if u(x) <= u(d) {
		goto h
	}
	y = 1
	a = a + d&y<<(uint(y)%32) + 4
	goto b
c:
	if w != l&65472 {
		b = k
		goto a
	}
	z = a
	A = l << 16 & 4128768
	goto g
h:
	k = -1
	if x != d&32766 {
		b = k
		goto a
	}
	l = i(*H(p.Add(c, base.MemoryEA(m, v(u(a)), 2, 2))))
	if u(w) <= u(l) {
		goto c
	}
	if base.I32_extend16_s(d) < 0 {
		b = k
		goto a
	}
	a = a + 6
	goto b
	goto c
}
func Fn59690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var d, a, e, f, g, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F i
	var c, G, K, L j
	_, _, _, _, _, _ = n, r, x, A, C, E
	d = m.G0
	a = d - 144
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 < e {
		goto c
	}
	if l4 == 0 {
		goto d
	}
	*I(p.Add(b, u(l5))) = 16
c:
	m.G0 = a + 144
	return
d:
	c = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8))) = c
	*J(p.Add(b, u(a))) = c
	Fn60355(m, a+80, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 2
	*H(p.Add(b, v(u(a))+12)) = h(g)
	*I(p.Add(b, v(u(a))+8)) = 11515044
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, a+80, a+8, l5)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	Fn60375(m, a+8, l3)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	C = Fn60353(m, a+8)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn60353(m, a+80)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		goto c
	}
a:
	return
b:
	z = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	A = Fn60353(m, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	r = Fn60353(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
f:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	x = Fn60353(m, a+8)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn60053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, w, e, g, n, x, o, y, z, A, C, D, c, q, h, r i
	var j, d, s i
	var E, t, G f
	l = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < w {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(l)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2+i(k[67]))), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = e
	g = e * 12
	if g != 0 {
		goto b
	}
	n = 11206224
	*I(p.Add(a, u(l0))) = n
	h = n
	r = 0
	j = e
c:
	if j < 1 {
		goto d
	}
	d = h
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 2147483649
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = 0
	s = d + 12
	if u(s) < u(h+r) {
		d = s
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+24)) = 0
	E = *F(p.Add(a, v(u(l0))+44))
	t = base.F32_convert_i32_s(j)
	*I(p.Add(a, v(u(l0))+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(E, t))
	G = *F(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(G, t))
a:
	return
b:
	x = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if o == x {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	z = m.T0[o].(func(*base.Module, i, i) i)(m, y, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	c = z
h:
	*I(p.Add(a, u(l0))) = c
	if c != 0 {
		goto i
	}
	*I(p.Add(a, u(l2))) = 7
	return
f:
	C = Fn9055(m, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto h
	}
g:
	return
i:
	q = *I(p.Add(a, v(u(l0))+28))
	h = c
	r = q * 12
	j = q
	goto c
}
func Fn60362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, E, f, c, r, g, s, t, b, w, h, d, F, x, j i
	var G, y, k, l, n, z, A, B, C, D, e i
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if o&1 != 0 {
		goto b
	}
	q = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = base.I32_extend16_s(o)
	if f < q {
		goto c
	}
	c = f >> 5
d:
	if l1 < c {
		goto e
	}
	r = c
f:
	if l1 < 0 {
		goto g
	}
	g = r
h:
	s = c - g
	if l2 < s {
		goto i
	}
	t = s
j:
	if l2 < 0 {
		goto k
	}
	b = t
l:
	if l3 != 0 {
		goto m
	}
	return base.B2i32(b == 0)
b:
	return 0
c:
	c = E
	goto d
e:
	r = l1
	goto f
g:
	g = 0
	goto h
i:
	t = l2
	goto j
k:
	b = q
	goto l
m:
	w = l4 << 1
	h = l3 + w
	if -1 < l5 {
		x = l5
		goto n
	}
	d = 0
o:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+w+d)), 0, 2))))
	if F != 0 {
		d = d + 2
		goto o
	}
	x = (d + 0) >> 1
n:
	if b != x {
		goto b
	}
	j = 1
	if b < j {
		e = j
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f&2 != 0 {
		goto p
	}
	y = G
q:
	k = y + g<<1
	if k == h {
		e = j
		goto a
	}
	l = h
	n = k
r:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	B = base.B2i32(z == A)
	if z != A {
		e = B
		goto a
	}
	C = 2
	D = n + C
	if u(D) < u(k+b<<1) {
		l = l + C
		n = D
		goto r
	}
	e = B
a:
	return e
p:
	y = l0 + 6
	goto q
}
func Fn60453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, g, r, s, t, w, x, d, y, z, h, A, b, e, f i
	var j, B, C, k, l, n, D, c i
	if l1 == 0 {
		c = l0
		goto a
	}
	if l0 == l1 {
		c = l0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < o {
		c = l0
		goto a
	}
	if l0 != 0 {
		goto d
	}
	q = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if g == q {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	s = m.T0[g].(func(*base.Module, i, i) i)(m, r, 112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = s
f:
	if d != 0 {
		b = d
		e = 1
		goto c
	}
	*I(p.Add(a, u(l2))) = 7
	return 0
a:
	return c
c:
	base.MemoryCopy(m, b, l1, i(112))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = f
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if j == f {
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	Fn60454(m, b, j, B, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
g:
	if e != 0 {
		goto h
	}
	k = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = k
	if e != 0 {
		goto j
	}
	l = 0
k:
	*I(p.Add(a, v(u(b))+96)) = l
	n = *I(p.Add(a, v(u(b))+4))
	if n == 0 {
		c = b
		goto a
	}
	Fn60455(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = b
	goto a
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if y != 19700503 {
		h = 0
		goto l
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	h = base.B2i32(z == 19641227)
l:
	Fn60451(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	b = l0
	e = h
	goto c
e:
	w = Fn9055(m, 112)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = w
		goto f
	}
b:
	return 0
h:
	k = 19641227
	goto i
j:
	l = 19700503
	goto k
}
func Fn60479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, d, e, f, j, y, z, k, g, l, N, A, C, D i
	var E, F, G, O, n, o, H, q, r, h, P, J, K, L, s, t i
	var Q, b i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	e = *I(p.Add(a, u(x)))
	f = *I(p.Add(a, u(w)))
	if e == f {
		goto d
	}
	j = 0
	if e == j {
		b = j
		goto a
	}
	if f == 0 {
		b = j
		goto a
	}
	y = 0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if z == y {
		E = f
		goto e
	}
	k = z
	g = f
	l = e + 1
f:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if k&255 != N {
		F = k
		G = g
		goto g
	}
	A = 1
	C = g + A
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if D != 0 {
		k = D
		g = C
		l = l + A
		goto f
	}
	E = C
e:
	F = 0
	G = E
g:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if F&255 != O {
		b = y
		goto a
	}
d:
	if d != c {
		goto h
	}
	return 1
a:
	return b
h:
	n = 0
	if d == n {
		b = n
		goto a
	}
	if c == 0 {
		b = n
		goto a
	}
	o = 0
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if H == o {
		s = c
		t = o
		goto b
	}
	q = d + 1
	r = H
	h = c
i:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if r&255 == P {
		goto j
	}
	s = h
	t = r
b:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	b = base.B2i32(t&255 == Q)
	goto a
c:
	s = K
	t = o
	goto b
j:
	J = 1
	K = h + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if L != 0 {
		q = q + J
		r = L
		h = K
		goto i
	}
	goto c
	goto c
}
func Fn60697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, q, f, g, h, d, r, j, s, k, t, w, e, x, y i
	var z, A, B, C, l, D, n, E, F, c i
	_, _ = z, E
	o = m.G0
	b = o - 528
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto c
	}
	h = g
	d = f + 4
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if r != 0 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j == 0 {
		goto c
	}
	h = j
	d = d + 4
	goto d
b:
	m.G0 = b + 528
	return c
c:
	k = -1
	t = Fn52070(m, b+16, l1, 9359917, 863370, 6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = Fn52174(m, t, 0, 335577088, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e < 0 {
		c = k
		goto b
	}
	Fn60667(m, e, 0, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn52215(m, e, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn52070(m, b+16, l1, 9359917, 765135, 6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = Fn52174(m, B, 0, 335577088, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l < 0 {
		c = k
		goto b
	}
	n = 0
	E = Fn52215(m, l, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = n
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 130813
	Fn52178(m, 1178, 0, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = 138
		goto b
	}
a:
	return 0
}
func Fn60986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, n, e, o, c, q, r, s, t, w, x, y, z, A, C, D i
	var E, f, g, F, h, k, G, H i
	var d, K, L, l, N j
	_ = w
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 != 0 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if n&64 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4)))
	if e == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(b))+124))
	c = o
	d = 0
f:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if K == -1 {
		goto g
	}
	L = *J(p.Add(a, v(u(b))+152))
	if j(v(L)>>(uint(d)%64))&1 == 0 {
		goto h
	}
g:
	l = d + 1
	if base.I64_extend_i32_u(e) != l {
		c = c + 8
		d = l
		goto f
	}
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 464, 4)))
	r = Fn60877(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4)))
	w = Fn52113(m, q, r, t, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 464, 4)))
	z = Fn60877(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4)))
	D = Fn52113(m, y, z, C, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(b))+304))
	if f == 0 {
		goto c
	}
	g = f << 3
	if g == 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(b))+124))
	base.MemoryFill(m, F, i(255), g)
c:
	h = i(*B(p.Add(a, v(u(b))+21)))
	if h == 0 {
		goto d
	}
	k = h << 3
	if k == 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(b))+128))
	base.MemoryFill(m, G, i(255), k)
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 8))) = N
i:
	return
h:
	*J(p.Add(a, v(u(b))+152)) = 0
	goto b
a:
	return
}
func Fn61091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, k, f, s, t, c, w, x, l, y, n, z, d, g, o i
	var A, C, D, E, j, q i
	e = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))) = b(r)
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	*H(p.Add(a, v(u(l1))+18)) = h(k)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))) = b(f)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 1))) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	c = 8
	w = k | t<<(uint(c)%32)
	*H(p.Add(a, v(u(l1))+18)) = h(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))) = b(x)
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))))
	y = l<<(uint(c)%32) | i(u(l)>>(uint(c)%32))
	*H(p.Add(a, v(u(l1))+14)) = h(y)
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	z = n<<(uint(c)%32) | i(u(n)>>(uint(c)%32))
	*H(p.Add(a, v(u(l1))+16)) = h(z)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 4)))
	g = 24
	o = 65280
	*I(p.Add(a, v(u(l1))+4)) = d<<(uint(g)%32) | d&o<<(uint(c)%32) | (i(u(d)>>(uint(c)%32))&o | i(u(d)>>(uint(g)%32)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	C = i(*B(p.Add(a, v(u(l0))+16)))
	D = i(*B(p.Add(a, v(u(l0))+15)))
	E = i(*B(p.Add(a, v(u(l0))+14)))
	*B(p.Add(a, v(u(l1))+23)) = b(e)
	*I(p.Add(a, u(l1))) = e
	j = A | C<<(uint(c)%32)
	*I(p.Add(a, v(u(l1))+8)) = D<<16 | E<<(uint(g)%32) | j
	if f == e {
		*I(p.Add(a, v(u(l1))+8)) = 0
		q = j
	} else {
		q = j + base.B2i32(f == 128)
	}
	*H(p.Add(a, v(u(l1))+12)) = h(q)
	return l0 + 18
}
func Fn61116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, W, X, w, aJ, k, Y, Z, aa, ab, ac, g, x, ad, ae, l i
	var aK, af, aL, y, aM, n, ag, ah, ai, aj, aN, ak, al, o, am, z i
	var an, ao, A, aO, q, r, aP, h, aQ, aR, aS, aT, aU, ap, aq, C i
	var D, ar, as, E, at, au, F, s, t, aV, aW, aX, av, aw, G, c i
	var J, d, ax, K, ay, L, az, N, aA, O, aB, aC, P, aD, aE, Q i
	var aF, R, aG, aH, S, e, f, U, aI i
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if V == 0 {
		goto d
	}
	W = *I(p.Add(a, u(l1)))
	X = V + -1
	g = X
	x = W
	ad = W & (i(1) << (uint(X) % 32))
e:
	*I(p.Add(a, v(u(l1))+4)) = g
	if ad == 0 {
		goto f
	}
	ae = l3 - l2
	if ae == 0 {
		goto b
	}
	base.MemoryFill(m, l2, i(32), ae)
	return
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(w) < u(aJ) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	ab = 0
h:
	*I(p.Add(a, u(l1))) = ab
	ac = *I(p.Add(a, u(l1)))
	g = 31
	x = ac
	ad = ac & -2147483648
	goto e
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = w + 4
	Y = 24
	Z = 65280
	aa = 8
	ab = k<<(uint(Y)%32) | k&Z<<(uint(aa)%32) | (i(u(k)>>(uint(aa)%32))&Z | i(u(k)>>(uint(Y)%32)))
	goto h
b:
	return
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(g) < u(l) {
		goto i
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 11538256, 4)))
	af = g - l
	o = aK & i(u(x)>>(uint(af)%32))
	am = af
j:
	*I(p.Add(a, v(u(l1))+4)) = am
	z = l2 + o
	if u(z) <= u(l3) {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	return
i:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 11538256, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(y) < u(aM) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aj = 0
m:
	*I(p.Add(a, u(l1))) = aj
	aN = *I(p.Add(a, u(l1)))
	ak = l - g
	al = 32 - ak
	o = i(j(i(u(aN)>>(uint(al)%32))) | j(aL&x<<(uint(ak)%32)))
	am = al
	goto j
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 4
	ag = 24
	ah = 65280
	ai = 8
	aj = n<<(uint(ag)%32) | n&ah<<(uint(ai)%32) | (i(u(n)>>(uint(ai)%32))&ah | i(u(n)>>(uint(ag)%32)))
	goto m
k:
	if o == 0 {
		goto n
	}
	base.MemoryFill(m, l2, i(32), o)
n:
	if z == l3 {
		goto b
	}
	an = -1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aO = *I(p.Add(a, v(u(l1))+4))
	q = z
	r = aO
o:
	if u(r) < u(A) {
		goto p
	}
	aP = *I(p.Add(a, u(l1)))
	C = r
	D = aP
q:
	ar = *I(p.Add(a, u(ao)))
	as = C - A
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(ar+i(u(D)>>(uint(as)%32))&i(j(an<<(uint(A)%32))^j(an))<<1)), 0, 2))))
	at = base.I32_extend16_s(E)
	if -1 < at {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(at)
	U = C - i(u(E)>>8)&31
s:
	aI = q + 1
	if aI != l3 {
		q = aI
		r = U
		goto o
	}
	*I(p.Add(a, v(u(l1))+4)) = U
t:
	goto b
p:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(h) <= u(aQ+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto t
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	aT = i(*B(p.Add(a, v(u(h))+1)))
	*I(p.Add(a, v(u(l1))+8)) = h + 3
	aU = *I(p.Add(a, u(l1)))
	ap = 24
	aq = aS | aU<<(uint(ap)%32) | aT<<8 | aR<<16
	*I(p.Add(a, u(l1))) = aq
	C = r + ap
	D = aq
	goto q
r:
	au = ar + E<<1
	F = D
	s = as
u:
	if u(s) <= 7 {
		goto v
	}
	G = F
	c = s
w:
	J = c + -8
	d = i(u(G) >> (uint(J) % 32))
	ax = au + i(u(d)>>6)&2
	K = i(*T(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	if -1 < K {
		goto x
	}
	e = K
	f = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	U = f
	goto s
c:
	e = S
	f = J
	goto a
v:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = t + 3
	av = 24
	aw = aW<<8 | (aX | F<<(uint(av)%32)) | aV<<16
	*I(p.Add(a, u(l1))) = aw
	G = aw
	c = s | av
	goto w
x:
	ay = ax + K<<1 + i(u(d)>>5)&2
	L = i(*T(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 2))))
	if !(-1 < L) {
		e = L
		f = c + -2
		goto a
	}
	az = ay + L<<1 + i(u(d)>>4)&2
	N = i(*T(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	if !(-1 < N) {
		e = N
		f = c + -3
		goto a
	}
	aA = az + N<<1 + i(u(d)>>3)&2
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if !(-1 < O) {
		e = O
		f = c + -4
		goto a
	}
	aB = 2
	aC = aA + O<<1 + i(u(d)>>(uint(aB)%32))&aB
	P = i(*T(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if !(-1 < P) {
		e = P
		f = c + -5
		goto a
	}
	aD = 1
	aE = aC + P<<(uint(aD)%32) + i(u(d)>>(uint(aD)%32))&2
	Q = i(*T(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))))
	if !(-1 < Q) {
		e = Q
		f = c + -6
		goto a
	}
	aF = aE + Q<<1 + d&2
	R = i(*T(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if !(-1 < R) {
		e = R
		f = c + -7
		goto a
	}
	aG = 1
	aH = aF + R<<(uint(aG)%32) + d<<(uint(aG)%32)&2
	S = i(*T(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))))
	if S < 0 {
		goto c
	}
	au = aH + S<<1
	F = G
	s = J
	goto u
	goto c
}
func Fn61125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, f, C, b, o, D, g, k, E, c, q, F, G, ai, r, J i
	var s, t, K, L, N, O, aj, P, Q, ak, w, R, S, U, al, x i
	var V, y, z, W, X, Y, Z, l, d, aa, ab, A, ac, am, an, ao i
	var n, ad, ap, ae, aq, af, ag, ar, B, ah i
	if l4 == 0 {
		X = l1
		Y = l3
		goto d
	}
	e = l1
	f = l3
	C = l4
e:
	b = C + -1
	o = i(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if o < 0 {
		goto f
	}
	D = e + o<<1
	if b == 0 {
		L = D
		N = f
		goto g
	}
	g = D
	k = f
	E = b
h:
	c = E + -1
	q = i(*T(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if q < 0 {
		goto i
	}
	Fn61125(m, l0, g+q<<1, l2, k, c, l5)
	a = m.M
b:
	s = i(j(i(1)<<(uint(c)%32)) | j(k))
	t = i(*T(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	if t < 0 {
		goto j
	}
	K = g + 2 + t<<1
	if c != 0 {
		g = K
		k = s
		E = c
		goto h
	}
	L = K
	N = s
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+N<<1)), 0, 2))) = h(O)
	aj = Fn61132(m, l0, O, L)
	a = m.M
	*I(p.Add(a, u(l2))) = aj
a:
	y = i(j(i(1)<<(uint(b)%32)) | j(f))
	z = i(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	if z < 0 {
		goto k
	}
	W = e + 2 + z<<1
	if b != 0 {
		e = W
		f = y
		C = b
		goto e
	}
	X = W
	Y = y
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+Y<<1)), 0, 2))) = h(Z)
	l = Z
	d = X
l:
	aa = l + 2
	ab = l << 1
	A = l0 + ab
	ac = i(*T(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if ac < 0 {
		goto m
	}
	am = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))) = h(am)
	an = i(*H(p.Add(a, u(d))))
	ao = Fn61132(m, l0, aa, d+an<<1)
	a = m.M
	n = ao
n:
	ad = i(*T(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 2))))
	if ad < 0 {
		goto c
	}
	ap = n + (l ^ -1)
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+2+ab)), 0, 2))) = h(ap)
	ae = d + 2
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	l = n
	d = ae + aq<<1
	goto l
k:
	af = i(2) << (uint(b) % 32)
	if af < 1 {
		goto o
	}
	ag = l0 + y<<1
	ar = z | (l5-b)<<8
	B = ag
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 2))) = h(ar)
	ah = B + 2
	if u(ah) < u(i(j(ag)+j(af))) {
		B = ah
		goto p
	}
o:
	return
f:
	S = i(2) << (uint(b) % 32)
	if S < 1 {
		goto a
	}
	U = l0 + f<<1
	al = (l5-b)<<8 | o
	x = U
q:
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(al)
	V = x + 2
	if u(V) < u(i(j(U)+j(S))) {
		x = V
		goto q
	}
	goto a
j:
	P = i(2) << (uint(c) % 32)
	if P < 1 {
		goto r
	}
	Q = l0 + s<<1
	ak = t | (l5-c)<<8
	w = Q
s:
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(ak)
	R = w + 2
	if u(R) < u(i(j(Q)+j(P))) {
		w = R
		goto s
	}
r:
	goto a
i:
	F = i(2) << (uint(c) % 32)
	if F < 1 {
		goto b
	}
	G = l0 + k<<1
	ai = (l5-c)<<8 | q
	r = G
t:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(ai)
	J = r + 2
	if u(J) < u(i(j(G)+j(F))) {
		r = J
		goto t
	}
	goto b
u:
	*I(p.Add(a, u(l2))) = n
	return
c:
	*H(p.Add(a, base.MemoryEA(m, v(u(A+2)), 0, 2))) = h(ad)
	goto u
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))) = h(ac)
	n = aa
	goto n
	goto c
}
func Fn61163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, c, o, q, r, d, s, t, g, w, x, h, y, j, z, A i
	var e, k, l, C, D, f i
	n = m.G0
	c = n - 16
	m.G0 = c
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if -1 < o {
		d = 0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 300, 4)))
	d = r
b:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if s&40 != 0 {
		goto c
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	g = d + t
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, l3, l4, g)
d:
	w = i(*H(p.Add(a, v(u(l1))+14)))
	f = l4 + w + d
a:
	m.G0 = c + 16
	return f
c:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2 + d + 2
e:
	h = *I(p.Add(a, v(u(c))+12))
	if u(l4) < u(h) {
		f = h
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	j = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, l1, d, c+12, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = j
	if j != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 456, 4)))
	k = Fn9478(m, e)
	a = m.M
	if 64 < u(k) {
		goto g
	}
	l = e
h:
	*I(p.Add(a, u(c))) = l
	Fn52178(m, 126, 64, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(D+496)), 0, 4))) = 126
		f = 0
		goto a
	}
f:
	return 0
g:
	l = e + k + -64
	goto h
}
func Fn61226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, d, b, r, l, N, O, n, P, e, g, s, Q, t, c, w i
	var R, S, x, y, T, j, z, U, A, C, V, k, D, W, X, E i
	var Y, F, Z, aa, ab, G, o, f, ac, ad, ae, J, af, K, q i
	L = m.G0
	d = L - 16
	m.G0 = d
	if l4 == 0 {
		goto e
	}
	b = l2
	r = 1
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))))
	if N&40 != 0 {
		goto g
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 14, 2))))
	k = O
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(k)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if u(W) < u(D+2) {
		goto i
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(k)
	X = *I(p.Add(a, v(u(l1))+40))
	E = X + 2
	*I(p.Add(a, v(u(l1))+40)) = E
	G = k
	o = E
j:
	f = G & 65535
	ac = *I(p.Add(a, v(u(l1))+44))
	if u(ac) < u(o+f) {
		goto k
	}
	if f == 0 {
		goto l
	}
	base.MemoryCopy(m, o, b, f)
l:
	ad = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l1))+40)) = ad + f
a:
	K = r + 1
	if u(K) <= u(l4) {
		b = b + l3
		r = K
		goto f
	}
e:
	q = 0
b:
	m.G0 = d + 16
	return q
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 1))))
	if P != 0 {
		goto m
	}
	A = n
	C = b
n:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 2))))
	k = C - b + V
	goto h
m:
	e = n
	g = b
o:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+14)), 0, 2))))
	if s&16 != 0 {
		goto p
	}
	c = g
q:
	if s&41 == 0 {
		goto r
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if w == 255 {
		goto s
	}
	x = w
	y = 1
t:
	j = c + y + x
c:
	z = e + 28
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 1))))
	if U != 0 {
		e = z
		g = j
		goto o
	}
	A = z
	C = j
	goto n
p:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	t = g + 1
	if Q == 0 {
		j = t
		goto c
	}
	c = t
	goto q
r:
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 2))))
	j = c + T
	goto c
s:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	x = R<<8 | S
	y = 3
	goto t
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	F = m.T0[Y].(func(*base.Module, i, i, i) i)(m, l1, d+14, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if F != 0 {
		q = F
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+40))
	ab = i(*H(p.Add(a, v(u(d))+14)))
	G = ab
	o = aa
	goto j
d:
	return 0
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	J = m.T0[ae].(func(*base.Module, i, i, i) i)(m, l1, b, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	if J != 0 {
		q = J
		goto b
	}
	goto a
	goto a
}
func Fn61303(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, g, r, b, h, s, j, t, e, k, w, x, c, y, l, z i
	var n, A, C, d, f, D, o, E, F, G i
	_, _, _ = C, E, F
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))))
	if q != 1 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+8))
	if g == r {
		goto a
	}
	b = g
	h = 0
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = Fn61015(m, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if j != 0 {
		e = j
		goto e
	}
	*I(p.Add(a, u(b))) = 0
	e = h
e:
	k = b + 16
	w = *I(p.Add(a, v(u(l0))+8))
	if k != w {
		b = k
		h = e
		goto c
	}
	c = e
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	Fn9058(m, y)
	a = m.M
	*I(p.Add(a, v(u(l0))+80)) = 0
	l = 18400816
	z = i(*B(p.Add(a, base.MemoryEA(m, 18400816, 0, 1))))
	if z&15 != 0 {
		goto g
	}
	n = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if A == n {
		goto h
	}
g:
	C = Fn9547(m, l, 0)
	a = m.M
h:
	d = *I(p.Add(a, v(u(l0))+72))
	f = *I(p.Add(a, v(u(l0))+68))
	if f == 0 {
		o = d
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18527744, 4)))
	o = D
i:
	if d == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = f
j:
	*I(p.Add(a, base.MemoryEA(m, 0, 18527744, 4))) = o
	E = Fn9550(m, 18400816)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 4)))
	Fn9058(m, l0)
	a = m.M
	if c == 0 {
		goto k
	}
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+496)), 0, 4))) = c
k:
	return c
a:
	c = 0
	goto f
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Fn9058(m, x)
	a = m.M
	goto a
d:
	return 0
}
func Fn61316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, q, r, s, t, f, b, w, g, x, h, j, y, z i
	var c, A, B, C, D, l, E, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if o <= l1 {
		goto c
	}
	d = l0 + 80
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2+i(k[68]))), 0, 4)))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 412, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+l1*68)), 32, 4)))
	b = *I(p.Add(a, v(u(l0))+48))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if w != 0 {
		goto d
	}
	g = Fn52206(m, b<<2+4, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = g
	if g == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 25375
	h = 0
	*I(p.Add(a, v(u(l0))+88)) = h
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, v(u(l0))+84)) = f
	if e == 16 {
		goto f
	}
	j = 1
g:
	*I(p.Add(a, v(u(l0))+100)) = j
	return 0
b:
	return n
c:
	l = 137
	E = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(E+496)), 0, 4))) = l
	n = l
	goto b
d:
	c = 0
	A = Fn60933(m, d, c, b, c, base.B2i32(e == 16), 25375, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		n = c
		goto b
	}
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+496)), 0, 4)))
	return D
a:
	return 0
e:
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+496)), 0, 4)))
	return z
f:
	j = -1
	goto g
}
func Fn61908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, s, g, d, t, h, w, l, n, x, y, z, o, A, B i
	var c, q, r i
	var e, C, D, E j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	s = 16777216
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(s))
	g = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(t))
		h = d + 4
		if h != 16384 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			A = 0
			base.AtomicStore32_8(m, l0, i(5), A)
		} else {
			l = i(u(l1) >> 12)
			n = l1 & 4095
			if n != 0 {
				x = l + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(x))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(l))
			}
			y = 0
			base.AtomicStore32_8(m, l0, i(5), y)
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(z) < 4097 {
			} else {
				o = 4096
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(o))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(o))
			}
		}
	} else {
		w = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
	}
	B = m.G0
	c = B - 32
	q = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	C = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[69]))), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[70]))), 0, 8))) = D
	E = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[71]))), 0, 8))) = E
	return 0
}
func Fn61926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, s, g, d, t, h, w, l, n, x, y, z, o, A, B i
	var c, q, r i
	var e, C, D, E j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	s = 16777216
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(s))
	g = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(t))
		h = d + 4
		if h != 16384 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			A = 0
			base.AtomicStore32_8(m, l0, i(5), A)
		} else {
			l = i(u(l1) >> 12)
			n = l1 & 4095
			if n != 0 {
				x = l + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(x))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(l))
			}
			y = 0
			base.AtomicStore32_8(m, l0, i(5), y)
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(z) < 4097 {
			} else {
				o = 4096
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(o))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(o))
			}
		}
	} else {
		w = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
	}
	B = m.G0
	c = B - 32
	q = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	C = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[69]))), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[70]))), 0, 8))) = D
	E = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[71]))), 0, 8))) = E
	return 0
}
func Fn62273(m *base.Module, l0 int32) {
	a := m.M
	var b, h, k, l, n, c, o, d, e, q, r, s, t, f, w, g j
	var x, y, z, A, B, C j
	var D, E, F i
	_, _, _ = D, E, F
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18699840, 8)))
	if b == 0 {
	} else {
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = h + b
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		D = 0
		l = *J(p.Add(a, base.MemoryEA(m, 0, 18699848, 8)))
		*J(p.Add(a, v(u(l0))+16)) = k + l
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, 0, 18699856, 8)))
		if v(n) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, 0, 18699864, 8)))
		if v(d) <= v(o) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	e = *J(p.Add(a, base.MemoryEA(m, 0, 18699872, 8)))
	if e == 0 {
	} else {
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = q + e
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		E = 0
		s = *J(p.Add(a, base.MemoryEA(m, 0, 18699880, 8)))
		*J(p.Add(a, v(u(l0))+48)) = r + s
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, 0, 18699888, 8)))
		if v(t) <= v(f) {
		} else {
			*J(p.Add(a, v(u(l0))+56)) = f
		}
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, 0, 18699896, 8)))
		if v(g) <= v(w) {
		} else {
			*J(p.Add(a, v(u(l0))+64)) = g
		}
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	F = 0
	y = *J(p.Add(a, base.MemoryEA(m, 0, 18699904, 8)))
	*J(p.Add(a, v(u(l0))+72)) = x + y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, 0, 18699912, 8)))
	*J(p.Add(a, v(u(l0))+80)) = z + A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, 0, 18699920, 8)))
	*J(p.Add(a, v(u(l0))+88)) = B + C
	return
}
func Fn62637(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, x, y, f, g, o, z, A, c, B, q, r, h, C, b, s i
	var D, t, E, k, F, l, w, G, n, H, K, L, N i
	var O, d, P, Q, R, S j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, v(u(l0))+72)) = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, v(u(l0))+76)) = x
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(y) <= u(e) {
		goto a
	}
	f = e
e:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if g == 0 {
		goto a
	}
	o = f & 255
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(z) <= u(o) {
		goto a
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	c = A + o*3904
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if B&3 != 2 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+76))
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(r) <= u(q) {
		goto b
	}
	h = q
f:
	C = m.G0
	b = C - 48
	m.G0 = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+24)) = O
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = D
	Fn62284(m, b, c)
	a = m.M
	t = 134
	if s&3 != 2 {
		k = t
		goto c
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if s != E {
		k = t
		goto c
	}
	P = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+32)) = P
	*I(p.Add(a, v(u(l0))+48)) = h
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(l0))+40)) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, v(u(l0))+56)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, v(u(l0))+64)) = S
	k = 0
c:
	m.G0 = b + 48
	if k == 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+76))
	l = F + 1
	*I(p.Add(a, v(u(l0))+76)) = l
	if u(l) < u(r) {
		h = l
		goto f
	}
b:
	w = 0
	*I(p.Add(a, v(u(l0))+76)) = w
	G = *I(p.Add(a, v(u(l0))+72))
	n = G + 1
	*I(p.Add(a, v(u(l0))+72)) = n
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(18574848), 4)))))
	if !(u(H) <= u(n)) {
		f = n
		goto e
	}
a:
	*I(p.Add(a, v(u(l0))+76)) = 0
	N = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+72)) = N + 1
	return 137
d:
	K = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = K
	L = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = L + 1
	return 0
	goto d
}
func Fn62783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, d, k, l, n, e, o, g, q, r, s, t, w, x, c i
	var y, z, A, C, h i
	var D j
	_, _ = w, A
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f == 0 {
		goto c
	}
	b = f
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	g = k
f:
	switch g & 65535 {
	case 0:
		goto g
	case 1:
		c = l0 + 32
		goto a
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
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		b = h
		d = d + 4
		goto d
	}
c:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto b
	}
	g = e
	goto f
a:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, b, D, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto l
	}
	goto b
k:
	c = l0 + 64
	goto a
j:
	c = l0 + 56
	goto a
i:
	c = l0 + 48
	goto a
h:
	c = l0 + 40
	goto a
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, b, q, r, 16044356)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
l:
	return 0
}
func Fn63253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, d, k, l, n, e, o, g, q, r, s, t, w, x, c i
	var y, z, A, C, h i
	var D j
	_, _ = w, A
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f == 0 {
		goto c
	}
	b = f
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	g = k
f:
	switch g & 65535 {
	case 0:
		goto g
	case 1:
		c = l0 + 32
		goto a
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
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		b = h
		d = d + 4
		goto d
	}
c:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto b
	}
	g = e
	goto f
a:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, j, i) i)(m, b, D, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto l
	}
	goto b
k:
	c = l0 + 64
	goto a
j:
	c = l0 + 56
	goto a
i:
	c = l0 + 48
	goto a
h:
	c = l0 + 40
	goto a
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, b, q, r, 16044356)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
l:
	return 0
}
func Fn63318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, n, o, q, r, s, c, t, d, w, x, y, b, f i
	var z i
	var e j
	_ = o
	g = m.G0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211266, 1))))
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+24))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(t-d) < 376 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = d + 376
	b = d
d:
	if b == 0 {
		goto e
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 930576
	*I(p.Add(a, u(b))) = 11561308
	z = 1
	*H(p.Add(a, v(u(b))+48)) = h(z)
	*I(p.Add(a, v(u(b))+36)) = 11561408
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
e:
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297224, 4))) = b
	return 0
a:
	return 0
c:
	w = Fn52150(m, c, 376)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = w
		goto d
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn63334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, n, o, q, r, s, c, t, d, w, x, y, b, f i
	var z i
	var e j
	_ = o
	g = m.G0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+24))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(t-d) < 376 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = d + 376
	b = d
d:
	if b == 0 {
		goto e
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 930576
	*I(p.Add(a, u(b))) = 11561540
	z = 1
	*H(p.Add(a, v(u(b))+48)) = h(z)
	*I(p.Add(a, v(u(b))+36)) = 11561408
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
e:
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004472, 4))) = b
	return 0
a:
	return 0
c:
	w = Fn52150(m, c, 376)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = w
		goto d
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64881(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, f, o, q, r, h, d, j, s, t, w, x, c, k, g i
	var y, z, l, A, C, D, E i
	_ = s
	n = m.G0
	e = n - 16
	m.G0 = e
	f = Fn9646(m, e+4, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = m.G1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+560)), 0, 1))))
	if r&1 != 0 {
		goto b
	}
	h = m.G1
	d = h + 548
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = j
	*I(p.Add(a, v(u(d))+4)) = d
	*I(p.Add(a, u(d))) = d
	s = Fn9051(m, 28268, j, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h+560)), 0, 1))) = b(w)
b:
	x = m.G1
	c = x + 548
	k = 0
	g = Fn43553(m, c, k, k, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(g))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = g
	*I(p.Add(a, u(c))) = g
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = A + 1
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
c:
	m.G0 = e + 16
	return 0
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn65097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, c, k, l, n, e, o, d, q, r, f, s, t, w, x, y i
	var z, A, C, D, E, g i
	var F j
	_ = x
	h = m.G0
	c = h - 48
	m.G0 = c
	if l0 != 0 {
		e = l0
		goto c
	}
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6340, 4)))
	e = n
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+l1<<2)), 0, 4)))
	if d != 0 {
		goto d
	}
	g = 1
e:
	m.G0 = c + 48
	return g
a:
	g = 0
	goto e
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = C
	F = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = F
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(D)
	E = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = E
	goto a
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 244, 4)))
	f = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(f)
	if f != 0 {
		goto a
	}
	base.MemoryFill(m, c+8, i(0), i(40))
	t = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 236, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto f
g:
	return 0
}
func Fn65215(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, c, s, t, d, e, f, g, h, w, x, y, z, j i
	var k, A, l, B, C, n, D, E, o, F, G i
	_ = y
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9646(m, b+4, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	e = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if f != 4 {
		goto e
	}
	g = *I(p.Add(a, u(c)))
	if d < 0 {
		goto f
	}
	h = c
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if e == 0 {
		goto h
	}
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, g, x&2147483647)
	a = m.M
h:
	if w != 946238581 {
		goto b
	}
	y = Fn65209(m, b+4, 1057771)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l0 == b+4 {
		goto i
	}
	j = *I(p.Add(a, u(l0)))
	if j == 0 {
		goto j
	}
	Fn9019(m, j)
	a = m.M
j:
	k = b + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(l0))) = A
	*I(p.Add(a, u(k))) = 0
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	if l == 0 {
		goto b
	}
	Fn9019(m, l)
	a = m.M
b:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23988284, 4)))
	D = Fn65231(m, n+52, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	F = Fn65226(m, n, D, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 16
	return F
e:
	if e == 0 {
		goto b
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
	goto b
a:
	return 0
c:
	f = t
	goto d
f:
	h = g
	goto g
}
func Fn65281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var k, t, l, g, d, e, n, w, x, o, q, y, z, h, j, A i
	var c, f, F, C, r, s, G, H, D, E i
	k = l7 + l6
	if l2 == 0 {
		goto b
	}
	if l6 == 0 {
		goto b
	}
	t = l1 + l2
	l = 255
	g = l1
	d = l7
	e = l8
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n == l4&l {
		c = d
		f = e
		goto a
	}
	if n == l5&l {
		c = d
		f = e
		goto a
	}
	w = g + 1
	if w == t {
		goto d
	}
	x = w
e:
	if n == l3&l {
		goto f
	}
	o = g
g:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 11973008, 1))))
	if y == 0 {
		h = d
		j = e
		goto h
	}
	if u((y+1)&255) < 4 {
		c = d
		f = e
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
	z = 1
	h = d + z
	j = e + z
h:
	A = o + 1
	if A == t {
		c = h
		f = j
		goto a
	}
	if h != k {
		g = A
		d = h
		e = j
		goto c
	}
	c = h
	f = j
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if F&16 != 0 {
		goto i
	}
	C = l6
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = l6
	if c == k {
		goto k
	}
	r = c
	s = f
l:
	G = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(G)
	H = 57
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(H)
	D = 1
	E = r + D
	if E != k {
		r = E
		s = s + D
		goto l
	}
k:
	return 0
b:
	c = l7
	f = l8
	goto a
d:
	x = g
	goto e
f:
	o = x
	goto g
i:
	C = c - l7
	goto j
}
func Fn65556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, c, f, A, q, C, D, b, r, s, t, E, g, w i
	var F, G, d, e, x, y, h, k, l, H, K, n, o j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = l2
b:
	if c < 2 {
		goto c
	}
	f = l1 + c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-1)), 0, 1))))
	if A != 32 {
		goto d
	}
	q = c + -2
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+l1)), 0, 1))))
	if C == 0 {
		c = q
		goto b
	}
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	b = l1
	d = F
	e = G
e:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(D+s<<2)), 0, 4)))
	if t != 0 {
		goto f
	}
	g = s<<8 | r
g:
	x = 63
	y = 8
	h = (d+e&x)*base.I64_extend_i32_u(g&255) + e<<(uint(y)%64) ^ e
	k = (d+h&x+3)*base.I64_extend_i32_u(i(u(g)>>8)) + h<<(uint(y)%64) ^ h
	l = d + 6
	w = b + 2
	if u(f) <= u(w) {
		n = l
		o = k
		goto a
	}
	if u(b+4) <= u(f) {
		b = w
		d = l
		e = k
		goto e
	}
	n = l
	o = k
a:
	*J(p.Add(a, u(l3))) = o
	*J(p.Add(a, u(l4))) = n
	return
c:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = H
	o = K
	goto a
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t+r*12)), 8, 4)))
	g = E
	goto g
}
