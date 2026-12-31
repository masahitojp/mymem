package p274

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p273"
	"sync/atomic"
	p "unsafe"
)

func Fn101(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, j, k, l, n, o, q, d, e, f, r, s, t i
	var w, x, y, z i
	g = Fn102(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 4)))
	if c == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+32))
	k = *I(p.Add(a, v(u(b))+368))
	l = m.T0[c].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 368, 4))) = l
d:
	r = Fn103(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= r {
		goto e
	}
	return -1
b:
	return 0
a:
	return 0
c:
	q = *I(p.Add(a, v(u(b))+368))
	d = q << 1
	e = 60000000
	if u(d) < u(e) {
		goto f
	}
	f = e
g:
	*I(p.Add(a, v(u(b))+368)) = f
	goto d
f:
	f = d
	goto g
e:
	Fn104(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+96))
	if w != 3 {
		goto h
	}
	x = *I(p.Add(a, v(u(l0))+100))
	if x != 0 {
		goto b
	}
h:
	y = Fn925(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, k, j, l, n, o, b, c, q, r, d, s, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	if f != 0 {
		goto d
	}
	if 0 <= l2 {
		goto e
	}
	b = 237
	c = 254
b:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 530822, c, 519914)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, b, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = d
c:
	return e
d:
	n = Fn2615(m, f, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = 1
		goto c
	}
	b = 786691
	c = 265
	goto b
e:
	g = 786691
	h = 259
	k = *I(p.Add(a, v(u(l0))+288))
	j = Fn1274(m, k, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j < 1 {
		b = g
		c = h
		goto b
	}
	if j != l2 {
		b = g
		c = h
		goto b
	}
	e = 1
	goto c
a:
	return 0
}
func Fn454(m *base.Module) int32 {
	c := m.M
	var g, h, a, k, l, n, o, q, r, s i
	var d, e, f j
	g = Fn252(m, 2097152, 0)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	a = Fn3731(m, 792, 523323, 109)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 680, 8))) = 304000000000
	*I(p.Add(c, v(u(a))+672)) = 1
	l = 255
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 760, 1))) = b(l)
	d = Fn4041(m)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(c, v(u(a))+688)) = d
	e = d + 304000000000
	if v(e) < v(d) {
		goto c
	}
	f = e
d:
	*J(p.Add(c, v(u(a))+696)) = f
	o = 1
	atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a, i(788), 4))), u(o))
	q = Fn3573(m, 2, a, a+720)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	return a
b:
	return 0
a:
	return 0
c:
	f = -1
	goto d
e:
	Fn3734(m, a, 523323, 126)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, O, h, P, t, w, Q, x, c, j, R, k, T, y, z i
	var U, A, d, l, V, n, W, C, D, X, E, e, o, Y, q, Z i
	var F, G, aa, H, f, r, ab, s, ac, J, K, ad, L, N, ae, af i
	var ag i
	b = l2
	g = 1010958
b:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = Fn3556(m, O)
	a = m.M
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	t = Fn3556(m, P)
	a = m.M
	if h != t {
		x = t
		goto c
	}
	w = 1
	Q = i(*B(p.Add(a, u(b))))
	if Q != 0 {
		b = b + w
		g = g + w
		goto b
	}
	x = h
c:
	if h-x == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 6
		return
	}
	c = l2
	j = 794504
d:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = Fn3556(m, R)
	a = m.M
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	y = Fn3556(m, T)
	a = m.M
	if k != y {
		A = y
		goto e
	}
	z = 1
	U = i(*B(p.Add(a, u(c))))
	if U != 0 {
		c = c + z
		j = j + z
		goto d
	}
	A = k
e:
	if k-A == 0 {
		goto f
	}
	d = l2
	l = 794508
g:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = Fn3556(m, V)
	a = m.M
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	C = Fn3556(m, W)
	a = m.M
	if n != C {
		E = C
		goto h
	}
	D = 1
	X = i(*B(p.Add(a, u(d))))
	if X != 0 {
		d = d + D
		l = l + D
		goto g
	}
	E = n
h:
	if n-E != 0 {
		goto i
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 912
	return
i:
	e = l2
	o = 1010989
j:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = Fn3556(m, Y)
	a = m.M
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	F = Fn3556(m, Z)
	a = m.M
	if q != F {
		H = F
		goto k
	}
	G = 1
	aa = i(*B(p.Add(a, u(e))))
	if aa != 0 {
		e = e + G
		o = o + G
		goto j
	}
	H = q
k:
	if q-H == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 116
		return
	}
	f = l2
	r = 1010987
l:
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	s = Fn3556(m, ab)
	a = m.M
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	J = Fn3556(m, ac)
	a = m.M
	if s != J {
		L = J
		goto m
	}
	K = 1
	ad = i(*B(p.Add(a, u(f))))
	if ad != 0 {
		f = f + K
		r = r + K
		goto l
	}
	L = s
m:
	if s-L == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 408
		return
	}
	N = Fn4143(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = N
	if N != 0 {
		goto n
	}
	af = Fn4144(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = af
n:
	return
a:
	return
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, c, s, t, w, x, y i
	var z, b, A, d i
	var B j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2272, 4)))
	if e == 0 {
		return 2
	}
	f = Fn3788(m, l1, 14, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = Fn3774(m, l1, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	l = Fn3788(m, l1, 2, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+2272))
	B = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))))
	q = Fn3788(m, l1, B, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	c = 1
	s = Fn3788(m, l1, 0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	w = Fn3775(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = c
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 523925, 1873, 241358)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, f, k, l, g, c, n, o, q, r, s, t, w, x, b, y i
	var z, e, A, h i
	var C j
	d = 1932
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 1))))
	if l&8 != 0 {
		b = d
		goto b
	}
	g = *I(p.Add(a, u(f)))
	if g < 772 {
		b = d
		goto b
	}
	if g == 65536 {
		b = d
		goto b
	}
	c = 1940
	n = Fn3788(m, l1, 43, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto b
	}
	q = Fn3774(m, l1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	C = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))))
	s = Fn3788(m, l1, C, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = c
		goto b
	}
	w = Fn3775(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		h = 1
		goto c
	}
	b = c
b:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 523925, b, 129906)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = e
c:
	return h
a:
	return 0
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, f, k, l, n, o, q, r, s, d, t, c i
	var g, w, e j
	h = m.G0
	b = h - 48
	m.G0 = b
	base.MemoryCopy(m, b, i(9374576), i(36))
	f = 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if l&65534 != 128 {
		c = f
		goto b
	}
	g = 0
	if l0 == 0 {
		e = g
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	if n != 0 {
		e = g
		goto c
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	e = w
c:
	if e&2147483648 == 0 {
		c = f
		goto b
	}
	o = Fn3792(m, l1, b, 36)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523925, 2237, 341167)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 786691, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 48
	return c
a:
	return 0
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, f, b, g, h, c, j, d, k, l, e, n, o, q, r, s i
	_ = r
	a = Fn1313(m, l1, 532646)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	b = Fn2557(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2571(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b < 0 {
		goto c
	}
	c = 8388607
d:
	if b&c != 128 {
		goto e
	}
	Fn2573(m, 528731, 179, 488304)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 14, 114, d, d)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	o = Fn1516(m, l0, a, l2)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn1260(m, a)
	s = m.ExcPending
	if s == 0 {
		return o
	}
a:
	return 0
e:
	Fn2573(m, 528731, 181, 488304)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 14, 524290, e, e)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	c = 2147483647
	goto d
}
func Fn1696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, d, y, l, n, o, e, c, g, h, q, z, j, A, C i
	var D, r, s, E, F, G, k, H, J, t, K, w, x, L, N, O i
	var P, Q i
	_ = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		*I(p.Add(a, u(l2))) = 4
		return 1
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = f + -1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if y&4 == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(b))+8))
	n = 0
	if n < l {
		goto e
	}
	o = n
f:
	e = 0
	c = e
	g = e
	h = e
	q = e
g:
	if o == c {
		goto h
	}
	z = base.B2i32(d == c)
	if d == c {
		goto i
	}
	j = q
j:
	A = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+g)), 0, 4)))
	D = Fn1357(m, C)
	a = m.M
	if d == c {
		goto k
	}
	r = 0
l:
	c = c + 1
	g = g + 4
	h = (j^-1)&32 + h + r
	q = j
	goto g
m:
	w = l0 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	N = Fn1388(m, L, x)
	a = m.M
	if -1 < N {
		goto c
	}
	O = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = O | 36
	return 1
b:
	if k < 32769 {
		goto m
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 526715, 277, 27944)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 5, 103, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = 260
	return 0
d:
	if f != 0 {
		goto n
	}
	k = 0
	goto b
e:
	o = l
	goto f
h:
	if f != 0 {
		goto o
	}
	s = 0
p:
	k = s
	goto b
i:
	j = -1
	goto j
k:
	r = D
	goto l
o:
	s = h
	goto p
n:
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+d<<2)), 0, 4)))
	G = Fn1357(m, F)
	a = m.M
	k = G + d<<5
	goto b
a:
	return 0
c:
	P = Fn3409(m, w, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
}
func Fn2066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, l, n, f, g, h, b, o, q, r, s, c, d, t, w i
	var j, x i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 4)))
	if e != 0 {
		goto d
	}
	c = 786689
	d = 875
c:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 531602, d, 144656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, c, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
d:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l != n {
		b = 0
		goto b
	}
	f = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == 0 {
		b = f
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if h == 0 {
		b = f
		goto b
	}
	b = base.B2i32(g == h)
b:
	if b == 0 {
		c = 101
		d = 879
		goto c
	}
	o = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		return 0
	}
	r = Fn2067(m, l0, l1, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		goto e
	}
	return 1
a:
	return 0
e:
	c = 107
	d = 886
	goto c
}
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a, b i
	a = 0
	Fn3460(m, l0, 1, a, a, l2, l1, l3)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn3468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, A, g, C, j, e, D, q, r, s, h, d, k, l, t, E i
	var n, F, G, H, w, x, J, K, L, o, N, O, P, Q, R, f i
	var S, T, U, V, W, X, y, Y, z, c i
	_ = E
	b = 0
	A = m.G0
	g = A - 16
	m.G0 = g
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if C != b {
		c = b
		goto a
	}
	j = *I(p.Add(a, v(u(l1))+4))
	e = j + -1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if D&4 == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l1))+8))
	r = 0
	if r < q {
		goto e
	}
	s = r
f:
	h = 0
	d = h
	k = h
	l = h
	t = h
g:
	if s == d {
		goto h
	}
	E = base.B2i32(e == d)
	if e == d {
		goto i
	}
	n = t
j:
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+k)), 0, 4)))
	H = Fn1357(m, G)
	a = m.M
	if e == d {
		goto k
	}
	w = 0
l:
	d = d + 1
	k = k + 4
	l = (n^-1)&32 + l + w
	t = n
	goto g
a:
	m.G0 = g + 16
	return c
c:
	N = base.I32_div_s(o, i(8))
	O = Fn3790(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		c = b
		goto a
	}
	Q = Fn3788(m, l0, 2, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = b
		goto a
	}
	f = N + 1
	S = Fn3467(m, l0, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = b
		goto a
	}
	U = Fn3770(m, l0, f, g+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		c = b
		goto a
	}
	W = Fn3775(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		c = b
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if y == 0 {
		goto m
	}
	if 0 <= f {
		goto n
	}
	z = -1
o:
	if z != f {
		c = b
		goto a
	}
m:
	c = 1
	goto a
d:
	if j != 0 {
		goto p
	}
	o = 0
	goto c
e:
	s = q
	goto f
h:
	if j != 0 {
		goto q
	}
	x = 0
r:
	o = x
	goto c
i:
	n = -1
	goto j
k:
	w = H
	goto l
q:
	x = l
	goto r
p:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+e<<2)), 0, 4)))
	L = Fn1357(m, K)
	a = m.M
	o = L + e<<5
	goto c
b:
	return 0
n:
	Y = Fn1378(m, l1, y, f, 0, 1)
	a = m.M
	z = Y
	goto o
}
func Fn3521(m *base.Module, l0 int32) {
	a := m.M
	var f, d, e, b, g, c, h, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = 0
	e = 8
b:
	if d == f+1 {
		goto c
	}
	b = 0
d:
	if b == 64 {
		goto e
	}
	g = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+e+b)), 0, 4)))
	if c == 0 {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3523(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	b = b + 16
	goto d
e:
	d = d + 1
	e = e + 64
	goto b
c:
	n = *I(p.Add(a, v(u(l0))+4))
	Fn3734(m, n, 529714, 280)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn3734(m, l0, 529714, 281)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, q, d, j, k, r, s, t, e, w, x, b, y, z, c i
	var A, n, l, B, C, D, h, E, F, f i
	_ = z
	g = 0
	if l0 == g {
		f = g
		goto a
	}
	if l1 < 1 {
		f = g
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = Fn9558(m, o)
	a = m.M
	if base.B2i32(q == 0) == 0 {
		f = g
		goto a
	}
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = l1 + -1
	if j == d {
		e = d
		goto b
	}
	if k < 0 {
		e = d
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if r <= k {
		e = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+k<<2)), 0, 4)))
	e = t
b:
	if e == 0 {
		b = d
		goto e
	}
	w = Fn4777(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	b = w
e:
	y = *I(p.Add(a, v(u(l0))+8))
	z = Fn9562(m, y)
	a = m.M
	if b == 0 {
		f = d
		goto a
	}
	c = 0
f:
	if b != 0 {
		goto g
	}
	n = -1
h:
	if n <= c {
		goto i
	}
	l = 0
	if b == l {
		h = l
		goto d
	}
	if c < 0 {
		h = l
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if B <= c {
		h = 0
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c<<2)), 0, 4)))
	h = D
d:
	m.T0[l2].(func(*base.Module, i, i))(m, h, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	c = c + 1
	goto f
a:
	return f
c:
	return 0
i:
	Fn4778(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	f = base.B2i32(c != 0)
	goto a
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = A
	goto h
}
func Fn3693(m *base.Module) {
	a := m.M
	var g, c, h, d, j, l, n, o, q, e, r, s, t, u, v, w i
	var f i
	g = 0
	c = Fn4025(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638228, 4))) = c
	if c == 0 {
		goto b
	}
	d = Fn4025(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638232, 4))) = d
	if d == 0 {
		goto b
	}
	l = Fn3714(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn3713(m, 17638236, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, k[1])) = b(e)
	f = e
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 17638260, 4))) = f
	return
a:
	return
b:
	r = *I(p.Add(a, k[0]))
	Fn4029(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	*I(p.Add(a, k[0])) = t
	u = *I(p.Add(a, base.MemoryEA(m, 0, 17638232, 4)))
	Fn4029(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	*I(p.Add(a, k[2])) = w
	f = g
	goto c
}
func Fn3948(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, c, g, h, j, k, l, n, e, o, q, r, s, t, w i
	var x, y, z, A, C, D, E, F, b i
	_, _ = n, w
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn3934(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		b = d
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	j = Fn9558(m, h)
	a = m.M
	if base.B2i32(j == 0) == 0 {
		b = d
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	l = *I(p.Add(a, v(u(c))+16))
	n = Fn9562(m, l)
	a = m.M
	if k&2 != 0 {
		b = 1
		goto b
	}
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	q = Fn9564(m, o)
	a = m.M
	if base.B2i32(q == e) == 0 {
		b = e
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+88))
	Fn3734(m, r, 529502, 1377)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+88)) = 0
	t = *I(p.Add(a, v(u(l0))+96))
	w = Fn9562(m, t)
	a = m.M
	x = Fn2758(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn2875(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn2372(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn4836(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = base.B2i32(x+z+C+E == 4)
b:
	return b
a:
	return 0
}
func Fn4520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, b, k, l, n, f, o, g, h, q, r, c, s, d i
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	k = Fn4571(m, l0, l1, l2, l3, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	if l3 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 <= n {
		goto c
	}
	g = 150
	h = 596
d:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 527326, h, 303779)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 4, g, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	f = 1
	o = *I(p.Add(a, v(u(b))+12))
	if o == f {
		d = f
		goto b
	}
	g = 139
	h = 604
	goto d
}
func Fn4612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, f, g, h, j, k, l, n, o, q, r, e, s, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l1|d == b {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if l2|f == 0 {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if l3|g == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	Fn1360(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+40)) = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = j | 4
c:
	if l2 == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+44))
	Fn1360(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+44)) = l2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = n | 4
d:
	if l3 == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+48))
	Fn1360(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+48)) = l3
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	*I(p.Add(a, v(u(l3))+16)) = r | 4
e:
	e = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = s + e
	c = e
a:
	return c
b:
	return 0
}
func Fn4807(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	if l0 == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch b + -1 {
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
	default:
	}
b:
	Fn3734(m, l0, 531554, 859)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	return
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn5583(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn5659(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3229(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3229(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3229(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, c, 531554, 840)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, e, 531554, 841)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn5086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, Y, e, d, Z, aa, n, f, ab, o, q, r, s, ac, ad i
	var t, ae, w, af, x, g, ag, y, z, A, h, ah, B, ai, C, aj i
	var D, j, ak, E, F, G, H, J, al, K, k, am, L, N, O, P i
	var an, Q, R, ao, S, l, ap, T, U, V, W, X i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch Y {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
c:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	S = 256
	l = ao & S
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if l == ap&S {
		goto d
	}
	if l != 0 {
		goto e
	}
	T = 1
f:
	W = T
g:
	X = W
h:
	return X
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	K = 256
	k = al & K
	am = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if k == am&K {
		goto j
	}
	if k != 0 {
		goto k
	}
	L = 1
l:
	P = L
m:
	return P
b:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ac != 1 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = 256
	g = af & x
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if g == ag&x {
		goto n
	}
	if g != 0 {
		goto o
	}
	y = 1
p:
	h = y
q:
	if h != 0 {
		X = h
		goto h
	}
	ah = *I(p.Add(a, v(u(c))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	ai = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	D = 256
	j = aj & D
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if j == ak&D {
		goto r
	}
	if j != 0 {
		goto s
	}
	E = 1
t:
	H = E
u:
	return H
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Z = *I(p.Add(a, u(b)))
	if Z != 0 {
		goto i
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = 256
	f = aa & n
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == ab&n {
		goto v
	}
	if f != 0 {
		goto w
	}
	o = 1
x:
	s = o
y:
	return s
v:
	q = Fn1076(m, d, e)
	a = m.M
	if f != 0 {
		goto z
	}
	r = q
A:
	s = r
	goto y
w:
	o = -1
	goto x
z:
	r = 0 - q
	goto A
n:
	z = Fn1076(m, t, w)
	a = m.M
	if g != 0 {
		goto B
	}
	A = z
C:
	h = A
	goto q
o:
	y = -1
	goto p
B:
	A = 0 - z
	goto C
r:
	F = Fn1076(m, B, C)
	a = m.M
	if j != 0 {
		goto D
	}
	G = F
E:
	H = G
	goto u
s:
	E = -1
	goto t
D:
	G = 0 - F
	goto E
j:
	N = Fn1076(m, d, J)
	a = m.M
	if k != 0 {
		goto F
	}
	O = N
G:
	P = O
	goto m
k:
	L = -1
	goto l
F:
	O = 0 - N
	goto G
d:
	U = Fn1076(m, Q, R)
	a = m.M
	if l != 0 {
		goto H
	}
	V = U
I:
	W = V
	goto g
e:
	T = -1
	goto f
H:
	V = 0 - U
	goto I
}
func Fn5402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, r, g, s, t, w, x, y, h, j, k, z, A, l, B i
	var C, D, E, n, F, o, q, e, G, H, f, J, c i
	_ = H
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	b = Fn5396(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	if l2 != 0 {
		goto d
	}
	g = 1
e:
	*I(p.Add(a, u(b))) = g
	s = *I(p.Add(a, u(b)))
	switch s + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		h = 1
	}
h:
	j = h
i:
	if j != 0 {
		goto j
	}
	k = 0
	*I(p.Add(a, u(b))) = k
	f = k
c:
	Fn5392(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = f
b:
	return c
a:
	return 0
d:
	g = 2
	goto e
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	A = Fn4027(m, z)
	a = m.M
	if A != 0 {
		goto k
	}
	f = 0
	goto c
g:
	x = *I(p.Add(a, v(u(b))+4))
	y = Fn5540(m, x)
	a = m.M
	h = y
	goto h
f:
	t = *I(p.Add(a, v(u(b))+4))
	w = Fn5418(m, t)
	a = m.M
	j = w
	goto i
k:
	l = 1
	B = *I(p.Add(a, v(u(l0))+4))
	C = Fn5403(m, B, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		q = l
		e = l
		goto l
	}
	E = *I(p.Add(a, v(u(l0))+4))
	n = Fn4792(m, E, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	q = base.B2i32(n == o)
	e = base.B2i32(n != o)
l:
	G = *I(p.Add(a, v(u(l0))+76))
	H = Fn4028(m, G)
	a = m.M
	if q == 0 {
		c = e
		goto b
	}
	f = e
	goto c
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, f, g, l, c, n, o, q, r, s, t, w, x, y i
	var d i
	var z, h, A, C, D, E, F j
	_ = n
	k = m.G0
	b = k - 16
	m.G0 = b
	if l3 == 0 {
		goto d
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
e:
	if l0 == 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if o&64 != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+4))
	switch q + -23 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	x = Fn1043(m, l0, F, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = x
c:
	m.G0 = b + 16
	return d
d:
	e = 8
	f = b + e
	g = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	h = 1000000000
	n = Fn9115(m, g, h, c+e)
	a = m.M
	A = *J(p.Add(a, v(u(c))+8))
	C = base.I64_div_u_s(A, h)
	if f == g {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = C
h:
	m.G0 = c + 16
	goto e
g:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	t = Fn1036(m, l0, E, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = t
	goto c
f:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	r = Fn1053(m, l0, D, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto c
	}
b:
	return 0
}
func Fn5639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, c, j, f, k, l, n, o, q, r, s, e i
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	c = Fn5638(m, d, b+12, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto b
	}
	f = 8
	Fn3414(m, c+f, b+f, b+4, b)
	a = m.M
	k = *I(p.Add(a, v(u(b))+8))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		goto d
	}
c:
	Fn1783(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	q = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = q
	if l0 == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1783(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
e:
	e = c
	goto b
}
func Fn5640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, j, d, k, g, l, n, c, o, q, r, s, e i
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	d = Fn5631(m, f, b+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 1172 {
		goto c
	}
	if g != 408 {
		c = 0
		goto d
	}
c:
	l = Fn3131(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
d:
	Fn3229(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	return 0
e:
	q = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = q
	if l0 == 0 {
		e = c
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1987(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	e = c
	goto b
}
func Fn5675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, q, w, c, x, y, l, d, r, z, e, A, B, n, f i
	var s, C, g, D, E, o, h, t, F, j, G, H i
	k = 0
	if l1 == k {
		c = k
		goto c
	}
	b = l1
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		c = k
		goto c
	}
	w = Fn9471(m, 406314, q)
	a = m.M
	if w != 0 {
		goto h
	}
	c = b
c:
	if c == 0 {
		goto i
	}
	x = Fn3867(m, c, 235691)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
i:
	l = 0
	if l1 == l {
		e = l
		goto d
	}
	d = l1
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		e = l
		goto d
	}
	z = Fn9471(m, 284586, r)
	a = m.M
	if z != 0 {
		goto k
	}
	e = d
d:
	if e == 0 {
		goto l
	}
	A = Fn3867(m, e, 1080551)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
l:
	n = 0
	if l1 == n {
		g = n
		goto e
	}
	f = l1
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = n
		goto e
	}
	C = Fn9471(m, 255531, s)
	a = m.M
	if C != 0 {
		goto n
	}
	g = f
e:
	if g == 0 {
		goto o
	}
	D = Fn3867(m, g, 1080551)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
o:
	o = 0
	if l1 == o {
		j = o
		goto f
	}
	h = l1
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == 0 {
		j = o
		goto f
	}
	F = Fn9471(m, 103566, t)
	a = m.M
	if F != 0 {
		goto q
	}
	j = h
f:
	if j == 0 {
		goto r
	}
	G = Fn3825(m, j, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
r:
	return 1
b:
	return 0
h:
	b = b + 20
	goto g
a:
	return 0
k:
	d = d + 20
	goto j
n:
	f = f + 20
	goto m
q:
	h = h + 20
	goto p
}
func Fn5680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, q, w, c, x, y, l, d, r, z, e, A, B, n, f i
	var s, C, g, D, E, o, h, t, F, j, G, H i
	k = 0
	if l1 == k {
		c = k
		goto c
	}
	b = l1
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		c = k
		goto c
	}
	w = Fn9471(m, 406314, q)
	a = m.M
	if w != 0 {
		goto h
	}
	c = b
c:
	if c == 0 {
		goto i
	}
	x = Fn3867(m, c, 235644)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
i:
	l = 0
	if l1 == l {
		e = l
		goto d
	}
	d = l1
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		e = l
		goto d
	}
	z = Fn9471(m, 284586, r)
	a = m.M
	if z != 0 {
		goto k
	}
	e = d
d:
	if e == 0 {
		goto l
	}
	A = Fn3867(m, e, 1080551)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
l:
	n = 0
	if l1 == n {
		g = n
		goto e
	}
	f = l1
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = n
		goto e
	}
	C = Fn9471(m, 255531, s)
	a = m.M
	if C != 0 {
		goto n
	}
	g = f
e:
	if g == 0 {
		goto o
	}
	D = Fn3867(m, g, 1080551)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
o:
	o = 0
	if l1 == o {
		j = o
		goto f
	}
	h = l1
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == 0 {
		j = o
		goto f
	}
	F = Fn9471(m, 103566, t)
	a = m.M
	if F != 0 {
		goto q
	}
	j = h
f:
	if j == 0 {
		goto r
	}
	G = Fn3825(m, j, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
r:
	return 1
b:
	return 0
h:
	b = b + 20
	goto g
a:
	return 0
k:
	d = d + 20
	goto j
n:
	f = f + 20
	goto m
q:
	h = h + 20
	goto p
}
func Fn5685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, q, w, c, x, y, l, d, r, z, e, A, B, n, f i
	var s, C, g, D, E, o, h, t, F, j, G, H i
	k = 0
	if l1 == k {
		c = k
		goto c
	}
	b = l1
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		c = k
		goto c
	}
	w = Fn9471(m, 406314, q)
	a = m.M
	if w != 0 {
		goto h
	}
	c = b
c:
	if c == 0 {
		goto i
	}
	x = Fn3867(m, c, 235620)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
i:
	l = 0
	if l1 == l {
		e = l
		goto d
	}
	d = l1
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		e = l
		goto d
	}
	z = Fn9471(m, 284586, r)
	a = m.M
	if z != 0 {
		goto k
	}
	e = d
d:
	if e == 0 {
		goto l
	}
	A = Fn3867(m, e, 1080551)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
l:
	n = 0
	if l1 == n {
		g = n
		goto e
	}
	f = l1
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = n
		goto e
	}
	C = Fn9471(m, 255531, s)
	a = m.M
	if C != 0 {
		goto n
	}
	g = f
e:
	if g == 0 {
		goto o
	}
	D = Fn3867(m, g, 1080551)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
o:
	o = 0
	if l1 == o {
		j = o
		goto f
	}
	h = l1
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == 0 {
		j = o
		goto f
	}
	F = Fn9471(m, 103566, t)
	a = m.M
	if F != 0 {
		goto q
	}
	j = h
f:
	if j == 0 {
		goto r
	}
	G = Fn3825(m, j, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
r:
	return 1
b:
	return 0
h:
	b = b + 20
	goto g
a:
	return 0
k:
	d = d + 20
	goto j
n:
	f = f + 20
	goto m
q:
	h = h + 20
	goto p
}
func Fn5689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, q, w, c, x, y, l, d, r, z, e, A, B, n, f i
	var s, C, g, D, E, o, h, t, F, j, G, H i
	k = 0
	if l1 == k {
		c = k
		goto c
	}
	b = l1
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		c = k
		goto c
	}
	w = Fn9471(m, 406314, q)
	a = m.M
	if w != 0 {
		goto h
	}
	c = b
c:
	if c == 0 {
		goto i
	}
	x = Fn3867(m, c, 235669)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
i:
	l = 0
	if l1 == l {
		e = l
		goto d
	}
	d = l1
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == 0 {
		e = l
		goto d
	}
	z = Fn9471(m, 284586, r)
	a = m.M
	if z != 0 {
		goto k
	}
	e = d
d:
	if e == 0 {
		goto l
	}
	A = Fn3867(m, e, 1080551)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
l:
	n = 0
	if l1 == n {
		g = n
		goto e
	}
	f = l1
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == 0 {
		g = n
		goto e
	}
	C = Fn9471(m, 255531, s)
	a = m.M
	if C != 0 {
		goto n
	}
	g = f
e:
	if g == 0 {
		goto o
	}
	D = Fn3867(m, g, 1080551)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
o:
	o = 0
	if l1 == o {
		j = o
		goto f
	}
	h = l1
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if t == 0 {
		j = o
		goto f
	}
	F = Fn9471(m, 103566, t)
	a = m.M
	if F != 0 {
		goto q
	}
	j = h
f:
	if j == 0 {
		goto r
	}
	G = Fn3825(m, j, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
r:
	return 1
b:
	return 0
h:
	b = b + 20
	goto g
a:
	return 0
k:
	d = d + 20
	goto j
n:
	f = f + 20
	goto m
q:
	h = h + 20
	goto p
}
func Fn6203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, h, d, l, r, e, s, t, w, j, f, n, x, g, y i
	var z, A, o, B, C, k, D, b i
	if l0 == 0 {
		return 0
	}
	c = 1
	if l1 == 0 {
		b = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q == 0 {
		b = c
		goto b
	}
	h = 0
	if l1 == h {
		e = h
		goto c
	}
	d = l1
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l == 0 {
		e = h
		goto c
	}
	r = Fn9471(m, 294363, l)
	a = m.M
	if r != 0 {
		goto g
	}
	e = d
c:
	if e == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	t = Fn3848(m, e, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	o = 609
h:
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 521562, o, 133098)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 103, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = k
b:
	return b
d:
	j = 0
	if l1 == j {
		g = j
		goto e
	}
	f = l1
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n == 0 {
		g = j
		goto e
	}
	x = Fn9471(m, 366773, n)
	a = m.M
	if x != 0 {
		goto j
	}
	g = f
e:
	if g == 0 {
		b = c
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	z = Fn3848(m, g, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		b = c
		goto b
	}
	o = 615
	goto h
g:
	d = d + 20
	goto f
a:
	return 0
j:
	f = f + 20
	goto i
}
func Fn6365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, g, b, d, h, j, k, e, l, n, o, q, r, s, f i
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = m.T0[l5].(func(*base.Module, i, i, i) i)(m, l1, b+12, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 < d {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520283, 385, 255030)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 524345, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = c
c:
	m.G0 = b + 16
	return f
b:
	n = *I(p.Add(a, v(u(b))+12))
	o = Fn1274(m, l0, n, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, r, 520283, 390)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = base.B2i32(0 < o)
		goto c
	}
a:
	return 0
}
func Fn6908(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3067(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3736(m, e, f, 528911, 147)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+24))
	j = *I(p.Add(a, v(u(l0))+28))
	Fn3736(m, h, j, 528911, 148)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, v(u(l0))+20))
	Fn3736(m, l, n, 528911, 149)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn3736(m, q, r, 528911, 150)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		base.MemoryFill(m, l0+4, i(0), i(44))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 1
		*I(p.Add(a, v(u(l0))+12)) = 32
		*I(p.Add(a, u(l0))) = b
		*J(p.Add(a, v(u(l0))+48)) = 1
		return
	}
a:
	return
}
func Fn7226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, j, k, g, l, n, d, o, e, q, f i
	c = 0
	if l0 == c {
		f = c
		goto b
	}
	b = Fn3819(m, l1, 43428)
	a = m.M
	if b == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if h == 5 {
		goto d
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 522500, 423, 133366)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 524550, g, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	return f
c:
	f = 1
	goto b
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = Fn3739(m, n, 522500, 426)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	if d == 0 {
		f = c
		goto b
	}
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(b))+8))
	base.MemoryCopy(m, d, q, e)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = e
	goto c
a:
	return 0
}
func Fn7415(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, h, b, c, j, k, f, g, l i
	_ = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto b
	}
	h = Fn9558(m, e)
	a = m.M
	if h != 0 {
		return 0
	}
b:
	b = 0
c:
	if b != 64 {
		goto d
	}
	c = 0
e:
	if c == 64 {
		f = 1
		goto f
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+84+c)), 0, 1))))
	if j == 0 {
		c = c + 1
		goto e
	}
a:
	f = 0
f:
	g = *I(p.Add(a, u(l0)))
	if g != 0 {
		l = Fn9562(m, g)
		a = m.M
	}
	return f
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+20+b)), 0, 1))))
	if k == 0 {
		b = b + 1
		goto c
	}
	goto a
	goto a
}
func Fn7486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, e, o, q, f, r, s, g, d, t, h, w, x, y, z i
	var j, A, k, c i
	l = Fn7458(m, l0, l1, 3205, l2, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = 0
		goto b
	}
	e = 0
	o = Fn7479(m, l0, l3, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = e
		goto b
	}
	f = 1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	s = r&252 | f
	*B(p.Add(a, v(u(l0))+16)) = b(s)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if g != 0 {
		h = g
		goto c
	}
	d = Fn2607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+340)) = d
	if d != 0 {
		h = d
		goto c
	}
	j = 0
d:
	Fn2608(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(l0))+340)) = k
	c = k
b:
	return c
a:
	return 0
c:
	w = *I(p.Add(a, v(u(l0))+336))
	x = Fn2610(m, h, w, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = f
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+340))
	j = z
	goto d
}
func Fn7557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, e, o, q, f, r, s, g, d, t, h, w, x, y, z i
	var j, A, k, c i
	l = Fn7529(m, l0, l1, 3267, l2, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = 0
		goto b
	}
	e = 0
	o = Fn7550(m, l0, l3, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = e
		goto b
	}
	f = 1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	s = r&252 | f
	*B(p.Add(a, v(u(l0))+16)) = b(s)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if g != 0 {
		h = g
		goto c
	}
	d = Fn2607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+336)) = d
	if d != 0 {
		h = d
		goto c
	}
	j = 0
d:
	Fn2608(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(l0))+336)) = k
	c = k
b:
	return c
a:
	return 0
c:
	w = *I(p.Add(a, v(u(l0))+332))
	x = Fn2610(m, h, w, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = f
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+336))
	j = z
	goto d
}
func Fn7824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, j, e, k, l, f, n, o, g, q, r, h, s, t, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		goto c
	}
	e = 0
