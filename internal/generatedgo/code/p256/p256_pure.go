package p256

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p255"
	"sync/atomic"
	p "unsafe"
)

func Fn492(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, o, q, r, s, t, w, x, j, y, c, d, e, z, A, f i
	var k, l, B, g, C, D, E, n, b i
	h = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = Fn3905(m, o, 122, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = h
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 860, 4)))
	if s != 0 {
		goto d
	}
	b = 1
b:
	return b
a:
	return 0
d:
	t = *I(p.Add(a, v(u(l0))+220))
	Fn3734(m, t, 531720, 694)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+860))
	j = Fn3731(m, x<<3, 531720, 695)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+220)) = j
	if j == 0 {
		b = h
		goto b
	}
	c = 0
	d = 4
	e = 32
e:
	z = *I(p.Add(a, v(u(l0))+860))
	if u(z) <= u(c) {
		b = 1
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+856))
	f = A + e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if k != 0 {
		g = k
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f+-16)), 0, 4)))
	if l != 0 {
		g = l
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 4)))
	g = B
c:
	C = Fn4151(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+220))
	n = E + d
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4))) = C
	c = c + 1
	d = d + 8
	e = e + 60
	goto e
}
func Fn545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, l, t, w, x, d, h, y, z, n, e, A, C, D i
	var E, o, F, G, q, J, r, K, L, k, N, s, c i
	var O j
	f = l2
	g = l3
	b = 0
d:
	if g == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 828, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 836, 4)))
	d = x
	h = w
f:
	if h != 0 {
		goto g
	}
	e = 0
h:
	if e == 0 {
		c = b
		goto a
	}
	A = Fn525(m, l0, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 0 {
		c = b
		goto a
	}
	O = j(*H(p.Add(a, u(f))))
	D = Fn3788(m, l1, O, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto i
	}
	return 0
a:
	f = f + 2
	g = g + -1
	b = c
	goto d
c:
	c = 1
	goto a
e:
	if b != 0 {
		s = b
		goto j
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn2573(m, 531720, 3465, 140483)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	k = 0
	Fn2574(m, 20, 118, k, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	s = k
j:
	return s
g:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 2))))
	if y != t {
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	if z != 0 {
		goto l
	}
	n = 0
m:
	e = n
	goto h
k:
	d = d + 60
	h = h + -1
	goto f
l:
	n = d
	goto m
b:
	return 0
i:
	if b != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 1))))
	if G&8 != 0 {
		goto c
	}
	q = *I(p.Add(a, u(o)))
	if q < 772 {
		goto c
	}
	if q == 65536 {
		c = 1
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if J == 6 {
		c = 0
		goto a
	}
	r = *I(p.Add(a, v(u(e))+12))
	c = base.B2i32(r != 64) & base.B2i32(r != 675)
	goto a
}
func Fn669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, h, j, o, q, e, r, k, s, t, w, x, l, f, y i
	var z, A, g, C, d i
	n = m.G0
	c = n - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = h + -21
	if u(j) < 3 {
		goto c
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 525115, 1097, 442290)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn654(m, l0, 10, 443, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 16
	return d
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2668, 4)))
	if k == 0 {
		l = j
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(h)
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+2660))
	m.T0[k].(func(*base.Module, i, i, i, i, i, i))(m, 0, s, 257, c+15, 1, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l1))+4))
	l = x + -21
d:
	f = 1
	if u(f) < u(l) {
		d = f
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if y != 0 {
		d = f
		goto b
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 525115, 1114, 442290)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn654(m, l0, 10, 271, g, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = g
		goto b
	}
a:
	return 0
}
func Fn675(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, b, c, E, F, G i
	_, _ = e, k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = Fn1260(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn1288(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	k = Fn1260(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn652(m, l0+992)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn676(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2476, 4)))
	Fn2714(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2480, 4)))
	Fn3067(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4)))
	Fn2608(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2596, 4)))
	Fn3734(m, y, 525115, 1470)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2600, 4)))
	Fn3734(m, A, 525115, 1471)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+12))
	if C != 768 {
		goto b
	}
	Fn3737(m, l0+2520, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	b = 1048
c:
	if b == 2456 {
		goto d
	}
	c = l0 + b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn3734(m, E, 525115, 37)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		*I(p.Add(a, u(c))) = 0
		b = b + 44
		goto c
	}
a:
	return
d:
	Fn3734(m, l0, 525115, 1477)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, x, b, l, n, o, e, q, r, f, s, y, g, h, z, A i
	var t, C, j, D, E, w, F, G, k, H, c i
	d = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	l = b + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == d {
		f = d
		goto c
	}
	o = *I(p.Add(a, u(l1)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if n+-1 != e {
		f = d
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	q = 1
	r = o + q
	*I(p.Add(a, u(l1))) = r + e
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = e
	*I(p.Add(a, u(l))) = r
	f = q
c:
	if f == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if s == 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	g = s
	h = y
g:
	if g == 0 {
		goto h
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	switch z {
	case 0:
		goto i
	case 1:
		t = 2
		goto e
	default:
	}
f:
	g = g + -1
	h = h + 1
	goto g
a:
	m.G0 = b + 16
	return c
d:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn2573(m, 523925, 578, 160034)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = 0
	Fn863(m, l0, 50, 110, k, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = k
	goto a
h:
	j = 1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 1))))
	if D&j == 0 {
		c = j
		goto a
	}
	E = i(*B(p.Add(a, v(u(l0))+1988)))
	if E&8 == 0 {
		c = j
		goto a
	}
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 4))) = w
	c = w
	goto a
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2196, 4)))
	*I(p.Add(a, v(u(l0))+2196)) = C | t
	goto f
i:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1985, 1))))
	if A&4 == 0 {
		goto f
	}
	t = 1
	goto e
b:
	return 0
}
func Fn1057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, d, s, o, e, t, g, h, w, x, y, f, q, z, A i
	var c, C, D, j, l, E, F, G, n i
	r = m.G0
	b = r - 176
	m.G0 = b
	d = l1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = b + 12
	s = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17636692, 4)))
	if o == s {
		goto c
	}
	e = Fn4789(m, o, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 0 {
		goto c
	}
	g = 0
	h = *I(p.Add(a, k[0]))
	if h == g {
		f = g
		goto b
	}
	if e < 0 {
		f = g
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if w <= e {
		f = 0
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+e<<2)), 0, 4)))
	f = y
b:
	c = f
h:
	if c == 0 {
		goto d
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if C&1 == 0 {
		j = c
		goto e
	}
	D = *I(p.Add(a, v(u(c))+4))
	d = D
	goto g
e:
	if l0 == 0 {
		n = j
		goto f
	}
	l = Fn2481(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	n = j
f:
	m.G0 = b + 176
	return n
d:
	j = 0
	goto e
c:
	q = Fn4146(m, b+8, 14758032, 14, 4, 358)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	c = A
	goto h
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l
	F = Fn2482(m, l, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = F
	goto f
}
func Fn1594(m *base.Module, l0 int32) {
	a := m.M
	var j, l, b, n, f, o, c, q, r, d, e, g, s, t, w, x i
	var y, z, A, B, h i
	_ = n
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17636744, 4)))
	if l == j {
		goto b
	}
	b = 0
c:
	n = 0
	f = *I(p.Add(a, k[1]))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17636748, 4)))
	if u(o) <= u(b) {
		goto d
	}
	c = f + b*12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn3734(m, q, 526162, 49)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 4
	e = 0
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(s) <= u(e) {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g+d+-4)), 0, 4)))
	Fn3734(m, t, 526162, 51)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(c))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+d)), 0, 4)))
	Fn3734(m, y, 526162, 52)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = d + 8
	e = e + 1
	goto e
b:
	return
d:
	Fn3734(m, f, 526162, 56)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		h = 0
		*I(p.Add(a, k[2])) = h
		*I(p.Add(a, k[1])) = h
		goto b
	}
a:
	return
f:
	Fn3734(m, g, 526162, 54)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = b + 1
	goto c
}
func Fn1776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, n, d, h, f, o, q, r, s, j, k, t, w, x i
	var y, g, z, A, B, e i
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	if l0 == c {
		e = c
		goto b
	}
	if l2 != 0 {
		goto e
	}
	d = 0
f:
	h = 1
	f = Fn3819(m, l1, 532576)
	a = m.M
	if d|f == 0 {
		e = h
		goto b
	}
	if f == 0 {
		goto c
	}
	o = Fn3853(m, f, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	g = 0
d:
	Fn1360(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+8))
	Fn1363(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
e:
	n = Fn3819(m, l1, 43428)
	a = m.M
	d = n
	goto f
c:
	if d != 0 {
		goto g
	}
	k = 0
h:
	t = *I(p.Add(a, v(u(b))+8))
	w = Fn1796(m, l0, t, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		e = h
		goto b
	}
	y = *I(p.Add(a, v(u(b))+12))
	g = y
	goto d
a:
	return 0
g:
	r = Fn3853(m, d, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+12))
	if r == 0 {
		g = j
		goto d
	}
	k = j
	goto h
}
func Fn1997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, r, j, k, s, t, w, x, e, y, c, z, A, l i
	var B, C, D, E, F, G, H, J, f, g, K, L, h, N, n, O i
	var d i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = Fn1996(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = 0
		goto b
	}
	if b == 0 {
		goto e
	}
	j = 1
	k = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if s != j {
		e = k
		goto c
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w != 1 {
		e = k
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = base.B2i32(x == 0)
c:
	if e != 0 {
		d = j
		goto b
	}
e:
	y = *I(p.Add(a, v(u(l0))+12))
	c = Fn2036(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if base.B2i32(B == 0) == 0 {
		goto f
	}
	f = 122
	g = 534
d:
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 520677, g, 321057)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, f, h, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = h
g:
	Fn2033(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = n
b:
	return d
a:
	return 0
f:
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = Fn2073(m, C, c, 0, D, l, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = 524304
		g = 539
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = Fn2069(m, G, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		n = 1
		goto g
	}
	f = 130
	g = 543
	goto d
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, q, c, r, s, f, t, g, w, x, y i
	var z, A, B, C, d i
	var h j
	k = m.G0
	b = k - 48
	m.G0 = b
	if l0 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531158, 222, 42509)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 60, 786690, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 48
	return d
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	d = 0
	goto b
a:
	return 0
e:
	if l2 == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if s == 0 {
		goto c
	}
	f = 0
	if l2 == f {
		g = f
		goto f
	}
	t = Fn9478(m, l2)
	a = m.M
	g = t
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1
	*I(p.Add(a, v(u(b))+12)) = g
	*I(p.Add(a, v(u(b))+8)) = l2
	*I(p.Add(a, v(u(b))+4)) = 4
	*I(p.Add(a, u(b))) = 384686
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = 0
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = h
	w = *I(p.Add(a, v(u(l0))+40))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+28))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = f
	goto b
c:
	B = Fn2345(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto b
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, j, l, n, o, e, q, f, r, s, t, w, c, x i
	var y, z, A, d i
	_, _ = x, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	*J(p.Add(a, u(b))) = 0
	h = Fn4030(m, 17636756, 755)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17636760, 4)))
	if l != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 527123, 200, 203124)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 38, 524303, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 16
	return d
d:
	f = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	s = Fn9558(m, r)
	a = m.M
	if base.B2i32(s == f) == 0 {
		d = f
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17636796, 4)))
	Fn2475(m, t, 768, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *I(p.Add(a, u(b)))
	if c == 0 {
		goto e
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(80), 4))), base.Ui32(i(1))))
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	y = *I(p.Add(a, k[3]))
	z = Fn9562(m, y)
	a = m.M
	A = *I(p.Add(a, v(u(b))+4))
	d = A
	goto b
a:
	return 0
}
func Fn3088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, b, j, l, r, s, f, t, g, h, w, x, y, c, n, z i
	var d, A, B, C, o, D, e i
	q = m.G0
	b = q - 32
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	e = 0
a:
	m.G0 = b + 32
	return e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17637216, 4)))
	if l == j {
		goto e
	}
	Fn4800(m, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, k[4]))
	f = Fn4789(m, s, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = 0
	h = *I(p.Add(a, k[4]))
	if h == g {
		c = g
		goto c
	}
	if f < 0 {
		c = g
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if w <= f {
		c = 0
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+f<<2)), 0, 4)))
	c = y
c:
	if c != 0 {
		d = c
		goto f
	}
e:
	n = Fn4146(m, b+8, 9492656, 32, 24, 903)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n == 0 {
		e = j
		goto a
	}
	d = n
f:
	if l2 == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
g:
	if l3 == 0 {
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = B
h:
	if l4 == 0 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
i:
	o = 1
	if l5 == 0 {
		e = o
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = D
	e = o
	goto a
b:
	return 0
}
func Fn3424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, s, t, w, x, b, c i
	var d, y, z, A, B, C, D i
	var E, F j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = Fn3425(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = Fn3425(m, l0+8, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+4))
	o = Fn3425(m, l0+4, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = Fn3425(m, l0+12, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = E
	w = *I(p.Add(a, v(u(l0))+16))
	Fn3734(m, w, 523554, 192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l0))+20)) = b
	c = *I(p.Add(a, v(u(l1))+16))
	if c == 0 {
		goto c
	}
	d = Fn3750(m, c, b, 523554, 195)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = d
	if d == 0 {
		goto b
	}
d:
	F = *J(p.Add(a, v(u(l1))+28))
	*J(p.Add(a, v(u(l0))+28)) = F
	z = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l0))+40)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = A
	B = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+24)) = B
	C = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l0))+36)) = C
	return 1
b:
	Fn3412(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return 0
	}
a:
	return 0
c:
	*I(p.Add(a, v(u(l0))+16)) = 0
	goto d
}
func Fn3476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x i
	b = Fn3475(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b == 0 {
		return 0
	}
	c = l1
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch d + -42 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4, 5:
		goto a
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	default:
	}
	if d != 0 {
		goto a
	}
	return 1
b:
	return 0
a:
	c = c + 8
	goto c
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = x
	goto a
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+20)) = t
	goto a
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = r
	goto a
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = o
	goto a
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = l
	goto a
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+4)) = j
	goto a
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, u(b))) = g
	goto a
}
func Fn3520(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, g, d, b, o, e, h, q, r, c, s, t, w, x, j, y i
	var z, k, A, l, f i
	n = m.G0
	g = 16
	d = n - g
	m.G0 = d
	b = Fn3731(m, g, 529714, 290)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	e = 0
	if b == e {
		f = e
		goto b
	}
	h = Fn3517(m, 16, b+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	if h != 0 {
		goto c
	}
	Fn3734(m, b, 529714, 297)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = e
b:
	m.G0 = d + 16
	return f
a:
	return 0
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 15
	c = Fn4019(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, t, 529714, 305)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3734(m, b, 529714, 306)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = e
	goto b
d:
	j = l0 + 32
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(z))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = 16
	k = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = y
	*I(p.Add(a, u(c))) = 1043
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = A
	l = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l
	f = l
	goto b
}
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, n, o, A, q, b, B, C, D, E, F, G, H, J, h i
	var r, s, c, f, K, L, N, d, t, O, j, w, x, e, k, l i
	var P, Q, R, g, S, T, U, V i
	_, _ = D, H
	if l0 == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = Fn4026(m, y)
	a = m.M
	if z == 0 {
		goto b
	}
	n = 0
	o = *I(p.Add(a, v(u(l0))+4))
	if o != 0 {
		goto e
	}
	q = 0
f:
	b = Fn4781(m, n, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = Fn4028(m, C)
	a = m.M
h:
	return
b:
	return
g:
	E = *I(p.Add(a, v(u(l0))+4))
	Fn4360(m, E, 1289, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	G = *I(p.Add(a, v(u(l0))+8))
	H = Fn4028(m, G)
	a = m.M
i:
	if b != 0 {
		goto j
	}
	h = -1
k:
	r = 0
	if r < h {
		goto l
	}
	s = r
m:
	c = n
n:
	if c == s {
		goto o
	}
	f = 0
	if b == f {
		d = f
		goto c
	}
	if c < 0 {
		d = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if K <= c {
		d = 0
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+c<<2)), 0, 4)))
	d = N
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if t != 0 {
		goto p
	}
	j = -1
q:
	w = 0
	if w < j {
		goto r
	}
	x = w
s:
	e = f
t:
	if x == e {
		goto u
	}
	k = *I(p.Add(a, v(u(d))+4))
	l = 0
	if k == l {
		g = l
		goto d
	}
	if e < 0 {
		g = l
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if P <= e {
		g = 0
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+e<<2)), 0, 4)))
	g = R
d:
	S = *I(p.Add(a, u(d)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	m.T0[l1].(func(*base.Module, i, i, i))(m, S, T, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = e + 1
	goto t
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	q = A
	goto f
a:
	return
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = J
	goto k
l:
	s = h
	goto m
o:
	Fn4796(m, b, 1290)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	j = O
	goto q
r:
	x = j
	goto s
u:
	c = c + 1
	goto n
}
func Fn4585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, D, E, r, F, c, s, G, d, t, g, h, j, k, H, w i
	var J, x, K, L, y, N, b, z, A, l, e, n, f, O, B, P i
	var Q, C, R, S, o, T, U, V, W, X i
	_ = T
	if l1 != 0 {
		c = l1
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if q != 0 {
		c = q
		goto b
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 530075, 172, 37571)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 3, 107, r, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if s == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if G < d {
		goto c
	}
	t = 0
	g = *I(p.Add(a, v(u(l0))+4))
	h = d
	j = t
	k = t - g
e:
	if h == 0 {
		goto f
	}
	H = *I(p.Add(a, u(l0)))
	w = H + j
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(w))) = k >> 31 & J
	h = h + -1
	j = j + 4
	k = k + 1
	goto e
a:
	return 0
d:
	V = *I(p.Add(a, v(u(l2))+12))
	W = Fn1447(m, l0, l0, c, V, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return W
c:
	K = Fn1456(m, l0, l0, c, s, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	z = *I(p.Add(a, v(u(l0))+8))
	if y < z {
		goto g
	}
	A = y
h:
	l = 0
	e = l
	n = l
	f = l
i:
	if A == e {
		goto j
	}
	O = *I(p.Add(a, u(l0)))
	B = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+n)), 0, 4)))
	Q = *I(p.Add(a, v(u(l0))+4))
	C = e + 1
	R = Fn1389(m, B-base.B2i32(P != B)&base.B2i32(e < Q), C, f)
	a = m.M
	e = C
	n = n + 4
	f = R
	goto i
f:
	if d-g < 0 {
		goto k
	}
	x = d
l:
	*I(p.Add(a, v(u(l0))+4)) = x
	goto c
k:
	x = g
	goto l
m:
	return K
g:
	A = z
	goto h
j:
	*I(p.Add(a, v(u(l0))+4)) = f
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f != 0 {
		goto n
	}
	o = -1
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	T = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o ^ -1
	U = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+12)) = S & U
	m.G0 = b + 16
	goto m
n:
	o = 0
	goto o
}
func Fn5098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, e, k, g, d, l, h, c, s, t, w, j, n, x, o, y i
	var z, A, C, D, q, E, F, f i
	r = m.G0
	e = r - 16
	m.G0 = e
	if l1 != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = e + 16
	return f
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == 0 {
		goto f
	}
	g = 0
	d = g
	l = k
	h = g
	c = g
g:
	s = base.I32_div_u_s(c, i(35))
	if l <= c {
		f = d
		goto a
	}
	if c == 0 {
		j = d
		goto c
	}
	if h+s*35 != 0 {
		j = d
		goto c
	}
	t = Fn1274(m, l0, 1573699, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 2 {
		goto d
	}
	j = d + 2
c:
	n = e + 14
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+c)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&15)), 9514224, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>4))), 9514224, 1))))
	*B(p.Add(a, u(n))) = b(z)
	A = Fn1274(m, l0, e+14, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A == 2 {
		D = *I(p.Add(a, u(l1)))
		d = j + 2
		l = D
		h = h + -1
		c = c + 1
		goto g
	}
d:
	f = -1
	goto a
f:
	q = 1
	E = Fn1274(m, l0, 1089314, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 1 {
		f = q
		goto a
	}
	goto d
b:
	return 0
}
func Fn5485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, c, j, e, k, l, n, o, q, r, f, s, t, w i
	var x, y, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if h&2 == 0 {
		goto e
	}
	d = g + 8
f:
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	e = Fn5487(m, j, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if -1 < l2 {
		goto g
	}
	if -1 < e {
		b = c
		goto a
	}
g:
	if e != 0 {
		goto h
	}
	l = Fn5474(m, l0, l1, l2, 13)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto d
	}
	b = c
a:
	return b
e:
	if h&2097152 != 0 {
		b = 1
		goto a
	}
	d = 0
	goto f
b:
	return 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	f = Fn5487(m, r, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if -1 < l2 {
		goto i
	}
	if f < 1 {
		b = c
		goto a
	}
i:
	if f != 0 {
		goto j
	}
	t = Fn5474(m, l0, l1, l2, 14)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	b = c
	goto a
h:
	if e < 1 {
		goto d
	}
	o = Fn5474(m, l0, l1, l2, 9)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
	goto d
c:
	b = 1
	goto a
j:
	if -1 < f {
		goto c
	}
	x = Fn5474(m, l0, l1, l2, 10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, j, k, c, e, l, n, o, f, q, r, s, t, w, x i
	var g, y, z, b i
	d = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 1))))
	if h&1 == 0 {
		b = d
		goto a
	}
	j = Fn5866(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		b = d
		goto a
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	if e == c {
		goto d
	}
	l = Fn5867(m, l0, l0+812, l1, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+788))
	*I(p.Add(a, u(l2))) = o
	*I(p.Add(a, v(u(l0))+788)) = 0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 792, 4)))
	if f == 0 {
		goto e
	}
	q = Fn5870(m, l0, l0+828, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = c
		goto a
	}
	*I(p.Add(a, v(u(l0))+792)) = 0
e:
	s = i(*B(p.Add(a, v(u(l0))+80)))
	if s&2 == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l0))+784))
	w = Fn4105(m, l0+624, l0+796, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 1 <= w {
		goto c
	}
	b = c
a:
	return b
b:
	return 0
c:
	*I(p.Add(a, v(u(l0))+776)) = 3
	b = 1
	goto a
f:
	g = *I(p.Add(a, v(u(l0))+784))
	if g == 0 {
		b = c
		goto a
	}
	y = Fn4103(m, l0+624, l0+796, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn6857(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, c, l, d, n, o, q, e, r, f, s, t, w, g, x i
	var y, z, h, A i
	var B j
	b = Fn3731(m, 12, 527843, 159)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = B
	c = 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = l
	d = *I(p.Add(a, v(u(b))+4))
	if d == 0 {
		goto b
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(80), 4))), base.Ui32(i(1))))
	if 0 < n {
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 527843, 165, 33711)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 786691, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 166
e:
	Fn3734(m, b, 527843, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	return 0
c:
	return b
a:
	return 0
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if f == 0 {
		goto c
	}
	s = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(80), 4))), base.Ui32(i(1))))
	if 0 < s {
		goto c
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 527843, 171, 33711)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 786691, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+4))
	Fn2255(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 173
	goto e
}
func Fn6878(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, c, J, K, L, N i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn6877(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = Fn5724(m, f, g, b+20, b+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	n = Fn5724(m, k, l, b+28, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = Fn5724(m, q, r, b+36, b+40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	y = Fn5724(m, w, x, b+44, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	C = Fn5724(m, A, B, b+52, b+56)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	G = Fn5724(m, E, F, b+60, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	c = 8
	J = Fn5715(m, b+c, l0+c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = L
	return b
c:
	return 0
a:
	return 0
b:
	Fn6879(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, c, g, t, w, l, x, y, z, A, B, C, D, h i
	var n, E, o, j, d, q, F, G, H, e, f i
	r = m.G0
	b = r - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s == 0 {
		goto a
	}
	c = Fn3819(m, l1, 396496)
	a = m.M
	if c == 0 {
		goto f
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if t == g {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w == 0 {
		goto c
	}
	l = 0
	x = Fn3858(m, c, b+12, l, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x == 0 {
		f = l
		goto b
	}
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3736(m, z, A, 525656, 305)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+24)) = C
	D = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+28)) = D
f:
	h = Fn3819(m, l1, 276267)
	a = m.M
	if h == 0 {
		goto a
	}
	n = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if E != 4 {
		f = n
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	j = 0
	if o == j {
		e = j
		goto e
	}
	d = -16
g:
	q = d + 8
	if q == 0 {
		e = j
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	G = Fn3764(m, o, F)
	a = m.M
	if G != 0 {
		d = q
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 4)))
	e = H
e:
	if e == 0 {
		f = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
a:
	f = 1
b:
	m.G0 = b + 16
	return f
d:
	return 0
}
func Fn7077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, r, L, d, s, N, t, O, P, l, e, w, Q, f, x i
	var R, y, z, A, B, S, T, C, U, V, n, g, D, W, h, E i
	var X, Y, F, Z, aa, o, j, G, ab, b, ac, H, ad, J, ae, K i
	var af, ag, ah, ai, q i
	k = 0
	if l1 == k {
		d = k
		goto c
	}
	c = l1
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r == 0 {
		d = k
		goto c
	}
	L = Fn9471(m, 112312, r)
	a = m.M
	if L != 0 {
		goto i
	}
	d = c
c:
	if d == 0 {
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s != 0 {
		goto k
	}
	t = -1
l:
	O = Fn3825(m, d, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
j:
	l = 0
	if l1 == l {
		f = l
		goto d
	}
	e = l1
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w == 0 {
		f = l
		goto d
	}
	Q = Fn9471(m, 112143, w)
	a = m.M
	if Q != 0 {
		goto n
	}
	f = e
d:
	if f == 0 {
		goto o
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if x == 0 {
		goto p
	}
	R = Fn1358(m, x)
	a = m.M
	A = R
q:
	B = *I(p.Add(a, v(u(l0))+8))
	if B != 0 {
		goto r
	}
	C = -1
s:
	U = Fn3825(m, f, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
o:
	n = 0
	if l1 == n {
		h = n
		goto e
	}
	g = l1
t:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if D == 0 {
		h = n
		goto e
	}
	W = Fn9471(m, 365876, D)
	a = m.M
	if W != 0 {
		goto u
	}
	h = g
e:
	if h == 0 {
		goto v
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if E != 0 {
		goto w
	}
	F = -1
x:
	Z = Fn3825(m, h, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
v:
	o = 0
	if l1 == o {
		b = o
		goto f
	}
	j = l1
y:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if G == 0 {
		b = o
		goto f
	}
	ab = Fn9471(m, 28007, G)
	a = m.M
	if ab != 0 {
		goto z
	}
	b = j
f:
	if b == 0 {
		goto A
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if ac != 5 {
		goto b
	}
	H = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	J = Fn1713(m, l0, b+8, ad, H)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = J
	if J == 0 {
		q = H
		goto g
	}
A:
	K = 0
	af = Fn1653(m, l0, K, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		q = K
		goto g
	}
	ah = Fn1654(m, l0, 0, l1, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = base.B2i32(ah != 0)
g:
	return q
b:
	return 0
i:
	c = c + 20
	goto h
k:
	N = Fn1358(m, s)
	a = m.M
	t = N
	goto l
a:
	return 0
n:
	e = e + 20
	goto m
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if y != 0 {
		goto B
	}
	z = -1
C:
	A = z
	goto q
B:
	z = y
	goto C
r:
	S = Fn1358(m, B)
	a = m.M
	T = Fn1400(m, S, A)
	a = m.M
	C = T
	goto s
u:
	g = g + 20
	goto t
w:
	X = Fn1358(m, E)
	a = m.M
	Y = base.I32_div_s(X+7, i(8))
	F = Y
	goto x
z:
	j = j + 20
	goto y
}
func Fn7239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, j, k, l, n, d, o, e, q, r, f, s, t i
	var w, x, y, z i
	if l1 == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g == 0 {
		goto b
	}
	b = Fn3819(m, l1, 112312)
	a = m.M
	if b == 0 {
		goto d
	}
	c = l0 + 12
	h = Fn3847(m, b, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 511 < u(k) {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 522689, 513, 133385)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 171, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	return 0
b:
	return 1
d:
	e = Fn3819(m, l1, 150083)
	a = m.M
	if e == 0 {
		goto e
	}
	q = Fn3847(m, e, l0+20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
e:
	f = Fn3819(m, l1, 441262)
	a = m.M
	if f == 0 {
		goto f
	}
	s = Fn3853(m, f, l0+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w != 4096 {
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = Fn7240(m, l0+24, l0+44, l1, 4096, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	goto b
a:
	return 0
}
func Fn7772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, e, h, j, k, f, l, n, o, g, q, r, s, t, w, x i
	var y, z, A, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = c
	e = i(*B(p.Add(a, v(u(l0))+80)))
	h = e&253 | l6<<1
	*B(p.Add(a, v(u(l0))+80)) = b(h)
	if l3 == c {
		goto e
	}
	j = Fn6056(m, l0, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	d = c
c:
	return d
b:
	if l1 == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+60))
	if l2 == l {
		goto f
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 523790, 94, 85568)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 105, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
e:
	if e&4 == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+64))
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, f)
	goto b
a:
	return 0
d:
	z = Fn6050(m, l0, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto c
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto c
	}
	x = i(*B(p.Add(a, v(u(l0))+80)))
	y = x | 8
	*B(p.Add(a, v(u(l0))+80)) = b(y)
	goto d
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, e, o, f, b, c, d, g, q, r, s, h, t, w i
	var x, j, y i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k == l2 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 526602, 97, 317496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 786691, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	f = l0 + l2 + -1
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if b == 0 {
		goto b
	}
	if u(l2) < u(b) {
		goto b
	}
	c = f
	d = b
d:
	if d == 0 {
		goto e
	}
	g = -1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q == b {
		c = c + g
		d = d + g
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 526602, 112, 317496)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 100, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 526602, 107, 317496)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 57, 100, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	*I(p.Add(a, u(l1))) = l2 - b
	return 1
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var n u
	a := m.M
	var o, c, e, q, f, r, s, t, w, x, y, z, A, C, D, g i
	var E, h, F, G, H, J, K, L, N, O, l, d, P, Q, R, S i
	var T, V i
	var W j
	_, _, _, _, _, _, _, _, _ = s, w, C, G, J, N, Q, S, V
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 17639972
	q = i(*B(p.Add(a, base.MemoryEA32(m, 17639972, 0, 1))))
	if q&15 != 0 {
		goto b
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto c
	}
b:
	s = Fn9547(m, e, 0)
	a = m.M
c:
	t = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	if t != 1 {
		goto d
	}
e:
	w = Fn9520(m, 17639996, 17639972, 0)
	a = m.M
	x = *I(p.Add(a, u(l0)))
	if x == 1 {
		goto e
	}
d:
	y = *I(p.Add(a, u(l0)))
	if y != 0 {
		goto f
	}
	z = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c), 12, 13))) = b(z)
	*I(p.Add(a, v(u(c))+8)) = l0
	A = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(A))
	C = Fn9550(m, 17639972)
	a = m.M
	m.T0[l2].(func(*base.Module, i))(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	g = 17639972
	E = i(*B(p.Add(a, k[7])))
	if E&15 != 0 {
		goto h
	}
	h = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if F == h {
		goto i
	}
h:
	G = Fn9547(m, g, 0)
	a = m.M
i:
	H = -1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(H))
	J = Fn9550(m, 17639972)
	a = m.M
	K = 17639996
	L = *I(p.Add(a, base.MemoryEA32(m, 17639996, 0, 4)))
	if L != 0 {
		goto j
	}
	N = Fn9521(m, K, -1)
	a = m.M
a:
	m.G0 = c + 16
	return
f:
	V = Fn9550(m, 17639972)
	a = m.M
	goto a
g:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = Fn7919(m, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
k:
	return
j:
	O = *I(p.Add(a, base.MemoryEA32(m, 17639996, 12, 16)))
	if O == 0 {
		goto l
	}
	l = 17640004
m:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA32(m, 17640004, 0, 4)))
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(d), base.Ui32(d+1)))
	if d != P {
		goto m
	}
	Q = Fn9368(m, l, 2147483647)
	a = m.M
l:
	goto a
}
func Fn8441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, j, e, t, k, l, n, o, f, b, c, w, q, x, r i
	var y, z, A, B, C, D, g, s i
	if l1 != l2 {
		h = (l2 - l1) & 7
		if h != 0 {
			d = l3
			j = h
			e = l1
			for {
				t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
				k = d + 4
				l = e + 1
				n = j + -1
				if n != 0 {
					d = k
					j = n
					e = l
					continue
				}
				break
				break
			}
			o = k
			f = l
		} else {
			o = l3
			f = l1
		}
		if 4294967288 < u(l1-l2) {
			s = f
		} else {
			b = o
			c = f
			for {
				w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = w
				q = 4
				x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4))) = x
				r = 8
				y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 4))) = y
				z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = z
				A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = A
				B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = B
				C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = C
				D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = D
				g = c + r
				if g != l2 {
					b = b + 32
					c = g
					continue
				}
				break
				break
			}
			s = g
		}
		return s
	}
	return l1
}
func Fn8452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, E, l, n, o, q, r, g, c, d, F, s, G i
	var t, H, w, I, x, J, y, K, z, L, A, N, C, h, D i
	if l1 != l2 {
		j = (l2 - l1) & 7
		if j != 0 {
			e = l3
			k = j
			f = l1
			for {
				E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(E)
				l = 1
				n = e + l
				o = f + l
				q = k + -1
				if q != 0 {
					e = n
					k = q
					f = o
					continue
				}
				break
				break
			}
			r = n
			g = o
		} else {
			r = l3
			g = l1
		}
		if 4294967288 < u(l1-l2) {
			D = g
		} else {
			c = r
			d = g
			for {
				F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(F)
				s = 1
				G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))) = b(G)
				t = 2
				H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 1))) = b(H)
				w = 3
				I = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 1))) = b(I)
				x = 4
				J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 1))) = b(J)
				y = 5
				K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 1))) = b(K)
				z = 6
				L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))) = b(L)
				A = 7
				N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 1))) = b(N)
				C = 8
				h = d + C
				if h != l2 {
					c = c + C
					d = h
					continue
				}
				break
				break
			}
			D = h
		}
		return D
	}
	return l1
}
func Fn8757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, l, d, r, n, f, g, s, t, c, w, o, q, x, y, z i
	var A, C, D j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4040) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 48
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = g + f
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = s
	w = 52
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(w)
	o = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9699988
	q = c + 13
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	y = x&61440 | 1344
	*H(p.Add(a, u(q))) = h(y)
	return o
d:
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
	*I(p.Add(a, v(u(l0))+v(k[8]))) = d
	f = n
	g = d
	goto c
a:
	return 0
}
func Fn9413(m *base.Module, l0 int32) {
	var G u
	a := m.M
	var J, g, h, j, l, n, o, q, K, L, r, N, O, P, Q, R i
	var d, s, c, t, S, w, x, y, b, z, T, A, V, C, e, D i
	var E, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, F, f, an, ao, ap i
	_, _, _, _, _, _, _ = ab, ad, af, ai, ak, am, ap
	J = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(J+28)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if h != 0 {
		l = h
		goto e
	}
	j = 17643464
	*I(p.Add(a, k[9])) = j
	l = j
e:
	n = g >> 31
	o = g ^ n - n
	if 79 < u(o) {
		goto f
	}
	q = o
g:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(q<<1)), 9714976, 2))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	r = Fn9264(m, K+9713392, L)
	a = m.M
	N = 0
	O = *I(p.Add(a, k[10]))
	if N <= O {
		goto h
	}
	E = 1
i:
	W = 0
	X = *I(p.Add(a, k[11]))
	Y = *I(p.Add(a, k[12]))
	if l0 == W {
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if Z == 0 {
		goto b
	}
	aa = Fn9478(m, l0)
	a = m.M
	ab = Fn9405(m, l0, aa, 1, 14761856)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9389(m, 58, 14761856)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9389(m, 32, 14761856)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = Fn9478(m, r)
	a = m.M
	ai = Fn9405(m, r, ah, 1, 14761856)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9389(m, 10, 14761856)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	*I(p.Add(a, k[12])) = Y
	*I(p.Add(a, k[11])) = X
	if E != 0 {
		goto c
	}
	F = 14761928
j:
	G++
	if G&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, 14761928, 0, 4)))
	an = 0
	ao = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(f), base.Ui32(an)))
	if f != ao {
		goto j
	}
	if f&1073741824 == 0 {
		goto c
	}
	ap = Fn9368(m, F, 1)
	a = m.M
c:
	return
f:
	q = 0
	goto g
h:
	P = *I(p.Add(a, base.MemoryEA(m, 14761856, 72, 4)))
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	if P&-1073741825 != d {
		goto k
	}
	D = 0
l:
	E = base.B2i32(D == 0)
	goto i
k:
	s = 1
	c = 14761928
	t = 0
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(t), base.Ui32(d)))
	if S == t {
		e = s
		goto d
	}
	w = 0
	x = d | 1073741824
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(w), base.Ui32(x)))
	if y == w {
		e = s
		goto d
	}
	b = y
m:
	if b&1073741824 == 0 {
		goto n
	}
	A = b
o:
	Fn9503(m, c, 0, A, 1)
	a = m.M
p:
	V = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(V), base.Ui32(x)))
	if C != 0 {
		b = C
		goto m
	}
	e = 1
d:
	D = e
	goto l
n:
	z = b | 1073741824
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(z)))
	if T != b {
		goto p
	}
	A = z
	goto o
a:
	return
}
func Fn9596(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var t, b, h, d i
	var k, a, l, n, r, s, o, q, w, x, e, f, g j
	t = m.G0
	b = t - 16
	m.G0 = b
	k = base.I64_reinterpret_f64(l1)
	a = k & 4503599627370495
	l = j(v(k)>>52) & 2047
	if l == 0 {
		if base.B2i32(a == 0) == 0 {
			r = 0
			h = base.I32_wrap_i64(base.I64_clz(a))
			d = h + 49
			if d&64 == 0 {
				if d == 0 {
					o = a
					q = r
				} else {
					s = base.I64_extend_i32_u(d)
					o = a << (uint(s) % 64)
					q = j(v(a)>>(uint(base.I64_extend_i32_u(64-d))%64)) | r<<(uint(s)%64)
				}
			} else {
				o = 0
				q = a << (uint(base.I64_extend_i32_u(h+-15)) % 64)
			}
			*J(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 8))) = o
			*J(p.Add(c, base.MemoryEA(m, v(u(b)), 8, 8))) = q
			w = *J(p.Add(c, v(u(b))+8))
			x = *J(p.Add(c, u(b)))
			e = x
			f = base.I64_extend_i32_u(15372 - h)
			g = w ^ 281474976710656
		} else {
			n = 0
			e = n
			f = n
			g = n
		}
	} else {
		if l == 2047 {
			e = a << 60
			f = 32767
			g = j(v(a) >> 4)
		} else {
			e = a << 60
			f = l + 15360
			g = j(v(a) >> 4)
		}
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8))) = f<<48 | k&j(-9223372036854775807-1) | g
	m.G0 = b + 16
	return
}
func Fn9624(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s, t, u i
	var v, w, x, y i
	_, _, _, _, _ = c, g, n, s, w
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 17697867, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[13]))
		e = *I(p.Add(a, k[14]))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = i(*S(p.Add(a, k[15])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[16]))
		j = *I(p.Add(a, k[17]))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, k[18])))
	if -1 < l {
	} else {
		n = 0
		o = *I(p.Add(a, k[19]))
		q = *I(p.Add(a, k[20]))
		Fn9018(m, o, q&2147483647)
		a = m.M
	}
	r = i(*S(p.Add(a, k[21])))
	if -1 < r {
	} else {
		s = 0
		t = *I(p.Add(a, k[22]))
		u = *I(p.Add(a, k[23]))
		Fn9018(m, t, u&2147483647)
		a = m.M
	}
	v = i(*S(p.Add(a, k[24])))
	if -1 < v {
	} else {
		w = 0
		x = *I(p.Add(a, k[25]))
		y = *I(p.Add(a, k[26]))
		Fn9018(m, x, y&2147483647)
		a = m.M
	}
	return
}
func Fn9754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, c, y, z, f, d, A, e, o, q, C, k, g, r, s i
	var t, D, E, F, G, K, L, w, N, O, P, l i
	var Q j
	n = 0
	x = m.G0
	c = x - 432
	m.G0 = c
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(17703604), 4)))))
	if y == 2 {
		l = n
		goto a
	}
	z = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	if f == 0 {
		l = n
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	d = c + 28
	A = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(A)
	e = 0
c:
	o = d + e
	if e == 192 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(q)
	if q != 0 {
		e = e + 1
		goto c
	}
e:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	k = 0
	g = e + 8
f:
	r = d + g
	if k == 192 {
		goto g
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(s)
	t = 1
	if s != 0 {
		k = k + t
		g = g + t
		goto f
	}
h:
	E = g + -5
	*H(p.Add(a, u(d))) = h(E)
	F = i(*H(p.Add(a, v(u(d))+2)))
	G = g - F + -8
	*H(p.Add(a, v(u(d))+4)) = h(G)
	*I(p.Add(a, v(u(c))+428)) = 14462
	*I(p.Add(a, v(u(c))+424)) = 517037
	*I(p.Add(a, v(u(c))+24)) = 0
	*J(p.Add(a, v(u(c))+8)) = 4294967306
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 1500, 4))))
	K = Fn15017(m, f+776, c+8, Q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		l = 1
		goto a
	}
	w = 0
	Fn23896(m, f, w, l0, l1, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn46536(m, f, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	l = O
a:
	m.G0 = c + 432
	return l
d:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+7)), 0, 1))) = b(C)
	goto e
g:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(D)
	goto h
b:
	return 0
}
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c, n, d, o, q, r, b, s, e, t, w, g, x, y, z i
	var k i
	var f j
	_ = t
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	if l4 == 0 {
		goto c
	}
	e = l4 + 20
d:
	t = Fn9897(m, e, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = Fn9693(m, 144, l1, 9685386)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	y = Fn20405(m, g, l0, l2, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = y
e:
	m.G0 = c + 16
	return k
b:
	k = 0
	goto e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(n-d) < 32 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 32
	b = d
g:
	if b == 0 {
		goto b
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	s = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 2))) = h(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	e = b
	goto d
f:
	o = Fn52150(m, l1, 32)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto g
	}
	m.ExcPending = 0
	m.G0 = c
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
}
func Fn10701(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c, f, d j
	var r, s, e, g, t, w, x, y, h, k, z, A, C, D, E, l i
	var n, F, G, H, J, o, q, K, L, N i
	_, _, _, _ = t, z, F, K
	c = l1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if r != 1 {
		goto d
	}
	if -1 < c {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+4))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(e)
	g = 1
	t = Fn10626(m, l0, g, 1264, g, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 3
c:
	return 0
d:
	if l2 != 0 {
		goto e
	}
	f = c
f:
	if c < 0 {
		goto g
	}
	d = c
h:
	if -129 < d {
		goto i
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(E)
	l = 1
	n = 0
	F = Fn10626(m, l0, l, 1264, l, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 3
b:
	if v(c) < 256 {
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	h = 1
	k = 0
	z = Fn10626(m, l0, h, 1264, h, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return 3
	}
a:
	return 0
j:
	C = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(c)
	goto c
i:
	if d < 128 {
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = 127
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(J)
	o = 1
	q = 0
	K = Fn10626(m, l0, o, 1264, o, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 3
e:
	f = 256
	goto f
g:
	d = f
	goto h
k:
	N = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(d)
	goto c
}
func Fn10917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, d, e, n, o, q, r, s, t, w, x, y, z i
	var A, C, f, D, E, F, g, G, h i
	j = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1435, 1))))
	if l&128 == 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, v(u(l0))+96))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	o = base.I32_div_u_s(e, n)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, c, d, d+e, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = s
c:
	D = *I(p.Add(a, v(u(l0))+144))
	E = *I(p.Add(a, v(u(l0))+4))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if F != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(l2))+12)) = g
	*B(p.Add(a, v(u(l2))+16)) = b(g)
	G = *I(p.Add(a, u(l2)))
	Fn9058(m, G)
	a = m.M
d:
	h = 0
	*B(p.Add(a, v(u(l2))+16)) = b(h)
	*I(p.Add(a, v(u(l2))+12)) = h
	*I(p.Add(a, v(u(l2))+4)) = f
	*I(p.Add(a, u(l2))) = E
	*I(p.Add(a, v(u(l2))+8)) = D
	return l2
a:
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+96))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, c, w, x)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = A
		goto c
	}
b:
	return 0
}
func Fn11986(m *base.Module, l0 float64) float64 {
	o := m.M
	var H, l, n, I i
	var q, b, r, s, t, k, a, w, c, x, y, z, f, A, B, e d
	var C, E, F, g, G, h d
	H = m.G0
	l = H - 16
	m.G0 = l
	n = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < u(n) {
		if u(n) < 2146435072 {
			I = Fn11984(m, l0, l)
			o = m.M
			k = *D(p.Add(o, base.MemoryEA(m, v(u(l)), 8, 8)))
			a = *D(p.Add(o, u(l)))
			switch I & 3 {
			default:
				w = d(1)
				c = base.F64_mul(a, a)
				x = base.F64_mul(c, d(0.5))
				y = base.F64_sub(w, x)
				z = base.F64_mul(c, c)
				h = base.F64_add(y, base.F64_add(base.F64_sub(base.F64_sub(w, y), x), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(2.480158728947673e-05)), d(-0.001388888888887411))), d(0.0416666666666666))), base.F64_mul(base.F64_mul(z, z), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-1.1359647557788195e-11)), d(2.087572321298175e-09))), d(-2.7557314351390663e-07))))), base.F64_mul(a, k))))
			case 1:
				f = base.F64_mul(a, a)
				A = base.F64_mul(a, f)
				h = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(k, d(0.5)), base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, d(1.58969099521155e-10)), d(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(2.7557313707070068e-06)), d(-0.0001984126982985795))), d(0.00833333333332249)))))), k), base.F64_mul(A, d(0.16666666666666632)))))
			case 2:
				B = d(1)
				e = base.F64_mul(a, a)
				C = base.F64_mul(e, d(0.5))
				E = base.F64_sub(B, C)
				F = base.F64_mul(e, e)
				h = base.F64_neg(base.F64_add(E, base.F64_add(base.F64_sub(base.F64_sub(B, E), C), base.F64_sub(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(2.480158728947673e-05)), d(-0.001388888888887411))), d(0.0416666666666666))), base.F64_mul(base.F64_mul(F, F), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-1.1359647557788195e-11)), d(2.087572321298175e-09))), d(-2.7557314351390663e-07))))), base.F64_mul(a, k)))))
			case 3:
				g = base.F64_mul(a, a)
				G = base.F64_mul(a, g)
				h = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(g, base.F64_sub(base.F64_mul(k, d(0.5)), base.F64_mul(G, base.F64_add(base.F64_mul(base.F64_mul(g, base.F64_mul(g, g)), base.F64_add(base.F64_mul(g, d(1.58969099521155e-10)), d(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(2.7557313707070068e-06)), d(-0.0001984126982985795))), d(0.00833333333332249)))))), k), base.F64_mul(G, d(0.16666666666666632))))
			}
		} else {
			h = base.F64_sub(l0, l0)
		}
	} else {
		if u(n) < 1044816030 {
			h = d(1)
		} else {
			q = d(1)
			b = base.F64_mul(l0, l0)
			r = base.F64_mul(b, d(0.5))
			s = base.F64_sub(q, r)
			t = base.F64_mul(b, b)
			h = base.F64_add(s, base.F64_add(base.F64_sub(base.F64_sub(q, s), r), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(2.480158728947673e-05)), d(-0.001388888888887411))), d(0.0416666666666666))), base.F64_mul(base.F64_mul(t, t), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-1.1359647557788195e-11)), d(2.087572321298175e-09))), d(-2.7557314351390663e-07))))), base.F64_mul(l0, d(0)))))
		}
	}
	m.G0 = l + 16
	return h
}
func Fn12023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, w, x, f, y, g, e, h, z, j, A, k, l i
	var C, n, D, E, c, F, G, o i
	var H d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	H = m.T0[r].(func(*base.Module, i) d)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if t != 0 {
		o = 0
		goto c
	}
	w = Fn52026(m, H, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = Fn28811(m, l1, 30, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f&2 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto e
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
d:
	if f == 4 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if z != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	A = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	C = base.I32_div_s(A+k, l)
	n = 2
	D = *I(p.Add(a, v(u(l1))+4))
	E = base.I32_div_s(D+k, l)
	c = j
f:
	if u(j+C<<(uint(n)%32)+E<<(uint(n)%32)) <= u(c) {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if F == 0 {
		c = c + 4
		goto f
	}
b:
	o = l1
c:
	return o
a:
	return 0
g:
	G = 0
	*B(p.Add(a, v(u(l1))+12)) = b(G)
	goto b
}
func Fn12329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, q, r, s, d, t, w, x, e, f, y i
	var z, A, B, g, h, C, D, E, F, G, H, J, b i
	if l0 == l1 {
		return 1
	}
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 2 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 672, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 52 {
		b = c
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	if d != t {
		b = c
		goto b
	}
	switch d {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
	Fn52199(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
a:
	return 0
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	b = base.B2i32(H == J)
	goto b
f:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = 236
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, g, l0+h, l1+h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return base.B2i32(E == 0)
e:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = 236
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, e, l0+f, l1+f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return base.B2i32(A == 0)
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 460, 4)))
	return base.B2i32(w == x)
}
func Fn13000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, w, x, f, y, g, e, h, z, j, A, k, l i
	var C, n, D, E, c, F, G, o i
	var H d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	H = m.T0[r].(func(*base.Module, i) d)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if t != 0 {
		o = 0
		goto c
	}
	w = Fn52026(m, H, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = Fn28811(m, l1, 30, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f&2 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto e
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
d:
	if f == 4 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if z != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	A = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	C = base.I32_div_s(A+k, l)
	n = 2
	D = *I(p.Add(a, v(u(l1))+4))
	E = base.I32_div_s(D+k, l)
	c = j
f:
	if u(j+C<<(uint(n)%32)+E<<(uint(n)%32)) <= u(c) {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if F == 0 {
		c = c + 4
		goto f
	}
b:
	o = l1
c:
	return o
a:
	return 0
g:
	G = 0
	*B(p.Add(a, v(u(l1))+12)) = b(G)
	goto b
}
func Fn13323(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, w, x, n, y, g, z, o, A, q, C, k, D, E, F, G i
	var K, f, L, l, N, O, P, c, r, Q i
	var d, s, t j
	e = 0
	w = m.G0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	x = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(y)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if z&4096 != 0 {
		goto a
	}
	o = 3
b:
	*I(p.Add(a, v(u(l0))+52)) = o
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = s
	A = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = C
	*I(p.Add(a, v(u(q))+8)) = l0
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+136)) = k
	t = 0
	*J(p.Add(a, v(u(l0))+128)) = t
	*I(p.Add(a, v(u(l0))+120)) = k
	*J(p.Add(a, v(u(l0))+112)) = t
	D = 257
	*H(p.Add(a, v(u(l0))+105)) = h(D)
	E = 1
	*B(p.Add(a, v(u(l0))+103)) = b(E)
	F = 245
	*B(p.Add(a, v(u(l0))+98)) = b(F)
	*I(p.Add(a, u(l0))) = 9925324
	G = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	l = *I(p.Add(a, v(u(f))+4))
	if u(L-l) < 32 {
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = l + 32
	c = l
d:
	if c == 0 {
		goto e
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(r)
	*B(p.Add(a, v(u(c))+4)) = b(r)
	*I(p.Add(a, u(c))) = 0
e:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 1))) = b(Q)
	*I(p.Add(a, v(u(l0))+144)) = c
	return l0
a:
	o = g
	goto b
c:
	N = Fn52150(m, f, 32)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		c = N
		goto d
	}
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn13431(m *base.Module, l0 int32) int64 {
	a := m.M
	var bM, d, bN, bO, bP, bQ, bR, bS, bT, bU, P, n, c, au, bV, av i
	var aw, t, Q, l, f, bW, ax, bX, ay, q, e, az, z, bY, g, aA i
	var R, h, aB, aC, S, aD, T, aE, U, bZ, b0, aF, aG, aH, aI, aJ i
	var b1, r, aK, o, aL, V, aM, W, b2, aN, aO, aP, b3, aQ, A, aR i
	var b4, X, Y, b5, s, aS, Z, aT, aU, aV, aW, aX, aY, aZ, aa, w i
	var E, b6, a0, a1, a2, b7, ab, a3, a4, a5, a6, C, b8, ac, F, ad i
	var a7, ae, af, b9, ag, a8, a9, ba, bb, bc, bd, be, D, x, bf, bg i
	var ca, cb, bh, bi, G, H, cc, bj, bk, ah, bl, bm, bn, bo, bp, bq i
	var ai, br, cd, bs, aj, bt, y, bu, bv, ak, bw, al, bx, am, ce, cf i
	var an, ao, by, bz, ap, bA, cg, bB, aq, bC, bD, ch, ci i
	var bE, K, bF, cj, ar, bG, as, at, bH, bI, L, bJ, bK, N, bL, ck j
	var O j
	_, _, _, _ = bY, b6, b7, ch
	bM = m.G0
	d = bM - 64
	m.G0 = d
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if bN != 0 {
		goto v
	}
	bE = 0
	bO = *I(p.Add(a, u(l0)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 672, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto m
	}
	if bQ == 0 {
		O = bE
		goto e
	}
	bS = i(*B(p.Add(a, v(u(l0))+106)))
	if bS&1 == 0 {
		goto n
	}
	O = bE
e:
	m.G0 = d + 64
	return O
n:
	bU = i(*B(p.Add(a, v(u(l0))+107)))
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = P
	*I(p.Add(a, v(u(d))+24)) = d + 28
	*I(p.Add(a, v(u(d))+16)) = 9
	*B(p.Add(a, v(u(d))+20)) = b(P)
	*J(p.Add(a, v(u(d))+8)) = 1
	n = l0 + 144
	c = d + 8
	au = base.I32_div_s(i(1), i(9))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	av = 8
	aw = 9
	t = base.I32_div_s(bV+av, aw)
	Q = *I(p.Add(a, u(n)))
	l = base.I32_div_s(Q+av, aw)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto w
	case 1, 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	az = f - l
	z = l + au
	bY = base.B2i32(f < z)
	if f < z {
		goto A
	}
	g = P
B:
	if -1 < g+Q {
		goto C
	}
	aA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aA
	*B(p.Add(a, v(u(c))+12)) = b(aA)
	*J(p.Add(a, u(c))) = 1
f:
	if bU != 1 {
		goto D
	}
	H = d + 8
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if cc != 0 {
		as = 0
		goto g
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	bk = *I(p.Add(a, u(H)))
	if 1 <= bk {
		goto E
	}
	bo = bj
	bG = 0
F:
	*J(p.Add(a, u(d))) = bG
	bp = 0
	bq = *I(p.Add(a, v(u(H))+4))
	if bq < 1 {
		aj = bp
		goto h
	}
	ai = bo
	br = bq + 9
G:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if cd == 0 {
		goto H
	}
	bt = 1
I:
	bD = bt
J:
	ch = Fn28811(m, n, 30, bD)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto m
	}
	ck = *J(p.Add(a, u(d)))
	O = ck
	goto e
v:
	bT = i(*B(p.Add(a, v(u(l0))+106)))
	if bT != 0 {
		O = 0
		goto e
	}
	goto n
m:
	return 0
w:
	q = 10
	goto b
z:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bX != 0 {
		goto K
	}
	ay = 10
L:
	q = ay
	goto b
y:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bW != 0 {
		goto M
	}
	ax = 0
N:
	q = ax
	goto b
x:
	q = 5
	goto b
M:
	ax = 10
	goto N
K:
	ay = 0
	goto L
C:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if f < z {
		goto O
	}
	h = au
P:
	if c == n {
		aG = R
		goto Q
	}
	if h < t {
		goto R
	}
	aB = h
S:
	aC = 2
	S = aB<<(uint(aC)%32) + l<<(uint(aC)%32)
	if S < 1 {
		goto T
	}
	aD = S + R
	T = S + e + -4
U:
	aE = -4
	U = aD + aE
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = bZ
	if u(R) < u(U) {
		aD = U
		T = T + aE
		goto U
	}
T:
	b0 = i(*B(p.Add(a, v(u(n))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(b0)
	if f < l {
		goto V
	}
	aF = l
W:
	*I(p.Add(a, u(c))) = aF * 9
	aG = e
Q:
	if h <= t {
		goto X
	}
	if f < z {
		goto Y
	}
	aH = z
Z:
	aI = (aH - (l + t)) << 2
	if aI == 0 {
		G = g
		goto i
	}
	aJ = 2
	base.MemoryFill(m, e+l<<(uint(aJ)%32)+t<<(uint(aJ)%32), i(0), aI)
	G = g
i:
	*I(p.Add(a, v(u(c))+4)) = G
	goto f
A:
	g = az * 9
	goto B
O:
	h = az
	goto P
R:
	aB = t
	goto S
V:
	aF = f
	goto W
X:
	b1 = *I(p.Add(a, v(u(n))+4))
	if b1 <= g {
		G = g
		goto i
	}
	r = h + l
	aK = r<<2 + -4
	o = e + aK
	aL = h * 9
	if g != aL {
		goto aa
	}
	V = aG + aK
	if q == 5 {
		goto ab
	}
	if q != 0 {
		goto c
	}
	aM = t - h
	if aM < 1 {
		goto c
	}
	W = V + aM<<2
ac:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if b2 != 0 {
		goto j
	}
	aN = W + -4
	if u(aN) <= u(V) {
		goto c
	}
	W = aN
	goto ac
Y:
	aH = f
	goto Z
d:
	if t <= h {
		goto k
	}
	if u(Q+16) < 17 {
		goto ad
	}
	aS = r
ae:
	if g != 0 {
		goto af
	}
	Z = aS
ag:
	if f <= Z {
		goto k
	}
	aT = 2
	aU = Z << (uint(aT) % 32)
	aV = e + aU
	aW = aV + 4
	aX = f<<(uint(aT)%32) + e
	if u(aX) < u(aW) {
		goto ah
	}
	aY = aX
ai:
	aZ = (e^-1-aU+aY)&-4 + 4
	if aZ == 0 {
		goto k
	}
	base.MemoryFill(m, aV, i(0), aZ)
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if 999999999 < aa {
		goto aj
	}
	if aa != 0 {
		D = s
		x = g
		goto a
	}
	ae = s
ak:
	if ae == e {
		goto al
	}
	af = ae + -4
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if b9 != 0 {
		D = af
		x = g
		goto a
	}
	ae = af
	goto ak
am:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = b5 + 1
	s = o
	goto d
j:
	if 1 <= r {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	s = o + 4
	goto d
aa:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u((aL+(g^-1))<<2+i(k[27]))), 0, 4)))
	A = base.I32_div_s(b3, aQ)
	aR = 10
	b4 = base.I32_div_s(A, aR)
	X = A - b4*aR
	if q < X {
		goto an
	}
	if q != 5 {
		Y = A
		goto o
	}
	if X != 5 {
		Y = A
		goto o
	}
an:
	Y = A + 10
o:
	*I(p.Add(a, u(o))) = (Y - X) * aQ
	s = o
	goto d
c:
	if h != 0-l {
		s = o
		goto d
	}
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aP
	*B(p.Add(a, v(u(c))+12)) = b(aP)
	*J(p.Add(a, u(c))) = 1
	goto f
ab:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if 599999999 < aO {
		goto j
	}
	if 99999999 < u(aO+-500000000) {
		goto c
	}
	goto j
ad:
	aS = 1
	goto ae
af:
	Z = r
	goto ag
ah:
	aY = aW
	goto ai
a:
	bf = *I(p.Add(a, u(c)))
	bg = base.I32_rem_s(bf, i(9))
	if bg == 0 {
		goto p
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(bg<<2+i(k[27]))), 0, 4)))
	if ca < cb {
		goto p
	}
	*I(p.Add(a, u(c))) = bf + 1
p:
	bh = 0
	if bh < x {
		goto ao
	}
	bi = bh
ap:
	G = bi
	goto i
aj:
	*I(p.Add(a, u(s))) = aa + -1000000000
	w = s + -4
aq:
	if u(w) < u(e) {
		goto ar
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b6 = base.B2i32(999999998 < E)
	if 999999998 < E {
		goto as
	}
	a0 = 1
at:
	*I(p.Add(a, u(w))) = a0 + E
	if 999999998 < E {
		w = w + -4
		goto aq
	}
	D = w + 0
	x = g
	goto a
ar:
	a1 = l << 2
	a2 = h + -1
	b7 = base.B2i32(r < f)
	if r < f {
		goto au
	}
	ab = a2
av:
	a3 = 0
	if a3 < ab {
		goto aw
	}
	a4 = a3
ax:
	a5 = a4 << 2
	a6 = e + a1 + a5
	if 1 <= a5+a1 {
		goto ay
	}
	F = a6
az:
	if r < f {
		goto aA
	}
	ad = a2 * 9
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 1
	a7 = *I(p.Add(a, u(c)))
	if a7 < f*9 {
		goto aC
	}
	D = F
	x = ad
	goto a
as:
	a0 = -999999999
	goto at
au:
	ab = h
	goto av
aw:
	a4 = ab
	goto ax
ay:
	C = a6
aD:
	if u(e+f<<2) <= u(C) {
		goto aE
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b8
aE:
	ac = C + -4
	if u(e) < u(ac) {
		C = ac
		goto aD
	}
	F = ac
	goto az
aA:
	ad = g
	goto aB
aC:
	*I(p.Add(a, u(c))) = a7 + 1
	D = F
	x = ad
	goto a
al:
	ag = 0
	*B(p.Add(a, v(u(c))+12)) = b(ag)
	*I(p.Add(a, u(c))) = 1
	if ag < g {
		goto aF
	}
	a8 = ag
aG:
	*I(p.Add(a, v(u(c))+4)) = a8
	if h < 0 {
		goto q
	}
	a9 = 2
	ba = r << (uint(a9) % 32)
	bb = l << (uint(a9) % 32)
	bc = ba - bb
	if u(e-bb+ba) < u(bc) {
		goto aH
	}
	bd = bc
aI:
	be = bd + 4
	if be == 0 {
		goto q
	}
	base.MemoryFill(m, e, i(0), be)
q:
	goto f
aF:
	a8 = g
	goto aG
aH:
	bd = 0
	goto aI
ao:
	bi = x
	goto ap
D:
	y = d + 8
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	bv = *I(p.Add(a, u(y)))
	if bv < 1 {
		goto aJ
	}
	ak = bu
	bw = bv + 9
	at = 0
aK:
	if at < -9223372036 {
		goto r
	}
	bH = at * 1000000000
	bI = j(*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))))
	if bH < bI|j(-9223372036854775807-1) {
		goto r
	}
	L = bH - bI
	al = ak + 4
	bx = bw + -9
	if 9 < bx {
		ak = al
		bw = bx
		at = L
		goto aK
	}
	am = i(*B(p.Add(a, v(u(y))+12)))
	if am != 0 {
		an = al
		ao = am
		N = L
		goto s
	}
	if L == j(-9223372036854775807-1) {
		bK = 9223372036854775807
		goto t
	}
	an = al
	ao = am
	N = L
s:
	if ao&1 != 0 {
		goto aL
	}
	bL = 0 - N
aM:
	*J(p.Add(a, u(d))) = bL
	by = 0
	bz = *I(p.Add(a, v(u(y))+4))
	if bz < 1 {
		aq = by
		goto l
	}
	ap = an
	bA = bz + 9
aN:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if cg == 0 {
		goto aO
	}
	bC = 1
aP:
	bD = bC
	goto J
h:
	bt = aj
	goto I
g:
	*J(p.Add(a, u(d))) = as
	aj = 2
	goto h
E:
	ah = bj
	bl = bk + 9
	K = 0
aQ:
	bF = -1
	if 18446744073 < v(K) {
		as = bF
		goto g
	}
	cj = j(*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))))
	ar = K*1000000000 + cj
	if v(ar) < v(K) {
		as = bF
		goto g
	}
	bm = ah + 4
	bn = bl + -9
	if 9 < bn {
		ah = bm
		bl = bn
		K = ar
		goto aQ
	}
	bo = bm
	bG = ar
	goto F
H:
	bs = br + -9
	if 9 < bs {
		ai = ai + 4
		br = bs
		goto G
	}
	aj = bp
	goto h
l:
	bC = aq
	goto aP
aJ:
	cf = i(*B(p.Add(a, v(u(y))+12)))
	an = bu
	ao = cf
	N = 0
	goto s
t:
	*J(p.Add(a, u(d))) = bK
	aq = 2
	goto l
r:
	ce = i(*B(p.Add(a, v(u(y))+12)))
	if ce != 0 {
		goto aR
	}
	bJ = 9223372036854775807
aS:
	bK = bJ
	goto t
aR:
	bJ = j(-9223372036854775807 - 1)
	goto aS
aL:
	bL = N
	goto aM
u:
	aq = by
	goto l
aO:
	bB = bA + -9
	if 9 < bB {
		ap = ap + 4
		bA = bB
		goto aN
	}
	goto u
	goto u
}
func Fn13434(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, e, q, r, j, s, t, f, k, l, w, x, d, y i
	var z, n, A, C, D, o i
	_ = C
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		goto a
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(g)
	h = l0 + 141
	e = l0 + 228
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))))
	if r != g {
		f = c
		goto c
	}
	j = 0
	*I(p.Add(a, v(u(l0))+240)) = j
	*B(p.Add(a, v(u(l0))+244)) = b(j)
	s = *I(p.Add(a, v(u(l0))+228))
	Fn9058(m, s)
	a = m.M
	t = *I(p.Add(a, v(u(l0))+120))
	f = t
c:
	k = 80
	*I(p.Add(a, v(u(l0))+240)) = k
	*I(p.Add(a, v(u(l0))+228)) = h
	l = 0
	*B(p.Add(a, v(u(l0))+244)) = b(l)
	*I(p.Add(a, v(u(l0))+232)) = k
	*I(p.Add(a, v(u(l0))+236)) = q
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	d = m.T0[x].(func(*base.Module, i, i) i)(m, f, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+224)) = d
	z = *I(p.Add(a, v(u(l0))+120))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		o = l
		goto d
	}
	if d == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if A == h {
		goto a
	}
	C = Fn28758(m, e, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	o = e
d:
	*I(p.Add(a, v(u(l0))+224)) = o
a:
	return base.B2i32(c != 0)
b:
	return 0
}
func Fn13448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, q, e, r, f, s, t, w, x, y, z, A, C, D i
	var E, F, G, K, g, L, N, O, P, Q, R, S, T, U, V, W i
	var X, Y, k, Z, l i
	var n, aa, ab, ac, ad, ae, af j
	c = 0
	o = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, u(l0))) = 9948048
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(c)
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = ab
	d = 52
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = q
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = ac
	e = 64
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = r
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = ad
	f = 76
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = s
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = w
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 2))) = h(c)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 4))) = c
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 103, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 103, 1))) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 109, 2))) = h(c)
	*B(p.Add(a, v(u(l0))+108)) = b(E)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))) = b(F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = l0
	*I(p.Add(a, v(u(l0))+20)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 0
	*I(p.Add(a, u(l0))) = 9926012
	K = i(*B(p.Add(a, v(u(l2))+105)))
	*B(p.Add(a, v(u(l0))+105)) = b(K)
	g = Fn13019(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+98)) = b(g)
	if 1 < u((g+9)&255) {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+112))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+112)) = Q
b:
	S = i(*B(p.Add(a, v(u(l2))+98)))
	if S != 255 {
		l = 0
		goto c
	}
	T = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 608, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = V
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = l
	return l0
a:
	X = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if Y != 1 {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(l0))+36)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(k)
	Z = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, Z)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
d:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
}
func Fn13930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, f, g, w, x, c, l, n, d, o, q, y, e, z i
	var h, j, A, B, C, D, E, k, r i
	_ = C
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(s) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = *I(p.Add(a, v(u(b))+4))
	g = (l1<<2 + 7) & -8
	if u(t-f) < u(g) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = f + g
	c = f
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	w = Fn52150(m, b, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto c
	}
e:
	return 0
d:
	l = *I(p.Add(a, v(u(l0))+8))
	if l == 0 {
		goto f
	}
	n = 0
	d = n
	o = l
	q = n
g:
	y = *I(p.Add(a, v(u(l0))+4))
	e = y + d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = 0
	*I(p.Add(a, u(e))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))) = z
	j = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = h
	if j == h {
		k = o
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+8))
	k = E
h:
	r = q + 1
	if u(r) < u(k) {
		d = d + 4
		o = k
		q = r
		goto g
	}
f:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn14740(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, c, l, t, w, n, x, y, z i
	var A, o, q, r, s i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 300, 4)))
	if 50123 < u(f) {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 372, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	b = h
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if j == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	c = k
f:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	if l == 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w+l<<2+-4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 308, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if 50047 < u(f) {
		goto b
	}
	q = o + -11
	if 31 < u(q) {
		goto b
	}
	if i(1)<<(uint(q)%32)&-1073701375 != 0 {
		goto c
	}
b:
	if o&-3 == 33 {
		goto c
	}
g:
	r = c + 24
	if u(r) < u(k+j*24) {
		c = r
		goto f
	}
e:
	s = b + 112
	if u(s) < u(h+g*112) {
		b = s
		goto d
	}
a:
	return 0
c:
	return -10
h:
	return 0
}
func Fn14828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, o, a, e, f, q, r, s, g, k, t, w i
	var l, n j
	_ = t
	d = 0
	o = m.G0
	a = o - 80
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(d)
	l = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+64)), 0, 8))) = l
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8))) = l
	*H(p.Add(c, v(u(a))+52)) = h(d)
	*I(p.Add(c, v(u(a))+48)) = d
	*I(p.Add(c, v(u(a))+44)) = l2
	*I(p.Add(c, v(u(a))+40)) = l1
	*I(p.Add(c, v(u(a))+12)) = d
	*I(p.Add(c, v(u(a))+8)) = 8491
	e = 8
	f = Fn26360(m, l0, a+e, 1, e, a+40)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	r = i(*B(p.Add(c, v(u(a))+53)))
	*B(p.Add(c, u(l3))) = b(r)
	if l2 != 0 {
		goto a
	}
	s = i(*B(p.Add(c, v(u(a))+52)))
	if s&1 == 0 {
		goto a
	}
	n = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+32)), 0, 8))) = n
	*J(p.Add(c, v(u(a))+24)) = n
	g = 0
	*H(p.Add(c, v(u(a))+20)) = h(g)
	*J(p.Add(c, v(u(a))+12)) = 1
	*I(p.Add(c, v(u(a))+8)) = l1
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 76, 4))) = g
	*I(p.Add(c, v(u(a))+72)) = 8491
	k = 8
	t = Fn26360(m, l0, a+72, 1, k, a+k)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = a + 80
	return f
b:
	return 0
}
func Fn15116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, e, n, q, o, f, d, g, r, G, s, H, t, w, l, h i
	var x, c, K, y, z, k, L, N, O, P, Q, R, T, U, V, W i
	var A, X, Y, C, Z, aa, D, E i
	var ab, ac j
	F = m.G0
	e = F - 16
	m.G0 = e
	n = l1 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q != 0 {
		goto e
	}
	l = n
	h = n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x != 0 {
		D = x
		E = 0
		goto f
	}
	c = Fn9012(m, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l1
	y = c + 16
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(z)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if L < z {
		goto g
	}
	ab = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ab
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = N
h:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = A
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(c))+8)) = X
	*I(p.Add(a, u(h))) = c
	Y = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if C == A {
		goto i
	}
	*I(p.Add(a, u(l1))) = C
i:
	Z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, Z, c)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = aa + 1
	D = c
	E = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(E)
	*I(p.Add(a, u(l0))) = D
	m.G0 = e + 16
	return
e:
	f = n
	g = q
	o = f
	d = g
d:
	r = d + 16
	G = Fn15126(m, l2, r)
	a = m.M
	if -1 < base.I32_extend8_s(G) {
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		f = d
		g = s
		o = f
		d = g
		goto d
	}
	l = d
	h = d
	goto a
k:
	l = d
	h = t
	goto a
j:
	H = Fn15126(m, r, l2)
	a = m.M
	if -1 < base.I32_extend8_s(H) {
		l = d
		h = o
		goto a
	}
	t = d + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w != 0 {
		f = t
		g = w
		o = f
		d = g
		goto d
	}
	goto k
c:
	return
g:
	O = *I(p.Add(a, u(k)))
	P = *I(p.Add(a, v(u(k))+4))
	Fn7948(m, y, O, P)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto h
	}
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 4, 1))))
	if T != 1 {
		goto l
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < U {
		goto b
	}
	V = *I(p.Add(a, v(u(c))+16))
	W = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, V, W&2147483647)
	a = m.M
b:
	Fn9018(m, c, 32)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
l:
	if c == 0 {
		goto m
	}
	goto b
	goto b
}
func Fn15133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, f, w, g, d, c, h, j, b, x, l, y, z, A, n, e i
	var C, o, D, E, F, G, H, J, q, K, r, L, N, O, P, Q i
	var s, R, S i
	_, _, _, _, _, _ = D, E, L, N, R, S
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if f != 0 {
		goto d
	}
	g = 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l4 == 0 {
		goto a
	}
	c = l2
	h = l4
f:
	if c == g {
		goto a
	}
	if c == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if j != 0 {
		goto g
	}
	b = c
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	l = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if base.B2i32(x != l)&base.B2i32(y == l) != 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1070, 1))))
	if z&1 != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(b))+120))
	if A != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+204))
	if n != 0 {
		goto i
	}
	e = d
j:
	C = *I(p.Add(a, v(u(l0))+v(k[28])))
	if e == C {
		goto k
	}
	o = l0 + 3240
	D = Fn9546(m, o)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[28]))) = e
	E = Fn9550(m, o)
	a = m.M
k:
	F = *I(p.Add(a, v(u(b))+12))
	G = Fn15060(m, l0, l1, F, b+452, b+456, 0, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		goto l
	}
b:
	J = *I(p.Add(a, v(u(c))+4))
	q = h + -1
	if q != 0 {
		c = J
		h = q
		goto f
	}
a:
	K = *I(p.Add(a, v(u(l0))+v(k[28])))
	if d == K {
		goto m
	}
	r = l0 + 3240
	L = Fn9546(m, r)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[28]))) = d
	N = Fn9550(m, r)
	a = m.M
m:
	O = Fn15134(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	return O
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = w
	goto e
l:
	Q = *I(p.Add(a, v(u(l0))+v(k[28])))
	if d == Q {
		goto n
	}
	s = l0 + 3240
	R = Fn9546(m, s)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[28]))) = d
	S = Fn9550(m, s)
	a = m.M
n:
	return 1
g:
	b = j
	goto h
i:
	e = n
	goto j
c:
	return 0
}
func Fn15212(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, x, y, b, n, o, q, d, e, r, s, f, z i
	var t, w, g, h, A i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	j = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	k = (j - c) >> 2
	if u(k) < 3 {
		d = j
		e = c
		r = k
		goto c
	}
	l = c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, x, 4096)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	n = *I(p.Add(a, v(u(l0))+8))
	o = 2
	q = (n - b) >> (uint(o) % 32)
	if u(o) < u(q) {
		l = b
		goto d
	}
	d = n
	e = b
	r = q
c:
	switch r + -1 {
	case 0:
		s = 512
		goto a
	case 1:
		goto e
	default:
	}
f:
	if e == d {
		goto b
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, z, 4096)
	a = m.M
	t = f + 4
	if t != d {
		f = t
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if w == g {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (w-g+3)&-4
b:
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, A-h)
	a = m.M
h:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = s
	goto f
e:
	s = 1024
	goto a
}
func Fn15366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, c, E, b, d, ai, q, aj, F, ak, r, al, G, am, f, an i
	var g, H, J, K, s, L, e, ao, t, ap, N, aq, w, ar, O, as i
	var h, at, j, P, Q, R, x, T, U, au, av, y, aw, V, ax, z i
	var ay, W, az, k, aA, l, X, Y, Z, A, aa, aB, aC, aD, aE, B i
	var aF, ab, aG, C, aH, ac, aI, n, aJ, o, ad, ae, af, D, ag, aK i
	_, _, _, _, _, _, _, _ = aj, al, ap, ar, aw, ay, aF, aH
	ah = m.G0
	c = ah - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = l2
	E = 24
	b = l1 + E
	d = l0 + E
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	aj = base.B2i32(q < 0)
	if q < 0 {
		goto g
	}
	F = b
h:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	al = base.B2i32(r < 0)
	if r < 0 {
		goto i
	}
	G = d
j:
	am = *I(p.Add(a, v(u(d))+4))
	if r < 0 {
		goto k
	}
	f = r
l:
	an = *I(p.Add(a, v(u(b))+4))
	if q < 0 {
		goto m
	}
	g = q
n:
	if u(f) < u(g) {
		goto o
	}
	H = g
p:
	J = Fn9463(m, F, G, H)
	a = m.M
	if J != 0 {
		s = J
		goto c
	}
	if g == f {
		s = 0
		goto c
	}
	if u(g) < u(f) {
		goto q
	}
	K = 1
r:
	s = K
c:
	L = 0
	e = l2 + 24
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ap = base.B2i32(t < 0)
	if t < 0 {
		goto s
	}
	N = e
t:
	aq = *I(p.Add(a, u(b)))
	w = i(*S(p.Add(a, v(u(b))+11)))
	ar = base.B2i32(w < 0)
	if w < 0 {
		goto u
	}
	O = b
v:
	as = *I(p.Add(a, v(u(b))+4))
	if w < 0 {
		goto w
	}
	h = w
x:
	at = *I(p.Add(a, v(u(e))+4))
	if t < 0 {
		goto y
	}
	j = t
z:
	if u(h) < u(j) {
		goto A
	}
	P = j
B:
	Q = Fn9463(m, N, O, P)
	a = m.M
	if Q != 0 {
		x = Q
		goto d
	}
	if j == h {
		x = 0
		goto d
	}
	if u(j) < u(h) {
		goto C
	}
	R = 1
D:
	x = R
d:
	T = 0
	U = base.I32_extend8_s(base.B2i32(T < x) - base.B2i32(x < T))
	if base.I32_extend8_s(base.B2i32(L < s)-base.B2i32(s < L)) < 0 {
		goto E
	}
	if -1 < U {
		goto a
	}
	Fn15365(m, c+8, c+4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, u(b)))
	y = i(*S(p.Add(a, v(u(b))+11)))
	aw = base.B2i32(y < 0)
	if y < 0 {
		goto F
	}
	V = b
G:
	ax = *I(p.Add(a, u(d)))
	z = i(*S(p.Add(a, v(u(d))+11)))
	ay = base.B2i32(z < 0)
	if z < 0 {
		goto H
	}
	W = d
I:
	az = *I(p.Add(a, v(u(d))+4))
	if z < 0 {
		goto J
	}
	k = z
K:
	aA = *I(p.Add(a, v(u(b))+4))
	if y < 0 {
		goto L
	}
	l = y
M:
	if u(k) < u(l) {
		goto N
	}
	X = l
O:
	Y = Fn9463(m, V, W, X)
	a = m.M
	if Y != 0 {
		A = Y
		goto e
	}
	if l == k {
		A = 0
		goto e
	}
	if u(l) < u(k) {
		goto P
	}
	Z = 1
Q:
	A = Z
e:
	aa = 0
	if -1 < base.I32_extend8_s(base.B2i32(aa < A)-base.B2i32(A < aa)) {
		goto a
	}
	Fn15365(m, c+12, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
g:
	F = ai
	goto h
i:
	G = ak
	goto j
k:
	f = am
	goto l
m:
	g = an
	goto n
o:
	H = f
	goto p
q:
	K = -1
	goto r
s:
	N = ao
	goto t
u:
	O = aq
	goto v
w:
	h = as
	goto x
y:
	j = at
	goto z
A:
	P = h
	goto B
C:
	R = -1
	goto D
E:
	if -1 < U {
		goto R
	}
	Fn15365(m, c+12, c+4)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		goto a
	}
b:
	return
F:
	V = av
	goto G
H:
	W = ax
	goto I
J:
	k = az
	goto K
L:
	l = aA
	goto M
N:
	X = k
	goto O
P:
	Z = -1
	goto Q
R:
	Fn15365(m, c+12, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, u(e)))
	B = i(*S(p.Add(a, v(u(e))+11)))
	aF = base.B2i32(B < 0)
	if B < 0 {
		goto S
	}
	ab = e
T:
	aG = *I(p.Add(a, u(b)))
	C = i(*S(p.Add(a, v(u(b))+11)))
	aH = base.B2i32(C < 0)
	if C < 0 {
		goto U
	}
	ac = b
V:
	aI = *I(p.Add(a, v(u(b))+4))
	if C < 0 {
		goto W
	}
	n = C
X:
	aJ = *I(p.Add(a, v(u(e))+4))
	if B < 0 {
		goto Y
	}
	o = B
Z:
	if u(n) < u(o) {
		goto aa
	}
	ad = o
ab:
	ae = Fn9463(m, ab, ac, ad)
	a = m.M
	if ae != 0 {
		D = ae
		goto f
	}
	if o == n {
		D = 0
		goto f
	}
	if u(o) < u(n) {
		goto ac
	}
	af = 1
ad:
	D = af
f:
	ag = 0
	if -1 < base.I32_extend8_s(base.B2i32(ag < D)-base.B2i32(D < ag)) {
		goto a
	}
	Fn15365(m, c+8, c+4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
S:
	ab = aE
	goto T
U:
	ac = aG
	goto V
W:
	n = aI
	goto X
Y:
	o = aJ
	goto Z
aa:
	ad = n
	goto ab
ac:
	af = -1
	goto ad
}
func Fn15816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, l, d, e, f, g, n, h, o, q, r, s, t, w i
	_, _ = l, o
	j = m.G0
	b = j - 12032
	m.G0 = b
	c = 0
c:
	l = Fn12388(m, b+16+c)
	a = m.M
	d = c + 1200
	if d != 12000 {
		c = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 9969604
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = b + 16
	Fn16233(m, e, 2, 7)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12028, 4))) = 10282684
	if l1 != 0 {
		goto d
	}
	f = 2048
e:
	g = Fn23974(m, l0, e, f, b+12028)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+12)) = h
f:
	*I(p.Add(a, v(u(l0))+v(k[29]))) = b + 8
	if g != 0 {
		goto b
	}
	o = Fn15820(m, l0, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	Fn16220(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(l0))+v(k[29])))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[29]))) = w
	m.G0 = b + 12032
	return g
d:
	f = 2082
	goto e
a:
	return 0
g:
	Fn23920(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) {
	a := m.M
	var S, j, T, F, G, s, l, U, n, V, e, W, H, t, X, o i
	var w, x, J, K, L, y, z, c, A, q, Y, r, Z, N, aa, O i
	var d, g, ab, f, P, C, Q, D, E, ac, R, ad, h, ae, af, ag i
	_, _ = V, Z
	S = m.G0
	j = S - 16
	m.G0 = j
	Fn15861(m, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, 9969496, l11, l12, 1, l13, l14, l15, l16, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	F = 8
	G = j + F
	s = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17822316, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = *I(p.Add(a, v(u(l))+4))
	V = base.B2i32(n < s)
	if n < s {
		goto d
	}
	e = l + F
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if n < s {
		goto f
	}
	H = n
g:
	t = e + H*232 + -232
	if t == e {
		c = e
		goto h
	}
	X = base.I32_div_s(t-e, i(232))
	o = e
	w = X
i:
	x = i(u(w) >> 1)
	J = 232
	K = o + x*J
	L = Fn15885(m, o, t, K)
	a = m.M
	if L != 0 {
		goto j
	}
	y = K + J
k:
	if L != 0 {
		goto l
	}
	z = w + (x ^ -1)
m:
	if z != 0 {
		o = y
		w = z
		goto i
	}
	c = y
h:
	A = 0
	q = *I(p.Add(a, k[30]))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	r = *I(p.Add(a, v(u(q))+4))
	Z = base.B2i32(r < A)
	if r < A {
		goto n
	}
	N = q + 8
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if r < A {
		goto p
	}
	O = r
q:
	d = N + O*232
	g = d + -232
	ab = m.G0
	f = ab - 240
	m.G0 = f
	if c == g {
		h = d
		goto a
	}
	if g != d {
		goto r
	}
	h = c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = d
	*I(p.Add(a, u(G))) = h
	m.G0 = f + 240
	Fn15782(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn15799(m)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		ag = 0
		*B(p.Add(a, k[31])) = b(ag)
		m.G0 = j + 16
		return
	}
b:
	return
d:
	e = U
	goto e
f:
	H = W
	goto g
j:
	y = o
	goto k
l:
	z = x
	goto m
n:
	N = Y
	goto o
p:
	O = aa
	goto q
r:
	P = c + 232
	if P != g {
		goto s
	}
	base.MemoryCopy(m, f+8, c, i(232))
	C = d - g
	if C == 0 {
		goto t
	}
	base.MemoryCopy(m, c, P, C)
t:
	Q = c + C
	base.MemoryCopy(m, Q, f+8, i(232))
	h = Q
	goto a
s:
	if d+0 != d {
		goto u
	}
	D = d + -232
	base.MemoryCopy(m, f+8, D, i(232))
	E = D - c
	ac = base.I32_div_s(E, i(-232))
	R = d + ac*232
	if D == c {
		goto c
	}
	if E == 0 {
		goto c
	}
	base.MemoryCopy(m, R, c, E)
c:
	base.MemoryCopy(m, c, f+8, i(232))
	h = R
	goto a
u:
	ad = Fn15915(m, c, g, d)
	a = m.M
	h = ad
	goto a
}
func Fn15926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, h, d, g, c, t, k, e, w, l, x, y, f, z, n, A i
	var o, C, D, q, E, r, F, G, H i
	var K, L j
	_ = z
	s = m.G0
	h = 16
	d = s - h
	m.G0 = d
	g = l1 + h
	c = Fn15928(m, g, 1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	e = c + 8
	Fn15929(m, g, e, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		q = k
		goto b
	}
	l = 1
	*B(p.Add(a, v(u(l0))+8)) = b(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 1
	*J(p.Add(a, u(d))) = 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	z = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	n = e
e:
	A = *I(p.Add(a, v(u(c))+12))
	if f < 0 {
		goto f
	}
	o = f
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[C].(func(*base.Module, i, i, i, i, i))(m, x, n, o, d+8, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		q = l
		goto b
	}
	L = *J(p.Add(a, v(u(d))+8))
	*U(p.Add(a, v(u(c))+4)) = u(L)
	m.G0 = d + 16
	return
a:
	return
b:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = r
	if q == r {
		goto c
	}
	Fn15895(m, c+20, 0)
	a = m.M
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < F {
		goto c
	}
	G = *I(p.Add(a, u(e)))
	H = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
c:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
d:
	n = y
	goto e
f:
	o = A
	goto g
}
func Fn16050(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, o, g, q, r, e, h, s, t, w, x, y, c, l, f i
	var z, A, C, D, E, b i
	var F, G, H j
	d = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if n != 0 {
		b = d
		goto a
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if o == 1053 {
		b = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if q != 3 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	if r == 1064 {
		b = d
		goto a
	}
e:
	e = 0
	h = *I(p.Add(a, v(u(l0))+v(k[32])))
	if h&48 == e {
		c = e
		goto b
	}
	s = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706328, 1))))
	if t&1 == s {
		c = e
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+1024))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 17905328, 1))))
	c = base.B2i32(y&4 == 0)
b:
	l = 1
	if h&2048 != 0 {
		goto f
	}
	if c == 0 {
		f = l
		goto c
	}
f:
	F = *J(p.Add(a, v(u(l0))+v(k[33])))
	G = j(*U(p.Add(a, v(u(l0))+1528)))
	if v(F) < v(G) {
		f = l
		goto c
	}
	H = *J(p.Add(a, v(u(l0))+2264))
	*J(p.Add(a, v(u(l0))+2264)) = H + 1
	f = 0
c:
	z = i(*B(p.Add(a, v(u(l0))+v(k[34]))))
	if z != 1 {
		goto d
	}
	A = 0
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818893, 1))))
	if C&1 == A {
		goto d
	}
	D = Fn16051(m, 17822520, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	if f|D != 1 {
		b = 1
		goto a
	}
d:
	b = 0
a:
	return b
g:
	return 0
}
func Fn16140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, s, j, t, c, b, w, x, d, y, k, z, l, A, h, C i
	var n, o, D, E, F, G, H, g, J, q, K, r, L, e i
	_, _ = y, J
	f = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, u(l2)))
	t = base.I32_div_s(s-j, i(24))
	if u(t) < u(l1) {
		e = f
		goto b
	}
	c = j + l1*24
	b = c + -24
	if l0 == 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if w == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+-20)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+-13)), 0, 1))))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	k = d
e:
	switch k {
	case 0:
		goto a
	case 1:
		goto f
	default:
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d < 0 {
		goto g
	}
	l = b
h:
	n = l
i:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, o, n, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	if F == 0 {
		goto a
	}
	e = f
b:
	return e
a:
	e = 0
	goto b
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+-20)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+-13)), 0, 1))))
	J = base.B2i32(g < 0)
	if g < 0 {
		goto k
	}
	q = g
l:
	switch q {
	case 0:
		e = f
		goto b
	case 1:
		goto m
	default:
		goto a
	}
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d < 0 {
		goto n
	}
	h = b
o:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if C == 42 {
		goto a
	}
	n = h
	goto i
d:
	k = x
	goto e
g:
	l = z
	goto h
n:
	h = A
	goto o
j:
	return 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if g < 0 {
		goto p
	}
	r = b
q:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L == 42 {
		e = f
		goto b
	}
	goto a
k:
	q = H
	goto l
p:
	r = K
	goto q
}
func Fn16694(m *base.Module, l0 int32) {
	a := m.M
	var n, d, o, q, r, e, s, f, t, w, x, y, g, z, A, C i
	var D, E, h, F, G, j, H, c, k, J, K, L, N, l, O, P i
	_ = F
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(n)
	d = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 776, 4)))
	m.T0[q].(func(*base.Module, i))(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		goto c
	}
	Fn28407(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 732, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 732, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 1 {
		goto e
	}
d:
	E = *I(p.Add(a, v(u(l0))+24))
	if E != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+12))
	if h == 0 {
		goto b
	}
	F = Fn28206(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 184, 4)))
	if H == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(j))+4))
	k = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 468, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, c, k, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
f:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = l
	*B(p.Add(a, v(u(c))+177)) = b(l)
	return
a:
	return
b:
	return
e:
	O = *I(p.Add(a, v(u(l0))+4))
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 106, 1))) = b(P)
	goto b
}
func Fn17378(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, c, k, l, d, n, o, e, q, r, f, s i
	_ = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10035672
	g = Fn17278(m, l0+220)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if j != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		k = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+196)))
	if l != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		n = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+176)))
	if o != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		q = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		s = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, j, k, o, g, q, b, r, s, t, c, e, l, w, d, x i
	var y, f, z, h, A i
	if l1 == l2 {
		h = l1
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if n != 91 {
		h = l1
		goto c
	}
	j = l1 + 1
	if j == l2 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	o = base.B2i32(k == 94)
	g = Fn17825(m, l0, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if k == 94 {
		goto e
	}
	b = j
f:
	if b == l2 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r&1008 == 512 {
		c = b
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if s != 93 {
		c = b
		goto d
	}
	Fn17826(m, g, 93)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = b + 1
d:
	if c != l2 {
		goto g
	}
	d = c
h:
	if d == l2 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if x != 45 {
		f = d
		goto i
	}
	Fn17826(m, g, 45)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = d + 1
i:
	if f == l2 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if z != 93 {
		goto a
	}
	h = f + 1
c:
	return h
a:
	Fn17828(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
e:
	b = l1 + 2
	goto f
g:
	e = c
j:
	l = Fn17827(m, l0, e, l2, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e != l {
		e = l
		goto j
	}
	d = e
	goto h
}
func Fn17979(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn17963(m, l0, 10, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn17980(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn17963(m, l0, 9, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn17983(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn17963(m, l0, 13, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn17984(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn17963(m, l0, 14, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn18142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, g, r, s, e, t, w, x, y, z, A, C, D, d i
	var f, h, E, F, j, G, H, l, J, K, n i
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	e = m.T0[s].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	if e == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn52382(m, c, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 40 < u(z) {
		goto c
	}
	A = Fn28750(m, l1, 40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
c:
	D = *I(p.Add(a, u(l1)))
	d = D
	f = 0
d:
	h = c + f
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(E)>>4))), 10044560, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(F)
	j = 1
	G = i(*B(p.Add(a, u(h))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G&15+i(k[35]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))) = b(H)
	l = f + j
	if l != 20 {
		d = d + 2
		f = l
		goto d
	}
	J = 0
	*B(p.Add(a, v(u(l0))+106)) = b(J)
	*I(p.Add(a, v(u(l1))+4)) = 40
	n = l1
e:
	m.G0 = c + 32
	return n
a:
	return 0
b:
	K = 1
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	n = 0
	goto e
}
func Fn18663(m *base.Module, l0 int32, l1 float64, l2 int32) float64 {
	a := m.M
	var l, b, n, o, q i
	var e, f, r, g, s, c d
	var h, k j
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if n != 0 {
		goto b
	}
	e = d(1)
	if base.F64_lt(l1, e) != 0 {
		goto c
	}
	f = e
d:
	c = f
a:
	m.G0 = b + 32
	return c
b:
	if base.F64_lt(l1, d(1)) != 0 {
		c = l1
		goto a
	}
	if base.F64_le(l1, d(10)) == 0 {
		goto e
	}
	c = base.F64_sqrt(l1)
	goto a
c:
	f = l1
	goto d
e:
	if base.F64_ge(l1, d(11)) == 0 {
		goto f
	}
	h = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = h
	*J(p.Add(a, v(u(b))+16)) = h
	r = Fn18664(m, l0, b+16, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	c = r
	goto a
f:
	k = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	*J(p.Add(a, v(u(b))+8)) = k
	g = base.F64_add(l1, d(-10))
	s = Fn18664(m, l0, b+8, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = base.F64_add(base.F64_mul(base.F64_sqrt(l1), base.F64_sub(d(1), g)), base.F64_mul(g, s))
		goto a
	}
g:
	return d(0)
}
func Fn19033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, q, r, s, g, c, t, w, x i
	var y, h i
	var z, A d
	e = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = 16
	b = Fn52206(m, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	*I(p.Add(a, u(b))) = 10035608
	*I(p.Add(a, v(u(b))+4)) = 0
c:
	o = Fn28843(m, l2, (k-j)>>2, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		h = 1
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+8))
	s = *I(p.Add(a, v(u(l2))+12))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = 16
	c = Fn52206(m, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
	*I(p.Add(a, u(c))) = 10035608
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	x = Fn28843(m, l2, (s-r)>>2, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
d:
	return h
b:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, k, e, b, l, n, o, q, r, s, f, c, t, w, x i
	var y, g i
	var z, A j
	d = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = 16
	b = Fn52206(m, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	*I(p.Add(a, u(b))) = 9823668
	*I(p.Add(a, v(u(b))+4)) = 0
c:
	o = Fn28843(m, l2, (k-h)>>2, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		g = 1
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+8))
	s = *I(p.Add(a, v(u(l2))+12))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = 16
	c = Fn52206(m, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
	*I(p.Add(a, u(c))) = 9823668
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	x = Fn28843(m, l2, (s-r)>>2, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
d:
	return g
b:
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, k, e, b, l, n, o, q, r, s, f, c, t, w, x i
	var y, g i
	var z, A j
	d = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	e = 16
	b = Fn52206(m, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	*I(p.Add(a, u(b))) = 9971128
	*I(p.Add(a, v(u(b))+4)) = 0
c:
	o = Fn28843(m, l2, (k-h)>>2, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		g = 1
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+8))
	s = *I(p.Add(a, v(u(l2))+12))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = 16
	c = Fn52206(m, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
	*I(p.Add(a, u(c))) = 9971128
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	x = Fn28843(m, l2, (s-r)>>2, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
d:
	return g
b:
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
a:
	return 0
e:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, f, e, o, g, q, r, s, d, t, b, h, j, k, l i
	var w, x, y, z, A i
	n = m.G0
	c = l2
	f = l3
f:
	if f != 0 {
		b = f
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(o-g) < 16 {
		goto g
	}
	*I(p.Add(a, v(u(e))+4)) = g + 16
	d = g
h:
	if d != 0 {
		goto i
	}
	b = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = b
	h = *I(p.Add(a, u(c)))
	switch h {
	case 0:
		k = b
		l = b
		goto b
	case 1, 2, 3:
		j = b
		goto c
	case 4:
		goto d
	default:
	}
	switch h + -100 {
	case 0:
		goto j
	case 1:
		goto d
	default:
	}
k:
	return
j:
	z = *I(p.Add(a, v(u(c))+24))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A<<2)), 0, 4))) = b
	goto k
g:
	q = Fn52150(m, e, 16)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto h
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	*J(p.Add(a, v(u(d))+4)) = 0
	t = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = t
	b = d
	goto a
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn19060(m, l0, l1, w, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	c = y
	f = l
	goto f
c:
	k = j
	l = 0
	goto b
d:
	j = 0
	goto c
}
func Fn19151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, n, w, g, x, o, y, q, z, f, d, A, C, D, E i
	var F, G, k, r, K i
	var c, s, l j
	e = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	t = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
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
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = s
	y = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = z
	*I(p.Add(a, v(u(q))+8)) = l0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = l
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	d = 0
	*I(p.Add(a, v(u(l0))+112)) = d
	*I(p.Add(a, v(u(l0))+120)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = d
	*I(p.Add(a, u(l0))) = 9978124
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(d)
	*H(p.Add(a, v(u(l0))+208)) = h(d)
	*B(p.Add(a, v(u(l0))+198)) = b(f)
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(A)
	*J(p.Add(a, v(u(l0))+160)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+167)), 0, 4))) = d
	C = i(*B(p.Add(a, v(u(l0))+111)))
	D = C | 4
	*B(p.Add(a, v(u(l0))+111)) = b(D)
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1024, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 76, 4)))
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 496, 1))) = b(r)
	K = *I(p.Add(a, v(u(k))+424))
	*I(p.Add(a, v(u(k))+424)) = K + r
	return l0
}
func Fn19267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, d, h, k, l, n, o, e, q, f, r, s, t, w, g, x i
	var y, z, A, C i
	var D, E, F j
	_ = t
	c = l5
	d = l6
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l7
	*B(p.Add(a, v(u(l0))+21)) = b(d)
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = l4
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, u(l0))) = 10116532
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 97, 1))))
	if k != 1 {
		goto b
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 172, 1))) = b(l)
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 8)))
	E = j(*U(p.Add(a, v(u(l4))+164)))
	if j(v(D)>>(uint(E)%64))&1 == 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1698, 1))))
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(l2))+1697)))
	if o != 0 {
		goto a
	}
	e = 1
	*B(p.Add(a, v(u(l2))+1697)) = b(e)
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1706, 1))))
	if q != e {
		goto a
	}
	f = *I(p.Add(a, v(u(l2))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 260, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, f, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	if c == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 244, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = x | 2
d:
	if d == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 244, 4)))
	z = *I(p.Add(a, v(u(l4))+192))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 168, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 300, 4)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 160, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8))) = F
b:
	return l0
c:
	return 0
}
func Fn19391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var f, y, e, z, A, C, o, D, c, q, E, g, F, r, j, G i
	var s, K, d, t, L, k, N, w, l, O, x, P, Q, R, S, T i
	var n i
	f = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	*I(p.Add(a, v(u(e))+4)) = f
	z = Fn19382(m, l0, l2, l4, f, e+8, e+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		n = f
		goto b
	}
	if l6 != 0 {
		j = l6
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = Fn9693(m, 120, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	j = 0
c:
	if l8 != 0 {
		l = l8
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = Fn9693(m, 120, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	l = 0
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = Fn9693(m, 264, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x == 0 {
		n = f
		goto b
	}
	Q = *I(p.Add(a, v(u(e))+8))
	R = *I(p.Add(a, v(u(e))+4))
	S = Fn17413(m, x, l1, l2, l3, l4, Q, R, l5, j, l7, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = S
b:
	m.G0 = e + 16
	return n
a:
	return 0
e:
	c = Fn12990(m, o)
	a = m.M
	q = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(q)
	*I(p.Add(a, u(c))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*I(p.Add(a, v(u(c))+48)) = q
	*I(p.Add(a, v(u(c))+44)) = 15060140
	E = 257
	*H(p.Add(a, v(u(c))+105)) = h(E)
	*I(p.Add(a, v(u(c))+80)) = 0
	g = 1
	*B(p.Add(a, v(u(c))+103)) = b(g)
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	F = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if F&4096 != 0 {
		goto g
	}
	r = 3
h:
	*I(p.Add(a, v(u(c))+52)) = r
	j = c
	goto c
g:
	r = g
	goto h
f:
	d = Fn12990(m, s)
	a = m.M
	t = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(t)
	*I(p.Add(a, u(d))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = 0
	*I(p.Add(a, v(u(d))+48)) = t
	*I(p.Add(a, v(u(d))+44)) = 15060140
	L = 257
	*H(p.Add(a, v(u(d))+105)) = h(L)
	*I(p.Add(a, v(u(d))+80)) = 0
	k = 1
	*B(p.Add(a, v(u(d))+103)) = b(k)
	*B(p.Add(a, v(u(d))+64)) = b(k)
	*J(p.Add(a, v(u(d))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	N = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if N&4096 != 0 {
		goto i
	}
	w = 3
j:
	*I(p.Add(a, v(u(d))+52)) = w
	l = d
	goto d
i:
	w = k
	goto j
}
func Fn20538(m *base.Module, l0 int32) int32 {
	var h u
	a := m.M
	var c, F, b, G, r, f, H, j, J, s, t, K, L, N, w, O i
	var d, P, Q, R, l, x, S, T, y, z, V, W, g, X, Y, e i
	var n, Z, o, q, aa, A, ab, B, C, D, E i
	_, _, _, _, _, _ = H, O, P, V, W, ab
	c = l0 + 1984
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = l0 + 1992
	f = *I(p.Add(a, v(u(c))+4))
	H = base.B2i32(f < 0)
	if f < 0 {
		j = G
	} else {
		j = r
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f < 0 {
		s = J
	} else {
		s = f
	}
	Fn20540(m, b+4, j, j+s<<2, 10213196, b+15, b+14)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if t == K {
	} else {
		L = *I(p.Add(a, v(u(c))+8))
		N = *I(p.Add(a, v(u(c))+4))
		if N < 0 {
			w = L
		} else {
			w = r
		}
		O = Fn20541(m, c, (t-w)>>2)
		a = m.M
	}
	m.G0 = b + 16
	d = 0
	for {
		if u(d) < 8 {
			z = d * 28
			V = *I(p.Add(a, base.MemoryEA(m, v(u(l0+6408+z)), 0, 4)))
			W = *I(p.Add(a, base.MemoryEA(m, v(u(l0+6632+z)), 0, 4)))
			g = l0 + 5992 + d*52
			X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			if X == 0 {
			} else {
				Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
				if Y == 0 {
				} else {
					e = g + 12
					for {
						h++
						if h&16383 == 0 {
							base.SpinRelax()
						}
						n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
						Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(n), base.Ui32(n|-2147483648)))
						if n != Z {
							continue
						}
						break
						break
					}
					o = g + 8
					for {
						h++
						if h&16383 == 0 {
							base.SpinRelax()
						}
						q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
						aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(q), base.Ui32(q+1)))
						if q != aa {
							continue
						}
						break
						break
					}
					A = 2147483647
					ab = Fn9368(m, o, A)
					a = m.M
					B = *I(p.Add(a, u(e)))
					if B&A == 0 {
					} else {
						C = B
						for {
							D = 0
							Fn9503(m, e, D, C, D)
							a = m.M
							E = *I(p.Add(a, u(e)))
							if E&2147483647 != 0 {
								C = E
								continue
							}
							break
							break
						}
					}
				}
			}
			d = d + 1
			continue
		}
		break
		break
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[36]))), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1988, 4)))
	if -1 < Q {
	} else {
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1992, 4)))
		Fn9058(m, R)
		a = m.M
	}
	l = 1984
	for {
		x = l0 + l
		S = *I(p.Add(a, base.MemoryEA(m, v(u(x+-244)), 0, 4)))
		if -1 < S {
		} else {
			T = *I(p.Add(a, base.MemoryEA(m, v(u(x+-240)), 0, 4)))
			Fn9058(m, T)
			a = m.M
		}
		y = l + -248
		if y != 0 {
			l = y
			continue
		}
		break
		break
	}
	return l0
}
func Fn20858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, c, n, o, q, r, s, t, w, x, y, j, k, e, z i
	var g, A, C, D, d, h i
	f = 0
	l = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 39
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1029, 1))) = b(n)
	o = *I(p.Add(a, v(u(c))+512))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	*I(p.Add(a, v(u(c))+512)) = o | q
	r = *I(p.Add(a, v(u(c))+516))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*I(p.Add(a, v(u(c))+516)) = r | s
	t = *I(p.Add(a, v(u(c))+76))
	w = *I(p.Add(a, v(u(l0))+220))
	x = Fn25499(m, t, l1, w, 1, f, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = f
		goto b
	}
	j = 24
	k = l0 + j
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1048, 4))) = k
	e = *I(p.Add(a, v(u(l1))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(z-g) < u(j) {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 24
	d = g
d:
	if d == 0 {
		h = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = k
	*I(p.Add(a, v(u(d))+12)) = 0
	*J(p.Add(a, v(u(d))+4)) = 281474976710656
	*I(p.Add(a, u(d))) = 10280804
	h = d
b:
	return h
a:
	return 0
c:
	A = Fn52150(m, e, 24)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = A
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, e, t, w, g, h, k, l, x, n, y, z, f, A, o i
	var C, D, E, q, d i
	var r j
	s = m.G0
	c = s - 32
	m.G0 = c
	e = 1
	t = Fn13023(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1084, 4)))
	if l == g {
		n = g
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 148, 4)))
	n = x
c:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	y = *I(p.Add(a, v(u(l0))+120))
	z = *I(p.Add(a, v(u(l0))+124))
	*J(p.Add(a, v(u(c))+16)) = r
	f = Fn21340(m, h, c+16, 0, n, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	if 9 < u(o) {
		goto d
	}
	if i(1)<<(uint(o)%32)&782 != 0 {
		goto e
	}
d:
	C = *I(p.Add(a, v(u(l1))+4))
	D = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, u(c))) = D
	Fn24163(m, C, l0+112, 4008, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 32
	return d
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	q = 0
	*B(p.Add(a, v(u(k))+1040)) = b(q)
	d = q
	goto b
}
func Fn22192(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, q, r, d, s, t, w, x, y, z, A, C, e i
	var D, E, f, F, G, H, K, L, N, O, P, Q, R, S i
	var T, U, c, g, V, h j
	_, _ = C, R
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 456, 4)))
	if n == 0 {
		goto e
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	m.T0[q].(func(*base.Module, i))(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return
e:
	d = *I(p.Add(a, v(u(l0))+4))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 312, 8)))
	if T == 0 {
		goto c
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 8)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 332, 4)))
	if x != 0 {
		goto d
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	C = Fn9546(m, A)
	a = m.M
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	f = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+4))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 312, 8)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if v(g) <= v(c) {
		goto a
	}
	if v(U) < v(g) {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6016, 4)))
	if H != 0 {
		goto f
	}
	h = 0
g:
	if v(c) <= v(h) {
		goto a
	}
	*J(p.Add(a, v(u(e))+16)) = c
a:
	L = i(*B(p.Add(a, v(u(l0))+32)))
	if L != 1 {
		goto h
	}
	N = 0
	*B(p.Add(a, v(u(l0))+32)) = b(N)
h:
	O = i(*B(p.Add(a, v(u(l0))+33)))
	if O != 1 {
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+128))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = Fn9550(m, Q)
	a = m.M
	S = 0
	*B(p.Add(a, v(u(l0))+33)) = b(S)
c:
	return
b:
	return
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6020, 4)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	h = V
	goto g
}
func Fn22691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, e, D, E, l, F, n, d, c, o, G, q, H, J, K, f i
	var L, r, N, s, O, P, Q, g, R, T, t, U, V, h, W, X i
	var Y, Z, k i
	var aa, w, x, ab, y, z, A j
	C = m.G0
	e = C - 16
	m.G0 = e
	Fn22690(m, e+14, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if E != 0 {
		goto i
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(l)
	k = l
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(k)
	m.G0 = e + 16
	return
a:
	return
i:
	F = i(*B(p.Add(a, v(u(e))+14)))
	if F == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
		k = 1
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = n + 8
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if l5 == 0 {
		goto j
	}
	o = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o < G {
		w = 0
		goto c
	}
	q = 1
	if c == 0 {
		f = q
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if H != 1919252592 {
		f = q
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if K != 0 {
		goto e
	}
	f = 66306
d:
	*I(p.Add(a, u(d))) = f
	x = 0
k:
	A = x
l:
	T = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17902004, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	if V < T {
		goto m
	}
	h = l1 + 4
n:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, t, h, h+base.I32_wrap_i64(A)<<1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = Y + l3
	k = 1
	goto b
j:
	r = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r < N {
		y = 0
		goto f
	}
	s = 1
	if c == 0 {
		g = s
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if O != 1919252592 {
		g = s
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if P != 0 {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if Q != 0 {
		goto h
	}
	g = 66306
g:
	*I(p.Add(a, u(d))) = g
	z = 0
o:
	A = z
	goto l
c:
	x = w
	goto k
e:
	L = *I(p.Add(a, v(u(c))+20))
	aa = Fn59129(m, L, o, d)
	a = m.M
	w = aa
	goto c
f:
	z = y
	goto o
h:
	R = *I(p.Add(a, v(u(c))+20))
	ab = Fn59146(m, R, r, d)
	a = m.M
	y = ab
	goto f
m:
	h = U
	goto n
}
func Fn22993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, d, c, k, l, n, e, o, q, r, s, t, w, f, x i
	var y, z, g i
	var A j
	h = m.G0
	a = h - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 10274020
	*I(p.Add(b, v(u(a))+16)) = 13553
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	d = 24
	c = 0
	Fn22995(m, a+d, l0+d, l1, a+8, c, c, c, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	t = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 1))))
	w = *I(p.Add(b, v(u(a))+20))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	if f == 0 {
		goto c
	}
	x = *I(p.Add(b, v(u(a))+8))
	m.T0[f].(func(*base.Module, i))(m, x)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
c:
	m.G0 = a + 32
	if t&1 != 0 {
		goto e
	}
	g = -1
f:
	return g
b:
	l = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(n)), 4, 4)))
	if e == 0 {
		goto g
	}
	o = *I(p.Add(b, v(u(a))+8))
	m.T0[e].(func(*base.Module, i))(m, o)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
a:
	return 0
h:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = s
	goto f
}
func Fn23001(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, c, k, l, n, d, o, q, r, s, t, w, e, x, y i
	var z, f, g i
	var A j
	h = m.G0
	a = h - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 10274188
	*I(p.Add(b, v(u(a))+20)) = 13557
	*I(p.Add(b, v(u(a))+16)) = l1
	*I(p.Add(b, v(u(a))+12)) = l0
	c = 0
	Fn12352(m, a+30, l0+24, l1, a+12, c, c, c, c)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 1))))
	t = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	w = *I(p.Add(b, v(u(a))+24))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	if e == 0 {
		goto c
	}
	x = *I(p.Add(b, v(u(a))+12))
	m.T0[e].(func(*base.Module, i))(m, x)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
c:
	m.G0 = a + 32
	f = 1
	if t&f != 0 {
		goto e
	}
	g = f
f:
	return g
b:
	l = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == 0 {
		goto g
	}
	o = *I(p.Add(b, v(u(a))+12))
	m.T0[d].(func(*base.Module, i))(m, o)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
a:
	return 0
h:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = s
	goto f
}
func Fn23512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, q, e, r, s, t, w, f, x, y, z i
	var A, B, C, E, F, g, h, G, H, b i
	var J, K d
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = Fn16390(m, k, 20000, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = 1
		goto b
	}
	if l2 == 0 {
		goto c
	}
	o = Fn23741(m, l0, 40)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		b = 1
		goto b
	}
c:
	e = 1
	r = Fn23740(m, l0, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = e
		goto b
	}
	t = Fn23740(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		b = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, v(u(l1))+4))
	if u(x+16) <= u(f) {
		goto d
	}
	y = Fn28751(m, l1, f+255, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		b = e
		goto b
	}
d:
	if l2 == 0 {
		goto e
	}
	A = Fn23741(m, l0, 41)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		b = e
		goto b
	}
e:
	C = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, v(u(l1))+4))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C+E)), 0, 8))) = J
	F = *I(p.Add(a, v(u(l1))+4))
	g = 8
	h = F + g
	*I(p.Add(a, v(u(l1))+4)) = h
	G = *I(p.Add(a, u(l1)))
	K = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(G+h)), 0, 8))) = K
	H = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = H + g
	b = 0
b:
	m.G0 = c + 16
	return b
a:
	return 0
}
func Fn23648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, f, g, x, h, y, z, d, k, b, A, l, B, C, n, o i
	var D i
	var E, F, q, G, r, e, H, c, s, t j
	w = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f != 0 {
		d = f
		goto c
	}
	g = Fn9012(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = Fn23618(m, g, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+28)) = h
	d = h
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = k + 1
	b = Fn23546(m, d, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l
	*J(p.Add(a, v(u(b))+4)) = 0
	F = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = F&-9007199254740992 | 2199023255579
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = q
	*I(p.Add(a, u(b))) = 10277712
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(b))+24)) = B
	*J(p.Add(a, v(u(b))+16)) = q | 2199023255560
	C = *I(p.Add(a, v(u(l1))+8))
	G = *J(p.Add(a, v(u(l1))+16))
	n = base.I32_wrap_i64(j(v(G)>>9)) & 1073741823
	r = *J(p.Add(a, v(u(b))+16))
	e = r | 2199023255552
	*J(p.Add(a, v(u(b))+16)) = e
	o = *I(p.Add(a, v(u(b))+8))
	if o == l {
		c = e
		goto b
	}
	if r&8 != 0 {
		c = e
		goto b
	}
	Fn9058(m, o+-9)
	a = m.M
	H = *J(p.Add(a, v(u(b))+16))
	c = H
b:
	*I(p.Add(a, v(u(b))+8)) = C
	s = 9
	if base.I32_wrap_i64(j(v(c)>>(uint(s)%64)))&1073741823 == n {
		goto e
	}
	t = c&-4947802324489 | base.I64_extend_i32_u(n)<<(uint(s)%64)
f:
	*J(p.Add(a, v(u(b))+16)) = t | 8
	D = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(b))+4)) = D
	return
d:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9018(m, g, 24)
	a = m.M
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
a:
	return
e:
	t = c
	goto f
}
func Fn24037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, l, R, S, n, o, T, U, q, r, s, V, W, t, w i
	var X, Y, c, d, x, y, Z, z, A, aa, ab, B, C, D, E, F i
	var ac, ad, G, ae i
	var f, H, K, g, h, k, L, N, O, P, e j
	Q = m.G0
	b = Q - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+S<<(uint(n)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+o&255<<(uint(n)%32))), 0, 4)))
	f = *J(p.Add(a, u(l1)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	*J(p.Add(a, u(b))) = f
	K = f + 4294967296
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = K
	*J(p.Add(a, v(u(b))+16)) = K
	*J(p.Add(a, v(u(b))+48)) = H
	*J(p.Add(a, v(u(b))+40)) = f
	q = b + 24
	g = *J(p.Add(a, u(b)))
	h = 32
	r = base.I32_wrap_i64(j(v(g) >> (uint(h) % 64)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	L = j(v(k) >> (uint(h) % 64))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	O = j(v(N) >> (uint(h) % 64))
	if L == O {
		E = r
	} else {
		s = base.I32_wrap_i64(g)
		V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
		t = 2
		w = base.I32_wrap_i64(k)
		X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
		c = base.I32_wrap_i64(L)
		d = r
		for {
			x = 6
			y = 67108860
			Z = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<(uint(t)%32)+i(u(d)>>(uint(x)%32))&y)), 0, 4)))
			z = 255
			A = 2
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(X+Y<<(uint(t)%32)+i(u(c)>>(uint(x)%32))&y)), 0, 4)))
			ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+c&z<<(uint(A)%32))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(Z+d&z<<(uint(A)%32))), 0, 4))) = ab
			B = 1
			C = d + B
			D = c + B
			if base.I32_wrap_i64(O) != D {
				c = D
				d = C
				continue
			}
			break
			break
		}
		E = C
	}
	P = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = N&-4294967296 | k&P
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = base.I64_extend_i32_u(E)<<32 | g&P
	e = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = e
	F = base.I32_wrap_i64(e)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	G = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad<<(uint(G)%32)+base.I32_wrap_i64(j(v(e)>>38))&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+base.I32_wrap_i64(j(v(e)>>32))&255<<(uint(G)%32))), 0, 4))) = U
	m.G0 = b + 64
	return
}
func Fn24090(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, x, y, b, n, o, q, d, e, r, s, f, z i
	var t, w, g, h, A i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	j = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	k = (j - c) >> 2
	if u(k) < 3 {
		d = j
		e = c
		r = k
		goto c
	}
	l = c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, x, 4096)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	n = *I(p.Add(a, v(u(l0))+8))
	o = 2
	q = (n - b) >> (uint(o) % 32)
	if u(o) < u(q) {
		l = b
		goto d
	}
	d = n
	e = b
	r = q
c:
	switch r + -1 {
	case 0:
		s = 256
		goto a
	case 1:
		goto e
	default:
	}
f:
	if e == d {
		goto b
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, z, 4096)
	a = m.M
	t = f + 4
	if t != d {
		f = t
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if w == g {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (w-g+3)&-4
b:
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, A-h)
	a = m.M
h:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = s
	goto f
e:
	s = 512
	goto a
}
func Fn24105(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, n, o, q, f, g, r, s, t, h, l, j, w, x i
	var y, k i
	d = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if c == e {
		f = d
	} else {
		if e == 0 {
			f = 1
		} else {
			if e == 15060140 {
				f = 1
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
				q = Fn9471(m, n, o)
				a = m.M
				f = base.B2i32(c == 15060140) | base.B2i32(q == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6332, 1))) = b(f)
	g = *I(p.Add(a, v(u(l0))+1752))
	if c == g {
		h = d
	} else {
		if g == 0 {
			h = d
		} else {
			if g == 15060140 {
				h = d
			} else {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
				t = Fn9471(m, r, s)
				a = m.M
				h = base.B2i32(c == 15060140) | base.B2i32(t == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6333, 1))) = b(h)
	l = 1
	j = *I(p.Add(a, v(u(l0))+1732))
	if c == j {
		k = l
	} else {
		if j == 0 {
			k = l
		} else {
			if j == 15060140 {
				k = l
			} else {
				w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
				y = Fn9471(m, w, x)
				a = m.M
				k = base.B2i32(c == 15060140) | base.B2i32(y == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6334, 1))) = b(k)
	return
}
func Fn24805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, d, x, y, z, h, e, j, k, A, f, l, g, B, C, n i
	var o, D, E, b, q, r, s, t, F, G, H, c i
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = Fn16390(m, x, 20000, d+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		c = 1
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if j == 0 {
		b = h
		q = e
		goto c
	}
	k = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	f = A + k
	l = e
	g = j
d:
	B = Fn10178(m, g+-24, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		c = k
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o != 0 {
		f = f + 1
		l = n
		g = o
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, v(u(l1))+12))
	b = E
	q = D
c:
	r = 0
	if q == 14814388 {
		c = r
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = t
	if t != 14814388 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = s
e:
	F = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(b))+64)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(b))+72)) = G + H
	c = r
a:
	m.G0 = d + 16
	return c
b:
	return 0
}
func Fn24903(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn24887(m, l0, 10, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn24904(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn24887(m, l0, 9, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn24906(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn24887(m, l0, 13, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn24907(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var o, a, c, d, e, f, g, k, q, r, s, t, w, x, y, z i
	var A, B i
	var l, n, C j
	_, _, _, _ = s, w, y, A
	o = m.G0
	a = o - 48
	m.G0 = a
	l = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = l
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = l
	*J(p.Add(b, v(u(a))+24)) = l1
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
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 46, 2))) = h(e)
	n = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = n
	*J(p.Add(b, v(u(a))+8)) = n
	*J(p.Add(b, u(a))) = l2
	if v(l2) < 2147483648 {
		goto h
	}
	f = 470
i:
	if -1 < l2 {
		goto j
	}
	g = 278
k:
	if v(l2) < 4294967296 {
		goto l
	}
	k = g
m:
	*H(p.Add(b, v(u(a))+22)) = h(k)
	Fn24887(m, l0, 14, a+24, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto n
	}
	y = Fn17561(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn17561(m, a+24)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 48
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
h:
	f = 502
	goto i
j:
	g = 406
	goto k
l:
	k = f
	goto m
n:
	r = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	s = Fn17561(m, a)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn17561(m, a+24)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
a:
	return
}
func Fn25210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c i
	var d j
	f = l1
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = d
	*J(p.Add(a, v(u(l0))+16)) = 8796093024256
	e = 18399584
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, u(l0))) = d
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = c
	*I(p.Add(a, v(u(l0))+36)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4))) = c
	*I(p.Add(a, v(u(l0))+72)) = c
	*B(p.Add(a, v(u(l0))+70)) = b(f)
	*H(p.Add(a, v(u(l0))+68)) = h(c)
	*I(p.Add(a, v(u(l0))+56)) = 14814388
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 608, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+624)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+616)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4))) = c
	*J(p.Add(a, v(u(l0))+644)) = 1
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+44)) = c
	*I(p.Add(a, v(u(l0))+48)) = l0 + 52
	*J(p.Add(a, v(u(l0))+632)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+640)), 0, 4))) = c
	*I(p.Add(a, v(u(l0))+588)) = c
	*B(p.Add(a, v(u(l0))+76)) = b(c)
	return l0
}
func Fn25216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, n, o, f, q, c, r, s, t, d, b, w, e, x, y i
	var g, z, h, j, A i
	k = m.G0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 70, 1))))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+44))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1508, 4)))
	if u(o) <= u(n) {
		goto a
	}
c:
	f = l0 + 4
	q = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, v(u(l0))+8))
	if u(q-c) < 248 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = c + 248
	d = c
e:
	if d == 0 {
		goto a
	}
	b = Fn25206(m, d, f, l2, l3, l4, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, v(u(b))+236)) = x
	*I(p.Add(a, v(u(l0))+48)) = b + 236
	y = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = y + 1
	*I(p.Add(a, u(e))) = b
	g = b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 4)))
	h = 1
	*I(p.Add(a, v(u(l0))+628)) = z + h
	j = l0 + l4<<2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 632, 4)))
	*I(p.Add(a, v(u(j))+632)) = A + h
	return g
a:
	g = 0
	goto f
d:
	r = Fn52150(m, f, 248)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto e
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn25236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g j
	var c, h, k, l, n, o, q, r, s, t, w, x, y, z, A, C i
	var D i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = d
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = e
	*J(p.Add(a, v(u(l0))+4)) = 0
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = f
	c = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, u(l0))) = l1
	h = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l0))+16)) = h
	g = *J(p.Add(a, v(u(l2))+32))
	*J(p.Add(a, v(u(l0))+32)) = g
	k = *I(p.Add(a, v(u(l2))+40))
	*I(p.Add(a, v(u(l0))+40)) = k
	l = *I(p.Add(a, v(u(l2))+52))
	*I(p.Add(a, v(u(l0))+52)) = l
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = o
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))) = b(q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = r
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 81, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 1))) = b(t)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 82, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 82, 1))) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 83, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))) = b(x)
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 85, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 85, 1))) = b(z)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 86, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 86, 1))) = b(A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 87, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+88)) = c
	*B(p.Add(a, v(u(l0))+87)) = b(C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = D
	return l0
}
func Fn25522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, e, A, C, D, E, n, f, F, c, d, o, q, G, g i
	var h, j, r, s, t, w, x, k, H, J, K, L, N, O, y, z i
	_, _ = C, J
	if l3 == 0 {
		goto e
	}
	l = 0
	b = l3
	e = 1
f:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 495, 1))))
	if A != 1 {
		y = e
		goto g
	}
	if e&1 != 0 {
		goto h
	}
	C = Fn28764(m, l2, 1553880, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	E = *I(p.Add(a, v(u(b))+172))
	if E == 0 {
		c = b
		goto i
	}
	n = b
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	if F != 0 {
		n = f
		goto j
	}
	c = f
i:
	if l4&128 != 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 480, 4)))
	o = *I(p.Add(a, v(u(c))+12))
	if base.B2i32(l1 == l)|base.B2i32(l4&16 == l) != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1072, 4)))
	if q == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1076, 4)))
	if G != d {
		goto b
	}
	g = 0
	if d == g {
		k = g
		goto d
	}
	h = o
	j = q
	r = d
k:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if s != t {
		goto l
	}
	w = 1
	x = r + -1
	if x != 0 {
		h = h + w
		j = j + w
		r = x
		goto k
	}
	k = g
d:
	if k == 0 {
		goto c
	}
b:
	Fn26873(m, l1, l2, o, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn9813(m, l2, 46)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 484, 4)))
	Fn26873(m, l1, l2, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = 0
g:
	z = *I(p.Add(a, u(b)))
	if z != 0 {
		b = z
		e = y
		goto f
	}
e:
	return
a:
	return
l:
	k = s - t
	goto d
}
func Fn25550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, q, g, r, s, t, c, d, w, h, j, e, f i
	var x, y, z, A, C, D i
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 489, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if n == 3 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+412))
	*I(p.Add(a, v(u(l0))+408)) = o
	q = *I(p.Add(a, v(u(l0))+368))
	if q == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+364))
	if g != 0 {
		goto f
	}
	h = 0
g:
	e = h
	f = 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4))) = f
	*I(p.Add(a, v(u(l0))+584)) = e
e:
	x = *I(p.Add(a, v(u(l0))+160))
	if x == 0 {
		goto h
	}
	y = Fn25560(m, l1, l0+156, l0+168)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto d
	}
h:
	A = *I(p.Add(a, v(u(l0))+144))
	if A == 0 {
		goto c
	}
	C = Fn25560(m, l1, l0+140, l0+152)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto d
	}
c:
	return 0
d:
	return 1
i:
	j = c << 2
	if j == 0 {
		e = d
		f = c
		goto a
	}
	base.MemoryCopy(m, d, g, j)
	e = d
	f = c
	goto a
f:
	r = *I(p.Add(a, v(u(l1))+12))
	s = *I(p.Add(a, v(u(l0))+40))
	t = *I(p.Add(a, v(u(l0))+36))
	c = s - t
	d = Fn11998(m, r, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d == 0 {
		e = 0
		f = c
		goto a
	}
	if c != 0 {
		goto i
	}
	h = d
	goto g
b:
	return 0
}
func Fn25593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, z, h, o, q, j, c, d, A, k, C, r, D, E, f, F i
	var l, s, t, w, x, n, y, g i
	e = l2 + l3
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = l2
	o = z
	q = l4
b:
	j = 0
	if u(e) <= u(h) {
		g = j
		goto a
	}
	c = h
	d = o
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+k)), 0, 1))))
	switch C + -7 {
	case 0:
		g = j
		goto a
	default:
	case 2:
		goto d
	case 4:
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	x = 1
	n = c + x
	y = d + x
f:
	if u(n) < u(e) {
		c = n
		d = y
		goto c
	}
	g = j
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = g
	return
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	l = c + 2
	s = d + 1
	t = q + -1
	if t != 0 {
		h = l
		o = s
		q = t
		goto b
	}
	w = e - l
	if w == 0 {
		goto g
	}
	base.MemoryCopy(m, s, l, w)
g:
	g = l3 - l4
	goto a
d:
	r = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	f = m.T0[E].(func(*base.Module, i, i, i) i)(m, r, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, d, c, f)
i:
	n = c + f
	y = d + f
	goto f
h:
	return
}
func Fn25595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, z, h, o, q, j, c, d, A, k, C, r, D, E, f, F i
	var l, s, t, w, x, n, y, g i
	e = l2 + l3
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = l2
	o = z
	q = l4
b:
	j = 0
	if u(e) <= u(h) {
		g = j
		goto a
	}
	c = h
	d = o
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+k)), 0, 1))))
	switch C + -6 {
	case 0:
		goto d
	case 1:
		g = j
		goto a
	default:
	case 3:
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	x = 1
	n = c + x
	y = d + x
f:
	if u(n) < u(e) {
		c = n
		d = y
		goto c
	}
	g = j
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = g
	return
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(k)
	l = c + 2
	s = d + 1
	t = q + -1
	if t != 0 {
		h = l
		o = s
		q = t
		goto b
	}
	w = e - l
	if w == 0 {
		goto g
	}
	base.MemoryCopy(m, s, l, w)
g:
	g = l3 - l4
	goto a
e:
	r = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	f = m.T0[E].(func(*base.Module, i, i, i) i)(m, r, c, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, d, c, f)
i:
	n = c + f
	y = d + f
	goto f
h:
	return
}
func Fn25719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, R, d, h, o, S, z, T, k, b, A, U, V, W, X i
	var C, q, Y, Z, aa, f, D, E, ab, e, l, r, ac, F, ad, n i
	var c, G, ae, af, ag, ah, H, s, ai, aj, ak, g, al, am, t, K i
	var L, N, an, w, O, P, Q i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == y {
		Q = l1
	} else {
		R = *I(p.Add(a, u(l0)))
		d = l1
		h = x
		o = R
		for {
			S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			z = 2
			T = *I(p.Add(a, base.MemoryEA(m, v(u(o+S<<(uint(z)%32)+i(u(h)>>6)&67108860)), 0, 4)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(T+h&255<<(uint(z)%32))), 0, 4)))
			b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 520, 4)))
			if b == 0 {
				w = d
				O = o
			} else {
				A = 0
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = A
				*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
				U = *I(p.Add(a, v(u(k))+56))
				if U == A {
					X = i(*B(p.Add(a, v(u(k))+60)))
					if X != 1 {
						f = d
					} else {
						C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 524, 4)))
						if C == 0 {
							f = d
						} else {
							q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 520, 4)))
							if q == 0 {
								f = d
							} else {
								Y = *I(p.Add(a, v(u(b))+8))
								Z = *I(p.Add(a, v(u(b))+4))
								aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
								*I(p.Add(a, v(u(q))+56)) = Y + (Z ^ -1) + aa
								f = d
							}
						}
					}
				} else {
					*J(p.Add(a, v(u(b))+64)) = j(1) << (uint(base.I64_extend_i32_u(d)) % 64)
					V = *I(p.Add(a, v(u(b))+8))
					W = *I(p.Add(a, v(u(b))+4))
					*I(p.Add(a, v(u(b))+56)) = V - W
					f = d + 1
				}
				D = *I(p.Add(a, v(u(b))+4))
				E = *I(p.Add(a, v(u(b))+8))
				if D == E {
					N = f
				} else {
					ab = *I(p.Add(a, u(b)))
					e = f
					l = D
					r = ab
					for {
						ac = *I(p.Add(a, v(u(b))+20))
						F = 2
						ad = *I(p.Add(a, base.MemoryEA(m, v(u(r+ac<<(uint(F)%32)+i(u(l)>>6)&67108860)), 0, 4)))
						n = *I(p.Add(a, base.MemoryEA(m, v(u(ad+l&255<<(uint(F)%32))), 0, 4)))
						c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 520, 4)))
						if c == 0 {
							t = e
							K = r
						} else {
							G = 0
							*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = G
							*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
							ae = *I(p.Add(a, v(u(n))+56))
							if ae == G {
								ah = i(*B(p.Add(a, v(u(n))+60)))
								if ah != 1 {
									g = e
								} else {
									H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
									if H == 0 {
										g = e
									} else {
										s = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 520, 4)))
										if s == 0 {
											g = e
										} else {
											ai = *I(p.Add(a, v(u(c))+8))
											aj = *I(p.Add(a, v(u(c))+4))
											ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
											*I(p.Add(a, v(u(s))+56)) = ai + (aj ^ -1) + ak
											g = e
										}
									}
								}
							} else {
								*J(p.Add(a, v(u(c))+64)) = j(1) << (uint(base.I64_extend_i32_u(e)) % 64)
								af = *I(p.Add(a, v(u(c))+8))
								ag = *I(p.Add(a, v(u(c))+4))
								*I(p.Add(a, v(u(c))+56)) = af - ag
								g = e + 1
							}
							al = Fn25719(m, c, g)
							a = m.M
							am = *I(p.Add(a, u(b)))
							t = al
							K = am
						}
						L = l + 1
						if E != L {
							e = t
							l = L
							r = K
							continue
						}
						break
						break
					}
					N = t
				}
				an = *I(p.Add(a, u(l0)))
				w = N
				O = an
			}
			P = h + 1
			if y != P {
				d = w
				h = P
				o = O
				continue
			}
			break
			break
		}
		Q = w
	}
	return Q
}
func Fn26140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, c, o, d, q, g, h, e, r, s, j, t, f, w, x, y i
	var z, A, k, C, D, E, l i
	_, _ = w, C
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn28126(m, o, l5, l2, l3, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	if d != 0 {
		goto b
	}
	l = 0
c:
	m.G0 = c + 16
	return l
a:
	return 0
b:
	if l4 == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	h = l4
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(l3))+4)) = e + 1
	r = *I(p.Add(a, u(l3)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	j = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s<<(uint(j)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+e&255<<(uint(j)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 528, 4))) = g
	*I(p.Add(a, v(u(f))+524)) = d
	*I(p.Add(a, v(u(c))+8)) = f
	w = Fn25685(m, g, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	if z == 0 {
		goto f
	}
	A = 1
	*B(p.Add(a, v(u(d))+76)) = b(A)
f:
	k = h + -1
	if k != 0 {
		h = k
		goto e
	}
d:
	C = Fn26137(m, l3, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(c))+12))
	l = E
	goto c
}
func Fn26262(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, d, q, r, s, t, w, c, x, y, z, A, B i
	var e, C, D, E, F, g i
	var h, G, f, k, H, K j
	_ = t
	l = m.G0
	b = l - 16
	m.G0 = b
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if h == G {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = h
c:
	*J(p.Add(a, v(u(l0))+16)) = f + 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	r = *I(p.Add(a, u(d)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, j, i) i)(m, d, f, i(u(q&32)>>5))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+32))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if x == 0 {
		e = c
		goto d
	}
	y = *I(p.Add(a, v(u(c))+52))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, c, b+12, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto e
	}
	B = *I(p.Add(a, v(u(l0))+32))
	e = B
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, e, b+12, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto f
	}
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = F
g:
	m.G0 = b + 16
	return g
a:
	K = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = K
	g = -1
	goto g
b:
	return 0
f:
	k = *J(p.Add(a, v(u(l0))+16))
	H = *J(p.Add(a, v(u(l0))+24))
	if k != H {
		f = k
		goto c
	}
	goto a
	goto a
}
func Fn26413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, F, o, q, G, H, K, L, r, N, f, s, t, O, d i
	var e, w, g, x, h, P, Q, R, S, y, z, A, T, C, k, l i
	var V, W, X, D, c i
	var n, Y j
	E = m.G0
	b = E - 96
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if F&256 != 0 {
		goto e
	}
	o = 28
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 80
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	r = m.T0[L].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if r != 0 {
		goto h
	}
	c = 1
a:
	m.G0 = b + 96
	return c
e:
	o = 32
	goto f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D
	c = 0
	goto a
g:
	l = 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, l3, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		c = l
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if n < 0 {
		c = l
		goto a
	}
	Y = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
	if v(Y) <= v(n) {
		c = l
		goto a
	}
	D = base.I32_wrap_i64(n)
	goto c
b:
	return 0
h:
	f = *I(p.Add(a, v(u(b))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t != 0 {
		goto i
	}
d:
	k = 0
j:
	if k < 1 {
		c = 1
		goto a
	}
	D = k + -1
	goto c
i:
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d = t
	e = 1
k:
	if f == 0 {
		A = d
		goto l
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	g = d
	x = f
	h = r
m:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+P)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+R)), 0, 1))))
	if Q != S {
		goto n
	}
	y = 1
	z = x + -1
	if z != 0 {
		g = g + y
		x = z
		h = h + y
		goto m
	}
	A = d + f
l:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if T == 0 {
		k = e
		goto j
	}
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s+e<<2)), 0, 4)))
	if C != 0 {
		d = C
		e = e + 1
		goto k
	}
	goto d
	goto d
}
func Fn26625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, c, f, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, d, D, E, e i
	var F j
	_, _, _, _, _, _ = h, l, o, r, t, x
	g = m.G0
	c = g - 32
	m.G0 = c
	if l5 == 0 {
		e = l1
		goto b
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	h = Fn28750(m, c+12, 42)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	l = Fn28764(m, l0, 1553880, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = Fn28764(m, l0, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28764(m, l0, 1555618, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn28753(m, c+12, base.I64_extend_i32_s(l4), 0, 15060140)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn28763(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 1
	D = i(*B(p.Add(a, v(u(c))+28)))
	if D != d {
		e = d
		goto b
	}
	E = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, E)
	a = m.M
	e = d
b:
	m.G0 = c + 32
	return e
c:
	return 0
a:
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if A != 1 {
		goto e
	}
	C = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, C)
	a = m.M
e:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto c
}
func Fn26699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, q, r, s, d, t, w, x, j, y, z, A, B i
	var C, D, E, F, k, e, G, l, f, H, J, K, L, g, N, O i
	var P, c i
	_ = O
	n = m.G0
	b = n - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	d = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	w = Fn15060(m, l1, 512, t, d, d, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = 1
		goto b
	}
c:
	j = 1
	y = Fn26700(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = j
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+16))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	C = Fn26698(m, l1, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = j
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 64, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = k
	if k == e {
		c = e
		goto b
	}
	Fn13779(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = e
d:
	f = *I(p.Add(a, v(u(b))+8))
	if f == 0 {
		c = l
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = Fn26701(m, K, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	O = Fn13780(m, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = g
	goto d
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn26855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, l, n, b, o, q, r, s, t, w, x, y, z i
	var A, B, d, C, D, E, F, G, H, e, J, K, L, N, O, P i
	var Q, f, R, S, T, U i
	_, _, _, _ = t, z, F, O
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l1 == 0 {
		goto c
	}
	o = Fn9478(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, b, l1, o, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	B = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, d, 287871, 12, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	J = 0
	K = *I(p.Add(a, k[37]))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, e, 9359917, J, K)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 92, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, f)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return T
	}
a:
	return 0
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, k, c, y, e, f, g, z, A, l, C, n, o, d, D, q i
	var r, s, h, E, F, G, H, K, L, j, N, t, w, O, P, Q i
	x = m.G0
	k = 32
	c = x - k
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if y&k == 0 {
		q = l1
		r = l2
		goto e
	}
	e = l1
	f = 0
f:
	g = c + f
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	l = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l0, c+28, e, l1+l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	if l < 1 {
		d = g
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if 127 < u(n) {
		d = g
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(n)
	o = f + 1
	if o != 25 {
		e = e + l
		f = o
		goto f
	}
	d = c + 25
c:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
	q = c
	r = d - c
e:
	s = Fn65676(m, q, r, l3, l5, 0)
	a = m.M
	if s != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if l4&4 == 0 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if E != 0 {
		goto i
	}
	F = base.I32_div_u_s(h, i(1000))
	*I(p.Add(a, v(u(l3))+24)) = F
i:
	G = Fn65671(m, l3)
	a = m.M
	if G == 0 {
		goto a
	}
	*J(p.Add(a, v(u(l3))+16)) = 253403070523
	*J(p.Add(a, v(u(l3))+8)) = 3599182594048
	*I(p.Add(a, v(u(l3))+24)) = 0
	H = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = H | 2
a:
	m.G0 = c + 32
	return s
g:
	return 0
h:
	if u(h) < 500 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	L = base.I32_div_u_s(h+500, i(1000))
	j = K + L
	*I(p.Add(a, v(u(l3))+24)) = j
	if u(j) < 1000000 {
		goto b
	}
	N = base.I32_rem_u_s(j, i(1000000))
	*I(p.Add(a, v(u(l3))+24)) = N
	t = *I(p.Add(a, v(u(l3))+20))
	if 58 < u(t) {
		goto j
	}
	*I(p.Add(a, v(u(l3))+20)) = t + 1
b:
	P = Fn65671(m, l3)
	a = m.M
	if P == 0 {
		goto d
	}
	*J(p.Add(a, v(u(l3))+16)) = 253403070523
	*J(p.Add(a, v(u(l3))+8)) = 3599182594048
	*I(p.Add(a, v(u(l3))+24)) = 0
	Q = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = Q | 2
d:
	goto a
j:
	*I(p.Add(a, v(u(l3))+20)) = 0
	w = *I(p.Add(a, v(u(l3))+16))
	if !(58 < u(w)) {
		*I(p.Add(a, v(u(l3))+16)) = w + 1
		goto b
	}
	*I(p.Add(a, v(u(l3))+16)) = 0
	O = *I(p.Add(a, v(u(l3))+12))
	*I(p.Add(a, v(u(l3))+12)) = O + 1
	goto b
}
func Fn28297(m *base.Module, l0 int32) {
	var c u
	a := m.M
	var q, J, r, K, L, d, g, N, h, j, O, s, P, t, w, x i
	var y, Q, R, S, k, z, T, e, V, W, X, f, l, Y, n, o i
	var Z, A, aa, C, D, E, F, G, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, H, al, am i
	_, _, _, _, _, _ = J, P, aa, af, ai, al
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	switch q + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto a
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
		H = q
	}
j:
	if u(H) < 5 {
		goto k
	}
	al = Fn52175(m, l0+4, 16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
k:
	*I(p.Add(a, v(u(l0))+532)) = 0
	return
e:
	ah = *I(p.Add(a, v(u(l0))+516))
	ai = Fn52215(m, ah, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+532))
	H = ak
	goto j
f:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	ae = *I(p.Add(a, v(u(l0))+520))
	af = Fn7885(m, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto e
a:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	Fn9058(m, ac)
	a = m.M
	goto f
g:
	S = *I(p.Add(a, v(u(l0))+528))
	if S == 0 {
		goto a
	}
	k = 32
	z = 0
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	e = T + k
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+-20)), 0, 4)))
	if V == 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if W == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if X == 0 {
		goto c
	}
	f = e + 12
m:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(l), base.Ui32(l|-2147483648)))
	if l != Y {
		goto m
	}
	n = e + 8
n:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(o), base.Ui32(o+1)))
	if o != Z {
		goto n
	}
	A = 2147483647
	aa = Fn9368(m, n, A)
	a = m.M
	C = *I(p.Add(a, u(f)))
	if C&A == 0 {
		goto c
	}
	D = C
o:
	E = 0
	Fn9503(m, f, E, D, E)
	a = m.M
	F = *I(p.Add(a, u(f)))
	if F&2147483647 != 0 {
		D = F
		goto o
	}
c:
	G = z + 1
	ab = *I(p.Add(a, v(u(l0))+528))
	if u(G) < u(ab) {
		k = k + 84
		z = G
		goto l
	}
	goto a
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	R = 65
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	goto g
i:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 4)))
	r = l0 + 640
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if K == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if L == 0 {
		goto d
	}
	d = l0 + 652
p:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(g), base.Ui32(g|-2147483648)))
	if g != N {
		goto p
	}
	h = l0 + 648
q:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(j), base.Ui32(j+1)))
	if j != O {
		goto q
	}
	s = 2147483647
	P = Fn9368(m, h, s)
	a = m.M
	t = *I(p.Add(a, u(d)))
	if t&s == 0 {
		goto d
	}
	w = t
r:
	x = 0
	Fn9503(m, d, x, w, x)
	a = m.M
	y = *I(p.Add(a, u(d)))
	if y&2147483647 != 0 {
		w = y
		goto r
	}
d:
	goto h
b:
	return
}
func Fn28694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, d, w, x, y, g, z, j, k, A, l, C, D, E, e, b i
	var n, F, G, J, K, L, f, N, O, P, c, o, q, r, Q, h i
	var s, R, S i
	t = m.G0
	d = t - 16
	m.G0 = d
	w = Fn28695(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 1))))
	if y&8 == 0 {
		goto a
	}
	g = Fn28611(m, l0, 0, d+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+16))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if k == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+696))
	l = A & 16777216
	if 16777214 < u(g) {
		goto d
	}
	if k != 254 {
		goto d
	}
	if l == 0 {
		goto d
	}
f:
	Fn28604(m, l0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	return
b:
	return
d:
	if l != 0 {
		goto g
	}
	D = Fn28695(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto a
	}
h:
	R = Fn28695(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto e
	}
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = j
	e = d + 8
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(n) {
		goto i
	}
	*I(p.Add(a, u(e))) = b + 1
	F = i(*B(p.Add(a, u(b))))
	f = F
c:
	N = *I(p.Add(a, v(u(d))+8))
	O = Fn28691(m, l0, N, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+652))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o == 0 {
		goto j
	}
	q = 0
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = q
	r = 18399584
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+4)) = r
	Q = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = Q
	h = o
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, h)
	a = m.M
	if s != 0 {
		h = s
		goto k
	}
j:
	goto h
i:
	switch n + -251 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	*I(p.Add(a, u(e))) = b + 9
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
	f = L
	goto c
n:
	*I(p.Add(a, u(e))) = b + 4
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	f = J | K<<16
	goto c
m:
	*I(p.Add(a, u(e))) = b + 3
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	f = G
	goto c
l:
	*I(p.Add(a, u(e))) = b + 1
	f = -1
	goto c
}
func Fn28772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, t, w, x, d, y, c, k, e, l, n, z, A, C, D i
	var E, f, g, o, q, F, G, H, J, K, r, L, s, N i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	d = m.T0[x].(func(*base.Module, i, i, i) i)(m, h, j, j+t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l2 < d {
		goto b
	}
	c = d
c:
	if d < c+l3 {
		goto d
	}
	k = l3
e:
	e = 0
	if c == e {
		f = e
		goto f
	}
	l = *I(p.Add(a, v(u(l1))+8))
	n = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, v(u(l1))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, l, n, n+z, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
f:
	g = *I(p.Add(a, u(l1)))
	o = k + c
	if o == 0 {
		r = e
		goto g
	}
	q = *I(p.Add(a, v(u(l1))+8))
	F = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i, i) i)(m, q, g, g+F, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = J
g:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(L)
	s = r - f
	*I(p.Add(a, v(u(l0))+12)) = s
	N = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = g + f
	return
a:
	return
b:
	c = l2
	goto c
d:
	k = d - c
	goto e
}
func Fn28884(m *base.Module, l0 int32) {
	a := m.M
	var ac, c, d, e, ad, ae, n, af, y, ag, z, A, f, g, r, C i
	var D, s, E, F, G, t, ah, ai, K, h, L, N, O, P, w, aj i
	var ak, Q, al, R, k, o, T, U, am, V, W, q, x, X, an, Y i
	var ao, l, Z, ap, aa, ab, aq i
	var ar, as, at j
	_ = ag
	ac = m.G0
	c = ac - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if d != 0 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	y = 1
	*B(p.Add(a, v(u(l0))+12)) = b(y)
	*I(p.Add(a, v(u(l0))+8)) = af
	ag = base.B2i32(n < 0)
	if n < 0 {
		goto g
	}
	z = n
h:
	*I(p.Add(a, v(u(l0))+4)) = z
	if n < 0 {
		goto i
	}
	A = e + 16
j:
	*I(p.Add(a, u(l0))) = A
	ab = y
k:
	aq = 1
	*B(p.Add(a, v(u(l0))+40)) = b(aq)
	*B(p.Add(a, v(u(l0))+32)) = b(ab)
	m.G0 = c + 48
	return
f:
	f = c + 24
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if u(g) < u(r) {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	w = 10
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))) = b(w)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	ak = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(l0))) = ak
	Q = *I(p.Add(a, v(u(d))+8))
	if u(g) < u(Q) {
		goto m
	}
	al = 10
	*B(p.Add(a, v(u(c))+20)) = b(al)
	*I(p.Add(a, u(c))) = 0
a:
	aa = 16
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 8))) = as
	at = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l0))+8)) = at
	ab = 0
	goto k
g:
	z = ae
	goto h
i:
	A = ad
	goto j
l:
	C = 6
	D = *I(p.Add(a, u(d)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if s != 0 {
		goto n
	}
	E = 4
o:
	if s != 0 {
		goto p
	}
	F = 4
q:
	G = E*g + F
	t = D + G
	if s == 0 {
		goto r
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = C
	h = ah
	L = 4
	N = 5
s:
	if u(h) < u(N*r+G+K*(r-g)) {
		goto c
	}
	O = *I(p.Add(a, v(u(d))+12))
	if u(O) < u(h) {
		goto c
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+L)), 0, 2))))
	if u(P) <= u(O-h) {
		goto t
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	w = 10
	goto b
n:
	E = C
	goto o
p:
	F = 8
	goto q
r:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	K = 4
	h = ai
	L = 2
	N = 3
	goto s
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = P
	*I(p.Add(a, u(f))) = D + h
	w = 2
	goto b
m:
	R = *I(p.Add(a, u(d)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if k != 0 {
		goto u
	}
	o = 3
v:
	if k != 0 {
		goto w
	}
	T = 4
x:
	if k != 0 {
		goto y
	}
	U = 4
z:
	am = i(*B(p.Add(a, v(u(d))+20)))
	if am != 0 {
		goto A
	}
	V = U * Q
B:
	W = o*g + T + V
	q = R + W
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	switch x + -4 {
	case 0, 1, 2:
		goto d
	case 3, 4:
		goto C
	default:
	}
	X = q + 1
	if k == 0 {
		Y = X
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	l = an
D:
	Z = *I(p.Add(a, v(u(d))+12))
	if u(Z) < u(l) {
		goto E
	}
	if u(W+o) <= u(l) {
		goto F
	}
E:
	ap = 10
	*B(p.Add(a, v(u(c))+20)) = b(ap)
	*I(p.Add(a, u(c))) = 0
	goto a
e:
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	l = ao
	goto D
d:
	Fn28795(m, c, x, q+1, o+-1)
	a = m.M
	goto a
C:
	if k != 0 {
		goto d
	}
	Y = q + 1
	goto e
u:
	o = 5
	goto v
w:
	T = 8
	goto x
y:
	U = 6
	goto z
A:
	V = 0
	goto B
F:
	Fn28796(m, c, x, R+l, Z-l)
	a = m.M
	goto a
}
func Fn29332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, g, s, t, w, x, h, c, j, y, z, A, C, e i
	var k, l, D, E, F, G, H, J, K, L, N, O, P, n, Q, f i
	var R, S, d i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o == 3 {
		d = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	g = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if u(g) < 2 {
		d = 1
		goto a
	}
	if g != 2 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = m.G0
	h = 32
	c = x - h
	m.G0 = c
	j = c + 16
	Fn29839(m, t, j)
	a = m.M
	Fn29839(m, w+-24, c)
	a = m.M
	y = Fn29840(m, j, c)
	a = m.M
	m.G0 = c + h
	if y == 0 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9, 1))) = b(A)
e:
	Q = *I(p.Add(a, v(u(l0))+8))
	f = Q
d:
	if f == 3 {
		d = 0
		goto a
	}
	R = *I(p.Add(a, u(l0)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))))
	d = S ^ 1
a:
	return d & 1
b:
	return 0
c:
	C = *I(p.Add(a, u(l0)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 9, 1))) = b(e)
	k = *I(p.Add(a, v(u(l0))+8))
	l = k | e
	*I(p.Add(a, v(u(l0))+8)) = l
	if u(e) < u(k) {
		f = l
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29337(m, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29337(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto e
	}
f:
	N = *I(p.Add(a, u(l0)))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+8))
	n = P | 2
	*I(p.Add(a, v(u(l0))+8)) = n
	f = n
	goto d
}
func Fn29361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, e, n, h, o, f, j, q, r, s, t, w, d, x, y i
	var z, k, A, C, D, E, l, F i
	if l1 < l2 {
		goto b
	}
	g = l1
c:
	c = l1
	e = l1 * 24
d:
	if g == c {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == 7 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	f = h + 4
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if j == q {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+16))
	t = Fn29357(m, j, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if t < 1 {
		goto i
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((x+-58)&255) {
		k = d
		goto j
	}
	y = 50
	*B(p.Add(a, u(d))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	k = z
j:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 9, 1))) = b(A)
	C = *I(p.Add(a, v(u(l0))+20))
	l = C | 5
k:
	F = 1
	*B(p.Add(a, v(u(l0))+8)) = b(F)
	*I(p.Add(a, v(u(l0))+20)) = l
a:
	c = c + 1
	e = e + 24
	goto d
b:
	g = l2
	goto c
e:
	return
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	f = o + e
	goto g
h:
	return
i:
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	l = E | 2
	goto k
}
func Fn29365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, e, n, h, o, f, j, q, r, s, t, w, d, x, y i
	var z, k, A, C, D, E, l, F i
	if l1 < l2 {
		goto b
	}
	g = l1
c:
	c = l1
	e = l1 * 24
d:
	if g == c {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == 7 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	f = h + 4
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if j == q {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+16))
	t = Fn29357(m, j, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if t < 1 {
		goto i
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((x+-58)&255) {
		k = d
		goto j
	}
	y = 50
	*B(p.Add(a, u(d))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	k = z
j:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 9, 1))) = b(A)
	C = *I(p.Add(a, v(u(l0))+20))
	l = C | 5
k:
	F = 1
	*B(p.Add(a, v(u(l0))+8)) = b(F)
	*I(p.Add(a, v(u(l0))+20)) = l
a:
	c = c + 1
	e = e + 24
	goto d
b:
	g = l2
	goto c
e:
	return
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	f = o + e
	goto g
h:
	return
i:
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	l = E | 2
	goto k
}
func Fn29379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, h, x, j, y, k, l, z, c, A, C, n, E, F i
	var G, f, o, q, H, J, K, L, N, O, P, Q, R, S, T, r i
	var U, g, V, W, e i
	var X, Y d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s == 3 {
		e = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	h = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if u(h) < 2 {
		e = 1
		goto a
	}
	if h != 2 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = y + -24
	l = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	X = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(c))) = Y
	A = Fn29370(m, c+8, c)
	a = m.M
	if A == l {
		n = l
		goto e
	}
	C = Fn29440(m, j, k)
	a = m.M
	n = C
e:
	m.G0 = c + 16
	if n == 0 {
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
f:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
d:
	if g == 3 {
		e = 0
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	e = W ^ 1
a:
	return e & 1
b:
	return 0
c:
	G = *I(p.Add(a, u(l0)))
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))) = b(f)
	o = *I(p.Add(a, v(u(l0))+8))
	q = o | f
	*I(p.Add(a, v(u(l0))+8)) = q
	if u(f) < u(o) {
		g = q
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = Fn29384(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29384(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto f
	}
g:
	R = *I(p.Add(a, u(l0)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+8))
	r = T | 2
	*I(p.Add(a, v(u(l0))+8)) = r
	g = r
	goto d
}
func Fn29568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn29569(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn29734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, h, x, j, y, k, l, z, c, A, C, n, E, F i
	var G, f, o, q, H, J, K, L, N, O, P, Q, R, S, T, r i
	var U, g, V, W, e i
	var X, Y d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s == 3 {
		e = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	h = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if u(h) < 2 {
		e = 1
		goto a
	}
	if h != 2 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = y + -24
	l = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	X = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(c))) = Y
	A = Fn29370(m, c+8, c)
	a = m.M
	if A == l {
		n = l
		goto e
	}
	C = Fn29440(m, j, k)
	a = m.M
	n = C
e:
	m.G0 = c + 16
	if n == 0 {
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
f:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
d:
	if g == 3 {
		e = 0
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	e = W ^ 1
a:
	return e & 1
b:
	return 0
c:
	G = *I(p.Add(a, u(l0)))
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))) = b(f)
	o = *I(p.Add(a, v(u(l0))+8))
	q = o | f
	*I(p.Add(a, v(u(l0))+8)) = q
	if u(f) < u(o) {
		g = q
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = Fn29384(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29384(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto f
	}
g:
	R = *I(p.Add(a, u(l0)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+8))
	r = T | 2
	*I(p.Add(a, v(u(l0))+8)) = r
	g = r
	goto d
}
func Fn29826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, g, E, F, G, o, q, H, h, b, ap, c, aq, ar, K, L i
	var N, O, P, as, e, Q, R, S, T, r, k, U, V, W, X, Y i
	var s, Z, at, aa, t, w, f, x, y, z, ab, ac, ad, A, l, ae i
	var af, ag, ah, ai, B, aj, au, av, C, n, ak, al i
	var aw, ax, ay, az d
	var am, aA, an, aB, aC, aD, aE, aF, aG, aH j
	ao = m.G0
	g = ao - 32
	m.G0 = g
	if l0 != l1 {
		goto c
	}
	ak = l2
d:
	m.G0 = g + 32
	return ak
c:
	E = l1 - l0
	F = base.I32_div_s(E, i(24))
	if E < 25 {
		goto b
	}
	G = i(u(F+-2) >> 1)
	o = G
	q = l0 + G*24
e:
	if o < 0 {
		goto b
	}
	Fn29828(m, l0, l3, F, q)
	a = m.M
	o = o + -1
	q = q + -24
	goto e
f:
	H = l0 + 8
	h = base.I32_div_s(l1-l0, i(24))
	b = l1
g:
	if b == l2 {
		goto h
	}
	ap = m.G0
	c = ap - 16
	m.G0 = c
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aw
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(c))) = ax
	aq = Fn29370(m, c+8, c)
	a = m.M
	if aq == 0 {
		goto i
	}
	ar = Fn29595(m, b, l0)
	a = m.M
	K = ar
j:
	m.G0 = c + 16
	if K == 0 {
		goto k
	}
	L = 16
	N = b + L
	am = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	O = l0 + L
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(N))) = aA
	P = b + 8
	an = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(P))) = aB
	al = 24
	*J(p.Add(a, base.MemoryEA(m, v(u(g+al)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = an
	*J(p.Add(a, u(H))) = an
	*J(p.Add(a, u(O))) = am
	as = m.G0
	e = as - 32
	m.G0 = e
	Q = base.I32_div_s(l0-l0, al)
	if h < 2 {
		goto a
	}
	R = i(u(h+-2) >> 1)
	if R < Q {
		goto a
	}
	S = 1
	T = Q << (uint(S) % 32)
	r = T | S
	k = l0 + r*24
	U = T + 2
	if h <= U {
		s = k
		Z = r
		goto l
	}
	V = k + 24
	W = Fn29593(m, k, V)
	a = m.M
	if W != 0 {
		goto m
	}
	X = k
n:
	if W != 0 {
		goto o
	}
	Y = r
p:
	s = X
	Z = Y
l:
	at = Fn29593(m, s, l0)
	a = m.M
	if at != 0 {
		goto a
	}
	aa = 16
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 10841320
	aD = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aD
	w = l0
	x = s
	z = Z
	t = w
	f = x
	y = z
q:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = aE
	ab = 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(f+ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+ab)), 0, 8))) = aF
	if R < y {
		goto r
	}
	ac = 1
	ad = y << (uint(ac) % 32)
	A = ad | ac
	l = l0 + A*24
	ae = ad + 2
	if h <= ae {
		B = l
		aj = A
		goto s
	}
	af = l + 24
	ag = Fn29593(m, l, af)
	a = m.M
	if ag != 0 {
		goto t
	}
	ah = l
u:
	if ag != 0 {
		goto v
	}
	ai = A
w:
	B = ah
	aj = ai
s:
	au = Fn29593(m, B, e+8)
	a = m.M
	if au == 0 {
		w = f
		x = B
		z = aj
		t = w
		f = x
		y = z
		goto q
	}
r:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = aH
a:
	m.G0 = e + 32
k:
	b = b + 24
	goto g
b:
	goto f
h:
	av = base.I32_div_s(l1-l0, i(24))
	C = l1
	n = av
x:
	if 1 < n {
		goto y
	}
	ak = b
	goto d
i:
	ay = *D(p.Add(a, v(u(c))+8))
	az = *D(p.Add(a, u(c)))
	K = base.F64_lt(ay, az)
	goto j
m:
	X = V
	goto n
o:
	Y = U
	goto p
t:
	ah = af
	goto u
v:
	ai = ae
	goto w
y:
	Fn29830(m, l0, C, l3, n)
	a = m.M
	C = C + -24
	n = n + -1
	goto x
}
func Fn30172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, g, s, t, w, x, h, c, j, y, z, A, C, e i
	var k, l, D, E, F, G, H, J, K, L, N, O, P, n, Q, f i
	var R, S, d i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o == 3 {
		d = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	g = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if u(g) < 2 {
		d = 1
		goto a
	}
	if g != 2 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = m.G0
	h = 32
	c = x - h
	m.G0 = c
	j = c + 16
	Fn29839(m, t, j)
	a = m.M
	Fn29839(m, w+-24, c)
	a = m.M
	y = Fn29840(m, j, c)
	a = m.M
	m.G0 = c + h
	if y == 0 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9, 1))) = b(A)
e:
	Q = *I(p.Add(a, v(u(l0))+8))
	f = Q
d:
	if f == 3 {
		d = 0
		goto a
	}
	R = *I(p.Add(a, u(l0)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))))
	d = S ^ 1
a:
	return d & 1
b:
	return 0
c:
	C = *I(p.Add(a, u(l0)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 9, 1))) = b(e)
	k = *I(p.Add(a, v(u(l0))+8))
	l = k | e
	*I(p.Add(a, v(u(l0))+8)) = l
	if u(e) < u(k) {
		f = l
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29337(m, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29337(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto e
	}
f:
	N = *I(p.Add(a, u(l0)))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+8))
	n = P | 2
	*I(p.Add(a, v(u(l0))+8)) = n
	f = n
	goto d
}
func Fn30361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, e, n, h, o, f, j, q, r, s, t, w, d, x, y i
	var z, k, A, C, D, E, l, F i
	if l1 < l2 {
		goto b
	}
	g = l1
c:
	c = l1
	e = l1 * 24
d:
	if g == c {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == 7 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	f = h + 4
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if j == q {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+16))
	t = Fn30373(m, j, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if t < 1 {
		goto i
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((x+-58)&255) {
		k = d
		goto j
	}
	y = 50
	*B(p.Add(a, u(d))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	k = z
j:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 9, 1))) = b(A)
	C = *I(p.Add(a, v(u(l0))+20))
	l = C | 5
k:
	F = 1
	*B(p.Add(a, v(u(l0))+8)) = b(F)
	*I(p.Add(a, v(u(l0))+20)) = l
a:
	c = c + 1
	e = e + 24
	goto d
b:
	g = l2
	goto c
e:
	return
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	f = o + e
	goto g
h:
	return
i:
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	l = E | 2
	goto k
}
func Fn30405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, d, r, b, s, t, e, f, g, h, w, x, k i
	var l, y, n, z j
	o = m.G0
	c = o - 32
	m.G0 = c
	if l0 != l1 {
		goto b
	}
	k = l2
c:
	m.G0 = c + 32
	return k
b:
	Fn30408(m, l0, l1, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = l0 + 8
	r = base.I32_div_s(l1-l0, i(24))
	b = l1
d:
	if b == l2 {
		goto e
	}
	s = Fn30381(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	e = 16
	f = b + e
	l = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	g = l0 + e
	y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = y
	h = b + 8
	n = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(h))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = n
	*J(p.Add(a, u(d))) = n
	*J(p.Add(a, u(g))) = l
	Fn30409(m, l0, l3, r, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	b = b + 24
	goto d
a:
	return 0
e:
	Fn30410(m, l0, l1, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = b
	goto c
}
func Fn30927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn30928(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn31168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn31169(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn31242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn31243(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn31291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn31292(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn31388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, e, w, x, y, Y, f, k, z, A, B, g, C, E, F, G i
	var H, l, b, Z, K, n, L, aa, N, O, P, Q, R, S, T, ab i
	var h, o, q, r, c, s, ac, U, V, W i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	var aq, ar, as, t, at d
	X = m.G0
	e = X - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	w = 24
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = ae
	x = *I(p.Add(a, u(l0)))
	y = e + 16
	Y = base.I32_div_s(l3+-2, i(2))
	f = l0
	k = 0
c:
	z = 1
	A = k << (uint(z) % 32)
	B = A | z
	g = f + k<<5
	C = g + 32
	E = A + 2
	if E < l3 {
		goto d
	}
	l = B
	b = C
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = Z
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = af
	K = 24
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 8))) = ag
	if l <= Y {
		f = b
		k = l
		goto c
	}
	n = l1 + -32
	if b != n {
		goto f
	}
	*I(p.Add(a, u(b))) = x
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ah
	L = 24
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ai
a:
	m.G0 = e + 32
	return
f:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(b))) = aa
	N = 24
	O = l1 + -16
	P = l1 + -8
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(O))) = al
	*I(p.Add(a, u(n))) = x
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 8)))
	*J(p.Add(a, u(P))) = am
	Q = (b + 32 - l0) >> 5
	if Q < 2 {
		goto b
	}
	R = i(u(Q+-2) >> 1)
	S = l0 + R<<5
	as = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if base.F64_gt(as, t) == 0 {
		goto b
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	T = b + 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	o = T
	r = R
	s = S
	h = o
	q = r
	c = s
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = ao
	U = 24
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+U)), 0, 8))) = ap
	if q == 0 {
		goto h
	}
	V = i(u(q+-1) >> 1)
	W = l0 + V<<5
	at = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 8)))
	if base.F64_gt(at, t) != 0 {
		o = c
		r = V
		s = W
		h = o
		q = r
		c = s
		goto g
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = t
	*J(p.Add(a, v(u(c))+16)) = an
	*I(p.Add(a, u(c))) = ab
b:
	goto a
d:
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g+56)), 0, 8)))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 8)))
	F = base.F64_gt(aq, ar)
	if F != 0 {
		goto i
	}
	G = B
j:
	if F != 0 {
		goto k
	}
	H = C
l:
	l = G
	b = H
	goto e
i:
	G = E
	goto j
k:
	H = g + 64
	goto l
}
func Fn31652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, t, w, K, L, x, N, y, h, O, b, z, A, C, P i
	var Q, R, d, e, f, j, S, T, D, U, V, k, l, E, W, X i
	var n, F, Y, o, Z, g, q, aa, ab, ac, G, ad, r, s, ae, H i
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = J
c:
	if c != l3+4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	x = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(x)>>2)&1073741820)), 0, 4)))
	y = N + x&15*248
	h = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = y
	z = l1 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	A = 16
	C = l1 + A
	*I(p.Add(a, v(u(b))+4)) = C
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = z
	*I(p.Add(a, v(u(b))+20)) = y
	*I(p.Add(a, v(u(b))+16)) = C
	Fn31504(m, P, Q, b+A)
	a = m.M
	R = *I(p.Add(a, u(l1)))
	d = h
	e = h
	f = R
	j = h
e:
	S = *I(p.Add(a, v(u(l1))+4))
	T = base.I32_div_s(S-f, i(80))
	if u(T) <= u(d) {
		goto f
	}
	if d == 0 {
		k = f
		l = j
		goto g
	}
	D = f + e
	U = Fn31505(m, b+4, D+-80, D)
	a = m.M
	V = *I(p.Add(a, u(l1)))
	k = V
	l = j + U
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+e+24)), 0, 4))) = l
	d = d + 1
	e = e + 80
	f = k
	j = l
	goto e
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	F = X + n
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(F)>>2)&1073741820)), 0, 4)))
	o = Y + F&15*248
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))))
	if Z != 0 {
		goto b
	}
	g = 0
	q = o + 40
h:
	if g == 2 {
		goto b
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, v(u(l0))+4))
	Fn31650(m, l1, o, q, n, g, l4, aa, ab, base.B2i32(n == l2))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	g = g + 1
	q = q + 104
	goto h
a:
	return base.B2i32(t != 0)
f:
	m.G0 = b + 32
	goto a
b:
	G = *I(p.Add(a, v(u(c))+4))
	if G == 0 {
		goto j
	}
	ad = Fn31424(m, G)
	a = m.M
	H = ad
k:
	c = H
	goto c
i:
	return 0
j:
	r = c
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != ae {
		r = s
		goto l
	}
	H = s
	goto k
}
func Fn32079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, t, w, K, L, x, N, y, h, O, b, z, A, C, P i
	var Q, R, d, e, f, j, S, T, D, U, V, k, l, E, W, X i
	var n, F, Y, o, Z, g, q, aa, ab, ac, G, ad, r, s, ae, H i
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = J
c:
	if c != l3+4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	x = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(x)>>2)&1073741820)), 0, 4)))
	y = N + x&15*248
	h = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = y
	z = l1 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	A = 16
	C = l1 + A
	*I(p.Add(a, v(u(b))+4)) = C
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = z
	*I(p.Add(a, v(u(b))+20)) = y
	*I(p.Add(a, v(u(b))+16)) = C
	Fn31504(m, P, Q, b+A)
	a = m.M
	R = *I(p.Add(a, u(l1)))
	d = h
	e = h
	f = R
	j = h
e:
	S = *I(p.Add(a, v(u(l1))+4))
	T = base.I32_div_s(S-f, i(80))
	if u(T) <= u(d) {
		goto f
	}
	if d == 0 {
		k = f
		l = j
		goto g
	}
	D = f + e
	U = Fn31505(m, b+4, D+-80, D)
	a = m.M
	V = *I(p.Add(a, u(l1)))
	k = V
	l = j + U
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+e+24)), 0, 4))) = l
	d = d + 1
	e = e + 80
	f = k
	j = l
	goto e
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	F = X + n
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(F)>>2)&1073741820)), 0, 4)))
	o = Y + F&15*248
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))))
	if Z != 0 {
		goto b
	}
	g = 0
	q = o + 40
h:
	if g == 2 {
		goto b
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, v(u(l0))+4))
	Fn32077(m, l1, o, q, n, g, l4, aa, ab, base.B2i32(n == l2))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	g = g + 1
	q = q + 104
	goto h
a:
	return base.B2i32(t != 0)
f:
	m.G0 = b + 32
	goto a
b:
	G = *I(p.Add(a, v(u(c))+4))
	if G == 0 {
		goto j
	}
	ad = Fn31424(m, G)
	a = m.M
	H = ad
k:
	c = H
	goto c
i:
	return 0
j:
	r = c
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != ae {
		r = s
		goto l
	}
	H = s
	goto k
}
func Fn32134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, o, q, d, r, s, t, w, g, e, x, c, y, z, h i
	var A, f, k, B, l, C, D, E, F, G, H, K, L i
	var N, O, P j
	_, _ = F, K
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn29796(m, b+12, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	w = m.G0
	g = 16
	e = w - g
	m.G0 = e
	Fn29801(m, s, t, e+15)
	a = m.M
	m.G0 = e + g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = x
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == y {
		goto d
	}
	z = *I(p.Add(a, u(d)))
	h = *I(p.Add(a, v(u(d))+4))
	A = m.G0
	f = A - 16
	m.G0 = f
	k = Fn29802(m, z, h, c, f+15)
	a = m.M
	if k != h {
		goto e
	}
	l = 0
f:
	m.G0 = f + 16
	if l != 0 {
		goto g
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841320
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l3, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
g:
	c = c + 24
	goto c
b:
	H = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn29799(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
d:
	F = Fn29799(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.G0 = b + 48
	return l3
e:
	B = Fn29593(m, c, k)
	a = m.M
	l = B ^ 1
	goto f
}
func Fn32216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, o, q, d, r, s, t, w, g, e, x, c, y, z, h i
	var A, f, k, B, l, C, D, E, F, G, H, K, L i
	var N, O, P j
	_, _ = F, K
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = Fn29796(m, b+12, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	w = m.G0
	g = 16
	e = w - g
	m.G0 = e
	Fn29801(m, s, t, e+15)
	a = m.M
	m.G0 = e + g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = x
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == y {
		goto d
	}
	z = *I(p.Add(a, u(d)))
	h = *I(p.Add(a, v(u(d))+4))
	A = m.G0
	f = A - 16
	m.G0 = f
	k = Fn29802(m, z, h, c, f+15)
	a = m.M
	if k != h {
		goto e
	}
	l = 0
f:
	m.G0 = f + 16
	if l != 0 {
		goto g
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841320
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, l3, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
g:
	c = c + 24
	goto c
b:
	H = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn29799(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
d:
	F = Fn29799(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.G0 = b + 48
	return l3
e:
	B = Fn29593(m, c, k)
	a = m.M
	l = B ^ 1
	goto f
}
func Fn32448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn32449(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn32569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, t, w, K, L, x, N, y, h, O, b, z, A, C, P i
	var Q, R, d, e, f, j, S, T, D, U, V, k, l, E, W, X i
	var n, F, Y, o, Z, g, q, aa, ab, ac, G, ad, r, s, ae, H i
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = J
c:
	if c != l3+4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	x = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(x)>>2)&1073741820)), 0, 4)))
	y = N + x&15*248
	h = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = y
	z = l1 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	A = 16
	C = l1 + A
	*I(p.Add(a, v(u(b))+4)) = C
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = z
	*I(p.Add(a, v(u(b))+20)) = y
	*I(p.Add(a, v(u(b))+16)) = C
	Fn31504(m, P, Q, b+A)
	a = m.M
	R = *I(p.Add(a, u(l1)))
	d = h
	e = h
	f = R
	j = h
e:
	S = *I(p.Add(a, v(u(l1))+4))
	T = base.I32_div_s(S-f, i(80))
	if u(T) <= u(d) {
		goto f
	}
	if d == 0 {
		k = f
		l = j
		goto g
	}
	D = f + e
	U = Fn31505(m, b+4, D+-80, D)
	a = m.M
	V = *I(p.Add(a, u(l1)))
	k = V
	l = j + U
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+e+24)), 0, 4))) = l
	d = d + 1
	e = e + 80
	f = k
	j = l
	goto e
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	F = X + n
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(F)>>2)&1073741820)), 0, 4)))
	o = Y + F&15*248
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))))
	if Z != 0 {
		goto b
	}
	g = 0
	q = o + 40
h:
	if g == 2 {
		goto b
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, v(u(l0))+4))
	Fn32567(m, l1, o, q, n, g, l4, aa, ab, base.B2i32(n == l2))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	g = g + 1
	q = q + 104
	goto h
a:
	return base.B2i32(t != 0)
f:
	m.G0 = b + 32
	goto a
b:
	G = *I(p.Add(a, v(u(c))+4))
	if G == 0 {
		goto j
	}
	ad = Fn31424(m, G)
	a = m.M
	H = ad
k:
	c = H
	goto c
i:
	return 0
j:
	r = c
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != ae {
		r = s
		goto l
	}
	H = s
	goto k
}
func Fn32714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, t, w, K, L, x, N, y, h, O, b, z, A, C, P i
	var Q, R, d, e, f, j, S, T, D, U, V, k, l, E, W, X i
	var n, F, Y, o, Z, g, q, aa, ab, ac, G, ad, r, s, ae, H i
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = J
c:
	if c != l3+4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	x = L + l2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(x)>>2)&1073741820)), 0, 4)))
	y = N + x&15*248
	h = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = y
	z = l1 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	A = 16
	C = l1 + A
	*I(p.Add(a, v(u(b))+4)) = C
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = z
	*I(p.Add(a, v(u(b))+20)) = y
	*I(p.Add(a, v(u(b))+16)) = C
	Fn31504(m, P, Q, b+A)
	a = m.M
	R = *I(p.Add(a, u(l1)))
	d = h
	e = h
	f = R
	j = h
e:
	S = *I(p.Add(a, v(u(l1))+4))
	T = base.I32_div_s(S-f, i(80))
	if u(T) <= u(d) {
		goto f
	}
	if d == 0 {
		k = f
		l = j
		goto g
	}
	D = f + e
	U = Fn31505(m, b+4, D+-80, D)
	a = m.M
	V = *I(p.Add(a, u(l1)))
	k = V
	l = j + U
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+e+24)), 0, 4))) = l
	d = d + 1
	e = e + 80
	f = k
	j = l
	goto e
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	F = X + n
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(F)>>2)&1073741820)), 0, 4)))
	o = Y + F&15*248
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))))
	if Z != 0 {
		goto b
	}
	g = 0
	q = o + 40
h:
	if g == 2 {
		goto b
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, v(u(l0))+4))
	Fn32712(m, l1, o, q, n, g, l4, aa, ab, base.B2i32(n == l2))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	g = g + 1
	q = q + 104
	goto h
a:
	return base.B2i32(t != 0)
f:
	m.G0 = b + 32
	goto a
b:
	G = *I(p.Add(a, v(u(c))+4))
	if G == 0 {
		goto j
	}
	ad = Fn31424(m, G)
	a = m.M
	H = ad
k:
	c = H
	goto c
i:
	return 0
j:
	r = c
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != ae {
		r = s
		goto l
	}
	H = s
	goto k
}
func Fn33373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, e, w, x, y, Y, f, k, z, A, B, g, C, E, F, G i
	var H, l, b, Z, K, n, L, aa, N, O, P, Q, R, S, T, ab i
	var h, o, q, r, c, s, ac, U, V, W i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	var aq, ar, as, t, at d
	X = m.G0
	e = X - 32
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	w = 24
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = ae
	x = *I(p.Add(a, u(l0)))
	y = e + 16
	Y = base.I32_div_s(l3+-2, i(2))
	f = l0
	k = 0
c:
	z = 1
	A = k << (uint(z) % 32)
	B = A | z
	g = f + k<<5
	C = g + 32
	E = A + 2
	if E < l3 {
		goto d
	}
	l = B
	b = C
e:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = Z
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = af
	K = 24
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 8))) = ag
	if l <= Y {
		f = b
		k = l
		goto c
	}
	n = l1 + -32
	if b != n {
		goto f
	}
	*I(p.Add(a, u(b))) = x
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ah
	L = 24
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 8))) = ai
a:
	m.G0 = e + 32
	return
f:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(b))) = aa
	N = 24
	O = l1 + -16
	P = l1 + -8
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(O))) = al
	*I(p.Add(a, u(n))) = x
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e+N)), 0, 8)))
	*J(p.Add(a, u(P))) = am
	Q = (b + 32 - l0) >> 5
	if Q < 2 {
		goto b
	}
	R = i(u(Q+-2) >> 1)
	S = l0 + R<<5
	as = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if base.F64_gt(as, t) == 0 {
		goto b
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	T = b + 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	o = T
	r = R
	s = S
	h = o
	q = r
	c = s
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ac
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = ao
	U = 24
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+U)), 0, 8))) = ap
	if q == 0 {
		goto h
	}
	V = i(u(q+-1) >> 1)
	W = l0 + V<<5
	at = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 8)))
	if base.F64_gt(at, t) != 0 {
		o = c
		r = V
		s = W
		h = o
		q = r
		c = s
		goto g
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = t
	*J(p.Add(a, v(u(c))+16)) = an
	*I(p.Add(a, u(c))) = ab
b:
	goto a
d:
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g+56)), 0, 8)))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(g+88)), 0, 8)))
	F = base.F64_gt(aq, ar)
	if F != 0 {
		goto i
	}
	G = B
j:
	if F != 0 {
		goto k
	}
	H = C
l:
	l = G
	b = H
	goto e
i:
	G = E
	goto j
k:
	H = g + 64
	goto l
}
func Fn33446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, z, l, t, E, e, F, G, H, J, b, A, n, w, x, K i
	var f, L, N, O, P, c, Q, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, B, o, y, ag, g, ah, ai, aj, ak, h i
	var q, C, r, al, j, am, an, ao, ap, k i
	var aq, ar, as, at, au, av, aw, ax d
	s = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	E = m.G0
	e = E - 16
	m.G0 = e
	F = Fn29296(m, l1, l)
	a = m.M
	if F != 0 {
		b = s
		goto b
	}
	G = Fn29296(m, l1, t)
	a = m.M
	if G != 0 {
		b = s
		goto b
	}
	H = Fn29296(m, l, t)
	a = m.M
	if H != 0 {
		b = s
		goto b
	}
	aq = Fn30095(m, l, l1, z)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aq
	ar = Fn30095(m, l, t, z)
	a = m.M
	*D(p.Add(a, u(e))) = ar
	J = Fn30049(m, e+8, e)
	a = m.M
	b = J
b:
	m.G0 = e + 16
	A = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	x = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	L = Fn29296(m, l2, n)
	a = m.M
	if L != 0 {
		c = x
		goto c
	}
	N = Fn29296(m, l2, w)
	a = m.M
	if N != 0 {
		c = x
		goto c
	}
	O = Fn29296(m, n, w)
	a = m.M
	if O != 0 {
		c = x
		goto c
	}
	as = Fn30095(m, n, l2, A)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = as
	at = Fn30095(m, n, w, A)
	a = m.M
	*D(p.Add(a, u(f))) = at
	P = Fn30049(m, f+8, f)
	a = m.M
	c = P
c:
	m.G0 = f + 16
	if b|c != 0 {
		goto h
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, v(u(l0))+4))
	S = Fn30036(m, Q, R, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, v(u(l0))+4))
	W = Fn30036(m, U, V, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return base.B2i32(S < W)
h:
	if b != 0 {
		goto f
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, v(u(l0))+4))
	aa = Fn30036(m, Y, Z, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != -1 {
		goto f
	}
	return 1
a:
	return 0
f:
	if c != 0 {
		goto i
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(l0))+4))
	ae = Fn30036(m, ac, ad, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto g
	}
i:
	if b == c {
		goto j
	}
	return base.B2i32(b < c)
g:
	return 0
j:
	B = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+4))
	y = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = Fn29296(m, l2, o)
	a = m.M
	if ah != 0 {
		h = y
		goto d
	}
	ai = Fn29296(m, l2, l1)
	a = m.M
	if ai != 0 {
		h = y
		goto d
	}
	aj = Fn29296(m, o, l1)
	a = m.M
	if aj != 0 {
		h = y
		goto d
	}
	au = Fn30095(m, o, l2, B)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = au
	av = Fn30095(m, o, l1, B)
	a = m.M
	*D(p.Add(a, u(g))) = av
	ak = Fn30049(m, g+8, g)
	a = m.M
	h = ak
d:
	m.G0 = g + 16
	if h == 0 {
		goto g
	}
	q = 0
	C = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	al = m.G0
	j = al - 16
	m.G0 = j
	am = Fn29296(m, l1, r)
	a = m.M
	if am != 0 {
		k = q
		goto e
	}
	an = Fn29296(m, l1, l2)
	a = m.M
	if an != 0 {
		k = q
		goto e
	}
	ao = Fn29296(m, r, l2)
	a = m.M
	if ao != 0 {
		k = q
		goto e
	}
	aw = Fn30095(m, r, l1, C)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = aw
	ax = Fn30095(m, r, l2, C)
	a = m.M
	*D(p.Add(a, u(j))) = ax
	ap = Fn30049(m, j+8, j)
	a = m.M
	k = ap
e:
	m.G0 = j + 16
	return base.B2i32(h == q-k) & base.B2i32(k < h)
}
func Fn33587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, j, k, t, w, l, x, y, n, z, A, d, o, C, e i
	var D, c, f, E, F, G, q, H, g, h, J, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = s
b:
	if b != l3+4 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = w + l2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l)>>2)&1073741820)), 0, 4)))
	Fn33327(m, l1, x+l&15*248)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	return base.B2i32(j != 0)
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	e = C + o&15*248
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if D != 0 {
		goto a
	}
	c = 0
	f = e + 40
f:
	if c == 2 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+4))
	Fn33585(m, l1, e, f, d, c, l4, E, F, base.B2i32(d == l2))
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = c + 1
		f = f + 104
		goto f
	}
e:
	return 0
a:
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto g
	}
	H = Fn31424(m, q)
	a = m.M
	r = H
h:
	b = r
	goto b
g:
	g = b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != J {
		g = h
		goto i
	}
	r = h
	goto h
}
func Fn33722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q j
	var g, b, r i
	var c, h, s, k, e, l, t, w, n, f d
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = o
	g = 8
	b = l1 + g
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = q
	c = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = base.F64_mul(c, c)
	h = d(1)
	s = *D(p.Add(a, u(b)))
	k = base.F64_div(s, c)
	e = base.F64_sub(h, base.F64_mul(k, k))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = e
	l = base.F64_div(e, base.F64_sub(h, e))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = l
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = base.F64_sqrt(l)
	t = Fn33727(m, l0+16, l0+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = t
	w = *D(p.Add(a, u(b)))
	n = *D(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = -4626998257160447590
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = 4582062340878461975
	f = base.F64_div(base.F64_sub(n, w), n)
	*D(p.Add(a, v(u(l0))+56)) = f
	*D(p.Add(a, v(u(l0))+64)) = base.F64_div(base.F64_add(base.F64_mul(base.F64_div(f, base.F64_sub(d(2), f)), d(-4)), d(10)), d(15))
	return l0
}
func Fn34029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, j, k, t, w, l, x, y, n, z, A, d, o, C, e i
	var D, c, f, E, F, G, q, H, g, h, J, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = s
b:
	if b != l3+4 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = w + l2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l)>>2)&1073741820)), 0, 4)))
	Fn33327(m, l1, x+l&15*248)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	return base.B2i32(j != 0)
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	e = C + o&15*248
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if D != 0 {
		goto a
	}
	c = 0
	f = e + 40
f:
	if c == 2 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+4))
	Fn34027(m, l1, e, f, d, c, l4, E, F, base.B2i32(d == l2))
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = c + 1
		f = f + 104
		goto f
	}
e:
	return 0
a:
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto g
	}
	H = Fn31424(m, q)
	a = m.M
	r = H
h:
	b = r
	goto b
g:
	g = b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != J {
		g = h
		goto i
	}
	r = h
	goto h
}
func Fn34084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, k, l, n, o, d, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	_, _ = A, D
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn30374(m, b+12, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+4))
	t = Fn30376(m, r, s, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841392
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l3, b+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	d = d + 24
	goto c
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn30377(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
b:
	return 0
d:
	A = Fn30377(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = b + 48
	return l3
}
func Fn34175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, k, l, n, o, d, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	_, _ = A, D
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = Fn30374(m, b+12, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn30375(m, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+4))
	t = Fn30376(m, r, s, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841392
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l3, b+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	d = d + 24
	goto c
a:
	C = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn30377(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
b:
	return 0
d:
	A = Fn30377(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = b + 48
	return l3
}
func Fn34553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, j, k, t, w, l, x, y, n, z, A, d, o, C, e i
	var D, c, f, E, F, G, q, H, g, h, J, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = s
b:
	if b != l3+4 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = w + l2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l)>>2)&1073741820)), 0, 4)))
	Fn33327(m, l1, x+l&15*248)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	return base.B2i32(j != 0)
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	e = C + o&15*248
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if D != 0 {
		goto a
	}
	c = 0
	f = e + 40
f:
	if c == 2 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+4))
	Fn34551(m, l1, e, f, d, c, l4, E, F, base.B2i32(d == l2))
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = c + 1
		f = f + 104
		goto f
	}
e:
	return 0
a:
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto g
	}
	H = Fn31424(m, q)
	a = m.M
	r = H
h:
	b = r
	goto b
g:
	g = b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != J {
		g = h
		goto i
	}
	r = h
	goto h
}
func Fn34698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, j, k, t, w, l, x, y, n, z, A, d, o, C, e i
	var D, c, f, E, F, G, q, H, g, h, J, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = s
b:
	if b != l3+4 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if j == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = w + l2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(l)>>2)&1073741820)), 0, 4)))
	Fn33327(m, l1, x+l&15*248)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	return base.B2i32(j != 0)
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = A + d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(o)>>2)&1073741820)), 0, 4)))
	e = C + o&15*248
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if D != 0 {
		goto a
	}
	c = 0
	f = e + 40
f:
	if c == 2 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+4))
	Fn34696(m, l1, e, f, d, c, l4, E, F, base.B2i32(d == l2))
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = c + 1
		f = f + 104
		goto f
	}
e:
	return 0
a:
	q = *I(p.Add(a, v(u(b))+4))
	if q == 0 {
		goto g
	}
	H = Fn31424(m, q)
	a = m.M
	r = H
h:
	b = r
	goto b
g:
	g = b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != J {
		g = h
		goto i
	}
	r = h
	goto h
}
func Fn35443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn35444(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn35577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, e, f, g, h, n i
	var c, k j
	var o, q, r, s, t, w, x, y d
	l = m.G0
	b = l - 96
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = f
	*I(p.Add(a, v(u(b))+80)) = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = c
	k = 4607182418800017408
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*J(p.Add(a, v(u(b))+64)) = k
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(o, q)
	r = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(r, s)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(t, w)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(x, y)
	Fn35578(m, l0, b, b+88, b+80, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn36416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, z, l, t, E, e, F, G, H, J, b, A, n, w, x, K i
	var f, L, N, O, P, c, Q, R, S, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, B, o, y, ag, g, ah, ai, aj, ak, h i
	var q, C, r, al, j, am, an, ao, ap, k i
	var aq, ar, as, at, au, av, aw, ax d
	s = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	E = m.G0
	e = E - 16
	m.G0 = e
	F = Fn29296(m, l1, l)
	a = m.M
	if F != 0 {
		b = s
		goto b
	}
	G = Fn29296(m, l1, t)
	a = m.M
	if G != 0 {
		b = s
		goto b
	}
	H = Fn29296(m, l, t)
	a = m.M
	if H != 0 {
		b = s
		goto b
	}
	aq = Fn30095(m, l, l1, z)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aq
	ar = Fn30095(m, l, t, z)
	a = m.M
	*D(p.Add(a, u(e))) = ar
	J = Fn30049(m, e+8, e)
	a = m.M
	b = J
b:
	m.G0 = e + 16
	A = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	x = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	L = Fn29296(m, l2, n)
	a = m.M
	if L != 0 {
		c = x
		goto c
	}
	N = Fn29296(m, l2, w)
	a = m.M
	if N != 0 {
		c = x
		goto c
	}
	O = Fn29296(m, n, w)
	a = m.M
	if O != 0 {
		c = x
		goto c
	}
	as = Fn30095(m, n, l2, A)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = as
	at = Fn30095(m, n, w, A)
	a = m.M
	*D(p.Add(a, u(f))) = at
	P = Fn30049(m, f+8, f)
	a = m.M
	c = P
c:
	m.G0 = f + 16
	if b|c != 0 {
		goto h
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, v(u(l0))+4))
	S = Fn30036(m, Q, R, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, v(u(l0))+4))
	W = Fn30036(m, U, V, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return base.B2i32(S < W)
h:
	if b != 0 {
		goto f
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, v(u(l0))+4))
	aa = Fn30036(m, Y, Z, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != -1 {
		goto f
	}
	return 1
a:
	return 0
f:
	if c != 0 {
		goto i
	}
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(l0))+4))
	ae = Fn30036(m, ac, ad, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto g
	}
i:
	if b == c {
		goto j
	}
	return base.B2i32(c < b)
g:
	return 0
j:
	B = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+4))
	y = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = Fn29296(m, l2, o)
	a = m.M
	if ah != 0 {
		h = y
		goto d
	}
	ai = Fn29296(m, l2, l1)
	a = m.M
	if ai != 0 {
		h = y
		goto d
	}
	aj = Fn29296(m, o, l1)
	a = m.M
	if aj != 0 {
		h = y
		goto d
	}
	au = Fn30095(m, o, l2, B)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = au
	av = Fn30095(m, o, l1, B)
	a = m.M
	*D(p.Add(a, u(g))) = av
	ak = Fn30049(m, g+8, g)
	a = m.M
	h = ak
d:
	m.G0 = g + 16
	if h == 0 {
		goto g
	}
	q = 0
	C = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	al = m.G0
	j = al - 16
	m.G0 = j
	am = Fn29296(m, l1, r)
	a = m.M
	if am != 0 {
		k = q
		goto e
	}
	an = Fn29296(m, l1, l2)
	a = m.M
	if an != 0 {
		k = q
		goto e
	}
	ao = Fn29296(m, r, l2)
	a = m.M
	if ao != 0 {
		k = q
		goto e
	}
	aw = Fn30095(m, r, l1, C)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = aw
	ax = Fn30095(m, r, l2, C)
	a = m.M
	*D(p.Add(a, u(j))) = ax
	ap = Fn30049(m, j+8, j)
	a = m.M
	k = ap
e:
	m.G0 = j + 16
	return base.B2i32(h == q-k) & base.B2i32(h < k)
}
func Fn37924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, N, O, s, P, k, Q, R, l, f, c, n, o, t, g, w i
	var e, S, b, T, U, x, y, V, W, h, z, q, r, j, A, X i
	var Y, B, C, E, F, Z, aa, G, H, ab, ac, J, K i
	var ad, ae d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if L == 1 {
		K = 0
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = *I(p.Add(a, v(u(l2))+40))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < s {
		goto d
	}
	k = l1 + 4
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(N+O*20)), 4, 4)))
	R = *I(p.Add(a, v(u(l2))+48))
	l = 24
	f = Q + R*l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	t = -24
	g = c + (n-o)*l + t
	w = *I(p.Add(a, v(u(k))+4))
	e = c + (o^-1)*l + t
	S = m.G0
	b = S - 16
	m.G0 = b
	ad = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ad
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = ae
	T = Fn29370(m, b+8, b)
	a = m.M
	if T == n {
		x = n
		goto f
	}
	U = Fn38176(m, l2, e)
	a = m.M
	x = U
f:
	m.G0 = b + 16
	if x == 0 {
		goto g
	}
	y = -24
	V = base.I32_div_s(w-c, y)
	W = base.I32_rem_u_s(o+1, V+-1)
	h = c + (0-W)*24
	z = h + y
	q = h
h:
	r = q + -24
	if r != w {
		goto i
	}
	j = c
j:
	if j != h {
		goto k
	}
	C = h
l:
	E = C + -24
	F = Fn38174(m, g, l2, f)
	a = m.M
	Z = Fn38174(m, g, l2, E)
	a = m.M
	if F*Z == -1 {
		G = F
		goto m
	}
	aa = Fn29558(m, e, E, f)
	a = m.M
	G = aa
m:
	return base.B2i32(G == -1)
a:
	return K
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	k = P + s*24
	goto e
g:
	H = Fn38174(m, g, l2, f)
	a = m.M
	ab = Fn38174(m, g, l2, e)
	a = m.M
	if H*ab == -1 {
		J = H
		goto n
	}
	ac = Fn38175(m, l2, e, f)
	a = m.M
	J = ac
n:
	K = base.B2i32(J == -1)
	goto a
b:
	C = B
	goto l
o:
	B = r
	goto b
i:
	Y = Fn29294(m, z, q+-48)
	a = m.M
	if Y != 0 {
		q = r
		goto h
	}
	goto o
c:
	B = j + 0
	goto b
k:
	A = j + -24
	X = Fn29294(m, z, A)
	a = m.M
	if X != 0 {
		j = A
		goto j
	}
	goto c
	goto c
}
func Fn39044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, R, S, t, T, n, U, V, o, f, d, q, w, g, x, h i
	var W, y, e, z, X, A, Y, Z, k, B, r, s, l, C, aa, ab i
	var D, E, F, ac, b, G, H, ad, ae, K, af, c, L, N, ag, ah i
	var O, P i
	var ai, aj, ak, al j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if Q == 1 {
		P = 0
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	S = *I(p.Add(a, v(u(l2))+40))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < t {
		goto d
	}
	n = l1 + 4
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+S*20)), 4, 4)))
	V = *I(p.Add(a, v(u(l2))+48))
	o = 24
	f = U + V*o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	w = -24
	g = d + (0-q)*o + w
	x = *I(p.Add(a, v(u(n))+4))
	h = d + (q^-1)*o + w
	W = m.G0
	y = 32
	e = W - y
	m.G0 = e
	z = e + 16
	Fn29877(m, l2, z)
	a = m.M
	Fn29839(m, h, e)
	a = m.M
	X = Fn29840(m, z, e)
	a = m.M
	m.G0 = e + y
	if X == 0 {
		goto f
	}
	A = -24
	Y = base.I32_div_s(x-d, A)
	Z = base.I32_rem_u_s(q+1, Y+-1)
	k = d + (0-Z)*24
	B = k + A
	r = k
g:
	s = r + -24
	if s != x {
		goto h
	}
	l = d
i:
	if l != k {
		goto j
	}
	E = k
k:
	F = E + -24
	ac = m.G0
	b = ac - 16
	m.G0 = b
	G = 8
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l3+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+G)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aj
	H = Fn38480(m, b, g, l2, f)
	a = m.M
	ad = Fn38480(m, b, g, l2, F)
	a = m.M
	if H*ad == -1 {
		K = H
		goto l
	}
	ae = Fn30039(m, b, h, F, f)
	a = m.M
	K = ae
l:
	m.G0 = b + 16
	return base.B2i32(K == -1)
a:
	return P
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	n = T + t*24
	goto e
f:
	af = m.G0
	c = af - 16
	m.G0 = c
	L = 8
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l3+L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = al
	N = Fn38480(m, c, g, l2, f)
	a = m.M
	ag = Fn38480(m, c, g, l2, h)
	a = m.M
	if N*ag == -1 {
		O = N
		goto m
	}
	ah = Fn38481(m, c, l2, h, f)
	a = m.M
	O = ah
m:
	m.G0 = c + 16
	P = base.B2i32(O == -1)
	goto a
b:
	E = D
	goto k
n:
	D = s
	goto b
h:
	ab = Fn29296(m, B, r+-48)
	a = m.M
	if ab != 0 {
		r = s
		goto g
	}
	goto n
c:
	D = l + 0
	goto b
j:
	C = l + -24
	aa = Fn29296(m, B, C)
	a = m.M
	if aa != 0 {
		l = C
		goto i
	}
	goto c
	goto c
}
func Fn39266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, r, b, s, t, c, o, e, w, x, f, y, z, q, A, B i
	var g, h, j i
	var k, l d
	n = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10845080
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = k
	l = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = l
	*D(p.Add(a, v(u(b))+40)) = k
	*D(p.Add(a, v(u(b))+32)) = l
	*D(p.Add(a, v(u(b))+24)) = k
	*D(p.Add(a, v(u(b))+16)) = l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = *I(p.Add(a, v(u(l1))+4))
	c = t
	o = n
	e = n
d:
	if c == s {
		g = o
		h = e
		goto a
	}
	if e&1 != 0 {
		goto e
	}
	w = Fn39252(m, l0, c, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		j = 1
		goto c
	}
	f = 0
	y = Fn35238(m, b+8, c, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		g = f
		h = f
		goto a
	}
	j = f
c:
	c = c + 24
	o = 1
	e = j
	goto d
a:
	m.G0 = b + 64
	return h & g & 1
e:
	q = 1
	A = Fn35238(m, b+8, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		j = q
		goto c
	}
	g = 0
	h = q
	goto a
b:
	return 0
}
func Fn39316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, r, b, s, t, c, o, e, w, x, f, y, z, q, A, B i
	var g, h, j i
	var k, l d
	n = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10845080
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = k
	l = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = l
	*D(p.Add(a, v(u(b))+40)) = k
	*D(p.Add(a, v(u(b))+32)) = l
	*D(p.Add(a, v(u(b))+24)) = k
	*D(p.Add(a, v(u(b))+16)) = l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = *I(p.Add(a, v(u(l1))+4))
	c = t
	o = n
	e = n
d:
	if c == s {
		g = o
		h = e
		goto a
	}
	if e&1 != 0 {
		goto e
	}
	w = Fn39241(m, l0, c, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		j = 1
		goto c
	}
	f = 0
	y = Fn35238(m, b+8, c, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		g = f
		h = f
		goto a
	}
	j = f
c:
	c = c + 24
	o = 1
	e = j
	goto d
a:
	m.G0 = b + 64
	return h & g & 1
e:
	q = 1
	A = Fn35238(m, b+8, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		j = q
		goto c
	}
	g = 0
	h = q
	goto a
b:
	return 0
}
func Fn39401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, h, x, j, y, k, l, z, c, A, C, n, E, F i
	var G, f, o, q, H, J, K, L, N, O, P, Q, R, S, T, r i
	var U, g, V, W, e i
	var X, Y d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s == 3 {
		e = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	h = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if u(h) < 2 {
		e = 1
		goto a
	}
	if h != 2 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = y + -24
	l = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	X = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(c))) = Y
	A = Fn29370(m, c+8, c)
	a = m.M
	if A == l {
		n = l
		goto e
	}
	C = Fn29440(m, j, k)
	a = m.M
	n = C
e:
	m.G0 = c + 16
	if n == 0 {
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
f:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
d:
	if g == 3 {
		e = 0
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	e = W ^ 1
a:
	return e & 1
b:
	return 0
c:
	G = *I(p.Add(a, u(l0)))
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))) = b(f)
	o = *I(p.Add(a, v(u(l0))+8))
	q = o | f
	*I(p.Add(a, v(u(l0))+8)) = q
	if u(f) < u(o) {
		g = q
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = Fn29384(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29384(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto f
	}
g:
	R = *I(p.Add(a, u(l0)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+8))
	r = T | 2
	*I(p.Add(a, v(u(l0))+8)) = r
	g = r
	goto d
}
func Fn39454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, w, h, x, j, y, k, l, z, c, A, C, n, E, F i
	var G, f, o, q, H, J, K, L, N, O, P, Q, R, S, T, r i
	var U, g, V, W, e i
	var X, Y d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s == 3 {
		e = 0
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	h = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if u(h) < 2 {
		e = 1
		goto a
	}
	if h != 2 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = y + -24
	l = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	X = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = X
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(c))) = Y
	A = Fn29370(m, c+8, c)
	a = m.M
	if A == l {
		n = l
		goto e
	}
	C = Fn29440(m, j, k)
	a = m.M
	n = C
e:
	m.G0 = c + 16
	if n == 0 {
		goto c
	}
	E = *I(p.Add(a, u(l0)))
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))) = b(F)
f:
	U = *I(p.Add(a, v(u(l0))+8))
	g = U
d:
	if g == 3 {
		e = 0
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))))
	e = W ^ 1
a:
	return e & 1
b:
	return 0
c:
	G = *I(p.Add(a, u(l0)))
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))) = b(f)
	o = *I(p.Add(a, v(u(l0))+8))
	q = o | f
	*I(p.Add(a, v(u(l0))+8)) = q
	if u(f) < u(o) {
		g = q
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	K = Fn29384(m, H, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	P = Fn29384(m, N, O+-24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto f
	}
g:
	R = *I(p.Add(a, u(l0)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+8))
	r = T | 2
	*I(p.Add(a, v(u(l0))+8)) = r
	g = r
	goto d
}
func Fn39533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, g, s, t, w, x, h, c, j, y, z, A, C, e i
	var k, l, D, E, F, G, H, J, K, L, N, O, P, n, Q, f i
	var R, S, d i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o == 3 {
		d = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	g = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if u(g) < 2 {
		d = 1
		goto a
	}
	if g != 2 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = m.G0
	h = 32
	c = x - h
	m.G0 = c
	j = c + 16
	Fn29839(m, t, j)
	a = m.M
	Fn29839(m, w+-24, c)
	a = m.M
	y = Fn29840(m, j, c)
	a = m.M
	m.G0 = c + h
	if y == 0 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9, 1))) = b(A)
e:
	Q = *I(p.Add(a, v(u(l0))+8))
	f = Q
d:
	if f == 3 {
		d = 0
		goto a
	}
	R = *I(p.Add(a, u(l0)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))))
	d = S ^ 1
a:
	return d & 1
b:
	return 0
c:
	C = *I(p.Add(a, u(l0)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 9, 1))) = b(e)
	k = *I(p.Add(a, v(u(l0))+8))
	l = k | e
	*I(p.Add(a, v(u(l0))+8)) = l
	if u(e) < u(k) {
		f = l
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29337(m, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29337(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto e
	}
f:
	N = *I(p.Add(a, u(l0)))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+8))
	n = P | 2
	*I(p.Add(a, v(u(l0))+8)) = n
	f = n
	goto d
}
func Fn39586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, g, s, t, w, x, h, c, j, y, z, A, C, e i
	var k, l, D, E, F, G, H, J, K, L, N, O, P, n, Q, f i
	var R, S, d i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o == 3 {
		d = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	g = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if u(g) < 2 {
		d = 1
		goto a
	}
	if g != 2 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	x = m.G0
	h = 32
	c = x - h
	m.G0 = c
	j = c + 16
	Fn29839(m, t, j)
	a = m.M
	Fn29839(m, w+-24, c)
	a = m.M
	y = Fn29840(m, j, c)
	a = m.M
	m.G0 = c + h
	if y == 0 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 9, 1))) = b(A)
e:
	Q = *I(p.Add(a, v(u(l0))+8))
	f = Q
d:
	if f == 3 {
		d = 0
		goto a
	}
	R = *I(p.Add(a, u(l0)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))))
	d = S ^ 1
a:
	return d & 1
b:
	return 0
c:
	C = *I(p.Add(a, u(l0)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 9, 1))) = b(e)
	k = *I(p.Add(a, v(u(l0))+8))
	l = k | e
	*I(p.Add(a, v(u(l0))+8)) = l
	if u(e) < u(k) {
		f = l
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = Fn29337(m, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = Fn29337(m, H, J+-24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto e
	}
f:
	N = *I(p.Add(a, u(l0)))
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 9, 1))) = b(O)
	P = *I(p.Add(a, v(u(l0))+8))
	n = P | 2
	*I(p.Add(a, v(u(l0))+8)) = n
	f = n
	goto d
}
func Fn40051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, y, b, z, c, A, B, l, n, C, e, E, F, o, q, G i
	var H, K, L, N, O, g i
	var P, Q, R, S, T, r, h, U, s, k, t, V, W, w, x d
	var X, Y j
	_, _, _ = G, K, N
	f = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	z = m.G0
	c = z - 16
	m.G0 = c
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(c))) = Q
	A = Fn29370(m, c+8, c)
	a = m.M
	if A == f {
		l = f
		goto c
	}
	B = Fn37154(m, l1, l2)
	a = m.M
	l = B
c:
	m.G0 = c + 16
	if l != 0 {
		g = f
		goto b
	}
	n = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*D(p.Add(a, u(e))) = S
	E = Fn29370(m, e+8, e)
	a = m.M
	if E == n {
		o = n
		goto d
	}
	F = Fn37154(m, l3, l4)
	a = m.M
	o = F
d:
	m.G0 = e + 16
	if o != 0 {
		g = f
		goto b
	}
	q = b + 24
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Y
	*I(p.Add(a, v(u(b))+8)) = 10841320
	T = *D(p.Add(a, v(u(b))+16))
	r = *D(p.Add(a, v(u(l2))+8))
	h = base.F64_sub(T, r)
	U = *D(p.Add(a, u(q)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	k = base.F64_sub(U, s)
	t = base.F64_sqrt(base.F64_add(base.F64_mul(h, h), base.F64_mul(k, k)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	w = base.F64_mul(V, base.F64_abs(W))
	if base.F64_gt(t, w) == 0 {
		goto e
	}
	x = base.F64_div(w, t)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = base.F64_add(base.F64_mul(k, x), s)
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(base.F64_mul(h, x), r)
e:
	G = Fn32201(m, l6, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn32201(m, l6, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn32201(m, l6, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 1
b:
	m.G0 = b + 32
	return g
a:
	return 0
}
func Fn40387(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	c := m.M
	var k, a, l, f, g, h, e, n i
	var o, q, r, s, t, w j
	var x d
	k = m.G0
	a = k - 112
	m.G0 = a
	Fn34223(m, a+56, l1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = 8
	o = *J(p.Add(c, base.MemoryEA(m, v(u(l2+g)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+48)), 0, 8))) = o
	q = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 8))) = q
	h = a + 104
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 4))) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+84)), 0, 1))) = b(e)
	r = *J(p.Add(c, base.MemoryEA(m, v(u(a+64)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+32)), 0, 8))) = r
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 108, 1))) = b(e)
	s = *J(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+16)), 0, 8))) = s
	*I(p.Add(c, v(u(a))+100)) = f
	*I(p.Add(c, v(u(a))+96)) = f
	*I(p.Add(c, v(u(a))+80)) = e
	t = *J(p.Add(c, v(u(a))+56))
	*J(p.Add(c, v(u(a))+24)) = t
	w = *J(p.Add(c, v(u(a))+96))
	*J(p.Add(c, v(u(a))+8)) = w
	Fn40740(m, l0, a+24, a+g, a+40, a+72, a+88)
	c = m.M
	n = m.ExcPending
	if n == 0 {
		x = *D(p.Add(c, v(u(a))+88))
		m.G0 = a + 112
		return x
	}
a:
	return d(0)
}
func Fn40573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var ar, g, as, O, k, at, P, l, au, b, Q, R, S, T, av, c i
	var U, V, W, X, aw, e, Y, Z, aa, ax, f, ab, ac, ad i
	var ay, ae, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, n, aJ, o, q d
	var aK, aL, af, aM, aN, aO, aP, r, s, aQ, aR, ag, ah, aS, aT, aU d
	var t, aV, w, x, aW, aX, ai, aY, aZ, a0, a1, y, z, a2, a3, aj d
	var ak, a4, a5, a6, a7, a8, A, a9, B, C, ba, bb, al, bc, bd, be d
	var bf, E, F, bg, bh, am, an, bi, bj, bk, bl, bm, G, bn, H, K d
	var bo, bp, ao, bq, br, bs, bt, L, N, bu, bv, ap, aq, h d
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ j
	ar = m.G0
	g = ar - 32
	m.G0 = g
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ge(ay, ae) == 0 {
		goto g
	}
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_ge(ae, az) == 0 {
		goto b
	}
	aA = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = aB
	as = m.G0
	O = 16
	k = as - O
	m.G0 = k
	at = Fn29441(m, g, g+24, k+15)
	a = m.M
	m.G0 = k + O
	if at == 0 {
		goto h
	}
	P = g + 16
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	aD = *D(p.Add(a, v(u(l0))+16))
	if base.F64_gt(aC, aD) != 0 {
		goto i
	}
	l = l0
j:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = bw
	*I(p.Add(a, u(g))) = 10841320
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(g))+8)) = bx
	aE = *D(p.Add(a, u(P)))
	aF = *D(p.Add(a, v(u(l3))+8))
	if base.F64_ge(aE, aF) == 0 {
		goto b
	}
	au = m.G0
	b = au - 64
	m.G0 = b
	Q = 8
	R = b + 56
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l3+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = by
	S = b + 16
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l2+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = bz
	bA = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = bA
	aG = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(b))+32)) = aG
	aH = *D(p.Add(a, v(u(g))+16))
	*D(p.Add(a, v(u(b))+40)) = aH
	bB = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(b))+16)) = bB
	Fn37550(m, b+48, S)
	a = m.M
	Fn37550(m, b+32, S)
	a = m.M
	aI = *D(p.Add(a, v(u(b))+32))
	n = *D(p.Add(a, v(u(b))+48))
	aJ = *D(p.Add(a, v(u(b))+40))
	o = *D(p.Add(a, u(R)))
	q = base.F64_add(base.F64_mul(aI, n), base.F64_mul(aJ, o))
	if base.F64_le(q, d(0)) == 0 {
		goto k
	}
	aK = *D(p.Add(a, v(u(l2))+8))
	aL = *D(p.Add(a, u(l2)))
	r = aK
	s = aL
c:
	aQ = *D(p.Add(a, v(u(g))+8))
	aR = *D(p.Add(a, v(u(g))+16))
	m.G0 = b + 64
	ag = base.F64_sub(aR, r)
	ah = base.F64_sub(aQ, s)
	h = base.F64_add(base.F64_mul(ag, ag), base.F64_add(base.F64_mul(ah, ah), d(0)))
a:
	m.G0 = g + 32
	return h
g:
	ax = m.G0
	f = ax - 64
	m.G0 = f
	ab = f + 40
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = bI
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = bi
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = bj
	bJ = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(f))+32)) = bJ
	bk = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(f))+16)) = bk
	bl = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(f))+24)) = bl
	ac = f + 16
	Fn37550(m, f+48, ac)
	a = m.M
	Fn37550(m, f+32, ac)
	a = m.M
	bm = *D(p.Add(a, v(u(f))+32))
	G = *D(p.Add(a, v(u(f))+48))
	bn = *D(p.Add(a, u(ab)))
	H = *D(p.Add(a, v(u(f))+56))
	K = base.F64_add(base.F64_mul(bm, G), base.F64_mul(bn, H))
	if base.F64_le(K, d(0)) == 0 {
		goto l
	}
	bo = *D(p.Add(a, v(u(l0))+16))
	bp = *D(p.Add(a, v(u(l0))+8))
	L = bo
	N = bp
d:
	bu = *D(p.Add(a, u(l2)))
	bv = *D(p.Add(a, v(u(l2))+8))
	m.G0 = f + 64
	ap = base.F64_sub(bv, L)
	aq = base.F64_sub(bu, N)
	h = base.F64_add(base.F64_mul(ap, ap), base.F64_add(base.F64_mul(aq, aq), d(0)))
	goto a
b:
	aw = m.G0
	e = aw - 64
	m.G0 = e
	Y = e + 40
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = bG
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = a4
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = a5
	bH = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(e))+32)) = bH
	a6 = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(e))+16)) = a6
	a7 = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(e))+24)) = a7
	Z = e + 16
	Fn37550(m, e+48, Z)
	a = m.M
	Fn37550(m, e+32, Z)
	a = m.M
	a8 = *D(p.Add(a, v(u(e))+32))
	A = *D(p.Add(a, v(u(e))+48))
	a9 = *D(p.Add(a, u(Y)))
	B = *D(p.Add(a, v(u(e))+56))
	C = base.F64_add(base.F64_mul(a8, A), base.F64_mul(a9, B))
	if base.F64_le(C, d(0)) == 0 {
		goto m
	}
	ba = *D(p.Add(a, v(u(l0))+16))
	bb = *D(p.Add(a, v(u(l0))+8))
	E = ba
	F = bb
e:
	bg = *D(p.Add(a, u(l3)))
	bh = *D(p.Add(a, v(u(l3))+8))
	m.G0 = e + 64
	am = base.F64_sub(bh, E)
	an = base.F64_sub(bg, F)
	h = base.F64_add(base.F64_mul(am, am), base.F64_add(base.F64_mul(an, an), d(0)))
	goto a
h:
	av = m.G0
	c = av - 64
	m.G0 = c
	U = 8
	V = c + 56
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l3+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = bC
	W = c + 16
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l2+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bD
	bE = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = bE
	aS = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = aS
	aT = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+40)) = aT
	bF = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+16)) = bF
	Fn37550(m, c+48, W)
	a = m.M
	Fn37550(m, c+32, W)
	a = m.M
	aU = *D(p.Add(a, v(u(c))+32))
	t = *D(p.Add(a, v(u(c))+48))
	aV = *D(p.Add(a, v(u(c))+40))
	w = *D(p.Add(a, u(V)))
	x = base.F64_add(base.F64_mul(aU, t), base.F64_mul(aV, w))
	if base.F64_le(x, d(0)) == 0 {
		goto n
	}
	aW = *D(p.Add(a, v(u(l2))+8))
	aX = *D(p.Add(a, u(l2)))
	y = aW
	z = aX
f:
	a2 = *D(p.Add(a, v(u(l0))+8))
	a3 = *D(p.Add(a, v(u(l0))+16))
	m.G0 = c + 64
	aj = base.F64_sub(a3, y)
	ak = base.F64_sub(a2, z)
	h = base.F64_add(base.F64_mul(aj, aj), base.F64_add(base.F64_mul(ak, ak), d(0)))
	goto a
i:
	l = l1
	goto j
k:
	af = base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))
	if base.F64_le(af, q) != 0 {
		aM = *D(p.Add(a, v(u(l3))+8))
		aN = *D(p.Add(a, u(l3)))
		r = aM
		s = aN
		goto c
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(q, af)
	T = b + 48
	Fn37551(m, T, b+8)
	a = m.M
	Fn37552(m, b+16, T)
	a = m.M
	aO = *D(p.Add(a, v(u(b))+24))
	aP = *D(p.Add(a, v(u(b))+16))
	r = aO
	s = aP
	goto c
n:
	ai = base.F64_add(base.F64_mul(t, t), base.F64_mul(w, w))
	if base.F64_le(ai, x) != 0 {
		aY = *D(p.Add(a, v(u(l3))+8))
		aZ = *D(p.Add(a, u(l3)))
		y = aY
		z = aZ
		goto f
	}
	*D(p.Add(a, v(u(c))+8)) = base.F64_div(x, ai)
	X = c + 48
	Fn37551(m, X, c+8)
	a = m.M
	Fn37552(m, c+16, X)
	a = m.M
	a0 = *D(p.Add(a, v(u(c))+24))
	a1 = *D(p.Add(a, v(u(c))+16))
	y = a0
	z = a1
	goto f
m:
	al = base.F64_add(base.F64_mul(A, A), base.F64_mul(B, B))
	if base.F64_le(al, C) != 0 {
		bc = *D(p.Add(a, v(u(l1))+16))
		bd = *D(p.Add(a, v(u(l1))+8))
		E = bc
		F = bd
		goto e
	}
	*D(p.Add(a, v(u(e))+8)) = base.F64_div(C, al)
	aa = e + 48
	Fn37551(m, aa, e+8)
	a = m.M
	Fn37552(m, e+16, aa)
	a = m.M
	be = *D(p.Add(a, v(u(e))+24))
	bf = *D(p.Add(a, v(u(e))+16))
	E = be
	F = bf
	goto e
l:
	ao = base.F64_add(base.F64_mul(G, G), base.F64_mul(H, H))
	if base.F64_le(ao, K) != 0 {
		bq = *D(p.Add(a, v(u(l1))+16))
		br = *D(p.Add(a, v(u(l1))+8))
		L = bq
		N = br
		goto d
	}
	*D(p.Add(a, v(u(f))+8)) = base.F64_div(K, ao)
	ad = f + 48
	Fn37551(m, ad, f+8)
	a = m.M
	Fn37552(m, f+16, ad)
	a = m.M
	bs = *D(p.Add(a, v(u(f))+24))
	bt = *D(p.Add(a, v(u(f))+16))
	L = bs
	N = bt
	goto d
}
func Fn40574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var ar, g, as, O, k, at, P, l, au, b, Q, R, S, T, av, c i
	var U, V, W, X, aw, e, Y, Z, aa, ax, f, ab, ac, ad i
	var ay, ae, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, n, aJ, o, q d
	var aK, aL, af, aM, aN, aO, aP, r, s, aQ, aR, ag, ah, aS, aT, aU d
	var t, aV, w, x, aW, aX, ai, aY, aZ, a0, a1, y, z, a2, a3, aj d
	var ak, a4, a5, a6, a7, a8, A, a9, B, C, ba, bb, al, bc, bd, be d
	var bf, E, F, bg, bh, am, an, bi, bj, bk, bl, bm, G, bn, H, K d
	var bo, bp, ao, bq, br, bs, bt, L, N, bu, bv, ap, aq, h d
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ j
	ar = m.G0
	g = ar - 32
	m.G0 = g
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(ay, ae) == 0 {
		goto g
	}
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_le(ae, az) == 0 {
		goto b
	}
	aA = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aA
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = aB
	as = m.G0
	O = 16
	k = as - O
	m.G0 = k
	at = Fn29441(m, g, g+24, k+15)
	a = m.M
	m.G0 = k + O
	if at == 0 {
		goto h
	}
	P = g + 16
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	aD = *D(p.Add(a, v(u(l0))+16))
	if base.F64_gt(aC, aD) != 0 {
		goto i
	}
	l = l0
j:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = bw
	*I(p.Add(a, u(g))) = 10841320
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(g))+8)) = bx
	aE = *D(p.Add(a, u(P)))
	aF = *D(p.Add(a, v(u(l3))+8))
	if base.F64_le(aE, aF) == 0 {
		goto b
	}
	au = m.G0
	b = au - 64
	m.G0 = b
	Q = 8
	R = b + 56
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l3+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = by
	S = b + 16
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l2+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = bz
	bA = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = bA
	aG = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(b))+32)) = aG
	aH = *D(p.Add(a, v(u(g))+16))
	*D(p.Add(a, v(u(b))+40)) = aH
	bB = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(b))+16)) = bB
	Fn37550(m, b+48, S)
	a = m.M
	Fn37550(m, b+32, S)
	a = m.M
	aI = *D(p.Add(a, v(u(b))+32))
	n = *D(p.Add(a, v(u(b))+48))
	aJ = *D(p.Add(a, v(u(b))+40))
	o = *D(p.Add(a, u(R)))
	q = base.F64_add(base.F64_mul(aI, n), base.F64_mul(aJ, o))
	if base.F64_le(q, d(0)) == 0 {
		goto k
	}
	aK = *D(p.Add(a, v(u(l2))+8))
	aL = *D(p.Add(a, u(l2)))
	r = aK
	s = aL
c:
	aQ = *D(p.Add(a, v(u(g))+8))
	aR = *D(p.Add(a, v(u(g))+16))
	m.G0 = b + 64
	ag = base.F64_sub(aR, r)
	ah = base.F64_sub(aQ, s)
	h = base.F64_add(base.F64_mul(ag, ag), base.F64_add(base.F64_mul(ah, ah), d(0)))
a:
	m.G0 = g + 32
	return h
g:
	ax = m.G0
	f = ax - 64
	m.G0 = f
	ab = f + 40
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = bI
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = bi
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = bj
	bJ = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(f))+32)) = bJ
	bk = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(f))+16)) = bk
	bl = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(f))+24)) = bl
	ac = f + 16
	Fn37550(m, f+48, ac)
	a = m.M
	Fn37550(m, f+32, ac)
	a = m.M
	bm = *D(p.Add(a, v(u(f))+32))
	G = *D(p.Add(a, v(u(f))+48))
	bn = *D(p.Add(a, u(ab)))
	H = *D(p.Add(a, v(u(f))+56))
	K = base.F64_add(base.F64_mul(bm, G), base.F64_mul(bn, H))
	if base.F64_le(K, d(0)) == 0 {
		goto l
	}
	bo = *D(p.Add(a, v(u(l0))+16))
	bp = *D(p.Add(a, v(u(l0))+8))
	L = bo
	N = bp
d:
	bu = *D(p.Add(a, u(l2)))
	bv = *D(p.Add(a, v(u(l2))+8))
	m.G0 = f + 64
	ap = base.F64_sub(bv, L)
	aq = base.F64_sub(bu, N)
	h = base.F64_add(base.F64_mul(ap, ap), base.F64_add(base.F64_mul(aq, aq), d(0)))
	goto a
b:
	aw = m.G0
	e = aw - 64
	m.G0 = e
	Y = e + 40
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = bG
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = a4
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = a5
	bH = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(e))+32)) = bH
	a6 = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(e))+16)) = a6
	a7 = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(e))+24)) = a7
	Z = e + 16
	Fn37550(m, e+48, Z)
	a = m.M
	Fn37550(m, e+32, Z)
	a = m.M
	a8 = *D(p.Add(a, v(u(e))+32))
	A = *D(p.Add(a, v(u(e))+48))
	a9 = *D(p.Add(a, u(Y)))
	B = *D(p.Add(a, v(u(e))+56))
	C = base.F64_add(base.F64_mul(a8, A), base.F64_mul(a9, B))
	if base.F64_le(C, d(0)) == 0 {
		goto m
	}
	ba = *D(p.Add(a, v(u(l0))+16))
	bb = *D(p.Add(a, v(u(l0))+8))
	E = ba
	F = bb
e:
	bg = *D(p.Add(a, u(l3)))
	bh = *D(p.Add(a, v(u(l3))+8))
	m.G0 = e + 64
	am = base.F64_sub(bh, E)
	an = base.F64_sub(bg, F)
	h = base.F64_add(base.F64_mul(am, am), base.F64_add(base.F64_mul(an, an), d(0)))
	goto a
h:
	av = m.G0
	c = av - 64
	m.G0 = c
	U = 8
	V = c + 56
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l3+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = bC
	W = c + 16
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l2+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bD
	bE = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = bE
	aS = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(c))+32)) = aS
	aT = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(c))+40)) = aT
	bF = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+16)) = bF
	Fn37550(m, c+48, W)
	a = m.M
	Fn37550(m, c+32, W)
	a = m.M
	aU = *D(p.Add(a, v(u(c))+32))
	t = *D(p.Add(a, v(u(c))+48))
	aV = *D(p.Add(a, v(u(c))+40))
	w = *D(p.Add(a, u(V)))
	x = base.F64_add(base.F64_mul(aU, t), base.F64_mul(aV, w))
	if base.F64_le(x, d(0)) == 0 {
		goto n
	}
	aW = *D(p.Add(a, v(u(l2))+8))
	aX = *D(p.Add(a, u(l2)))
	y = aW
	z = aX
f:
	a2 = *D(p.Add(a, v(u(l0))+8))
	a3 = *D(p.Add(a, v(u(l0))+16))
	m.G0 = c + 64
	aj = base.F64_sub(a3, y)
	ak = base.F64_sub(a2, z)
	h = base.F64_add(base.F64_mul(aj, aj), base.F64_add(base.F64_mul(ak, ak), d(0)))
	goto a
i:
	l = l1
	goto j
k:
	af = base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))
	if base.F64_le(af, q) != 0 {
		aM = *D(p.Add(a, v(u(l3))+8))
		aN = *D(p.Add(a, u(l3)))
		r = aM
		s = aN
		goto c
	}
	*D(p.Add(a, v(u(b))+8)) = base.F64_div(q, af)
	T = b + 48
	Fn37551(m, T, b+8)
	a = m.M
	Fn37552(m, b+16, T)
	a = m.M
	aO = *D(p.Add(a, v(u(b))+24))
	aP = *D(p.Add(a, v(u(b))+16))
	r = aO
	s = aP
	goto c
n:
	ai = base.F64_add(base.F64_mul(t, t), base.F64_mul(w, w))
	if base.F64_le(ai, x) != 0 {
		aY = *D(p.Add(a, v(u(l3))+8))
		aZ = *D(p.Add(a, u(l3)))
		y = aY
		z = aZ
		goto f
	}
	*D(p.Add(a, v(u(c))+8)) = base.F64_div(x, ai)
	X = c + 48
	Fn37551(m, X, c+8)
	a = m.M
	Fn37552(m, c+16, X)
	a = m.M
	a0 = *D(p.Add(a, v(u(c))+24))
	a1 = *D(p.Add(a, v(u(c))+16))
	y = a0
	z = a1
	goto f
m:
	al = base.F64_add(base.F64_mul(A, A), base.F64_mul(B, B))
	if base.F64_le(al, C) != 0 {
		bc = *D(p.Add(a, v(u(l1))+16))
		bd = *D(p.Add(a, v(u(l1))+8))
		E = bc
		F = bd
		goto e
	}
	*D(p.Add(a, v(u(e))+8)) = base.F64_div(C, al)
	aa = e + 48
	Fn37551(m, aa, e+8)
	a = m.M
	Fn37552(m, e+16, aa)
	a = m.M
	be = *D(p.Add(a, v(u(e))+24))
	bf = *D(p.Add(a, v(u(e))+16))
	E = be
	F = bf
	goto e
l:
	ao = base.F64_add(base.F64_mul(G, G), base.F64_mul(H, H))
	if base.F64_le(ao, K) != 0 {
		bq = *D(p.Add(a, v(u(l1))+16))
		br = *D(p.Add(a, v(u(l1))+8))
		L = bq
		N = br
		goto d
	}
	*D(p.Add(a, v(u(f))+8)) = base.F64_div(K, ao)
	ad = f + 48
	Fn37551(m, ad, f+8)
	a = m.M
	Fn37552(m, f+16, ad)
	a = m.M
	bs = *D(p.Add(a, v(u(f))+24))
	bt = *D(p.Add(a, v(u(f))+16))
	L = bs
	N = bt
	goto d
}
func Fn40671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, e, f, g, r, h, k, c, s, t, w, x, y, z, l i
	var A, n, o i
	var C, D, E, F j
	q = m.G0
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = D
	d = 8
	e = l0 + d
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	f = l1 + d
	F = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = F
	*J(p.Add(a, u(l1))) = C
	*J(p.Add(a, u(f))) = E
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = r
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = k
	c = q - 32
	n = 28
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = t
	w = *I(p.Add(a, v(u(l1))+16))
	if k == w {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = x
		o = 28
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 1))) = b(y)
	}
	*I(p.Add(a, v(u(l1))+20)) = h
	*I(p.Add(a, v(u(l1))+16)) = g
	if g == h {
	} else {
		z = *I(p.Add(a, v(u(c))+24))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = z
		l = 28
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))) = b(A)
	}
	return
}
func Fn40925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, e, f, g, r, h, k, c, s, t, w, x, y, z, l i
	var A, n, o i
	var C, D, E, F j
	q = m.G0
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = D
	d = 8
	e = l0 + d
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	f = l1 + d
	F = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = F
	*J(p.Add(a, u(l1))) = C
	*J(p.Add(a, u(f))) = E
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = r
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = k
	c = q - 32
	n = 28
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = t
	w = *I(p.Add(a, v(u(l1))+16))
	if k == w {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = x
		o = 28
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 1))) = b(y)
	}
	*I(p.Add(a, v(u(l1))+20)) = h
	*I(p.Add(a, v(u(l1))+16)) = g
	if g == h {
	} else {
		z = *I(p.Add(a, v(u(c))+24))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = z
		l = 28
		A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))) = b(A)
	}
	return
}
func Fn42098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, q, r, f, s, t, w, x, y, z, e, h i
	var A i
	var B, C, E, c, F, G, H, K, g d
	var L j
	_, _ = x, y
	k = m.G0
	b = k - 32
	m.G0 = b
	l = base.AtomicLoad32_8u(m, i(0), i(18372848))
	if l&1 != 0 {
		goto c
	}
	n = Fn8947(m, 18372848)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372840, 8))) = 4609753056924675352
	Fn8949(m, 18372848)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	r = 0
	C = *D(p.Add(a, base.MemoryEA(m, 0, 18372840, 8)))
	if base.F64_le(base.F64_abs(base.F64_sub(base.F64_abs(B), C)), d(1e-10)) == r {
		goto d
	}
	f = Fn41819(m, b+16, -20)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 412316860487
	*I(p.Add(a, v(u(b))+4)) = 584168
	*I(p.Add(a, u(b))) = 247187
	Fn41820(m, f, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = E
	c = *D(p.Add(a, u(l3)))
	z = m.G0
	e = z - 16
	m.G0 = e
	h = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(h) {
		goto f
	}
	if u(h) < 1044381696 {
		g = c
		goto b
	}
	F = Fn11988(m, c, d(0), 0)
	a = m.M
	g = F
b:
	m.G0 = e + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = g
	m.G0 = b + 32
	return
e:
	w = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10891920
	x = Fn8971(m, f+8)
	a = m.M
	y = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
f:
	if !(u(h) < 2146435072) {
		g = base.F64_sub(c, c)
		goto b
	}
	A = Fn11984(m, c, e)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	K = Fn11988(m, G, H, A&1)
	a = m.M
	g = K
	goto b
}
func Fn44024(m *base.Module, l0 int32) int64 {
	a := m.M
	var x, b, e, l, y, n, z, f, g, A, B, c, C, D, E, o i
	var q, r, F, G, H, K, L, N, h, O, s, t, w, d j
	_ = C
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if q != 0 {
		d = q
		goto a
	}
	r = 0
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if F != r {
		d = r
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if l != 0 {
		f = e
		g = l
		goto b
	}
	y = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	if n == 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(l0))+40))
	f = z
	g = n
b:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[38]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = H
	A = *I(p.Add(a, v(u(l0))+40))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	d = K
a:
	m.G0 = b + 16
	return d
c:
	B = m.G0
	c = B - 16
	m.G0 = c
	if b == 0 {
		goto d
	}
	C = Fn9092(m, 0, c)
	a = m.M
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = L
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = base.I32_div_s(D, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_extend_i32_s(E)
d:
	m.G0 = c + 16
	o = *I(p.Add(a, v(u(l0))+40))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = 1000000
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	s = N*h + O
	t = base.I64_div_u_s(s, h)
	w = base.I64_extend32_s(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = s - t*h
	d = w
	goto a
}
func Fn44034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, t, U, w, V, W, X, Y, x, y, g, z, A, n, c i
	var o, e, C, D, E, F, h, j, G, H, Z, J, K, q, d, r i
	var f, L, N, O, P, k, l, Q, R, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, s i
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	t = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = t + -18
	if 22 < u(w) {
		goto f
	}
	if i(1)<<(uint(w)%32)&4194307 != 0 {
		s = 1
		goto b
	}
f:
	if t != 2 {
		goto g
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	if l1 == 0 {
		goto h
	}
	if X != 0 {
		goto e
	}
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 92, 4)))
	z = 781865
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if A != 0 {
		goto i
	}
	G = z
	H = 0
j:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if H-Z == 0 {
		goto e
	}
	J = 886418
	K = i(*B(p.Add(a, u(g))))
	if K != 0 {
		goto k
	}
	Q = J
	R = 0
l:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R-aa != 0 {
		goto m
	}
e:
	ab = 254
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 204, 1))) = b(ab)
	return 1
b:
	return s
a:
	return 0
g:
	s = 0
	goto b
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		s = 0
		goto b
	}
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 60, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return ah ^ 1
i:
	n = g + 1
	c = z
	o = 8
	e = A
n:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if e&255 != C {
		h = c
		j = e
		goto c
	}
	if C == 0 {
		h = c
		j = e
		goto c
	}
	if o == 0 {
		h = c
		j = e
		goto c
	}
	D = 1
	E = c + D
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if F != 0 {
		n = n + D
		c = E
		o = o + -1
		e = F
		goto n
	}
	h = E
	j = 0
c:
	G = h
	H = j & 255
	goto j
k:
	q = g + 1
	d = J
	r = 10
	f = K
o:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if f&255 != L {
		k = d
		l = f
		goto d
	}
	if L == 0 {
		k = d
		l = f
		goto d
	}
	if r == 0 {
		k = d
		l = f
		goto d
	}
	N = 1
	O = d + N
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if P != 0 {
		q = q + N
		d = O
		r = r + -1
		f = P
		goto o
	}
	k = O
	l = 0
d:
	Q = k
	R = l & 255
	goto l
}
func Fn44134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, g, q, j, k, d, r, s, f, t, w, x, y, l i
	var z, A, C, D, h, E, F, G, H, J, K, e i
	n = m.G0
	c = n - 16
	m.G0 = c
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	g = *I(p.Add(a, v(u(l0))+232))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = q
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, u(c))) = k
	d = l0 + 240
	r = Fn44033(m, d, l1, j+k+13)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = 1
		goto b
	}
	f = 1
	t = Fn44031(m, d, l1, c+15, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = f
		goto b
	}
	x = Fn44031(m, d, l1, c+8, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = f
		goto b
	}
	l = 4
	z = Fn44031(m, d, l1, c+l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = f
		goto b
	}
	C = Fn44031(m, d, l1, c, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		e = f
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+232))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	F = *I(p.Add(a, v(u(h))+4))
	G = Fn44031(m, d, l1, h+12, E+F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = f
		goto b
	}
	J = Fn44032(m, d, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
b:
	m.G0 = c + 16
	return e
a:
	return 0
}
func Fn44335(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r, s, t i
	_, _, _ = n, q, s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11006644
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 367, 1))))
	if -1 < c {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+356))
	e = *I(p.Add(a, v(u(l0))+364))
	Fn9018(m, d, e&2147483647)
	a = m.M
b:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+208)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+208+f)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+220)) = 9686584
	h = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+216)) = h
	j = i(*S(p.Add(a, v(u(l0))+263)))
	if -1 < j {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+252))
	l = *I(p.Add(a, v(u(l0))+260))
	Fn9018(m, k, l&2147483647)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+220)) = 9686480
	n = Fn8423(m, l0+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn8075(m, l0+272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn44336(m, l0+8)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return l0
	}
a:
	return 0
}
func Fn45289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, d, l, t, n, f, c, g, w, L, x, N, y, z, k, h i
	var A, e, O, C, P, o, D, E, Q, R, F, S, T, q, r, U i
	var G, H i
	var V, s, W, X j
	K = m.G0
	d = K - 16
	m.G0 = d
	l = l1 + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t != 0 {
		goto c
	}
	k = l
	h = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = k
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A != 0 {
		G = A
		H = 0
		goto d
	}
	e = Fn9012(m, 44)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	s = 0
	*J(p.Add(a, u(l3))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = V
	C = l3 + 8
	P = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	o = 0
	*I(p.Add(a, u(C))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = P
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 8)))
	*J(p.Add(a, v(u(l3))+12)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8))) = W
	D = l3 + 20
	X = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*I(p.Add(a, u(D))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 8))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l1
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(E)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*J(p.Add(a, u(e))) = s
	*I(p.Add(a, v(u(e))+8)) = Q
	*I(p.Add(a, u(h))) = e
	R = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if F == o {
		goto f
	}
	*I(p.Add(a, u(l1))) = F
f:
	S = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, S, e)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = T + 1
	q = 0
	*I(p.Add(a, u(d))) = q
	r = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = q
	if r == q {
		goto g
	}
	U = i(*B(p.Add(a, v(u(d))+8)))
	if U != 1 {
		goto h
	}
	Fn45297(m, r+16)
	a = m.M
h:
	Fn9018(m, r, 44)
	a = m.M
g:
	G = e
	H = E
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(H)
	*I(p.Add(a, u(l0))) = G
	m.G0 = d + 16
	return
c:
	f = l
	g = t
	n = f
	c = g
b:
	w = c + 16
	L = Fn45296(m, l2, w)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if x != 0 {
		f = c
		g = x
		n = f
		c = g
		goto b
	}
	k = c
	h = c
	goto a
j:
	k = c
	h = y
	goto a
i:
	N = Fn45296(m, w, l2)
	a = m.M
	if -1 < base.I32_extend8_s(N) {
		k = c
		h = n
		goto a
	}
	y = c + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if z != 0 {
		f = y
		g = z
		n = f
		c = g
		goto b
	}
	goto j
e:
	return
}
func Fn45915(m *base.Module, l0 int32, l1 int32) {
	var n u
	a := m.M
	var o, b, d, q, r, s, t, e, w, x, y, f, z, A, B, C i
	var D, E, F, G, J, K i
	var c, g, k, l, L j
	_, _, _, _ = q, z, E, J
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	*I(p.Add(a, v(u(b))+4)) = 11014632
	d = l0 + 128
	*I(p.Add(a, v(u(b))+8)) = d
	q = Fn45171(m, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	if v(c) < 2 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = l1 * 56
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+e)), 36, 4)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8))), v(c))
	x = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+e)), 52, 4)))
	g = c + 1
	k = 2
	if v(k) < v(g) {
		goto d
	}
	l = k
e:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), v(l))
	f = l0 + 32
	z = Fn45916(m, f, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = Fn45914(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 2))) = h(G)
	*I(p.Add(a, v(u(b))+4)) = 11014632
	J = Fn45176(m, b+4)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
d:
	l = g
	goto e
b:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11014632
	E = Fn45176(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn46420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	_, _, _, _ = g, n, s, w
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn9478(m, l1)
	a = m.M
	g = Fn9639(m, b+8, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	q = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, r)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	s = Fn8423(m, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn8075(m, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = Fn23160(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46592(m *base.Module, l0 int32) {
	a := m.M
	var l, d, b, q, r, s, t, n, f, o, g, h, w, j, x, c i
	var y, z, A, e, B, C i
	_ = B
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18385364, 4)))
	if l == 18385368 {
	} else {
		d = l
		for {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if b == 0 {
			} else {
				q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
				if -1 < q {
				} else {
					r = *I(p.Add(a, v(u(b))+12))
					Fn9058(m, r)
					a = m.M
				}
				s = i(*S(p.Add(a, v(u(b))+11)))
				if -1 < s {
				} else {
					t = *I(p.Add(a, u(b)))
					Fn9058(m, t)
					a = m.M
				}
				Fn9018(m, b, 32)
				a = m.M
			}
			n = *I(p.Add(a, v(u(d))+4))
			if n == 0 {
				g = d
				for {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
					w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					if g != w {
						g = h
						continue
					}
					break
					break
				}
				j = h
			} else {
				f = n
				for {
					o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if o != 0 {
						f = o
						continue
					}
					break
					break
				}
				j = f
			}
			if j != 18385368 {
				d = j
				continue
			}
			break
			break
		}
	}
	x = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18385368, 4)))
	if c == x {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46593(m, y)
		a = m.M
		z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46593(m, z)
		a = m.M
		Fn46613(m, c+16)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	A = 0
	e = *I(p.Add(a, k[39]))
	if e == A {
	} else {
		B = 0
		*I(p.Add(a, k[40])) = e
		C = *I(p.Add(a, k[41]))
		Fn9018(m, e, C-e)
		a = m.M
	}
	return
}
func Fn46644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, e, n, o, q, c, r, s, t, g, h, d, E, F, G, w i
	var x, H, y, K, L, k, l, f, N, O, P, z, A i
	var C j
	D = m.G0
	e = D - 16
	m.G0 = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto d
	}
	o = l1 + 4
	g = o
	h = o
a:
	d = Fn9012(m, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = G
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = w
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l1
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(x)
	*J(p.Add(a, u(d))) = C
	*I(p.Add(a, v(u(d))+8)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == w {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, d)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	k = 0
	*I(p.Add(a, v(u(e))+4)) = k
	l = e + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = k
	if f == k {
		goto g
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))))
	if N != 1 {
		goto b
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 31, 1))))
	if -1 < O {
		goto b
	}
	P = *I(p.Add(a, v(u(f))+20))
	Fn9058(m, P)
	a = m.M
b:
	Fn9018(m, f, 32)
	a = m.M
g:
	z = d
	A = x
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = e + 16
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = n
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if r <= q {
		goto i
	}
	s = *I(p.Add(a, u(c)))
	if s != 0 {
		c = s
		goto c
	}
	g = c
	h = c
	goto a
j:
	g = c
	h = c + 4
	goto a
i:
	if !(r < q) {
		z = c
		A = 0
		goto h
	}
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		c = t
		goto c
	}
	goto j
e:
	return
}
func Fn46808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11024720
	*I(p.Add(a, v(u(b))+20)) = 19223
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46810(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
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
d:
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
}
func Fn46817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11025300
	*I(p.Add(a, v(u(b))+20)) = 19226
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46819(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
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
d:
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
}
func Fn46823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, k, l, d, n, o, q, r, e, s, t, w, f i
	var x i
	var y j
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = 11025688
	*I(p.Add(a, v(u(b))+20)) = 19228
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn46825(m, l0, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = x
e:
	m.G0 = b + 32
	return c
b:
	k = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if d == 0 {
		goto f
	}
	n = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
g:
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
d:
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
}
func Fn47076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, s, t, d, l, w, e, b, f, x, y, n, o, g, q, h i
	var j, z, r, c, A, B, C, D, E, F, G, H, J i
	_ = D
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if k != 0 {
		d = k
		goto c
	}
	Fn46440(m, l1, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l1)))
	d = t
c:
	l = l0 + 12
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = d
	b = w
	f = 0
d:
	if e != 0 {
		n = e
		goto e
	}
	Fn46440(m, l1, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l1)))
	n = y
e:
	if b == n+4 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if o == 0 {
		goto g
	}
	g = o
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q != 0 {
		g = q
		goto h
	}
	r = g
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn46849(m, l1, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l1 == l {
		goto j
	}
	Fn46849(m, l, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47504(m, F, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		J = *I(p.Add(a, u(l1)))
		e = J
		b = r
		f = f + 1
		goto d
	}
a:
	return 0
f:
	return f
g:
	h = b
k:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != z {
		h = j
		goto k
	}
	r = j
	goto i
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	D = Fn46855(m, C, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47485(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47490(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47490(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47659(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47664(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47664(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47686(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47691(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47691(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47710(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47715(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47715(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, aD, aE, Y, Z, aa, k, aF, e, ab, ac, K, c, ad, l i
	var n, o, q, aG, L, ae, aH, af, ag, N, r, O, ah, ai, s, aj i
	var t, ak, aI, f, al, am, an, w, ao, x, ap, aJ, g, aq, ar, as i
	var aK, at, au, av, y, aL, h, aw, ax, P, d, ay, z, A, B, C i
	var aM, Q, az, aN, aA, aB, R, D, S, aO, aP, aQ, aR, T, aS, aT i
	var E, U, aU, F, V, aV, G, W, aW, H, X, aX, aY j
	_, _, _, _, _, _, _, _ = aD, aF, aI, aJ, aK, aL, aQ, aS
	aC = m.G0
	b = aC - 48
	m.G0 = b
	aD = Fn47740(m, b+4, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if Y != 0 {
		goto l
	}
	O = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	ah = 0
	if O != 0 {
		T = ah
		goto b
	}
	ai = l0 + 32
	s = l0 + 52
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	if aj == 0 {
		goto e
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = aj
	ak = s
n:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	aI = base.B2i32(v(V) < v(F))
	if v(V) < v(F) {
		goto o
	}
	f = t
p:
	if v(V) < v(F) {
		goto q
	}
	al = 0
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t+al)), 0, 4)))
	if am != 0 {
		t = am
		ak = f
		goto n
	}
	if f == s {
		goto e
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(aV) <= v(F) {
		an = f
		goto s
	}
e:
	an = s
s:
	if base.B2i32(an != s) == 0 {
		goto f
	}
t:
	w = l0 + 52
	ao = *I(p.Add(a, v(u(ai))+20))
	if ao == 0 {
		goto g
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = ao
	ap = w
u:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	aJ = base.B2i32(v(W) < v(G))
	if v(W) < v(G) {
		goto v
	}
	g = x
w:
	if v(W) < v(G) {
		goto x
	}
	aq = 0
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+aq)), 0, 4)))
	if ar != 0 {
		x = ar
		ap = g
		goto u
	}
	if g == w {
		goto g
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(aW) <= v(G) {
		as = g
		goto z
	}
g:
	as = w
z:
	if base.B2i32(as != w) == 0 {
		goto A
	}
	aK = Fn9520(m, l0+156, l0+128, 0)
	a = m.M
	goto t
a:
	return 0
b:
	aS = Fn47745(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.G0 = b + 48
	return T
B:
	T = 1
	goto b
C:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn47745(m, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
l:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	Z = l0 + 36
	aa = Z
	k = Y
D:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	aF = base.B2i32(v(U) < v(E))
	if v(U) < v(E) {
		goto E
	}
	e = k
F:
	if v(U) < v(E) {
		goto G
	}
	ab = 0
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k+ab)), 0, 4)))
	if ac != 0 {
		aa = e
		k = ac
		goto D
	}
	K = 0
	if e == Z {
		r = K
		goto c
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(E) < v(aU) {
		r = K
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if c == 0 {
		r = K
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ad != 0 {
		N = ad
		goto h
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if l == n {
		goto i
	}
	o = 0
I:
	q = l + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aG != c {
		goto J
	}
	L = n - l - o + -4
	ae = q + 4
	if ae != n {
		goto K
	}
	af = 0
L:
	*I(p.Add(a, v(u(l0))+212)) = q + L
	N = af
h:
	*I(p.Add(a, v(u(c))+4)) = N + 1
	r = c
c:
	O = r
	goto m
E:
	e = aa
	goto F
G:
	ab = 4
	goto H
i:
	N = 0
	goto h
J:
	ag = o + 4
	if l+ag != n {
		o = ag
		goto I
	}
	goto i
K:
	if L == 0 {
		goto M
	}
	base.MemoryCopy(m, q, ae, L)
M:
	aH = *I(p.Add(a, v(u(c))+4))
	af = aH
	goto L
o:
	f = ak
	goto p
q:
	al = 4
	goto r
f:
	Fn47510(m, b+40, l0+48, l1, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	goto B
A:
	at = *I(p.Add(a, v(u(l0))+36))
	if at != 0 {
		goto N
	}
	S = 0
O:
	*I(p.Add(a, u(l2))) = S
	if S != 0 {
		T = ah
		goto b
	}
	goto f
v:
	g = ap
	goto w
x:
	aq = 4
	goto y
N:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	au = l0 + 36
	av = au
	y = at
P:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 8)))
	aL = base.B2i32(v(X) < v(H))
	if v(X) < v(H) {
		goto Q
	}
	h = y
R:
	if v(X) < v(H) {
		goto S
	}
	aw = 0
T:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y+aw)), 0, 4)))
	if ax != 0 {
		av = h
		y = ax
		goto P
	}
	P = 0
	if h == au {
		D = P
		goto d
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if v(H) < v(aX) {
		D = P
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if d == 0 {
		D = P
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		R = ay
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if z == A {
		goto k
	}
	B = 0
U:
	C = z + B
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aM != d {
		goto V
	}
	Q = A - z - B + -4
	az = C + 4
	if az != A {
		goto W
	}
	aA = 0
X:
	*I(p.Add(a, v(u(l0))+212)) = C + Q
	R = aA
j:
	*I(p.Add(a, v(u(d))+4)) = R + 1
	D = d
d:
	S = D
	goto O
Q:
	h = av
	goto R
S:
	aw = 4
	goto T
k:
	R = 0
	goto j
V:
	aB = B + 4
	if z+aB != A {
		B = aB
		goto U
	}
	goto k
W:
	if Q == 0 {
		goto Y
	}
	base.MemoryCopy(m, C, az, Q)
Y:
	aN = *I(p.Add(a, v(u(d))+4))
	aA = aN
	goto X
}
func Fn47836(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s, t, u i
	var v, w, x, y, z, A, B, C, D, E, F, G, H, J, K, L i
	var N, O i
	_, _, _, _, _, _, _, _, _ = e, h, o, s, w, A, D, G, L
	b = Fn47833(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn47565(m, 18386464, 256)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn47833(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn47538(m, 18386224, 64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn47833(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	Fn47503(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn47833(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47616(m, 18386944, 256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn47833(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *I(p.Add(a, k[42]))
	Fn47643(m, 18387424, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn47833(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, k[43]))
	Fn47673(m, 18387664, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn47833(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn47589(m, 18386704, 32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn47833(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn47700(m, 18387904, 256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn47833(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, k[44]))
	Fn47726(m, 18388144, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn47833(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn47754(m, 18387184, 32)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return
	}
a:
	return
}
func Fn47933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, f, e, o, q, r, s, t, w, g, x, d, y, h, z i
	var j, A, C, D, E, k, c, F, l, G, H i
	_, _ = y, D
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = n + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = f
	*I(p.Add(a, v(u(b))+340)) = f
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if o&1 == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 152, 4)))
	m.T0[r].(func(*base.Module, i))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(b))+48))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t+w<<2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	h = l0 + 8
d:
	z = *I(p.Add(a, v(u(l0))+12))
	if d < 0 {
		goto e
	}
	j = d
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, g, h, j, 15060140)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+160))
	c = Fn9013(m, 3084, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3080, 4))) = -1
	*I(p.Add(a, v(u(c))+3072)) = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	*I(p.Add(a, v(u(c))+3076)) = l
	G = *I(p.Add(a, v(u(b))+56))
	Fn16211(m, c, G, k+112, l)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return c
	}
a:
	return 0
c:
	h = x
	goto d
e:
	j = z
	goto f
}
func Fn47992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, c, d, n, o, e, q, r, f, s, t, w, x, y, z i
	var A, C, g, D, E, h, F i
	var G j
	_, _ = s, y
	k = 0
	l = m.G0
	c = l - 800
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	d = 766
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o+l2<<2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	*I(p.Add(a, v(u(c))+12)) = c + 32
	f = c + 12
	s = m.T0[r].(func(*base.Module, i, i, i) i)(m, e, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(c))+12))
	x = *I(p.Add(a, v(u(c))+16))
	y = Fn18321(m, l0, w, x)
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
	m.G0 = c + 800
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
func Fn50514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, c, w, x, y, z i
	var A, B, d, C, D, E, F, G, e, H, K, L, N, O, P, Q i
	var R, S, f, T j
	g = m.G0
	b = Fn46439(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, b, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-148)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	R = m.T0[s].(func(*base.Module, i) j)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = b + q
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	m.T0[x].(func(*base.Module, i, j))(m, c, R)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	f = Fn46674(m, S)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+-148)), 0, 4)))
	d = b + B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 4)))
	m.T0[D].(func(*base.Module, i, j))(m, d, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-148)), 0, 4)))
	e = b + G
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 88, 4)))
	m.T0[K].(func(*base.Module, i, j))(m, e, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return b
	}
a:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	m.T0[P].(func(*base.Module, i))(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
b:
	return 0
	goto b
}
func Fn51245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, ac, ad, l, ae, n, o, c, g, af, ag, ah, ai, q, r, e i
	var h, aj, ak, al, am, s, t, w, an, x, y, ao, z, f, k, ap i
	var aq, ar, as, A, C, at, E, F, G, au, H, av, aw, ax, K, ay i
	var L, N, O, P, Q, R, T, U, V, W, X, Y, Z, aa i
	var az, aA, aB, aC, aD, aE j
	var aF, aG d
	_, _, _ = au, aw, ax
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < ab {
	} else {
		ac = *I(p.Add(a, u(l0)))
		ad = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, ac, ad&2147483647)
		a = m.M
	}
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = az
	l = 8
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = ae
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(n)
	*B(p.Add(a, u(l1))) = b(n)
	o = 16
	c = l0 + o
	g = l1 + o
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < af {
	} else {
		ag = *I(p.Add(a, u(c)))
		ah = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, ag, ah&2147483647)
		a = m.M
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(c))) = aA
	L = 24
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+L)), 0, 4))) = ai
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))) = b(q)
	*B(p.Add(a, u(g))) = b(q)
	r = 32
	e = l0 + r
	h = l1 + r
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aj {
	} else {
		ak = *I(p.Add(a, u(e)))
		al = *I(p.Add(a, v(u(e))+8))
		Fn9018(m, ak, al&2147483647)
		a = m.M
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(e))) = aB
	P = 40
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 4))) = am
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))) = b(s)
	*B(p.Add(a, u(h))) = b(s)
	t = 56
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = aD
	w = 64
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 1))) = b(an)
	N = 68
	Fn29413(m, l0+N, l1+N)
	a = m.M
	O = 80
	Fn29413(m, l0+O, l1+O)
	a = m.M
	x = 96
	base.MemoryCopy(m, l0+x, l1+x, i(64))
	y = 160
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 1))) = b(ao)
	Q = 164
	R = 176
	Fn29413(m, l0+Q, l1+Q)
	a = m.M
	Fn29413(m, l0+R, l1+R)
	a = m.M
	z = 192
	f = l0 + z
	k = l1 + z
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ap {
	} else {
		aq = *I(p.Add(a, u(f)))
		ar = *I(p.Add(a, v(u(f))+8))
		Fn9018(m, aq, ar&2147483647)
		a = m.M
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(f))) = aE
	V = 200
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1+V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+V)), 0, 4))) = as
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))) = b(A)
	*B(p.Add(a, u(k))) = b(A)
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = aF
	C = 216
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+C)), 0, 1))) = b(at)
	T = 220
	Fn29413(m, l0+T, l1+T)
	a = m.M
	U = 232
	Fn29413(m, l0+U, l1+U)
	a = m.M
	E = 248
	F = l0 + E
	G = l1 + E
	Fn29413(m, F, G)
	a = m.M
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8))) = aG
	W = 272
	au = Fn51220(m, l0+W, l1+W)
	a = m.M
	H = 304
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 1))) = b(av)
	X = 308
	Y = 324
	aw = Fn51252(m, l0+X, l1+X)
	a = m.M
	ax = Fn51252(m, l0+Y, l1+Y)
	a = m.M
	K = 340
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+K)), 0, 1))) = b(ay)
	Z = 344
	aa = 356
	Fn29413(m, l0+Z, l1+Z)
	a = m.M
	Fn29413(m, l0+aa, l1+aa)
	a = m.M
	return l0
}
func Fn51542(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, y, b, z, d, A, e, C, k, f, g, l, n, o, q, r i
	var s, D, E, F, G, t, w, H, J, K, h, L, N, O, x, P i
	var j i
	_ = A
	c = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 123, 1))))
	A = base.B2i32(d < c)
	if d < c {
		goto d
	}
	e = d
e:
	if e != 10 {
		goto f
	}
	C = *I(p.Add(a, v(u(l0))+112))
	if d < c {
		goto g
	}
	k = l0 + 112
h:
	f = k
	g = 225865
	l = 10
i:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n != o {
		goto j
	}
	q = 1
	r = l + -1
	if r != 0 {
		f = f + q
		g = g + q
		l = r
		goto i
	}
	s = 0
k:
	if s == 0 {
		j = c
		goto b
	}
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if D != E {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if F != G {
		goto c
	}
	t = 1302610
l:
	w = Fn48563(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	h = m.T0[K].(func(*base.Module, i) i)(m, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	if O < 0 {
		goto m
	}
	x = h
n:
	*I(p.Add(a, u(b))) = x
	Fn52178(m, 3506, 0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 1
b:
	m.G0 = b + 16
	return j
d:
	e = z
	goto e
g:
	k = C
	goto h
j:
	s = n - o
	goto k
c:
	if e != 0 {
		j = 0
		goto b
	}
	t = 1133558
	goto l
a:
	return 0
m:
	x = N
	goto n
}
func Fn52212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, j, k, d, e, l, y, n, z, o, A, q i
	var r, s, t, w, x i
	b = l1 & -4
	if b == 0 {
		d = l2
		goto c
	}
	f = l2
	g = b
	c = l0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = base.I32_rotl((i(u(h*-862048943)>>17)|h*380141568)*461845907^f, i(13))*5 + -430675100
	k = g + -4
	if k != 0 {
		f = j
		g = k
		c = c + 4
		goto d
	}
	d = j
c:
	e = l0 + b
	l = 0
	switch l1 & 3 {
	default:
		r = d
	case 1:
		o = l
		goto a
	case 2:
		n = l
		goto b
	case 3:
		goto e
	}
f:
	s = r ^ l1
	t = 16
	w = (i(u(s)>>(uint(t)%32)) ^ s) * -2048144789
	x = (i(u(w)>>13) ^ w) * -1028477387
	return i(u(x)>>(uint(t)%32)) ^ x
a:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = o ^ A
	r = (i(u(q*-862048943)>>17)|q*380141568)*461845907 ^ d
	goto f
b:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	o = z<<8 | n
	goto a
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	n = y << 16
	goto b
}
func Fn52214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, n, x, f, y, z, A, g, d, C, o, D, h, j, l i
	var q, r, E, F, G, H, e, s, J, t, K, L, N i
	_ = F
	w = m.G0
	c = w - 160
	m.G0 = c
	n = m.G4
e:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14844648, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = x
	f = Fn9209(m, l0, l1, c+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != -1 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if z == 27 {
		goto e
	}
g:
	A = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+496)), 0, 4))) = g
	if l2&24 == 0 {
		goto b
	}
	d = c + 32
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(C)
	o = g + -120
	if 89 < u(o) {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 11141184, 4)))
	h = d
	j = D
	l = 127
i:
	if l == 0 {
		goto j
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		h = h + r
		j = j + r
		l = l + -1
		goto i
	}
c:
	G = i(*B(p.Add(a, u(d))))
	if G == 0 {
		goto k
	}
	H = Fn9471(m, d, 276951)
	a = m.M
	if H != 0 {
		goto d
	}
k:
	e = 0
l:
	s = d + e
	if 127 == e {
		goto m
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[45]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(J)
	t = e + 1
	if t != 14 {
		e = t
		goto l
	}
d:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 29, 0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	return f
n:
	Fn52184(m, f, l0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
f:
	if -1 < f {
		goto n
	}
	goto g
a:
	return 0
h:
	F = Fn9475(m, g, d, 128)
	a = m.M
	goto c
j:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(E)
	goto c
m:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(K)
	goto d
}
func Fn52340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, H, e, q, r, d, f, o, g, s, K, t, L, w, x, n i
	var h, y, c, N, z, A, l, O, P, Q, R, T, U, V, W, X i
	var Y, C, Z, aa, D, ab, ac, ad, E, F i
	var ae, af j
	_ = ab
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18401016, 4)))
	if q != 0 {
		goto e
	}
	r = 18401016
	n = r
	h = r
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if y != 0 {
		E = y
		F = G
		goto f
	}
	c = Fn9012(m, 32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 18401012
	z = c + 16
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(A)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if O < A {
		goto g
	}
	ae = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ae
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = P
h:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = C
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(h))) = c
	*I(p.Add(a, v(u(c))+8)) = Z
	aa = *I(p.Add(a, k[46]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if D == C {
		goto i
	}
	*I(p.Add(a, k[46])) = D
i:
	ab = 0
	ac = *I(p.Add(a, k[47]))
	Fn13373(m, ac, c)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18401020, 4)))
	*I(p.Add(a, k[48])) = ad + 1
	E = c
	F = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(F)
	*I(p.Add(a, u(l0))) = E
	m.G0 = e + 16
	return
e:
	f = q
	g = 18401016
	d = f
	o = g
c:
	s = d + 16
	K = Fn15126(m, l1, s)
	a = m.M
	if -1 < base.I32_extend8_s(K) {
		goto j
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t != 0 {
		f = t
		g = d
		d = f
		o = g
		goto c
	}
	n = d
	h = d
	goto a
k:
	n = d
	h = w
	goto a
j:
	L = Fn15126(m, s, l1)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		n = d
		h = o
		goto a
	}
	w = d + 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if x != 0 {
		f = x
		g = w
		d = f
		o = g
		goto c
	}
	goto k
b:
	return
g:
	Q = *I(p.Add(a, u(l)))
	R = *I(p.Add(a, v(u(l))+4))
	Fn7948(m, z, Q, R)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto h
	}
	U = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 4, 1))))
	if V != 1 {
		goto d
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < W {
		goto d
	}
	X = *I(p.Add(a, v(u(c))+16))
	Y = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, X, Y&2147483647)
	a = m.M
d:
	Fn9018(m, c, 32)
	a = m.M
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
}
func Fn52357(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, c, t, w, d, f, n, g, x, L, y, N, z, A, l, h i
	var C, e, O, D, E, P, Q, R, T, U, V, F, o, W, X, Y i
	var Z, aa, G, ab, ac, ad, q, r, ae, H i
	var af, ag, s j
	_ = ab
	K = m.G0
	c = K - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18401004, 4)))
	if t != 0 {
		goto d
	}
	w = 18401004
	l = w
	h = w
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = l
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C != 0 {
		H = C
		goto e
	}
	e = Fn9012(m, 44)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 18401000
	*I(p.Add(a, u(c))) = e
	D = e + 16
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(E)
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if P < E {
		goto f
	}
	af = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = af
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = Q
g:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 8))) = s
	X = 1
	*B(p.Add(a, v(u(c))+8)) = b(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*J(p.Add(a, u(e))) = s
	*I(p.Add(a, u(h))) = e
	*I(p.Add(a, v(u(e))+8)) = Y
	Z = 0
	aa = *I(p.Add(a, k[49]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if G == Z {
		goto h
	}
	*I(p.Add(a, k[49])) = G
h:
	ab = 0
	ac = *I(p.Add(a, k[50]))
	Fn13373(m, ac, e)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18401008, 4)))
	*I(p.Add(a, k[51])) = ad + 1
	q = 0
	*I(p.Add(a, u(c))) = q
	r = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = q
	if r == q {
		goto i
	}
	ae = i(*B(p.Add(a, v(u(c))+8)))
	if ae != 1 {
		goto j
	}
	Fn52361(m, r+16)
	a = m.M
j:
	Fn9018(m, r, 44)
	a = m.M
i:
	H = e
e:
	m.G0 = c + 16
	return H + 28
d:
	f = t
	g = 18401004
	d = f
	n = g
c:
	x = d + 16
	L = Fn15126(m, l0, x)
	a = m.M
	if -1 < base.I32_extend8_s(L) {
		goto k
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y != 0 {
		f = y
		g = d
		d = f
		n = g
		goto c
	}
	l = d
	h = d
	goto a
l:
	l = d
	h = z
	goto a
k:
	N = Fn15126(m, x, l0)
	a = m.M
	if -1 < base.I32_extend8_s(N) {
		l = d
		h = n
		goto a
	}
	z = d + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A != 0 {
		f = A
		g = z
		d = f
		n = g
		goto c
	}
	goto l
b:
	return 0
f:
	R = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+4))
	Fn7948(m, D, R, T)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto g
	}
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = F
	if o == F {
		goto m
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if W != 1 {
		goto n
	}
	Fn52361(m, o+16)
	a = m.M
n:
	Fn9018(m, o, 44)
	a = m.M
m:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
}
func Fn52433(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, x, y, b, n, o, q, d, e, r, s, f, z i
	var t, w, g, h, A i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	j = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	k = (j - c) >> 2
	if u(k) < 3 {
		d = j
		e = c
		r = k
		goto c
	}
	l = c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9018(m, x, 4096)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	n = *I(p.Add(a, v(u(l0))+8))
	o = 2
	q = (n - b) >> (uint(o) % 32)
	if u(o) < u(q) {
		l = b
		goto d
	}
	d = n
	e = b
	r = q
c:
	switch r + -1 {
	case 0:
		s = 256
		goto a
	case 1:
		goto e
	default:
	}
f:
	if e == d {
		goto b
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, z, 4096)
	a = m.M
	t = f + 4
	if t != d {
		f = t
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if w == g {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (w-g+3)&-4
b:
	h = *I(p.Add(a, u(l0)))
	if h == 0 {
		goto h
	}
	A = *I(p.Add(a, v(u(l0))+12))
	Fn9018(m, h, A-h)
	a = m.M
h:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = s
	goto f
e:
	s = 512
	goto a
}
func Fn52594(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q, r, s, t i
	_, _, _ = n, q, s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11145352
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 367, 1))))
	if -1 < c {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+356))
	e = *I(p.Add(a, v(u(l0))+364))
	Fn9018(m, d, e&2147483647)
	a = m.M
b:
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+208)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+208+f)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+220)) = 9686584
	h = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+216)) = h
	j = i(*S(p.Add(a, v(u(l0))+263)))
	if -1 < j {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+252))
	l = *I(p.Add(a, v(u(l0))+260))
	Fn9018(m, k, l&2147483647)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+220)) = 9686480
	n = Fn8423(m, l0+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn8075(m, l0+272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn52595(m, l0+8)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return l0
	}
a:
	return 0
}
func Fn52620(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f, g, h, k, d, l, n, o, q, r, s, t, w i
	var x, y, z i
	var A j
	_ = y
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if l2 == 0 {
		goto c
	}
	if c != l2 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	m.T0[f].(func(*base.Module, i))(m, l3+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 1))))
	if h != 0 {
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+180)))
	if k&1 != 0 {
		goto a
	}
	d = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = b + d
	l = Fn52597(m, l0+d, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+196)) = c
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	if l1 != A {
		goto d
	}
	o = i(*B(p.Add(a, v(u(l0))+372)))
	if o != 0 {
		goto d
	}
	q = i(*B(p.Add(a, v(u(l0))+180)))
	if q&1 == 0 {
		goto e
	}
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	m.T0[r].(func(*base.Module, i))(m, l3+24)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	return
e:
	*I(p.Add(a, v(u(b))+4)) = b + 8
	t = Fn52597(m, l, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = x
	y = Fn52597(m, t, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn52749(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, h, j, k, e, l, n, o, q, f, r, s, t, w i
	var g, x, y, z i
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11148228
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if d == 0 {
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if h&1 == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+80))
	m.T0[j].(func(*base.Module, i, i))(m, l0+72, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	e = 0
	if base.B2i32(c != e)&base.B2i32(c != d) == e {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+80))
	m.T0[l].(func(*base.Module, i, i))(m, l0+72, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
d:
	q = *I(p.Add(a, v(u(l0))+84))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if f == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+72))
	m.T0[f].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
e:
	w = *I(p.Add(a, v(u(l0))+68))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if g == 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+56))
	m.T0[g].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
g:
	return l0
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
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
f:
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
h:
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
func Fn52838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53196(m, b+4, l2, 9359917)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn52840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53250(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn52846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53251(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn52895(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, j, l, n, o, q, f, r, s, c, t, w, x, y, z i
	var A, C, D, g, E, F, G, d, H, h, J i
	_ = A
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 49, 1))))
	if j&128 != 0 {
		d = b
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 282, 1))))
	if l != 0 {
		d = b
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18403164, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto f
	case 2:
		d = b
		goto a
	default:
	}
	Fn58989(m, 0, 518332, 8985)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return h
e:
	h = 10
	goto d
a:
	Fn53896(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto e
b:
	D = *I(p.Add(a, v(u(l0))+504))
	g = Fn58091(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if g != 10 {
		h = g
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+504))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	d = G
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if f == 40 {
		goto g
	}
	if f != 5 {
		goto b
	}
g:
	Fn53896(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4)))
	if s == 0 {
		goto e
	}
	c = *I(p.Add(a, v(u(b))+284))
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(t))
	w = base.AtomicLoad32_8u(m, c, i(28))
	if w != 1 {
		goto b
	}
	x = 0
	base.AtomicStore32_8(m, c, i(28), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 0
		C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
		*I(p.Add(a, k[52])) = C + 1
		goto b
	}
c:
	return 0
}
func Fn52938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53265(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53626(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53627(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53629(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53630(m, b+4, l2, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53621(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn53792(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn53738(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, h, d, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = w
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 3194
	*I(p.Add(a, v(u(b))+8)) = 513838
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	c = g + f*9120 + 32
	Fn52839(m, c, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = i(*B(p.Add(a, v(u(l0))+21)))
	if u(d+-1) < 2 {
		goto b
	}
	if d == 5 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Fn58989(m, 1434845, 513838, 3196)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn53655(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(o))
	q = base.AtomicLoad32_8u(m, c, i(28))
	if q != 1 {
		goto d
	}
	r = 0
	base.AtomicStore32_8(m, c, i(28), r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = x + 1
d:
	m.G0 = b + 16
	return
}
func Fn54508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, l, n, o, q, r, c i
	var s, t, w, x, y, z, A, B d
	e = m.G0
	b = e - 64
	m.G0 = b
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, u(b))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = w
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	*D(p.Add(a, v(u(b))+24)) = B
	switch l0 + -7 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
		c = 0
	}
a:
	m.G0 = b + 64
	return c
f:
	q = Fn35214(m, l5, b+32, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
	goto a
g:
	n = Fn35212(m, l5, b+32, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
	goto a
e:
	k = Fn35215(m, l5, b+32, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
	goto a
c:
	h = Fn35211(m, l5, b+32, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = h
	goto a
d:
	f = Fn35213(m, l5, b+32, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto a
	}
b:
	return 0
}
func Fn54590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn54633(m, b+4, l2, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn54595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn54628(m, b+4, l2, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn54876(m *base.Module, l0 int32) {
	a := m.M
	var l, b, f, g, d, c, n, o, q, r, s, t, e, w, x, y i
	var h, z, A, C, D, E, F, G, H, J, K, k i
	var L j
	_, _, _, _, _, _ = n, x, A, D, G, J
	l = m.G0
	b = l - 160
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		goto d
	}
	d = b + 8
	c = f
e:
	n = Fn54858(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	r = Fn57601(m, q, b+159)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 159, 1))))
	if t&1 == 0 {
		goto c
	}
	e = Fn52838(m, b+4, 3, 12255)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	x = Fn9639(m, d, 1500750, 41)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = Fn9478(m, h)
	a = m.M
	A = Fn9639(m, d, h, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = Fn9639(m, d, 1500790, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	J = Fn59015(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	k = c + 224
	if k != g {
		c = k
		goto e
	}
d:
	m.G0 = b + 160
	return
a:
	return
b:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn59015(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn55067(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, q, f, r, g, s, h, t, w, x, y, z i
	var A, B, c, C, d, e, D i
	var E, F, G j
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn55068(m, b+12, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	f = m.T0[q].(func(*base.Module, i, j, i) i)(m, l2, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 10 {
		d = f
		goto b
	}
	g = l0 + 88
	E = *J(p.Add(a, v(u(l0))+32))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	F = *J(p.Add(a, v(u(l0))+72))
	h = Fn55069(m, g, 0, E, s, 0, F)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 10 {
		d = h
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, v(u(l0))+120)) = w + 1
	x = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, v(u(l0))+64))
	z = Fn55070(m, g, 0, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	Fn9058(m, e-D)
	a = m.M
c:
	m.G0 = b + 16
	return d
a:
	B = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if c == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	Fn9058(m, c-C)
	a = m.M
d:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	return 0
}
func Fn55164(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, l, g, n, b, d, o, q, r, s, f, t, w i
	var x, y, z, e, A i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if j == k {
		goto d
	}
	Fn58989(m, 1464849, 503434, 393)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *I(p.Add(a, v(u(l0))+28))
	n = *I(p.Add(a, v(u(l0))+32))
	if g == n {
		goto c
	}
	b = g
	d = 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if u(i(u(o)>>10)&1023) <= u(d) {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+d*24)), 5, 1))))
	if r&1 != 0 {
		e = b
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+72))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s+d<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	if f == -1 {
		e = b
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+32))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+f*24)), 5, 1))))
	if x&1 == 0 {
		e = b
		goto a
	}
	Fn53938(m, l0+100, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+28))
	e = z
a:
	b = e
	d = d + 1
	goto f
c:
	m.G0 = c + 16
	return
e:
	return
}
func Fn55331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, w, l, n, d, o, q, r, e, s, x, f, y, z, c i
	var g, t, h, j, A i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(b) {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = w
	j = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = j
	return
d:
	Fn55346(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *I(p.Add(a, u(l0)))
	n = b - l
	d = n>>2 + 1
	if 1073741824 <= u(d) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(d) < u(q) {
		goto e
	}
	r = d
f:
	if u(o) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	s = Fn55345(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = s + n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = y
	z = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, u(l0)))
	g = z - c
	t = f - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, t, c, g)
i:
	*I(p.Add(a, v(u(l0))+8)) = s + e<<2
	h = f + 4
	*I(p.Add(a, v(u(l0))+4)) = h
	*I(p.Add(a, u(l0))) = t
	if c == 0 {
		j = h
		goto a
	}
	Fn9058(m, c)
	a = m.M
	j = h
	goto a
e:
	r = q
	goto f
g:
	e = r
	goto h
b:
	return
}
func Fn55398(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, l, n, o, q, r, s, t, w i
	var x j
	_ = t
	d = m.G0
	b = d - 16
	m.G0 = b
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if e != 1 {
		goto c
	}
	Fn58989(m, 498874, 509443, 86)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = w + 1
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 87
	*I(p.Add(a, v(u(b))+8)) = 509443
	x = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = x
	Fn52839(m, l0+36, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if c != 0 {
		goto g
	}
	Fn58989(m, 1083143, 509443, 88)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
g:
	*I(p.Add(a, v(u(l0))+72)) = c + -1
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(36), 4))), u(l))
	n = base.AtomicLoad32_8u(m, l0, i(64))
	if n != 1 {
		goto b
	}
	o = 0
	base.AtomicStore32_8(m, l0, i(64), o)
	q = *I(p.Add(a, v(u(l0))+40))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	return
}
func Fn55404(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, j, k, d, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, e, G, H, f, J, K, L, c, N i
	var O, P, Q i
	_ = P
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn55420(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		return 13
	}
	k = *I(p.Add(a, u(l0)))
	d = Fn55169(m, k, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 10 {
		c = d
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[o].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 4)))
	Fn56222(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8964, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	if B == 3 {
		e = 111
		goto d
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, b, l0+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
d:
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	f = m.T0[H].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f != 10 {
		c = f
		goto b
	}
	K = Fn55395(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		Fn9058(m, b)
		a = m.M
		return c
	}
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55920(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, r, s, h, t, j, k, w, x, c, l, y, d, n, z i
	var e, o, A, f, q, C i
	if l0 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn55921(m, l0+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if s != 1 {
		goto b
	}
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 4)))
	if h == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+280)) = h + -1
b:
	Fn58087(m, g, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, v(u(l0))+40)) = j
	k = *I(p.Add(a, v(u(l0))+36))
	if k == j {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	Fn15025(m, w+776, 2, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
d:
	c = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	d = l
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto f
	}
e:
	e = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	f = o
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn59057(m, e, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		f = q
		goto g
	}
c:
	return 10
a:
	return 0
}
func Fn56690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, o, q, r, g, s, t, w, k, d, x, y, e, l i
	var z i
	var A, C j
	_ = s
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, v(u(c))+16)) = o
	q = *I(p.Add(a, v(u(f))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	g = i(u(r)>>1) & 15
	if g != 0 {
		*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(g) % 32) & 130048
		s = 0
		t = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		k = (t | w<<16) & 131071
		if k != 0 {
			d = k | 131072
		} else {
			d = 147456
		}
		*H(p.Add(a, v(u(c))+12)) = h(d)
		x = i(u(d) >> 16)
		*B(p.Add(a, v(u(c))+14)) = b(x)
	} else {
		A = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, v(u(c))+8)) = A
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 157
	*I(p.Add(a, v(u(c))+24)) = 337895
	C = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = C
	e = 0
	l = Fn53750(m, c+16, c+8, 2, e, e, c, y, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = l
	m.G0 = c + 32
	return l
}
func Fn56692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, o, q, r, g, s, t, w, k, d, x, y, e, l i
	var z i
	var A, C j
	_ = s
	n = m.G0
	c = n - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, v(u(c))+16)) = o
	q = *I(p.Add(a, v(u(f))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	g = i(u(r)>>1) & 15
	if g != 0 {
		*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(g) % 32) & 130048
		s = 0
		t = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		k = (t | w<<16) & 131071
		if k != 0 {
			d = k | 131072
		} else {
			d = 147456
		}
		*H(p.Add(a, v(u(c))+12)) = h(d)
		x = i(u(d) >> 16)
		*B(p.Add(a, v(u(c))+14)) = b(x)
	} else {
		A = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, v(u(c))+8)) = A
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 1614
	*I(p.Add(a, v(u(c))+24)) = 339401
	C = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = C
	e = 0
	l = Fn53750(m, c+16, c+8, 2, e, e, c, y, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = l
	m.G0 = c + 32
	return l
}
func Fn57114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn57127(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn57158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, q, c, y, r, f, z, A, C, g, h, s, t, k, D i
	var E, l, n, e, w i
	var x, F j
	d = Fn9478(m, l1)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if o != 0 {
		g = o
		goto d
	}
	q = 0
	c = Fn59055(m, q, 513, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	r = c + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = x
	f = c + 24
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = z
	*I(p.Add(a, u(r))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	C = A + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(C))
e:
	*I(p.Add(a, v(u(l0))+40)) = c
	g = c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	t = d&-8 + 8
	F = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(s)+base.I64_extend_i32_u(t)) <= v(F) {
		l = s
		n = h
		goto b
	}
	k = Fn59052(m, g, d+1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	e = 0
g:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 1))) = b(w)
	if d == w {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, e, l1, d)
c:
	*I(p.Add(a, v(u(l0))+32)) = e
	return
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + t
	e = n + l
	goto g
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = E
	n = k
	goto b
}
func Fn57159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, q, c, y, r, f, z, A, C, g, h, s, t, k, D i
	var E, l, n, e, w i
	var x, F j
	d = Fn9478(m, l1)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if o != 0 {
		g = o
		goto d
	}
	q = 0
	c = Fn59055(m, q, 513, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	r = c + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = x
	f = c + 24
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = z
	*I(p.Add(a, u(r))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	C = A + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(C))
e:
	*I(p.Add(a, v(u(l0))+40)) = c
	g = c
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	t = d&-8 + 8
	F = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(s)+base.I64_extend_i32_u(t)) <= v(F) {
		l = s
		n = h
		goto b
	}
	k = Fn59052(m, g, d+1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	e = 0
g:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 1))) = b(w)
	if d == w {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, e, l1, d)
c:
	*I(p.Add(a, v(u(l0))+36)) = e
	return
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + t
	e = n + l
	goto g
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = E
	n = k
	goto b
}
func Fn57215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn57217(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn57277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn57315(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn57360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn57367(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn57778(m *base.Module) {
	a := m.M
	var g, b, e, h, l, n, o, c, f, q, r, s i
	var t, d j
	_, _, _ = h, n, r
	g = m.G0
	b = g - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11179744), i(96))
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = e
	*I(p.Add(a, v(u(b))+104)) = b + e
	t = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = t
	h = Fn52780(m, 18424992, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24028, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = -160
b:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[53]))), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[54]))), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[55]))), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[56]))), 0, 8))) = d
	f = c + 32
	if f != 0 {
		c = f
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18425184, 4))) = 18425188
	*J(p.Add(a, base.MemoryEA(m, 0, 18425188, 8))) = 0
	r = Fn9255(m, 24029, q, 1024)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn58509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn58526(m, b+4, l2, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn58522(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, o, f, c, e, q, r, s, g, t, w, d, x, y i
	var z, A, B, C, h, D, E i
	var F j
	_, _, _ = r, B, D
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 3214
	*I(p.Add(a, v(u(b))+8)) = 503904
	F = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = F
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	Fn52839(m, n, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = f
	c = *I(p.Add(a, k[57]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	*I(p.Add(a, v(u(l0))+92)) = e
	if e == f {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = l0
b:
	*I(p.Add(a, v(u(c))+36)) = l0
	q = *I(p.Add(a, v(u(c))+32))
	if q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+32)) = l0
c:
	r = 40
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(40), 4)))))
	g = 1
	t = s + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(40), 4))), u(t))
	w = 0
	d = *I(p.Add(a, k[57]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(w))
	x = base.AtomicLoad32_8u(m, d, i(28))
	if x != g {
		goto d
	}
	y = 0
	base.AtomicStore32_8(m, d, i(28), y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = C + 1
d:
	h = 1
	D = Fn58495(m, h, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn58791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, k, l, c, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F j
	_, _, _ = n, q, z
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	d = Fn15420(m, l0+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l1
	*I(p.Add(a, v(u(l0))+144)) = l2
	Fn58797(m, b+4, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	n = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 4
d:
	o = *I(p.Add(a, v(u(b))+8))
	if c < 0 {
		goto e
	}
	f = c
f:
	q = Fn9639(m, d, e, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	B = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+4))
	D = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn15421(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < t {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+4))
	x = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, w, x&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
c:
	e = l
	goto d
e:
	f = o
	goto f
}
func Fn58885(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, l, n, o, q, r, c, s, t, w, x i
	var y, z, A, B i
	var C j
	_ = y
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	C = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = C
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, e+440, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, k[58]))
	Fn58884(m, g+612, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, k[58]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	Fn57913(m, o, l0+72, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = 0
	c = *I(p.Add(a, k[58]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(440), 4))), u(r))
	s = base.AtomicLoad32_8u(m, c, i(468))
	if s != 1 {
		goto c
	}
	t = 0
	base.AtomicStore32_8(m, c, i(468), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, k[52]))
	*I(p.Add(a, k[52])) = z + 1
c:
	*I(p.Add(a, v(u(b))+8)) = l0
	Fn58874(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn58876(m, b+8)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn59006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, o, j, k, d, z, b, e, q, A, B, C, D i
	var f, r, s, E, l, g, F, n, t, h i
	_ = C
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = y
	j = 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if k != x {
		o = k
		j = k
		goto d
	}
	d = 0
	if j == d {
		h = d
		goto a
	}
	if l0 == l1 {
		h = d
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if z == 0 {
		h = d
		goto a
	}
	b = j
	e = 0
b:
	q = b + 16
	A = Fn59005(m, l0, c+8, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		f = e
		goto e
	}
	C = Fn59001(m, l0, c+8, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = e + 1
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = *I(p.Add(a, u(l1)))
	if r != s {
		goto f
	}
	E = *I(p.Add(a, v(u(l1))+4))
	l = b
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if g == E {
		h = f
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if l == F {
		l = g
		goto g
	}
	b = g
	e = f
	goto b
a:
	m.G0 = c + 16
	return h
c:
	return 0
f:
	n = r
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if t != s {
		n = t
		goto h
	}
	b = n
	e = f
	goto b
}
func Fn59047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var k, l, n, d, o, c, q, e, r, s, t, f, w, x, y, z i
	var g, j i
	k = l5
	l = l7
	n = l8
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))) = b(n)
	*B(p.Add(a, v(u(l0))+20)) = b(l)
	*I(p.Add(a, v(u(l0))+16)) = l6
	*B(p.Add(a, v(u(l0))+15)) = b(k)
	*I(p.Add(a, u(l0))) = d
	q = l1 & 1023
	*H(p.Add(a, v(u(l0))+12)) = h(q)
	e = l0 + 14
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = r & 128
	*B(p.Add(a, u(e))) = b(s)
	t = i(*B(p.Add(a, v(u(l0))+11)))
	f = l4<<8&16776960 | l2&255 | t<<24
	*I(p.Add(a, v(u(l0))+8)) = f
	if u(l2) < 6 {
		goto a
	}
	if 1 < u(l2+-12) {
		g = f
		j = d
		goto b
	}
a:
	Fn52803(m, i(u(l3)>>16)&32767, c+12, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(l0))+8))
	g = z
	j = (x*5 + y) << 24 & 520093696
b:
	*I(p.Add(a, v(u(l0))+8)) = g&-520093697 | j
	m.G0 = c + 16
	return
c:
	return
}
func Fn59098(m *base.Module, l0 int32) {
	a := m.M
	var e, n, b, f, o, c, q, g, h, r, s, t, w, x, y, z i
	var A, B, k, C, D, E, F, G i
	var l, H, K, d, L, N, O j
	_, _ = q, C
	e = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	f = b + 88
	o = m.G0
	c = o - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	l = 1000000000
	q = Fn9115(m, e, l, c+8)
	a = m.M
	H = *J(p.Add(a, v(u(c))+8))
	K = base.I64_div_u_s(H, l)
	if f == e {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = K
b:
	m.G0 = c + 16
	g = b + 40
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8)))
	if v(d+-67908586878892801) < 18310926899920143615 {
		goto c
	}
	h = 0
	Fn9574(m, d, h, b+72, b+76, h, b+80)
	a = m.M
	L = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))))
	r = Fn9578(m, d+L, g)
	a = m.M
	if -1 < r {
		goto d
	}
c:
	s = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4))) = 61
d:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	O = *J(p.Add(a, v(u(b))+40))
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	Fn59068(m, b+28, y, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = base.I64_rotl(O, j(32))
	A = *I(p.Add(a, v(u(b))+28))
	B = i(*S(p.Add(a, v(u(b))+39)))
	if B < 0 {
		goto e
	}
	k = b + 28
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = k
	*I(p.Add(a, u(b))) = w + 1900
	*I(p.Add(a, v(u(b))+4)) = t + 1
	*J(p.Add(a, v(u(b))+8)) = base.I64_rotl(N, j(32))
	C = Fn9386(m, l0, 184384, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, v(u(b))+28))
	G = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, F, G&2147483647)
	a = m.M
g:
	m.G0 = b + 96
	return
a:
	return
e:
	k = A
	goto f
}
func Fn59120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, f, d, g, q, k, l, n, r, s i
	var c, e j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < o {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if f < 1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = f
	return
a:
	return
b:
	if !(-1 < l1) {
		*I(p.Add(a, u(l2))) = 1
		return
	}
	c = 0
	*J(p.Add(a, v(u(l0))+40)) = c
	*J(p.Add(a, v(u(l0))+88)) = c
	*J(p.Add(a, v(u(l0))+112)) = c
	*J(p.Add(a, v(u(l0))+72)) = c
	*J(p.Add(a, v(u(l0))+56)) = c
	*J(p.Add(a, v(u(l0))+136)) = c
	*J(p.Add(a, v(u(l0))+128)) = -1
	*J(p.Add(a, v(u(l0))+228)) = 42949672960000
	d = 0
	*H(p.Add(a, v(u(l0))+144)) = h(d)
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l0))+96)) = e
	*J(p.Add(a, v(u(l0))+48)) = e
	*J(p.Add(a, v(u(l0))+80)) = e
	*J(p.Add(a, v(u(l0))+64)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = c
	if l1 == d {
		n = d
		goto c
	}
	g = i(u(l1) >> 2)
	q = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	if k < g {
		goto d
	}
	l = k
e:
	n = l
c:
	r = *I(p.Add(a, v(u(l0))+148))
	Fn60659(m, r, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+236)) = l1
	goto a
d:
	l = g
	goto e
f:
	return
}
func Fn59145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, N, O, q, P, Q, r, R, S, T, U, s, V, W, X, t i
	var Y, Z, aa, ab, w, ac, x, y, ad, ae, z, af, ag, A, ah, C i
	var ai, aj, f, ak, al, am, an, g, ao, D, c, ap, d, k, aq, n i
	var o, E, l, F, ar i
	var as, G, b, at, K, e, au j
	_ = am
	L = m.G0
	N = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(N)
	*I(p.Add(a, u(l0))) = 11515044
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < O {
		G = -1
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	if q < 1 {
		goto i
	}
	*I(p.Add(a, u(l3))) = q
	b = -1
b:
	V = *I(p.Add(a, u(l3)))
	if 0 < V {
		K = -1
		goto e
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if W != 0 {
		goto j
	}
	*I(p.Add(a, u(l3))) = 66306
	e = -1
f:
	if b == e {
		goto a
	}
	if b == -1 {
		goto a
	}
	ac = *I(p.Add(a, u(l3)))
	if 0 < ac {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	z = m.T0[ae].(func(*base.Module, i, j, j, i, i, i) i)(m, x, b, e, y, y, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = *I(p.Add(a, u(l3)))
	if ag != 15 {
		goto a
	}
	*I(p.Add(a, u(l3))) = 0
	A = Fn60357(m, l0, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if A != 0 {
		goto k
	}
	*I(p.Add(a, u(l3))) = 7
	return
a:
	return
d:
	b = G
	goto b
i:
	P = i(*B(p.Add(a, v(u(l1))+106)))
	if P == 0 {
		*I(p.Add(a, u(l3))) = 66306
		b = -1
		goto b
	}
	if l2 < 0 {
		goto l
	}
	Q = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 108, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if l2 <= R {
		goto m
	}
l:
	*I(p.Add(a, u(l3))) = 8
	b = -1
	goto b
m:
	if l2 != 0 {
		goto n
	}
	s = l1 + 112
o:
	as = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	G = as
	goto d
n:
	S = *I(p.Add(a, v(u(l1))+152))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+l2<<2+-4)), 0, 4)))
	s = S + U<<3 + 16
	goto o
e:
	e = K
	goto f
j:
	if l2 < 0 {
		goto p
	}
	X = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 108, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if l2 <= Y {
		goto q
	}
p:
	*I(p.Add(a, u(l3))) = 8
	e = -1
	goto f
q:
	if l2 != 0 {
		goto r
	}
	w = l1 + 120
s:
	at = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	K = at
	goto e
r:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+l2<<2+-4)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	w = aa<<3 + ab + 24
	goto s
t:
	if f < -1 {
		goto g
	}
	g = i(*H(p.Add(a, v(u(l0))+4)))
	if g&16 == 0 {
		goto g
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = g & 2
	if D != 0 {
		goto u
	}
	c = ao
v:
	if f != -1 {
		goto w
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if D != 0 {
		goto x
	}
	d = ap
y:
	if c < 1 {
		o = d
		goto h
	}
	k = d
z:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if aq == 0 {
		o = k
		goto h
	}
	n = k + 2
	if u(n) < u(d+c<<1) {
		k = n
		goto z
	}
	o = n
h:
	l = (o - d) >> 1
A:
	if 1023 < l {
		goto B
	}
	F = l<<5 | g&31
C:
	ar = F & 65519
	*H(p.Add(a, v(u(l0))+4)) = h(ar)
g:
	goto a
c:
	al = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = L
	am = Fn60353(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto D
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
D:
	return
k:
	C = *I(p.Add(a, v(u(l1))+16))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	f = m.T0[aj].(func(*base.Module, i, j, j, i, i, i) i)(m, C, b, e, A, z, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto t
u:
	c = 29
	goto v
w:
	if f < c {
		goto E
	}
	E = c
F:
	l = E
	goto A
x:
	d = l0 + 6
	goto y
E:
	E = f
	goto F
B:
	*I(p.Add(a, v(u(l0))+8)) = l
	F = g | -32
	goto C
}
func Fn59370(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, c, d, j, f, l, n, o, b, q, g, r, s, t i
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11206688
	e = l0 + 36
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	d = *I(p.Add(a, v(u(l0))+32))
	if c == d {
		b = d
		goto a
	}
	if c == e {
		b = d
		goto a
	}
	if c == 11206224 {
		goto b
	}
	j = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if f == j {
		goto e
	}
	l = *I(p.Add(a, k[59]))
	m.T0[f].(func(*base.Module, i, i))(m, l, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
b:
	o = *I(p.Add(a, v(u(l0))+32))
	b = o
a:
	*I(p.Add(a, v(u(l0))+196)) = 0
	if b == e {
		goto f
	}
	if b == 11206224 {
		goto d
	}
	q = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if g == q {
		goto g
	}
	r = *I(p.Add(a, k[59]))
	m.T0[g].(func(*base.Module, i, i))(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
d:
	*I(p.Add(a, v(u(l0))+32)) = 0
f:
	return l0
g:
	Fn9058(m, b)
	a = m.M
	goto d
c:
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
e:
	Fn9058(m, c)
	a = m.M
	goto b
h:
	return 0
}
func Fn59374(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, l, h, n, o, q, c, r, j, s, t, w, e i
	f = l0 + 36
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	g = *I(p.Add(a, v(u(l0))+32))
	if d == g {
		c = g
		goto a
	}
	if d == f {
		c = g
		goto a
	}
	if d == 11206224 {
		goto b
	}
	l = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if h == l {
		goto e
	}
	n = *I(p.Add(a, k[59]))
	m.T0[h].(func(*base.Module, i, i))(m, n, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	q = *I(p.Add(a, v(u(l0))+32))
	c = q
a:
	*I(p.Add(a, v(u(l0))+196)) = 0
	if c == f {
		goto f
	}
	if c == 11206224 {
		goto d
	}
	r = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if j == r {
		goto g
	}
	s = *I(p.Add(a, k[59]))
	m.T0[j].(func(*base.Module, i, i))(m, s, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
d:
	*I(p.Add(a, v(u(l0))+32)) = f
f:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))) = b(w)
	e = 0
	*B(p.Add(a, v(u(l0))+22)) = b(e)
	*B(p.Add(a, v(u(l0))+16)) = b(e)
	*B(p.Add(a, v(u(l0))+4)) = b(e)
	*B(p.Add(a, v(u(l0))+36)) = b(e)
	*I(p.Add(a, v(u(l0))+28)) = e
	return
e:
	Fn9058(m, d)
	a = m.M
	goto b
c:
	return
g:
	Fn9058(m, c)
	a = m.M
	goto d
}
func Fn59633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, B, C, o, D, q, e, E, j, c, F, r, s, d, t i
	var G, w, x, k, y, l, z, J, n, b, K, L, A i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	g = f + -2
	*I(p.Add(a, v(u(l0))+28)) = g
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if B&64512 != 56320 {
	} else {
		C = *I(p.Add(a, v(u(l0))+8))
		if u(g) <= u(C) {
		} else {
			o = f + -4
			D = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
			if D&64512 != 55296 {
			} else {
				*I(p.Add(a, v(u(l0))+28)) = o
			}
		}
	}
	for {
		q = 0
		e = *I(p.Add(a, v(u(l0))+28))
		*I(p.Add(a, v(u(l0))+32)) = e
		E = *I(p.Add(a, v(u(l0))+12))
		if u(e) <= u(E) {
			k = q
		} else {
			j = e + -2
			*I(p.Add(a, v(u(l0))+28)) = j
			c = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
			if c&64512 != 56320 {
				d = c
			} else {
				F = *I(p.Add(a, v(u(l0))+8))
				if u(j) <= u(F) {
					d = c
				} else {
					r = e + -4
					s = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
					if s&64512 != 55296 {
						d = c
					} else {
						*I(p.Add(a, v(u(l0))+28)) = r
						d = c + s<<10 + -56613888
					}
				}
			}
			t = *I(p.Add(a, u(l0)))
			G = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 6, 2))))
			if u(d) < u(G) {
				k = q
			} else {
				w = Fn59630(m, t, d)
				a = m.M
				if 64511 < u(w) {
					x = i(u(w) >> 1)
				} else {
					x = 0
				}
				k = x
			}
		}
		if u(l2) < u(k&255) {
			continue
		}
		break
		break
	}
	y = *I(p.Add(a, v(u(l0))+16))
	if u(l1) < 65536 {
		l = 1
	} else {
		l = 2
	}
	z = l << 1
	*I(p.Add(a, v(u(l0))+16)) = y + z
	J = *I(p.Add(a, v(u(l0))+32))
	n = y
	for {
		b = n + -2
		K = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 2))) = h(K)
		if b != J {
			n = b
			continue
		}
		break
		break
	}
	if l1 <= 65535 {
		A = l1
	} else {
		L = l1&1023 | 56320
		*H(p.Add(a, base.MemoryEA(m, v(u(n+0)), 0, 2))) = h(L)
		A = i(u(l1)>>10) + -10304
	}
	*H(p.Add(a, u(b))) = h(A)
	if 1 < u(l2) {
	} else {
		*I(p.Add(a, v(u(l0))+12)) = b + l<<1
	}
	return
}
func Fn59646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, x, y, z, A, C, D, E, h, F, k, b, G, l, J, K i
	var n, L, f, g, N, O, P, Q, R, S, T, j, U, c, o, V i
	var W, X, q, Y, r, s, t, w, Z, d i
	if l1&-1024 == 55296 {
		k = 1
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 65535 < u(l1) {
		goto f
	}
	y = *I(p.Add(a, u(e)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+i(u(l1)>>5)&134217726)), 0, 2))))
	h = l1&63 + z
b:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+h<<1)), 0, 2))))
	k = F
e:
	b = k & 65535
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(b) < u(G) {
		c = b
		goto c
	}
	if u(b) < 64512 {
		goto g
	}
	l = i(u(b) >> 1)
	d = l<<8 | l&255
a:
	return d & 65535
h:
	d = i(u(n) >> 1)
	goto a
c:
	o = 0
	V = i(*H(p.Add(a, v(u(l0))+10)))
	if u(c) <= u(V) {
		d = o
		goto a
	}
	W = i(*H(p.Add(a, v(u(l0))+12)))
	if c == W|1 {
		d = o
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = i(*H(p.Add(a, v(u(l0))+26)))
	Y = i(*H(p.Add(a, v(u(l0))+22)))
	if u(c) < u(q) {
		goto i
	}
	r = c - q + Y
j:
	s = X + r&65534
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	w = i(u(t) >> 8)
	if t&128 == 0 {
		d = w
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-1)), 0, 1))))
	d = Z<<8 | w
	goto a
f:
	if 1114111 < u(l1) {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if l1 < A {
		goto l
	}
	C = *I(p.Add(a, v(u(e))+12))
	h = C + -2
	goto b
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	h = E + -1
	goto b
l:
	D = Fn60021(m, e, l1)
	a = m.M
	h = D
	goto b
g:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
	if u(J) <= u(b) {
		d = 0
		goto a
	}
	K = i(*H(p.Add(a, v(u(l0))+26)))
	if u(K) <= u(b) {
		c = b
		goto c
	}
	n = b & 6
	if u(n) < 3 {
		goto h
	}
	L = i(*H(p.Add(a, v(u(l0))+24)))
	f = l1 + i(u(b)>>3) - L
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 65535 < u(f) {
		goto m
	}
	O = *I(p.Add(a, u(g)))
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+i(u(f)>>5)&134217726)), 0, 2))))
	j = f&63 + P
d:
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+j<<1)), 0, 2))))
	c = U
	goto c
m:
	if 1114111 < u(f) {
		goto n
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if f < Q {
		goto o
	}
	R = *I(p.Add(a, v(u(g))+12))
	j = R + -2
	goto d
n:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = T + -1
	goto d
o:
	S = Fn60021(m, g, f)
	a = m.M
	j = S
	goto d
i:
	r = c
	goto j
}
func Fn59711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, S, b, f, c, g, T, d, y, U, V, s, z, A, t, W i
	var X, B, C, D, Y, w, E, Z, k, aa, ab, ac, F, l, x, n i
	var G, J, o, K, q, e, ad, L, ae, af, N, O, P, Q, ag, ah i
	var ai, aj, ak, al, R i
	var am j
	_, _ = ag, aj
	r = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = b + 16
	g = b + 12
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))))
	if l1 < T {
		q = r
		goto b
	}
	d = Fn59630(m, f, l1)
	a = m.M
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 10, 2))))
	if u(d) < u(y) {
		q = r
		goto b
	}
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 2))))
	if u(U&65535) <= u(d) {
		q = r
		goto b
	}
	if d == y {
		goto f
	}
	V = i(*H(p.Add(a, v(u(f))+12)))
	if d != V|1 {
		goto g
	}
f:
	s = l1 + -44032
	z = 28
	A = base.I32_div_s(s, z)
	t = s - A*z
	if t != 0 {
		goto h
	}
	W = base.I32_rem_s(A, i(21))
	X = base.I32_div_s(s, i(588))
	B = W
	C = X + 4352
	D = 4449
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 2
	Y = D + B
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(Y)
	e = c
a:
	if e != 0 {
		goto j
	}
	R = 0
k:
	m.G0 = b + 80
	return R
j:
	if e != b+16 {
		goto l
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if L&1 == 0 {
		goto m
	}
	ae = 2
	*H(p.Add(a, v(u(l2))+4)) = h(ae)
	P = 0
n:
	Q = 0
	ag = Fn60381(m, l2, Q, P, b+16, Q, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
o:
	R = 1
	goto k
b:
	e = q
	goto a
g:
	w = i(*H(p.Add(a, v(u(f))+26)))
	E = i(*H(p.Add(a, v(u(f))+22)))
	if u(d) < u(E) {
		goto d
	}
	if u(w&65535) <= u(d) {
		goto d
	}
	Z = i(*H(p.Add(a, v(u(f))+24)))
	k = l1 + i(u(d)>>3) - Z
	if 65535 < u(k) {
		goto p
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 1
	e = c
	goto a
h:
	B = t
	C = l1 - t
	D = 4519
	goto i
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if u(w&65535) <= u(d) {
		goto q
	}
	F = d
r:
	l = ac + F&65534
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	n = x & 31
	if x&64 == 0 {
		goto s
	}
	G = 31
	J = l + x<<24>>(uint(G)%32)<<1 + -2
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	if u(G) < u(o) {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	e = J - o<<1
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 2
	aa = i(u(k)>>10) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(aa)
	ab = k&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(ab)
	e = c
	goto a
q:
	F = E + d - w
	goto r
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n
	q = l + 2
	goto b
t:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(o)
	if u(n) < 3 {
		goto e
	}
	K = n<<1 + -4
	if K == 0 {
		goto e
	}
	base.MemoryCopy(m, b+18, l+6, K)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n + -1
	e = c
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aj = Fn60346(m, l2, 0, b+8, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto u
	}
	*I(p.Add(a, u(b))) = e
	goto o
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	N = base.I32_extend16_s(L)
	if N < 0 {
		goto v
	}
	O = N >> 5
w:
	P = O
	goto n
v:
	O = af
	goto w
c:
	return 0
u:
	al = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto c
}
func Fn59812(m *base.Module, l0 int32) {
	a := m.M
	var c, l, b, n, o, f, q, r, s, g, d, h, t, w, x, j i
	var e, k, y, z, A i
	_ = n
	c = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = l + 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if b == 0 {
		goto b
	}
	n = Fn59370(m, b+60)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f == 0 {
		goto c
	}
	Fn60054(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	Fn60393(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	g = 0
	*I(p.Add(a, v(u(l0))+88)) = g
	d = *I(p.Add(a, v(u(l0))+84))
	if d == g {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto f
	}
	Fn60054(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
f:
	Fn60393(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	j = 0
	*I(p.Add(a, v(u(l0))+84)) = j
	e = *I(p.Add(a, v(u(l0))+80))
	if e == j {
		goto h
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k == 0 {
		goto i
	}
	Fn60054(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
i:
	Fn60393(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(l0))+80)) = 0
	return
a:
	return
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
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
func Fn59818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, s, c, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, d i
	var K j
	_, _, _ = y, F, H
	e = m.G0
	b = e - 208
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, l1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	d = 0
e:
	m.G0 = b + 208
	return d
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = 0
	*I(p.Add(a, v(u(b))+36)) = b + 40
	*I(p.Add(a, v(u(b))+4)) = 11206688
	r = Fn59366(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = Fn59367(m, b+4, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i, i, i) i)(m, l0, c, o, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	H = Fn59370(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		d = C
		goto e
	}
a:
	return 0
c:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn59370(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn60206(m *base.Module) int32 {
	a := m.M
	var b, f, t, w, x, g, h, c, j, y, z, A, l, d, e, B i
	var n, C, D, o, q, r, s i
	b = -564
c:
	q = b + i(k[60])
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if f == 0 {
		goto d
	}
	t = Fn60245(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn60393(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	g = 0
	*I(p.Add(a, u(q))) = g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+18526968, i(0), 4))), u(g))
	h = b + 12
	if h != 0 {
		b = h
		goto c
	}
	c = -304
e:
	r = c + i(k[61])
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if j == 0 {
		goto f
	}
	y = Fn60245(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn60393(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	*I(p.Add(a, u(r))) = 0
	l = c + 4
	if l != 0 {
		c = l
		goto e
	}
	d = -108
g:
	s = d + i(k[62])
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if e == 11206224 {
		goto b
	}
	B = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == B {
		goto h
	}
	C = *I(p.Add(a, k[59]))
	m.T0[n].(func(*base.Module, i, i))(m, C, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*I(p.Add(a, u(s))) = 0
	o = d + 4
	if o != 0 {
		d = o
		goto g
	}
	return 1
a:
	return 0
h:
	Fn9058(m, e)
	a = m.M
	goto b
}
func Fn61095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, k, l, n, o, q, B, g, r, d, e, s, C, h i
	var t, w, x, j, D, y, z, A i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if b != 0 {
		goto c
	}
	l = 0
d:
	if l1 != -1 {
		e = l1
		goto a
	}
	if f&4 == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(c))+272))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	if u(o) < u(n) {
		goto f
	}
	q = o
g:
	g = q
h:
	r = *I(p.Add(a, v(u(c))+324))
	if u(r) < u(g) {
		goto i
	}
	d = r
j:
	if b == 0 {
		e = d
		goto a
	}
	if d == l {
		goto b
	}
	e = d
a:
	s = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18527720, 4)))
	h = f & 1
	if h != 0 {
		goto k
	}
	t = s
l:
	if b != 0 {
		goto m
	}
	w = 0
n:
	if h != 0 {
		goto o
	}
	x = 8
p:
	j = Fn52207(m, C, b+w, x+e, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto q
	}
	if j == 0 {
		A = s
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = e
	if h != 0 {
		goto s
	}
	y = 0
t:
	z = j + y
	*I(p.Add(a, u(l2))) = z
	A = z
r:
	return A
b:
	return b
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+(0-f&1)&-24)), 0, 4)))
	if u(l1) <= u(k) {
		goto b
	}
	l = k
	goto d
e:
	B = *I(p.Add(a, v(u(c))+272))
	g = B
	goto h
f:
	q = n
	goto g
i:
	d = g
	goto j
k:
	t = -24
	goto l
m:
	w = t
	goto n
o:
	x = 104
	goto p
q:
	return 0
s:
	y = 24
	goto t
}
func Fn61134(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, k, l, n, o, c, q, r, s, t, e, w, x, y, f i
	var z, A i
	var C, g, h j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 8)))
	if v(l2) < v(C) {
		goto a
	}
	if l2&1023 != 0 {
		goto a
	}
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	g = l2 + base.I64_extend_i32_u(b)&65535
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	if v(g) <= v(h) {
		goto c
	}
a:
	l = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(l+496)), 0, 4))) = 28
	return -1
c:
	if u(b&65535) < 8193 {
		c = b
		goto b
	}
	if h == g {
		c = b
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 1, 1))))
	o = i(*B(p.Add(a, u(l4))))
	c = (n | o<<8&32512 + 4095) & 61440
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 464, 4)))
	r = Fn60877(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = i(*H(p.Add(a, v(u(l1))+10)))
	e = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 556, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if x != 2 {
		f = 1
		goto e
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 601, 1))))
	f = y
e:
	z = Fn52112(m, q, r, w, l2, l3, l4, c&65535, t, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return z
	}
d:
	return 0
}
func Fn61361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, o, q, r, s, c, g, t, w, x, y, z, A, d, e, h i
	var C, D, E, F, G, l, H, K, n, L, N, O, b i
	var P j
	f = 137
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if o != 1 {
		b = f
		goto a
	}
	q = i(*B(p.Add(a, k[63])))
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))))
	if s != 1 {
		b = f
		goto a
	}
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	if c != 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+508))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+512)) = w
f:
	d = *I(p.Add(a, v(u(l0))+8))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if e == 0 {
		goto c
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 2072, 8)))
	*J(p.Add(a, v(u(e))+2072)) = P + 1
c:
	h = *I(p.Add(a, v(u(l0))+512))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 120, 4)))
	E = *I(p.Add(a, v(u(l0))+276))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	l = m.T0[G].(func(*base.Module, i, i, i, i, i, i) i)(m, h, D, E, l2, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if l != 0 {
		b = l
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+512))
	n = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	N = Fn61661(m, K, n, l1, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
a:
	return b
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto f
	}
b:
	return 0
}
func Fn61500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, d, b, t, e, c, w, f, g, h, j, l, n, o, x i
	var k, y, q i
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(l1) <= u(r) {
		goto f
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 1
	g = l0 + 8
	h = s
	j = 0
b:
	if h&2 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 3344, 4)))
	if n == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l))+3344)) = n + -1
c:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	if f == o {
		q = j
		goto d
	}
a:
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = q
	goto a
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-187)), 0, 1))))
	if x != 0 {
		goto h
	}
	k = b & -2
i:
	if k&4 == 0 {
		goto j
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4))) = c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	q = c
	goto d
f:
	d = l0 + 8
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	e = t + l1*192
	c = e + -192
	if c == 0 {
		f = 1
		g = d
		h = b
		j = 0
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-188)), 0, 1))))
	if w != 0 {
		goto g
	}
	f = 0
	g = d
	h = b
	j = c
	goto b
h:
	k = b
	goto i
}
func Fn61810(m *base.Module, l0 int32) {
	a := m.M
	var b, l, c, n, o, q, r, e, f, s, t i
	var g, w, x, y, z, h, A, k, d j
	_ = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if g == 0 {
	} else {
		w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
		*J(p.Add(a, v(u(b))+176)) = w + g
		x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(b))+184)) = x + y
		z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		if v(z) <= v(h) {
		} else {
			*J(p.Add(a, v(u(b))+192)) = h
		}
		A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		if v(k) <= v(A) {
		} else {
			*J(p.Add(a, v(u(b))+200)) = k
		}
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = d
	*J(p.Add(a, v(u(l0))+48)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = d
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if l&1 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = 0
	}
	c = *I(p.Add(a, v(u(l0))+12))
	n = 4
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	q = o & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(q))
	r = base.AtomicLoad32_8u(m, c, i(0))
	if r != 1 {
	} else {
		e = 0
		base.AtomicStore32_8(m, c, e, e)
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4)))))
	s = base.AtomicLoad32_8u(m, f, i(5))
	if s != 1 {
	} else {
		t = 0
		base.AtomicStore32_8(m, f, i(5), t)
	}
	return
}
func Fn61814(m *base.Module, l0 int32) {
	a := m.M
	var b, l, d, n, o, q, r, e, s, f i
	var g, t, w, x, y, h, z, k, c j
	_ = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if g == 0 {
	} else {
		t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
		*J(p.Add(a, v(u(b))+176)) = t + g
		w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(b))+184)) = w + x
		y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		if v(y) <= v(h) {
		} else {
			*J(p.Add(a, v(u(b))+192)) = h
		}
		z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		if v(k) <= v(z) {
		} else {
			*J(p.Add(a, v(u(b))+200)) = k
		}
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = c
	*J(p.Add(a, v(u(l0))+48)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if l&1 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = 0
	}
	d = *I(p.Add(a, v(u(l0))+12))
	n = 4
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	q = o & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(q))
	r = base.AtomicLoad32_8u(m, d, i(0))
	if r != 1 {
	} else {
		e = 0
		base.AtomicStore32_8(m, d, e, e)
	}
	s = base.AtomicLoad32_8u(m, i(0), i(18543045))
	if s != 1 {
	} else {
		f = 0
		base.AtomicStore32_8(m, f, i(18543045), f)
	}
	return
}
func Fn61818(m *base.Module, l0 int32) {
	a := m.M
	var b, l, d, n, o, q, r, e, s, f i
	var g, t, w, x, y, h, z, k, c j
	_ = n
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if g == 0 {
	} else {
		t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
		*J(p.Add(a, v(u(b))+176)) = t + g
		w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
		x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(b))+184)) = w + x
		y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
		if v(y) <= v(h) {
		} else {
			*J(p.Add(a, v(u(b))+192)) = h
		}
		z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
		if v(k) <= v(z) {
		} else {
			*J(p.Add(a, v(u(b))+200)) = k
		}
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = c
	*J(p.Add(a, v(u(l0))+48)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if l&1 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = 0
	}
	d = *I(p.Add(a, v(u(l0))+12))
	n = 4
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	q = o & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(q))
	r = base.AtomicLoad32_8u(m, d, i(0))
	if r != 1 {
	} else {
		e = 0
		base.AtomicStore32_8(m, d, e, e)
	}
	s = base.AtomicLoad32_8u(m, i(0), i(18547321))
	if s != 1 {
	} else {
		f = 0
		base.AtomicStore32_8(m, f, i(18547321), f)
	}
	return
}
func Fn62239(m *base.Module, l0 int32, l1 int32) {
	var b u
	a := m.M
	var ac, c, ad, ae, af, ag, d, q, ah, e, ai, A, aj, ak, al, C i
	var f, am, an, ao, ap, D, g, r, E, h, aq, j, ar, as, F, G i
	var H, at, au, J, s, k, av, aw, K, L, N, O, ax, P, t, w i
	var ay, az, aA, aB, Q, x, R, l, aC, n, aD, aE, S, T, V, aF i
	var aG, W, y, o, aH, aI, X, Y, Z, aa, aJ, ab, z i
	_, _, _ = ai, ar, aD
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if ag&1 == 0 {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	q = 0
i:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	ah = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18543188+q, i(0), 4)))))
	if e == ah {
		goto c
	}
	ai = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(A) {
		goto c
	}
	if u(aj+ak*72) <= u(d) {
		goto c
	}
	al = base.I32_rem_u_s(d-A, i(72))
	if al == 0 {
		f = d
		goto j
	}
c:
	C = q + 4
	if C != 4096 {
		q = C
		goto i
	}
	f = 0
j:
	if f == 0 {
		goto a
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if am&3 != 2 {
		goto a
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, l1, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
b:
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	D = 18543040
	*I(p.Add(a, v(u(c))+4)) = D
	g = c + 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if 1048575 < u(r) {
		goto d
	}
	E = r & 1023
	h = i(u(r) >> 10)
k:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aq = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18543188+h<<2, i(0), 4)))))
	if j == aq {
		goto d
	}
	ar = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	F = 72
	G = E * F
	H = as + G
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	J = at + au*F
	if u(J) <= u(H) {
		goto g
	}
	s = G
	k = H
l:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+4, i(0), 4)))))
	if av&3 != 2 {
		goto m
	}
	aw = base.I32_div_s(s, i(72))
	K = aw + h<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = K
	P = K + 1
	t = k
n:
	*I(p.Add(a, u(g))) = P
	if t == 0 {
		goto a
	}
	w = t
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if ay != l0 {
		goto p
	}
	az = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, l1, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
p:
	Q = *I(p.Add(a, v(u(c))+4))
	x = *I(p.Add(a, u(g)))
	if 1048575 < u(x) {
		goto e
	}
	R = x & 1023
	l = i(u(x) >> 10)
q:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aC = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q+148+l<<2, i(0), 4)))))
	if n == aC {
		goto e
	}
	aD = 68
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	S = 72
	T = R * S
	V = aE + T
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	W = aF + aG*S
	if u(W) <= u(V) {
		goto f
	}
	y = T
	o = V
r:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+4, i(0), 4)))))
	if aH&3 != 2 {
		goto s
	}
	aI = base.I32_div_s(y, i(72))
	X = aI + l<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = X
	ab = X + 1
	z = o
t:
	*I(p.Add(a, u(g))) = ab
	if z != 0 {
		w = z
		goto o
	}
	goto a
d:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(8), 4)))))
	P = ax
	t = 0
	goto n
g:
	O = h + 1
	if O != 1024 {
		E = 0
		h = O
		goto k
	}
	goto d
m:
	L = 72
	N = k + L
	if u(N) < u(J) {
		s = s + L
		k = N
		goto l
	}
	goto g
e:
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(8), 4)))))
	ab = aJ
	z = 0
	goto t
f:
	aa = l + 1
	if aa != 1024 {
		R = 0
		l = aa
		goto q
	}
	goto e
s:
	Y = 72
	Z = o + Y
	if u(Z) < u(W) {
		y = y + Y
		o = Z
		goto r
	}
	goto f
	goto f
}
func Fn62241(m *base.Module, l0 int32, l1 int32) {
	var b u
	a := m.M
	var ac, c, ad, ae, af, ag, d, q, ah, e, ai, A, aj, ak, C, f i
	var al, am, an, ao, D, g, r, E, h, ap, j, aq, ar, F, G, H i
	var as, at, J, s, k, au, K, L, N, O, av, P, t, w, aw, ax i
	var ay, az, Q, x, R, l, aA, n, aB, aC, S, T, V, aD, aE, W i
	var y, o, aF, X, Y, Z, aa, aG, ab, z i
	_, _, _ = ai, aq, aB
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if ag&1 == 0 {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	q = 0
i:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	ah = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18547464+q, i(0), 4)))))
	if e == ah {
		goto c
	}
	ai = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(A) {
		goto c
	}
	if u(aj+ak<<6) <= u(d) {
		goto c
	}
	if (d-A)&63 == 0 {
		f = d
		goto j
	}
c:
	C = q + 4
	if C != 1024 {
		q = C
		goto i
	}
	f = 0
j:
	if f == 0 {
		goto a
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if al&3 != 2 {
		goto a
	}
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 36, 4)))
	m.T0[an].(func(*base.Module, i, i))(m, l1, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
b:
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	D = 18547316
	*I(p.Add(a, v(u(c))+4)) = D
	g = c + 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if 65535 < u(r) {
		goto d
	}
	E = r & 255
	h = i(u(r) >> 8)
k:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	ap = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18547464+h<<2, i(0), 4)))))
	if j == ap {
		goto d
	}
	aq = 68
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	F = 6
	G = E << (uint(F) % 32)
	H = ar + G
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	J = as + at<<(uint(F)%32)
	if u(J) <= u(H) {
		goto g
	}
	s = G
	k = H
l:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+4, i(0), 4)))))
	if au&3 != 2 {
		goto m
	}
	K = s>>6 + h<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = K
	P = K + 1
	t = k
n:
	*I(p.Add(a, u(g))) = P
	if t == 0 {
		goto a
	}
	w = t
o:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if aw != l0 {
		goto p
	}
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 36, 4)))
	m.T0[ay].(func(*base.Module, i, i))(m, l1, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
p:
	Q = *I(p.Add(a, v(u(c))+4))
	x = *I(p.Add(a, u(g)))
	if 65535 < u(x) {
		goto e
	}
	R = x & 255
	l = i(u(x) >> 8)
q:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aA = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q+148+l<<2, i(0), 4)))))
	if n == aA {
		goto e
	}
	aB = 68
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	S = 6
	T = R << (uint(S) % 32)
	V = aC + T
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	W = aD + aE<<(uint(S)%32)
	if u(W) <= u(V) {
		goto f
	}
	y = T
	o = V
r:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+4, i(0), 4)))))
	if aF&3 != 2 {
		goto s
	}
	X = y>>6 + l<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = X
	ab = X + 1
	z = o
t:
	*I(p.Add(a, u(g))) = ab
	if z != 0 {
		w = z
		goto o
	}
	goto a
d:
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(8), 4)))))
	P = av
	t = 0
	goto n
g:
	O = h + 1
	if O != 256 {
		E = 0
		h = O
		goto k
	}
	goto d
m:
	L = 64
	N = k + L
	if u(N) < u(J) {
		s = s + L
		k = N
		goto l
	}
	goto g
e:
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(8), 4)))))
	ab = aG
	z = 0
	goto t
f:
	aa = l + 1
	if aa != 256 {
		R = 0
		l = aa
		goto q
	}
	goto e
s:
	Y = 64
	Z = o + Y
	if u(Z) < u(W) {
		y = y + Y
		o = Z
		goto r
	}
	goto f
	goto f
}
func Fn62243(m *base.Module, l0 int32, l1 int32) {
	var b u
	a := m.M
	var ac, c, ad, ae, af, ag, d, q, ah, e, ai, A, aj, ak, al, C i
	var f, am, an, ao, ap, D, g, r, E, h, aq, j, ar, as, F, G i
	var H, at, au, J, s, k, av, aw, K, L, N, O, ax, P, t, w i
	var ay, az, aA, aB, Q, x, R, l, aC, n, aD, aE, S, T, V, aF i
	var aG, W, y, o, aH, aI, X, Y, Z, aa, aJ, ab, z i
	_, _, _ = ai, ar, aD
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if ag&1 == 0 {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	q = 0
i:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	ah = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+q, i(0), 4)))))
	if e == ah {
		goto c
	}
	ai = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(A) {
		goto c
	}
	if u(aj+ak*704) <= u(d) {
		goto c
	}
	al = base.I32_rem_u_s(d-A, i(704))
	if al == 0 {
		f = d
		goto j
	}
c:
	C = q + 4
	if C != 16384 {
		q = C
		goto i
	}
	f = 0
j:
	if f == 0 {
		goto a
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if am&3 != 2 {
		goto a
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, l1, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
b:
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	D = 18548520
	*I(p.Add(a, v(u(c))+4)) = D
	g = c + 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if 16777215 < u(r) {
		goto d
	}
	E = r & 4095
	h = i(u(r) >> 12)
k:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aq = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18548668+h<<2, i(0), 4)))))
	if j == aq {
		goto d
	}
	ar = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	F = 704
	G = E * F
	H = as + G
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	J = at + au*F
	if u(J) <= u(H) {
		goto g
	}
	s = G
	k = H
l:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if av&3 != 2 {
		goto m
	}
	aw = base.I32_div_s(s, i(704))
	K = aw + h<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = K
	P = K + 1
	t = k
n:
	*I(p.Add(a, u(g))) = P
	if t == 0 {
		goto a
	}
	w = t
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 540, 4)))
	if ay != l0 {
		goto p
	}
	az = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 40, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, l1, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
p:
	Q = *I(p.Add(a, v(u(c))+4))
	x = *I(p.Add(a, u(g)))
	if 16777215 < u(x) {
		goto e
	}
	R = x & 4095
	l = i(u(x) >> 12)
q:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aC = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q+148+l<<2, i(0), 4)))))
	if n == aC {
		goto e
	}
	aD = 68
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	S = 704
	T = R * S
	V = aE + T
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	W = aF + aG*S
	if u(W) <= u(V) {
		goto f
	}
	y = T
	o = V
r:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aH&3 != 2 {
		goto s
	}
	aI = base.I32_div_s(y, i(704))
	X = aI + l<<12
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = X
	ab = X + 1
	z = o
t:
	*I(p.Add(a, u(g))) = ab
	if z != 0 {
		w = z
		goto o
	}
	goto a
d:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(8), 4)))))
	P = ax
	t = 0
	goto n
g:
	O = h + 1
	if O != 4096 {
		E = 0
		h = O
		goto k
	}
	goto d
m:
	L = 704
	N = k + L
	if u(N) < u(J) {
		s = s + L
		k = N
		goto l
	}
	goto g
e:
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(8), 4)))))
	ab = aJ
	z = 0
	goto t
f:
	aa = l + 1
	if aa != 4096 {
		R = 0
		l = aa
		goto q
	}
	goto e
s:
	Y = 704
	Z = o + Y
	if u(Z) < u(W) {
		y = y + Y
		o = Z
		goto r
	}
	goto f
	goto f
}
func Fn62245(m *base.Module, l0 int32, l1 int32) {
	var b u
	a := m.M
	var ac, c, ad, ae, af, ag, d, q, ah, e, ai, A, aj, ak, al, C i
	var f, am, an, ao, ap, D, g, r, E, h, aq, j, ar, as, F, G i
	var H, at, au, J, s, k, av, aw, K, L, N, O, ax, P, t, w i
	var ay, az, aA, aB, Q, x, R, l, aC, n, aD, aE, S, T, V, aF i
	var aG, W, y, o, aH, aI, X, Y, Z, aa, aJ, ab, z i
	_, _, _ = ai, ar, aD
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if ag&1 == 0 {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	q = 0
i:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	ah = 0
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+q, i(0), 4)))))
	if e == ah {
		goto c
	}
	ai = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(d) < u(A) {
		goto c
	}
	if u(aj+ak*224) <= u(d) {
		goto c
	}
	al = base.I32_rem_u_s(d-A, i(224))
	if al == 0 {
		f = d
		goto j
	}
c:
	C = q + 4
	if C != 1024 {
		q = C
		goto i
	}
	f = 0
j:
	if f == 0 {
		goto a
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4)))))
	if am&3 != 2 {
		goto a
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 44, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, l1, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
b:
	return
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	D = 18569360
	*I(p.Add(a, v(u(c))+4)) = D
	g = c + 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if 65535 < u(r) {
		goto d
	}
	E = r & 255
	h = i(u(r) >> 8)
k:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aq = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+h<<2, i(0), 4)))))
	if j == aq {
		goto d
	}
	ar = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	F = 224
	G = E * F
	H = as + G
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	J = at + au*F
	if u(J) <= u(H) {
		goto g
	}
	s = G
	k = H
l:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+4, i(0), 4)))))
	if av&3 != 2 {
		goto m
	}
	aw = base.I32_div_s(s, i(224))
	K = aw + h<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = K
	P = K + 1
	t = k
n:
	*I(p.Add(a, u(g))) = P
	if t == 0 {
		goto a
	}
	w = t
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 88, 4)))
	if ay != l0 {
		goto p
	}
	az = *I(p.Add(a, u(l1)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 44, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, l1, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
p:
	Q = *I(p.Add(a, v(u(c))+4))
	x = *I(p.Add(a, u(g)))
	if 65535 < u(x) {
		goto e
	}
	R = x & 255
	l = i(u(x) >> 8)
q:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	aC = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q+148+l<<2, i(0), 4)))))
	if n == aC {
		goto e
	}
	aD = 68
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	S = 224
	T = R * S
	V = aE + T
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	W = aF + aG*S
	if u(W) <= u(V) {
		goto f
	}
	y = T
	o = V
r:
	b++
	if b&16383 == 0 {
		base.SpinRelax()
	}
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+4, i(0), 4)))))
	if aH&3 != 2 {
		goto s
	}
	aI = base.I32_div_s(y, i(224))
	X = aI + l<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = X
	ab = X + 1
	z = o
t:
	*I(p.Add(a, u(g))) = ab
	if z != 0 {
		w = z
		goto o
	}
	goto a
d:
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(8), 4)))))
	P = ax
	t = 0
	goto n
g:
	O = h + 1
	if O != 256 {
		E = 0
		h = O
		goto k
	}
	goto d
m:
	L = 224
	N = k + L
	if u(N) < u(J) {
		s = s + L
		k = N
		goto l
	}
	goto g
e:
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(8), 4)))))
	ab = aJ
	z = 0
	goto t
f:
	aa = l + 1
	if aa != 256 {
		R = 0
		l = aa
		goto q
	}
	goto e
s:
	Y = 224
	Z = o + Y
	if u(Z) < u(W) {
		y = y + Y
		o = Z
		goto r
	}
	goto f
	goto f
}
func Fn62792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s u
	a := m.M
	var t, w, x, b, c, e, f, g i
	var h, l, n, y, z, o, A, q j
	var r d
	_ = w
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l1 == t {
		goto a
	}
	w = Fn63358(m, l0+24, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = l0 + 320
	h = 0
	c = 560
c:
	s++
	if s&8191 == 0 {
		base.SpinRelax()
	}
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1+c, i(0), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8))) = l
	n = l + h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	e = c + 8
	if e != 4160 {
		b = b + 16
		h = n
		c = e
		goto c
	}
	*I(p.Add(a, v(u(l0))+20)) = l1
a:
	f = l2 << 3
	y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 18691464, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7520, 8))) = y
	*I(p.Add(a, v(u(l0))+v(k[64]))) = l2
	z = *J(p.Add(a, base.MemoryEA(m, v(u(f+i(k[65]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7528, 8))) = z
	g = l0 + l2<<4
	o = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 320, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 7544, 8))) = o
	A = *J(p.Add(a, v(u(g))+312))
	*J(p.Add(a, v(u(l0))+v(k[66]))) = A
	q = *J(p.Add(a, v(u(l0))+v(k[67])))
	if base.B2i32(q == 0) == 0 {
		goto d
	}
	r = d(0)
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 7552, 8))) = r
	return
b:
	return
d:
	r = base.F64_div(base.F64_convert_i64_u(o), base.F64_convert_i64_u(q))
	goto e
}
func Fn63332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, g, e, f, q, h, j, l, r, d, s, t, w, x, n i
	_ = w
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4584, 1))))
	if o != 1 {
		n = 134
		goto b
	}
	c = *I(p.Add(a, v(u(l1))+68))
	g = 64
	if u(c) < u(g) {
		goto c
	}
	e = g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003428, 4))) = e
	f = l0 + 1003360
	if c == 0 {
		h = e
		goto e
	}
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, c)
f:
	q = *I(p.Add(a, v(u(l0))+v(k[68])))
	h = q
e:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 1))) = b(j)
	l = l0 + 1003432
	r = *I(p.Add(a, v(u(l1))+1112))
	d = *I(p.Add(a, v(u(l1))+1100))
	if d == j {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, l, l1+72, d)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004460, 4))) = r
	*I(p.Add(a, v(u(l0))+v(k[69]))) = d
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	w = Fn29155(m, t, 1, 786068, f, l, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	n = 0
b:
	return n
c:
	e = c
	goto d
g:
	return 0
}
func Fn63437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, n, o, q, f, r, k, s, d, t, w, x, y i
	var l i
	var z j
	_ = x
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	e = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = n
f:
	switch k & 65535 {
	case 0:
		goto g
	case 1:
		d = l0 + 296
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != 0 {
		c = l
		e = e + 4
		goto d
	}
c:
	return 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(f)>>3))), 0, 1))))
	if i(u(r)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto f
a:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, c, z, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	goto b
j:
	d = l0 + 320
	goto a
i:
	d = l0 + 312
	goto a
h:
	d = l0 + 304
	goto a
g:
	Fn63352(m, c, l0+32)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
k:
	return 0
}
func Fn63681(m *base.Module, l0 int32) int32 {
	var A u
	a := m.M
	var C, D, E, g, q, e, c, F, r, G, H, s, t, J, K, L i
	var N, O, h, j, P, Q, w, l, R, x, f, d, S, y, n, z i
	var o, T, V i
	_, _ = E, V
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	E = Fn9559(m, D+4, C)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	*I(p.Add(a, v(u(l0))+272)) = g
	q = 137
	if 255 < u(g) {
		l = q
		goto a
	}
	e = g
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 18381868, 4)))
	if c == 0 {
		h = e
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1710, 1))))
	if F != 0 {
		goto f
	}
	r = c + 1516
	G = Fn9471(m, r, 230721)
	a = m.M
	if G != 0 {
		goto g
	}
	s = 1
h:
	if s == 0 {
		h = e
		goto b
	}
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, t, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto i
	}
	O = *I(p.Add(a, v(u(l0))+272))
	h = O
b:
	j = h + 1
	*I(p.Add(a, v(u(l0))+272)) = j
	if u(j) < 256 {
		e = j
		goto e
	}
	l = q
a:
	R = 0
	x = *I(p.Add(a, k[70]))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	f = x + 4
j:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = 0
	n = d & 2147483647
	if n == 1 {
		goto k
	}
	z = d + -1
l:
	if n == 2147483647 {
		goto m
	}
	o = z
n:
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(o)))
	if d != T {
		goto j
	}
	if o != 0 {
		goto d
	}
	if S != 0 {
		goto o
	}
	if -1 < d {
		goto d
	}
o:
	V = Fn9368(m, f, n)
	a = m.M
d:
	return l
i:
	Fn63678(m, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+272))
	w = Q + 1
	*I(p.Add(a, v(u(l0))+276)) = w
	*I(p.Add(a, v(u(l0))+272)) = w
	l = 0
	goto a
g:
	H = Fn9471(m, r, 20821)
	a = m.M
	s = base.B2i32(H == 0)
	goto h
c:
	return 0
k:
	z = y
	goto l
m:
	o = y
	goto n
}
func Fn63713(m *base.Module, l0 int32) int32 {
	var W u
	a := m.M
	var X, Y, Z, g, t, e, c, aa, w, ab, ac, x, y, ad, ae, af i
	var ag, ah, h, l, z, n, ai, aj, A, C, ak, D, al, E, F, am i
	var an, ao, ap, aq, G, H, ar, K, L, N, as, o, O, at, au, av i
	var aw, P, q, ax, Q, f, d, ay, R, r, S, s, az, aA i
	var T, V j
	_, _, _, _, _, _, _, _ = Z, aj, al, am, ao, au, av, aA
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	Z = Fn9559(m, Y+4, X)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	*I(p.Add(a, v(u(l0))+232)) = g
	t = 137
	if 255 < u(g) {
		q = t
		goto a
	}
	e = g
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 18381868, 4)))
	if c == 0 {
		h = e
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1710, 1))))
	if aa != 0 {
		goto e
	}
	w = c + 1516
	ab = Fn9471(m, w, 230721)
	a = m.M
	if ab != 0 {
		goto f
	}
	x = 1
g:
	if x == 0 {
		h = e
		goto b
	}
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, y, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto h
	}
	if af != 0 {
		goto i
	}
	ah = *I(p.Add(a, v(u(l0))+232))
	h = ah
b:
	l = h + 1
	*I(p.Add(a, v(u(l0))+232)) = l
	if u(l) < 256 {
		e = l
		goto d
	}
	q = t
a:
	ax = 0
	Q = *I(p.Add(a, k[70]))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(ax)
	f = Q + 4
j:
	W++
	if W&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	R = 0
	r = d & 2147483647
	if r == 1 {
		goto k
	}
	S = d + -1
l:
	if r == 2147483647 {
		goto m
	}
	s = S
n:
	az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(s)))
	if d != az {
		goto j
	}
	if s != 0 {
		goto c
	}
	if ay != 0 {
		goto o
	}
	if -1 < d {
		goto c
	}
o:
	aA = Fn9368(m, f, r)
	a = m.M
c:
	return q
i:
	z = c + 1516
	n = Fn9478(m, z)
	a = m.M
	*I(p.Add(a, v(u(l0))+212)) = n
	if n == 0 {
		goto p
	}
	base.MemoryCopy(m, l0+20, z, n)
p:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 7988, 4)))
	aj = Fn9546(m, ai+1224)
	a = m.M
	A = *I(p.Add(a, v(u(c))+v(k[71])))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1492, 4)))
	if C != 0 {
		goto q
	}
	D = 9359917
r:
	al = Fn9550(m, A+1224)
	a = m.M
	E = 1140
	F = c + E
	am = Fn9546(m, F)
	a = m.M
	an = *I(p.Add(a, v(u(c))+v(k[71])))
	ao = Fn9546(m, an+E)
	a = m.M
	ap = *I(p.Add(a, v(u(c))+v(k[71])))
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ap, i(1500), 4)))))
	*I(p.Add(a, v(u(l0))+220)) = 0
	G = 1
	if aq != 0 {
		goto s
	}
	H = 2
t:
	*I(p.Add(a, v(u(l0))+216)) = H
	ar = *I(p.Add(a, k[72]))
	if D != ar {
		goto u
	}
	K = 0
	T = Fn9095(m, K)
	a = m.M
	L = *I(p.Add(a, v(u(c))+v(k[71])))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 14192, 8)))
	if T < V {
		goto v
	}
	N = K
w:
	*I(p.Add(a, v(u(l0))+220)) = N
	o = L
	O = G
x:
	*B(p.Add(a, v(u(l0))+224)) = b(O)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 7088, 4)))
	*I(p.Add(a, v(u(l0))+228)) = at
	au = Fn9550(m, o+1140)
	a = m.M
	av = Fn9550(m, F)
	a = m.M
	aw = *I(p.Add(a, v(u(l0))+232))
	P = aw + 1
	*I(p.Add(a, v(u(l0))+236)) = P
	*I(p.Add(a, v(u(l0))+232)) = P
	q = 0
	goto a
f:
	ac = Fn9471(m, w, 20821)
	a = m.M
	x = base.B2i32(ac == 0)
	goto g
h:
	return 0
q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4320, 4)))
	D = ak
	goto r
s:
	H = G
	goto t
u:
	as = *I(p.Add(a, v(u(c))+v(k[71])))
	o = as
	O = 0
	goto x
v:
	N = base.I32_wrap_i64(V - T)
	goto w
k:
	S = R
	goto l
m:
	s = R
	goto n
}
func Fn63769(m *base.Module, l0 int32) int32 {
	var A u
	a := m.M
	var C, D, E, g, q, e, c, F, r, G, H, s, t, J, K, L i
	var N, O, h, j, P, Q, w, l, R, x, f, d, S, y, n, z i
	var o, T, V i
	_, _ = E, V
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	E = Fn9559(m, D+4, C)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5860, 4)))
	*I(p.Add(a, v(u(l0))+v(k[73]))) = g
	q = 137
	if 255 < u(g) {
		l = q
		goto a
	}
	e = g
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 18381868, 4)))
	if c == 0 {
		h = e
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1710, 1))))
	if F != 0 {
		goto f
	}
	r = c + 1516
	G = Fn9471(m, r, 230721)
	a = m.M
	if G != 0 {
		goto g
	}
	s = 1
h:
	if s == 0 {
		h = e
		goto b
	}
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5864, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, t, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto i
	}
	O = *I(p.Add(a, v(u(l0))+v(k[73])))
	h = O
b:
	j = h + 1
	*I(p.Add(a, v(u(l0))+v(k[73]))) = j
	if u(j) < 256 {
		e = j
		goto e
	}
	l = q
a:
	R = 0
	x = *I(p.Add(a, k[70]))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	f = x + 4
j:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = 0
	n = d & 2147483647
	if n == 1 {
		goto k
	}
	z = d + -1
l:
	if n == 2147483647 {
		goto m
	}
	o = z
n:
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(o)))
	if d != T {
		goto j
	}
	if o != 0 {
		goto d
	}
	if S != 0 {
		goto o
	}
	if -1 < d {
		goto d
	}
o:
	V = Fn9368(m, f, n)
	a = m.M
d:
	return l
i:
	Fn63766(m, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+v(k[73])))
	w = Q + 1
	*I(p.Add(a, v(u(l0))+v(k[74]))) = w
	*I(p.Add(a, v(u(l0))+v(k[73]))) = w
	l = 0
	goto a
g:
	H = Fn9471(m, r, 20821)
	a = m.M
	s = base.B2i32(H == 0)
	goto h
c:
	return 0
k:
	z = y
	goto l
m:
	o = y
	goto n
}
func Fn63788(m *base.Module, l0 int32) int32 {
	var A u
	a := m.M
	var C, D, E, h, q, e, c, F, r, G, H, s, t, J, K, L i
	var N, O, P, Q, w, f, j, l, R, x, g, d, S, y, n, z i
	var o, T, V i
	_, _ = E, V
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	E = Fn9559(m, D+4, C)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1636, 4)))
	*I(p.Add(a, v(u(l0))+1632)) = h
	q = 137
	if 255 < u(h) {
		l = q
		goto b
	}
	e = h
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 18381868, 4)))
	if c == 0 {
		f = e
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1710, 1))))
	if F != 0 {
		goto f
	}
	r = c + 1516
	G = Fn9471(m, r, 230721)
	a = m.M
	if G != 0 {
		goto g
	}
	s = 1
h:
	if s == 0 {
		f = e
		goto a
	}
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, t, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto i
	}
	O = *I(p.Add(a, v(u(l0))+1632))
	f = O
a:
	j = f + 1
	*I(p.Add(a, v(u(l0))+1632)) = j
	if u(j) < 256 {
		e = j
		goto e
	}
	l = q
b:
	R = 0
	x = *I(p.Add(a, k[70]))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(R)
	g = x + 4
j:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	y = 0
	n = d & 2147483647
	if n == 1 {
		goto k
	}
	z = d + -1
l:
	if n == 2147483647 {
		goto m
	}
	o = z
n:
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(d), base.Ui32(o)))
	if d != T {
		goto j
	}
	if o != 0 {
		goto d
	}
	if S != 0 {
		goto o
	}
	if -1 < d {
		goto d
	}
o:
	V = Fn9368(m, g, n)
	a = m.M
d:
	return l
g:
	H = Fn9471(m, r, 20821)
	a = m.M
	s = base.B2i32(H == 0)
	goto h
i:
	P = Fn63781(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+1632))
	if P != 0 {
		f = w
		goto a
	}
	*I(p.Add(a, v(u(l0))+1636)) = w + 1
	l = 0
	goto b
c:
	return 0
k:
	z = y
	goto l
m:
	o = y
	goto n
}
func Fn63838(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, c, d, f, l, n, g, o, q, r, s, t, w, h i
	var x, e, y, z, A, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+20)) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+24)) = j
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(k) <= u(b) {
		goto a
	}
	c = b
b:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		goto a
	}
	f = c & 255
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(f) {
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	g = n + f*3904
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(464), 4)))))
	if o&3 != 2 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l0, g, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if t == 0 {
		goto e
	}
c:
	h = 0
	*I(p.Add(a, v(u(l0))+24)) = h
	x = *I(p.Add(a, v(u(l0))+20))
	e = x + 1
	*I(p.Add(a, v(u(l0))+20)) = e
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(18574848), 4)))))
	if !(u(y) <= u(e)) {
		c = e
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+24)) = 0
	B = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = B + 1
	return 137
e:
	z = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = z
	A = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = A + 1
	return 0
d:
	return 0
}
func Fn63934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, e, q, r, s, f, t, n, w, x, y, z, A, C i
	var D, E, F, g, G, K, L, N, O, P, Q, o i
	var d, R, S j
	_, _ = z, P
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l == k {
		goto c
	}
	c = l
	e = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	n = q
f:
	switch n & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o != 0 {
		c = o
		e = e + 4
		goto d
	}
c:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(u(f)>>3))), 0, 1))))
	if i(u(t)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	n = f
	goto f
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1120, 4)))
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, c, l0+96, L, 16044356)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	goto b
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	d = base.I64_extend_i32_s(C + 1)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch D + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	case 7:
		goto o
	}
a:
	goto b
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, c, l0+24, w, 16044356)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
j:
	return 0
o:
	K = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = d
	goto a
n:
	G = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = u(d)
	goto a
m:
	g = *I(p.Add(a, v(u(c))+4))
	R = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(R)
	S = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(S)
	*B(p.Add(a, u(g))) = b(d)
	goto a
l:
	F = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))) = h(d)
	goto a
k:
	E = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(d)
	goto a
}
func Fn64303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, n, o, q, f, r, k, s, d, t, w, x, y i
	var l i
	var z j
	_ = x
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto c
	}
	c = h
	e = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = n
f:
	switch k & 65535 {
	case 0:
		goto g
	case 1:
		d = l0 + 136
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != 0 {
		c = l
		e = e + 4
		goto d
	}
c:
	return 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(f)>>3))), 0, 1))))
	if i(u(r)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto f
a:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, c, z, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	goto b
j:
	d = l0 + 160
	goto a
i:
	d = l0 + 152
	goto a
h:
	d = l0 + 144
	goto a
g:
	Fn63353(m, c, l0+32)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
k:
	return 0
}
func Fn64660(m *base.Module, l0 int32, l1 int32) int32 {
	var F u
	a := m.M
	var f, G, g, h, k, d, H, l, K, n, L, e, o, q, c, b i
	var r, s, t, N, O, w, x, y, P, Q, R, S, T, z, A, B i
	var C, D, E i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae j
	_, _ = H, S
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(G) < u(f) {
		E = -1
	} else {
		g = *I(p.Add(a, v(u(l1))+4))
		if g == 0 {
			n = f
		} else {
			h = g
			for {
				k = h + -1
				*I(p.Add(a, v(u(l1))+4)) = k
				d = l1 + 16 + k*144
				*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = 0
				Fn64568(m, d+8)
				a = m.M
				Fn64568(m, d+48)
				a = m.M
				H = Fn9556(m, d+104)
				a = m.M
				l = *I(p.Add(a, v(u(l1))+4))
				if l != 0 {
					h = l
					continue
				}
				break
				break
			}
			K = *I(p.Add(a, v(u(l0))+4))
			n = K
		}
		L = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l1))) = L
		e = 0
		if n == e {
			D = e
		} else {
			o = 16
			q = 0
			c = l1 + o
			b = l0 + o
			for {
				F++
				if F&2047 == 0 {
					base.SpinRelax()
				}
				if c == b {
				} else {
					V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = V
					r = 24
					W = *J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = W
					s = 16
					X = *J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = X
					Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Y
					t = 32
					Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8))) = Z
					N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = N
					O = *I(p.Add(a, v(u(b))+40))
					*I(p.Add(a, v(u(c))+40)) = O
					aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aa
					w = 72
					ab = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = ab
					x = 56
					ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = ac
					y = 64
					ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = ad
					ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = ae
					P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = P
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = Q
					R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = R
					S = 100
					T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(100), 4)))))
					atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(100), 4))), u(T))
					z = 104
					base.MemoryCopy(m, c+z, b+z, i(36))
				}
				base.MemoryFill(m, b, i(0), i(144))
				A = 144
				B = q + 1
				C = *I(p.Add(a, v(u(l0))+4))
				if u(B) < u(C) {
					q = B
					c = c + A
					b = b + A
					continue
				}
				break
				break
			}
			D = C
		}
		*I(p.Add(a, v(u(l1))+4)) = D
		*I(p.Add(a, v(u(l0))+4)) = 0
		E = e
	}
	return E
}
func Fn65507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	a := m.M
	var bc, n, ax, ay, az, bd, be, aA, bf, R, aB, aC, aD, aE, aF, bg i
	var bh, aG, bi, af, K, S, d, L, ag, q, ah, x, aH, ai, T, aj i
	var bj, aI, aJ, ak, o, D, aK, aL, N, aM, aN, y, f, z, U, al i
	var aO, aP, V, A, aQ, O, aR, E, am, aS, aT, F, bk, an, W, bl i
	var aU, aV, ao, ap, aW, X, aq, Y, aX, aY, r, h, g, s, bm, Z i
	var aZ, ar, P, a0, Q, bn, a1, a2, as, t, C, G, aa, a3, a4, H i
	var ab, ac, bo, bp i
	var l, w, at, au, c, ad, a5, bq, a6, ae, a7, av, a8, aw, a9, k j
	var ba, bb, e j
	bc = m.G0
	n = bc - 272
	m.G0 = n
	ax = 255
	if u(l2) < u(ax) {
		goto p
	}
	ay = ax
q:
	az = l1 + ay
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 32, 4)))
	aA = m.T0[be].(func(*base.Module, i, i, i, i) i)(m, l0, n+12, l1, az)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	if 1 <= aA {
		goto r
	}
	af = n + 16
g:
	K = n + 16
	S = af - K
	if S != 0 {
		goto s
	}
	ac = K
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 33
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ac
	e = 0
a:
	bo = *I(p.Add(a, u(l4)))
	bp = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, u(l4))) = l1 + (bo-(n+16))*bp
	m.G0 = n + 272
	return e
r:
	R = n + 16
	aB = aA
	aC = l1
t:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if 100 < u(aD+-1) {
		af = R
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(aD)
	aE = R + 1
	aF = aC + aB
	bg = *I(p.Add(a, v(u(l0))+108))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 32, 4)))
	aG = m.T0[bh].(func(*base.Module, i, i, i, i) i)(m, l0, n+12, aF, az)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto f
	}
	if 0 < aG {
		R = aE
		aB = aG
		aC = aF
		goto t
	}
	af = aE
	goto g
p:
	ay = l2
	goto q
f:
	return 0
s:
	d = K + S
	L = K
	ag = S + -1
u:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if q == 32 {
		goto v
	}
	if q != 9 {
		goto w
	}
v:
	ah = L + 1
	if u(ah) < u(d) {
		L = ah
		ag = ag + -1
		goto u
	}
	ac = ah
	goto e
w:
	switch q + -43 {
	case 0, 2:
		goto x
	default:
		x = L
	}
y:
	aH = x + 9
	if u(d) < u(aH) {
		goto z
	}
	ai = aH
A:
	if u(ai) <= u(x) {
		o = x
		D = 0
		goto h
	}
	T = x
	aj = 0
B:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aI = (bj + -48) & 255
	if 9 < u(aI) {
		o = T
		D = aj
		goto h
	}
	aJ = aj*10 + aI
	ak = T + 1
	if u(ak) < u(ai) {
		T = ak
		aj = aJ
		goto B
	}
	o = ak
	D = aJ
h:
	if u(o) < u(d) {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = o
	if q != 45 {
		goto D
	}
	if l3 == 0 {
		goto E
	}
	if D != 0 {
		goto F
	}
	aK = 0
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aK
	e = 0
	goto a
x:
	if ag == 0 {
		ac = d
		goto e
	}
	x = L + 1
	goto y
z:
	ai = d
	goto A
C:
	N = K + S
	aM = N - o
	aN = 0
	y = aN
	f = o - x
	l = base.I64_extend_i32_u(D)
	z = aN
H:
	U = o + y
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	aO = al + -48
	aP = aO & 255
	if 9 < u(aP) {
		goto I
	}
	if v(l) < 1844674407370955161 {
		goto J
	}
	if l != 1844674407370955161 {
		goto i
	}
	if 5 < u(aP) {
		goto i
	}
J:
	ao = f + 1
	at = l*10 + base.I64_extend_i32_u(aO)&255
	ap = z
K:
	aW = y + 1
	if aM != aW {
		y = aW
		f = ao
		l = at
		z = ap
		goto H
	}
	X = N
	aq = ao
	au = at
	Y = ap
j:
	aX = 0
	if Y != 0 {
		goto L
	}
	aY = aX
M:
	r = aX
	h = aY
	g = X
	s = aq
	c = au
b:
	if s == 0 {
		ac = x
		goto e
	}
	if u(d) <= u(g) {
		goto k
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bm|32 != 101 {
		goto k
	}
	Z = g + 1
	if u(d) <= u(Z) {
		t = Z
		C = h
		goto l
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	switch aZ + -43 {
	case 0, 2:
		goto N
	default:
		P = Z
	}
O:
	if u(P) < u(d) {
		goto P
	}
	as = P
	ae = 0
m:
	if aZ == 45 {
		goto Q
	}
	a7 = ae
R:
	t = as
	C = h + base.I32_wrap_i64(a7)
l:
	if C != 0 {
		goto S
	}
	if r == 0 {
		H = t
		k = c
		goto c
	}
	if c == -1 {
		ab = t
		goto d
	}
	H = t
	k = c + 1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = H
	if l3 != 0 {
		goto T
	}
	if q != 45 {
		goto U
	}
	if v(k) < 9223372036854775809 {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	e = j(-9223372036854775807 - 1)
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	e = base.I64_extend_i32_u(D)
	goto a
E:
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aL
	e = base.I64_extend_i32_s(aL - D)
	goto a
F:
	aK = 34
	goto G
I:
	if al&255 != 46 {
		X = U
		aq = f
		au = l
		Y = z
		goto j
	}
	if z != 0 {
		X = U
		aq = f
		au = l
		Y = z
		goto j
	}
	ao = f
	at = l
	ap = U + 1
	goto K
i:
	V = base.B2i32(l == 1844674407370955161)
	A = V | base.B2i32(52 < u(al&255))
	if l == 1844674407370955161 {
		goto W
	}
	w = l
X:
	aQ = o + V
	O = aQ + y
	if z != 0 {
		goto Y
	}
	if u(d) <= u(O) {
		r = A
		h = 0
		g = O
		s = f
		c = w
		goto b
	}
	aR = aQ + y
	E = 0
Z:
	am = aR + E
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if 9 < u((aS+-48)&255) {
		goto aa
	}
	aT = E + 1
	if u(aT+aR) < u(d) {
		E = aT
		goto Z
	}
	aV = aM - V - y
ab:
	r = A
	h = aV
	g = N
	s = f
	c = w
	goto b
W:
	w = -1
	goto X
Y:
	an = z - V - o - y
	if u(d) <= u(O) {
		r = A
		h = an
		g = O
		s = f
		c = w
		goto b
	}
	W = O
ac:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if 9 < u((bl+-48)&255) {
		r = A
		h = an
		g = W
		s = f
		c = w
		goto b
	}
	aU = W + 1
	if u(aU) < u(d) {
		W = aU
		goto ac
	}
	aV = an
	goto ab
aa:
	if aS&255 != 46 {
		r = A
		h = E
		g = am
		s = f
		c = w
		goto b
	}
	F = am + 1
ad:
	if u(d) <= u(F) {
		r = A
		h = E
		g = F
		s = f
		c = w
		goto b
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if u((bk+-48)&255) < 10 {
		F = F + 1
		goto ad
	}
	r = A
	h = E
	g = F
	s = f
	c = w
	goto b
L:
	aY = Y - X
	goto M
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ab
	if l3 == 0 {
		goto ae
	}
	if q != 45 {
		goto af
	}
	ba = 0
ag:
	e = ba
	goto a
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = t
	e = 0
	goto a
n:
	if 20 < aa {
		goto ai
	}
	if aa < 1 {
		H = G
		k = c
		goto c
	}
	a3 = aa + 1
	aw = c
aj:
	if 1844674407370955161 < v(aw) {
		ab = G
		goto d
	}
	a9 = aw * 10
	a4 = a3 + -1
	if 1 < a4 {
		a3 = a4
		aw = a9
		goto aj
	}
	H = G
	k = a9
	goto c
k:
	t = g
	C = h
	goto l
N:
	ar = g + 2
	if ar == d {
		G = ar
		aa = h
		goto n
	}
	P = ar
	goto O
P:
	a0 = N - P
	Q = P
	ad = 0
ak:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	a1 = bn + -48
	if 9 < u(a1&255) {
		as = Q
		ae = ad
		goto m
	}
	a5 = base.I64_extend_i32_u(a1) & 255
	bq = base.I64_div_u_s(a5^9223372036854775806, j(10))
	if bq < ad {
		ab = Q
		goto d
	}
	a6 = ad*10 + a5
	a2 = a0 + -1
	if a2 != 0 {
		a0 = a2
		Q = Q + 1
		ad = a6
		goto ak
	}
	as = N
	ae = a6
	goto m
Q:
	a7 = 0 - ae
	goto R
S:
	if -1 < C {
		G = t
		aa = C
		goto n
	}
	if u(C) < 4294967277 {
		goto ah
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(13446112-C<<3)), 0, 8)))
	a8 = base.I64_div_u_s(c, av)
	H = t
	k = a8 + base.I64_extend_i32_u(base.B2i32(v(j(v(av)>>1)) <= v(c-a8*av)))
	goto c
ai:
	if base.B2i32(c == 0) == 0 {
		ab = G
		goto d
	}
	H = G
	k = 0
	goto c
T:
	if q != 45 {
		goto o
	}
	if k == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	e = 0
	goto a
U:
	if -1 < k {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	e = 9223372036854775807
	goto a
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	e = 0 - k
	goto a
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	e = k
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	e = k
	goto a
ae:
	if q == 45 {
		goto am
	}
	bb = 9223372036854775807
an:
	e = bb
	goto a
af:
	ba = -1
	goto ag
am:
	bb = j(-9223372036854775807 - 1)
	goto an
}
func Fn65651(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.M
	var y, h, k, z, a, G, l, d, H, n, e, J, o, f, K, q i
	var r, A, b, B, L, C, D, N, g, s, t, E, O, F, w, x i
	_, _, _, _ = G, H, J, K
	y = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = y + h<<2
	z = k + -4
	a = *I(p.Add(c, base.MemoryEA(m, v(u(z)), 0, 4)))
	G = base.B2i32(u(a) < 65536)
	if u(a) < 65536 {
		l = 16
	} else {
		l = 0
	}
	if u(a) < 65536 {
		d = a << 16
	} else {
		d = a
	}
	H = base.B2i32(u(d) < 16777216)
	if u(d) < 16777216 {
		n = l | 8
	} else {
		n = l
	}
	if u(d) < 16777216 {
		e = d << 8
	} else {
		e = d
	}
	J = base.B2i32(u(e) < 268435456)
	if u(e) < 268435456 {
		o = n | 4
	} else {
		o = n
	}
	if u(e) < 268435456 {
		f = e << 4
	} else {
		f = e
	}
	K = base.B2i32(u(f) < 1073741824)
	if u(f) < 1073741824 {
		q = o | 2
	} else {
		q = o
	}
	if u(f) < 1073741824 {
		r = f << 2
	} else {
		r = f
	}
	if u(r) < 1073741824 {
		A = 32
	} else {
		A = q + 1
	}
	if r < 0 {
		b = q
	} else {
		b = A
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4))) = 32 - b
	if 10 < u(b) {
		if h < 2 {
			g = 0
			s = z
		} else {
			D = k + -8
			N = *I(p.Add(c, base.MemoryEA(m, v(u(D)), 0, 4)))
			g = N
			s = D
		}
		t = b + -11
		if t != 0 {
			E = 43 - b
			if u(s) <= u(y) {
				F = 0
			} else {
				O = *I(p.Add(c, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
				F = O
			}
			w = i(j(i(u(F)>>(uint(E)%32))) | j(g<<(uint(t)%32)))
			x = i(j(i(u(g)>>(uint(E)%32))) | j(a<<(uint(t)%32)))
		} else {
			w = g
			x = a
		}
	} else {
		B = 11 - b
		if h < 2 {
			C = 0
		} else {
			L = *I(p.Add(c, base.MemoryEA(m, v(u(k+-8)), 0, 4)))
			C = L
		}
		w = i(j(i(u(C)>>(uint(B)%32))) | j(a<<(uint(b+21)%32)))
		x = i(u(a) >> (uint(B) % 32))
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(x|1072693248)<<32 | base.I64_extend_i32_u(w))
}
func Fn65715(m *base.Module, l0 int32, l1 int64) int64 {
	var b, e, c, f, g, d, h, a, k j
	var l, n, o, q, r, s i
	switch l0 + -7 {
	case 0, 5:
		goto a
	default:
		k = 0
	case 3:
		goto b
	case 4:
		goto c
	}
d:
	return k
a:
	d = 63
	h = l1 >> (uint(d) % 64)
	a = l1 ^ h - h
	q = base.I32_wrap_i64(j(v(a) >> 46))
	r = 13
	s = base.I32_div_u_s(q, r)
	k = j(v(a)>>36)&31*10000 + j(v(a)>>24)&d + j(v(a)>>30)&d*100 + base.I64_extend_i32_u(s*10000+base.I32_wrap_i64(j(v(a)>>41))&31+(q-s*r)*100)*1000000
	goto d
b:
	f = l1 >> 63
	g = l1 ^ f - f
	l = base.I32_wrap_i64(j(v(g) >> 46))
	n = 13
	o = base.I32_div_u_s(l, n)
	return base.I64_extend_i32_u(o*10000 + base.I32_wrap_i64(j(v(g)>>41))&31 + (l-o*n)*100)
c:
	b = 63
	e = l1 >> (uint(b) % 64)
	c = l1 ^ e - e
	return j(v(c)>>36)&1023*10000 + j(v(c)>>24)&b + j(v(c)>>30)&b*100
}
func Fn65764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, N, e, n, O, P, Q, R, o, S, T, j, q, U i
	var V, W, X, Y, Z, f, aa, ab, ac, ad, r, ae, af, k, s, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, t, aq, ar, l, w, as, at i
	var au, av, aw, ax, x, y, z, A, B, C, ay, h, D, g, E, F i
	var G, H, J, az, K, L, aA i
	if u(l2-l1) < 300 {
		goto a
	}
	b = l3 + 2584
	c = l3 + 2540
	d = l3 + 2496
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l1
	n = N
f:
	if 195 < u(n) {
		goto a
	}
	base.MemoryCopy(m, d, l4, i(44))
	if e == 0 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = O + e<<3
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Q = Fn65767(m, d)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = P + Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if R == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	if u(o) < u(e) {
		goto h
	}
	if u(o) <= u(l2) {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 0
c:
	T = *I(p.Add(a, u(l4)))
	j = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = T + e<<(uint(j)%32)
	q = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = q + l2<<(uint(j)%32)
	U = *I(p.Add(a, v(u(l4))+4))
	if l2 == (U-q)>>(uint(j)%32) {
		goto j
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	W = Fn65767(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = V + W
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = X + e
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = Y + e
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(d))+24)) = Z + e
	f = i(u(e+l2) >> 1)
	base.MemoryCopy(m, c, l4, i(44))
	if e == 0 {
		goto k
	}
	aa = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aa + e<<3
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ac = Fn65767(m, c)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = ab + ac
k:
	ad = *I(p.Add(a, v(u(l4))+36))
	if ad == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	if u(r) < u(e) {
		goto l
	}
	if u(r) <= u(f) {
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
d:
	af = *I(p.Add(a, u(l4)))
	k = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = af + e<<(uint(k)%32)
	s = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = s + f<<(uint(k)%32)
	ag = *I(p.Add(a, v(u(l4))+4))
	if f == (ag-s)>>(uint(k)%32) {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	ai = Fn65767(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ah + ai
n:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = aj + e
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = ak + e
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = al + e
	base.MemoryCopy(m, b, l4, i(44))
	if f == 0 {
		goto o
	}
	am = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = am + f<<3
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	ao = Fn65767(m, b)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = an + ao
o:
	ap = *I(p.Add(a, v(u(l4))+36))
	if ap == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4)))
	if u(t) < u(f) {
		goto p
	}
	if u(t) <= u(l2) {
		goto q
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
e:
	ar = *I(p.Add(a, u(l4)))
	l = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = ar + f<<(uint(l)%32)
	w = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = w + l2<<(uint(l)%32)
	as = *I(p.Add(a, v(u(l4))+4))
	if l2 == (as-w)>>(uint(l)%32) {
		goto r
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	au = Fn65767(m, b)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = at + au
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = av + f
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, v(u(b))+20)) = aw + f
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, v(u(b))+24)) = ax + f
	x = Fn65783(m, d, l3)
	a = m.M
	y = Fn65783(m, c, l3)
	a = m.M
	z = Fn65783(m, b, l3)
	a = m.M
	if 4294967176 < u(x) {
		goto a
	}
	if 4294967176 < u(y) {
		goto a
	}
	if 4294967176 < u(z) {
		goto a
	}
	if u(x) <= u(z+y) {
		goto a
	}
	if u(f-e) < 300 {
		goto b
	}
	A = l3 + 2584
	B = l3 + 2540
	C = l3 + 2496
	ay = *I(p.Add(a, v(u(l0))+4))
	h = e
	D = ay
s:
	if 195 < u(D) {
		goto b
	}
	Fn65766(m, C, l4, h, f)
	a = m.M
	g = i(u(h+f) >> 1)
	Fn65766(m, B, l4, h, g)
	a = m.M
	Fn65766(m, A, l4, g, f)
	a = m.M
	E = Fn65783(m, C, l3)
	a = m.M
	F = Fn65783(m, B, l3)
	a = m.M
	G = Fn65783(m, A, l3)
	a = m.M
	if 4294967176 < u(E) {
		goto b
	}
	if 4294967176 < u(F) {
		goto b
	}
	if 4294967176 < u(G) {
		goto b
	}
	if u(E) <= u(G+F) {
		goto b
	}
	Fn65764(m, l0, h, g, l3, l4)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+4))
	J = H + 1
	*I(p.Add(a, v(u(l0))+4)) = J
	az = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az+H<<2)), 0, 4))) = g
	if 299 < u(f-g) {
		h = g
		D = J
		goto s
	}
b:
	K = *I(p.Add(a, v(u(l0))+4))
	L = K + 1
	*I(p.Add(a, v(u(l0))+4)) = L
	aA = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+K<<2)), 0, 4))) = f
	if 299 < u(l2-f) {
		e = f
		n = L
		goto f
	}
a:
	return
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, v(u(d))+40)) = S - e
	goto c
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+40)) = ae - e
	goto d
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, v(u(b))+40)) = aq - f
	goto e
}
func Fn65979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, l, n, d, o, q, e, r, c, s, f, t, w, x, y i
	var b, z j
	if l1 == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 29880, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30116, 4))) = base.B2i32(g != h+l)
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 29868, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 29936, 8))) = b
	*I(p.Add(a, v(u(l0))+v(k[75]))) = 201326604
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30112, 4))) = n
	*J(p.Add(a, v(u(l0))+v(k[76]))) = b
	d = 1
	*I(p.Add(a, v(u(l0))+v(k[77]))) = d
	*J(p.Add(a, v(u(l0))+v(k[78]))) = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[79]))), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[80]))), 0, 8))) = b
	z = *J(p.Add(a, base.MemoryEA(m, 0, 14731172, 8)))
	*J(p.Add(a, v(u(l0))+v(k[81]))) = z
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14731180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[82]))), 0, 4))) = o
	*I(p.Add(a, u(l0))) = l0 + 16
	*I(p.Add(a, v(u(l0))+4)) = l0 + 6176
	*I(p.Add(a, v(u(l0))+8)) = l0 + 4120
	*I(p.Add(a, v(u(l0))+12)) = l0 + 10280
	q = *I(p.Add(a, v(u(l0))+v(k[83])))
	if q != 0 {
		e = d
	} else {
		e = 5
	}
	*I(p.Add(a, v(u(l0))+v(k[84]))) = e
	if l1 == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 27304, 4)))
		*I(p.Add(a, v(u(l0))+v(k[85]))) = r
		c = *I(p.Add(a, v(u(l1))+4))
		*I(p.Add(a, v(u(l0))+v(k[79]))) = c
		*I(p.Add(a, v(u(l0))+v(k[86]))) = c
		s = *I(p.Add(a, v(u(l1))+8))
		f = c + s
		*I(p.Add(a, v(u(l0))+v(k[87]))) = f
		*I(p.Add(a, v(u(l0))+v(k[88]))) = f
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 27308, 4)))
		if t == 0 {
			*J(p.Add(a, v(u(l0))+v(k[76]))) = 0
		} else {
			*J(p.Add(a, v(u(l0))+v(k[76]))) = 4294967297
			w = *I(p.Add(a, v(u(l1))+v(k[89])))
			*I(p.Add(a, v(u(l0))+v(k[81]))) = w
			x = *I(p.Add(a, v(u(l1))+v(k[81])))
			*I(p.Add(a, v(u(l0))+v(k[90]))) = x
			*I(p.Add(a, v(u(l0))+12)) = l1 + 10276
			*I(p.Add(a, v(u(l0))+8)) = l1 + 4116
			*I(p.Add(a, v(u(l0))+4)) = l1 + 6172
			*I(p.Add(a, u(l0))) = l1 + 12
			y = *I(p.Add(a, v(u(l1))+v(k[90])))
			*I(p.Add(a, v(u(l0))+v(k[82]))) = y
		}
	}
	return
}
func Fn66292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, h, j, k, C, D, l, n, o, q, E, F, r, s, t i
	var g, c, G, H, J, K, w, L, d, N, x, e, y, O, P, f i
	_, _ = H, O
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < z {
		goto c
	}
	A = *I(p.Add(a, u(l3)))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(h)
	*I(p.Add(a, v(u(l3))+4)) = h
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k-l1+C < l2 {
		r = k
		goto e
	}
	D = *I(p.Add(a, v(u(l3))+4))
	l = i(*S(p.Add(a, v(u(l3))+11)))
	if l < 0 {
		goto f
	}
	n = l
g:
	o = 50000000
	if l2 < o {
		goto h
	}
	q = o
i:
	Fn7952(m, l3, n+q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+4))
	r = F
e:
	s = l1
	t = l2
	g = r - l1 + 16
j:
	c = 0
	G = *I(p.Add(a, v(u(l0))+8))
	if G == c {
		f = c
		goto b
	}
	H = Fn7953(m, l3, s, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+16))
	if K < 17 {
		f = c
		goto b
	}
	w = Fn66288(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		f = c
		goto b
	}
	d = t - g
	N = *I(p.Add(a, v(u(l0))+4))
	x = 16
	e = w + x
	y = N - e + x
	if y < d {
		s = e
		t = d
		g = y
		goto j
	}
	O = Fn7953(m, l3, e, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = e + d
b:
	return f
c:
	j = 0
	*B(p.Add(a, v(u(l3))+11)) = b(j)
	*B(p.Add(a, u(l3))) = b(j)
	goto d
f:
	n = D
	goto g
h:
	q = l2
	goto i
a:
	return 0
}
func Fn66315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, A, C, D, h, j, c, E, r, s, k, t, w, d, l i
	var F, G, H, n, o, e, J, x, y, q, z i
	f = l0 << 3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	A = *I(p.Add(a, u(l2)))
	if u(g) < u(A) {
		h = g
		goto b
	}
	C = Fn66231(m, l2, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
b:
	if 128 <= u(f) {
		goto c
	}
	k = h
	t = f
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(t)
	w = 1
	d = k + w
	*I(p.Add(a, v(u(l2))+48)) = d
	l = l1<<(uint(w)%32) ^ l1>>31
	F = *I(p.Add(a, u(l2)))
	if u(d) < u(F) {
		n = d
		goto e
	}
	G = Fn66231(m, l2, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
e:
	if 128 <= u(l) {
		goto f
	}
	q = n
	z = l
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(z)
	*I(p.Add(a, v(u(l2))+48)) = q + 1
	return
a:
	return
c:
	j = h
	c = f
h:
	E = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(E)
	r = j + 1
	s = i(u(c) >> 7)
	if 16383 < u(c) {
		j = r
		c = s
		goto h
	}
	k = r
	t = s
	goto d
f:
	o = n
	e = l
i:
	J = e | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(J)
	x = o + 1
	y = i(u(e) >> 7)
	if 16383 < u(e) {
		o = x
		e = y
		goto i
	}
	q = x
	z = y
	goto g
}
func Fn66316(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var f, g, A, C, D, h, k, c, E, s, t, l, w, d, F, G i
	var H, n, o, J, x, q i
	var r, e, y, z j
	f = l0 << 3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	A = *I(p.Add(a, u(l2)))
	if u(g) < u(A) {
		h = g
		goto b
	}
	C = Fn66231(m, l2, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
b:
	if 128 <= u(f) {
		goto c
	}
	l = h
	w = f
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(w)
	d = l + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	r = l1<<1 ^ l1>>63
	F = *I(p.Add(a, u(l2)))
	if u(d) < u(F) {
		n = d
		goto e
	}
	G = Fn66231(m, l2, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
e:
	if 128 <= v(r) {
		goto f
	}
	q = n
	z = r
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(z)
	*I(p.Add(a, v(u(l2))+48)) = q + 1
	return
a:
	return
c:
	k = h
	c = f
h:
	E = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(E)
	s = k + 1
	t = i(u(c) >> 7)
	if 16383 < u(c) {
		k = s
		c = t
		goto h
	}
	l = s
	w = t
	goto d
f:
	o = n
	e = r
i:
	J = base.I32_wrap_i64(e) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(J)
	x = o + 1
	y = j(v(e) >> 7)
	if 16383 < v(e) {
		o = x
		e = y
		goto i
	}
	q = x
	z = y
	goto g
}
func Fn66401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, k, d, f, e, l, n, o, q, r, s, t, w i
	var x, g j
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = k + c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(c) < u(l0-d+1040) {
		goto c
	}
	f = 16
	e = l0 + f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d - e
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+4))
	x = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = x
	m.T0[n].(func(*base.Module, i, i))(m, l, b+f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	g = *J(p.Add(a, u(l1)))
	*J(p.Add(a, v(u(b))+24)) = g
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(b))+8)) = g
	m.T0[r].(func(*base.Module, i, i))(m, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	if c == 0 {
		goto d
	}
	t = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, d, t, c)
d:
	w = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = w + c
	goto a
b:
	return
}
func Fn66501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = 0
	c = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(i(1707250555))))
	if c == b {
		goto b
	}
	d = Fn66507(m, l0, 3, 14736576, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	m.T0[l2].(func(*base.Module, i))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(221))))
	if h == 94570706 {
	}
c:
	return
a:
	return
}
