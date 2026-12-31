package p280

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p279"
	"sync/atomic"
	p "unsafe"
)

func Fn104(m *base.Module, l0 int32) {
	a := m.M
	var b, q, g, r, s, t, c, d, h, k, w, e, x, y, f, z i
	var A i
	var B, l, n, o j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 8)))
	if B == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4)))
	h = b
	k = q
d:
	l = Fn4041(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = l + base.I64_extend_i32_u(k)*1000
	if v(n) < v(l) {
		goto e
	}
	o = n
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 360, 8))) = o
	e = 0
	if l0 == e {
		f = e
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	if x != 0 {
		f = e
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+40))
	f = y
b:
	z = *I(p.Add(a, v(u(l0))+924))
	Fn105(m, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 4)))
	if g == 0 {
		goto g
	}
	r = m.T0[g].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+924))
	c = t
	d = r
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 4))) = d
	h = c
	k = d
	goto d
g:
	c = b
	d = 1000000
	goto h
a:
	return
e:
	o = -1
	goto f
}
func Fn170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, h, j, c, k, l, n, o, q, r, s, t, w i
	var f i
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	if l1 == d {
		f = d
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 560, 4)))
	c = Fn3352(m, h, l1, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	l = Fn3285(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 1 {
		goto b
	}
	o = Fn3289(m, c, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 < o {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	Fn3229(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 0
b:
	Fn3351(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+12))
	f = w
c:
	m.G0 = b + 16
	return f
a:
	return 0
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, j, e, c, f, k, l, n, g, h i
	b = 0
	d = 9361680
a:
	if b != 9 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 860, 4)))
	e = 0
	c = e
	f = e
c:
	if j == c {
		h = e
		goto d
	}
	k = *I(p.Add(a, v(u(l2))+220))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+f)), 0, 4)))
	if l != l0 {
		goto e
	}
	g = c + 9
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	h = 1
d:
	return h
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n == l0 {
		g = b
		goto f
	}
	b = b + 1
	d = d + 8
	goto a
e:
	c = c + 1
	f = f + 8
	goto c
}
func Fn484(m *base.Module, l0 int32) int32 {
	var b, c, d, a i
	b = l0 + -40
	if 31 < u(b) {
		goto c
	}
	if i(1)<<(uint(b)%32)&-1072689156 != 0 {
		a = l0
		goto a
	}
	if b == 0 {
		goto d
	}
c:
	c = l0 + -100
	if 20 < u(c) {
		goto b
	}
	d = i(1) << (uint(c) % 32)
	if d&1113089 != 0 {
		a = l0
		goto a
	}
	if d&66048 == 0 {
		goto b
	}
d:
	return 40
a:
	return a
b:
	if 30 < u(l0) {
		goto e
	}
	if i(1)<<(uint(l0)%32)&1081082881 != 0 {
		a = l0
		goto a
	}
e:
	switch l0 + -86 {
	case 0, 4:
		a = l0
		goto a
	case 1, 2, 3:
		goto f
	default:
	}
	if l0 == 80 {
		a = l0
		goto a
	}
f:
	a = -1
	goto a
}
func Fn523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, r, k, l, s, d, e, n, t, w, x, b, f, y i
	var z, o, c, A, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if h == 0 {
		goto b
	}
	k = g + 40
	l = h
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = s
	e = l
d:
	if d != 0 {
		goto e
	}
	return 0
b:
	j = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 840, 4)))
	k = j + 832
	l = r
	goto c
e:
	n = *I(p.Add(a, v(u(l0))+4))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 828, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 836, 4)))
	b = x
	f = w
f:
	if f != 0 {
		goto g
	}
	c = 0
h:
	if c == 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if A != 408 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if q == 0 {
		goto a
	}
	if l1 == q {
		return 1
	}
a:
	d = d + -1
	e = e + 2
	goto d
g:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 2))))
	if y != t {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if z != 0 {
		goto j
	}
	o = 0
k:
	c = o
	goto h
i:
	b = b + 60
	f = f + -1
	goto f
j:
	o = b
	goto k
}
func Fn617(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, e, f, g, n, o, h, q, c, r, j, k, b i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	l = *I(p.Add(a, v(u(l0))+60))
	if l != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 748, 4)))
	if e != 0 {
		b = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1884, 4)))
	if f == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 748, 4)))
	if g != 0 {
		b = g
		goto a
	}
d:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn2573(m, 532120, 132, 537051)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = 0
	Fn863(m, l0, 80, 786691, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return 0
a:
	return b
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3712, 4)))
	r = *I(p.Add(a, v(u(l0))+2204))
	if r != 2 {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 748, 4)))
	if u(c) < u(j) {
		goto e
	}
	k = j
f:
	b = k
	goto a
b:
	return 0
e:
	k = c
	goto f
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, j, d, k, l, e, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2504, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 525115, 504, 316284)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn654(m, l0, 10, 164, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2508, 4)))
	d = j + l1
	if v(base.I64_extend_i32_u(d)) <= v(base.I64_extend_i32_u(b)+base.I64_extend_i32_u(l2)) {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 525115, 513, 316284)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn654(m, l0, 10, 164, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	*I(p.Add(a, v(u(l0))+2508)) = d
	return 1
}
func Fn2000(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, j, b, k, d, l, n, o, q, r, s, t, c i
	var w i
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 520677, 623, 27470)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 786690, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = Fn1416(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	return 0
a:
	return 0
d:
	d = 0
	l = Fn1997(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+20))
	if o == 0 {
		goto e
	}
	q = Fn1998(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	s = Fn1999(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = d
		goto b
	}
e:
	c = 1
b:
	Fn1420(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return c
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, b, k, l, n, o, q, e, r, s i
	_ = r
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 531158, 154, 537552)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 60, 786690, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = Fn1324(m, c, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn2337(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	e = 0
e:
	r = Fn1260(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return e
	}
a:
	return 0
d:
	o = Fn1277(m, b, 3, 0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = o
	e = 1
	goto e
}
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, n, d, o, e, q, h, r, j, s, t, k, w, l i
	var x, y, c i
	b = 0
	if l3 == b {
		e = b
		goto c
	}
	f = 58
	g = Fn9470(m, l3, f)
	a = m.M
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n == f {
		goto d
	}
	d = 0
e:
	if d != 0 {
		goto f
	}
	o = Fn9478(m, l3)
	a = m.M
	e = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	h = Fn3537(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		c = b
		goto b
	}
	j = Fn3542(m, h, l3, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		c = b
		goto b
	}
	if l0 != 0 {
		l = l0
		goto g
	}
	t = *I(p.Add(a, u(l5)))
	k = Fn2368(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		c = b
		goto b
	}
	l = k
g:
	x = Fn4377(m, l, l2, j, l4, l1, 728, 729)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
f:
	e = d - l3
	goto c
d:
	d = g
	goto e
a:
	return 0
}
func Fn2423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, j, k, l, n, o, d i
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = Fn1588(m, l1, 44, 1, 754, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 523152, 86, 348570)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = l1
	Fn2574(m, 38, 150, 173238, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = c
c:
	m.G0 = b + 16
	return d
b:
	l = *I(p.Add(a, v(u(b))+12))
	n = Fn2422(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = n
		goto c
	}
a:
	return 0
}
func Fn2560(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, j, k, l, n, e, o, f, q, g, r, c i
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	j = Fn4030(m, 17636848, 777)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l0 < 0 {
		c = d
		goto a
	}
	if j == 0 {
		c = d
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17636852, 4)))
	if n == l {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	e = Fn2561(m, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e != 0 {
		g = e
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = l0 & 8388607
	f = Fn2561(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		c = d
		goto a
	}
	g = f
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	c = r
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, f, g, h, j, k, l, n, o, e i
	_ = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if d == 0 {
		goto b
	}
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+28)) = 0
	g = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = g | 2
c:
	Fn2602(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
d:
	j = *I(p.Add(a, v(u(l0))+8))
	k = Fn2430(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	if l2 != 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn2603(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+32)) = e
e:
	return
a:
	return
}
func Fn2890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, n, d, o, e, q, h, r, j, s, t, k, w, l i
	var x, y, c i
	b = 0
	if l3 == b {
		e = b
		goto c
	}
	f = 58
	g = Fn9470(m, l3, f)
	a = m.M
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if n == f {
		goto d
	}
	d = 0
e:
	if d != 0 {
		goto f
	}
	o = Fn9478(m, l3)
	a = m.M
	e = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	h = Fn3537(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		c = b
		goto b
	}
	j = Fn3542(m, h, l3, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		c = b
		goto b
	}
	if l0 != 0 {
		l = l0
		goto g
	}
	t = *I(p.Add(a, u(l5)))
	k = Fn2871(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		c = b
		goto b
	}
	l = k
g:
	x = Fn4377(m, l, l2, j, l4, l1, 838, 839)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	return c
f:
	e = d - l3
	goto c
d:
	d = g
	goto e
a:
	return 0
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, n, o, g, b, h, q, c, r, d, s, t, j, w, x i
	var y, e i
	f = Fn3147(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f < 1 {
		e = f
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if n != 2 {
		e = 0
		goto b
	}
	if l0 != 1 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	g = 0
	b = g
d:
	h = b + 28
	if h == 420 {
		c = g
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	if q != o {
		b = h
		goto d
	}
	c = b + 9499808
e:
	if c != 0 {
		goto f
	}
	d = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = d
	if d != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 529188, 1012, 452971)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 222, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	return e
a:
	return 0
c:
	x = Fn3145(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = r
	goto g
h:
	*I(p.Add(a, v(u(l2))+20)) = 0
	goto c
}
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, c, l, n, o, f, q, g, e i
	var h, r, s j
	d = 0
	k = m.G0
	b = k - 80
	m.G0 = b
	if l1 == d {
		e = d
		goto a
	}
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = l1
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = l
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = s
	n = Fn3266(m, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		e = d
		goto a
	}
	f = b + 32
	if f != 0 {
		goto c
	}
	g = 0
d:
	e = base.B2i32(g != 0)
a:
	m.G0 = b + 80
	return e
b:
	return 0
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	g = base.B2i32(q != -1)
	goto d
}
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, k, A, C, e, c, D, l, n, o, d, b, f, g, q i
	var E, h, F, G, H, r, s, J, K, L, j, t, w, N, O, x i
	var P, Q i
	_ = E
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 530304, 297, 862339)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 786690, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	if l2 != 0 {
		goto e
	}
	x = 0
f:
	P = Fn3807(m, l0, l1, l2, x, 2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return P
	}
a:
	return 0
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	e = *I(p.Add(a, v(u(l2))+4))
	c = e + -1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if D&4 == 0 {
		goto g
	}
	l = *I(p.Add(a, v(u(l2))+8))
	n = 0
	if n < l {
		goto h
	}
	o = n
i:
	d = 0
	b = d
	f = d
	g = d
	q = d
j:
	if o == b {
		goto k
	}
	E = base.B2i32(c == b)
	if c == b {
		goto l
	}
	h = q
m:
	F = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+f)), 0, 4)))
	H = Fn1357(m, G)
	a = m.M
	if c == b {
		goto n
	}
	r = 0
o:
	b = b + 1
	f = f + 4
	g = (h^-1)&32 + g + r
	q = h
	goto j
b:
	t = base.I32_div_s(j+7, i(8))
	if base.B2i32(C != 0) == 0 {
		x = t
		goto f
	}
	w = 1
	N = Fn3807(m, l0, l1, l2, t+w, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
g:
	if e != 0 {
		goto p
	}
	j = 0
	goto b
h:
	o = l
	goto i
k:
	if e != 0 {
		goto q
	}
	s = 0
r:
	j = s
	goto b
l:
	h = -1
	goto m
n:
	r = H
	goto o
q:
	s = g
	goto r
p:
	J = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+c<<2)), 0, 4)))
	L = Fn1357(m, K)
	a = m.M
	j = L + c<<5
	goto b
}
func Fn3816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, c, d, e, k, b, l, n, o, q, f, r, s, t, g i
	if l0 == 0 {
		goto d
	}
	h = Fn3808(m, l0, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
d:
	c = 0
	if l1 == c {
		b = c
		goto b
	}
	if l2 == 0 {
		b = c
		goto b
	}
	d = l1
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		b = c
		goto b
	}
	k = Fn9471(m, l2, e)
	a = m.M
	if k != 0 {
		goto f
	}
	b = d
b:
	if b == 0 {
		g = 1
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if l != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l4
	return 1
a:
	return 0
c:
	return g
f:
	d = d + 20
	goto e
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(l4) <= u(n) {
		goto h
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522983, 82, 487924)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 15, 116, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
h:
	*I(p.Add(a, v(u(b))+12)) = l4
	s = Fn3854(m, b, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto c
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, b, j, k, l, d, n, o, q, r, e i
	_ = r
	if l2 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 529502, 2095, 87587)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	k = Fn9558(m, j)
	a = m.M
	if base.B2i32(k == b) == 0 {
		e = b
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+92))
	d = i(u(l1) >> 3)
	if u(l) <= u(d) {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+88))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+d)), 0, 1))))
	*I(p.Add(a, u(l2))) = i(u(o)>>(uint(l1&7)%32)) & 1
d:
	q = *I(p.Add(a, v(u(l0))+96))
	r = Fn9562(m, q)
	a = m.M
	e = 1
c:
	return e
a:
	return 0
}
func Fn4132(m *base.Module) {
	a := m.M
	var c, b, d, e, f, g, h, j, l, n, o, q, r, s i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17638420, 4)))
	if b == c {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	d = *I(p.Add(a, k[2]))
	Fn3459(m, d, 1201)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, k[2]))
	Fn3459(m, f, 1202)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[2]))
	Fn3459(m, h, 1203)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	l = *I(p.Add(a, k[2]))
	Fn3453(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, k[2])) = o
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	Fn4029(m, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		*I(p.Add(a, k[1])) = s
		return
	}
a:
	return
}
func Fn4195(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var e, a, d, b, f, g i
	_ = f
	e = m.G0
	a = e - 16
	m.G0 = a
	d = Fn9478(m, l0)
	c = m.M
	if l1 != 10 {
		if l1 == 20 {
			b = 753928
		} else {
			if l1 != 30 {
				b = 924470
			} else {
				b = 833270
			}
		}
	} else {
		b = 975898
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = b
	f = Fn1308(m, l0+d, 1024-d, 1561447, a)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, j, c, k, l, b, n, o, q, r, s, h, t, w i
	var x, d i
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if l2 < 1 {
		d = e
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l0 != 0 {
		goto e
	}
	c = 0
f:
	if g == 0 {
		b = f
		goto c
	}
	if c == 0 {
		b = f
		goto c
	}
	k = Fn1274(m, c, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	b = k
c:
	n = *I(p.Add(a, v(u(l0))+20))
	if n == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	o = Fn2615(m, g, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if o != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = r & -16
	return 0
a:
	return d
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = j
	goto f
d:
	return 0
b:
	if c == 0 {
		d = b
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = s & -16
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = t
	w = *I(p.Add(a, v(u(l0))+28))
	x = *I(p.Add(a, v(u(h))+28))
	*I(p.Add(a, v(u(l0))+28)) = w | x&15
	d = b
	goto a
}
func Fn4456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, j, k, l, n, b, e, o, q, r, s, f, g, h, t i
	var w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if d == 0 {
		b = c
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = m.T0[d].(func(*base.Module, i) i)(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if e != 0 {
		goto d
	}
	f = b
	g = 1
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	if h == 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	return g
c:
	n = *I(p.Add(a, u(l0)))
	b = n
	goto b
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = m.T0[e].(func(*base.Module, i, i, i, i, i, i) i)(m, o, l1, l2, l3, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	f = s
	g = q
	goto e
}
func Fn4563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, d, e, h, j, k, l, n, o, q, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	c = l2
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d != 0 {
		goto e
	}
	f = 1
f:
	m.G0 = b + 16
	return f
a:
	f = 0
	goto f
e:
	e = Fn3819(m, l1, d)
	a = m.M
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	h = Fn3853(m, e, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+12))
	l = Fn4792(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(b))+12))
	Fn1360(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
c:
	c = c + 4
	goto d
b:
	return 0
}
func Fn4806(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, b, r, s, t i
	var w, x, y, z i
	if l0 == 0 {
		return 1
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	if j != 0 {
		b = g
		goto c
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = o
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn4796(m, r, 1368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	Fn4828(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+24))
	Fn3734(m, x, 531554, 594)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3884(m, l0+40)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return b
	}
a:
	return 0
}
func Fn5061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, o, d, q, e, f, g, h, j, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(l2) < u(c) {
		l = 0
	} else {
		if c == 0 {
		} else {
			if c == 0 {
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
				base.MemoryCopy(m, l0, n, c)
			}
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			d = o & 7
			if d == 0 {
			} else {
				q = *I(p.Add(a, u(l1)))
				e = l0 + q + -1
				f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
				g = 8 - d
				if l3 != 0 {
					h = f | i(base.Ui32(i(255))>>(uint(g)%32))
				} else {
					h = f & (i(-256) >> (uint(g) % 32))
				}
				*B(p.Add(a, u(e))) = b(h)
			}
		}
		j = *I(p.Add(a, u(l1)))
		k = l2 - j
		if k == 0 {
		} else {
			base.MemoryFill(m, l0+j, l3, k)
		}
		l = 1
	}
	return l
}
func Fn5253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, b, h, j, k, d, l, f, n, o, q, e i
	g = m.G0
	c = g - 16
	m.G0 = c
	b = Fn1145(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 530417, 40, 898827)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 34, 524301, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 16
	return e
c:
	f = Fn3758(m, l2, c+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	if f != 0 {
		goto d
	}
	Fn1146(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = 0
		goto b
	}
a:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, u(b))) = q
	e = b
	goto b
}
func Fn5356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, h, a, j, k, f, l, b, n, o, g, q, c, r, s, t i
	var d i
	_, _, _ = j, n, r
	e = Fn5395(m, l0, 14759520)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		return 0
	}
	a = 0
	j = Fn5383(m, e, 1, a, 3, a, l1, l2)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = Fn5395(m, l0, 14759472)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		d = a
		goto b
	}
	b = 0
	n = Fn5384(m, f, 2, b, 3, b)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = Fn5395(m, l0, 14759568)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		d = b
		goto b
	}
	c = 0
	r = Fn5383(m, g, 3, c, c, c, l1, l2)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2549(m)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 1
b:
	return d
a:
	return 0
}
func Fn5538(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, l, b, g, n, o, c, q, e, f, r, s, t, d, w, x i
	var h i
	j = 0
	l = m.G0
	b = l - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17638572, 4)))
	if g == j {
		goto b
	}
	Fn4800(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, k[3]))
	c = Fn4789(m, o, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if c < 0 {
		goto b
	}
	e = 0
	f = *I(p.Add(a, k[3]))
	if f == e {
		d = e
		goto a
	}
	if c < 0 {
		d = e
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r <= c {
		d = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+c<<2)), 0, 4)))
	d = t
a:
	h = d
d:
	m.G0 = b + 80
	return h
b:
	w = Fn4146(m, b+8, 9602768, 6, 72, 1658)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = w
		goto d
	}
c:
	return 0
}
func Fn5565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, j, k, l, n, o, q i
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 526408, 80, 292177)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 11, 786690, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if c != 0 {
		goto d
	}
	d = -1
e:
	if d < 1 {
		goto b
	}
	j = Fn5414(m, l0, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	o = Fn5561(m, 9604184, l0+20, l0+72, l0+80, l0, 0, l1, l2, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = h
	goto e
}
func Fn5616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, n, c, d, a, o, l, g, q, r, s, e, f, h, t, j i
	k = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	d = k
	a = k
c:
	if l0 != 0 {
		goto d
	}
	l = -1
e:
	if a < l {
		goto f
	}
	j = d
b:
	m.G0 = c + 16
	return j
f:
	g = 0
	if l0 == g {
		e = g
		goto a
	}
	if a < 0 {
		e = g
		goto a
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if q <= a {
		e = 0
		goto a
	}
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(b, base.MemoryEA(m, v(u(r+a<<2)), 0, 4)))
	e = s
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	f = -1
	h = Fn1123(m, c+12, l1, 9603992, f, f)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	if h < 0 {
		j = f
		goto b
	}
	if h^2147483647 < d {
		j = f
		goto b
	}
	d = h + d
	a = a + 1
	goto c
d:
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = o
	goto e
g:
	return 0
}
func Fn6087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, k, l, b, n, d i
	if l5 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
		return 1
	}
	if u(l5) <= u(l3) {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 525803, 357, 376981)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 106, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = Fn6088(m, l0, l1, l2, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		d = 1
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 525803, 362, 376981)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 102, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = b
c:
	return d
a:
	return 0
}
func Fn6477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, j, k, l, e, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 520283, 512, 236550)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 221, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	b = Fn1025(m, c, 0)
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
	Fn2573(m, 520283, 516, 236550)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 160, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	o = Fn1149(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn1075(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return o
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, j, k, l, e, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 520283, 490, 236609)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 220, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	b = Fn1025(m, c, 0)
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
	Fn2573(m, 520283, 494, 236609)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 160, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	o = Fn1149(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn1075(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return o
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, j, k, l, e, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 520283, 628, 236569)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 221, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	b = Fn1025(m, c, 0)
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
	Fn2573(m, 520283, 632, 236569)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 160, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	o = Fn1149(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn1075(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return o
}
func Fn6544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, j, k, l, e, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 520283, 606, 236647)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 220, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	b = Fn1025(m, c, 0)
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
	Fn2573(m, 520283, 610, 236647)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 160, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	o = Fn1149(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn1075(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return o
}
func Fn6927(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, k, d, e, l, f, n, o, q, r i
	var g j
	h = m.G0
	b = h - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		goto b
	}
	d = 0
c:
	e = 1072115
	l = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1
	*I(p.Add(a, v(u(b))+12)) = l
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = 4
	*I(p.Add(a, u(b))) = 66308
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = g
	f = l0 + 32
	n = Fn5717(m, f, b, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	Fn5714(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 2048
	r = *I(p.Add(a, base.MemoryEA(m, 0, 9656168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = r
	m.G0 = b + 48
	return
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = k
	goto c
a:
	return
}
func Fn6988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, c, e, k, f, l, n, g, o, h, q, r, s, t, b i
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	if d <= l1 {
		goto c
	}
	b = 1
a:
	m.G0 = c + 16
	return b
c:
	if 30 < u(l1) {
		b = d
		goto a
	}
	e = c + 12
	if e != 0 {
		goto d
	}
	f = 0
e:
	if f == 0 {
		b = d
		goto a
	}
	l = Fn3775(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = d
		goto a
	}
	g = c + 8
	if g != 0 {
		goto f
	}
	h = 0
g:
	if h == 0 {
		b = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = *I(p.Add(a, v(u(c))+8))
	if q == r {
		b = 1
		goto a
	}
	s = Fn3788(m, l0, base.I64_extend_i32_u(l1|160), 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = base.B2i32(s != 0)
	goto a
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
	f = 1
	goto e
b:
	return 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = o
	h = 1
	goto g
}
func Fn7372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, d, k, l i
	var e, f, n, o j
	g = m.G0
	b = g - 48
	m.G0 = b
	c = l1 + 8
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = e
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*J(p.Add(a, v(u(b))+8)) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 16 {
		d = 32
	} else {
		n = *J(p.Add(a, u(c)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = n
		o = *J(p.Add(a, u(l1)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = o
		d = 48
	}
	k = Fn7370(m, l0, l0+96, b, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 48
	return k
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, d, e, f, n, o, b i
	switch l1 + -768 {
	case 0:
		goto d
	case 1:
		goto e
	case 2, 3:
		goto a
	default:
	}
	c = 0
	switch l1 + -65277 {
	case 0, 2:
		goto a
	case 1:
		b = c
		goto b
	default:
	}
	if l1 != 256 {
		b = c
		goto b
	}
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = l - l4
	*I(p.Add(a, u(l3))) = d
	e = d
	f = l2 + l4
f:
	n = Fn7881(m, l3, e, f, l5, l6, l4, l7, l8, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	b = n
b:
	return b
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	j = Fn7878(m, l3, h, l2, l5, l6, l4, l7, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return j
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = g
	f = l2
	goto f
c:
	return 0
}
func Fn7877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, b, j, d, e, f, g, k, l, n, o i
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	d = l0 + c
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, v(u(l0))+52))
	if g == 0 {
		goto a
	}
	Fn4076(m, l2, l1, l3, f, e, d, b+12, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	o = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+108)) = o
	m.G0 = b + 16
	return 1
a:
	l = *I(p.Add(a, v(u(l0))+48))
	Fn4074(m, l2, l1, l3, f, e, d, b+12, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto c
	}
b:
	return 0
}
func Fn7936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, d, b, c, n, o, e, f, g i
	var q j
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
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
func Fn8179(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l i
	_, _ = h, k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = 9687496
	*I(p.Add(a, u(b))) = 9687476
	*I(p.Add(a, v(u(b))+4)) = 9686584
	e = i(*S(p.Add(a, v(u(b))+47)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+36))
	g = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, f, g&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	h = Fn8423(m, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn8067(m, b+56)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		Fn9018(m, b, 140)
		a = m.M
		return
	}
b:
	return
}
func Fn8587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, j, k, g, l, c, h, n, o, q, r i
	_ = l
	d = 111
	e = 9694896
	for {
		f = i(u(d) >> 1)
		j = e + f<<3
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		g = Fn9471(m, k, l1)
		a = m.M
		l = base.B2i32(g < 0)
		if g < 0 {
			c = j + 8
		} else {
			c = e
		}
		if g < 0 {
			h = d + (f ^ -1)
		} else {
			h = f
		}
		if h != 0 {
			d = h
			e = c
			continue
		}
		break
		break
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	if c == 9695784 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		o = Fn9471(m, l1, n)
		a = m.M
		if o != 0 {
		} else {
			q = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(q)
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
			*B(p.Add(a, u(l0))) = b(r)
		}
	}
	return
}
func Fn9085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, h, d, e, f, j, k, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	if l1 != 0 {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
		*I(p.Add(b, v(u(a))+8)) = l1
		e = 1
		f = Fn9146(m, l0, a+8, e, i(u(l3)>>6)&e, a+4)
		b = m.M
		if f == 0 {
			k = *I(p.Add(b, v(u(a))+4))
			c = k
		} else {
			j = m.G1
			*I(p.Add(b, base.MemoryEA(m, v(u(j+28)), 0, 4))) = f
			c = -1
		}
	} else {
		h = m.G1
		d = 28
		*I(p.Add(b, base.MemoryEA(m, v(u(h+d)), 0, 4))) = d
		c = -1
	}
	m.G0 = a + 16
	return c
}
func Fn9207(m *base.Module) int32 {
	b := m.M
	var d, h, a, e, j, f, k, g, l, n, c i
	d = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = d
	e = Fn9165(m, a+12)
	b = m.M
	if e == d {
		f = 0
		*I(p.Add(b, v(u(a))+8)) = f
		k = *I(p.Add(b, v(u(a))+12))
		g = Fn9166(m, k, a+8)
		b = m.M
		if g == f {
			n = *I(p.Add(b, v(u(a))+8))
			c = n
		} else {
			l = m.G1
			*I(p.Add(b, base.MemoryEA(m, v(u(l+28)), 0, 4))) = g
			c = -1
		}
	} else {
		j = m.G1
		*I(p.Add(b, base.MemoryEA(m, v(u(j+28)), 0, 4))) = e
		c = -1
	}
	m.G0 = a + 16
	return c
}
func Fn9368(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var j, k, a, e, f, g, h, c i
	j = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	*B(p.Add(d, base.MemoryEA(m, v(u(a)), 15, 1))) = b(j)
	if l1 == 2147483647 {
		goto c
	}
	if l1 < 1 {
		goto a
	}
	f = l1
d:
	g = Fn9158(m, l0, a+15)
	d = m.M
	if g != 0 {
		goto e
	}
	h = f + -1
	if h == 0 {
		goto a
	}
	f = h
	goto d
b:
	m.G0 = a + 16
	return c
a:
	c = 0
	goto b
c:
	e = Fn9159(m, l0, a+15)
	d = m.M
	if e == 0 {
		goto a
	}
	c = 0 - e
	goto b
e:
	c = 0 - g
	goto b
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n i
	var o, q j
	d = m.G0
	b = d - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l1
	*I(p.Add(a, v(u(b))+28)) = l1
	*I(p.Add(a, v(u(b))+32)) = -1
	c = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	e = *I(p.Add(a, v(u(c))+40))
	f = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = base.I64_extend_i32_s(e - f)
	g = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+100)) = g
	Fn9439(m, b, b+24, 2, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	o = *J(p.Add(a, v(u(b))+8))
	q = *J(p.Add(a, u(b)))
	if l2 == 0 {
	} else {
		k = *I(p.Add(a, v(u(b))+28))
		l = *I(p.Add(a, v(u(b))+64))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1 + (k - l) + n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	*J(p.Add(a, u(l0))) = q
	m.G0 = b + 160
	return
}
func Fn9646(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, g, h, d, e, j, k i
	a = Fn9478(m, l1)
	c = m.M
	if 2147483640 <= u(a) {
		goto c
	}
	if u(a) < 11 {
		goto d
	}
	f = a | 7
	g = Fn9012(m, f+1)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
	*I(p.Add(c, u(l0))) = g
	*I(p.Add(c, v(u(l0))+4)) = a
	d = g
e:
	if a == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d, l1, a)
	e = d
b:
	j = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+a)), 0, 1))) = b(j)
	return l0
c:
	Fn9654(m)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
		e = l0
		goto b
	}
	d = l0
	goto e
a:
	return 0
}
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, d, e, j, k i
	c = l3
	if 2147483640 <= u(c) {
		goto b
	}
	if 10 < u(c) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	d = l0
d:
	e = l2 - l1
	if l2 == l1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, e)
a:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(j)
	return
b:
	Fn9654(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c | 7
	g = Fn9012(m, f+1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
		*I(p.Add(a, u(l0))) = g
		*I(p.Add(a, v(u(l0))+4)) = c
		d = g
		goto d
	}
e:
	return
}
func Fn9757(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+32))
		g = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return
}
func Fn9825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, k, s, g, t, l, w, n, x, c, y, z i
	var d, o, f j
	q = l1
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = d
	r = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		l = g
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = o
	w = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, v(u(n))+8)) = l0
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+136)) = c
	f = 0
	*J(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+120)) = c
	*J(p.Add(a, v(u(l0))+112)) = f
	y = 257
	*H(p.Add(a, v(u(l0))+105)) = h(y)
	z = 1
	*B(p.Add(a, v(u(l0))+103)) = b(z)
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+168)) = f
	*B(p.Add(a, v(u(l0))+160)) = b(c)
	*I(p.Add(a, v(u(l0))+156)) = c
	*I(p.Add(a, v(u(l0))+152)) = 15060140
	*J(p.Add(a, v(u(l0))+144)) = f
	*I(p.Add(a, u(l0))) = 9945336
	*I(p.Add(a, v(u(l0))+88)) = c
	return l0
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, h, k, d, l, n, o, q, r, b, s, t, w i
	var x, y, z i
	var A j
	_ = y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1022, 1))))
	if f&2 != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	A = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if A&-2305843009213693953 != 0 {
		goto b
	}
	d = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l3 == o {
		goto b
	}
	r = *I(p.Add(a, u(l1)))
	b = Fn13322(m, r, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 664, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, b, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return l2
b:
	return l1
a:
	return 0
}
func Fn9851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	c := m.M
	var h, a, d, k, l, n, o, q, r, s, t i
	var w, e, f, g j
	h = m.G0
	a = h - 48
	m.G0 = a
	d = Fn9850(m, l0, l1, l2, l3, a+8)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(d)
	if d != 0 {
		g = 0
	} else {
		l = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 4)))
		n = *I(p.Add(c, v(u(a))+20))
		o = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4)))
		q = *I(p.Add(c, v(u(a))+8))
		r = *I(p.Add(c, v(u(a))+12))
		s = *I(p.Add(c, v(u(a))+16))
		w = j(*U(p.Add(c, base.MemoryEA(m, v(u(a)), 32, 4))))
		e = base.I64_extend_i32_u(l<<6|n<<12|o)<<24 | base.I64_extend_i32_u((q*13+r)<<5|s)<<41 + w
		t = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 36, 1))))
		if t != 0 {
			f = 0 - e
		} else {
			f = e
		}
		g = f
	}
	m.G0 = a + 48
	return g
}
func Fn10129(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, j, k, l, n, o, e, q, r, s, t, w, f, x, y i
	var z, A, c, C, D, E, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 532, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 244, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = 1
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 244, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
c:
	*B(p.Add(a, v(u(l0))+106)) = b(c)
	g = c
d:
	return g & 1
b:
	C = Fn13317(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = i(*B(p.Add(a, v(u(l0))+106)))
		g = C | E
		goto d
	}
a:
	return 0
}
func Fn10746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, k, l, n, o, q, r, s, t, w, c i
	var x, y, z, A i
	var C j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto d
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d&e != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, v(u(l0))+4))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	t = *I(p.Add(a, v(u(l0))+96))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if w != 0 {
		goto e
	}
	c = 0
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	z = m.T0[y].(func(*base.Module, i, j, i, i) i)(m, l1, C, s, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	return o
d:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if f != 1 {
		goto g
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if g == 0 {
		goto b
	}
	goto a
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
c:
	return 0
e:
	c = t
	goto f
}
func Fn10762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, g, h, j, k, l, n, o, q, r, s, t, w, c i
	var x, y, z, A i
	var C f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto d
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d&e != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, v(u(l0))+4))
	C = *F(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	t = *I(p.Add(a, v(u(l0))+96))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if w != 0 {
		goto e
	}
	c = 0
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	z = m.T0[y].(func(*base.Module, i, f, i, i) i)(m, l1, C, s, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	return o
d:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto g
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
c:
	return 0
e:
	c = t
	goto f
}
func Fn10777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, l, n, o, q, r, s, t, w, c i
	var x, y, z, A i
	var C d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto d
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e&f != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, v(u(l0))+4))
	C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	t = *I(p.Add(a, v(u(l0))+96))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if w != 0 {
		goto e
	}
	c = 0
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	z = m.T0[y].(func(*base.Module, i, d, i, i) i)(m, l1, C, s, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	return o
d:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if g != 1 {
		goto g
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if h == 0 {
		goto b
	}
	goto a
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1690, 1))))
	if k != 1 {
		goto b
	}
	goto a
c:
	return 0
e:
	c = t
	goto f
}
func Fn10793(m *base.Module, l0 int32) int64 {
	b := m.M
	var f, a, g, h, k, l, n, o, q, r, s, t, w i
	var x, c, d, e j
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 412, 4)))
	k = m.T0[h].(func(*base.Module, i, i) i)(m, l0, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if k != 0 {
		e = 0
	} else {
		n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
		o = *I(p.Add(b, v(u(a))+20))
		q = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
		r = *I(p.Add(b, v(u(a))+8))
		s = *I(p.Add(b, v(u(a))+12))
		t = *I(p.Add(b, v(u(a))+16))
		x = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))))
		c = base.I64_extend_i32_u(n<<6|o<<12|q)<<24 | base.I64_extend_i32_u((r*13+s)<<5|t)<<41 + x
		w = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 1))))
		if w != 0 {
			d = 0 - c
		} else {
			d = c
		}
		e = d
	}
	m.G0 = a + 48
	return e
}
func Fn10795(m *base.Module, l0 int32) int64 {
	b := m.M
	var f, a, g, h, k, l, n, o, q, r, s, t, w i
	var x, c, d, e j
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 416, 4)))
	k = m.T0[h].(func(*base.Module, i, i) i)(m, l0, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	if k != 0 {
		e = 0
	} else {
		n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
		o = *I(p.Add(b, v(u(a))+20))
		q = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
		r = *I(p.Add(b, v(u(a))+8))
		s = *I(p.Add(b, v(u(a))+12))
		t = *I(p.Add(b, v(u(a))+16))
		x = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))))
		c = base.I64_extend_i32_u(n<<6|o<<12|q)<<24 | base.I64_extend_i32_u((r*13+s)<<5|t)<<41 + x
		w = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 1))))
		if w != 0 {
			d = 0 - c
		} else {
			d = c
		}
		e = d
	}
	m.G0 = a + 48
	return e
}
func Fn10806(m *base.Module, l0 int32) int64 {
	b := m.M
	var d, a, e, f, g, h, k, l, n, o i
	var q, c j
	d = m.G0
	a = d - 48
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 412, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, l0, a+4)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = 0
		goto b
	}
	k = m.G1
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = 0
	q = Fn65689(m, a+4, a+44)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn27277(m, l, a+44)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = q