d:
	k = Fn5717(m, l0+4, l1, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	f = Fn3819(m, l1, 116464)
	a = m.M
	if f == 0 {
		goto e
	}
	n = Fn7826(m, l0+16, l0+20, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto b
	}
e:
	g = Fn3819(m, l1, 84770)
	a = m.M
	if g == 0 {
		goto f
	}
	q = Fn7826(m, l0+24, l0+28, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
f:
	h = Fn3819(m, l1, 227442)
	a = m.M
	if h == 0 {
		goto g
	}
	s = Fn3845(m, h, l0+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = c
		goto b
	}
g:
	b = 1
b:
	return b
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = j
	goto d
a:
	return 0
}
func Fn8066(m *base.Module, l0 int32) {
	a := m.M
	var g, d, b, c, h, e, k, l, n, o, q, r, s, f, t, w i
	var x j
	_ = q
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = Fn9036(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 1
	k = base.AtomicLoad32_8u(m, i(0), i(17640060))
	if k&e != 0 {
		goto b
	}
	l = Fn8947(m, 17640060)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn8949(m, 17640060)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 14761788
	*I(p.Add(a, v(u(b))+8)) = 1
	q = Fn8061(m, c, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		f = e
		goto c
	}
	Fn9040(m, c, 9686388, 3569)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		f = 0
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	t = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if f == 0 {
		goto d
	}
	Fn9037(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn8560(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, l, n, o, q, c, r, s i
	var t j
	b = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if e&1 != 0 {
		goto b
	}
	f = Fn8947(m, 17640228)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = h
	Fn8949(m, 17640228)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	if d == q {
		goto c
	}
	c = *I(p.Add(a, u(l0)))
	r = Fn9272(m, c)
	a = m.M
	if r == 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
c:
	return l0
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
e:
	return 0
}
func Fn8624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, r, l, f, g, n, d, s, t, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	n = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + n
	d = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = s
	t = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9705436
	q = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, r, l, f, g, n, d, s, t, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	n = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + n
	d = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = s
	t = 42
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9700532
	q = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, r, l, f, g, n, d, s, t, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	n = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + n
	d = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = s
	t = 62
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9701676
	q = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, r, l, f, g, n, d, s, t, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	n = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + n
	d = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = s
	t = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9699868
	q = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1280
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, r, l, f, g, n, d, s, t, o, q, w, x, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	n = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + n
	d = g + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = s
	t = 30
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9705776
	q = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(q))) = h(x)
	return o
d:
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = Fn9055(m, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn9001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, c, j, k, l, n, o, d, e, q, r, s i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if f != h {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if c != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+24)) = l3
	*I(p.Add(a, v(u(l1))+16)) = l2
	*I(p.Add(a, v(u(l1))+36)) = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, v(u(l1))+20)) = j
	return
a:
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, e, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	goto a
d:
	k = *I(p.Add(a, v(u(l1))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if k != l {
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+16))
	if n != l2 {
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+24))
	if o != 2 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = l3
	return
b:
	d = 1
	*B(p.Add(a, v(u(l1))+54)) = b(d)
	*I(p.Add(a, v(u(l1))+24)) = 2
	*I(p.Add(a, v(u(l1))+36)) = c + d
	return
e:
	return
}
func Fn9698(m *base.Module, l0 int32) int32 {
	var c, e, a, f, g, d, h, j, k, l, n, o, q, r, b i
	_, _ = h, n
	c = 0
	e = m.G0
	a = e - 1168
	m.G0 = a
	f = Fn52202(m, l0, a+1024, c)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	d = 0
	h = Fn52070(m, a+512, 314442, l0, 9359917, d)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn52202(m, a+512, a+1024, 0)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = d
		goto b
	}
	n = Fn52070(m, a, 50338, a+512, 9359917, 0)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn52202(m, a, a+1024, 0)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = base.B2i32(q != 0)
b:
	m.G0 = a + 1168
	return b
a:
	return 0
}
func Fn9877(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, c, d, e, f, g, l, n, h, o, q, r, s, t, w, x i
	var y, z, A, C, j i
	_ = z
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	e = 1
	f = l0 + d>>(uint(e)%32) + 168
	g = *I(p.Add(a, v(u(l0))+176))
	if d&e == 0 {
		h = g
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+g)), 0, 4)))
	h = n
b:
	o = m.T0[h].(func(*base.Module, i) i)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(l0))+106)))
	if r != 0 {
		goto c
	}
	j = base.B2i32(o == 0)
d:
	m.G0 = c + 16
	return base.I64_extend_i32_u(j) & 1
a:
	return 0
c:
	s = 0
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	t = *I(p.Add(a, v(u(l0))+168))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, v(u(l0))+172))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = Fn9857(m, w, y, c+15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	j = C
	goto d
}
func Fn10759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, b, q, c, d, e, r, s, g, t, w, h, x i
	var y i
	var j f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *F(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 70 < u(l) {
		goto b
	}
	n = Fn28750(m, l1, 70)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	b = 0
	Fn52178(m, 1041, b, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return l1
b:
	c = *I(p.Add(a, u(l1)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	if u(d) < 31 {
		goto c
	}
	e = 0
	r = Fn65639(m, base.F64_promote_f32(j), e, 12, c, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
d:
	*I(p.Add(a, v(u(l1))+4)) = h
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if x != 1 {
		goto e
	}
	Fn10624(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
a:
	return 0
c:
	g = 0
	t = Fn65636(m, base.F64_promote_f32(j), d, g, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = t
	goto d
}
func Fn10773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, b, o, c, e, q, r, f, s, t, g, w, x i
	var h d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 342 < u(k) {
		goto b
	}
	l = Fn28750(m, l1, 342)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	b = 0
	Fn52178(m, 1041, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return l1
b:
	c = *I(p.Add(a, u(l1)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	if u(e) < 31 {
		goto c
	}
	q = Fn65639(m, h, 1, 24, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	*I(p.Add(a, v(u(l1))+4)) = g
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if w != 1 {
		goto e
	}
	Fn10624(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
a:
	return 0
c:
	f = 0
	s = Fn65636(m, h, e, f, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto d
}
func Fn10839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, d, Q, R, S, T, U, V, W, e, f, s, X, k, Y, Z i
	var g, j, t, w, l, c, x, y, z, aa, n, A, C, o, q, D i
	var E, ab, F, G, J, ac, K, L, ad, r, N, ae, af, ag, O i
	_ = R
	P = m.G0
	d = P - 48
	m.G0 = d
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 36 < u(Q) {
		goto b
	}
	R = Fn28750(m, l1, 36)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 304, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, l0, d+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	base.MemoryFill(m, d+8, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 2
c:
	e = d + 8
	f = *I(p.Add(a, u(l1)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	X = m.G0
	k = X - 16
	m.G0 = k
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))))
	if Y != 1 {
		g = f
		goto d
	}
	Z = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(Z)
	g = f + 1
d:
	j = *I(p.Add(a, v(u(e))+12))
	t = Fn52020(m, k+15, j)
	a = m.M
	w = 2
	if w < t {
		goto e
	}
	l = w
f:
	c = g + l
	if l&1 != 0 {
		goto g
	}
	n = c
	A = j
h:
	if u(n) <= u(g) {
		goto i
	}
	C = n
	o = A
j:
	q = C + -2
	D = 100
	E = base.I32_div_u_s(o, D)
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u((o-E*D)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(ab)
	if u(g) < u(q) {
		C = q
		o = E
		goto j
	}
i:
	F = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
	G = *I(p.Add(a, v(u(e))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	if 99 < u(G) {
		goto k
	}
	J = G
l:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(J<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(c))+1)) = h(ac)
	K = *I(p.Add(a, v(u(e))+20))
	if 99 < u(K) {
		goto m
	}
	L = K
n:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(L<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(ad)
	r = c + 6
	N = r - f
	if s == 0 {
		goto o
	}
	ae = *I(p.Add(a, v(u(e))+24))
	af = Fn65683(m, r, ae, s)
	a = m.M
	O = af + N
p:
	m.G0 = k + 16
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	*I(p.Add(a, v(u(l1))+4)) = O
	m.G0 = d + 48
	return l1
a:
	return 0
e:
	l = t
	goto f
g:
	x = c + -1
	y = 10
	z = base.I32_div_u_s(j, y)
	aa = j - z*y | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aa)
	n = x
	A = z
	goto h
k:
	J = 0
	goto l
m:
	L = 0
	goto n
o:
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ag)
	O = N
	goto p
}
func Fn10910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, j, e, k, l, n, o, f, g, q, r, s, t, w i
	var x, y, z, A, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 308, 4)))
	e = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d == e {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	o = Fn9471(m, l, n)
	a = m.M
	if o == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+60))
	if f == 15060140 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 16, 15060140, 4)))
	r = Fn9471(m, g, q)
	a = m.M
	if r == 0 {
		b = c
		goto a
	}
	s = Fn9471(m, g, 1050896)
	a = m.M
	if s != 0 {
		b = 1
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 308, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	A = Fn9471(m, z, 1057771)
	a = m.M
	b = base.B2i32(A != 0)
a:
	return b
b:
	return 0
}
func Fn10933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, d, j, k, e, l, n, f, o, q, r, s, t, w, x i
	var y, z i
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = *I(p.Add(a, v(u(l0))+96))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	n = base.I32_div_u_s(e, l)
	f = Fn28777(m, d, j+k, e, l3, l1, l2, n, c+12, c+8, c+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+156))
	if q != 1 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(f)
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	w = *I(p.Add(a, v(u(c))+8))
	x = *I(p.Add(a, v(u(c))+4))
	y = Fn10904(m, l0, t, w, x, l1+l2, 1, l3)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = c + 16
		return y
	}
a:
	return 0
b:
	s = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))) = h(f)
	goto c
}
func Fn11015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, e, k, l, n, o, q, r, s, t i
	var w j
	d = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	g = Fn10971(m, l1, c, c+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, v(u(c))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	n = Fn10965(m, l0, e, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(c))+28)))
	if t != 1 {
		goto b
	}
	Fn9058(m, e)
	a = m.M
b:
	m.G0 = c + 32
	return n
a:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if r != 1 {
		goto c
	}
	s = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, s)
	a = m.M
c:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	return 0
}
func Fn11484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, b, d, e i
	var n, o j
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if u(g-c) < 160 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c + 160
	b = c
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9766920
	d = 4
	base.MemoryCopy(m, b+d, l0+d, i(140))
	*I(p.Add(a, u(b))) = 9769000
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8))) = n
	e = 152
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = o
c:
	return b
a:
	h = Fn52150(m, l1, 160)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = h
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn11554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, j, f, c, k, l, d, n, g, o, q, r, s i
	e = Fn12006(m, l0, l1, 0, -1, 1, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if e != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
		j = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(j)
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1760, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
		c = *I(p.Add(a, v(u(l1))+1752))
		*I(p.Add(a, v(u(l0))+44)) = c
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
		d = k * l
		*I(p.Add(a, v(u(l0))+80)) = d
		n = *I(p.Add(a, v(u(c))+12))
		if n&4096 != 0 {
			g = 1
		} else {
			g = 3
		}
		*I(p.Add(a, v(u(l0))+52)) = g
		if 65535 < u(d) {
			if 16777215 < u(d) {
				r = 251
				*B(p.Add(a, v(u(l0))+98)) = b(r)
			} else {
				q = 250
				*B(p.Add(a, v(u(l0))+98)) = b(q)
			}
		} else {
			o = 15
			*B(p.Add(a, v(u(l0))+98)) = b(o)
		}
		s = 1
		*B(p.Add(a, v(u(l0))+105)) = b(s)
	}
	return e
}
func Fn11569(m *base.Module, l0 int32) int64 {
	a := m.M
	var aa, d, ab, x, ac, ad, y, ae, f, af, z, ag, ah, ai, A, C i
	var o, D, q, r, g, aj, ak, al, c, am, an, E, ao, l, s, h i
	var t, F, ap, aq, G, H, ar, as, J, K, n, at, L, e, N, k i
	var O, P, Q, R, au, av, S, T, w, U, V, W, aw, X, Y, ax i
	var ay, Z j
	aa = m.G0
	d = aa - 48
	m.G0 = d
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 232, 4)))
	y = m.T0[ad].(func(*base.Module, i, i, i) i)(m, x, d+4, 32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y != 0 {
		Z = 0
		goto g
	}
	f = d + 4
	af = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 132, 4)))
	ay = m.T0[ah].(func(*base.Module, i) j)(m, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	A = base.I32_wrap_i64(ay)
	C = 2
	o = 4
	D = 6
	q = A&5 ^ A<<(uint(C)%32)&o ^ D
	r = d + 44
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	al = Fn65681(m, g, aj, ak)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = g
	c = g + -1
	am = base.I32_div_s(c, o)
	an = base.I32_div_s(c, i(100))
	E = 3
	ao = base.I32_div_s(an*E+E, i(-4))
	l = 1
	s = g*365 + am + ao + l
	h = base.I32_rem_s(s-q&l+D, i(7))
	t = q & o
	F = q & C
	ap = *I(p.Add(a, v(u(f))+4))
	if ap != l {
		goto c
	}
	aq = *I(p.Add(a, v(u(f))+8))
	if u(7-h) < u(aq) {
		goto c
	}
	if F != 0 {
		goto h
	}
	G = 0
	if t != 0 {
		goto i
	}
	H = base.B2i32(u(h) < 4)
j:
	if H != 1 {
		X = G
		goto d
	}
h:
	*I(p.Add(a, u(r))) = c
	if c&3 == 0 {
		goto k
	}
	n = 365
e:
	at = base.I32_rem_u_s(h-n+371, i(7))
	L = 1
	e = c
	N = s - n
	k = at
l:
	O = k - N
	if t != 0 {
		goto m
	}
	P = base.B2i32(u(k) < 4)
n:
	if P != 0 {
		goto o
	}
	Q = O + -7
p:
	R = Q + al
	if L == 0 {
		goto a
	}
	if u(R) < 364 {
		goto a
	}
	if e&3 == 0 {
		goto q
	}
	w = 365
f:
	U = base.I32_rem_u_s((w+k)&65535, i(7))
	if t != 0 {
		goto r
	}
	V = base.B2i32(u(U) < 4)
s:
	if V != 1 {
		goto a
	}
	W = 1
	*I(p.Add(a, u(r))) = e + W
	Y = W
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	Z = base.I64_extend_i32_u(Y + ax*100)
g:
	m.G0 = d + 48
	return Z
b:
	return 0
d:
	Y = X
	goto t
c:
	L = i(u(F) >> (uint(l) % 32))
	e = g
	N = s
	k = h
	goto l
i:
	H = base.B2i32(h == G)
	goto j
k:
	ar = base.I32_rem_u_s(c, i(100))
	if ar != 0 {
		n = 366
		goto e
	}
	as = base.I32_rem_u_s(c, i(400))
	if as != 0 {
		goto u
	}
	J = 366
v:
	if c != 0 {
		goto w
	}
	K = 365
x:
	n = K
	goto e
u:
	J = 365
	goto v
w:
	K = J
	goto x
m:
	P = base.B2i32(k == 0)
	goto n
o:
	Q = O
	goto p
a:
	aw = base.I32_div_u_s(R, i(7))
	X = aw + 1
	goto d
q:
	au = base.I32_rem_u_s(e, i(100))
	if au != 0 {
		w = 366
		goto f
	}
	av = base.I32_rem_u_s(e, i(400))
	if av != 0 {
		goto y
	}
	S = 366
z:
	if e != 0 {
		goto A
	}
	T = 365
B:
	w = T
	goto f
y:
	S = 365
	goto z
A:
	T = S
	goto B
r:
	V = base.B2i32(U == 0)
	goto s
}
func Fn11572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, j, k, g, c, l, n, d, o, h, q, r, s, t i
	e = 1
	f = Fn12006(m, l0, l1, 0, e, e, 12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if f != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
		k = 31
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(k)
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1760, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = g
		c = *I(p.Add(a, v(u(l1))+1752))
		*I(p.Add(a, v(u(l0))+44)) = c
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
		d = l * n
		*I(p.Add(a, v(u(l0))+80)) = d
		o = *I(p.Add(a, v(u(c))+12))
		if o&4096 != 0 {
			h = 1
		} else {
			h = 3
		}
		*I(p.Add(a, v(u(l0))+52)) = h
		if 65535 < u(d) {
			if 16777215 < u(d) {
				s = 251
				*B(p.Add(a, v(u(l0))+98)) = b(s)
			} else {
				r = 250
				*B(p.Add(a, v(u(l0))+98)) = b(r)
			}
		} else {
			q = 15
			*B(p.Add(a, v(u(l0))+98)) = b(q)
		}
		t = 1
		*B(p.Add(a, v(u(l0))+105)) = b(t)
	}
	return f
}
func Fn12157(m *base.Module, l0 int32) float64 {
	a := m.M
	var y, o, z, A, C, E, q, F, G, H, r, J, K, s, t, L i
	var N, l, O i
	var g, P, Q, c, h, n, w, e, x d
	var f, k j
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 128, 4)))
	g = m.T0[A].(func(*base.Module, i) d)(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 132, 4)))
	f = m.T0[G].(func(*base.Module, i) j)(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+116))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 106, 1))))
	if K != 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 0 {
		x = d(0)
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 107, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	l = base.B2i32(-1 < f) | L
	if l != 0 {
		goto f
	}
	if v(f) < 18446744073709551308 {
		w = d(0)
		goto d
	}
f:
	if l != 0 {
		goto g
	}
	k = 0 - f
h:
	if 308 < v(k) {
		goto i
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(k)<<3)), 9722720, 8)))
	c = P
j:
	h = base.F64_mul(g, c)
	if l&base.B2i32(9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807) == 0 {
		goto k
	}
	e = g
a:
	return e
b:
	return d(0)
c:
	return x
e:
	O = 1
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	x = d(0)
	goto c
d:
	e = w
	goto a
i:
	Q = Fn9793(m, d(10), base.F64_convert_i64_u(k))
	a = m.M
	c = Q
	goto j
g:
	k = f
	goto h
k:
	n = base.F64_div(g, c)
	if N == 0 {
		goto l
	}
	if base.F64_ge(g, d(0)) == 0 {
		goto m
	}
	if -1 < f {
		goto n
	}
	e = base.F64_mul(c, base.F64_floor(n))
	goto a
l:
	if -1 < f {
		goto o
	}
	e = base.F64_mul(c, base.F64_nearest(n))
	goto a
m:
	if -1 < f {
		goto p
	}
	e = base.F64_mul(c, base.F64_ceil(n))
	goto a
n:
	e = base.F64_div(base.F64_floor(h), c)
	goto a
p:
	e = base.F64_div(base.F64_ceil(h), c)
	goto a
o:
	w = base.F64_div(base.F64_nearest(h), c)
	goto d
}
func Fn12234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, h, c, d, o, j, e, k, l, q, r, f, s, t, w i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if g != 0 {
		n = *I(p.Add(a, v(u(l0))+116))
		h = g
		c = 0
		d = n
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
			if u(j) < u(c) {
				e = c
			} else {
				e = j
			}
			k = h + -1
			if k != 0 {
				h = k
				c = e
				d = d + 4
				continue
			}
			break
			break
		}
		l = e
	} else {
		l = 0
	}
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	q = 31
	*B(p.Add(a, v(u(l0))+104)) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, 88, 15060140, 4)))
	f = r * l
	*I(p.Add(a, v(u(l0))+80)) = f
	if 65535 < u(f) {
		if 16777215 < u(f) {
			w = 251
			*B(p.Add(a, v(u(l0))+98)) = b(w)
		} else {
			t = 250
			*B(p.Add(a, v(u(l0))+98)) = b(t)
		}
	} else {
		s = 15
		*B(p.Add(a, v(u(l0))+98)) = b(s)
	}
	return 0
}
func Fn12284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z d
	var A j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch c {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 4:
		goto e
	}
f:
	return
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 152, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l1, l0+188)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = x
	goto f
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l1, l0+168)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = r
	return
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	A = m.T0[k].(func(*base.Module, i) j)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = A
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(n)
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	z = m.T0[f].(func(*base.Module, i) d)(m, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = z
		return
	}
a:
	return
}
func Fn12301(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, b, e, j, k, l, n, o, q, c, r, s, t, w i
	var x, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if g != 0 {
		goto b
	}
	d = l0 + 164
	h = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	if b == 0 {
		goto d
	}
	e = 15060140
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	l = Fn12296(m, b, k, l0+172, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l != 0 {
		c = e
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+164))
	if o == 0 {
		c = e
		goto a
	}
b:
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+44))
	if t != 0 {
		goto e
	}
	f = x
f:
	return f
a:
	return c
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		goto b
	}
	c = 15060140
	goto a
c:
	return 0
e:
	f = 15060140
	goto f
}
func Fn12346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, b, j, k, l, c, n, o, q, r, s, t i
	_, _, _, _, _ = d, g, n, q, s
	d = Fn28764(m, l2, 1519826, 7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn12017(m, l0, l1, l2, 0, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn28764(m, l2, 1476348, 10)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if c&1 == 0 {
		goto c
	}
	n = Fn28764(m, l2, 429078, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	s = Fn28764(m, l2, 1464094, 2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
c:
	if c&4 == 0 {
		goto b
	}
	q = Fn28764(m, l2, 285518, 21)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, l, n, d, o, q, r, s, t, w, x i
	var y, z, A, e i
	f = m.G0
	c = f - 48
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 236, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	l = Fn13798(m, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
d:
	m.G0 = c + 48
	return e
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if d == 0 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	r = o & (q ^ -1)
	*B(p.Add(a, u(d))) = b(r)
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, l1, c+8, w)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = z
		goto d
	}
a:
	return 0
e:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if s != 1 {
		goto b
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(t)
	goto b
}
func Fn13145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, k, l, e, f, n, g, o, h, q, r, s, t, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = k & l
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(e != f))
	if e == f {
		goto a
	}
b:
	base.MemoryFill(m, l1, i(0), i(40))
	j = 1
d:
	return j
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 300, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if s == 0 {
		j = 0
		goto d
	}
	goto b
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if n != 1 {
		goto f
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g == 0 {
		goto a
	}
	goto b
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto b
	}
	goto a
e:
	return 0
}
func Fn13147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, q, r, g, h, e, s, k, t, l, n, w, x, y, z i
	var d i
	var o j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == 0 {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	g = q & r
	h = 0
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(g != h))
	if g == h {
		goto b
	}
	d = 1
a:
	return d
b:
	n = 0
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 140, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if y == 0 {
		d = n
		goto a
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = o
	d = n
	goto a
c:
	e = 1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if s != e {
		goto e
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	if k == 0 {
		goto b
	}
	d = e
	goto a
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1690, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		d = e
		goto a
	}
	goto b
d:
	return 0
}
func Fn13163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, e, w, k, x, g, y, l, z, n, A, o, c, C, D, f i
	var E, q, F, r i
	var d, s, G, K j
	t = l3
	d = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	w = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	x = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(x)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		l = g
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = s
	z = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = A
	*I(p.Add(a, v(u(n))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = o
	*I(p.Add(a, v(u(l0))+128)) = 9
	*I(p.Add(a, u(l0))) = 9921888
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*J(p.Add(a, v(u(l0))+120)) = 1
	*I(p.Add(a, v(u(l0))+136)) = l0 + 140
	c = l0 + 120
	if c == l2 {
	} else {
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = G
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = C
		D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(D)
		f = 20
		for {
			E = *I(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = E
			q = f + 4
			if q != 56 {
				f = q
				continue
			}
			break
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 140
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*B(p.Add(a, v(u(l0))+104)) = b(t)
	F = 246
	*B(p.Add(a, v(u(l0))+98)) = b(F)
	r = 1
	*B(p.Add(a, v(u(l0))+64)) = b(r)
	*J(p.Add(a, v(u(l0))+56)) = K
	*B(p.Add(a, v(u(l0))+103)) = b(r)
	*I(p.Add(a, v(u(l0))+80)) = l4
	return l0
}
func Fn13345(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, b, h, k, l, n, o, q, r, s, t, e, w i
	var d, x, c j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if f != 0 {
		c = 4611686018427387904
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 188, 4)))
	d = m.T0[k].(func(*base.Module, i) j)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d&-2305843009213693953 != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if n == 0 {
		c = d
		goto a
	}
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 1 {
		goto c
	}
	e = l0 + 164
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8)))
	c = x
a:
	return c
b:
	return 0
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	if t != 0 {
		c = 4611686018427387904
		goto a
	}
	e = b + 152
	goto d
}
func Fn13436(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, d, h, k, l, n, o, q, r, b, e, s, t, w, x, y i
	var f, z, c j
	g = m.G0
	d = g - 16
	m.G0 = d
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if h != 0 {
		goto d
	}
	f = 0
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 672, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = f
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+106)))
	if q&1 != 0 {
		c = f
		goto a
	}
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	z = m.T0[x].(func(*base.Module, i, i, i, i, i, i) j)(m, e, s, t, 10, 0, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = z
a:
	m.G0 = d + 16
	return c
c:
	c = 0
	goto a
d:
	r = i(*B(p.Add(a, v(u(l0))+106)))
	if r != 0 {
		goto c
	}
	goto e
b:
	return 0
}
func Fn13562(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, t, w, f, x, k, y, g, z, l, A, n, C, E, o i
	var q, e, r j
	var F d
	c = Fn9798(m, 136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	if c == 0 {
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
		q = *J(p.Add(a, v(u(l0))+56))
		F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
		f = 0
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
		x = 12
		*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
		k = 15060140
		*I(p.Add(a, v(u(c))+44)) = k
		*B(p.Add(a, v(u(c))+40)) = b(f)
		*I(p.Add(a, v(u(c))+36)) = f
		*I(p.Add(a, v(u(c))+32)) = k
		*I(p.Add(a, v(u(c))+28)) = f
		*J(p.Add(a, v(u(c))+20)) = e
		*I(p.Add(a, u(c))) = 9948048
		y = 243
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(y)
		*H(p.Add(a, v(u(c))+96)) = h(f)
		*J(p.Add(a, v(u(c))+88)) = 4294967295
		*J(p.Add(a, v(u(c))+80)) = e
		g = 1
		*B(p.Add(a, v(u(c))+76)) = b(g)
		*J(p.Add(a, v(u(c))+68)) = e
		*B(p.Add(a, v(u(c))+64)) = b(g)
		*J(p.Add(a, v(u(c))+56)) = e
		z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
		if z&4096 != 0 {
			l = g
		} else {
			l = 3
		}
		*I(p.Add(a, v(u(c))+52)) = l
		r = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = r
		A = m.G1
		n = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
		*I(p.Add(a, v(u(c))+20)) = C
		*I(p.Add(a, v(u(n))+8)) = c
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = F
		*I(p.Add(a, u(c))) = 9950068
		*J(p.Add(a, v(u(c))+120)) = q
		*B(p.Add(a, v(u(c))+104)) = b(w)
		E = 5
		*B(p.Add(a, v(u(c))+98)) = b(E)
		o = 1
		*B(p.Add(a, v(u(c))+64)) = b(o)
		*J(p.Add(a, v(u(c))+56)) = q
		*B(p.Add(a, v(u(c))+103)) = b(o)
		*I(p.Add(a, v(u(c))+80)) = t
	}
	return c
}
func Fn13867(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn13868(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn13875(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, c, l, e, f, n, g, h, o, q, r, s, t, w i
	var x, y, z, A, C i
	_ = A
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 144, 4)))
	c = m.T0[k].(func(*base.Module, i, i) i)(m, d, l0+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	f = *I(p.Add(a, v(u(l0))+4))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	if n != 1 {
		goto c
	}
	if e&1 != 0 {
		goto b
	}
	g = 1
	*B(p.Add(a, v(u(l0))+8)) = b(g)
	return g
a:
	return 0
b:
	return 0
c:
	if e&1 != 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(f))+44))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i, i) i)(m, h, o, q, r, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
d:
	z = 0
	*B(p.Add(a, v(u(l0))+8)) = b(z)
	A = Fn28758(m, l0+12, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 1
}
func Fn13932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, g, c, h, e, j, k, d, l, n, o i
	f = l3
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if u(h-e) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = e + 8
	d = e
c:
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4))) = 1
	*I(p.Add(a, v(u(l4))+16)) = d
	Fn13929(m, l5, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(f)
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	n = *I(p.Add(a, v(u(l4))+16))
	*I(p.Add(a, v(u(c))+20)) = n
	Fn13926(m, l5, c+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = c + 32
	return
b:
	j = Fn52150(m, l0, 8)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
a:
	return
}
func Fn13933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, g, h, k, l, n, b, d, o, q, r, s i
	var t, w j
	_ = r
	e = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, u(l0))) = 9956576
	*I(p.Add(a, v(u(l0))+4)) = l1
	c = l0 + 24
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if !(f < 0) {
		t = *J(p.Add(a, u(l3)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = g
		return l0
	}
	h = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, c, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return l0
	}
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = 0
	*I(p.Add(a, v(u(l0))+8)) = d
	if b == d {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn14399(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, j, e, k, l, n, c, f, o, q, r, s i
	_, _ = l, r
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 1))))
	if g != 1 {
		goto b
	}
	d = 0
	*I(p.Add(a, v(u(l0))+496)) = d
	*B(p.Add(a, v(u(l0))+500)) = b(d)
	h = *I(p.Add(a, v(u(l0))+484))
	Fn9058(m, h)
	a = m.M
	*J(p.Add(a, v(u(l0))+484)) = 0
b:
	j = i(*B(p.Add(a, v(u(l0))+480)))
	if j != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+476)) = e
	*B(p.Add(a, v(u(l0))+480)) = b(e)
	k = *I(p.Add(a, v(u(l0))+464))
	Fn9058(m, k)
	a = m.M
	*J(p.Add(a, v(u(l0))+464)) = 0
c:
	l = Fn13942(m, l0+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+76))
	f = 0
	*I(p.Add(a, v(u(l0))+76)) = f
	if c == f {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	return l0
a:
	return 0
}
func Fn14602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn14687(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, k, l, n, s, t, w, x, y, e, z, o, A, f i
	var C, q, D, r j
	_ = D
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if g != 0 {
		goto a
	}
	o = 0
b:
	*I(p.Add(a, v(u(c))+4)) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if A != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+40)) = -1
c:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = r
	f = 0
	*I(p.Add(a, v(u(c))+308)) = f
	*J(p.Add(a, v(u(c))+296)) = r
	*H(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 2))) = h(f)
	Fn22830(m, c+320)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))) = b(f)
	Fn52153(m, c+220)
	a = m.M
	return o
a:
	d = g
	k = 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, n, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	C = *J(p.Add(a, v(u(l0))+2040))
	q = 1
	*J(p.Add(a, v(u(l0))+2040)) = C + q
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	D = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, x&63*1680, i(17712752), 8))), base.Ui64(q)))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(y)
	*J(p.Add(a, u(d))) = 0
	if t != 0 {
		goto f
	}
	e = k
g:
	if l != 0 {
		d = l
		k = e
		goto d
	}
	z = 0
	*B(p.Add(a, v(u(c))+8)) = b(z)
	*J(p.Add(a, v(u(c))+12)) = 0
	o = e
	goto b
e:
	return 0
f:
	e = 1
	goto g
}
func Fn14809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, g, h, r, d, s, t, j, k, l, n, b, e, w, f, o i
	var c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	g = q + l1*112
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	r = m.G1
	d = 0
	if l2 == d {
		c = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1394, 1))))
	if t&1 != 0 {
		goto b
	}
	j = 12
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 0, 4)))
	if k == 0 {
		c = d
		goto a
	}
	l = 24
	n = 0
	b = h + l
	e = l2
d:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+-10)), 0, 2))))
	f = n + w
	if u(h+k*l) <= u(b) {
		c = f
		goto a
	}
	o = 1
	if u(o) < u(e) {
		n = f
		b = b + 24
		e = i(u(e) >> (uint(o) % 32))
		goto d
	}
	c = f
a:
	return c
b:
	j = 16
	goto c
}
func Fn15078(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn15375(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn15091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, k, l, n, o, q, r, s i
	var t j
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn15093(m, b+4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	c = Fn15069(m, f, b+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	Fn15094(m, c+20, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	m.G0 = b + 16
	return
a:
	return
b:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < l {
		goto e
	}
	n = *I(p.Add(a, v(u(b))+4))
	o = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, n, o&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn15158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, s, t, w, o, x, y i
	var q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	w = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
	q = d
	r = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(k) < u(j)) {
		q = c
		r = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn15263(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, l, n, e, o, c, q, f, r i
	var g j
	k = m.G0
	d = k - 32
	m.G0 = d
	l = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 2))) = h(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = 0
	*I(p.Add(a, v(u(d))+12)) = l0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	*I(p.Add(a, v(u(d))+16)) = n
	e = Fn16342(m, d+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if e != 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
		if u(q+-3) < 2 {
		} else {
			g = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = g
			f = 0
			*I(p.Add(a, v(u(c))+588)) = f
			*B(p.Add(a, v(u(c))+76)) = b(f)
			*I(p.Add(a, v(u(c))+72)) = 1
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
			*I(p.Add(a, v(u(c))+624)) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = g
		}
	}
	m.G0 = d + 32
	return e
}
func Fn15387(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn15388(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn15397(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn15398(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn15497(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn15498(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn15839(m *base.Module) {
	a := m.M
	var A, d, C, D, E, F, l, G, H, n, J, e, b, o, q, K i
	var r, L, N, s, O, P, t, Q, R, S, g, w, f, c, x, h i
	var T, y, U, j, z, V i
	A = m.G0
	d = A - 16
	m.G0 = d
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17821868, 1))))
	if C != 1 {
		goto a
	}
	D = *I(p.Add(a, k[4]))
	Fn15841(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	l = *I(p.Add(a, k[4]))
	if l == F {
		goto c
	}
	G = Fn15842(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn9018(m, G, 160)
	a = m.M
c:
	n = 0
	*I(p.Add(a, k[4])) = n
	J = m.G0
	e = J - 16
	m.G0 = e
	b = *I(p.Add(a, k[5]))
	if b == n {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if o == 0 {
		goto e
	}
	Fn9018(m, o, 1)
	a = m.M
e:
	q = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + q
	Fn15281(m, e+q)
	a = m.M
	Fn15282(m, b)
	a = m.M
	Fn9018(m, b, 28)
	a = m.M
d:
	K = 0
	r = *I(p.Add(a, k[6]))
	if r == K {
		goto f
	}
	L = Fn15283(m, r)
	a = m.M
	Fn9018(m, L, 20)
	a = m.M
f:
	m.G0 = e + 16
	N = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17822320, 4)))
	if s == N {
		goto g
	}
	O = Fn15276(m, s)
	a = m.M
	Fn9018(m, O, 20)
	a = m.M
g:
	P = 0
	t = *I(p.Add(a, k[7]))
	if t == P {
		goto h
	}
	Q = Fn15285(m, t)
	a = m.M
	Fn9018(m, Q, 20)
	a = m.M
h:
	R = 0
	*I(p.Add(a, k[7])) = R
	S = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17822380, 4)))
	if g == S {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	w = d + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if c == x {
		j = c
		z = f
		goto j
	}
	h = x + -36
k:
	T = Fn15513(m, h)
	a = m.M
	if c != T {
		h = h + -36
		goto k
	}
	y = *I(p.Add(a, u(w)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	j = U
	z = y
j:
	*I(p.Add(a, v(u(f))+4)) = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn9018(m, j, V-j)
	a = m.M
i:
	Fn9018(m, g, 12)
	a = m.M
a:
	m.G0 = d + 16
	return
b:
	return
}
func Fn15923(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn15924(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn16021(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn16023(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn16216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, D, n, E, o, q, F, r, e, G, J, s, t, K, L i
	var w, x, f, N, g, h, O, P, y, z, Q, R, A, S, T, U i
	var k, V, C, W, X, l, Y, Z i
	c = l0 + 276
	d = l1
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	n = i(u(D+31)>>3) & 536870908
	if n == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+276))
	base.MemoryFill(m, E, i(0), n)
d:
	o = *I(p.Add(a, v(u(l0))+160))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+d*112)), 12, 4)))
	if q == 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o+d*112)), 52, 4)))
	r = q * 24
	e = F + 16
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	s = J + -1
	t = G + i(u(s)>>3)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	L = i(j(K) | j(i(1)<<(uint(s&7)%32)))
	*B(p.Add(a, u(t))) = b(L)
	w = r + -24
	if w != 0 {
		r = w
		e = e + 24
		goto f
	}
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(f) <= u(x) {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = x
	h = N
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if O&P == 0 {
		goto h
	}
	k = 1
i:
	V = *I(p.Add(a, v(u(l0))+280))
	C = i(u(V+31)>>3) & 536870908
	if C == 0 {
		goto j
	}
	W = *I(p.Add(a, v(u(l0))+276))
	base.MemoryFill(m, W, i(0), C)
j:
	if k != 0 {
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 444, 4)))
	if d == l {
		goto b
	}
	if 63 < u(l) {
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 17, 1))))
	if Z&128 != 0 {
		d = l
		goto c
	}
