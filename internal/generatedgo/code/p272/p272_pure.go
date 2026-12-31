package p272

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p271"
	"sync/atomic"
	p "unsafe"
)

func Fn103(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, w, h, x, y, e, z, k, A, B, f, l, n, o, C, b i
	var D, c, E, F, G, q, r, H, s i
	var t, K, g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 352, 4)))
	h = w + 1
	*I(p.Add(a, v(u(d))+352)) = h
	if u(h) < 3 {
		c = d
		goto b
	}
	t = 0
	if l0 == 0 {
		g = t
		goto d
	}
	x = *I(p.Add(a, u(l0)))
	if x != 0 {
		g = t
		goto d
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	g = K
d:
	if g&4096 == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+924))
	c = y
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 4)))
	if u(E) < 13 {
		s = 0
		goto f
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531756, 383, 298563)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	r = 0
	Fn863(m, l0, q, 312, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = q
f:
	return s
e:
	e = 0
	if l0 == e {
		f = e
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	if z != 0 {
		f = e
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+48))
	if k == 0 {
		goto g
	}
	A = Fn1287(m, k)
	a = m.M
	l = A
h:
	n = 0
	o = Fn1277(m, l, 47, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+924))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 284, 4)))
	if u(D) <= u(o) {
		c = b
		goto b
	}
	*I(p.Add(a, v(u(b))+284)) = o
	c = b
	goto b
c:
	l = f
	goto h
g:
	B = *I(p.Add(a, v(u(l0))+44))
	f = B
	goto c
a:
	return 0
}
func Fn204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, c, w, l, e, x, y, z, f, g, h, n, o, q i
	var r, s, j, d, A, C, D, E i
	k = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	*I(p.Add(a, v(u(b))+8)) = k
	c = Fn5602(m, l0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = -2
	e = Fn5602(m, l1, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c < 0 {
		d = l
		goto b
	}
	if e < 0 {
		d = l
		goto b
	}
	if c == e {
		goto d
	}
	d = c - e
b:
	A = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, A, 522226, 731)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, D, 522226, 732)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 16
		return d
	}
a:
	return 0
d:
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, v(u(b))+8))
	f = 0
	if c == f {
		j = f
		goto c
	}
	g = y
	h = z
	n = c
e:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o != q {
		goto f
	}
	r = 1
	s = n + -1
	if s != 0 {
		g = g + r
		h = h + r
		n = s
		goto e
	}
	j = f
c:
	d = j
	goto b
f:
	j = o - q
	goto c
}
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, g, d, h, j, k, l, n, o, q, r, s, t, w i
	var e i
	_ = w
	c = 0
	f = m.G0
	b = f - 800
	m.G0 = b
	if l0 == c {
		e = c
		goto a
	}
	if 32 < u(l2) {
		e = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		goto b
	}
	d = l0
c:
	if d == 0 {
		e = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 592, 4))) = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(b))+8)) = h
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, b+596, l1, l2)
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 2264, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 492, 4)))
	l = Fn9558(m, k)
	a = m.M
	if base.B2i32(l == 0) == 0 {
		e = c
		goto a
	}
	n = *I(p.Add(a, v(u(d))+2264))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = Fn3458(m, o, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(d))+2264))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 492, 4)))
	w = Fn9562(m, t)
	a = m.M
	e = base.B2i32(q != 0)
a:
	m.G0 = b + 800
	return e
b:
	d = 0
	goto c
e:
	return 0
}
func Fn337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, f, j, k, l, n, o, q, r, e, s, t, g, w i
	var c i
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		c = d
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != l1 {
		goto b
	}
	return 1
a:
	return c
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j != k {
		goto c
	}
	*I(p.Add(a, v(u(l0))+12)) = l1
	e = 1
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if f != s {
		goto e
	}
	g = 44
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, v(u(l0))+56)) = w
	c = e
	goto a
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	m.T0[l].(func(*base.Module, i))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+12)) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = q
		goto d
	}
g:
	return 0
e:
	t = *I(p.Add(a, v(u(b))+40))
	if f != t {
		c = e
		goto a
	}
	g = 40
	goto f
}
func Fn345(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, j, k, l, n, o, q, d, r, s, e, t, w i
	var x, y, z, A, f i
	_, _ = l, z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if g != 0 {
		f = 1
		goto b
	}
	b = Fn1259(m, 9376832)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = 1
	j = Fn1281(m, b, 117, c, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < j {
		goto d
	}
c:
	l = Fn1260(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531362, 5374, 234022)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 524295, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	return f
d:
	*I(p.Add(a, v(u(l0))+48)) = b
	s = *I(p.Add(a, v(u(l0))+44))
	e = Fn1283(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = e
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	x = *I(p.Add(a, v(u(l0))+2328))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, w, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = c
		goto b
	}
a:
	return 0
}
func Fn538(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, j, k, l, n, c, o, d, q, r, e, s, t i
	var w, x i
	b = Fn3731(m, 8, 531720, 4809)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	if g != 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+356))
	if h == 0 {
		goto d
	}
	j = Fn592(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
f:
	return b
c:
	return 0
a:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn3067(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn3085(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3734(m, b, 531720, 4830)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
g:
	d = Fn3066(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	if d == 0 {
		e = c
		goto e
	}
	Fn3085(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
b:
	e = 0
	goto e
d:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	c = Fn3080(m, l, 1005045, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, e, j, k, d, f, l, n, o, g i
	b = Fn3731(m, 40, 523650, 76)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = 0
	if l0 == c {
		d = c
		goto c
	}
	e = Fn3730(m, l0, 523650, 80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto c
	}
	Fn3734(m, b, 523650, 81)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	if l1 == 0 {
		g = c
		goto d
	}
	f = Fn3731(m, i(u(l0+7)>>3), 523650, 91)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto d
	}
	Fn3734(m, d, 523650, 93)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3734(m, b, 523650, 94)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = g
	return b
}
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, h, f, c, j, d, k, l, n, o, q, e i
	_ = l
	g = m.G0
	a = g - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	if l1 == 0 {
		goto b
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != 0 {
		goto b
	}
	f = -1
	c = Fn1123(m, a+12, 0, l2, f, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c < 1 {
		goto d
	}
	d = Fn3730(m, c, 530751, 65)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto c
	}
	*I(p.Add(b, v(u(a))+8)) = d
	l = Fn1123(m, a+12, a+8, l2, -1, l3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, u(l1))) = d
d:
	e = c
c:
	m.G0 = a + 16
	return e
b:
	o = Fn1123(m, a+12, l1, l2, -1, l3)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		e = o
		goto c
	}
a:
	return 0
}
func Fn1422(m *base.Module, l0 int32) {
	a := m.M
	var e, l, f, n, b, g, h, j, c, d, o, q, k i
	if l0 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+36)) = e + -1
	return
a:
	return
c:
	l = *I(p.Add(a, v(u(l0))+24))
	f = l + -1
	*I(p.Add(a, v(u(l0))+24)) = f
	n = *I(p.Add(a, v(u(l0))+20))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n+f<<2)), 0, 4)))
	g = *I(p.Add(a, v(u(l0))+32))
	if u(g) <= u(b) {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+12))
	j = b - g
	*I(p.Add(a, v(u(l0))+12)) = h + j
	c = j
	d = (h + -1) & 15
d:
	if c == 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 320, 4)))
	*I(p.Add(a, v(u(l0))+4)) = q
	k = 15
f:
	c = c + 1
	d = k
	goto d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 0
	*I(p.Add(a, v(u(l0))+32)) = b
	goto a
e:
	k = d + -1
	goto f
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, j, k, l, c, n, o, d, q, r, s, e, t, w i
	var x, y, z, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	b = Fn1722(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527284, 517, 389442)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 5, 524293, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*I(p.Add(a, v(u(b))+76)) = o & -61441
	if l2 == 28 {
		goto d
	}
	d = 4096
e:
	q = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, v(u(b))+76)) = q | d
	r = Fn1651(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	e = 1
	t = Fn1652(m, b, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = Fn3238(m, g, l2, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		f = e
		goto f
	}
b:
	Fn1721(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
f:
	return f
a:
	return 0
d:
	d = 0
	goto e
}
func Fn1825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, k, c, l, d, n, o, q i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531256, 230, 398901)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 37, 786690, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if h == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531256, 234, 398901)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 37, 110, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
d:
	d = Fn3747(m, l1, 531256, 238)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		return 0
	}
	o = *I(p.Add(a, v(u(l0))+32))
	Fn3734(m, o, 531256, 241)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = d
	return 1
}
func Fn1885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, j, k, d, l, n, o, q, r, s, t, e i
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	c = Fn1873(m, f, b+12, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	Fn1876(m, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 16
	return e
c:
	d = Fn1884(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	Fn1876(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = 0
		goto b
	}
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 1
e:
	if l0 == 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn2032(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = d
f:
	Fn1876(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = t
	e = d
	goto b
}
func Fn2070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, e, w, x, f, y, z, A, g, h, j, b, B, C, k, l i
	var n, c, D, E, o, q, r, d, F, G, s, H, J, K i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	if e != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531602, 951, 487671)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 786689, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
f:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if z != A {
		b = 0
		goto b
	}
	g = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if h == 0 {
		b = g
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if j == 0 {
		b = g
		goto b
	}
	b = base.B2i32(h == j)
b:
	if b == 0 {
		goto e
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if B != C {
		c = 0
		goto c
	}
	k = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l == 0 {
		c = k
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if n == 0 {
		c = k
		goto c
	}
	c = base.B2i32(l == n)
c:
	if c == 0 {
		goto e
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if D != E {
		d = 0
		goto d
	}
	o = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if q == 0 {
		d = o
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if r == 0 {
		d = o
		goto d
	}
	d = base.B2i32(q == r)
d:
	if d != 0 {
		goto g
	}
e:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531602, 956, 487671)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 16, 101, s, s)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return 0
	}
a:
	return 0
g:
	J = m.T0[e].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return J
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, l, c, n, o, q i
	if l0 == 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e != 407 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if h == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if j == 0 {
		goto c
	}
a:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn2573(m, 531602, 1384, 138507)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = 0
	Fn2574(m, 16, 786689, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return 0
c:
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
d:
	if l2 == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
e:
	if l3 == 0 {
		goto f
	}
	q = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
f:
	return 1
b:
	return 0
}
func Fn2165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.M
	var e, h, a, f, j, k, g, l, n, o, q, r, s, c i
	e = l5
	h = m.G0
	a = h - 64
	m.G0 = a
	base.MemoryCopy(m, a+16, i(9419600), i(33))
	f = 0
	j = Fn2614(m, l0, l1, f)
	d = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		c = f
		goto a
	}
	if l2 != 0 {
		goto c
	}
	c = 1
a:
	m.G0 = a + 64
	return c
b:
	return 0
c:
	if 255 < u(e) {
		c = f
		goto a
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 15, 1))) = b(e)
	g = 0
	*B(p.Add(d, v(u(a))+14)) = b(base.B2i32(l3 != g))
	l = Fn2615(m, l0, a+16, 32)
	d = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = g
		goto a
	}
	o = Fn2615(m, l0, a+14, 2)
	d = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		c = g
		goto a
	}
	r = Fn2615(m, l0, l4, e)
	d = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = base.B2i32(r != 0)
	goto a
}
func Fn2455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, d, b, c, j, l, n, o, q i
	_ = q
	if l0 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if e == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	h = Fn9564(m, g)
	a = m.M
	if base.B2i32(h == f) == 0 {
		goto a
	}
b:
	d = 0
	*I(p.Add(a, v(u(l0))+112)) = d
	b = *I(p.Add(a, v(u(l0))+104))
	c = *I(p.Add(a, v(u(l0))+108))
	if c == d {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = b
c:
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
d:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17636776, 4)))
	if j != l0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, k[0])) = l
e:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17636780, 4)))
	if n != l0 {
		goto f
	}
	*I(p.Add(a, k[1])) = b
f:
	if l1 != 0 {
		o = *I(p.Add(a, k[2]))
		q = Fn9562(m, o)
		a = m.M
	}
a:
	return
}
func Fn2719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	if l1 == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if c != 0 {
		goto a
	}
b:
	b = 0
d:
	return b
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if f != 0 {
		b = 1
		goto d
	}
	goto b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, h, o, d, q, e, r, j, s, f, t, k, w, l, x i
	var n, y, z, A, C, c i
	b = 0
	if l3 == b {
		e = b
		goto c
	}
	g = 58
	h = Fn9470(m, l3, g)
	a = m.M
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o == g {
		goto d
	}
	d = 0
e:
	if d != 0 {
		goto f
	}
	q = Fn9478(m, l3)
	a = m.M
	e = q
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	j = Fn3537(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j == 0 {
		c = b
		goto a
	}
	f = Fn3542(m, j, l3, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	if 8388607 < u(f) {
		c = b
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if u(k+-256) < 4294967041 {
		c = b
		goto a
	}
	if l0 != 0 {
		n = l0
		goto g
	}
	w = *I(p.Add(a, u(l5)))
	l = Fn2755(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l == 0 {
		c = b
		goto a
	}
	n = l
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 32, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 36, 4)))
	A = Fn4377(m, n, l2, k+f<<8, l4, l1, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = A
a:
	return c
f:
	e = d - l3
	goto c
d:
	d = h
	goto e
b:
	return 0
}
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, j, d, k, e, l, n, f, o, q, r, s, t, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 4096 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 525735, 234, 375876)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 151, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return -1
b:
	return c
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 525735, 239, 375876)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 150, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -2
	}
a:
	return 0
d:
	if l1 == 0 {
		goto e
	}
	if l3 == 0 {
		c = b
		goto b
	}
e:
	q = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i, i) i)(m, e, l1, l2, l3, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
}
func Fn3066(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, d, j, e, c, k, l, n, o, q, r, f, s, t i
	_ = l
	b = Fn3731(m, 8, 531621, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto b
	}
	e = 0
c:
	c = m.T0[h].(func(*base.Module, i) i)(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if c == 0 {
		goto d
	}
	l = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(i(1))))
	return b
a:
	return 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	e = j
	goto c
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	m.T0[n].(func(*base.Module, i))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531621, 31, 41871)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 524294, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn3734(m, b, 531621, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn3068(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, c, n, o i
	var d j
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = Fn3730(m, 8, 531621, 57)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, base.I32_wrap_i64(d), i(16), 4))), base.Ui32(i(1))))
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	c = m.T0[l].(func(*base.Module, i) i)(m, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = c
	if c == 0 {
		goto c
	}
	return b
a:
	return 0
b:
	return 0
c:
	Fn3067(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, G, h, w, x, H, e, j, f, y, q, l, k, b, J, z i
	var n, A, C, K, L, o, D, c, E, r, s, t, F, N, O, P i
	var d i
	g = 0
	G = m.G0
	h = G - 16
	m.G0 = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w == g {
		d = g
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	*I(p.Add(a, v(u(l0))+4)) = w + -1
	*I(p.Add(a, u(l0))) = x + 1
	if H != 2 {
		d = g
		goto a
	}
	e = h + 8
	j = *I(p.Add(a, v(u(l0))+4))
	if j != 0 {
		goto e
	}
	E = 0
f:
	if E == 0 {
		d = g
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if r == 0 {
		d = g
		goto a
	}
	s = 0
	t = *I(p.Add(a, v(u(h))+8))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if F < s {
		d = s
		goto a
	}
	if r == 1 {
		goto c
	}
	if F != 0 {
		goto c
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	if -1 < N {
		d = s
		goto a
	}
c:
	O = Fn1374(m, t, r, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	d = base.B2i32(O != 0)
a:
	m.G0 = h + 16
	return d
e:
	f = *I(p.Add(a, u(l0)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	q = j + -1
	*I(p.Add(a, v(u(l0))+4)) = q
	l = f + 1
	*I(p.Add(a, u(l0))) = l
	k = y & 255
	b = 0
	if y < b {
		goto h
	}
	if u(q) < u(k) {
		c = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = k
	*I(p.Add(a, u(l0))) = l + k
	J = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = J - k
d:
	c = 1
b:
	E = c
	goto f
h:
	switch k + -129 {
	case 0:
		goto i
	case 1:
	default:
		c = b
		goto b
	}
	if u(j) < 3 {
		c = b
		goto b
	}
	C = j + -3
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	o = K<<8 | L
	if u(C) < u(o) {
		c = b
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = C - o
	D = f + 3
	*I(p.Add(a, u(l0))) = D + o
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = o
	*I(p.Add(a, u(e))) = D
	goto d
i:
	if q == 0 {
		c = b
		goto b
	}
	z = j + -2
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if u(z) < u(n) {
		c = b
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = z - n
	A = f + 2
	*I(p.Add(a, u(l0))) = A + n
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = n
	*I(p.Add(a, u(e))) = A
	goto d
g:
	return 0
}
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, l, c, n, o, q, g, r, s, t, h, j, w, x, e i
	var y, d i
	f = 1
	if l1 == 0 {
		d = f
		goto a
	}
	if l2 == 0 {
		d = f
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k != 0 {
		goto c
	}
	h = 426
	j = 786691
d:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn2573(m, 526336, h, 291720)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = 0
	Fn2574(m, 36, j, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = e
a:
	return d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l == 0 {
		h = 431
		j = 142
		goto d
	}
	c = 0
e:
	if l2 == c {
		d = 1
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	q = base.I32_rem_u_s(c, o)
	g = n + q
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	t = r ^ s
	*B(p.Add(a, u(g))) = b(t)
	c = c + 1
	goto e
b:
	return 0
}
func Fn4522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, h, j, e, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, c i
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	g = Fn4523(m, l1, b+8, b+4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = Fn4559(m, j, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e < 1 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = Fn4136(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	t = *I(p.Add(a, v(u(b))+12))
	w = Fn5646(m, l0, o, r, s, t, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = 1
		goto b
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, y, 527326, 71)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *I(p.Add(a, v(u(b))+8))
	Fn1071(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn4536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, e, h, j, k, l, d, n, o, q, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 != 3 {
		c = -2
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if e == 0 {
		goto c
	}
	h = Fn4520(m, e, b+12, b+8, b+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527326, 431, 304881)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 4, 786691, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 672
	c = 1
	goto b
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	c = 2
	goto b
a:
	return 0
}
func Fn4876(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, h, j, k, e, l, n, f, c, o, q, r i
	b = Fn3731(m, 28, 531401, 25)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = Fn4025(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
	if d != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531401, 32, 443711)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 40, 524303, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, b, 531401, 33)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	return 0
a:
	return 0
d:
	if l0 != 0 {
		c = l0
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17638548, 4)))
	if f != 0 {
		c = f
		goto c
	}
	c = 9590304
c:
	*I(p.Add(a, u(b))) = c
	o = Fn3573(m, 11, b, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		return b
	}
	Fn4877(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var b, f, c, d, g, h, j, k, e, l, n, o, q, r, a i
	if l1 != 1 {
		a = 0
		goto b
	}
	switch l3 + -1 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	q = Fn4930(m, l0, l2, l3, l5, l6)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	a = base.B2i32(q != 0)
b:
	return a
c:
	n = Fn4932(m, l0, l2, 1, l5, l6)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return base.B2i32(n != 0)
d:
	b = Fn3578(m, 932611)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		c = b
		goto e
	}
	c = 302580
e:
	d = 1
	g = Fn4932(m, l0, c, d, l5, l6)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		a = d
		goto b
	}
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 529670, 68, 38161)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 11, 104, e, e)
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
}
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y i
	_, _, _, _, _, _ = d, g, k, o, s, x
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = l3
	d = Fn1302(m, l2, 172469, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		goto b
	}
	g = Fn1274(m, l2, 1543954, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l1)))
	k = Fn1037(m, l2, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == 0 {
		goto b
	}
	o = Fn1274(m, l2, 1553880, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r == 0 {
		goto c
	}
	s = Fn1274(m, l2, 1539663, 11)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+4))
	x = Fn1037(m, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return 1
a:
	return 0
}
func Fn5285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, c, k, f, e, l, n, o, d, g, q, h, r, s, t i
	var w, x, y i
	_, _ = s, w
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	c = 0
c:
	if l1 != 0 {
		goto d
	}
	f = -1
e:
	if f <= c {
		goto f
	}
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if c < 0 {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l <= c {
		d = 0
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+c<<2)), 0, 4)))
	d = o
a:
	g = Fn1024(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 5 {
		goto g
	}
	h = 0
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h<<3)), 9601012, 4)))
	s = Fn5291(m, 0, r, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
i:
	c = c + 1
	goto c
f:
	y = *I(p.Add(a, v(u(b))+12))
	m.G0 = b + 16
	return y
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = k
	goto e
j:
	w = Fn5300(m, 0, d, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto i
g:
	if g != 17 {
		goto j
	}
	h = 1
	goto h
b:
	return 0
}
func Fn5491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, o, q, r, s, j, k, b, e, t, w, x, y, l, n i
	var c, f, z, g i
	h = 0
	d = Fn5368(m, l0, l2, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d < 0 {
		b = h
		goto d
	}
	q = Fn5368(m, l0, l2, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	j = Fn5434(m, s, d)
	a = m.M
	if j != 0 {
		goto e
	}
	k = 0
f:
	b = k
d:
	e = Fn5368(m, l1, l2, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 0 {
		c = h
		goto g
	}
	w = Fn5368(m, l1, l2, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	l = Fn5434(m, y, e)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 0
i:
	c = n
g:
	if b|c != 0 {
		goto j
	}
	return 1
b:
	return 0
a:
	return 0
e:
	k = j + 8
	goto f
h:
	n = l + 8
	goto i
j:
	f = 0
	if b == f {
		g = f
		goto c
	}
	if c == 0 {
		g = f
		goto c
	}
	z = Fn1076(m, b, c)
	a = m.M
	g = base.B2i32(z == 0)
c:
	return g
}
func Fn6833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, d, k, g, l, n, o, q, r, s, t, w, x, e i
	var y, z, h, A, B, C, D, f i
	c = 0
	if l1 == c {
		f = c
		goto a
	}
	if l0 == 0 {
		f = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 + 8
	d = j + 8
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = 0
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = Fn1390(m, l, n)
	a = m.M
	if o != 0 {
		e = g
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = Fn1390(m, q, r)
	a = m.M
	if s != 0 {
		e = g
		goto b
	}
	if k == g {
		e = 1
		goto b
	}
	t = *I(p.Add(a, v(u(b))+4))
	w = *I(p.Add(a, v(u(d))+4))
	x = Fn1390(m, t, w)
	a = m.M
	e = base.B2i32(x == 0)
b:
	if e != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn2573(m, 527936, 159, 133685)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	h = 0
	Fn2574(m, 57, 203, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return 0
a:
	return f
e:
	B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(84), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < B) == 0 {
		f = c
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1721(m, C)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*I(p.Add(a, v(u(l0))+8)) = l1
		f = 1
		goto a
	}
c:
	return 0
}
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, c, a, f, d, g, h, j i
	if l0 != 0 {
		goto c
	}
	c = 0
d:
	if l1&7 == 0 {
		goto a
	}
	a = Fn3731(m, 76, 522599, 460)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		goto e
	}
	d = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 4))) = d
	*J(p.Add(b, v(u(a))+16)) = 962072676352
	*I(p.Add(b, u(a))) = c
	*I(p.Add(b, v(u(a))+8)) = l1
	*I(p.Add(b, v(u(a))+48)) = d
	*I(p.Add(b, v(u(a))+32)) = -1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 4))) = l3
	*J(p.Add(b, v(u(a))+40)) = -4294967294
	*I(p.Add(b, v(u(a))+36)) = base.B2i32(l3 == 4096)
e:
	g = Fn7069(m, a, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto f
	}
	return a
c:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = e
	goto d
a:
	return 0
b:
	return 0
f:
	Fn3734(m, a, 522599, 482)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7367(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, g, h, b i
	var e j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 65536
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if f == 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+88)) = 9223372034707292159
	e = 9223372032559808512
	*J(p.Add(a, v(u(l0))+80)) = e
	*J(p.Add(a, v(u(l0))+72)) = e
	d = *I(p.Add(a, v(u(c))+20))
	if d != 0 {
		*I(p.Add(a, v(u(l0))+72)) = d
		*I(p.Add(a, v(u(l0))+80)) = i(u(d) >> 1)
		return
	}
b:
	return
a:
	g = *I(p.Add(a, v(u(c))+20))
	if g != 0 {
		goto c
	}
	b = 2147483647
d:
	*I(p.Add(a, v(u(l0))+92)) = b
	*I(p.Add(a, v(u(l0))+88)) = b
	*J(p.Add(a, v(u(l0))+80)) = 0
	*I(p.Add(a, v(u(l0))+76)) = b
	*I(p.Add(a, v(u(l0))+72)) = b
	goto b
c:
	h = *I(p.Add(a, v(u(l0))+132))
	b = h
	goto d
}
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, j, b, k, e, l, f, n, g, o, q, r, s, t, w, x i
	var h, c i
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Fn1815(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = Fn7525(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 == 0 {
		h = e
		goto c
	}
	if u(l3) < u(e) {
		c = d
		goto b
	}
	if f == 0 {
		goto d
	}
	if l5 != f {
		c = d
		goto b
	}
d:
	g = 0
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+4))
	t = Fn1817(m, g, l4, l5, l1, b+12, o, q, l0+284, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t < 1 {
		c = g
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = x
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn7603(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, j, k, e, f, l, n, g, o, q i
	b = Fn3731(m, 532, 528272, 762)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		f = 0
		goto b
	}
	base.MemoryCopy(m, b, l0, i(532))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == c {
		e = c
		goto c
	}
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(80), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < j) == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+4))
	e = k
c:
	*I(p.Add(a, v(u(b))+4)) = e
	f = b
b:
	return f
d:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 528272, 770, 33722)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 786691, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn7602(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
}
func Fn7648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, j, k, l, n, o, q, r, s, t, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e&32 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 528226, 892, 292109)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 239, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	j = *I(p.Add(a, v(u(l0))+12))
	if j != 16384 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	k = Fn7649(m, l0, 0, l2, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
d:
	s = Fn7651(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
e:
	n = Fn7650(m, l0, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = b
		goto b
	}
	q = Fn7649(m, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn7800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, h, c, d, b, g, l, j, n, k, o i
	e = l0 + 32
	f = l0 + 128
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	if h != 0 {
		goto b
	}
	c = l1
	d = l2
	b = l3
c:
	if u(b) < 1073741824 {
		goto d
	}
	g = 1073741824
	l = i(*B(p.Add(a, v(u(l0))+80)))
	j = 1
	Fn3610(m, d, c, g, f, e, i(u(l)>>(uint(j)%32))&j)
	a = m.M
	c = c + g
	d = d + g
	b = b + -1073741824
	goto c
a:
	return 1
b:
	m.T0[h].(func(*base.Module, i, i, i, i, i))(m, l2, l1, l3, f, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	goto a
d:
	if b == 0 {
		goto a
	}
	n = i(*B(p.Add(a, v(u(l0))+80)))
	k = 1
	Fn3610(m, d, c, b, f, e, i(u(n)>>(uint(k)%32))&k)
	a = m.M
	goto a
e:
	return 0
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, f, aG, c, H, n, o, l, J, aH, w, d, aI, K, L, N i
	var O, P, Q, R, S, T, U, V, W, x, y, z, X, q, g, h i
	var r, Y, Z, aa, ab, ac, ad, aJ, aK, aL, A, ae, aM, af, aN, ag i
	var aO, aP, aQ, aR, ah, ai, aS, C, e, aT, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, D, E, F, av, s, j, k, t, aw, ax i
	var ay, az, aA, aB, aU, aV, aW, G, aC, aX, aD, aY, aE, aZ, a0, a1 i
	var a2, a3 i
	aF = m.G0
	f = aF - 16
	m.G0 = f
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aG
	c = l0 + 32
	H = l0 + 128
	n = l1
	o = l2
	l = l3
	for {
		if u(l) < 1073741824 {
			break
		}
		J = f + 12
		aH = m.G0
		w = 16
		d = aH - w
		m.G0 = d
		aI = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
		K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(K)
		L = i(*B(p.Add(a, v(u(c))+6)))
		*B(p.Add(a, v(u(d))+14)) = b(L)
		N = i(*B(p.Add(a, v(u(c))+5)))
		*B(p.Add(a, v(u(d))+13)) = b(N)
		O = i(*B(p.Add(a, v(u(c))+4)))
		*B(p.Add(a, v(u(d))+12)) = b(O)
		P = i(*B(p.Add(a, v(u(c))+3)))
		*B(p.Add(a, v(u(d))+11)) = b(P)
		Q = i(*B(p.Add(a, v(u(c))+2)))
		*B(p.Add(a, v(u(d))+10)) = b(Q)
		R = i(*B(p.Add(a, v(u(c))+1)))
		*B(p.Add(a, v(u(d))+9)) = b(R)
		S = i(*B(p.Add(a, u(c))))
		*B(p.Add(a, v(u(d))+8)) = b(S)
		T = 8
		U = 24
		V = O | N<<(uint(T)%32) | L<<(uint(w)%32) | K<<(uint(U)%32)
		*I(p.Add(a, v(u(d))+4)) = V
		W = S | R<<(uint(T)%32) | Q<<(uint(w)%32) | P<<(uint(U)%32)
		*I(p.Add(a, u(d))) = W
		x = o
		y = n
		z = 1073741824
		X = aI
		q = 0
		g = V
		h = W
		for {
			r = X & 7
			if z == 0 {
				break
			}
			if r != 0 {
				ab = q
				ac = g
				ad = h
			} else {
				Y = 1
				Fn3606(m, d, H, Y)
				a = m.M
				Z = *I(p.Add(a, u(d)))
				*I(p.Add(a, v(u(d))+8)) = Z
				aa = *I(p.Add(a, v(u(d))+4))
				*I(p.Add(a, v(u(d))+12)) = aa
				ab = q + Y
				ac = aa
				ad = Z
			}
			aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8+r)), 0, 1))))
			aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
			aL = aJ ^ aK
			*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aL)
			A = 1
			x = x + A
			y = y + A
			z = z + -1
			X = r + A
			q = ab
			g = ac
			h = ad
			continue
			break
		}
		if q == 0 {
		} else {
			*B(p.Add(a, v(u(c))+4)) = b(g)
			*B(p.Add(a, u(c))) = b(h)
			ae = 24
			aM = i(u(g) >> (uint(ae) % 32))
			*B(p.Add(a, v(u(c))+7)) = b(aM)
			af = 16
			aN = i(u(g) >> (uint(af) % 32))
			*B(p.Add(a, v(u(c))+6)) = b(aN)
			ag = 8
			aO = i(u(g) >> (uint(ag) % 32))
			*B(p.Add(a, v(u(c))+5)) = b(aO)
			aP = i(u(h) >> (uint(ae) % 32))
			*B(p.Add(a, v(u(c))+3)) = b(aP)
			aQ = i(u(h) >> (uint(af) % 32))
			*B(p.Add(a, v(u(c))+2)) = b(aQ)
			aR = i(u(h) >> (uint(ag) % 32))
			*B(p.Add(a, v(u(c))+1)) = b(aR)
		}
		*I(p.Add(a, u(J))) = r
		m.G0 = d + 16
		ah = 1073741824
		n = n + ah
		o = o + ah
		l = l + -1073741824
		continue
		break
	}
	if l == 0 {
	} else {
		ai = f + 12
		aS = m.G0
		C = 16
		e = aS - C
		m.G0 = e
		aT = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
		aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(aj)
		ak = i(*B(p.Add(a, v(u(c))+6)))
		*B(p.Add(a, v(u(e))+14)) = b(ak)
		al = i(*B(p.Add(a, v(u(c))+5)))
		*B(p.Add(a, v(u(e))+13)) = b(al)
		am = i(*B(p.Add(a, v(u(c))+4)))
		*B(p.Add(a, v(u(e))+12)) = b(am)
		an = i(*B(p.Add(a, v(u(c))+3)))
		*B(p.Add(a, v(u(e))+11)) = b(an)
		ao = i(*B(p.Add(a, v(u(c))+2)))
		*B(p.Add(a, v(u(e))+10)) = b(ao)
		ap = i(*B(p.Add(a, v(u(c))+1)))
		*B(p.Add(a, v(u(e))+9)) = b(ap)
		aq = i(*B(p.Add(a, u(c))))
		*B(p.Add(a, v(u(e))+8)) = b(aq)
		ar = 8
		as = 24
		at = am | al<<(uint(ar)%32) | ak<<(uint(C)%32) | aj<<(uint(as)%32)
		*I(p.Add(a, v(u(e))+4)) = at
		au = aq | ap<<(uint(ar)%32) | ao<<(uint(C)%32) | an<<(uint(as)%32)
		*I(p.Add(a, u(e))) = au
		D = o
		E = n
		F = l
		av = aT
		s = 0
		j = at
		k = au
		for {
			t = av & 7
			if F == 0 {
				break
			}
			if t != 0 {
				az = s
				aA = j
				aB = k
			} else {
				aw = 1
				Fn3606(m, e, H, aw)
				a = m.M
				ax = *I(p.Add(a, u(e)))
				*I(p.Add(a, v(u(e))+8)) = ax
				ay = *I(p.Add(a, v(u(e))+4))
				*I(p.Add(a, v(u(e))+12)) = ay
				az = s + aw
				aA = ay
				aB = ax
			}
			aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+8+t)), 0, 1))))
			aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
			aW = aU ^ aV
			*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aW)
			G = 1
			D = D + G
			E = E + G
			F = F + -1
			av = t + G
			s = az
			j = aA
			k = aB
			continue
			break
		}
		if s == 0 {
		} else {
			*B(p.Add(a, v(u(c))+4)) = b(j)
			*B(p.Add(a, u(c))) = b(k)
			aC = 24
			aX = i(u(j) >> (uint(aC) % 32))
			*B(p.Add(a, v(u(c))+7)) = b(aX)
			aD = 16
			aY = i(u(j) >> (uint(aD) % 32))
			*B(p.Add(a, v(u(c))+6)) = b(aY)
			aE = 8
			aZ = i(u(j) >> (uint(aE) % 32))
			*B(p.Add(a, v(u(c))+5)) = b(aZ)
			a0 = i(u(k) >> (uint(aC) % 32))
			*B(p.Add(a, v(u(c))+3)) = b(a0)
			a1 = i(u(k) >> (uint(aD) % 32))
			*B(p.Add(a, v(u(c))+2)) = b(a1)
			a2 = i(u(k) >> (uint(aE) % 32))
			*B(p.Add(a, v(u(c))+1)) = b(a2)
		}
		*I(p.Add(a, u(ai))) = t
		m.G0 = e + 16
	}
	a3 = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(l0))+108)) = a3
	m.G0 = f + 16
	return 1
}
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, g, h, e, j, d, k, l i
	a = l2
	if 10 < u(a) {
		goto c
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		d = l0
		goto a
	}
	if a == 0 {
		d = l0
		goto a
	}
	base.MemoryCopy(m, l0, l1, a)
	d = l0
a:
	k = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(d+a)), 0, 1))) = b(k)
	return l0
d:
	Fn9654(m)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if u(a+-2147483639) <= 2147483666 {
		goto d
	}
	f = 20
	if u(f) < u(a) {
		goto e
	}
	g = f
f:
	h = g | 7
	e = Fn9012(m, h+1)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if a == 0 {
		goto g
	}
	base.MemoryCopy(m, e, l1, a)
g:
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = h + -2147483647
	*I(p.Add(c, u(l0))) = e
	*I(p.Add(c, v(u(l0))+4)) = a
	d = e
	goto a
e:
	g = a
	goto f
b:
	return 0
}
func Fn8021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _ = h, q
	d = m.G0
	b = d - 16
	m.G0 = b
	c = l0 + 12
	Fn8039(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 1))))
	if f&1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+8))
	h = Fn8010(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
b:
	Fn8020(m, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	q = Fn8011(m, l0+8, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, v(u(l0))+84)) = s | 4
	Fn8006(m, l0+36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn8040(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 16
	return
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8040(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn8085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, e, f, l, n, o, c, s, q, t, w, r, x, g, h i
	var j i
	k = 0
	if l2 < 1 {
		j = k
		goto a
	}
	d = l1
	e = k
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(l) <= u(f) {
		goto c
	}
	n = l2 - e
	o = l - f
	if n < o {
		goto d
	}
	c = o
e:
	if c == 0 {
		q = f
		goto f
	}
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, d, f, c)
g:
	s = *I(p.Add(a, v(u(l0))+12))
	q = s
f:
	*I(p.Add(a, v(u(l0))+12)) = q + c
	g = c
h:
	h = g + e
	if h < l2 {
		d = d + g
		e = h
		goto b
	}
	j = h
a:
	return j
c:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	r = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	if r == -1 {
		j = e
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(r)
	g = 1
	goto h
d:
	c = n
	goto e
i:
	return 0
}
func Fn8605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, o, j, c, k, l, q, e, r, f, n, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, u(l1)))
	if l2 == 0 {
		c = b
		goto a
	}
	if b == d {
		c = b
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if o != 110 {
		c = b
		goto a
	}
	j = b + 1
	*I(p.Add(a, u(l1))) = j
	c = j
a:
	if d != c {
		goto c
	}
	k = 0
	g = k
	h = k
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	*I(p.Add(a, u(l0))) = g
	return
c:
	l = 0
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 9 < u(q+-48) {
		g = l
		h = l
		goto b
	}
	e = c
d:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 9 < u(r+-48) {
		n = e
		goto e
	}
	f = e + 1
	*I(p.Add(a, u(l1))) = f
	if f != d {
		e = f
		goto d
	}
	n = d
e:
	g = b
	h = n - b
	goto b
}
func Fn8614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, c, s, n, f, g, o, d, t, q, r, w, x, y i
	var z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4072) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	o = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + o
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	d = g + f
	t = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = z
	q = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9704192
	r = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(r))) = h(x)
	return q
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = n
	g = c
	goto c
a:
	return 0
}
func Fn8623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, c, t, n, f, g, o, d, q, r, s, w, x, y i
	var z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4072) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	o = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + o
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	d = g + f
	q = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = z
	r = d + q
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9696300
	s = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(s))) = h(x)
	return r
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
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = n
	g = c
	goto c
a:
	return 0
}
func Fn8654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, c, t, n, f, g, o, d, q, r, s, w, x, y i
	var z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4072) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	o = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + o
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	d = g + f
	q = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = z
	r = d + q
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9696300
	s = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(s))) = h(x)
	return r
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
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = n
	g = c
	goto c
a:
	return 0
}
func Fn8712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, c, s, n, f, g, o, d, t, q, r, w, x, y i
	var z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4072) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	o = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + o
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	d = g + f
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = z
	q = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9701792
	r = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(r))) = h(x)
	return q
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = n
	g = c
	goto c
a:
	return 0
}
func Fn8725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, c, s, n, f, g, o, d, t, q, r, w, x, y i
	var z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l+-4072) <= 4294963207 {
		goto b
	}
	f = l
	g = e
c:
	o = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + o
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	d = g + f
	t = 67
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = z
	q = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9700316
	r = d + 13
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	x = w&61440 | 1344
	*H(p.Add(a, u(r))) = h(x)
	return q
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[3]))) = c
	f = n
	g = c
	goto c
a:
	return 0
}
func Fn9004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, o, q, j, g, r, h, s, k, t, l, n, w i
	var x, y, b i
	d = l0
	e = l1
d:
	if e != 0 {
		goto e
	}
	return 0
a:
	return b
c:
	l = 0
	n = Fn8999(m, g, 9707264, 9707508, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if n == 0 {
		b = l
		goto a
	}
	x = Fn9005(m, n, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = x
	goto a
e:
	c = 0
	f = Fn8999(m, e, 9707264, 9707408, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f == 0 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if q&(j^-1) != 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if r != s {
		goto f
	}
	return 1
b:
	return 0
f:
	if j&1 == 0 {
		b = c
		goto a
	}
	k = Fn8999(m, g, 9707264, 9707408, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k != 0 {
		d = k
		e = h
		goto d
	}
	goto c
	goto c
}
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var g u
	a := m.M
	var Z, l, C, aa, D, ab, c, E, ac, F, G, t, ad, ae, af, ag i
	var w, ah, ai, n, H, K, aj, L, h, N, O, ak, al, am, an, x i
	var o, ao, e, ap, f, aq, ar, as, at, au, av, aw, ax, ay, d, P i
	var az, aA, y, aB, aC, aD, aE, z, aF, aG, q, Q, R, aH, aI, S i
	var T, aJ, aK, aL, aM, aN, V, aO, W, aP, r, aQ, aR, aS, A, s i
	var aT, X, aU, aV, Y, aW j
	_, _, _, _, _, _, _ = ah, ai, aF, aG, aI, aK, aR
	Z = m.G0
	l = Z - 16
	m.G0 = l
	if u(l0+-32) < 3 {
		goto h
	}
	C = -65
	if u(C) < u(l0+C) {
		goto i
	}
h:
	aa = m.G1
	D = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+D)), 0, 4))) = D
	A = -1
b:
	m.G0 = l + 16
	return A
i:
	if l0 == 6 {
		goto j
	}
	ab = m.G0
	c = ab - 48
	m.G0 = c
	if l1 == 0 {
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1 < u(E) {
		goto l
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = ac
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = E
	*I(p.Add(a, v(u(c))+40)) = n | 67108864
	aT = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, v(u(c))+24)) = aT
	if n&4 != 0 {
		goto m
	}
	H = 4179
n:
	*I(p.Add(a, v(u(c))+36)) = H
k:
	K = 0
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(17687992), 4))), base.Ui32(K), base.Ui32(i(1))))
	if aj != 0 {
		goto o
	}
	Fn9154(m, 313766)
	a = m.M
o:
	L = 28
	if u(l0+-32) < 3 {
		o = L
		goto a
	}
	if u(l0+-65) < 4294967232 {
		o = L
		goto a
	}
	Fn9501(m, 17688004)
	a = m.M
	h = l0 * 20
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 17688016, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 17688020, 4)))
	*I(p.Add(a, v(u(c))+16)) = O
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 17688024, 4)))
	*I(p.Add(a, v(u(c))+8)) = ak
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 17688028, 8)))
	*J(p.Add(a, u(c))) = X
	if l1 == 0 {
		goto p
	}
	s = h + i(k[6])
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = al
	am = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = am
	an = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = an
	aU = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 8))) = aU
p:
	Fn9502(m, 17688004)
	a = m.M
	x = 0
	if l2 == x {
		o = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = O
	*I(p.Add(a, u(l2))) = N
	*J(p.Add(a, v(u(l2))+4)) = X
	o = x
a:
	ao = Fn9338(m, o)
	a = m.M
	m.G0 = c + 48
	A = ao
	goto b
j:
	e = l + 8
	ap = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ap+376)), 0, 4)))
	if e == 0 {
		goto q
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aq)
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 109, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(ar)
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 110, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(as)
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(at)
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(au)
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 113, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(av)
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 114, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(aw)
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 115, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(ax)
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 8))) = -1
	Fn9501(m, 17643176)
	a = m.M
	ay = m.G0
	d = ay - 48
	m.G0 = d
	if l1 == 0 {
		goto r
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 1 < u(P) {
		goto s
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = az
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = P
	*I(p.Add(a, v(u(d))+40)) = q | 67108864
	aV = *J(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, v(u(d))+24)) = aV
	if q&4 != 0 {
		goto t
	}
	Q = 4179
u:
	*I(p.Add(a, v(u(d))+36)) = Q
r:
	R = 0
	aH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, R, i(17687992), 4))), base.Ui32(R), base.Ui32(i(1))))
	if aH != 0 {
		goto v
	}
	Fn9154(m, 313766)
	a = m.M
v:
	Fn9501(m, 17688004)
	a = m.M
	aI = 120
	S = *I(p.Add(a, base.MemoryEA(m, 120, 17688016, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = S
	T = *I(p.Add(a, base.MemoryEA(m, 120, 17688020, 4)))
	*I(p.Add(a, v(u(d))+16)) = T
	aJ = *I(p.Add(a, base.MemoryEA(m, 120, 17688024, 4)))
	*I(p.Add(a, v(u(d))+8)) = aJ
	Y = *J(p.Add(a, base.MemoryEA(m, 120, 17688028, 8)))
	*J(p.Add(a, u(d))) = Y
	if l1 == 0 {
		goto w
	}
	aK = 17688136
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, 17688136, 0, 4))) = aL
	aM = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, base.MemoryEA(m, 17688136, 4, 4))) = aM
	aN = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, base.MemoryEA(m, 17688136, 8, 4))) = aN
	aW = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, base.MemoryEA(m, 17688136, 12, 8))) = aW
w:
	Fn9502(m, 17688004)
	a = m.M
	V = 0
	if l2 == V {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = T
	*I(p.Add(a, u(l2))) = S
	*J(p.Add(a, v(u(l2))+4)) = Y
x:
	aO = Fn9338(m, V)
	a = m.M
	m.G0 = d + 48
	W = 17643176
	aP = *I(p.Add(a, base.MemoryEA(m, 17643176, 0, 4)))
	if -1 < aP {
		goto e
	}
y:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, k[5]))
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), base.Ui32(r), base.Ui32(r+2147483647)))
	if r != aQ {
		goto y
	}
	if r == -2147483647 {
		goto e
	}
	aR = Fn9368(m, W, 1)
	a = m.M
e:
	Fn9333(m, l+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto z
	}
	A = aO
	goto b
l:
	F = l0 + -1
	G = i(u(F)>>3) & 536870908
A:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[7]))), 0, 4)))
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G+17687984, i(0), 4))), base.Ui32(t), base.Ui32(i(j(t)|j(i(1)<<(uint(F)%32))))))
	if t != ad {
		goto A
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643456, 1))))
	if ae != 0 {
		goto f
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 17687996, 1))))
	if af&1 != 0 {
		goto f
	}
	ag = 1
	*B(p.Add(a, k[4])) = b(ag)
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if w&268435456 != 0 {
		n = w
		goto c
	}
	ah = base.AtomicFence(m)
	*I(p.Add(a, base.MemoryEA(m, 0, 17688000, 4))) = 1
	ai = base.AtomicFence(m)
	n = w
	goto c
m:
	H = 4178
	goto n
s:
	aA = 17687984
B:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, 17687984, 0, 4)))
	aB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aA, i(0), 4))), base.Ui32(y), base.Ui32(y|32)))
	if y != aB {
		goto B
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643456, 1))))
	if aC != 0 {
		goto g
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, 0, 17687996, 1))))
	if aD&1 != 0 {
		goto g
	}
	aE = 1
	*B(p.Add(a, k[4])) = b(aE)
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if z&268435456 != 0 {
		q = z
		goto d
	}
	aF = base.AtomicFence(m)
	*I(p.Add(a, base.MemoryEA(m, 0, 17688000, 4))) = 1
	aG = base.AtomicFence(m)
	q = z
	goto d
t:
	Q = 4178
	goto u
z:
	return 0
}
func Fn9500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, f, g, d, o, e, q, r, h, j, s, k i
	l = m.G0
	c = l - 32
	m.G0 = c
	if u(l1) < 3 {
		goto b
	}
	n = m.G1
	f = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 4))) = f
c:
	k = -1
d:
	m.G0 = c + 32
	return k
b:
	g = Fn9150(m, c+8)
	a = m.M
	if g != 0 {
		j = g
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	o = i(u(d&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 29, 1))) = b(o)
	e = 1
	q = i(u(d)>>(uint(e)%32)) & e
	*B(p.Add(a, v(u(c))+28)) = b(q)
	r = i(u(d)>>3) & e
	*B(p.Add(a, v(u(c))+27)) = b(r)
	h = Fn9151(m, c+8)
	a = m.M
	if h != 0 {
		j = h
		goto a
	}
	k = 0
	goto d
a:
	s = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4))) = j
	goto c
}
func Fn9539(m *base.Module, l0 int32, l1 int32) int32 {
	var s u
	a := m.M
	var t, f, w, x, g, h, b, j, y, z, l, n, o, c, A, q i
	var d, r, e, B, C i
	_, _ = x, C
	t = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	if w != 0 {
		goto b
	}
	*I(p.Add(a, v(u(f))+68)) = 17691456
b:
	x = Fn9563(m, 17691968, 0)
	a = m.M
	if l1 != 0 {
		goto c
	}
	g = 4190
d:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17692000, 4)))
	b = h
e:
	j = b << 2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 17692016, 4)))
	if y != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[8]))), 0, 4))) = g
	z = 0
	*I(p.Add(a, k[9])) = b
	n = z
g:
	o = 17691968
h:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17691968, 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 17691968, 4, 4)))
	q = 0
	d = c & 2147483647
	if d == 1 {
		goto i
	}
	r = c + -1
j:
	if d == 2147483647 {
		goto k
	}
	e = r
l:
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(c), base.Ui32(e)))
	if c != B {
		goto h
	}
	if e != 0 {
		goto a
	}
	if A != 0 {
		goto m
	}
	if -1 < c {
		goto a
	}
m:
	C = Fn9368(m, o, d)
	a = m.M
a:
	return n
c:
	g = l1
	goto d
n:
	n = 6
	goto g
f:
	l = (b + 1) & 127
	if l != h {
		b = l
		goto e
	}
	goto n
i:
	r = q
	goto j
k:
	e = q
	goto l
}
func Fn9883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, k, t, l j
	var d, w, n, x, e, y, o, z, q, A, f, r, C, D, s i
	c = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	w = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	x = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(x)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		o = e
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	z = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = A
	*I(p.Add(a, v(u(q))+8)) = l0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	r = 0
	*I(p.Add(a, v(u(l0))+112)) = r
	*I(p.Add(a, v(u(l0))+120)) = l1
	C = 8
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	*I(p.Add(a, u(l0))) = 9918340
	*B(p.Add(a, v(u(l0))+104)) = b(r)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(D)
	t = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	l = t * 21
	if base.I32_wrap_i64(j(v(l)>>32)) != 0 {
		s = -1
	} else {
		s = base.I32_wrap_i64(l)
	}
	*I(p.Add(a, v(u(l0))+80)) = s
	return l0
}
func Fn9919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, c, k, l, n, o, g, q, r, s, t, w, x, y, d i
	var e, z, h i
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = Fn17312(m, l, l1, c+15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	d = l0 + 105
	e = 1
b:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	h = e
d:
	m.G0 = c + 16
	return h
c:
	g = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	if r != 1 {
		h = f
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	t = Fn17312(m, s, l1, c+15)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	d = l0 + 105
	e = 1
	goto b
a:
	return 0
e:
	x = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	d = y + 106
	e = 0
	goto b
}
func Fn9946(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, l, n, h, o, q, r, s, t, w, j, x, y i
	var z, c, A, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	e = 1
	f = l0 + d>>(uint(e)%32) + 168
	g = *I(p.Add(a, v(u(l0))+176))
	if d&e == 0 {
		h = g
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l+g)), 0, 4)))
		h = n
	}
	o = m.T0[h].(func(*base.Module, i) i)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		if o == 0 {
			c = 1
		} else {
			x = *I(p.Add(a, v(u(l0))+116))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
			c = z
		}
		A = c & 1
		*B(p.Add(a, v(u(l0))+106)) = b(A)
		k = c
	} else {
		j = 1
		*B(p.Add(a, v(u(l0))+106)) = b(j)
		k = j
	}
	return k & 1
}
func Fn10022(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, k, d, g, l, n, o, q, c, h, r, s, e, t, w i
	var x i
	_ = o
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if j != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(l0))+28)) = f
	*B(p.Add(a, v(u(l0))+32)) = b(f)
	k = *I(p.Add(a, v(u(l0))+16))
	Fn9058(m, k)
	a = m.M
	*J(p.Add(a, v(u(l0))+16)) = 0
c:
	d = *I(p.Add(a, v(u(l0))+12))
	g = 0
	*I(p.Add(a, v(u(l0))+12)) = g
	if d == g {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	c = *I(p.Add(a, v(u(l0))+8))
	h = 0
	*I(p.Add(a, v(u(l0))+8)) = h
	if c == h {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if r != 1 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(c))+4)))
	if s&1 != 0 {
		goto a
	}
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn10086(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, l, e, f, c, n, o, q, r, s, g, t, w, x, y i
	var h, z, d j
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(k)
	l = m.G1
	e = l0 + 164
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q != 0 {
		goto e
	}
	h = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if s != 0 {
		d = h
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g != 1 {
		d = h
		goto a
	}
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if x != 3 {
		e = f
		goto b
	}
	y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	return 0
a:
	return d
c:
	z = j(*B(p.Add(a, v(u(l0))+106)))
	d = z ^ 1
	goto a
d:
	return 0
}
func Fn10088(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, k, d, e, c, l, n, o, q, r, s, t, w, x, y, f i
	var g j
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(h)
	k = m.G1
	d = l0 + 164
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c != 0 {
		goto c
	}
	return 0
a:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	return g
d:
	y = i(*B(p.Add(a, v(u(l0))+105)))
	f = y
	g = 0
	goto a
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 156, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	if o != 0 {
		f = 0
		g = 1
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if r != 1 {
		goto f
	}
	s = 1
	*B(p.Add(a, v(u(l0))+106)) = b(s)
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8964, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4)))
	if x != 3 {
		d = e
		goto b
	}
	goto d
e:
	return 0
}
func Fn10098(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, h, k, l, c, n, o, q, r, s, t, e, w, x i
	var y i
	var z, A, C, D j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = j(-9223372036854775807 - 1)
	f = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 4)))
	m.T0[h].(func(*base.Module, i))(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(n)
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 188, 4)))
	z = m.T0[q].(func(*base.Module, i) j)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = 0
	A = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = z | A
	s = i(*B(p.Add(a, v(u(l0))+132)))
	if s != 1 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 4)))
	C = m.T0[x].(func(*base.Module, i) j)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	D = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = C | D
b:
	return
a:
	return
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var j, k, l, n, o, c, q, r, s, t, w, x, y, z, A, e i
	var B, C, D, E, g, F, G i
	var h, b f
	var H d
	_, _ = l, y
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 668, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = f(0)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 9 {
		b = h
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 668, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 116, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 9 {
		b = h
		goto b
	}
	g = Fn12029(m, l0, l1, l3, l2, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	return f(1)
a:
	return f(0)
b:
	return b
c:
	H = Fn9884(m, l1, l0, g, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = base.F32_demote_f64(H)
	goto b
}
func Fn10350(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10376(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10383(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10392(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10397(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10402(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10411(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10416(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10438(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10461(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10532(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn10533(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9758276
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+268)) = c
		*B(p.Add(a, v(u(l0))+272)) = b(c)
		g = *I(p.Add(a, v(u(l0))+256))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+256)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+252)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+248)) = d
		*B(p.Add(a, v(u(l0))+252)) = b(d)
		j = *I(p.Add(a, v(u(l0))+236))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+236)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn10632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, j, k, l, n, f, e, g, o, q, r, s, t, w i
	var c i
	_ = o
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if j != 0 {
		c = d
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if k&1 == 0 {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 168, 4)))
	if l0 == n {
		c = d
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	switch f {
	case 0:
		c = f
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	Fn52178(m, 1048, 0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	c = 6
a:
	m.G0 = b + 32
	return c
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = r
	Fn52178(m, 1048, 0, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto e
c:
	e = 0
	g = 1
	o = Fn10626(m, l0, g, l1, g, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = e
		goto a
	}
b:
	return 0
}
func Fn10669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var j, l, d, c, x, y, e, n, o, f, g, q, r, s, h, z i
	var t, A, w, C i
	j = l7
	l = l8
	d = l9
	c = Fn10623(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 146, 1))) = b(l)
	*B(p.Add(a, v(u(c))+145)) = b(j)
	*B(p.Add(a, v(u(c))+144)) = b(d)
	*I(p.Add(a, u(c))) = 9766520
	if l == 0 {
	} else {
		x = *I(p.Add(a, v(u(c))+100))
		*I(p.Add(a, v(u(c))+100)) = x | 64
	}
	if d == 0 {
	} else {
		y = *I(p.Add(a, v(u(c))+100))
		*I(p.Add(a, v(u(c))+100)) = y | 32
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 147, 1))) = b(e)
	*I(p.Add(a, u(c))) = 9767732
	n = l2 - base.B2i32(j != e) - base.B2i32(l2 != e)&(d^1)
	o = 65
	if u(n) < u(o) {
		f = n
	} else {
		f = o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = f
	g = i(*B(p.Add(a, v(u(c))+145)))
	q = 9
	r = base.I32_div_u_s(g, q)
	s = -9
	h = 2
	z = *I(p.Add(a, base.MemoryEA(m, v(u((r*s+g)<<(uint(h)%32)+i(k[10]))), 0, 4)))
	t = f - g
	A = base.I32_div_s(base.I32_extend16_s(t), q)
	w = base.I32_extend16_s(A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u((w*s+t)<<(uint(h)%32)+i(k[10]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = z + C + (w+r)<<(uint(h)%32)
	return c
}
func Fn11122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, c, j, k, l, e, f, n, g, o, q, r i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(h)
	d = *I(p.Add(a, v(u(l0))+228))
	switch d + -8 {
	case 0, 6:
		e = 1
		goto a
	case 1, 2, 3, 4, 5, 8, 9:
		goto b
	case 7:
		goto c
	case 10, 11:
		goto d
	default:
	}
	if d == 246 {
		goto e
	}
b:
	e = 0
a:
	return e
e:
	f = *I(p.Add(a, v(u(l0))+96))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	g = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))))
	q = f - base.B2i32(n != g) - base.B2i32(f != g)&(o^1)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(q)
	r = *I(p.Add(a, v(u(l0))+232))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(r)
	return 3
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(l)
	return 2
c:
	c = *I(p.Add(a, v(u(l0))+96))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(c)
	j = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(j)
	k = i(u(c) >> 8)
	*B(p.Add(a, v(u(l1))+2)) = b(k)
	return 4
}
func Fn11640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, b, j, k, l, n, c, o, q, r, d, s, t, w i
	var x, y, z, e, A, C, D, E, F i
	_, _, _, _, _ = f, o, x, C, E
	f = Fn9813(m, l2, 40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if n != 0 {
		goto b
	}
	c = 1518877
c:
	o = Fn28764(m, l2, c, 12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 220, 4)))
	m.T0[t].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9813(m, l2, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+188))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 14770912, 4)))
	A = Fn9478(m, e)
	a = m.M
	C = Fn28764(m, l2, e, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9813(m, l2, 41)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
b:
	c = 1518864
	goto c
}
func Fn11904(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+208)) = c
		*B(p.Add(a, v(u(l0))+212)) = b(c)
		g = *I(p.Add(a, v(u(l0))+196))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+196)) = 0
	}
	*I(p.Add(a, u(l0))) = 9796956
	h = i(*B(p.Add(a, v(u(l0))+184)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+180)) = d
		*B(p.Add(a, v(u(l0))+184)) = b(d)
		j = *I(p.Add(a, v(u(l0))+168))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+168)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn11905(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+208)) = c
		*B(p.Add(a, v(u(l0))+212)) = b(c)
		g = *I(p.Add(a, v(u(l0))+196))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+196)) = 0
	}
	*I(p.Add(a, u(l0))) = 9796956
	h = i(*B(p.Add(a, v(u(l0))+184)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+180)) = d
		*B(p.Add(a, v(u(l0))+184)) = b(d)
		j = *I(p.Add(a, v(u(l0))+168))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+168)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn12095(m *base.Module, l0 int32) {
	a := m.M
	var z, g, A, C, D, E, h, j, k, l, n, F, c, G, o, H i
	var d, q, r, e, s, t, w, f, x, y i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 208, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return
	}
	h = *I(p.Add(a, v(u(l0))+116))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 107, 1))))
	l = *I(p.Add(a, u(h)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 107, 1))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if F == 2 {
		c = k | n
	} else {
		c = k & n
	}
	*B(p.Add(a, v(u(l0))+107)) = b(c)
	G = i(*B(p.Add(a, v(u(j))+104)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	H = i(*B(p.Add(a, v(u(l))+104)))
	d = o + H
	q = 30
	if u(d) < u(q) {
		r = d
	} else {
		r = q
	}
	*B(p.Add(a, v(u(l0))+104)) = b(r)
	e = o + (D + G)
	s = 65
	if u(e) < u(s) {
		t = e
	} else {
		t = s
	}
	w = 0
	f = 1
	x = t + base.B2i32(e != w)&(c^f) + base.B2i32(d != w)
	if u(f) < u(x) {
		y = x
	} else {
		y = f
	}
	*I(p.Add(a, v(u(l0))+80)) = y
	return
}
func Fn12096(m *base.Module, l0 int32) {
	a := m.M
	var h, c, t, d, w, x, j, k, y, z, A, C, D, E, e, l i
	var F, G, H, J, n, f, o, q, K, g, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	d = *I(p.Add(a, u(h)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 107, 1))))
	x = t | w
	*B(p.Add(a, v(u(l0))+107)) = b(x)
	j = i(*B(p.Add(a, v(u(d))+104)))
	k = i(*B(p.Add(a, v(u(c))+104)))
	if k != 31 {
		e = d
		l = k
		goto b
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 208, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	e = E
	l = A
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 208, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j&255 == 31 {
		goto c
	}
	n = j
d:
	f = H - n&255 + l
	o = 21
	if u(f) < u(o) {
		goto e
	}
	q = o
f:
	K = i(*B(p.Add(a, v(u(l0))+107)))
	g = 1
	r = q + base.B2i32(f != 0)&(K^g)
	if u(g) < u(r) {
		goto g
	}
	s = g
h:
	*I(p.Add(a, v(u(l0))+80)) = s
	return
a:
	return
c:
	n = 0
	goto d
e:
	q = f
	goto f
g:
	s = r
	goto h
}
func Fn12113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, c, q, g, r, s, d, t, w, x, h, y, z, k, e i
	var A, l, C, D, n i
	var E j
	f = 0
	o = m.G0
	c = o - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(f)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 152, 4)))
	d = m.T0[s].(func(*base.Module, i, i) i)(m, g, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	w = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		n = f
	} else {
		if l1 == d {
		} else {
			E = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = E
			y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = y
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(z)
			k = 20
			e = k
			for {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4))) = A
				l = e + 4
				if l != 56 {
					e = l
					continue
				}
				break
				break
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + k
		}
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
		if C != 1 {
		} else {
			D = 0
			*B(p.Add(a, v(u(l1))+12)) = b(D)
		}
		n = l1
	}
	m.G0 = c + 64
	return n
}
func Fn12197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, j, k, l, n, o, c, q, r, s, t, w i
	var x, y, d, z, A, B, C, D i
	_, _, _, _ = e, l, w, C
	e = Fn28764(m, l2, 1475990, 7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	m.T0[j].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9813(m, l2, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if t != 3 {
		goto b
	}
	w = Fn9813(m, l2, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 220, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = Fn9813(m, l2, 41)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
}
func Fn12206(m *base.Module, l0 int32) {
	a := m.M
	var w, x, y, j, k, l, e, n, z, c, o, A, d, C, D, f i
	var q, E, F, r, G, H, g, J, s, K, L, N, h, O, t i
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	if w != 1 {
		goto a
	}
	x = i(*B(p.Add(a, v(u(l0))+70)))
	if x&1 == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	if y == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto b
	}
	k = 0
	l = j
	e = k
	n = k
e:
	z = *I(p.Add(a, v(u(l0))+4))
	c = z + e
	o = c + 16
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if A != 1 {
		f = l
		goto f
	}
	d = 0
	*B(p.Add(a, u(o))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, C)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
	*I(p.Add(a, u(c))) = d
	D = *I(p.Add(a, v(u(l0))+8))
	f = D
f:
	q = n + 1
	if u(q) < u(f) {
		l = f
		e = e + 20
		n = q
		goto e
	}
b:
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 5884, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if G != 0 {
		goto g
	}
	H = i(*B(p.Add(a, v(u(r))+12)))
	if H != 0 {
		goto a
	}
g:
	g = *I(p.Add(a, u(l0)))
	J = i(*B(p.Add(a, v(u(l0))+71)))
	if J != 1 {
		h = g
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if s == 0 {
		h = g
		goto c
	}
	m.T0[s].(func(*base.Module, i))(m, l0+40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = 0
	*B(p.Add(a, v(u(l0))+71)) = b(L)
	N = *I(p.Add(a, u(l0)))
	h = N
c:
	Fn27368(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(l0))+70)) = b(t)
	*I(p.Add(a, u(l0))) = t
a:
	return
d:
	return
}
func Fn12599(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9860396
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn12600(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9860396
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn12965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, h, j, t, e, k, l, n, f, b, o, a, w, q, x, r i
	var y, g, s i
	if 4 <= u(l2) {
		goto c
	}
	b = l1
	o = l2
	a = l2
d:
	switch o {
	default:
		g = a
	case 1:
		r = a
		goto a
	case 2:
		q = a
		goto b
	case 3:
		goto e
	}
f:
	s = (i(u(g)>>13) ^ g) * 1540483477
	return i(u(s)>>15) ^ s
c:
	d = l1
	h = l2
	j = l2
g:
	t = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = 1540483477
	k = t * e
	l = (i(u(k)>>24)^k)*e ^ j*e
	n = d + 4
	f = h + -4
	if 3 < u(f) {
		d = n
		h = f
		j = l
		goto g
	}
	b = n
	o = f
	a = l
	goto d
a:
	y = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 1))))
	g = (r ^ y) * 1540483477
	goto f
b:
	x = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 1, 1))))
	r = x<<8 ^ q
	goto a
e:
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(b)), 2, 1))))
	q = w<<16 ^ a
	goto b
}
func Fn13369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, c, d, e, n, o, q, r, g, h, s, t, k, w, x i
	var f i
	var y j
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if c == 0 {
		f = l0
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 304, 4)))
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, c, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	f = 0
a:
	m.G0 = b + 16
	return f
c:
	g = 1
	h = l0 + e>>(uint(g)%32)
	if e&g == 0 {
		k = d
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 4)))
	k = t
d:
	w = m.T0[k].(func(*base.Module, i, i) i)(m, h, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = w
		goto a
	}
b:
	return 0
}
func Fn13820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, j, k, c, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 4)))
	b = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, c)
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	q = *I(p.Add(a, v(u(l2))+4))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l2)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 108, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, i, i, i, i))(m, b, q+t, z-D, 0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
}
func Fn13821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h, j, k, c, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 4)))
	b = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, h, g, c)
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	q = *I(p.Add(a, v(u(l2))+4))
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l2)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 108, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.T0[o].(func(*base.Module, i, i, i, i))(m, b, q+t, z-D, 32)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
}
func Fn13840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, j, o, e, f, c, g, k, l, n, h, q i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d != 0 {
		j = b + 4
		*I(p.Add(a, u(l0))) = j
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		e = 32 - d
		if u(l1) < u(e) {
			f = l1
		} else {
			f = e
		}
		*I(p.Add(a, u(b))) = o | i(base.Ui32(i(-1))>>(uint(e-f)%32))&(i(-1)<<(uint(d)%32))
		c = l1 - f
		g = j
	} else {
		c = l1
		g = b
	}
	k = i(u(c) >> 5)
	if u(c) < 32 {
	} else {
		l = k << 2
		if l == 0 {
		} else {
			base.MemoryFill(m, g, i(255), l)
		}
	}
	n = c & 31
	if n == 0 {
	} else {
		h = g + k<<2
		*I(p.Add(a, u(l0))) = h
		q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		*I(p.Add(a, u(h))) = q | i(base.Ui32(i(-1))>>(uint(32-n)%32))
	}
	return
}
func Fn14692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, r, j, l, s, n, t, E, f, F, c, G, w, H, g i
	var o, q, x, y, J, K, L, N, e, z, O, A, P, Q, h, C i
	_ = K
	D = m.G0
	d = D - 528
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if r != 0 {
		goto e
	}
	C = 0
f:
	m.G0 = d + 528
	return C
e:
	j = r
	l = 0
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if t == 0 {
		h = l
		goto a
	}
	E = *I(p.Add(a, v(u(n))+12))
	f = m.T0[t].(func(*base.Module, i, i, i) i)(m, n, l0, l1+24+E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if f == 0 {
		h = l
		goto a
	}
	c = d + 16
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(G)
	w = f + -120
	if 89 < u(w) {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 11141184, 4)))
	g = c
	o = H
	q = 511
i:
	if q == 0 {
		goto j
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(x)
	y = 1
	if x != 0 {
		g = g + y
		o = o + y
		q = q + -1
		goto i
	}
c:
	L = i(*B(p.Add(a, u(c))))
	if L == 0 {
		goto k
	}
	N = Fn9471(m, c, 276951)
	a = m.M
	if N != 0 {
		goto d
	}
k:
	e = 0
l:
	z = c + e
	if 511 == e {
		goto m
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(O)
	A = e + 1
	if A != 14 {
		e = A
		goto l
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	*I(p.Add(a, u(d))) = f
	Fn52178(m, 1030, 0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = 1
a:
	if s != 0 {
		j = s
		l = h
		goto g
	}
	C = h
	goto f
b:
	return 0
h:
	K = Fn9475(m, f, c, 512)
	a = m.M
	goto c
j:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(J)
	goto c
m:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(P)
	goto d
}
func Fn14819(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, h, j, k, l, n, d, o, q, r, s, t, w i
	var x, e, y, z, A, B i
	_, _ = k, r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn23914(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = b + 260
	*I(p.Add(a, v(u(b))+340)) = b + 244
	c = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 260, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, c, 26)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 260, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, d, 37)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = 0
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 396, 4)))
	m.T0[w].(func(*base.Module, i))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = e
	*I(p.Add(a, v(u(l0))+220)) = e
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 496, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return A
	}
a:
	return 0
}
func Fn15417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, k, l, n, b, o, e, c, d, q, r, s, t, w i
	var x i
	var y, z j
	f = m.G0
	g = Fn15418(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = Fn9012(m, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9962996
	e = b + 4
	c = l + n*272
	d = c + 256
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 267, 1))))
	if q < 0 {
		goto b
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = y
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = r
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	return
a:
	return
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn7948(m, e, s, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto c
	}
	x = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 16)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn15432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c i
	var l, n, o j
	_ = k
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 9962980
	*I(p.Add(a, v(u(l0))+4)) = 9962960
	*I(p.Add(a, u(l0))) = 9962936
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = b
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	c = 24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	*I(p.Add(a, v(u(l0))+8)) = 9962920
	*I(p.Add(a, v(u(l0))+4)) = 9962900
	*I(p.Add(a, u(l0))) = 9962876
	return l0
b:
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	k = Fn8959(m, l0+4)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	return 0
}
func Fn15703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, e, f, k, c, l, n, o, q, g, h, r, s i
	var t d
	j = m.G0
	b = j - 16
	m.G0 = b
	e = l2 & l1
	if e == 0 {
		goto a
	}
	f = 0
	t = Fn11974(m, base.F64_convert_i32_u(l1&(f-l1)))
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	c = k + base.I32_trunc_sat_f64_u(t)*12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if q < f {
		goto b
	}
	g = l3
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	if n < 0 {
		goto d
	}
	h = c
e:
	*I(p.Add(a, u(b))) = h
	Fn52178(m, 3901, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 0
a:
	m.G0 = b + 16
	return base.B2i32(e != 0)
b:
	g = o
	goto c
d:
	h = l
	goto e
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
}
func Fn15764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, E, f, F, o, G, H, J, K, g, q, L, r, s, N, O i
	var t, P, b, h, Q, j, R, w, S, T, U, V, k, x, W, y i
	var z, X, Y, A, Z, c, l, aa, ab, C, D, n, ac, ad, ae, d i
	e = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	if l3 == e {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if F == 0 {
		goto d
	}
	o = Fn15750(m, l3, f+12)
	a = m.M
	if o == 0 {
		goto d
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if G != 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	K = *I(p.Add(a, v(u(l0))+8))
	b = base.B2i32(H&J == K)
b:
	m.G0 = f + 16
	if b == 0 {
		d = e
		goto a
	}
	h = l0 + 32
	Q = m.G0
	j = Q - 16
	m.G0 = j
	if l3 == 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if R == 0 {
		goto e
	}
	w = Fn15750(m, l3, j+12)
	a = m.M
	if w == 0 {
		goto e
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if S != 0 {
		goto e
	}
	T = *I(p.Add(a, v(u(h))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	V = *I(p.Add(a, v(u(h))+8))
	c = base.B2i32(T&U == V)
c:
	m.G0 = j + 16
	if c == 0 {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if l == 0 {
		goto h
	}
	if l2 == 0 {
		d = e
		goto a
	}
	aa = Fn9478(m, l2)
	a = m.M
	ab = Fn9478(m, l)
	a = m.M
	C = Fn52146(m, l2, aa, l, ab, 1, 92, 95, 37)
	a = m.M
	D = base.B2i32(C == 0)
	if l5 != 0 {
		d = D
		goto a
	}
	if C != 0 {
		d = D
		goto a
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if n == 0 {
		goto g
	}
	ac = Fn9478(m, l4)
	a = m.M
	ad = Fn9478(m, n)
	a = m.M
	ae = Fn52146(m, l4, ac, n, ad, 1, 92, 95, 37)
	a = m.M
	return base.B2i32(ae == 0)
a:
	return d
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		b = 1
		goto b
	}
	if l1 == 0 {
		goto i
	}
	q = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = Fn15753(m, L, l1, g)
	a = m.M
	s = base.B2i32(r == q)
	if r == q {
		b = s
		goto b
	}
	if l3 == 0 {
		b = s
		goto b
	}
j:
	N = Fn9478(m, l3)
	a = m.M
	O = Fn9478(m, g)
	a = m.M
	t = 0
	P = Fn52146(m, l3, N, g, O, t, 92, 95, 37)
	a = m.M
	b = base.B2i32(P == t)
	goto b
i:
	if l3 != 0 {
		goto j
	}
	b = 0
	goto b
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k == 0 {
		c = 1
		goto c
	}
	if l1 == 0 {
		goto k
	}
	x = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	y = Fn15753(m, W, l1, k)
	a = m.M
	z = base.B2i32(y == x)
	if y == x {
		c = z
		goto c
	}
	if l3 == 0 {
		c = z
		goto c
	}
l:
	X = Fn9478(m, l3)
	a = m.M
	Y = Fn9478(m, k)
	a = m.M
	A = 0
	Z = Fn52146(m, l3, X, k, Y, A, 92, 95, 37)
	a = m.M
	c = base.B2i32(Z == A)
	goto c
k:
	if l3 != 0 {
		goto l
	}
	c = 0
	goto c
g:
	d = 1
	goto a
h:
	if l5 != 0 {
		goto g
	}
	goto f
	goto f
}
func Fn15976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, n, o, q, r, s, t, c, w, d, x, e, y, z i
	var A, f, C, D i
	var g, E j
	_, _ = w, C
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = Fn52220(m, h, 0, 2, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	l = Fn15977(m, l1, base.I32_wrap_i64(g))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
b:
	o = 1
	*B(p.Add(a, v(u(l0))+13)) = b(o)
	return l0
c:
	q = *I(p.Add(a, v(u(l0))+16))
	E = Fn52220(m, q, 0, 0, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if E == -1 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	w = base.B2i32(c < 0)
	if c < 0 {
		goto e
	}
	d = l1
f:
	x = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto g
	}
	e = c
h:
	y = Fn52218(m, s, d, e, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto i
	}
d:
	A = 1
	*B(p.Add(a, v(u(l0))+13)) = b(A)
i:
	f = *I(p.Add(a, v(u(l0))+16))
	if f < 0 {
		goto j
	}
	C = Fn52215(m, f, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = -1
j:
	return l0
a:
	return 0
e:
	d = t
	goto f
g:
	e = x
	goto h
}
func Fn16012(m *base.Module) {
	a := m.M
	var o, d, f, c, g, q, r, s, h, j, l, e, t, n, w, x i
	var y i
	_ = x
	o = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17822496, 4)))
	if d == o {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if f == 0 {
		goto b
	}
	c = f
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, v(u(c))+8))
	s = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	Fn9058(m, c)
	a = m.M
	if g != 0 {
		c = g
		goto c
	}
b:
	h = *I(p.Add(a, u(d)))
	j = 0
	*I(p.Add(a, u(d))) = j
	if h == j {
		goto e
	}
	Fn9058(m, h)
	a = m.M
e:
	Fn9018(m, d, 28)
	a = m.M
a:
	l = 0
	*I(p.Add(a, k[12])) = l
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17822500, 4)))
	if e == l {
		goto f
	}
	Fn16008(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	Fn9018(m, e, 12)
	a = m.M
f:
	n = 0
	*I(p.Add(a, k[13])) = n
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822508, 1))))
	if w == n {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, 17822468, 0, 4)))
	y = 0
	*B(p.Add(a, k[14])) = b(y)
h:
	return
g:
	return
}
func Fn16126(m *base.Module, l0 float64) float64 {
	var e j
	var f i
	var a, b, g, c, h, k d
	e = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(j(v(e)>>52)) & 2047
	if 1074 < u(f) {
		k = l0
		goto a
	}
	if 1021 < u(f) {
		goto c
	}
	return base.F64_mul(l0, d(0))
a:
	return k
c:
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, d(4.503599627370496e+15)), d(-4.503599627370496e+15)), a)
	if base.F64_gt(b, d(0.5)) == 0 {
		goto d
	}
	c = base.F64_add(base.F64_add(a, b), d(-1))
b:
	if e < 0 {
		goto e
	}
	h = c
f:
	k = h
	goto a
d:
	g = base.F64_add(a, b)
	if base.F64_le(b, d(-0.5)) == 0 {
		c = g
		goto b
	}
	c = base.F64_add(g, d(1))
	goto b
e:
	h = base.F64_neg(c)
	goto f
}
func Fn16458(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, z, A, c, C, e, D, g, E, o, h, q, F, r, G, f i
	var H, j, K, s, k, t, L, w, N, O, P, Q, x, R, S, y i
	var T, l, U, V, W, X, Y, Z, n i
	_, _, _ = D, H, P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = -1
	d = 2147483647
	z = i(*B(p.Add(a, v(u(l0))+32)))
	if z != 1 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+40))
	if A == d {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = d
	c = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4)))
	e = *I(p.Add(a, v(u(c))+468))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	g = e
e:
	if g == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(c))+472))
	if e < 0 {
		goto g
	}
	o = c + 472
h:
	h = o
	q = g << 2
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 164, 4))) = d
	r = q + -4
	if r != 0 {
		h = h + 4
		q = r
		goto i
	}
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 500, 4)))
	f = *I(p.Add(a, v(u(c))+492))
	H = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	j = f
k:
	if j == 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+496))
	if f < 0 {
		goto l
	}
	s = c + 496
m:
	k = s
	t = j << 2
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 216, 4))) = d
	w = t + -4
	if w != 0 {
		k = k + 4
		t = w
		goto n
	}
a:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 4)))
	if N == 0 {
		goto o
	}
	O = *I(p.Add(a, v(u(l0))+420))
	P = Fn20686(m, l0+48, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+424)) = 0
o:
	x = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	y = m.T0[S].(func(*base.Module, i) i)(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if y != 0 {
		goto p
	}
	l = *I(p.Add(a, v(u(l0))+16))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 384, 1))))
	if U != 0 {
		goto b
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 386, 1))))
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 1024, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 97, 1))))
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 560, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4))) = Z
b:
	n = 0
	*I(p.Add(a, v(u(l0))+36)) = n
	*J(p.Add(a, v(u(l0))+24)) = 0
	*B(p.Add(a, v(u(l0))+20)) = b(n)
	*I(p.Add(a, v(u(l0))+8)) = n
p:
	return y
d:
	g = C
	goto e
g:
	o = E
	goto h
j:
	j = G
	goto k
l:
	s = K
	goto m
c:
	return 0
}
func Fn16513(m *base.Module, l0 int32) {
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
	Fn9018(m, l0, 448)
	a = m.M
	return
a:
	return
}
func Fn16840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, e, f, n, o, c, q, g, d, h, r, j, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(k) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 6
	if u(l-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	n = Fn52150(m, b, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto c
	}
	return 0
d:
	q = *I(p.Add(a, v(u(l0))+8))
	if q == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	r = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, c+d, r+d, i(64))
	j = h + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(s) {
		d = d + 64
		h = j
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn16935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, j, k, l, n, o, q, r, s, e, t, w, x, y i
	var f, z, A, C, D, g, E i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if h != 0 {
		goto d
	}
	d = 1
	j = i(*B(p.Add(a, v(u(c))+272)))
	if j != d {
		goto b
	}
	k = i(*B(p.Add(a, v(u(c))+57)))
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 776, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = Fn16931(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		g = d
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 245, 1))))
	if s != 1 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+240))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 232, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
d:
	E = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	return 1
a:
	return 0
c:
	return g
e:
	f = *I(p.Add(a, v(u(l0))+236))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 232, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, f, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto c
}
func Fn17296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, s, t, f, g, w, k j
	var x, l, d, y, z, e, A, n, o, q, C, r i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = s
	x = 12
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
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
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = f
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = g
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	q = 0
	*I(p.Add(a, v(u(l0))+112)) = q
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	C = 8
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	*I(p.Add(a, u(l0))) = 9918340
	*B(p.Add(a, v(u(l0))+104)) = b(q)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = g
	w = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	k = w * 21
	if base.I32_wrap_i64(j(v(k)>>32)) != 0 {
		r = -1
	} else {
		r = base.I32_wrap_i64(k)
	}
	*I(p.Add(a, v(u(l0))+80)) = r
	return l0
}
func Fn17504(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10026640
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17505(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10026640
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, f, g, n, h, o, q, c, r, s, t, w, x, k, y i
	var d j
	_ = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	l = *I(p.Add(a, v(u(l0))+52))
	if e == l {
		goto b
	}
	f = e
c:
	g = f + -4
	*I(p.Add(a, v(u(l0))+56)) = g
	n = *I(p.Add(a, v(u(l0))+36))
	h = *I(p.Add(a, v(u(l0))+32))
	if 35 < n-h {
		c = h
		goto d
	}
	Fn17652(m, l0+20, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+32))
	c = q
d:
	*I(p.Add(a, v(u(l0))+32)) = c + 36
	r = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = d
	t = Fn17592(m, c, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(x)
	*I(p.Add(a, v(u(c))+28)) = l1
	k = *I(p.Add(a, v(u(l0))+56))
	y = *I(p.Add(a, v(u(l0))+52))
	if k != y {
		f = k
		goto c
	}
b:
	return
a:
	return
}
func Fn17712(m *base.Module, l0 int32) {
	a := m.M
	var h, c, r, d, e, j, s, k, f, t, g, l, n, o, w, q i
	var x i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		r = Fn9478(m, c)
		a = m.M
		d = r
	} else {
		d = 0
	}
	if d == 0 {
	} else {
		base.MemoryCopy(m, h, c, d)
	}
	e = 0
	j = *I(p.Add(a, v(u(l0))+4))
	if j == e {
		k = e
	} else {
		s = Fn9478(m, j)
		a = m.M
		k = s
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if f == 0 {
		g = e
	} else {
		t = Fn9478(m, f)
		a = m.M
		g = t
	}
	l = h + k
	if g == 0 {
	} else {
		base.MemoryCopy(m, l, f, g)
	}
	n = 0
	o = *I(p.Add(a, v(u(l0))+24))
	if o == n {
		q = n
	} else {
		w = Fn9478(m, o)
		a = m.M
		q = w
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 1))) = b(x)
	return
}
func Fn18154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, q, r, f, s, t, d, w, x, g, y, z, h, A, e i
	var C, D, E i
	var k, l, n j
	c = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 80, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1700, 4)))
	t = Fn52391(m, s)
	a = m.M
	d = Fn2803(m, t)
	a = m.M
	if 1 < u(d) {
		goto c
	}
	k = base.I64_extend_i32_u(f)
d:
	x = *I(p.Add(a, v(u(l0))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4)))
	l = k * base.I64_extend_i32_u(g)
	if v(l) < 16777217 {
		n = l
		goto e
	}
	y = 1
	*B(p.Add(a, v(u(l0))+105)) = b(y)
	n = 16777216
e:
	z = 31
	*B(p.Add(a, v(u(l0))+104)) = b(z)
	h = base.I32_wrap_i64(n)
	A = base.I32_rem_u_s(h, g)
	e = h - A
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto f
	}
	C = 15
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	return c
a:
	return c
b:
	return 0
c:
	w = base.I32_div_u_s(f, d)
	k = (base.I64_extend_i32_u(w) + 1) * base.I64_extend_i32_u(d)
	goto d
f:
	if !(16777215 < u(e)) {
		D = 250
		*B(p.Add(a, v(u(l0))+98)) = b(D)
		return c
	}
	E = 251
	*B(p.Add(a, v(u(l0))+98)) = b(E)
	goto a
}
func Fn18224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, j, k, l, n, o, c, q, r, s, t, w i
	var x, y, d, z, A, B, C, D i
	_, _, _, _ = e, l, w, C
	e = Fn28764(m, l2, 1475805, 7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	m.T0[j].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9813(m, l2, 44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(t) < 3 {
		goto b
	}
	w = Fn9813(m, l2, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 220, 4)))
	m.T0[A].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = Fn9813(m, l2, 41)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
}
func Fn18330(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18331(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn18337(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18338(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn18364(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10055492
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18365(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10055492
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn18385(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10061672
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18386(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10061672
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn18411(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18412(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn18992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, e, f, n, o, c, q, g, d, h, r, j, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(k) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 * 96
	if u(l-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	n = Fn52150(m, b, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto c
	}
	return 0
d:
	q = *I(p.Add(a, v(u(l0))+8))
	if q == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	r = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, c+d, r+d, i(96))
	j = h + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(s) {
		d = d + 96
		h = j
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn19388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, d, l, e j
	var s, n, f, t, w, g, x, o, k, c i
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
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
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
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = e
	k = 1
	*I(p.Add(a, v(u(l0))+136)) = k
	*B(p.Add(a, v(u(l0))+132)) = b(k)
	*I(p.Add(a, v(u(l0))+128)) = k
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+120)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = -1
	*B(p.Add(a, v(u(l0))+192)) = b(c)
	*B(p.Add(a, v(u(l0))+188)) = b(c)
	*I(p.Add(a, v(u(l0))+184)) = c
	*I(p.Add(a, v(u(l0))+180)) = 15060140
	*I(p.Add(a, v(u(l0))+176)) = c
	*J(p.Add(a, v(u(l0))+168)) = e
	*I(p.Add(a, v(u(l0))+164)) = l3
	*B(p.Add(a, v(u(l0))+160)) = b(c)
	*I(p.Add(a, u(l0))) = 10105944
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = e
	return l0
}
func Fn19538(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9860396
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn19638(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10061672
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn19707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, k, l, n, e, o, q, c, r, f, s, d i
	var g j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if 4294967291 < u(l-n+-7) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	e = 0
	Fn52178(m, 1582, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 32
	return d
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, q, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	f = Fn11999(m, c, b+16, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10181560
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4))) = 0
		d = c
		goto b
	}
a:
	return 0
}
func Fn19709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, k, l, n, e, o, q, c, r, f, s, d i
	var g j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if 4294967291 < u(l-n+-6) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = k
	e = 0
	Fn52178(m, 1582, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 32
	return d
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, q, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = g
	f = Fn11999(m, c, b+16, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10182352
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4))) = 0
		d = c
		goto b
	}
a:
	return 0
}
func Fn19726(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10061672
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+192)) = c
		*B(p.Add(a, v(u(l0))+196)) = b(c)
		g = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+176)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+172)) = d
		*B(p.Add(a, v(u(l0))+176)) = b(d)
		j = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	k = i(*B(p.Add(a, v(u(l0))+40)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		l = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn20226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, j, e, k, l, f, d, n, o, g i
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1032, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = *I(p.Add(a, u(e)))
	f = base.I32_div_s(k-l, i(24))
	*I(p.Add(a, v(u(c))+1032)) = f
	d = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+d<<2)), 8, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = j
	if 254 < u(d) {
		g = 1
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, u(c))) = d + 1
	n = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+12)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1 + l2
	Fn20227(m, e, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = 0
a:
	m.G0 = b + 32
	return g
b:
	return 0
}
func Fn20554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, e, r, h, s, t, d, w, c, x, j, f, y, g, z i
	var l, n, A, C, D, o, E, F i
	_, _, _, _ = t, y, E, F
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	if l1 == 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = 266
	*I(p.Add(a, v(u(b))+4)) = 509096
	e = l0 + 6856
	*I(p.Add(a, u(b))) = e
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[15]))), 0, 1))))
	if r&15 != 0 {
		goto b
	}
	h = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if s == h {
		goto c
	}
b:
	t = Fn9547(m, e, 0)
	a = m.M
c:
	d = l0 + 1984
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	j = l0 + 1992
	f = *I(p.Add(a, v(u(d))+4))
	y = base.B2i32(f < 0)
	if f < 0 {
		goto d
	}
	g = j
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if f < 0 {
		goto f
	}
	l = f
g:
	Fn20540(m, c+4, g, g+l<<2, b+12, c+15, c+14)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if n == A {
		goto h
	}
	C = *I(p.Add(a, v(u(d))+8))
	D = *I(p.Add(a, v(u(d))+4))
	if D < 0 {
		goto i
	}
	o = j
j:
	E = Fn20541(m, d, (n-o)>>2)
	a = m.M
h:
	m.G0 = c + 16
	F = Fn9550(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
d:
	g = x
	goto e
f:
	l = z
	goto g
i:
	o = C
	goto j
}
func Fn21988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, n, o, q, b, r, s, g, t, w, x, y, h, e i
	var z, f, j, A, B, C, D, E, c i
	d = 1
	k = Fn13023(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 384, 4))) = o
	q = *I(p.Add(a, v(u(l0))+112))
	b = l0 + 112
	r = Fn10068(m, q, l1, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 264, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *I(p.Add(a, u(b)))
	if x != 0 {
		f = h
		goto c
	}
	e = Fn10065(m, l1, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = e
	if e == 0 {
		c = d
		goto b
	}
	f = e
c:
	j = 0
	A = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 384, 4))) = j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 248, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = E
	c = j
b:
	return c
a:
	return 0
}
func Fn22142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, C, D, e, f, c, n, g, E, o, F, q, r i
	var G, H, K, L, h, j, d, s, l, N, t, O, w, x, P i
	y = m.G0
	b = y - 32
	m.G0 = b
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 1))))
	if z&128 == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if A == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	e = 1618
	f = 0
	c = -40
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[17]))), 0, 4)))
	if e < g {
		goto a
	}
	if n+g <= e {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	o = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+(e-g)<<(uint(o)%32)+f<<(uint(o)%32))), 0, 4)))
	r = F
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 750884
	Fn25222(m, l0, 1, 1618, r, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if H == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 52, 4)))
	h = 1618
	j = 0
	d = -40
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[17]))), 0, 4)))
	if h < l {
		goto c
	}
	if s+l <= h {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	t = 2
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+(h-l)<<(uint(t)%32)+j<<(uint(t)%32))), 0, 4)))
	x = O
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 750754
	Fn25222(m, l0, 1, 1618, x, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
i:
	*J(p.Add(a, v(u(l1))+60)) = 0
e:
	m.G0 = b + 32
	return
l:
	r = 433701
	goto h
a:
	q = c + 4
	if q != 0 {
		f = n + f
		c = q
		goto g
	}
	goto l
b:
	return
d:
	x = 433701
	goto k
c:
	w = d + 4
	if w != 0 {
		j = s + j
		d = w
		goto j
	}
	goto d
	goto d
}
func Fn22202(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, aS, ae, aT, aU, aV, aW, aX, q, af, aY, h, ag, r, ah, s i
	var t, ai, w, x, aj, y, ak, z, al, am, an, ao, ap, aZ, a0, aq i
	var A, C, ar, D, as, E, at, au, j, k, F, a1, a2, av, a3, aw i
	var G, a4, e, a5, c, f, a6, H, a7, J, K, a8, ax, l, ay, a9 i
	var ba, L, bb, az, N, O, aA, P, aB, Q, aC, aD, aE, n, R, aF i
	var S, T, aG, U, aH, V, aI, aJ, bc, bd, W, X, aK, Y, aL, Z i
	var aM, aN, aa, ab, aO, ac, aP, ad, aQ, aR, d, g i
	o = 0
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	switch aS {
	case 0:
		goto h
	case 1:
		goto i
	default:
		g = o
	}
c:
	*I(p.Add(a, v(u(l0))+36)) = -1
	*I(p.Add(a, v(u(l0))+44)) = 3
	return g
h:
	aX = *I(p.Add(a, v(u(l0))+12))
	q = aX + 132
	af = 0
	aY = m.G0
	h = aY - 16
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if u(r) <= u(ag) {
		ap = af
		goto d
	}
	ah = 0
	s = ag
	t = -1
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ai == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = ai
	w = 0
	x = h + 8
l:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aj == 0 {
		goto m
	}
	y = 0
	ak = t - w
n:
	z = 1
	al = ak + z
	if i(u(aj)>>(uint(y)%32))&z == 0 {
		y = y + z
		ak = al
		goto n
	}
	j = al
e:
	if j == -1 {
		g = o
		goto c
	}
	k = 0
	F = j
o:
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 72, 4)))
	av = m.T0[a2].(func(*base.Module, i, i, i) i)(m, l0, F, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto p
	}
	if k != 0 {
		goto q
	}
	aw = av
r:
	if av != 0 {
		goto s
	}
	G = k
t:
	a4 = *I(p.Add(a, v(u(l0))+12))
	e = a4 + 132
	a5 = m.G0
	c = a5 - 16
	f = F + 1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(a6) <= u(f) {
		d = -1
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a7 = *I(p.Add(a, u(e)))
	J = i(u(f) >> 5)
	K = a7 + J<<2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = a8
	ax = 3
	l = i(u(f)>>(uint(ax)%32)) & ax
	if l == 0 {
		goto f
	}
	if l == 0 {
		goto f
	}
	base.MemoryFill(m, c+8, i(0), l)
f:
	ay = c + 8 | l
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	ba = a9 & (i(255) << (uint(f&7) % 32))
	*B(p.Add(a, u(ay))) = b(ba)
	L = *I(p.Add(a, v(u(c))+8))
	if K != H {
		goto u
	}
	bb = *I(p.Add(a, v(u(e))+8))
	az = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = L & (bb ^ az)
	N = 0
	O = f&-32 + az
v:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+N)), 0, 1))))
	if aA == 0 {
		goto w
	}
	P = 0
	aB = O
x:
	Q = 1
	aC = aB + Q
	if i(u(aA)>>(uint(P)%32))&Q == 0 {
		P = P + Q
		aB = aC
		goto x
	}
	d = aC
a:
	if d != -1 {
		k = G
		F = d
		goto o
	}
	g = G
	goto c
i:
	ae = *I(p.Add(a, v(u(l0))+36))
	if ae == -1 {
		g = o
		goto c
	}
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 72, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i) i)(m, l0, ae, 1)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		g = aV
		goto c
	}
p:
	return 0
g:
	j = -1
	goto e
d:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a0 = *I(p.Add(a, v(u(q))+8))
	aq = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aZ & (a0 ^ aq)
	A = af
	C = ap + aq
y:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+12+A)), 0, 1))))
	if ar == 0 {
		goto z
	}
	D = 0
	as = C
A:
	E = 1
	at = as + E
	if i(u(ar)>>(uint(D)%32))&E == 0 {
		D = D + E
		as = at
		goto A
	}
	j = at
	goto e
B:
	ap = an << 5
	goto d
k:
	an = ah + 1
	ao = s + 4
	if u(ao) < u(r) {
		ah = an
		s = ao
		t = t + 32
		goto j
	}
	goto B
m:
	am = w + -8
	if am != -32 {
		w = am
		x = x + 1
		goto l
	}
	goto g
z:
	au = A + 1
	if au != 4 {
		A = au
		C = C + 8
		goto y
	}
	goto g
q:
	aw = k
	goto r
s:
	G = aw
	goto t
b:
	d = -1
	goto a
u:
	if L != 0 {
		goto C
	}
	aE = K
	n = J<<5 | 31
D:
	R = aE + 4
	if u(H) <= u(R) {
		goto E
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if aF == 0 {
		aE = R
		n = n + 32
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aF
	S = 0
	T = n
F:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+S)), 0, 1))))
	if aG == 0 {
		goto G
	}
	U = 0
	aH = T
H:
	V = 1
	aI = aH + V
	if i(u(aG)>>(uint(U)%32))&V == 0 {
		U = U + V
		aH = aI
		goto H
	}
	d = aI
	goto a
w:
	aD = N + 1
	if aD != 4 {
		N = aD
		O = O + 8
		goto v
	}
	goto b
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = L
	aa = 0
	ab = J<<5 + -1
I:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+aa)), 0, 1))))
	if aO == 0 {
		goto J
	}
	ac = 0
	aP = ab
K:
	ad = 1
	aQ = aP + ad
	if i(u(aO)>>(uint(ac)%32))&ad == 0 {
		ac = ac + ad
		aP = aQ
		goto K
	}
	d = aQ
	goto a
E:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bd = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bc & (bd ^ -1)
	W = 0
	X = c + 12
L:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aK == 0 {
		goto M
	}
	Y = 0
	aL = n - W
N:
	Z = 1
	aM = aL + Z
	if i(u(aK)>>(uint(Y)%32))&Z == 0 {
		Y = Y + Z
		aL = aM
		goto N
	}
	d = aM
	goto a
G:
	aJ = S + 1
	if aJ != 4 {
		S = aJ
		T = T + 8
		goto F
	}
	goto b
M:
	aN = W + -8
	if aN != -32 {
		W = aN
		X = X + 1
		goto L
	}
	goto b
J:
	aR = aa + 1
	if aR != 4 {
		aa = aR
		ab = ab + 8
		goto I
	}
	goto b
	goto b
}
func Fn22633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, j, k, l, c, e, n, f i
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	if u(h-d) < 56 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = d + 56
	c = d
b:
	base.MemoryFill(m, c, i(0), i(52))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 4294967296
	*I(p.Add(a, v(u(l0))+4)) = c
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(e)
	n = 0
	*I(p.Add(a, v(u(c))+36)) = n
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = f
	if l2 != e {
		goto c
	}
	*J(p.Add(a, v(u(c))+20)) = 0
c:
	return l0
a:
	j = Fn52150(m, l1, 56)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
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
func Fn22752(m *base.Module, l0 int32) {
	c := m.M
	var g, a, h, d, k, l, n, e, o, q, f, r i
	var s j
	g = m.G0
	a = g - 32
	m.G0 = a
	h = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1160, 4)))
	if h == 0 {
		goto a
	}
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(d)
	*I(p.Add(c, v(u(a))+24)) = d
	*I(p.Add(c, v(u(a))+20)) = 15060140
	*J(p.Add(c, v(u(a))+12)) = 0
	Fn24174(m, l0, a+12)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = i(*B(p.Add(c, v(u(a))+28)))
	if q != 1 {
		goto a
	}
	f = 0
	*I(p.Add(c, v(u(a))+24)) = f
	*B(p.Add(c, v(u(a))+28)) = b(f)
	r = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, r)
	c = m.M
a:
	m.G0 = a + 32
	return
b:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
	if n != 1 {
		goto c
	}
	e = 0
	*I(p.Add(c, v(u(a))+24)) = e
	*B(p.Add(c, v(u(a))+28)) = b(e)
	o = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, o)
	c = m.M
c:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return
}
func Fn22962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var z, R, c, g, A, S, l, T, e, C, n, D, U, o, E, q i
	var V, W, X, r, Y, Z, s, t, f, F, w, aa, G, ab, J, K i
	var ac, ad, x i
	var d, L, N, O, y, P, Q j
	z = 0
	R = m.G0
	c = R - 64
	m.G0 = c
	if l2 == z {
		x = z
		goto a
	}
	g = c + 32
	if l3 != 0 {
		goto e
	}
	A = -10
f:
	S = m.G0
	l = S - 16
	m.G0 = l
	if -1 < l4 {
		d = l4
		e = g
		goto b
	}
	if -1 < A {
		d = l4
		e = g
		goto b
	}
	T = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(T)
	d = 0 - l4
	e = c + 33
b:
	C = Fn65655(m, l+15, d)
	a = m.M
	n = e + C
	if C&1 != 0 {
		goto g
	}
	o = n
	O = d
h:
	if u(o) <= u(e) {
		goto i
	}
	E = o
	y = O
j:
	q = E + -2
	P = 100
	Q = base.I64_div_u_s(y, P)
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(y-Q*P)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(V)
	if u(e) < u(q) {
		E = q
		y = Q
		goto j
	}
i:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(W)
	m.G0 = l + 16
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1434, 1))))
	r = i(u(X&64) >> 6)
	if r != 0 {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	s = 1292
	t = 0
	f = -40
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[17]))), 0, 4)))
	if s < w {
		goto c
	}
	if F+w <= s {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+(s-w)<<(uint(G)%32)+t<<(uint(G)%32))), 0, 4)))
	K = ab
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c + 32
	Fn25222(m, l0, 1, 1292, K, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	x = r
a:
	m.G0 = c + 64
	return x
e:
	A = 10
	goto f
g:
	D = n + -1
	L = 10
	N = base.I64_div_u_s(d, L)
	U = base.I32_wrap_i64(d-N*L) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(U)
	o = D
	O = N
	goto h
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = c + 32
	Fn52178(m, 1231, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	x = r
	goto a
n:
	K = 433701
	goto m
c:
	J = f + 4
	if J != 0 {
		t = F + t
		f = J
		goto l
	}
	goto n
d:
	return 0
}
func Fn22963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32 {
	a := m.M
	var j, r, b, s, t, w, d, x, y, e, f, c, l, g, z, n i
	var A, o, q, C, D, h i
	_ = s
	j = 0
	r = m.G0
	b = r - 96
	m.G0 = b
	if l2 == j {
		h = j
		goto b
	}
	s = Fn65639(m, l3, 1, 63, b+32, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1434, 1))))
	d = i(u(w&64) >> 6)
	if d != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	e = 1292
	f = 0
	c = -40
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[17]))), 0, 4)))
	if e < g {
		goto c
	}
	if l+g <= e {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	n = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+(e-g)<<(uint(n)%32)+f<<(uint(n)%32))), 0, 4)))
	q = A
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b + 32
	Fn25222(m, l0, 1, 1292, q, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = d
b:
	m.G0 = b + 96
	return h
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = b + 32
	Fn52178(m, 1231, 0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = d
	goto b
d:
	q = 433701
	goto g
c:
	o = c + 4
	if o != 0 {
		f = l + f
		c = o
		goto f
	}
	goto d
	goto d
}
func Fn23186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, g, d, h, k, l, n, o, q, e, r, s, t i
	var w j
	f = m.G0
	c = f - 16
	m.G0 = c
	b = Fn9782(m, c+4, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn23187(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	e = 0
d:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto e
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
e:
	m.G0 = c + 16
	return e
b:
	k = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < l {
		goto f
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	e = q
	goto d
}
func Fn23235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, f, g, d, e, h, k, l, n, o, q, C, r, s, D i
	var j, t, E, w, F, x, G, y, H, J, K, z, L, N i
	A = m.G0
	c = A - 400
	m.G0 = c
	f = c + 288
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = f
	g = c + 16
	*I(p.Add(a, v(u(c))+8)) = g
	d = c + 284
	e = c + 12
	h = Fn9486(m, l1, 64)
	a = m.M
	if h != 0 {
		goto c
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
a:
	E = *I(p.Add(a, u(d)))
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+E)), 0, 1))) = b(w)
	F = *I(p.Add(a, u(e)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+F)), 0, 1))) = b(w)
	x = l0 + 1300
	G = *I(p.Add(a, v(u(c))+280))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4)))
	H = Fn52155(m, x, G, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = y
	*I(p.Add(a, v(u(l0))+292)) = H
	K = *I(p.Add(a, v(u(c))+8))
	z = *I(p.Add(a, v(u(c))+12))
	L = Fn52155(m, x, K, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))) = z
	*I(p.Add(a, v(u(l0))+300)) = L
	m.G0 = c + 400
	return
c:
	l = h - l1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l
	n = l2 + (l ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n
	o = *I(p.Add(a, u(d)))
	if u(o) < 97 {
		r = o
		s = n
		goto d
	}
	q = 96
	*I(p.Add(a, u(d))) = q
	C = *I(p.Add(a, u(e)))
	r = q
	s = C
d:
	if u(s) < 256 {
		j = r
		goto e
	}
	*I(p.Add(a, u(e))) = 255
	D = *I(p.Add(a, u(d)))
	j = D
e:
	if j == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, j)
f:
	t = *I(p.Add(a, u(e)))
	if t == 0 {
		goto a
	}
	base.MemoryCopy(m, g, h+1, t)
	goto a
b:
	return
}
func Fn23542(m *base.Module, l0 int32) int32 {
	a := m.M
	var c j
	var b, e, f, g, d, h, k, l, n, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10277832
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if c&2199023255560 == 8 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto d
	}
	if c&17592186044416 == 0 {
		goto e
	}
	if c&8 != 0 {
		goto b
	}
	Fn9058(m, b+-9)
	a = m.M
b:
	*I(p.Add(a, v(u(l0))+8)) = 0
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
a:
	n = Fn23508(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	return n
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
c:
	return 0
}
func Fn23572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, g, f, h, e, o, q, r, j, s, t, w, x, k i
	var y, z, A, c i
	_ = l
	l = Fn9813(m, l1, 40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = g + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(h) < u(f) {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(l2))) = f
	if e == 0 {
		c = d
		goto a
	}
	o = base.I32_div_u_s(h-f, i(21))
	if u(o) < u(e) {
		c = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	r = *I(p.Add(a, v(u(l1))+4))
	j = r + e*53
	if u(j) <= u(q) {
		goto c
	}
	s = Fn28751(m, l1, j, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		c = d
		goto a
	}
c:
	Fn23504(m, l1, e, l2, 5, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+4))
	k = x + -1
	*I(p.Add(a, v(u(l1))+4)) = k
	y = *I(p.Add(a, u(l1)))
	z = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(y+k)), 0, 1))) = b(z)
	A = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = A + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn23585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, e, d, t, f, l, g, n, h, k, o, q, r, s, w, x i
	var a i
	var y j
	b = 1
	y = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = base.I32_wrap_i64(j(v(y)>>9)) & 1073741823
	if u(e) < 4 {
		a = b
		goto a
	}
	d = *I(p.Add(c, v(u(l0))+8))
	t = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(t) <= u(l1+-1) {
		a = b
		goto a
	}
	if u(e) < 9 {
		a = b
		goto a
	}
	f = d + e
	l = l1
	g = d + 4
	n = d + 9
b:
	h = g + 9
	if u(f) < u(h) {
		a = b
		goto a
	}
	k = *I(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 4)))
	if k == 0 {
		a = b
		goto a
	}
	if u(i(u(f-h)>>4)) < u(k) {
		a = b
		goto a
	}
	o = k << 4
	q = l + -1
	if q == 0 {
		goto c
	}
	r = h + o
	s = r + 5
	if u(s) <= u(f) {
		l = q
		g = r
		n = s
		goto b
	}
	a = b
a:
	return a
c:
	w = Fn10168(m, l2, g, o|9, 0)
	c = m.M
	x = m.ExcPending
	if x == 0 {
		a = w
		goto a
	}
	return 0
}
func Fn23612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, d, f, g, r, h, j, e, s, t, w, x, y, k, l i
	var n, o, c i
	q = m.G0
	b = q - 48
	m.G0 = b
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = f + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(r) < u(g) {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l2))) = g
	if h == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	j = h
c:
	e = Fn23601(m, l2, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e == 0 {
		c = d
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, b+12, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = d
		goto a
	}
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(l) < u(k) {
		goto d
	}
	n = l
e:
	*I(p.Add(a, u(l1))) = n
	o = j + -1
	if o != 0 {
		j = o
		goto c
	}
	c = 0
a:
	m.G0 = b + 48
	return c
b:
	return 0
d:
	n = k
	goto e
}
func Fn23955(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, b, d, k, l, e, g, n, o, q, r, s, h, t, w i
	var f i
	_ = o
	c = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 13, 1))))
	if k&8 != 0 {
		e = c
		goto c
	}
	Fn22891(m, d, l0, 1024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = d
c:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if n == 14814388 {
		f = c
		goto b
	}
	o = Fn45126(m, g, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	if r == 0 {
		f = c
		goto b
	}
	if e == 0 {
		goto d
	}
	Fn22890(m, e, l0, 1024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	h = 0
	Fn52178(m, 3098, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+12))
	f = w
b:
	m.G0 = b + 16
	return f
a:
	return 0
}
func Fn23974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, j, k, l, n, o, q, c, r, s, t, w, x i
	var d, y, e i
	_ = s
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 12, 16))) = l1
	g = *I(p.Add(a, base.MemoryEA32(m, u(l0), 868, 872)))
	h = *I(p.Add(a, v(u(l0))+860))
	j = Fn23960(m, l0, b+12, b+8, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, v(u(b))+8))
	o = Fn23975(m, l0, l, n, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		e = 0
		goto c
	}
b:
	c = l0 + 776
	r = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4584, 4588)))
	if r != 0 {
		goto d
	}
	s = Fn28317(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	Fn23920(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15023(m, c, 0, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 1
	Fn15023(m, c, d, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn24111(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, k, l, n, o, d, q, r, s i
	_ = g
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10283968
	Fn24205(m, l0, 0, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	g = Fn24206(m, l0+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if c == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+80))
	m.T0[c].(func(*base.Module, i))(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
c:
	o = *I(p.Add(a, v(u(l0))+76))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if d == 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+64))
	m.T0[d].(func(*base.Module, i))(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
e:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, l, e, s, t, f, w, n, g, c i
	var x, y, d, o, k j
	q = l6
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = x
	r = 12
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = e
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	t = 256
	*H(p.Add(a, v(u(l0))+96)) = h(t)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		n = f
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = o
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = g
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = l4
	*B(p.Add(a, v(u(l0))+192)) = b(q)
	*I(p.Add(a, v(u(l0))+188)) = c
	*I(p.Add(a, v(u(l0))+184)) = l3
	*I(p.Add(a, v(u(l0))+180)) = l5
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = 15060140
	*J(p.Add(a, v(u(l0))+160)) = k
	*I(p.Add(a, u(l0))) = 10082652
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, q, r, b, d, s, g, h, k, l, t, w, x, e i
	var y, f i
	var z, A j
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = Fn16390(m, o, 20000, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		f = 1
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(b))+136)) = z | A
	d = *I(p.Add(a, v(u(b))+72))
	s = *I(p.Add(a, v(u(b))+76))
	if d != s {
		e = d
		goto c
	}
	g = 1
	h = d << (uint(g) % 32)
	k = 20
	if u(k) < u(h) {
		goto d
	}
	l = k
e:
	t = Fn23851(m, b+64, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		f = g
		goto b
	}
	x = *I(p.Add(a, v(u(b))+72))
	e = x
c:
	*I(p.Add(a, v(u(b))+72)) = e + 1
	y = *I(p.Add(a, v(u(b))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+e<<2)), 0, 4))) = l0 + 32
	f = 0
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	l = h
	goto e
}
func Fn24601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, q, r, b, d, s, g, h, k, l, t, w, x, e i
	var y, f i
	var z, A j
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = Fn16390(m, o, 20000, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		f = 1
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(b))+136)) = z | A
	d = *I(p.Add(a, v(u(b))+88))
	s = *I(p.Add(a, v(u(b))+92))
	if d != s {
		e = d
		goto c
	}
	g = 1
	h = d << (uint(g) % 32)
	k = 20
	if u(k) < u(h) {
		goto d
	}
	l = k
e:
	t = Fn23852(m, b+80, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		f = g
		goto b
	}
	x = *I(p.Add(a, v(u(b))+88))
	e = x
c:
	*I(p.Add(a, v(u(b))+88)) = e + 1
	y = *I(p.Add(a, v(u(b))+84))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+e<<2)), 0, 4))) = l0 + 32
	f = 0
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	l = h
	goto e
}
func Fn24604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, q, r, b, d, s, g, h, k, l, t, w, x, e i
	var y, f i
	var z, A j
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = Fn16390(m, o, 20000, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		f = 1
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(b))+136)) = z | A
	d = *I(p.Add(a, v(u(b))+56))
	s = *I(p.Add(a, v(u(b))+60))
	if d != s {
		e = d
		goto c
	}
	g = 1
	h = d << (uint(g) % 32)
	k = 20
	if u(k) < u(h) {
		goto d
	}
	l = k
e:
	t = Fn23850(m, b+48, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		f = g
		goto b
	}
	x = *I(p.Add(a, v(u(b))+56))
	e = x
c:
	*I(p.Add(a, v(u(b))+56)) = e + 1
	y = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+e<<2)), 0, 4))) = l0 + 32
	f = 0
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	l = h
	goto e
}
func Fn25138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, k, l, n, o, q, f, g, r, s, t, h, w, d i
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1442, 1))))
	if k&1 == e {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 352, 4)))
	if n != 0 {
		d = e
		goto a
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 616, 4)))
	*I(p.Add(a, v(u(c))+8)) = c + 15
	Fn25139(m, q, l1, c+8)
	a = m.M
	f = i(*B(p.Add(a, v(u(c))+15)))
	if f != 1 {
		d = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if r != 0 {
		goto b
	}
	h = 9359917
c:
	*I(p.Add(a, u(c))) = h
	Fn52178(m, 1175, 0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	d = f
a:
	m.G0 = c + 16
	return d
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 200, 4)))
	h = t
	goto c
d:
	return 0
}
func Fn25311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, e, f, n, o, c, q, g, d, h, r, j, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(k) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = (l1*36 + 7) & -8
	if u(l-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	n = Fn52150(m, b, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto c
	}
	return 0
d:
	q = *I(p.Add(a, v(u(l0))+8))
	if q == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	r = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, c+d, r+d, i(36))
	j = h + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(s) {
		d = d + 36
		h = j
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn25534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, o, g, e, q, f, r, s, t, w, x, y, h, z i
	var A, k, d i
	var l j
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == c {
		d = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		d = c
		goto a
	}
	e = g
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if f == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	l = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 300, 4)))
	*J(p.Add(a, u(b))) = l
	if t != 0 {
		goto e
	}
	h = 6
f:
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, f, b, h, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == 0 {
		goto b
	}
	d = 1
a:
	m.G0 = b + 16
	return d
g:
	d = c
	goto a
b:
	k = *I(p.Add(a, u(e)))
	if k != 0 {
		e = k
		goto d
	}
	goto g
c:
	return 0
e:
	h = 5
	goto f
}
func Fn25740(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var l, d, n, o, g, q, r, s, t, w, x, h, y, z, A, B i
	var C, b i
	var c, k, e, f j
	_ = C
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 2))))
	if 1 < u(l) {
		b = 0
		goto a
	}
	d = 0
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 680, 4)))
	g = m.T0[o].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	c = m.T0[s].(func(*base.Module, i) j)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 680, 4)))
	h = m.T0[x].(func(*base.Module, i, i) i)(m, l0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	k = m.T0[A].(func(*base.Module, i) j)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = base.B2i32(c&l1 == 0)
	if c&l1 == 0 {
		goto c
	}
	e = k
d:
	if e&l2 == 0 {
		b = d
		goto a
	}
	if c&l1 == 0 {
		goto e
	}
	f = c
f:
	if f&l1 == 0 {
		b = d
		goto a
	}
	if f&l2 != 0 {
		b = d
		goto a
	}
	b = base.B2i32(e&l1 == 0)
a:
	return b
b:
	return 0
c:
	e = c
	goto d
e:
	f = k
	goto f
}
func Fn25757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, e, f, n, o, c, q, g, d, h, r, j, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(k) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 * 72
	if u(l-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = e + f
	c = e
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	n = Fn52150(m, b, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto c
	}
	return 0
d:
	q = *I(p.Add(a, v(u(l0))+8))
	if q == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	r = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, c+d, r+d, i(72))
	j = h + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(s) {
		d = d + 72
		h = j
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn25862(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) float64 {
	a := m.M
	var k, b, l, n i
	var c, o, e, f, q, r, g, h, s, j d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	switch b {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	if b != 101 {
		j = d(0)
		goto f
	}
b:
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	j = base.F64_mul(base.F64_mul(l1, l2), s)
f:
	return j
d:
	r = Fn18673(m, l0, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = base.F64_sub(d(1), r)
	if base.F64_lt(g, d(0.1)) != 0 {
		goto g
	}
	h = g
h:
	return base.F64_mul(l1, h)
e:
	q = Fn18673(m, l0, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return base.F64_mul(l1, q)
c:
	c = d(1)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	e = base.F64_mul(l2, o)
	if base.F64_lt(e, c) != 0 {
		goto i
	}
	f = e
j:
	return base.F64_mul(l1, f)
i:
	f = c
	goto j
a:
	return d(0)
g:
	h = d(0.1)
	goto h
}
func Fn26632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, s, d, e, t, w, x i
	var y j
	_, _, _, _ = k, n, r, w
	f = m.G0
	c = f - 32
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if g != 1 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != 0 {
		goto b
	}
	k = Fn28764(m, l2, 1529429, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28764(m, l2, 1017055, 8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return
b:
	q = *I(p.Add(a, v(u(l1))+12))
	if q == 0 {
		goto c
	}
	r = Fn28764(m, l2, 1529939, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = e
	y = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(c))+12)) = y
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = Fn44023(m, t, e, c+12, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return
}
func Fn26697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, l, n, o, q, r, s, g, t, w, b, h, j, x, y i
	var k, c, z, A, B, C, D, d i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 132, 4)))
	if e != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(f))+8))
	b = l
d:
	if b == 0 {
		goto f
	}
	h = 1
	j = 0
	x = Fn15133(m, l1, h, b, j, -1, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	d = h
c:
	return d
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if q == 0 {
		b = g
		goto d
	}
	t = Fn15245(m, l1, 512)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = 1
		goto c
	}
	b = g
	goto d
a:
	return 0
b:
	C = Fn26698(m, l1, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
f:
	k = 1
	c = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	A = Fn15060(m, l1, k, z, c, c, c, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = k
		goto c
	}
	goto b
	goto b
}
func Fn27047(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, b, k, d, C, D, E, l, n, o, q, r, s i
	var t, w, x, e, f, F, G, H, y, z, A i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == 0 {
		goto a
	}
	j = 0
	c = g
	b = h
	k = j
	d = j
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = d
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 1))))
	if C != 1 {
		goto d
	}
	D = Fn16375(m, b, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	l = D + d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o != 0 {
		c = n
		b = o
		d = l
		goto b
	}
	if k&1 == 0 {
		goto a
	}
	s = l
e:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if w == 0 {
		goto a
	}
	x = t
	e = w
	f = s
f:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))))
	if F != 0 {
		y = f
		goto g
	}
	*I(p.Add(a, v(u(e))+76)) = f
	G = Fn16375(m, e, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	y = G + f
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 0 {
		x = z
		e = A
		f = y
		goto f
	}
a:
	return
h:
	s = d
	goto e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r != 0 {
		c = q
		b = r
		k = 1
		goto b
	}
	goto h
c:
	return
}
func Fn27365(m *base.Module) {
	a := m.M
	var k, e, f, l, n, c, b, g, o, d, q, h, r, j i
	k = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	if e == k {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
		if f == 0 {
		} else {
			l = m.G1
			n = m.G4
			c = f
			for {
				b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
				if o == 0 {
				} else {
					if b == 0 {
					} else {
						d = b
						for {
							q = *I(p.Add(a, v(u(g))+20))
							h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
							r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
							if q != r {
							} else {
								*I(p.Add(a, v(u(h))+20)) = 0
							}
							j = *I(p.Add(a, u(d)))
							if j != 0 {
								d = j
								continue
							}
							break
							break
						}
					}
					*I(p.Add(a, base.MemoryEA(m, v(u(l+428)), 0, 4))) = 1
					*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 52
				}
				if b != 0 {
					c = b
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn27574(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A j
	_ = f
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[d].(func(*base.Module, i))(m, 17907332)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17908312, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17909280, 4)))
	l = Fn27575(m, g, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	w = *I(p.Add(a, k[18]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, 17907332)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return l
a:
	return 0
b:
	o = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, 17907332)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(A)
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
c:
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
func Fn27578(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A j
	_ = f
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	m.T0[d].(func(*base.Module, i))(m, 17907332)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17918960, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17919928, 4)))
	l = Fn27575(m, g, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	w = *I(p.Add(a, k[18]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, 17907332)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return l
a:
	return 0
b:
	o = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17907332, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, 17907332)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		{
			m.ExcTag = u(o)
			m.ExcVals[0] = v(A)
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
c:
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
func Fn28145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, j, k, l, c, n, o, q, r, f, s, t, w, x, y, d i
	var e, g, z, A, C, D, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if j != 0 {
		h = b
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 280, 4)))
	c = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if o == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+12))
	d = q
	e = r
c:
	g = Fn9798(m, 168)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	return 0
b:
	return h
a:
	return 0
d:
	f = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		d = 9359917
		e = f
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	d = y
	e = f
	goto c
e:
	A = *I(p.Add(a, v(u(l0))+20))
	C = Fn26600(m, g, l3, l1, e, A, d, l2, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
	goto b
}
func Fn29063(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var D j
	var E, F, G, c, g, H, K, h, d, r, l, L, s, N, t, w i
	var O, P, x, Q, R, S, T, e, n, U, V, o, f, y, q, W i
	var z, X, A, C, Y, Z i
	_, _ = O, Y
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	if D <= l2 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch E {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if S != 1 {
		goto a
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(T)
	*I(p.Add(a, v(u(l0))+4)) = 2
	e = 1544
	n = 0
	U = *I(p.Add(a, v(u(l1))+1756))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 52, 4)))
	o = n
	f = -40
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[17]))), 0, 4)))
	if e < q {
		goto c
	}
	if y+q <= e {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	z = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+(e-q)<<(uint(z)%32)+o<<(uint(z)%32))), 0, 4)))
	C = X
i:
	Y = Fn24115(m, l1, e, n, n, C, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
a:
	return
g:
	F = *I(p.Add(a, v(u(l1))+1024))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	switch G + -122 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
d:
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(R)
	return
k:
	x = 0
	Fn52178(m, 1589, x, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto d
j:
	c = 1588
	g = 0
	H = *I(p.Add(a, v(u(l1))+1756))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	h = g
	d = -40
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[17]))), 0, 4)))
	if c < l {
		goto e
	}
	if r+l <= c {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	s = 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+(c-l)<<(uint(s)%32)+h<<(uint(s)%32))), 0, 4)))
	w = N
m:
	O = Fn24115(m, l1, c, g, g, w, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto d
n:
	w = 433701
	goto m
e:
	t = d + 4
	if t != 0 {
		h = r + h
		d = t
		goto l
	}
	goto n
b:
	return
f:
	C = 433701
	goto i
c:
	A = f + 4
	if A != 0 {
		o = y + o
		f = A
		goto h
	}
	goto f
	goto f
}
func Fn29205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, d, w, x, y, z, q, A i
	var C, r, s i
	var t j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = y
	*J(p.Add(a, u(d))) = t
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	z = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	A = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, A, d)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = C + 1
	r = d
	s = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		r = c
		s = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn29694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn29673(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn29673(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn29673(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn29729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn29713(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn29713(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn29713(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn30022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn30045(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn30133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn30116(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn30116(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn30116(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn30167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn30151(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn30151(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn30151(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn30248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn30267(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn30323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 144
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 144
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(144))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -144
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(144))
a:
	m.G0 = b + 144
	return
f:
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, b, i(144))
	k = 144
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*144
	J = 0
	l = a + J
	N = Fn30305(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(144))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(144))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*144
	O = Fn30305(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(144))
b:
	m.G0 = c + 144
	goto a
d:
	z = x + 288
	A = Fn30305(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn30354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 144
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 144
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(144))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -144
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(144))
a:
	m.G0 = b + 144
	return
f:
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, b, i(144))
	k = 144
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*144
	J = 0
	l = a + J
	N = Fn30338(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(144))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(144))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*144
	O = Fn30338(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(144))
b:
	m.G0 = c + 144
	goto a
d:
	z = x + 288
	A = Fn30338(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn30769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn30751(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn30751(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn30751(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn30991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, C, D, E, F, ay, az, aA, z, G, H, K, L, aB, aC, aD i
	var h, N, aE, b, k, O, l, P, Q, R, S, T, U, V, W, X i
	var aF, aG, aH, A, aI, c, n, Y, o, Z, aa, ab, ac, aJ, d, q i
	var ad, r, ae, af, ag, ah, aK, e, s, ai, t, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, aL, aM, aN, B, aO, f, w, at, x, au, av i
	var aw, ax, y i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 j
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = 44
	E = g + D
	F = C + D
	ay = Fn29683(m, E, F)
	a = m.M
	if ay == 0 {
		goto f
	}
	z = 1
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = 44
	K = G + H
	L = g + H
	aB = Fn29683(m, K, L)
	a = m.M
	if aB == 0 {
		goto g
	}
	h = 1
c:
	if z != 0 {
		goto h
	}
	N = 0
	if h == N {
		y = N
		goto a
	}
	aE = m.G0
	b = aE - 176
	m.G0 = b
	k = *I(p.Add(a, v(u(l2))+4))
	O = b + 168
	l = *I(p.Add(a, v(u(l1))+4))
	P = l + 16
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = aQ
	Q = l + 24
	base.MemoryCopy(m, b+8, Q, i(144))
	R = k + 16
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(P))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, v(u(l))+8)) = aS
	S = k + 24
	base.MemoryCopy(m, Q, S, i(144))
	aT = *J(p.Add(a, u(O)))
	*J(p.Add(a, u(R))) = aT
	aU = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(k))+8)) = aU
	base.MemoryCopy(m, S, b+8, i(144))
	m.G0 = b + 176
	T = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, v(u(l0))+4))
	V = 44
	W = T + V
	X = U + V
	aF = Fn29683(m, W, X)
	a = m.M
	if aF == 0 {
		goto i
	}
	A = 1
d:
	if A == 0 {
		y = 1
		goto a
	}
	aI = m.G0
	c = aI - 176
	m.G0 = c
	n = *I(p.Add(a, v(u(l1))+4))
	Y = c + 168
	o = *I(p.Add(a, v(u(l0))+4))
	Z = o + 16
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = aW
	aa = o + 24
	base.MemoryCopy(m, c+8, aa, i(144))
	ab = n + 16
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(Z))) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(o))+8)) = aY
	ac = n + 24
	base.MemoryCopy(m, aa, ac, i(144))
	aZ = *J(p.Add(a, u(Y)))
	*J(p.Add(a, u(ab))) = aZ
	a0 = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(n))+8)) = a0
	base.MemoryCopy(m, ac, c+8, i(144))
	m.G0 = c + 176
	return 1
f:
	az = Fn29684(m, E, F)
	a = m.M
	if az == 0 {
		z = 0
		goto b
	}
	aA = Fn31003(m, g, C)
	a = m.M
	z = aA
	goto b
g:
	aC = Fn29684(m, K, L)
	a = m.M
	if aC == 0 {
		h = 0
		goto c
	}
	aD = Fn31003(m, G, g)
	a = m.M
	h = aD
	goto c
a:
	return y
h:
	if h == 0 {
		goto j
	}
	aJ = m.G0
	d = aJ - 176
	m.G0 = d
	q = *I(p.Add(a, v(u(l2))+4))
	ad = d + 168
	r = *I(p.Add(a, v(u(l0))+4))
	ae = r + 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = a1
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = a2
	af = r + 24
	base.MemoryCopy(m, d+8, af, i(144))
	ag = q + 16
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(ae))) = a3
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(r))+8)) = a4
	ah = q + 24
	base.MemoryCopy(m, af, ah, i(144))
	a5 = *J(p.Add(a, u(ad)))
	*J(p.Add(a, u(ag))) = a5
	a6 = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(q))+8)) = a6
	base.MemoryCopy(m, ah, d+8, i(144))
	m.G0 = d + 176
	return 1
i:
	aG = Fn29684(m, W, X)
	a = m.M
	if aG == 0 {
		A = 0
		goto d
	}
	aH = Fn31003(m, T, U)
	a = m.M
	A = aH
	goto d
j:
	aK = m.G0
	e = aK - 176
	m.G0 = e
	s = *I(p.Add(a, v(u(l1))+4))
	ai = e + 168
	t = *I(p.Add(a, v(u(l0))+4))
	aj = t + 16
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = a8
	ak = t + 24
	base.MemoryCopy(m, e+8, ak, i(144))
	al = s + 16
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(aj))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*J(p.Add(a, v(u(t))+8)) = ba
	am = s + 24
	base.MemoryCopy(m, ak, am, i(144))
	bb = *J(p.Add(a, u(ai)))
	*J(p.Add(a, u(al))) = bb
	bc = *J(p.Add(a, v(u(e))+160))
	*J(p.Add(a, v(u(s))+8)) = bc
	base.MemoryCopy(m, am, e+8, i(144))
	m.G0 = e + 176
	an = 1
	ao = *I(p.Add(a, v(u(l2))+4))
	ap = *I(p.Add(a, v(u(l1))+4))
	aq = 44
	ar = ao + aq
	as = ap + aq
	aL = Fn29683(m, ar, as)
	a = m.M
	if aL == 0 {
		goto k
	}
	B = 1
e:
	if B == 0 {
		y = an
		goto a
	}
	aO = m.G0
	f = aO - 176
	m.G0 = f
	w = *I(p.Add(a, v(u(l2))+4))
	at = f + 168
	x = *I(p.Add(a, v(u(l1))+4))
	au = x + 16
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = be
	av = x + 24
	base.MemoryCopy(m, f+8, av, i(144))
	aw = w + 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = bf
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(x))+8)) = bg
	ax = w + 24
	base.MemoryCopy(m, av, ax, i(144))
	bh = *J(p.Add(a, u(at)))
	*J(p.Add(a, u(aw))) = bh
	bi = *J(p.Add(a, v(u(f))+160))
	*J(p.Add(a, v(u(w))+8)) = bi
	base.MemoryCopy(m, ax, f+8, i(144))
	m.G0 = f + 176
	y = an
	goto a
k:
	aM = Fn29684(m, ar, as)
	a = m.M
	if aM == 0 {
		B = 0
		goto e
	}
	aN = Fn31003(m, ao, ap)
	a = m.M
	B = aN
	goto e
}
func Fn31390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, t, c, e, f, g, b, h, w, q, r, s i
	var x, k, y d
	var z, A, B j
	if l3 < 2 {
		goto a
	}
	l = i(u(l3+-2) >> 1)
	n = l0 + l<<5
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	if base.F64_gt(x, k) == 0 {
		goto a
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	o = l1 + -32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = o
	g = l
	h = n
	c = e
	f = g
	b = h
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = A
	q = 24
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = B
	if f == 0 {
		goto c
	}
	r = i(u(f+-1) >> 1)
	s = l0 + r<<5
	y = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if base.F64_gt(y, k) != 0 {
		e = b
		g = r
		h = s
		c = e
		f = g
		b = h
		goto b
	}
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	*J(p.Add(a, v(u(b))+16)) = z
	*I(p.Add(a, u(b))) = t
a:
	return
}
func Fn32224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, l, e, n, f, o, q, g, h, r, j, d, s, t, w i
	var x i
	_ = t
	k = m.G0
	c = k - 32
	m.G0 = c
	Fn32227(m, c+16, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(c))+8)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = f
	o = Fn32243(m, c+16, c)
	a = m.M
	if o^1 != 0 {
		goto c
	}
	m.G0 = c + 32
	return
a:
	return
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	g = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(c))) = g
	if q != 0 {
		goto d
	}
	h = 24
e:
	*I(p.Add(a, v(u(c))+4)) = g + h
	r = m.G0
	j = 48
	d = r - j
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn32171(m, d, c, s)
	a = m.M
	Fn30839(m, l1, d)
	a = m.M
	m.G0 = d + j
	t = Fn32232(m, l2, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn32230(m, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	h = 0
	goto e
}
func Fn32806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn32788(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn32788(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn32788(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn32950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn32976(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn33023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, C, D, E, F, ay, az, aA, z, G, H, K, L, aB, aC, aD i
	var h, N, aE, b, k, O, l, P, Q, R, S, T, U, V, W, X i
	var aF, aG, aH, A, aI, c, n, Y, o, Z, aa, ab, ac, aJ, d, q i
	var ad, r, ae, af, ag, ah, aK, e, s, ai, t, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, aL, aM, aN, B, aO, f, w, at, x, au, av i
	var aw, ax, y i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 j
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = 44
	E = g + D
	F = C + D
	ay = Fn29683(m, E, F)
	a = m.M
	if ay == 0 {
		goto f
	}
	z = 1
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = 44
	K = G + H
	L = g + H
	aB = Fn29683(m, K, L)
	a = m.M
	if aB == 0 {
		goto g
	}
	h = 1
c:
	if z != 0 {
		goto h
	}
	N = 0
	if h == N {
		y = N
		goto a
	}
	aE = m.G0
	b = aE - 176
	m.G0 = b
	k = *I(p.Add(a, v(u(l2))+4))
	O = b + 168
	l = *I(p.Add(a, v(u(l1))+4))
	P = l + 16
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = aQ
	Q = l + 24
	base.MemoryCopy(m, b+8, Q, i(144))
	R = k + 16
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(P))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, v(u(l))+8)) = aS
	S = k + 24
	base.MemoryCopy(m, Q, S, i(144))
	aT = *J(p.Add(a, u(O)))
	*J(p.Add(a, u(R))) = aT
	aU = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(k))+8)) = aU
	base.MemoryCopy(m, S, b+8, i(144))
	m.G0 = b + 176
	T = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, v(u(l0))+4))
	V = 44
	W = T + V
	X = U + V
	aF = Fn29683(m, W, X)
	a = m.M
	if aF == 0 {
		goto i
	}
	A = 1
d:
	if A == 0 {
		y = 1
		goto a
	}
	aI = m.G0
	c = aI - 176
	m.G0 = c
	n = *I(p.Add(a, v(u(l1))+4))
	Y = c + 168
	o = *I(p.Add(a, v(u(l0))+4))
	Z = o + 16
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = aW
	aa = o + 24
	base.MemoryCopy(m, c+8, aa, i(144))
	ab = n + 16
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(Z))) = aX
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(o))+8)) = aY
	ac = n + 24
	base.MemoryCopy(m, aa, ac, i(144))
	aZ = *J(p.Add(a, u(Y)))
	*J(p.Add(a, u(ab))) = aZ
	a0 = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, v(u(n))+8)) = a0
	base.MemoryCopy(m, ac, c+8, i(144))
	m.G0 = c + 176
	return 1
f:
	az = Fn29684(m, E, F)
	a = m.M
	if az == 0 {
		z = 0
		goto b
	}
	aA = Fn33035(m, g, C)
	a = m.M
	z = aA
	goto b
g:
	aC = Fn29684(m, K, L)
	a = m.M
	if aC == 0 {
		h = 0
		goto c
	}
	aD = Fn33035(m, G, g)
	a = m.M
	h = aD
	goto c
a:
	return y
h:
	if h == 0 {
		goto j
	}
	aJ = m.G0
	d = aJ - 176
	m.G0 = d
	q = *I(p.Add(a, v(u(l2))+4))
	ad = d + 168
	r = *I(p.Add(a, v(u(l0))+4))
	ae = r + 16
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = a1
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = a2
	af = r + 24
	base.MemoryCopy(m, d+8, af, i(144))
	ag = q + 16
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(ae))) = a3
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(r))+8)) = a4
	ah = q + 24
	base.MemoryCopy(m, af, ah, i(144))
	a5 = *J(p.Add(a, u(ad)))
	*J(p.Add(a, u(ag))) = a5
	a6 = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(q))+8)) = a6
	base.MemoryCopy(m, ah, d+8, i(144))
	m.G0 = d + 176
	return 1
i:
	aG = Fn29684(m, W, X)
	a = m.M
	if aG == 0 {
		A = 0
		goto d
	}
	aH = Fn33035(m, T, U)
	a = m.M
	A = aH
	goto d
j:
	aK = m.G0
	e = aK - 176
	m.G0 = e
	s = *I(p.Add(a, v(u(l1))+4))
	ai = e + 168
	t = *I(p.Add(a, v(u(l0))+4))
	aj = t + 16
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = a7
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = a8
	ak = t + 24
	base.MemoryCopy(m, e+8, ak, i(144))
	al = s + 16
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(aj))) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*J(p.Add(a, v(u(t))+8)) = ba
	am = s + 24
	base.MemoryCopy(m, ak, am, i(144))
	bb = *J(p.Add(a, u(ai)))
	*J(p.Add(a, u(al))) = bb
	bc = *J(p.Add(a, v(u(e))+160))
	*J(p.Add(a, v(u(s))+8)) = bc
	base.MemoryCopy(m, am, e+8, i(144))
	m.G0 = e + 176
	an = 1
	ao = *I(p.Add(a, v(u(l2))+4))
	ap = *I(p.Add(a, v(u(l1))+4))
	aq = 44
	ar = ao + aq
	as = ap + aq
	aL = Fn29683(m, ar, as)
	a = m.M
	if aL == 0 {
		goto k
	}
	B = 1
e:
	if B == 0 {
		y = an
		goto a
	}
	aO = m.G0
	f = aO - 176
	m.G0 = f
	w = *I(p.Add(a, v(u(l2))+4))
	at = f + 168
	x = *I(p.Add(a, v(u(l1))+4))
	au = x + 16
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = bd
	be = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = be
	av = x + 24
	base.MemoryCopy(m, f+8, av, i(144))
	aw = w + 16
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = bf
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(x))+8)) = bg
	ax = w + 24
	base.MemoryCopy(m, av, ax, i(144))
	bh = *J(p.Add(a, u(at)))
	*J(p.Add(a, u(aw))) = bh
	bi = *J(p.Add(a, v(u(f))+160))
	*J(p.Add(a, v(u(w))+8)) = bi
	base.MemoryCopy(m, ax, f+8, i(144))
	m.G0 = f + 176
	y = an
	goto a
k:
	aM = Fn29684(m, ar, as)
	a = m.M
	if aM == 0 {
		B = 0
		goto e
	}
	aN = Fn33035(m, ao, ap)
	a = m.M
	B = aN
	goto e
}
func Fn33172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn33198(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn33253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn33268(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn33298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn33314(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn33375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, t, c, e, f, g, b, h, w, q, r, s i
	var x, k, y d
	var z, A, B j
	if l3 < 2 {
		goto a
	}
	l = i(u(l3+-2) >> 1)
	n = l0 + l<<5
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	if base.F64_gt(x, k) == 0 {
		goto a
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-16)), 0, 8)))
	o = l1 + -32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = o
	g = l
	h = n
	c = e
	f = g
	b = h
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = A
	q = 24
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = B
	if f == 0 {
		goto c
	}
	r = i(u(f+-1) >> 1)
	s = l0 + r<<5
	y = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8)))
	if base.F64_gt(y, k) != 0 {
		e = b
		g = r
		h = s
		c = e
		f = g
		b = h
		goto b
	}
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	*J(p.Add(a, v(u(b))+16)) = z
	*I(p.Add(a, u(b))) = t
a:
	return
}
func Fn34183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var h, a, j, d, k, e, l, n, f, g, o, q, r, s i
	_ = q
	h = m.G0
	a = h - 32
	m.G0 = a
	Fn34186(m, a+16, l0)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = d
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(c, v(u(a))+4)) = e
	*I(p.Add(c, u(a))) = e
	l = Fn34202(m, a+16, a)
	c = m.M
	if l^1 != 0 {
		goto c
	}
	m.G0 = a + 32
	return
a:
	return
c:
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
	f = *I(p.Add(c, v(u(a))+24))
	*I(p.Add(c, u(a))) = f
	if n != 0 {
		goto d
	}
	g = 24
e:
	*I(p.Add(c, v(u(a))+4)) = f + g
	Fn34190(m, l3, l1, a)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn34191(m, l2, a+16)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn34189(m, a+16)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	g = 0
	goto e
}
func Fn34425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn34435(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn35084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, d, f, g, h, k, l, n, o, q, b, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_, _ = z, C
	e = m.G0
	c = e - 32
	m.G0 = c
	d = l0 + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	h = base.I32_div_s(f-g, i(24))
	k = Fn31900(m, l0, h+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	q = base.I32_div_s(n-o, i(24))
	b = Fn31901(m, c+12, k, q, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn35085(m, d, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = w + 24
	Fn31903(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(l0))+4))
	C = Fn31904(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 32
	return B
c:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn31904(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
a:
	return 0
b:
	goto a
}
func Fn35657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, l, e, n, f, o, q, g, h, r, j, d, s, t, w i
	var x i
	_ = t
	k = m.G0
	c = k - 32
	m.G0 = c
	Fn35659(m, c+16, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(c))+8)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = f
	o = Fn32243(m, c+16, c)
	a = m.M
	if o^1 != 0 {
		goto c
	}
	m.G0 = c + 32
	return
a:
	return
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	g = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(c))) = g
	if q != 0 {
		goto d
	}
	h = 24
e:
	*I(p.Add(a, v(u(c))+4)) = g + h
	r = m.G0
	j = 48
	d = r - j
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn32171(m, d, c, s)
	a = m.M
	Fn30839(m, l1, d)
	a = m.M
	m.G0 = d + j
	t = Fn32232(m, l2, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn32230(m, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	h = 0
	goto e
}
func Fn35817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn35835(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn35996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var h, a, j, d, k, e, l, n, f, g, o, q, r, s i
	_ = q
	h = m.G0
	a = h - 32
	m.G0 = a
	Fn35998(m, a+16, l0)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(d)
	*I(p.Add(c, v(u(a))+8)) = d
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(c, v(u(a))+4)) = e
	*I(p.Add(c, u(a))) = e
	l = Fn34202(m, a+16, a)
	c = m.M
	if l^1 != 0 {
		goto c
	}
	m.G0 = a + 32
	return
a:
	return
c:
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
	f = *I(p.Add(c, v(u(a))+24))
	*I(p.Add(c, u(a))) = f
	if n != 0 {
		goto d
	}
	g = 24
e:
	*I(p.Add(c, v(u(a))+4)) = f + g
	Fn36000(m, l3, l1, a)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn34191(m, l2, a+16)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn34189(m, a+16)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	g = 0
	goto e
}
func Fn37039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, aC, b, aD, t, w, n, x, y, z, h, aE, c, aF, A, B i
	var o, C, E, s, aG, k, aH, e, aI, F, G, q, H, K, L, aJ i
	var aK, aL, l, aM, f, aN, N, O, r, P, Q, R, aO i
	var S, aP, T, aQ, U, V, aR, W, aS, X, Y, aT, Z, aU, aa, ab d
	var aV, ac, aW, ad, ae, aX, af, aY, ag, ah, aZ, ai, a0, aj, ak, a1 d
	var al, a2, am, an, a3, ao, a4, ap, aq, a5, ar, a6, as, at, a7, au d
	var a8, av, aw, a9, ax, ba, ay, az, bb, aA, bc, aB d
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs j
	var bt, bu, bv, bw j
	g = Fn36742(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = Fn36742(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = d(0)
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = bd | 2199023255552
	t = *I(p.Add(a, v(u(g))+8))
	if t == 0 {
		T = S
		goto c
	}
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	T = aP
c:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = be | 2199023255552
	w = *I(p.Add(a, v(u(b))+8))
	if w == 0 {
		U = S
		goto d
	}
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	U = aQ
d:
	bf = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = bf | 2199023255552
	n = *I(p.Add(a, v(u(g))+8))
	if base.F64_eq(T, U) != 0 {
		goto e
	}
	V = d(0)
	if n == 0 {
		W = V
		goto f
	}
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	W = aR
f:
	bg = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = bg | 2199023255552
	x = *I(p.Add(a, v(u(b))+8))
	if x == 0 {
		X = V
		goto g
	}
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	X = aS
g:
	z = base.F64_lt(W, X)
h:
	h = Fn36742(m, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = Fn36742(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ab = d(0)
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = bi | 2199023255552
	A = *I(p.Add(a, v(u(h))+8))
	if A == 0 {
		ac = ab
		goto i
	}
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ac = aV
i:
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = bj | 2199023255552
	B = *I(p.Add(a, v(u(c))+8))
	if B == 0 {
		ad = ab
		goto j
	}
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	ad = aW
j:
	bk = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, v(u(h))+16)) = bk | 2199023255552
	o = *I(p.Add(a, v(u(h))+8))
	if base.F64_eq(ac, ad) != 0 {
		goto k
	}
	ae = d(0)
	if o == 0 {
		af = ae
		goto l
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	af = aX
l:
	bl = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = bl | 2199023255552
	C = *I(p.Add(a, v(u(c))+8))
	if C == 0 {
		ag = ae
		goto m
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	ag = aY
m:
	s = base.F64_lt(af, ag)
n:
	if z != 0 {
		goto o
	}
	if s == 0 {
		goto b
	}
	Fn37037(m, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = Fn36742(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = Fn36742(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ak = d(0)
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(k))+16)) = bn | 2199023255552
	F = *I(p.Add(a, v(u(k))+8))
	if F == 0 {
		al = ak
		goto p
	}
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	al = a1
p:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = bo | 2199023255552
	G = *I(p.Add(a, v(u(e))+8))
	if G == 0 {
		am = ak
		goto q
	}
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	am = a2
q:
	bp = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = bp | 2199023255552
	q = *I(p.Add(a, v(u(k))+8))
	if base.F64_eq(al, am) != 0 {
		goto r
	}
	an = d(0)
	if q == 0 {
		ao = an
		goto s
	}
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	ao = a3
s:
	bq = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = bq | 2199023255552
	H = *I(p.Add(a, v(u(e))+8))
	if H == 0 {
		ap = an
		goto t
	}
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	ap = a4
t:
	L = base.F64_lt(ao, ap)
u:
	if L == 0 {
		goto b
	}
	Fn37037(m, l0, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		return
	}
a:
	return
e:
	Y = d(0)
	if n == 0 {
		Z = Y
		goto v
	}
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	Z = aT
v:
	bh = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = bh | 2199023255552
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		aa = Y
		goto w
	}
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	aa = aU
w:
	z = base.F64_lt(Z, aa)
	goto h
k:
	ah = d(0)
	if o == 0 {
		ai = ah
		goto x
	}
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	ai = aZ
x:
	bm = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = bm | 2199023255552
	E = *I(p.Add(a, v(u(c))+8))
	if E == 0 {
		aj = ah
		goto y
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	aj = a0
y:
	s = base.F64_lt(ai, aj)
	goto n
b:
	return
o:
	if s == 0 {
		goto z
	}
	Fn37037(m, l0, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return
r:
	aq = d(0)
	if q == 0 {
		ar = aq
		goto A
	}
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	ar = a5
A:
	br = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = br | 2199023255552
	K = *I(p.Add(a, v(u(e))+8))
	if K == 0 {
		as = aq
		goto B
	}
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	as = a6
B:
	L = base.F64_lt(ar, as)
	goto u
z:
	Fn37037(m, l0, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = Fn36742(m, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = Fn36742(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	at = d(0)
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(l))+16)) = bs | 2199023255552
	N = *I(p.Add(a, v(u(l))+8))
	if N == 0 {
		au = at
		goto C
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	au = a7
C:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(f))+16)) = bt | 2199023255552
	O = *I(p.Add(a, v(u(f))+8))
	if O == 0 {
		av = at
		goto D
	}
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	av = a8
D:
	bu = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(l))+16)) = bu | 2199023255552
	r = *I(p.Add(a, v(u(l))+8))
	if base.F64_eq(au, av) != 0 {
		goto E
	}
	aw = d(0)
	if r == 0 {
		ax = aw
		goto F
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	ax = a9
F:
	bv = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = bv | 2199023255552
	P = *I(p.Add(a, v(u(f))+8))
	if P == 0 {
		ay = aw
		goto G
	}
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	ay = ba
G:
	R = base.F64_lt(ax, ay)
H:
	if R == 0 {
		goto b
	}
	Fn37037(m, l1, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
E:
	az = d(0)
	if r == 0 {
		aA = az
		goto I
	}
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	aA = bb
I:
	bw = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = bw | 2199023255552
	Q = *I(p.Add(a, v(u(f))+8))
	if Q == 0 {
		aB = az
		goto J
	}
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	aB = bc
J:
	R = base.F64_lt(aA, aB)
	goto H
}
func Fn37247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 144
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 144
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(144))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -144
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(144))
a:
	m.G0 = b + 144
	return
f:
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, b, i(144))
	k = 144
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*144
	J = 0
	l = a + J
	N = Fn37229(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(144))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(144))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*144
	O = Fn37229(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(144))
b:
	m.G0 = c + 144
	goto a
d:
	z = x + 288
	A = Fn37229(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn37267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 144
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(144))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 144
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(144))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -144
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(144))
a:
	m.G0 = b + 144
	return
f:
	base.MemoryCopy(m, a, j, i(144))
	base.MemoryCopy(m, j, b, i(144))
	k = 144
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*144
	J = 0
	l = a + J
	N = Fn37251(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(144))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(144))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*144
	O = Fn37251(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(144))
b:
	m.G0 = c + 144
	goto a
d:
	z = x + 288
	A = Fn37251(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn38196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var r, e, f, g, h, j, k, a, l, n, o, q, s, t, c, b i
	r = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
c:
	g = 1
	h = f << (uint(g) % 32)
	j = h | g
	k = 168
	a = e + f*k
	l = a + k
	n = h + 2
	if l2 <= n {
		goto a
	}
	o = *I(p.Add(d, base.MemoryEA(m, v(u(a+272)), 0, 4)))
	q = *I(p.Add(d, base.MemoryEA(m, v(u(a+440)), 0, 4)))
	if o < q {
		goto d
	}
	if o != q {
		goto a
	}
	s = *I(p.Add(d, base.MemoryEA(m, v(u(a+276)), 0, 4)))
	t = *I(p.Add(d, base.MemoryEA(m, v(u(a+444)), 0, 4)))
	if t <= s {
		c = j
		b = l
		goto b
	}
d:
	c = n
	b = a + 336
b:
	base.MemoryCopy(m, e, b, i(164))
	if c <= r {
		e = b
		f = c
		goto c
	}
	return b
a:
	c = j
	b = l
	goto b
}
func Fn38249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, O, P, f, h, Q i
	var R, S, T, U, V, W, X, Y, Z, g, y, j, k, z, aa, A i
	var B, ab, e, ac, ad, C, E, F, ae, G, H, af, J, ag, K i
	var ah, ai, aj, ak, L, N d
	l = 100
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto d
	}
	f = base.B2i32(n < o)
a:
	if f != 0 {
		return 1
	}
	h = 0
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, u(c)))
	if Q != R {
		g = h
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if S != T {
		g = h
		goto b
	}
	U = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(c))+8))
	if U != V {
		g = h
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if W != X {
		g = h
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+4))
	Z = *I(p.Add(a, v(u(c))+4))
	g = base.B2i32(Y == Z)
b:
	if g != 0 {
		goto e
	}
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		f = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		f = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		f = base.B2i32(w < x)
		goto a
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, v(u(c))+12))
	f = base.B2i32(O < P)
	goto a
e:
	y = 120
	j = l0 + y
	k = l1 + y
	z = 0
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ah, ai)), d(50)) == z {
		A = z
		goto f
	}
	aa = Fn29690(m, j, k)
	a = m.M
	A = aa
f:
	if A == 0 {
		goto c
	}
	B = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aj
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(e))) = ak
	ac = Fn29370(m, e+8, e)
	a = m.M
	if ac == B {
		C = B
		goto g
	}
	ad = Fn29652(m, l0, l1)
	a = m.M
	C = ad
g:
	m.G0 = e + 16
	if C == 0 {
		goto c
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ae
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto i
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = af
i:
	return base.B2i32(G < J)
c:
	L = *D(p.Add(a, v(u(j))+16))
	N = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == 0 {
		goto j
	}
	ag = Fn29607(m, j, k)
	a = m.M
	K = ag
k:
	return K
j:
	K = base.F64_lt(L, N)
	goto k
}
func Fn38498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var r, e, f, g, h, j, k, a, l, n, o, q, s, t, c, b i
	r = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
c:
	g = 1
	h = f << (uint(g) % 32)
	j = h | g
	k = 168
	a = e + f*k
	l = a + k
	n = h + 2
	if l2 <= n {
		goto a
	}
	o = *I(p.Add(d, base.MemoryEA(m, v(u(a+272)), 0, 4)))
	q = *I(p.Add(d, base.MemoryEA(m, v(u(a+440)), 0, 4)))
	if o < q {
		goto d
	}
	if o != q {
		goto a
	}
	s = *I(p.Add(d, base.MemoryEA(m, v(u(a+276)), 0, 4)))
	t = *I(p.Add(d, base.MemoryEA(m, v(u(a+444)), 0, 4)))
	if t <= s {
		c = j
		b = l
		goto b
	}
d:
	c = n
	b = a + 336
b:
	base.MemoryCopy(m, e, b, i(164))
	if c <= r {
		e = b
		f = c
		goto c
	}
	return b
a:
	c = j
	b = l
	goto b
}
func Fn38562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, O, P, e, h, Q i
	var R, S, T, U, V, W, X, Y, Z, f, y, j, k, z, aa, A i
	var ab, B, g, C, ac, E, F, ad, G, H, ae, J, af, K i
	var ag, ah, L, N d
	l = 100
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto d
	}
	e = base.B2i32(n < o)
a:
	if e != 0 {
		return 1
	}
	h = 0
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, u(c)))
	if Q != R {
		f = h
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if S != T {
		f = h
		goto b
	}
	U = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(c))+8))
	if U != V {
		f = h
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if W != X {
		f = h
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+4))
	Z = *I(p.Add(a, v(u(c))+4))
	f = base.B2i32(Y == Z)
b:
	if f != 0 {
		goto e
	}
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		e = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		e = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		e = base.B2i32(w < x)
		goto a
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, v(u(c))+12))
	e = base.B2i32(O < P)
	goto a
e:
	y = 120
	j = l0 + y
	k = l1 + y
	z = 0
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ag, ah)), d(50)) == z {
		A = z
		goto f
	}
	aa = Fn29690(m, j, k)
	a = m.M
	A = aa
f:
	if A == 0 {
		goto c
	}
	ab = m.G0
	B = 32
	g = ab - B
	m.G0 = g
	C = g + 16
	Fn29877(m, l0, C)
	a = m.M
	Fn29877(m, l1, g)
	a = m.M
	ac = Fn29840(m, C, g)
	a = m.M
	m.G0 = g + B
	if ac == 0 {
		goto c
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ad
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = ae
h:
	return base.B2i32(G < J)
c:
	L = *D(p.Add(a, v(u(j))+16))
	N = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == 0 {
		goto i
	}
	af = Fn29607(m, j, k)
	a = m.M
	K = af
j:
	return K
i:
	K = base.F64_lt(L, N)
	goto j
}
func Fn38776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var r, e, f, g, h, j, k, a, l, n, o, q, s, t, c, b i
	r = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
c:
	g = 1
	h = f << (uint(g) % 32)
	j = h | g
	k = 168
	a = e + f*k
	l = a + k
	n = h + 2
	if l2 <= n {
		goto a
	}
	o = *I(p.Add(d, base.MemoryEA(m, v(u(a+272)), 0, 4)))
	q = *I(p.Add(d, base.MemoryEA(m, v(u(a+440)), 0, 4)))
	if o < q {
		goto d
	}
	if o != q {
		goto a
	}
	s = *I(p.Add(d, base.MemoryEA(m, v(u(a+276)), 0, 4)))
	t = *I(p.Add(d, base.MemoryEA(m, v(u(a+444)), 0, 4)))
	if t <= s {
		c = j
		b = l
		goto b
	}
d:
	c = n
	b = a + 336
b:
	base.MemoryCopy(m, e, b, i(164))
	if c <= r {
		e = b
		f = c
		goto c
	}
	return b
a:
	c = j
	b = l
	goto b
}
func Fn38831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn38815(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn38815(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn38815(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn38839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, O, P, f, h, Q i
	var R, S, T, U, V, W, X, Y, Z, g, y, j, k, z, aa, A i
	var B, ab, e, ac, ad, C, E, F, ae, G, H, af, J, ag, K i
	var ah, ai, aj, ak, L, N d
	l = 100
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto d
	}
	f = base.B2i32(n < o)
a:
	if f != 0 {
		return 1
	}
	h = 0
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, u(c)))
	if Q != R {
		g = h
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if S != T {
		g = h
		goto b
	}
	U = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(c))+8))
	if U != V {
		g = h
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if W != X {
		g = h
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+4))
	Z = *I(p.Add(a, v(u(c))+4))
	g = base.B2i32(Y == Z)
b:
	if g != 0 {
		goto e
	}
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		f = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		f = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		f = base.B2i32(w < x)
		goto a
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, v(u(c))+12))
	f = base.B2i32(O < P)
	goto a
e:
	y = 120
	j = l0 + y
	k = l1 + y
	z = 0
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ah, ai)), d(50)) == z {
		A = z
		goto f
	}
	aa = Fn29690(m, j, k)
	a = m.M
	A = aa
f:
	if A == 0 {
		goto c
	}
	B = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aj
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(e))) = ak
	ac = Fn29370(m, e+8, e)
	a = m.M
	if ac == B {
		C = B
		goto g
	}
	ad = Fn29652(m, l0, l1)
	a = m.M
	C = ad
g:
	m.G0 = e + 16
	if C == 0 {
		goto c
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ae
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto i
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = af
i:
	return base.B2i32(G < J)
c:
	L = *D(p.Add(a, v(u(j))+16))
	N = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == 0 {
		goto j
	}
	ag = Fn29607(m, j, k)
	a = m.M
	K = ag
k:
	return K
j:
	K = base.F64_lt(L, N)
	goto k
}
func Fn39019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var r, e, f, g, h, j, k, a, l, n, o, q, s, t, c, b i
	r = base.I32_div_s(l2+-2, i(2))
	e = l0
	f = 0
c:
	g = 1
	h = f << (uint(g) % 32)
	j = h | g
	k = 168
	a = e + f*k
	l = a + k
	n = h + 2
	if l2 <= n {
		goto a
	}
	o = *I(p.Add(d, base.MemoryEA(m, v(u(a+272)), 0, 4)))
	q = *I(p.Add(d, base.MemoryEA(m, v(u(a+440)), 0, 4)))
	if o < q {
		goto d
	}
	if o != q {
		goto a
	}
	s = *I(p.Add(d, base.MemoryEA(m, v(u(a+276)), 0, 4)))
	t = *I(p.Add(d, base.MemoryEA(m, v(u(a+444)), 0, 4)))
	if t <= s {
		c = j
		b = l
		goto b
	}
d:
	c = n
	b = a + 336
b:
	base.MemoryCopy(m, e, b, i(164))
	if c <= r {
		e = b
		f = c
		goto c
	}
	return b
a:
	c = j
	b = l
	goto b
}
func Fn39081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn39065(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn39065(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn39065(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn39089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, q, r, s, t, w, x, O, P, e, h, Q i
	var R, S, T, U, V, W, X, Y, Z, f, y, j, k, z, aa, A i
	var ab, B, g, C, ac, E, F, ad, G, H, ae, J, af, K i
	var ag, ah, L, N d
	l = 100
	b = l0 + l
	c = l1 + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n == o {
		goto d
	}
	e = base.B2i32(n < o)
a:
	if e != 0 {
		return 1
	}
	h = 0
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, u(c)))
	if Q != R {
		f = h
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if S != T {
		f = h
		goto b
	}
	U = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(c))+8))
	if U != V {
		f = h
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if W != X {
		f = h
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+4))
	Z = *I(p.Add(a, v(u(c))+4))
	f = base.B2i32(Y == Z)
b:
	if f != 0 {
		goto e
	}
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if q != r {
		e = base.B2i32(q < r)
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if s != t {
		e = base.B2i32(s < t)
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if w != x {
		e = base.B2i32(w < x)
		goto a
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = *I(p.Add(a, v(u(c))+12))
	e = base.B2i32(O < P)
	goto a
e:
	y = 120
	j = l0 + y
	k = l1 + y
	z = 0
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(ag, ah)), d(50)) == z {
		A = z
		goto f
	}
	aa = Fn29690(m, j, k)
	a = m.M
	A = aa
f:
	if A == 0 {
		goto c
	}
	ab = m.G0
	B = 32
	g = ab - B
	m.G0 = g
	C = g + 16
	Fn29877(m, l0, C)
	a = m.M
	Fn29877(m, l1, g)
	a = m.M
	ac = Fn29840(m, C, g)
	a = m.M
	m.G0 = g + B
	if ac == 0 {
		goto c
	}
	E = -1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(F) {
		G = E
		goto g
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10889172, 4)))
	G = ad
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(H) {
		J = E
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 10889172, 4)))
	J = ae
h:
	return base.B2i32(G < J)
c:
	L = *D(p.Add(a, v(u(j))+16))
	N = *D(p.Add(a, v(u(k))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(L, N)), d(50)) == 0 {
		goto i
	}
	af = Fn29607(m, j, k)
	a = m.M
	K = af
j:
	return K
i:
	K = base.F64_lt(L, N)
	goto j
}
func Fn39674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, d, c, f i
	var g, h, k, l, n, o j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	*I(p.Add(a, u(l0))) = l1
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = g
	d = 16
	c = l3 + 8
	h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = l1
	k = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
	*I(p.Add(a, v(u(l0))+48)) = l2
	n = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = n
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	Fn39691(m, l0+56, b+d, l1, l2, b+15)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = b + 32
	return l0
}
func Fn39713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn39698(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn39698(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn39698(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn39732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var K, b, L, e, f, s, t, v, w, x, g, y, z, A, B, C i
	var h, a, j, k, D, M, c, E, F, l, N, n, o, d, q, G i
	var r, H, I, O, J i
	K = m.G0
	b = K - 160
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	base.MemoryCopy(m, b, l0, i(160))
	L = base.I32_div_s(l3+-2, i(2))
	e = l0
	f = 0
c:
	s = 1
	t = f << (uint(s) % 32)
	v = t | s
	w = 160
	x = e + f*w
	g = x + w
	y = t + 2
	if y < l3 {
		goto d
	}
	h = v
	a = g
e:
	base.MemoryCopy(m, e, a, i(160))
	if h <= L {
		e = a
		f = h
		goto c
	}
	j = l1 + -160
	if a != j {
		goto f
	}
	base.MemoryCopy(m, a, b, i(160))
a:
	m.G0 = b + 160
	return
f:
	base.MemoryCopy(m, a, j, i(160))
	base.MemoryCopy(m, j, b, i(160))
	k = 160
	D = base.I32_div_s(a+k-l0, k)
	M = m.G0
	c = M - k
	m.G0 = c
	if D < 2 {
		goto b
	}
	E = i(u(D+-2) >> 1)
	F = l0 + E*160
	J = 0
	l = a + J
	N = Fn39717(m, l2, F, l)
	if N == J {
		goto b
	}
	base.MemoryCopy(m, c, l, i(160))
	o = E
	q = F
	r = l
	n = o
	d = q
	G = r
g:
	base.MemoryCopy(m, G, d, i(160))
	if n == 0 {
		goto h
	}
	H = i(u(n+-1) >> 1)
	I = l0 + H*160
	O = Fn39717(m, l2, I, c)
	if O != 0 {
		o = H
		q = I
		r = d
		n = o
		d = q
		G = r
		goto g
	}
h:
	base.MemoryCopy(m, d, c, i(160))
b:
	m.G0 = c + 160
	goto a
d:
	z = x + 320
	A = Fn39717(m, l2, g, z)
	if A != 0 {
		goto i
	}
	B = g
j:
	if A != 0 {
		goto k
	}
	C = v
l:
	h = C
	a = B
	goto e
i:
	B = z
	goto j
k:
	C = y
	goto l
}
func Fn39815(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, c, l, n, o, d, e, q, f, g, r, s, t i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 29, 1))))
	if h != 1 {
	} else {
		j = *I(p.Add(a, v(u(l0))+16))
		k = *I(p.Add(a, v(u(l0))+12))
		c = k
		for {
			if c == j {
				break
			}
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 1))))
			if l != 1 {
			} else {
				n = *I(p.Add(a, u(l0)))
				o = *I(p.Add(a, v(u(c))+264))
				d = 0
				for {
					if d == 224 {
						break
					}
					e = c + d
					q = *I(p.Add(a, base.MemoryEA(m, v(u(e+100)), 0, 4)))
					f = *I(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 4)))
					if f == -1 {
						g = q
					} else {
						g = f
					}
					if g != o {
					} else {
						r = *I(p.Add(a, base.MemoryEA(m, v(u(e+60)), 0, 4)))
						s = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+r*240)), 46, 1))))
						if s != 1 {
						} else {
							t = 0
							*B(p.Add(a, base.MemoryEA(m, v(u(e+108)), 0, 1))) = b(t)
						}
					}
					d = d + 112
					continue
					break
				}
			}
			c = c + 280
			continue
			break
		}
	}
	return
}
func Fn40589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, f, h, k, d, e, l, n, o i
	var q, r j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = l2 + 8
	f = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	Fn40591(m, l0+4, l1, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = k
	e = 1
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != l {
		goto c
	}
	m.G0 = b + 32
	return
a:
	return
c:
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = n
	r = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(b))) = r
	Fn40591(m, d, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = e
	d = d + 24
	e = e + 1
	goto b
}
func Fn41209(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, w, x, b, h, y, z, A, B, g, C, E, F, j, G, H i
	var J, k, K, L, N, O, P, l, Q, n, R, o, S, e, T, q i
	var r, s, c i
	var U, V, W, X, Y, t d
	f = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = Fn30960(m, w)
	a = m.M
	if x == 2 {
		c = f
		goto a
	}
	b = l0 + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	A = Fn41211(m, b)
	a = m.M
	B = Fn29558(m, y, z, A)
	a = m.M
	if B != 0 {
		c = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	C = *I(p.Add(a, v(u(l0))+212))
	E = *I(p.Add(a, v(u(l0))+216))
	if C|E != 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+32))
	if F != 2 {
		goto d
	}
	if g != -1 {
		goto b
	}
	c = f
a:
	return c
b:
	j = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	J = Fn41212(m, b)
	a = m.M
	k = Fn29558(m, G, H, J)
	a = m.M
	K = *I(p.Add(a, v(u(b))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = Fn41211(m, b)
	a = m.M
	O = Fn41212(m, b)
	a = m.M
	P = Fn29558(m, L, N, O)
	a = m.M
	if k != 0-P {
		c = 0
		goto a
	}
	if k != 0 {
		c = 1
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	R = *I(p.Add(a, v(u(b))+4))
	o = Fn30923(m, R)
	a = m.M
	S = m.G0
	e = S - 32
	m.G0 = e
	Fn29647(m, e, Q, n, n)
	a = m.M
	T = Fn29648(m, e)
	a = m.M
	if T != 0 {
		s = 0
		goto e
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	V = *D(p.Add(a, u(e)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	Y = *D(p.Add(a, v(u(e))+8))
	t = base.F64_add(U, base.F64_add(base.F64_mul(V, W), base.F64_mul(X, Y)))
	if base.F64_gt(t, d(0)) != 0 {
		goto f
	}
	q = -1
g:
	if base.F64_eq(t, d(0)) != 0 {
		goto h
	}
	r = q
i:
	s = r
e:
	m.G0 = e + 32
	c = base.B2i32(s == -1)
	goto a
c:
	if g != 1 {
		c = f
		goto a
	}
	goto b
d:
	if g == 0 {
		goto b
	}
	c = f
	goto a
f:
	q = 1
	goto g
h:
	r = 0
	goto i
}
func Fn41283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, e, f, k, l, d, n, o, c, q, g, r, h, s i
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k == l {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, u(l1)))
	c = o
c:
	if c == n {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if r != 0 {
		goto e
	}
	h = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + h
	Fn41277(m, l2, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	c = c + 16
	goto c
a:
	m.G0 = b + 16
	return
d:
	d = d + 4
	goto b
e:
	h = 0
	goto f
g:
	return
}
func Fn41313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, e, f, k, l, d, n, o, c, q, g, r, h, s i
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k == l {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, u(l1)))
	c = o
c:
	if c == n {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if r != 0 {
		goto e
	}
	h = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + h
	Fn41139(m, l2, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	c = c + 16
	goto c
a:
	m.G0 = b + 16
	return
d:
	d = d + 4
	goto b
e:
	h = 0
	goto f
g:
	return
}
func Fn41416(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, l, b, f, n, o, q, r, e, s, t, w, g, x, y i
	var z, h, A, B, C, D, E, j, F, G, H, J, K, L, c i
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = Fn32994(m, k)
	a = m.M
	if l == 2 {
		c = d
		goto a
	}
	b = l0 + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	q = Fn41418(m, b)
	a = m.M
	r = Fn30039(m, b, n, o, q)
	a = m.M
	if r != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	s = *I(p.Add(a, v(u(l0))+236))
	t = *I(p.Add(a, v(u(l0))+240))
	if s|t != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+56))
	if w != 2 {
		goto d
	}
	if e != -1 {
		goto b
	}
	c = d
a:
	return c
b:
	g = *I(p.Add(a, v(u(b))+16))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = Fn41419(m, b)
	a = m.M
	h = Fn30039(m, b, x, y, z)
	a = m.M
	A = *I(p.Add(a, v(u(b))+16))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = Fn41418(m, b)
	a = m.M
	D = Fn41419(m, b)
	a = m.M
	E = Fn30039(m, b, B, C, D)
	a = m.M
	if h != 0-E {
		c = 0
		goto a
	}
	if h != 0 {
		c = 1
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	H = *I(p.Add(a, v(u(b))+16))
	J = Fn32973(m, H)
	a = m.M
	K = Fn30036(m, F, G, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	c = base.B2i32(K == -1)
	goto a
c:
	if e != 1 {
		c = d
		goto a
	}
	goto b
d:
	if e == 0 {
		goto b
	}
	c = d
	goto a
e:
	return 0
}
func Fn41491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, e, f, k, l, d, n, o, c, q, g, r, h, s i
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k == l {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, u(l1)))
	c = o
c:
	if c == n {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if r != 0 {
		goto e
	}
	h = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + h
	Fn41484(m, l2, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	c = c + 16
	goto c
a:
	m.G0 = b + 16
	return
d:
	d = d + 4
	goto b
e:
	h = 0
	goto f
g:
	return
}
func Fn41527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, e, f, k, l, d, n, o, c, q, g, r, h, s i
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k == l {
		goto a
	}
	d = e
b:
	if d == f {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+4))
	o = *I(p.Add(a, u(l1)))
	c = o
c:
	if c == n {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
	if r != 0 {
		goto e
	}
	h = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + h
	Fn41055(m, l2, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	c = c + 16
	goto c
a:
	m.G0 = b + 16
	return
d:
	d = d + 4
	goto b
e:
	h = 0
	goto f
g:
	return
}
func Fn41890(m *base.Module, l0 int32) float64 {
	b := m.M
	var e, a, f, g, c, h, k, l, n i
	var o d
	var q j
	e = m.G0
	a = e - 32
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if g < 0 {
		goto b
	}
	c = l0
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	o = Fn9454(m, c, a+28)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, v(u(a))+28))
	if k != c {
		goto d
	}
	*I(p.Add(b, v(u(a))+24)) = 10892660
	*J(p.Add(b, v(u(a))+16)) = 219043332219
	*I(p.Add(b, v(u(a))+12)) = 560041
	*I(p.Add(b, v(u(a))+8)) = 242334
	Fn41929(m, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = f
	goto c
a:
	return d(0)
d:
	m.G0 = a + 32
	return o
e:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn42181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, f, w, x, h, r, y, z, k, s, A, B i
	var C, g, E, l, n, F, G, H, I, b, J, c, K, o, q, L d
	var N, O, P, e, Q d
	t = m.G0
	f = t - 16
	m.G0 = f
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_mul(C, d(0.7538633073600218))
	g = Fn42012(m, f+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = g
	x = m.G0
	h = x - 16
	m.G0 = h
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto d
	}
	if u(r) < 1044816030 {
		b = d(1)
		goto a
	}
	E = Fn11982(m, g, d(0))
	a = m.M
	b = E
a:
	m.G0 = h + 16
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(J, base.F64_mul(base.F64_add(b, d(1)), d(0.4222382003157712)))
	c = *D(p.Add(a, u(l5)))
	z = m.G0
	k = z - 16
	m.G0 = k
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto e
	}
	if u(s) < 1045430272 {
		e = c
		goto b
	}
	K = Fn11985(m, c, d(0), 0)
	a = m.M
	e = K
b:
	m.G0 = k + 16
	*D(p.Add(a, v(u(f))+8)) = base.F64_mul(base.F64_add(c, base.F64_mul(e, base.F64_add(b, d(2)))), d(0.2800495767557787))
	Q = Fn42012(m, f+8)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*D(p.Add(a, u(l5))) = Q
		m.G0 = f + 16
		return
	}
c:
	return
d:
	if !(u(r) < 2146435072) {
		b = base.F64_sub(g, g)
		goto a
	}
	y = Fn11984(m, g, h)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	n = *D(p.Add(a, u(h)))
	switch y & 3 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	}
	F = Fn11982(m, n, l)
	a = m.M
	b = F
	goto a
h:
	I = Fn11985(m, n, l, 1)
	a = m.M
	b = I
	goto a
g:
	H = Fn11982(m, n, l)
	a = m.M
	b = base.F64_neg(H)
	goto a
f:
	G = Fn11985(m, n, l, 1)
	a = m.M
	b = base.F64_neg(G)
	goto a
e:
	if !(u(s) < 2146435072) {
		e = base.F64_sub(c, c)
		goto b
	}
	A = Fn11984(m, c, k)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	q = *D(p.Add(a, u(k)))
	switch A & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	L = Fn11985(m, q, o, 1)
	a = m.M
	e = L
	goto b
k:
	P = Fn11982(m, q, o)
	a = m.M
	e = base.F64_neg(P)
	goto b
j:
	O = Fn11985(m, q, o, 1)
	a = m.M
	e = base.F64_neg(O)
	goto b
i:
	N = Fn11982(m, q, o)
	a = m.M
	e = N
	goto b
}
func Fn42690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, f, w, x, h, r, y, z, k, s, A, B i
	var C, g, E, l, n, F, G, H, I, b, J, c, K, o, q, L d
	var N, O, P, e, Q d
	t = m.G0
	f = t - 16
	m.G0 = f
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_div(C, d(1.71848))
	g = Fn42012(m, f+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = g
	x = m.G0
	h = x - 16
	m.G0 = h
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto d
	}
	if u(r) < 1044816030 {
		b = d(1)
		goto a
	}
	E = Fn11982(m, g, d(0))
	a = m.M
	b = E
a:
	m.G0 = h + 16
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(J, base.F64_mul(base.F64_add(b, d(-0.5)), d(1.8949)))
	c = *D(p.Add(a, u(l5)))
	z = m.G0
	k = z - 16
	m.G0 = k
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto e
	}
	if u(s) < 1045430272 {
		e = c
		goto b
	}
	K = Fn11985(m, c, d(0), 0)
	a = m.M
	e = K
b:
	m.G0 = k + 16
	*D(p.Add(a, v(u(f))+8)) = base.F64_div(base.F64_add(c, base.F64_mul(e, base.F64_add(b, d(-1)))), d(0.6141848493043784))
	Q = Fn42012(m, f+8)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*D(p.Add(a, u(l5))) = Q
		m.G0 = f + 16
		return
	}
c:
	return
d:
	if !(u(r) < 2146435072) {
		b = base.F64_sub(g, g)
		goto a
	}
	y = Fn11984(m, g, h)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	n = *D(p.Add(a, u(h)))
	switch y & 3 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	}
	F = Fn11982(m, n, l)
	a = m.M
	b = F
	goto a
h:
	I = Fn11985(m, n, l, 1)
	a = m.M
	b = I
	goto a
g:
	H = Fn11982(m, n, l)
	a = m.M
	b = base.F64_neg(H)
	goto a
f:
	G = Fn11985(m, n, l, 1)
	a = m.M
	b = base.F64_neg(G)
	goto a
e:
	if !(u(s) < 2146435072) {
		e = base.F64_sub(c, c)
		goto b
	}
	A = Fn11984(m, c, k)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	q = *D(p.Add(a, u(k)))
	switch A & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	L = Fn11985(m, q, o, 1)
	a = m.M
	e = L
	goto b
k:
	P = Fn11982(m, q, o)
	a = m.M
	e = base.F64_neg(P)
	goto b
j:
	O = Fn11985(m, q, o, 1)
	a = m.M
	e = base.F64_neg(O)
	goto b
i:
	N = Fn11982(m, q, o)
	a = m.M
	e = N
	goto b
}
func Fn42707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, f, C, E, l, y, F, G, n, z, H, I, o, A, J, K i
	var L, N, g, O, P, q, r, Q, R, S, T, b, U, V, h, W d
	var X, s, t, Y, Z, aa, ab, c, k, ac, w, x, ad, ae, af, ag d
	var e, ah d
	B = m.G0
	f = B - 16
	m.G0 = f
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_div(L, N)
	g = Fn42012(m, f+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = g
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	E = m.G0
	l = E - 16
	m.G0 = l
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto e
	}
	if u(y) < 1044816030 {
		b = d(1)
		goto a
	}
	P = Fn11982(m, g, d(0))
	a = m.M
	b = P
a:
	m.G0 = l + 16
	U = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(base.F64_mul(O, b), U)
	V = *D(p.Add(a, u(l4)))
	h = base.F64_mul(V, d(3))
	*D(p.Add(a, u(l4))) = h
	W = *D(p.Add(a, u(l3)))
	G = m.G0
	n = G - 16
	m.G0 = n
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto f
	}
	if u(z) < 1044816030 {
		c = d(1)
		goto b
	}
	X = Fn11982(m, h, d(0))
	a = m.M
	c = X
b:
	m.G0 = n + 16
	*D(p.Add(a, u(l3))) = base.F64_div(W, c)
	k = *D(p.Add(a, u(l4)))
	I = m.G0
	o = I - 16
	m.G0 = o
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto g
	}
	if u(A) < 1045430272 {
		e = k
		goto c
	}
	ac = Fn11985(m, k, d(0), 0)
	a = m.M
	e = ac
c:
	m.G0 = o + 16
	*D(p.Add(a, v(u(f))+8)) = base.F64_mul(e, d(1.13137085))
	ah = Fn42012(m, f+8)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		*D(p.Add(a, u(l4))) = ah
		m.G0 = f + 16
		return
	}
d:
	return
e:
	if !(u(y) < 2146435072) {
		b = base.F64_sub(g, g)
		goto a
	}
	F = Fn11984(m, g, l)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	r = *D(p.Add(a, u(l)))
	switch F & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	Q = Fn11982(m, r, q)
	a = m.M
	b = Q
	goto a
j:
	T = Fn11985(m, r, q, 1)
	a = m.M
	b = T
	goto a
i:
	S = Fn11982(m, r, q)
	a = m.M
	b = base.F64_neg(S)
	goto a
h:
	R = Fn11985(m, r, q, 1)
	a = m.M
	b = base.F64_neg(R)
	goto a
f:
	if !(u(z) < 2146435072) {
		c = base.F64_sub(h, h)
		goto b
	}
	H = Fn11984(m, h, n)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	t = *D(p.Add(a, u(n)))
	switch H & 3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	Y = Fn11982(m, t, s)
	a = m.M
	c = Y
	goto b
m:
	ab = Fn11985(m, t, s, 1)
	a = m.M
	c = ab
	goto b
l:
	aa = Fn11982(m, t, s)
	a = m.M
	c = base.F64_neg(aa)
	goto b
k:
	Z = Fn11985(m, t, s, 1)
	a = m.M
	c = base.F64_neg(Z)
	goto b
g:
	if !(u(A) < 2146435072) {
		e = base.F64_sub(k, k)
		goto c
	}
	J = Fn11984(m, k, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch J & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	ad = Fn11985(m, x, w, 1)
	a = m.M
	e = ad
	goto c
p:
	ag = Fn11982(m, x, w)
	a = m.M
	e = base.F64_neg(ag)
	goto c
o:
	af = Fn11985(m, x, w, 1)
	a = m.M
	e = base.F64_neg(af)
	goto c
n:
	ae = Fn11982(m, x, w)
	a = m.M
	e = ae
	goto c
}
func Fn42961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, Y, z, A, Z, aa, ab, ac, k, ad, c, f, P, b, Q, q d
	var R, S, r, T, I, U, V, g, ae, B, C, af, ag, ah, ai, h d
	var e, aj, E, F, ak, al, am, an, l, ao, G, H, ap, aq, ar, as d
	var n, at, W, X, au d
	var av, s, J, aw, t, ax, w, K, ay, az, x, L, aA, aB, y, N i
	var aC i
	var O j
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	av = m.G0
	s = av - 16
	m.G0 = s
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto g
	}
	if u(J) < 1045430272 {
		k = o
		goto a
	}
	Y = Fn11985(m, o, d(0), 0)
	a = m.M
	k = Y
a:
	m.G0 = s + 16
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = base.F64_mul(k, d(0.9063077870366499))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	O = base.I64_reinterpret_f64(c)
	t = base.I32_wrap_i64(j(v(O)>>32)) & 2147483647
	if u(t) < 1072693248 {
		goto h
	}
	if t+-1072693248|base.I32_wrap_i64(O) != 0 {
		goto i
	}
	g = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	ax = m.G0
	w = ax - 16
	m.G0 = w
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto j
	}
	if u(K) < 1044816030 {
		h = d(1)
		goto b
	}
	ae = Fn11982(m, g, d(0))
	a = m.M
	h = ae
b:
	m.G0 = w + 16
	e = base.F64_div(ad, d(3))
	az = m.G0
	x = az - 16
	m.G0 = x
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto k
	}
	if u(L) < 1045430272 {
		l = e
		goto c
	}
	aj = Fn11985(m, e, d(0), 0)
	a = m.M
	l = aj
c:
	m.G0 = x + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(l, base.F64_mul(h, d(2.66723)))
	aB = m.G0
	y = aB - 16
	m.G0 = y
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto l
	}
	if u(N) < 1044816030 {
		n = d(1)
		goto d
	}
	ao = Fn11982(m, e, d(0))
	a = m.M
	n = ao
d:
	m.G0 = y + 16
	at = *D(p.Add(a, u(l5)))
	W = d(1)
	X = base.F64_div(W, base.F64_sqrt(base.F64_mul(base.F64_add(base.F64_mul(h, n), W), d(0.5))))
	*D(p.Add(a, u(l5))) = base.F64_mul(at, base.F64_mul(X, d(1.24104)))
	au = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_mul(au, X)
	return
g:
	if !(u(J) < 2146435072) {
		k = base.F64_sub(o, o)
		goto a
	}
	aw = Fn11984(m, o, s)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	A = *D(p.Add(a, u(s)))
	switch aw & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	Z = Fn11985(m, A, z, 1)
	a = m.M
	k = Z
	goto a
o:
	ac = Fn11982(m, A, z)
	a = m.M
	k = base.F64_neg(ac)
	goto a
n:
	ab = Fn11985(m, A, z, 1)
	a = m.M
	k = base.F64_neg(ab)
	goto a
m:
	aa = Fn11982(m, A, z)
	a = m.M
	k = aa
	goto a
h:
	if 1071644671 < u(t) {
		goto p
	}
	if u(t+-1048576) < 1044381696 {
		V = c
		goto f
	}
	f = base.F64_mul(c, c)
	g = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto e
i:
	g = base.F64_div(d(0), base.F64_sub(c, c))
	goto e
f:
	g = V
	goto e
p:
	P = d(1)
	b = base.F64_mul(base.F64_sub(P, base.F64_abs(c)), d(0.5))
	Q = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), P))
	q = base.F64_sqrt(b)
	if u(t) < 1072640819 {
		goto q
	}
	R = base.F64_add(base.F64_mul(q, Q), q)
	I = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(R, R), d(-6.123233995736766e-17)))
r:
	if O < 0 {
		goto s
	}
	U = I
t:
	V = U
	goto f
q:
	S = d(0.7853981633974483)
	r = base.F64_reinterpret_i64(base.I64_reinterpret_f64(q) & -4294967296)
	T = base.F64_div(base.F64_sub(b, base.F64_mul(r, r)), base.F64_add(q, r))
	I = base.F64_add(base.F64_sub(base.F64_sub(S, base.F64_add(r, r)), base.F64_sub(base.F64_mul(base.F64_add(q, q), Q), base.F64_sub(d(6.123233995736766e-17), base.F64_add(T, T)))), S)
	goto r
s:
	U = base.F64_neg(I)
	goto t
j:
	if !(u(K) < 2146435072) {
		h = base.F64_sub(g, g)
		goto b
	}
	ay = Fn11984(m, g, w)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	C = *D(p.Add(a, u(w)))
	switch ay & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	af = Fn11982(m, C, B)
	a = m.M
	h = af
	goto b
w:
	ai = Fn11985(m, C, B, 1)
	a = m.M
	h = ai
	goto b
v:
	ah = Fn11982(m, C, B)
	a = m.M
	h = base.F64_neg(ah)
	goto b
u:
	ag = Fn11985(m, C, B, 1)
	a = m.M
	h = base.F64_neg(ag)
	goto b
k:
	if !(u(L) < 2146435072) {
		l = base.F64_sub(e, e)
		goto c
	}
	aA = Fn11984(m, e, x)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	F = *D(p.Add(a, u(x)))
	switch aA & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	ak = Fn11985(m, F, E, 1)
	a = m.M
	l = ak
	goto c
z:
	an = Fn11982(m, F, E)
	a = m.M
	l = base.F64_neg(an)
	goto c
y:
	am = Fn11985(m, F, E, 1)
	a = m.M
	l = base.F64_neg(am)
	goto c
x:
	al = Fn11982(m, F, E)
	a = m.M
	l = al
	goto c
l:
	if !(u(N) < 2146435072) {
		n = base.F64_sub(e, e)
		goto d
	}
	aC = Fn11984(m, e, y)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	H = *D(p.Add(a, u(y)))
	switch aC & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	ap = Fn11982(m, H, G)
	a = m.M
	n = ap
	goto d
C:
	as = Fn11985(m, H, G, 1)
	a = m.M
	n = as
	goto d
B:
	ar = Fn11982(m, H, G)
	a = m.M
	n = base.F64_neg(ar)
	goto d
A:
	aq = Fn11985(m, H, G, 1)
	a = m.M
	n = base.F64_neg(aq)
	goto d
}
func Fn43249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, e, j, k, l, n, f, o, q, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == h {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if d == 2 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if e != 2 {
		goto e
	}
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 9, 1))) = b(k)
a:
	c = c + 160
	goto b
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 9, 1))))
	return s
e:
	switch d + -1 {
	case 0, 2:
		goto f
	default:
	}
	switch e + -1 {
	case 0, 2:
	default:
		goto a
	}
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 245 < u((o+-58)&255) {
		goto a
	}
	q = 48
	*B(p.Add(a, u(f))) = b(q)
	goto a
}
func Fn43277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, e, j, k, l, n, f, o, q, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == h {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if d == 2 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4)))
	if e != 2 {
		goto e
	}
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 9, 1))) = b(k)
a:
	c = c + 160
	goto b
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 9, 1))))
	return s
e:
	switch d + -1 {
	case 0, 2:
		goto f
	default:
	}
	switch e + -1 {
	case 0, 2:
	default:
		goto a
	}
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4)))
	if n != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 245 < u((o+-58)&255) {
		goto a
	}
	q = 48
	*B(p.Add(a, u(f))) = b(q)
	goto a
}
func Fn43579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, c, k, l, n, o, g, q, r, s, h, t, w, e, x i
	var y, f i
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	n = Fn43582(m, k, c+12, c+8, l3, d, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		f = d
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(c))+4)) = g
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(c))+12))
	s = *I(p.Add(a, v(u(c))+8))
	h = Fn43988(m, r, s, l1, l2, c+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = h
	if h == 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, w)
	a = m.M
	f = g
b:
	m.G0 = c + 16
	return f
a:
	return 0
c:
	e = *I(p.Add(a, v(u(c))+4))
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(x)
	y = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(e))+4)) = y
	f = e
	goto b
}
func Fn43724(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var g, n, c, o, q, d, h, r, b, s, k, e, t, w, x, f i
	var y, l j
	_ = y
	g = 0
	n = m.G0
	c = n - 8192
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	y = Fn52220(m, o, l2, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	l = l3 - l2
	d = 0
c:
	h = 1
	r = *I(p.Add(a, v(u(l0))+132))
	b = Fn52218(m, r, c, 8192, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b < 0 {
		f = h
		goto b
	}
	if b != 0 {
		goto d
	}
	f = 0
b:
	m.G0 = c + 8192
	return f
a:
	return 0
e:
	f = h
	goto b
d:
	if l3 == 0 {
		e = b
		goto f
	}
	if v(l) < v(base.I64_extend_i32_u(b+d)) {
		goto g
	}
	k = b
h:
	e = k
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	w = Fn52246(m, t, c, e, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = e + d
		goto c
	}
	goto e
g:
	k = base.I32_wrap_i64(l) - d
	goto h
}
func Fn43757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, j, c, d, e, k, l, f, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = 0
	*I(p.Add(a, v(u(l0))+136)) = d
	e = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+132)) = e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	l = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+132+k)), 0, 4))) = l
	*I(p.Add(a, u(l0))) = 11011844
	f = *I(p.Add(a, v(u(l0))+4))
	if f == d {
	} else {
		n = i(*B(p.Add(a, v(u(l0))+8)))
		if n != 1 {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	return l0
}
func Fn44385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, d, e, g, j, k, l, n i
	a = Fn52631(m, l0, l1, l2)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 224, 4))) = d
	*I(p.Add(c, v(u(a))+192)) = d
	*J(p.Add(c, v(u(a))+184)) = 0
	*I(p.Add(c, v(u(a))+172)) = d
	e = 1
	*B(p.Add(c, v(u(a))+168)) = b(e)
	*I(p.Add(c, v(u(a))+164)) = d
	*I(p.Add(c, v(u(a))+160)) = 11003316
	*I(p.Add(c, u(a))) = 11003272
	*I(p.Add(c, v(u(a))+204)) = a + 88
	*I(p.Add(c, v(u(a))+200)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	j = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+176)) = g & j
	k = i(*B(p.Add(c, v(u(a))+82)))
	if k != e {
	} else {
		*J(p.Add(c, v(u(a))+184)) = 4294967298
		l = i(*H(p.Add(c, v(u(a))+80)))
		n = l | 128
		*H(p.Add(c, v(u(a))+80)) = h(n)
	}
	return a
}
func Fn44681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var W, r, X, Y, s, Z, aa, t, ab, c, ac, ad, ae, w, af, ag i
	var x, ah, d, ai, aj, ak, y, al, am, z, an, e, ao, ap, aq, A i
	var ar, as, C, at, f, au, av, aw, D, ax, ay, E, az, g, aA, aB i
	var aC, F, aD, aE, G, aF, h, aG, aH, aI, H, aJ, aK, K, aL, k i
	var aM, aN, aO, L, aP, aQ, N, aR, l, aS, aT, aU, O, aV, aW, P i
	var aX, n, aY, aZ, a0, Q, a1, a2, R, a3, o, a4, a5, a6, S, a7 i
	var a8, T, a9, q, ba, bb, bc, U, bd, be, V, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv j
	var bw, bx, by, bz, bA, bB, bC, bD j
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = W
	r = 4
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 1))) = b(X)
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = bg
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = Y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = s
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if Z == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+16)) = 18233
		*I(p.Add(a, v(u(l1))+20)) = 9916788
	}
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = bh
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = aa
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = t
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if ab == 0 {
	} else {
		*I(p.Add(a, v(u(l1))+32)) = 18245
		*I(p.Add(a, v(u(l1))+36)) = 9916788
	}
	c = l0 + 40
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ac
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 1))) = b(ad)
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = bi
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ae
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = w
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if af == 0 {
	} else {
		*I(p.Add(a, v(u(l2))+16)) = 18233
		*I(p.Add(a, v(u(l2))+20)) = 9916788
	}
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = bj
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = ag
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = x
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if ah == 0 {
	} else {
		*I(p.Add(a, v(u(l2))+32)) = 18245
		*I(p.Add(a, v(u(l2))+36)) = 9916788
	}
	d = l0 + 80
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ai
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 1))) = b(aj)
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bk
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = ak
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = y
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if al == 0 {
	} else {
		*I(p.Add(a, v(u(l3))+16)) = 18233
		*I(p.Add(a, v(u(l3))+20)) = 9916788
	}
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = bl
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = am
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = z
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if an == 0 {
	} else {
		*I(p.Add(a, v(u(l3))+32)) = 18245
		*I(p.Add(a, v(u(l3))+36)) = 9916788
	}
	e = l0 + 120
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ao
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 1))) = b(ap)
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bm
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = aq
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = A
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if ar == 0 {
	} else {
		*I(p.Add(a, v(u(l4))+16)) = 18233
		*I(p.Add(a, v(u(l4))+20)) = 9916788
	}
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = bn
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = as
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = C
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if at == 0 {
	} else {
		*I(p.Add(a, v(u(l4))+32)) = 18245
		*I(p.Add(a, v(u(l4))+36)) = 9916788
	}
	f = l0 + 160
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = au
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 1))) = b(av)
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bo
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = aw
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = D
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if ax == 0 {
	} else {
		*I(p.Add(a, v(u(l5))+16)) = 18233
		*I(p.Add(a, v(u(l5))+20)) = 9916788
	}
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = bp
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = ay
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))) = E
	az = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if az == 0 {
	} else {
		*I(p.Add(a, v(u(l5))+32)) = 18245
		*I(p.Add(a, v(u(l5))+36)) = 9916788
	}
	g = l0 + 200
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aA
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 1))) = b(aB)
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bq
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = aC
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = F
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if aD == 0 {
	} else {
		*I(p.Add(a, v(u(l6))+16)) = 18233
		*I(p.Add(a, v(u(l6))+20)) = 9916788
	}
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = br
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = aE
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = G
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if aF == 0 {
	} else {
		*I(p.Add(a, v(u(l6))+32)) = 18245
		*I(p.Add(a, v(u(l6))+36)) = 9916788
	}
	h = l0 + 240
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = aG
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 1))) = b(aH)
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bs
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = aI
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = H
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if aJ == 0 {
	} else {
		*I(p.Add(a, v(u(l7))+16)) = 18233
		*I(p.Add(a, v(u(l7))+20)) = 9916788
	}
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = bt
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = aK
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4))) = K
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if aL == 0 {
	} else {
		*I(p.Add(a, v(u(l7))+32)) = 18245
		*I(p.Add(a, v(u(l7))+36)) = 9916788
	}
	k = l0 + 280
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = aM
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 1))) = b(aN)
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bu
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = aO
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4))) = L
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if aP == 0 {
	} else {
		*I(p.Add(a, v(u(l8))+16)) = 18233
		*I(p.Add(a, v(u(l8))+20)) = 9916788
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8))) = bv
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = aQ
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4))) = N
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if aR == 0 {
	} else {
		*I(p.Add(a, v(u(l8))+32)) = 18245
		*I(p.Add(a, v(u(l8))+36)) = 9916788
	}
	l = l0 + 320
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aS
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+324)), 0, 1))) = b(aT)
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l9)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bw
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = aU
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = O
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if aV == 0 {
	} else {
		*I(p.Add(a, v(u(l9))+16)) = 18233
		*I(p.Add(a, v(u(l9))+20)) = 9916788
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l9)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = bx
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4))) = aW
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4))) = P
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if aX == 0 {
	} else {
		*I(p.Add(a, v(u(l9))+32)) = 18245
		*I(p.Add(a, v(u(l9))+36)) = 9916788
	}
	n = l0 + 360
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = aY
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l10+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+364)), 0, 1))) = b(aZ)
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l10)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = by
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = a0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = Q
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if a1 == 0 {
	} else {
		*I(p.Add(a, v(u(l10))+16)) = 18233
		*I(p.Add(a, v(u(l10))+20)) = 9916788
	}
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l10)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = bz
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4))) = a2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4))) = R
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if a3 == 0 {
	} else {
		*I(p.Add(a, v(u(l10))+32)) = 18245
		*I(p.Add(a, v(u(l10))+36)) = 9916788
	}
	o = l0 + 400
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = a4
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l11+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+404)), 0, 1))) = b(a5)
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(l11)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bA
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = a6
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = S
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if a7 == 0 {
	} else {
		*I(p.Add(a, v(u(l11))+16)) = 18233
		*I(p.Add(a, v(u(l11))+20)) = 9916788
	}
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l11)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = bB
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4))) = a8
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4))) = T
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if a9 == 0 {
	} else {
		*I(p.Add(a, v(u(l11))+32)) = 18245
		*I(p.Add(a, v(u(l11))+36)) = 9916788
	}
	q = l0 + 440
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = ba
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l12+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+444)), 0, 1))) = b(bb)
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l12)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = bC
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = bc
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = U
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if bd == 0 {
	} else {
		*I(p.Add(a, v(u(l12))+16)) = 18233
		*I(p.Add(a, v(u(l12))+20)) = 9916788
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l12)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = bD
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4))) = be
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4))) = V
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if bf == 0 {
	} else {
		*I(p.Add(a, v(u(l12))+32)) = 18245
		*I(p.Add(a, v(u(l12))+36)) = 9916788
	}
	return l0
}
func Fn44996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, h, g, q, d, r, c, s, e, j, f, t, k, w, l i
	var x i
	_ = s
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	if -1 < o {
		goto b
	}
	h = n
c:
	if u(l1) <= u(h) {
		goto a
	}
	g = Fn52206(m, l1, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	h = 8
	goto c
e:
	d = 0
	r = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, v(u(l0))+4))
	s = base.B2i32(c < d)
	if c < d {
		goto f
	}
	e = c
g:
	if e == 0 {
		goto h
	}
	j = l0 + 8
	f = d
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c < d {
		goto j
	}
	k = j
k:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+f)), 0, 1))) = b(w)
	l = f + 1
	if e != l {
		f = l
		goto i
	}
h:
	if -1 < c {
		goto l
	}
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, x)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = e
	goto a
d:
	return 0
f:
	e = r
	goto g
j:
	k = t
	goto k
}
func Fn45182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, t, o, w, x, y, q i
	var z, A, r, s i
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
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = o
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = x
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	y = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q == o {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, z, d)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = A + 1
	r = d
	s = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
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
		r = c
		s = 0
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
func Fn45418(m *base.Module) {
	a := m.M
	var e, f, g, h, l, n, o, q, r i
	var b, c, d j
	_, _, _ = f, l, q
	e = 0
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18381720, 8))) = b
	*I(p.Add(a, k[19])) = 11016492
	*J(p.Add(a, base.MemoryEA(m, 0, 18381728, 8))) = b
	f = Fn9255(m, 18892, e, 1024)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18381760, 8))) = c
	*I(p.Add(a, k[20])) = 11016492
	*J(p.Add(a, base.MemoryEA(m, 0, 18381768, 8))) = c
	l = Fn9255(m, 18893, h, 1024)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18381800, 8))) = d
	*I(p.Add(a, k[21])) = 11016492
	*J(p.Add(a, base.MemoryEA(m, 0, 18381808, 8))) = d
	q = Fn9255(m, 18894, o, 1024)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn45930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, j, k, c, l, n, o, e, f, d, w, q, x, y, z, r i
	var A, C, s, t i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	j = l1 + 4
	e = j
	f = j
a:
	d = Fn9012(m, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 2))) = h(q)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = y
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	z = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if r == q {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	A = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, A, d)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = C + 1
	s = d
	t = 1
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn46046(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46052(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46056(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46064(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46069(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46074(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46079(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46084(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46088(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46096(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46103(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46111(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46116(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46121(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46125(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46132(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, q, r, s, j, t, k, e, l, f, g, w, x i
	var y, n, z, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == h {
		k = b
		goto b
	}
	c = b
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	j = c + 4
	if j != h {
		c = j
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == l {
		o = e
		goto e
	}
	f = e
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	n = f + 4
	if n != l {
		f = n
		goto f
	}
	z = *I(p.Add(a, v(u(l0))+12))
	o = z
e:
	*I(p.Add(a, v(u(l0))+16)) = o
	return
a:
	return
}
func Fn46532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, b, q, f, h, d, j, r, k, c, l, s, g, t, w i
	var n, x, y, z, A i
	o = m.G0
	e = o - 32
	m.G0 = e
	b = Fn46380(m, e+8, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = l0 + 16
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 4, 4)))
	if h == 0 {
		goto a
	}
	d = h
	j = f
c:
	r = Fn46383(m, d+16, b)
	a = m.M
	k = base.I32_extend8_s(r)
	if k < 0 {
		goto d
	}
	c = d
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(k)>>29)&4)), 0, 4)))
	if l != 0 {
		d = l
		j = c
		goto c
	}
	if c == f {
		goto a
	}
	s = Fn46383(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(s) {
		g = c
		goto f
	}
a:
	g = f
f:
	if g != l0+16 {
		goto g
	}
	n = 0
h:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < x {
		goto i
	}
	y = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, y)
	a = m.M
i:
	z = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, u(b)))
	Fn9058(m, A)
	a = m.M
j:
	m.G0 = e + 32
	return n
b:
	return 0
d:
	c = j
	goto e
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	n = w
	goto h
}
func Fn46671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, q, k, r, s, f, d, t, w, g, e, x, l, n, o i
	var b, y, D, E, F, G, H, K, z, A, h i
	var L j
	C = m.G0
	c = C - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	k = 1
	switch l3 + -59 {
	case 0, 2:
		goto f
	default:
		b = k
	}
a:
	if b != 0 {
		h = k
		goto b
	}
	y = *I(p.Add(a, u(l1)))
	Fn46672(m, c+4, q, y, y-q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 11, 12))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(l0)))
	Fn9058(m, F)
	a = m.M
g:
	L = *J(p.Add(a, base.MemoryEA32(m, u(c), 4, 12)))
	*J(p.Add(a, u(l0))) = L
	G = *I(p.Add(a, base.MemoryEA32(m, u(c+12), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0+8), 0, 4))) = G
	H = Fn46669(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if H != 0 {
		h = k
		goto b
	}
	z = 0
	A = *I(p.Add(a, u(l1)))
	if A == l2 {
		h = z
		goto b
	}
	*I(p.Add(a, u(l1))) = A + 1
	h = z
b:
	m.G0 = c + 16
	return h
f:
	r = *I(p.Add(a, u(l1)))
	if r != l2 {
		goto h
	}
	o = 1
d:
	b = base.B2i32(l3 == 61) & o
	goto a
h:
	s = l3 & 255
	f = r
i:
	d = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 0, 1))))
	t = base.B2i32(d != s)
	if d == s {
		o = t
		goto d
	}
	w = 1
	if base.B2i32(l3 == 59)&base.B2i32(d == 61) != 0 {
		b = w
		goto a
	}
	if base.B2i32(l3 == 61)&base.B2i32(d == 59) != 0 {
		b = w
		goto a
	}
	if d != 92 {
		l = f
		goto e
	}
	g = 1
	e = f + g
	*I(p.Add(a, u(l1))) = e
	if e == l2 {
		b = g
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 0, 1))))
	switch x + -59 {
	case 0, 2:
		l = e
		goto e
	case 1:
		b = g
		goto a
	default:
	}
	if x != 92 {
		b = g
		goto a
	}
	l = e
e:
	n = l + 1
	*I(p.Add(a, u(l1))) = n
	if n != l2 {
		f = n
		goto i
	}
	o = t
	goto d
c:
	return 0
}
func Fn47115(m *base.Module, l0 int32) {
	var a, c, b, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y i
	a = l0 + 52
	Fn46854(m, a)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	b = l0 + 92
	Fn46854(m, b)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn46906(m, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn46906(m, b)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn46982(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn46982(m, b)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn46874(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn46874(m, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn46892(m, a)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn46892(m, b)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn47088(m, a)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn47088(m, b)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47010(m, a)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn47010(m, b)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn47038(m, a)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn47038(m, b)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn47089(m, a)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn47089(m, b)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47070(m, a)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn47070(m, b)
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
}
func Fn47171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47296(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47320(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47339(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47358(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47377(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47396(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47415(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, g, h, k, l, n, o, q, f i
	var r, s, t, w, x j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027920
	b = 28
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = r
	c = 20
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = s
	d = 12
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = l0 + 36
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if g < 0 {
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = x
	f = 44
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = q
	return l0
a:
	k = *I(p.Add(a, v(u(l1))+36))
	l = *I(p.Add(a, v(u(l1))+40))
	Fn16351(m, e, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn47257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47434(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47453(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, q, d, w, x, r, y, z i
	var s, t i
	var A j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	q = 1
	d = Fn47472(m, l1+8, q, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = r
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = z + 1
	s = d
	t = q
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn47425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, g, h, k, l, n, o, q, f i
	var r, s, t, w, x j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027920
	b = 28
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = r
	c = 20
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = s
	d = 12
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = w
	e = l0 + 36
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if g < 0 {
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = x
	f = 44
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = q
	return l0
a:
	k = *I(p.Add(a, v(u(l1))+36))
	l = *I(p.Add(a, v(u(l1))+40))
	Fn16351(m, e, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
	return 0
}
func Fn48007(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, C, D, o, j, e, q, f, E, F, r, G, l, s, H i
	var t, k, g, w, h, J, K, x, L, n, y, N, z, c, O, P i
	var Q, R, A, d, T, U, V, W, X, Y i
	B = m.G0
	b = B - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11028624
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 75, 1))))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+64))
		Fn9058(m, D)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 52
	o = b + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if e == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		if e == q {
			l = e
			s = j
		} else {
			f = q + -12
			for {
				E = i(*S(p.Add(a, base.MemoryEA(m, v(u(f+11)), 0, 1))))
				if -1 < E {
				} else {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, F)
					a = m.M
				}
				if f != e {
					f = f + -12
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(o)))
			G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			l = G
			s = r
		}
		*I(p.Add(a, v(u(j))+4)) = e
		H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		Fn9018(m, l, H-l)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 40
	t = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if g == 0 {
	} else {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if g == w {
			n = g
			y = k
		} else {
			h = w + -12
			for {
				J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+11)), 0, 1))))
				if -1 < J {
				} else {
					K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					Fn9058(m, K)
					a = m.M
				}
				if h != g {
					h = h + -12
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, u(t)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
			n = L
			y = x
		}
		*I(p.Add(a, v(u(k))+4)) = g
		N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
		Fn9018(m, n, N-n)
		a = m.M
	}
	z = l0 + 28
	c = *I(p.Add(a, v(u(l0))+32))
	if c == 0 {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46651(m, z, O)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46651(m, z, P)
		a = m.M
		Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
		if -1 < Q {
		} else {
			R = *I(p.Add(a, v(u(c))+20))
			Fn9058(m, R)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	A = l0 + 16
	d = *I(p.Add(a, v(u(l0))+20))
	if d == 0 {
	} else {
		T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46652(m, A, T)
		a = m.M
		U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46652(m, A, U)
		a = m.M
		V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < V {
		} else {
			W = *I(p.Add(a, v(u(d))+16))
			Fn9058(m, W)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11028864
	X = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < X {
	} else {
		Y = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, Y)
		a = m.M
	}
	m.G0 = b + 16
	return l0
}
func Fn48989(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, h, k, c, l, n, e, f, o, g i
	var q, r, s j
	d = m.G0
	b = Fn52206(m, 56, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 11062984
	c = Fn48790(m, b, 11063344, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+32)) = 11063268
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11063100
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8))) = r
	e = 44
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 8))) = s
	f = 52
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = o
c:
	if b != 0 {
		goto e
	}
	g = 0
f:
	return g
b:
	m.ExcPending = 0
	m.G0 = d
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
d:
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
e:
	g = b + 32
	goto f
}
func Fn49218(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, l, n, o, b, d, e, f, q, c, g, r, s i
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+100))
		Fn9058(m, j)
		a = m.M
	}
	k = i(*S(p.Add(a, v(u(l0))+99)))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+88))
		Fn9058(m, l)
		a = m.M
	}
	n = i(*S(p.Add(a, v(u(l0))+87)))
	if -1 < n {
	} else {
		o = *I(p.Add(a, v(u(l0))+76))
		Fn9058(m, o)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11065520
	b = l0 + 36
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d == 0 {
	} else {
		e = 0
		*I(p.Add(a, u(b))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
		f = 18399584
		*I(p.Add(a, v(u(b))+8)) = f
		*I(p.Add(a, v(u(b))+4)) = f
		q = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = q
		c = d
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if g != 0 {
				c = g
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+32)) = 11065328
	*I(p.Add(a, u(l0))) = 11065200
	r = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < r {
	} else {
		s = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, s)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn49258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, n, d, o, q, r, s, e, t, w i
	var x i
	var y, z, A j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	y = Fn47993(m, l1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn51879(m, l0, g, y)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	z = m.T0[q].(func(*base.Module, i) j)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+20)) = u(z)
	Fn47992(m, b+4, l1, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = l0 + 8
	t = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, w)
	a = m.M
c:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = A
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = x
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn49472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, t, h, w, e, k, d, l, x, n, b, o, y, f i
	var z, q, A, B, C, c, D, E, F i
	var G j
	g = Fn48430(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = l1 + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if k == 0 {
		goto b
	}
	d = k
	l = e
c:
	x = Fn25398(m, d+16, h)
	a = m.M
	n = base.I32_extend8_s(x)
	if n < 0 {
		goto d
	}
	b = d
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		d = o
		l = b
		goto c
	}
	if b == e {
		goto b
	}
	y = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(y) {
		f = b
		goto f
	}
b:
	f = e
f:
	if f != l1+16 {
		goto g
	}
	q = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	G = m.T0[B].(func(*base.Module, i) j)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = G
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
i:
	E = Fn46063(m, l0+100, l0, l1, q, c, 20405)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	q = z
	goto h
a:
	return 0
d:
	b = l
	goto e
}
func Fn49483(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, k, l i
	var d j
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn52206(m, 32, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = d
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = 11068244
	*I(p.Add(a, u(b))) = 11068124
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	k = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = (h-k)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	Fn46066(m, l0+100, c+12)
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
func Fn49847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, t, h, w, e, k, d, l, x, n, b, o, y, f i
	var z, q, A, B, C, c, D, E, F i
	var G j
	g = Fn48442(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA32(m, u(s), 0, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = l1 + 16
	k = *I(p.Add(a, base.MemoryEA32(m, u(l1+12), 4, 8)))
	if k == 0 {
		goto b
	}
	d = k
	l = e
c:
	x = Fn25398(m, d+16, h)
	a = m.M
	n = base.I32_extend8_s(x)
	if n < 0 {
		goto d
	}
	b = d
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		d = o
		l = b
		goto c
	}
	if b == e {
		goto b
	}
	y = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(y) {
		f = b
		goto f
	}
b:
	f = e
f:
	if f != l1+16 {
		goto g
	}
	q = 0
h:
	A = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA32(m, u(A), 60, 64)))
	G = m.T0[B].(func(*base.Module, i) j)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA32(m, u(c), 16, 24))) = G
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
i:
	E = Fn46073(m, l0+172, l0, l1, q, c, 20780)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
g:
	z = *I(p.Add(a, base.MemoryEA32(m, u(f), 28, 32)))
	q = z
	goto h
a:
	return 0
d:
	b = l
	goto e
}
func Fn49860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, c, f, g, h, j, k, l i
	e = m.G0
	d = e - 16
	m.G0 = d
	c = Fn52206(m, 32, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	*I(p.Add(a, v(u(c))+24)) = l0
	h = 0
	*B(p.Add(a, v(u(c))+20)) = b(h)
	*J(p.Add(a, v(u(c))+12)) = 12884901887
	*I(p.Add(a, v(u(c))+4)) = 11072748
	*I(p.Add(a, u(c))) = 11072604
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	k = *I(p.Add(a, v(u(l0))+172))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = (j-k)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	Fn46076(m, l0+172, d+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.G0 = d + 16
	return c + 4
b:
	m.ExcPending = 0
	m.G0 = d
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
func Fn50086(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r i
	var s, t j
	_, _ = f, q
	d = m.G0
	b = d - 32
	m.G0 = b
	c = Fn11138(m, b+12, 389467)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1
	*I(p.Add(a, v(u(b))+24)) = c
	s = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = s
	f = Fn48750(m, 18389772, b, b+11)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, u(c)))
	Fn9058(m, o)
	a = m.M
c:
	q = Fn9255(m, 20908, 0, 1024)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	h = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, u(c)))
	Fn9058(m, l)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn50090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, n, d, o, q, r, s, e, t, w i
	var x i
	var y, z, A j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	y = Fn47993(m, l1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn51879(m, l0, g, y)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	z = m.T0[q].(func(*base.Module, i) j)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+20)) = u(z)
	Fn47992(m, b+4, l1, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = l0 + 8
	t = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, w)
	a = m.M
c:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = A
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = x
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn50244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, k, l, n, e, o, q, r, s, t, f, b, w, x i
	var g, y, z, A i
	var B j
	_ = y
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 344, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 176, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+r<<2+-4)), 0, 4)))
	b = Fn52206(m, 88, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	g = 0
e:
	y = Fn50245(m, b, l0, l1, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
c:
	return b
a:
	return 0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	A = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
d:
	g = f + 32
	goto e
}
func Fn50548(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = f
	c = m.G0
	b = Fn52206(m, 136, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	f = Fn50496(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	C = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	m.T0[q].(func(*base.Module, i))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, b, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return b + 32
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn50630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, k, l, d, n, o, q, r, s, t, w i
	var x, y i
	var z j
	_ = n
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, b+4, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if l < 0 {
		goto b
	}
	d = b + 4
c:
	n = Fn11138(m, l0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	w = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, v(u(b))+4))
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	m.G0 = b + 16
	return
a:
	return
d:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, v(u(b))+4))
	t = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
b:
	d = k
	goto c
}
func Fn51134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, g, d, h, e, c, x, k, f, l, y, n, z, o, q, r i
	var s i
	var t j
	w = l3
	if l1 == l2 {
		goto a
	}
	g = l0
	d = l1
d:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e != 0 {
		goto e
	}
	c = Fn9012(m, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = t
	*B(p.Add(a, u(c))) = b(h)
	*I(p.Add(a, u(g))) = c
	f = c
f:
	l = d + 1
	if l != l2 {
		q = 12
		r = l
		s = f
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if y != 0 {
		goto a
	}
	n = Fn9012(m, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(f))+4)) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(w)
a:
	return
c:
	g = s + q
	d = r
	goto d
g:
	if h < base.I32_extend8_s(k) {
		goto h
	}
	o = 16
i:
	q = o
	r = d
	s = e
	goto c
e:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if h&255 != k {
		goto g
	}
	f = e
	goto f
b:
	return
h:
	o = 8
	goto i
}
func Fn51500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, d, n, o, c, q, r, s, e, f, g, h, t, w, j i
	var x, y i
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	c = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11105464
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	if s < e {
		goto b
	}
	f = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6944, 4)))
	if h == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = h
d:
	*I(p.Add(a, v(u(g))+v(k[22]))) = b + 4
	t = Fn51876(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = *I(p.Add(a, u(l1)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 6944, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
		*I(p.Add(a, v(u(j))+v(k[22]))) = y
		m.G0 = b + 16
		return t
	}
a:
	return 0
b:
	f = r
	goto c
}
func Fn51543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, t, h, w, e, k, d, l, x, n, b, o, y, f i
	var z, q, A, B, C, c, D, E, F i
	var G j
	g = Fn48559(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = l1 + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 4, 4)))
	if k == 0 {
		goto b
	}
	d = k
	l = e
c:
	x = Fn25398(m, d+16, h)
	a = m.M
	n = base.I32_extend8_s(x)
	if n < 0 {
		goto d
	}
	b = d
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(n)>>29)&4)), 0, 4)))
	if o != 0 {
		d = o
		l = b
		goto c
	}
	if b == e {
		goto b
	}
	y = Fn25398(m, h, b+16)
	a = m.M
	if -1 < base.I32_extend8_s(y) {
		f = b
		goto f
	}
b:
	f = e
f:
	if f != l1+16 {
		goto g
	}
	q = 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	G = m.T0[B].(func(*base.Module, i) j)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn9013(m, 24, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = G
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, u(c))) = 11027352
i:
	E = Fn46110(m, l0+136, l0, l1, q, c, 22173)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	q = z
	goto h
a:
	return 0
d:
	b = l
	goto e
}
func Fn51603(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = f
	c = m.G0
	b = Fn52206(m, 160, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	f = Fn51535(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	C = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	m.T0[q].(func(*base.Module, i))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, b, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return b + 32
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn51644(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11106768
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 11107032
	b = i(*S(p.Add(a, v(u(l0))+111)))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+100))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+99)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+88))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+87)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+76))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+64))
		Fn9058(m, j)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11107400
	*I(p.Add(a, v(u(l0))+144)) = 11107272
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, l)
		a = m.M
	}
	return l0
}
func Fn51982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, j, l, n, o, e, q, r, s, t, c, w, x, y i
	var f, z, A, C, D, b i
	_, _ = s, C
	if l0 == 0 {
		return 0
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	h = *I(p.Add(a, k[23]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, d, h, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = g
		goto b
	}
	e = *I(p.Add(a, k[24]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 1
	if l1 == 0 {
		b = c
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if w != 110 {
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if x != 100 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if y == 98 {
		b = c
		goto b
	}
c:
	f = *I(p.Add(a, k[24]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = c
b:
	return b
a:
	return 0
}
func Fn52002(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, E, d, n, e, o, q, F, G, h, H, f, g, j, r, s i
	var t, w, J, c, k, x, K, y, z, L, A, N, C, D i
	l = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18390044, 4)))
	if n == l {
		goto d
	}
	e = l
e:
	o = l0 + e
	if e == 511 {
		goto f
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(q)
	if q != 0 {
		e = e + 1
		goto e
	}
a:
	c = 0
g:
	k = l0 + c
	if l0+510-l0 == c {
		goto h
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(x)
	if x != 0 {
		c = c + 1
		goto g
	}
i:
	if c == 0 {
		C = l0
		goto j
	}
	y = l0 + c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-1)), 0, 1))))
	if z == 0 {
		goto b
	}
	if z == 47 {
		goto b
	}
	L = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(L)
	A = y + 1
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(N)
	C = A
j:
	D = C
k:
	m.G0 = d + 16
	return D
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = 1089362
	*I(p.Add(a, u(d))) = 1089853
	G = m.G0
	h = G - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	H = *I(p.Add(a, v(u(h))+12))
	f = l0
	g = 388203
	j = H
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(r)
	if r == 0 {
		goto l
	}
	s = 1
	f = f + s
	g = g + s
	goto c
f:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(F)
	goto a
m:
	J = 0
	*B(p.Add(a, u(f))) = b(J)
	goto a
l:
	t = j + 4
	*I(p.Add(a, v(u(h))+12)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if w != 0 {
		g = w
		j = t
		goto c
	}
	goto m
h:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(K)
	goto i
b:
	D = k
	goto k
}
func Fn52041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, d, C, h, D, o, E, g, j, l, q, r, F, G i
	var H, K, e, s, L, t, N, O, w, n, P, x, f, Q, y, R i
	var S, T, U i
	_, _ = G, Q
	z = m.G0
	c = z - 160
	m.G0 = c
	A = base.I32_rem_s(l1, i(10))
	if A != 0 {
		goto d
	}
	d = c + 32
	C = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C+496)), 0, 4)))
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
	o = h + -120
	if 89 < u(o) {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 11141184, 4)))
	g = d
	j = E
	l = 127
f:
	if l == 0 {
		goto g
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		g = g + r
		j = j + r
		l = l + -1
		goto f
	}
a:
	H = i(*B(p.Add(a, u(d))))
	if H == 0 {
		goto h
	}
	K = Fn9471(m, d, 276951)
	a = m.M
	if K != 0 {
		goto b
	}
h:
	e = 0
i:
	s = d + e
	if 127 == e {
		goto j
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(L)
	t = e + 1
	if t != 14 {
		e = t
		goto i
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 2576980377660
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = l0
	Fn52183(m, 1, 35, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
d:
	w = -60
k:
	n = 0
	P = m.G0
	x = 16
	f = P - x
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	*J(p.Add(a, u(f))) = base.I64_extend_i32_u(i(1))
	Q = Fn9093(m, n, n, f, n)
	a = m.M
	m.G0 = f + x
	y = w + 1
	if y == 0 {
		goto l
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 14844688, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T == 0 {
		w = y
		goto k
	}
l:
	m.G0 = c + 160
	return
e:
	G = Fn9475(m, h, d, 128)
	a = m.M
	goto a
g:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(F)
	goto a
j:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(N)
	goto b
c:
	return
}
func Fn52044(m *base.Module, l0 int32) {
	var j u
	a := m.M
	var d, k, l, n, o, e, q, r, s, c, t, w, f, x, g, b i
	var y, z, A, h i
	_, _, _ = s, w, z
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == 0 {
		goto a
	}
b:
	Fn52045(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+24))
	if o == 0 {
		goto a
	}
	e = Fn9143(m)
	a = m.M
	if e != 0 {
		goto d
	}
e:
	r = *I(p.Add(a, v(u(l0))+24))
	if r != 0 {
		goto b
	}
a:
	s = 32
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4)))))
	t = c & 65535
	w = 28
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(t))
	f = k + 65536
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), base.Ui32(c), base.Ui32(c+f-x)))
	if c == g {
		goto f
	}
	b = g
g:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	y = b & 65535
	z = 28
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(y))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), base.Ui32(b), base.Ui32(b+f-A)))
	if h != b {
		b = h
		goto g
	}
f:
	return
c:
	return
d:
	q = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 4))) = e
	goto e
}
func Fn52073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, C, D, j, k, E, l, f, e, n, o, g, c, d, q i
	var r, s, t, w, x, F, y, h, G i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = *I(p.Add(a, v(u(l0))+48))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	j = A - D
	if j != 0 {
		l = j
		goto c
	}
	k = Fn52071(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = k
c:
	f = l
	e = l2 + -1
	n = l1
d:
	o = *I(p.Add(a, v(u(l0))+16))
	if u(f) < u(e) {
		goto e
	}
	g = e
f:
	c = o
	d = n
g:
	if u(o+g) <= u(c) {
		goto h
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
	r = 1
	s = d + r
	t = c + r
	if q != 10 {
		c = t
		d = s
		goto g
	}
	y = t
	h = s
i:
	*I(p.Add(a, v(u(l0))+16)) = y
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(G)
	return h - l1
b:
	return 0
a:
	return 0
e:
	g = f
	goto f
h:
	w = e - g
	if w == 0 {
		y = c
		h = d
		goto i
	}
	x = Fn52071(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	f = x
	e = w
	n = d
	goto d
}
func Fn52166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, n, o, q, g, h, r, s, c, t, j, k, w i
	var x, l, y i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(l2) < u(d) {
		b = l2
	} else {
		b = d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(b) < u(e) {
		g = i(u(b) >> 5)
		h = g << 2
		if h == 0 {
		} else {
			r = *I(p.Add(a, u(l0)))
			s = *I(p.Add(a, u(l1)))
			base.MemoryCopy(m, r, s, h)
		}
		c = b & 31
		if c == 0 {
		} else {
			t = *I(p.Add(a, u(l0)))
			j = g << 2
			k = t + j
			w = *I(p.Add(a, u(l1)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(w+j)), 0, 4)))
			l = -1
			y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, u(k))) = x&i(u(l)>>(uint(32-c)%32)) | y&(l<<(uint(c)%32))
		}
		return b
	}
	f = i(u(e+31)>>3) & 536870908
	if f == 0 {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, u(l1)))
		base.MemoryCopy(m, n, o, f)
	}
	q = *I(p.Add(a, v(u(l0))+4))
	return q
}
func Fn52674(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11147656
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	Fn9058(m, c)
	a = m.M
	b = 0
	*I(p.Add(a, v(u(l0))+176)) = b
	d = *I(p.Add(a, v(u(l0))+172))
	Fn9058(m, d)
	a = m.M
	*I(p.Add(a, v(u(l0))+172)) = b
	e = *I(p.Add(a, v(u(l0))+164))
	Fn9058(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+164)) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	Fn9058(m, f)
	a = m.M
	*I(p.Add(a, v(u(l0))+184)) = b
	g = i(*S(p.Add(a, v(u(l0))+147)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+136))
		j = *I(p.Add(a, v(u(l0))+144))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	k = i(*S(p.Add(a, v(u(l0))+123)))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+112))
		n = *I(p.Add(a, v(u(l0))+120))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	return l0
}
func Fn52819(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g, h, l, n, o, q, r, s, t i
	var w j
	_ = s
	d = m.G0
	b = d - 16
	m.G0 = b
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = f + -1
	*I(p.Add(a, v(u(l0))+32)) = c
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1523
	*I(p.Add(a, v(u(b))+8)) = 337518
	w = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = w
	Fn52839(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = h + -1
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(l))
	n = base.AtomicLoad32_8u(m, l0, i(28))
	if n != 1 {
		goto a
	}
	o = 0
	base.AtomicStore32_8(m, l0, i(28), o)
	q = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = t + 1
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn52827(m *base.Module, l0 int32) {
	var k u
	a := m.M
	var l, c, b, n, f, d, e, o, q, r, s, t i
	var g j
	_, _ = n, t
	l = m.G0
	c = l - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = base.AtomicFence(m)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if f < 1 {
		goto a
	}
	d = f
b:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d+-1)))
	if e == d {
		goto c
	}
	if 0 < e {
		d = e
		goto b
	}
a:
	g = base.I64_extend_i32_u(i(340455)) | 3354369458176
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	Fn58609(m, b, 0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	return
c:
	q = 781
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 50, 2))) = h(q)
	*I(p.Add(a, v(u(b))+40)) = 340455
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+376)), 0, 4)))
	t = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(s)))
	goto e
d:
	return
}
func Fn53036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, e, f, g, o, q, h, r, d, s, t, w, j i
	_ = s
	c = Fn58917(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		return -4
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	base.MemoryCopy(m, l, l1, i(140))
	n = *I(p.Add(a, v(u(c))+384))
	if n == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+388))
	if e != 0 {
		g = e
		goto d
	}
	f = *I(p.Add(a, v(u(c))+392))
	if f == 0 {
		goto a
	}
	g = f
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if o&-3 != 5 {
		goto a
	}
	return 0
b:
	return 0
a:
	q = i(*B(p.Add(a, v(u(c))+239)))
	if q != 1 {
		goto c
	}
	h = *I(p.Add(a, v(u(c))+264))
	if h == 0 {
		goto e
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6321, 1))))
	if r != 0 {
		goto c
	}
e:
	d = 0
	*B(p.Add(a, v(u(c))+239)) = b(d)
	*I(p.Add(a, v(u(c))+240)) = d
	s = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(18426988), 4))), base.Ui32(i(1))))
c:
	t = Fn58922(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 10 {
		goto f
	}
	j = -3
g:
	return j
f:
	j = 0
	goto g
}
func Fn53392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, j, k, l, n, o, d, e, c, q, f, r, s i
	_ = g
	g = Fn53370(m, l0+24, l1+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 1))))
	if j != 1 {
		goto b
	}
	k = 0
	*B(p.Add(a, v(u(l1))+208)) = b(k)
	Fn53390(m, l0+68, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 296, 4)))
	if n != 89472 {
		goto c
	}
	o = *I(p.Add(a, v(u(l1))+120))
	if o != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(l1))+76))
	e = *I(p.Add(a, v(u(l1))+80))
	if d == e {
		goto e
	}
	c = d
f:
	Fn53391(m, l0, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 96
	if f != e {
		c = f
		goto f
	}
e:
	return
a:
	return
d:
	Fn58989(m, 1085195, 512239, 3125)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 842242, 512239, 3124)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53837(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, b, e, l, n, o, q, r, s, t, c i
	var f, w, x, y j
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	b = g + h*9120
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8916, 4)))
	if e == d {
		c = d
		goto a
	}
	l = 0
	n = *I(p.Add(a, k[26]))
	if n == l {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if o != 1 {
		goto b
	}
	f = *J(p.Add(a, v(u(l0))+96))
	if f == 0 {
		goto c
	}
	w = Fn7923(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	x = j(*U(p.Add(a, k[26])))
	if x*1000000 <= w-f {
		c = 1
		goto a
	}
c:
	y = *J(p.Add(a, v(u(b))+v(k[27])))
	*J(p.Add(a, v(u(b))+v(k[27]))) = y + 1
	return 0
a:
	return c
b:
	r = *I(p.Add(a, v(u(b))+220))
	s = *I(p.Add(a, v(u(b))+240))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	c = base.B2i32(u(i(u((1024-r)*s)>>12)+t) <= u(e&2147483647))
	goto a
d:
	return 0
}
func Fn53967(m *base.Module, l0 int32) {
	a := m.M
	var b, h, q, c, j, r, d, k, s, e, l, t, f, n, w, g i
	var o, x i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	c = h
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto c
	}
b:
	d = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	e = k
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn59057(m, d, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto e
	}
d:
	f = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	g = n
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, f, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto g
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	return
a:
	return
}
func Fn53968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, d, h, x, j, e, y, b, k, f, z, g, l, n, o i
	var q, r, A, C, s, D, t i
	_ = z
	w = m.G0
	c = w - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	d = l0
	h = l1
b:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = y
	k = j + 4
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = base.B2i32(f < e)
	if f < e {
		goto d
	}
	g = b
e:
	if f < e {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
	if n != 0 {
		b = n
		k = g
		goto c
	}
	o = d + 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	r = h + -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	s = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, q, l2, o, r, c+15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	t = r - s
	if t != 0 {
		d = o + s
		h = t
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	g = k
	goto e
f:
	l = 4
	goto g
h:
	return
}
func Fn54098(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, b, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	d = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 486622)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, d, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, u(b)))
	Fn9058(m, x)
	a = m.M
c:
	m.G0 = c + 16
	return o
b:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto d
	}
	t = *I(p.Add(a, u(b)))
	Fn9058(m, t)
	a = m.M
d:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn54099(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, b, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 276, 4)))
	d = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 473157)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, d, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, u(b)))
	Fn9058(m, x)
	a = m.M
c:
	m.G0 = c + 16
	return o
b:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto d
	}
	t = *I(p.Add(a, u(b)))
	Fn9058(m, t)
	a = m.M
d:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn54261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, l, d, e, n, o, q, r, s, t, w, f i
	var x, y i
	_, _, _, _ = k, o, s, x
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = 96
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(j)
	k = Fn9639(m, l0, c+12, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = h
c:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e == 96 {
		goto d
	}
	if e != 0 {
		f = e
		goto b
	}
	n = 96
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	o = Fn9639(m, l0, c+15, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 16
		return l0
	}
a:
	return 0
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(f)
	x = Fn9639(m, l0, c+14, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = d + 1
	goto c
d:
	r = 96
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(r)
	s = Fn9639(m, l0, c+13, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, u(d))))
	f = w
	goto b
}
func Fn54480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, j, l, c, n, o, q, r, d, s, t, w, x, y, z, A i
	var e, f, C i
	g = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u((g-j)&l0)), 42, 1))))
	if -1 < l {
		goto d
	}
	c = l0 + -5
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	o = n | 16
	*B(p.Add(a, u(c))) = b(o)
	Fn57536(m, l0, 36, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1100, 4)))
	if 2 <= u(r+-1) {
		goto b
	}
c:
	return
b:
	y = *I(p.Add(a, k[28]))
	z = Fn54481(m, l1+544, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = (y + -1) & l0
	f = 8
	C = e<<(uint(f)%32) | i(u(e&65280)>>(uint(f)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))) = h(C)
	goto c
d:
	d = l0 + -6
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	t = s | 16
	*B(p.Add(a, u(d))) = b(t)
	Fn57536(m, l0, 26, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1100, 4)))
	if u(x+-1) < 2 {
		goto c
	}
	goto b
a:
	return
}
func Fn54673(m *base.Module, l0 int32) {
	a := m.M
	var o, q, r, s, t, c, w, l, d, n, e, x, y, f, g, h i
	var z, A, C i
	var D, E j
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18407904, 4)))
	if q == o {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 62, 1))))
	if r&16 == 0 {
		goto d
	}
	Fn53913(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 413, 1))) = b(t)
	c = Fn54674(m, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	D = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(n)+8) <= v(D) {
		f = d
		g = n
		goto b
	}
	e = Fn59052(m, l, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	h = 0
f:
	*I(p.Add(a, v(u(c))+4)) = h
	E = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = E
	z = *I(p.Add(a, k[29]))
	A = *I(p.Add(a, v(u(c))+8))
	Fn59022(m, z, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	return
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + 8
	h = f + g
	goto f
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = e
	g = y
	goto b
}
func Fn54806(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, q, k, c, r, s, t, d, l, e, w, x, f, g, n i
	var y, z i
	var o, A j
	h = 0
	b = Fn59055(m, h, 512, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	k = b + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	c = b + 24
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	*I(p.Add(a, u(k))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(t))
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	A = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(l)+64) <= v(A) {
		f = l
		g = d
		goto b
	}
	e = Fn59052(m, b, 60)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	n = 0
e:
	y = Fn54805(m, n, l0, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = f + 64
	n = g + f
	goto e
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = x
	g = e
	goto b
}
func Fn55112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, k, d, e, l, c, n, f, o, q, r, s, t, w i
	var x, y, z i
	var A, B j
	_, _, _, _ = o, r, w, y
	g = 0
	h = m.G0
	b = h - 160
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	d = l0 + 8
	e = Fn55113(m, k, l0+4, d, l1, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 1
	c = Fn52838(m, b+8, 3, 11840)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	f = c + 4
	o = Fn9639(m, f, 1549663, 35)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	r = Fn8127(m, f, A)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = Fn59015(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = b + 160
	return e
a:
	return 0
b:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn59015(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn55128(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t i
	var w j
	_, _, _ = d, g, s
	c = m.G0
	b = c - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 9223372036854775807
	d = Fn55129(m, l0, 1, b+16, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1416
	*I(p.Add(a, v(u(b))+24)) = 339915
	w = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = w
	Fn52839(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn55114(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(l))
	n = base.AtomicLoad32_8u(m, l0, i(28))
	if n != 1 {
		goto b
	}
	o = 0
	base.AtomicStore32_8(m, l0, i(28), o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = t + 1
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn55350(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, b, o, q, r, s, t, w i
	var c i
	d = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 1))))
	if f != 1 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))))
	if h&64 == 0 {
		goto b
	}
	Fn58989(m, 1465729, 509275, 2040)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = Fn55344(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 10 {
		c = 10
		goto f
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, u(l0)))
	Fn55203(m, q, b, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4)))))
	c = w
f:
	return c
c:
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
b:
	k = base.AtomicLoad32_8u(m, l0, i(4))
	if k == 2 {
		goto e
	}
	Fn58989(m, 770399, 509275, 2041)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto d
a:
	return 0
}
func Fn55455(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k, l, n, o, q, r, s, t, d i
	var w j
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	c = Fn9646(m, b, 57197)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn55458(m, l0, c, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+12))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
c:
	m.G0 = b + 16
	if g != 0 {
		goto d
	}
	d = 300
e:
	return d
b:
	k = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < l {
		goto f
	}
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return 0
d:
	d = q
	goto e
}
func Fn55515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, h, b, c, d, j, k, s, l, e, f, g, n, o, q i
	r = 0
	if u(l2) < 24 {
		q = r
	} else {
		if u(l2) < 12 {
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			b = 24
			c = 65280
			d = 8
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h<<(uint(b)%32) | h&c<<(uint(d)%32) | (i(u(h)>>(uint(d)%32))&c | i(u(h)>>(uint(b)%32)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = j<<(uint(b)%32) | j&c<<(uint(d)%32) | (i(u(j)>>(uint(d)%32))&c | i(u(j)>>(uint(b)%32)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k<<(uint(b)%32) | k&c<<(uint(d)%32) | (i(u(k)>>(uint(d)%32))&c | i(u(k)>>(uint(b)%32)))
		}
		if base.B2i32(11 < u(l2)) == 0 {
			q = r
		} else {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			if s != 2 {
				q = r
			} else {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				e = 24
				f = 65280
				g = 8
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l<<(uint(e)%32) | l&f<<(uint(g)%32) | (i(u(l)>>(uint(g)%32))&f | i(u(l)>>(uint(e)%32)))
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n<<(uint(e)%32) | n&f<<(uint(g)%32) | (i(u(n)>>(uint(g)%32))&f | i(u(n)>>(uint(e)%32)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = o<<(uint(e)%32) | o&f<<(uint(g)%32) | (i(u(o)>>(uint(g)%32))&f | i(u(o)>>(uint(e)%32)))
				q = 1
			}
		}
	}
	return q
}
func Fn55538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, t, w, d i
	var x, y i
	var z, A j
	_ = o
	b = m.G0
	c = Fn9055(m, 6960)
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
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = Fn55539(m, c, f, g, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	return k
b:
	d = Fn9036(m, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	if n != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	o = Fn9042(m, i(z))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Fn9045(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		{
			m.ExcTag = u(s)
			m.ExcVals[0] = v(A)
			m.ExcPending = 1
		}
		goto a
	}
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
func Fn55630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, c, d, h, j, e, k, l, f, n i
	g = m.G0
	a = g - 96
	m.G0 = a
	if u(l2) <= 1182 {
		goto b
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = c
	*I(p.Add(b, v(u(a))+12)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = a + 52
	*I(p.Add(b, v(u(a))+84)) = a + 16
	d = l1 + 1072
	h = Fn57669(m, -1, a+84, d, c)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		f = c
		goto c
	}
	e = 1
	*I(p.Add(b, v(u(a))+12)) = e
	*I(p.Add(b, v(u(a))+48)) = 32
	k = Fn57668(m, a+12, e, d)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
c:
	m.G0 = a + 96
	return f
b:
	Fn58989(m, 294569, 504916, 742)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn55809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, g, c, d, b, l, n, o, q, r, h, e, f, s, t i
	var w, x i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = k
	c = 0
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if d != j {
		g = d
		c = d
		goto a
	}
	if c == 0 {
		goto b
	}
	b = c
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if l == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+28)) = 0
d:
	Fn59003(m, l1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	Fn9058(m, b)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, v(u(l0))+96)) = o + -44
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, v(u(l1))+4))
	h = r
	e = 0
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if f != q {
		h = f
		e = f
		goto f
	}
	if e != 0 {
		b = e
		goto c
	}
b:
	s = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, u(l1)))
	Fn58995(m, s, t)
	a = m.M
	w = *I(p.Add(a, u(l1)))
	Fn9058(m, w)
	a = m.M
	Fn9058(m, l1)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, v(u(l0))+96)) = x + -68
	return
e:
	return
}
func Fn55865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, e, f, o, q, g, h, j, r, s, k, l, t, d, w i
	var x i
	Fn55860(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, v(u(l1))+12))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c+e<<2)), 0, 4)))
		if f == l0 {
		} else {
			if f == 0 {
				k = c
				l = e
			} else {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
				q = i(*B(p.Add(a, v(u(l1))+24)))
				*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(q)
				g = *I(p.Add(a, v(u(l1))+20))
				h = *I(p.Add(a, v(u(l1))+12))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(g+h<<2)), 0, 4)))
				r = *I(p.Add(a, v(u(l1))+36))
				*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = r
				s = *I(p.Add(a, v(u(l1))+28))
				*I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4))) = s
				k = g
				l = h
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = t
			d = *I(p.Add(a, v(u(l0))+8))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = d
			*I(p.Add(a, v(u(l1))+36)) = d
			w = *I(p.Add(a, u(l0)))
			*I(p.Add(a, v(u(l1))+4)) = w
			*I(p.Add(a, base.MemoryEA(m, v(u(k+l<<2)), 0, 4))) = l0
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			*B(p.Add(a, v(u(l1))+24)) = b(x)
			*I(p.Add(a, v(u(l1))+48)) = 1
		}
	}
	return
}
func Fn55878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, e, f, o, q, g, h, j, r, s, k, l, t, d, w i
	var x i
	Fn55873(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(a, v(u(l1))+12))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c+e<<2)), 0, 4)))
		if f == l0 {
		} else {
			if f == 0 {
				k = c
				l = e
			} else {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
				q = i(*B(p.Add(a, v(u(l1))+24)))
				*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(q)
				g = *I(p.Add(a, v(u(l1))+20))
				h = *I(p.Add(a, v(u(l1))+12))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(g+h<<2)), 0, 4)))
				r = *I(p.Add(a, v(u(l1))+36))
				*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = r
				s = *I(p.Add(a, v(u(l1))+28))
				*I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4))) = s
				k = g
				l = h
			}
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = t
			d = *I(p.Add(a, v(u(l0))+8))
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4))) = d
			*I(p.Add(a, v(u(l1))+36)) = d
			w = *I(p.Add(a, u(l0)))
			*I(p.Add(a, v(u(l1))+4)) = w
			*I(p.Add(a, base.MemoryEA(m, v(u(k+l<<2)), 0, 4))) = l0
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			*B(p.Add(a, v(u(l1))+24)) = b(x)
			*I(p.Add(a, v(u(l1))+48)) = 1
		}
	}
	return
}
func Fn56007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, d, c, k, l, n, o, f, q, r, s, t, w, g, x i
	var y, z i
	var A j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(h) <= u(l1) {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
		d = e + l1<<5
		c = *I(p.Add(a, v(u(l0))+504))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l
		A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = A
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = n
		o = i(*B(p.Add(a, v(u(l0))+624)))
		if o != 0 {
			f = l1
		} else {
			f = 0
		}
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e+f<<5)), 8, 4))) = q
		r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = r
		s = *I(p.Add(a, v(u(l0))+504))
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
		if t&1 != 0 {
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
			g = w + i(u(l1)>>3)
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
			y = x & base.I32_rotl(i(-2), l1&7)
			*B(p.Add(a, u(g))) = b(y)
			z = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(z)
		}
		*I(p.Add(a, v(u(l0))+576)) = l1
	}
	return
}
func Fn56019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, Y, f, Z, c, A, g, C, h, j, D, k, l, E, n, F i
	var o, G, H, J, K, L, aa, ab, N, q, r, O, s, P, t, Q i
	var R, d, S, w, x, ac, ad, ae, e, T, af, ag, U, ah, V, ai i
	var W, X, y i
	z = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	f = Y + 132
	Z = m.G0
	c = Z - 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if u(g) <= u(A) {
		L = z
		goto b
	}
	C = 0
	h = A
	j = -1
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if D == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = D
	k = 0
	l = c + 8
i:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if E == 0 {
		goto j
	}
	n = 0
	F = j - k
k:
	o = 1
	G = F + o
	if i(u(E)>>(uint(n)%32))&o == 0 {
		n = n + o
		F = G
		goto k
	}
	d = G
c:
	*I(p.Add(a, v(u(l0))+276)) = l1
	S = 0
	if d == -1 {
		y = S
		goto d
	}
	w = l0 + 552
	x = Fn22207(m, w, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l2 == 0 {
		e = x
		goto e
	}
	if x != 0 {
		e = x
		goto e
	}
	ad = Fn22205(m, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = ad
e:
	if e != 0 {
		V = e
		goto l
	}
	T = *I(p.Add(a, v(u(l0))+504))
	if l2 == 0 {
		goto m
	}
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 280, 1))) = b(af)
m:
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 283, 1))) = b(ag)
	U = Fn56020(m, l0, d, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if U == 0 {
		y = S
		goto d
	}
	V = U
l:
	Fn22185(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+504))
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 283, 1))) = b(X)
	*B(p.Add(a, v(u(W))+280)) = b(X)
	y = V
d:
	return y
f:
	d = -1
	goto c
b:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, v(u(f))+8))
	N = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aa & (ab ^ N)
	q = z
	r = L + N
n:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+q)), 0, 1))))
	if O == 0 {
		goto o
	}
	s = 0
	P = r
p:
	t = 1
	Q = P + t
	if i(u(O)>>(uint(s)%32))&t == 0 {
		s = s + t
		P = Q
		goto p
	}
	d = Q
	goto c
q:
	L = J << 5
	goto b
h:
	J = C + 1
	K = h + 4
	if u(K) < u(g) {
		C = J
		h = K
		j = j + 32
		goto g
	}
	goto q
j:
	H = k + -8
	if H != -32 {
		k = H
		l = l + 1
		goto i
	}
	goto f
o:
	R = q + 1
	if R != 4 {
		q = R
		r = r + 8
		goto n
	}
	goto f
a:
	return 0
}
func Fn56170(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, h, j, c, f, b, q, r, s, t, k, w, x, y, z i
	var A, B, C, D, E, d, l, n, e i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h != 0 {
		goto d
	}
	e = 0
a:
	return e & 1
d:
	j = g
	c = h
	f = 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if b == 0 {
		d = f
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 344, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, b, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 2 {
		d = f
		goto c
	}
	k = 0
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 168, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 15 {
		e = k
		goto a
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 152, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(c))+60))
	if C == base.B2i32(E != 15060140) {
		e = k
		goto a
	}
	d = 1
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n != 0 {
		j = l
		c = n
		f = d
		goto e
	}
	e = d
	goto a
b:
	return 0
}
func Fn56755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, n, o, q, r, s, t, w, x, c, y i
	var d, e, z, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = Fn56804(m, g, l1, -1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	if b != 0 {
		goto b
	}
	f = 0
c:
	return f
a:
	return 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, j+24, 23, 2, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, o+38, 0, 1, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, t+12, -1, 4, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 2))))
	e = 8
	if (d<<(uint(e)%32)|i(u(d)>>(uint(e)%32)))&65535 == 23 {
		f = c
		goto c
	}
	Fn58989(m, 1010026, 506875, 158)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56825(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, k, e, c, f, l, n, o, q, r, g i
	var h j
	d = 0
	b = Fn59055(m, d, 250000, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1156, 4))) = 0
		return 13
	}
	e = b + 16
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	c = b + 24
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, u(e))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	n = l + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(n))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1200, 4))) = b
	*I(p.Add(a, v(u(l0))+1196)) = 23864
	*I(p.Add(a, v(u(l0))+1192)) = 23865
	*I(p.Add(a, v(u(l0))+1156)) = b
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14862284, 4)))
	q = Fn66511(m, l0+1160, o, 8, 15, 7, f, 1068516, 56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = 10
c:
	return g
a:
	return 0
b:
	g = 1000
	goto c
}
func Fn56872(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, j, l, n, b, o, q, r, s, t, w i
	var x, y, z i
	_, _ = l, y
	d = 0
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(d))
	f = base.AtomicLoad32_8u(m, c, i(28))
	if f != 1 {
		goto c
	}
	g = 0
	base.AtomicStore32_8(m, c, i(28), g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = n + 1
c:
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	if b == o {
		goto b
	}
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), u(q))
	r = base.AtomicLoad32_8u(m, b, i(28))
	if r != 1 {
		goto b
	}
	s = 0
	base.AtomicStore32_8(m, b, i(28), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = z + 1
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn57206(m *base.Module, l0 int64) int64 {
	var a d
	var e, b, c j
	var f, g, h, k i
	if v(l0) <= 8388607 {
		goto b
	}
	a = base.F64_add(base.F64_mul(base.F64_convert_i64_u(l0), d(0.9375)), d(-194560))
	if base.F64_ge(a, d(5.775257263157895e+06)) == 0 {
		goto c
	}
	e = Fn57209(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = -512
	c = (base.I64_trunc_sat_f64_u(a) - (base.I64_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i64_u(e), d(0.1))))+511)&b) & b
	if !(v(c) <= 5774745) {
		return c
	}
	Fn58989(m, 93259, 502953, 330)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1002304, 502953, 322)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 13234, 502953, 318)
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
func Fn57282(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, l, n, o, q, r, s, t, c, w, x, y i
	var d i
	e = m.G0
	b = e - 48
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if f != 1 {
		d = 11
		goto b
	}
	Fn57281(m, b+8, l0, 1, l1, l2, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18411744, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))))
	if l != 0 {
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, k[30]))
	m.T0[q].(func(*base.Module, i, i, i, j, j))(m, 18411732, n, o, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if t < 0 {
		goto d
	}
	c = l0 + 20
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = Fn57617(m, b+8, c, w, l3, l1, base.I32_wrap_i64(l2), 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	m.G0 = b + 48
	return d
a:
	return 0
d:
	c = s
	goto e
}
func Fn57346(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r i
	var s j
	_ = o
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1563
	*I(p.Add(a, v(u(b))+8)) = 513418
	s = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = s
	Fn52839(m, l0+1600, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 1))))
	if e&2 != 0 {
		goto b
	}
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(f))
	g = base.AtomicLoad32_8u(m, l0, i(1628))
	if g != 1 {
		goto c
	}
	h = 0
	base.AtomicStore32_8(m, l0, i(1628), h)
	l = *I(p.Add(a, v(u(l0))+1604))
	Fn57688(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = q + 1
c:
	m.G0 = b + 16
	return
a:
	return
b:
	Fn58989(m, 1451819, 513418, 1565)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, q, r, e, d, s, f, j, t, k, l, n, w, b i
	var o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if g != 0 {
		h = i(512) << (uint(g) % 32)
	} else {
		h = 0
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	e = q<<8&32512 | r + -3
	d = c + h - e<<1
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 2))))
	if s == 0 {
		if l1 == 0 {
			w = i(*H(p.Add(a, v(u(l0))+6)))
			b = d + w*-20
		} else {
			f = d + e*-13
			j = 0
			t = i(*H(p.Add(a, v(u(l0))+6)))
			k = t * -20
			l = j - k
			if l == j {
				b = f
			} else {
				n = f + k
				base.MemoryCopy(m, n+-15, n, l)
				b = f
			}
		}
	} else {
		b = d - e<<2
	}
	o = d - b
	if o == 0 {
	} else {
		base.MemoryCopy(m, b+-2, b, o)
	}
	return
}
func Fn57790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, h, d, k, e, q, r, f, g, c, l, s i
	var t j
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	t = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(k)+48) <= v(t) {
		f = d
		g = k
		goto b
	}
	e = Fn59052(m, h, 44)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		c = n
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = e
	g = r
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + 48
	c = f + g
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l0
	*I(p.Add(a, u(c))) = 17
	if l1 != 14862344 {
		goto d
	}
	l = 1
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(l)
	return c
a:
	return 0
f:
	Fn58989(m, 295566, 506371, 435)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 != 14862348 {
		goto f
	}
	l = 0
	goto e
}
func Fn58161(m *base.Module, l0 int32) {
	a := m.M
	var g, h, l, d, b, c, n, o, q, e, r, s, t, w, x, y i
	var f, z j
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427058, 1))))
	if h&32 == g {
		goto a
	}
	l = 0
	f = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(18456760), 8))), base.Ui64(j(1))))
	z = *J(p.Add(a, base.MemoryEA(m, 0, 18456776, 8)))
	if z < f {
		goto a
	}
	*J(p.Add(a, k[31])) = f + -1
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if b == 0 {
		e = d
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn58162(m, b, n)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn58162(m, b, o)
	a = m.M
	Fn9058(m, c)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
	q = *I(p.Add(a, u(l0)))
	e = q
c:
	Fn58159(m, e+72)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	Fn58159(m, s+65632)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	Fn53150(m, w+4)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *I(p.Add(a, u(l0)))
		Fn9058(m, y)
		a = m.M
		*I(p.Add(a, u(l0))) = 0
		return
	}
b:
	return
}
func Fn58517(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, l, n, e, d, o, q, r, s, t, w i
	var x, y j
	_, _ = t, y
	f = m.G0
	c = f - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 1094
	*I(p.Add(a, v(u(c))+8)) = 503904
	x = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = x
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	Fn52839(m, g+44, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if l != 0 {
		goto b
	}
	y = Fn58518(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*B(p.Add(a, v(u(l0))+4)) = b(e)
	d = *I(p.Add(a, k[32]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(44), 4))), u(e))
	o = base.AtomicLoad32_8u(m, d, i(72))
	if o != 1 {
		goto c
	}
	q = 0
	base.AtomicStore32_8(m, d, i(72), q)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = w + 1
c:
	m.G0 = c + 16
	return
a:
	return
}
func Fn58673(m *base.Module, l0 int32) {
	var k u
	a := m.M
	var l, c, b, n, f, d, e, o, q, r, s, t i
	var g j
	_, _ = n, t
	l = m.G0
	c = l - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = base.AtomicFence(m)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if f < 1 {
		goto a
	}
	d = f
b:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d+-1)))
	if e == d {
		goto c
	}
	if 0 < e {
		d = e
		goto b
	}
a:
	g = base.I64_extend_i32_u(i(507017)) | 3818225926144
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	Fn58609(m, b, 0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	return
c:
	q = 889
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 50, 2))) = h(q)
	*I(p.Add(a, v(u(b))+40)) = 507017
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+376)), 0, 4)))
	t = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(s)))
	goto e
d:
	return
}
func Fn58676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, c, j, d, e, f, k, l, n i
	if l1 != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(g) <= u(l2) {
		goto c
	}
	b = 0
d:
	c = l0 + b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	if u(l2) < u(j+d) {
		goto e
	}
	e = b + 12
	if e != 468 {
		b = e
		goto d
	}
f:
	Fn58989(m, 205173, 507017, 978)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 0, 507017, 933)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 469913, 507017, 965)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if f == 0 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	return f + k*(l2-d)
}
func Fn58718(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, e, l, n, f, o i
	var q, d j
	g = m.G0
	c = g - 16
	m.G0 = c
	Fn58719(m, l0, 127)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = Fn9060(m, 1, 72)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2600
	*I(p.Add(a, v(u(c))+8)) = 515630
	q = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = q
	Fn58606(m, e, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18516420, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18516428, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18516433, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, 0, 18516448, 1))) = b(f)
	*I(p.Add(a, k[33])) = f
	Fn53123(m, 18516420, 101, 515630, 2602)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn59096(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, k, l, e, n, d, o, q, f, r, s, g, t, w, x i
	var y, h, z, A i
	_, _, _ = k, x, z
	j = m.G0
	c = j - 16
	m.G0 = c
	k = Fn9639(m, l0, 40010, 3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = l1
c:
	n = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(n)
	d = Fn16289(m, l0, c+15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = q + -12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+r)), 12, 4))) = 2
	s = *I(p.Add(a, u(f)))
	g = d + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(g))+4)) = t&-75 | 8
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	x = Fn8117(m, d, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = e + 1
	if u(h) < u(l1+l2) {
		e = h
		goto c
	}
b:
	z = Fn9639(m, l0, 1475708, 1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn59632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, s, t, c, f, G, w, d, J, e, g, K, l, n i
	var x, j, y, L, o, z, N, O, q, r, A, B, k, P, C, Q i
	var R, D i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	t = F - s
	c = t >> 1
	if c < -1 {
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	if f&16 == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	w = f & 2
	if w != 0 {
		goto c
	}
	d = G
d:
	if c != -1 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if w != 0 {
		goto f
	}
	e = J
g:
	if d < 1 {
		n = e
		goto b
	}
	g = e
h:
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if K == 0 {
		n = g
		goto b
	}
	l = g + 2
	if u(l) < u(e+d<<1) {
		g = l
		goto h
	}
	n = l
b:
	j = (n - e) >> 1
i:
	if 1023 < j {
		goto j
	}
	y = j<<5 | f&31
k:
	L = y & 65519
	*H(p.Add(a, v(u(b))+4)) = h(L)
a:
	o = *I(p.Add(a, v(u(l0))+4))
	z = c + l1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	O = i(*H(p.Add(a, v(u(o))+4)))
	if O&2 != 0 {
		goto l
	}
	q = N << 1
m:
	if q < z {
		goto n
	}
	r = q
o:
	A = 256
	if A < r {
		goto p
	}
	B = A
q:
	k = Fn60357(m, o, B)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+8)) = k
	if k != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 7
	return 0
c:
	d = 29
	goto d
e:
	if c < d {
		goto t
	}
	x = d
u:
	j = x
	goto i
f:
	e = b + 6
	goto g
t:
	x = c
	goto u
j:
	*I(p.Add(a, v(u(b))+8)) = j
	y = f | -32
	goto k
l:
	q = 58
	goto m
n:
	r = z
	goto o
p:
	B = r
	goto q
r:
	return 0
s:
	*I(p.Add(a, v(u(l0))+16)) = k + t
	*I(p.Add(a, v(u(l0))+12)) = k + (E - s)
	C = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	R = i(*H(p.Add(a, v(u(C))+4)))
	if R&2 != 0 {
		goto v
	}
	D = Q
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = D - c
	return 1
v:
	D = 29
	goto w
}
func Fn59663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, c, e, q, r, f, g, k, l, n, s, t, w i
	var x j
	_ = s
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if e&1 == 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		f = base.I32_extend16_s(e)
		if f < 0 {
			g = r
		} else {
			g = f >> 5
		}
		k = d - c
		l = g
	} else {
		q = 2
		*H(p.Add(a, v(u(l1))+4)) = h(q)
		k = d - c
		l = 0
	}
	n = 0
	s = Fn60381(m, l1, n, l, c, n, k>>1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		w = i(m.ExcTag)
		x = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
		{
			m.ExcTag = u(w)
			m.ExcVals[0] = v(x)
			m.ExcPending = 1
		}
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	m.G0 = b + 16
	return
}
func Fn59794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, k, l, n, o, q, r i
	var s j
	_ = k
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn60392(m, 64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	g = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(g)
	*I(p.Add(a, u(c))) = 11515044
	k = Fn60348(m, c, l1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+20)) = l2
	Fn60059(m, b+28, e, b+16, b+12, 3, l3)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		m.G0 = b + 32
		return r
	}
a:
	return 0
c:
	n = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto a
}
func Fn59916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, d, c, q, e, f, r, s, g, t, j, k, w i
	var x i
	_, _ = r, w
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < n {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = i(*T(p.Add(a, v(u(l1))+4)))
	if d < 0 {
		goto c
	}
	c = d >> 5
d:
	if c < 65536 {
		goto e
	}
	*I(p.Add(a, u(l4))) = 8
a:
	m.G0 = b + 16
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	e = i(*T(p.Add(a, v(u(l3))+4)))
	if e < 0 {
		goto f
	}
	f = e >> 5
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(c)
	r = Fn60342(m, l3, b+14, 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
	g = 0
	t = *I(p.Add(a, v(u(l1))+8))
	j = i(*T(p.Add(a, v(u(l1))+4)))
	if j < g {
		goto h
	}
	k = j >> 5
i:
	w = Fn60383(m, l3, l1, g, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
c:
	c = o
	goto d
f:
	f = q
	goto g
b:
	return
h:
	k = t
	goto i
}
func Fn59938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, c, l, n, o, q, d, e, f, g, r, s, t, j i
	b = l1
	k = m.G0
	c = k - 16
	m.G0 = c
	if 16383 < u(b) {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, l2<<15|b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	j = o
c:
	m.G0 = c + 16
	return j
a:
	d = i(u(b) >> 16)
	if u(b) < 1073676288 {
		goto d
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(b)
	e = d
	f = 3
	g = 32767
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(e)
	r = g | l2<<15
	*H(p.Add(a, v(u(c))+10)) = h(r)
	s = Fn59933(m, l0, c+10, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = s
		goto c
	}
b:
	return 0
d:
	e = b
	f = 2
	g = d | 16384
	goto e
}
func Fn60280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, w, x, b, f, g, h, j, c, d, y, z, e i
	var k, A, C, D, l, n, o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if q|r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(l0))+20)))
	if s&1 != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Fn60273(m, l0, t, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f < 1 {
		goto a
	}
	g = 0
	h = b
	j = f
	c = g
	d = g
c:
	if j <= d {
		e = 0
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+c)), 0, 4)))
	e = z
d:
	k = *I(p.Add(a, v(u(l0))+44))
	if k == 0 {
		goto e
	}
	A = Fn60639(m, k, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto f
	}
e:
	Fn60270(m, l0, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
f:
	l = d + 1
	n = *I(p.Add(a, v(u(l1))+44))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if l < o {
		h = n
		j = o
		c = c + 4
		d = l
		goto c
	}
a:
	return l0
b:
	return 0
}
func Fn60390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, o, E, q, r, F, f, g, G, h, s, J, t, K i
	var w, x, j, k, l, y, z, A, C, D, n, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == b {
		return 1
	}
	e = 0
	if c == e {
		d = e
		goto a
	}
	if b == 0 {
		d = e
		goto a
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if o&1 == 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	return E & 1
a:
	return d
c:
	q = 0
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	if r&1 != 0 {
		d = q
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = base.I32_extend16_s(o)
	if f < 0 {
		goto d
	}
	g = f >> 5
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = base.I32_extend16_s(r)
	if h < 0 {
		goto f
	}
	s = h >> 5
g:
	if g != s {
		d = q
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if f&2 != 0 {
		goto h
	}
	t = J
i:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if h&2 != 0 {
		goto j
	}
	w = K
k:
	x = g << 1
	j = 0
	if x == j {
		n = j
		goto b
	}
	k = t
	l = w
	y = x
l:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if z != A {
		goto m
	}
	C = 1
	D = y + -1
	if D != 0 {
		k = k + C
		l = l + C
		y = D
		goto l
	}
	n = j
b:
	d = base.B2i32(n == 0)
	goto a
d:
	g = F
	goto e
f:
	s = G
	goto g
h:
	t = c + 6
	goto i
j:
	w = b + 6
	goto k
m:
	n = z - A
	goto b
}
func Fn60877(m *base.Module) int32 {
	a := m.M
	var z, e, A, B, C, D, f, E, F, g, b, G, H, c, h, l i
	var n, o, q, r, s, t, w, x, K, L, y i
	var d, N, O, P, Q, R, S j
	z = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	if e == 0 {
		A = m.G1
		B = *I(p.Add(a, base.MemoryEA(m, v(u(A+540)), 0, 4)))
		return B
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4604, 4)))
	D = *I(p.Add(a, v(u(e))+v(k[34])))
	if D < 0 {
		goto b
	}
	f = e + 4604
c:
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820800, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+F*36)), 0, 4)))
	if g != 0 {
		y = g
		goto d
	}
	b = Fn52206(m, 64, 32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	H = m.G0
	c = H - 48
	h = 8
	l = c + h
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
	n = 16
	o = c + n
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	q = 24
	r = c + q
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	s = 32
	t = c + s
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = d
	w = 40
	x = c + w
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	N = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = N
	O = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 8))) = O
	P = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = P
	Q = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = Q
	R = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8))) = R
	S = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8))) = S
	K = *I(p.Add(a, k[35]))
	Fn27270(m, e, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = b
d:
	return y
b:
	f = C
	goto c
a:
	return 0
}
func Fn60997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, f, k, l, g, n, o, q, r, s, t, w, x i
	var y, z, A, e i
	var B, C, D j
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	f = Fn60987(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	C = *J(p.Add(a, v(u(c))+24))
	if B != C {
		goto c
	}
	g = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	o = *I(p.Add(a, v(u(l0))+920))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = o + g
	Fn60820(m, n, 369472, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = g
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	r = *I(p.Add(a, u(d)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 544, 4)))
	t = *I(p.Add(a, v(u(l0))+920))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	D = *J(p.Add(a, v(u(l0))+904))
	x = Fn61062(m, d, t, l1, w, D)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+928)) = s + x
	z = Fn60988(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto b
}
func Fn61032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var g u
	a := m.M
	var h, y, z, A, b, C, q, D, e, c, E, r, k, s, l, F i
	var G, H, f, d, K, t, n, w, o, L, N, O, P, Q, x i
	var R j
	_, _, _ = z, G, N
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 602, 1))))
	if y != 1 {
		b = h
		goto d
	}
	z = Fn9559(m, h+748, 0)
	a = m.M
	A = *I(p.Add(a, u(l0)))
	b = A
d:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 8)))
	if v(R) < v(l3+base.I64_extend_i32_u(l2)) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	C = *I(p.Add(a, v(u(b))+460))
	base.MemoryCopy(m, l1, C+base.I32_wrap_i64(l3), l2)
f:
	q = *I(p.Add(a, u(l0)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 602, 1))))
	if D != 1 {
		x = 0
		goto b
	}
	e = q + 748
g:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = 0
	k = c & 2147483647
	if k == 1 {
		goto h
	}
	s = c + -1
i:
	if k == 2147483647 {
		goto j
	}
	l = s
k:
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(c), base.Ui32(l)))
	if c != F {
		goto g
	}
	if l != 0 {
		goto c
	}
	if E != 0 {
		goto l
	}
	if -1 < c {
		goto c
	}
l:
	G = Fn9368(m, e, k)
	a = m.M
c:
	return 0
b:
	return x
e:
	H = i(*B(p.Add(a, v(u(b))+602)))
	if H != 1 {
		goto a
	}
	f = b + 748
m:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = 0
	n = d & 2147483647
	if n == 1 {
		goto n
	}
	w = d + -1
o:
	if n == 2147483647 {
		goto p
	}
	o = w
q:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(o)))
	if d != L {
		goto m
	}
	if o != 0 {
		goto a
	}
	if K != 0 {
		goto r
	}
	if -1 < d {
		goto a
	}
r:
	N = Fn9368(m, f, n)
	a = m.M
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	P = Fn52216(m, O, l1, l2, l3, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto s
	}
	x = P
	goto b
h:
	s = r
	goto i
j:
	l = r
	goto k
n:
	w = t
	goto o
p:
	o = t
	goto q
s:
	return 0
}
func Fn61071(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, k, l, n, o, q, r, s, t, w, d i
	var e, x, y, z, A i
	_ = s
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if c != f {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+108))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if g != h {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+112))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if j == k {
		goto c
	}
a:
	l = *I(p.Add(a, v(u(b))+516))
	if c == l {
		d = c
		goto d
	}
	n = *I(p.Add(a, v(u(b))+464))
	o = Fn60877(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4)))
	s = Fn52113(m, n, o, r, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(b))+104))
	d = w
d:
	*I(p.Add(a, v(u(b))+520)) = d
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4))) = e
	x = *I(p.Add(a, v(u(b))+108))
	*I(p.Add(a, v(u(l0))+212)) = x
	y = *I(p.Add(a, v(u(b))+112))
	*I(p.Add(a, v(u(l0))+220)) = y
	z = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = z | 4
	return e
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	return base.B2i32(A&142 != 2)
b:
	return 0
}
func Fn61090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, d, c, o, e, q, f, g, r, j, s, k, t, w, x i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))) = h(l)
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(n)
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	c = 8
	o = d<<(uint(c)%32) | i(u(d)>>(uint(c)%32))
	*H(p.Add(a, v(u(l1))+6)) = h(o)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	f = e<<(uint(c)%32) | q
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))) = h(f)
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))))
	r = g<<(uint(c)%32) | i(u(g)>>(uint(c)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))) = h(r)
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	s = j<<(uint(c)%32) | i(u(j)>>(uint(c)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 2))) = h(s)
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 2))))
	t = i(u(e)>>2) + -1
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 2))) = h(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = 14890192
	w = base.I32_div_u_s(f, i(3))
	*H(p.Add(a, v(u(l1))+12)) = h(w)
	*J(p.Add(a, v(u(l1))+24)) = 0
	x = k<<(uint(c)%32) | i(u(k)>>(uint(c)%32))
	*H(p.Add(a, v(u(l1))+18)) = h(x)
	return l0 + 12
}
func Fn61166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, g, q, h, b, j, r, s, k, l, t, e, n, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == l2 {
		o = l1
		goto b
	}
	c = f
	d = l1
c:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))))
	if g&16 != 0 {
		goto d
	}
	b = d
e:
	if g&41 == 0 {
		goto f
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if j == 255 {
		goto g
	}
	k = j
	l = 1
h:
	e = b + l + k
a:
	n = c + 28
	if n != l2 {
		c = n
		d = e
		goto c
	}
	o = e
b:
	return o - l1
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = d + 1
	if q == 0 {
		e = h
		goto a
	}
	b = h
	goto e
f:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	e = b + t
	goto a
g:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	k = r<<8 | s
	l = 3
	goto h
}
func Fn61181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, x, y, z, A, l, c, C, D, n, E, F, G, H, K, L i
	var o, d, e, f, q, r, s, t, w, g, N, h i
	var O j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if k&16 == 0 {
		l = k
		goto e
	}
	x = Fn52085(m, l0+368, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(z)
	A = *I(p.Add(a, v(u(l0))+296))
	l = A
e:
	c = 0
	if l&4 == c {
		h = c
		goto c
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(C)
	D = *I(p.Add(a, v(u(l0))+184))
	n = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 268, 4)))
	O = *J(p.Add(a, v(u(l0))+224))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 508, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, j, i) i)(m, l0, D, E, O, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+184))
	L = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 268, 4)))
	d = 0
	if o == d {
		g = d
		goto d
	}
	e = K
	f = l1
	q = o
f:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if r != s {
		goto g
	}
	t = 1
	w = q + -1
	if w != 0 {
		e = e + t
		f = f + t
		q = w
		goto f
	}
	g = d
d:
	if g == 0 {
		h = c
		goto c
	}
	N = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(N+496)), 0, 4))) = 123
	h = 1
c:
	return h
b:
	return -1
a:
	return 0
g:
	g = r - s
	goto d
}
func Fn61250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, k, l, n, b, o, f, c, q i
	var e, r, s d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = g + 4
	*I(p.Add(a, u(l0))) = j
	if h == 0 {
		goto a
	}
	k = j
	l = h
c:
	n = 0
	b = k
	o = 1
d:
	if u(b) <= u(l1+-8) {
		goto e
	}
	return -1
a:
	return 0
b:
	q = l + -1
	if q != 0 {
		k = f
		l = q
		goto c
	}
	goto a
e:
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	f = b + 8
	*I(p.Add(a, u(l0))) = f
	c = l2 + n
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if base.F64_lt(e, r) == 0 {
		goto f
	}
	*D(p.Add(a, u(c))) = e
f:
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_gt(e, s) == 0 {
		goto g
	}
	*D(p.Add(a, v(u(c))+8)) = e
g:
	if o&1 != 0 {
		n = 16
		b = f
		o = 0
		goto d
	}
	goto b
	goto b
}
func Fn61334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var n, o, h, q, r, s, a, k, d, l i
	var f, e, g j
	n = m.G0
	o = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 8, 4)))
	h = *I(p.Add(c, v(u(l3))+4))
	if u(o-h) < 520 {
		goto a
	}
	*I(p.Add(c, v(u(l3))+4)) = h + 520
	a = h
b:
	if a == 0 {
		goto c
	}
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = f
	k = 0
	*I(p.Add(c, v(u(a))+8)) = k
	*I(p.Add(c, v(u(a))+4)) = l1
	*I(p.Add(c, u(a))) = 9958364
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8))) = f
	*I(p.Add(c, v(u(a))+36)) = k
	*I(p.Add(c, v(u(a))+32)) = l0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+64)), 0, 8))) = f
	base.MemoryFill(m, a+80, i(0), i(36))
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a+136)), 0, 4))) = d
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+128)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 296, 8))) = e
	*I(p.Add(c, v(u(a))+280)) = 8
	*J(p.Add(c, v(u(a))+272)) = 274877907008
	*B(p.Add(c, v(u(a))+264)) = b(d)
	*I(p.Add(c, v(u(a))+260)) = d
	*B(p.Add(c, v(u(a))+257)) = b(d)
	*I(p.Add(c, v(u(a))+248)) = d
	*I(p.Add(c, v(u(a))+240)) = d
	*I(p.Add(c, v(u(a))+220)) = d
	*J(p.Add(c, v(u(a))+144)) = -4616189618054758400
	*J(p.Add(c, v(u(a))+284)) = e
	*B(p.Add(c, base.MemoryEA(m, v(u(a+292)), 0, 1))) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 400, 4))) = d
	*J(p.Add(c, v(u(a))+392)) = e
	*I(p.Add(c, v(u(a))+384)) = d
	*I(p.Add(c, v(u(a))+368)) = d
	*J(p.Add(c, v(u(a))+360)) = e
	*I(p.Add(c, v(u(a))+304)) = 64
	base.MemoryFill(m, a+312, i(0), i(44))
	l = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 468, 4))) = l
	*B(p.Add(c, v(u(a))+464)) = b(l)
	*J(p.Add(c, v(u(a))+456)) = 2
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 472, 8))) = g
	*I(p.Add(c, u(a))) = 11539072
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 496, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+480)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+488)), 0, 8))) = -4294967296
	*J(p.Add(c, base.MemoryEA(m, v(u(a+504)), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a+512)), 0, 4))) = 0
c:
	return a
a:
	q = Fn52150(m, l3, 520)
	c = m.M
	r = m.ExcPending
	if r == 0 {
		a = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn61341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, q, r, s, f, g, t, h, w, l, b, e, x, n, y i
	var z, A, c i
	var C j
	d = 131
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if o != 1 {
		c = d
		goto a
	}
	q = i(*B(p.Add(a, k[36])))
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))))
	if s != 1 {
		c = d
		goto a
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	if f != 0 {
		l = f
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+508))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+512)) = h
	l = h
e:
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if e == 0 {
		goto c
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 2136, 8)))
	*J(p.Add(a, v(u(e))+2136)) = C + 1
c:
	x = *I(p.Add(a, v(u(l0))+508))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if n == 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	z = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l, b, l1, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = z
a:
	return c
b:
	return 0
}
func Fn61590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, k, c, e, f i
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(d)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = g + d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = h + d
	j = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = j + l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = k + l1
	c = *I(p.Add(a, v(u(l0))+28))
	e = *I(p.Add(a, v(u(l0))+20))
	if e == 0 {
		f = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = e + -1
	if u(c) < u(l1) {
		f = 0
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = c - l1
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	if !(u(c) < u(l1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
		*I(p.Add(a, v(u(l0))+28)) = c - l1
		return l2
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = l1 - c
	return l2
}
func Fn61591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, j, k, c, e, f i
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(d)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = g + d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = h + d
	j = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = j + l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = k + l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	e = *I(p.Add(a, v(u(l0))+24))
	if e == 0 {
		f = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = e + -1
	if u(c) < u(l1) {
		f = 0
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = c - l1
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	if !(u(c) < u(l1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = 0
		*I(p.Add(a, v(u(l0))+32)) = c - l1
		return l2
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = l1 - c
	return l2
}
func Fn61661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, c, d, n, h, o, q, j, k, e, f, r, s, t, w i
	var l, x, y, z, A i
	_ = t
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(c) <= u(g) {
		goto a
	}
	d = g
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n != 0 {
		goto e
	}
	h = d + 4
	if u(c) <= u(h) {
		goto a
	}
	d = h
	goto d
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == 0 {
		goto f
	}
	e = k
	f = l3 + 4
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 136, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l != 0 {
		e = l
		f = f + 4
		goto g
	}
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, v(u(b))+8))
	j = base.B2i32(o&(q^-1) != 0)
	goto b
e:
	j = 1
	goto b
c:
	return 0
}
func Fn61907(m *base.Module) {
	a := m.M
	var r, g, h, j, n, s, t, w, o, q, x, l, d, b, e, y i
	var z, f, A, B, C, D, E, F, c i
	_, _, _, _, _, _ = s, y, z, A, B, D
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699104, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4)))
	if h == r {
		l = g
		d = h
	} else {
		if g == 0 {
			l = g
			d = h
		} else {
			j = 168
			n = 0
			for {
				s = 0
				t = *I(p.Add(a, k[37]))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t+j)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				o = n + 1
				q = *I(p.Add(a, k[38]))
				if u(o) < u(q) {
					j = j + 256
					n = o
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, k[37]))
			l = q
			d = x
		}
	}
	b = 18664320
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
		e = 1
		base.AtomicStore32_8(m, b, i(192), e)
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
		z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
		f = 256 * l
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
		B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
		C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
		if C != 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
		if u(f) <= u(E) {
		} else {
			F = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(F))
		}
	}
	c = 0
	*I(p.Add(a, k[37])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701376), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701380), 4))), u(c))
	*I(p.Add(a, k[38])) = c
	return
}
func Fn61933(m *base.Module) {
	a := m.M
	var r, g, h, j, n, s, t, w, o, q, x, l, d, b, e, y i
	var z, f, A, B, C, D, E, F, c i
	_, _, _, _, _, _ = s, y, z, A, B, D
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	if h == r {
		l = g
		d = h
	} else {
		if g == 0 {
			l = g
			d = h
		} else {
			j = 168
			n = 0
			for {
				s = 0
				t = *I(p.Add(a, k[39]))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t+j)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				o = n + 1
				q = *I(p.Add(a, k[40]))
				if u(o) < u(q) {
					j = j + 320
					n = o
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, k[39]))
			l = q
			d = x
		}
	}
	b = 18665344
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
		e = 1
		base.AtomicStore32_8(m, b, i(192), e)
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
		z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
		f = 320 * l
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
		B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
		C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
		if C != 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
		if u(f) <= u(E) {
		} else {
			F = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(F))
		}
	}
	c = 0
	*I(p.Add(a, k[39])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701396), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701400), 4))), u(c))
	*I(p.Add(a, k[40])) = c
	return
}
func Fn61935(m *base.Module) {
	a := m.M
	var r, g, h, j, n, s, t, w, o, q, x, l, d, b, e, y i
	var z, f, A, B, C, D, E, F, c i
	_, _, _, _, _, _ = s, y, z, A, B, D
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	h = *I(p.Add(a, k[41]))
	if h == r {
		l = g
		d = h
	} else {
		if g == 0 {
			l = g
			d = h
		} else {
			j = 168
			n = 0
			for {
				s = 0
				t = *I(p.Add(a, k[41]))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t+j)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				o = n + 1
				q = *I(p.Add(a, k[42]))
				if u(o) < u(q) {
					j = j + 256
					n = o
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, k[41]))
			l = q
			d = x
		}
	}
	b = 18665600
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
		e = 1
		base.AtomicStore32_8(m, b, i(192), e)
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
		z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
		f = 256 * l
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
		B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
		C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
		if C != 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
		if u(f) <= u(E) {
		} else {
			F = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(F))
		}
	}
	c = 0
	*I(p.Add(a, k[41])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701404), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701408), 4))), u(c))
	*I(p.Add(a, k[42])) = c
	return
}
func Fn61937(m *base.Module) {
	a := m.M
	var r, g, h, j, n, s, t, w, o, q, x, l, d, b, e, y i
	var z, f, A, B, C, D, E, F, c i
	_, _, _, _, _, _ = s, y, z, A, B, D
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	h = *I(p.Add(a, k[43]))
	if h == r {
		l = g
		d = h
	} else {
		if g == 0 {
			l = g
			d = h
		} else {
			j = 168
			n = 0
			for {
				s = 0
				t = *I(p.Add(a, k[43]))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t+j)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				o = n + 1
				q = *I(p.Add(a, k[44]))
				if u(o) < u(q) {
					j = j + 192
					n = o
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, k[43]))
			l = q
			d = x
		}
	}
	b = 18665856
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
		e = 1
		base.AtomicStore32_8(m, b, i(192), e)
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
		z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
		f = 192 * l
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
		B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
		C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
		if C != 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
		if u(f) <= u(E) {
		} else {
			F = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(F))
		}
	}
	c = 0
	*I(p.Add(a, k[43])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701412), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701416), 4))), u(c))
	*I(p.Add(a, k[44])) = c
	return
}
func Fn61939(m *base.Module) {
	a := m.M
	var r, g, h, j, n, s, t, w, o, q, x, l, d, b, e, y i
	var z, f, A, B, C, D, E, F, c i
	_, _, _, _, _, _ = s, y, z, A, B, D
	r = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18699128, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	if h == r {
		l = g
		d = h
	} else {
		if g == 0 {
			l = g
			d = h
		} else {
			j = 168
			n = 0
			for {
				s = 0
				t = *I(p.Add(a, k[45]))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(t+j)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				o = n + 1
				q = *I(p.Add(a, k[46]))
				if u(o) < u(q) {
					j = j + 320
					n = o
					continue
				}
				break
				break
			}
			x = *I(p.Add(a, k[45]))
			l = q
			d = x
		}
	}
	b = 18666112
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
		e = 1
		base.AtomicStore32_8(m, b, i(192), e)
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(e)))
		z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(e)))
		f = 320 * l
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(f)))
		B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(f)))
		C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(e)))
		if C != 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(f)))
		if u(f) <= u(E) {
		} else {
			F = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(F))
		}
	}
	c = 0
	*I(p.Add(a, k[45])) = c
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701420), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701424), 4))), u(c))
	*I(p.Add(a, k[46])) = c
	return
}
func Fn61941(m *base.Module) {
	a := m.M
	var j, s, f, g, l, t, w, x, n, o, h, b, q, r, d, y i
	var z, e, A, B, C, D, E, F, c i
	_, _, _, _, _ = y, z, A, B, D
	j = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(18701436), 4)))))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if s == j {
		h = f
	} else {
		if f == 0 {
			h = f
		} else {
			g = 168
			l = 0
			for {
				t = 0
				w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(18701436), 4)))))
				x = *I(p.Add(a, base.MemoryEA(m, v(u(w+g)), 0, 4)))
				Fn9058(m, x)
				a = m.M
				n = l + 1
				o = *I(p.Add(a, k[47]))
				if u(n) < u(o) {
					g = g + 192
					l = n
					continue
				}
				break
				break
			}
			h = o
		}
	}
	b = 18666368
	q = 0
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18701436), 4)))))
	if r == q {
	} else {
		Fn9058(m, r)
		a = m.M
		d = 1
		base.AtomicStore32_8(m, b, i(192), d)
		y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(200), 4))), base.Ui32(d)))
		z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(212), 4))), base.Ui32(d)))
		e = 192 * h
		A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(208), 4))), base.Ui32(e)))
		B = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(220), 4))), base.Ui32(e)))
		C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(d)))
		if C != 0 {
		} else {
			D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(216), 4))), base.Ui32(i(1))))
		}
		E = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), base.Ui32(e)))
		if u(e) <= u(E) {
		} else {
			F = 0
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(224), 4))), u(F))
		}
	}
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701436), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701428), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18701432), 4))), u(c))
	*I(p.Add(a, k[47])) = c
	return
}
func Fn62101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, j, l, c, n, d, o, q, r, s, e, t, f, w, x i
	var y, z, A, B, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, 112, 16044356, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	c = m.T0[l].(func(*base.Module, i, i, i, i, i, i) i)(m, 16044356, l0, g, l2, h, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		b = c
		goto b
	}
	d = 100
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 356, 4)))
	r = *I(p.Add(a, k[48]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	e = m.T0[s].(func(*base.Module, i, i, i, i, i, i) i)(m, 16044356, l0+d, o, l2+d, q, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto b
	}
	f = 360
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 456, 4)))
	y = *I(p.Add(a, k[48]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i, i, i) i)(m, 16044356, l0+f, w, l2+f, x, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
b:
	return b
a:
	return 0
}
func Fn62339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g, h, k, l, n, o, q i
	var r, w, x, y, z, s, A, t j
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(416), 4)))))
	if e == 0 {
	} else {
		b = -32
		for {
			c = e + b
			r = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
			if r == 0 {
			} else {
				d = l0 + b
				f = d + 40
				w = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
				*J(p.Add(a, u(f))) = w + r
				g = 48
				h = d + g
				x = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				y = *J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8)))
				*J(p.Add(a, u(h))) = x + y
				k = 56
				l = d + k
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				s = *J(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 8)))
				if v(z) <= v(s) {
				} else {
					*J(p.Add(a, u(l))) = s
				}
				n = 64
				o = d + n
				A = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				t = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
				if v(t) <= v(A) {
				} else {
					*J(p.Add(a, u(o))) = t
				}
			}
			q = b + 32
			if u(q) < 288 {
				b = q
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	e := m.M
	var a, b, c, d i
	if l3 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	a = 128
	b = a - l4
	c = a - l2
	if u(b|c) < u(a) {
		goto d
	}
a:
	base.MemoryFill(m, l0, i(0), i(264))
	return
e:
	return
d:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, l0, l1, l2)
f:
	if 127 < u(l2) {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, l0+l2, i(0), c)
b:
	*I(p.Add(e, base.MemoryEA(m, v(u(l0)), 128, 4))) = l2
	d = l0 + 132
	if l4 == 0 {
		goto g
	}
	base.MemoryCopy(m, d, l3, l4)
g:
	if 127 < u(l4) {
		goto c
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, d+l4, i(0), b)
c:
	*I(p.Add(e, base.MemoryEA(m, v(u(l0)), 260, 4))) = l4
	goto e
}
func Fn62639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, k, w, l, e, n, x, y, c, z, o, q, f, A, b, r i
	var B, s, C, g, D, h i
	var E, d, F, G, H, K j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if k == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, w, l1, k)
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(l)>>6)&67108860, i(18574988), 4)))))
	if e == 0 {
		goto a
	}
	n = l & 255
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(x) <= u(n) {
		goto a
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	c = y + n*3904
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if z&3 != 2 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18689416, 4)))
	if u(q) <= u(o) {
		goto a
	}
	f = o
d:
	A = m.G0
	b = A - 48
	m.G0 = b
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+24)) = E
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = d
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = B
	Fn62284(m, b, c)
	a = m.M
	s = 134
	if r&3 != 2 {
		g = s
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if r != C {
		g = s
		goto b
	}
	F = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+32)) = F
	*I(p.Add(a, v(u(l0))+48)) = f
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(l0))+40)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, v(u(l0))+56)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, v(u(l0))+64)) = K
	g = 0
b:
	m.G0 = b + 48
	if g != 0 {
		goto e
	}
	return 0
a:
	return 134
e:
	D = *I(p.Add(a, v(u(l0))+76))
	h = D + 1
	*I(p.Add(a, v(u(l0))+76)) = h
	if u(h) < u(q) {
		f = h
		goto d
	}
	goto a
	goto a
}
func Fn63063(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, l, n, o, q, r, b, c, s, d, e, t, w, x, g i
	var h i
	j = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18690432, 4)))
	if f == j {
		goto a
	}
	l = i(*B(p.Add(a, k[49])))
	if l != 0 {
		b = f
		goto c
	}
	n = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18690112), 4)))))
	q = *I(p.Add(a, k[50]))
	r = base.I32_rem_u_s(o, q)
	b = r
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050364, 4)))
	if u(b) <= u(c) {
		h = c
		goto b
	}
	s = *I(p.Add(a, k[51]))
	d = c
	e = s + c*1456
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	if t == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+v(k[52]))) = d
	*I(p.Add(a, v(u(l0))+v(k[53]))) = d + 1
	w = Fn63064(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	return w
a:
	return 137
b:
	*I(p.Add(a, v(u(l0))+v(k[52]))) = h
	goto a
g:
	h = b
	goto b
e:
	g = d + 1
	if b != g {
		d = g
		e = e + 1456
		goto d
	}
	goto g
f:
	return 0
}
func Fn63433(m *base.Module) int32 {
	var c u
	a := m.M
	var au, l, av, aw, z, n, ax, K, ay, az, L, o, aA, aB, N, O i
	var d, P, Q, R, aC, aD, A, q, aE, S, aF, aG, T, f, aH, aI i
	var V, aJ, W, X, aK, aL, C, r, aM, Y, aN, aO, Z, g, aP, aQ i
	var aa, aR, ab, ac, aS, aT, D, s, aU, ad, aV, aW, ae, h, aX, aY i
	var af, ag, ah, aZ, a0, E, t, a1, ai, a2, a3, aj, w, a4, ak, al i
	var a5, a6, F, x, a7, am, a8, a9, an, e, ba, bb, bc, bd, be, ao i
	var ap, G, y, bf, aq, bg, bh, ar, k, bi, bj, as, at, bk, bl i
	var H j
	_, _, _, _, _, _, _ = ax, aE, aM, aU, a1, a7, bf
	au = m.G0
	l = au - 16
	m.G0 = l
	Fn61755(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn61757(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = 0
m:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z<<2, i(18542488), 4)))))
	if n == 0 {
		goto e
	}
	ax = 68
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	L = ay + az*768
	if u(L) <= u(K) {
		goto e
	}
	o = K
n:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(436), 4)))))
	if aA&3 != 2 {
		goto f
	}
	aB = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if N == aB {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	d = O
o:
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = -1
	P = d + 32
	if u(P) < u(O+N<<5) {
		d = P
		goto o
	}
f:
	Q = o + 768
	if u(Q) < u(L) {
		o = Q
		goto n
	}
e:
	R = z + 1
	if R != 128 {
		z = R
		goto m
	}
	Fn61725(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn61727(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	A = 0
p:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A<<2, i(18542488), 4)))))
	if q == 0 {
		goto g
	}
	aE = 68
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
	T = aF + aG*768
	if u(T) <= u(S) {
		goto g
	}
	f = S
q:
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+436, i(0), 4)))))
	if aH&3 != 2 {
		goto b
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	if aI != 1 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	if V == 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	Fn61864(m, V, aJ)
	a = m.M
b:
	W = f + 768
	if u(W) < u(T) {
		f = W
		goto q
	}
g:
	X = A + 1
	if X != 128 {
		A = X
		goto p
	}
	Fn61737(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn61739(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = 0
r:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C<<2, i(18542488), 4)))))
	if r == 0 {
		goto h
	}
	aM = 68
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	Z = aN + aO*768
	if u(Z) <= u(Y) {
		goto h
	}
	g = Y
s:
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+436, i(0), 4)))))
	if aP&3 != 2 {
		goto c
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+3)), 0, 1))))
	if aQ != 1 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4)))
	if aa == 0 {
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	Fn61866(m, aa, aR)
	a = m.M
c:
	ab = g + 768
	if u(ab) < u(Z) {
		g = ab
		goto s
	}
h:
	ac = C + 1
	if ac != 128 {
		C = ac
		goto r
	}
	Fn61746(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn61748(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = 0
t:
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D<<2, i(18542488), 4)))))
	if s == 0 {
		goto i
	}
	aU = 68
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(68), 4)))))
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(72), 4)))))
	ae = aV + aW*768
	if u(ae) <= u(ad) {
		goto i
	}
	h = ad
u:
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h+436, i(0), 4)))))
	if aX&3 != 2 {
		goto d
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 1))))
	if aY != 1 {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 4)))
	if af == 0 {
		goto d
	}
	Fn61869(m, af, 18699840)
	a = m.M
d:
	ag = h + 768
	if u(ag) < u(ae) {
		h = ag
		goto u
	}
i:
	ah = D + 1
	if ah != 128 {
		D = ah
		goto t
	}
	Fn62449(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn62451(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	E = 0
v:
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E<<2, i(18542488), 4)))))
	if t == 0 {
		goto j
	}
	a1 = 68
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	aj = a2 + a3*768
	if u(aj) <= u(ai) {
		goto j
	}
	w = ai
w:
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w+436, i(0), 4)))))
	if a4&3 != 2 {
		goto x
	}
	Fn61782(m, w, 1)
	a = m.M
x:
	ak = w + 768
	if u(ak) < u(aj) {
		w = ak
		goto w
	}
j:
	al = E + 1
	if al != 128 {
		E = al
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = 9722668
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, a5, l+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	F = 0
y:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F<<2, i(18541104), 4)))))
	if x == 0 {
		goto k
	}
	a7 = 68
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(72), 4)))))
	an = a8 + a9*896
	if u(an) <= u(am) {
		goto k
	}
	e = am
z:
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
	if ba&3 != 2 {
		goto A
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(e+804)), 0, 4)))
	bc = Fn62157(m, 18541648, bb)
	a = m.M
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(e+808)), 0, 4)))
	be = Fn61787(m, 18542340, bd)
	a = m.M
	Fn61621(m, e, bc, be)
	a = m.M
A:
	ao = e + 896
	if u(ao) < u(an) {
		e = ao
		goto z
	}
k:
	ap = F + 1
	if ap != 128 {
		F = ap
		goto y
	}
	G = 0
B:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G<<2, i(18542488), 4)))))
	if y == 0 {
		goto l
	}
	bf = 68
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(68), 4)))))
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(68), 4)))))
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(72), 4)))))
	ar = bg + bh*768
	if u(ar) <= u(aq) {
		goto l
	}
	k = aq
C:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k+436, i(0), 4)))))
	if bi&3 != 2 {
		goto D
	}
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+32)), 0, 1))) = b(bj)
	base.MemoryFill(m, k+40, i(0), i(392))
D:
	as = k + 768
	if u(as) < u(ar) {
		k = as
		goto C
	}
l:
	at = G + 1
	if at != 128 {
		G = at
		goto B
	}
	Fn61627(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn61788(m)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		m.G0 = l + 16
		return 0
	}
a:
	return 0
}
func Fn63736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, q, r, g, s, t, D, w, h, k, x, E, F, e, l i
	var d, n, G, b, H, y, f, o i
	var z, A j
	C = m.G0
	c = C - 3616
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == 0 {
		goto d
	}
	r = l1 + 1516
	g = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = g
	if g == 0 {
		goto g
	}
	base.MemoryCopy(m, c+8, r, g)
g:
	s = 0
	t = c + 8
	D = *I(p.Add(a, v(u(c))+200))
	w = l0 + 49
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	k = i(*B(p.Add(a, v(u(l0))+48)))
	x = *I(p.Add(a, v(u(l0))+44))
	if x != 0 {
		goto h
	}
	if k != 0 {
		l = s & k
		goto c
	}
	if h == D {
		goto i
	}
	d = 0
a:
	if d == 0 {
		o = s
		goto e
	}
	if q == 1 {
		goto d
	}
	n = l0 + 376
	z = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if G != 1 {
		goto j
	}
	b = 1
f:
	H = *I(p.Add(a, v(u(n))+8))
	switch H {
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
	default:
		y = 0
	}
p:
	f = y
b:
	if f == 0 {
		o = 0
		goto e
	}
d:
	o = 1
e:
	m.G0 = c + 3616
	return o
c:
	d = l
	goto a
h:
	if k == 0 {
		goto q
	}
	e = 1
r:
	switch x + -1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
		l = 0
		goto c
	}
i:
	E = Fn9479(m, t, w, h)
	a = m.M
	d = base.B2i32(E == 0)
	goto a
q:
	F = Fn9479(m, t, w, h)
	a = m.M
	e = F
	goto r
u:
	l = base.B2i32(0 < e)
	goto c
v:
	d = i(u(e) >> 31)
	goto a
t:
	d = base.B2i32(e < 1)
	goto a
s:
	d = base.B2i32(-1 < e)
	goto a
j:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	if v(z) < v(A) {
		b = -1
		goto f
	}
	b = base.B2i32(v(A) < v(z))
	goto f
n:
	y = base.B2i32(0 < b)
	goto p
o:
	f = i(u(b) >> 31)
	goto b
m:
	f = base.B2i32(b < 1)
	goto b
l:
	f = base.B2i32(-1 < b)
	goto b
k:
	f = base.B2i32(b == 0)
	goto b
}
func Fn64182(m *base.Module, l0 int32, l1 int32) int32 {
	var n u
	a := m.M
	var t, w, e, o, N, f, O, x, P, Q, R, y, c, d, S, z i
	var A, g, C, D, h, k, q, T, l, V, E, W, X, Y, F, r i
	var Z, G, s i
	var aa, H, ab, ac, K, L, ad j
	_, _ = O, V
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4)))))
	w = 134
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	o = 0
f:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	N = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+o, i(0), 4)))))
	if f == N {
		goto a
	}
	O = 68
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(e) < u(x) {
		goto a
	}
	if u(P+Q*704) <= u(e) {
		goto a
	}
	R = base.I32_rem_u_s(e-x, i(704))
	if R == 0 {
		c = e
		goto g
	}
a:
	y = o + 4
	if y != 16384 {
		o = y
		goto f
	}
	c = 0
g:
	if c == 0 {
		s = w
		goto e
	}
	d = l0 + 24
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(S)
	z = l0 + 28
	A = c + 12
	if z == A {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	if 191 < u(g+-1) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = g
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, z, A, g)
b:
	C = l0 + 224
	D = c + 208
	if C == D {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4)))
	if 191 < u(h+-1) {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 4))) = h
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, C, D, h)
c:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = aa
	k = *I(p.Add(a, v(u(l1))+12))
	q = 0
j:
	n++
	if n&8191 == 0 {
		base.SpinRelax()
	}
	T = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+q, i(0), 4)))))
	if l == T {
		goto d
	}
	V = 68
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(k) < u(E) {
		goto d
	}
	if u(W+X*3904) <= u(k) {
		goto d
	}
	Y = base.I32_rem_u_s(k-E, i(3904))
	if Y == 0 {
		r = k
		goto k
	}
d:
	F = q + 4
	if F != 1024 {
		q = F
		goto j
	}
	r = 0
k:
	if r != 0 {
		goto l
	}
	H = 0
	K = H
	L = H
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = L
	*J(p.Add(a, v(u(l0))+432)) = K
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 9200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8))) = ad
	if t&3 != 2 {
		s = w
		goto e
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4)))))
	if t == Z {
		goto n
	}
	G = 134
o:
	s = G
e:
	return s
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = 0
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 4))) = 0
	goto c
l:
	ab = *J(p.Add(a, v(u(l1))+16))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 504, 8)))
	K = ac
	L = ab
	goto m
n:
	G = 0
	goto o
}
func Fn64299(m *base.Module) int32 {
	var c u
	a := m.M
	var aJ, q, aK, aL, G, r, aM, S, aN, aO, T, s, aP, aQ, V, W i
	var h, X, Y, Z, aR, aS, H, t, aT, aa, aU, aV, ab, w, aW, aX i
	var ac, ad, k, ae, af, ag, aY, aZ, K, x, a0, ah, a1, a2, ai, y i
	var a3, a4, aj, ak, l, al, am, an, a5, a6, L, z, a7, ao, a8, a9 i
	var ap, A, ba, d, aq, ar, bb, bc, N, C, bd, as, be, bf, at, D i
	var bg, bh, au, av, e, f, aw, ax, ay, bi, bj, O, E, bk, az, bl i
	var bm, aA, n, bn, bo, bp, bq, br, aB, aC, P, F, bs, aD, bt, bu i
	var aE, o, bv, bw, aF, aG, bx, by i
	var Q, R, aH, g, aI j
	_, _, _, _, _, _, _ = aM, aT, a0, a7, bd, bk, bs
	aJ = m.G0
	q = aJ - 16
	m.G0 = q
	Fn61755(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn61757(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	G = 0
n:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G<<2, i(18541796), 4)))))
	if r == 0 {
		goto b
	}
	aM = 68
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(68), 4)))))
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(72), 4)))))
	T = aN + aO*576
	if u(T) <= u(S) {
		goto b
	}
	s = S
o:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(436), 4)))))
	if aP&3 != 2 {
		goto c
	}
	aQ = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if V == aQ {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	h = W
p:
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = -1
	X = h + 32
	if u(X) < u(W+V<<5) {
		h = X
		goto p
	}
c:
	Y = s + 576
	if u(Y) < u(T) {
		s = Y
		goto o
	}
b:
	Z = G + 1
	if Z != 128 {
		G = Z
		goto n
	}
	Fn61725(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn61727(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	H = 0
q:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H<<2, i(18541796), 4)))))
	if t == 0 {
		goto d
	}
	aT = 68
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	ab = aU + aV*576
	if u(ab) <= u(aa) {
		goto d
	}
	w = aa
r:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(436), 4)))))
	if aW&3 != 2 {
		goto e
	}
	aX = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if ac == aX {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	k = ad
s:
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = -1
	ae = k + 32
	if u(ae) < u(ad+ac<<5) {
		k = ae
		goto s
	}
e:
	af = w + 576
	if u(af) < u(ab) {
		w = af
		goto r
	}
d:
	ag = H + 1
	if ag != 128 {
		H = ag
		goto q
	}
	Fn61737(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn61739(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	K = 0
t:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K<<2, i(18541796), 4)))))
	if x == 0 {
		goto f
	}
	a0 = 68
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(68), 4)))))
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(72), 4)))))
	ai = a1 + a2*576
	if u(ai) <= u(ah) {
		goto f
	}
	y = ah
u:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(436), 4)))))
	if a3&3 != 2 {
		goto g
	}
	a4 = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if aj == a4 {
		goto g
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	l = ak
v:
	aH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = -1
	base.MemoryFill(m, l+24, i(0), i(192))
	al = l + 216
	if u(al) < u(ak+aj*216) {
		l = al
		goto v
	}
g:
	am = y + 576
	if u(am) < u(ai) {
		y = am
		goto u
	}
f:
	an = K + 1
	if an != 128 {
		K = an
		goto t
	}
	Fn61746(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn61748(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	L = 0
w:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L<<2, i(18541796), 4)))))
	if z == 0 {
		goto h
	}
	a7 = 68
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(72), 4)))))
	ap = a8 + a9*576
	if u(ap) <= u(ao) {
		goto h
	}
	A = ao
x:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A+436, i(0), 4)))))
	if ba&3 != 2 {
		goto i
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A+20)), 0, 4)))
	if d == 0 {
		goto i
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = g
	aI = -1
	*J(p.Add(a, v(u(d))+16)) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = g
	*J(p.Add(a, v(u(d))+48)) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8))) = g
i:
	aq = A + 576
	if u(aq) < u(ap) {
		A = aq
		goto x
	}
h:
	ar = L + 1
	if ar != 128 {
		L = ar
		goto w
	}
	Fn62449(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn62451(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	N = 0
y:
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N<<2, i(18541796), 4)))))
	if C == 0 {
		goto j
	}
	bd = 68
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(72), 4)))))
	at = be + bf*576
	if u(at) <= u(as) {
		goto j
	}
	D = as
z:
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(436), 4)))))
	if bg&3 != 2 {
		goto k
	}
	bh = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if au == bh {
		goto k
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 572, 4)))
	e = av
A:
	f = 0
	base.AtomicStore32_8(m, e, f, f)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+4, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+8, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+12, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+16, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+20, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+24, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+28, i(0), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+32, i(0), 4))), u(f))
	aw = e + 36
	if u(aw) < u(av+au*36) {
		e = aw
		goto A
	}
k:
	ax = D + 576
	if u(ax) < u(at) {
		D = ax
		goto z
	}
j:
	ay = N + 1
	if ay != 128 {
		N = ay
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = 9722668
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, bi, q+12)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	O = 0
B:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O<<2, i(18541104), 4)))))
	if E == 0 {
		goto l
	}
	bk = 68
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(68), 4)))))
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(68), 4)))))
	bm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(72), 4)))))
	aA = bl + bm*896
	if u(aA) <= u(az) {
		goto l
	}
	n = az
C:
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n+436, i(0), 4)))))
	if bn&3 != 2 {
		goto D
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(n+804)), 0, 4)))
	bp = Fn62157(m, 18541648, bo)
	a = m.M
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n+808)), 0, 4)))
	br = Fn61787(m, 18542340, bq)
	a = m.M
	Fn61621(m, n, bp, br)
	a = m.M
D:
	aB = n + 896
	if u(aB) < u(aA) {
		n = aB
		goto C
	}
l:
	aC = O + 1
	if aC != 128 {
		O = aC
		goto B
	}
	P = 0
E:
	c++
	if c&4095 == 0 {
		base.SpinRelax()
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P<<2, i(18541796), 4)))))
	if F == 0 {
		goto m
	}
	bs = 68
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(72), 4)))))
	aE = bt + bu*576
	if u(aE) <= u(aD) {
		goto m
	}
	o = aD
F:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o+436, i(0), 4)))))
	if bv&3 != 2 {
		goto G
	}
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+32)), 0, 1))) = b(bw)
	base.MemoryFill(m, o+40, i(0), i(392))
G:
	aF = o + 576
	if u(aF) < u(aE) {
		o = aF
		goto F
	}
m:
	aG = P + 1
	if aG != 128 {
		P = aG
		goto E
	}
	Fn61627(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn62158(m)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		m.G0 = q + 16
		return 0
	}
a:
	return 0
}
func Fn64962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, b, g, l, n, o, q, r, s, t, w, x, c, h, y i
	var z, A, B, C, k, d i
	var D j
	_, _, _, _ = r, z, A, C
	f = m.G0
	e = 1
	if l0 == 0 {
		d = e
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		d = e
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if g == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	k = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	d = 0
b:
	return d
c:
	c = *I(p.Add(a, v(u(b))+24))
	h = 2014
	if c == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = h
	y = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	z = Fn9472(m, c+85, y)
	a = m.M
	A = Fn9472(m, c+597, 1081172)
	a = m.M
g:
	k = 0
	goto e
a:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	if q != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = f
	r = Fn9042(m, i(D))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn52473(m, 40461)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
	goto b
h:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = h
	B = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	C = Fn9472(m, 18366176, B)
	a = m.M
	goto g
}
func Fn64985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, j, d i
	_ = f
	e = m.G0
	a = e - 112
	m.G0 = a
	if l0 == 0 {
		d = 1
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 84
	c = 0
	f = Fn52019(m, l1, a+16, a+12, c, c)
	b = m.M
	g = Fn64982(m, l0, a+16, 84)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(b, v(u(l0))+20)) = j + 1
	d = g
a:
	m.G0 = a + 112
	return d
b:
	return 0
}
func Fn65049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, f, b, c, j, k, l, d, n, o, q, e, g, r, s, t i
	var w i
	h = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto b
	}
	b = f
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	j = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	m.T0[k].(func(*base.Module, i))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto c
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	Fn25478(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	Fn23201(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(d))+1084)) = e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = e
	if g == e {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l1+4, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
d:
	Fn27256(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	m.ExcPending = 0
	m.G0 = h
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
func Fn65168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g i
	var d, h j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4))) = c
	d = 0
	*J(p.Add(a, v(u(l0))+320)) = d
	*J(p.Add(a, v(u(l0))+288)) = d
	*I(p.Add(a, v(u(l0))+264)) = c
	*J(p.Add(a, v(u(l0))+232)) = d
	*B(p.Add(a, v(u(l0))+28)) = b(c)
	*J(p.Add(a, v(u(l0))+20)) = 8589934591
	*J(p.Add(a, v(u(l0))+12)) = -4294967296
	*B(p.Add(a, v(u(l0))+8)) = b(c)
	base.MemoryFill(m, l0+128, i(0), i(88))
	h = *J(p.Add(a, base.MemoryEA(m, 0, 11582176, 8)))
	*J(p.Add(a, u(l0))) = h
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 1))) = b(e)
	base.MemoryFill(m, l0+32, i(0), i(96))
	if l1&2 == 0 {
		goto a
	}
	f = Fn52206(m, 16384, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+132)) = f
a:
	return l0
b:
	return 0
}
func Fn65287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, e, h, j, k, l, f, g, a i
	_ = h
	b = 0
	d = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if -1 < d {
		a = b
		goto a
	}
	e = l2 - l1
	h = base.B2i32(e < 2)
	if e < 2 {
		goto b
	}
	if 93 < u((d+95)&255) {
		goto b
	}
	j = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((j+1)&255) < 162 {
		a = b
		goto a
	}
d:
	return 2
a:
	return a
b:
	if e < 2 {
		goto c
	}
	if d != -114 {
		goto c
	}
	k = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((k+95)&255) < 63 {
		goto d
	}
	a = b
	goto a
c:
	if e < 3 {
		a = b
		goto a
	}
	if d != -113 {
		a = b
		goto a
	}
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((l+1)&255) < 162 {
		a = b
		goto a
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if u(f) < 161 {
		a = b
		goto a
	}
	if f == 255 {
		goto e
	}
	g = 3
f:
	a = g
	goto a
e:
	g = 0
	goto f
}
func Fn65322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var g, e, a, h, j, k, l, f, c, b i
	*I(p.Add(d, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	if u(l2) <= u(l1) {
		b = l1
		goto a
	}
	if l3 == 0 {
		b = l1
		goto a
	}
	g = -1
	e = l3 + g
	a = l1
e:
	h = i(*S(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	if -1 < h {
		f = 1
		goto b
	}
	if u(l2+g) <= u(a) {
		goto c
	}
	j = h & 255
	if j == 128 {
		goto c
	}
	if j == 255 {
		goto c
	}
	k = 2
	l = i(*S(p.Add(d, base.MemoryEA(m, v(u(a)), 1, 1))))
	if l < -1 {
		f = k
		goto b
	}
	if 192 < u((l+-127)&255) {
		f = k
		goto b
	}
c:
	*I(p.Add(d, u(l4))) = 1
	b = a
a:
	return b - l1
d:
	b = c
	goto a
b:
	c = a + f
	if e == 0 {
		b = c
		goto a
	}
	if u(c) < u(l2) {
		e = e + -1
		a = c
		goto e
	}
	goto d
	goto d
}
func Fn65564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, e, h, j, k, l, f, g, a i
	_ = h
	b = 0
	d = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if -1 < d {
		a = b
		goto a
	}
	e = l2 - l1
	h = base.B2i32(e < 2)
	if e < 2 {
		goto b
	}
	if 93 < u((d+95)&255) {
		goto b
	}
	j = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((j+1)&255) < 162 {
		a = b
		goto a
	}
d:
	return 2
a:
	return a
b:
	if e < 2 {
		goto c
	}
	if d != -114 {
		goto c
	}
	k = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((k+95)&255) < 63 {
		goto d
	}
	a = b
	goto a
c:
	if e < 3 {
		a = b
		goto a
	}
	if d != -113 {
		a = b
		goto a
	}
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if u((l+1)&255) < 162 {
		a = b
		goto a
	}
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if u(f) < 161 {
		a = b
		goto a
	}
	if f == 255 {
		goto e
	}
	g = 3
f:
	a = g
	goto a
e:
	g = 0
	goto f
}
func Fn65748(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, g, h, k, l, n, b, o, q, e i
	var r j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if base.B2i32(d == c)^base.B2i32(f == c) != 0 {
		e = c
		goto a
	}
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = m.T0[d].(func(*base.Module, i, i) i)(m, g, 3800)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = h
d:
	if b == 0 {
		e = c
		goto a
	}
	base.MemoryFill(m, b, i(0), i(3800))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+728)), 0, 4))) = o
	r = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 8))) = r
	Fn65749(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.MemoryFill(m, b+12, i(0), i(180))
	*I(p.Add(a, v(u(b))+44)) = 1
	*I(p.Add(a, v(u(b))+56)) = 3
	e = b
a:
	return e
c:
	l = Fn9055(m, 3800)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto d
	}
b:
	return 0
}
func Fn66128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, c, d, l, n, o, q, e, r, s, t, w, f, g, x i
	var y, z, A i
	var h, B j
	_ = z
	k = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b&3 != 0 {
		goto b
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = base.I32_wrap_i64(j(v(h) >> 32))
	d = base.I32_wrap_i64(h)
	if l2 == 0 {
		goto c
	}
	l = Fn66125(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9782(m, l, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	g = 3
d:
	*I(p.Add(a, u(l0))) = g | f
	return
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = Fn7950(m, b&-4, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
c:
	e = Fn9012(m, 12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9782(m, e, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	f = s
	g = 2
	goto d
a:
	return
e:
	w = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	Fn9018(m, e, 12)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn66222(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	a := m.M
	var ad, ae, af, L, bc, bd, N, ag, ah, be, bf, O, ai, aj j
	var P, ak, al, bg, am, Q, c, b, bh, an, bi, ao, bj, ap, bk, R i
	var aq, ar, as, bl, T, at, au, av, aw, ax, ay, V, az, aA, aB, aC i
	var aD, aE, bm, W, X, Y, z, aF, A, Z, bn, bo, aG, aH, aI, aJ i
	var aK, aL, bp, f, g, h, d, k, l, bq, aM, br, bs, bt, bu, aN i
	var aO, aP, aQ, o, bv, n, q, r, aR, s, t, w, bw, bx, by, bz i
	var bA, e, aS, aT, aU, aV, x, bB, C, aa, ab, bC, aW, aX, D, ac i
	var bD, aY, aZ, a0, E, F, G, a1, a2, H, a3, a4, a5, y, J, a6 i
	var a7, a8, K, a9, bE, ba, bF, bb, bG i
	if u(l2) < 9 {
		goto e
	}
	if u(l2) < 1025 {
		goto f
	}
	if u(l2) < 1024 {
		L = l0
		c = l1
		b = l2
		goto g
	}
	ad = l0
	P = l1
	ak = l2
h:
	al = 1024
	bg = Fn66368(m, P, al)
	a = m.M
	ae = (ad + base.I64_extend_i32_u(bg)) * 3432918353
	af = j(v(ae)>>32) ^ ae
	am = P + al
	Q = ak + -1024
	if 1023 < u(Q) {
		ad = af
		P = am
		ak = Q
		goto h
	}
	L = af
	c = am
	b = Q
g:
	if u(b) < 9 {
		goto i
	}
	bh = Fn66368(m, c, b)
	a = m.M
	N = base.I64_extend_i32_u(bh)
c:
	ag = (N + L) * 3432918353
	ah = j(v(ag)>>32) ^ ag
j:
	return ah
d:
	return aj
a:
	ai = (O + l0) * 3432918353
	aj = j(v(ai)>>32) ^ ai
	goto d
e:
	if u(l2) < 4 {
		goto k
	}
	be = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-4)), 0, 4))))
	bf = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	O = be<<(uint(base.I64_extend_i32_u(l2<<3+-32))%64) | bf
	goto a
f:
	if 24 < u(l2) {
		goto l
	}
	if 12 < u(l2) {
		goto m
	}
	if 4 < u(l2) {
		goto n
	}
	if l2 != 0 {
		goto o
	}
	av = 0
	aw = 9
p:
	ax = 15
	ay = 461845907
	V = 13
	az = 5
	aA = -430675100
	aB = base.I32_rotl(base.I32_rotl(aw^base.I32_rotl(l2*-862048943, ax)*ay, V)*az+aA^base.I32_rotl(av, ax)*ay, V)*az + aA
	aC = 16
	aD = (i(u(aB)>>(uint(aC)%32)) ^ aB) * -2048144789
	aE = (i(u(aD)>>(uint(V)%32)) ^ aD) * -1028477387
	K = i(u(aE)>>(uint(aC)%32)) ^ aE
b:
	O = base.I64_extend_i32_u(K)
	goto a
i:
	if !(u(b) < 4) {
		bc = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+b+-4)), 0, 4))))
		bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
		N = bc<<(uint(base.I64_extend_i32_u(b<<3+-32))%64) | bd
		goto c
	}
	if b == 0 {
		ah = L
		goto j
	}
	an = i(u(b) >> 1)
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+an)), 0, 1))))
	ao = 3
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	ap = b + -1
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 1))))
	N = base.I64_extend_i32_u(i(j(i(j(bi<<(uint(an<<(uint(ao)%32))%32))|j(bj))) | j(bk<<(uint(ap<<(uint(ao)%32))%32))))
	goto c
l:
	o = l1 + l2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(o+-20)), 0, 4)))
	n = -862048943
	q = 15
	r = 461845907
	aR = l2 * n
	s = 13
	t = 5
	w = -430675100
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(o+-16)), 0, 4)))
	bA = base.I32_div_u_s(l2+-1, i(20))
	e = l1
	aS = base.I32_rotl(base.I32_rotl(base.I32_rotl(bw*n, q)*r^aR, s)*t+w^base.I32_rotl(bx*n, q)*r, s)*t + w
	aT = base.I32_rotl(base.I32_rotl(base.I32_rotl(by*n, q)*r^l2, s)*t+w^base.I32_rotl(bz*n, q)*r, s)*t + w
	aU = base.I32_rotl(base.I32_rotl(bv*n, q)*r+aR, s)*t + w
	aV = bA
q:
	x = 8
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 4)))
	C = -862048943
	aa = 15
	ab = 461845907
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aW = base.I32_rotl(bC*C, aa) * ab
	aX = 14
	D = 5
	ac = -430675100
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	aZ = 13
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	E = (base.I32_rotl(base.I32_rotl(aW^aT, aX)*D+ac^(base.I32_rotl(bD*C, aa)*ab+aY), aZ)+a0)*D + ac
	F = 24
	G = 65280
	a1 = E<<(uint(F)%32) | E&G<<(uint(x)%32) | (i(u(E)>>(uint(x)%32))&G | i(u(E)>>(uint(F)%32)))
	a2 = base.I32_rotl(aY+aU, aZ)*C + aW
	H = base.I32_rotl(base.I32_rotl(bB*C, aa)*ab+aS, aX)*D + ac ^ a0
	a3 = (H<<(uint(F)%32) | H&G<<(uint(x)%32) | (i(u(H)>>(uint(x)%32))&G | i(u(H)>>(uint(F)%32)))) * D
	a4 = aV + -1
	if a4 != 0 {
		e = e + 20
		aS = a1
		aT = a2
		aU = a3
		aV = a4
		goto q
	}
	a5 = 21
	y = -862048943
	J = 15
	a6 = 13
	a7 = 5
	a8 = -430675100
	K = base.I32_rotl(base.I32_rotl((base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(a1, a5)*y, J)*y+a2, a6)*a7+a8, J)+base.I32_rotl(base.I32_rotl(a3, a5)*y, J))*y, a6)*a7+a8, J) * y
	goto b
m:
	aK = l1 + i(u(l2)>>1)
	aL = -4
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aK+aL)), 0, 4)))
	f = -862048943
	g = 15
	h = 461845907
	d = 13
	k = 5
	l = -430675100
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = l1 + l2
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-8)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	bt = *I(p.Add(a, u(l1)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aL)), 0, 4)))
	aN = base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(bp*f, g)*h^l2, d)*k+l^base.I32_rotl(bq*f, g)*h, d)*k+l^base.I32_rotl(br*f, g)*h, d)*k+l^base.I32_rotl(bs*f, g)*h, d)*k+l^base.I32_rotl(bt*f, g)*h, d)*k+l^base.I32_rotl(bu*f, g)*h, d)*k + l
	aO = 16
	aP = (i(u(aN)>>(uint(aO)%32)) ^ aN) * -2048144789
	aQ = (i(u(aP)>>(uint(d)%32)) ^ aP) * -1028477387
	K = i(u(aQ)>>(uint(aO)%32)) ^ aQ
	goto b
n:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = -862048943
	X = 15
	Y = 461845907
	z = 5
	aF = l2 * z
	A = 13
	Z = -430675100
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-4)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(u(l2)>>1)&4)), 0, 4)))
	aG = base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl((bm+l2)*W, X)*Y^aF, A)*z+Z^base.I32_rotl((bn+aF)*W, X)*Y, A)*z+Z^base.I32_rotl(bo*W+831494105, X)*Y, A)*z + Z
	aH = 16
	aI = (i(u(aG)>>(uint(aH)%32)) ^ aG) * -2048144789
	aJ = (i(u(aI)>>(uint(A)%32)) ^ aI) * -1028477387
	K = i(u(aJ)>>(uint(aH)%32)) ^ aJ
	goto b
o:
	R = l1
	aq = 9
	ar = 0
	as = l2
r:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	T = ar*-862048943 + bl
	at = T ^ aq
	au = as + -1
	if au != 0 {
		R = R + 1
		aq = at
		ar = T
		as = au
		goto r
	}
	av = T * -862048943
	aw = at
	goto p
k:
	if l2 == 0 {
		aj = l0
		goto d
	}
	a9 = i(u(l2) >> 1)
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+a9)), 0, 1))))
	ba = 3
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	bb = l2 + -1
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+bb)), 0, 1))))
	O = base.I64_extend_i32_u(i(j(i(j(bE<<(uint(a9<<(uint(ba)%32))%32))|j(bF))) | j(bG<<(uint(bb<<(uint(ba)%32))%32))))
	goto a
}
func Fn66262(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, z, h, k, A, l, C, n, e, o, R, D, E, d, F, q i
	var r, G, s, H, t, f, w, S, K, L, g, b, T, U, N, V i
	var O, P, W, X, x i
	var y, Q j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	if z != 0 {
		goto b
	}
	o = 0
c:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if R != 0 {
		K = o
		L = c
		goto d
	}
	D = o
	E = c
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E+D&255<<2+248)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	if F != 0 {
		goto f
	}
	w = 0
g:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if S == 0 {
		D = w
		E = d
		goto e
	}
	K = w
	L = d
d:
	g = K
	b = L
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	if g != T {
		goto i
	}
	U = i(*B(p.Add(a, v(u(b))+4)))
	N = *I(p.Add(a, u(b)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 7, 1))))
	if V == 0 {
		g = U
		b = N
		goto h
	}
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
k:
	return
b:
	h = 0
	k = z
l:
	A = 1
	l = i(u(k+h) >> (uint(A) % 32))
	C = Fn66271(m, c+8+l*24, l2)
	a = m.M
	if C != 0 {
		goto m
	}
	n = h
n:
	if C != 0 {
		goto o
	}
	e = l
p:
	if n != e {
		h = n
		k = e
		goto l
	}
	o = e
	goto c
m:
	n = l + A
	goto n
o:
	e = k
	goto p
f:
	q = 0
	r = F
q:
	G = 1
	s = i(u(r+q) >> (uint(G) % 32))
	H = Fn66271(m, d+8+s*24, l2)
	a = m.M
	if H != 0 {
		goto r
	}
	t = q
s:
	if H != 0 {
		goto t
	}
	f = s
u:
	if t != f {
		q = t
		r = f
		goto q
	}
	w = f
	goto g
r:
	t = s + G
	goto s
t:
	f = r
	goto u
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	*I(p.Add(a, u(l0))) = b
	O = b + g*24 + 8
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	if y == Q {
		goto v
	}
	x = base.B2i32(v(y) < v(Q))
a:
	if x == 0 {
		goto k
	}
	goto j
v:
	P = *I(p.Add(a, u(l2)))
	if P == 0 {
		x = 0
		goto a
	}
	W = *I(p.Add(a, u(O)))
	X = Fn9463(m, P, W, base.I32_wrap_i64(y))
	a = m.M
	x = i(u(X) >> 31)
	goto a
}
func Fn66301(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var d, e, o, q, f, r, s i
	var g, b, h, k, c, l, n j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto b
	}
	e = l1 << 3
	g = base.I64_extend_i32_u(e)
	if 128 <= u(e) {
		goto c
	}
	k = g
d:
	Fn7959(m, d, base.I32_wrap_i64(k))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	if 128 <= v(l2) {
		goto e
	}
	n = l2
f:
	Fn7959(m, f, base.I32_wrap_i64(n))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	return
c:
	b = g
g:
	Fn7959(m, d, base.I32_wrap_i64(b)|-128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = j(v(b) >> 7)
	if 16383 < v(b) {
		b = h
		goto g
	}
	k = h
	goto d
a:
	return
e:
	c = l2
h:
	Fn7959(m, f, base.I32_wrap_i64(c)|-128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = j(v(c) >> 7)
	if 16383 < v(c) {
		c = l
		goto h
	}
	n = l
	goto f
}