b:
	m.G0 = a + 48
	return c
a:
	return 0
}
func Fn10886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, e, g, r, c, h, s, f, t, k, w i
	var l, n, o j
	d = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(l1))+24)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1
	n = 1000000
	o = base.I64_div_s(l, n)
	e = base.I32_wrap_i64(o)
	g = 10000
	r = base.I32_div_u_s(e, g)
	*I(p.Add(a, u(l1))) = r
	c = 100
	h = base.I32_div_u_s(e, c)
	s = base.I32_rem_u_s(h, c)
	*I(p.Add(a, v(u(l1))+4)) = s
	f = base.I32_wrap_i64(l - o*n)
	t = base.I32_div_u_s(f, g)
	*I(p.Add(a, v(u(l1))+12)) = t
	*I(p.Add(a, v(u(l1))+8)) = e - h*c
	k = base.I32_div_u_s(f, c)
	w = base.I32_rem_u_s(k, c)
	*I(p.Add(a, v(u(l1))+16)) = w
	*I(p.Add(a, v(u(l1))+20)) = f - k*c
	return d
}
func Fn10896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, d, e, h, k, l, n, o, q i
	var r, s j
	_ = o
	f = m.G0
	c = f - 48
	m.G0 = c
	g = m.G1
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	s = *J(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[k].(func(*base.Module, i, i, j))(m, e, c+8, s)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6328, 1))) = b(n)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = u(r)
	o = Fn10897(m, l0, c+8, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 48
		return
	}
a:
	return
}
func Fn11982(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, e, f d
	b = d(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, d(0.5))
	e = base.F64_sub(b, c)
	f = base.F64_mul(a, a)
	return base.F64_add(e, base.F64_add(base.F64_sub(base.F64_sub(b, e), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(2.480158728947673e-05)), d(-0.001388888888887411))), d(0.0416666666666666))), base.F64_mul(base.F64_mul(f, f), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-1.1359647557788195e-11)), d(2.087572321298175e-09))), d(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn12167(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, e, j, k, l, n, o, f, q i
	var r, s, t, g, c d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 128, 4)))
	r = m.T0[k].(func(*base.Module, i) d)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if f != 0 {
		c = d(0)
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	g = base.F64_add(base.F64_mul(r, s), t)
	if base.I64_reinterpret_f64(g)&9223372036854775807 < 9218868437227405312 {
		c = g
		goto b
	}
	Fn13471(m, l0, 936065)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = d(0)
b:
	return c
a:
	return d(0)
}
func Fn12254(m *base.Module, l0 int32) int64 {
	a := m.M
	var s, c, f, d, g, e, t, w, x, h, l, y, z, n, o, q i
	var A, b i
	var r j
	s = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4388, 4)))
	if f != 0 {
		goto b
	}
	r = 0
c:
	b = c + i(k[4])
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if y == 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(b))+12))
	Fn12964(m, c+4376, z)
	a = m.M
	n = 0
	*I(p.Add(a, v(u(b))+12)) = n
	o = *I(p.Add(a, v(u(b))+4))
	if o == n {
		goto a
	}
	q = o << 2
	if q == 0 {
		goto a
	}
	A = *I(p.Add(a, u(b)))
	base.MemoryFill(m, A, i(0), q)
a:
	*I(p.Add(a, v(u(b))+20)) = 0
d:
	return r
b:
	d = f
	g = 0
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn15025(m, c+776, 2, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn9058(m, e)
	a = m.M
	h = x + g
	l = *I(p.Add(a, u(d)))
	if l != 0 {
		d = l
		g = h
		goto e
	}
	r = base.I64_extend_i32_u(h)
	goto c
f:
	return 0
}
func Fn12259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, f, w, h, j, k, e, g, x, l, y, z i
	var A, n, o, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		d = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		d = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(f))+76))
	if w == c {
		d = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(f))+64))
	if j == k {
		d = c
		goto a
	}
	e = j
	g = h
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	y = x | l
	*B(p.Add(a, v(u(g))+488)) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
	A = z | l
	*B(p.Add(a, v(u(e))+56)) = b(A)
	n = *I(p.Add(a, v(u(e))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		e = o
		g = n
		goto c
	}
	d = c
a:
	return d
b:
	return 0
}
func Fn12261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, c, t, f, w, h, j, k, e, g, x, l, y, z i
	var A, n, o, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if q != 1 {
		d = 0
		goto a
	}
	r = Fn12001(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		d = 1
		goto a
	}
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1040, 1))) = b(c)
	w = *I(p.Add(a, v(u(f))+76))
	if w == c {
		d = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 524, 4)))
	k = *I(p.Add(a, v(u(f))+64))
	if j == k {
		d = c
		goto a
	}
	e = j
	g = h
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 488, 1))))
	l = 4
	y = x | l
	*B(p.Add(a, v(u(g))+488)) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
	A = z | l
	*B(p.Add(a, v(u(e))+56)) = b(A)
	n = *I(p.Add(a, v(u(e))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 524, 4)))
	if o != k {
		e = o
		g = n
		goto c
	}
	d = c
a:
	return d
b:
	return 0
}
func Fn12299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, b, g, l, n, o, q, h, j, c, d, r, s i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if e != 0 {
		d = e
		goto b
	}
	f = l0 + 164
	k = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	if b == 0 {
		goto d
	}
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = Fn12296(m, b, n, l0+172, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		c = g
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+164))
	if h == 0 {
		c = g
		goto a
	}
	d = h
b:
	r = Fn12282(m, d, l0+106, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return r
a:
	return c
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if j != 0 {
		d = j
		goto b
	}
	c = 0
	goto a
c:
	return 0
}
func Fn12300(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, l, b, n, o, q, r, g, h, c, s i
	var k, d, t j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if e != 0 {
		c = e
		goto b
	}
	f = l0 + 164
	l = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	if b == 0 {
		goto d
	}
	k = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	q = Fn12296(m, b, o, l0+172, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		d = k
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+164))
	if g == 0 {
		d = k
		goto a
	}
	c = g
b:
	t = Fn12280(m, c, l0+106)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return t
a:
	return d
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if h != 0 {
		c = h
		goto b
	}
	d = 0
	goto a
c:
	return 0
}
func Fn12348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var c, e, f, g, h, d, j, b, k, l, n i
	if l1 == 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		*I(p.Add(a, u(c))) = e | l2
		return
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 384, 1))))
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 448, 4)))
	if g != 0 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(l1))+385)))
	if h != 1 {
		goto c
	}
b:
	if l2&8 != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		*I(p.Add(a, u(d))) = j | 8
		return
	}
a:
	return
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k | l2
	l = *I(p.Add(a, v(u(l1))+72))
	if l != 1 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))))
	if (l4|n)&1 == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l3
	goto a
}
func Fn13005(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, c, l, n, d, o, q, r, s, t, e, w, x i
	var y, f, g, h j
	k = m.G0
	c = k - 48
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 236, 4)))
	d = m.T0[n].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	if d != 0 {
		h = 0
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		r = *I(p.Add(a, v(u(c))+24))
		s = *I(p.Add(a, v(u(c))+16))
		t = *I(p.Add(a, v(u(c))+12))
		if t != 0 {
			e = 0
		} else {
			e = s * 24
		}
		w = *I(p.Add(a, v(u(c))+20))
		y = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
		f = base.I64_extend_i32_s(q|r<<6|(e+w)<<12)<<24 + y
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
		if x != 0 {
			g = 0 - f
		} else {
			g = f
		}
		h = g
	}
	m.G0 = c + 48
	return h
}
func Fn13045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, J, K, L, n, b, N, O, P, Q, o, R, q, r, S, T i
	var s, t, f, j, U, V, c, W, X, Y, g, d, h, w, x, y i
	var z, A, C, k, Z, D, aa, ab, ac, ad, E, F, G, e i
	l = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 104, 2))))
	L = m.G0
	n = 32
	b = L - n
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 120, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1 + n
	Fn13918(m, b+12, b+28)
	a = m.M
	o = *I(p.Add(a, v(u(b))+16))
	R = *I(p.Add(a, v(u(b))+28))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if o == q {
		d = l
		goto b
	}
	r = *I(p.Add(a, v(u(b))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	s = S + T<<2
	t = *I(p.Add(a, v(u(b))+24))
	f = o
	j = K - Q
d:
	if j != 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(f)>>6)&67108860)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+f&255<<2)), 0, 4)))
	d = V
b:
	m.G0 = b + 32
	h = 1
	w = *I(p.Add(a, v(u(l1))+64))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == 0 {
		e = h
		goto a
	}
	y = x
	z = w
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if A == 0 {
		e = h
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	if C == 0 {
		e = h
		goto a
	}
	k = C
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if D == d {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 80, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, d, D, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
	if ac != 0 {
		goto c
	}
	E = *I(p.Add(a, u(k)))
	if E != 0 {
		k = E
		goto g
	}
	e = h
a:
	return e
i:
	d = l
	goto b
e:
	c = f + 1
j:
	if t != c {
		goto k
	}
	g = t
l:
	*I(p.Add(a, v(u(b))+16)) = g
	if g != q {
		f = g
		j = j + -1
		goto d
	}
	goto i
m:
	g = c + 0
	goto l
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(c)>>6)&67108860)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+c&255<<2)), 0, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 109, 1))))
	if Y != 0 {
		c = c + 1
		goto j
	}
	goto m
n:
	e = 0
	goto a
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G != 0 {
		y = G
		z = F
		goto f
	}
	goto n
h:
	return 0
}
func Fn13126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, k, f, d, l i
	var g j
	c = Fn12992(m, l0, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	*I(p.Add(a, v(u(c))+140)) = l4
	*I(p.Add(a, v(u(c))+136)) = l3
	*I(p.Add(a, v(u(c))+132)) = l2
	e = 0
	*B(p.Add(a, v(u(c))+124)) = b(e)
	*I(p.Add(a, v(u(c))+120)) = l4
	*I(p.Add(a, v(u(c))+116)) = l3
	*I(p.Add(a, v(u(c))+112)) = l2
	*I(p.Add(a, u(c))) = 9927408
	if l4 == e {
		f = e
	} else {
		k = Fn9478(m, l4)
		a = m.M
		f = k
	}
	*I(p.Add(a, v(u(c))+60)) = f
	*I(p.Add(a, v(u(c))+56)) = l4
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = g
	*I(p.Add(a, u(c))) = 9921212
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(d)
	*I(p.Add(a, v(u(c))+204)) = d
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*I(p.Add(a, v(u(c))+196)) = d
	l = 65535
	*H(p.Add(a, v(u(c))+192)) = h(l)
	*I(p.Add(a, v(u(c))+188)) = d
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*J(p.Add(a, v(u(c))+172)) = -1
	*I(p.Add(a, v(u(c))+48)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = d
	return c
}
func Fn13144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, k, l, f, n, g, o, h, q, r, s, t, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == 0 {
		goto c
	}
	d = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	f = k & l
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(f != d))
	if f == d {
		goto a
	}
	j = d
d:
	return j
b:
	return 0
a:
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	j = s
	goto d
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
func Fn13154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, af, l, o, s, aM, ag, q, t, G, w, H, ah, d, r, h i
	var c, ai, aj, ak, K, al, am, an, aN, L, x, ao, N, y, O, z i
	var aO, ap, P, Q, A, R, S, C, aP, aq, ar, T, e, f, as, V i
	var at, W, X, au, aQ, av, k, D, E, Y, aw, aR, Z, ax, aa, aS i
	var ay, ab, aT, az, n, aA, aB, ac, aC, aU, F, aV, aD, ad, aW, aX i
	var aY i
	var aZ, aE, aF, aG, aH, ae, aI, aJ, aK, g j
	aL = m.G0
	af = 16
	l = aL - af
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l1 + l2
	o = l + 12
	s = l + 8
	aM = m.G0
	ag = aM - af
	if o != 0 {
		goto m
	}
	q = l1
n:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t == 9 {
		goto d
	}
	if t == 32 {
		goto d
	}
	if t == 0 {
		goto o
	}
	d = ag + 12
	r = q
	h = t
	c = q + 65535
p:
	if h != 45 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	ai = r + 1
	if ai == c {
		n = d
		goto a
	}
	K = ai
	al = 8
	am = 368547758
	an = 92233720
r:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	L = aN
	x = K
	ao = al
	N = am
	y = an
s:
	if L&255 != 48 {
		goto t
	}
	O = x
u:
	z = O + 1
	if z != c {
		goto v
	}
	ac = 0
	aC = c
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aC
	if h == 45 {
		goto x
	}
	aK = base.I64_extend_i32_u(ac)
y:
	g = aK
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = g
	aU = *I(p.Add(a, v(u(l))+12))
	F = aU - l1
	*I(p.Add(a, v(u(l0))+80)) = F
	if g < 0 {
		ad = F
		goto e
	}
	aV = i(*B(p.Add(a, v(u(l0))+107)))
	if aV&1 != 0 {
		ad = F
		goto e
	}
	aD = F + 1
	*I(p.Add(a, v(u(l0))+80)) = aD
	ad = aD
e:
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, l0+56, l1, ad, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	aY = 1
	*B(p.Add(a, v(u(l0))+103)) = b(aY)
	m.G0 = l + 16
	return
f:
	ac = aA
	aC = aB
	goto w
c:
	*I(p.Add(a, u(s))) = 34
	if h == 45 {
		goto A
	}
	aJ = -1
B:
	g = aJ
	goto b
g:
	g = aI
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 33
	aI = 0
	goto g
m:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if l1 == G {
		n = o
		goto a
	}
	w = l1
C:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if H == 32 {
		goto D
	}
	if H != 9 {
		d = o
		r = w
		h = H
		c = G
		goto p
	}
D:
	ah = w + 1
	if ah != G {
		w = ah
		goto C
	}
	n = o
	goto a
o:
	n = ag + 12
	goto a
d:
	q = q + 1
	goto n
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aj != 43 {
		L = aj
		x = r
		ao = 15
		N = 737095516
		y = 184467440
		goto s
	}
	ak = r + 1
	if ak == c {
		n = d
		goto a
	}
	K = ak
	al = 15
	am = 737095516
	an = 184467440
	goto r
h:
	if u(c) < u(Q) {
		goto E
	}
	R = Q
F:
	if A == R {
		e = P
		f = A
		goto G
	}
	S = P
	C = A
H:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aq = (aP + -48) & 255
	if 9 < u(aq) {
		aA = S
		aB = C
		goto f
	}
	ar = S*10 + aq
	T = C + 1
	if T != R {
		S = ar
		C = T
		goto H
	}
	e = ar
	f = T
G:
	if f == c {
		aA = e
		aB = f
		goto f
	}
	as = f + 9
	if u(c) < u(as) {
		goto I
	}
	V = as
J:
	at = 0
	W = at
	X = at
K:
	au = f + W
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	av = (aQ + -48) & 255
	if 9 < u(av) {
		Y = au
		aw = X
		goto L
	}
	k = X*10 + av
	D = W + 1
	E = f + D
	if E != V {
		W = D
		X = k
		goto K
	}
	if V != c {
		goto M
	}
	if D == 9 {
		goto i
	}
	Y = E
	aw = k
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Y
	aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u((Y-f)<<2)), 14720672, 4))))
	aE = aZ*base.I64_extend_i32_u(e) + base.I64_extend_i32_u(aw)
	if h == 45 {
		goto N
	}
	aF = aE
O:
	g = aF
	goto b
t:
	ap = L + -48
	if 9 < u(ap&255) {
		n = d
		goto a
	}
	P = ap & 255
	Q = x + 9
	A = x + 1
	goto h
P:
	P = 0
	Q = O + 10
	A = z
	goto h
v:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aO == 48 {
		O = z
		goto u
	}
	goto P
E:
	R = c
	goto F
I:
	V = c
	goto J
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aa
	ae = base.I64_extend_i32_u(k)*10 + base.I64_extend_i32_u(e)*10000000000 + base.I64_extend_i32_u(Z)&255
	if h != 45 {
		aI = ae
		goto g
	}
	if 9223372036854775808 < v(ae) {
		goto c
	}
	g = 0 - ae
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	aG = base.I64_extend_i32_u(e)*1000000000 + base.I64_extend_i32_u(k)
	if h == 45 {
		goto Q
	}
	aH = aG
R:
	g = aH
	goto b
M:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Z = aR + -48
	if 9 < u(Z&255) {
		goto i
	}
	ax = f + D
	aa = ax + 1
	if aa == c {
		goto j
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	ay = aS + -48
	if 9 < u(ay&255) {
		goto j
	}
	ab = ax + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ab
	if ab == c {
		goto S
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if u((aT+-48)&255) < 10 {
		goto c
	}
	if u(e) <= u(y) {
		goto k
	}
	goto c
N:
	aF = 0 - aE
	goto O
k:
	az = ay + Z*10
	if e != y {
		goto l
	}
	if u(N) < u(k) {
		goto c
	}
	if k != N {
		goto l
	}
	if u(ao) < u(az&255) {
		goto c
	}
l:
	g = base.I64_extend_i32_u(k)*100 + base.I64_extend_i32_u(e)*100000000000 + base.I64_extend_i32_u(az)&255
	goto b
S:
	if u(y) < u(e) {
		goto c
	}
	goto k
Q:
	aH = 0 - aG
	goto R
A:
	aJ = j(-9223372036854775807 - 1)
	goto B
x:
	aK = base.I64_extend_i32_s(0 - ac)
	goto y
z:
	return
}
func Fn13170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, O, ar, as i
	var o, at, au, av, q, aw, r, s, ax, ay, az, P, Q, R, h, j i
	var S, T, D, aA, d, aB, t, b, E, F, aC, e, aD, w, G, c i
	var H, f, U, aE, J, g, V, aF, x, K, aG, W, X, k, Y, l i
	var Z, y, z, A, n, aH, aa, ab, aI, L, ac, aJ, ad, ae, C i
	N = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 116, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if ah != al {
		C = N
		goto b
	}
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 196, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		C = N
		goto b
	}
	O = 0
	ar = *I(p.Add(a, u(l1)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 152, 4)))
	o = m.T0[as].(func(*base.Module, i, i) i)(m, l1, O)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if au != av {
		C = O
		goto b
	}
	q = l0 + 120
	aw = *I(p.Add(a, v(u(o))+4))
	r = 8
	s = 9
	ax = base.I32_div_s(aw+r, s)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	az = base.I32_div_s(ay+r, s)
	P = *I(p.Add(a, u(o)))
	Q = base.I32_div_s(P+r, s)
	R = 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	S = *I(p.Add(a, u(q)))
	T = base.I32_div_s(S+r, s)
	D = j + T<<(uint(R)%32)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if aA != 0 {
		b = j
		E = T
		goto h
	}
	if S < 1 {
		t = j
		goto d
	}
	d = j + 4
i:
	if u(D) <= u(d) {
		t = d
		goto d
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aB == 0 {
		d = d + 4
		goto i
	}
	t = d
d:
	b = t
	E = (D - t) >> 2
h:
	F = h + Q<<(uint(R)%32)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aC != 0 {
		G = Q
		c = h
		goto j
	}
	if P < 1 {
		w = h
		goto e
	}
	e = h + 4
k:
	if u(F) <= u(e) {
		w = e
		goto e
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aD == 0 {
		e = e + 4
		goto k
	}
	w = e
e:
	G = (F - w) >> 2
	c = w
j:
	if G <= E {
		goto l
	}
	L = 1
f:
	ac = L
m:
	aJ = i(*B(p.Add(a, v(u(q))+12)))
	if aJ == ac {
		goto n
	}
	ad = -1
o:
	ae = ad
p:
	C = base.B2i32(ae == 0)
b:
	return C
a:
	return 0
l:
	if G != E {
		goto g
	}
	H = az<<2 + -4
q:
	f = D + H
	U = base.B2i32(u(f) < u(b))
	if u(f) < u(b) {
		goto r
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aE == 0 {
		H = H + -4
		goto q
	}
r:
	J = ax<<2 + -4
s:
	g = F + J
	V = base.B2i32(u(g) < u(c))
	if u(g) < u(c) {
		goto t
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aF == 0 {
		J = J + -4
		goto s
	}
t:
	if u(b) <= u(f) {
		goto u
	}
	y = b
	z = c
	A = U
	n = V
c:
	if A != 0 {
		goto v
	}
	if n != 0 {
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aa = y
	ab = aH
w:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	L = base.B2i32(aI < ab)
	goto f
g:
	ac = 0
	goto m
v:
	if n != 0 {
		goto x
	}
	L = 1
	goto f
u:
	if u(g) < u(c) {
		y = b
		z = c
		A = U
		n = V
		goto c
	}
	x = b
	K = c
y:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aG != W {
		aa = x
		ab = W
		goto w
	}
	X = 4
	k = K + X
	Y = base.B2i32(u(g) < u(k))
	l = x + X
	Z = base.B2i32(u(f) < u(l))
	if u(f) < u(l) {
		y = l
		z = k
		A = Z
		n = Y
		goto c
	}
	if u(k) <= u(g) {
		x = l
		K = k
		goto y
	}
	y = l
	z = k
	A = Z
	n = Y
	goto c
x:
	ae = 0
	goto p
n:
	ad = 1
	goto o
}
func Fn13427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, j, k, l, n, o, q, r, s, t, b i
	var w d
	_ = s
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if e != 0 {
		goto d
	}
	c = 0
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 672, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		b = c
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+106)))
	if k&1 == 0 {
		goto c
	}
	b = c
a:
	return b
c:
	n = i(*B(p.Add(a, v(u(l0))+104)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1752, 4)))
	s = Fn28754(m, l1, w, n, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = l1
	goto a
d:
	l = i(*B(p.Add(a, v(u(l0))+106)))
	if l != 0 {
		b = 0
		goto a
	}
	goto c
b:
	return 0
}
func Fn13799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, b, f, g, j, k, l, n, o, q, r, s i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	e = *I(p.Add(a, v(u(l0))+28))
	if l1 != 0 {
		goto b
	}
	c = e
c:
	if l1 != 0 {
		goto d
	}
	b = d
e:
	f = *I(p.Add(a, v(u(l0))+20))
	m.T0[f].(func(*base.Module, i, i, i))(m, l0, c, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if j != 1 {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if k&1 == 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if l != 1 {
		goto g
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if n&1 != 0 {
		goto a
	}
g:
	o = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 2))) = h(o)
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = s
a:
	return
b:
	c = d
	goto c
d:
	b = e
	goto e
f:
	return
}
func Fn13832(m *base.Module, l0 int32) {
	a := m.M
	var s, d, t, e j
	var f, g, w, h, c, k, l, x, y, z, A, n, o, q, r i
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	f = base.B2i32(s == 0)
	g = *I(p.Add(a, v(u(l0))+100))
	if g == 0 {
		q = f
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+96))
	h = f
	c = w
	k = g << 2
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	n = h | z
	o = k + -4
	if o != 0 {
		h = n
		c = c + 4
		k = o
		goto b
	}
	q = n
a:
	r = q & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))) = b(r)
	if r == 0 {
		goto d
	}
	d = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8))) = d
	e = d
e:
	*J(p.Add(a, v(u(l0))+240)) = e
	return
c:
	return
d:
	t = *J(p.Add(a, v(u(l0))+240))
	e = t + 1
	goto e
}
func Fn13844(m *base.Module, l0 int32) {
	a := m.M
	var s, j, t, w, x, y, z, A, C, d, k, l, n, f, o, D i
	var c, q, E, e, F, G, g, r, H, h i
	_ = w
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if s != 1 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if j == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	w = Fn13846(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+168))
	Fn27324(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+168))
	Fn27325(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+160))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if k == 0 {
		goto a
	}
	l = 0
	n = k
	f = l
	o = l
c:
	D = *I(p.Add(a, v(u(d))+4))
	c = D + f
	q = c + 16
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if E != 1 {
		g = n
		goto d
	}
	e = 0
	*B(p.Add(a, u(q))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = e
	*I(p.Add(a, u(c))) = e
	G = *I(p.Add(a, v(u(d))+8))
	g = G
d:
	r = o + 1
	if u(r) < u(g) {
		n = g
		f = f + 36
		o = r
		goto c
	}
	*I(p.Add(a, v(u(d))+8)) = 0
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if H == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+132)) = 0
e:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = h
	*I(p.Add(a, v(u(l0))+160)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = h
	return
b:
	return
}
func Fn13937(m *base.Module, l0 int32) {
	a := m.M
	var c, b, g, h, d, e, j, n, o, q, r, k, s, f, l, t i
	_ = q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b == g {
		f = b
		l = c
		goto b
	}
	h = g
c:
	d = h + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = 0
	*I(p.Add(a, u(d))) = j
	if e == j {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	if d != b {
		h = d
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f = s
	l = k
b:
	*I(p.Add(a, v(u(c))+4)) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn9018(m, f, t-f)
	a = m.M
a:
	return
e:
	return
}
func Fn14525(m *base.Module, l0 int32) {
	a := m.M
	var e, c, g, h, j, k, d, f, l, n, o, q, b, r i
	_, _ = j, o
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+92)) = e
	if c == e {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(l0))+88))
	f = 0
	*I(p.Add(a, v(u(l0))+88)) = f
	if d == f {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	b = *I(p.Add(a, v(u(l0))+68))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+72)) = b
	r = *I(p.Add(a, v(u(l0))+76))
	Fn9018(m, b, r-b)
	a = m.M
d:
	Fn9018(m, l0, 104)
	a = m.M
	return
a:
	return
}
func Fn14567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, j, c, e, k, f, l, g, n, o i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if h != 0 {
		goto a
	}
	b = l0 + 160
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if d == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l2))+4))
	c = j
	e = d << 2
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 220, 4)))
	if f == 0 {
		goto d
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 493, 1))))
	if l != 0 {
		goto e
	}
d:
	g = e + -4
	if g != 0 {
		c = c + 4
		e = g
		goto c
	}
b:
	if l3 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 3
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 2
	return
a:
	return
f:
	n = Fn14568(m, l1, b, l0+12, l0+164)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, v(u(l0))+48)) = n
		goto a
	}
	return
}
func Fn14570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, g, h, j, f, k, l, b, n, o, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	e = i(*B(p.Add(a, v(u(l0))+168)))
	if e != 0 {
		goto b
	}
	if !(0 < d) {
		g = *I(p.Add(a, u(l0)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
		h = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = h
		return
	}
b:
	if d < 1 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = j
a:
	if e == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	c = n + 4
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c + b
	return
c:
	f = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+48))
	if k != 0 {
		b = f
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+8))
	b = f - l
	goto a
d:
	o = *I(p.Add(a, v(u(l0))+16))
	c = o
	goto e
}
func Fn14681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, r, n, s, t, w, x, y, g, z, c, A, C, D, o i
	var h, j, l, E, F, G, H, J, K, e, f i
	d = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6049, 1))))
	if q != 0 {
		c = d
		goto a
	}
	r = i(*B(p.Add(a, v(u(l1))+v(k[5]))))
	if r != 0 {
		c = d
		goto a
	}
	n = 1
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if s != n {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if t != 1 {
		goto e
	}
	w = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711089, 1))))
	if x&1 == w {
		goto b
	}
e:
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if y == 1 {
		goto b
	}
	g = i(*B(p.Add(a, v(u(l1))+v(k[6]))))
	if l2 != 0 {
		c = g
		goto a
	}
	if g&1 != 0 {
		goto d
	}
	c = g
a:
	if c&1 == 0 {
		e = d
		f = d
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	if A != 64 {
		o = 1
		goto f
	}
	C = *I(p.Add(a, v(u(l1))+1184))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 14180, 4)))
	o = base.B2i32(D == 0)
f:
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6544, 4)))
	l = o & (base.B2i32(h < j) | base.B2i32(j == -2))
	if j < 1 {
		e = h
		f = l
		goto c
	}
	E = *I(p.Add(a, v(u(l1))+v(k[7])))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 204, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 4)))
	if F|G&4 != 0 {
		e = h
		f = l
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	J = Fn44993(m, H, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	e = J
	f = l
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(f)
	*I(p.Add(a, u(l0))) = e
	return
d:
	z = i(*B(p.Add(a, v(u(l1))+1442)))
	c = base.B2i32(z&24 == 0)
	goto a
b:
	if l2 != 0 {
		c = n
		goto a
	}
	goto d
g:
	return
}
func Fn14745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, f, n, c, g, o, q, d, e, r, s, t, h, j, k i
	_ = s
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 252, 4)))
	if b == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto a
	}
	n = m.G1
	c = b
	g = f
e:
	o = Fn28105(m, l1, l2, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+496)), 0, 4)))
	if d == 44 {
		goto c
	}
	if d == 0 {
		goto d
	}
	if u(c) < u(b) {
		goto d
	}
	e = c
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = Fn28105(m, l2, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = e + -4
	if u(b) <= u(h) {
		e = h
		goto f
	}
d:
	return d
a:
	return 0
c:
	j = c + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if k != 0 {
		c = j
		g = k
		goto e
	}
	goto a
b:
	return 0
}
func Fn14804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, q, r, e, s, f, t, g, w, x, h, y, j, k, c i
	var d, l, z i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 176, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 1))) = b(base.B2i32(o != 0))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 208, 4)))
	e = m.T0[r].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		c = e
		d = 2
		goto b
	}
	f = 0
	t = i(*B(p.Add(a, v(u(l0))+464)))
	if t != 1 {
		c = f
		d = f
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	x = *I(p.Add(a, v(u(l0))+276))
	h = Fn28181(m, w, g, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*B(p.Add(a, v(u(l0))+464)) = b(j)
	if h != 0 {
		goto c
	}
	k = j
d:
	c = h
	d = k
b:
	l = *I(p.Add(a, v(u(l0))+8))
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1690, 1))) = b(z)
	*B(p.Add(a, v(u(l))+1689)) = b(d)
	return c
a:
	return 0
c:
	k = 2
	goto d
}
func Fn14824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var e, a, c, f, g, h, k, l, d, n, o i
	var q j
	_ = k
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	c = Fn14825(m, a+12, l0, l1, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.T0[l3].(func(*base.Module, i, i))(m, c, l4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	d = *I(p.Add(b, v(u(a))+12))
	if d == 0 {
		goto d
	}
	Fn23913(m, d)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	m.G0 = a + 16
	return base.B2i32(c == 0)
a:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn14826(m, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
b:
	return 0
e:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, h, k, n, l, e, c, f, o, D, q, E, r, s, j, g i
	var t, w, d, F, G, x, H, K, y, L, N, z, A i
	C = m.G0
	h = C - 16
	m.G0 = h
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	j = k
	g = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t != 0 {
		z = t
		A = 0
		goto d
	}
	w = 1
	d = Fn14968(m, l1+8, w, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	base.MemoryCopy(m, d+16, G, i(140))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = x
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = H
	*I(p.Add(a, u(g))) = d
	K = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if y == x {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	L = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, L, d)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l1))+12)) = N + 1
	z = d
	A = w
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(A)
	*I(p.Add(a, u(l0))) = z
	m.G0 = h + 16
	return
c:
	e = k
	f = n
	l = e
	c = f
b:
	o = c + 16
	D = Fn28424(m, l2, o)
	a = m.M
	if D == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		e = c
		f = q
		l = e
		c = f
		goto b
	}
	j = c
	g = c
	goto a
h:
	j = c
	g = r
	goto a
g:
	E = Fn28424(m, o, l2)
	a = m.M
	if E == 0 {
		j = c
		g = l
		goto a
	}
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if s != 0 {
		e = r
		f = s
		l = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn14875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, j, d, e, k, l, n, o, q, r, c, s, t, w i
	var x, f i
	_ = w
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 476, 4)))
	b = m.T0[h].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = d
	if b != 0 {
		goto b
	}
	e = 2
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = e
	if b != 0 {
		f = b
		goto d
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 248, 4)))
	m.T0[l].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+36))
	q = Fn14705(m, l0, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(l0))+260)) = c
	*I(p.Add(a, v(u(l0))+288)) = c
	*I(p.Add(a, v(u(l0))+220)) = c
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 480, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = q
d:
	return f
a:
	return 0
b:
	e = d
	goto c
}
func Fn15327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, e, g, k, l, n, o, f, h, q, r, s, t, C, D, w i
	var x, c, E, y, z, j, d, F, G, H i
	_, _ = E, F
	A = base.I32_div_s(l2+-2, i(2))
	e = l0
	g = 0
b:
	k = 1
	l = g << (uint(k) % 32)
	n = l | k
	o = 40
	f = e + g*o
	h = f + o
	q = l + 2
	if q < l2 {
		goto c
	}
	j = n
	d = h
d:
	F = Fn15324(m, e, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))) = b(H)
	if j <= A {
		e = d
		g = j
		goto b
	}
	return d
c:
	r = f + 80
	s = f + 64
	t = f + 104
	C = Fn15126(m, s, t)
	a = m.M
	if 0 <= base.I32_extend8_s(C) {
		goto f
	}
	c = 255
a:
	E = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	y = h
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	z = n
j:
	j = z
	d = y
	goto d
f:
	D = Fn15126(m, t, s)
	a = m.M
	if !(0 <= base.I32_extend8_s(D)) {
		c = 1
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	c = base.B2i32(u(x) < u(w)) - base.B2i32(u(w) < u(x))
	goto a
g:
	y = r
	goto h
i:
	z = q
	goto j
e:
	return 0
}
func Fn15637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, d, h, c, e, j, k, l, n, o i
	_ = n
	if l1 != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if g != 1 {
		goto c
	}
	d = 0
	*I(p.Add(a, v(u(l0))+32)) = d
	*B(p.Add(a, v(u(l0))+36)) = b(d)
	h = *I(p.Add(a, v(u(l0))+20))
	Fn9058(m, h)
	a = m.M
c:
	c = 0
	*B(p.Add(a, v(u(l0))+36)) = b(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	*I(p.Add(a, v(u(l0))+20)) = 9359917
	*I(p.Add(a, v(u(l0))+28)) = f
	return
b:
	e = l0 + 20
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l1 == j {
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if k == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = Fn28756(m, e, l1, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
a:
	return
d:
	return
}
func Fn15667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, g, h, e, j, b, k, l i
	f = m.G0
	c = f - 1200
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 4)))
	j = Fn9478(m, e)
	a = m.M
	b = Fn12388(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 480, 4))) = h
	*I(p.Add(a, v(u(b))+12)) = g
	*I(p.Add(a, v(u(b))+100)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 484, 4))) = j
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+452)) = -2147483648
	k = Fn15666(m, l0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = c + 1200
	return k ^ 1
}
func Fn15850(m *base.Module) {
	a := m.M
	var c, d, q, e, f, r, g, h, s, t, j, l, n, w, b, o i
	_ = t
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	*I(p.Add(a, k[8])) = c
	if d == c {
		goto b
	}
	Fn15739(m, 17822424, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17822432, 4)))
	*I(p.Add(a, k[9])) = e
	if f == e {
		goto c
	}
	Fn15741(m, 17822432, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17822436, 4)))
	*I(p.Add(a, k[10])) = g
	if h == g {
		goto d
	}
	Fn15741(m, 17822436, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = 17822332
	j = *I(p.Add(a, base.MemoryEA(m, 17822332, 0, 4)))
	if j == 0 {
		goto e
	}
	l = 0
	*I(p.Add(a, k[11])) = l
	*I(p.Add(a, base.MemoryEA(m, 17822332, 24, 4))) = l
	n = 18399584
	*I(p.Add(a, k[12])) = n
	*I(p.Add(a, k[13])) = n
	w = *I(p.Add(a, k[14]))
	*I(p.Add(a, k[15])) = w
	b = j
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, b)
	a = m.M
	if o != 0 {
		b = o
		goto f
	}
e:
	return