b:
	return k
a:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	R = *I(p.Add(a, v(u(c))+8))
	A = -1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = *I(p.Add(a, v(u(l2))+8))
	k = base.B2i32(Q&(R^A)&T&(U^A) != 0)
	goto i
h:
	y = 4
	z = g + y
	if u(z) < u(f) {
		g = z
		h = h + y
		goto g
	}
	goto a
	goto a
}
func Fn16396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, l, n, o, q, e, r i
	var s j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9975824
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	d = l0 + 8
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if f < c {
		goto a
	}
	s = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = s
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = -1
	o = 0
	*B(p.Add(a, v(u(l0))+24)) = b(o)
	*I(p.Add(a, v(u(l0))+20)) = l3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q != 3 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 6944, 4)))
	if e == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = e
d:
	r = 1
	*B(p.Add(a, v(u(l0))+24)) = b(r)
	*I(p.Add(a, v(u(l3))+v(k[8]))) = l0
c:
	return l0
a:
	h = *I(p.Add(a, u(l2)))
	l = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, d, h, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn16428(m *base.Module, l0 int32) {
	a := m.M
	var r, s, Q, t, R, w, x, y, b, h, k, l, e, f, S, z i
	var A, B, C, D, T, n, E, o, F, g, G, H, U, K, V, W i
	var c, L, X, Y, Z, aa, N, O, q, P, ab, ac i
	var d j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Q = *I(p.Add(a, v(u(l0))+28))
	t = *I(p.Add(a, v(u(l0))+40))
	R = *I(p.Add(a, v(u(l0))+44))
	w = Q - r + t + R
	if u(w) < u(s) {
		x = s
	} else {
		x = w
	}
	*I(p.Add(a, v(u(l0))+48)) = x
	y = *I(p.Add(a, v(u(l0))+12))
	b = *I(p.Add(a, v(u(l0))+8))
	if u(y-b) < 5 {
		K = t
	} else {
		h = l0 + 8
		k = y + -4
		if b == k {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
			if b+(k-b) != l {
				e = k
				f = b
				for {
					S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					z = 0
					*I(p.Add(a, u(e))) = z
					A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(f))) = S
					if A == z {
					} else {
						Fn9058(m, A)
						a = m.M
					}
					B = 4
					C = f + B
					D = e + B
					if D != l {
						e = D
						f = C
						continue
					}
					break
					break
				}
				T = *I(p.Add(a, v(u(h))+4))
				n = T
				E = C
			} else {
				n = l
				E = b
			}
			o = b + (E - b)
			if o == n {
			} else {
				F = n
				for {
					g = F + -4
					G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
					H = 0
					*I(p.Add(a, u(g))) = H
					if G == H {
					} else {
						Fn9058(m, G)
						a = m.M
					}
					if g != o {
						F = g
						continue
					}
					break
					break
				}
			}
			*I(p.Add(a, v(u(h))+4)) = o
		}
		U = *I(p.Add(a, v(u(l0))+40))
		K = U
	}
	V = *I(p.Add(a, v(u(l0))+32))
	if u(V) <= u(K) {
	} else {
		W = m.G0
		c = W - 16
		m.G0 = c
		L = *I(p.Add(a, v(u(l0))+48))
		X = *I(p.Add(a, v(u(l0))+28))
		Y = *I(p.Add(a, v(u(l0))+20))
		Z = *I(p.Add(a, v(u(l0))+40))
		aa = *I(p.Add(a, v(u(l0))+44))
		N = X - Y + Z + aa
		if u(N) < u(L) {
			O = L
		} else {
			O = N
		}
		*I(p.Add(a, v(u(l0))+48)) = O
		Fn16432(m, l0+20)
		a = m.M
		q = 0
		*I(p.Add(a, v(u(l0))+28)) = q
		d = 0
		*J(p.Add(a, v(u(l0))+20)) = d
		Fn16433(m, l0+8)
		a = m.M
		*I(p.Add(a, v(u(l0))+16)) = q
		*J(p.Add(a, v(u(l0))+8)) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = q
		*J(p.Add(a, u(c))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = c
		Fn14616(m, c+12)
		a = m.M
		*J(p.Add(a, u(l0))) = d
		*J(p.Add(a, v(u(l0))+40)) = d
		m.G0 = c + 16
	}
	P = *I(p.Add(a, v(u(l0))+8))
	ab = *I(p.Add(a, v(u(l0))+12))
	if P == ab {
	} else {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		*I(p.Add(a, u(l0))) = ac
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
	return
}
func Fn16512(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, h, j, e, k, l, n, c, f, o, q, r, s i
	_, _ = l, r
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 1))))
	if g != 1 {
		goto b
	}
	d = 0
	*I(p.Add(a, v(u(l0))+432)) = d
	*B(p.Add(a, v(u(l0))+436)) = b(d)
	h = *I(p.Add(a, v(u(l0))+420))
	Fn9058(m, h)
	a = m.M
	*J(p.Add(a, v(u(l0))+420)) = 0
b:
	j = i(*B(p.Add(a, v(u(l0))+416)))
	if j != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(l0))+412)) = e
	*B(p.Add(a, v(u(l0))+416)) = b(e)
	k = *I(p.Add(a, v(u(l0))+400))
	Fn9058(m, k)
	a = m.M
	*J(p.Add(a, v(u(l0))+400)) = 0
c:
	l = Fn13942(m, l0+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+12))
	f = 0
	*I(p.Add(a, v(u(l0))+12)) = f
	if c == f {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	return l0
a:
	return 0
}
func Fn16727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, c, e, j, k, l, n, o, q, r, s, d, t, w i
	var x, y, z, A, b i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if f != 1 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	b = base.B2i32(j&k != 0)
a:
	return b & 1
b:
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if l1 == 0 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	b = t
	goto a
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if l == 1 {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
		b = n
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	b = q
	goto a
d:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	if w != 1 {
		b = 0
		goto a
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 244, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		b = z
		goto a
	}
	return 0
}
func Fn16906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, q, r, s, e, t, w, f, x, d, g i
	var y, z, A, C, D, E, h, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto d
	}
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != 1 {
		goto b
	}
	l = i(*B(p.Add(a, v(u(c))+57)))
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 776, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = Fn16899(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	e = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		h = 0
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+44))
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
		goto f
	}
	f = 0
	*I(p.Add(a, v(u(l0))+36)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	x = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, x)
	a = m.M
f:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = t
	return l0 + 24
d:
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	return l1
a:
	return 0
c:
	return h
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+220))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	h = A
	goto c
}
func Fn16917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, q, r, s, e, t, w, f, x, d, g i
	var y, z, A, C, D, E, h, F i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if j != 0 {
		goto d
	}
	k = i(*B(p.Add(a, v(u(c))+272)))
	if k != 1 {
		goto b
	}
	l = i(*B(p.Add(a, v(u(c))+57)))
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 776, 4)))
	m.T0[o].(func(*base.Module, i))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = Fn16913(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	e = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		h = 0
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+44))
	w = i(*B(p.Add(a, v(u(l0))+40)))
	if w != 1 {
		goto f
	}
	f = 0
	*I(p.Add(a, v(u(l0))+36)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	x = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, x)
	a = m.M
f:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = t
	return l0 + 24
d:
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	return l1
a:
	return 0
c:
	return h
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+236))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	h = A
	goto c
}
func Fn16966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, n, o, c, d, f, q, r, g, s, t, h, w, x, j i
	var y, z, A, C, D, E, F, G, k i
	_ = l
	e = 0
	l = Fn16663(m, l0, e, e, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = o + 24
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d != 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if f != 0 {
		c = f
		goto c
	}
d:
	if d == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 280, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+116))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 280, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 80, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, h, A, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))) = b(k)
b:
	return 0
a:
	return 0
}
func Fn17123(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, e, f, g, n, d, h, o, j, q, r, k, s i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 4)))
	if l == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+624)) = 0
	}
	c = l0 + 552
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == 0 {
	} else {
		f = 0
		*I(p.Add(a, u(c))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = f
		g = 18399584
		*I(p.Add(a, v(u(c))+8)) = g
		*I(p.Add(a, v(u(c))+4)) = g
		n = *I(p.Add(a, v(u(c))+16))
		*I(p.Add(a, v(u(c))+12)) = n
		d = e
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	}
	o = i(*B(p.Add(a, v(u(l0))+248)))
	if o != 1 {
	} else {
		j = 0
		*I(p.Add(a, v(u(l0))+244)) = j
		*B(p.Add(a, v(u(l0))+248)) = b(j)
		q = *I(p.Add(a, v(u(l0))+232))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+232)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
	} else {
		k = 0
		*I(p.Add(a, v(u(l0))+36)) = k
		*B(p.Add(a, v(u(l0))+40)) = b(k)
		s = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, e, j, k, f, g, l, n, o, q, r, d, s, t, w i
	_ = n
	h = m.G0
	c = h - 48
	m.G0 = c
	e = Fn17425(m, l0, l1, c+44)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(k)
a:
	m.G0 = c + 48
	return e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if f == 0 {
		goto a
	}
	g = 1
	*B(p.Add(a, v(u(c))+32)) = b(g)
	*B(p.Add(a, v(u(c))+12)) = b(g)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, v(u(c))+8)) = l
	n = Fn28887(m, l1, c+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = i(*B(p.Add(a, v(u(c))+32)))
	if q != 1 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(c))+12)))
	if r&1 != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+8))
	if d == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return 0
}
func Fn17581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, c, h, k, q, r, s, d, t, w, l, e, x, y, n i
	var f, z j
	_ = q
	g = 0
	o = m.G0
	c = o - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(g)
	*I(p.Add(a, u(l0))) = 10037064
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = f
	*J(p.Add(a, v(u(c))+8)) = 4
	h = 8
	k = 0
	q = Fn17599(m, l0+h, l1, k, 0, l0, k, c+16, c+h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		s = i(m.ExcTag)
		z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		d = c + 16
		t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		if t == 0 {
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
			Fn9058(m, w)
			a = m.M
		}
		l = *I(p.Add(a, v(u(d))+4))
		if l == 0 {
		} else {
			Fn9018(m, l, 1)
			a = m.M
		}
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		return 0
	}
	e = c + 16
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if x == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
		Fn9058(m, y)
		a = m.M
	}
	n = *I(p.Add(a, v(u(e))+4))
	if n == 0 {
	} else {
		Fn9018(m, n, 1)
		a = m.M
	}
	m.G0 = c + 48
	return l0
}
func Fn17588(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn17638(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn17671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, e, F, G, b, K, f, n, o, q, r, L, g, s, N, O i
	var t, P, w, Q, R, h, S, T, k, U, c, x, y, V, W, X i
	var l, Y, Z, aa, ab, ac, ad, ae, af, ag, z i
	var A, ah, B, ai, C, D, aj, ak, al, am j
	var an, ao d
	_, _, _ = aa, ad, af
	E = m.G0
	e = E - 32
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if F == 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	b = G
f:
	K = m.G0
	f = K - 16
	m.G0 = f
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	o = 7
	q = n & o
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 22, 2))))
	if q != r&o {
		goto b
	}
	switch q + -3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
		c = 1
	}
a:
	m.G0 = f + 16
	if c != 0 {
		goto k
	}
	x = 24
	y = b + x
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, u(l1)))
	if y != V+W*x {
		b = y
		goto f
	}
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = Fn17691(m, e+8, l2, X, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *I(p.Add(a, u(l0)))
	aa = Fn17727(m, l1, l, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	af = Fn17561(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
k:
	m.G0 = e + 32
	return
b:
	c = 0
	goto a
d:
	c = 1
	goto a
j:
	if (r|n)&512 == 0 {
		goto m
	}
	an = Fn17733(m, b)
	a = m.M
	ao = Fn17696(m, l2)
	a = m.M
	c = base.F64_eq(an, ao)
	goto a
i:
	U = Fn17732(m, b, l2)
	a = m.M
	c = U
	goto a
h:
	B = *J(p.Add(a, u(b)))
	ai = *J(p.Add(a, u(l2)))
	if B != ai {
		c = 0
		goto a
	}
	if B == 0 {
		c = 1
		goto a
	}
	h = 0
	C = 0
n:
	S = *I(p.Add(a, v(u(b))+16))
	T = *I(p.Add(a, v(u(l2))+16))
	k = Fn17726(m, S+h, T+h)
	a = m.M
	if k == 0 {
		c = k
		goto a
	}
	D = C + 1
	aj = *J(p.Add(a, u(b)))
	if v(aj) <= v(D) {
		c = k
		goto a
	}
	h = h + 24
	C = D
	goto n
g:
	A = *J(p.Add(a, u(b)))
	ah = *J(p.Add(a, u(l2)))
	if A != ah {
		goto b
	}
	if base.I32_wrap_i64(A) == 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(b))+16))
	g = L
o:
	Fn17731(m, f+12, l2, g)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	N = *I(p.Add(a, v(u(l2))+16))
	O = *I(p.Add(a, u(l2)))
	if s == N+O*48 {
		goto b
	}
	t = 24
	P = Fn17726(m, g+t, s+t)
	a = m.M
	if P == 0 {
		goto b
	}
	z = 48
	w = g + z
	Q = *I(p.Add(a, v(u(b))+16))
	R = *I(p.Add(a, u(b)))
	if w == Q+R*z {
		goto d
	}
	g = w
	goto o
m:
	ak = *J(p.Add(a, u(b)))
	al = *J(p.Add(a, u(l2)))
	c = base.B2i32(ak == al)
	goto a
l:
	ac = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ad = Fn17561(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
c:
	return
	goto c
}
func Fn17749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, h, c, j, d, k, e, l, n, o i
	b = Fn9012(m, 12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l1))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10039312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, v(u(l2))+4)) = 0
	c = Fn9012(m, 8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = k
	*I(p.Add(a, v(u(l2))+4)) = c
	*I(p.Add(a, u(c))) = 10037816
	*I(p.Add(a, v(u(d))+4)) = 0
	e = Fn9012(m, 8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *I(p.Add(a, v(u(l2))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = n
		*I(p.Add(a, v(u(d))+4)) = e
		*I(p.Add(a, u(e))) = 10039376
		o = *I(p.Add(a, v(u(l2))+4))
		*I(p.Add(a, v(u(l0))+36)) = o
		return
	}
a:
	return
}
func Fn17807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, k, l j
	var e, n, d, o, q, r, f, s i
	c = 0
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = g
	e = 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = h
	*J(p.Add(a, v(u(l0))+16)) = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = n
	k = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l0))+16)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = c
	d = 0
	*I(p.Add(a, v(u(l1))+24)) = d
	*J(p.Add(a, v(u(l1))+16)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = r
	*I(p.Add(a, v(u(l1))+28)) = d
	*I(p.Add(a, v(u(l1))+32)) = d
	*I(p.Add(a, v(u(l1))+36)) = d
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = l
	f = 48
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))) = b(s)
	return l0
}
func Fn17967(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, c, d, e, f, g, n, o, q, r, s, t i
	var k, w j
	_, _ = q, s
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	if v(l1) < 2147483648 {
		goto b
	}
	c = 470
c:
	if -1 < l1 {
		goto d
	}
	d = 278
e:
	if v(l1) < 4294967296 {
		goto f
	}
	e = d
g:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	if l3 != 0 {
		goto h
	}
	f = 2
i:
	if l3 != 0 {
		goto j
	}
	g = 0
k:
	Fn17963(m, l0, f, a+8, l2, g)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto l
	}
	s = Fn17561(m, a+8)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 502
	goto c
d:
	d = 406
	goto e
f:
	e = c
	goto g
l:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return
h:
	f = 3
	goto i
j:
	g = 10001
	goto k
}
func Fn17970(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, c, d, e, f, g, n, o, q, r, s, t i
	var k, w j
	_, _ = q, s
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	if v(l1) < 2147483648 {
		goto b
	}
	c = 470
c:
	if -1 < l1 {
		goto d
	}
	d = 278
e:
	if v(l1) < 4294967296 {
		goto f
	}
	e = d
g:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	if l3 != 0 {
		goto h
	}
	f = 4
i:
	if l3 != 0 {
		goto j
	}
	g = 0
k:
	Fn17963(m, l0, f, a+8, l2, g)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto l
	}
	s = Fn17561(m, a+8)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 502
	goto c
d:
	d = 406
	goto e
f:
	e = c
	goto g
l:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return
h:
	f = 5
	goto i
j:
	g = 10002
	goto k
}
func Fn17986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y, z i
	var A j
	_, _, _ = r, w, y
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn9012(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	g = c
c:
	d = Fn17651(m, b+8, l1, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 0 {
		k = h
		goto d
	}
	e = Fn9012(m, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	k = e
d:
	r = Fn17727(m, l0+104, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = Fn17561(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn17561(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn17994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y, z i
	var A j
	_, _, _ = r, w, y
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn9012(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	g = c
c:
	d = Fn17651(m, b+8, l1, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 0 {
		k = h
		goto d
	}
	e = Fn9012(m, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	k = e
d:
	r = Fn17727(m, l0+128, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = Fn17561(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn17561(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn18003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y, z i
	var A j
	_, _, _ = r, w, y
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn9012(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	g = c
c:
	d = Fn17691(m, b+8, l1, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 0 {
		k = h
		goto d
	}
	e = Fn9012(m, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	k = e
d:
	r = Fn17727(m, l0+104, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = Fn17561(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn17561(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn18078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, q, c, g, d, h, b, e, j, k, l, n i
	f = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = f
	g = f
c:
	d = o + c
	if d == q {
		goto a
	}
	h = -48
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if u((b+h)&255) < 10 {
		e = h
		goto b
	}
	if 6 <= u((b+-65)&255) {
		goto d
	}
	e = -55
b:
	j = 1
	*I(p.Add(a, u(l1))) = d + j
	k = 4
	l = g<<(uint(k)%32) + b + e
	n = c + j
	if n != k {
		c = n
		g = l
		goto c
	}
	return l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = 8
	return 0
d:
	if 6 <= u((b+-97)&255) {
		goto a
	}
	e = -87
	goto b
}
func Fn18596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, k, l, e, f, d, t, w, n, x, y, o, q i
	var r, s, z j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = z
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	w = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if n == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = n
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
	o = d
	q = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(q)
	*I(p.Add(a, u(l0))) = o
	return
c:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = g
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(s) <= v(r) {
		goto g
	}
	k = *I(p.Add(a, u(c)))
	if k != 0 {
		c = k
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(v(s) < v(r)) {
		o = c
		q = 0
		goto f
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		c = l
		goto b
	}
	goto h
d:
	return
}
func Fn19054(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.M
	var o, e, f, q j
	var b, r, g, h, a, s i
	var k, l, n d
	o = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 56, 8)))
	e = 0
	b = 0
b:
	if base.I32_wrap_i64(j(v(o)>>(uint(e)%64)))&1 != 0 {
		goto c
	}
	f = e + 1
	if f != 64 {
		e = f
		b = b + 1
		goto b
	}
d:
	return d(1)
c:
	k = Fn19055(m, l0, l1, b)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_lt(k, d(1)) != 0 {
		n = k
		goto e
	}
	g = b
f:
	q = *J(p.Add(c, v(u(l1))+56))
	h = g
g:
	a = h + 1
	if 63 < u(a) {
		goto d
	}
	if j(v(q)>>(uint(base.I64_extend_i32_u(a))%64))&1 == 0 {
		h = a
		goto g
	}
	l = Fn19055(m, l0, l1, a)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.F64_lt(l, d(1)) == 0 {
		g = a
		goto f
	}
	n = l
e:
	return n
a:
	return d(0)
}
func Fn19100(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, b, q, e, r, s, t, w, x, y, z, f, A, C i
	var D, g, E, h, j i
	var k, l d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 536, 4)))
	b = m.T0[o].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	k = m.T0[s].(func(*base.Module, i) d)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 128, 4)))
	l = m.T0[x].(func(*base.Module, i) d)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+28))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	if f != 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	if A != 1 {
		goto c
	}
b:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 41, 1))))
	if C != 0 {
		g = f
		goto d
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	g = D
d:
	j = g ^ 1
e:
	return j & 1
a:
	return 0
c:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if E != 0 {
		goto f
	}
	h = base.F64_lt(k, l)
g:
	j = h
	goto e
f:
	h = base.F64_gt(k, l)
	goto g
}
func Fn19101(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, b, q, d, r, s, t, w, x, y, z, e, A, C i
	var D, f, E, g, h i
	var k, l j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 536, 4)))
	b = m.T0[o].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	k = m.T0[s].(func(*base.Module, i) j)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	l = m.T0[x].(func(*base.Module, i) j)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+28))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	if e != 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	if A != 1 {
		goto c
	}
b:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 41, 1))))
	if C != 0 {
		f = e
		goto d
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	f = D
d:
	h = f ^ 1
e:
	return h & 1
a:
	return 0
c:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if E != 0 {
		goto f
	}
	g = base.B2i32(k < l)
g:
	h = g
	goto e
f:
	g = base.B2i32(l < k)
	goto g
}
func Fn19134(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, k, r, f, s, l, t, n, w, g, x, y i
	var c, o, d j
	base.MemoryFill(m, l0, i(0), i(116))
	e = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	q = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if s&4096 != 0 {
		l = f
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = o
	t = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = w
	*I(p.Add(a, v(u(n))+8)) = l0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = d
	g = 0
	*I(p.Add(a, v(u(l0))+128)) = g
	*J(p.Add(a, v(u(l0))+120)) = d
	*J(p.Add(a, v(u(l0))+112)) = -8589934592
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = g
	*J(p.Add(a, v(u(l0))+180)) = 25769803776
	*J(p.Add(a, v(u(l0))+172)) = 4294967296
	*J(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, u(l0))) = 10112556
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 2))) = h(g)
	x = i(*B(p.Add(a, v(u(l0))+111)))
	y = x | 1
	*B(p.Add(a, v(u(l0))+111)) = b(y)
	return l0
}
func Fn19175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, s, g, t, e, w, k, x, l, y, n, o, f, z, A i
	var c, q, r j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = q
	x = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = y
	*I(p.Add(a, v(u(l))+8)) = l0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = r
	n = 0
	*B(p.Add(a, v(u(l0))+111)) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = r
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(o)
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = 2
	*I(p.Add(a, v(u(l0))+112)) = n
	*I(p.Add(a, v(u(l0))+124)) = l2
	*I(p.Add(a, v(u(l0))+120)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*I(p.Add(a, u(l0))) = 9832664
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	A = o | z
	*B(p.Add(a, v(u(l0))+111)) = b(A)
	return l0
}
func Fn19383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, t, g, k, w, l j
	var x, n, d, y, z, e, A, o, f, q, C, r i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	x = 12
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(y)
	z = 256
	*H(p.Add(a, v(u(l0))+96)) = h(z)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		o = e
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	q = 0
	*I(p.Add(a, v(u(l0))+112)) = q
	*I(p.Add(a, v(u(l0))+120)) = l2
	C = 8
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	*I(p.Add(a, u(l0))) = 9918340
	*B(p.Add(a, v(u(l0))+104)) = b(q)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	w = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	l = w * 21
	if base.I32_wrap_i64(j(v(l)>>32)) != 0 {
		r = -1
	} else {
		r = base.I32_wrap_i64(l)
	}
	*I(p.Add(a, v(u(l0))+80)) = r
	return l0
}
func Fn20152(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, c, q, r, s, e, f, t, w, x, g, y, h, z, A i
	var k, l, d i
	var C j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 732, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == -1 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if u(r) <= u(c) {
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+116))
	e = c << 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	C = m.T0[w].(func(*base.Module, i) j)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 1
	y = *I(p.Add(a, v(u(l1))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y+e)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 105, 1))))
	if z != g {
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	if A != 1 {
		goto c
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	d = k
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(d)
	return
b:
	l = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l
	d = l
	goto d
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = base.I32_wrap_i64(C)
	d = g
	goto d
}
func Fn20153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, q, r, e, f, s, t, w, g, x, h, y, z i
	var k, d i
	var A j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 736, 4)))
	c = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == -1 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if u(q) <= u(c) {
		goto b
	}
	r = *I(p.Add(a, v(u(l1))+116))
	e = c << 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r+e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	A = m.T0[t].(func(*base.Module, i) j)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 1
	x = *I(p.Add(a, v(u(l1))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x+e)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 105, 1))))
	if y != g {
		goto c
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	if z != 1 {
		goto c
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	d = k
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(d)
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	d = 1
	goto d
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = base.I32_wrap_i64(A)
	d = g
	goto d
}
func Fn20235(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, g, c, h, j, e, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10183180
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	c = *I(p.Add(a, v(u(l0))+160))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+164)) = c
		h = *I(p.Add(a, v(u(l0))+168))
		Fn9018(m, c, h-c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9948048
	j = i(*B(p.Add(a, v(u(l0))+40)))
	if j != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		k = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn20463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, c, g, d, e, h, k, l, n, o, q, r, s, t, w, x i
	var y, z j
	f = m.G0
	c = Fn9012(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l2
	*I(p.Add(a, u(c))) = d
	e = c + 8
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if h < d {
		goto c
	}
	y = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = y
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = k
d:
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	return
b:
	return
c:
	l = *I(p.Add(a, u(l3)))
	n = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, e, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if r != 1 {
		goto e
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < s {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+8))
	w = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, t, w&2147483647)
	a = m.M
a:
	Fn9018(m, c, 20)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
e:
	if c == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn20587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64) int32 {
	a := m.M
	var f, g, h, j, k, l, n, o, q, b, r, s, t, c, e, w i
	var x, y, z i
	if l3 != 0 {
		return 4
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 112, 16043876, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, 16043876, 84561, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	l = Fn20588(m, l0, l4, 0, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	b = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != -1 {
		goto c
	}
	return 2
a:
	return 0
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	t = *I(p.Add(a, v(u(l0))+60))
	if t < 0 {
		goto d
	}
	c = l0 + 64
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+b<<2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i, d, i) i)(m, e, l4, l5, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
d:
	c = s
	goto e
}
func Fn20944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, c, e, l, n, f, o, g, q, h i
	var r, s, t j
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if c != 0 {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = e
		l = *I(p.Add(a, u(c)))
		*I(p.Add(a, v(u(b))+148)) = l
		n = *I(p.Add(a, v(u(c))+4))
		if e != 0 {
			f = n
		} else {
			f = b + 148
		}
		*I(p.Add(a, v(u(b))+152)) = f
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
		*J(p.Add(a, v(u(b))+136)) = r | 524288
	}
	o = *I(p.Add(a, v(u(l1))+4))
	g = Fn16390(m, o, 20000, d+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if g != 0 {
	} else {
		h = *I(p.Add(a, v(u(l1))+52))
		s = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 8)))
		t = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(h))+136)) = s | t
	}
	m.G0 = d + 16
	return g
}
func Fn22077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, k, l i
	var n, o, q j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	d = 14814388
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(l0))+12)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = c
	*J(p.Add(a, v(u(l0))+40)) = 0
	*I(p.Add(a, v(u(l0))+16)) = l0 + 12
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = e
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = f
	*I(p.Add(a, v(u(l0))+4)) = l0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = g
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = k
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 2))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(c)
	*H(p.Add(a, v(u(l0))+78)) = h(c)
	*H(p.Add(a, v(u(l0))+76)) = h(l)
	return l0
}
func Fn22209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, W, y, X, Y, Z, aa, z, A, C, e, ab, f, D, ac i
	var d, E, g, F, h, j, G, k, l, H, n, J, o, K, L, N i
	var O, P, ad, ae, Q, q, r, R, s, S, t, T, U, c, af, V i
	w = l0 + 36
	if l2 != 0 {
		goto e
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = x
	W = *I(p.Add(a, v(u(l0))+20))
	y = W + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = y
	C = y
	e = x
f:
	if e == C {
		V = 0
		goto g
	}
	ab = *I(p.Add(a, v(u(l0))+12))
	f = ab + 132
	D = 0
	ac = m.G0
	d = ac - 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if u(g) <= u(E) {
		P = D
		goto b
	}
	F = 0
	h = E
	j = -1
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if G == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = G
	k = 0
	l = d + 8
j:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if H == 0 {
		goto k
	}
	n = 0
	J = j - k
l:
	o = 1
	K = J + o
	if i(u(H)>>(uint(n)%32))&o == 0 {
		n = n + o
		J = K
		goto l
	}
	c = K
c:
	if c == -1 {
		goto d
	}
	if u(c) <= u(e) {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = c
m:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	V = af
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))) = b(V)
	return 0
d:
	return 137
e:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 276, 4)))
	Fn26234(m, X, l1, Z, l0+48, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if u(A) < u(z) {
		goto d
	}
	C = A
	e = z
	goto f
n:
	return 0
a:
	c = -1
	goto c
b:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ae = *I(p.Add(a, v(u(f))+8))
	Q = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ad & (ae ^ Q)
	q = D
	r = P + Q
o:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+q)), 0, 1))))
	if R == 0 {
		goto p
	}
	s = 0
	S = r
q:
	t = 1
	T = S + t
	if i(u(R)>>(uint(s)%32))&t == 0 {
		s = s + t
		S = T
		goto q
	}
	c = T
	goto c
r:
	P = N << 5
	goto b
i:
	N = F + 1
	O = h + 4
	if u(O) < u(g) {
		F = N
		h = O
		j = j + 32
		goto h
	}
	goto r
k:
	L = k + -8
	if L != -32 {
		k = L
		l = l + 1
		goto j
	}
	goto a
p:
	U = q + 1
	if U != 4 {
		q = U
		r = r + 8
		goto o
	}
	goto a
	goto a
}
func Fn22374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, e, k, c, q, r, s, f, g, t, w, x, y, z, A, l i
	var C, n, D, E i
	var d, F, G j
	_ = D
	o = m.G0
	e = o - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l2
	*I(p.Add(a, v(u(l0))+48)) = l1
	k = 1
	*B(p.Add(a, v(u(l0))+44)) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l3
	if l2&k == 0 {
		goto c
	}
	c = e + 7
	d = base.I64_extend_i32_u(l1)
	if 250 < v(d) {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	f = 1
a:
	g = c + f
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l0, 33554432)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		l = g
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1708, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(A)
	l = g + 1
e:
	C = *I(p.Add(a, v(u(l0))+12))
	n = e + 7
	D = Fn28736(m, C+5216, n, l-n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	m.G0 = e + 16
	return 0
d:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		q = 252
		*B(p.Add(a, u(c))) = b(q)
		f = 3
		goto a
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		r = 253
		*B(p.Add(a, u(c))) = b(r)
		F = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
		G = j(v(d) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(G)
		f = 4
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
	s = 254
	*B(p.Add(a, u(c))) = b(s)
	f = 9
	goto a
b:
	return 0
}
func Fn22484(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, r, b, j, e, c, f, k, l i
	var s, n, g, t, o, w, q d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != 0 {
		goto a
	}
	l = 0
b:
	return l
a:
	r = *I(p.Add(a, v(u(l0))+4))
	b = 0
	j = h << 2
	e = r
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b == 0 {
		goto d
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	g = d(2.220446049250313e-16)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_gt(base.F64_add(base.F64_add(base.F64_sub(s, base.F64_mul(n, g)), base.F64_sub(t, base.F64_mul(o, g))), base.F64_sub(w, base.F64_mul(q, g))), base.F64_add(q, base.F64_add(o, n))) == 0 {
		f = b
		goto e
	}
d:
	f = c
e:
	k = j + -4
	if k != 0 {
		b = f
		j = k
		e = e + 4
		goto c
	}
	l = f
	goto b
}
func Fn22575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, q, r, s, t, w, d, e, c, g, f, x, h, y i
	var j, l, z, A, C, D, E, F, G i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1168, 4)))
	if r != 0 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1442, 1))))
	if s&1 == 0 {
		goto a
	}
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	d = 1739
	e = 0
	c = -40
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if d < f {
		goto b
	}
	if g+f <= d {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	h = 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	l = y
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+l2<<2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+D*112)), 56, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = F
	*I(p.Add(a, v(u(b))+4)) = E
	*I(p.Add(a, u(b))) = 424663
	Fn25222(m, l0, 1, 1739, l, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
a:
	m.G0 = b + 16
	return
g:
	l = 433701
	goto e
b:
	j = c + 4
	if j != 0 {
		e = g + e
		c = j
		goto d
	}
	goto g
f:
	return
}
func Fn22596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn22759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, e, h, j, f, k, l, n, d i
	g = m.G0
	b = g - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if c != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 826667
	*I(p.Add(a, v(u(b))+4)) = 308417
	*I(p.Add(a, u(b))) = 4
	e = 0
	Fn52178(m, 1243, e, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	d = e
a:
	m.G0 = b + 32
	return d
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if u(l1) < u(j) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 82136
	*I(p.Add(a, v(u(b))+16)) = 36238
	f = 0
	Fn52178(m, 1690, f, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = f
		goto a
	}
c:
	return 0
d:
	l = *I(p.Add(a, v(u(c))+24))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	d = n
	goto a
}
func Fn22897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, b, f, g, k, l, c, n, o, q, r i
	var s, t j
	_, _ = g, o
	e = 0
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10272000
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(e)
	b = Fn9013(m, 16, 9685386)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = Fn22898(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	c = Fn9013(m, 16, 9685386)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	o = Fn22898(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	return l0
a:
	return 0
c:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, b)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
e:
	r = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, c)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn22904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, n, o, q, r, d, s, t, w, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, c, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		f = 1
		goto c
	}
	l = i(*B(p.Add(a, v(u(l0))+4)))
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	if n == 0 {
		goto a
	}
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	Fn45208(m, q+6608, l0+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if d == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
d:
	*I(p.Add(a, v(u(l0))+12)) = 0
a:
	e = 0
	*B(p.Add(a, v(u(l0))+5)) = b(e)
	f = e
c:
	return f
b:
	return 0
}
func Fn22914(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 10272228
	*I(p.Add(a, u(l0))) = 10272184
	d = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if c != 0 {
		goto a
	}
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	m.T0[g].(func(*base.Module, i))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	return l0
a:
	Fn45208(m, c+6608, l0+8)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
d:
	return 0
}
func Fn22978(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, c, h, j, k, l, n, o, q, e, f i
	g = m.G0
	b = g - 208
	m.G0 = b
	d = 1031695
	c = 10272868
b:
	h = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, 15078284, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	base.MemoryFill(m, b+12, i(0), i(196))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = Fn52009(m, n, 32, 0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
d:
	m.G0 = b + 208
	return f
e:
	f = 0
	goto d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if e != 0 {
		d = e
		c = c + 8
		goto b
	}
	goto e
a:
	return 0
}
func Fn23004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	_, _, _, _, _, _ = c, e, g, j, o, r
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch b + -2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	j = Fn28764(m, l2, 1531794, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l != 1 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	o = Fn28764(m, l2, l0+40, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28764(m, l2, 1409169, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	Fn23003(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 1
c:
	g = Fn28764(m, l2, 1533478, 7)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
e:
	e = Fn28764(m, l2, 1529235, 13)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
d:
	c = Fn28764(m, l2, 1529607, 8)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto b
	}
a:
	return 0
}
func Fn23249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, f, r, g, b, s, t, h, w, j, k, l, c, x, n, d i
	var o, e i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if f != 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	e = r
a:
	*I(p.Add(a, v(u(l0))+56)) = e + -1
	return
c:
	g = l0 + 44
	b = f
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if h != j {
		e = j
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = l1
	k = 14814388
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l == k {
		d = k
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = c
	x = *I(p.Add(a, v(u(l0))+52))
	n = x + -1
	*I(p.Add(a, v(u(l0))+52)) = n
	if n != 0 {
		d = c
		goto b
	}
	*I(p.Add(a, v(u(l0))+48)) = g
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o != 0 {
		b = o
		goto d
	}
	e = h
	goto a
e:
	return
}
func Fn23426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	_, _, _, _, _, _, _, _ = c, e, g, k, n, q, s, w
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch b {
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
	default:
	}
g:
	return
f:
	w = Fn28764(m, l1, 847439, 13)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
e:
	s = Fn28764(m, l1, 956896, 10)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	q = Fn28764(m, l1, 900635, 11)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	g = Fn28764(m, l1, 1498157, 11)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn28764(m, l1, l0+4, 5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28764(m, l1, 1498852, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	c = Fn28764(m, l1, 1555618, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	y = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))))
	e = Fn28765(m, l1, y)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn23432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, g, n, h, o, q, r, b, c, f, s, t, w, x, y i
	var z, A, B, C, k i
	var d j
	_ = A
	l = m.G0
	e = l - 16
	m.G0 = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, v(u(g))+4))
	if u(n-h) < 144 {
		goto b
	}
	*I(p.Add(a, v(u(g))+4)) = h + 144
	b = h
c:
	if b != 0 {
		goto d
	}
	k = 0
e:
	m.G0 = e + 16
	return k
b:
	o = Fn52150(m, g, 144)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto c
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, v(u(b))+12)) = l0
	d = 0
	*J(p.Add(a, v(u(b))+4)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 8))) = d
	*I(p.Add(a, v(u(b))+76)) = c
	*J(p.Add(a, v(u(b))+68)) = d
	*I(p.Add(a, v(u(b))+60)) = c
	*J(p.Add(a, v(u(b))+52)) = d
	*I(p.Add(a, v(u(b))+44)) = c
	*J(p.Add(a, v(u(b))+36)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = l2
	*I(p.Add(a, v(u(b))+136)) = c
	*I(p.Add(a, v(u(b))+108)) = c
	*I(p.Add(a, v(u(b))+92)) = c
	f = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+80)) = f
	*I(p.Add(a, v(u(b))+64)) = f
	*I(p.Add(a, v(u(b))+48)) = f
	*I(p.Add(a, v(u(b))+32)) = f
	*I(p.Add(a, v(u(b))+124)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*J(p.Add(a, v(u(b))+128)) = d
	*J(p.Add(a, v(u(b))+100)) = d
	*I(p.Add(a, u(b))) = s + 1
	*I(p.Add(a, v(u(b))+120)) = c
	*I(p.Add(a, v(u(b))+112)) = 14814388
	*I(p.Add(a, v(u(b))+116)) = b + 112
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(b))+28)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	x = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(b))+20)) = w + x
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+16)) = y + z
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b
	A = Fn23433(m, l0+124, e+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(e))+12))
	k = C
	goto e
}
func Fn23461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, d, k, b, e, f, l, n, o, q, r, s, t, w, g i
	var h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	d = Fn13858(m, l1+4, c<<2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	*I(p.Add(a, v(u(l0))+20)) = d
	if d == 0 {
		h = 1
		goto c
	}
	if c == 0 {
		goto b
	}
	b = 0
	e = c
d:
	f = Fn9798(m, 212)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4))) = 0
	return 1
a:
	return 0
c:
	return h
b:
	h = 0
	goto c
e:
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	s = Fn13131(m, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+b)), 0, 4))) = s
	g = e + -1
	if g != 0 {
		b = b + 4
		e = g
		goto d
	}
	goto b
	goto b
}
func Fn23595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, w, R, x, h, y, z, k, A, B, C, E, F, G, l i
	var n, o, H, q, J, S, c, K, L, N, r, O, e, b i
	var f, g, T, U, V, W d
	var P, Q j
	s = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = t + 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(R) < u(w) {
		b = s
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(l2))) = w
	if x == 0 {
		b = s
		goto a
	}
	h = 1
	y = x
d:
	z = *I(p.Add(a, u(l2)))
	k = z + 5
	A = *I(p.Add(a, v(u(l2))+4))
	if u(A) < u(k) {
		b = h
		goto a
	}
	*I(p.Add(a, u(l2))) = k
	B = z + 9
	if u(A) < u(B) {
		b = h
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(l2))) = B
	if C == 0 {
		b = h
		goto a
	}
	E = y + -1
	F = C + 1
e:
	G = F + -1
	if G != 0 {
		goto f
	}
	if E != 0 {
		y = E
		goto d
	}
	return 0
a:
	return b
c:
	b = h
	goto a
f:
	l = 1
	n = *I(p.Add(a, u(l2)))
	o = n + 4
	H = *I(p.Add(a, v(u(l2))+4))
	if u(H) < u(o) {
		e = l
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(l2))) = o
	if q == 0 {
		e = l
		goto b
	}
	J = 16
	S = base.I32_div_u_s(H-o, J)
	if u(S) < u(q) {
		e = l
		goto b
	}
	c = n + 20
	K = q
g:
	L = c + -16
	*I(p.Add(a, u(l2))) = L
	f = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	N = c + -8
	*I(p.Add(a, u(l2))) = N
	g = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*I(p.Add(a, u(l2))) = c
	P = 9223372036854775807
	Q = 9218868437227405311
	r = base.B2i32(Q < base.I64_reinterpret_f64(f)&P) | base.B2i32(Q < base.I64_reinterpret_f64(g)&P)
	if r != 0 {
		e = r
		goto b
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(f, T) == 0 {
		goto h
	}
	*D(p.Add(a, u(l1))) = f
h:
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_gt(f, U) == 0 {
		goto i
	}
	*D(p.Add(a, v(u(l1))+16)) = f
i:
	V = *D(p.Add(a, v(u(l1))+8))
	if base.F64_lt(g, V) == 0 {
		goto j
	}
	*D(p.Add(a, v(u(l1))+8)) = g
j:
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_gt(g, W) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l1))+24)) = g
k:
	O = K + -1
	if O != 0 {
		c = c + J
		K = O
		goto g
	}
	e = r
b:
	if e == 0 {
		F = G
		goto e
	}
	goto c
	goto c
}
func Fn23806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 214748365 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = (l1*20 + 7) & -8
	if u(h-c) < u(d) {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = c + d
	e = c
d:
	if e != 0 {
		return e
	}
	g = Fn9036(m, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706628
	Fn9040(m, g, 9706744, 3542)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = Fn9036(m, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = Fn52150(m, b, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = j
		goto d
	}
a:
	return 0
}
func Fn23968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, d, e, n, o, q, r, s, t, f, w, c, g, h, x i
	var y, j i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 624, 1))))
	if k == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l3))+100))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 216, 4)))
	if d == 0 {
		goto d
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(e)
	n = Fn28271(m, d, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		j = e
		goto e
	}
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1443, 1))))
	if q&4 == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r == 32 {
		goto c
	}
	s = i(*B(p.Add(a, v(u(l3))+568)))
	if s != 1 {
		goto a
	}
c:
	t = *I(p.Add(a, v(u(l3))+100))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 332, 4)))
	if w != 0 {
		goto a
	}
	c = i(*B(p.Add(a, v(u(l3))+624)))
	g = 1
	h = 2
	x = *I(p.Add(a, v(u(l3))+192))
	Fn23964(m, l1, l2, f, c&g, i(u(c&h)>>(uint(g)%32)), i(u(c&4)>>(uint(h)%32)), x, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	j = 0
e:
	return j
b:
	return 0
}
func Fn24086(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn24225(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn24171(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, o, c, f, d, q, r, s, t, g, w i
	var e i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = 0
	j = Fn24251(m, l0, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8964, 8968)))
	n = *I(p.Add(a, base.MemoryEA32(m, u(l), 72, 76)))
	if n != 3 {
		goto e
	}
d:
	Fn24172(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = b + 16
	return e
e:
	c = *I(p.Add(a, v(u(b))+12))
	if c == 0 {
		goto c
	}
	f = 1
	d = *I(p.Add(a, v(u(l0))+1024))
	q = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 1177, 1178))))
	if q != f {
		goto c
	}
	r = *I(p.Add(a, v(u(d))+228))
	s = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA32(m, u(s), 8, 12)))
	g = m.T0[t].(func(*base.Module, i, i) i)(m, c, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+932)) = g
	if g == 0 {
		e = f
		goto b
	}
c:
	e = 0
	goto b
a:
	return 0
}
func Fn24174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y i
	_, _, _ = g, w, y
	c = l0 + 3156
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&15 != 0 {
		goto a
	}
	d = 0
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if f == d {
		goto b
	}
a:
	g = Fn9547(m, c, 0)
	a = m.M
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1156, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+1156)) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1160, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+1160)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+1168)) = o
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1172, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	*B(p.Add(a, v(u(l0))+1172)) = b(r)
	*I(p.Add(a, u(l1))) = h
	*I(p.Add(a, v(u(l1))+4)) = k
	*I(p.Add(a, v(u(l1))+12)) = n
	*B(p.Add(a, v(u(l1))+16)) = b(q)
	s = *I(p.Add(a, v(u(l0))+1164))
	t = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+1164)) = t
	*I(p.Add(a, v(u(l1))+8)) = s
	w = Fn11009(m, l0+1156)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = Fn9550(m, c)
		a = m.M
		return
	}
	return
}
func Fn24329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, l, d j
	var s, n, f, t, w, g, x, o, e, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = f
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		o = g
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = l
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	e = 1
	*I(p.Add(a, v(u(l0))+136)) = e
	*B(p.Add(a, v(u(l0))+132)) = b(e)
	*I(p.Add(a, v(u(l0))+128)) = 2
	k = 0
	*I(p.Add(a, v(u(l0))+112)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = d
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+180)) = k
	*I(p.Add(a, v(u(l0))+176)) = 15060140
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = e
	*B(p.Add(a, v(u(l0))+188)) = b(e)
	*I(p.Add(a, u(l0))) = 9812820
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = d
	return l0
}
func Fn24376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, c, g, h, k, d, l, e, n i
	var o, q, r j
	f = l6
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223024
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	*I(p.Add(a, u(l0))) = 10223996
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 1, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
	*J(p.Add(a, v(u(l0))+24)) = 281474976710656
	*I(p.Add(a, v(u(l0))+20)) = 10736484
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l3
	k = i(*B(p.Add(a, u(l4))))
	if k != 0 {
		d = c
	} else {
		d = h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = d
	l = i(*B(p.Add(a, u(l5))))
	e = l ^ 1
	n = g & e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))) = b(n)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 53, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 54, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+36)) = r
	return l0
}
func Fn24784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, h, k, b, r, s, t, w, l, d, n, e, f, x i
	var g, y i
	var z, A j
	o = m.G0
	c = l0 + 48
	Fn8039(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	k = l0 + 40
	if h == k {
		goto b
	}
	b = h
c:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[r].(func(*base.Module, i, j))(m, l1, z)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto e
	}
	d = l
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n != 0 {
		d = n
		goto f
	}
	g = d
g:
	if g != k {
		b = g
		goto c
	}
b:
	Fn8040(m, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
d:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Fn8040(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	e = b
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != x {
		e = f
		goto h
	}
	g = f
	goto g
}
func Fn24891(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, c, d, e, f, g, n, o, q, r, s, t i
	var k, w j
	_, _ = q, s
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	if v(l1) < 2147483648 {
		goto b
	}
	c = 470
c:
	if -1 < l1 {
		goto d
	}
	d = 278
e:
	if v(l1) < 4294967296 {
		goto f
	}
	e = d
g:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	if l3 != 0 {
		goto h
	}
	f = 2
i:
	if l3 != 0 {
		goto j
	}
	g = 0
k:
	Fn24887(m, l0, f, a+8, l2, g)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto l
	}
	s = Fn17561(m, a+8)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 502
	goto c
d:
	d = 406
	goto e
f:
	e = c
	goto g
l:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return
h:
	f = 3
	goto i
j:
	g = 10001
	goto k
}
func Fn24894(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.M
	var l, a, c, d, e, f, g, n, o, q, r, s, t i
	var k, w j
	_, _ = q, s
	l = m.G0
	a = l - 32
	m.G0 = a
	k = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = k
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = k
	*J(p.Add(b, v(u(a))+8)) = l1
	if v(l1) < 2147483648 {
		goto b
	}
	c = 470
c:
	if -1 < l1 {
		goto d
	}
	d = 278
e:
	if v(l1) < 4294967296 {
		goto f
	}
	e = d
g:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(e)
	if l3 != 0 {
		goto h
	}
	f = 4
i:
	if l3 != 0 {
		goto j
	}
	g = 0
k:
	Fn24887(m, l0, f, a+8, l2, g)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto l
	}
	s = Fn17561(m, a+8)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 32
	return
b:
	c = 502
	goto c
d:
	d = 406
	goto e
f:
	e = c
	goto g
l:
	o = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn17561(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return
h:
	f = 5
	goto i
j:
	g = 10002
	goto k
}
func Fn24909(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y, z i
	var A j
	_, _, _ = r, w, y
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn9012(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	g = c
c:
	d = Fn17651(m, b+8, l1, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 0 {
		k = h
		goto d
	}
	e = Fn9012(m, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	k = e
d:
	r = Fn17727(m, l0+104, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = Fn17561(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn17561(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn24917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y, z i
	var A j
	_, _, _ = r, w, y
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn9012(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	g = c
c:
	d = Fn17651(m, b+8, l1, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 0 {
		k = h
		goto d
	}
	e = Fn9012(m, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	k = e
d:
	r = Fn17727(m, l0+128, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = Fn17561(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn17561(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn24927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y, z i
	var A j
	_, _, _ = r, w, y
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn9012(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	g = c
c:
	d = Fn17691(m, b+8, l1, g, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 0 {
		k = h
		goto d
	}
	e = Fn9012(m, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	k = e
d:
	r = Fn17727(m, l0+104, d, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = Fn17561(m, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn17561(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn25017(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, l, n, o, w, f, q, d, x, y, z, r, A, C i
	var g i
	var s, t j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 660, 4)))
	if k == 0 {
	} else {
		c = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
			l = *I(p.Add(a, u(c)))
			if l == 0 {
			} else {
				n = 0
				*I(p.Add(a, u(c))) = n
				*I(p.Add(a, v(u(c))+24)) = n
				o = 18399584
				*I(p.Add(a, v(u(c))+8)) = o
				*I(p.Add(a, v(u(c))+4)) = o
				w = *I(p.Add(a, v(u(c))+16))
				*I(p.Add(a, v(u(c))+12)) = w
				f = l
				for {
					q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, f)
					a = m.M
					if q != 0 {
						f = q
						continue
					}
					break
					break
				}
			}
			*I(p.Add(a, v(u(l0))+660)) = e
			if e != 0 {
				c = e
				continue
			}
			break
			break
		}
	}
	d = 0
	*I(p.Add(a, v(u(l0))+600)) = d
	*I(p.Add(a, v(u(l0))+588)) = d
	*B(p.Add(a, v(u(l0))+76)) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 4))) = d
	s = 0
	*J(p.Add(a, v(u(l0))+608)) = s
	*I(p.Add(a, v(u(l0))+72)) = d
	*H(p.Add(a, v(u(l0))+68)) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+616)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+624)), 0, 4))) = d
	x = *I(p.Add(a, v(u(l0))+656))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1096, 4)))
	if z != 2 {
	} else {
		r = *I(p.Add(a, v(u(l0))+640))
		*I(p.Add(a, v(u(l0))+648)) = r
		A = *I(p.Add(a, v(u(l0))+632))
		C = *I(p.Add(a, v(u(l0))+636))
		*I(p.Add(a, v(u(l0))+652)) = r + A + C
	}
	g = 0
	*I(p.Add(a, v(u(l0))+64)) = g
	*I(p.Add(a, v(u(l0))+44)) = g
	*I(p.Add(a, v(u(l0))+52)) = g
	*I(p.Add(a, v(u(l0))+56)) = 14814388
	*I(p.Add(a, v(u(l0))+48)) = l0 + 52
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	Fn52153(m, l0+4)
	a = m.M
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+636)), 0, 8))) = t
	*J(p.Add(a, v(u(l0))+628)) = t
	*I(p.Add(a, v(u(l0))+644)) = 1
	return
}
func Fn25063(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn25081(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn25070(m *base.Module) {
	a := m.M
	var f, b, d, g, h, l, c, e, n, o, q, r, s i
	var t j
	_ = h
	f = m.G0
	b = f - 32
	m.G0 = b
	d = Fn9012(m, 44)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901756, 4)))
	c = *I(p.Add(a, k[11]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n
	*I(p.Add(a, v(u(b))+16)) = c
	o = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(b))+20)) = o
	*I(p.Add(a, v(u(b))+12)) = l
	q = Fn25071(m, d, 10, b+24, b+16, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17903572, 4))) = q
	m.G0 = b + 32
	return
a:
	return
b:
	s = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 44)
	a = m.M
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn25189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, g, h, c, n, o, j, q, k, r, s, t, l, w, e i
	var f, x, y, z i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 528, 4)))
	if b == 0 {
		e = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g == h {
		e = d
		goto a
	}
	c = g
d:
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	j = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<(uint(j)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q+c&255<<(uint(j)%32))), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 1))))
	if r != 1 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 520, 4)))
	Fn25192(m, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	l = c + 1
	if h != l {
		c = l
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+4))
	e = w
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	if f == 0 {
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 1))))
	if x != 1 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 520, 4)))
	Fn25192(m, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn25211(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var j, k, d, c, e, f, l, n, g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if u(j+-3) < 2 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 8))) = l2
	*J(p.Add(a, v(u(l0))+608)) = l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	*I(p.Add(a, v(u(l0))+624)) = k
	d = l0 + 76
	if l3 == 0 {
		goto b
	}
	c = 0
c:
	e = d + c
	if c == 511 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
	if f != 0 {
		c = c + 1
		goto c
	}
e:
	n = Fn9478(m, d)
	a = m.M
	h = n
f:
	*I(p.Add(a, v(u(l0))+72)) = 1
	*I(p.Add(a, v(u(l0))+588)) = h
a:
	return
b:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
	h = g
	goto f
d:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
	goto e
}
func Fn25519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, e, b, j, k, l, n, o, q, d, r, f, g, s, t i
	_, _, _ = k, r, s
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	if c == 0 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 1))))
	if h != 1 {
		goto b
	}
	e = c + 532
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b != 0 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	if j == 0 {
		goto c
	}
e:
	k = Fn28764(m, l2, 1521743, 7)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	e = l0 + 568
	goto d
c:
	return
a:
	return
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	r = base.B2i32(d == 3)
	if d == 3 {
		goto g
	}
	f = 369366
h:
	if d == 3 {
		goto i
	}
	g = 4
j:
	s = Fn28764(m, l2, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
g:
	f = 383293
	goto h
i:
	g = 5
	goto j
}
func Fn25613(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, k, l, n, o, q, r, s, t, w i
	var c j
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 127, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+116))
		f = *I(p.Add(a, v(u(l0))+124))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	b = l0 + 48
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if g == 0 {
	} else {
		c = 0
		*J(p.Add(a, u(b))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = c
	}
	Fn17598(m, b)
	a = m.M
	Fn17563(m, l0+80)
	a = m.M
	h = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < h {
	} else {
		k = *I(p.Add(a, v(u(l0))+28))
		l = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, k, l&2147483647)
		a = m.M
	}
	n = i(*B(p.Add(a, v(u(l0))+24)))
	if n != 1 {
	} else {
		o = i(*S(p.Add(a, v(u(l0))+23)))
		if -1 < o {
		} else {
			q = *I(p.Add(a, v(u(l0))+12))
			r = *I(p.Add(a, v(u(l0))+20))
			Fn9018(m, q, r&2147483647)
			a = m.M
		}
	}
	s = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	return l0
}
func Fn25717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, q, e, c, h, r, s, j, f, t, w, x, y, z, A i
	var k, C, l, n, o, D i
	if l0 == 0 {
		goto a
	}
	d = l0
	g = 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = q
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	j = c + 164
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if f == s {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, h, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	if z == 0 {
		j = f
		goto e
	}
	n = g
	o = c
h:
	D = n & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(D)
	return o
a:
	l = 0
	n = l
	o = l
	goto h
f:
	C = *I(p.Add(a, u(e)))
	e = C
	goto c
d:
	k = *I(p.Add(a, v(u(d))+4))
	if k != 0 {
		d = k
		g = 1
		goto b
	}
	goto a
g:
	return 0
}
func Fn25871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, j, c, d, k, f, l, n, o, q, r, g, s, t i
	var w i
	_ = t
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if e == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+28))
	c = e<<2 + -4
	d = j
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = Fn13483(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn13483(m, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 80, 4)))
	g = m.T0[r].(func(*base.Module, i, i, i) i)(m, f, n, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c != 0 {
		c = c + -4
		d = d + 4
		goto c
	}
d:
	if g != 0 {
		goto e
	}
b:
	t = Fn13954(m, l0+24, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
a:
	return
}
func Fn25983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, d, c, l, f, n, o, q, r, g, s, h, t, w i
	var x, e i
	_ = t
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(k) < 2 {
		goto c
	}
	d = 12
	c = 1
d:
	l = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+d)), 0, 4)))
	if l1 == f {
		e = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, l1, f, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = c
		goto a
	}
	g = c + 1
	s = *I(p.Add(a, v(u(l0))+12))
	if u(g) < u(s) {
		d = d + 12
		c = g
		goto d
	}
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	*I(p.Add(a, v(u(b))+4)) = l1
	h = 4
	t = Fn25986(m, l0+h, b+h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+12))
	e = x + -1
a:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn26065(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn26066(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn26067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	if l1 == 0 {
		return 0
	}
	if 1073741824 <= u(l1) {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = (l1<<2 + 7) & -8
	if u(h-c) < u(d) {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = c + d
	e = c
d:
	if e != 0 {
		return e
	}
	g = Fn9036(m, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706628
	Fn9040(m, g, 9706744, 3542)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = Fn9036(m, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = Fn52150(m, b, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = j
		goto d
	}
a:
	return 0
}
func Fn26075(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn26084(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn26250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, k, l, n, o, q, r, s, t, b, c, d, e, f, g i
	var w j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	w = m.T0[k].(func(*base.Module, i) j)(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = w
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8964, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if r == 3 {
		g = 160
	} else {
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
		if s != 0 {
			*J(p.Add(a, u(l4))) = j(-9223372036854775807 - 1)
			b = 0
		} else {
			t = *I(p.Add(a, u(l4)))
			b = t
		}
		c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 2))))
		d = b & c
		e = 1
		if u(d) < u(l1) {
			f = d
		} else {
			f = (i(u(c+e)>>(uint(e)%32)) + -1) & b
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
		g = 0
	}
	return g
}
func Fn26251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, b, c, d, e i
	var w, x, f, g, h j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	w = m.T0[l].(func(*base.Module, i) j)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = w
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	if s == 3 {
		e = 160
	} else {
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
		if t != 0 {
			f = j(-9223372036854775807 - 1)
			*J(p.Add(a, u(l3))) = f
			g = f
		} else {
			x = *J(p.Add(a, u(l3)))
			g = x
		}
		b = 0
		h = base.I64_rem_s(g, base.I64_extend_i32_u(l0))
		c = base.I32_wrap_i64(h)
		if h < 0 {
			d = b - c
		} else {
			d = c
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
		e = b
	}
	return e
}
func Fn26494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, s, t, w, o, x, y i
	var q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	w = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
	q = d
	r = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(k) < u(j)) {
		q = c
		r = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn26555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, d, e, c, n, o, f, q, g, h, r, s, t, w, j i
	var k i
	l = m.G0
	b = l - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == e {
		goto b
	}
	c = d
c:
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	f = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<(uint(f)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q+c&255<<(uint(f)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4))) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 520, 4)))
	if h == 0 {
		goto d
	}
	r = Fn26554(m, b, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn26555(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = i(u(w) >> 1)
	*I(p.Add(a, v(u(b))+8)) = j
	*I(p.Add(a, v(u(b))+4)) = j
d:
	k = c + 1
	if e != k {
		c = k
		goto c
	}
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn26657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, j, k, f, c, l, n, o, q, r, g, d, s, t i
	var w, x, y, z i
	_, _, _, _, _ = j, n, q, t, x
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 852, 4)))
	if e == 0 {
		goto b
	}
	j = Fn28764(m, l1, 1530048, 14)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+816))
	if f != 0 {
		goto c
	}
	c = 9359917
d:
	l = Fn9478(m, c)
	a = m.M
	n = Fn28764(m, l1, c, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn28764(m, l1, 1498091, 23)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 860, 4)))
	if g != 0 {
		goto e
	}
	d = 9359917
f:
	s = Fn9478(m, d)
	a = m.M
	t = Fn28764(m, l1, d, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn28764(m, l1, 1498852, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn26656(m, b, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return base.B2i32(e != 0)
a:
	return 0
c:
	c = f
	goto d
e:
	d = g
	goto f
}
func Fn26794(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn26808(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn27099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, e, b, h, f, j, k, l, n, o, q, r, s, d i
	c = 0
	g = m.G0
	e = g - 16
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	if b == c {
		d = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(u(f)>>3))), 0, 1))))
	if i(u(j)>>(uint(f&7)%32))&1 == 0 {
		d = c
		goto a
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 137, 2))))
	if k&4224 != 0 {
		d = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4)))
	if l != 2 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 302, 1))))
	if n != 1 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+24))
	if o != 14814388 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+248))
	if q == 0 {
		d = c
		goto a
	}
b:
	r = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = r
	Fn52178(m, 3855, 0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	d = 1
a:
	m.G0 = e + 16
	return d
c:
	return 0
}
func Fn27286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, K, n, L, o, e, f, q, r j
	var N, s, t, O, w, x, P, g, y, z, A, C, D, Q, h, R i
	var E, d, S, F, k, T, V, W, X, Y, Z, aa, ab, ac, l, ad i
	var G, H, ae, af, ag i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if c < 8385960 {
		goto f
	}
	if v(c) < 10000000000 {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = 0
	K = Fn65678(m, c, l1, s, l2)
	a = m.M
	if K != -1 {
		E = s
		goto c
	}
	*I(p.Add(a, u(l2))) = N
g:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 59
	*J(p.Add(a, v(u(l1))+12)) = 253403071302
	t = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = t
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = O | t
	d = 1
a:
	if d != 0 {
		goto d
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	F = S | base.I32_wrap_i64(j(v(e)>>63))
	*B(p.Add(a, v(u(l1))+28)) = b(F)
	if F != 0 {
		goto h
	}
	f = e
i:
	q = 1000
	r = base.I64_div_s(f, q)
	*U(p.Add(a, v(u(l1))+24)) = u(r)
	k = base.I32_wrap_i64(f - r*q)
	T = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1436, 1))))
	if W&1 == 0 {
		goto j
	}
	X = *I(p.Add(a, v(u(l1))+24))
	if X != 0 {
		goto k
	}
	Y = base.I32_div_u_s(k, i(1000))
	*I(p.Add(a, v(u(l1))+24)) = Y
k:
	Z = Fn65671(m, l1)
	a = m.M
	if Z == 0 {
		goto l
	}
	*J(p.Add(a, v(u(l1))+16)) = 253403070523
	*J(p.Add(a, v(u(l1))+8)) = 3599182594048
	*I(p.Add(a, v(u(l1))+24)) = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = aa | 2
l:
	return d
d:
	return d
c:
	d = E
	goto a
f:
	if !(-8385960 < c) {
		base.MemoryFill(m, l1, i(0), i(40))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = 59
		*J(p.Add(a, v(u(l1))+12)) = 253403071302
		w = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = w
		x = 1
		*B(p.Add(a, v(u(l1))+28)) = b(x)
		P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l2))) = P | w
		d = x
		goto a
	}
	n = 63
	L = j(v(c) >> (uint(n) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(L)
	o = c >> (uint(n) % 64)
	g = base.I32_wrap_i64(c ^ o - o)
	y = 100
	z = base.I32_div_u_s(g, y)
	A = g - z*y
	if 59 < u(A) {
		goto m
	}
	C = base.I32_rem_u_s(z, i(100))
	if u(C) < 60 {
		goto n
	}
m:
	base.MemoryFill(m, l1, i(0), i(40))
	D = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = D
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = Q | D
	d = 1
	goto a
n:
	h = 0
	*I(p.Add(a, v(u(l1))+8)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	*I(p.Add(a, v(u(l1))+20)) = A
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(l1))+16)) = C
	*I(p.Add(a, v(u(l1))+24)) = h
	R = base.I32_div_u_s(g, i(10000))
	*I(p.Add(a, v(u(l1))+12)) = R
	E = h
	goto c
h:
	f = 0 - e
	goto i
j:
	if u(k) < 500 {
		goto e
	}
	ab = *I(p.Add(a, v(u(l1))+24))
	ac = base.I32_div_u_s(k+500, i(1000))
	l = ab + ac
	*I(p.Add(a, v(u(l1))+24)) = l
	if u(l) < 1000000 {
		goto b
	}
	ad = base.I32_rem_u_s(l, i(1000000))
	*I(p.Add(a, v(u(l1))+24)) = ad
	G = *I(p.Add(a, v(u(l1))+20))
	if 58 < u(G) {
		goto o
	}
	*I(p.Add(a, v(u(l1))+20)) = G + 1
b:
	af = Fn65671(m, l1)
	a = m.M
	if af == 0 {
		goto e
	}
	*J(p.Add(a, v(u(l1))+16)) = 253403070523
	*J(p.Add(a, v(u(l1))+8)) = 3599182594048
	*I(p.Add(a, v(u(l1))+24)) = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = ag | 2
e:
	goto d
o:
	*I(p.Add(a, v(u(l1))+20)) = 0
	H = *I(p.Add(a, v(u(l1))+16))
	if !(58 < u(H)) {
		*I(p.Add(a, v(u(l1))+16)) = H + 1
		goto b
	}
	*I(p.Add(a, v(u(l1))+16)) = 0
	ae = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ae + 1
	goto b
}
func Fn27329(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var q, c, d, r, s, g, t, h, k, e, w, x, y, z, l i
	var f, A, n, o j
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 476, 4)))
	g = m.T0[s].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = h
	if g != 0 {
		goto b
	}
	k = 2
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = k
	if g != 0 {
		l = 1
		goto d
	}
	e = c + 10
	f = 40
e:
	A = j(v(l1) >> (uint(f) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(A)
	n = -8
	o = f + n
	if o != n {
		e = e + 1
		f = o
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	y = Fn14705(m, w, x, c+10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = base.B2i32(y != 0)
d:
	m.G0 = c + 16
	return l
a:
	return 0
b:
	k = h
	goto c
}
func Fn27364(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn27380(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn27732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var t u
	a := m.M
	var g, h, w, x, y, z, A, C, j, c, D, l, d, n, e, E i
	var F, o, G, q, H, J, K, L, r, N, s, O, P, Q, f i
	_, _, _, _, _ = y, z, F, J, P
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818892, 1))))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17823524, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 936, 1))))
	if h == x {
		f = g
		goto a
	}
	y = Fn9550(m, 17820852)
	a = m.M
	if h != 0 {
		goto d
	}
	z = Fn9563(m, 17823484, 0)
	a = m.M
	A = *I(p.Add(a, k[12]))
	Fn16028(m, A+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	j = 17823484
e:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17823484, 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 17823484, 4, 4)))
	l = 0
	d = c & 2147483647
	if d == 1 {
		goto f
	}
	n = c + -1
g:
	if d == 2147483647 {
		goto h
	}
	e = n
i:
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(c), base.Ui32(e)))
	if c != E {
		goto e
	}
	if e != 0 {
		goto c
	}
	if D != 0 {
		goto j
	}
	if -1 < c {
		goto c
	}
j:
	F = Fn9368(m, j, d)
	a = m.M
c:
	o = 17820852
	G = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if G&15 != 0 {
		goto k
	}
	q = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if H == q {
		goto l
	}
k:
	J = Fn9547(m, o, 0)
	a = m.M
l:
	return 0
a:
	return f
d:
	K = Fn16045(m, 17823484, l1, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	r = 17820852
	N = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if N&15 != 0 {
		goto m
	}
	s = 0
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if O == s {
		goto n
	}
m:
	P = Fn9547(m, r, 0)
	a = m.M
n:
	if K == 0 {
		f = g
		goto a
	}
	Q = 0
	*B(p.Add(a, k[13])) = b(Q)
	f = 1
	goto a
b:
	return 0
f:
	n = l
	goto g
h:
	e = l
	goto i
}
func Fn28109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, x, y, b, c, f, z, A, C, D, g, h, E, j, l, n i
	var o, d, q, r, s, t, w i
	if u(l1+-193) < 4294967104 {
		w = 1
		goto a
	}
	e = l0 + l1
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b = l0
	c = y
	f = x
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+A)), 1, 1))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if g == 0 {
		n = b
		o = c
		goto c
	}
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, c, b, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	j = b + h
	l = *I(p.Add(a, k[11]))
	if h != 0 {
		d = j
		q = l
		goto e
	}
	n = j
	o = l
c:
	d = n + 1
	q = o
e:
	r = f + 1
	if d != e {
		b = d
		c = q
		f = r
		goto b
	}
	if 64 < u(r) {
		goto f
	}
	s = 0
g:
	if C&8 != 0 {
		goto h
	}
	t = s
i:
	w = t
a:
	return w
d:
	return 0
f:
	s = 2
	goto g
h:
	t = 1
	goto i
}
func Fn28770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, j, e, k, b, f, l, n, c, o, q, g i
	h = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(j) < u(d+l2) {
		g = h
		goto a
	}
	if d != 0 {
		goto d
	}
	return l2
a:
	return g
d:
	e = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, u(l1)))
	b = e + l2
b:
	if b == e+j-d+1 {
		g = h
		goto a
	}
	f = b + 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if l != n {
		b = f
		goto b
	}
	c = 1
e:
	if d == c {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+c)), 0, 1))))
	if o != q {
		b = f
		goto b
	}
	c = c + 1
	goto e
c:
	g = f + (e ^ -1)
	goto a
	goto c
}
func Fn28799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	k := m.M
	var l, n, o, d, q, x, r, s, a, c i
	var e, f, g, t, h, w j
	l = 0
	if l1 != 0 {
		goto b
	}
	a = 1
	c = l
a:
	return (a | c) & 1
b:
	n = 5
	if u(l1) < u(n) {
		goto c
	}
	o = n
d:
	e = 0
	d = l0
	f = e
	g = e
	t = e