a:
	return
}
func Fn15878(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, y, l, z, n, b, A, B, C, D, E, g, o, F, q i
	var G, r, c, H, J, K, L, N, s, d, O, P, Q, R, T, t i
	var h, U, V, w, e, W, X, Y, Z, aa, x, f, ab, ac, ad, ae i
	var af i
	j = l0 + 116
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
	} else {
		y = Fn15674(m, k)
		a = m.M
		Fn9018(m, y, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(j))+4)) = 0
	l = *I(p.Add(a, v(u(j))+4))
	if l == 0 {
	} else {
		z = Fn15674(m, l)
		a = m.M
		Fn9018(m, z, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(j))+4)) = 0
	n = l0 + 104
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if b == 0 {
	} else {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn15220(m, n, A)
		a = m.M
		B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn15220(m, n, B)
		a = m.M
		C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < C {
		} else {
			D = *I(p.Add(a, v(u(b))+16))
			E = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, D, E&2147483647)
			a = m.M
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	g = l0 + 84
	o = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn15409(m, g, F)
	a = m.M
	q = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = o
	if q == o {
	} else {
		G = *I(p.Add(a, v(u(g))+4))
		Fn9018(m, q, G<<2)
		a = m.M
	}
	r = l0 + 72
	c = *I(p.Add(a, v(u(l0))+76))
	if c == 0 {
	} else {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn15122(m, r, H)
		a = m.M
		J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn15122(m, r, J)
		a = m.M
		K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < K {
		} else {
			L = *I(p.Add(a, v(u(c))+16))
			N = *I(p.Add(a, v(u(c))+24))
			Fn9018(m, L, N&2147483647)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	s = l0 + 60
	d = *I(p.Add(a, v(u(l0))+64))
	if d == 0 {
	} else {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn15122(m, s, O)
		a = m.M
		P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn15122(m, s, P)
		a = m.M
		Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < Q {
		} else {
			R = *I(p.Add(a, v(u(d))+16))
			T = *I(p.Add(a, v(u(d))+24))
			Fn9018(m, R, T&2147483647)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	t = l0 + 44
	h = *I(p.Add(a, v(u(l0))+48))
	if h == 0 {
	} else {
		U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		Fn15222(m, t, U)
		a = m.M
		V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		Fn15222(m, t, V)
		a = m.M
		Fn15335(m, h+16)
		a = m.M
		Fn9018(m, h, 48)
		a = m.M
	}
	w = l0 + 28
	e = *I(p.Add(a, v(u(l0))+32))
	if e == 0 {
	} else {
		W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn15122(m, w, W)
		a = m.M
		X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn15122(m, w, X)
		a = m.M
		Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
		if -1 < Y {
		} else {
			Z = *I(p.Add(a, v(u(e))+16))
			aa = *I(p.Add(a, v(u(e))+24))
			Fn9018(m, Z, aa&2147483647)
			a = m.M
		}
		Fn9018(m, e, 32)
		a = m.M
	}
	x = l0 + 16
	f = *I(p.Add(a, v(u(l0))+20))
	if f == 0 {
	} else {
		ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn15122(m, x, ab)
		a = m.M
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn15122(m, x, ac)
		a = m.M
		ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
		if -1 < ad {
		} else {
			ae = *I(p.Add(a, v(u(f))+16))
			af = *I(p.Add(a, v(u(f))+24))
			Fn9018(m, ae, af&2147483647)
			a = m.M
		}
		Fn9018(m, f, 32)
		a = m.M
	}
	return l0
}
func Fn15887(m *base.Module, l0 int32) int32 {
	c := m.M
	var h, k, a, e, l, n, o, q, r, f, g, s, d, t, w i
	var x j
	_, _ = q, t
	h = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))) = b(h)
	e = 1
	*I(p.Add(c, v(u(a))+8)) = e
	*I(p.Add(c, v(u(a))+4)) = l0
	l = Fn15792(m, a+4, 0)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		d = e
		goto a
	}
	f = 0
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17822376, 4)))
	if g == f {
		d = f
		goto a
	}
	s = *I(p.Add(c, base.MemoryEA(m, v(u(g)), 20, 4)))
	d = base.B2i32(s != 0)
a:
	t = Fn15793(m, a+4)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.G0 = a + 16
	return d
c:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = Fn15793(m, a+4)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn16053(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, l, n, o, c, d, q, r, s, t, w, x, y i
	var z, e, f j
	_, _ = r, x
	g = 0
	z = *J(p.Add(a, base.MemoryEA(m, 0, 14770120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = z
	b = *I(p.Add(a, v(u(l0))+v(k[16])))
	if b == g {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(n))
b:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = c
	d = *I(p.Add(a, v(u(l0))+1160))
	if d == c {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+1156))
	e = 0
	r = Fn16039(m, 17823484, l0, q, d, 0, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
c:
	t = *I(p.Add(a, v(u(l0))+1032))
	w = *I(p.Add(a, v(u(l0))+1036))
	f = 0
	x = Fn16039(m, 17823484, l0, t, w, 0, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
}
func Fn16376(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, h, j, e, k, l, n, o, q, r, f, s, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = b + -245
	if 10 < u(c) {
		goto b
	}
	d = i(1) << (uint(c) % 32)
	if d&2033 != 0 {
		goto c
	}
	if d&12 == 0 {
		goto b
	}
	g = Fn16375(m, l0, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
c:
	s = Fn16374(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
b:
	switch b + -15 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	q = Fn16375(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
e:
	return f
a:
	return 0
d:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	e = Fn16375(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		f = e
		goto e
	}
	l = Fn16374(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return e + base.B2i32(l&7 != 0)
}
func Fn16481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, g, c, d, h, j, k, e i
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l4
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, u(l0))) = 9976628
	*I(p.Add(a, v(u(l0))+4)) = l1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = *I(p.Add(a, v(u(b))+4))
	d = (l5 + 7) & -8
	if u(g-c) < u(d) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = c + d
	e = c
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l5
	*I(p.Add(a, v(u(l0))+20)) = e
	return l0
a:
	h = Fn52150(m, b, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn16682(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, k i
	var c, l, d, n, o, q j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	b = *I(p.Add(a, v(u(l0))+188))
	if e == b {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l0))+108)))
	if f&1 == 0 {
		d = 4611686018427387904
		goto b
	}
a:
	c = -1
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 456, 4))))
	d = c<<(uint(l)%64) ^ c
b:
	n = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = n | d
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	o = m.T0[h].(func(*base.Module, i) j)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if o&-2305843009213693953 != 0 {
		goto d
	}
	q = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = q | j(-9223372036854775807-1)
d:
	return
c:
	return
}
func Fn16802(m *base.Module, l0 int32) int64 {
	a := m.M
	var aJ, l, aK, aL, aM, aN, aO, F, aP, n, aQ, o, s, aR, af, q i
	var t, G, w, H, ag, c, r, f, b, ah, ai, aj, K, ak, al, am i
	var aS, L, x, an, N, y, O, z, aT, ao, P, Q, A, R, S, C i
	var aU, ap, aq, T, d, e, ar, V, as, W, X, at, aV, au, g, D i
	var E, Y, av, aW, Z, aw, aa, aX, ax, ab, aY, ay, k, az, aA, ac i
	var aB i
	var aZ, a0, aC, aD, aE, aF, ad, aG, aH, aI, h, ae j
	aJ = m.G0
	l = aJ - 16
	m.G0 = l
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if aK != 2 {
		goto m
	}
	aL = *I(p.Add(a, v(u(l0))+116))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	ae = aZ
d:
	m.G0 = l + 16
	return ae
m:
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 144, 4)))
	F = m.T0[aO].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto n
	}
	if F == 0 {
		ae = 0
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = n + aQ
	o = l + 8
	s = l + 12
	aR = m.G0
	af = aR - 16
	if o != 0 {
		goto o
	}
	q = n
p:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if t == 9 {
		goto e
	}
	if t == 32 {
		goto e
	}
	if t == 0 {
		goto q
	}
	c = af + 12
	r = q
	f = t
	b = q + 65535
r:
	if f != 45 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = -1
	ah = r + 1
	if ah == b {
		k = c
		goto a
	}
	K = ah
	ak = 8
	al = 368547758
	am = 92233720
t:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	L = aS
	x = K
	an = ak
	N = al
	y = am
u:
	if L&255 != 48 {
		goto v
	}
	O = x
w:
	z = O + 1
	if z != b {
		goto x
	}
	ac = 0
	aB = b
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aB
	if f == 45 {
		goto z
	}
	aI = base.I64_extend_i32_u(ac)
A:
	h = aI
b:
	ae = h
	goto d
n:
	return 0
f:
	ac = az
	aB = aA
	goto y
c:
	*I(p.Add(a, u(s))) = 34
	if f == 45 {
		goto B
	}
	aH = -1
C:
	h = aH
	goto b
g:
	h = aG
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 33
	aG = 0
	goto g
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n == G {
		k = o
		goto a
	}
	w = n
D:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if H == 32 {
		goto E
	}
	if H != 9 {
		c = o
		r = w
		f = H
		b = G
		goto r
	}
E:
	ag = w + 1
	if ag != G {
		w = ag
		goto D
	}
	k = o
	goto a
q:
	k = af + 12
	goto a
e:
	q = q + 1
	goto p
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 0
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ai != 43 {
		L = ai
		x = r
		an = 15
		N = 737095516
		y = 184467440
		goto u
	}
	aj = r + 1
	if aj == b {
		k = c
		goto a
	}
	K = aj
	ak = 15
	al = 737095516
	am = 184467440
	goto t
h:
	if u(b) < u(Q) {
		goto F
	}
	R = Q
G:
	if A == R {
		d = P
		e = A
		goto H
	}
	S = P
	C = A
I:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ap = (aU + -48) & 255
	if 9 < u(ap) {
		az = S
		aA = C
		goto f
	}
	aq = S*10 + ap
	T = C + 1
	if T != R {
		S = aq
		C = T
		goto I
	}
	d = aq
	e = T
H:
	if e == b {
		az = d
		aA = e
		goto f
	}
	ar = e + 9
	if u(b) < u(ar) {
		goto J
	}
	V = ar
K:
	as = 0
	W = as
	X = as
L:
	at = e + W
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	au = (aV + -48) & 255
	if 9 < u(au) {
		Y = at
		av = X
		goto M
	}
	g = X*10 + au
	D = W + 1
	E = e + D
	if E != V {
		W = D
		X = g
		goto L
	}
	if V != b {
		goto N
	}
	if D == 9 {
		goto i
	}
	Y = E
	av = g
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Y
	a0 = j(*U(p.Add(a, base.MemoryEA(m, v(u((Y-e)<<2)), 14720672, 4))))
	aC = a0*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(av)
	if f == 45 {
		goto O
	}
	aD = aC
P:
	h = aD
	goto b
v:
	ao = L + -48
	if 9 < u(ao&255) {
		k = c
		goto a
	}
	P = ao & 255
	Q = x + 9
	A = x + 1
	goto h
Q:
	P = 0
	Q = O + 10
	A = z
	goto h
x:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aT == 48 {
		O = z
		goto w
	}
	goto Q
F:
	R = b
	goto G
J:
	V = b
	goto K
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	ad = base.I64_extend_i32_u(g)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(Z)&255
	if f != 45 {
		aG = ad
		goto g
	}
	if 9223372036854775808 < v(ad) {
		goto c
	}
	h = 0 - ad
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = E
	aE = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(g)
	if f == 45 {
		goto R
	}
	aF = aE
S:
	h = aF
	goto b
N:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	Z = aW + -48
	if 9 < u(Z&255) {
		goto i
	}
	aw = e + D
	aa = aw + 1
	if aa == b {
		goto j
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	ax = aX + -48
	if 9 < u(ax&255) {
		goto j
	}
	ab = aw + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ab
	if ab == b {
		goto T
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if u((aY+-48)&255) < 10 {
		goto c
	}
	if u(d) <= u(y) {
		goto k
	}
	goto c
O:
	aD = 0 - aC
	goto P
k:
	ay = ax + Z*10
	if d != y {
		goto l
	}
	if u(N) < u(g) {
		goto c
	}
	if g != N {
		goto l
	}
	if u(an) < u(ay&255) {
		goto c
	}
l:
	h = base.I64_extend_i32_u(g)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(ay)&255
	goto b
T:
	if u(y) < u(d) {
		goto c
	}
	goto k
R:
	aF = 0 - aE
	goto S
B:
	aH = j(-9223372036854775807 - 1)
	goto C
z:
	aI = base.I64_extend_i32_s(0 - ac)
	goto A
}
func Fn16894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, e, n, f, c, o, g, q, r, s, t, k, w, x, y i
	var z i
	var A j
	l = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 2))) = h(l)
	d = 1
	e = Fn12006(m, l0, l1, 0, d, d, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	A = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(l0))+44)) = A
	g = 52
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = q
	r = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = r
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(s)
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(t)
	k = *I(p.Add(a, u(f)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = y
b:
	return e
a:
	return 0
}
func Fn17631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, d, e j
	var n, o, q, r, f, s, c, g, t, w, k, x i
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if 21 < v(l) {
		goto a
	}
	n = 7173
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(n)
	o = i(*B(p.Add(a, v(u(l1))+8)))
	q = 21 - o
	*B(p.Add(a, v(u(l0))+21)) = b(q)
	c = l0
b:
	e = *J(p.Add(a, v(u(l1))+8))
	if e == 0 {
		k = 0
		goto c
	}
	g = base.I32_wrap_i64(e)
	if g == 0 {
		goto d
	}
	t = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, c, t, g)
d:
	w = *I(p.Add(a, v(u(l1))+8))
	k = w
c:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 1))) = b(x)
	return
a:
	r = 3077
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(r)
	d = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, u(l0))) = d
	f = Fn17632(m, l2, base.I32_wrap_i64(d)+1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, v(u(l0))+16)) = f
		c = f
		goto b
	}
	return
}
func Fn17859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, d, e, j, k i
	c = l3
	if 2147483640 <= u(c) {
		goto b
	}
	if 10 < u(c) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	d = l0
d:
	e = l2 - l1
	if l2 == l1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, e)
a:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(j)
	return
b:
	Fn9654(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c | 7
	g = Fn9012(m, f+1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
		*I(p.Add(a, u(l0))) = g
		*I(p.Add(a, v(u(l0))+4)) = c
		d = g
		goto d
	}
e:
	return
}
func Fn17877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, d, e, j, k i
	c = l3
	if 2147483640 <= u(c) {
		goto b
	}
	if 10 < u(c) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	d = l0
d:
	e = l2 - l1
	if l2 == l1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, e)
a:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(j)
	return
b:
	Fn9654(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c | 7
	g = Fn9012(m, f+1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
		*I(p.Add(a, u(l0))) = g
		*I(p.Add(a, v(u(l0))+4)) = c
		d = g
		goto d
	}
e:
	return
}
func Fn17941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, o, h, j, d, t, q, r, s, k, l, w i
	var n i
	e = 0
	if l2 != 0 {
		goto d
	}
	f = 4
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	if b == c {
		return 1
	}
	if c == 0 {
		n = e
		goto a
	}
	if b == 0 {
		n = e
		goto a
	}
	g = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if o == g {
		k = c
		l = g
		goto b
	}
	h = b + 1
	j = o
	d = c
f:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j&255 == t {
		goto g
	}
	k = d
	l = j
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	n = base.B2i32(l&255 == w)
a:
	return n
d:
	f = e
	goto e
c:
	k = r
	l = g
	goto b
g:
	q = 1
	r = d + q
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s != 0 {
		h = h + q
		j = s
		d = r
		goto f
	}
	goto c
	goto c
}
func Fn18226(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, n, c d
	var o, q, g, r, s, t, f, h, w, x, y, k, l, z, A, C i
	var D, E, F i
	var G j
	e = d(0)
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	G = m.T0[s].(func(*base.Module, i) j)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = base.I32_wrap_i64(G)
	if f == 0 {
		c = e
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	if x != 0 {
		c = e
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(y) <= u(f) {
		c = e
		goto a
	}
	k = f << 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 128, 4)))
	n = m.T0[A].(func(*base.Module, i) d)(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+k)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	c = n
a:
	return c
b:
	return d(0)
}
func Fn18621(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, k, h, l, n, o, q, r, s, t, w, x, d, y i
	var z, e i
	var A j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if l != 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	o = *I(p.Add(a, v(u(c))+16))
	q = Fn14719(m, h, f, g, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, v(u(l0))+36)) = b(s)
	d = q
c:
	if d == 0 {
		goto d
	}
	y = Fn18612(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
b:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 2))))
	w = Fn14724(m, h, f, g, t)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = w
		goto c
	}
a:
	return 0
d:
	e = *I(p.Add(a, v(u(l0))+32))
	if e == 0 {
		goto e
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = A + 1
e:
	return 0
}
func Fn18644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, d, k, e, l, n, o, q, r i
	var s, t, w j
	_ = g
	f = l2
	g = Fn16597(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 344
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = s
	d = 336
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 328, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8))) = w
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17702552, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 1))) = b(f)
	*J(p.Add(a, v(u(l0))+352)) = 0
	e = l0 + 360
	Fn52066(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 8))) = 0
	n = Fn52143(m, 17820760)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn52065(m, e, n, 752877, 65536, 16)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
}
func Fn19131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, d, k, c j
	var r, l, e, s, t, f, w, n, g, x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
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
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = c
	g = 0
	*I(p.Add(a, v(u(l0))+128)) = g
	*J(p.Add(a, v(u(l0))+120)) = c
	*J(p.Add(a, v(u(l0))+112)) = -8589934592
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = g
	*J(p.Add(a, v(u(l0))+180)) = 25769803776
	*J(p.Add(a, v(u(l0))+172)) = 4294967296
	*J(p.Add(a, v(u(l0))+164)) = c
	*I(p.Add(a, u(l0))) = 10112556
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 2))) = h(g)
	x = i(*B(p.Add(a, v(u(l0))+111)))
	y = x | 1
	*B(p.Add(a, v(u(l0))+111)) = b(y)
	return l0
}
func Fn19249(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, l, n, o, e, q, f, r, d, s, g, t, w i
	var x i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 468, 4)))
	e = m.T0[o].(func(*base.Module, i, i, i) i)(m, c, l, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+260)) = f
	*B(p.Add(a, v(u(c))+177)) = b(f)
	*I(p.Add(a, v(u(c))+288)) = 1
a:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(r)
	return 0
c:
	d = 0
	*I(p.Add(a, v(u(c))+260)) = d
	*B(p.Add(a, v(u(c))+177)) = b(d)
	s = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	m.T0[w].(func(*base.Module, i, i, i))(m, g, e, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 1
	}
b:
	return 0
}
func Fn19331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var r, s, t, w, h, x j
	var y, z, A, B, c, e, C, b, d, f, k, g, l, n, o, D i
	var E, q, F, G i
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 328, 8)))
	y = Fn19337(m, l0, l4, r, l7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	if B != 3 {
		goto d
	}
	return 1
a:
	return 0
d:
	if l6 != 0 {
		goto e
	}
	if y^1 == 0 {
		return 0
	}
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	if c != 0 {
		goto f
	}
	o = -1625457527
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l2 != 0 {
		goto h
	}
	q = 0
i:
	F = Fn18648(m, D+(E+-1)&o*1120+q, l7, l5, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
f:
	e = *I(p.Add(a, u(l7)))
	C = m.G0
	b = C - 32
	m.G0 = b
	if e == 0 {
		goto b
	}
	if u(c) < 32 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 899339
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 7046029288635756164
	*J(p.Add(a, v(u(b))+8)) = -4417276706811632550
	*J(p.Add(a, u(b))) = 6983438078263062241
	d = e
	f = 0
c:
	k = b + f<<3
	s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(k))) = base.I64_rotl(s*-4417276706812531889+t, j(31)) * -7046029288634856825
	g = d + 8
	l = f + 1
	if l != 4 {
		d = g
		f = l
		goto c
	}
	if u(g) < u(e+c+-31) {
		d = g
		f = 0
		goto c
	}
	w = Fn60661(m, b)
	a = m.M
	n = d + 8
	h = w
j:
	x = Fn60662(m, h+base.I64_extend_i32_u(c), n, c)
	a = m.M
	m.G0 = b + 32
	o = base.I32_wrap_i64(x)
	goto g
b:
	n = e
	h = 2870177450013499600
	goto j
h:
	q = 560
	goto i
}
func Fn19390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, c, g j
	var r, k, d, s, t, e, w, l, f, x, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	r = 12
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	t = 256
	*H(p.Add(a, v(u(l0))+96)) = h(t)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		l = e
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 0
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*B(p.Add(a, v(u(l0))+132)) = b(f)
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	x = 31
	*B(p.Add(a, v(u(l0))+104)) = b(x)
	if l3 != 0 {
		n = 5
	} else {
		n = 4
	}
	*B(p.Add(a, v(u(l0))+98)) = b(n)
	*I(p.Add(a, u(l0))) = 9913568
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = 0
	return l0
}
func Fn20673(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k, l, n i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto a
	}
	Fn20674(m, l0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = *I(p.Add(a, u(l0)))
	if b == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	if -1 < g {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	Fn9058(m, h)
	a = m.M
c:
	j = *I(p.Add(a, v(u(b))+80))
	if -1 < j {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+84))
	Fn9058(m, k)
	a = m.M
d:
	l = *I(p.Add(a, v(u(b))+8))
	if -1 < l {
		goto e
	}
	n = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, n)
	a = m.M
e:
	Fn9018(m, b, 248)
	a = m.M
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
}
func Fn20691(m *base.Module, l0 int32) {
	a := m.M
	var b, f, n, o, c, d, g, q, e, r, h, j, k, s, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == f {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		c = b
		d = b * 40
		for {
			g = base.I32_div_u_s(c, i(25))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2+g<<2)), 0, 4)))
			e = q + (d - g*1000)
			r = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
			h = 1
			j = i(u(r) >> (uint(h) % 32))
			*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = j
			*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = j
			k = c + h
			if f != k {
				c = k
				d = d + 40
				continue
			}
			break
			break
		}
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = i(u(s) >> 1)
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = l
	return
}
func Fn20920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, e, k, c, l, d i
	var f j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 158
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if v(f) < 4294967296 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 865613
	*I(p.Add(a, u(b))) = 969204
	e = 0
	Fn52178(m, 1690, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = e
a:
	m.G0 = b + 16
	return d
b:
	if f != 0 {
		goto d
	}
	c = 0
	Fn52178(m, 3714, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = c
		goto a
	}
c:
	return 0
d:
	d = l0 + 20
	goto a
}
func Fn20922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, k, l, n, o, q, r, s, e, c i
	var t j
	f = m.G0
	b = f - 16
	m.G0 = b
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn16390(m, g, 20000, b+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	n = Fn10068(m, l, l1, l0+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 20
	r = Fn20923(m, q+96, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	e = *I(p.Add(a, v(u(l1))+52))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	*J(p.Add(a, v(u(e))+136)) = t | 4294967296
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn21415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, e, c, d, g, h, j, f, k i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4300, 4)))
	if 7 < u(a) {
		goto c
	}
	if i(1)<<(uint(a)%32)&209 != 0 {
		goto a
	}
	if a != 5 {
		goto c
	}
	e = 1033
	if l1 == 0 {
		d = e
		goto b
	}
	f = e
f:
	Fn25513(m, l1, l0, l2, f)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
e:
	return
b:
	g = *I(p.Add(b, v(u(l0))+1024))
	h = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 68, 4)))
	Fn25506(m, h, l0, l2, d)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	return
a:
	if a != 0 {
		goto g
	}
	c = 9
h:
	if l1 != 0 {
		f = c
		goto f
	}
	if a == 40 {
		d = c
		goto b
	}
	if a != 5 {
		goto e
	}
	d = c
	goto b
c:
	if u(a+-74) < 2 {
		goto a
	}
	if 1 < u(a+-40) {
		goto e
	}
	goto a
g:
	c = 1033
	goto h
d:
	return
}
func Fn21567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, f, g, y, z, o, A, C, l, n, q, r, s, t, D i
	var E, F, G, K, w, L, x, N, O, P i
	var e j
	_ = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = l3
	*I(p.Add(a, v(u(l0))+144)) = l2
	*I(p.Add(a, v(u(l0))+136)) = 10233016
	*I(p.Add(a, v(u(l0))+140)) = l1
	c = l0 + 152
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = d
	e = 0
	*J(p.Add(a, v(u(c))+20)) = e
	f = 1
	*B(p.Add(a, v(u(c))+12)) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(f)
	*I(p.Add(a, u(c))) = 10222776
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	*I(p.Add(a, v(u(c))+52)) = d
	*J(p.Add(a, v(u(c))+44)) = e
	g = 14814388
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d
	*I(p.Add(a, v(u(c))+56)) = g
	*J(p.Add(a, v(u(c))+68)) = e
	*I(p.Add(a, v(u(c))+36)) = l0 + 184
	*I(p.Add(a, v(u(c))+60)) = l0 + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+228)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+236)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*I(p.Add(a, v(u(c))+96)) = l0 + 244
	*I(p.Add(a, v(u(c))+92)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, v(u(c))+116)) = l0 + 264
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = e
	*B(p.Add(a, v(u(c))+216)) = b(f)
	*B(p.Add(a, v(u(c))+200)) = b(f)
	*B(p.Add(a, v(u(c))+184)) = b(f)
	*B(p.Add(a, v(u(c))+168)) = b(f)
	*B(p.Add(a, v(u(c))+152)) = b(f)
	*I(p.Add(a, v(u(c))+244)) = g
	*I(p.Add(a, v(u(c))+248)) = l0 + 396
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	y = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 408
	*I(p.Add(a, v(u(c))+256)) = g
	*I(p.Add(a, v(u(c))+272)) = g
	*I(p.Add(a, v(u(c))+276)) = l0 + 424
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = g
	*I(p.Add(a, v(u(c))+288)) = l0 + 436
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = e
	*H(p.Add(a, v(u(c))+296)) = h(y)
	z = 10234636
	o = *I(p.Add(a, base.MemoryEA(m, 10234636, 4, 4)))
	*I(p.Add(a, u(l0))) = o
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 10234636, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = C
	l = 0
	for {
		n = l0 + l
		q = n + 4
		*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 14814388
		r = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(n+r)), 0, 4))) = 0
		s = l + r
		if s != 108 {
			l = s
			continue
		}
		break
		break
	}
	t = *I(p.Add(a, k[17]))
	*I(p.Add(a, u(l0))) = t
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 10234636, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 4))) = E
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+-16)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 10234636, 16, 4)))
	*I(p.Add(a, v(u(l0))+120)) = 0
	*J(p.Add(a, v(u(l0))+124)) = 0
	*I(p.Add(a, v(u(l0))+116)) = l0 + 112
	*I(p.Add(a, v(u(l0))+112)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4))) = K
	w = l4 + l5
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	x = 1
	N = i(u(L)>>3) & x
	*B(p.Add(a, v(u(l0))+132)) = b(N)
	*I(p.Add(a, v(u(l0))+136)) = 10234516
	*I(p.Add(a, u(l0))) = 10234360
	*I(p.Add(a, u(c))) = 10234620
	O = i(*B(p.Add(a, u(w))))
	P = i(u(O)>>2) & x
	*B(p.Add(a, v(u(l0))+133)) = b(P)
	return l0
}
func Fn21572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, l, t, e, w, n, o, q, x, y, z, r, A, C i
	var s, D, E, F, G, K i
	var f j
	_ = w
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l1
	*I(p.Add(a, v(u(l0))+32)) = 10235412
	*I(p.Add(a, v(u(l0))+24)) = 10233016
	g = 1
	*I(p.Add(a, v(u(l0))+28)) = g
	c = l0 + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = d
	f = 0
	*J(p.Add(a, v(u(c))+20)) = f
	*B(p.Add(a, v(u(c))+12)) = b(g)
	*B(p.Add(a, v(u(c))+4)) = b(g)
	*I(p.Add(a, u(c))) = 10222776
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	*I(p.Add(a, v(u(c))+52)) = d
	*J(p.Add(a, v(u(c))+44)) = f
	l = 14814388
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d
	*I(p.Add(a, v(u(c))+56)) = l
	*J(p.Add(a, v(u(c))+68)) = f
	*I(p.Add(a, v(u(c))+36)) = l0 + 72
	*I(p.Add(a, v(u(c))+60)) = l0 + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*I(p.Add(a, v(u(c))+96)) = l0 + 132
	*I(p.Add(a, v(u(c))+92)) = l
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+116)) = l0 + 152
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = f
	*B(p.Add(a, v(u(c))+216)) = b(g)
	*B(p.Add(a, v(u(c))+200)) = b(g)
	*B(p.Add(a, v(u(c))+184)) = b(g)
	*B(p.Add(a, v(u(c))+168)) = b(g)
	*B(p.Add(a, v(u(c))+152)) = b(g)
	*I(p.Add(a, v(u(c))+244)) = l
	*I(p.Add(a, v(u(c))+248)) = l0 + 284
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	t = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 296
	*I(p.Add(a, v(u(c))+256)) = l
	*I(p.Add(a, v(u(c))+272)) = l
	*I(p.Add(a, v(u(c))+276)) = l0 + 312
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = l
	*I(p.Add(a, v(u(c))+288)) = l0 + 324
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = f
	*H(p.Add(a, v(u(c))+296)) = h(t)
	*I(p.Add(a, v(u(l0))+24)) = 10241188
	*I(p.Add(a, u(l0))) = 10241088
	e = l0 + 4
	w = 10241040
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 10241040, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	q = -12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 10241040, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 4))) = y
	z = *I(p.Add(a, u(e)))
	r = -16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+r)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 10241040, 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 4))) = C
	s = *I(p.Add(a, k[18]))
	*I(p.Add(a, u(e))) = s
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s+q)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 10241040, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 4))) = E
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+r)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 10241040, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = n
	*I(p.Add(a, v(u(e))+12)) = l0 + 12
	*I(p.Add(a, v(u(e))+8)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 4))) = K
	*I(p.Add(a, v(u(l0))+24)) = 10240912
	*I(p.Add(a, u(l0))) = 10240724
	*I(p.Add(a, u(e))) = 10240784
	*I(p.Add(a, u(c))) = 10241016
	return l0
}
func Fn22089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, l, n, c, f, o, q, g, h, r, s, e i
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = Fn16390(m, k, 20000, d+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 1))) = b(f)
	*I(p.Add(a, v(u(c))+244)) = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(c))+292)) = o
	q = i(*B(p.Add(a, v(u(l0))+20)))
	*B(p.Add(a, v(u(c))+304)) = b(q)
	g = 1
	*B(p.Add(a, v(u(c))+302)) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if h == f {
		goto c
	}
	r = Fn22087(m, l1, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = g
		goto b
	}
c:
	e = 0
b:
	m.G0 = d + 16
	return e
a:
	return 0
}
func Fn22279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+32))
		g = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return l0
}
func Fn22521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, h, j, k, l, n, g, o, q, r, d i
	c = 0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e < c {
		goto d
	}
	if l3&5 != 0 {
		d = c
		goto b
	}
	if e&1 != 0 {
		d = c
		goto b
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if j == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	g = l1 + -1
	if g == 0 {
		goto a
	}
	o = *I(p.Add(a, u(l2)))
	base.MemoryFill(m, o+1, i(0), g)
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = r + l1
	d = 1
b:
	return d
c:
	if l1 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	base.MemoryCopy(m, q, f, l1)
	goto a
}
func Fn22543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, j, b, k, l, n, f, o, g, d, q, r, s, h, e i
	c = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*J(p.Add(a, v(u(b))+4)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, u(b))) = k
	l = Fn22539(m, l0, l1, l2, l3, l4, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = c
		goto b
	}
	f = *I(p.Add(a, v(u(b))+8))
	if f == 0 {
		e = c
		goto b
	}
	o = *I(p.Add(a, v(u(b))+4))
	g = f << 2
	d = o
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = Fn22540(m, l1, l5, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = g + -4
	if h != 0 {
		g = h
		d = d + 4
		goto c
	}
	e = r
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn22708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, d, g, h, k, l i
	var n, c j
	e = l3
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto a
	}
	n = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	d = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4))) = g
b:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = c
	*B(p.Add(a, v(u(l0))+16)) = b(e)
	*I(p.Add(a, v(u(l0))+12)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = c
	*I(p.Add(a, v(u(l0))+36)) = l0 + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = c
	return l0
a:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
	return 0
}
func Fn22874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, h, k, l, e, n, o, q, r, s, t, f i
	var w j
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1872, 4)))
	if d == 0 {
		goto b
	}
	h = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	*I(p.Add(a, v(u(c))+8)) = d
	k = *I(p.Add(a, v(u(l1))+1736))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = w
	e = 1
	n = Fn22872(m, l, l1, c, e, k, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		f = e
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+12))
	s = Fn22865(m, q, r, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+4)) = b(s)
b:
	f = 0
c:
	m.G0 = c + 16
	return f
a:
	return 0
}
func Fn23164(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = d, f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 10274716
	*I(p.Add(a, u(l0))) = 10274676
	*I(p.Add(a, v(u(l0))+12)) = 10275044
	*I(p.Add(a, v(u(l0))+8)) = 10274696
	b = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < b {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+44))
	Fn9058(m, c)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+12)) = 9686480
	d = Fn8423(m, l0+16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = Fn8075(m, l0+64)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		Fn9018(m, l0, 148)
		a = m.M
		return
	}
b:
	return
}
func Fn23174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, f, q, g, r, h, c, j, s, e, t, k, l, n, w i
	o = l1
	d = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 11, 12))))
	if d < 0 {
		goto c
	}
	f = 10
	if d == f {
		c = f
		goto a
	}
	q = (d + 1) & 127
	*B(p.Add(a, v(u(l0))+11)) = b(q)
	k = l0
	l = d
d:
	n = k + l
	w = 0
	*B(p.Add(a, base.MemoryEA32(m, u(n), 1, 2))) = b(w)
	*B(p.Add(a, u(n))) = b(o)
	return
b:
	*I(p.Add(a, v(u(l0))+4)) = e + 1
	t = *I(p.Add(a, u(l0)))
	k = t
	l = e
	goto d
a:
	j = 0
	Fn23176(m, l0, c, 1, c, c, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	e = c
	goto b
c:
	g = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+8))
	h = r&2147483647 + -1
	if g != h {
		e = g
		goto b
	}
	c = h
	goto a
e:
	return
}
func Fn23227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, e, g, c, h, j, k, l, n, o, q, r i
	_ = k
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	f = *I(p.Add(a, v(u(l1))+12))
	e = Fn18598(m, 1496, f, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn25539(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+1024)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10108392
	Fn23228(m, l0+148, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25475(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1084, 4)))
	*I(p.Add(a, v(u(c))+1084)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6384, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 148, 8))) = 12884901889
b:
	return base.B2i32(e == 0)