e:
	q = i(*S(p.Add(k, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = base.I64_extend_i32_u(q&127)<<(uint(f)%64) | t
	if q < 0 {
		goto f
	}
	if v(h) <= 4294967295 {
		goto g
	}
	a = 0
	c = 1
	goto a
c:
	o = l1
	goto d
h:
	a = s
	c = l
	goto a
f:
	s = 1
	w = g + 1
	if base.I64_extend_i32_u(o) != w {
		d = d + s
		f = f + 7
		g = w
		t = h
		goto e
	}
	goto h
g:
	x = base.I32_wrap_i64(g) + 1
	*B(p.Add(k, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(x)
	*U(p.Add(k, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(h)
	r = 0
	a = r
	c = r
	goto a
}
func Fn28951(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, l, d, e, n, f, c, o, g i
	var q, r j
	h = m.G0
	b = Fn52206(m, 64, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		m.ExcPending = 0
		m.G0 = h
		Fn8954(m)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10836984
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
			q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
			d = 16
			r = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = r
			e = 24
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = n
			f = 28
			c = f
			for {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = o
				g = c + 4
				if g != 64 {
					c = g
					continue
				}
				break
				break
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = b + f
		}
		return b
	}
}
func Fn29119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn29516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10841532, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10841532, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn30082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, V, k, g, e, W, b, q, X, Y, r, s, t, f, w, x i
	var Z, c, y, aa, ab, z, A, C, ac, ad, l i
	var E, F j
	var G, ae, af, H, n, K, ag, L, N, O, ah, ai, aj, ak, al, am d
	var P, an, ao, Q, o, R, ap, S, T, U, aq, ar, as, at, au, av d
	var aw, ax, ay d
	h = 0
	V = m.G0
	k = 16
	g = V - k
	m.G0 = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	W = m.G0
	b = W - 32
	m.G0 = b
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	*J(p.Add(a, v(u(b))+16)) = E
	q = Fn30090(m, e, l0, l3+8, b+24, b+k, l6)
	a = m.M
	if q == h {
	} else {
		X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 117, 1))))
		if X != 0 {
			L = d(0)
		} else {
			G = d(-1)
			ae = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			af = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8)))
			H = base.F64_div(ae, af)
			if base.F64_lt(H, G) != 0 {
				n = G
			} else {
				n = H
			}
			if base.F64_gt(n, d(1)) != 0 {
				K = d(1)
			} else {
				K = n
			}
			ag = Fn11979(m, K)
			a = m.M
			L = ag
		}
		N = *D(p.Add(a, u(e)))
		Y = *I(p.Add(a, v(u(e))+112))
		O = base.F64_mul(L, base.F64_convert_i32_s(Y))
		ah = *D(p.Add(a, v(u(b))+24))
		*D(p.Add(a, v(u(b))+8)) = base.F64_add(base.F64_add(N, O), ah)
		ai = *D(p.Add(a, v(u(b))+16))
		*D(p.Add(a, u(b))) = base.F64_add(base.F64_sub(N, O), ai)
		aj = Fn29860(m, b+8, l4)
		a = m.M
		ak = Fn29860(m, b, l4)
		a = m.M
		r = base.F64_le(base.F64_abs(aj), base.F64_abs(ak))
		if r != 0 {
			s = b + 24
		} else {
			s = b + 16
		}
		al = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5+k)), 0, 8))) = al
		if r != 0 {
			t = b + 8
		} else {
			t = b
		}
		am = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = am
	}
	m.G0 = b + 32
	if q == 0 {
		l = h
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		w = 32
		x = 24
		Z = m.G0
		c = Z - w
		m.G0 = c
		F = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = F
		*J(p.Add(a, v(u(c))+16)) = F
		y = Fn30090(m, f, l0, l3+w, c+x, c+16, l6)
		a = m.M
		if y == 0 {
		} else {
			aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 117, 1))))
			if aa != 0 {
				S = d(0)
			} else {
				P = d(-1)
				an = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8)))
				Q = base.F64_div(an, ao)
				if base.F64_lt(Q, P) != 0 {
					o = P
				} else {
					o = Q
				}
				if base.F64_gt(o, d(1)) != 0 {
					R = d(1)
				} else {
					R = o
				}
				ap = Fn11979(m, R)
				a = m.M
				S = ap
			}
			T = *D(p.Add(a, u(f)))
			ab = *I(p.Add(a, v(u(f))+112))
			U = base.F64_mul(S, base.F64_convert_i32_s(ab))
			aq = *D(p.Add(a, v(u(c))+24))
			*D(p.Add(a, v(u(c))+8)) = base.F64_add(base.F64_add(T, U), aq)
			ar = *D(p.Add(a, v(u(c))+16))
			*D(p.Add(a, u(c))) = base.F64_add(base.F64_sub(T, U), ar)
			as = Fn29860(m, c+8, l4)
			a = m.M
			at = Fn29860(m, c, l4)
			a = m.M
			z = base.F64_le(base.F64_abs(as), base.F64_abs(at))
			if z != 0 {
				A = c + 24
			} else {
				A = c + 16
			}
			au = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(l5+x)), 0, 8))) = au
			if z != 0 {
				C = c + 8
			} else {
				C = c
			}
			av = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8))) = av
		}
		m.G0 = c + 32
		if y == 0 {
			l = h
		} else {
			aw = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			ax = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
			ay = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_sub(base.F64_add(aw, ax), ay)
			ac = *I(p.Add(a, u(l3)))
			ad = *I(p.Add(a, v(u(l3))+4))
			Fn30089(m, l1, g+8, ac, ad, l5+32, l5+40)
			a = m.M
			l = 1
		}
	}
	m.G0 = g + 16
	return l
}
func Fn30689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, f, e, c, o, q, r, s, g, t, h, d, w, x, y i
	var z, A, C, D, E, F, k, G, H, K i
	var L, N j
	l = l1
	n = m.G0
	f = 16
	e = n - f
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, u(l0))) = 10840776
	*B(p.Add(a, v(u(l0))+4)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = 0
	c = l0 + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r + -1
	if 6 < u(g) {
		h = 842672
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10844992, 4)))
	h = t
b:
	d = Fn9646(m, e+4, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
c:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = N
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = F
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))) = b(k)
	*B(p.Add(a, u(d))) = b(k)
	G = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < G {
		goto d
	}
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, H, K&2147483647)
	a = m.M
d:
	m.G0 = e + 16
	return l0
a:
	x = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return 0
}
func Fn30731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn30807(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var f, g, k, n, l, c i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	f = -1
	*I(p.Add(a, v(u(l0))+16)) = f
	e = -1
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = d
	*J(p.Add(a, v(u(l0))+56)) = d
	g = 10841320
	*I(p.Add(a, v(u(l0))+24)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = 0
	*J(p.Add(a, v(u(l0))+72)) = e
	*I(p.Add(a, v(u(l0))+48)) = g
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 2))) = h(k)
	*I(p.Add(a, v(u(l0))+92)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 1))) = b(k)
	n = m.G0
	l = 32
	c = n - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + l
	*J(p.Add(a, u(l0))) = 0
	return l0
}
func Fn30884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, d, e, w, x, f, g, h, y, z, k i
	var b, l, n, A i
	var B, C j
	o = m.G0
	c = o - 16
	m.G0 = c
	q = Fn30965(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q-(r+s) != 0 {
		goto a
	}
	Fn30964(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	d = c + 8
	e = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = *I(p.Add(a, v(u(l0))+20))
	f = w + x
	g = base.I32_div_u_s(f, i(24))
	h = e + g<<2
	y = *I(p.Add(a, v(u(l0))+8))
	if y != e {
		goto c
	}
	k = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	*I(p.Add(a, u(d))) = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	l = 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(b))) = 10841320
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = B
	n = 24
	base.MemoryCopy(m, b+n, l1+n, i(144))
	A = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = A + 1
	m.G0 = c + 16
	return
b:
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = z + (f-g*24)*168
	goto d
}
func Fn30885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = s
	e = l0 + 40
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn31033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn31137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, d, e, f, s, t, w, g, h, x, y, k, l, z, A i
	var n, b, o, q, B i
	var C, D j
	r = m.G0
	c = r - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if d == e {
		goto a
	}
	f = (d-e)<<2 + -1
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, v(u(l0))+16))
	if f-(s+t) != 0 {
		goto c
	}
	Fn31173(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	g = c + 8
	h = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+20))
	k = x + y
	l = h + i(u(k)>>2)&1073741820
	z = *I(p.Add(a, v(u(l0))+8))
	if z != h {
		goto e
	}
	n = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	o = 16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(b))) = 10841320
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = C
	q = 24
	base.MemoryCopy(m, b+q, l1+q, i(224))
	B = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = B + 1
	m.G0 = c + 16
	return
a:
	f = 0
	goto b
d:
	return
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = A + k&15*248
	goto f
}
func Fn31357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, h, b, o, e, q, r, s, t, A, c, B, w, f, x, g i
	var y i
	var C, E, F, G, H, I, K, L, N, O, P, j, k, Q, l, n d
	var R d
	z = m.G0
	h = 48
	b = z - h
	m.G0 = b
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = G
	o = 8
	e = b + o
	q = 40
	r = 32
	s = 24
	t = 16
	A = m.G0
	c = A - h
	m.G0 = c
	H = *D(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.F64_abs(H)
	I = *D(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8)))
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(I)
	K = *D(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8)))
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(K)
	L = *D(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(L)
	*J(p.Add(a, v(u(c))+8)) = 4607182418800017408
	B = Fn29586(m, c+q, c+r, c+s, c+t, c+o)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = N
	m.G0 = c + h
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	P = *D(p.Add(a, u(e)))
	*D(p.Add(a, u(e))) = base.F64_mul(O, P)
	j = *D(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	if base.F64_eq(j, k) != 0 {
		f = 1
	} else {
		w = 0
		if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
			f = w
		} else {
			if 9218868437227405312 <= base.I64_reinterpret_f64(k)&9223372036854775807 {
				f = w
			} else {
				Q = *D(p.Add(a, u(e)))
				f = base.F64_le(base.F64_abs(base.F64_sub(j, k)), base.F64_mul(Q, d(2.220446049250313e-16)))
			}
		}
	}
	if f == 0 {
		y = 0
	} else {
		l = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
		n = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
		if base.F64_eq(l, n) != 0 {
			g = 1
		} else {
			x = 0
			if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
				g = x
			} else {
				if 9218868437227405312 <= base.I64_reinterpret_f64(n)&9223372036854775807 {
					g = x
				} else {
					R = *D(p.Add(a, u(e)))
					g = base.F64_le(base.F64_abs(base.F64_sub(l, n)), base.F64_mul(R, d(2.220446049250313e-16)))
				}
			}
		}
		y = g
	}
	m.G0 = b + 48
	return y
}
func Fn31450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, k, t, e, f, w, x, c, y, b, l, z, A, B, n i
	var C, o, D, E, q, F, g, h, G, r, j i
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	k = d + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = l2 + 4
	f = Fn31453(m, l2, k, t, e)
	a = m.M
	if f == e {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if x <= w {
		c = f
		goto c
	}
b:
	c = e
c:
	if c != l2+4 {
		goto d
	}
	j = 0
a:
	m.G0 = d + 16
	return j
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = y
e:
	l = base.B2i32(b == c+24)
	if b == c+24 {
		j = l
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = A + B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(n)>>2)&1073741820)), 0, 4)))
	o = C + n&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 148, 4)))
	if D != E {
		j = l
		goto a
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto f
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
g:
	b = r
	goto e
f:
	g = b
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != G {
		g = h
		goto h
	}
	r = h
	goto g
}
func Fn31547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, t, w, b, c, k, G, x, H, y, z, d, J, K, g, L i
	var l, A, N, O, n, e, h, B, P, Q, C, o, D, R, S, q i
	var f, j, E, T, U, V, W, r, s, X i
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F+l2*80)), 24, 4)))
	w = l2
	b = t
	c = t
	k = 1
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	H = base.I32_div_s(G-x, i(80))
	y = w
h:
	z = y + 1
	if u(z) < u(H) {
		goto i
	}
	d = 0
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(x+d*80)), 56, 4)))
	if J != l1 {
		y = d
		goto h
	}
	K = *I(p.Add(a, u(l0)))
	g = K + d*80
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if L == c {
		goto c
	}
	if k&1 != 0 {
		goto c
	}
	l = c + -1
	A = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	O = base.I32_div_s(N-A, i(80))
	n = O
	e = A + 48
k:
	if n == 0 {
		goto l
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 4)))
	if l < b {
		goto m
	}
	if h < b {
		goto a
	}
	if h <= l {
		goto d
	}
a:
	n = n + -1
	e = e + 80
	goto k
n:
	return
i:
	d = z
	goto j
c:
	if d == l2 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	switch V {
	case 0:
		goto o
	case 1:
		goto p
	default:
		r = b
		s = k
	}
f:
	X = *I(p.Add(a, v(u(g))+24))
	w = d
	b = r
	c = X
	k = s
	goto g
l:
	C = 1
	o = b + C
	D = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, v(u(l0))+4))
	S = base.I32_div_s(R-D, i(80))
	q = S
	f = D + 48
q:
	if q == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
	if c < o {
		goto r
	}
	if j < o {
		goto b
	}
	if j <= c {
		goto e
	}
b:
	q = q + -1
	f = f + 80
	goto q
d:
	switch i(0) {
	case 0:
		goto s
	case 1:
		goto t
	default:
		goto a
	}
m:
	if b <= h {
		goto d
	}
	if l < h {
		goto a
	}
	goto d
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Q + 1
	goto a
s:
	B = e + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, u(B))) = P + 1
	goto a
e:
	switch C {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto b
	}
r:
	if o <= j {
		goto e
	}
	if c < j {
		goto b
	}
	goto e
v:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = U + 1
	goto b
u:
	E = f + -4
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = T + 1
	goto b
p:
	r = b
	s = 0
	goto f
o:
	W = *I(p.Add(a, v(u(g))+24))
	r = W
	s = 1
	goto f
}
func Fn31736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 40
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)*g)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)*g)), 0, 4))) = c
	return
}
func Fn31742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, d, e, w, x, f, g, h, y, z, k i
	var b, l, n, A i
	var B, C j
	o = m.G0
	c = o - 16
	m.G0 = c
	q = Fn31753(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q-(r+s) != 0 {
		goto a
	}
	Fn31752(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	d = c + 8
	e = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = *I(p.Add(a, v(u(l0))+20))
	f = w + x
	g = base.I32_div_u_s(f, i(26))
	h = e + g<<2
	y = *I(p.Add(a, v(u(l0))+8))
	if y != e {
		goto c
	}
	k = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	*I(p.Add(a, u(d))) = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	l = 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(b))) = 10841320
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = B
	n = 24
	base.MemoryCopy(m, b+n, l1+n, i(128))
	A = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = A + 1
	m.G0 = c + 16
	return
b:
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = z + (f-g*26)*152
	goto d
}
func Fn32285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(40))
	q = Fn32286(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(40))
	b = Fn32274(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(40))
	*I(p.Add(a, v(u(b))+8)) = f + 40
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-40))
	h = y + A*40
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	B = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, v(u(b))+4)) = j
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = D
	*I(p.Add(a, v(u(b))+8)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+12)) = E
	G = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = G
	H = *I(p.Add(a, v(u(l0))+4))
	Fn32283(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, J-e)
	a = m.M
c:
	m.G0 = c + 32
	return H
a:
	return 0
}
func Fn32362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn32390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn32770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn32844(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var f, g, k, n, l, c i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	f = -1
	*I(p.Add(a, v(u(l0))+16)) = f
	e = -1
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = d
	*J(p.Add(a, v(u(l0))+56)) = d
	g = 10841392
	*I(p.Add(a, v(u(l0))+24)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = 0
	*J(p.Add(a, v(u(l0))+72)) = e
	*I(p.Add(a, v(u(l0))+48)) = g
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 2))) = h(k)
	*I(p.Add(a, v(u(l0))+92)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 1))) = b(k)
	n = m.G0
	l = 32
	c = n - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + l
	*J(p.Add(a, u(l0))) = 0
	return l0
}
func Fn32933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, d, e, w, x, f, g, h, y, z, k i
	var b, l, n, A i
	var B, C j
	o = m.G0
	c = o - 16
	m.G0 = c
	q = Fn32999(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q-(r+s) != 0 {
		goto a
	}
	Fn32998(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	d = c + 8
	e = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = *I(p.Add(a, v(u(l0))+20))
	f = w + x
	g = base.I32_div_u_s(f, i(24))
	h = e + g<<2
	y = *I(p.Add(a, v(u(l0))+8))
	if y != e {
		goto c
	}
	k = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	*I(p.Add(a, u(d))) = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	l = 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(b))) = 10841392
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = B
	n = 24
	base.MemoryCopy(m, b+n, l1+n, i(144))
	A = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = A + 1
	m.G0 = c + 16
	return
b:
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = z + (f-g*24)*168
	goto d
}
func Fn32934(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = s
	e = l0 + 40
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn33066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn33158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, d, e, f, s, t, w, g, h, x, y, k, l, z, A i
	var n, b, o, q, B i
	var C, D j
	r = m.G0
	c = r - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if d == e {
		goto a
	}
	f = (d-e)<<2 + -1
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, v(u(l0))+16))
	if f-(s+t) != 0 {
		goto c
	}
	Fn33202(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	g = c + 8
	h = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+20))
	k = x + y
	l = h + i(u(k)>>2)&1073741820
	z = *I(p.Add(a, v(u(l0))+8))
	if z != h {
		goto e
	}
	n = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	o = 16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(b))) = 10841392
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = C
	q = 24
	base.MemoryCopy(m, b+q, l1+q, i(224))
	B = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = B + 1
	m.G0 = c + 16
	return
a:
	f = 0
	goto b
d:
	return
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = A + k&15*248
	goto f
}
func Fn33346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, h, b, o, e, q, r, s, t, A, c, B, w, f, x, g i
	var y i
	var C, E, F, G, H, I, K, L, N, O, P, j, k, Q, l, n d
	var R d
	z = m.G0
	h = 48
	b = z - h
	m.G0 = b
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = G
	o = 8
	e = b + o
	q = 40
	r = 32
	s = 24
	t = 16
	A = m.G0
	c = A - h
	m.G0 = c
	H = *D(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.F64_abs(H)
	I = *D(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8)))
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(I)
	K = *D(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8)))
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(K)
	L = *D(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(L)
	*J(p.Add(a, v(u(c))+8)) = 4607182418800017408
	B = Fn29586(m, c+q, c+r, c+s, c+t, c+o)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = N
	m.G0 = c + h
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	P = *D(p.Add(a, u(e)))
	*D(p.Add(a, u(e))) = base.F64_mul(O, P)
	j = *D(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	if base.F64_eq(j, k) != 0 {
		f = 1
	} else {
		w = 0
		if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
			f = w
		} else {
			if 9218868437227405312 <= base.I64_reinterpret_f64(k)&9223372036854775807 {
				f = w
			} else {
				Q = *D(p.Add(a, u(e)))
				f = base.F64_le(base.F64_abs(base.F64_sub(j, k)), base.F64_mul(Q, d(2.220446049250313e-16)))
			}
		}
	}
	if f == 0 {
		y = 0
	} else {
		l = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
		n = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
		if base.F64_eq(l, n) != 0 {
			g = 1
		} else {
			x = 0
			if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
				g = x
			} else {
				if 9218868437227405312 <= base.I64_reinterpret_f64(n)&9223372036854775807 {
					g = x
				} else {
					R = *D(p.Add(a, u(e)))
					g = base.F64_le(base.F64_abs(base.F64_sub(l, n)), base.F64_mul(R, d(2.220446049250313e-16)))
				}
			}
		}
		y = g
	}
	m.G0 = b + 48
	return y
}
func Fn33394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, k, t, e, f, w, x, c, y, b, l, z, A, B, n i
	var C, o, D, E, q, F, g, h, G, r, j i
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	k = d + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = l2 + 4
	f = Fn31453(m, l2, k, t, e)
	a = m.M
	if f == e {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if x <= w {
		c = f
		goto c
	}
b:
	c = e
c:
	if c != l2+4 {
		goto d
	}
	j = 0
a:
	m.G0 = d + 16
	return j
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = y
e:
	l = base.B2i32(b == c+24)
	if b == c+24 {
		j = l
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = A + B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(n)>>2)&1073741820)), 0, 4)))
	o = C + n&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 148, 4)))
	if D != E {
		j = l
		goto a
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto f
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
g:
	b = r
	goto e
f:
	g = b
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != G {
		g = h
		goto h
	}
	r = h
	goto g
}
func Fn33487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, t, w, b, c, k, G, x, H, y, z, d, J, K, g, L i
	var l, A, N, O, n, e, h, B, P, Q, C, o, D, R, S, q i
	var f, j, E, T, U, V, W, r, s, X i
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F+l2*80)), 24, 4)))
	w = l2
	b = t
	c = t
	k = 1
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	H = base.I32_div_s(G-x, i(80))
	y = w
h:
	z = y + 1
	if u(z) < u(H) {
		goto i
	}
	d = 0
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(x+d*80)), 56, 4)))
	if J != l1 {
		y = d
		goto h
	}
	K = *I(p.Add(a, u(l0)))
	g = K + d*80
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if L == c {
		goto c
	}
	if k&1 != 0 {
		goto c
	}
	l = c + -1
	A = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	O = base.I32_div_s(N-A, i(80))
	n = O
	e = A + 48
k:
	if n == 0 {
		goto l
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 4)))
	if l < b {
		goto m
	}
	if h < b {
		goto a
	}
	if h <= l {
		goto d
	}
a:
	n = n + -1
	e = e + 80
	goto k
n:
	return
i:
	d = z
	goto j
c:
	if d == l2 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	switch V {
	case 0:
		goto o
	case 1:
		goto p
	default:
		r = b
		s = k
	}
f:
	X = *I(p.Add(a, v(u(g))+24))
	w = d
	b = r
	c = X
	k = s
	goto g
l:
	C = 1
	o = b + C
	D = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, v(u(l0))+4))
	S = base.I32_div_s(R-D, i(80))
	q = S
	f = D + 48
q:
	if q == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
	if c < o {
		goto r
	}
	if j < o {
		goto b
	}
	if j <= c {
		goto e
	}
b:
	q = q + -1
	f = f + 80
	goto q
d:
	switch i(0) {
	case 0:
		goto s
	case 1:
		goto t
	default:
		goto a
	}
m:
	if b <= h {
		goto d
	}
	if l < h {
		goto a
	}
	goto d
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Q + 1
	goto a
s:
	B = e + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, u(B))) = P + 1
	goto a
e:
	switch C {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto b
	}
r:
	if o <= j {
		goto e
	}
	if c < j {
		goto b
	}
	goto e
v:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = U + 1
	goto b
u:
	E = f + -4
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = T + 1
	goto b
p:
	r = b
	s = 0
	goto f
o:
	W = *I(p.Add(a, v(u(g))+24))
	r = W
	s = 1
	goto f
}
func Fn33661(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, q, r, s, t, d, e, w, x, f, g, h, y, z, k i
	var b, l, n, A i
	var B, C j
	o = m.G0
	c = o - 16
	m.G0 = c
	q = Fn33679(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q-(r+s) != 0 {
		goto a
	}
	Fn33678(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	d = c + 8
	e = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = *I(p.Add(a, v(u(l0))+20))
	f = w + x
	g = base.I32_div_u_s(f, i(26))
	h = e + g<<2
	y = *I(p.Add(a, v(u(l0))+8))
	if y != e {
		goto c
	}
	k = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	*I(p.Add(a, u(d))) = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	l = 16
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*I(p.Add(a, u(b))) = 10841392
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = B
	n = 24
	base.MemoryCopy(m, b+n, l1+n, i(128))
	A = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = A + 1
	m.G0 = c + 16
	return
b:
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = z + (f-g*26)*152
	goto d
}
func Fn33663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l0))+8)) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 40
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)*g)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)*g)), 0, 4))) = c
	return
}
func Fn34245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(40))
	q = Fn34246(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(40))
	b = Fn34234(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(40))
	*I(p.Add(a, v(u(b))+8)) = f + 40
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-40))
	h = y + A*40
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, d)
b:
	*I(p.Add(a, v(u(b))+4)) = h
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = j
	B = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, v(u(b))+4)) = j
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = D
	*I(p.Add(a, v(u(b))+8)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = F
	*I(p.Add(a, v(u(b))+12)) = E
	G = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = G
	H = *I(p.Add(a, v(u(l0))+4))
	Fn34243(m, b)
	a = m.M
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, J-e)
	a = m.M
c:
	m.G0 = c + 32
	return H
a:
	return 0
}
func Fn34350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn34378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10842596, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10842596, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn34744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, d, j, k, l, n, b, o, q, r, s, t, w i
	var x, y, z, A, B, C, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	d = 1
	j = Fn34737(m, l0+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = *I(p.Add(a, v(u(l0))+28))
	b = n
d:
	if b == l {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = b + 24
		goto d
	}
	c = d
b:
	return c
c:
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 128, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = B
		goto b
	}
a:
	return 0
}
func Fn34754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, d, j, k, l, n, b, o, q, r, s, t, w i
	var x, y, z, A, B, C, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	d = 1
	j = Fn34739(m, l0+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = *I(p.Add(a, v(u(l0))+28))
	b = n
d:
	if b == l {
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = b + 24
		goto d
	}
	c = d
b:
	return c
c:
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 128, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = B
		goto b
	}
a:
	return 0
}
func Fn35344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10845124, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10845124, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn36223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, t, w, b, c, k, G, x, H, y, z, d, J, K, g, L i
	var l, A, N, O, n, e, h, B, P, Q, C, o, D, R, S, q i
	var f, j, E, T, U, V, W, r, s, X i
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F+l2*80)), 24, 4)))
	w = l2
	b = t
	c = t
	k = 1
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	H = base.I32_div_s(G-x, i(80))
	y = w
h:
	z = y + 1
	if u(z) < u(H) {
		goto i
	}
	d = 0
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(x+d*80)), 56, 4)))
	if J != l1 {
		y = d
		goto h
	}
	K = *I(p.Add(a, u(l0)))
	g = K + d*80
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if L == c {
		goto c
	}
	if k&1 != 0 {
		goto c
	}
	l = c + -1
	A = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	O = base.I32_div_s(N-A, i(80))
	n = O
	e = A + 48
k:
	if n == 0 {
		goto l
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 4)))
	if l < b {
		goto m
	}
	if h < b {
		goto a
	}
	if h <= l {
		goto d
	}
a:
	n = n + -1
	e = e + 80
	goto k
n:
	return
i:
	d = z
	goto j
c:
	if d == l2 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	switch V {
	case 0:
		goto o
	case 1:
		goto p
	default:
		r = b
		s = k
	}
f:
	X = *I(p.Add(a, v(u(g))+24))
	w = d
	b = r
	c = X
	k = s
	goto g
l:
	C = 1
	o = b + C
	D = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, v(u(l0))+4))
	S = base.I32_div_s(R-D, i(80))
	q = S
	f = D + 48
q:
	if q == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
	if c < o {
		goto r
	}
	if j < o {
		goto b
	}
	if j <= c {
		goto e
	}
b:
	q = q + -1
	f = f + 80
	goto q
d:
	switch i(0) {
	case 0:
		goto s
	case 1:
		goto t
	default:
		goto a
	}
m:
	if b <= h {
		goto d
	}
	if l < h {
		goto a
	}
	goto d
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Q + 1
	goto a
s:
	B = e + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, u(B))) = P + 1
	goto a
e:
	switch C {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto b
	}
r:
	if o <= j {
		goto e
	}
	if c < j {
		goto b
	}
	goto e
v:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = U + 1
	goto b
u:
	E = f + -4
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = T + 1
	goto b
p:
	r = b
	s = 0
	goto f
o:
	W = *I(p.Add(a, v(u(g))+24))
	r = W
	s = 1
	goto f
}
func Fn36397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, t, w, b, c, k, G, x, H, y, z, d, J, K, g, L i
	var l, A, N, O, n, e, h, B, P, Q, C, o, D, R, S, q i
	var f, j, E, T, U, V, W, r, s, X i
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F+l2*80)), 24, 4)))
	w = l2
	b = t
	c = t
	k = 1
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	H = base.I32_div_s(G-x, i(80))
	y = w
h:
	z = y + 1
	if u(z) < u(H) {
		goto i
	}
	d = 0
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(x+d*80)), 56, 4)))
	if J != l1 {
		y = d
		goto h
	}
	K = *I(p.Add(a, u(l0)))
	g = K + d*80
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if L == c {
		goto c
	}
	if k&1 != 0 {
		goto c
	}
	l = c + -1
	A = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	O = base.I32_div_s(N-A, i(80))
	n = O
	e = A + 48
k:
	if n == 0 {
		goto l
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 4)))
	if l < b {
		goto m
	}
	if h < b {
		goto a
	}
	if h <= l {
		goto d
	}
a:
	n = n + -1
	e = e + 80
	goto k
n:
	return
i:
	d = z
	goto j
c:
	if d == l2 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	switch V {
	case 0:
		goto o
	case 1:
		goto p
	default:
		r = b
		s = k
	}
f:
	X = *I(p.Add(a, v(u(g))+24))
	w = d
	b = r
	c = X
	k = s
	goto g
l:
	C = 1
	o = b + C
	D = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, v(u(l0))+4))
	S = base.I32_div_s(R-D, i(80))
	q = S
	f = D + 48
q:
	if q == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
	if c < o {
		goto r
	}
	if j < o {
		goto b
	}
	if j <= c {
		goto e
	}
b:
	q = q + -1
	f = f + 80
	goto q
d:
	switch i(0) {
	case 0:
		goto s
	case 1:
		goto t
	default:
		goto a
	}
m:
	if b <= h {
		goto d
	}
	if l < h {
		goto a
	}
	goto d
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = Q + 1
	goto a
s:
	B = e + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, u(B))) = P + 1
	goto a
e:
	switch C {
	case 0:
		goto u
	case 1:
		goto v
	default:
		goto b
	}
r:
	if o <= j {
		goto e
	}
	if c < j {
		goto b
	}
	goto e
v:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = U + 1
	goto b
u:
	E = f + -4
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = T + 1
	goto b
p:
	r = b
	s = 0
	goto f
o:
	W = *I(p.Add(a, v(u(g))+24))
	r = W
	s = 1
	goto f
}
func Fn39753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, e d
	var f, g, h, j, k, l, n, o, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	*I(p.Add(a, u(l0))) = 10889332
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 90
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, v(u(l0))+16)) = r
	*J(p.Add(a, v(u(l0))+64)) = 4708583521799411664
	*J(p.Add(a, v(u(l0))+56)) = 4708606483430899712
	b = d(1)
	c = *D(p.Add(a, v(u(l1))+16))
	if base.F64_lt(c, b) != 0 {
		e = b
	} else {
		e = c
	}
	*D(p.Add(a, v(u(l0))+32)) = e
	f = *I(p.Add(a, u(l1)))
	g = 4
	if u(g) < u(f) {
		h = f
	} else {
		h = g
	}
	*I(p.Add(a, v(u(l0))+28)) = h
	j = *I(p.Add(a, v(u(l1))+4))
	k = 4
	if u(k) < u(j) {
		l = j
	} else {
		l = k
	}
	*I(p.Add(a, v(u(l0))+40)) = l
	n = *I(p.Add(a, v(u(l1))+8))
	o = 3
	if u(o) < u(n) {
		q = n
	} else {
		q = o
	}
	*I(p.Add(a, v(u(l0))+48)) = q
	return l0
}
func Fn40141(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 int32) {
	a := m.M
	var w, x, e, l, n, y, o, g, z, c, A, C, E, k, F, q i
	var f, G, H i
	var h, j, I, K, r, L, N, O, s, P, Q, R, t d
	w = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(w)
	*J(p.Add(a, u(l0))) = 0
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l3
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l1
	l = base.F64_gt(l2, l4)
	if l != 0 {
		goto b
	}
	h = l2
c:
	if l != 0 {
		goto d
	}
	j = l4
e:
	n = 8
	y = m.G0
	o = 16
	g = y - o
	m.G0 = g
	I = *D(p.Add(a, u(e)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_sub(I, K)
	Fn29844(m, g+n)
	a = m.M
	r = *D(p.Add(a, v(u(g))+8))
	m.G0 = g + o
	z = m.G0
	c = z - 48
	m.G0 = c
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = j
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = h
	*D(p.Add(a, v(u(c))+24)) = r
	*J(p.Add(a, v(u(c))+16)) = 4609753056924675352
	*J(p.Add(a, v(u(c))+8)) = 0
	A = Fn29370(m, c+24, c+8)
	a = m.M
	if A == 0 {
		goto f
	}
	k = 1
a:
	m.G0 = c + 48
	if k == 0 {
		goto g
	}
	N = Fn40155(m, j, l5)
	a = m.M
	O = Fn40155(m, h, l5)
	a = m.M
	t = base.F64_abs(base.F64_sub(N, O))
h:
	H = 1
	*B(p.Add(a, v(u(l0))+8)) = b(H)
	*D(p.Add(a, u(l0))) = t
i:
	m.G0 = e + 16
	return
g:
	F = m.G0
	q = 16
	f = F - q
	m.G0 = f
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_abs(r)
	*J(p.Add(a, u(f))) = 4614256656552045848
	G = Fn29370(m, f+8, f)
	a = m.M
	m.G0 = f + q
	if G == 0 {
		goto i
	}
	if base.F64_lt(base.F64_add(h, j), d(0)) != 0 {
		goto j
	}
	s = d(2)
k:
	P = Fn40155(m, d(1.5707963267948966), l5)
	a = m.M
	Q = Fn40155(m, h, l5)
	a = m.M
	R = Fn40155(m, j, l5)
	a = m.M
	t = base.F64_abs(base.F64_sub(base.F64_sub(base.F64_mul(s, P), Q), R))
	goto h
b:
	h = l4
	goto c
d:
	j = l2
	goto e
f:
	C = Fn29370(m, c+32, c+16)
	a = m.M
	if C == 0 {
		k = 0
		goto a
	}
	L = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, u(c))) = base.F64_neg(L)
	E = Fn29370(m, c+40, c)
	a = m.M
	k = E
	goto a
j:
	s = d(-2)
	goto k
}
func Fn40606(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, r, g, h, f, j, k, l, n, s, e, t, w, o, x i
	var y, z, A i
	var C, E, F, G, H, J d
	q = m.G0
	c = q - 32
	m.G0 = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if r != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+12))
		C = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = C
		E = *D(p.Add(a, v(u(g))+8))
		*D(p.Add(a, v(u(c))+16)) = E
		h = l0 + 16
		f = 0
		for {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			F = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			*D(p.Add(a, v(u(c))+8)) = F
			G = *D(p.Add(a, v(u(j))+8))
			*D(p.Add(a, u(c))) = G
			k = 16
			l = c + k
			n = 0
			s = m.G0
			e = s - k
			m.G0 = e
			H = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = H
			J = *D(p.Add(a, u(c)))
			*D(p.Add(a, u(e))) = J
			t = Fn29370(m, e+8, e)
			a = m.M
			if t == n {
				o = n
			} else {
				w = Fn29652(m, l, c)
				a = m.M
				o = w
			}
			m.G0 = e + 16
			if o == 0 {
				break
			}
			x = *I(p.Add(a, u(l0)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 68, 4)))
			if u(y) <= u(f) {
				break
			}
			Fn29670(m, h, 1)
			a = m.M
			f = f + 1
			continue
			break
		}
		z = 1
		*B(p.Add(a, v(u(l0))+32)) = b(z)
	}
	A = *I(p.Add(a, v(u(l0))+16))
	m.G0 = c + 32
	return A
}
func Fn40856(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, q, g, h, f, j, k, r, l, e, n, s, t, w, x i
	var y i
	var z, A, C, E d
	o = m.G0
	c = o - 32
	m.G0 = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if q != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+12))
		z = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = z
		A = *D(p.Add(a, v(u(g))+8))
		*D(p.Add(a, v(u(c))+16)) = A
		h = l0 + 16
		f = 0
		for {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			C = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
			*D(p.Add(a, v(u(c))+8)) = C
			E = *D(p.Add(a, v(u(j))+8))
			*D(p.Add(a, u(c))) = E
			k = 16
			r = m.G0
			l = 32
			e = r - l
			m.G0 = e
			n = e + k
			Fn29877(m, c+k, n)
			a = m.M
			Fn29877(m, c, e)
			a = m.M
			s = Fn29840(m, n, e)
			a = m.M
			m.G0 = e + l
			if s == 0 {
				break
			}
			t = *I(p.Add(a, u(l0)))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
			if u(w) <= u(f) {
				break
			}
			Fn30113(m, h, 1)
			a = m.M
			f = f + 1
			continue
			break
		}
		x = 1
		*B(p.Add(a, v(u(l0))+32)) = b(x)
	}
	y = *I(p.Add(a, v(u(l0))+16))
	m.G0 = c + 32
	return y
}
func Fn40882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, j, k, l, n, c, o, q, g, r, s, e i
	var t, w d
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	j = Fn40883(m, l1+4, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		e = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	n = *I(p.Add(a, v(u(l1))+28))
	c = n
c:
	if c == l {
		goto d
	}
	o = Fn40883(m, c, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = c + 24
		goto c
	}
	e = f
b:
	m.G0 = b + 32
	return e
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = w
	r = Fn40884(m, b+8, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r ^ 1
	goto b
}
func Fn40992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, c, k, l, n, o, q, r i
	var s j
	_, _ = l, q
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844232
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	*J(p.Add(a, v(u(l0))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	c = h
b:
	if c == g {
		goto c
	}
	Fn40998(m, b+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn34734(m, l0+4, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = c + 24
	goto b
c:
	m.G0 = b + 32
	return
a:
	o = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = Fn35000(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
d:
	return
}
func Fn41018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, k, t, e, f, w, x, c, y, b, l, z, A, B, n i
	var C, o, D, E, q, F, g, h, G, r, j i
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	k = d + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = l2 + 4
	f = Fn31453(m, l2, k, t, e)
	a = m.M
	if f == e {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if x <= w {
		c = f
		goto c
	}
b:
	c = e
c:
	if c != l2+4 {
		goto d
	}
	j = 0
a:
	m.G0 = d + 16
	return j
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = y
e:
	l = base.B2i32(b == c+24)
	if b == c+24 {
		j = l
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = A + B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(n)>>2)&1073741820)), 0, 4)))
	o = C + n&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 148, 4)))
	if D != E {
		j = l
		goto a
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto f
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
g:
	b = r
	goto e
f:
	g = b
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != G {
		g = h
		goto h
	}
	r = h
	goto g
}
func Fn41102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, k, t, e, f, w, x, c, y, b, l, z, A, B, n i
	var C, o, D, E, q, F, g, h, G, r, j i
	s = m.G0
	d = s - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	k = d + 12
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = l2 + 4
	f = Fn31453(m, l2, k, t, e)
	a = m.M
	if f == e {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if x <= w {
		c = f
		goto c
	}
b:
	c = e
c:
	if c != l2+4 {
		goto d
	}
	j = 0
a:
	m.G0 = d + 16
	return j
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	b = y
e:
	l = base.B2i32(b == c+24)
	if b == c+24 {
		j = l
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = A + B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(n)>>2)&1073741820)), 0, 4)))
	o = C + n&15*248
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 148, 4)))
	if D != E {
		j = l
		goto a
	}
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto f
	}
	F = Fn31424(m, q)
	a = m.M
	r = F
g:
	b = r
	goto e
f:
	g = b
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != G {
		g = h
		goto h
	}
	r = h
	goto g
}
func Fn41190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41563(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, k, e, f, l, n, g, h, o, q, b, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 3 {
		goto a
	}
	if c != 3 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 3 {
		goto b
	}
	e = 5
c:
	b = 4
	j = e
d:
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = b
e:
	return
a:
	f = d + -2
	if 2 < u(f) {
		g = c
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10891152, 4)))
	*I(p.Add(a, u(l1))) = l
	n = *I(p.Add(a, u(l2)))
	g = n
f:
	h = g + -2
	if 2 < u(h) {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 10891152, 4)))
	*I(p.Add(a, u(l2))) = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q != 8 {
		goto e
	}
	b = 1
	j = 4
	goto d
b:
	e = 6
	goto c
}
func Fn41586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, n, o, q, r, s, e, t, w, x, y i
	var f i
	var z, A d
	var B j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn41587(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		f = c
		goto c
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn36075(m, z, A, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	Fn36078(m, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(b))+12))
	f = y
c:
	m.G0 = b + 16
	return f
a:
	return 0
b:
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn42466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, r, s, L, N, O, P, e, Q, t, w, R, S, T d
	var U, f, V, W, B, X, Y, Z, aa, ab, ac, ad, ae, c, af, x d
	var y, ag, ah, ai, aj, g, ak, C, I, al, z, A, am, an, ao, ap d
	var h, aq, ar d
	var as, k, E, at, au, l, F, av, n, aw, o, G, ax, ay, q, H i
	var az i
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	as = m.G0
	k = as - 16
	m.G0 = k
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(E) {
		if u(E) < 2146435072 {
			at = Fn11984(m, b, k)
			a = m.M
			r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			s = *D(p.Add(a, u(k)))
			switch at & 3 {
			default:
				L = Fn11985(m, s, r, 1)
				a = m.M
				e = L
			case 1:
				N = Fn11982(m, s, r)
				a = m.M
				e = N
			case 2:
				O = Fn11985(m, s, r, 1)
				a = m.M
				e = base.F64_neg(O)
			case 3:
				P = Fn11982(m, s, r)
				a = m.M
				e = base.F64_neg(P)
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(E) < 1045430272 {
			e = b
		} else {
			K = Fn11985(m, b, d(0), 0)
			a = m.M
			e = K
		}
	}
	m.G0 = k + 16
	au = m.G0
	l = au - 16
	m.G0 = l
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(F) {
		if u(F) < 2146435072 {
			av = Fn11984(m, b, l)
			a = m.M
			t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			w = *D(p.Add(a, u(l)))
			switch av & 3 {
			default:
				R = Fn11982(m, w, t)
				a = m.M
				f = R
			case 1:
				S = Fn11985(m, w, t, 1)
				a = m.M
				f = base.F64_neg(S)
			case 2:
				T = Fn11982(m, w, t)
				a = m.M
				f = base.F64_neg(T)
			case 3:
				U = Fn11985(m, w, t, 1)
				a = m.M
				f = U
			}
		} else {
			f = base.F64_sub(b, b)
		}
	} else {
		if u(F) < 1044816030 {
			f = d(1)
		} else {
			Q = Fn11982(m, b, d(0))
			a = m.M
			f = Q
		}
	}
	m.G0 = l + 16
	n = l0 + 296
	V = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	W = *D(p.Add(a, u(l3)))
	B = base.F64_mul(e, e)
	X = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	Y = *D(p.Add(a, v(u(n))+24))
	Z = *D(p.Add(a, v(u(n))+16))
	aa = *D(p.Add(a, v(u(n))+8))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8)))
	ad = *D(p.Add(a, v(u(l0))+336))
	ae = *D(p.Add(a, v(u(l0))+344))
	c = base.F64_mul(J, ae)
	aw = m.G0
	o = aw - 16
	m.G0 = o
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(G) {
		if u(G) < 2146435072 {
			ax = Fn11984(m, c, o)
			a = m.M
			x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			y = *D(p.Add(a, u(o)))
			switch ax & 3 {
			default:
				ag = Fn11985(m, y, x, 1)
				a = m.M
				g = ag
			case 1:
				ah = Fn11982(m, y, x)
				a = m.M
				g = ah
			case 2:
				ai = Fn11985(m, y, x, 1)
				a = m.M
				g = base.F64_neg(ai)
			case 3:
				aj = Fn11982(m, y, x)
				a = m.M
				g = base.F64_neg(aj)
			}
		} else {
			g = base.F64_sub(c, c)
		}
	} else {
		if u(G) < 1045430272 {
			g = c
		} else {
			af = Fn11985(m, c, d(0), 0)
			a = m.M
			g = af
		}
	}
	m.G0 = o + 16
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	C = base.F64_sub(base.F64_sub(base.F64_mul(V, W), base.F64_mul(base.F64_mul(e, f), base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, X), Y)), Z)), aa))), ab)
	I = base.F64_sub(ad, base.F64_mul(C, base.F64_add(base.F64_mul(ac, base.F64_mul(C, C)), d(1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(ak, base.F64_mul(g, I))
	ay = m.G0
	q = ay - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(H) {
		if u(H) < 2146435072 {
			az = Fn11984(m, c, q)
			a = m.M
			z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			A = *D(p.Add(a, u(q)))
			switch az & 3 {
			default:
				am = Fn11982(m, A, z)
				a = m.M
				h = am
			case 1:
				an = Fn11985(m, A, z, 1)
				a = m.M
				h = base.F64_neg(an)
			case 2:
				ao = Fn11982(m, A, z)
				a = m.M
				h = base.F64_neg(ao)
			case 3:
				ap = Fn11985(m, A, z, 1)
				a = m.M
				h = ap
			}
		} else {
			h = base.F64_sub(c, c)
		}
	} else {
		if u(H) < 1044816030 {
			h = d(1)
		} else {
			al = Fn11982(m, c, d(0))
			a = m.M
			h = al
		}
	}
	m.G0 = q + 16
	aq = *D(p.Add(a, v(u(l1))+96))
	ar = *D(p.Add(a, v(u(l0))+336))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(aq, base.F64_sub(ar, base.F64_mul(I, h)))
	return
}
func Fn42726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 336)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = 4611686018427387904
		*J(p.Add(a, v(u(b))+320)) = 4612017356624644752
		*J(p.Add(a, v(u(b))+312)) = 4616189618054758400
		*J(p.Add(a, v(u(b))+304)) = 4606453736380308862
		*J(p.Add(a, v(u(b))+296)) = 4607243037251001815
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10958192
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 336)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 336)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = 4613937818241073152
		*J(p.Add(a, v(u(b))+320)) = 4618003724279658578
		*J(p.Add(a, v(u(b))+312)) = 4618441417868443648
		*J(p.Add(a, v(u(b))+304)) = 4605417368034058363
		*J(p.Add(a, v(u(b))+296)) = 4601657222633174189
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10958800
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 336)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn43035(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, k, l, n, o, q, r, s, t, w, x, d i
	var y j
	_ = t
	e = m.G0
	c = e - 16
	m.G0 = c
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if y&496 == 112 {
		goto b
	}
	d = 0
a:
	m.G0 = c + 16
	return d & 1
b:
	f = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		d = 1
		goto a
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(h)
	*I(p.Add(a, v(u(c))+8)) = 10982460
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = n
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	t = Fn23498(m, r, s, c+4, 7, 0, c+8)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = i(*B(p.Add(a, v(u(c))+12)))
		d = x
		goto a
	}
c:
	return 0
}
func Fn43743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, s, t, w, o, x, y i
	var q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	w = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
	q = d
	r = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(k) < u(j)) {
		q = c
		r = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn43994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, s, t, w, o, x, y i
	var q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	w = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
	q = d
	r = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if k <= j {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(k < j) {
		q = c
		r = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn44267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, c, d, e, n, o, q, r, s, t i
	var w j
	_ = s
	f = m.G0
	b = f - 272
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 123, 1))))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 147, 1))))
	w = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = w
	if l < 0 {
		goto b
	}
	c = l0 + 136
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if h < 0 {
		goto d
	}
	d = l0 + 112
e:
	*I(p.Add(a, v(u(b))+8)) = d
	e = b + 16
	n = Fn9423(m, e, 256, 1421974, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l1, e, n, 15060140)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = b + 272
	return 0
b:
	c = k
	goto c
d:
	d = g
	goto e
a:
	return 0
}
func Fn44315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, j, k i
	e = m.G0
	c = e - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	f = Fn52576(m, l0+136, c+12, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = d
	*I(p.Add(a, v(u(l0))+44)) = l0 + 224
	*I(p.Add(a, v(u(l0))+40)) = l0 + 176
	*I(p.Add(a, v(u(l0))+32)) = d
	*J(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, v(u(l0))+12)) = d
	h = 1
	*B(p.Add(a, v(u(l0))+8)) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = 11002884
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11002980
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+16)) = j & k
	m.G0 = c + 16
	return l0
}
func Fn44329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, c, r, d, g, s, t, w, x, y, l, f, z, A, C i
	var D, E, F, G, K, n, e, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z j
	_, _, _, _ = A, D, G, P
	o = 0
	q = m.G0
	c = q - 128
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, 0, 1498331, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+23)), 0, 4))) = r
	R = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = R
	S = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = S
	T = *J(p.Add(a, k[16]))
	*J(p.Add(a, u(c))) = T
	d = c + 26
	g = l0 + 360
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch s {
	case 0:
		goto c
	case 1, 3:
		goto d
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
		n = o
	}
h:
	e = n
a:
	L = 39
	*H(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 2))) = h(L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, l1, c, e+27, 15060140)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	m.G0 = c + 128
	return 0
b:
	e = 9
	goto a
g:
	G = 0
	K = i(*H(p.Add(a, k[21])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+42)), 0, 2))) = h(K)
	Y = *J(p.Add(a, k[22]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 8))) = Y
	Z = *J(p.Add(a, k[23]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Z
	n = 17
	goto h
d:
	F = Fn44840(m, l0+368, l0+424, d)
	a = m.M
	e = F
	goto a
e:
	D = 0
	E = i(*H(p.Add(a, k[19])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 2))) = h(E)
	X = *J(p.Add(a, k[20]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = X
	goto b
f:
	A = 0
	C = *I(p.Add(a, k[24]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+41)), 0, 4))) = C
	V = *J(p.Add(a, k[25]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 8))) = V
	W = *J(p.Add(a, k[26]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = W
	e = 18
	goto a
c:
	t = 0
	w = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 2))) = h(w)
	U = *J(p.Add(a, k[18]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = U
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))))
	if x == t {
		goto b
	}
	y = 58
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 2))) = h(y)
	l = l0 + 384
	f = Fn9478(m, l)
	a = m.M
	if f == 0 {
		goto j
	}
	base.MemoryCopy(m, c+36, l, f)
j:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+f+10)), 0, 1))) = b(z)
	e = f + 11
	goto a
i:
	return 0
}
func Fn44330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, c, r, d, g, s, t, w, x, y, l, f, z, A, C i
	var D, E, F, G, K, n, e, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z j
	_, _, _, _ = A, D, G, P
	o = 0
	q = m.G0
	c = q - 128
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, 0, 1498331, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+23)), 0, 4))) = r
	R = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = R
	S = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = S
	T = *J(p.Add(a, k[16]))
	*J(p.Add(a, u(c))) = T
	d = c + 26
	g = l0 + 136
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch s {
	case 0:
		goto c
	case 1, 3:
		goto d
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
		n = o
	}
h:
	e = n
a:
	L = 39
	*H(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 2))) = h(L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, l1, c, e+27, 15060140)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	m.G0 = c + 128
	return 0
b:
	e = 9
	goto a
g:
	G = 0
	K = i(*H(p.Add(a, k[21])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+42)), 0, 2))) = h(K)
	Y = *J(p.Add(a, k[22]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 8))) = Y
	Z = *J(p.Add(a, k[23]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Z
	n = 17
	goto h
d:
	F = Fn44840(m, l0+144, l0+200, d)
	a = m.M
	e = F
	goto a
e:
	D = 0
	E = i(*H(p.Add(a, k[19])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 2))) = h(E)
	X = *J(p.Add(a, k[20]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = X
	goto b
f:
	A = 0
	C = *I(p.Add(a, k[24]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+41)), 0, 4))) = C
	V = *J(p.Add(a, k[25]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 8))) = V
	W = *J(p.Add(a, k[26]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = W
	e = 18
	goto a
c:
	t = 0
	w = i(*H(p.Add(a, k[17])))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+34)), 0, 2))) = h(w)
	U = *J(p.Add(a, k[18]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = U
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))))
	if x == t {
		goto b
	}
	y = 58
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 2))) = h(y)
	l = l0 + 160
	f = Fn9478(m, l)
	a = m.M
	if f == 0 {
		goto j
	}
	base.MemoryCopy(m, c+36, l, f)
j:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+f+10)), 0, 1))) = b(z)
	e = f + 11
	goto a
i:
	return 0
}
func Fn44813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, b, f, g, h, c, j, k, s, l, n, t, w, x, y i
	var z, A, B, d, o, C, q i
	_, _ = w, A
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = e
	if l3 == e {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	b = *I(p.Add(a, v(u(l2))+4))
	if b < 0 {
		goto c
	}
	f = b
d:
	if f == 0 {
		goto a
	}
	g = l2 + 8
	h = 0
	c = h
	j = i(u(b) >> 31)
	k = h
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if j&1 != 0 {
		goto f
	}
	l = g
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 4)))
	t = *I(p.Add(a, v(u(l1))+4))
	if t == 0 {
		goto h
	}
	w = Fn9813(m, l1, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	A = Fn28764(m, l1, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l2))+4))
	o = k + 1
	C = *I(p.Add(a, v(u(l2))+12))
	if d < 0 {
		goto i
	}
	q = d
j:
	if u(o) < u(q) {
		c = c + 4
		j = i(u(d) >> 31)
		k = o
		goto e
	}
a:
	return
c:
	f = r
	goto d
f:
	l = s
	goto g
b:
	return
i:
	q = C
	goto j
}
func Fn45198(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn45199(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn45205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, k, l, n, h, o, q, r, s, t, w, x, d i
	var y, z, A, b i
	var B j
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6544, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if base.B2i32(e < 1)&base.B2i32(f != 2) != 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	if g == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+1024))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if 4294967293 < u(l+-54) {
		b = c
		goto a
	}
	if f != 1 {
		b = c
		goto a
	}
	if e < 1 {
		d = g
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+4))
	h = Fn44950(m, n, l1+6560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = Fn44908(m, q, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = 1
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+8))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6552, 8)))
	Fn43718(m, t, h, B)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+12))
	d = x
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	m.T0[z].(func(*base.Module, i))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	b = 0
a:
	return b
b:
	return 0
}
func Fn45627(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn45698(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn45820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, o, f, q, r, s, g, t, h, l, w, d, x, n, y i
	var z, A, e, C i
	var D, E j
	_, _, _, _, _ = r, z, A, C, E
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	if l2 == 0 {
		goto a
	}
	c = b + 1860
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if o&15 != 0 {
		goto c
	}
	f = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if q == f {
		goto a
	}
c:
	r = Fn9547(m, c, 0)
	a = m.M
a:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1496, 1))))
	if s != 1 {
		e = 0
		goto b
	}
	g = 0
	if l1 == g {
		h = g
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9672, 4)))
	h = t
d:
	l = Fn43665(m, b+1856, 0, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if l != 0 {
		e = l
		goto b
	}
	d = b + 6992
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[27]))), 0, 1))))
	if x&15 != 0 {
		goto f
	}
	n = 0
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if y == n {
		goto g
	}
f:
	z = Fn9547(m, d, 0)
	a = m.M
g:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2928, 8)))
	E = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(6952), 8))), base.Ui64(D)))
	*J(p.Add(a, v(u(b))+2928)) = 0
	A = Fn9550(m, d)
	a = m.M
	e = 0
b:
	if l2 == 0 {
		goto h
	}
	C = Fn9550(m, b+1860)
	a = m.M
h:
	return e
e:
	return 0
}
func Fn46988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, e, f, h, k i
	var d j
	c = Fn9012(m, 72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
	e = 1
	*B(p.Add(a, v(u(c))+8)) = b(e)
	f = 0
	*I(p.Add(a, v(u(c))+4)) = f
	*B(p.Add(a, v(u(c))+32)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(e)
	*I(p.Add(a, u(c))) = l1
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+44)) = d
	Fn46986(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46972(m, l0+52, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn47068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, e, f, h, k i
	var d j
	c = Fn9012(m, 72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
	e = 1
	*B(p.Add(a, v(u(c))+8)) = b(e)
	f = 0
	*I(p.Add(a, v(u(c))+4)) = f
	*B(p.Add(a, v(u(c))+32)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11026808
	*B(p.Add(a, v(u(c))+60)) = b(e)
	*I(p.Add(a, u(c))) = l1
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+44)) = d
	Fn47066(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn47059(m, l0+52, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn47173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l2
	b = Fn47175(m, c, l1, c+52)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47176(m, c+56, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 64
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l2
	b = Fn47177(m, c, l1, c+52)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47178(m, c+56, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027536
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 64
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027536
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l2
	b = Fn47189(m, c+8, l1, c+36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47190(m, c+40, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 48
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l2
	b = Fn47201(m, c+8, l1, c+36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47202(m, c+40, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 48
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l2
	b = Fn47213(m, c, l1, c+52)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47214(m, c+56, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 64
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l2
	b = Fn47225(m, c, l1, c+52)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47226(m, c+56, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 64
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l2
	b = Fn47237(m, c+8, l1, c+36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47238(m, c+40, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 48
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l2
	b = Fn47261(m, c, l1, c+52)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47262(m, c+56, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 64
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l2
	b = Fn47273(m, c, l1, c+52)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47274(m, c+56, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 64
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027476
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l2
	b = Fn47285(m, c+8, l1, c+36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47286(m, c+40, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 48
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027416
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, k)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn47769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn47814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn48329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, k, l, e, f, d, t, w, n, x, y, o, q i
	var r, s, z j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = z
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	w = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if n == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = n
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
	o = d
	q = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(q)
	*I(p.Add(a, u(l0))) = o
	return
c:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = g
b:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if v(s) <= v(r) {
		goto g
	}
	k = *I(p.Add(a, u(c)))
	if k != 0 {
		c = k
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(v(s) < v(r)) {
		o = c
		q = 0
		goto f
	}
	l = *I(p.Add(a, v(u(c))+4))
	if l != 0 {
		c = l
		goto b
	}
	goto h
d:
	return
}
func Fn48526(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o, q j
	d = m.G0
	b = Fn9013(m, 40, 9685386)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 25769803779
	*I(p.Add(a, u(b))) = 11027536
	c = b + 12
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto c
	}
	o = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = g
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = l1
	*I(p.Add(a, v(u(b))+24)) = 10
b:
	return b
a:
	return 0
c:
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	Fn16351(m, c, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, b)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn48906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, l, n, c, o, q, r, d, e, f, g, s, t, h, w i
	var x i
	j = m.G0
	b = j - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4)))
	c = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11062076
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	if r < d {
		goto b
	}
	e = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6944, 4)))
	if g == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = g
d:
	*I(p.Add(a, v(u(f))+v(k[8]))) = b + 4
	s = Fn51876(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		h = *I(p.Add(a, u(l1)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6944, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
		*I(p.Add(a, v(u(h))+v(k[8]))) = x
		m.G0 = b + 16
		return s
	}
a:
	return 0
b:
	e = q
	goto c
}
func Fn48943(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11061292
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11061100
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, f)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, h)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11061592
	*I(p.Add(a, u(b))) = 11061464
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < j {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
		Fn9058(m, k)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn49038(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, k, l i
	var d j
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn52206(m, 28, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, v(u(b))+4)) = 11066220
	*I(p.Add(a, u(b))) = 11066112
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	k = *I(p.Add(a, v(u(l0))+264))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = (h-k)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	Fn46054(m, l0+264, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = c + 16
	return b + 4
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn49447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, g, h, k, l, d, n, o, q, e, r, s, t, w i
	var x, y, z, A, B i
	var C j
	_ = z
	c = m.G0
	b = Fn52206(m, 32, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-48)), 0, 4)))
	e = d + q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn48785(m, h, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn49448(m, b, l0, l1, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	return b
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	B = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn49470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, l, n, c, o, q, r, d, e, f, g, s, t, h, w i
	var x i
	j = m.G0
	b = j - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4)))
	c = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11069368
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	if r < d {
		goto b
	}
	e = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6944, 4)))
	if g == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = g
d:
	*I(p.Add(a, v(u(f))+v(k[8]))) = b + 4
	s = Fn51876(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		h = *I(p.Add(a, u(l1)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6944, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
		*I(p.Add(a, v(u(h))+v(k[8]))) = x
		m.G0 = b + 16
		return s
	}
a:
	return 0
b:
	e = q
	goto c
}
func Fn50523(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, k, l, n, o, g, d, q, r, h, c, s, t, w, x i
	var j, e, y, z, A, B i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 11021644
	*I(p.Add(a, v(u(l0))+32)) = 11081984
	*I(p.Add(a, u(l0))) = 11081748
	f = l0 + 108
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if b == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, f, k)
		a = m.M
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, f, l)
		a = m.M
		n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < n {
		} else {
			o = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, o)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	g = l0 + 96
	d = *I(p.Add(a, v(u(l0))+100))
	if d == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46564(m, g, q)
		a = m.M
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46564(m, g, r)
		a = m.M
		Fn46582(m, d+16)
		a = m.M
		Fn9018(m, d, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+60)) = 11021644
	h = l0 + 76
	c = *I(p.Add(a, v(u(l0))+80))
	if c == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46572(m, h, s)
		a = m.M
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46572(m, h, t)
		a = m.M
		w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < w {
		} else {
			x = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, x)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	j = l0 + 64
	e = *I(p.Add(a, v(u(l0))+68))
	if e == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46564(m, j, y)
		a = m.M
		z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46564(m, j, z)
		a = m.M
		Fn46582(m, e+16)
		a = m.M
		Fn9018(m, e, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11082344
	*I(p.Add(a, u(l0))) = 11082216
	A = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, B)
		a = m.M
	}
	return l0
}
func Fn50689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _, _ = g, l, A, C
	e = m.G0
	b = e - 160
	m.G0 = b
	c = Fn15194(m, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = c + 8
	g = Fn29411(m, d, 100093)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn50688(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn41845(m, d, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
d:
	Fn29412(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = Fn15197(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 160
	return
a:
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn15197(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
b:
	return
c:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn50757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _, _ = g, l, A, C
	e = m.G0
	b = e - 160
	m.G0 = b
	c = Fn15194(m, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = c + 8
	g = Fn29411(m, d, 354720)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn50702(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn41845(m, d, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
d:
	Fn29412(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = Fn15197(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 160
	return
a:
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn15197(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
b:
	return
c:
	o = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn51564(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, b, k, d, f, g, l, n, o i
	var r, s, t, q, h j
	if l0 == l1 {
		e = l0
		goto a
	}
	a = l0 + 8
b:
	if a == l1 {
		e = a
		goto a
	}
	r = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8)))
	s = *J(p.Add(c, base.MemoryEA(m, v(u(a+-8)), 0, 8)))
	if r != s {
		a = a + 8
		goto b
	}
	b = a + -8
c:
	k = b + 16
	if k == l1 {
		n = b
		goto d
	}
	t = *J(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 8)))
	d = b
	f = k
	q = t
e:
	h = *J(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 8)))
	if q == h {
		g = d
		goto f
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(d)), 8, 8))) = h
	g = d + 8
f:
	l = f + 8
	if l != l1 {
		d = g
		f = l
		q = h
		goto e
	}
	n = g
d:
	o = n + 8
g:
	return o
a:
	if e == l1 {
		o = l1
		goto g
	}
	b = e
	goto c
}
func Fn51891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, g, c, o, d, q, r, s j
	var t, k, w, x, y, f, l, n, z i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(e) < v(b) {
		d = e
		goto a
	}
	g = 1
	if b == 0 {
		goto b
	}
	c = j(v(b+g)>>(uint(g)%64)) + b
c:
	if v(c) <= v(b) {
		d = e
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = 24
	w = Fn17634(m, l2, t, base.I32_wrap_i64(b)*k, base.I32_wrap_i64(c)*k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	*J(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(l0))+16)) = w
	o = *J(p.Add(a, u(l0)))
	d = o
a:
	*J(p.Add(a, u(l0))) = d + 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = y + base.I32_wrap_i64(d)*24
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = q
	l = 16
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 8))) = r
	n = 8
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 8))) = s
	z = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))) = h(z)
	return l0
b:
	c = 16
	goto c
d:
	return 0
}
func Fn52065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, j, d, k, l, n, e, c, o, f, q, r, s i
	b = 0
	if l1 == b {
		d = b
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18399600, 4)))
	h = Fn52209(m, g, l1, l4&16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = h
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = d
	if l2 == 0 {
		e = b
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18399600, 4)))
	l = Fn52209(m, k, l2, l4&16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
c:
	c = 0
	*I(p.Add(a, v(u(l0))+120)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	f = Fn52077(m, l0, -1, l3, 2, 0, c, l4|4, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(l0))+124))
	Fn9058(m, r)
	a = m.M
	s = *I(p.Add(a, v(u(l0))+128))
	Fn9058(m, s)
	a = m.M
d:
	return base.B2i32(f != 0)
a:
	return 0
}
func Fn52211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, c, y, z, A, C, D, f, n, d, E, o, F, g, h i
	var j, q, r, G, H, J, K, e, s, L, t, N, O, l i
	_ = H
	w = 0
	x = m.G0
	c = x - 144
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14844652, 4)))
	z = Fn9219(m, l0, y&l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		l = w
		goto b
	}
	C = m.G1
	D = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+496)), 0, 4))) = f
	n = -1
	if l2&24 == 0 {
		l = n
		goto b
	}
	d = c + 16
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	o = f + -120
	if 89 < u(o) {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 11141184, 4)))
	g = d
	h = F
	j = 127
f:
	if j == 0 {
		goto g
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		g = g + r
		h = h + r
		j = j + -1
		goto f
	}
c:
	J = i(*B(p.Add(a, u(d))))
	if J == 0 {
		goto h
	}
	K = Fn9471(m, d, 276951)
	a = m.M
	if K != 0 {
		goto d
	}
h:
	e = 0
i:
	s = d + e
	if 127 == e {
		goto j
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[28]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(L)
	t = e + 1
	if t != 14 {
		e = t
		goto i
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 21, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = n
b:
	m.G0 = c + 144
	return l
a:
	return 0
e:
	H = Fn9475(m, f, d, 128)
	a = m.M
	goto c
g:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(G)
	goto c
j:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(N)
	goto d
}
func Fn52220(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64 {
	a := m.M
	var z, c, A, f, l, C, r, D, E, g, F, G, d, H, s, K i
	var h, n, o, t, w, L, N, O, P, e, x, Q, y, R, S i
	var T, q j
	_ = N
	z = m.G0
	c = z - 144
	m.G0 = c
	A = m.G0
	f = A - 16
	m.G0 = f
	l = Fn9131(m, l0, l1, l2&255, f+8)
	a = m.M
	if l == 0 {
		goto e
	}
	C = m.G1
	if l == 76 {
		goto f
	}
	r = l
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+28)), 0, 4))) = r
	q = -1
h:
	m.G0 = f + 16
	if q != -1 {
		goto a
	}
	D = m.G1
	E = m.G4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+496)), 0, 4))) = g
	if l3&16 == 0 {
		goto a
	}
	F = Fn52187(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = c + 16
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(H)
	s = g + -120
	if 89 < u(s) {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11141184, 4)))
	h = d
	n = K
	o = 127
j:
	if o == 0 {
		goto k
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		h = h + w
		n = n + w
		o = o + -1
		goto j
	}
c:
	O = i(*B(p.Add(a, u(d))))
	if O == 0 {
		goto l
	}
	P = Fn9471(m, d, 276951)
	a = m.M
	if P != 0 {
		goto d
	}
l:
	e = 0
m:
	x = d + e
	if 127 == e {
		goto n
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[28]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(Q)
	y = e + 1
	if y != 14 {
		e = y
		goto m
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = F
	Fn52178(m, 33, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
a:
	m.G0 = c + 144
	return q
e:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	q = T
	goto h
f:
	r = 70
	goto g
b:
	return 0
i:
	N = Fn9475(m, g, d, 128)
	a = m.M
	goto c
k:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(L)
	goto c
n:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	goto d
}
func Fn52431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, s, t, w, o, x, y i
	var q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = t
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	w = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if o == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = o
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
	q = d
	r = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	*I(p.Add(a, u(l0))) = q
	return
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto g
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(k) < u(j)) {
		q = c
		r = 0
		goto f
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto b
	}
	goto h
d:
	return
}
func Fn52444(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, e, f, g, c, d, h, o, q, r, s, t, j, w i
	var x, y, z, A, k i
	_ = y
	l = m.G0
	b = l - 16
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == g {
		goto a
	}
	c = f
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = d + 24
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = Fn52424(m, h, b+12, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if t < 0 {
		goto d
	}
	j = h
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = c + 4
	if k != g {
		c = k
		goto c
	}
a:
	m.G0 = b + 16
	return l0
b:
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
d:
	j = s
	goto e
f:
	return 0
}
func Fn52512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s i
	_ = q
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 121)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = Fn52538(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	n = *I(p.Add(a, k[29]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	return h
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
}
func Fn52515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s i
	_ = q
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 181)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = Fn52540(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	n = *I(p.Add(a, k[29]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	return h
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
}
func Fn52584(m *base.Module, l0 int32) {
	a := m.M
	var l, c, f, d, g, n, e, o, q, j, k i
	l = m.G0
	c = l - 16
	m.G0 = c
	f = l0 + 106
	d = 0
b:
	g = Fn9460(m, f, c+12, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if 255 < u(g) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d != 0 {
		goto d
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o&255 != 46 {
		goto a
	}
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+172+d)), 0, 1))) = b(g)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	j = d + 1
	if j != 3 {
		f = e + base.B2i32(q == 46)
		d = j
		goto b
	}
e:
	m.G0 = c + 16
	return
a:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 174, 1))) = b(k)
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 2))) = h(k)
	goto e
c:
	return
}
func Fn52678(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11147672
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if e == 0 {
	} else {
		Fn9058(m, e)
		a = m.M
		*I(p.Add(a, v(u(l0))+164)) = 0
	}
	b = *I(p.Add(a, v(u(l0))+144))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+148)) = b
		f = *I(p.Add(a, v(u(l0))+152))
		Fn9018(m, b, f-b)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+132))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+136)) = c
		g = *I(p.Add(a, v(u(l0))+140))
		Fn9018(m, c, g-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(l0))+120))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+124)) = d
		h = *I(p.Add(a, v(u(l0))+128))
		Fn9018(m, d, h-d)
		a = m.M
	}
	return l0
}
func Fn52906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, c, j, k, d, l, n, o, q, e, r, s, f, t i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if c != 0 {
		d = c
		goto c
	}
b:
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	d = k
c:
	l = Fn52798(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if h != q {
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+504))
	if l1 == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4)))
	if u(s) < 2 {
		f = 1
		goto f
	}
e:
	f = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = f
	return
d:
	Fn58989(m, 1463644, 518332, 10303)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53164(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	c = m.G0
	b = Fn9055(m, 24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Fn53993(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn54462(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return b
c:
	d = Fn9036(m, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(y)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53361(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, w, x, y, z, d, b, g, e, h, j, k, A, c i
	var l, f, n, o, q, B i
	r = m.G0
	Fn53150(m, l0+88)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if t == 0 {
		goto b
	}
	Fn58989(m, 1088186, 512239, 672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = d
	Fn9058(m, d)
	a = m.M
e:
	b = l0 + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g == 0 {
		goto f
	}
	e = g
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9018(m, e, 16)
	a = m.M
	if h != 0 {
		e = h
		goto g
	}
f:
	j = *I(p.Add(a, u(b)))
	k = 0
	*I(p.Add(a, u(b))) = k
	if j == k {
		goto h
	}
	A = *I(p.Add(a, v(u(b))+4))
	Fn9018(m, j, A<<2)
	a = m.M
h:
	c = l0 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l == 0 {
		goto i
	}
	f = l
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, f, 16)
	a = m.M
	if n != 0 {
		f = n
		goto j
	}
i:
	o = *I(p.Add(a, u(c)))
	q = 0
	*I(p.Add(a, u(c))) = q
	if o == q {
		goto k
	}
	B = *I(p.Add(a, v(u(c))+4))
	Fn9018(m, o, B<<2)
	a = m.M
k:
	return l0
a:
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4)))))
	if x == 0 {
		goto d
	}
	Fn58989(m, 1087790, 512239, 673)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
l:
	return 0
}
func Fn53410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, h, D, q, d, b, e, r, E, j, F, s, t, f, g, G i
	var n, H, w, c, J, k, x, y, z, l, K, L, N, A, o i
	C = m.G0
	h = C - 16
	m.G0 = h
	if l1 != 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	k = D
b:
	x = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 4)))
	if y == z {
		o = x
		goto c
	}
	l = y
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 1))))
	if K != 0 {
		goto d
	}
	L = Fn53386(m, l0, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	if L != 0 {
		goto d
	}
	o = 0
c:
	m.G0 = h + 16
	return o
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = l1
	q = l0 + 4
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	r = base.I32_popcnt(b)
	if 1 < u(r) {
		goto j
	}
	j = (b + -1) & e
e:
	F = *I(p.Add(a, u(q)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F+j<<2)), 0, 4)))
	if s == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		c = d
		goto a
	}
	f = t
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if e == g {
		goto l
	}
	if 1 < u(r) {
		goto m
	}
	n = g & (b + -1)