a:
	return 0
}
func Fn23530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, c, e, f, d, g, h, l, n, a i
	var o j
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = base.I32_wrap_i64(j(v(o)>>9)) & 1073741823
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = e + f
	d = 1
	if l1 == 0 {
		a = d
		goto a
	}
	if u(f) < 4 {
		a = d
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g == 0 {
		a = d
		goto a
	}
	if u(i(u(f+-4)>>4)) < u(g) {
		a = d
		goto a
	}
	if u(g) < u(l1) {
		a = d
		goto a
	}
	h = 4
	*I(p.Add(b, v(u(c))+8)) = e + h + l1<<(uint(h)%32) + -16
	l = Fn23503(m, l2, c+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	a = l
a:
	m.G0 = c + 16
	return a
b:
	return 0
}
func Fn23531(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, e, q, f, g, c, r, h, j, s, k i
	var t, w d
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	e = m.T0[o].(func(*base.Module, i, i) i)(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if e != 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		if f == 0 {
		} else {
			g = f
			c = 12
			for {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				h = r + c
				j = h + -8
				t = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
				w = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				*D(p.Add(a, u(j))) = w
				s = *I(p.Add(a, v(u(l0))+8))
				*D(p.Add(a, base.MemoryEA(m, v(u(s+c)), 0, 8))) = t
				k = g + -1
				if k != 0 {
					g = k
					c = c + 16
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 16
	return base.B2i32(e != 0)
}
func Fn23576(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, e, q, f, g, c, r, h, j, s, k i
	var t, w d
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	e = m.T0[o].(func(*base.Module, i, i) i)(m, l0, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if e != 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		if f == 0 {
		} else {
			g = f
			c = 17
			for {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				h = r + c
				j = h + -8
				t = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
				w = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				*D(p.Add(a, u(j))) = w
				s = *I(p.Add(a, v(u(l0))+8))
				*D(p.Add(a, base.MemoryEA(m, v(u(s+c)), 0, 8))) = t
				k = g + -1
				if k != 0 {
					g = k
					c = c + 21
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 16
	return base.B2i32(e != 0)
}
func Fn23835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, e, j, k, l, f, g, c, b, n, d i
	if l2 == 0 {
		goto d
	}
	Fn23139(m, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	if l3 == 0 {
		goto e
	}
	e = l3
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 224, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4))) = 0
	Fn23918(m, l1, l1+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = e + -1
	if f != 0 {
		e = f
		goto f
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if g == 0 {
		goto b
	}
	c = g
g:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if n != 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
	if b != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = d
	return
a:
	return
b:
	return
c:
	if b != 0 {
		c = b
		goto g
	}
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	goto c
}
func Fn24066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, b j
	var c, d, h, k, l, n, o i
	_ = h
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = e
	c = l0 + 56
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = f
	d = l0 + 64
	g = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = g
	h = Fn24070(m, l1, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 860, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = n
	*I(p.Add(a, v(u(l1))+48)) = l
	b = 0
	*J(p.Add(a, u(d))) = b
	*J(p.Add(a, u(c))) = b
	*J(p.Add(a, v(u(l0))+48)) = b
	o = *I(p.Add(a, v(u(l0))+28))
	if o < 0 {
		*I(p.Add(a, v(u(l0))+36)) = 0
	} else {
		*I(p.Add(a, v(u(l0))+28)) = 0
	}
	*I(p.Add(a, v(u(l0))+68)) = l2 | 1
	return
}
func Fn24283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, q, g, r, s, e, t, k, w, x, y, z, l, A i
	var c, C, D, n, f, E j
	d = 0
	c = 0
	o = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = C
	q = 12
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	r = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(r)
	s = 256
	*H(p.Add(a, v(u(l0))+96)) = h(s)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		k = e
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	*I(p.Add(a, u(l0))) = 9904596
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = f
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, l0+56, base.I32_wrap_i64(f), base.I32_wrap_i64(j(v(f)>>32)), w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		y = i(m.ExcTag)
		E = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = o
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if z != 1 {
		} else {
			l = 0
			*I(p.Add(a, v(u(l0))+36)) = l
			*B(p.Add(a, v(u(l0))+40)) = b(l)
			A = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, A)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(y)
			m.ExcVals[0] = v(E)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn24307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, f, d, g, k i
	var l, e j
	a = Fn12992(m, l0, l1)
	c = m.M
	l = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = l
	f = 1
	*I(p.Add(c, v(u(a))+136)) = f
	*B(p.Add(c, v(u(a))+132)) = b(f)
	*I(p.Add(c, v(u(a))+128)) = f
	d = 0
	*I(p.Add(c, v(u(a))+112)) = d
	*I(p.Add(c, v(u(a))+120)) = l2
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*B(p.Add(c, v(u(a))+198)) = b(f)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l3
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = l
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 216, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 264, 8))) = e
	g = 0
	*B(p.Add(c, v(u(a))+256)) = b(g)
	*B(p.Add(c, v(u(a))+248)) = b(g)
	*I(p.Add(c, v(u(a))+244)) = g
	*I(p.Add(c, v(u(a))+240)) = 15060140
	k = 1
	*I(p.Add(c, v(u(a))+236)) = k
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 288, 1))) = b(k)
	*I(p.Add(c, u(a))) = 9995504
	*J(p.Add(c, base.MemoryEA(m, v(u(a+224)), 0, 8))) = e
	*I(p.Add(c, v(u(a))+232)) = a + 256
	*J(p.Add(c, base.MemoryEA(m, v(u(a+272)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+280)), 0, 8))) = e
	return a
}
func Fn24801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, c, j, k, l, f, n, o, g, q, r, e, s, t, w i
	var b i
	h = m.G0
	d = h - 16
	m.G0 = d
	c = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, j, 20000, d+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == 0 {
		goto d
	}
	n = Fn10178(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = c
		goto b
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == 0 {
		goto e
	}
	q = Fn10178(m, g, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = c
		goto b
	}
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if e == 0 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if s != 0 {
		goto c
	}
	t = Fn10178(m, e, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		b = c
		goto b
	}
c:
	b = 0
b:
	m.G0 = d + 16
	return b
a:
	return 0
}
func Fn25214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, q, f, r, s, b, c, d, g, h, k, t, e, l i
	var n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1096, 4)))
	if q != 2 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 4))) = f
		r = *I(p.Add(a, v(u(l0))+632))
		s = *I(p.Add(a, v(u(l0))+636))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4))) = f + r + s
	}
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = b
	*I(p.Add(a, v(u(l0))+44)) = b
	*I(p.Add(a, v(u(l0))+52)) = b
	*I(p.Add(a, v(u(l0))+56)) = 14814388
	*I(p.Add(a, v(u(l0))+48)) = l0 + 52
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	c = l0 + 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == b {
	} else {
		g = d + 8
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		k = 0
		*I(p.Add(a, u(d))) = k
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = t - g
		if h == k {
		} else {
			e = h
			for {
				l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				Fn9058(m, e)
				a = m.M
				if l != 0 {
					e = l
					continue
				}
				break
				break
			}
		}
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+636)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 628, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 644, 4))) = 1
	return
}
func Fn25240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, k, b, e, l, f, g, n, o, q, r, s, t, w, h i
	var j i
	_ = r
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+4))
	b = k
	e = d << 4
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if l&(i(1)<<(uint(l2)%32)) == 0 {
		goto c
	}
	f = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 68, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, g, n, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w == 3 {
		j = f
		goto e
	}
c:
	h = e + -16
	if h != 0 {
		b = b + 16
		e = h
		goto b
	}
a:
	j = 0
e:
	return j
d:
	return 0
}
func Fn25292(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, k, l, e j
	var n, b, o, q, f, r, c, g, s, t, h, w, x, y i
	_ = k
	d = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 364, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if q == f {
		e = d
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+48))
	c = r + f<<2
	g = 0
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = Fn25291(m, s, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = g + 1
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 364, 4)))
	y = *I(p.Add(a, v(u(l0))+52))
	if u(h) < u(x-y) {
		c = c + 4
		g = h
		goto b
	}
	l = *J(p.Add(a, v(u(b))+8))
	e = l
a:
	m.G0 = b + 16
	return e
c:
	return 0
}
func Fn25404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, c, b, j, f, k, l, n, o, q, r, s, t, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	c = d + 4
	b = e
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+i(u(f)>>3))), 0, 1))))
	if i(u(k)>>(uint(f&7)%32))&1 != 0 {
		goto a
	}
	l = i(*B(p.Add(a, v(u(b))+101)))
	if l&16 != 0 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 356, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, b, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
	if t != 3 {
		goto a
	}
	return 1
b:
	return 0
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g != 0 {
		c = c + 4
		b = g
		goto c
	}
	goto b
d:
	return 0
}
func Fn25544(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, b, f, n, g, e, o, q, r, s, h, j, t, w, k i
	var d i
	_ = t
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = f
	if f == c {
		d = c
		goto a
	}
	Fn13779(m, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+8))
	if g == 0 {
		d = c
		goto a
	}
	e = g
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 352, 4)))
	j = base.B2i32(h != 0)
	if h != 0 {
		d = j
		goto a
	}
	t = Fn13780(m, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(b))+8))
	if k != 0 {
		e = k
		goto c
	}
	d = j
a:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn25559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, n, f, g, o, h, c, q, k, l i
	var r, s j
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = d
	e = l0 + 20
	if b == d {
	} else {
		if b == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			Fn15338(m, b, n)
			a = m.M
			f = *I(p.Add(a, u(b)))
			g = 0
			*I(p.Add(a, u(b))) = g
			if f == g {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = s
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = 0
	*I(p.Add(a, v(u(l1))+16)) = h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = o
	if c == h {
	} else {
		if c == 0 {
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
			Fn15338(m, c, q)
			a = m.M
			k = *I(p.Add(a, u(c)))
			l = 0
			*I(p.Add(a, u(c))) = l
			if k == l {
			} else {
				Fn9058(m, k)
				a = m.M
			}
			Fn9018(m, c, 28)
			a = m.M
		}
	}
	base.MemoryCopy(m, l0+24, l1+20, i(38))
	return
}
func Fn25597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, g, r, s, t, w, x, h, y, z, d, e, c, j, f i
	var A, l, B, n, o, C, D i
	q = m.G0
	b = q - 528
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1736, 4)))
	w = Fn25226(m, b+12, 512, g, r-g, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = w
	h = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1756, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	d = 1064
	e = 0
	c = -40
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[19]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[20]))), 0, 4)))
	if d < f {
		goto a
	}
	if j+f <= d {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	l = 2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+(d-f)<<(uint(l)%32)+e<<(uint(l)%32))), 0, 4)))
	o = B
e:
	C = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(b))+8)) = C
	*I(p.Add(a, u(b))) = l1
	*I(p.Add(a, v(u(b))+4)) = b + 12
	Fn25222(m, h, 1, 1064, o, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 528
		return
	}
c:
	return
b:
	o = 433701
	goto e
a:
	n = c + 4
	if n != 0 {
		e = j + e
		c = n
		goto d
	}
	goto b
	goto b
}
func Fn25966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b j
	var c, g, h, d, k, l, n, o i
	base.MemoryCopy(m, l0, l1, i(48))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = e
	c = l1 + 56
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = f
	b = 0
	*J(p.Add(a, u(c))) = b
	*J(p.Add(a, v(u(l1))+48)) = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = h
	d = l1 + 72
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = l
	n = *I(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(l1))+64)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = b
	*I(p.Add(a, v(u(l1))+48)) = n
	o = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l1))+64)) = o
	return l0
}
func Fn26293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, b i
	var d, o, e, q, r, f, s, g, h, k j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	if d&o != 0 {
		goto b
	}
	c = 1
	n = *I(p.Add(a, v(u(l0))+4))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8)))
	if e&q != 0 {
		b = c
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	f = r & e
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	g = s & d
	if g == 0 {
		goto c
	}
	if f == 0 {
		goto b
	}
c:
	if g != 0 {
		goto d
	}
	if f != 0 {
		b = c
		goto a
	}
d:
	h = *J(p.Add(a, v(u(l0))+72))
	k = *J(p.Add(a, v(u(l1))+72))
	if v(k) < v(h) {
		b = 0
		goto a
	}
	b = base.B2i32(u(l0) < u(l1)) | base.B2i32(v(h) < v(k))
a:
	return b
b:
	return 0
}
func Fn26571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, f, h, k, l, n, g, o, q, d, b, r, e, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 308, 4)))
	if f == 0 {
		goto b
	}
	h = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	if k != 0 {
		goto c
	}
	l = c
d:
	if f != l {
		d = h
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n == 0 {
		d = h
		goto a
	}
	g = n
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	if o != 0 {
		g = o
		goto e
	}
	d = g
a:
	b = c
	r = 0
f:
	if d == b {
		goto g
	}
	e = r
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = j(1) << (uint(base.I64_extend_i32_u(e)) % 64)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 212, 4)))
	if s != 0 {
		b = s
		r = e + 1
		goto f
	}
i:
	return
b:
	q = 0
	if c == q {
		goto i
	}
	d = q
	goto a
c:
	l = k
	goto d
g:
	e = 0
	goto h
}
func Fn26586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, k, s, e, t, l, w, n, x, f, g, y i
	var c, o, q j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	r = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		l = e
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = o
	w = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, v(u(n))+8)) = l0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = q
	f = 1
	*I(p.Add(a, v(u(l0))+136)) = f
	*I(p.Add(a, v(u(l0))+128)) = f
	g = 0
	*I(p.Add(a, v(u(l0))+112)) = g
	*I(p.Add(a, v(u(l0))+120)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = f
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))) = b(g)
	*I(p.Add(a, u(l0))) = 9746300
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(y)
	return l0
}
func Fn26731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, c, j, e, k, l i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	d = Fn9798(m, 200)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d != 0 {
		goto d
	}
	return 1
a:
	return 0
c:
	*I(p.Add(a, u(l0))) = l1
	goto a
d:
	h = *I(p.Add(a, u(l0)))
	c = Fn10092(m, d, h, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = e
	*I(p.Add(a, u(c))) = 9761284
	*I(p.Add(a, v(u(c))+188)) = 14814388
	*I(p.Add(a, v(u(c))+184)) = e
	*I(p.Add(a, u(l0))) = c
	k = 1
	*B(p.Add(a, v(u(c))+103)) = b(k)
	*I(p.Add(a, v(u(c))+192)) = c + 188
	Fn10081(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
b:
	return 0
}
func Fn26747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, q, j, r, s, t, w, x, y, e, k, f, g, z i
	var l, n, o, b i
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	c = l1
	d = l0
c:
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 80, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, j, s, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x == 0 {
		b = h
		goto a
	}
	e = *I(p.Add(a, u(c)))
	k = *I(p.Add(a, u(d)))
	if k == 0 {
		goto e
	}
	if e != 0 {
		c = e
		d = k
		goto c
	}
e:
	if e != 0 {
		b = h
		goto a
	}
	f = l0
	g = l1
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = z
	l = 1
	n = *I(p.Add(a, u(f)))
	if n == 0 {
		b = l
		goto a
	}
	o = *I(p.Add(a, u(g)))
	if o != 0 {
		f = n
		g = o
		goto f
	}
	b = l
a:
	return b
b:
	return base.B2i32(l1 == 0)
d:
	return 0
}
func Fn26815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, k, d, l, n, e, o, f, q, r, s, t, w, x i
	var y, g i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 228, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = Fn9478(m, d)
	a = m.M
	e = Fn52155(m, l, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(f)
	q = Fn46333(m, l1, e, c+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = i(*B(p.Add(a, v(u(c))+15)))
	if s != 0 {
		g = f
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+16))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 68, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 228, 4)))
	*I(p.Add(a, u(c))) = x
	Fn52178(m, 1049, 0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
a:
	return 0
}
func Fn27178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, q, b, j, k, r, l, s, t, w, x, y, z, A i
	var f, g, n, o, C, c i
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if e == d {
		c = d
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 372, 4)))
	if q == 0 {
		c = d
		goto a
	}
	b = e
	j = e
	k = h
b:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	if r&1 == 0 {
		f = j
		g = k
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, l, s, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x == 0 {
		c = b
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+160))
	f = A
	g = z
c:
	n = 112
	o = b + n
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 372, 4)))
	if u(o) < u(f+C*n) {
		b = o
		j = f
		k = g
		goto b
	}
	c = 0
a:
	return c
d:
	return 0
}
func Fn27411(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, j, c, k, l, n, o, q, b, r, s, t, w i
	var x, y, d, z i
	_ = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+16))
	if h != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	d = k + 224
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	return z
a:
	return 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+16))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 1))))
	if r != 1 {
		goto d
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 300, 4)))
	d = y + 224
	goto b
d:
	d = b + 24
	goto b
}
func Fn27654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, h, j, l, w, x, y, d, e, c, n, f, z, o, A i
	var q, r, B, C, s, D, g i
	t = m.G0
	b = t - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if h != 0 {
		goto d
	}
	g = 1
a:
	m.G0 = b + 16
	return g
d:
	j = 0
	l = Fn64653(m, h, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if -1 < l {
		g = j
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	d = 3735
	e = 0
	c = -40
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[19]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[20]))), 0, 4)))
	if d < f {
		goto b
	}
	if n+f <= d {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	o = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+(d-f)<<(uint(o)%32)+e<<(uint(o)%32))), 0, 4)))
	r = A
g:
	B = *I(p.Add(a, v(u(l2))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = B + (l ^ -1)
	s = 1
	Fn25222(m, l1, s, 3735, r, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = s
		goto a
	}
e:
	return 0
c:
	r = 433701
	goto g
b:
	q = c + 4
	if q != 0 {
		e = n + e
		c = q
		goto f
	}
	goto c
	goto c
}
func Fn28104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	var k, l, n, o, q, r j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = k
	l = *J(p.Add(a, v(u(b))+280))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 432, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = c
	d = *I(p.Add(a, v(u(b))+296))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = d
	e = *I(p.Add(a, v(u(b))+324))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = e
	f = *I(p.Add(a, v(u(b))+168))
	*I(p.Add(a, v(u(l0))+4)) = f
	n = *J(p.Add(a, v(u(b))+132))
	*J(p.Add(a, v(u(l0))+28)) = n
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 4)))
	*I(p.Add(a, v(u(l0))+24)) = h
	o = *J(p.Add(a, v(u(b))+140))
	*J(p.Add(a, v(u(l0))+36)) = o
	q = *J(p.Add(a, v(u(b))+148))
	*J(p.Add(a, v(u(l0))+44)) = q
	r = *J(p.Add(a, v(u(b))+156))
	*J(p.Add(a, v(u(l0))+52)) = r
	return
}
func Fn28271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, d, e, l, n, f, o, c, g, q, r, h, j i
	b = 0
c:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 624, 1))))
	if i(u(k)>>(uint(b)%32))&1 == 0 {
		goto a
	}
	d = 0
	e = 1
d:
	l = *I(p.Add(a, v(u(l3))+100))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 216, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n+b<<3+d<<2)), 8, 4)))
	if f == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = o
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == 0 {
		goto b
	}
	Fn28333(m, g, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	r = *I(p.Add(a, u(c)))
	c = r
	goto e
g:
	return 0
a:
	j = b + 1
	if j != 3 {
		b = j
		goto c
	}
	goto g
b:
	h = 1
	if e&h != 0 {
		d = h
		e = 0
		goto d
	}
	goto a
f:
	return 0
}
func Fn28650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, l, n, c, o, q, g i
	var d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	f = e | 128
	if e&512 == 0 {
		*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(f)
		c = *I(p.Add(a, v(u(l0))+44))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(c)
		o = i(u(c) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(o)
		q = i(u(c) >> 8)
		*B(p.Add(a, v(u(l1))+3)) = b(q)
		g = 5
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
		k = *I(p.Add(a, v(u(l0))+44))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = k
		l = *I(p.Add(a, v(u(l0))+644))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 8))) = d
		*B(p.Add(a, v(u(l1))+8)) = b(n)
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+17)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8))) = d
		g = 32
	}
	return l1 + g
}
func Fn28849(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, j, k, l, n, b, d, o, q, r i
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+28))
	m.T0[c].(func(*base.Module, i))(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	k = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < k {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, l, n&2147483647)
	a = m.M
d:
	b = *I(p.Add(a, v(u(l0))+4))
	d = 0
	*I(p.Add(a, v(u(l0))+4)) = d
	if b == d {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	m.T0[q].(func(*base.Module, i))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	return l0
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn29039(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, e, n, o, q, f, d, r, g, s, t, h, j i
	c = Fn29049(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6176, 1))) = b(e)
	*I(p.Add(a, v(u(c))+v(k[21]))) = e
	*I(p.Add(a, v(u(c))+v(k[22]))) = e
	*B(p.Add(a, v(u(c))+1260)) = b(e)
	*I(p.Add(a, v(u(c))+1244)) = 1
	*I(p.Add(a, v(u(c))+1196)) = 16092
	*I(p.Add(a, v(u(c))+1192)) = 16093
	*I(p.Add(a, v(u(c))+1200)) = c
	n = Fn24124(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 5820, 4))) = c + 1192
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14770308, 4)))
	d = *I(p.Add(a, v(u(c))+v(k[23])))
	r = Fn9478(m, f)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if f == g {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if t != 1 {
		goto c
	}
	h = 0
	*I(p.Add(a, v(u(d))+32)) = h
	*B(p.Add(a, v(u(d))+36)) = b(h)
	Fn9058(m, g)
	a = m.M
c:
	j = 0
	*B(p.Add(a, v(u(d))+36)) = b(j)
	*I(p.Add(a, v(u(d))+32)) = j
	*I(p.Add(a, v(u(d))+24)) = r
	*I(p.Add(a, v(u(d))+20)) = f
	*I(p.Add(a, v(u(d))+28)) = s
b:
	return c
a:
	return 0
}
func Fn29274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, n, o, d, e, f, g, q, r, h, j, s i
	k = m.G0
	c = k - 32
	m.G0 = c
	Fn52382(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn52382(m, c, l0, 20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 42
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(o)
	d = l0 + 1
	e = 0
b:
	f = 1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g&15)), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))) = b(q)
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>4))), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(r)
	h = d + 2
	j = e + f
	if j != 20 {
		d = h
		e = j
		goto b
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(s)
	m.G0 = c + 32
	return
a:
	return
}
func Fn29466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-88))
	d = f + h*88
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn29530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn29585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var q, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac d
	var ad, ae, r, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq d
	var t, ar, w, as, at, au, av, aw, ax, ay, x, az, y, aA, aB, aC d
	var aD, o d
	var z, aE, k, aF, aG, A, B, aH, l, aI, aJ, C, E, aK, n, aL i
	var aM, F, aN, f, aO, aP, G, aQ, g, aR, aS, H, aT, I, b, aU i
	var aV, h, aW, aX, K, aY, L, c, aZ, a0, N, e, a1 i
	var a2, a3, a4 j
	q = d(0)
	z = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(k))) = P
	aF = Fn29370(m, k+8, k)
	a = m.M
	if aF == z {
		A = z
		goto c
	}
	aG = Fn29440(m, l0, l1)
	a = m.M
	A = aG
c:
	m.G0 = k + 16
	if A != 0 {
		o = q
		goto a
	}
	B = 0
	aH = m.G0
	l = aH - 16
	m.G0 = l
	Q = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(l))) = R
	aI = Fn29370(m, l+8, l)
	a = m.M
	if aI == B {
		C = B
		goto d
	}
	aJ = Fn29440(m, l0, l2)
	a = m.M
	C = aJ
d:
	m.G0 = l + 16
	if C != 0 {
		o = q
		goto a
	}
	E = 0
	aK = m.G0
	n = aK - 16
	m.G0 = n
	S = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = S
	T = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, u(n))) = T
	aL = Fn29370(m, n+8, n)
	a = m.M
	if aL == E {
		F = E
		goto e
	}
	aM = Fn29440(m, l1, l2)
	a = m.M
	F = aM
e:
	m.G0 = n + 16
	if F != 0 {
		o = q
		goto a
	}
	aN = m.G0
	f = aN - 16
	m.G0 = f
	U = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = U
	V = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, u(f))) = V
	aO = Fn29370(m, f+8, f)
	a = m.M
	if aO == 0 {
		goto f
	}
	aP = Fn29595(m, l2, l0)
	a = m.M
	G = aP
g:
	m.G0 = f + 16
	if G == 0 {
		goto h
	}
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	Y = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = Y
	Z = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(g))) = Z
	aR = Fn29370(m, g+8, g)
	a = m.M
	if aR == 0 {
		goto i
	}
	aS = Fn29595(m, l2, l1)
	a = m.M
	H = aS
j:
	m.G0 = g + 16
	if H == 0 {
		goto b
	}
	aT = m.G0
	I = 48
	b = aT - I
	m.G0 = b
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	ad = *D(p.Add(a, v(u(l1))+8))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	af = *D(p.Add(a, v(u(l0))+8))
	s = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_sub(af, s)
	*D(p.Add(a, v(u(b))+32)) = base.F64_sub(ae, r)
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(ad, s)
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(ac, r)
	aU = Fn29573(m, b+8, b+40, b+32, b+24, b+16)
	a = m.M
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a2
	ag = *D(p.Add(a, v(u(b))+24))
	ah = *D(p.Add(a, v(u(b))+32))
	ai = *D(p.Add(a, v(u(b))+16))
	aj = *D(p.Add(a, v(u(b))+40))
	m.G0 = b + I
	return base.F64_sub(base.F64_mul(aj, ai), base.F64_mul(ah, ag))
a:
	return o
b:
	a0 = m.G0
	N = 48
	e = a0 - N
	m.G0 = e
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ax = *D(p.Add(a, v(u(l0))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	az = *D(p.Add(a, v(u(l2))+8))
	y = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = base.F64_sub(az, y)
	*D(p.Add(a, v(u(e))+32)) = base.F64_sub(ay, x)
	*D(p.Add(a, v(u(e))+24)) = base.F64_sub(ax, y)
	*D(p.Add(a, v(u(e))+16)) = base.F64_sub(aw, x)
	a1 = Fn29573(m, e+8, e+40, e+32, e+24, e+16)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a4
	aA = *D(p.Add(a, v(u(e))+24))
	aB = *D(p.Add(a, v(u(e))+32))
	aC = *D(p.Add(a, v(u(e))+16))
	aD = *D(p.Add(a, v(u(e))+40))
	m.G0 = e + N
	o = base.F64_sub(base.F64_mul(aD, aC), base.F64_mul(aB, aA))
	goto a
h:
	aV = m.G0
	h = aV - 16
	m.G0 = h
	ak = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ak
	al = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(h))) = al
	aW = Fn29370(m, h+8, h)
	a = m.M
	if aW == 0 {
		goto k
	}
	aX = Fn29595(m, l0, l1)
	a = m.M
	K = aX
l:
	m.G0 = h + 16
	if K == 0 {
		goto b
	}
	aY = m.G0
	L = 48
	c = aY - L
	m.G0 = c
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ap = *D(p.Add(a, v(u(l2))+8))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ar = *D(p.Add(a, v(u(l1))+8))
	w = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.F64_sub(ar, w)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aq, t)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(ap, w)
	*D(p.Add(a, v(u(c))+16)) = base.F64_sub(ao, t)
	aZ = Fn29573(m, c+8, c+40, c+32, c+24, c+16)
	a = m.M
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a3
	as = *D(p.Add(a, v(u(c))+24))
	at = *D(p.Add(a, v(u(c))+32))
	au = *D(p.Add(a, v(u(c))+16))
	av = *D(p.Add(a, v(u(c))+40))
	m.G0 = c + L
	return base.F64_sub(base.F64_mul(av, au), base.F64_mul(at, as))
f:
	W = *D(p.Add(a, v(u(f))+8))
	X = *D(p.Add(a, u(f)))
	G = base.F64_lt(W, X)
	goto g
i:
	aa = *D(p.Add(a, v(u(g))+8))
	ab = *D(p.Add(a, u(g)))
	H = base.F64_lt(aa, ab)
	goto j
k:
	am = *D(p.Add(a, v(u(h))+8))
	an = *D(p.Add(a, u(h)))
	K = base.F64_lt(am, an)
	goto l
}
func Fn29640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-160))
	d = f + h*160
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn29869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-88))
	d = f + h*88
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn29879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, e, n, o, k, q, r, s, t, w, x, N, y, c i
	var O i
	var P, Q, R, l, h, S, g, f, z, A, T, U, V, B, C, E d
	var W, X, Y, F, G, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj d
	var ak d
	var H, I j
	K = m.G0
	b = K - 48
	m.G0 = b
	L = m.G0
	e = L - 16
	m.G0 = e
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_abs(P)
	H = 4609753056924675352
	*J(p.Add(a, u(e))) = H
	n = e + 8
	o = Fn29370(m, n, e)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(e))+8)) = base.F64_abs(Q)
	*J(p.Add(a, u(e))) = H
	k = Fn29370(m, n, e)
	a = m.M
	if o == 0 {
		goto b
	}
	if k == 0 {
		goto b
	}
	I = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = I
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = I
	R = *D(p.Add(a, u(l0)))
	g = R
	f = d(0)
a:
	if base.F64_ne(g, f) != 0 {
		goto e
	}
	z = *D(p.Add(a, u(l1)))
	A = *D(p.Add(a, u(l3)))
	if base.F64_gt(z, A) != 0 {
		F = A
		G = z
		goto c
	}
d:
	m.G0 = e + 16
	Z = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = Z
	aa = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+32)) = aa
	ab = *D(p.Add(a, u(l2)))
	*D(p.Add(a, v(u(b))+24)) = ab
	ac = *D(p.Add(a, u(l3)))
	*D(p.Add(a, v(u(b))+16)) = ac
	r = 40
	s = 32
	t = 24
	w = 16
	x = 8
	N = m.G0
	y = 80
	c = N - y
	m.G0 = c
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ad
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8)))
	*D(p.Add(a, v(u(c))+24)) = ae
	af = *D(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
	*D(p.Add(a, v(u(c))+16)) = af
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*D(p.Add(a, v(u(c))+8)) = ag
	Fn29885(m, c+r, c+s, c+t, c+w, c+x, l4)
	a = m.M
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8))) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*D(p.Add(a, u(b))) = ai
	m.G0 = c + y
	aj = *D(p.Add(a, v(u(b))+8))
	ak = *D(p.Add(a, u(b)))
	Fn29882(m, l0, l1, l2, l3, aj, ak, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	m.G0 = b + 48
	return
b:
	q = o ^ 1
	if k|q == 0 {
		l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
		g = l
		f = l
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if k&q == 0 {
		S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		g = h
		f = S
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = h
	g = h
	f = h
	goto a
c:
	*D(p.Add(a, u(l1))) = F
	*D(p.Add(a, u(l3))) = G
	goto d
e:
	if base.F64_gt(g, f) == 0 {
		B = f
		goto g
	}
	*D(p.Add(a, u(l0))) = f
	*D(p.Add(a, u(l2))) = g
	T = *D(p.Add(a, u(l1)))
	U = *D(p.Add(a, u(l3)))
	*D(p.Add(a, u(l1))) = U
	*D(p.Add(a, u(l3))) = T
	V = *D(p.Add(a, u(l2)))
	B = V
g:
	C = *D(p.Add(a, u(l0)))
	if base.F64_gt(base.F64_abs(base.F64_sub(C, B)), d(3.141592653589793)) == 0 {
		goto d
	}
	E = base.F64_add(C, d(6.283185307179586))
	*D(p.Add(a, u(l0))) = E
	W = *D(p.Add(a, u(l2)))
	*D(p.Add(a, u(l0))) = W
	*D(p.Add(a, u(l2))) = E
	X = *D(p.Add(a, u(l3)))
	Y = *D(p.Add(a, u(l1)))
	F = X
	G = Y
	goto c
f:
	return
}
func Fn29948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, h, j, n, o, q, r, c, s, t, f, w, K, e, L, N i
	var x, O, P, y, Q, z, R, A, S, T, C, U, k, E, F, G i
	var l, g, V, H, W i
	var X, Y, Z, aa d
	J = base.I32_div_s(l2+-2, i(2))
	h = l0
	j = 0
	for {
		n = 1
		o = j << (uint(n) % 32)
		q = o | n
		r = h + j<<3
		c = r + 8
		s = o + 2
		if s < l2 {
			t = 16
			f = r + t
			w = 0
			K = m.G0
			e = K - t
			m.G0 = e
			L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
			if N != 0 {
				x = w
			} else {
				x = 8
			}
			X = *D(p.Add(a, base.MemoryEA(m, v(u(L+x)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = X
			O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
			if P != 0 {
				y = 0
			} else {
				y = 8
			}
			Y = *D(p.Add(a, base.MemoryEA(m, v(u(O+y)), 0, 8)))
			*D(p.Add(a, u(e))) = Y
			Q = Fn29370(m, e+8, e)
			a = m.M
			z = i(*B(p.Add(a, v(u(f))+4)))
			if Q != 0 {
				if z&1 == 0 {
					k = w
				} else {
					U = i(*B(p.Add(a, v(u(c))+4)))
					k = U ^ 1
				}
			} else {
				R = *I(p.Add(a, u(f)))
				if z&1 != 0 {
					A = 0
				} else {
					A = 8
				}
				Z = *D(p.Add(a, base.MemoryEA(m, v(u(R+A)), 0, 8)))
				S = *I(p.Add(a, u(c)))
				T = i(*B(p.Add(a, v(u(c))+4)))
				if T != 0 {
					C = 0
				} else {
					C = 8
				}
				aa = *D(p.Add(a, base.MemoryEA(m, v(u(S+C)), 0, 8)))
				k = base.F64_lt(Z, aa)
			}
			m.G0 = e + 16
			E = k & 1
			if E != 0 {
				F = f
			} else {
				F = c
			}
			if E != 0 {
				G = s
			} else {
				G = q
			}
			l = G
			g = F
		} else {
			l = q
			g = c
		}
		V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = V
		H = 4
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+H)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 1))) = b(W)
		if l <= J {
			h = g
			j = l
			continue
		}
		break
		break
	}
	return g
}
func Fn30013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn30104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-160))
	d = f + h*160
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn30217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var w, c, d, g, h, k, l, e, n, o, q, x, r, s, f, a i
	var t i
	var y, z j
	w = base.I32_div_s(l2+-2, i(2))
	c = l0
	d = 0
a:
	g = 1
	h = d << (uint(g) % 32)
	k = h | g
	l = c + d<<4
	e = l + 16
	n = h + 2
	if n < l2 {
		goto b
	}
	f = k
	a = e
c:
	y = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8))) = y
	t = 8
	z = *J(p.Add(b, base.MemoryEA(m, v(u(a+t)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(c+t)), 0, 8))) = z
	if f <= w {
		c = a
		d = f
		goto a
	}
	return a
b:
	o = l + 32
	q = Fn30197(m, e, o)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if q != 0 {
		goto e
	}
	r = e
f:
	if q != 0 {
		goto g
	}
	s = k
h:
	f = s
	a = r
	goto c
d:
	return 0
e:
	r = o
	goto f
g:
	s = n
	goto h
}
func Fn30275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-144))
	d = f + h*144
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn30412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var x, c, d, g, h, k, l, n, e, o, q, r, y, s, t, f i
	var a, w i
	var z, A j
	x = base.I32_div_s(l2+-2, i(2))
	c = l0
	d = 0
a:
	g = 1
	h = d << (uint(g) % 32)
	k = h | g
	l = 24
	n = c + d*l
	e = n + l
	o = h + 2
	if o < l2 {
		goto b
	}
	f = k
	a = e
c:
	z = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	w = 16
	A = *J(p.Add(b, base.MemoryEA(m, v(u(a+w)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(c+w)), 0, 8))) = A
	if f <= x {
		c = a
		d = f
		goto a
	}
	return a
b:
	q = n + 48
	r = Fn30381(m, e, q)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if r != 0 {
		goto e
	}
	s = e
f:
	if r != 0 {
		goto g
	}
	t = k
h:
	f = t
	a = s
	goto c
d:
	return 0
e:
	s = q
	goto f
g:
	t = o
	goto h
}
func Fn30733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn31035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn31161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, r, c, g, h, s, t, w, x, y, z, A, C, j, D, E i
	var F, G, H, J, K, L, k, l, n, e i
	var N, o, O, P, q, Q d
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	g = 1
	switch l2 + g {
	case 0:
		goto c
	default:
		e = f
	case 2:
		goto d
	}
a:
	m.G0 = c + 16
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 144, 4))) = k
	*I(p.Add(a, v(u(l4))+40)) = l
	n = 1
	*B(p.Add(a, v(u(l4))+28)) = b(n)
	e = n
	goto a
d:
	j = c + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = Fn30739(m, D, E, F, G)
	a = m.M
	q = d(0)
	H = *I(p.Add(a, v(u(l0))+12))
	J = Fn30903(m, l0)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, u(j)))
	Q = Fn30739(m, H, J, K, L)
	a = m.M
	if base.F64_gt(P, q)&base.F64_gt(Q, q) == 0 {
		e = f
		goto a
	}
	k = 3
	l = g
	goto b
c:
	h = c + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = Fn30739(m, s, t, w, x)
	a = m.M
	o = d(0)
	y = *I(p.Add(a, v(u(l1))+12))
	z = Fn31163(m, l1)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, u(h)))
	O = Fn30739(m, y, z, A, C)
	a = m.M
	if base.F64_gt(N, o)&base.F64_gt(O, o) == 0 {
		e = f
		goto a
	}
	k = 1
	l = 3
	goto b
}
func Fn31238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, r, c, g, h, s, t, w, x, y, z, A, C, j, D, E i
	var F, G, H, J, K, L, k, l, n, e i
	var N, o, O, P, q, Q d
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	g = 1
	switch l2 + g {
	case 0:
		goto c
	default:
		e = f
	case 2:
		goto d
	}
a:
	m.G0 = c + 16
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 144, 4))) = k
	*I(p.Add(a, v(u(l4))+40)) = l
	n = 1
	*B(p.Add(a, v(u(l4))+28)) = b(n)
	e = n
	goto a
d:
	j = c + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = Fn30739(m, D, E, F, G)
	a = m.M
	q = d(0)
	H = *I(p.Add(a, v(u(l0))+12))
	J = Fn30903(m, l0)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, u(j)))
	Q = Fn30739(m, H, J, K, L)
	a = m.M
	if base.F64_gt(P, q)&base.F64_gt(Q, q) == 0 {
		e = f
		goto a
	}
	k = 3
	l = g
	goto b