f:
	if n != j {
		c = d
		goto a
	}
n:
	w = *I(p.Add(a, u(f)))
	if w != 0 {
		f = w
		goto k
	}
	c = d
a:
	if c == 0 {
		k = 0
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = J
	goto b
j:
	if u(e) < u(b) {
		j = e
		goto e
	}
	E = base.I32_rem_u_s(e, b)
	j = E
	goto e
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if H != e {
		goto n
	}
	c = f
	goto a
m:
	if u(g) < u(b) {
		n = g
		goto f
	}
	G = base.I32_rem_u_s(g, b)
	n = G
	goto f
o:
	o = x
	goto c
d:
	A = l + 96
	if A != z {
		l = A
		goto h
	}
	goto o
i:
	return 0
}
func Fn53415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_ = n
	b = m.G0
	c = Fn9055(m, 160)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = Fn53352(m, c, f, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return h
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53526(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, c, h, k, l, n, o, q, r, s, t, w i
	var x j
	_ = h
	d = m.G0
	a = d - 16
	m.G0 = a
	Fn53197(m, a, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	g = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if g < 0 {
		goto b
	}
	c = a
c:
	h = Fn57587(m, c, 0, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	r = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	s = i(*S(p.Add(b, v(u(a))+11)))
	if -1 < s {
		goto e
	}
	t = *I(p.Add(b, u(a)))
	w = *I(p.Add(b, v(u(a))+8))
	Fn9018(m, t, w&2147483647)
	b = m.M
e:
	m.G0 = a + 16
	return base.B2i32(r == 6)
a:
	return 0
d:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 11, 1))))
	if -1 < n {
		goto f
	}
	o = *I(p.Add(b, u(a)))
	q = *I(p.Add(b, v(u(a))+8))
	Fn9018(m, o, q&2147483647)
	b = m.M
f:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
b:
	c = f
	goto c
}
func Fn54126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, h, k, b, l, n, o, q, r, s, t, w i
	var x j
	_ = n
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 11153744, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 375309)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn27220(m, h, b, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, u(b)))
	Fn9058(m, w)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(b)))
	Fn9058(m, s)
	a = m.M
d:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
e:
	return
a:
	goto e
}
func Fn54447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, l, n, f, g, h, j, o, q, r, s, b i
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	d = 8
	e = (c<<(uint(d)%32) | i(u(c)>>(uint(d)%32))) & 65535
	if u(e) < 38 {
		b = 0
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(n+-8) < u(e) {
		b = l
		goto a
	}
	if l1 == 0 {
		goto b
	}
	f = 24
	g = 65280
	h = 8
	j = l2<<(uint(f)%32) | l2&g<<(uint(h)%32) | (i(u(l2)>>(uint(h)%32))&g | i(u(l2)>>(uint(f)%32)))
	*I(p.Add(a, u(l0))) = j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, k[30]))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+(q+-1)&l0)), 0, 4))) = j
	Fn57774(m, l0, 4, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
d:
	b = 1
a:
	return b
b:
	Fn57541(m, l0, l2, 4, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
c:
	return 0
}
func Fn54518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, q, c, r, j, d, s, k, t, w, l, e, n, x, f i
	var o, y i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = h
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = 20
	d = q + r*j
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(s)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = k + t + -20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, u(d))) = w - k + j
	l = c + 16
	if u(l) < u(h+g<<4) {
		c = l
		goto c
	}
b:
	e = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	f = n
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn59057(m, e, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto e
	}
d:
	return
a:
	return
}
func Fn54621(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, d, e, f, l, k, n, g, h, o, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == j {
		g = c
	} else {
		d = c
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if e == 0 {
			} else {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
				if f == 0 {
				} else {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 4)))
					Fn9058(m, f-l)
					a = m.M
				}
				Fn9058(m, e)
				a = m.M
			}
			k = d + 4
			if k != j {
				d = k
				continue
			}
			break
			break
		}
		n = *I(p.Add(a, u(l0)))
		g = n
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	if h == 0 {
		b = g
	} else {
		Fn9058(m, h)
		a = m.M
		o = *I(p.Add(a, u(l0)))
		b = o
	}
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = b
		Fn9058(m, b)
		a = m.M
	}
	return l0
}
func Fn54664(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, c i
	d = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = Fn9471(m, b, 327198)
	a = m.M
	if e == 0 {
		c = d
	} else {
		f = Fn9471(m, b, 327167)
		a = m.M
		if f == 0 {
			c = d
		} else {
			g = Fn9471(m, b, 327182)
			a = m.M
			if g == 0 {
				c = d
			} else {
				h = Fn9471(m, b, 327216)
				a = m.M
				if h == 0 {
					c = d
				} else {
					j = Fn9471(m, b, 327255)
					a = m.M
					if j == 0 {
						c = d
					} else {
						k = Fn9471(m, b, 327272)
						a = m.M
						if k == 0 {
							c = d
						} else {
							l = Fn9471(m, b, 327289)
							a = m.M
							if l == 0 {
								c = d
							} else {
								n = Fn9471(m, b, 327235)
								a = m.M
								if n == 0 {
									c = d
								} else {
									o = Fn9471(m, b, 325131)
									a = m.M
									c = base.B2i32(o == 0)
								}
							}
						}
					}
				}
			}
		}
	}
	return c
}
func Fn54668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	o := m.M
	var k, f, g, c, d, e, a, b, l, h i
	var n, q j
	k = -1
	if l2 == 0 {
		h = k
		goto a
	}
	if l1 < l2 {
		goto c
	}
	a = l1
	b = l2
d:
	if a != b {
		goto b
	}
	if l2 <= a {
		goto b
	}
	q = *J(p.Add(o, base.MemoryEA(m, v(u(l0+b<<4)), 0, 8)))
	if l3 != q {
		goto e
	}
	return b
a:
	return h
c:
	f = l1
	g = l2
f:
	c = (g + f) >> 1
	n = *J(p.Add(o, base.MemoryEA(m, v(u(l0+c<<4)), 0, 8)))
	if v(l3) <= v(n) {
		goto g
	}
	d = c + 1
	e = g
h:
	if d < e {
		f = d
		g = e
		goto f
	}
	a = d
	b = e
	goto d
g:
	if !(v(l3) < v(n)) {
		return c
	}
	d = f
	e = c + -1
	goto h
b:
	if a != 0 {
		goto i
	}
	l = -1
j:
	h = l
	goto a
e:
	if b == 0 {
		h = k
		goto a
	}
	goto b
i:
	l = 0 - a
	goto j
}
func Fn54699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, g, d, h, j, k, l, n, o i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = Fn54698(m, l0, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	*I(p.Add(a, u(b))) = c
	d = Fn9424(m, l1, 173022, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d <= 0 {
		goto b
	}
	j = Fn9478(m, c)
	a = m.M
	k = *I(p.Add(a, v(u(l0))+24))
	l = Fn9478(m, k)
	a = m.M
	if j+l+1 != d {
		goto c
	}
	Fn9058(m, c)
	a = m.M
	m.G0 = b + 16
	return
a:
	return
c:
	Fn58989(m, 1428317, 511730, 166)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1083524, 511730, 164)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54857(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, c, d, e, b, n, f, g, h i
	_ = j
	j = Fn54858(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, l)
	a = m.M
	c = 0
	*I(p.Add(a, u(l0))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == c {
	} else {
		Fn9058(m, d)
		a = m.M
		e = 0
		*I(p.Add(a, v(u(l0))+4)) = e
		*I(p.Add(a, v(u(l0))+56)) = e
	}
	b = *I(p.Add(a, v(u(l0))+48))
	if b == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
		Fn9058(m, b-n)
		a = m.M
	}
	f = 0
	*I(p.Add(a, v(u(l0))+48)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if g == f {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(l0))+208)) = 0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if h == 0 {
	} else {
		Fn9058(m, h)
		a = m.M
		*I(p.Add(a, v(u(l0))+212)) = 0
	}
	return
}
func Fn54984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, c, d, k, l j
	var n, o, q, e, r, s, f, t i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if g != 33488896 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	h = *J(p.Add(a, v(u(l0))+32))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = 2043
	d = base.I64_div_u_s(b, c)
	n = Fn55069(m, l0+88, 0, h, base.I32_wrap_i64(d), (b-d*c)<<14+16384, 33488896)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
b:
	Fn58989(m, 749568, 515876, 342)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *J(p.Add(a, v(u(l0))+32))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	l = j(*U(p.Add(a, v(u(l0))+64)))
	e = Fn55069(m, l0+88, 0, k, q, l, 33488896)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 10 {
		f = e
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, v(u(l0))+120)) = s + 1
	f = 10
d:
	return f
a:
	return 0
}
func Fn55249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, b, l, n, f, c, o, q, r i
	var g, h j
	d = 0
	k = m.G0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = d
	e = 0
	b = Fn59055(m, e, 1024, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		m.ExcPending = 0
		m.G0 = k
		Fn8954(m)
		a = m.M
		n = m.ExcPending
		if n != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if b == 0 {
		} else {
			f = b + 16
			h = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = h
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
			c = b + 24
			o = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
			*I(p.Add(a, u(f))) = b
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
			r = q + 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(r))
		}
		*I(p.Add(a, u(l0))) = b
		return l0
	}
}
func Fn55607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, k, l, d, e j
	var n, f, o, q, r, s, t, w, b i
	c = 0
	n = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 2))) = h(n)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l2))+12)) = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(l2))+20)) = o
	if l1 == 0 {
		d = c
		e = c
	} else {
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8)))
		l = *J(p.Add(a, v(u(l0))+128))
		d = g<<20 + k
		e = l
	}
	*J(p.Add(a, v(u(l2))+40)) = e
	*J(p.Add(a, v(u(l2))+32)) = d
	switch f + -2 {
	case 0:
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		r = *I(p.Add(a, v(u(l0))+96))
		b = (q - r) >> 2
	case 1:
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
		b = s
	case 2:
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
		w = *I(p.Add(a, v(u(l0))+312))
		b = (t - w) >> 2
	default:
		b = 0
	}
	*I(p.Add(a, v(u(l2))+24)) = b
	return
}
func Fn55624(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var n, c, o, g, q, h, j, f, k, d, l, r, e, s, t i
	n = m.G0
	c = n - 16
	m.G0 = c
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if o&2 == 0 {
		goto a
	}
	g = 0
	q = *I(p.Add(a, u(l1)))
	h = q & 131071
	if h == g {
		k = g
		goto b
	}
	j = 0
c:
	f = j + 1
	if u(i(512)<<(uint(f)%32)) < u(h) {
		j = f
		goto c
	}
	k = f
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(k)
	d = 0
	*B(p.Add(a, v(u(c))+12)) = b(d)
	*I(p.Add(a, v(u(c))+8)) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = l
	Fn54931(m, d, l, c+4, l2, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	return
a:
	e = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn54931(m, e, s, e, l2, e, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto e
	}
d:
	return
}
func Fn56193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y, z j
	_ = n
	b = m.G0
	c = Fn9055(m, 272)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = Fn58263(m, c, f, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return h
b:
	d = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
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
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	n = Fn9042(m, i(y))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Fn9045(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, e, b, o, f, q, c, g, d, r, h, s, t, j, k i
	if l2 != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+l1*24)), 8, 1))))
	if n == 8 {
		goto b
	}
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if e == 0 {
		goto d
	}
	b = e
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	f = o & 1023
	if f == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	c = q
	g = f
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = r & 8192
	if l2 == 0 {
		goto h
	}
	if h == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if s == l1 {
		goto b
	}
a:
	j = g + -1
	if j != 0 {
		c = c + 12
		g = j
		goto g
	}
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
	if k != 0 {
		b = k
		goto e
	}
d:
	return 0
b:
	return 1
h:
	if h != 0 {
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))))
	if l1 == t&1023 {
		goto b
	}
	goto a
	goto a
}
func Fn56452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, e, n, f, b, g, h, o i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	if u(l1) <= u((j-c)>>3) {
		goto a
	}
	if 536870912 <= u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	d = Fn55240(m, l0, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = d + (k - c)
	n = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	b = n - f
	g = e - b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, g, f, b)
d:
	*I(p.Add(a, v(u(l0))+8)) = d + l1<<3
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g
	if h == 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
a:
	return
c:
	Fn55794(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn56705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, d, l, e, c, f, g, h, n, o, q i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 184, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	d = 8
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 1))))
	e = k<<(uint(d)%32) | l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	c = *I(p.Add(a, v(u(b))+39))
	f = 24
	g = 65280
	h = c<<(uint(f)%32) | c&g<<(uint(d)%32) | (i(u(c)>>(uint(d)%32))&g | i(u(c)>>(uint(f)%32)))
	*I(p.Add(a, u(l0))) = h
	if h == -1 {
		goto b
	}
	if u(e) <= 37 {
		goto c
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if !(u((n+-1)&(b+39)) <= 37) {
		return
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, t, c, h, w, x, b, y, z, j, A, C, k, d i
	var D, e, E, F, l, G, n, J, o, f, q, K, L i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	Fn56650(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s + l1<<4
	h = Fn56781(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	if h != 10 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4)))
	if x == 0 {
		goto b
	}
	b = 1
d:
	if b&3 != 0 {
		goto e
	}
	y = *I(p.Add(a, u(l0)))
	Fn56650(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	j = Fn56782(m, l0, c, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = j
	if j != 10 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+1168))
	if C != 0 {
		b = b + 1
		goto d
	}
b:
	k = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		f = e
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if E&4 == 0 {
		f = e
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	l = F + e*12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 2))))
	if J&4095 != 0 {
		goto f
	}
	o = n & 32767
g:
	f = o
c:
	q = D + f<<2 + 12
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = K | 1073741824
	L = *I(p.Add(a, v(u(l0))+4))
	return L
a:
	return 0
f:
	o = i(u(n) >> 16)
	goto g
}
func Fn56784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, d, w, x, y, z, A, n, C, D, E, F, o, f, q i
	var G, r, K, L, g, N, O, k, P, s, e, l, Q, R, S, T i
	var U j
	_ = D
	t = m.G0
	c = t - 16
	m.G0 = c
	d = c + 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	n = i(u(A)>>1) & 15
	if n != 0 {
		goto b
	}
	U = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = U
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1148, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 184, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = *I(p.Add(a, v(u(l1))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	s = P&131071 + -54
	if u(k) < u(s) {
		goto d
	}
	e = s
e:
	l = l0 + 8
	Fn57543(m, g+46, N+O-k, e, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn57541(m, g+38, e, 4, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn57541(m, g+42, -1, 4, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+1168))
	*I(p.Add(a, v(u(l0))+1168)) = T - e
	m.G0 = c + 16
	return
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = C&-131072 | i(512)<<(uint(n)%32)&130048
	D = 0
	E = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	F = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	o = (E | F<<16) & 131071
	if o != 0 {
		goto f
	}
	f = 147456
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(f)
	q = c + 14
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	r = 16
	K = i(u(G<<(uint(r)%32)&16515072|f) >> (uint(r) % 32))
	*B(p.Add(a, u(q))) = b(K)
	goto c
f:
	f = o | 131072
	goto g
d:
	e = k
	goto e
a:
	return
}
func Fn57045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, d, e, f, k, g, h, l, n, o, q, r, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = j + (b - c)
	if b == c {
	} else {
		e = b
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
			g = 4
			h = e + g
			if h != c {
				e = h
				f = f + g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = l
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, v(u(l1))+8)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l1))+12)) = q
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = s
	return
}
func Fn57297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, c, n, o, d, q, r, s, t, e, w, x, f i
	var g, y, z, A, h i
	_ = z
	j = m.G0
	b = j - 160
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if l < 0 {
		goto b
	}
	c = l0
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto d
	}
	d = l1
e:
	q = Fn57603(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		h = 10
		goto f
	}
	s = *I(p.Add(a, u(l0)))
	t = i(*S(p.Add(a, v(u(l0))+11)))
	if t < 0 {
		goto g
	}
	e = l0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	w = *I(p.Add(a, u(l1)))
	x = i(*S(p.Add(a, v(u(l1))+11)))
	if x < 0 {
		goto i
	}
	f = l1
j:
	*I(p.Add(a, u(b))) = f
	g = Fn53500(m, b+8, 1, l2, b+4, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	z = Fn59015(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 11
f:
	m.G0 = b + 160
	return h
b:
	c = k
	goto c
d:
	d = n
	goto e
a:
	return 0
g:
	e = s
	goto h
i:
	f = w
	goto j
}
func Fn57583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, o, q, b, f, g, h, j, r, c, d, s, t i
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14862272, 4)))
	if u(l) <= u(l1) {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	e = n ^ 1
	if u(e) <= u(l1) {
		goto d
	}
	o = 0
	q = *I(p.Add(a, k[33]))
	c = o
	d = q
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	return c
e:
	Fn58989(m, 110470, 515009, 1527)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 110442, 515009, 1505)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = l1 - e
	f = *I(p.Add(a, k[31]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	if u(b) < u(g) {
		c = b
		d = f
		goto a
	}
	h = b - g
	j = *I(p.Add(a, k[32]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	if u(r) <= u(h) {
		goto e
	}
	c = h
	d = j
	goto a
b:
	return 0
}
func Fn57641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, d, b, l, n, o, q, r, s, t, c, w, x i
	var y, z, A, C, D, E, e, F i
	_ = h
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18424756, 4)))
	if l0 == g {
		e = f
		goto a
	}
	h = 0
	j = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	d = j ^ 1
	b = *I(p.Add(a, k[31]))
	if l0 != b {
		goto b
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	o = *I(p.Add(a, v(u(b))+44))
	q = base.I32_div_s(n-o, i(112))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	s = base.I32_div_u_s(q, r)
	t = base.I32_div_u_s(l, s)
	return t + d
c:
	Fn58989(m, 144089, 515009, 6475)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return e
b:
	c = *I(p.Add(a, k[32]))
	if l0 != c {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	z = *I(p.Add(a, v(u(c))+44))
	A = base.I32_div_s(y-z, i(112))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	D = base.I32_div_u_s(A, C)
	E = base.I32_div_u_s(x, D)
	e = w + d + E
	goto a
d:
	return 0
}
func Fn57768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, o, e, q, r, f, g, h, c, j, s, k, t, l, w i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	e = 0 - (n<<9 | o<<1)
	if -1 < e {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		goto b
	}
	g = q
c:
	h = d + g
	c = h + e
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	if (r+-1)&l1 == j<<8&16128|s {
		goto e
	}
	k = c + 2
	if u(k) < u(h) {
		c = k
		goto d
	}
a:
	Fn58989(m, 71494, 510303, 2225)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l2 != 0 {
		goto g
	}
	l = 0
h:
	w = j&127 | l
	*B(p.Add(a, u(c))) = b(w)
	return
b:
	g = i(512) << (uint(f) % 32)
	goto c
f:
	return
g:
	l = -128
	goto h
}
func Fn57769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, o, e, q, r, f, g, h, c, j, s, k, t, l, w i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	e = 0 - (n<<9 | o<<1)
	if -1 < e {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		goto b
	}
	g = q
c:
	h = d + g
	c = h + e
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	if (r+-1)&l1 == j<<8&16128|s {
		goto e
	}
	k = c + 2
	if u(k) < u(h) {
		c = k
		goto d
	}
a:
	Fn58989(m, 71494, 510303, 2245)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l2 != 0 {
		goto g
	}
	l = 0
h:
	w = j&191 | l
	*B(p.Add(a, u(c))) = b(w)
	return
b:
	g = i(512) << (uint(f) % 32)
	goto c
f:
	return
g:
	l = 64
	goto h
}
func Fn57808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, g, c, h, d, n, o, e, f, b, q, r, s, t, w i
	var x j
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	x = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(h)+48) <= v(x) {
		e = c
		f = h
		goto b
	}
	d = Fn59052(m, g, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		b = k
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = o
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 48
	b = e + f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	*I(p.Add(a, v(u(b))+36)) = l0
	*I(p.Add(a, u(b))) = 21
	Fn57792(m, 0, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn57792(m, 0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if s^t == 0 {
		goto d
	}
	Fn58989(m, 1460242, 506371, 1475)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	return b
}
func Fn57977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, l, f, b, g, h, c, d, n, j, o, q i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = k & 131071
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l1&(0-e) != l {
		Fn58989(m, 254470, 504628, 587)
		a = m.M
		q = m.ExcPending
		if q != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *I(p.Add(a, v(u(l0))+36))
		if f != 0 {
			b = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
			if u(b) < 32769 {
				g = 2097152
			} else {
				g = 4194304
			}
			if u(b) < 16385 {
				h = 1048576
			} else {
				h = g
			}
			c = base.I32_div_u_s(h, b)
			d = 1
			n = base.I32_div_u_s((e+-1)&l1, c)
			j = base.I32_rem_u_s(l1, c)
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+(i(u(c<<(uint(d)%32)+7)>>3)+24)*n+i(u(j)>>2))), 174, 1))))
			return i(u(o)>>(uint(j<<(uint(d)%32)&6)%32)) & d
		}
		return 1
	}
}
func Fn58108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l, n i
	var c, o j
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if e&-3 == 0 {
		goto b
	}
	Fn58989(m, 891264, 511683, 2703)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18406892, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	Fn58611(m, h, g, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+244)) = 2
	*I(p.Add(a, v(u(b))+20)) = 2711
	*I(p.Add(a, v(u(b))+16)) = 511683
	o = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = o
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, l, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn58358(m *base.Module, l0 int32, l1 int32) {
	var g u
	a := m.M
	var k, b, l, f, c, e, n, o, q, r i
	var d, s j
	_, _ = l, r
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	l = base.AtomicFence(m)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if f < 1 {
		goto a
	}
	s = j(v(d) >> 32)
	c = f
b:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(c), base.Ui32(c+-1)))
	if e == c {
		goto c
	}
	if 0 < e {
		c = e
		goto b
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	Fn58609(m, l0, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
e:
	m.G0 = b + 16
	return
c:
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 50, 2))) = h(s)
	*I(p.Add(a, v(u(l0))+40)) = base.I32_wrap_i64(d)
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+376)), 0, 4)))
	r = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(q)))
	goto e
d:
	return
}
func Fn58424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var c, n, o, q, r, s, t, w j
	var E, f, F, g, G, x, J, y, K, z, L, h, N, e, k, O i
	var P, A, C, Q, l, D, d i
	c = l3
	n = j(v(c) >> 32)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 49, 1))))
	if F&128 != 0 {
		goto c
	}
	g = -3
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	x = i(u(G)>>10) & 1023
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if J&64 == 0 {
		goto e
	}
	y = -1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	z = K & 1023
	if z == 0 {
		l = y
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	h = 24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	e = N
	k = 0
f:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 2))))
	if O&4095 != 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if P != L+g*h+x*h+l2*h {
		goto b
	}
	D = k
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E+D*20)), 0, 4)))
	if l2 != 1 {
		goto h
	}
	o = c
	q = j(v(c) >> 8)
	r = j(v(c) >> 16)
	s = j(v(c) >> 24)
	t = j(v(c) >> 40)
	w = n
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(o)
	*B(p.Add(a, v(u(d))+4)) = b(q)
	*B(p.Add(a, v(u(d))+3)) = b(r)
	*B(p.Add(a, v(u(d))+2)) = b(s)
	*B(p.Add(a, v(u(d))+1)) = b(w)
	*B(p.Add(a, u(d))) = b(t)
	return
c:
	g = -2
	goto d
a:
	D = l
	goto g
e:
	C = 0
	Q = Fn54283(m, l1, x+l2+g, C, C)
	a = m.M
	l = Q
	goto a
b:
	A = k + 1
	if z != A {
		e = e + 12
		k = A
		goto f
	}
	l = y
	goto a
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(c)
	o = j(v(c) >> 8)
	q = j(v(c) >> 16)
	r = j(v(c) >> 24)
	s = n
	t = j(v(c) >> 48)
	w = j(v(c) >> 40)
	goto i
}
func Fn58719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, e, n, f, b, g, h, o i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	if u(l1) <= u((j-c)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	d = Fn58720(m, l0, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = d + (k - c)
	n = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	b = n - f
	g = e - b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, g, f, b)
d:
	*I(p.Add(a, v(u(l0))+8)) = d + l1<<2
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g
	if h == 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
a:
	return
c:
	Fn58721(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn58738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, f, t, w, c, k, l, d, n, o, q, r, s, e, x, y i
	var g i
	j = 0
	f = l0 + 2
	if u(l1) < u(f) {
		g = j
	} else {
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
		c = t<<8 | w
		k = f + c
		if u(l1) < u(k) {
			g = j
		} else {
			if l2 == 0 {
			} else {
				l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 42, 1))))
				d = 8
				n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 43, 1))))
				o = l<<(uint(d)%32) | n
				q = l2 + o
				r = q + 2
				s = r + c
				*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))) = b(n)
				*B(p.Add(a, u(s))) = b(l)
				e = c + o + 4
				x = e<<(uint(d)%32) | i(u(e&65280)>>(uint(d)%32))
				*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(x)
				*B(p.Add(a, v(u(l2))+43)) = b(e)
				y = i(u(e) >> (uint(d) % 32))
				*B(p.Add(a, v(u(l2))+42)) = b(y)
				if c == 0 {
				} else {
					base.MemoryCopy(m, r, f, c)
				}
			}
			g = k
		}
	}
	return g
}
func Fn58817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, e, n, f, b, g, h, o i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	if u(l1) <= u((j-c)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	d = Fn58818(m, l0, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = d + (k - c)
	n = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	b = n - f
	g = e - b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, g, f, b)
d:
	*I(p.Add(a, v(u(l0))+8)) = d + l1<<2
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g
	if h == 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
a:
	return
c:
	Fn58819(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn58848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, e, n, f, b, g, h, o i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	if u(l1) <= u((j-c)>>2) {
		goto a
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	d = Fn53492(m, l0, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = d + (k - c)
	n = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	b = n - f
	g = e - b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, g, f, b)
d:
	*I(p.Add(a, v(u(l0))+8)) = d + l1<<2
	*I(p.Add(a, v(u(l0))+4)) = e
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = g
	if h == 0 {
		goto a
	}
	Fn9058(m, h)
	a = m.M
a:
	return
c:
	Fn53493(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn59252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, c, q, e, d, f, g, r, k, l, s, t i
	var w j
	_ = s
	n = m.G0
	b = n - 16
	m.G0 = b
	o = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(o)
	*I(p.Add(a, u(l0))) = 11515044
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != 0 {
		goto a
	}
	e = 0
b:
	k = e
	l = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	*I(p.Add(a, v(u(b))+8)) = k
	w = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = w
	s = Fn60384(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.G0 = b + 16
	return l0
e:
	d = c + 2
	f = 0
f:
	g = f + 1
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if r != 0 {
		d = d + 2
		f = g
		goto f
	}
	k = c
	l = g
	goto c
a:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if q != 0 {
		goto e
	}
	e = c
	goto b
d:
	return 0
}
func Fn59263(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_ = h
	c = m.G0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525548), 4)))))
	if d == 2 {
		goto b
	}
	e = Fn60174(m, 18525548)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn60392(m, 360)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = Fn59273(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18525544, 4))) = b
	Fn60173(m, 18526348)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526056, 4))) = 24378
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18526372), 4)))))
	Fn8040(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn60175(m, 18525548)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18525544, 4)))
	return w
a:
	return 0
d:
	l = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn59455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, Q, j, k, l, z, e, A, n, R, o, C, D, E, S, q i
	var f, r, g, F, s, T, t, G, H, J, U, w, h, K, L, b i
	var V, c, W, X, Y, N, O, P, Z, d, x i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == l2 {
		r = 42
		goto f
	}
	Q = *I(p.Add(a, u(l1)))
	j = Q + l2
	k = l2 ^ -1 + y
h:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if k == 0 {
		goto i
	}
	z = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 0 {
		goto j
	}
	f = 0
b:
	if f&1 != 0 {
		j = j + 1
		k = k + z
		goto h
	}
	x = z
g:
	return x
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != 0 {
		goto k
	}
	h = 0
c:
	switch h {
	default:
	case 1:
		x = 0
		goto g
	case 2:
		goto l
	case 3:
		goto m
	}
	x = -1
	goto g
i:
	r = l | 128
	goto f
j:
	A = i(u(l)>>23)&256 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n < 0 {
		goto n
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if A != R {
		goto o
	}
	o = 1
	C = e + o
	*I(p.Add(a, v(u(l0))+8)) = C
	*I(p.Add(a, v(u(l0))+12)) = n + -1
	if n != 0 {
		q = o
		goto d
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if u(D) < 32 {
		q = o
		goto d
	}
	f = D&1 ^ 3
	goto b
d:
	f = q
	goto b
n:
	S = Fn59461(m, l0, e, A)
	a = m.M
	q = S
	goto d
o:
	E = 0
	*I(p.Add(a, v(u(l0))+8)) = E
	f = E
	goto b
l:
	K = *I(p.Add(a, v(u(l0))+8))
	L = 1
	b = K + L
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	c = i(u(V) >> (uint(L) % 32))
	if 80 < c {
		goto p
	}
	d = c + -16
a:
	return d
m:
	return 1
k:
	F = i(u(r)>>23)&256 + r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if s < 0 {
		goto q
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if F != T {
		goto r
	}
	t = 1
	G = g + t
	*I(p.Add(a, v(u(l0))+8)) = G
	*I(p.Add(a, v(u(l0))+12)) = s + -1
	if s != 0 {
		w = t
		goto e
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if u(H) < 32 {
		w = t
		goto e
	}
	h = H&1 ^ 3
	goto c
e:
	h = w
	goto c
q:
	U = Fn59461(m, l0, g, F)
	a = m.M
	w = U
	goto e
r:
	J = 0
	*I(p.Add(a, v(u(l0))+8)) = J
	h = J
	goto c
p:
	if !(107 < u(c)) {
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		d = c<<8 | W + -20736
		goto a
	}
	if !(125 < u(c)) {
		X = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		d = c<<16 | X<<8 | Y + -7077888
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	O = i(*B(p.Add(a, v(u(b))+1)))
	P = i(*B(p.Add(a, u(b))))
	if c == 126 {
		d = O<<8 | P<<16 | N
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	d = O<<16 | P<<24 | N<<8 | Z
	goto a
}
func Fn59644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, g, j, k, l, n, o, b, q, r, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))) = h(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))) = h(e)
	f = *I(p.Add(a, v(u(l1))+40))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 2))) = h(f)
	g = *I(p.Add(a, v(u(l1))+56))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))) = h(g)
	j = *I(p.Add(a, v(u(l1))+44))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))) = h(j)
	k = *I(p.Add(a, v(u(l1))+60))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 2))) = h(k)
	l = *I(p.Add(a, v(u(l1))+64))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 2))) = h(l)
	n = *I(p.Add(a, v(u(l1))+68))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 2))) = h(n)
	o = *I(p.Add(a, v(u(l1))+48))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l4
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 2))))
	*H(p.Add(a, v(u(l0))+26)) = h(b)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	*H(p.Add(a, v(u(l0))+28)) = h(q)
	r = *I(p.Add(a, v(u(l1))+52))
	*H(p.Add(a, v(u(l0))+30)) = h(r)
	s = i(u(b)>>3) + -65
	*H(p.Add(a, v(u(l0))+24)) = h(s)
	return
}
func Fn59840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, d, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	_, _ = s, w
	e = m.G0
	b = e - 208
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = 0
	*I(p.Add(a, v(u(b))+36)) = b + 40
	*I(p.Add(a, v(u(b))+4)) = 11206688
	f = Fn59366(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = Fn59367(m, b+4, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = Fn59826(m, l2, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, d, -1, base.B2i32(l3 == 0), l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	w = Fn59370(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = b + 208
	return o
c:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = Fn59370(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
b:
	goto a
}
func Fn60183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, o, q, r, e, f, g, d, s, c, t, h, w, x, j i
	var y, k, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = -4294967296
	*I(p.Add(a, v(u(b))+4)) = 11294632
	o = Fn60184(m, l0, l1, b+4, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < r {
	} else {
		e = *I(p.Add(a, v(u(b))+8))
		*I(p.Add(a, u(b))) = e
		if l2&1 == 0 {
			j = e
		} else {
			f = *I(p.Add(a, u(b)))
			g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
			d = base.I32_extend16_s(g)
			if g&17 != 0 {
				c = 0
			} else {
				if d&2 == 0 {
					s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
					c = s
				} else {
					c = l1 + 6
				}
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			if d < 0 {
				h = t
			} else {
				h = d >> 5
			}
			w = Fn59468(m, c+f<<1, h-f)
			a = m.M
			*I(p.Add(a, u(b))) = (w - c) >> 1
			x = *I(p.Add(a, u(b)))
			j = x
		}
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		k = i(*T(p.Add(a, v(u(l1))+4)))
		if k < 0 {
			l = y
		} else {
			l = k >> 5
		}
		if j == l {
		} else {
			*I(p.Add(a, u(l4))) = 1
		}
	}
	m.G0 = b + 16
	return o
}
func Fn60285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, r, d, e, s, f, t, g, h, b, j, w, x, c i
	var y, l, z, A, C, D i
	_ = C
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if n|o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+20)))
	if q&1 != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = i(*T(p.Add(a, v(u(l1))+4)))
	if d < 0 {
		goto d
	}
	e = d >> 5
e:
	switch e + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	h = -1
i:
	b = h
j:
	if -1 < b {
		goto k
	}
	j = *I(p.Add(a, v(u(l0))+44))
	if j == 0 {
		goto a
	}
	w = Fn60639(m, j, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
		goto a
	}
	if c == 11206224 {
		goto c
	}
	y = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if l == y {
		goto l
	}
	z = *I(p.Add(a, k[34]))
	m.T0[l].(func(*base.Module, i, i))(m, z, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	*J(p.Add(a, v(u(l0))+36)) = 0
	return l0
a:
	return l0
k:
	C = Fn60284(m, l0, b, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	g = Fn60367(m, l1, 0)
	a = m.M
	if 65535 < u(g) {
		h = g
		goto i
	}
	goto h
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d&2 != 0 {
		goto m
	}
	f = s
n:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	b = t
	goto j
d:
	e = r
	goto e
m:
	f = l1 + 6
	goto n
b:
	return 0
l:
	Fn9058(m, c)
	a = m.M
	goto c
}
func Fn60340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, j, e, k, l, n, o, q, b, d, f, r i
	if !(29 < l1) {
		g = 2
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(g)
		return 1
	}
	if 2147483637 < u(l1) {
		goto a
	}
	c = (l1<<1 + 21) & -16
	j = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if e == j {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	l = m.T0[e].(func(*base.Module, i, i) i)(m, k, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	b = l
d:
	if b != 0 {
		d = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
		f = 4
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b + f
		*H(p.Add(a, v(u(l0))+4)) = h(f)
		*I(p.Add(a, v(u(l0))+12)) = i(u(c+-4) >> (uint(d) % 32))
		return d
	}
a:
	r = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	return 0
b:
	o = Fn9055(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto d
	}
c:
	return 0
}
func Fn60592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, b, k, l, c, d i
	var f, n j
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < g {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h < 1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 16
	return 0
a:
	return d
b:
	b = Fn60588(m, l0, 64, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, u(l2)))
	if 0 < l {
		d = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = l1
	*I(p.Add(a, v(u(b))+52)) = 11534668
	*I(p.Add(a, v(u(b))+8)) = 0
	f = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = f
	*J(p.Add(a, v(u(b))+32)) = f
	*J(p.Add(a, v(u(b))+40)) = 1
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+28)) = 1
	n = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))))
	*J(p.Add(a, v(u(b))+80)) = n
	c = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, v(u(b))+64)) = c
	*I(p.Add(a, v(u(b))+48)) = c
	*I(p.Add(a, v(u(b))+68)) = c + 32
	d = b
	goto a