c:
	h = c + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = Fn30739(m, s, t, w, x)
	a = m.M
	o = d(0)
	y = *I(p.Add(a, v(u(l1))+12))
	z = Fn30903(m, l1)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, u(h)))
	O = Fn30739(m, y, z, A, C)
	a = m.M
	if base.F64_gt(N, o)&base.F64_gt(O, o) == 0 {
		e = f
		goto a
	}
	k = 1
	l = 3
	goto b
}
func Fn31287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, r, c, g, h, s, t, w, x, y, z, A, C, j, D, E i
	var F, G, H, J, K, L, k, l, n, e i
	var N, o, O, P, q, Q d
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	g = 1
	switch l2 + g {
	case 0:
		goto c
	default:
		e = f
	case 2:
		goto d
	}
a:
	m.G0 = c + 16
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 144, 4))) = k
	*I(p.Add(a, v(u(l4))+40)) = l
	n = 1
	*B(p.Add(a, v(u(l4))+28)) = b(n)
	e = n
	goto a
d:
	j = c + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = Fn30739(m, D, E, F, G)
	a = m.M
	q = d(0)
	H = *I(p.Add(a, v(u(l0))+12))
	J = Fn31163(m, l0)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, u(j)))
	Q = Fn30739(m, H, J, K, L)
	a = m.M
	if base.F64_gt(P, q)&base.F64_gt(Q, q) == 0 {
		e = f
		goto a
	}
	k = 3
	l = g
	goto b
c:
	h = c + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = Fn30739(m, s, t, w, x)
	a = m.M
	o = d(0)
	y = *I(p.Add(a, v(u(l1))+12))
	z = Fn31163(m, l1)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, u(h)))
	O = Fn30739(m, y, z, A, C)
	a = m.M
	if base.F64_gt(N, o)&base.F64_gt(O, o) == 0 {
		e = f
		goto a
	}
	k = 1
	l = 3
	goto b
}
func Fn31425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, d, k, n, o, l, f, c, g, q, r, s, t, j, h, w i
	var e, E, F, x, G, H, y, K, L, z, A, C i
	D = m.G0
	d = D - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	j = k
	h = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if w != 0 {
		A = w
		C = 0
		goto d
	}
	e = Fn9012(m, 20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l1
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(x)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, v(u(e))+8)) = G
	*I(p.Add(a, u(h))) = e
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, e)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	z = 0
	*I(p.Add(a, u(d))) = z
	Fn31420(m, d, z)
	a = m.M
	A = e
	C = x
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(C)
	*I(p.Add(a, u(l0))) = A
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = k
	g = n
	l = f
	c = g
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		f = c
		g = r
		l = f
		c = g
		goto b
	}
	j = c
	h = c
	goto a
h:
	j = c
	h = s
	goto a
g:
	if o <= q {
		j = c
		h = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		f = s
		g = t
		l = f
		c = g
		goto b
	}
	goto h
e:
	return
}
func Fn31446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, d, k, n, o, l, f, c, g, q, r, s, t, j, h, w i
	var e, E, F, x, G, H, y, K, L, z, A, C i
	D = m.G0
	d = D - 16
	m.G0 = d
	k = l1 + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto c
	}
	j = k
	h = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if w != 0 {
		A = w
		C = 0
		goto d
	}
	e = Fn9012(m, 20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l1
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(x)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, v(u(e))+8)) = G
	*I(p.Add(a, u(h))) = e
	H = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if y == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = y
f:
	K = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, K, e)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 1
	z = 0
	*I(p.Add(a, u(d))) = z
	Fn31420(m, d, z)
	a = m.M
	A = e
	C = x
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(C)
	*I(p.Add(a, u(l0))) = A
	m.G0 = d + 16
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = k
	g = n
	l = f
	c = g
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if q <= o {
		goto g
	}
	r = *I(p.Add(a, u(c)))
	if r != 0 {
		f = c
		g = r
		l = f
		c = g
		goto b
	}
	j = c
	h = c
	goto a
h:
	j = c
	h = s
	goto a
g:
	if o <= q {
		j = c
		h = l
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, v(u(c))+4))
	if t != 0 {
		f = s
		g = t
		l = f
		c = g
		goto b
	}
	goto h
e:
	return
}
func Fn31748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, r, c, g, h, s, t, w, x, y, z, A, C, j, D, E i
	var F, G, H, J, K, L, k, l, n, e i
	var N, o, O, P, q, Q d
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	g = 1
	switch l2 + g {
	case 0:
		goto c
	default:
		e = f
	case 2:
		goto d
	}
a:
	m.G0 = c + 16
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 96, 4))) = k
	*I(p.Add(a, v(u(l4))+40)) = l
	n = 1
	*B(p.Add(a, v(u(l4))+28)) = b(n)
	e = n
	goto a
d:
	j = c + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = Fn30739(m, D, E, F, G)
	a = m.M
	q = d(0)
	H = *I(p.Add(a, v(u(l0))+12))
	J = Fn31163(m, l0)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, u(j)))
	Q = Fn30739(m, H, J, K, L)
	a = m.M
	if base.F64_gt(P, q)&base.F64_gt(Q, q) == 0 {
		e = f
		goto a
	}
	k = 3
	l = g
	goto b
c:
	h = c + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = Fn30739(m, s, t, w, x)
	a = m.M
	o = d(0)
	y = *I(p.Add(a, v(u(l1))+12))
	z = Fn31163(m, l1)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, u(h)))
	O = Fn30739(m, y, z, A, C)
	a = m.M
	if base.F64_gt(N, o)&base.F64_gt(O, o) == 0 {
		e = f
		goto a
	}
	k = 1
	l = 3
	goto b
}
func Fn31796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, k, l i
	var n, o, q, r, s, t j
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 10842776
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, u(l0))) = b(h)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	c = 24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	*I(p.Add(a, v(u(l0))+8)) = 10841320
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = q
	d = 40
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = r
	e = 48
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = s
	f = 56
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = t
	g = 64
	k = Fn31803(m, l0+g, l1+g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return l0
}
func Fn31799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, d, h, k, l, n i
	var o, q, r j
	e = m.G0
	b = e - 32
	m.G0 = b
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	c = b + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = f
	Fn31808(m, c)
	a = m.M
	d = b + 16
	h = *I(p.Add(a, v(u(l1))+28))
	k = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = k
	*I(p.Add(a, u(d))) = h
	Fn31808(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = o
	q = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = l
	r = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = r
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = n
	m.G0 = b + 32
	return
}
func Fn31943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, c, g, h, j, d, e, k, l, n, b, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch f {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	return
a:
	Fn31892(m, l0, b, l6, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	goto e
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	n = Fn31840(m, l3, l)
	a = m.M
	b = n
	goto a
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	d = h + j*44
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < e {
		goto g
	}
	b = d + 4
	goto a
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < c) {
		b = l1 + 4
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	b = g + c*24
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	b = k + e*24
	goto a
f:
	return
}
func Fn32139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, j, d, k, l, e, n, f, c, o, q, r, s i
	_ = q
	g = m.G0
	a = g - 16
	m.G0 = a
	Fn32143(m, a+8, l0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn32144(m, a, l0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	k = *I(p.Add(b, u(a)))
	if d != k {
		goto c
	}
	m.G0 = a + 16
	return
a:
	return
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	*I(p.Add(b, u(a))) = d
	if l != 0 {
		goto d
	}
	e = 24
e:
	*I(p.Add(b, v(u(a))+4)) = d + e
	n = m.G0
	f = 48
	c = n - f
	m.G0 = c
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn32171(m, c, a, o)
	b = m.M
	Fn30839(m, l1, c)
	b = m.M
	m.G0 = c + f
	q = Fn32148(m, l2, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(b, v(u(a))+8))
	*I(p.Add(b, v(u(a))+8)) = s + 24
	goto b
d:
	e = 0
	goto e
}
func Fn32364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn32392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn32415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, g, h, c, d, j, e, k, l, n, b, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch f {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	return
a:
	Fn31892(m, l0, b, l6, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	goto e
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	n = Fn31840(m, l3, l)
	a = m.M
	b = n
	goto a
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < e {
		goto g
	}
	b = l2 + 4
	goto a
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c = g + h*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < d) {
		b = c + 4
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	b = j + d*24
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = k + e*24
	goto a
f:
	return
}
func Fn32444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, r, c, g, h, s, t, w, x, y, z, A, C, j, D, E i
	var F, G, H, J, K, L, k, l, n, e i
	var N, o, O, P, q, Q d
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	g = 1
	switch l2 + g {
	case 0:
		goto c
	default:
		e = f
	case 2:
		goto d
	}
a:
	m.G0 = c + 16
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 144, 4))) = k
	*I(p.Add(a, v(u(l4))+40)) = l
	n = 1
	*B(p.Add(a, v(u(l4))+28)) = b(n)
	e = n
	goto a
d:
	j = c + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = Fn30739(m, D, E, F, G)
	a = m.M
	q = d(0)
	H = *I(p.Add(a, v(u(l0))+12))
	J = Fn31163(m, l0)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, u(j)))
	Q = Fn30739(m, H, J, K, L)
	a = m.M
	if base.F64_gt(P, q)&base.F64_gt(Q, q) == 0 {
		e = f
		goto a
	}
	k = 3
	l = g
	goto b
c:
	h = c + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = Fn30739(m, s, t, w, x)
	a = m.M
	o = d(0)
	y = *I(p.Add(a, v(u(l1))+12))
	z = Fn30903(m, l1)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, u(h)))
	O = Fn30739(m, y, z, A, C)
	a = m.M
	if base.F64_gt(N, o)&base.F64_gt(O, o) == 0 {
		e = f
		goto a
	}
	k = 1
	l = 3
	goto b
}
func Fn32772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn33068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn33710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, k, l i
	var n, o, q, r, s, t j
	_ = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 10842776
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, u(l0))) = b(h)
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = n
	c = 24
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = o
	*I(p.Add(a, v(u(l0))+8)) = 10841392
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = q
	d = 40
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = r
	e = 48
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = s
	f = 56
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = t
	g = 64
	k = Fn31803(m, l0+g, l1+g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return l0
}
func Fn33713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, d, h, k, l, n i
	var o, q, r j
	e = m.G0
	b = e - 32
	m.G0 = b
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	c = b + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = f
	Fn33719(m, c)
	a = m.M
	d = b + 16
	h = *I(p.Add(a, v(u(l1))+28))
	k = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = k
	*I(p.Add(a, u(d))) = h
	Fn33719(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = o
	q = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = q
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = l
	r = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = r
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 4))) = n
	m.G0 = b + 32
	return
}
func Fn33893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, c, g, h, j, d, e, k, l, n, b, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch f {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	return
a:
	Fn33855(m, l0, b, l6, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	goto e
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	n = Fn33797(m, l3, l)
	a = m.M
	b = n
	goto a
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	d = h + j*44
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < e {
		goto g
	}
	b = d + 4
	goto a
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < c) {
		b = l1 + 4
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	b = g + c*24
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	b = k + e*24
	goto a
f:
	return
}
func Fn34089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, c, h, j, d, k, l, n, o i
	_ = l
	e = m.G0
	a = e - 16
	m.G0 = a
	Fn34093(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn34094(m, a, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	h = *I(p.Add(b, u(a)))
	if c != h {
		goto c
	}
	m.G0 = a + 16
	return
a:
	return
c:
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	*I(p.Add(b, u(a))) = c
	if j != 0 {
		goto d
	}
	d = 24
e:
	*I(p.Add(b, v(u(a))+4)) = c + d
	Fn34098(m, l3, l1, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn34099(m, l2, a+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(b, v(u(a))+8))
	*I(p.Add(b, v(u(a))+8)) = o + 24
	goto b
d:
	d = 0
	goto e
}
func Fn34352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn34380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn34403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, g, h, c, d, j, e, k, l, n, b, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch f {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	return
a:
	Fn33855(m, l0, b, l6, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	goto e
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	n = Fn33797(m, l3, l)
	a = m.M
	b = n
	goto a
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < e {
		goto g
	}
	b = l2 + 4
	goto a
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c = g + h*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < d) {
		b = c + 4
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	b = j + d*24
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = k + e*24
	goto a
f:
	return
}
func Fn35170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B i
	var b, C, E d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(b, C) == 0 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = b
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	if base.F64_gt(b, E) == 0 {
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = b
c:
	return
a:
	return
}
func Fn35171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B i
	var b, C, E d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if base.F64_lt(b, C) == 0 {
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = b
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	if base.F64_gt(b, E) == 0 {
		goto c
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = b
c:
	return
a:
	return
}
func Fn35230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var b, z, A, c i
	var B, C, E, F d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = 0
	if base.F64_ge(B, E) == b {
		c = b
		goto b
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if base.F64_le(C, F) == 0 {
		c = b
		goto b
	}
	z = Fn35234(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
b:
	return c
a:
	return 0
}
func Fn35348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn35458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var q, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac d
	var ad, ae, r, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq d
	var t, ar, w, as, at, au, av, aw, ax, ay, x, az, y, aA, aB, aC d
	var aD, o d
	var z, aE, k, aF, aG, A, B, aH, l, aI, aJ, C, E, aK, n, aL i
	var aM, F, aN, f, aO, aP, G, aQ, g, aR, aS, H, aT, I, b, aU i
	var aV, h, aW, aX, K, aY, L, c, aZ, a0, N, e, a1 i
	var a2, a3, a4 j
	q = d(0)
	z = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(k))) = P
	aF = Fn29370(m, k+8, k)
	a = m.M
	if aF == z {
		A = z
		goto c
	}
	aG = Fn29440(m, l0, l1)
	a = m.M
	A = aG
c:
	m.G0 = k + 16
	if A != 0 {
		o = q
		goto a
	}
	B = 0
	aH = m.G0
	l = aH - 16
	m.G0 = l
	Q = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, u(l))) = R
	aI = Fn29370(m, l+8, l)
	a = m.M
	if aI == B {
		C = B
		goto d
	}
	aJ = Fn29649(m, l0, l2)
	a = m.M
	C = aJ
d:
	m.G0 = l + 16
	if C != 0 {
		o = q
		goto a
	}
	E = 0
	aK = m.G0
	n = aK - 16
	m.G0 = n
	S = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = S
	T = *D(p.Add(a, u(l2)))
	*D(p.Add(a, u(n))) = T
	aL = Fn29370(m, n+8, n)
	a = m.M
	if aL == E {
		F = E
		goto e
	}
	aM = Fn29649(m, l1, l2)
	a = m.M
	F = aM
e:
	m.G0 = n + 16
	if F != 0 {
		o = q
		goto a
	}
	aN = m.G0
	f = aN - 16
	m.G0 = f
	U = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = U
	V = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, u(f))) = V
	aO = Fn29370(m, f+8, f)
	a = m.M
	if aO == 0 {
		goto f
	}
	aP = Fn35463(m, l2, l0)
	a = m.M
	G = aP
g:
	m.G0 = f + 16
	if G == 0 {
		goto h
	}
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	Y = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = Y
	Z = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(g))) = Z
	aR = Fn29370(m, g+8, g)
	a = m.M
	if aR == 0 {
		goto i
	}
	aS = Fn35463(m, l2, l1)
	a = m.M
	H = aS
j:
	m.G0 = g + 16
	if H == 0 {
		goto b
	}
	aT = m.G0
	I = 48
	b = aT - I
	m.G0 = b
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	ad = *D(p.Add(a, v(u(l1))+8))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	af = *D(p.Add(a, v(u(l0))+8))
	s = *D(p.Add(a, u(l2)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_sub(af, s)
	*D(p.Add(a, v(u(b))+32)) = base.F64_sub(ae, r)
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(ad, s)
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(ac, r)
	aU = Fn29573(m, b+8, b+40, b+32, b+24, b+16)
	a = m.M
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a2
	ag = *D(p.Add(a, v(u(b))+24))
	ah = *D(p.Add(a, v(u(b))+32))
	ai = *D(p.Add(a, v(u(b))+16))
	aj = *D(p.Add(a, v(u(b))+40))
	m.G0 = b + I
	return base.F64_sub(base.F64_mul(aj, ai), base.F64_mul(ah, ag))
a:
	return o
b:
	a0 = m.G0
	N = 48
	e = a0 - N
	m.G0 = e
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ax = *D(p.Add(a, v(u(l0))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	az = *D(p.Add(a, u(l2)))
	y = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = base.F64_sub(az, y)
	*D(p.Add(a, v(u(e))+32)) = base.F64_sub(ay, x)
	*D(p.Add(a, v(u(e))+24)) = base.F64_sub(ax, y)
	*D(p.Add(a, v(u(e))+16)) = base.F64_sub(aw, x)
	a1 = Fn29573(m, e+8, e+40, e+32, e+24, e+16)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a4
	aA = *D(p.Add(a, v(u(e))+24))
	aB = *D(p.Add(a, v(u(e))+32))
	aC = *D(p.Add(a, v(u(e))+16))
	aD = *D(p.Add(a, v(u(e))+40))
	m.G0 = e + N
	o = base.F64_sub(base.F64_mul(aD, aC), base.F64_mul(aB, aA))
	goto a
h:
	aV = m.G0
	h = aV - 16
	m.G0 = h
	ak = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ak
	al = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(h))) = al
	aW = Fn29370(m, h+8, h)
	a = m.M
	if aW == 0 {
		goto k
	}
	aX = Fn29595(m, l0, l1)
	a = m.M
	K = aX
l:
	m.G0 = h + 16
	if K == 0 {
		goto b
	}
	aY = m.G0
	L = 48
	c = aY - L
	m.G0 = c
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	ap = *D(p.Add(a, u(l2)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ar = *D(p.Add(a, v(u(l1))+8))
	w = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.F64_sub(ar, w)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aq, t)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(ap, w)
	*D(p.Add(a, v(u(c))+16)) = base.F64_sub(ao, t)
	aZ = Fn29573(m, c+8, c+40, c+32, c+24, c+16)
	a = m.M
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a3
	as = *D(p.Add(a, v(u(c))+24))
	at = *D(p.Add(a, v(u(c))+32))
	au = *D(p.Add(a, v(u(c))+16))
	av = *D(p.Add(a, v(u(c))+40))
	m.G0 = c + L
	return base.F64_sub(base.F64_mul(av, au), base.F64_mul(at, as))
f:
	W = *D(p.Add(a, v(u(f))+8))
	X = *D(p.Add(a, u(f)))
	G = base.F64_lt(W, X)
	goto g
i:
	aa = *D(p.Add(a, v(u(g))+8))
	ab = *D(p.Add(a, u(g)))
	H = base.F64_lt(aa, ab)
	goto j
k:
	am = *D(p.Add(a, v(u(h))+8))
	an = *D(p.Add(a, u(h)))
	K = base.F64_lt(am, an)
	goto l
}
func Fn35469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var g, a, h, j, d, k, l, e, n, f, c, o, q, r, s i
	_ = q
	g = m.G0
	a = g - 16
	m.G0 = a
	Fn35471(m, a+8, l0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn35472(m, a, l0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	k = *I(p.Add(b, u(a)))
	if d != k {
		goto c
	}
	m.G0 = a + 16
	return
a:
	return
c:
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	*I(p.Add(b, u(a))) = d
	if l != 0 {
		goto d
	}
	e = 24
e:
	*I(p.Add(b, v(u(a))+4)) = d + e
	n = m.G0
	f = 48
	c = n - f
	m.G0 = c
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn32171(m, c, a, o)
	b = m.M
	Fn30839(m, l1, c)
	b = m.M
	m.G0 = c + f
	q = Fn32148(m, l2, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(b, v(u(a))+8))
	*I(p.Add(b, v(u(a))+8)) = s + 24
	goto b
d:
	e = 0
	goto e
}
func Fn35572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, r, c, g, h, s, t, w, x, y, z, A, C, j, D, E i
	var F, G, H, J, K, L, k, l, n, e i
	var N, o, O, P, q, Q d
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	g = 1
	switch l2 + g {
	case 0:
		goto c
	default:
		e = f
	case 2:
		goto d
	}
a:
	m.G0 = c + 16
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 4))) = k
	*I(p.Add(a, v(u(l4))+32)) = l
	n = 1
	*B(p.Add(a, v(u(l4))+20)) = b(n)
	e = n
	goto a
d:
	j = c + 12
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = Fn30739(m, D, E, F, G)
	a = m.M
	q = d(0)
	H = *I(p.Add(a, v(u(l0))+12))
	J = Fn35424(m, l0)
	a = m.M
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, u(j)))
	Q = Fn30739(m, H, J, K, L)
	a = m.M
	if base.F64_gt(P, q)&base.F64_gt(Q, q) == 0 {
		e = f
		goto a
	}
	k = 3
	l = g
	goto b
c:
	h = c + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = Fn30739(m, s, t, w, x)
	a = m.M
	o = d(0)
	y = *I(p.Add(a, v(u(l1))+12))
	z = Fn35424(m, l1)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, u(h)))
	O = Fn30739(m, y, z, A, C)
	a = m.M
	if base.F64_gt(N, o)&base.F64_gt(O, o) == 0 {
		e = f
		goto a
	}
	k = 1
	l = 3
	goto b
}
func Fn35747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn35843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, f, g, c, h, j, d, k, l, n, o i
	_ = l
	e = m.G0
	a = e - 16
	m.G0 = a
	Fn35845(m, a+8, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn35846(m, a, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
	h = *I(p.Add(b, u(a)))
	if c != h {
		goto c
	}
	m.G0 = a + 16
	return
a:
	return
c:
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	*I(p.Add(b, u(a))) = c
	if j != 0 {
		goto d
	}
	d = 24
e:
	*I(p.Add(b, v(u(a))+4)) = c + d
	Fn35848(m, l3, l1, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn34099(m, l2, a+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(b, v(u(a))+8))
	*I(p.Add(b, v(u(a))+8)) = o + 24
	goto b
d:
	d = 0
	goto e
}
func Fn36620(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, j, k, l, n, c, o, q, r i
	var s, t d
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if u(h) < 3 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn29294(m, k, l+-24)
	a = m.M
	if n^1 == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = t
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn36622(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, j, k, l, n, c, o, q, r i
	var s, t d
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if u(h) < 3 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn29296(m, k, l+-24)
	a = m.M
	if n^1 == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = t
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn37220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-144))
	d = f + h*144
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn38111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-168))
	d = f + h*168
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn38177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var q, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac d
	var ad, ae, r, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq d
	var t, ar, w, as, at, au, av, aw, ax, ay, x, az, y, aA, aB, aC d
	var aD, o d
	var z, aE, k, aF, aG, A, B, aH, l, aI, aJ, C, E, aK, n, aL i
	var aM, F, aN, f, aO, aP, G, aQ, g, aR, aS, H, aT, I, b, aU i
	var aV, h, aW, aX, K, aY, L, c, aZ, a0, N, e, a1 i
	var a2, a3, a4 j
	q = d(0)
	z = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(k))) = P
	aF = Fn29370(m, k+8, k)
	a = m.M
	if aF == z {
		A = z
		goto c
	}
	aG = Fn29649(m, l0, l1)
	a = m.M
	A = aG
c:
	m.G0 = k + 16
	if A != 0 {
		o = q
		goto a
	}
	B = 0
	aH = m.G0
	l = aH - 16
	m.G0 = l
	Q = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(l))) = R
	aI = Fn29370(m, l+8, l)
	a = m.M
	if aI == B {
		C = B
		goto d
	}
	aJ = Fn29440(m, l0, l2)
	a = m.M
	C = aJ
d:
	m.G0 = l + 16
	if C != 0 {
		o = q
		goto a
	}
	E = 0
	aK = m.G0
	n = aK - 16
	m.G0 = n
	S = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = S
	T = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, u(n))) = T
	aL = Fn29370(m, n+8, n)
	a = m.M
	if aL == E {
		F = E
		goto e
	}
	aM = Fn38176(m, l1, l2)
	a = m.M
	F = aM
e:
	m.G0 = n + 16
	if F != 0 {
		o = q
		goto a
	}
	aN = m.G0
	f = aN - 16
	m.G0 = f
	U = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = U
	V = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, u(f))) = V
	aO = Fn29370(m, f+8, f)
	a = m.M
	if aO == 0 {
		goto f
	}
	aP = Fn29595(m, l2, l0)
	a = m.M
	G = aP
g:
	m.G0 = f + 16
	if G == 0 {
		goto h
	}
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	Y = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = Y
	Z = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(g))) = Z
	aR = Fn29370(m, g+8, g)
	a = m.M
	if aR == 0 {
		goto i
	}
	aS = Fn38179(m, l2, l1)
	a = m.M
	H = aS
j:
	m.G0 = g + 16
	if H == 0 {
		goto b
	}
	aT = m.G0
	I = 48
	b = aT - I
	m.G0 = b
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	ad = *D(p.Add(a, u(l1)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	af = *D(p.Add(a, v(u(l0))+8))
	s = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_sub(af, s)
	*D(p.Add(a, v(u(b))+32)) = base.F64_sub(ae, r)
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(ad, s)
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(ac, r)
	aU = Fn29573(m, b+8, b+40, b+32, b+24, b+16)
	a = m.M
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a2
	ag = *D(p.Add(a, v(u(b))+24))
	ah = *D(p.Add(a, v(u(b))+32))
	ai = *D(p.Add(a, v(u(b))+16))
	aj = *D(p.Add(a, v(u(b))+40))
	m.G0 = b + I
	return base.F64_sub(base.F64_mul(aj, ai), base.F64_mul(ah, ag))
a:
	return o
b:
	a0 = m.G0
	N = 48
	e = a0 - N
	m.G0 = e
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ax = *D(p.Add(a, v(u(l0))+8))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	az = *D(p.Add(a, v(u(l2))+8))
	y = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = base.F64_sub(az, y)
	*D(p.Add(a, v(u(e))+32)) = base.F64_sub(ay, x)
	*D(p.Add(a, v(u(e))+24)) = base.F64_sub(ax, y)
	*D(p.Add(a, v(u(e))+16)) = base.F64_sub(aw, x)
	a1 = Fn29573(m, e+8, e+40, e+32, e+24, e+16)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a4
	aA = *D(p.Add(a, v(u(e))+24))
	aB = *D(p.Add(a, v(u(e))+32))
	aC = *D(p.Add(a, v(u(e))+16))
	aD = *D(p.Add(a, v(u(e))+40))
	m.G0 = e + N
	o = base.F64_sub(base.F64_mul(aD, aC), base.F64_mul(aB, aA))
	goto a
h:
	aV = m.G0
	h = aV - 16
	m.G0 = h
	ak = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ak
	al = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(h))) = al
	aW = Fn29370(m, h+8, h)
	a = m.M
	if aW == 0 {
		goto k
	}
	aX = Fn38179(m, l0, l1)
	a = m.M
	K = aX
l:
	m.G0 = h + 16
	if K == 0 {
		goto b
	}
	aY = m.G0
	L = 48
	c = aY - L
	m.G0 = c
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ap = *D(p.Add(a, v(u(l2))+8))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ar = *D(p.Add(a, u(l1)))
	w = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.F64_sub(ar, w)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aq, t)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(ap, w)
	*D(p.Add(a, v(u(c))+16)) = base.F64_sub(ao, t)
	aZ = Fn29573(m, c+8, c+40, c+32, c+24, c+16)
	a = m.M
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a3
	as = *D(p.Add(a, v(u(c))+24))
	at = *D(p.Add(a, v(u(c))+32))
	au = *D(p.Add(a, v(u(c))+16))
	av = *D(p.Add(a, v(u(c))+40))
	m.G0 = c + L
	return base.F64_sub(base.F64_mul(av, au), base.F64_mul(at, as))
f:
	W = *D(p.Add(a, v(u(f))+8))
	X = *D(p.Add(a, u(f)))
	G = base.F64_lt(W, X)
	goto g
i:
	aa = *D(p.Add(a, v(u(g))+8))
	ab = *D(p.Add(a, u(g)))
	H = base.F64_lt(aa, ab)
	goto j
k:
	am = *D(p.Add(a, v(u(h))+8))
	an = *D(p.Add(a, u(h)))
	K = base.F64_lt(am, an)
	goto l
}
func Fn38180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var q, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac d
	var ad, ae, r, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq d
	var t, ar, w, as, at, au, av, aw, ax, ay, x, az, y, aA, aB, aC d
	var aD, o d
	var z, aE, k, aF, aG, A, B, aH, l, aI, aJ, C, E, aK, n, aL i
	var aM, F, aN, f, aO, aP, G, aQ, g, aR, aS, H, aT, I, b, aU i
	var aV, h, aW, aX, K, aY, L, c, aZ, a0, N, e, a1 i
	var a2, a3, a4 j
	q = d(0)
	z = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = O
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(k))) = P
	aF = Fn29370(m, k+8, k)
	a = m.M
	if aF == z {
		A = z
		goto c
	}
	aG = Fn38176(m, l0, l1)
	a = m.M
	A = aG
c:
	m.G0 = k + 16
	if A != 0 {
		o = q
		goto a
	}
	B = 0
	aH = m.G0
	l = aH - 16
	m.G0 = l
	Q = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, u(l))) = R
	aI = Fn29370(m, l+8, l)
	a = m.M
	if aI == B {
		C = B
		goto d
	}
	aJ = Fn38176(m, l0, l2)
	a = m.M
	C = aJ
d:
	m.G0 = l + 16
	if C != 0 {
		o = q
		goto a
	}
	E = 0
	aK = m.G0
	n = aK - 16
	m.G0 = n
	S = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = S
	T = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, u(n))) = T
	aL = Fn29370(m, n+8, n)
	a = m.M
	if aL == E {
		F = E
		goto e
	}
	aM = Fn29440(m, l1, l2)
	a = m.M
	F = aM
e:
	m.G0 = n + 16
	if F != 0 {
		o = q
		goto a
	}
	aN = m.G0
	f = aN - 16
	m.G0 = f
	U = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = U
	V = *D(p.Add(a, u(l0)))
	*D(p.Add(a, u(f))) = V
	aO = Fn29370(m, f+8, f)
	a = m.M
	if aO == 0 {
		goto f
	}
	aP = Fn38179(m, l2, l0)
	a = m.M
	G = aP
g:
	m.G0 = f + 16
	if G == 0 {
		goto h
	}
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	Y = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = Y
	Z = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(g))) = Z
	aR = Fn29370(m, g+8, g)
	a = m.M
	if aR == 0 {
		goto i
	}
	aS = Fn29595(m, l2, l1)
	a = m.M
	H = aS
j:
	m.G0 = g + 16
	if H == 0 {
		goto b
	}
	aT = m.G0
	I = 48
	b = aT - I
	m.G0 = b
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	ad = *D(p.Add(a, v(u(l1))+8))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	af = *D(p.Add(a, u(l0)))
	s = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.F64_sub(af, s)
	*D(p.Add(a, v(u(b))+32)) = base.F64_sub(ae, r)
	*D(p.Add(a, v(u(b))+24)) = base.F64_sub(ad, s)
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(ac, r)
	aU = Fn29573(m, b+8, b+40, b+32, b+24, b+16)
	a = m.M
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a2
	ag = *D(p.Add(a, v(u(b))+24))
	ah = *D(p.Add(a, v(u(b))+32))
	ai = *D(p.Add(a, v(u(b))+16))
	aj = *D(p.Add(a, v(u(b))+40))
	m.G0 = b + I
	return base.F64_sub(base.F64_mul(aj, ai), base.F64_mul(ah, ag))
a:
	return o
b:
	a0 = m.G0
	N = 48
	e = a0 - N
	m.G0 = e
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ax = *D(p.Add(a, u(l0)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	az = *D(p.Add(a, v(u(l2))+8))
	y = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = base.F64_sub(az, y)
	*D(p.Add(a, v(u(e))+32)) = base.F64_sub(ay, x)
	*D(p.Add(a, v(u(e))+24)) = base.F64_sub(ax, y)
	*D(p.Add(a, v(u(e))+16)) = base.F64_sub(aw, x)
	a1 = Fn29573(m, e+8, e+40, e+32, e+24, e+16)
	a = m.M
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a4
	aA = *D(p.Add(a, v(u(e))+24))
	aB = *D(p.Add(a, v(u(e))+32))
	aC = *D(p.Add(a, v(u(e))+16))
	aD = *D(p.Add(a, v(u(e))+40))
	m.G0 = e + N
	o = base.F64_sub(base.F64_mul(aD, aC), base.F64_mul(aB, aA))
	goto a
h:
	aV = m.G0
	h = aV - 16
	m.G0 = h
	ak = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ak
	al = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(h))) = al
	aW = Fn29370(m, h+8, h)
	a = m.M
	if aW == 0 {
		goto k
	}
	aX = Fn35463(m, l0, l1)
	a = m.M
	K = aX
l:
	m.G0 = h + 16
	if K == 0 {
		goto b
	}
	aY = m.G0
	L = 48
	c = aY - L
	m.G0 = c
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ap = *D(p.Add(a, v(u(l2))+8))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ar = *D(p.Add(a, v(u(l1))+8))
	w = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.F64_sub(ar, w)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(aq, t)
	*D(p.Add(a, v(u(c))+24)) = base.F64_sub(ap, w)
	*D(p.Add(a, v(u(c))+16)) = base.F64_sub(ao, t)
	aZ = Fn29573(m, c+8, c+40, c+32, c+24, c+16)
	a = m.M
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = a3
	as = *D(p.Add(a, v(u(c))+24))
	at = *D(p.Add(a, v(u(c))+32))
	au = *D(p.Add(a, v(u(c))+16))
	av = *D(p.Add(a, v(u(c))+40))
	m.G0 = c + L
	return base.F64_sub(base.F64_mul(av, au), base.F64_mul(at, as))
f:
	W = *D(p.Add(a, v(u(f))+8))
	X = *D(p.Add(a, u(f)))
	G = base.F64_lt(W, X)
	goto g
i:
	aa = *D(p.Add(a, v(u(g))+8))
	ab = *D(p.Add(a, u(g)))
	H = base.F64_lt(aa, ab)
	goto j
k:
	am = *D(p.Add(a, v(u(h))+8))
	an = *D(p.Add(a, u(h)))
	K = base.F64_lt(am, an)
	goto l
}
func Fn38418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-168))
	d = f + h*168
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn38705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-168))
	d = f + h*168
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn38948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, e, j, k, l, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = g - c
	h = base.I32_div_s(b, i(-168))
	d = f + h*168
	if b == 0 {
	} else {
		base.MemoryCopy(m, d, c, b)
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = e
	j = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, v(u(l1))+4)) = e
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l1))+8)) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l1))+12)) = n
	q = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = q
	return
}
func Fn40427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k, l, n d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(b, v(u(a))+40)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(b, v(u(a))+32)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(b, v(u(a))+24)) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+16)) = k
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, v(u(a))+8)) = l
	Fn40094(m, a+56, a+48, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	n = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8)))
	m.G0 = a + c
	return n
}
func Fn40730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k, l, n d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(b, v(u(a))+40)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(b, v(u(a))+32)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(b, v(u(a))+24)) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+16)) = k
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, v(u(a))+8)) = l
	Fn40731(m, a+56, a+48, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	n = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8)))
	m.G0 = a + c
	return n
}
func Fn40812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k, l, n d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(b, v(u(a))+40)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(b, v(u(a))+32)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(b, v(u(a))+24)) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+16)) = k
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, v(u(a))+8)) = l
	Fn40731(m, a+56, a+48, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	n = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8)))
	m.G0 = a + c
	return n
}
func Fn40820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.M
	var e, c, a i
	var f, g, h, j, k, l, n d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(b, v(u(a))+40)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(b, v(u(a))+32)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(b, v(u(a))+24)) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(b, v(u(a))+16)) = k
	l = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, v(u(a))+8)) = l
	Fn40731(m, a+56, a+48, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	n = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8)))
	m.G0 = a + c
	return n
}
func Fn41099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, d, k, l, e, c, f, n, o, q, r i
	var s, t j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = h
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == k {
		goto b
	}
	l = m.G0
	e = 32
	c = l - e
	m.G0 = c
	f = c + 16
	Fn29839(m, d, f)
	a = m.M
	Fn29839(m, l0, c)
	a = m.M
	n = Fn29840(m, f, c)
	a = m.M
	m.G0 = c + e
	if n == 0 {
		d = d + 24
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	return l3
c:
	return 0
}
func Fn41184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, k, e, l, f, n, c, o, q, g, r, s, t i
	var w, x d
	var y, z j
	h = m.G0
	b = h - 32
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = k
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == l {
		goto b
	}
	f = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(c))) = x
	o = Fn29370(m, c+8, c)
	a = m.M
	if o == f {
		g = f
		goto c
	}
	q = Fn29440(m, e, l0)
	a = m.M
	g = q
c:
	m.G0 = c + 16
	if g == 0 {
		e = e + 24
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	z = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = z
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	m.T0[s].(func(*base.Module, i, i))(m, l3, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
b:
	m.G0 = b + 32
	return l3
d:
	return 0
}
func Fn41191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41349(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, d, h, e, f, k, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch g + -2 {
	case 0:
		goto c
	case 1:
		c = 2
		goto a
	default:
		d = g
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		e = 2
		goto b
	default:
		f = h
	}
f:
	if u(d+-1) < 2 {
		goto g
	}
	if 1 < u(f+-1) {
		goto h
	}
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(l1))+16)) = k
h:
	j = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))) = b(base.B2i32(f != j))
	*B(p.Add(a, v(u(l1))+92)) = b(base.B2i32(d != j))
	return
a:
	*I(p.Add(a, v(u(l1))+32)) = c
	d = c
	goto d
c:
	c = 1
	goto a
b:
	*I(p.Add(a, v(u(l1))+96)) = e
	f = e
	goto f
e:
	e = 1
	goto b
}
func Fn41861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, d, e, j, k i
	c = l3
	if 2147483640 <= u(c) {
		goto b
	}
	if 10 < u(c) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	d = l0
d:
	e = l2 - l1
	if l2 == l1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, e)
a:
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))) = b(j)
	return
b:
	Fn9654(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = c | 7
	g = Fn9012(m, f+1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f + -2147483647
		*I(p.Add(a, u(l0))) = g
		*I(p.Add(a, v(u(l0))+4)) = c
		d = g
		goto d
	}
e:
	return
}
func Fn42642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, ab, ac, ad, ae, c, af, y, z, ag, ah, ai, aj, k, A, ak d
	var H, f, g, Q, b, R, n, S, T, o, U, I, V, W, B, al d
	var C, E, am, an, ao, ap, l, aq, ar, h, q, as, at, au, r, av d
	var J, e d
	var aw, s, K, ax, t, ay, w, L, az, N, X, Y, F, x, G i
	var O, Z, P j
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ae = *D(p.Add(a, v(u(l0))+304))
	c = base.F64_div(ad, ae)
	aw = m.G0
	s = aw - 16
	m.G0 = s
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto g
	}
	if u(K) < 1045430272 {
		k = c
		goto b
	}
	af = Fn11985(m, c, d(0), 0)
	a = m.M
	k = af
b:
	m.G0 = s + 16
	A = base.F64_div(ab, aa)
	ak = *D(p.Add(a, v(u(l0))+312))
	H = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(A, A)))
	f = base.F64_add(base.F64_mul(A, ak), base.F64_mul(k, base.F64_mul(ac, H)))
	O = base.I64_reinterpret_f64(f)
	t = base.I32_wrap_i64(j(v(O)>>32)) & 2147483647
	if u(t) < 1072693248 {
		goto h
	}
	if t+-1072693248|base.I32_wrap_i64(O) != 0 {
		goto i
	}
	B = base.F64_add(base.F64_mul(f, d(1.5707963267948966)), d(7.52316384526264e-37))
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = B
	ay = m.G0
	w = ay - 16
	m.G0 = w
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto j
	}
	if u(L) < 1044816030 {
		l = d(1)
		goto c
	}
	al = Fn11982(m, c, d(0))
	a = m.M
	l = al
c:
	m.G0 = w + 16
	aq = *D(p.Add(a, v(u(l0))+312))
	ar = *D(p.Add(a, v(u(l0))+320))
	h = base.F64_sub(base.F64_mul(k, base.F64_mul(H, aq)), base.F64_mul(A, ar))
	q = base.F64_mul(H, l)
	if base.F64_eq(q, q)&base.F64_eq(h, h) != 0 {
		goto k
	}
	e = base.F64_add(h, q)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = e
	return
g:
	if !(u(K) < 2146435072) {
		k = base.F64_sub(c, c)
		goto b
	}
	ax = Fn11984(m, c, s)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	z = *D(p.Add(a, u(s)))
	switch ax & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	ag = Fn11985(m, z, y, 1)
	a = m.M
	k = ag
	goto b
n:
	aj = Fn11982(m, z, y)
	a = m.M
	k = base.F64_neg(aj)
	goto b
m:
	ai = Fn11985(m, z, y, 1)
	a = m.M
	k = base.F64_neg(ai)
	goto b
l:
	ah = Fn11982(m, z, y)
	a = m.M
	k = ah
	goto b
h:
	if 1071644671 < u(t) {
		goto o
	}
	if u(t+-1048576) < 1044381696 {
		W = f
		goto e
	}
	g = base.F64_mul(f, f)
	B = base.F64_add(base.F64_mul(f, base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), f)
	goto d
i:
	B = base.F64_div(d(0), base.F64_sub(f, f))
	goto d
e:
	B = W
	goto d
o:
	Q = d(1)
	b = base.F64_mul(base.F64_sub(Q, base.F64_abs(f)), d(0.5))
	R = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), Q))
	n = base.F64_sqrt(b)
	if u(t) < 1072640819 {
		goto p
	}
	S = base.F64_add(base.F64_mul(n, R), n)
	I = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(S, S), d(-6.123233995736766e-17)))
q:
	if O < 0 {
		goto r
	}
	V = I
s:
	W = V
	goto e
p:
	T = d(0.7853981633974483)
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	U = base.F64_div(base.F64_sub(b, base.F64_mul(o, o)), base.F64_add(n, o))
	I = base.F64_add(base.F64_sub(base.F64_sub(T, base.F64_add(o, o)), base.F64_sub(base.F64_mul(base.F64_add(n, n), R), base.F64_sub(d(6.123233995736766e-17), base.F64_add(U, U)))), T)
	goto q
r:
	V = base.F64_neg(I)
	goto s
j:
	if !(u(L) < 2146435072) {
		l = base.F64_sub(c, c)
		goto c
	}
	az = Fn11984(m, c, w)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	E = *D(p.Add(a, u(w)))
	switch az & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	am = Fn11982(m, E, C)
	a = m.M
	l = am
	goto c
v:
	ap = Fn11985(m, E, C, 1)
	a = m.M
	l = ap
	goto c
u:
	ao = Fn11982(m, E, C)
	a = m.M
	l = base.F64_neg(ao)
	goto c
t:
	an = Fn11985(m, E, C, 1)
	a = m.M
	l = base.F64_neg(an)
	goto c
k:
	Z = base.I64_reinterpret_f64(q)
	N = base.I32_wrap_i64(j(v(Z) >> 32))
	X = base.I32_wrap_i64(Z)
	if N+-1072693248|X == 0 {
		as = Fn11980(m, h)
		a = m.M
		e = as
		goto a
	}
	Y = i(u(N)>>30) & 2
	P = base.I64_reinterpret_f64(h)
	F = Y | base.I32_wrap_i64(j(v(P)>>63))
	x = base.I32_wrap_i64(j(v(P)>>32)) & 2147483647
	if x|base.I32_wrap_i64(P) != 0 {
		goto w
	}
	switch F {
	default:
		J = h
	case 2:
		goto x
	case 3:
		goto y
	}
f:
	e = J
	goto a
w:
	G = N & 2147483647
	if G|X != 0 {
		goto z
	}
	e = base.F64_copysign(d(1.5707963267948966), h)
	goto a
y:
	e = d(-3.141592653589793)
	goto a
x:
	e = d(3.141592653589793)
	goto a
z:
	if G != 2146435072 {
		goto A
	}
	if x == 2146435072 {
		at = *D(p.Add(a, base.MemoryEA(m, v(u(F<<3)), 9826144, 8)))
		e = at
		goto a
	}
	av = *D(p.Add(a, base.MemoryEA(m, v(u(F<<3)), 9826176, 8)))
	J = av
	goto f
A:
	if x == 2146435072 {
		goto B
	}
	if u(x) <= u(G+67108864) {
		goto C
	}
B:
	e = base.F64_copysign(d(1.5707963267948966), h)
	goto a
C:
	if Y == 0 {
		goto D
	}
	if u(x+67108864) < u(G) {
		r = d(0)
		goto E
	}
D:
	au = Fn11980(m, base.F64_abs(base.F64_div(h, q)))
	a = m.M
	r = au
E:
	switch F {
	default:
		J = r
		goto f
	case 1:
		goto F
	case 2:
		goto G
	case 3:
	}
	e = base.F64_add(base.F64_add(r, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
G:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(r, d(-1.2246467991473532e-16)))
	goto a
F:
	e = base.F64_neg(r)
	goto a
}
func Fn42731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h i
	var j, k, c, l, n, o, e, q, f, r, s, t d
	g = m.G0
	b = g - 16
	m.G0 = b
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	c = base.F64_div(j, k)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = c
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = *D(p.Add(a, u(l0)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	e = base.F64_sqrt(base.F64_add(base.F64_mul(c, c), d(1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_div(l, base.F64_mul(n, base.F64_sub(o, e)))
	q = *D(p.Add(a, v(u(l0))+16))
	f = *D(p.Add(a, u(l4)))
	r = Fn9283(m, base.F64_add(e, f))
	a = m.M
	s = *D(p.Add(a, v(u(l0))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_div(base.F64_sub(base.F64_mul(base.F64_sub(q, e), f), r), s)
	t = Fn42012(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*D(p.Add(a, u(l4))) = t
	m.G0 = b + 16
	return
}
func Fn43568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, l, e, f, n, o, g, q, c i
	var h j
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(18379848), 4)))))
	e = 1
	if l0 == d {
		c = e
		goto a
	}
	if l == 1 {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f == 0 {
		c = 1
		goto a
	}
	Fn43562(m, b, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = 1
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if q != 0 {
		c = g
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	if 1073741824 < v(h) {
		c = g
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = h
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn43578(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, b, k, l, n, o, q, d, r, s, t, w i
	var x j
	_ = s
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	x = m.T0[f].(func(*base.Module, i) j)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = x
	c = l0 + 96
	h = i(*B(p.Add(a, v(u(l0))+272)))
	b = Fn43579(m, l0+80, c, h, l0+88)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 15 {
		goto b
	}
	d = Fn8999(m, b, 11011604, 11147376, -2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	s = Fn43580(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	return b
a:
	return 0
c:
	Fn8590(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn43682(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, h, k, l, n, o, q, f, r, s, g i
	var c j
	_, _ = k, r
	d = 0
	e = l0 + 2472
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2496, 4)))
	if h == d {
		f = d
		goto b
	}
	k = Fn52094(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2604, 4)))
	o = Fn52215(m, n, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
b:
	r = Fn52175(m, l0+2656, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		base.MemoryFill(m, e, i(0), i(184))
		c = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2616, 8))) = c
		*I(p.Add(a, v(u(l0))+2604)) = -1
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+2624)), 0, 8))) = c
		g = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+2632)), 0, 1))) = b(g)
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2636, 8))) = c
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+2644)), 0, 1))) = b(g)
		return f
	}
a:
	return 0
}
func Fn43719(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, b, k, l, n, o, q, d, r, s, t, w i
	var x j
	_ = s
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	x = m.T0[f].(func(*base.Module, i) j)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = x
	c = l0 + 96
	h = i(*B(p.Add(a, v(u(l0))+272)))
	b = Fn43579(m, l0+80, c, h, l0+88)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 15 {
		goto b
	}
	d = Fn8999(m, b, 11011604, 11147376, -2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	s = Fn43580(m, c, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	return b
a:
	return 0
c:
	Fn8590(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn43864(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, d, l, e, n, o i
	_ = n
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	Fn43865(m, l0, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(a, v(u(l0))+49)))
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17821620, 4)))
	if u(k) < 2 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 9958176
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 140
	d = Fn28434(m, l0+112, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))) = b(base.B2i32(d != e))
	if d == e {
		goto b
	}
	n = Fn7950(m, l0+52, 149896, 34)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return l0
a:
	return 0
}
func Fn43990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52590(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 304, 4))) = d
	*I(p.Add(c, v(u(a))+272)) = d
	*J(p.Add(c, v(u(a))+264)) = 0
	*I(p.Add(c, v(u(a))+252)) = d
	f = 1
	*B(p.Add(c, v(u(a))+248)) = b(f)
	*I(p.Add(c, v(u(a))+244)) = d
	*I(p.Add(c, v(u(a))+240)) = 11011188
	*I(p.Add(c, u(a))) = 11011148
	*I(p.Add(c, v(u(a))+232)) = d
	*I(p.Add(c, v(u(a))+284)) = a + 88
	*I(p.Add(c, v(u(a))+280)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+256)) = g & h
	return a
}
func Fn44215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, j, k, l, n, o, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if l2 != 0 {
		goto b
	}
	if b != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+280))
	f = Fn44204(m, l0, l1, l0+140, 1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+280))
	j = *I(p.Add(a, v(u(l0))+284))
	*I(p.Add(a, v(u(l0))+280)) = j
	if f != 0 {
		goto a
	}
	if e != h {
		goto c
	}
a:
	return
c:
	k = *I(p.Add(a, v(u(l0))+136))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if n&1 == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+64))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 5844, 4)))
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = d
	goto a
b:
	*I(p.Add(a, v(u(l0))+280)) = b
	if l2 != 0 {
		goto a
	}
	goto c
d:
	return
}
func Fn44779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, j, l, d, n, b, o, e, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17901720, 4)))
	c = Fn52209(m, h, l2, 16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		g = 1
		goto b
	}
	l = *I(p.Add(a, k[24]))
	d = Fn52209(m, l, l3, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
	return 1
b:
	return g
a:
	return 0
c:
	b = Fn9012(m, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = c
	f = 4
	*I(p.Add(a, v(u(l1))+4)) = b + f
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, v(u(b))+4)) = l1 + f
	g = 0
	goto b
}
func Fn44928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, e, f, b, d, w, g, h, x, k, l, c i
	var n, o, y, z j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = r
	f = t
c:
	b = 0
	if f == b {
		c = b
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	d = f
d:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if n <= o {
		goto e
	}
	w = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(l1))) = g + 16
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if h != 0 {
		d = h
		goto d
	}
	c = b
a:
	return c
b:
	c = 1
	goto a
e:
	y = *J(p.Add(a, u(d)))
	if n < y {
		c = b
		goto a
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if o < z {
		c = b
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(l0))) = k + 16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if l != 0 {
		e = l
		f = d
		goto c
	}
	goto b
	goto b
}
func Fn45212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k i
	var l j
	_, _ = e, h
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn43886(m, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = 4398046512128
	*J(p.Add(b, v(u(a))+16)) = 4611686018427387904
	*I(p.Add(b, v(u(a))+12)) = 1073741824
	*I(p.Add(b, v(u(a))+8)) = 11015168
	e = Fn45213(m, l0+32, a+8, l0, 16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 176, 8))) = 0
	m.G0 = a + 32
	return l0
a:
	return 0
b:
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = Fn43692(m, l0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn45319(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+28))
		g = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return l0
}
func Fn45345(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+40))
		d = *I(p.Add(a, v(u(l0))+48))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+28))
		g = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return l0
}
func Fn45394(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+48))
		d = *I(p.Add(a, v(u(l0))+56))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+43)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+32))
		g = *I(p.Add(a, v(u(l0))+40))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+16))
		k = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return l0
}
func Fn45530(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		d = *I(p.Add(a, v(u(l0))+52))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+28))
		g = *I(p.Add(a, v(u(l0))+36))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		k = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, u(l0)))
		o = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	return l0
}
func Fn45564(m *base.Module, l0 int32) {
	a := m.M
	var d, h, c, e, f, l, g, n, o i
	var q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1496, 1))))
	if h != 1 {
		goto a
	}
	c = 0
b:
	e = l0 + 9720 + c
	if c == 511 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1892+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
	if f != 0 {
		c = c + 1
		goto b
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 2600, 4)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 10248, 8))) = q
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 10264, 4))) = n
	return
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 10248, 8))) = 0
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[25]))), 0, 1))) = b(o)
	return
c:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(l)
	goto d
}
func Fn45688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, l, n, g, h, d, o, q, r, s, e, j, b i
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 1))))
	if l != 0 {
		b = f
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+888))
	if n != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = c + 16
	return b
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		b = f
		goto a
	}
	h = *I(p.Add(a, u(l1)))
	d = h
c:
	o = *I(p.Add(a, v(u(l0))+888))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn15659(m, c+14, o, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))))
	if e != 1 {
		b = e
		goto a
	}
	j = d + 8
	if j != h+g<<3 {
		d = j
		goto c
	}
	b = e
	goto a
d:
	return 0
}
func Fn45735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var j u
	a := m.M
	var k, e, b, l, n, f, o, q, r, c, s, d, t, w, x, g i
	var y, h i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if u(k) <= u(l2) {
		goto a
	}
	e = l0 + 8
	b = l2
b:
	j++
	if j&8191 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, v(u(l0))+4))
	if n < 0 {
		goto c
	}
	f = e
d:
	o = *I(p.Add(a, v(u(l0))+144))
	q = base.I32_rem_u_s(b, o)
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f+q*136, i(92), 4)))))
	if r == 0 {
		d = b
		goto e
	}
	c = b + 1
	s = *I(p.Add(a, v(u(l0))+148))
	if u(c) < u(s) {
		b = c
		goto b
	}
	d = c
e:
	if d != l2 {
		goto f
	}
a:
	t = *I(p.Add(a, v(u(l0))+144))
	return t
f:
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, v(u(l0))+4))
	if x < 0 {
		goto g
	}
	g = e
h:
	y = *I(p.Add(a, v(u(l0))+144))
	h = base.I32_rem_u_s(d+-1, y)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g + h*136
	return h
c:
	f = l
	goto d
g:
	g = w
	goto h
}
func Fn45741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, j, e, l, n, b, o, f, q, r, s, t, w, g i
	var x i
	_, _ = n, x
	h = m.G0
	c = h - 16
	m.G0 = c
	d = l1 + 8320
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[26]))), 0, 1))))
	if j&15 != 0 {
		goto b
	}
	e = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if l == e {
		goto c
	}
b:
	n = Fn9547(m, d, 0)
	a = m.M
c:
	b = Fn9646(m, c+4, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = Fn45720(m, l1+8288, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
d:
	if f != 0 {
		goto e
	}
	g = 0
f:
	x = Fn9550(m, d)
	a = m.M
	m.G0 = c + 16
	return g
a:
	return 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = w
	goto f
}
func Fn45762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, h, l, o, n, e, c, f, q, F, r, G, s, t, k, g i
	var w, d, H, x, K, y, L, N, z, O, P, A, C i
	var Q, D j
	E = m.G0
	h = E - 16
	m.G0 = h
	l = l1 + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto c
	}
	k = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w != 0 {
		A = w
		C = 0
		goto d
	}
	d = Fn9012(m, 28)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	x = l3 + 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = K
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = Q
	D = 0
	*J(p.Add(a, u(l3))) = D
	y = 0
	*I(p.Add(a, u(x))) = y
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = D
	*I(p.Add(a, v(u(d))+8)) = L
	*I(p.Add(a, u(g))) = d
	N = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if z == y {
		goto f
	}
	*I(p.Add(a, u(l1))) = z
f:
	O = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, O, d)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = P + 1
	A = d
	C = 1
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(C)
	*I(p.Add(a, u(l0))) = A
	m.G0 = h + 16
	return
c:
	e = l
	f = o
	n = e
	c = f
b:
	q = c + 16
	F = Fn15126(m, l2, q)
	a = m.M
	if -1 < base.I32_extend8_s(F) {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r != 0 {
		e = c
		f = r
		n = e
		c = f
		goto b
	}
	k = c
	g = c
	goto a
h:
	k = c
	g = s
	goto a
g:
	G = Fn15126(m, q, l2)
	a = m.M
	if -1 < base.I32_extend8_s(G) {
		k = c
		g = n
		goto a
	}
	s = c + 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t != 0 {
		e = s
		f = t
		n = e
		c = f
		goto b
	}
	goto h
e:
	return
}
func Fn46282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if !(u(h) <= u(d)) {
		return 1
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if n == s {
		goto b
	}
	return 0
a:
	return 0
b:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return base.B2i32(u(y) < u(C))
}
func Fn46597(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18385384))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18385384)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn46624(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385380, 4))) = h
	Fn8949(m, 18385384)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18385380, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18385384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn46598(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18385392))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18385392)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48571(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385388, 4))) = h
	Fn8949(m, 18385392)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18385388, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18385392)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn46625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var d, a, e, f, c, g, h, j, k i
	_ = j
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = l2
	Fn46643(m, a+24, l4, l2, 9958345, a+20, a+19)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 28, 4))) = l1
	c = a + 12
	*I(p.Add(b, v(u(a))+20)) = c
	Fn46644(m, a+24, l5, c, 9958345, a+20, a+19)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(b, v(u(a))+24))
	j = Fn12400(m, h+20, l3)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn46692(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var aN, c, r, X, Y, Z, aa, ab, aO, z, aP, A, aQ, C, aR, ac i
	var ad, ae, D, E, af, w, aS, ag, aT, ah, aU, F, aV, G, aW, s i
	var aX, aY, aZ, J, x, ai, aj, k, l, ak, e, al, K, am, an, ao i
	var ap, aq, a0, ar, a1, a2, as, a3, a4, L, a5, N, a6, O, a7, P i
	var a8, Q, a9, R, ba, g, bb, bc, bd, be, bf, t, bg, bh, S, bi i
	var bj, bk, at, bl, bm, d, T, au, bn, f, bo, U, bp, bq, y, av i
	var n, o, br, bs, aw, bt, bu, ax, ay, bv, az, aA, bw, bx, by, q i
	var aB, V, bz, bA, bB, W, bC, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM j
	aN = m.G0
	c = aN - 32
	m.G0 = c
	if 99999999 < v(l1) {
		goto c
	}
	r = base.I32_wrap_i64(l1)
	if 9999 < v(l1) {
		goto d
	}
	X = 100
	Y = base.I32_div_u_s(r, X)
	Z = 1
	aa = Y << (uint(Z) % 32)
	ab = (r - Y*X) << (uint(Z) % 32)
	if v(l1) < 1000 {
		goto e
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aO)
	z = c + 1
f:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aP)
	A = z + 1
g:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aQ)
	C = A + 1
h:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aR)
	q = C + 1
a:
	aB = q - c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	bA = *I(p.Add(a, v(u(V))+12))
	if aB <= bz-bA {
		goto i
	}
	Fn17613(m, V, aB)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto j
	}
i:
	if c == q {
		goto k
	}
	W = c
l:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	aE = 1
	*I(p.Add(a, v(u(aC))+12)) = aD + aE
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))) = b(bC)
	aF = W + aE
	if aF != q {
		W = aF
		goto l
	}
k:
	m.G0 = c + 32
	return 1
c:
	if 9999999999999999 < v(l1) {
		goto m
	}
	aG = 100000000
	aH = base.I64_div_u_s(l1, aG)
	J = base.I32_wrap_i64(aH)
	x = 10000
	ai = base.I32_div_u_s(J, x)
	aj = J - ai*x
	k = 65535
	l = 100
	ak = base.I32_div_u_s(aj&k, l)
	e = 1
	al = (aj - ak*l) & k << (uint(e) % 32)
	K = base.I32_wrap_i64(l1 - aH*aG)
	am = base.I32_div_u_s(K, x)
	an = K - am*x
	ao = base.I32_div_u_s(an&k, l)
	ap = ak << (uint(e) % 32)
	aq = 1000000
	a0 = base.I32_div_u_s(J, aq)
	ar = a0 << (uint(e) % 32)
	a1 = base.I32_div_u_s(K, aq)
	a2 = base.I32_rem_u_s(ai&k, l)
	as = a2 << (uint(e) % 32)
	a3 = base.I32_rem_u_s(am&k, l)
	if v(l1) < 1000000000000000 {
		goto n
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a4)
	L = c + 1
o:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(a5)
	N = L + 1
p:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(a6)
	O = N + 1
q:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(a7)
	P = O + 1
r:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(a8)
	Q = P + 1
s:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(a9)
	R = Q + 1
t:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(ba)
	g = R + 1
u:
	bb = i(*H(p.Add(a, base.MemoryEA(m, v(u((an-ao*l)&k<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 2))) = h(bb)
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(g))+5)) = h(bc)
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(g))+3)) = h(bd)
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(a1<<(uint(e)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(g))+1)) = h(be)
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 10039569, 1))))
	*B(p.Add(a, u(g))) = b(bf)
	q = g + 9
	goto a
d:
	ac = 10000
	ad = base.I32_div_u_s(r, ac)
	ae = r - ad*ac
	D = 65535
	E = 100
	af = base.I32_div_u_s(ae&D, E)
	w = 1
	aS = base.I32_div_u_s(r, i(1000000))
	ag = aS << (uint(w) % 32)
	aT = base.I32_rem_u_s(ad&D, E)
	ah = aT << (uint(w) % 32)
	if v(l1) < 10000000 {
		goto v
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aU)
	F = c + 1
w:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 10039569, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aV)
	G = F + 1
x:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 10039568, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aW)
	s = G + 1
y:
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u((ae-af*E)&D<<(uint(w)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 2))) = h(aX)
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(af<<(uint(w)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(s))+1)) = h(aY)
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 10039569, 1))))
	*B(p.Add(a, u(s))) = b(aZ)
	q = s + 5
	goto a
z:
	if v(l1) < 10 {
		C = c
		goto h
	}
	A = c
	goto g
e:
	if v(l1) < 100 {
		goto z
	}
	z = c
	goto f
A:
	if v(l1) < 100000 {
		s = c
		goto y
	}
	G = c
	goto x
v:
	if v(l1) < 1000000 {
		goto A
	}
	F = c
	goto w
m:
	aI = 10000000000000000
	aJ = base.I64_div_u_s(l1, aI)
	aK = l1 - aJ*aI
	t = base.I32_wrap_i64(aJ)
	if 99999999999999999 < v(l1) {
		goto B
	}
	bg = t | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bg)
	d = c + 1
b:
	aL = 100000000
	aM = base.I64_div_u_s(aK, aL)
	T = base.I32_wrap_i64(aM)
	au = 1000000
	bn = base.I32_div_u_s(T, au)
	f = 1
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(bo)
	U = base.I32_wrap_i64(aK - aM*aL)
	bp = base.I32_div_u_s(U, au)
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))) = h(bq)
	y = 10000
	av = base.I32_div_u_s(T, y)
	n = 65535
	o = 100
	br = base.I32_rem_u_s(av&n, o)
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(br<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(d))+2)) = h(bs)
	aw = base.I32_div_u_s(U, y)
	bt = base.I32_rem_u_s(aw&n, o)
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 2))) = h(bu)
	ax = T - av*y
	ay = base.I32_div_u_s(ax&n, o)
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(d))+4)) = h(bv)
	az = U - aw*y
	aA = base.I32_div_u_s(az&n, o)
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(bw)
	bx = i(*H(p.Add(a, base.MemoryEA(m, v(u((ax-ay*o)&n<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, v(u(d))+6)) = h(bx)
	by = i(*H(p.Add(a, base.MemoryEA(m, v(u((az-aA*o)&n<<(uint(f)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))) = h(by)
	q = d + 16
	goto a
C:
	if v(l1) < 1000000000 {
		g = c
		goto u
	}
	R = c
	goto t
D:
	if v(l1) < 10000000000 {
		goto C
	}
	Q = c
	goto s
E:
	if v(l1) < 100000000000 {
		goto D
	}
	P = c
	goto r
F:
	if v(l1) < 1000000000000 {
		goto E
	}
	O = c
	goto q
G:
	if v(l1) < 10000000000000 {
		goto F
	}
	N = c
	goto p
n:
	if v(l1) < 100000000000000 {
		goto G
	}
	L = c
	goto o
B:
	if !(999999999999999999 < v(l1)) {
		bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(t<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bh)
		d = c + 2
		goto b
	}
	S = base.I32_div_u_s(t, i(100))
	if !(9999999999999999999 < v(l1)) {
		bi = S + 48
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bi)
		bj = base.I32_rem_u_s(t, i(100))
		bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj<<1)), 10039568, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(bk)
		d = c + 3
		goto b
	}
	at = 1
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(S<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(bl)
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u((t-S*100)&65535<<(uint(at)%32))), 10039568, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))) = h(bm)
	d = c + 4
	goto b
j:
	return 0
}
func Fn46726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, d, f, g, h, j, l, n, o, q i
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11022728
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if d == c {
	} else {
		*I(p.Add(a, v(u(b))+4)) = d
	}
	*I(p.Add(a, v(u(l0))+v(k[27]))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, u(l1)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10282684
	l = Fn23960(m, j, f, g, 0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	o = *I(p.Add(a, v(u(l0))+v(k[27])))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[27]))) = q
	m.G0 = b + 16
	return
}
func Fn47491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47165(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47486(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47492(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47488(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47179(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47525(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47531(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47527(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47191(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47552(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47558(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47554(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47203(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47576(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47582(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47578(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47215(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47603(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47609(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47605(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47239(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47630(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47636(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47632(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47251(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47660(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47666(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47662(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47263(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47687(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47693(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47689(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47275(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47711(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47717(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47713(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn47227(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	Fn47741(m, l2, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	h = *I(p.Add(a, v(u(l0))+224))
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17818916, 4)))
	if u(j) < u((g-h)>>2) {
		goto c
	}
	Fn47747(m, l0+224, b+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	Fn47743(m, l2+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47987(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var k, l, c, f, g, h, n, o, q, r, s, t, w, x, e, y i
	var z, A, C, D, E, F, G, d, H, J, K, L i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	if l2 != -1 {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if e == 0 {
			F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
			if F != 1 {
				d = c
			} else {
				G = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(G)
				d = c
			}
		} else {
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
			A = y & (z ^ -1)
			*B(p.Add(a, u(e))) = b(A)
			C = *I(p.Add(a, u(l0)))
			D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
			E = *I(p.Add(a, base.MemoryEA(m, v(u(D+l1<<2)), 0, 4)))
			d = E
		}
		H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
		K = m.T0[J].(func(*base.Module, i, j, i) i)(m, d, l2, 1)
		a = m.M
		L = m.ExcPending
		if L != 0 {
			return 0
		}
		return base.B2i32(K != 0)
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g == f {
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if r != 1 {
		} else {
			s = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(s)
			t = m.G1
			w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = x
		}
	} else {
		h = g + f
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		q = n | o
		*B(p.Add(a, u(h))) = b(q)
	}
	return 0
}
func Fn48005(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388488))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388488)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48006(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388484, 4))) = h
	Fn8949(m, 18388488)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388484, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388488)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48032(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388512))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388512)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48033(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388508, 4))) = h
	Fn8949(m, 18388512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388508, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48037(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388520))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388520)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48038(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388516, 4))) = h
	Fn8949(m, 18388520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388516, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388520)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48044(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388544))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388544)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48045(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388540, 4))) = h
	Fn8949(m, 18388544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388540, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388544)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48053(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388568))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388568)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48054(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388564, 4))) = h
	Fn8949(m, 18388568)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388564, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388568)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48060(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388592))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388592)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48061(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388588, 4))) = h
	Fn8949(m, 18388592)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388588, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388592)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48067(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388616))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388616)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48068(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388612, 4))) = h
	Fn8949(m, 18388616)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388612, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388616)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48079(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388656))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388656)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48080(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388652, 4))) = h
	Fn8949(m, 18388656)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388652, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48086(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388680))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388680)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48087(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388676, 4))) = h
	Fn8949(m, 18388680)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388676, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388680)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48091(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388688))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388688)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48092(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388684, 4))) = h
	Fn8949(m, 18388688)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388684, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388688)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48098(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388712))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388712)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48099(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388708, 4))) = h
	Fn8949(m, 18388712)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388708, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388712)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48105(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388736))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388736)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48106(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388732, 4))) = h
	Fn8949(m, 18388736)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388732, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388736)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48112(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388760))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388760)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48113(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388756, 4))) = h
	Fn8949(m, 18388760)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388756, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388760)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48119(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388784))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388784)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48120(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388780, 4))) = h
	Fn8949(m, 18388784)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388780, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388784)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48126(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388808))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388808)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48127(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388804, 4))) = h
	Fn8949(m, 18388808)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388804, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388808)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48133(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388832))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388832)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48134(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388828, 4))) = h
	Fn8949(m, 18388832)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388828, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388832)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48140(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388856))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388856)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48141(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388852, 4))) = h
	Fn8949(m, 18388856)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388852, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388856)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48147(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388880))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388880)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48148(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388876, 4))) = h
	Fn8949(m, 18388880)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388876, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388880)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48154(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388904))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388904)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48155(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388900, 4))) = h
	Fn8949(m, 18388904)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388900, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48161(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388928))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388928)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48162(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388924, 4))) = h
	Fn8949(m, 18388928)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388924, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388928)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48168(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388952))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388952)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48169(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388948, 4))) = h
	Fn8949(m, 18388952)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388948, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388952)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48175(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18388976))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18388976)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48176(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388972, 4))) = h
	Fn8949(m, 18388976)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388972, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18388976)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48182(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389000))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389000)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48183(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18388996, 4))) = h
	Fn8949(m, 18389000)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18388996, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389000)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48187(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389008))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389008)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48188(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389004, 4))) = h
	Fn8949(m, 18389008)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389004, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389008)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48192(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389016))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389016)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48193(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389012, 4))) = h
	Fn8949(m, 18389016)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389012, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389016)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48197(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389024))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48198(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA32(m, 0, 18389020, 18389024))) = h
	Fn8949(m, 18389024)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA32(m, 0, 18389020, 18389024)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48204(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389048))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389048)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48205(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389044, 4))) = h
	Fn8949(m, 18389048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389044, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48211(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389072))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389072)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48212(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389068, 4))) = h
	Fn8949(m, 18389072)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389068, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389072)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48219(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389096))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389096)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48220(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389092, 4))) = h
	Fn8949(m, 18389096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389092, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389096)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48223(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389104))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389104)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48224(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389100, 4))) = h
	Fn8949(m, 18389104)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389100, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389104)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48239(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389144))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389144)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48240(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389140, 4))) = h
	Fn8949(m, 18389144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389140, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48246(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389168))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389168)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48247(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389164, 4))) = h
	Fn8949(m, 18389168)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389164, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48254(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389192))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389192)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48255(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389188, 4))) = h
	Fn8949(m, 18389192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389188, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48261(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389216))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389216)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48262(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389212, 4))) = h
	Fn8949(m, 18389216)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389212, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389216)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48275(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389256))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389256)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48276(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389252, 4))) = h
	Fn8949(m, 18389256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389252, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48292(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389312))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389312)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48293(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389308, 4))) = h
	Fn8949(m, 18389312)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389308, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389312)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48299(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389336))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389336)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48300(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389332, 4))) = h
	Fn8949(m, 18389336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389332, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389336)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48306(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389360))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389360)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48307(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389356, 4))) = h
	Fn8949(m, 18389360)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389356, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389360)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48313(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389384))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389384)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48314(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389380, 4))) = h
	Fn8949(m, 18389384)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389380, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48320(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389408))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389408)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48321(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389404, 4))) = h
	Fn8949(m, 18389408)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389404, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389408)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 84)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48325(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389416))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389416)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48326(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389412, 4))) = h
	Fn8949(m, 18389416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389412, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389416)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48356(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n, o, q i
	var r j
	_ = h
	c = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389424))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389424)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn9013(m, 316, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = Fn48357(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18389420, 4))) = b
	Fn8949(m, 18389424)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18389420, 4)))
	return q
a:
	return 0
d:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, b)
	a = m.M
	Fn8950(m, 18389424)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn48375(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389432))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389432)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48376(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389428, 4))) = h
	Fn8949(m, 18389432)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389428, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389432)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48388(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389448))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389448)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48389(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389444, 4))) = h
	Fn8949(m, 18389448)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389444, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389448)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48400(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n, o, q i
	var r j
	_ = h
	c = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389464))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389464)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn9013(m, 356, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = Fn48401(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18389460, 4))) = b
	Fn8949(m, 18389464)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18389460, 4)))
	return q