c:
	return 0
}
func Fn60644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, j, c, k, d, e, f, n, l, o, q, r, s, t, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 8
	if b < h {
		goto a
	}
	j = h
b:
	if l1 < 1 {
		goto c
	}
	c = l1
d:
	if b < c {
		goto e
	}
	k = c
f:
	if 0 < b {
		goto g
	}
	d = c
h:
	if 536870911 < d {
		goto i
	}
	e = d
j:
	f = e << 2
	if f != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 11206224
l:
	*I(p.Add(a, v(u(l0))+8)) = e
	return
k:
	n = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if l == n {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	q = m.T0[l].(func(*base.Module, i, i) i)(m, o, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto n
	}
	g = q
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = g
	if g != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 7
	return
a:
	j = b
	goto b
c:
	c = 8
	goto d
e:
	k = b
	goto f
g:
	d = k
	goto h
i:
	e = j
	goto j
m:
	s = Fn9055(m, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto o
	}
n:
	return
}
func Fn60652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, j, c, k, d, e, f, n, l, o, q, r, s, t, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = 8
	if b < h {
		goto a
	}
	j = h
b:
	if l1 < 1 {
		goto c
	}
	c = l1
d:
	if b < c {
		goto e
	}
	k = c
f:
	if 0 < b {
		goto g
	}
	d = c
h:
	if 268435455 < d {
		goto i
	}
	e = d
j:
	f = e << 3
	if f != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 11206224
l:
	*I(p.Add(a, v(u(l0))+8)) = e
	return
k:
	n = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if l == n {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	q = m.T0[l].(func(*base.Module, i, i) i)(m, o, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto n
	}
	g = q
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = g
	if g != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 7
	return
a:
	j = b
	goto b
c:
	c = 8
	goto d
e:
	k = b
	goto f
g:
	d = k
	goto h
i:
	e = j
	goto j
m:
	s = Fn9055(m, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto o
	}
n:
	return
}
func Fn60928(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var x, o, e, q, r, s, h, y, b, g, k, t i
	var c, l, z j
	var w, n f
	var A d
	_ = y
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 224, 8)))
	if c != -1 {
		o = l0 + 16
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if e < 2 {
			k = 0
		} else {
			q = e
			r = 0
			s = e
			for {
				h = i(u(s) >> 1)
				l = *J(p.Add(a, base.MemoryEA(m, v(u(o+h<<4)), 0, 8)))
				y = base.B2i32(v(c) < v(l))
				if v(c) < v(l) {
					b = r
				} else {
					b = h
				}
				if v(c) < v(l) {
					g = h
				} else {
					g = q
				}
				if 1 < g-b {
					q = g
					r = b
					s = b + g
					continue
				}
				break
				break
			}
			k = b
		}
		w = f(0)
		if e <= k {
			n = w
		} else {
			t = o + k<<4
			z = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			if z != c {
				n = w
			} else {
				A = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
				n = base.F32_demote_f64(A)
			}
		}
		return n
	}
	return f(-5)
}
func Fn61049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, l, c, f, g, n, d, o, q, r, s, t, w, b, h i
	var j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 312, 4)))
	if e != 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		c = l
		f = e * 12
		g = 0
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			d = l1 + n
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
			switch o + -1 {
			case 0:
				q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
				b = q
			case 1:
				r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
				b = r
			case 2:
				s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
				t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
				b = s | t<<16
			case 3:
				w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				b = w
			default:
				b = 0
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = b
			h = b + g
			j = f + -12
			if j != 0 {
				c = c + 12
				f = j
				g = h
				continue
			}
			break
			break
		}
		return h
	}
	return 0
}
func Fn61119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, h, x, y, j, c, z, k, d, A, b, l, n, o, q, B i
	var e, r, s, t, f, g i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	j = x
	c = w
	for {
		if c == 0 {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			if u(d) < u(A) {
				b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				*I(p.Add(a, v(u(l1))+8)) = d + 4
				l = 24
				n = 65280
				o = 8
				q = b<<(uint(l)%32) | b&n<<(uint(o)%32) | (i(u(b)>>(uint(o)%32))&n | i(u(b)>>(uint(l)%32)))
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
				q = 0
			}
			*I(p.Add(a, u(l1))) = q
			B = *I(p.Add(a, u(l1)))
			e = 31
			r = B & -2147483648
		} else {
			z = *I(p.Add(a, u(l1)))
			k = c + -1
			e = k
			r = z & (i(1) << (uint(k) % 32))
		}
		*I(p.Add(a, v(u(l1))+4)) = e
		if r != 0 {
			s = 2
		} else {
			s = 0
		}
		t = j + s
		f = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
		if base.I32_extend16_s(f) < 0 {
			break
		}
		j = t + f<<1
		c = e
		continue
		break
	}
	g = l3 - l2
	if g == 0 {
	} else {
		base.MemoryCopy(m, l2, y+f&32767*g, g)
	}
	return
}
func Fn61420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, j, k, l, n, o, q, r, c, s, d, t, w, x, y i
	var e, z, f i
	_, _ = s, t
	if l1 == 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if g != 1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Fn61847(m, l0, l1+40, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = 0
	*B(p.Add(a, v(u(l1))+4)) = b(k)
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if l != 1 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Fn61848(m, l1+40, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = 0
	*B(p.Add(a, v(u(l1))+5)) = b(q)
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c = 1
	s = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(412), 4))), base.Ui32(c)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9208, 4)))
	t = 8
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4)))))
	x = w & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), u(x))
	y = base.AtomicLoad32_8u(m, d, i(0))
	if y != c {
		goto e
	}
	e = 0
	base.AtomicStore32_8(m, d, e, e)
e:
	z = base.AtomicLoad32_8u(m, i(0), i(18565089))
	if z != 1 {
		goto a
	}
	f = 0
	base.AtomicStore32_8(m, f, i(18565089), f)
a:
	return
b:
	return
}
func Fn61613(m *base.Module, l0 int32, l1 int32) int32 {
	var o u
	a := m.M
	var q, c, r, d, h, j, e, f, k, s, g, b, l, t, n, w i
	q = base.AtomicLoad32_8u(m, l0, i(0))
	if q != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	j = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(j))
	e = j
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	k = e
e:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	s = base.I32_rem_u_s(k, c)
	g = r + s*896
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	if b&3 != 0 {
		goto c
	}
	l = b | 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4))), base.Ui32(b), base.Ui32(l)))
	if t != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return g
b:
	return 0
a:
	w = 1
	base.AtomicStore32_8(m, l0, i(0), w)
	goto b
c:
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(n) < u(f) {
		k = n
		goto e
	}
	goto a
	goto a
}
func Fn61622(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, e, f, c, d, g, k, l i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 0 {
	} else {
		j = 0
		e = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
		if e == j {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
			c = f
			for {
				d = 0
				base.AtomicStore32_8(m, c, d, d)
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(d))
				g = c + 36
				if u(g) < u(f+e*36) {
					c = g
					continue
				}
				break
				break
			}
		}
		k = 1
		*B(p.Add(a, u(l0))) = b(k)
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	return l
}
func Fn61680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, r, g, e, s, t, w, x, j, k, f, l, y, n, z i
	var o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(c) < u(r) {
		q = -1
	} else {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
		e = *I(p.Add(a, v(u(l0))+20))
		s = *I(p.Add(a, u(d)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		if t == g {
			f = e
			l = c
		} else {
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if w == 0 {
			} else {
				x = 1
				*B(p.Add(a, u(l2))) = b(x)
			}
			j = c + -1
			*I(p.Add(a, v(u(l0))+24)) = j
			k = e + 1
			*I(p.Add(a, v(u(l0))+20)) = k
			f = k
			l = j
		}
		y = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
		n = l + -2
		*I(p.Add(a, v(u(l0))+24)) = n
		*I(p.Add(a, v(u(l0))+20)) = f + 2
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(y)
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = z + 1
		if n != 0 {
			o = 0
		} else {
			o = l1
		}
		q = o
	}
	return q
}
func Fn61681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, r, g, e, s, t, w, x, j, k, f, l, y, n, z i
	var o, q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(c) < u(r) {
		q = -1
	} else {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
		e = *I(p.Add(a, v(u(l0))+20))
		s = *I(p.Add(a, u(d)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		if t == g {
			f = e
			l = c
		} else {
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if w == 0 {
			} else {
				x = 1
				*B(p.Add(a, u(l2))) = b(x)
			}
			j = c + -1
			*I(p.Add(a, v(u(l0))+24)) = j
			k = e + 1
			*I(p.Add(a, v(u(l0))+20)) = k
			f = k
			l = j
		}
		y = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
		n = l + -2
		*I(p.Add(a, v(u(l0))+24)) = n
		*I(p.Add(a, v(u(l0))+20)) = f + 2
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(y)
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = z + 1
		if n != 0 {
			o = 0
		} else {
			o = l1
		}
		q = o
	}
	return q
}
func Fn61684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, q, g, e, r, s, t, w, h, j, f, k, x, l, y i
	var n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(c) < u(q) {
		o = -1
	} else {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
		e = *I(p.Add(a, v(u(l0))+20))
		r = *I(p.Add(a, u(d)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
		if s == g {
			f = e
			k = c
		} else {
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if t == 0 {
			} else {
				w = 1
				*B(p.Add(a, u(l2))) = b(w)
			}
			h = c + -1
			*I(p.Add(a, v(u(l0))+24)) = h
			j = e + 1
			*I(p.Add(a, v(u(l0))+20)) = j
			f = j
			k = h
		}
		x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		l = k + -4
		*I(p.Add(a, v(u(l0))+24)) = l
		*I(p.Add(a, v(u(l0))+20)) = f + 4
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = x
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = y + 1
		if l != 0 {
			n = 0
		} else {
			n = l1
		}
		o = n
	}
	return o
}
func Fn61685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, q, g, e, r, s, t, w, h, j, f, k, x, l, y i
	var n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(c) < u(q) {
		o = -1
	} else {
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
		e = *I(p.Add(a, v(u(l0))+20))
		r = *I(p.Add(a, u(d)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
		if s == g {
			f = e
			k = c
		} else {
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if t == 0 {
			} else {
				w = 1
				*B(p.Add(a, u(l2))) = b(w)
			}
			h = c + -1
			*I(p.Add(a, v(u(l0))+24)) = h
			j = e + 1
			*I(p.Add(a, v(u(l0))+20)) = j
			f = j
			k = h
		}
		x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		l = k + -4
		*I(p.Add(a, v(u(l0))+24)) = l
		*I(p.Add(a, v(u(l0))+20)) = f + 4
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = x
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = y + 1
		if l != 0 {
			n = 0
		} else {
			n = l1
		}
		o = n
	}
	return o
}
func Fn61780(m *base.Module, l0 int32, l1 int32) int32 {
	var o u
	a := m.M
	var q, c, r, d, h, j, e, f, k, s, g, b, l, t, n, w i
	q = base.AtomicLoad32_8u(m, l0, i(0))
	if q != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	j = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(j))
	e = j
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	k = e
e:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	s = base.I32_rem_u_s(k, c)
	g = r + s*768
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	if b&3 != 0 {
		goto c
	}
	l = b | 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4))), base.Ui32(b), base.Ui32(l)))
	if t != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return g
b:
	return 0
a:
	w = 1
	base.AtomicStore32_8(m, l0, i(0), w)
	goto b
c:
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(n) < u(f) {
		k = n
		goto e
	}
	goto a
	goto a
}
func Fn61783(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, e, f, c, d, g, k, l i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 0 {
	} else {
		j = 0
		e = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
		if e == j {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
			c = f
			for {
				d = 0
				base.AtomicStore32_8(m, c, d, d)
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(d))
				g = c + 36
				if u(g) < u(f+e*36) {
					c = g
					continue
				}
				break
				break
			}
		}
		k = 1
		*B(p.Add(a, u(l0))) = b(k)
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	return l
}
func Fn61796(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, A, l, d i
	var C, D, e, E, F, G, H, J, K, n, o, L, N, O, q i
	_, _, _, _, _, _, _, _ = x, C, D, E, F, H, L, N
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = 72
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = z * A
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	G = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if G != 0 {
		goto g
	}
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	J = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(J) {
		goto a
	}
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(K))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	L = Fn9550(m, f)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	O = 0
	base.AtomicStore32_8(m, l0, i(4), O)
b:
	return
}
func Fn61797(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, A, l, d i
	var C, D, e, E, F, G, H, J, K, n, o, L, N, O, q i
	_, _, _, _, _, _, _, _ = x, C, D, E, F, H, L, N
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = 72
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = z * A
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	G = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if G != 0 {
		goto g
	}
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	J = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(J) {
		goto a
	}
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(K))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	L = Fn9550(m, f)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	O = 0
	base.AtomicStore32_8(m, l0, i(4), O)
b:
	return
}
func Fn61798(m *base.Module, l0 int32) {
	a := m.M
	var o, q, c, r, h, s, t, g, j, w, d, b, x, k, e, y i
	var z, f, A, C, D, E, F, G, l, n, H, J, K i
	_, _, _, _, _, _, _, _ = t, y, z, A, C, E, H, J
	o = base.AtomicLoad32_8u(m, l0, i(4))
	if o != 1 {
		goto b
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1172), 4)))))
	c = l0 + 1176
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if r&15 != 0 {
		goto c
	}
	h = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if s == h {
		goto d
	}
c:
	t = Fn9547(m, c, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	w = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if d == w {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if k == 0 {
		goto a
	}
	Fn9058(m, k)
	a = m.M
	e = 1
	base.AtomicStore32_8(m, b, i(192), e)
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
	f = 64 * x
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
	if D != 0 {
		goto g
	}
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
	if u(f) <= u(F) {
		goto a
	}
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(G))
a:
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(l))
	Fn9018(m, d, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(l))
f:
	n = g + 4
	if n != 1024 {
		g = n
		goto e
	}
	H = Fn9550(m, c)
	a = m.M
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = 0
	base.AtomicStore32_8(m, l0, i(4), K)
b:
	return
}
func Fn61800(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = 9216 * z
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if F != 0 {
		goto g
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(H) {
		goto a
	}
	J = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(J))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	K = Fn9550(m, f)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = 0
	base.AtomicStore32_8(m, l0, i(4), N)
b:
	return
}
func Fn61801(m *base.Module, l0 int32) {
	a := m.M
	var o, q, c, r, h, s, t, g, j, w, d, b, x, k, e, y i
	var z, f, A, C, D, E, F, G, l, n, H, J, K i
	_, _, _, _, _, _, _, _ = t, y, z, A, C, E, H, J
	o = base.AtomicLoad32_8u(m, l0, i(4))
	if o != 1 {
		goto b
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1172), 4)))))
	c = l0 + 1176
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if r&15 != 0 {
		goto c
	}
	h = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if s == h {
		goto d
	}
c:
	t = Fn9547(m, c, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	w = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if d == w {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	if k == 0 {
		goto a
	}
	Fn9058(m, k)
	a = m.M
	e = 1
	base.AtomicStore32_8(m, b, i(192), e)
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
	f = 224 * x
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
	if D != 0 {
		goto g
	}
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
	if u(f) <= u(F) {
		goto a
	}
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(G))
a:
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(l))
	Fn9018(m, d, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(l))
f:
	n = g + 4
	if n != 1024 {
		g = n
		goto e
	}
	H = Fn9550(m, c)
	a = m.M
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = 0
	base.AtomicStore32_8(m, l0, i(4), K)
b:
	return
}
func Fn61802(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = 512 * z
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if F != 0 {
		goto g
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(H) {
		goto a
	}
	J = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(J))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	K = Fn9550(m, f)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = 0
	base.AtomicStore32_8(m, l0, i(4), N)
b:
	return
}
func Fn61823(m *base.Module, l0 int32, l1 int32) int32 {
	var o u
	a := m.M
	var q, c, r, d, h, j, e, f, k, s, g, b, l, t, n, w i
	q = base.AtomicLoad32_8u(m, l0, i(0))
	if q != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	j = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(j))
	e = j
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	k = e
e:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	s = base.I32_rem_u_s(k, c)
	g = r + s*3904
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(464), 4)))))
	if b&3 != 0 {
		goto c
	}
	l = b | 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(464), 4))), base.Ui32(b), base.Ui32(l)))
	if t != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return g
b:
	return 0
a:
	w = 1
	base.AtomicStore32_8(m, l0, i(0), w)
	goto b
c:
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(n) < u(f) {
		k = n
		goto e
	}
	goto a
	goto a
}
func Fn62064(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = 1984 * z
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if F != 0 {
		goto g
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(H) {
		goto a
	}
	J = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(J))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	K = Fn9550(m, f)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = 0
	base.AtomicStore32_8(m, l0, i(4), N)
b:
	return
}
func Fn62070(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = 704 * z
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if F != 0 {
		goto g
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(H) {
		goto a
	}
	J = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(J))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	K = Fn9550(m, f)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = 0
	base.AtomicStore32_8(m, l0, i(4), N)
b:
	return
}
func Fn62099(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = 512 * z
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if F != 0 {
		goto g
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(H) {
		goto a
	}
	J = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(J))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	K = Fn9550(m, f)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = 0
	base.AtomicStore32_8(m, l0, i(4), N)
b:
	return
}
func Fn62117(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4244), 4)))))
	q = l0 + i(k[35])
	f = l0 + 4248
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t&15 != 0 {
		goto c
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto d
	}
c:
	x = Fn9547(m, f, 0)
	a = m.M
d:
	g = 0
e:
	j = l0 + 148 + g
	y = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	if c == y {
		goto f
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if l == 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	d = 1
	base.AtomicStore32_8(m, b, i(192), d)
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
	e = 448 * z
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
	if F != 0 {
		goto g
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
g:
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
	if u(e) <= u(H) {
		goto a
	}
	J = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(J))
a:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(n))
	Fn9018(m, c, 80)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(n))
f:
	o = g + 4
	if o != 4096 {
		g = o
		goto e
	}
	K = Fn9550(m, f)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = 0
	base.AtomicStore32_8(m, l0, i(4), N)
b:
	return
}
func Fn62153(m *base.Module, l0 int32, l1 int32) int32 {
	var o u
	a := m.M
	var q, c, r, d, h, j, e, f, k, s, g, b, l, t, n, w i
	q = base.AtomicLoad32_8u(m, l0, i(0))
	if q != 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4)))))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4)))))
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	h = d + c
	if u(d) < u(h) {
		e = d
		f = h
		goto d
	}
	j = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(j))
	e = j
	f = c
d:
	if u(f) <= u(e) {
		goto a
	}
	k = e
e:
	o++
	if o&8191 == 0 {
		base.SpinRelax()
	}
	s = base.I32_rem_u_s(k, c)
	g = r + s*576
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4)))))
	if b&3 != 0 {
		goto c
	}
	l = b | 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(436), 4))), base.Ui32(b), base.Ui32(l)))
	if t != b {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return g
b:
	return 0
a:
	w = 1
	base.AtomicStore32_8(m, l0, i(0), w)
	goto b
c:
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(1))))
	if u(n) < u(f) {
		k = n
		goto e
	}
	goto a
	goto a
}
func Fn62156(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, e, f, c, d, g, k, l i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 0 {
	} else {
		j = 0
		e = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
		if e == j {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
			c = f
			for {
				d = 0
				base.AtomicStore32_8(m, c, d, d)
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(d))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(d))
				g = c + 36
				if u(g) < u(f+e*36) {
					c = g
					continue
				}
				break
				break
			}
		}
		k = 1
		*B(p.Add(a, u(l0))) = b(k)
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	return l
}
func Fn62336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, A, b, c, f, g, w, h, B, k, l, n, o, q j
	var r, s, t j
	var d, e i
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	y = *J(p.Add(a, v(u(l0))+24))
	z = *J(p.Add(a, v(u(l0))+16))
	A = *J(p.Add(a, v(u(l0))+8))
	b = x
	c = y
	f = z
	g = A
	d = 8904
	for {
		e = l1 + d
		w = *J(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 8)))
		if w == 0 {
			q = b
			r = c
			s = f
			t = g
		} else {
			h = w + g
			*J(p.Add(a, v(u(l0))+8)) = h
			B = *J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8)))
			k = B + f
			*J(p.Add(a, v(u(l0))+16)) = k
			l = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
			if v(c) <= v(l) {
				n = c
			} else {
				*J(p.Add(a, v(u(l0))+24)) = l
				n = l
			}
			o = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			if v(o) <= v(b) {
				q = b
				r = n
				s = k
				t = h
			} else {
				*J(p.Add(a, v(u(l0))+32)) = o
				q = o
				r = n
				s = k
				t = h
			}
		}
		if u(d+-8904) < 288 {
			b = q
			c = r
			f = s
			g = t
			d = d + 32
			continue
		}
		break
		break
	}
	return
}
func Fn62920(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, j, k, l, d, f, n, o, q, r, s, t, w i
	var x, e i
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	if h == g {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	*I(p.Add(a, v(u(l0))+256)) = b
	if b == 0 {
		goto a
	}
	c = b
d:
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(j) < u(c) {
		goto a
	}
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	d = l + c*192 + -192
	if d == k {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, f, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto c
	}
	s = Fn62917(m, l0, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+256))
	*I(p.Add(a, v(u(l0))+260)) = w + 1
	return 0
a:
	return 137
c:
	x = *I(p.Add(a, v(u(l0))+256))
	e = x + 1
	*I(p.Add(a, v(u(l0))+256)) = e
	if e != 0 {
		c = e
		goto d
	}
	goto a
b:
	return 0
}
func Fn63622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, l, f, b, c, n, o, d, q, r, s, t, g, w, h, x i
	var j, y, z, A, C, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if l == 0 {
		return 131
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if f == 0 {
		j = e
		goto b
	}
	b = l4 + 4
	c = f
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(u(d)>>3))), 0, 1))))
	if i(u(q)>>(uint(d&7)%32))&1 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	g = m.T0[t].(func(*base.Module, i, i, i) i)(m, r, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		k = g
		goto e
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h != 0 {
		b = b + 4
		c = h
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+24))
	j = x
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = A
e:
	return k
a:
	return 0
}
func Fn63634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, h, K, L, x, y, b, N, z, e, A, C, O, D i
	var o, q, E, P, Q, f, r, c, F, G, R, H, s, t, J, T i
	var U, g, w, d, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto d
	}
	l = 0
	n = l0 + 36
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 1272, 1))))
	K = base.B2i32(h == l)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if L != 1 {
		goto i
	}
	b = K ^ 1
e:
	N = *I(p.Add(a, v(u(n))+8))
	switch N {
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
		z = 0
	}
o:
	e = z
c:
	if e == 0 {
		j = l
		goto f
	}
	if k == 1 {
		goto d
	}
	A = 0
	C = l1 + 1276
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1468, 4)))
	D = l0 + 65
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	q = i(*B(p.Add(a, v(u(l0))+64)))
	E = *I(p.Add(a, v(u(l0))+60))
	if E != 0 {
		goto p
	}
	if q != 0 {
		r = A & q
		goto g
	}
	if o == O {
		goto q
	}
	c = 0
a:
	if c == 0 {
		j = A
		goto f
	}
	if u(k) < 3 {
		goto d
	}
	F = 0
	G = l1 + 1472
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1664, 4)))
	H = l0 + 405
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	t = i(*B(p.Add(a, v(u(l0))+404)))
	J = *I(p.Add(a, v(u(l0))+400))
	if J != 0 {
		goto r
	}
	if t != 0 {
		w = F & t
		goto h
	}
	if s == R {
		goto s
	}
	d = 0
b:
	if d == 0 {
		j = F
		goto f
	}
d:
	j = 1
f:
	return j
i:
	x = -1
	if h == l {
		b = x
		goto e
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 13, 1))))
	if h < y {
		b = x
		goto e
	}
	b = base.B2i32(y < h)
	goto e
m:
	z = base.B2i32(0 < b)
	goto o
n:
	e = i(u(b) >> 31)
	goto c
l:
	e = base.B2i32(b < 1)
	goto c
k:
	e = base.B2i32(-1 < b)
	goto c
j:
	e = base.B2i32(b == 0)
	goto c
g:
	c = r
	goto a
p:
	if q == 0 {
		goto t
	}
	f = 1
u:
	switch E + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
		r = 0
		goto g
	}
q:
	P = Fn9479(m, C, D, o)
	a = m.M
	c = base.B2i32(P == 0)
	goto a
t:
	Q = Fn9479(m, C, D, o)
	a = m.M
	f = Q
	goto u
x:
	r = base.B2i32(0 < f)
	goto g
y:
	c = i(u(f) >> 31)
	goto a
w:
	c = base.B2i32(f < 1)
	goto a
v:
	c = base.B2i32(-1 < f)
	goto a
h:
	d = w
	goto b
r:
	if t == 0 {
		goto z
	}
	g = 1
A:
	switch J + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		w = 0
		goto h
	}
s:
	T = Fn9479(m, G, H, s)
	a = m.M
	d = base.B2i32(T == 0)
	goto b
z:
	U = Fn9479(m, G, H, s)
	a = m.M
	g = U
	goto A
D:
	w = base.B2i32(0 < g)
	goto h
E:
	d = i(u(g) >> 31)
	goto b
C:
	d = base.B2i32(g < 1)
	goto b
B:
	d = base.B2i32(-1 < g)
	goto b
}
func Fn64516(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 52, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn64548(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn64532(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, l, a, c, n, d, h, o, q, e, g, j, r i
	var s f
	if l1 == 1 {
		a = 2
		goto a
	}
	if l1&(l1+-1) != 0 {
		goto e
	}
	a = l1
a:
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(a) {
		j = a
		goto f
	}
	if u(c) <= u(a) {
		goto b
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	s = *F(p.Add(b, base.MemoryEA(m, v(u(l0)), 52, 4)))
	d = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(n), s)))
	if u(c) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(c)) {
		goto c
	}
	if u(d) < 2 {
		goto g
	}
	h = i(1) << (uint(32-base.I32_clz(d+-1)) % 32)
h:
	e = h
i:
	if u(e) < u(a) {
		goto j
	}
	g = e
k:
	if u(c) <= u(g) {
		goto b
	}
	j = g
f:
	Fn64550(m, l0, j)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
b:
	return
e:
	k = Fn7927(m, l1)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		a = k
		goto a
	}
d:
	return
c:
	o = Fn7927(m, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	e = o
	goto i
g:
	h = d
	goto h
j:
	g = a
	goto k
}
func Fn64579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, j, k, d, l, n, o, q, r, e i
	_, _ = j, o
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	d = *I(p.Add(a, v(u(l1))+8))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	l = *I(p.Add(a, base.MemoryEA(m, 0, 23988056, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, b+12, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+8))
	Fn9058(m, r)
	a = m.M
d:
	e = *I(p.Add(a, u(l1)))
	if e == 0 {
		goto e
	}
	Fn9058(m, e)
	a = m.M
e:
	Fn9058(m, l1)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn64580(m *base.Module) int32 {
	var y u
	a := m.M
	var z, A, l, n, b, e, f, C, o, q, D, E, c, r, g, s i
	var d, F, t, h, w, k, G, H, x i
	var K j
	_, _ = A, H
	z = 0
	K = *J(p.Add(a, base.MemoryEA(m, 0, 23987736, 8)))
	if K == 0 {
		x = z
		goto d
	}
	A = Fn9563(m, 23987756, 0)
	a = m.M
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23987744, 4)))
	if n == l {
		g = l
		goto b
	}
	b = 0
	e = n
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = b
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if C&4 != 0 {
		c = b
		goto a
	}
	o = *I(p.Add(a, v(u(f))+12))
	if o == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == 0 {
		c = b
		goto a
	}
	D = m.T0[q].(func(*base.Module, i) i)(m, e+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	switch D + 2 {
	case 0, 2:
		c = b
		goto a
	default:
	}
f:
	c = b + -1
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if r != 0 {
		b = c
		e = r
		goto e
	}
	g = c
b:
	s = 23987756
h:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, 23987756, 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 23987756, 4, 4)))
	t = 0
	h = d & 2147483647
	if h == 1 {
		goto i
	}
	w = d + -1
j:
	if h == 2147483647 {
		goto k
	}
	k = w
l:
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(d), base.Ui32(k)))
	if d != G {
		goto h
	}
	if k != 0 {
		goto c
	}
	if F != 0 {
		goto m
	}
	if -1 < d {
		goto c
	}
m:
	H = Fn9368(m, s, h)
	a = m.M
c:
	x = g
d:
	return x
g:
	return 0
i:
	w = t
	goto j
k:
	k = t
	goto l
}
func Fn64625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, w, b, e, n, c, o, q, r, f, g, s, t, h, j, x i
	var y, z, A, C, D, E, F, G, d i
	_ = C
	l = 0
	w = m.G0
	b = w - 1040
	m.G0 = b
	e = -10
	n = b + 528
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17818936, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if o == l {
		h = l
		goto d
	}
	q = 0
	r = o
	f = c
e:
	if r&255 == 47 {
		goto f
	}
	g = q
g:
	s = f + 1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t != 0 {
		q = g
		r = t
		f = s
		goto e
	}
	h = g
d:
	if h != 0 {
		goto h
	}
	j = 0
i:
	x = Fn52068(m, n, c, c+j)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b+524)), 0, 4))) = x - n
	if 511 < u(j) {
		d = e
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if y != 46 {
		goto j
	}
	z = *I(p.Add(a, k[36]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	C = Fn9465(m, b, z+A)
	a = m.M
	D = Fn52070(m, l0, b, b+528, l1, 321)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto c
	}
	d = e
a:
	m.G0 = b + 1040
	return d
f:
	g = f
	goto g
h:
	j = h - c + 1
	goto i
c:
	d = 0
	goto a
j:
	F = Fn52070(m, l0, l1, b+528, 155213, 65)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		d = e
		goto a
	}
	goto c
b:
	return 0
}
func Fn64816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h i
	var k j
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = l0
	*I(p.Add(b, v(u(a))+20)) = l2
	*I(p.Add(b, v(u(a))+16)) = 11581340
	*I(p.Add(b, v(u(a))+12)) = 28210
	c = Fn9012(m, 12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 4))) = a + 20
	*I(p.Add(b, v(u(c))+4)) = a + 24
	*I(p.Add(b, u(c))) = a + 28
	*I(p.Add(b, v(u(a))+4)) = c
	f = Fn64812(m, a+4, 1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn9018(m, c, 12)
	b = m.M
	m.G0 = a + 32
	return f
a:
	return 0
b:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn9018(m, c, 12)
	b = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn65575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, h, d, e, f, g, b i
	if u(l2) <= u(l1) {
		goto a
	}
	a = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if -1 < a {
		goto a
	}
	if 4294967263 < u(a) {
		goto c
	}
	if u(a) < 4294967234 {
		goto a
	}
	if u(l2) < u(l1+2) {
		goto a
	}
	h = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if -64 <= h {
		goto a
	}
	b = 2
b:
	return b
a:
	b = 0
	goto b
c:
	if 4294967279 < u(a) {
		goto a
	}
	if u(l2) < u(l1+3) {
		goto a
	}
	d = i(*H(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 2))))
	if d&49344 != 32896 {
		goto a
	}
	e = a & 255 << 12 & 61440
	f = e | d<<6&4032
	if u(f) < 2048 {
		goto a
	}
	g = 3
	if u(f) < 55296 {
		b = g
		goto b
	}
	if 57343 < u(e) {
		b = g
		goto b
	}
	goto a
	goto a
}
func Fn66100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g i
	var d, e j
	if l1 != 0 {
		goto a
	}
	c = Fn9012(m, 48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
	*I(p.Add(a, u(c))) = 14733720
	*I(p.Add(a, v(u(c))+4)) = 0
	*J(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+32)) = 23988312
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	return c
a:
	b = Fn66126(m, l1, 48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = e
		*I(p.Add(a, v(u(b))+16)) = l1
		*J(p.Add(a, v(u(b))+8)) = e
		*I(p.Add(a, u(b))) = 14733720
		*I(p.Add(a, v(u(b))+4)) = l1
		*J(p.Add(a, v(u(b))+20)) = e
		*I(p.Add(a, v(u(b))+32)) = 23988312
		*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
		return b
	}
b:
	return 0
}
func Fn66103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g i
	var d, e j
	if l1 != 0 {
		goto a
	}
	c = Fn9012(m, 48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
	*I(p.Add(a, u(c))) = 14733840
	*I(p.Add(a, v(u(c))+4)) = 0
	*J(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+32)) = 23988312
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	return c
a:
	b = Fn66126(m, l1, 48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = e
		*I(p.Add(a, v(u(b))+16)) = l1
		*J(p.Add(a, v(u(b))+8)) = e
		*I(p.Add(a, u(b))) = 14733840
		*I(p.Add(a, v(u(b))+4)) = l1
		*J(p.Add(a, v(u(b))+20)) = e
		*I(p.Add(a, v(u(b))+32)) = 23988312
		*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
		return b
	}
b:
	return 0
}
func Fn66106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g i
	var d, e j
	if l1 != 0 {
		goto a
	}
	c = Fn9012(m, 48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = d
	*I(p.Add(a, u(c))) = 14733960
	*I(p.Add(a, v(u(c))+4)) = 0
	*J(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+32)) = 23988312
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	return c
a:
	b = Fn66126(m, l1, 48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = e
		*I(p.Add(a, v(u(b))+16)) = l1
		*J(p.Add(a, v(u(b))+8)) = e
		*I(p.Add(a, u(b))) = 14733960
		*I(p.Add(a, v(u(b))+4)) = l1
		*J(p.Add(a, v(u(b))+20)) = e
		*I(p.Add(a, v(u(b))+32)) = 23988312
		*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
		return b
	}
b:
	return 0
}
func Fn66147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, c, k, l, n, o, q, r, s i
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	e = d & 255
	if !(d < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
		return l0 + 1
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	g = e + f&255<<7 + -128
	if -1 < f {
		goto a
	}
	b = l0 + 3
	h = g
	c = 14
b:
	k = -1
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 1))))
	n = i(j((l&255+k)<<(uint(c)%32)) + j(h))
	if 0 <= l {
		r = b
		s = n
		goto c
	}
	o = c + 7
	if o != 35 {
		b = b + 1
		h = n
		c = o
		goto b
	}
	q = 0
	r = q
	s = q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	return r
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	return l0 + 2
}
func Fn66538(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, l, n, f, o, q, g, r, s, j, t i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	if c < 9 {
		if c < 1 {
		} else {
			g = *I(p.Add(a, v(u(l0))+20))
			*I(p.Add(a, v(u(l0))+20)) = g + 1
			r = *I(p.Add(a, v(u(l0))+8))
			s = i(*B(p.Add(a, v(u(l0))+v(k[37]))))
			*B(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 1))) = b(s)
		}
	} else {
		d = *I(p.Add(a, v(u(l0))+20))
		e = 1
		*I(p.Add(a, v(u(l0))+20)) = d + e
		l = *I(p.Add(a, v(u(l0))+8))
		n = i(*B(p.Add(a, v(u(l0))+v(k[37]))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 1))) = b(n)
		f = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = f + e
		o = *I(p.Add(a, v(u(l0))+8))
		q = i(*B(p.Add(a, v(u(l0))+v(k[38]))))
		*B(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 1))) = b(q)
	}
	j = 0
	*H(p.Add(a, v(u(l0))+v(k[37]))) = h(j)
	t = *I(p.Add(a, v(u(l0))+v(k[39])))
	*I(p.Add(a, v(u(l0))+v(k[39]))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5824, 4))) = (t+-1)&7 + 1
	return
}