a:
	return 0
d:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, b)
	a = m.M
	Fn8950(m, 18389464)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn48421(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389472))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389472)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48422(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389468, 4))) = h
	Fn8949(m, 18389472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389468, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389472)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48430(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389480))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389480)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48431(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389476, 4))) = h
	Fn8949(m, 18389480)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389476, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389480)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48434(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389488))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389488)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48435(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389484, 4))) = h
	Fn8949(m, 18389488)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389484, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389488)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48450(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389512))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389512)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48451(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389508, 4))) = h
	Fn8949(m, 18389512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389508, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48455(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389520))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389520)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48454(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389516, 4))) = h
	Fn8949(m, 18389520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389516, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389520)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 320)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48481(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389528))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389528)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48482(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389524, 4))) = h
	Fn8949(m, 18389528)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389524, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389528)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48485(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389536))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389536)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48486(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389532, 4))) = h
	Fn8949(m, 18389536)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389532, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389536)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48490(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389544))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389544)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48489(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389540, 4))) = h
	Fn8949(m, 18389544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389540, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389544)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48497(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389552))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389552)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48498(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389548, 4))) = h
	Fn8949(m, 18389552)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389548, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389552)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48515(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389568))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389568)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48516(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389564, 4))) = h
	Fn8949(m, 18389568)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389564, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389568)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48523(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389576))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389576)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48524(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389572, 4))) = h
	Fn8949(m, 18389576)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389572, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389576)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48531(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389584))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389584)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48530(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389580, 4))) = h
	Fn8949(m, 18389584)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389580, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389584)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 320)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48542(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389592))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389592)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48543(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389588, 4))) = h
	Fn8949(m, 18389592)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389588, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389592)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48559(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389608))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389608)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 312)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48560(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389604, 4))) = h
	Fn8949(m, 18389608)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389604, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389608)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48563(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389616))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389616)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 316)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn48564(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389612, 4))) = h
	Fn8949(m, 18389616)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18389612, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 18389616)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 316)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn48580(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n, o, q i
	var r j
	_ = h
	c = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389624))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389624)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn9013(m, 316, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = Fn48581(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18389620, 4))) = b
	Fn8949(m, 18389624)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18389620, 4)))
	return q
a:
	return 0
d:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, b)
	a = m.M
	Fn8950(m, 18389624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn48589(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, b, g, h, k, l, n, o, q i
	var r j
	_ = h
	c = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(18389632))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 18389632)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn9013(m, 312, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = Fn48590(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18389628, 4))) = b
	Fn8949(m, 18389632)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18389628, 4)))
	return q
a:
	return 0
d:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, b)
	a = m.M
	Fn8950(m, 18389632)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn50603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, f, n, o, q, r, s, d, e, t, w, x, y, g i
	var z, A, C, h, D, E, F, G, H i
	var K, L, N j
	k = m.G0
	c = k - 16
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if l < 0 {
		goto d
	}
	f = 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = n
	K = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = K
e:
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(s)
	d = l0 + 56
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	t = i(*B(p.Add(a, v(u(c))+12)))
	if e != t {
		goto f
	}
	if e == 0 {
		goto a
	}
	w = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(d)))
	Fn9058(m, x)
	a = m.M
g:
	L = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = L
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4))) = y
	g = 0
	*B(p.Add(a, v(u(c))+11)) = b(g)
	*B(p.Add(a, u(c))) = b(g)
b:
	F = i(*B(p.Add(a, v(u(c))+12)))
	if F != 1 {
		goto c
	}
	G = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < G {
		goto c
	}
	H = *I(p.Add(a, u(c)))
	Fn9058(m, H)
	a = m.M
c:
	m.G0 = c + 16
	return
d:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	Fn16351(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto e
	}
	return
a:
	goto b
f:
	if e == 0 {
		goto h
	}
	z = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, u(d)))
	Fn9058(m, A)
	a = m.M
i:
	C = 0
	*B(p.Add(a, v(u(d))+12)) = b(C)
	goto b
h:
	N = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = N
	h = c + 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4))) = D
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(h))) = 0
	E = 1
	*B(p.Add(a, v(u(d))+12)) = b(E)
	goto a
}
func Fn50632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, f, n, o, q, r, s, d, e, t, w, x, y, g i
	var z, A, C, h, D, E, F, G, H i
	var K, L, N j
	k = m.G0
	c = k - 16
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if l < 0 {
		goto d
	}
	f = 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = n
	K = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = K
e:
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(s)
	d = l0 + 96
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	t = i(*B(p.Add(a, v(u(c))+12)))
	if e != t {
		goto f
	}
	if e == 0 {
		goto a
	}
	w = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(d)))
	Fn9058(m, x)
	a = m.M
g:
	L = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = L
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 4))) = y
	g = 0
	*B(p.Add(a, v(u(c))+11)) = b(g)
	*B(p.Add(a, u(c))) = b(g)
b:
	F = i(*B(p.Add(a, v(u(c))+12)))
	if F != 1 {
		goto c
	}
	G = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < G {
		goto c
	}
	H = *I(p.Add(a, u(c)))
	Fn9058(m, H)
	a = m.M
c:
	m.G0 = c + 16
	return
d:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	Fn16351(m, c, o, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto e
	}
	return
a:
	goto b
f:
	if e == 0 {
		goto h
	}
	z = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, u(d)))
	Fn9058(m, A)
	a = m.M
i:
	C = 0
	*B(p.Add(a, v(u(d))+12)) = b(C)
	goto b
h:
	N = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = N
	h = c + 8
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 4))) = D
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(h))) = 0
	E = 1
	*B(p.Add(a, v(u(d))+12)) = b(E)
	goto a
}
func Fn52517(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r i
	_ = o
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 219)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = Fn52553(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	l = *I(p.Add(a, k[28]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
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
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, h, e, k, l, d, n, t, o, b, q, w, x, f, r i
	var y, g i
	var z j
	_ = z
	s = m.G0
	c = s - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	h = 1
	if l1 == 0 {
		g = h
		goto a
	}
	e = 18402920
	k = *I(p.Add(a, base.MemoryEA(m, 18402916, 4, 4)))
	if k == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	d = k
	n = e
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = Fn9471(m, t, l)
	a = m.M
	if o < 0 {
		goto d
	}
	b = d
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(o)>>29)&4)), 0, 4)))
	if q != 0 {
		d = q
		n = b
		goto c
	}
	if b == e {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	x = Fn9471(m, l, w)
	a = m.M
	if -1 < x {
		f = b
		goto f
	}
b:
	f = e
f:
	if f == 18402920 {
		g = h
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	z = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, r, i(8), 8))), base.Ui64(j(1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = y
	g = 0
a:
	m.G0 = c + 16
	return g
d:
	b = n
	goto e
}
func Fn52661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d j
	var e, f, c, k, l, n, o, g, q, r i
	_ = n
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	if u(e) < u(f) {
		d = 0
	} else {
		d = h - base.I64_extend_i32_s(e-f)
	}
	if v(base.I64_extend_i32_u(l2)) <= v(d) {
		c = Fn52206(m, l2+1, l3)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		if c != 0 {
			if l2 == 0 {
				g = c
			} else {
				l = *I(p.Add(a, v(u(l0))+4))
				n = Fn9466(m, c, l, l2)
				a = m.M
				o = *I(p.Add(a, u(l1)))
				g = o
			}
			q = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(g+l2)), 0, 1))) = b(q)
			r = *I(p.Add(a, v(u(l0))+4))
			*I(p.Add(a, v(u(l0))+4)) = r + l2
			return
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 19271
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
	return
}
func Fn52662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, h, k, c, f, l, n i
	var o, q, g, r j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	if u(d) < u(e) {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if o != base.I64_extend_i32_s(d-e) {
		goto b
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
	return
b:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	k = *I(p.Add(a, v(u(l0))+4))
	c = k + 1
	*I(p.Add(a, v(u(l0))+4)) = c
	q = *J(p.Add(a, v(u(l0))+16))
	f = *I(p.Add(a, u(l0)))
	if u(c) < u(f) {
		goto c
	}
	g = q - base.I64_extend_i32_s(c-f)
d:
	r = j(*B(p.Add(a, u(l2))))
	if !(v(r) <= v(g)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	l = *I(p.Add(a, v(u(l0))+4))
	n = i(*B(p.Add(a, u(l2))))
	*I(p.Add(a, v(u(l0))+4)) = l + n
	return
c:
	g = 0
	goto d
}
func Fn52780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, e, r, c, f, s, t, g, d, h, k, l, w, n i
	var o, x j
	q = m.G0
	b = q - 16
	m.G0 = b
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == 0 {
		goto a
	}
	r = *I(p.Add(a, u(l1)))
	c = r
	f = e * 12
b:
	Fn52781(m, b+8, l0, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	n = f + -12
	if n != 0 {
		c = c + 12
		f = n
		goto b
	}
a:
	m.G0 = b + 16
	return l0
c:
	t = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto d
	}
	d = g
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, d, 20)
	a = m.M
	if h != 0 {
		d = h
		goto e
	}
d:
	k = *I(p.Add(a, u(l0)))
	l = 0
	*I(p.Add(a, u(l0))) = l
	if k == l {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, k, w<<2)
	a = m.M
f:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn52798(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, l, n, c, o, b, q, e, r, s i
	var f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	h = *I(p.Add(a, v(u(l0))+v(k[29])))
	if h < 0 {
		goto b
	}
	d = l0 + 4604
c:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18403156, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	c = d + n*36
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if o != 0 {
		goto d
	}
	b = Fn9055(m, 24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*I(p.Add(a, u(b))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*I(p.Add(a, u(c))) = b
	*I(p.Add(a, v(u(b))+4)) = b + 8
d:
	return c
e:
	e = Fn9036(m, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706628
	Fn9040(m, e, 9706744, 3542)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = g
	goto c
a:
	return 0
}
func Fn52804(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, j, k, l, n, o, q, e i
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = Fn9478(m, l0)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i, i) i)(m, d, l0, l0+g, 64, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	if n != 0 {
		goto b
	}
	o = Fn9478(m, l0)
	a = m.M
	if k == o {
		e = c
		goto c
	}
b:
	*I(p.Add(a, u(b))) = l0
	Fn52178(m, 1059, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 1
c:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn52942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, e, f, g, j, o, k, c, l, q i
	d = 6
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))))
	e = i(u(l1)>>(uint(d)%32)) & 15
	if e != 0 {
		f = i(512) << (uint(e) % 32)
	} else {
		f = 16384
	}
	g = f & 130560
	j = n<<16&-131072 | g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = i(u(l1)>>1) & 15
	if k != 0 {
		c = j | 131072
		l = i(512) << (uint(k) % 32) & 130048
	} else {
		c = j & 16645632
		l = g
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(c)
	q = i(u(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+6)), 0, 1))) = b(q)
	*I(p.Add(a, u(l0))) = l | o&-131072
	return l0
}
func Fn53149(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, c, d, h i
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11149648
	Fn54875(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+16)) = 0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		goto d
	}
	Fn9058(m, d)
	a = m.M
	*I(p.Add(a, v(u(l0))+24)) = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 4
	Fn53184(m, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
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
}
func Fn53311(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var n, o, q, r, c i
	var a, d, e, f, g, h, k, l j
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 21, 1))))
	o = i(*B(p.Add(b, v(u(l0))+20)))
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 22, 1))))
	r = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if n<<16|o<<24|q<<8|r&254 != 4 {
		c = 0
	} else {
		a = *J(p.Add(b, u(l0)))
		d = 56
		e = 65280
		f = 40
		g = 16711680
		h = 24
		k = 4278190080
		l = 8
		c = base.B2i32(a<<(uint(d)%64)|a&e<<(uint(f)%64)|(a&g<<(uint(h)%64)|a&k<<(uint(l)%64))|(j(v(a)>>(uint(l)%64))&k|j(v(a)>>(uint(h)%64))&g|(j(v(a)>>(uint(f)%64))&e|j(v(a)>>(uint(d)%64)))) == l1)
	}
	return c
}
func Fn53689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, e, r, c, f, s, t, g, d, h, k, l, w, n i
	var o, x j
	q = m.G0
	b = q - 16
	m.G0 = b
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == 0 {
		goto a
	}
	r = *I(p.Add(a, u(l1)))
	c = r
	f = e * 12
b:
	Fn53690(m, b+8, l0, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	n = f + -12
	if n != 0 {
		c = c + 12
		f = n
		goto b
	}
a:
	m.G0 = b + 16
	return l0
c:
	t = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto d
	}
	d = g
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, d, 20)
	a = m.M
	if h != 0 {
		d = h
		goto e
	}
d:
	k = *I(p.Add(a, u(l0)))
	l = 0
	*I(p.Add(a, u(l0))) = l
	if k == l {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, k, w<<2)
	a = m.M
f:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn53977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, d, b, e, k, w, c, l, f, x, g, n, o, q, y i
	var z, r, A, s, t i
	_ = x
	h = 0
	j = l0 + 4
	d = l2
	b = 1
	e = h
	k = h
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = w
	l = j
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	x = base.B2i32(f < b)
	if f < b {
		goto c
	}
	g = c
d:
	if f < b {
		goto e
	}
	n = 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 4)))
	if o != 0 {
		c = o
		l = g
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	r = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, q, l1, d, 16384-e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	s = r + e
	t = 1
	if k&t == 0 {
		d = d + r
		b = 2
		e = s
		k = t
		goto a
	}
	return s
c:
	g = l
	goto d
e:
	n = 4
	goto f
g:
	return 0
}
func Fn54082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, c, b, g, h, l, n i
	var o, q j
	_ = f
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if d&128 != 0 {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if e != 1 {
		goto c
	}
	f = 0
	c = *I(p.Add(a, k[30]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = base.I64_extend_i32_u(c)
	*I(p.Add(a, k[30])) = c + 1
a:
	n = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = n
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 440, 8))) = q
	return
b:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(108), 4)))))
	if h == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = o + 1
	goto a
c:
	b = 0
	Fn54887(m, b, l1, b, l0, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
	return
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 1
	goto a
}
func Fn54327(m *base.Module, l0 int32) {
	a := m.M
	var e, b, l, f, c, n, o, q, r, s, g, t, d, h, w i
	var k j
	_ = r
	e = 0
	b = Fn59055(m, e, 100, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = b + 16
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = k
	c = b + 24
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	*I(p.Add(a, u(f))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	q = o + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(q))
b:
	r = Fn54324(m, l0, b, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	d = g
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto d
	}
c:
	return
a:
	return
}
func Fn54338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, n, c, f, g, h, o, q, r, s, j i
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(d)
	k = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, v(u(l0))+8))
	switch (k+-1)&e + -99 {
	case 0, 2:
		goto a
	default:
	}
	q = Fn54331(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 0
	*B(p.Add(a, v(u(l0))+92)) = b(s)
	*I(p.Add(a, v(u(l0))+8)) = q
c:
	j = 1
d:
	return j
a:
	l = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	f = 24
	g = 65280
	h = 8
	if c<<(uint(f)%32)|c&g<<(uint(h)%32)|(i(u(c)>>(uint(h)%32))&g|i(u(c)>>(uint(f)%32))) == -1 {
		j = d
		goto d
	}
	Fn54337(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
b:
	return 0
}
func Fn54661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, c, l, n, d, e, f, o i
	var q j
	if u(l3) < u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = (l3 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	return f
c:
	Fn58989(m, 362815, 501720, 71)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	f = d + e
	goto e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn54719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, c, l, n, d, e, f, o i
	var q j
	if u(l3) < u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = (l3 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	return f
c:
	Fn58989(m, 362815, 501720, 71)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	f = d + e
	goto e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn55211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, c, l, n, d, e, f, o i
	var q j
	if u(l3) < u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = (l3 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	return f
c:
	Fn58989(m, 362815, 501720, 71)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	f = d + e
	goto e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn55325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, e, j, f, k, g, l, n, o, q, r, s, t, b, w i
	var x, c i
	Fn55300(m, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if u(j) <= u(d) {
		c = 1502
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+20))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 2))))
	g = k * 20
	if g == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+d<<2)), 0, 4)))
	base.MemoryCopy(m, l, o, g)
c:
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+20))
	s = *I(p.Add(a, v(u(l0))+28))
	t = *I(p.Add(a, v(u(l0))+16))
	b = Fn55294(m, q, r, s, 0, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	if b != 10 {
		c = b
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = x
	c = 10
b:
	return c
a:
	return 0
}
func Fn55448(m *base.Module, l0 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q i
	var r j
	d = m.G0
	c = d - 16
	m.G0 = c
	b = Fn9646(m, c+4, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn55445(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, u(b)))
	q = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, o, q&2147483647)
	a = m.M
c:
	m.G0 = c + 16
	return
b:
	g = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, u(b)))
	l = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, k, l&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn55512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, a, b, c, f, g i
	if u(l2) < 12 {
	} else {
		e = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 4)))
		a = 24
		b = 65280
		c = 8
		*I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4))) = e<<(uint(a)%32) | e&b<<(uint(c)%32) | (i(u(e)>>(uint(c)%32))&b | i(u(e)>>(uint(a)%32)))
		f = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4))) = f<<(uint(a)%32) | f&b<<(uint(c)%32) | (i(u(f)>>(uint(c)%32))&b | i(u(f)>>(uint(a)%32)))
		g = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4))) = g<<(uint(a)%32) | g&b<<(uint(c)%32) | (i(u(g)>>(uint(c)%32))&b | i(u(g)>>(uint(a)%32)))
	}
	return base.B2i32(11 < u(l2))
}
func Fn55614(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q i
	var r j
	_ = o
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 226
	*I(p.Add(a, v(u(b))+8)) = 504916
	r = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = r
	Fn52839(m, l0+20, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+60)) = e + -1
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(f))
	g = base.AtomicLoad32_8u(m, l0, i(48))
	if g != 1 {
		goto b
	}
	h = 0
	base.AtomicStore32_8(m, l0, i(48), h)
	l = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = q + 1
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn55616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, c, k, d, e, l, f i
	var n j
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 251
	*I(p.Add(a, v(u(b))+8)) = 504916
	n = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = n
	Fn52839(m, l1+20, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = k
	d = 0
	e = Fn55617(m, c, 3, d, d, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4))) = l2
	*I(p.Add(a, v(u(f))+68)) = l2
b:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn55632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, t, w, n, o, c, d, e, x, y, z, q, A, B, C, D i
	var E, r, s, f, g, h, F, j, k, b i
	l = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	switch t + -2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		b = l
	}
a:
	return b
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if l1 != q+-1 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	k = B
b:
	b = k
	goto a
e:
	y = Fn55629(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	return y
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	n = *I(p.Add(a, v(u(l0))+96))
	o = (w - n) >> 2
	if u(o) <= u(l3) {
		b = l
		goto a
	}
	c = n + l3<<2
	d = l3 ^ -1 + o
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		b = e
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if u(x) < u(l1) {
		c = c + 4
		d = d + -1
		goto i
	}
	b = e
	goto a
h:
	return 0
g:
	if l1 == q {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
		k = D
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	r = *I(p.Add(a, v(u(l0))+312))
	s = (E - r) >> 2
	if u(s) <= u(l3) {
		j = 0
		goto c
	}
	f = r + l3<<2
	g = l3 ^ -1 + s
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		j = h
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	if u(F) < u(l1) {
		f = f + 4
		g = g + -1
		goto j
	}
	j = h
c:
	k = j
	goto b
}
func Fn55633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, k, l, n, o, g, h, b, c, d, q, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if l1 == f+-1 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		return k
	}
	if l1 == f {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 4)))
		return n
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	g = *I(p.Add(a, v(u(l0))+312))
	h = (o - g) >> 2
	if u(h) <= u(l2) {
		e = 0
		goto a
	}
	b = g + l2<<2
	c = l2 ^ -1 + h
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		e = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if u(q) < u(l1) {
		b = b + 4
		c = c + -1
		goto b
	}
	e = d
a:
	return e
}
func Fn55650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, d, e, k, l, n, c, o, f, q, g, r, s, t, w i
	var x i
	_, _, _, _ = k, o, s, w
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < h {
		goto c
	}
	j = *I(p.Add(a, u(l1)))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(d)
	*I(p.Add(a, v(u(l1))+4)) = d
d:
	if l0 == 0 {
		goto b
	}
	k = Fn7951(m, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	c = i(*S(p.Add(a, v(u(l1))+11)))
	o = base.B2i32(c < 0)
	if c < 0 {
		goto e
	}
	f = l1
f:
	q = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto g
	}
	g = c
h:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+g+-1)), 0, 1))))
	if r == 47 {
		goto b
	}
	s = Fn7953(m, l1, 1089853, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = Fn7953(m, l1, 11164368, 17)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
c:
	e = 0
	*B(p.Add(a, v(u(l1))+11)) = b(e)
	*B(p.Add(a, u(l1))) = b(e)
	goto d
a:
	return
e:
	f = n
	goto f
g:
	g = q
	goto h
}
func Fn55811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, c, l, n, d, e, f, o i
	var q j
	if u(l3) < u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = (l3 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	return f
c:
	Fn58989(m, 362815, 501720, 71)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	f = d + e
	goto e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn55868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, g, h, b, j, f, k, c, l i
	d = 0
	if u(l1) < 2 {
		c = d
		goto a
	}
	e = l1 + -2
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	if g != 0 {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+l1+-1)), 0, 1))))
	if h != 0 {
		c = d
		goto a
	}
	b = Fn9055(m, 48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, v(u(b))+12)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	*J(p.Add(a, v(u(b))+24)) = 4294967296
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, u(b))) = f
	Fn55865(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = b
a:
	return c
c:
	Fn55863(m, 1466879)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn55881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, g, h, b, j, f, k, c, l i
	d = 0
	if u(l1) < 2 {
		c = d
		goto a
	}
	e = l1 + -2
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	if g != 0 {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+l1+-1)), 0, 1))))
	if h != 0 {
		c = d
		goto a
	}
	b = Fn9055(m, 48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, v(u(b))+12)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	*J(p.Add(a, v(u(b))+24)) = 4294967296
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, u(b))) = f
	Fn55878(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = b
a:
	return c
c:
	Fn55876(m, 1466834)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn56044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, f, g, s, h, t, w, x, y, z, A, C, D, E i
	var F, e, G, k, d, c, H, K, L, N, l, O, P, Q, R, S i
	var n, T, U, V i
	var W j
	Fn56006(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 != 0 {
		f = l2
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 56, 4)))
	f = r
c:
	g = Fn52915(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto b
	}
	h = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 257, 1))))
	if t != 0 {
		e = h
		goto b
	}
	if l2 == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 4)))
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 760, 4)))
	m.T0[z].(func(*base.Module, i, i, i))(m, l0, x, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	D = Fn14803(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		e = h
		goto b
	}
	Fn52904(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 137
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(G) <= u(l1) {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = k + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = K
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = W
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = L
	N = i(*B(p.Add(a, v(u(l0))+624)))
	if N != 0 {
		goto f
	}
	l = 0
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+l<<5)), 8, 4))) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = P
	Q = *I(p.Add(a, v(u(l0))+504))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 1))))
	if R&1 != 0 {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	n = S + i(u(l1)>>3)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	U = T & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(n))) = b(U)
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(V)
h:
	*I(p.Add(a, v(u(l0))+576)) = l1
e:
	return e
a:
	return 0
f:
	l = l1
	goto g
}
func Fn56450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, f, g, n, o, q, d, r, s, t, w, h i
	var e, k, x, y j
	l = m.G0
	c = l - 32
	m.G0 = c
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	if f&1 == 0 {
		goto c
	}
	g = f
d:
	n = g | 2
	*B(p.Add(a, v(u(l0))+272)) = b(n)
	Fn58109(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 250000000
	q = m.G0
	d = q - 16
	m.G0 = d
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	if e < 1 {
		goto b
	}
	k = base.I64_div_u_s(e, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = k
	x = k*3294967296 + e
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(x)
	r = m.G1
e:
	s = Fn9094(m, d, d)
	a = m.M
	if s != -1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4)))
	if t == 27 {
		goto e
	}
b:
	m.G0 = d + 16
	*I(p.Add(a, v(u(c))+20)) = 205
	*I(p.Add(a, v(u(c))+16)) = 513693
	y = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = y
	Fn58108(m, l1, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(l0))+272)))
	if h&1 != 0 {
		g = h
		goto d
	}
c:
	m.G0 = c + 32
	return
a:
	return
}
func Fn56523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, n, h, k, c, a, d, l, o, q, r, e, f i
	var s, t, w j
	g = l0 + 4
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n != 0 {
		goto e
	}
	e = g
	f = g
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	return f
e:
	s = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
	h = *I(p.Add(b, u(l2)))
	c = g
	d = n
	k = c
	a = d
b:
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	if u(h) < u(l) {
		goto f
	}
	if h != l {
		goto c
	}
	t = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(t) <= v(s) {
		goto c
	}
f:
	o = *I(p.Add(b, u(a)))
	if o != 0 {
		c = a
		d = o
		k = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
d:
	e = a
	f = q
	goto a
c:
	if u(l) < u(h) {
		goto g
	}
	w = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	if v(s) <= v(w) {
		e = a
		f = k
		goto a
	}
g:
	q = a + 4
	r = *I(p.Add(b, v(u(a))+4))
	if r != 0 {
		c = q
		d = r
		k = c
		a = d
		goto b
	}
	goto d
	goto d
}
func Fn56532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, c, l, n, d, e, f, o i
	var q j
	if u(l3) < u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = (l3 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	return f
c:
	Fn58989(m, 362815, 501720, 71)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	f = d + e
	goto e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn56652(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, e, h, d, f, j, c, k, l, n, o i
	_ = l
	g = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1156, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	d = e
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f != 0 {
		d = f
		goto c
	}
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1216, 4)))
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1220, 4))) = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1224, 4)))
	Fn9018(m, c, k-c)
	a = m.M
d:
	l = Fn53157(m, l0+8)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l0
	}
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn56737(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, j, b, c, k, l, n, o, q, r, s, t, w i
	var x, y i
	Fn56738(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn56739(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn56736(m, f+12, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 2))) = h(c)
	k = *I(p.Add(a, v(u(l0))+4))
	Fn57544(m, b+28, 6, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, n+40, 0, 4, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, r+48, -1, 4, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, w+52, 0, 2, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
}
func Fn56785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, o, d, q, r, s, t, e, c, f, w, g, x i
	var y j
	_ = r
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	d = i(u(o)>>1) & 15
	if d != 0 {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, u(l0))) = q&-131072 | i(512)<<(uint(d)%32)&130048
		r = 0
		s = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		e = (s | t<<16) & 131071
		if e != 0 {
			c = e | 131072
		} else {
			c = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(c)
		f = l0 + 6
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		g = 16
		x = i(u(w<<(uint(g)%32)&16515072|c) >> (uint(g) % 32))
		*B(p.Add(a, u(f))) = b(x)
		return
	}
	y = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = y
	return
}
func Fn56903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b j
	var c, g, h, k, l, n, d, e, o, q, f, r i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	*I(p.Add(a, v(u(l0))+8)) = l4
	*J(p.Add(a, u(l0))) = 0
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l3
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b&4294967295*1048577 + j(v(b)>>32) ^ 1653893711
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 42, 1))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 1))))
	if base.B2i32(g < 0) == k&1 {
		goto b
	}
	Fn54441(m, l2, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn58989(m, 0, 338796, 159)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *I(p.Add(a, v(u(l0))+8))
	if d&24576 == 0 {
		goto c
	}
	if d&8192 != 0 {
		goto d
	}
	e = 1
e:
	f = e
f:
	*I(p.Add(a, v(u(l0))+12)) = f
	r = *I(p.Add(a, v(u(l0))+32))
	if r != 1 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = d & -1537
g:
	return l0
a:
	return 0
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	q = i(*B(p.Add(a, v(u(c))+42)))
	f = i(u(o|q<<8&32512+64)>>3) + 1
	goto f
d:
	e = 12
	goto e
}
func Fn56933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, l, n, b, e, f, g, c, h i
	var o, q j
	d = 0
	k = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	if l1 == d {
		goto a
	}
	Fn57039(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	f = l1 << 3
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	g = f
	c = e
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = q
	h = g + -8
	if h != 0 {
		g = h
		c = c + 8
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = e + f
a:
	return l0
b:
	n = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	Fn9058(m, b)
	a = m.M
d:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	return 0
}
func Fn56993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, l, n, o, q, r, s, f, t i
	var g, h, w j
	_, _ = o, t
	c = i(1) << (uint(l1&7) % 32)
	d = l0 + i(u(l1)>>3)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	if c&e == 0 {
	} else {
		l = e & i(j(c)^j(i(-1)))
		*B(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 1))) = b(l)
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		o = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(192), 4))), base.Ui32(i(1))))
	}
	Fn56994(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	r = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427021, 1))))
	if s&128 == r {
	} else {
		f = 0
		t = 18428536
		g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(18428536), 8)))))
		h = g + 1
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(18428536), 8))), v(h))
		w = *J(p.Add(a, base.MemoryEA(m, 0, 18428544, 8)))
		if g < w {
		} else {
			*J(p.Add(a, k[32])) = h
		}
	}
	return
}
func Fn57105(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o i
	var q j
	_ = n
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 310
	*I(p.Add(a, v(u(b))+8)) = 510257
	q = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = q
	Fn52839(m, l0+2688, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2736, 8))) = l1
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(e))
	f = base.AtomicLoad32_8u(m, l0, i(2716))
	if f != 1 {
		goto b
	}
	g = 0
	base.AtomicStore32_8(m, l0, i(2716), g)
	h = *I(p.Add(a, v(u(l0))+2692))
	Fn57688(m, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[31])) = o + 1
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn57538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, w, d, q, x, b, g, y, z, A, C, D, E, r, c, h i
	var F, G, H, K, L, N, O, e i
	var s, k, l, t, n, o j
	f = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	q = l0 + 1
	if u(l1) < u(q) {
		e = f
	} else {
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x & 127
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = q
		if u(l1) < u(l0+2) {
			e = f
		} else {
			b = d + 12
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if u(g) < u(l1) {
				y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
				if y == 255 {
					*I(p.Add(a, u(b))) = g + 1
					A = Fn57533(m, b, l1)
					a = m.M
					s = 0
					C = *I(p.Add(a, u(b)))
					if C == 0 {
						k = s
					} else {
						D = Fn57533(m, b, l1)
						a = m.M
						E = *I(p.Add(a, u(b)))
						if E == 0 {
							k = s
						} else {
							k = base.I64_extend_i32_u(A)<<32 | base.I64_extend_i32_u(D)
						}
					}
					l = k
				} else {
					z = Fn57533(m, b, l1)
					a = m.M
					l = base.I64_extend_i32_u(z)
				}
			} else {
				*I(p.Add(a, u(b))) = 0
				l = 0
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = l
			r = *I(p.Add(a, v(u(d))+12))
			if r == 0 {
				e = f
			} else {
				if u(l1) < u(r+1) {
					e = f
				} else {
					c = d + 12
					h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if u(h) < u(l1) {
						F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
						if F == 255 {
							*I(p.Add(a, u(c))) = h + 1
							H = Fn57533(m, c, l1)
							a = m.M
							t = 0
							K = *I(p.Add(a, u(c)))
							if K == 0 {
								n = t
							} else {
								L = Fn57533(m, c, l1)
								a = m.M
								N = *I(p.Add(a, u(c)))
								if N == 0 {
									n = t
								} else {
									n = base.I64_extend_i32_u(H)<<32 | base.I64_extend_i32_u(L)
								}
							}
							o = n
						} else {
							G = Fn57533(m, c, l1)
							a = m.M
							o = base.I64_extend_i32_u(G)
						}
					} else {
						*I(p.Add(a, u(c))) = 0
						o = 0
					}
					*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = o
					O = *I(p.Add(a, v(u(d))+12))
					e = O
				}
			}
		}
	}
	m.G0 = d + 16
	return e
}
func Fn57597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, e, l, f, n, o, g, q, r, s, h, t, w, j, c i
	var x, y, d i
	_, _ = s, x
	b = Fn9223(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	j = 214860
d:
	c = 0
	x = Fn57589(m, l0, j, c, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = c
b:
	return d
c:
	e = Fn9068(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	f = e
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[n].(func(*base.Module, i, i, i))(m, l1, l0, f+9)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = Fn9068(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		f = g
		goto f
	}
e:
	r = Fn9067(m, b)
	a = m.M
	s = Fn9096(m, r)
	a = m.M
	h = 1
	if l2 == 0 {
		d = h
		goto b
	}
	t = Fn9217(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		d = h
		goto b
	}
	j = 214868
	goto d
a:
	return 0
}
func Fn57820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, c, l, n, d, e, f, o i
	var q j
	if u(l3) < u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = (l3 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	return f
c:
	Fn58989(m, 362815, 501720, 71)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	f = d + e
	goto e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn58171(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, j, e, f, k, l, d i
	g = m.G0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	Fn9058(m, j)
	a = m.M
	e = 0
	*I(p.Add(a, v(u(c))+140)) = e
	f = *I(p.Add(a, v(u(c))+76))
	if f == e {
		goto b
	}
	Fn54401(m, f, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+76)) = 0
b:
	d = 0
	*I(p.Add(a, v(u(c))+96)) = d
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = d
	*B(p.Add(a, v(u(c))+92)) = b(d)
	*I(p.Add(a, v(u(c))+136)) = d
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+88)) = 8
a:
	return l0
c:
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
func Fn58174(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, j, e, f, k, l, d i
	g = m.G0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	Fn9058(m, j)
	a = m.M
	e = 0
	*I(p.Add(a, v(u(c))+140)) = e
	f = *I(p.Add(a, v(u(c))+76))
	if f == e {
		goto b
	}
	Fn54401(m, f, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+76)) = 0
b:
	d = 0
	*I(p.Add(a, v(u(c))+96)) = d
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = d
	*B(p.Add(a, v(u(c))+92)) = b(d)
	*I(p.Add(a, v(u(c))+136)) = d
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+88)) = 8
a:
	return l0
c:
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
func Fn58187(m *base.Module, l0 int32, l1 int32) int32 {
	var a, d, b, e, f, g, h, j, c i
	if l1 != 0 {
		goto c
	}
	a = 256
d:
	d = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18426144), 4))), base.Ui32(l0)))
	if u(a) <= u(d) {
		goto e
	}
	b = a - d
	if u(b) < u(l0) {
		goto f
	}
	c = l0
a:
	return c
e:
	h = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18426144), 4))), base.Ui32(l0)))
	if u(l0) <= u(h) {
		c = 0
		goto a
	}
	Fn58989(m, 471998, 517356, 127)
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a = 272
	goto d
f:
	e = l0 - b
	f = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18426144), 4))), base.Ui32(e)))
	if u(e) <= u(f) {
		c = b
		goto a
	}
	Fn58989(m, 383996, 517356, 121)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn58347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, d, f, o, c, q, r, g, h, j, s, k, t, l, w i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if n&130944 == 0 {
		goto b
	}
	e = 0
	d = e
	f = e
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	c = o + d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4)))
	if q != 0 {
		goto a
	}
	Fn58348(m, l0, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	j = l0 + h
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	t = (s^k)&g ^ k
	*B(p.Add(a, u(j))) = b(t)
a:
	l = f + 1
	w = *I(p.Add(a, v(u(l2))+16))
	if u(l) < u(i(u(w)>>7)&1023) {
		d = d + 72
		f = l
		goto c
	}
b:
	return
d:
	return
}
func Fn58826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, t, w, x, c, g, d, e, h, j, y, f, l, z i
	var n, o, q, A, B, C, D, E i
	r = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	Fn52827(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 50799999 < u(l0+50800016) {
		c = l0
		goto e
	}
	x = base.I32_rem_u_s(-17-l0, i(127))
	c = x + 1
e:
	g = *I(p.Add(a, k[33]))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if d == e {
		goto b
	}
	h = c + -1
	if u((e-d)>>2) <= u(h) {
		goto f
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+h<<2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if y == c {
		o = j
		goto c
	}
f:
	f = d
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if z == c {
		o = l
		goto c
	}
	n = f + 4
	if n == e {
		goto b
	}
	f = n
	goto g
a:
	return 0
d:
	A = *I(p.Add(a, k[33]))
	Fn52836(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	D = Fn58824(m, l0, l1, C, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = b + 16
	return D
b:
	q = 0
	goto d
c:
	q = o
	goto d
}
func Fn58870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, c, l, n, d, e, f, o i
	var q j
	if u(l3) < u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	k = (l3 + 7) & -8
	q = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		d = b
		e = h
		goto a
	}
	c = Fn59052(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l1, l2)
f:
	return f
c:
	Fn58989(m, 362815, 501720, 71)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	f = d + e
	goto e
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn59129(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var e, f, g, b, h, k, l, n, c i
	var o, d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < e {
		d = -1
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if f != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 66306
	return -1
a:
	return d
b:
	if l1 < 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l1 <= h {
		goto d
	}
c:
	*I(p.Add(a, u(l2))) = 8
	return -1
d:
	if l1 != 0 {
		goto e
	}
	c = l0 + 120
f:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	d = o
	goto a
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+l1<<2+-4)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	c = l<<3 + n + 24
	goto f
}
func Fn59157(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, f, b, o, g, d, c, q, e, h i
	var r, s j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	r = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	s = j(*I(p.Add(a, v(u(l0))+28)))
	if r == s {
		h = 0
	} else {
		f = 0
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		g = i(*H(p.Add(a, v(u(b))+4)))
		d = base.I32_extend16_s(g)
		if d < f {
			c = o
		} else {
			c = d >> 5
		}
		if g&17 != 0 {
			e = f
		} else {
			if d&2 == 0 {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				e = q
			} else {
				e = b + 6
			}
		}
		*I(p.Add(a, v(u(l0))+44)) = c
		*I(p.Add(a, v(u(l0))+48)) = e
		*I(p.Add(a, v(u(l0))+28)) = c
		*J(p.Add(a, v(u(l0))+16)) = base.I64_extend_i32_s(c)
		h = 1
	}
	return h
}
func Fn59246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, k, l, d, c, e, n, f, o, q i
	var r j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	k = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(k)
	*I(p.Add(a, u(l0))) = 11515044
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if l != 0 {
		d = 0
		c = l1 + 2
		for {
			e = d + 1
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
			if n != 0 {
				d = e
				c = c + 2
				continue
			}
			break
			break
		}
		f = e
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = l1
	r = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = r
	o = Fn60384(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn59346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, k, d, l, n, o, f, q, r, s, t, w, e i
	var x j
	b = 0
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b < h {
		e = b
		goto b
	}
	c = Fn60392(m, 28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = Fn59339(m, c, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	r = *I(p.Add(a, u(l1)))
	if 1 <= r {
		goto e
	}
	return d
b:
	return e
c:
	f = 0
	q = *I(p.Add(a, u(l1)))
	if f < q {
		e = f
		goto b
	}
	*I(p.Add(a, u(l1))) = 7
	return 0
a:
	return 0
d:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn60393(m, c)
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
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = b
	goto b
}
func Fn59529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, n, o, q, d, g, e, h, f, r i
	_ = l
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < j {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	if c != k {
		goto b
	}
	l = Fn59530(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, v(u(l0))+20))
	e = q
	h = o
d:
	f = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 192, 1))) = b(base.B2i32(e == c))
	*I(p.Add(a, v(u(f))+136)) = h
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+e<<1+536)), 0, 2))))
	*I(p.Add(a, v(u(f))+140)) = r
a:
	return
b:
	d = (c + -1) & 127
	*I(p.Add(a, v(u(l0))+20)) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2+24)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = g
	e = d
	h = g
	goto d
c:
	return
}
func Fn59580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, k, l, d, c, e, n, f, o, q i
	var r j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	k = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(k)
	*I(p.Add(a, u(l0))) = 11515044
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if l != 0 {
		d = 0
		c = l1 + 2
		for {
			e = d + 1
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
			if n != 0 {
				d = e
				c = c + 2
				continue
			}
			break
			break
		}
		f = e
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = l1
	r = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = r
	o = Fn60384(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn59595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, k, l, d, c, e, n, f, o, q i
	var r j
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	k = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(k)
	*I(p.Add(a, u(l0))) = 11515044
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if l != 0 {
		d = 0
		c = l1 + 2
		for {
			e = d + 1
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
			if n != 0 {
				d = e
				c = c + 2
				continue
			}
			break
			break
		}
		f = e
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = l1
	r = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = r
	o = Fn60384(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn59700(m *base.Module) int32 {
	a := m.M
	var g, c, h, j, l, b, d, e, n, o, q, r, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525860, 4)))
	if c == g {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	b = 0
	*I(p.Add(a, k[34])) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18525868), 4))), u(b))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525864, 4)))
	if d == b {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	Fn60393(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	f = 0
	*I(p.Add(a, k[35])) = f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18525876), 4))), u(f))
	return 1
a:
	return 0
}
func Fn59863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, j, k, l, n, o, q, r, c, s, d, e, t, w i
	var x i
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 1))))
	if g&1 != 0 {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 47
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 2))) = h(o)
	q = Fn60342(m, l, b+14, 0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	d = i(*T(p.Add(a, v(u(l0))+204)))
	if d < c {
		goto c
	}
	e = d >> 5
d:
	t = Fn60383(m, q, l0+200, c, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return l1
b:
	Fn60339(m, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto e
	}
a:
	return 0
c:
	e = s
	goto d
}
func Fn60041(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, c, h, j, l, d, n, o i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn60048(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	if b == 11206224 {
		goto b
	}
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == g {
		goto d
	}
	h = *I(p.Add(a, k[36]))
	m.T0[c].(func(*base.Module, i, i))(m, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	if l0 == 11206224 {
		goto c
	}
	l = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if d == l {
		goto e
	}
	n = *I(p.Add(a, k[36]))
	m.T0[d].(func(*base.Module, i, i))(m, n, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
d:
	Fn9058(m, b)
	a = m.M
	goto b
c:
	return
e:
	Fn9058(m, l0)
	a = m.M
	goto c
}
func Fn60359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, d, q, r, b, s, e, t, w, x, c, f, g, j i
	var y, z, A, C i
	l = m.G0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if n&4 == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = 1
	q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o+-4, i(0), 4))), base.Ui32(d)))
	if q != d {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+16))
	b = r + -4
	if b == 11206224 {
		goto a
	}
	s = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if e == s {
		goto c
	}
	t = *I(p.Add(a, k[36]))
	m.T0[e].(func(*base.Module, i, i))(m, t, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
a:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(c)
	f = base.I32_extend16_s(c)
	if c&2 == 0 {
		goto e
	}
	if l0 == l1 {
		goto b
	}
	g = f >> 5 << 1
	if g == 0 {
		goto b
	}
	j = 6
	base.MemoryCopy(m, l0+j, l1+j, g)
f:
	return l0
c:
	Fn9058(m, b)
	a = m.M
	goto a
d:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return 0
b:
	goto f
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = y
	z = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = z
	if -1 < f {
		goto h
	}
	A = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l0))+8)) = A
h:
	C = 1
	*H(p.Add(a, v(u(l1))+4)) = h(C)
	*J(p.Add(a, v(u(l1))+12)) = 0
	goto b
}
func Fn60649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h, j, k, c, e, l i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 < 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 <= d {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 <= g {
		c = d
		goto c
	}
	h = Fn60648(m, l0, l1, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if h == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+4))
	c = k
c:
	if l1 <= c {
		goto a
	}
	e = (l1 - c) << 2
	if e == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	base.MemoryFill(m, l+c<<2, i(0), e)
a:
	*I(p.Add(a, v(u(l0))+4)) = l1
b:
	m.G0 = b + 16
	return
d:
	return
}
func Fn60657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h, j, k, c, e, l i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 < 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 <= d {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 <= g {
		c = d
		goto c
	}
	h = Fn60656(m, l0, l1, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if h == 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+4))
	c = k
c:
	if l1 <= c {
		goto a
	}
	e = (l1 - c) << 3
	if e == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	base.MemoryFill(m, l+c<<3, i(0), e)
a:
	*I(p.Add(a, v(u(l0))+4)) = l1
b:
	m.G0 = b + 16
	return
d:
	return
}
func Fn60805(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, e, n, o, q, f, b, g, r, s, t, w, h, c, j i
	var k, x, y, z i
	_, _, _ = o, s, z
	d = 18400760
	l = i(*B(p.Add(a, base.MemoryEA(m, 18400760, 0, 1))))
	if l&15 != 0 {
		goto c
	}
	e = 0
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if n == e {
		goto d
	}
c:
	o = Fn9547(m, d, 0)
	a = m.M
d:
	q = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18527556, 4)))
	if f == q {
		goto e
	}
	b = f
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l0 != 0 {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = Fn60778(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	if g != 0 {
		b = g
		goto f
	}
e:
	w = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18527560, 4)))
	if h == w {
		goto h
	}
	c = h
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l0 != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	if x != 0 {
		goto b
	}
	Fn60780(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	if j != 0 {
		c = j
		goto i
	}
h:
	z = Fn9550(m, 18400760)
	a = m.M
	return 0
a:
	return 0
}
func Fn61025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, j, c, d, e, k, l i
	if l5 != 0 {
		c = l5
		goto a
	}
	f = base.I32_div_u_s(i(8184), l2)
	g = 16
	if u(g) < u(f) {
		goto c
	}
	b = g
d:
	if u(l4) < 9 {
		c = b
		goto a
	}
	h = l4 << 1
	if u(b) < u(h) {
		goto e
	}
	j = h
f:
	c = j
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = 0
	if l4 != 0 {
		goto g
	}
	d = c
h:
	*I(p.Add(a, v(u(l0))+8)) = d
	if l4 != 0 {
		goto i
	}
	e = 0
j:
	*I(p.Add(a, u(l0))) = e
	if e != 0 {
		goto b
	}
	k = Fn52206(m, d*l2, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto k
	}
	*I(p.Add(a, u(l0))) = k
	if k != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
b:
	return 0
c:
	b = f
	goto d
e:
	j = b
	goto f
g:
	d = l4
	goto h
i:
	e = l3
	goto j
k:
	return 0
}
func Fn61232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, e, k, c, f, g, l, n, o, q, h i
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	if l2 != 0 {
		goto b
	}
	e = d
c:
	Fn61238(m, l1, l1+l2<<2, b+12, e, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = l1
	f = l2 + 1
d:
	g = f + -1
	if g == 0 {
		h = d
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1036, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = c + 4
		f = g
		goto d
	}
	h = -1
e:
	m.G0 = b + 16
	return h
b:
	e = 62 - base.I32_clz(l2)<<1
	goto c
a:
	return 0
}
func Fn61375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, e, r, d, f, s, t, g, b, h, w, x, y, k, l i
	var z, n i
	var o, A j
	q = m.G0
	c = q - 16
	m.G0 = c
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == 0 {
		goto a
	}
	r = *I(p.Add(a, u(l1)))
	d = r
	f = e << 4
b:
	Fn61376(m, c+8, l0, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	n = f + -16
	if n != 0 {
		d = d + 16
		f = n
		goto b
	}
a:
	m.G0 = c + 16
	return l0
c:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto d
	}
	b = g
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, x, y&2147483647)
	a = m.M
f:
	Fn9018(m, b, 24)
	a = m.M
	if h != 0 {
		b = h
		goto e
	}
d:
	k = *I(p.Add(a, u(l0)))
	l = 0
	*I(p.Add(a, u(l0))) = l
	if k == l {
		goto g
	}
	z = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, k, z<<2)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
}
func Fn61611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, l, n, o, q, r i
	var c j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*J(p.Add(a, u(b))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 112, 16044356, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i, i))(m, 16044356, l1, e, b+8, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 356, 4)))
	n = *I(p.Add(a, k[37]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i, i))(m, 16044356, l1+100, l, b+8, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *I(p.Add(a, v(u(b))+8))
		m.G0 = b + 16
		return r
	}
a:
	return 0
}
func Fn61623(m *base.Module, l0 int32) {
	c := m.M
	var g, d, e, a, b, f i
	g = 0
	d = *I(p.Add(c, base.MemoryEA(m, 0, 18701460, 4)))
	if d == g {
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 844, 4)))
		a = e
		for {
			b = 0
			base.AtomicStore32_8(m, a, b, b)
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+4, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+8, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+12, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+16, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+20, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+24, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+28, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+32, i(0), 4))), u(b))
			f = a + 36
			if u(f) < u(e+d*36) {
				a = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn61784(m *base.Module, l0 int32) {
	c := m.M
	var g, d, e, a, b, f i
	g = 0
	d = *I(p.Add(c, base.MemoryEA(m, 0, 18701460, 4)))
	if d == g {
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 732, 4)))
		a = e
		for {
			b = 0
			base.AtomicStore32_8(m, a, b, b)
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+4, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+8, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+12, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+16, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+20, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+24, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+28, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+32, i(0), 4))), u(b))
			f = a + 36
			if u(f) < u(e+d*36) {
				a = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn61894(m *base.Module) {
	var l u
	a := m.M
	var e, c, n, f, o, q, g, r, s, t, w, x, d, h, j i
	_, _ = n, r
	e = 0
	for {
		l++
		if l&4095 == 0 {
			base.SpinRelax()
		}
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18570712), 4)))))
		if c == 0 {
		} else {
			n = 68
			f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
			g = o + q<<9
			if u(g) <= u(f) {
			} else {
				r = 0
				s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700612, 1))))
				t = i(*B(p.Add(a, k[38])))
				w = s & t & 1
				x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700613, 1))))
				d = f
				for {
					*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))) = b(x)
					*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))) = b(w)
					h = d + 512
					if u(h) < u(g) {
						d = h
						continue
					}
					break
					break
				}
			}
		}
		j = e + 1
		if j != 1024 {
			e = j
			continue
		}
		break
		break
	}
	return
}
func Fn62155(m *base.Module, l0 int32) {
	c := m.M
	var g, d, e, a, b, f i
	g = 0
	d = *I(p.Add(c, base.MemoryEA(m, 0, 18701460, 4)))
	if d == g {
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 572, 4)))
		a = e
		for {
			b = 0
			base.AtomicStore32_8(m, a, b, b)
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+4, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+8, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+12, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+16, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+20, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+24, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+28, i(0), 4))), u(b))
			atomic.StoreUint32(U(p.Add(c, base.AtomicEA(m, a+32, i(0), 4))), u(b))
			f = a + 36
			if u(f) < u(e+d*36) {
				a = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541104), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 127
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*896
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4)))
	if q != 1 {
		b = c
		goto a
	}
	r = Fn62933(m, l0, h, 18700992)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	b = r
a:
	return b
c:
	return 0
}
func Fn62950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18542488), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 127
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*768
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	if q != 1 {
		b = c
		goto a
	}
	r = Fn62949(m, l0, h, 18700992)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	b = r
a:
	return b
c:
	return 0
}
func Fn62964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, k, l1, e)
	}
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		b = c
	} else {
		g = f & 255
		l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
		if u(l) <= u(g) {
			b = c
		} else {
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			h = n + g*3904
			o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(464), 4)))))
			if o&3 != 2 {
				b = c
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
				if q != 1 {
					b = c
				} else {
					r = Fn62963(m, l0, h, 18700992)
					a = m.M
					b = r
				}
			}
		}
	}
	return b
}
func Fn62980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541796), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 127
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*576
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(436), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	if q != 1 {
		b = c
		goto a
	}
	r = Fn62979(m, l0, h, 18700992)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	b = r
a:
	return b
c:
	return 0
}
func Fn62988(m *base.Module) int32 {
	var l u
	a := m.M
	var E, F, n, f, G, q, H, K, r, g, L, b, s, t, o, h i
	var N, w, O, P, x, e, Q, R, y, z, A, S i
	var c, C, d, D j
	_, _ = G, N
	Fn61746(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn61748(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	n = 0
f:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n<<2, i(18541796), 4)))))
	if f == 0 {
		goto c
	}
	G = 68
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	r = H + K*576
	if u(r) <= u(q) {
		goto c
	}
	g = q
g:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g+436, i(0), 4)))))
	if L&3 != 2 {
		goto d
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4)))
	if b == 0 {
		goto d
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	C = -1
	*J(p.Add(a, v(u(b))+16)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = c
d:
	s = g + 576
	if u(s) < u(r) {
		g = s
		goto g
	}
c:
	t = n + 1
	if t != 128 {
		n = t
		goto f
	}
	o = 0
h:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o<<2, i(18542488), 4)))))
	if h == 0 {
		goto e
	}
	N = 68
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	x = O + P*768
	if u(x) <= u(w) {
		goto e
	}
	e = w
i:
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
	if Q&3 != 2 {
		goto a
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 1))))
	if R != 1 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4)))
	if y == 0 {
		goto a
	}
	Fn61869(m, y, 18699840)
	a = m.M
a:
	z = e + 768
	if u(z) < u(x) {
		e = z
		goto i
	}
e:
	A = o + 1
	if A != 128 {
		o = A
		goto h
	}
	S = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699848, 8))) = d
	*J(p.Add(a, k[39])) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699864, 8))) = d
	D = -1
	*J(p.Add(a, k[40])) = D
	*J(p.Add(a, base.MemoryEA(m, 0, 18699872, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699880, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699896, 8))) = d
	*J(p.Add(a, k[41])) = D
	*J(p.Add(a, base.MemoryEA(m, 0, 18699904, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699912, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, 0, 18699920, 8))) = d
	return S
b:
	return 0
}
func Fn63356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	d = l1 + 440
	if l0 == d {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
		if 95 < u(b+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = b
			if b == 0 {
			} else {
				base.MemoryCopy(m, l0, d, b)
			}
		}
	}
	e = l0 + 100
	f = l1 + 540
	if e == f {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
		if 254 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, e, f, c)
			}
		}
	}
	return 0
}
func Fn63671(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, e i
	var d j
	a = Fn9012(m, 288)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = d
	*I(p.Add(c, v(u(a))+4)) = 15050164
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 236, 8))) = d
	e = 0
	*B(p.Add(c, v(u(a))+232)) = b(e)
	*J(p.Add(c, v(u(a))+224)) = d
	*I(p.Add(c, v(u(a))+216)) = e
	*I(p.Add(c, u(a))) = 11566072
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 260, 8))) = d
	*J(p.Add(c, v(u(a))+252)) = 4294967296
	*I(p.Add(c, v(u(a))+8)) = a + 272
	*I(p.Add(c, base.MemoryEA(m, v(u(a+244)), 0, 4))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+268)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+276)), 0, 8))) = d
	return a
}
func Fn63839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, s, t, w i
	var b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 255
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*3904
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(464), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l0, h, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	b = t
a:
	return b
c:
	return 0
}
func Fn64224(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 920)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15054784
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, u(a))) = 11574996
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 416, 4))) = d
	*B(p.Add(c, v(u(a))+28)) = b(d)
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 896, 8))) = e
	*I(p.Add(c, v(u(a))+612)) = d
	*B(p.Add(c, v(u(a))+224)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 896
	*J(p.Add(c, base.MemoryEA(m, v(u(a+904)), 0, 8))) = e
	*I(p.Add(c, base.MemoryEA(m, v(u(a+912)), 0, 4))) = d
	return a
}
func Fn64571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, j, e, b, l, f, g, n, h i
	c = 0
	d = 11578972
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j == l1 {
		b = c
		goto b
	}
	e = c + 1
	if e != 31 {
		c = e
		d = d + 16
		goto a
	}
	b = -1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l3
	if l1&1040187392 != 0 {
		f = l2
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b<<4+i(k[42]))), 0, 4)))
	f = l
c:
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, u(l0))) = l1
	g = 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b<<(uint(g)%32)+i(k[43]))), 0, 4)))
	if i(1)<<(uint(b)%32)&542969560 != 0 {
		goto d
	}
	h = n
e:
	*I(p.Add(a, v(u(l0))+4)) = h
	return l0 + 16
d:
	h = g
	goto e
}
func Fn64669(m *base.Module) int32 {
	var l u
	a := m.M
	var n, o, f, b, g, c, q, h, d, j, e, r, s i
	_, _ = n, s
	n = Fn9563(m, 23987892, 0)
	a = m.M
	o = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 23987936, 4)))
	if f == o {
		goto b
	}
	Fn9058(m, f)
	a = m.M
b:
	b = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987952, 4))) = b
	*I(p.Add(a, k[44])) = b
	*I(p.Add(a, k[45])) = b
	*I(p.Add(a, k[46])) = b
	*I(p.Add(a, k[47])) = b
	*I(p.Add(a, k[48])) = b
	*I(p.Add(a, k[49])) = b
	g = 23987892
c:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 23987892, 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 23987892, 4, 4)))
	h = 0
	d = c & 2147483647
	if d == 1 {
		goto d
	}
	j = c + -1
e:
	if d == 2147483647 {
		goto f
	}
	e = j
g:
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(c), base.Ui32(e)))
	if c != r {
		goto c
	}
	if e != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	if -1 < c {
		goto a
	}
h:
	s = Fn9368(m, g, d)
	a = m.M
a:
	return 0
d:
	j = h
	goto e
f:
	e = h
	goto g
}
func Fn64723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, r, s, t, w, b i
	var x j
	_ = q
	c = m.G0
	d = 1
	if l0 == 0 {
		b = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, e, f, f+g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	b = 0
b:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if o != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	q = Fn9042(m, i(x))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn52473(m, 329956)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = d
	goto b
d:
	return 0
}
func Fn64736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var d i
	var y j
	_ = r
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, c, e, f, g, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
	d = 0
c:
	return d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	if q != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	r = Fn9042(m, i(y))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn52473(m, 387883)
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
	d = 1
	goto c
d:
	return 0
}
func Fn64787(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, k, d, f, l, n, o, q, r, s, h i
	var e, t j
	_ = n
	g = m.G0
	c = Fn9012(m, 876)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4))) = d
	*I(p.Add(a, v(u(c))+864)) = d
	*I(p.Add(a, v(u(c))+860)) = 9968728
	*I(p.Add(a, v(u(c))+856)) = d
	*I(p.Add(a, v(u(c))+844)) = d
	e = 0
	*J(p.Add(a, v(u(c))+836)) = e
	*B(p.Add(a, v(u(c))+96)) = b(d)
	*I(p.Add(a, v(u(c))+92)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+88)) = f
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*I(p.Add(a, v(u(c))+72)) = d
	*I(p.Add(a, v(u(c))+68)) = f
	*J(p.Add(a, v(u(c))+60)) = e
	*B(p.Add(a, v(u(c))+56)) = b(d)
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+48)) = f
	*J(p.Add(a, v(u(c))+40)) = e
	*B(p.Add(a, v(u(c))+36)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*B(p.Add(a, v(u(c))+16)) = b(d)
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = f
	*J(p.Add(a, u(c))) = e
	Fn15629(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	h = 0
c:
	return h
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	if l != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = g
	n = Fn9042(m, i(t))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn52473(m, 376654)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 1
	goto c
d:
	return 0
}
func Fn64913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var l u
	a := m.M
	var n, o, q, r, s, t, w, f, x, y, g, b, z, h, c, j i
	var d, A, B, e i
	_ = B
	n = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988128, 4)))
	q = Fn64897(m, o, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = 1
		goto b
	}
	s = Fn9559(m, 23988144, 0)
	a = m.M
	t = *I(p.Add(a, k[50]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	f = m.T0[w].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		e = f
		goto b
	}
	g = 23988144
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 23988144, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 23988144, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto c
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto c
	}
i:
	B = Fn9368(m, g, c)
	a = m.M
c:
	e = f
b:
	return e
a:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn65050(m *base.Module) {
	a := m.M
	var n, e, o, d, q, f, r, b, g, h, l i
	var c, s, t, w, x j
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988224, 4)))
	if o != 0 {
		goto a
	}
	d = Fn9012(m, 12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = f
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, k[51])) = f
	r = m.G0
	b = r - 32
	g = b + 8
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	h = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = c
	l = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	s = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, 23988188, 0, 8))) = s
	t = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, 23988196, 0, 8))) = t
	w = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, 23988204, 0, 8))) = w
	x = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, 23988212, 0, 8))) = x
	*I(p.Add(a, k[52])) = d
a:
	m.G0 = e + 16
	return
b:
	return
}
func Fn65059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, h, k, l, n, o, q, r, e, s, f i
	var t j
	_ = o
	b = m.G0
	if l1 == 0 {
		f = 1
		goto b
	}
	if l0 != 0 {
		d = l0
		goto c
	}
	g = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	if c != 0 {
		d = c
		goto c
	}
	return 1
b:
	return f
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = Fn24179(m, d, h, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	e = k
e:
	f = e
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
d:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	if n != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	o = Fn9042(m, i(t))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 1
	goto e
f:
	return 0
}
func Fn65090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b i
	var h, k, l, n j
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	d = Fn9471(m, l1, 102480)
	a = m.M
	if d != 0 {
		goto c
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = h
b:
	b = 0
a:
	return b
c:
	e = Fn9471(m, l1, 397532)
	a = m.M
	if e == 0 {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = k
		goto b
	}
	f = Fn9471(m, l1, 228128)
	a = m.M
	if f == 0 {
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = l
		goto b
	}
	g = Fn9471(m, l1, 447383)
	a = m.M
	if g != 0 {
		b = c
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = n
	goto b
}
func Fn65115(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var q, c, r, e, s, g, t, f, w, k, x, l, y, n, z, A i
	var C, D i
	var d, o j
	q = m.G0
	c = Fn9798(m, 128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(c))+44)) = g
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	f = 1
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = d
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		goto c
	}
	k = 3
d:
	*I(p.Add(a, v(u(c))+52)) = k
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = o
	x = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(l))+8)) = c
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l2
	*I(p.Add(a, u(c))) = 9948728
	n = 1
	*B(p.Add(a, v(u(c))+107)) = b(n)
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*B(p.Add(a, v(u(c))+103)) = b(n)
	*I(p.Add(a, v(u(c))+80)) = 21
b:
	A = Fn65102(m, l0, c, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return A
	}
a:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = f
	goto d
e:
	return 0
}
func Fn65119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, d, j, k, l, n, o, q i
	e = m.G0
	c = e - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	if l0 != 0 {
		d = l0
	} else {
		f = m.G1
		g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6340, 4)))
		d = h
	}
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))) = b(j)
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	n = *I(p.Add(a, v(u(d))+28))
	o = Fn23120(m, l, 0, n, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	m.G0 = c + 16
	return o
}
func Fn65128(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var q, c, r, e, s, g, t, f, w, k, x, l, y, n, z, A i
	var C, D i
	var d, o j
	q = m.G0
	c = Fn9798(m, 128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(c))+44)) = g
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	f = 1
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = d
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		goto c
	}
	k = 3
d:
	*I(p.Add(a, v(u(c))+52)) = k
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = o
	x = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(l))+8)) = c
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l1
	*I(p.Add(a, u(c))) = 9948728
	n = 1
	*B(p.Add(a, v(u(c))+107)) = b(n)
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*B(p.Add(a, v(u(c))+103)) = b(n)
	*I(p.Add(a, v(u(c))+80)) = 21
b:
	A = Fn65119(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return A
	}
a:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = f
	goto d
e:
	return 0
}
func Fn65129(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var q, c, r, e, s, g, t, f, w, k, x, l, y, z, A, C i
	var E, F i
	var d, n, o j
	q = m.G0
	c = Fn9798(m, 136)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(c))+44)) = g
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	f = 1
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = d
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		goto c
	}
	k = 3
d:
	*I(p.Add(a, v(u(c))+52)) = k
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = n
	x = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(l))+8)) = c
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = o
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = l1
	*J(p.Add(a, v(u(c))+120)) = o
	*I(p.Add(a, u(c))) = 9950068
	z = 5
	*B(p.Add(a, v(u(c))+98)) = b(z)
	A = 7937
	*H(p.Add(a, v(u(c))+103)) = h(A)
	*I(p.Add(a, v(u(c))+80)) = 23
b:
	C = Fn65119(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return C
	}
a:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = f
	goto d
e:
	return 0
}
func Fn65314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, j, k, l, o, n, f, q, r, b, s, t, w, x, c i
	var d, g i
	if u(l1) <= u(l0) {
		g = 0
		goto d
	}
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	e = h & 255
	j = 0
	if j <= h {
		goto e
	}
	k = 0
	l = l1 - l0
	if l < 2 {
		b = k
		goto a
	}
	o = i(*B(p.Add(a, u(l0))))
	if u((o+1)&255) < 130 {
		b = k
		goto a
	}
	n = 2
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if f < -1 {
		b = n
		goto a
	}
	if 192 < u((f+-127)&255) {
		b = n
		goto a
	}
	if u(l) < 4 {
		goto b
	}
	if 9 < u((f+-48)&255) {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if u((q+1)&255) < 130 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if u((r+-48)&255) < 10 {
		b = 4
		goto a
	}
b:
	b = 0
a:
	switch b {
	case 0:
		g = b
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		c = b
		d = j
	case 4:
		goto g
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	g = c
d:
	return g
e:
	c = 1
	d = e
	goto c
g:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	c = 4
	d = t<<16 | e<<24 | w<<8 | x
	goto c
f:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	c = 2
	d = e<<8 | s
	goto c
}
func Fn65543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, e, a, f, g, b i
	d = 2
	e = l2 + d
	if !(u(e) <= u(l3)) {
		return -102
	}
	a = i(*H(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 2))))
	*I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4))) = a
	if u((a+8192)&65535) < 63488 {
		b = d
		goto a
	}
	f = 0
	if 56319 < u(a) {
		b = f
		goto a
	}
	if u(l2+4) <= u(l3) {
		goto b
	}
	return -104
a:
	return b
b:
	g = i(*H(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 2))))
	if u((g+8192)&65535) < 64512 {
		b = f
		goto a
	}
	*I(p.Add(c, u(l1))) = a<<10&1047552 | g&1023 + 65536
	b = 4
	goto a
}
func Fn65647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, k, f, g, h, l, n, o, c, b i
	if 15 < l0 {
		goto a
	}
	e = l1 + l0<<2 + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(e))) = k
	b = d
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 0
	*I(p.Add(a, u(b))) = b + 20
	return b
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = i(j(i(4)<<(uint(l0)%32))+j(i(23))) & -4
	h = f + g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(l) < u(h) {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = h
	c = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(1) << (uint(l0) % 32)
	*I(p.Add(a, v(u(c))+4)) = l0
	b = c
	goto b
c:
	n = Fn9055(m, g)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto d
	}
	return 0
}
func Fn65747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, x, j, k, l, n, f, e, o, q, r, y, z, s i
	var g, t, w, A i
	h = l0
	c = l1
	d = 0
	for {
		if d == 0 {
			j = c
		} else {
			x = 45
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(x)
			j = c + 1
		}
		k = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 14721328, 4)))
		l = 1
		if l < k {
			n = k
		} else {
			n = l
		}
		f = h
		e = j
		o = n
		for {
			q = 1
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(r&15)), 14722384, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 1))) = b(y)
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>4))), 14722384, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(z)
			s = f + q
			g = e + 2
			t = o + -1
			if t != 0 {
				f = s
				e = g
				o = t
				continue
			}
			break
			break
		}
		w = d + 1
		if w != 5 {
			h = s
			c = g
			d = w
			continue
		}
		break
		break
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(A)
	return 36
}
func Fn66233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, h, j, k, d, l, n, o, q, r, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = f - l3
	if c+16 <= l2 {
		goto b
	}
	if l2 <= c {
		goto c
	}
	g = Fn66232(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	j = Fn66230(m, l0, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		e = j
		goto d
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(r)
	*I(p.Add(a, u(l0))) = l0 + 24
	e = l0 + 8
d:
	return e
c:
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, l3, l1, l2)
e:
	return l3 + l2
a:
	return 0
}
func Fn66282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, d, f, c, g, h, k, l, n, o, q i
	var r j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = Fn66283(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = d + 12
	Fn66449(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	Fn66284(m, d, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn66458(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.G0 = b + 16
	return
a:
	return
b:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn66458(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		{
			m.ExcTag = u(k)
			m.ExcVals[0] = v(r)
			m.ExcPending = 1
		}
		goto a
	}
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
c:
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
}
func Fn66296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, t, k, d, w, c, l, n, o, x, g, q, r, y, s, e i
	var f, z, A, B, C, D, E, F, h, G, H, j i
	b = 0
	t = m.G0
	k = 16
	d = t - k
	m.G0 = d
	w = m.G0
	c = w - k
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	n = l & 255
	if l < b {
		goto c
	}
	g = l2 + 1
	q = n
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if r < 1 {
		f = b
		goto a
	}
	*I(p.Add(a, v(u(l0))+68)) = r + -1
	y = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, v(u(l0))+4))
	e = g - s + q
	*I(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = y - e
	*I(p.Add(a, u(l0))) = s + e>>31&e
	f = g
a:
	m.G0 = c + 16
	if f == 0 {
		j = b
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, l1, f, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = D + 1
	E = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = E + F
	*I(p.Add(a, v(u(l0))+16)) = h
	G = *I(p.Add(a, v(u(l0))+60))
	if G != 0 {
		j = b
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(l0))) = H + h>>31&h
	j = B
b:
	m.G0 = d + 16
	return j
c:
	Fn66290(m, c+8, l2, n)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == 0 {
		f = b
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = o
	q = x
	goto d
e:
	return 0
}
func Fn66355(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g, h, k, l, n, o, q, r i
	var s, t j
	b = m.G0
	d = base.AtomicLoad32_8u(m, i(0), i(23988352))
	if d&1 != 0 {
		goto b
	}
	e = Fn8947(m, 23988352)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = Fn9012(m, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	h = Fn66356(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 23988348, 4))) = h
	Fn8949(m, 23988352)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 23988348, 4)))
	return r
a:
	return 0
c:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 23988352)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
d:
	l = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 16)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto c
}
func Fn66463(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, f, g, A, d, h, k, l, B, n, b, o, q, r, s, t i
	var w, x, y i
	var e, C, D, E, c, F, G, H, I, K, L j
	z = m.G0
	f = 32
	g = z - f
	m.G0 = g
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = e
	A = m.G0
	d = A - f
	y = 16
	h = d + y
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = e
	k = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = e
	C = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(l0))) = C
	D = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = D
	E = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 8))) = E
	l = 24
	B = m.G0
	n = 48
	b = B - n
	o = b + 8
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = c
	q = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = c
	r = b + l
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = c
	s = 32
	t = b + s
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = c
	w = 40
	x = b + w
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	F = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8))) = F
	G = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = G
	H = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = H
	I = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8))) = I
	K = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = K
	L = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = L
	m.G0 = g + 32
	return l0
}
func Fn66466(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, c, f, g i
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9550(m, e)
	b = m.M
	if c == 0 {
		m.G0 = a + 16
		return l0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = c
	Fn66502(m, 3, 508209, 52, 497418, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		b = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn66499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, j, k, l, n, d, o, e, q, r, s, t, w i
	_, _ = j, t
	f = m.G0
	c = f - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992976), 4)))))
	if g == 221 {
		goto b
	}
	Fn66501(m, 23992976, 1, 28869, c+28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = -15032385537
	j = Fn9569(m, 2, c+20, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 23992972, 4)))
	n = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+376)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	e = o + l<<2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q == l0 {
		goto c
	}
	*I(p.Add(a, u(e))) = l0
	r = i(*B(p.Add(a, v(u(d))+38)))
	s = r | 1
	*B(p.Add(a, v(u(d))+38)) = b(s)
c:
	t = Fn9569(m, 2, c+12, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = c + 32
		return
	}
a:
	return
}
func Fn66514(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, g, h, e, j, c, f, a i
	b = 1
	if l0 == 0 {
		a = b
		goto a
	}
	g = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == 0 {
		a = b
		goto a
	}
	h = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if h == 0 {
		a = b
		goto a
	}
	e = *I(p.Add(d, v(u(l0))+28))
	if e == 0 {
		a = b
		goto a
	}
	j = *I(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j != l0 {
		a = b
		goto a
	}
	c = *I(p.Add(d, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 90 < c {
		goto c
	}
	switch c + -69 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		a = b
		goto a
	default:
	}
	if c == 42 {
		goto b
	}
	if c == 57 {
		goto b
	}
	a = b
a:
	return a
b:
	a = 0
	goto a
c:
	f = c + -91
	if 22 < u(f) {
		goto d
	}
	if i(1)<<(uint(f)%32)&4198401 != 0 {
		goto b
	}
d:
	if c != 666 {
		a = b
		goto a
	}
	goto b
	goto b
}
