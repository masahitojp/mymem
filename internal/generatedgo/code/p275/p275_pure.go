package p275

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p274"
	"sync/atomic"
	p "unsafe"
)

func Fn177(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, c, k, l, n, o, q, r, s, d, t i
	var w, x, y, z i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 660, 4)))
	if f != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if g != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 528070, 26, 502382)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 20, 133, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	if e != 0 {
		goto e
	}
	d = 17
f:
	t = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return base.B2i32(y != 0)
d:
	l = *I(p.Add(a, v(u(l0))+604))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 708, 4))) = l
	n = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	return 0
a:
	return 0
e:
	d = 33
	goto f
}
func Fn427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, j, d, k, e, l, n, o, f, q, r, s, t, w i
	var c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		c = b
		goto b
	}
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531860, 41, 378633)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 786690, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	e = Fn564(m, l0, 0, l1, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 1 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531860, 47, 378633)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 20, e, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	t = Fn428(m, r, l1, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = t
	goto b
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, b, g, j, c, q, t, w, x, d, k, y, z, r, h, A i
	var B, l, n, C, D, s, e, f i
	o = 0
	b = l1
	g = l2
	j = o
	c = o
b:
	if j == l3 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 828, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 836, 4)))
	d = x
	k = w
d:
	if k != 0 {
		goto e
	}
	h = 0
f:
	if h == 0 {
		e = b
		f = c
		goto a
	}
	A = Fn521(m, l0, 327692, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	if A == 0 {
		e = b
		f = c
		goto a
	}
	l = l5
	n = l4
h:
	if l == 0 {
		e = b
		f = c
		goto a
	}
	C = i(*H(p.Add(a, u(g))))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if C != D {
		goto i
	}
	s = c + 1
	if b != 0 {
		goto j
	}
	e = 0
	f = s
a:
	b = e
	g = g + 2
	j = j + 1
	c = f
	goto b
c:
	return c
e:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 2))))
	if y != t {
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 4)))
	if z != 0 {
		goto l
	}
	r = 0
m:
	h = r
	goto f
k:
	d = d + 60
	k = k + -1
	goto d
l:
	r = d
	goto m
g:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	e = b + 4
	f = s
	goto a
i:
	l = l + -1
	n = n + 2
	goto h
}
func Fn659(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, q, d, e, f, g, h, b, j, r, s, t, k, w i
	var l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	if n != 0 {
		l = 1
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 996, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2500, 4)))
	q = *I(p.Add(a, v(u(l0))+8))
	if q != 0 {
		goto c
	}
	d = 5
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2680, 4)))
	f = 1
	if u(f) < u(e) {
		goto e
	}
	g = f
f:
	h = (o + d + 327) * g
	if u(h) < u(c) {
		goto g
	}
	b = h
h:
	j = Fn3730(m, b, 525115, 261)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 525115, 267, 234233)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	Fn654(m, l0, -1, 524303, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	return l
i:
	*I(p.Add(a, v(u(l0))+1000)) = b
	*I(p.Add(a, v(u(l0))+992)) = j
	l = 1
	goto b
c:
	d = 13
	goto d
e:
	g = e
	goto f
g:
	b = c
	goto h
a:
	return 0
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, b, A, B, l, n, d, j, o, C, D, q, r, s, f, e i
	var g, E, t, F, w, x, G, c, H, y, z, J, K, L, N, O i
	var P, Q, h i
	k = 1
	b = l3 + l1*24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if A == 0 {
		h = k
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if B != 0 {
		h = k
		goto b
	}
	l = 1
	*I(p.Add(a, v(u(b))+12)) = l
	if 28 < u(l1) {
		goto c
	}
	n = l1 << 5
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 9373620, 4)))
	j = l2 & 2048
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	q = D & 8
	if j|q != 0 {
		goto f
	}
	r = *I(p.Add(a, u(o)))
	e = base.B2i32(771 < r) & base.B2i32(r != 65536)
d:
	g = 0
	if d&8 != 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if E == 768 {
		c = g
		goto a
	}
g:
	if i(u(d)>>4)&e != 0 {
		c = g
		goto a
	}
	t = d & 32
	if base.B2i32(t == 0)|i(u(l2&128)>>7)|e != 1 {
		c = g
		goto a
	}
	if t == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	w = 0
	if e|base.B2i32(F == w) == w {
		c = g
		goto a
	}
h:
	x = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	c = base.B2i32(d&64 == x) | base.B2i32(G == x)
a:
	if c == 0 {
		h = l
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if H != 0 {
		goto i
	}
	y = 16
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+9373616+y)), 0, 4)))
	if z == 0 {
		goto c
	}
	J = m.T0[z].(func(*base.Module, i, i, i, i, i) i)(m, l0, b, l2, l4, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	return J
b:
	return h
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+4))
	P = Fn796(m, l0, l2, L, N, O, l4, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	h = P
	goto b
f:
	s = i(u(j) >> 11)
	if d&4 == 0 {
		e = s
		goto d
	}
	f = 0
	if base.B2i32(j != f)&base.B2i32(q == f) == f {
		c = f
		goto a
	}
	e = s
	goto d
i:
	y = 12
	goto j
e:
	return 0
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, k, c, l, n, b, o, h, j, q, r, s, t, w, x, y i
	var z, d, A, B, e, C, f i
	g = 2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if k == 0 {
		goto d
	}
	c = Fn201(m, l0)
	a = m.M
	if c == 0 {
		goto d
	}
	l = Fn4797(m, c)
	a = m.M
	if l != 0 {
		b = c
		goto e
	}
d:
	n = Fn200(m, l0)
	a = m.M
	b = n
e:
	if b == 0 {
		f = g
		goto b
	}
	if b != 0 {
		goto f
	}
	h = -1
g:
	if h == 0 {
		f = g
		goto b
	}
	j = 1248
	q = Fn3788(m, l1, 47, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = j
		goto c
	}
	s = Fn3774(m, l1, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = j
		goto c
	}
	w = Fn970(m, l0, b, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	return 0
b:
	return f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = o
	goto g
c:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 523407, d, 155510)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 80, 786691, e, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = e
		goto b
	}
a:
	return 0
h:
	y = Fn3775(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		return 1
	}
	d = 1258
	goto c
}
func Fn1251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, d, e, f i
	var h, k, l, n, o, q j
	base.MemoryFill(m, l0, i(0), i(112))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	switch g + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
		f = 0
	}
e:
	return f
a:
	f = 1
	goto e
d:
	base.MemoryCopy(m, l0, l1, i(112))
	goto a
c:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = l
	c = 24
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 8))) = n
	d = 16
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = o
	e = 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = q
	goto a
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	b = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = k
	goto a
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, f, l, b, n, o, q, g, e, r, s, t, w, x i
	var y, z, h, A, c i
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j == 0 {
		c = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	f = Fn9393(m, l1, 1, l2, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	b = *I(p.Add(a, v(u(l0))+40))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if -1 < n {
		goto d
	}
	o = *I(p.Add(a, u(b)))
	e = o
c:
	if i(u(e)>>5)&1 == 0 {
		c = 0
		goto b
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 529692, 149, 490965)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn2574(m, 2, w, 1471887, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 529692, 151, 490965)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 32, 524290, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = -1
b:
	return c
a:
	return 0
d:
	q = Fn9369(m, b)
	a = m.M
	g = *I(p.Add(a, u(b)))
	if q == 0 {
		e = g
		goto c
	}
	Fn9370(m, b)
	a = m.M
	e = g
	goto c
}
func Fn1531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, d, k, l, e, n i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn1498(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l0 != 0 {
		goto c
	}
	Fn2573(m, 531510, 313, 348744)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 14, 106, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	Fn2573(m, 531510, 316, 348744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	if l1 != 0 {
		goto d
	}
	e = 9359917
e:
	*I(p.Add(a, u(b))) = e
	Fn2574(m, 14, 108, 173524, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = l1
	goto e
}
func Fn1958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, z, A, B, j, C, q, c, d, D, k, E, F, G, H i
	var J, b, e, f, r, K, s, L, l, t, w, x, n, o, N, O i
	var y, P i
	g = 0
	if l1 != 0 {
		c = l1
		d = g
		goto c
	}
	h = Fn1417(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		c = h
		d = h
		goto c
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 526315, 189, 83720)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 524291, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	b = q
	e = j
	f = q
b:
	if b == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if r == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+36)) = r + -1
g:
	Fn1420(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return e
c:
	Fn1421(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = Fn1423(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k == 0 {
		b = c
		e = g
		f = d
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	G = Fn1939(m, k, F, l0+44)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = c
		e = g
		f = d
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	b = c
	e = base.B2i32(base.B2i32(J == 0) == 0)
	f = d
	goto b
a:
	return 0
d:
	goto g
f:
	K = *I(p.Add(a, v(u(b))+24))
	s = K + -1
	*I(p.Add(a, v(u(b))+24)) = s
	L = *I(p.Add(a, v(u(b))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(L+s<<2)), 0, 4)))
	t = *I(p.Add(a, v(u(b))+32))
	if u(t) <= u(l) {
		goto e
	}
	w = *I(p.Add(a, v(u(b))+12))
	x = l - t
	*I(p.Add(a, v(u(b))+12)) = w + x
	n = x
	o = (w + -1) & 15
h:
	if n == 0 {
		goto e
	}
	if o != 0 {
		goto i
	}
	N = *I(p.Add(a, v(u(b))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = O
	y = 15
j:
	n = n + 1
	o = y
	goto h
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = l
	goto d
i:
	y = o + -1
	goto j
}
func Fn2117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, l, n, o, q, r, d, s, t, w, x, e, f, g i
	var y, z, A, h, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	Fn1463(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(l0))+80)) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	Fn1360(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+84)) = 0
	o = Fn2138(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		b = c
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if r == 0 {
		goto c
	}
	d = Fn1461(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = d
	if d == 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+80))
	w = Fn1465(m, d, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
c:
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if f == 0 {
		b = e
		goto b
	}
	g = Fn1368(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+84)) = g
	if g != 0 {
		b = e
		goto b
	}
d:
	z = *I(p.Add(a, v(u(l0))+80))
	Fn1463(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, v(u(l0))+80)) = h
	b = h
b:
	return b
a:
	return 0
}
func Fn2237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, l, A, n, C, D, e, f, g i
	var o, E, F, G, q, H, J, K, L, N i
	var h, O, r j
	s = m.G0
	c = s - 384
	m.G0 = c
	base.MemoryCopy(m, c+320, l1, i(56))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 1))))
	w = t & 252
	*B(p.Add(a, v(u(c))+320)) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 375, 1))))
	y = x | 128
	*B(p.Add(a, v(u(c))+375)) = b(y)
	Fn2217(m, c+256, c+320, 56)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c + 256
	l = 0
	A = m.G0
	n = A - 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = l - C&1
	D = *I(p.Add(a, v(u(n))+12))
	e = l
	h = 0
b:
	if e != 56 {
		goto c
	}
	f = 0
d:
	if f == 52 {
		goto e
	}
	g = d + f
	o = 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = E<<31 | i(u(F)>>1)
	f = f + o
	goto d
a:
	return
f:
	J = *I(p.Add(a, base.MemoryEA(m, 0, 14758400, 4)))
	Fn2226(m, c, J, c+256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2236(m, l0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2233(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = c + 384
	return
c:
	q = d + e
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 4)))
	r = h + O + base.I64_extend_i32_u(H&D)
	*U(p.Add(a, u(q))) = u(r)
	e = e + 4
	h = j(v(r) >> 32)
	goto b
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	*I(p.Add(a, v(u(d))+52)) = base.I32_wrap_i64(h)<<31 | i(u(G)>>1)
	goto f
}
func Fn2283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, k, l, n, o, d, q, r, s, e, f, t, w, x, g i
	var h, j, y, z i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = Fn3798(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	n = Fn3810(m, b, 532576, c+9, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(c))+68))
	if d != 0 {
		goto c
	}
	e = 2
d:
	f = Fn3811(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.T0[l2].(func(*base.Module, i, i, i) i)(m, l1, e, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = f
	j = w
e:
	Fn3799(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3882(m, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return j
	}
a:
	return 0
b:
	g = 0
	h = g
	j = g
	goto e
c:
	q = *I(p.Add(a, v(u(c))+72))
	r = Fn3810(m, b, 43428, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	e = 3
	goto d
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, l, b, f, d, n, g, o, q, r, s, t, w, x, h, y i
	var c, z, A, j, k i
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = b + 12
	d = b + 8
	if f == e {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = n
c:
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if g != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = Fn4149(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if u(r+-1089) < 4294967294 {
		goto f
	}
	t = *I(p.Add(a, v(u(b))+8))
	if t == -1 {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 527405, 552, 26374)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 102, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e
h:
	m.G0 = b + 16
	return k
b:
	goto e
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	goto b
g:
	c = 0
	z = Fn3059(m, l0, c, c, c, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	j = c
j:
	k = j
	goto h
a:
	return 0
i:
	j = 2
	goto j
}
func Fn2632(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, j, n, o, e, q, k, r, l, s, t, w i
	var x, y, d i
	b = 0
	if l0 == b {
		d = b
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == 256 {
		goto c
	}
	if f != 128 {
		goto a
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	if h == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if j == 0 {
		goto a
	}
	n = m.T0[h].(func(*base.Module, i) i)(m, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	return n
b:
	return d
a:
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		d = b
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	if q == 0 {
		d = b
		goto b
	}
	k = *I(p.Add(a, v(u(e))+64))
	if k != 0 {
		goto e
	}
	l = 0
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, s, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = x
		goto b
	}
d:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	l = r
	goto f
}
func Fn2715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, e, j, c, k, l, n, o, f i
	g = m.G0
	b = g - 64
	m.G0 = b
	base.MemoryFill(m, b+16, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if l1 != 0 {
		goto b
	}
	d = 256
c:
	*I(p.Add(a, v(u(l0))+96)) = h&-257 | d
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if j != 0 {
		goto a
	}
	f = 1
d:
	m.G0 = b + 64
	return f
b:
	d = 0
	goto c
a:
	c = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 12
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 354523
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	n = Fn2910(m, k, l, b+16)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		f = base.B2i32(n != 0)
		goto d
	}
	return 0
}
func Fn2842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, k, d, l, e, n, f, o, q, c i
	g = m.G0
	b = g - 48
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(40))
	if l0 == 0 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h&6 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531193, 1156, 403602)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 6, 147, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = b + 48
	return c
d:
	if l1 != 0 {
		goto e
	}
	c = -1
	goto b
a:
	return 0
e:
	e = 0
	if l1 == e {
		f = e
		goto f
	}
	n = Fn9478(m, l1)
	a = m.M
	f = n
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1
	*I(p.Add(a, v(u(b))+12)) = f
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+4)) = 4
	*I(p.Add(a, u(b))) = 240467
	o = Fn3361(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
	goto b
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, b, c, n, f, d, g, o, h, q, r, s i
	var k, t, w j
	e = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	c = b + 32
	if l1 == e {
		f = e
	} else {
		n = Fn9478(m, l1)
		a = m.M
		f = n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 232944
	d = b + 12
	g = 0
	if l2 == g {
		h = g
	} else {
		o = Fn9478(m, l2)
		a = m.M
		h = o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = h
	*I(p.Add(a, v(u(d))+8)) = l2
	*I(p.Add(a, v(u(d))+4)) = 4
	*I(p.Add(a, u(d))) = 155499
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = k
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = t
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = k
	w = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = w
	r = Fn2884(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	m.G0 = b + 96
	return r
}
func Fn2955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, c, l, n, o, e, q, f, r, s, t, g, w, h, x i
	var y, z, j, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b != 0 {
		f = b
		goto b
	}
	k = *I(p.Add(a, u(l1)))
	c = Fn2987(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = c
	if c != 0 {
		f = c
		goto b
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531098, 37, 67135)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 524294, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r != 0 {
		goto d
	}
	return 1
a:
	return 0
d:
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = Fn3002(m, s, f, t, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = base.B2i32(g != 0)
	if b != 0 {
		d = h
		goto c
	}
	if g != 0 {
		d = h
		goto c
	}
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, v(u(l1))+4))
	Fn2988(m, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, v(u(l1))+4)) = j
	d = j
c:
	return d
}
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, x, c, y, z, A, e, k, B, l, n, g, o, f, h i
	var j, C, q, D, E, r, s, t, F, d, G, H i
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	c = Fn3127(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	switch l3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	e = 0
	k = l3 + -2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	l = Fn4797(m, B)
	a = m.M
	if e < l {
		goto e
	}
	n = e
f:
	if u(n) <= u(k) {
		d = e
		goto a
	}
	g = b + 48
	o = Fn4615(m, c)
	a = m.M
	if o != 0 {
		goto g
	}
	s = 0
h:
	t = s
i:
	if t == 0 {
		d = e
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+48+k<<2)), 0, 4)))
	d = F
a:
	G = Fn3181(m, l0, l1, l2, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 96
		return G
	}
b:
	return 0
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	d = A
	goto a
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = z
	goto a
e:
	n = l
	goto f
g:
	if g|b == 0 {
		t = 1
		goto i
	}
	f = 0
	h = b
	j = g
j:
	if o == f {
		s = 1
		goto h
	}
	C = *I(p.Add(a, v(u(c))+76))
	q = Fn4798(m, C, f)
	a = m.M
	if g == 0 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = D
k:
	if b == 0 {
		goto l
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = E
l:
	r = 4
	f = f + 1
	h = h + r
	j = j + r
	goto j
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var d, b, e, f, g, c, h, j, k, l, n, o i
	_, _ = e, n
	d = m.G0
	b = d - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l8
	*I(p.Add(a, v(u(b))+24)) = l7
	*I(p.Add(a, v(u(b))+20)) = l6
	*I(p.Add(a, v(u(b))+16)) = l5
	*I(p.Add(a, v(u(b))+12)) = l4
	*I(p.Add(a, v(u(b))+8)) = l3
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	if l2 != 0 {
		goto c
	}
	e = Fn3955(m, l0, 1035, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	if l2 != 0 {
		goto d
	}
	c = 0
e:
	h = Fn3481(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3481(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != k {
		goto b
	}
	*I(p.Add(a, u(b))) = c
	n = Fn3506(m, l2, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	c = g
	goto e
}
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, j, k, l, n, o, q, r, s, d, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 523578, 201, 77266)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = *I(p.Add(a, v(u(l0))+4))
	switch h + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523578, 208, 77266)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 15, 124, d, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = Fn3839(m, l1, l2, b, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = Fn3838(m, l1, l2, b, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, j, k, l, n, o, q, r, s, d, t i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 523578, 236, 75830)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 15, 786690, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = *I(p.Add(a, v(u(l0))+4))
	switch h + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523578, 243, 75830)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 15, 124, d, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = Fn3841(m, l1, l2, b, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return o
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = Fn3840(m, l1, l2, b, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
}
func Fn3940(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, j, e, f, k, l, g, n, o i
	b = Fn3731(m, 8, 529502, 259)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto b
	}
	d = Fn3747(m, c, 529502, 264)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	if d != 0 {
		goto b
	}
	g = 0
e:
	Fn3734(m, g, 529502, 275)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3734(m, b, 529502, 276)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	return 0
c:
	return b
a:
	return 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto c
	}
	f = Fn3747(m, e, 529502, 269)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	if f != 0 {
		goto c
	}
	l = *I(p.Add(a, u(b)))
	g = l
	goto e
}
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, k, e, f, g, l, n, o, q, h, r, s, j i
	if l3 == 0 {
		goto c
	}
	c = Fn9478(m, l3)
	a = m.M
	if c < l1 {
		goto d
	}
	b = l1
e:
	if b == 0 {
		j = b
		goto b
	}
	base.MemoryCopy(m, l0, l3, b)
	return b
b:
	return j
c:
	if l2 != 0 {
		goto f
	}
	d = 0
g:
	k = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 17637136, 1))))
	if e != 0 {
		goto h
	}
	f = k
i:
	if e != 0 {
		goto j
	}
	g = 1027737
k:
	l = Fn2777(m, l0, d, l1, g, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531341, 62, 321938)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 9, 109, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l1 == 0 {
		goto m
	}
	base.MemoryFill(m, l0, i(0), l1)
m:
	return -1
d:
	b = c
	goto e
l:
	s = Fn9478(m, l0)
	a = m.M
	j = s
	goto b
f:
	d = 4
	goto g
h:
	f = 17637136
	goto i
j:
	g = f
	goto k
a:
	return 0
}
func Fn4513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, j, d, k, l, n, o, e, q, r, s, t, w i
	var c i
	b = 0
	if l1 == b {
		c = b
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	if u(l1) <= u(f-g) {
		goto c
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 526336, 359, 289578)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 36, 125, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	l = *I(p.Add(a, u(l0)))
	if l != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 526336, 364, 289578)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 36, 786691, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
d:
	r = Fn4511(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = b
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	c = t + w
	goto b
}
func Fn4650(m *base.Module) int32 {
	a := m.M
	var b, g, c, h, d, j, e, k, f, l, n, o, q, r, s, t i
	var w, x i
	b = Fn3731(m, 20, 524608, 36)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = Fn1366(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	if c == 0 {
		goto b
	}
	d = Fn1366(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if d == 0 {
		goto b
	}
	e = Fn1366(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	if e == 0 {
		goto b
	}
	f = Fn1366(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	if f == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	Fn1363(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn1363(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn1363(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn1363(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3734(m, b, 524608, 54)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, f, o, g, q, r, h, s, c, d, t, w, x i
	var b, y, z, j i
	if -1 < l1 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531401, 452, 329906)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 40, 103, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return -1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f != 0 {
		goto d
	}
	g = -1
e:
	if l1 < g {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 531401, 456, 329906)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 40, 102, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return -1
	}
a:
	return 0
f:
	c = *I(p.Add(a, v(u(l0))+4))
	d = 0
	if c == d {
		b = d
		goto b
	}
	if l1 < 0 {
		b = d
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t <= l1 {
		b = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+l1<<2)), 0, 4)))
	b = x
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 1 < u(y+-1) {
		j = -1
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	j = z
g:
	return j
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = o
	goto e
}
func Fn6033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var f, g, h, j, b, c, a, e, n, k, o, l i
	f = l0 + 32
	g = l0 + 384
	h = l0 + 256
	j = l0 + 128
	b = l1
	c = l2
	a = l3
	for {
		if u(a) < 1073741824 {
			break
		}
		e = 1073741824
		n = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 1))))
		k = 1
		Fn3631(m, c, b, 8, e, j, h, g, f, i(u(n)>>(uint(k)%32))&k)
		d = m.M
		b = b + e
		c = c + e
		a = a + -1073741824
		continue
		break
	}
	if a == 0 {
	} else {
		o = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 80, 1))))
		l = 1
		Fn3631(m, c, b, 8, a, j, h, g, f, i(u(o)>>(uint(l)%32))&l)
		d = m.M
	}
	return 1
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, c, d, k, l, n, o, q, g, r, h, s, e, t, w, x i
	var y, z, A, b, B, j i
	_ = z
	f = 0
	if l2&1 == f {
		j = f
		goto c
	}
	c = 0
	d = Fn3230(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	l = m.T0[l4].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = c
		goto b
	}
	if l5 == 0 {
		goto d
	}
	o = Fn3888(m, l0+8, l5, l6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		b = c
		goto b
	}
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		goto e
	}
	h = 0
f:
	s = *I(p.Add(a, u(l0)))
	e = Fn5701(m, s, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn6323(m, e, d, w, 2266, l0+8, h, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn1260(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = x
b:
	Fn3229(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = b
c:
	return j
a:
	return 0
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = r
	goto f
}
func Fn6993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, c i
	b = 0
	e = m.G0
	d = e - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	f = Fn6987(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = b
		goto b
	}
	h = Fn3790(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		c = b
		goto b
	}
	k = m.T0[l2].(func(*base.Module, i, i, i) i)(m, l0, l3, d+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = b
		goto b
	}
	n = i(*B(p.Add(a, v(u(d))+12)))
	if n&128 == 0 {
		goto c
	}
	o = Fn3788(m, l0, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = b
		goto b
	}
c:
	r = Fn3775(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = b
		goto b
	}
	t = Fn3788(m, l0, 2, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = b
		goto b
	}
	x = Fn6988(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	m.G0 = d + 16
	return c
a:
	return 0
}
func Fn7141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, j, b, k, c, l, n, o, q, r, s, t, w i
	var x, y, d i
	if l0 == 0 {
		goto d
	}
	e = 1
	if l1 == 0 {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		d = e
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = Fn2080(m, g, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	b = Fn3819(m, l1, 28007)
	a = m.M
	if b == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = Fn1416(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if n != 5 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	r = Fn2019(m, l0, o, q, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
e:
	Fn1420(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	return 0
b:
	return d
a:
	return 0
c:
	x = Fn1911(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto b
f:
	Fn1420(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, q, w, c, x, y, z, l, d, r, A, e, B, C, D i
	var n, f, s, E, g, F, G, H, o, h, t, J, j, K, L, N i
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
	w = Fn9471(m, 375309, q)
	a = m.M
	if w != 0 {
		goto h
	}
	c = b
c:
	if c == 0 {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = Fn3825(m, c, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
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
	A = Fn9471(m, 329564, r)
	a = m.M
	if A != 0 {
		goto k
	}
	e = d
d:
	if e == 0 {
		goto l
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = Fn3825(m, e, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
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
	E = Fn9471(m, 64852, s)
	a = m.M
	if E != 0 {
		goto n
	}
	g = f
e:
	if g == 0 {
		goto o
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = Fn3848(m, g, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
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
	J = Fn9471(m, 375519, t)
	a = m.M
	if J != 0 {
		goto q
	}
	j = h
f:
	if j == 0 {
		goto r
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = Fn3832(m, j, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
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
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, j, c, k, d, l, n, o, q, r, s, f, t, w, x i
	var e, y, z, A, g i
	_, _, _ = l, r, w
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn5701(m, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	if c == d {
		g = d
		goto c
	}
	l = Fn2576(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn4263(m, c, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn2578(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if -1 < o {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+12))
	if f == 0 {
		goto b
	}
	Fn1490(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 0
b:
	w = Fn1260(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	y = *I(p.Add(a, v(u(b))+12))
	z = Fn7760(m, l0, e, e, e, y, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
c:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn8046(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, k, d, l, e, f, n, o, g, q i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(j)
	*I(p.Add(a, v(u(c))+8)) = l0
	Fn8039(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if 2147483646 < u(d) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+120)) = d + 1
	g = l0
c:
	Fn8040(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
a:
	return
b:
	Fn8007(m, l0+24, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+120))
	if 2147483646 < u(e) {
		goto b
	}
	f = 1
	*I(p.Add(a, v(u(l0))+120)) = e + f
	n = i(*B(p.Add(a, v(u(c))+12)))
	if n != f {
		goto d
	}
	o = *I(p.Add(a, v(u(c))+8))
	g = o
	goto c
}
func Fn8176(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l i
	_, _ = h, k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 9687192
	*I(p.Add(a, u(b))) = 9687152
	*I(p.Add(a, v(u(b))+12)) = 9686584
	*I(p.Add(a, v(u(b))+8)) = 9687172
	e = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < e {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+44))
	g = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, f, g&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	h = Fn8423(m, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn8067(m, b+64)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		Fn9018(m, b, 148)
		a = m.M
		return
	}
b:
	return
}
func Fn8463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, k, l, n i
	var o j
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9689368
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1 + -1
	c = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if c&1 != 0 {
		goto b
	}
	d = Fn8947(m, 17640228)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = f
	Fn8949(m, 17640228)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = n
	return l0
a:
	return 0
c:
	h = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn8675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c j
	var f, g, b, h, k, l, n, d, e, r, s, o, q, t, w i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(c) < 4294967296 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = base.I32_wrap_i64(j(v(c) >> 32))
	h = g + b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(h) <= u(k) {
		o = f
		q = g
		goto c
	}
	l = k << 1
	n = h + 992
	if u(n) < u(l) {
		goto d
	}
	d = n
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, f, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto f
	}
	s = *I(p.Add(a, v(u(l1))+4))
	o = e
	q = s
c:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, o+q, base.I32_wrap_i64(c), b)
g:
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = t + b
b:
	return
f:
	Fn9185(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l
	goto e
a:
	return
}
func Fn9932(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, d, k, l, n, o, q, e, c, r, s, t, w, x, y, z i
	var f, A i
	var C, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+116))
	if n != 0 {
		goto b
	}
	e = 8
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+e)), 0, 4)))
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	f = l0 + 105
	g = 0
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	return g
a:
	return 0
b:
	e = 4
	goto c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	C = m.T0[y].(func(*base.Module, i) j)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = c + 106
	g = C
	goto e
}
func Fn9988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn9999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn10549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, e, j, k, l i
	d = Fn9798(m, 184)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = Fn12000(m, d, l1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(h)
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = e
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, u(c))) = 9760504
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	*B(p.Add(a, v(u(c))+160)) = b(j)
	*I(p.Add(a, v(u(c))+168)) = c + 164
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(k)
	Fn10070(m, c, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return d
a:
	return 0
}
func Fn10554(m *base.Module, l0 int32) {
	a := m.M
	var j, k, d, b, e, l, f, n, o, q, r, g, s, c, h, t i
	var w, x, y i
	_, _ = q, x
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if j == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+40)) = 0
b:
	k = *I(p.Add(a, v(u(l0))+24))
	if k == 0 {
		goto c
	}
	d = 0
	b = d
	e = d
d:
	l = *I(p.Add(a, v(u(l0))+20))
	f = l + b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = e + 1
	s = *I(p.Add(a, v(u(l0))+24))
	if u(g) < u(s) {
		b = b + 12
		e = g
		goto d
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
c:
	c = *I(p.Add(a, v(u(l0))+12))
	h = 0
	*I(p.Add(a, v(u(l0))+12)) = h
	if c == h {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	Fn9018(m, l0, 48)
	a = m.M
	return
a:
	return
}
func Fn10789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, d, q, r, s, g, t, w, x, y, z, A, h, C i
	var D, E, F, G, k i
	var l, H, K, L, e, N, f, n j
	_ = C
	o = m.G0
	b = o - 544
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 516, 4))) = 0
	c = b + 520
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = base.I32_div_s(d+8, i(9))
	if d < 19 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if r != 0 {
		goto d
	}
	l = 1000000000000000000
e:
	*J(p.Add(a, u(c))) = l
f:
	y = Fn10788(m, l0, b+520, b+516)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+516))
	if A == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4))) = 512
	h = 0
	C = Fn52019(m, l1, b, b+540, h, h)
	a = m.M
	D = *I(p.Add(a, v(u(b))+540))
	*I(p.Add(a, v(u(b))+512)) = D
	E = *I(p.Add(a, v(u(b))+516))
	F = Fn10785(m, l0, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		k = 7
		goto h
	}
g:
	k = y
h:
	m.G0 = b + 544
	return k
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if 8 < u(d+-10) {
		goto i
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	H = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	K = j(*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))))
	e = H*1000000000 + K
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	if u(s+16) < 17 {
		f = 0
		goto j
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	N = j(*I(p.Add(a, base.MemoryEA(m, v(u(w+q<<2)), 0, 4))))
	f = N
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if x != 1 {
		goto k
	}
	n = 0
	*J(p.Add(a, v(u(c))+8)) = n - f
	*J(p.Add(a, u(c))) = n - e
k:
	goto f
d:
	l = -1000000000000000000
	goto e
i:
	if 8 < u(d+-1) {
		e = 0
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	L = j(*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))))
	e = L
	goto b
a:
	return 0
}
func Fn10941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, h, b, e, j, k, c, l, n, o, q, r, s, t i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 4)))
	d = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if e != 1 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = j
c:
	l = Fn28815(m, 30, b+e, c, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+156))
	q = *I(p.Add(a, v(u(l0))+4))
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	Fn10936(m, s, q+o, c, d, 882979)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	return l1
a:
	return 0
b:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = k
	goto c
}
func Fn10950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, q, g, j, k, c, l, n, h, r, s, f, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if e != 1 {
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		g = q
	} else {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		g = o
	}
	j = l3 - e
	if u(g) < u(j) {
		k = g
	} else {
		k = j
	}
	if u(l3) < u(e) {
		c = 0
	} else {
		c = k
	}
	if l3 != 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
		l = 1
		n = l1 + l
		h = *I(p.Add(a, v(u(l0))+156))
		if l3 == l {
			f = h
			d = n
		} else {
			if h != 2 {
				f = h
				d = n
			} else {
				r = i(u(c) >> 8)
				*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(r)
				s = *I(p.Add(a, v(u(l0))+156))
				f = s
				d = l1 + 2
			}
		}
	} else {
		f = e
		d = l1
	}
	if c == 0 {
	} else {
		base.MemoryCopy(m, d, l2+f, c)
	}
	return d + c
}
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, k, l, n, o, q, c, r, s, t, e, f, w, x, g i
	var y, z, A i
	_ = z
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if l3 != 0 {
		d = l3 & 255
	} else {
		d = h
	}
	switch d + -1 {
	case 0:
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		c = k
	case 1:
		l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		c = l
	case 2:
		n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
		c = n | o<<16
	case 3:
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		c = q
	default:
		c = 0
	}
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 344, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, v(u(l0))+104)))
	f = t + i(u(e)>>3)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	x = i(j(w) | j(i(1)<<(uint(e&7)%32)))
	*B(p.Add(a, u(f))) = b(x)
	g = l2 + d
	y = *I(p.Add(a, v(u(l0))+144))
	z = Fn10965(m, l0, g, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	return g + c
}
func Fn11506(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, l, z, d, b, n, e, A, o, B, q, r, f, c, s i
	var g, t, w, x, C, y i
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if j == h {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if z == 0 {
		goto a
	}
	d = 0
	b = -40
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	if l0 < e {
		goto b
	}
	if n+e <= l0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l))+4))
	o = 2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+(l0-e)<<(uint(o)%32)+d<<(uint(o)%32))), 0, 4)))
	r = B
d:
	return r
a:
	f = h
	c = -40
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[2]))), 0, 4)))
	if l0 < g {
		goto f
	}
	if l0 < s+g {
		goto g
	}
f:
	t = c + 4
	if t != 0 {
		f = s + f
		c = t
		goto e
	}
	return 0
h:
	r = 433701
	goto d
b:
	q = b + 4
	if q != 0 {
		d = n + d
		b = q
		goto c
	}
	goto h
g:
	w = 0
	x = f + l0 - g
	if x < w {
		y = w
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[3]))), 0, 4)))
	y = C
i:
	return y
}
func Fn11965(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, g, h, d, e, k, l, n, o, q, r, f i
	var s, t j
	c = m.G0
	b = Fn52206(m, 20, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if b == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9823728
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	e = b + 8
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if k < d {
		goto d
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = s
	f = 16
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = l
	return b
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	return b
d:
	n = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+12))
	Fn7948(m, e, n, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
	r = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto b
}
func Fn12024(m *base.Module, l0 int32) {
	a := m.M
	var h, j, w, d, k, e, l, n, o, q, x, r, c, s, f, t i
	var g, y i
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if j != 0 {
		w = *I(p.Add(a, v(u(l0))+116))
		d = h
		k = j
		e = w
		l = 0
		for {
			n = 255
			o = l & n
			q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 1))))
			r = x & n
			if u(r) < u(o) {
				c = o
			} else {
				c = r
			}
			*B(p.Add(a, v(u(l0))+104)) = b(c)
			s = *I(p.Add(a, v(u(q))+80))
			if u(s) < u(d) {
				f = d
			} else {
				f = s
			}
			t = k + -1
			if t != 0 {
				d = f
				k = t
				e = e + 4
				l = c
				continue
			}
			break
			break
		}
		if c == 31 {
			g = 23
		} else {
			g = c + 17
		}
		*I(p.Add(a, v(u(l0))+80)) = g
		if u(f) <= u(g) {
		} else {
			*I(p.Add(a, v(u(l0))+80)) = 23
			y = 31
			*B(p.Add(a, v(u(l0))+104)) = b(y)
		}
		return
	}
	*I(p.Add(a, v(u(l0))+80)) = 17
	return
}
func Fn12129(m *base.Module, l0 int32) float64 {
	a := m.M
	var o, k, q, r, s, t, w, l, x, e, g, y, z i
	var c, A, C, E, F, f, n, h d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	c = m.T0[r].(func(*base.Module, i) d)(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		h = d(0)
		goto c
	}
	x = m.G0
	e = x - 16
	m.G0 = e
	g = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(g) {
		goto d
	}
	if u(g) < 1044381696 {
		f = c
		goto a
	}
	A = Fn11988(m, c, d(0), 0)
	a = m.M
	f = A
a:
	m.G0 = e + 16
	if base.F64_eq(f, d(0)) != 0 {
		goto e
	}
	n = base.F64_div(d(1), f)
	if base.I64_reinterpret_f64(n)&9223372036854775807 < 9218868437227405312 {
		h = n
		goto c
	}
e:
	Fn13471(m, l0, 936065)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = d(0)
c:
	return h
b:
	return d(0)
d:
	if !(u(g) < 2146435072) {
		f = base.F64_sub(c, c)
		goto a
	}
	y = Fn11984(m, c, e)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	F = Fn11988(m, C, E, y&1)
	a = m.M
	f = F
	goto a
}
func Fn12133(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, b, h, k, l, n, o, q, c, r, f, s, t i
	var w j
	var x, e d
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if h != 2 {
		goto c
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 736, 4)))
	w = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = base.F64_convert_i64_u(w)
b:
	m.G0 = b + 16
	return e
c:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 740, 4)))
	c = m.T0[q].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	e = d(0)
	goto b
a:
	return d(0)
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f + s
	x = Fn65650(m, f, b+8, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = x
	goto b
}
func Fn12605(m *base.Module, l0 int32) int32 {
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
func Fn12606(m *base.Module, l0 int32) {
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
func Fn12615(m *base.Module, l0 int32) int32 {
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
func Fn12616(m *base.Module, l0 int32) {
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
func Fn12625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, d, l, e, f, n, g, o, q, r, s, h i
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if l != 243 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 4
	*I(p.Add(a, v(u(c))+20)) = 15060140
	e = 0
	*I(p.Add(a, v(u(c))+16)) = e
	*B(p.Add(a, v(u(c))+12)) = b(e)
	*I(p.Add(a, v(u(c))+8)) = 15
	f = 1
	n = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if n&4096 != 0 {
		goto b
	}
	g = 3
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
	o = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, d, l1, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r != 0 {
		h = f
		goto e
	}
a:
	*I(p.Add(a, v(u(l0))+80)) = 21
	h = 0
e:
	m.G0 = c + 32
	return h
b:
	g = f
	goto c
d:
	return 0
}
func Fn12876(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+236)) = c
		*B(p.Add(a, v(u(l0))+240)) = b(c)
		g = *I(p.Add(a, v(u(l0))+224))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+224)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+220)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+216)) = d
		*B(p.Add(a, v(u(l0))+220)) = b(d)
		j = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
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
func Fn12877(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+236)) = c
		*B(p.Add(a, v(u(l0))+240)) = b(c)
		g = *I(p.Add(a, v(u(l0))+224))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+224)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+220)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+216)) = d
		*B(p.Add(a, v(u(l0))+220)) = b(d)
		j = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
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
func Fn13146(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 304, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, c, l1)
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
func Fn13363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, b, j, k, l, f, e, n, o, g, q, r, s, t, w i
	var x, y, c i
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if j != 1 {
		c = d
		goto b
	}
	k = Fn13128(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f == 0 {
		c = d
		goto b
	}
	e = l0 + 212
	n = Fn10068(m, f, l1, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 600, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = d
		goto b
	}
	w = *I(p.Add(a, u(e)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	Fn52178(m, 1166, 0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn13415(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, j, k, n, o, q, r, l, g, c, s, t, w, x, y i
	var z, e, A, f i
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if h == d {
		f = d
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if j == 0 {
		f = d
		goto a
	}
	k = l0 + 140
	n = Fn17312(m, h, j, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		goto d
	}
	q = 1
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	f = d
a:
	return f & 1
d:
	r = *I(p.Add(a, v(u(l0))+120))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	g = i(*B(p.Add(a, v(u(l0))+140)))
	if g != 1 {
		e = g
		goto b
	}
	if l&1 != 0 {
		e = g
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+144))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if s != 0 {
		e = 1
		goto b
	}
	t = Fn28850(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = t
	x = 0
	*B(p.Add(a, v(u(c))+4)) = b(x)
	y = 1
	*B(p.Add(a, v(u(c))+24)) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	e = z
b:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 1))) = b(A)
	f = e
	goto a
c:
	return 0
}
func Fn13872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn13964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn13965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn13969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn14665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, k, d, c, l, n, o, q, e, f, r, s, g, t i
	var w j
	h = m.G1
	b = l3
c:
	if b == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if k != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if d == 0 {
		goto a
	}
	c = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, b, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 500, 4)))
	w = m.T0[o].(func(*base.Module, i) j)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = w
d:
	return c
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1724, 4)))
	if f != 0 {
		g = f
		goto e
	}
	r = Fn26320(m, e, 17710116)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = r
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	b = t
	goto c
b:
	return 0
}
func Fn14772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g, c, h i
	_ = e
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = l6
	*I(p.Add(b, v(u(a))+16)) = l5
	*I(p.Add(b, v(u(a))+12)) = l4
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, v(u(a))+4)) = l2
	if l1 != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*I(p.Add(b, v(u(a))+24)) = 8483
	e = Fn26360(m, l0, a+24, 1, 8, a+4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	m.G0 = a + 32
	return
b:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g != 0 {
		goto a
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 200, 4)))
	if c == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, i, i, i, i, i, i, i))(m, l1, l0, l2, l3, l4, l5, l6)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		goto a
	}
c:
	return
}
func Fn15121(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, d, e, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z, A j
	f = m.G0
	c = Fn9012(m, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	e = c + 16
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if h < d {
		goto c
	}
	z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = z
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
d:
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = y
	return
b:
	return
c:
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, e, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if r != 1 {
		goto e
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < s {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+16))
	w = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, t, w&2147483647)
	a = m.M
a:
	Fn9018(m, c, 32)
	a = m.M
f:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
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
func Fn15197(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	_, _ = j, l
	b = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 9686584
	e = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+8)) = e
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < f {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+44))
	h = *I(p.Add(a, v(u(l0))+52))
	Fn9018(m, g, h&2147483647)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+12)) = 9686480
	j = Fn8423(m, l0+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn8075(m, l0+64)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l0
	}
b:
	return 0
}
func Fn15264(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, l, n, e, o, c, q, f, r i
	var g j
	k = m.G0
	d = k - 32
	m.G0 = d
	l = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 2))) = h(l)
	*J(p.Add(a, v(u(d))+20)) = 1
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
func Fn15361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, e, f, g, n, o, q, c, r, s, t, w, x, y, z, A i
	var C, D, h, d, E, F, G, H, J, K, L, N, O, k i
	var P j
	l = m.G0
	if l1 == l2 {
		goto a
	}
	e = 0
b:
	f = l3 + e
	g = l1 + e
	n = Fn15512(m, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 1))) = b(D)
	h = e + 40
	if l1+h != l2 {
		e = h
		goto b
	}
	d = l1
d:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < E {
		goto e
	}
	F = *I(p.Add(a, v(u(d))+24))
	G = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, F, G&2147483647)
	a = m.M
e:
	H = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < H {
		goto f
	}
	J = *I(p.Add(a, v(u(d))+12))
	K = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, J, K&2147483647)
	a = m.M
f:
	L = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < L {
		goto g
	}
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
g:
	k = d + 40
	if k != l2 {
		d = k
		goto d
	}
a:
	return
c:
	q = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	if e == 0 {
		goto h
	}
	c = f + -40
i:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < r {
		goto j
	}
	s = *I(p.Add(a, v(u(c))+24))
	t = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, s, t&2147483647)
	a = m.M
j:
	w = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < w {
		goto k
	}
	x = *I(p.Add(a, v(u(c))+12))
	y = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, x, y&2147483647)
	a = m.M
k:
	z = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < z {
		goto l
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
l:
	if c != l3 {
		c = c + -40
		goto i
	}
h:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return
}
func Fn15480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, l, f, g, d, n, o, q, r, s, t, h, e, w, x i
	var y, z j
	k = m.G0
	c = Fn9012(m, 40)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	g = c + 16
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if n < f {
		goto b
	}
	y = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = o
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = 0
	return
a:
	return
b:
	q = *I(p.Add(a, u(d)))
	r = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, g, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	h = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	if e == h {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if w != 1 {
		goto e
	}
	Fn15483(m, e+16)
	a = m.M
e:
	Fn9018(m, e, 40)
	a = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn15516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, l, e, n, f, o, g, q, r, s, t, w, x i
	var y d
	var z j
	_ = q
	c = 0
	h = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == c {
		goto a
	}
	l = 0
	e = b & (l - b)
	*I(p.Add(a, u(l1))) = e ^ b
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17823960, 4)))
	f = *I(p.Add(a, k[4]))
	o = base.I32_div_s(n-f, i(12))
	y = Fn11974(m, base.F64_convert_i32_u(e))
	a = m.M
	g = base.I32_trunc_sat_f64_u(y)
	if u(o) < u(g) {
		goto a
	}
	q = Fn9696(m, l0, f+g*12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	return
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return
}
func Fn15642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, k, l, c, d, n, o, q, e, r, s i
	var f, t j
	g = m.G0
	b = Fn9012(m, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	n = m.T0[d].(func(*base.Module, i) i)(m, base.I32_wrap_i64(f))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*I(p.Add(a, u(b))) = n
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 856, 4)))
	*I(p.Add(a, v(u(l0))+856)) = b
	if e == 0 {
		goto d
	}
	Fn15632(m, l0+856, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = 256
	*H(p.Add(a, v(u(l0))+854)) = h(s)
	return
a:
	return
c:
	q = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn9018(m, b, 16)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn15697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, g, c, h, e, k, b, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, N, f i
	var O, P j
	d = 0
	g = m.G0
	c = g - 48
	m.G0 = c
	h = base.AtomicLoad32_8u(m, d, i(17692616))
	if h != 1 {
		f = d
		goto c
	}
	e = Fn9012(m, 124)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn15512(m, c+12, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn15698(m, e, l0, b, l2, l3, l4, l5, l6, l7)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < D {
		goto e
	}
	E = *I(p.Add(a, v(u(b))+24))
	F = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, E, F&2147483647)
	a = m.M
e:
	G = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < G {
		goto f
	}
	H = *I(p.Add(a, v(u(b))+12))
	J = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, H, J&2147483647)
	a = m.M
f:
	K = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < K {
		goto g
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
g:
	f = n
c:
	m.G0 = c + 48
	return f
a:
	return 0
b:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 124)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
d:
	q = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < r {
		goto h
	}
	s = *I(p.Add(a, v(u(b))+24))
	t = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, s, t&2147483647)
	a = m.M
h:
	w = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < w {
		goto i
	}
	x = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, x, y&2147483647)
	a = m.M
i:
	z = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
}
func Fn15763(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, l, h, d, j, n, k i
	if l0 == 0 {
		goto a
	}
	b = l0
c:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = c + -37
	if 21 < u(e) {
		goto d
	}
	if i(1)<<(uint(e)%32)&2098177 != 0 {
		goto a
	}
d:
	if c == 95 {
		goto a
	}
	if c != 0 {
		goto e
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f == 0 {
		goto a
	}
	g = 1
	l = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	h = f
	d = l0 + g
f:
	j = h & 255
	if j == 46 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+g+j)), 0, 1))))
	if n&4 != 0 {
		goto b
	}
	return 1
a:
	return 0
e:
	b = b + 1
	goto c
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if k != 0 {
		h = k
		d = d + 1
		goto f
	}
	goto a
	goto a
}
func Fn15815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, c, h, d, e, f, j, k, l, n, o i
	_, _ = h, k
	g = m.G0
	a = g - 12016
	m.G0 = a
	c = 0
c:
	h = Fn12388(m, a+c)
	b = m.M
	d = c + 1200
	if d != 12000 {
		c = d
		goto c
	}
	Fn16233(m, a, 2, 7)
	b = m.M
	*I(p.Add(b, base.MemoryEA32(m, u(a), 12012, 12016))) = 10282684
	if l1 != 0 {
		goto d
	}
	e = 2048
e:
	f = Fn23974(m, l0, a, e, a+12012)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	k = Fn16236(m, a, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	Fn16220(m, l0)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = a + 12016
	return f
d:
	e = 2082
	goto e
a:
	return 0
f:
	Fn23920(m, l0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, o, g, h, q, r, s, t, e, b, w, x, j, k i
	var l, n i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = o
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	q = Fn15909(m, l0, d<<(uint(h)%32))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = h
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	e = s
	b = t
e:
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
i:
	x = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto j
	}
	j = l0 + 8
k:
	if b < 0 {
		goto l
	}
	k = b
m:
	l = 60
	base.MemoryCopy(m, j+k*l, l1, l)
	n = 0
g:
	return n
a:
	d = f
	goto b
c:
	g = 10
	goto d
f:
	return 0
h:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto i
j:
	j = x
	goto k
l:
	k = e
	goto m
}
func Fn15833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, o, g, h, q, r, s, t, e, b, w, x, j, k i
	var l, n i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = o
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	q = Fn15906(m, l0, d<<(uint(h)%32))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = h
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	e = s
	b = t
e:
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
i:
	x = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto j
	}
	j = l0 + 8
k:
	if b < 0 {
		goto l
	}
	k = b
m:
	l = 36
	base.MemoryCopy(m, j+k*l, l1, l)
	n = 0
g:
	return n
a:
	d = f
	goto b
c:
	g = 10
	goto d
f:
	return 0
h:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto i
j:
	j = x
	goto k
l:
	k = e
	goto m
}
func Fn15862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, o, g, h, q, r, s, t, e, b, w, x, j, k i
	var l, n i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = o
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	q = Fn15935(m, l0, d<<(uint(h)%32))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = h
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	e = s
	b = t
e:
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
i:
	x = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto j
	}
	j = l0 + 8
k:
	if b < 0 {
		goto l
	}
	k = b
m:
	l = 232
	base.MemoryCopy(m, j+k*l, l1, l)
	n = 0
g:
	return n
a:
	d = f
	goto b
c:
	g = 10
	goto d
f:
	return 0
h:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto i
j:
	j = x
	goto k
l:
	k = e
	goto m
}
func Fn16569(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d j
	var o, b, c, e, f, q, r, g, h, s, k, t, w, l, x, y i
	n = Fn7923(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if b == -1 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+40))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	f = e + b<<3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 4)))
	if r == b {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	g = base.I32_wrap_i64(d)
	if g == 0 {
		goto c
	}
	h = base.I32_wrap_i64(j(v(d)>>30)) & -4
	if h == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	base.MemoryCopy(m, s, g, h)
c:
	*I(p.Add(a, v(u(c))+560)) = b
a:
	k = *I(p.Add(a, v(u(l0))+28))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	l = m.T0[w].(func(*base.Module, i) i)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn13975(m, l0+128, n, base.B2i32(l == 0))
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return l
	}
b:
	return 0
}
func Fn16602(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, b, c, k, l, n, e, f, o, q, g, r, s, t, w i
	var x, y, z, h i
	j = m.G0
	d = 16
	b = j - d
	m.G0 = b
	c = l0 + d
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 1))))
	if k != 0 {
		e = 0
		goto b
	}
	l = Fn20684(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
b:
	f = l0 + 400
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4)))
	q = *I(p.Add(a, v(u(l0))+404))
	g = q + e
	if u(g) <= u(o) {
		goto c
	}
	r = Fn28751(m, f, g, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
c:
	t = Fn20685(m, c, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		h = 0
		goto e
	}
d:
	x = Fn20684(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	Fn52178(m, 1037, 1024, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 1
e:
	m.G0 = b + 16
	return h
a:
	return 0
}
func Fn16607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, f, t, w, x, b, y, g, d, z, h, e, A, B i
	var k, C, c, D, l, E, n i
	var o j
	_, _, _ = y, A, D
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = o
	*I(p.Add(a, u(l0))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	if -1 < s {
		goto c
	}
	f = r
d:
	t = Fn14414(m, l0, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+12))
	b = *I(p.Add(a, v(u(l1))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto e
	}
	g = b
f:
	if g == 0 {
		goto b
	}
	d = l1 + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto g
	}
	h = d
h:
	e = h
i:
	A = Fn16608(m, l0, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = e + 8
	C = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	D = base.B2i32(c < 0)
	if c < 0 {
		goto j
	}
	l = d
k:
	E = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto l
	}
	n = c
m:
	if k != l+n<<3 {
		e = k
		goto i
	}
b:
	return l0
c:
	f = 8
	goto d
a:
	return 0
e:
	g = x
	goto f
g:
	h = z
	goto h
j:
	l = C
	goto k
l:
	n = E
	goto m
}
func Fn16615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, f, o, q, c, r, g, d, h, s, k, t i
	var w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(l) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 3
	if u(n-e) < u(f) {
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
	o = Fn52150(m, b, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto c
	}
	return 0
d:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	s = *I(p.Add(a, v(u(l0))+4))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = w
	k = h + 1
	t = *I(p.Add(a, v(u(l0))+8))
	if u(k) < u(t) {
		d = d + 8
		h = k
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn16724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, d, e, n, f, q, r, s, t, w, o, g, h, x i
	var j, c i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	l = *I(p.Add(a, v(u(k))+116))
	if l1 != 0 {
		goto c
	}
	d = 0
	if b == d {
		c = d
		goto a
	}
	e = l
	n = b
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 105, 1))))
	if q != 1 {
		goto b
	}
	r = *I(p.Add(a, u(f)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 244, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if t == 0 {
		goto b
	}
	return 1
a:
	return c
c:
	if b != 0 {
		goto f
	}
	return 0
b:
	o = n + -1
	if o != 0 {
		e = e + 4
		n = o
		goto d
	}
	c = d
	goto a
e:
	return 0
f:
	g = l
	h = b + -1
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	if j != 0 {
		c = j
		goto a
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto g
	}
	c = j
	goto a
}
func Fn16900(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, g, h, k, l, n, o, q, r, f, s, t, w, x, d, y i
	var z, e j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if g != 0 {
		goto d
	}
	h = i(*B(p.Add(a, v(u(c))+272)))
	if h != 1 {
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
	q = Fn16899(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	d = l0 + 105
	e = 0
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	return e
d:
	d = l0 + 105
	e = 0
	goto c
a:
	return 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	z = m.T0[t].(func(*base.Module, i) j)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+220))
	d = x + 106
	e = z
	goto c
}
func Fn16914(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, g, h, k, l, n, o, q, r, f, s, t, w, x, d, y i
	var z, e j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if g != 0 {
		goto d
	}
	h = i(*B(p.Add(a, v(u(c))+272)))
	if h != 1 {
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
	q = Fn16913(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	d = l0 + 105
	e = 0
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	return e
d:
	d = l0 + 105
	e = 0
	goto c
a:
	return 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	z = m.T0[t].(func(*base.Module, i) j)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+236))
	d = x + 106
	e = z
	goto c
}
func Fn16961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, d, k, l j
	var s, n, e, t, w, f, x, o, g, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	s = 12
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	w = 256
	*H(p.Add(a, v(u(l0))+96)) = h(w)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		o = f
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = k
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = l
	g = 1
	*I(p.Add(a, v(u(l0))+136)) = g
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*I(p.Add(a, v(u(l0))+128)) = 2
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+124)) = l3
	*I(p.Add(a, v(u(l0))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(c)
	*H(p.Add(a, v(u(l0))+208)) = h(c)
	*B(p.Add(a, v(u(l0))+198)) = b(g)
	*I(p.Add(a, v(u(l0))+180)) = c
	*B(p.Add(a, v(u(l0))+170)) = b(c)
	*H(p.Add(a, v(u(l0))+168)) = h(c)
	*I(p.Add(a, v(u(l0))+164)) = l4
	*I(p.Add(a, v(u(l0))+160)) = c
	*I(p.Add(a, u(l0))) = 9978124
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = l
	return l0
}
func Fn16972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, L, N, aN, O, al, am, aO, aP, P, an, ao, Q, ap, t, aq i
	var aQ, R, T, ar, e, w, x, as, at, aR, y, U, aS, A, aT, au i
	var V, aU, av, W, n, g, aw, c, o, aV, ax, q, X, C, aW, ay i
	var az, aX, Y, d, h, aY, Z, aZ, a0, D, a1, a2, aa, a3, aA, a4 i
	var aB, ab, E, a5, aC, ac, k, a6, aD, r, ad, F, a7, a8, aE, ae i
	var G, a9, aF, aG, ba, af, f, z, bb, j, bc, bd, H, be, bf, bg i
	var bh, aH, ag, J, bi, aI, ah, aJ, bj, aK, bk, bl, aL, ai, l, bm i
	var aM, s, aj, K, bn, bo, bp, bq i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ak != 0 {
		goto k
	}
	L = l1
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if L != aN {
		L = N
		goto l
	}
	am = N
m:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aO != l1 {
		goto n
	}
	*I(p.Add(a, u(l0))) = am
n:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aP + -1
	P = *I(p.Add(a, v(u(l0))+4))
	an = *I(p.Add(a, u(l1)))
	if an == 0 {
		t = l1
		goto o
	}
	ao = *I(p.Add(a, v(u(l1))+4))
	if ao == 0 {
		R = l1
		T = an
		goto c
	}
	Q = ao
p:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if ap != 0 {
		Q = ap
		goto p
	}
	t = Q
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aq != 0 {
		R = t
		T = aq
		goto c
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	e = t
	w = 0
	x = aQ
	as = 1
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if e != at {
		goto r
	}
	*I(p.Add(a, u(x))) = w
	if e != P {
		goto s
	}
	y = w
	U = 0
d:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if e == l1 {
		W = y
		goto t
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = A
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if l1 != aT {
		goto u
	}
	*I(p.Add(a, u(A))) = e
v:
	au = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4))) = e
	*I(p.Add(a, u(e))) = au
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(e))+4)) = V
	if V == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = e
w:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, v(u(e))+12)) = b(aU)
	if y == l1 {
		goto x
	}
	av = y
y:
	W = av
t:
	if W == 0 {
		goto b
	}
	if aS&1 == 0 {
		goto b
	}
	if as == 0 {
		goto z
	}
	n = W
	g = U
A:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	c = *I(p.Add(a, v(u(g))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == o {
		goto B
	}
	if aw&1 != 0 {
		Y = n
		d = g
		goto C
	}
	aV = 1
	*B(p.Add(a, v(u(g))+12)) = b(aV)
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(ax)
	q = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = X
	if X == ax {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = c
D:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = C
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c != aW {
		goto E
	}
	*I(p.Add(a, u(C))) = q
F:
	*I(p.Add(a, u(q))) = c
	*I(p.Add(a, v(u(c))+8)) = q
	ay = *I(p.Add(a, u(g)))
	if n == ay {
		goto G
	}
	az = n
H:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	Y = az
	d = aX
C:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto I
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if aY != 1 {
		goto J
	}
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if Z == 0 {
		goto K
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 1))))
	if aZ != 1 {
		aA = Z
		goto e
	}
K:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(a0)
	D = *I(p.Add(a, v(u(d))+8))
	if D == Y {
		goto L
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if a1 != 0 {
		aI = Y
		ah = D
		goto f
	}
L:
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))) = b(a2)
a:
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
	if -1 < bo {
		goto M
	}
	bp = *I(p.Add(a, v(u(l1))+16))
	bq = *I(p.Add(a, v(u(l1))+24))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
M:
	Fn9018(m, l1, 32)
	a = m.M
	return
k:
	O = ak
N:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if al != 0 {
		O = al
		goto N
	}
	am = O
	goto m
c:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = ar
	e = R
	w = T
	x = ar
	as = 0
	goto q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = w
	y = P
	U = at
	goto d
s:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = P
	U = aR
	goto d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = e
	goto v
x:
	av = e
	goto y
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bm)
	aM = 1
	*B(p.Add(a, v(u(l))+12)) = b(aM)
	s = *I(p.Add(a, u(l)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, u(l))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 1))) = b(aM)
	if aj == 0 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
O:
	K = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = K
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if l != bn {
		goto P
	}
	*I(p.Add(a, u(K))) = s
Q:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, v(u(s))+4)) = l
	goto a
h:
	aL = z
	ai = f
	goto g
b:
	goto a
z:
	bl = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))) = b(bl)
	goto b
f:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if ah == bj {
		goto R
	}
	aK = 0
S:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+aK)), 0, 4)))
	n = aI
	g = bk
	goto A
B:
	if aw&1 != 0 {
		af = n
		f = g
		goto T
	}
	a8 = 1
	*B(p.Add(a, v(u(g))+12)) = b(a8)
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(aE)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, u(c))) = ae
	if ae == aE {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c
U:
	G = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = G
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if c != a9 {
		goto V
	}
	*I(p.Add(a, u(G))) = o
W:
	*I(p.Add(a, v(u(o))+4)) = c
	*I(p.Add(a, v(u(c))+8)) = o
	aF = *I(p.Add(a, v(u(g))+4))
	if n == aF {
		goto X
	}
	aG = n
Y:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	af = aG
	f = ba
T:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z == 0 {
		goto Z
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bb != 1 {
		goto h
	}
Z:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if j == 0 {
		goto aa
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if bc != 1 {
		goto ab
	}
aa:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bd)
	H = *I(p.Add(a, v(u(f))+8))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if be != 1 {
		goto ac
	}
	if H != af {
		aI = af
		ah = H
		goto f
	}
ac:
	bf = 1
	*B(p.Add(a, v(u(H))+12)) = b(bf)
	goto a
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = q
	goto F
G:
	az = g
	goto H
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 1))) = b(a6)
	aD = 1
	*B(p.Add(a, v(u(k))+12)) = b(aD)
	r = *I(p.Add(a, v(u(k))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(k))+4)) = ad
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 1))) = b(aD)
	if ad == 0 {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = k
ad:
	F = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if k != a7 {
		goto ae
	}
	*I(p.Add(a, u(F))) = r
af:
	*I(p.Add(a, v(u(k))+8)) = r
	*I(p.Add(a, u(r))) = k
	goto a
j:
	a4 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a4)
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aB)
	ab = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, u(d))) = ab
	if ab == aB {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = d
ag:
	E = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(h))+8)) = E
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d != a5 {
		goto ah
	}
	*I(p.Add(a, u(E))) = h
ai:
	*I(p.Add(a, v(u(d))+8)) = h
	*I(p.Add(a, v(u(h))+4)) = d
	aC = d
	ac = h
	goto i
e:
	aC = aA
	ac = d
	goto i
J:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aa == 0 {
		goto j
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a3 == 1 {
		goto j
	}
	aA = aa
	goto e
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = h
	goto ai
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto af
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = o
	goto W
X:
	aG = g
	goto Y
ab:
	if z == 0 {
		goto aj
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))))
	if bg != 1 {
		goto h
	}
aj:
	bh = 1
	*B(p.Add(a, v(u(j))+12)) = b(bh)
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(aH)
	ag = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(f))+4)) = ag
	if ag == aH {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = f
ak:
	J = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(j))+8)) = J
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if f != bi {
		goto al
	}
	*I(p.Add(a, u(J))) = j
am:
	*I(p.Add(a, v(u(f))+8)) = j
	*I(p.Add(a, u(j))) = f
	aL = f
	ai = j
	goto g
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = j
	goto am
R:
	aK = 4
	goto S
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	goto Q
}
func Fn16992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, b, c, l, f, d, g, n, o, h, q, r, s, t, w i
	var x, y, j, z i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if k < 1 {
		goto b
	}
	e = 0
	b = e
	c = e
d:
	l = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c < l1 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	m.T0[n].(func(*base.Module, i))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(f))+160))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
f:
	return 1
b:
	return 0
c:
	j = c + 1
	z = *I(p.Add(a, v(u(l0))+212))
	if j < z {
		b = b + 4
		c = j
		goto d
	}
	goto b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	goto c
a:
	return 0
}
func Fn17001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, e, k, c, l, d, n, o, q, f, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if h != 0 {
		g = l0
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 224, j, 9685386)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	return 0
a:
	return g
c:
	c = Fn16665(m, e, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = d
	*B(p.Add(a, v(u(c))+216)) = b(d)
	*B(p.Add(a, v(u(c))+212)) = b(d)
	*I(p.Add(a, u(c))) = 10008424
	n = 255
	*B(p.Add(a, v(u(c))+98)) = b(n)
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = 15060140
	o = 31
	*B(p.Add(a, v(u(c))+104)) = b(o)
	*I(p.Add(a, v(u(c))+80)) = 16777216
	q = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if q&4096 != 0 {
		goto d
	}
	f = 3
e:
	*I(p.Add(a, v(u(c))+52)) = f
	g = c
	goto a
b:
	return 0
d:
	f = 1
	goto e
}
func Fn17424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, j, k, l, n, o, q, r, d, e, f, g, b i
	c = 0
	h = Fn12019(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 0 {
		b = c
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	if k != l {
		b = c
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+80))
	o = *I(p.Add(a, v(u(l0))+80))
	if n != o {
		b = c
		goto a
	}
	q = i(*B(p.Add(a, v(u(l1))+104)))
	r = i(*B(p.Add(a, v(u(l0))+104)))
	if q != r {
		b = c
		goto a
	}
	d = i(*H(p.Add(a, v(u(l1))+244)))
	e = i(*H(p.Add(a, v(u(l0))+244)))
	if d == e {
		goto c
	}
	if d&65533 != 1 {
		b = c
		goto a
	}
	if e&65533 != 1 {
		b = c
		goto a
	}
c:
	f = i(*H(p.Add(a, v(u(l1))+246)))
	g = i(*H(p.Add(a, v(u(l0))+246)))
	if f == g {
		b = 1
		goto a
	}
	if f&65533 != 1 {
		b = 0
		goto a
	}
	b = base.B2i32(g&65533 == 1)
a:
	return b
b:
	return 0
}
func Fn17570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, f, o, q, c, r, g, d, h, s, k, t i
	var w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(l) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 3
	if u(n-e) < u(f) {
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
	o = Fn52150(m, b, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto c
	}
	return 0
d:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	s = *I(p.Add(a, v(u(l0))+4))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = w
	k = h + 1
	t = *I(p.Add(a, v(u(l0))+8))
	if u(k) < u(t) {
		d = d + 8
		h = k
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn17600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, e, f j
	var q, r, s, t, g, k, w, x, c, d, l, y, z, n, A i
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if 21 < v(o) {
		goto a
	}
	q = 7173
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(q)
	r = i(*B(p.Add(a, v(u(l1))+8)))
	s = 21 - r
	*B(p.Add(a, v(u(l0))+21)) = b(s)
	d = l0
b:
	f = *J(p.Add(a, v(u(l1))+8))
	if f == 0 {
		n = 0
		goto c
	}
	l = base.I32_wrap_i64(f)
	if l == 0 {
		goto d
	}
	y = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, d, y, l)
d:
	z = *I(p.Add(a, v(u(l1))+8))
	n = z
c:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 1))) = b(A)
	return
a:
	t = 3077
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))) = h(t)
	e = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, u(l0))) = e
	g = 0
	k = base.I32_wrap_i64(e) + 1
	if k == g {
		c = g
		goto e
	}
	w = Fn9055(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	c = w
e:
	*I(p.Add(a, v(u(l0))+16)) = c
	d = c
	goto b
f:
	return
}
func Fn17634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, d, h, j, e, b, q, c, k, l, r, f, s, g i
	if l1 != 0 {
		goto e
	}
	n = Fn17632(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return n
e:
	d = 0
	if l3 == d {
		g = d
		goto a
	}
	h = 7
	j = -8
	e = (l3 + h) & j
	b = (l2 + h) & j
	if u(e) <= u(b) {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l1 != c+k-b+16 {
		goto c
	}
	l = k + (e - b)
	r = *I(p.Add(a, u(c)))
	if u(r) < u(l) {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = l
f:
	return l1
b:
	return 0
a:
	return g
c:
	f = Fn17632(m, l0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if f == 0 {
		g = d
		goto a
	}
	if b == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l1, b)
d:
	g = f
	goto a
}
func Fn17672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, c, n, g, o, q, r i
	var s, t, w, x, y, z j
	_ = q
	k = m.G0
	b = k - 32
	m.G0 = b
	if l0 == l1 {
		goto b
	}
	d = 16
	e = b + 24
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = s
	f = b + d
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = t
	l = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))) = h(l)
	w = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	c = Fn17561(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
	g = 8
	y = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = y
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 30, 2))) = h(o)
	q = Fn17561(m, b+g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return l0
a:
	return 0
}
func Fn17705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, D, E, f, F, G, H, d, e, o, q, r, K, L, s, g i
	var h, k, t, w, x, y, z, l, A, C, b i
	var N, O, n, P j
	c = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if D|E != 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+16))
	F = *I(p.Add(a, v(u(l1))+16))
	if f != F {
		b = c
		goto a
	}
	if f == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l1))+12))
	H = *I(p.Add(a, v(u(l0))+12))
	d = H
	e = G
	o = f
d:
	q = 16
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8)))
	if N != O {
		b = c
		goto a
	}
	r = 8
	n = *J(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 8)))
	if n != P {
		b = c
		goto a
	}
	if n == 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = base.I32_wrap_i64(n)
	g = 0
	if s == g {
		l = g
		goto b
	}
	h = K
	k = L
	t = s
f:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if w != x {
		goto g
	}
	y = 1
	z = t + -1
	if z != 0 {
		h = h + y
		k = k + y
		t = z
		goto f
	}
	l = g
b:
	if l != 0 {
		b = c
		goto a
	}
e:
	A = 24
	C = o + -1
	if C != 0 {
		d = d + A
		e = e + A
		o = C
		goto d
	}
c:
	b = 1
a:
	return b
g:
	l = w - x
	goto b
}
func Fn17861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, c, g, h, j, f, k, l, n, o i
	d = l2 - l1
	if d < 2 {
		goto a
	}
	e = d + -2
	b = 0
d:
	c = l1 + b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g != 58 {
		goto e
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	if h == 93 {
		goto f
	}
	if e != b {
		goto c
	}
a:
	Fn17828(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if c == l2 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = Fn17870(m, l0, l1, c, j&1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 80, 4)))
	*I(p.Add(a, v(u(l3))+80)) = l | f
	return c + 2
c:
	b = b + 1
	goto d
e:
	if e == b {
		goto a
	}
	goto c
g:
	Fn17871(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn18127(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, c, l, n, o, q, r, s, t i
	var w, x, y, z i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if d&32 != 0 {
		goto c
	}
	e = Fn17720(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn18086(m, l0, l1, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 20
	b = Fn17657(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if k&4096 != 0 {
		goto d
	}
	c = j
e:
	*I(p.Add(a, v(u(l1))+20)) = c
b:
	return 0
c:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 350, 2))))
	if l == 0 {
		goto f
	}
	n = Fn18132(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
f:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 374, 2))))
	if q == 0 {
		goto g
	}
	r = Fn18133(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
g:
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 398, 2))))
	if t == 0 {
		goto h
	}
	w = Fn18134(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
h:
	y = Fn18087(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
d:
	c = b
	goto e
}
func Fn18301(m *base.Module) {
	a := m.M
	var l, n, g, h, c, o, e, f, q, j, r i
	var s d
	_ = l
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17826064, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17826068, 4)))
	h = 1073741823
	c = base.I32_rem_u_s(n*3+g, h)
	*I(p.Add(a, k[5])) = c
	o = base.I32_rem_u_s(g+c+33, h)
	*I(p.Add(a, k[6])) = o
	s = *D(p.Add(a, base.MemoryEA(m, 0, 17826080, 8)))
	e = 4
	f = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(c), s), d(16383)))&32767 | 32768
	for {
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f&15)), 10044560, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 1))) = b(q)
		j = e + -1
		if j != 0 {
			e = j
			f = i(u(f) >> 4)
			continue
		}
		break
		break
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17826088, 4))) = r
	return
}
func Fn18421(m *base.Module, l0 int32) int32 {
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
func Fn18422(m *base.Module, l0 int32) {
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
func Fn18423(m *base.Module, l0 int32) int32 {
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
func Fn18424(m *base.Module, l0 int32) {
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
func Fn19049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, r, s j
	var b, l, n, t, w, c, d, x, y, e, f, g, o, h, q i
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = base.I32_wrap_i64(k)
	if k&1 == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 1
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = w
c:
	if c == 0 {
		goto d
	}
	d = 8
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = x + d
	f = b + d
	g = y + d
	o = c
e:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = r | s
	h = 8
	q = o + -1
	if q != 0 {
		e = e + h
		f = f + h
		g = g + h
		o = q
		goto e
	}
d:
	return
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = l << 6
	if n == 0 {
		c = l
		goto c
	}
	Fn19048(m, l0, l1, n)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
	return
}
func Fn19050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, r, s j
	var b, l, n, t, w, c, d, x, y, e, f, g, o, h, q i
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	b = base.I32_wrap_i64(k)
	if k&1 == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 1
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = w
c:
	if c == 0 {
		goto d
	}
	d = 8
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = x + d
	f = b + d
	g = y + d
	o = c
e:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = r ^ s
	h = 8
	q = o + -1
	if q != 0 {
		e = e + h
		f = f + h
		g = g + h
		o = q
		goto e
	}
d:
	return
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = l << 6
	if n == 0 {
		c = l
		goto c
	}
	Fn19048(m, l0, l1, n)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
	return
}
func Fn19088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, c, d, e, h, k, l, n, o, q, f i
	var r, s j
	g = m.G0
	b = g - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 300, 4)))
	r = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = r
	l = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, c, b+16, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = 1
		goto b
	}
	*I(p.Add(a, v(u(b))+28)) = e
	*I(p.Add(a, v(u(b))+24)) = d
	s = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = s
	o = Fn19084(m, l0, b+8, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
b:
	m.G0 = b + 32
	return f
a:
	return 0
}
func Fn19765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, c, q, r, s, d i
	var f j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if 4294967291 < u(k-l+-6) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	e = 0
	Fn52178(m, 1582, e, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 32
	return d
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	r = Fn11999(m, c, b+16, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10875192
		d = c
		goto b
	}
a:
	return 0
}
func Fn19767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, e, f, g, n, o, c, q, r, s, d i
	var h j
	_ = r
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	f = *I(p.Add(a, v(u(l3))+24))
	if e == f {
		goto a
	}
	if u(e-f) < 3 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	g = 0
	Fn52178(m, 1582, g, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = g
c:
	m.G0 = b + 32
	return d
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 200, o, 9685386)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	r = Fn43019(m, c, b+16, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = c
		goto c
	}
b:
	return 0
}
func Fn20304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, D, e, E, l, n, h, c, o, q, F, G, H, r, f, s i
	var d, k, t, K, L, w i
	var x, N, y, z, A, O, C j
	g = Fn9798(m, 160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	e = Fn9798(m, 200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = 0
	x = 0
	c = Fn12990(m, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	*B(p.Add(a, v(u(c))+111)) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = x
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(o)
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = h
	*I(p.Add(a, v(u(c))+124)) = n
	*I(p.Add(a, v(u(c))+120)) = l
	F = 8
	*B(p.Add(a, v(u(c))+98)) = b(F)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 111, 1))))
	H = o | G
	*B(p.Add(a, v(u(c))+111)) = b(H)
	N = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	y = N * 21
	if base.I32_wrap_i64(j(v(y)>>32)) != 0 {
		goto d
	}
	r = base.I32_wrap_i64(y)
e:
	*I(p.Add(a, v(u(c))+80)) = r
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(f)
	*I(p.Add(a, v(u(c))+192)) = f
	s = 15060140
	*I(p.Add(a, v(u(c))+188)) = s
	z = 0
	*J(p.Add(a, v(u(c))+180)) = z
	*B(p.Add(a, v(u(c))+176)) = b(f)
	*I(p.Add(a, v(u(c))+172)) = f
	*I(p.Add(a, v(u(c))+168)) = s
	*J(p.Add(a, v(u(c))+160)) = z
	*I(p.Add(a, u(c))) = 9860396
c:
	A = 0
	d = Fn12990(m, g)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = A
	k = 1
	*I(p.Add(a, v(u(d))+136)) = k
	*B(p.Add(a, v(u(d))+132)) = b(k)
	*I(p.Add(a, v(u(d))+128)) = k
	t = 0
	*I(p.Add(a, v(u(d))+112)) = t
	*I(p.Add(a, v(u(d))+120)) = e
	K = 8
	*B(p.Add(a, v(u(d))+98)) = b(K)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(t)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(L)
	O = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = O * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto f
	}
	w = base.I32_wrap_i64(C)
g:
	*I(p.Add(a, v(u(d))+80)) = w
	*I(p.Add(a, u(d))) = 10194400
b:
	return g
a:
	return 0
d:
	r = -1
	goto e
f:
	w = -1
	goto g
}
func Fn20365(m *base.Module, l0 int32) int32 {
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
func Fn20366(m *base.Module, l0 int32) {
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
func Fn20557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, f, t, w, x, b, y, g, d, z, h, e, A, B i
	var k, C, c, D, l, E, n i
	var o j
	_, _, _ = y, A, D
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = o
	*I(p.Add(a, u(l0))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	if -1 < s {
		goto c
	}
	f = r
d:
	t = Fn20558(m, l0, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+12))
	b = *I(p.Add(a, v(u(l1))+4))
	y = base.B2i32(b < 0)
	if b < 0 {
		goto e
	}
	g = b
f:
	if g == 0 {
		goto b
	}
	d = l1 + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto g
	}
	h = d
h:
	e = h
i:
	A = Fn20559(m, l0, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = e + 4
	C = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	D = base.B2i32(c < 0)
	if c < 0 {
		goto j
	}
	l = d
k:
	E = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto l
	}
	n = c
m:
	if k != l+n<<2 {
		e = k
		goto i
	}
b:
	return l0
c:
	f = 60
	goto d
a:
	return 0
e:
	g = x
	goto f
g:
	h = z
	goto h
j:
	l = C
	goto k
l:
	n = E
	goto m
}
func Fn20581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c j
	var d, k, e, b, f, l, g, h i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = c
	if u(l2) < 16 {
		goto b
	}
	d = Fn52206(m, l2<<2, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
	*I(p.Add(a, v(u(l0))+8)) = d
d:
	e = l0 + 8
	b = 0
	f = l2
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if 15 < u(l2) {
		goto f
	}
	g = e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+b)), 0, 4))) = 0
	h = f + -1
	if h != 0 {
		b = b + 4
		f = h
		goto e
	}
a:
	return l0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4))) = l2
	if l2 == 0 {
		goto a
	}
	goto d
c:
	return 0
f:
	g = l
	goto g
}
func Fn20607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn20737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, e, k, l, n, o i
	var c, d j
	f = l1
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 8))) = c
	g = 1
	*B(p.Add(a, v(u(l0))+10)) = b(g)
	e = 0
	*H(p.Add(a, v(u(l0))+8)) = h(e)
	*I(p.Add(a, v(u(l0))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = c
	*B(p.Add(a, v(u(l0))+26)) = b(f)
	*I(p.Add(a, u(l0))) = 10821264
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+18)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = l2
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = 0
	*J(p.Add(a, v(u(l0))+40)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = d
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 2))) = h(o)
	*I(p.Add(a, v(u(l0))+68)) = n
	return l0
}
func Fn20771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn20778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, q, g, h, r, d, e, s, f, t, b i
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = Fn16390(m, k, 20000, c+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto c
	}
	b = 1
a:
	m.G0 = c + 16
	return b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4))) = l0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if h != 0 {
		goto d
	}
	b = 0
	goto a
b:
	return 0
d:
	r = *I(p.Add(a, v(u(g))+24))
	d = r
	e = h<<2 + -4
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = Fn10178(m, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f != 0 {
		b = f
		goto a
	}
	if e != 0 {
		d = d + 4
		e = e + -4
		goto e
	}
	b = f
	goto a
}
func Fn21301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn21302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn21308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn21309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn21312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn21929(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, b, c, k, l, n, e, o, q, r, f, s, t, w, g i
	var h i
	_, _ = l, s
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if 21 < u(d) {
		goto a
	}
	if i(1)<<(uint(d)%32)&4014080 == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if j == 0 {
		goto a
	}
	b = 0
	c = 4
c:
	k = *I(p.Add(a, v(u(l0))+48))
	l = Fn28764(m, l2, 1555618, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = k + c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn26873(m, l1, l2, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+52))
	if u(f+-1) <= u(b) {
		g = f
		goto d
	}
	s = Fn28764(m, l2, 1409934, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+52))
	g = w
d:
	h = b + 1
	if u(h) < u(g) {
		b = h
		c = c + 8
		goto c
	}
a:
	return
b:
	return
}
func Fn21949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn22032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, h, j, k, l, n, o, q, r, s, d, t, w i
	var x, y, z, A, B, C, e i
	_, _ = y, B
	if l2 == 0 {
		goto b
	}
	c = l2
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 2 {
		d = b
		goto c
	}
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 672, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 54 {
		d = b
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	d = s
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Fn13029(m, d, l0, l1, l3, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(c))+20))
	if x != 3 {
		goto e
	}
	y = Fn28764(m, l1, 498066, 5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = *I(p.Add(a, u(c)))
	if A == 0 {
		goto b
	}
	B = Fn9813(m, l1, 44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, u(c)))
	if e != 0 {
		c = e
		goto d
	}
b:
	return
a:
	return
}
func Fn22160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, j, k, l, n, w, x, y, e, f, o, q, r i
	var z, A, B, s, t, d i
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == 0 {
		d = b
		goto a
	}
	c = h
	j = g
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if k == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if l != 0 {
		goto f
	}
	n = l1
g:
	w = Fn27198(m, -1, k, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
e:
	y = *I(p.Add(a, u(c)))
	e = y
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 0 {
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	if o == 0 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	if q != 0 {
		goto k
	}
	r = l1
l:
	z = Fn27198(m, -1, o, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
j:
	B = *I(p.Add(a, u(e)))
	e = B
	goto h
a:
	return d
m:
	d = b
	goto a
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 0 {
		c = t
		j = s
		goto d
	}
	goto m
c:
	d = 1
	goto a
f:
	n = l
	goto g
b:
	return 0
k:
	r = q
	goto l
}
func Fn22290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, k, l, n, o, q, r, s i
	var t j
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn22312(m, e+56, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
c:
	m.G0 = c + 16
	return base.B2i32(g != 0)
b:
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn22495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn22496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn22567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn22576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn22626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn22851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, d, e, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z, A j
	f = m.G0
	c = Fn9012(m, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	e = c + 16
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if h < d {
		goto c
	}
	z = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = z
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
d:
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = y
	return
a:
	return
c:
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, e, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 4, 1))))
	if r != 1 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < s {
		goto b
	}
	t = *I(p.Add(a, v(u(c))+16))
	w = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, t, w&2147483647)
	a = m.M
b:
	Fn9018(m, c, 32)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
}
func Fn22988(m *base.Module, l0 int32) {
	a := m.M
	var k, l, c, e, n, d, f, o, q, g, r, b, s, t, w, x i
	var y, h i
	var z j
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, 0, 17902180, 4))) = 17902184
	*J(p.Add(a, base.MemoryEA(m, 0, 17902184, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == k {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	d = n
	f = e * 12
b:
	Fn22992(m, c+8, 17902180, 17902184, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	h = f + -12
	if h != 0 {
		d = d + 12
		f = h
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = 17902180
	r = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17902184, 4)))
	if b == r {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn15219(m, g, s)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn15219(m, g, t)
	a = m.M
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	Fn9018(m, b, 28)
	a = m.M
d:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return
}
func Fn23206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, f, b, d, k, e, l, n, o, c, q, r, g i
	var s j
	h = m.G0
	f = 16
	b = h - f
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(k-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = e + 16
	c = e
c:
	if c != 0 {
		goto d
	}
	g = 1
e:
	m.G0 = b + 16
	return g
b:
	l = Fn52150(m, d, 16)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = l
		goto c
	}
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
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(c))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	q = Fn23441(m, l0+64, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
	goto e
}
func Fn23442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, e, f, c, g, h, o, q, j, d, r, s, t, w i
	var x, y, z, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	b = l0
	e = l2
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	c = f<<2 + -4
	g = f + 1
c:
	h = g + -1
	if h == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(b))+68))
	q = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i, i, i) i)(m, j, n, l, r, s, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x != 0 {
		c = c + -4
		g = h
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	return z
a:
	return 0
d:
	if e&1 == 0 {
		goto f
	}
	return 0
e:
	return 0
f:
	k = *I(p.Add(a, v(u(b))+12))
	if k != 0 {
		b = k
		e = 0
		goto b
	}
	goto a
	goto a
}
func Fn23450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, f, o, q, c, r, g, d, h, s, k, t i
	var w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(l) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 3
	if u(n-e) < u(f) {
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
	o = Fn52150(m, b, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto c
	}
	return 0
d:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	s = *I(p.Add(a, v(u(l0))+4))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = w
	k = h + 1
	t = *I(p.Add(a, v(u(l0))+8))
	if u(k) < u(t) {
		d = d + 8
		h = k
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23456(m *base.Module, l0 int32) {
	a := m.M
	var s, c, t, d, w, h, e, j, f, b, k, l, n, x, g, o i
	var q, y, r i
	_ = t
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	t = base.B2i32(c < 0)
	if c < 0 {
		d = s
	} else {
		d = c
	}
	if d == 0 {
		r = c
	} else {
		w = *I(p.Add(a, v(u(l0))+8))
		if c < 0 {
			h = w
		} else {
			h = l0 + 8
		}
		e = h
		j = d << 2
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if f == 0 {
			} else {
				b = f + 20
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if k == 0 {
				} else {
					l = 0
					*I(p.Add(a, u(b))) = l
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l
					n = 18399584
					*I(p.Add(a, v(u(b))+8)) = n
					*I(p.Add(a, v(u(b))+4)) = n
					x = *I(p.Add(a, v(u(b))+16))
					*I(p.Add(a, v(u(b))+12)) = x
					g = k
					for {
						o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						Fn9058(m, g)
						a = m.M
						if o != 0 {
							g = o
							continue
						}
						break
						break
					}
				}
				Fn9018(m, f, 672)
				a = m.M
			}
			q = j + -4
			if q != 0 {
				e = e + 4
				j = q
				continue
			}
			break
			break
		}
		y = *I(p.Add(a, v(u(l0))+4))
		r = y
	}
	if r < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn23721(m *base.Module, l0 int32) {
	a := m.M
	var o, b, f, q, r, s, t, w, g, x, y, c, h, d, j, k i
	var z, l, A, e, n i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		goto b
	}
	b = 0
c:
	f = Fn23549(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b + 1
	x = *I(p.Add(a, v(u(l0))+16))
	if u(g) < u(x) {
		b = g
		goto c
	}
b:
	y = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, u(l0)))
	if y == c {
		n = c
		goto d
	}
	h = 0
	d = h
	j = c
	k = h
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	l = k + 1
	A = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(l) < u((A-e)>>2) {
		d = d + 4
		j = e
		k = l
		goto e
	}
	n = e
d:
	*I(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, v(u(l0))+4)) = n
	return
a:
	return
}
func Fn23724(m *base.Module, l0 int32) {
	a := m.M
	var o, b, f, q, r, s, t, w, g, x, y, c, h, d, j, k i
	var z, l, A, e, n i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		goto b
	}
	b = 0
c:
	f = Fn23633(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b + 1
	x = *I(p.Add(a, v(u(l0))+16))
	if u(g) < u(x) {
		b = g
		goto c
	}
b:
	y = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, u(l0)))
	if y == c {
		n = c
		goto d
	}
	h = 0
	d = h
	j = c
	k = h
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	l = k + 1
	A = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(l) < u((A-e)>>2) {
		d = d + 4
		j = e
		k = l
		goto e
	}
	n = e
d:
	*I(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, v(u(l0))+4)) = n
	return
a:
	return
}
func Fn23729(m *base.Module, l0 int32) {
	a := m.M
	var o, b, f, q, r, s, t, w, g, x, y, c, h, d, j, k i
	var z, l, A, e, n i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		goto b
	}
	b = 0
c:
	f = Fn23546(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b + 1
	x = *I(p.Add(a, v(u(l0))+16))
	if u(g) < u(x) {
		b = g
		goto c
	}
b:
	y = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, u(l0)))
	if y == c {
		n = c
		goto d
	}
	h = 0
	d = h
	j = c
	k = h
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	l = k + 1
	A = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(l) < u((A-e)>>2) {
		d = d + 4
		j = e
		k = l
		goto e
	}
	n = e
d:
	*I(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, v(u(l0))+4)) = n
	return
a:
	return
}
func Fn23732(m *base.Module, l0 int32) {
	a := m.M
	var o, b, f, q, r, s, t, w, g, x, y, c, h, d, j, k i
	var z, l, A, e, n i
	_ = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		goto b
	}
	b = 0
c:
	f = Fn23622(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b + 1
	x = *I(p.Add(a, v(u(l0))+16))
	if u(g) < u(x) {
		b = g
		goto c
	}
b:
	y = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, u(l0)))
	if y == c {
		n = c
		goto d
	}
	h = 0
	d = h
	j = c
	k = h
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	l = k + 1
	A = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(l) < u((A-e)>>2) {
		d = d + 4
		j = e
		k = l
		goto e
	}
	n = e
d:
	*I(p.Add(a, v(u(l0))+16)) = 0
	*I(p.Add(a, v(u(l0))+4)) = n
	return
a:
	return
}
func Fn23850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn23852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn24065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, f, r, s, t, b, w, g, d, x, h, e, y, j i
	var z, c, A, k, B, l i
	_, _ = w, A
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n < 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = *I(p.Add(a, v(u(l1))+4))
	if -1 < q {
		goto e
	}
	f = o
f:
	r = Fn24067(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+12))
	b = *I(p.Add(a, v(u(l1))+4))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto g
	}
	g = b
h:
	if g == 0 {
		goto b
	}
	d = l1 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto i
	}
	h = d
j:
	e = h
k:
	Fn24068(m, l0, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = e + 36
	z = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	A = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	k = d
m:
	B = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto n
	}
	l = c
o:
	if j != k+l*36 {
		e = j
		goto k
	}
b:
	return l0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	goto d
e:
	f = 15
	goto f
a:
	return 0
g:
	g = t
	goto h
i:
	h = x
	goto j
l:
	k = z
	goto m
n:
	l = B
	goto o
}
func Fn24070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, f, r, s, t, b, w, g, d, x, h, e, y, z i
	var j, A, c, B, k, C, l i
	_, _, _ = w, y, B
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n < 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	q = *I(p.Add(a, v(u(l1))+4))
	if -1 < q {
		goto e
	}
	f = o
f:
	r = Fn23251(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+12))
	b = *I(p.Add(a, v(u(l1))+4))
	w = base.B2i32(b < 0)
	if b < 0 {
		goto g
	}
	g = b
h:
	if g == 0 {
		goto b
	}
	d = l1 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b < 0 {
		goto i
	}
	h = d
j:
	e = h
k:
	y = Fn23219(m, l0, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = e + 4
	A = *I(p.Add(a, v(u(l1))+8))
	c = *I(p.Add(a, v(u(l1))+4))
	B = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	k = d
m:
	C = *I(p.Add(a, v(u(l1))+12))
	if c < 0 {
		goto n
	}
	l = c
o:
	if j != k+l<<2 {
		e = j
		goto k
	}
b:
	return l0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	goto d
e:
	f = 4
	goto f
a:
	return 0
g:
	g = t
	goto h
i:
	h = x
	goto j
l:
	k = A
	goto m
n:
	l = C
	goto o
}
func Fn24209(m *base.Module, l0 int32) {
	a := m.M
	var j, d, b, f, c, k, l, n, o, g, q, h, e, r, s, t i
	_ = n
	j = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == f {
		h = b
		e = d
		goto c
	}
	c = f + -12
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != b {
		c = c + -12
		goto d
	}
	g = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = q
	e = g
c:
	*I(p.Add(a, v(u(d))+4)) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, e+28, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
b:
	return
a:
	return
e:
	m.ExcPending = 0
	m.G0 = j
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
func Fn24299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b j
	var d, e, f, g, k, l, n, o, q i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	d = l0 + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	*I(p.Add(a, u(l0))) = 10228244
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l0))+8)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, u(d))) = g
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = k
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = b
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 2))) = h(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = o
	return l0
}
func Fn24304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, d, k, l, e i
	var n, f j
	c = Fn11999(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = d
	*I(p.Add(a, v(u(c))+180)) = d
	*H(p.Add(a, v(u(c))+168)) = h(d)
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+160)) = d
	k = 8
	*B(p.Add(a, v(u(c))+98)) = b(k)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = 0
	*I(p.Add(a, u(c))) = 9987748
	*B(p.Add(a, v(u(c))+198)) = b(d)
	l = 1
	*B(p.Add(a, v(u(c))+170)) = b(l)
	n = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	f = n * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		e = -1
	} else {
		e = base.I32_wrap_i64(f)
	}
	*I(p.Add(a, v(u(c))+80)) = e
	return c
}
func Fn24417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn24453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn24714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn24776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn24777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, e, f, o, q, c, r, g, d, h, s, k, t i
	var w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(l) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 << 3
	if u(n-e) < u(f) {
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
	o = Fn52150(m, b, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto c
	}
	return 0
d:
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto e
	}
	g = 0
	d = g
	h = g
f:
	s = *I(p.Add(a, v(u(l0))+4))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(s+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = w
	k = h + 1
	t = *I(p.Add(a, v(u(l0))+8))
	if u(k) < u(t) {
		d = d + 8
		h = k
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn25131(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, s, t, w, d, h, j, k, f, l, x, c, n, y, e i
	var z, A, g, o, C, D, E, F i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4)))
		Fn9058(m, r)
		a = m.M
	}
	s = *I(p.Add(a, v(u(l0))+468))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+472))
		Fn9058(m, t)
		a = m.M
	}
	w = *I(p.Add(a, v(u(l0))+408))
	if w == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+408)) = 0
	}
	d = l0 + 272
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if h == 0 {
	} else {
		j = 0
		k = h
		f = j
		l = j
		for {
			x = *I(p.Add(a, v(u(d))+4))
			c = x + f
			n = c + 16
			y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			if y != 1 {
				g = k
			} else {
				e = 0
				*B(p.Add(a, u(n))) = b(e)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = e
				z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, z)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = e
				*I(p.Add(a, u(c))) = e
				A = *I(p.Add(a, v(u(d))+8))
				g = A
			}
			o = l + 1
			if u(o) < u(g) {
				k = g
				f = f + 36
				l = o
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(d))+8)) = 0
	}
	C = *I(p.Add(a, v(u(l0))+52))
	if -1 < C {
	} else {
		D = *I(p.Add(a, v(u(l0))+56))
		Fn9058(m, D)
		a = m.M
	}
	E = *I(p.Add(a, v(u(l0))+32))
	if -1 < E {
	} else {
		F = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, F)
		a = m.M
	}
	return l0
}
func Fn25183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn25423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, q, r, s, c, f, t, w, d, g, x, y, z, A i
	var h, C, j, k, D, e, E i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	n = *I(p.Add(a, v(u(l0))+32))
	if l != n {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = Fn25418(m, l1, q, l0+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto a
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	if f == t {
		e = c
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	d = f
	g = w
e:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1166, 1))) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = Fn13371(m, y, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+1024))
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1166, 1))) = b(C)
	j = d + 8
	k = *I(p.Add(a, v(u(l0))+168))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 180, 4)))
	if j != D {
		d = j
		g = h
		goto e
	}
	e = k
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 432, 4)))
	if E == 2 {
		goto a
	}
	*I(p.Add(a, v(u(e))+432)) = 2
a:
	return
b:
	return
}
func Fn25530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, d, b, g, h, j, k, l, n, f, o, q, r, s, t i
	_, _, _ = h, k, r
	c = l0 + 64
	e = 1
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if g == 0 {
		c = d
		goto b
	}
	if e&1 == 0 {
		goto d
	}
	h = Fn28764(m, l2, 1511126, 8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	n = *I(p.Add(a, v(u(b))+20))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	o = Fn9478(m, f)
	a = m.M
	Fn26873(m, l1, l2, f, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28764(m, l2, 1529939, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn13863(m, b, l1, l2, l3, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = d
	e = 0
	goto b
c:
	return
d:
	k = Fn28764(m, l2, 1553880, 2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
}
func Fn25561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn25724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	a := m.M
	var e, l, n, b, f, o, g, c, h, j, q, r, s, t, w, x i
	var y, k, d i
	e = 1
	l = Fn25726(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = e
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 188, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if f == g {
		goto c
	}
	c = f
d:
	h = *I(p.Add(a, v(u(l4))+156))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 156, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, h, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	x = Fn25726(m, l0, l1, l2, l3, j, l5, l6, l7, l8, l9)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = e
		goto b
	}
e:
	k = *I(p.Add(a, u(c)))
	if k != g {
		c = k
		goto d
	}
c:
	d = 0
b:
	return d
a:
	return 0
}
func Fn25851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, e, f, r, s, d, j, t, g, h, k, w, l, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(o) {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	f = (l1 + 7) & -8
	if u(q-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = e + f
	d = e
c:
	if d != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	r = Fn52150(m, c, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto c
	}
	return 0
d:
	j = *I(p.Add(a, v(u(l0))+8))
	if j == 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+4))
	g = t
	h = d
	k = j
f:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(w)
	l = 1
	n = k + -1
	if n != 0 {
		g = g + l
		h = h + l
		k = n
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = d
	goto a
}
func Fn25914(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, q, r, d, b, j, s, e, f, k, g, h, l, n, o i
	if l0 == l1 {
		d = l0
		goto a
	}
	a = l0 + 4
b:
	if a == l1 {
		d = a
		goto a
	}
	q = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	r = *I(p.Add(c, base.MemoryEA(m, v(u(a+-4)), 0, 4)))
	if q != r {
		a = a + 4
		goto b
	}
	b = a + -4
c:
	j = b + 8
	if j == l1 {
		n = b
		goto d
	}
	s = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = b
	f = j
	k = s
e:
	g = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 4)))
	if k == g {
		h = e
		goto f
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(e)), 4, 4))) = g
	h = e + 4
f:
	l = f + 4
	if l != l1 {
		e = h
		f = l
		k = g
		goto e
	}
	n = h
d:
	o = n + 4
g:
	return o
a:
	if d == l1 {
		o = d
		goto g
	}
	b = d
	goto c
}
func Fn25934(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, f, O, q, g, P, Q, r, h, s, t, w, k, x, y j
	var z, b, d, R, S, A, C, l, D, E, c, e, T, U, F, G i
	var n, V, H, K, L, N i
	o = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z == 100 {
		k = o
		goto a
	}
	b = l0
	f = o
	d = z
e:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 1))))
	if R != 1 {
		goto b
	}
	if d == 2 {
		goto i
	}
	switch d {
	case 0, 3, 4:
		l = b
		goto f
	case 1:
		goto j
	case 2:
		goto b
	default:
	}
	if d != 101 {
		goto b
	}
	l = b
f:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	x = f
	y = O
k:
	return y | x
a:
	x = k
	y = 0
	goto k
l:
	k = w
	goto a
b:
	D = *I(p.Add(a, v(u(b))+32))
	q = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E == 100 {
		h = q
		goto c
	}
	c = D
	g = q
	e = E
g:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))))
	if T != 1 {
		goto d
	}
	if e == 2 {
		goto m
	}
	switch e {
	case 0, 3, 4:
		n = c
		goto h
	case 1:
		goto n
	case 2:
		goto d
	default:
	}
	if e != 101 {
		goto d
	}
	n = c
h:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	s = g
	t = P
o:
	w = t | s | f
	L = *I(p.Add(a, v(u(b))+36))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N != 100 {
		b = L
		f = w
		d = N
		goto e
	}
	goto l
i:
	A = *I(p.Add(a, v(u(b))+32))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C != 100 {
		b = A
		d = C
		goto e
	}
	k = f
	goto a
j:
	S = *I(p.Add(a, v(u(b))+36))
	l = S
	goto f
c:
	s = h
	t = 0
	goto o
p:
	h = r
	goto c
d:
	V = *I(p.Add(a, v(u(c))+32))
	Q = Fn25934(m, V)
	a = m.M
	r = Q | g
	H = *I(p.Add(a, v(u(c))+36))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if K != 100 {
		c = H
		g = r
		e = K
		goto g
	}
	goto p
m:
	F = *I(p.Add(a, v(u(c))+32))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G != 100 {
		c = F
		e = G
		goto g
	}
	h = g
	goto c
n:
	U = *I(p.Add(a, v(u(c))+36))
	n = U
	goto h
}
func Fn25935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn25996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, j, k, l, n, o, q, r, s, t, w, d, c, e, x i
	var y, z, A, B, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 2 {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 672, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 54 {
		b = 1
		goto b
	}
c:
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 1 {
		b = 0
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
		f = d
		goto d
	}
	e = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 80, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, c, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = e
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	f = B
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l0
	b = 0
b:
	return b
a:
	return 0
}
func Fn26154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, k, f, l, n i
	var g, o j
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	e = d + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	k = Fn9478(m, e)
	a = m.M
	f = d + 564
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = f
	*I(p.Add(a, v(u(l1))+4)) = k
	l = Fn9478(m, f)
	a = m.M
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = g
	o = *J(p.Add(a, base.MemoryEA(m, 0, 10807896, 8)))
	*J(p.Add(a, v(u(l1))+72)) = o
	*I(p.Add(a, v(u(l1))+12)) = l
	*J(p.Add(a, v(u(l1))+16)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+23)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4))) = c
	*I(p.Add(a, v(u(l1))+68)) = 1
	*I(p.Add(a, v(u(l1))+32)) = c
	n = 256
	*H(p.Add(a, v(u(l1))+29)) = h(n)
	*I(p.Add(a, v(u(l1))+60)) = c
	*I(p.Add(a, v(u(l1))+52)) = c
	*B(p.Add(a, v(u(l1))+64)) = b(c)
	*B(p.Add(a, v(u(l1))+56)) = b(c)
	return
}
func Fn26198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, s, l, n, t, b, c, o, d, q, r, w, e, f, x i
	var g, h i
	j = 0
	k = 160
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	l = s + -1
	if l < j {
		g = j
		h = k
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+32))
	t = *I(p.Add(a, v(u(l0))+168))
	b = 0
	c = l
b:
	o = b + c
	d = i(u(o) >> 1)
	q = t + d*n*20
	r = Fn26249(m, q, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if r < 1 {
		goto d
	}
	e = d + 1
	f = c
e:
	if e <= f {
		b = e
		c = f
		goto b
	}
f:
	g = 0
	h = k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	return h
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	g = x
	h = 0
	goto a
d:
	if -1 < r {
		goto g
	}
	if u(o) < 2 {
		goto f
	}
	e = b
	f = d + -1
	goto e
c:
	return 0
}
func Fn26323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, e, z, f, c, A, l, g, h, C, D, d, E, j, n i
	var o, q, F, r, s, t, G, k, H, J, w, K, L i
	_, _ = z, E
	if l1 == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if x == 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	e = *I(p.Add(a, v(u(l0))+240))
	z = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	f = l0 + 244
d:
	c = l0 + 236
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if e < 0 {
		goto e
	}
	l = e
f:
	g = l << 2
g:
	if u(f+g) < u(f) {
		goto b
	}
	h = g + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h+f)), 0, 4)))
	if l1 != C {
		g = h
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	E = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	j = l0 + 244
i:
	n = h >> 2 << 2
	o = j + n
	q = o + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if d < 0 {
		goto j
	}
	r = d
k:
	s = r << 2
	if q == j+s {
		k = d
		goto l
	}
	t = s - n + -4
	if t == 0 {
		goto m
	}
	base.MemoryCopy(m, o, q, t)
m:
	G = *I(p.Add(a, v(u(c))+4))
	k = G
l:
	if k < 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+4)) = k + -1
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	w = J + -1
	*I(p.Add(a, v(u(l1))+20)) = w
	K = *I(p.Add(a, v(u(l1))+16))
	if K != 2 {
		goto a
	}
	if w != 0 {
		goto a
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(L)
a:
	return
c:
	f = y
	goto d
e:
	l = A
	goto f
h:
	j = D
	goto i
j:
	r = F
	goto k
n:
	H = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = H + -1
	goto b
}
func Fn26548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn26573(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, k, l, n, f, o, q, r, d, g, s, t, w, h, x i
	var y, z, b i
	var A, B, C, D j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if c == 0 {
		goto c
	}
	e = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 188, 4)))
	A = m.T0[l].(func(*base.Module, i) j)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if A != 0 {
		b = e
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+356))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	B = m.T0[q].(func(*base.Module, i) j)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if B != 0 {
		b = e
		goto b
	}
c:
	d = *I(p.Add(a, v(u(l0))+352))
	if d == 0 {
		goto d
	}
	g = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	C = m.T0[t].(func(*base.Module, i) j)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if C != 0 {
		b = g
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+352))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	D = m.T0[y].(func(*base.Module, i) j)(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if D == 0 {
		b = g
		goto b
	}
d:
	b = 1
b:
	return b
a:
	return 0
}
func Fn26706(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, j, c, f, n, d, g, o, q, r, s, k, t, w, x i
	var y, z, b, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	h = *I(p.Add(a, v(u(l0))+68))
	if u(h) <= u(e) {
		goto b
	}
	j = e
	c = h
	f = e*88 | 4
c:
	n = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 4)))
	if d == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if g == 0 {
		b = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if o != 0 {
		b = c
		goto a
	}
	q = *I(p.Add(a, v(u(d))+148))
	if q != 0 {
		b = c
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 1))))
	if r&1 == 0 {
		b = c
		goto a
	}
	s = *I(p.Add(a, v(u(d))+100))
	if s == 0 {
		b = c
		goto a
	}
	k = *I(p.Add(a, v(u(g))+28))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x == 0 {
		goto e
	}
	return 1
b:
	return 0
a:
	l = j + 1
	if u(l) < u(b) {
		j = l
		c = b
		f = f + 88
		goto c
	}
	goto b
e:
	z = *I(p.Add(a, v(u(l0))+68))
	b = z
	goto a
d:
	return 0
}
func Fn26790(m *base.Module, l0 int32) {
	a := m.M
	var C, D, E, e, h, j, l, F, f, n, G, b, H, J, o, q i
	var r, K, L, s, t, w, N, g, x, O, d, y, c, z, P, Q i
	var R, A, B, T i
	_, _ = E, L
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17906796, 4)))
	if D == C {
		goto a
	}
	if l0 != 0 {
		goto d
	}
	E = 17906720
	e = *I(p.Add(a, base.MemoryEA(m, 17906720, 0, 4)))
	if e == 0 {
		goto b
	}
	h = e + 8
	*I(p.Add(a, base.MemoryEA(m, 17906720, 4, 4))) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = 0
	*I(p.Add(a, u(e))) = l
	F = *I(p.Add(a, base.MemoryEA(m, 17906720, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, 17906720, 24, 4))) = F - h
	if j == l {
		goto b
	}
	f = j
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if n != 0 {
		f = n
		goto e
	}
b:
	G = 0
	b = *I(p.Add(a, k[13]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if H == G {
		goto f
	}
	J = *I(p.Add(a, v(u(b))+12))
	Fn26795(m, b, J)
	a = m.M
	o = 0
	*I(p.Add(a, v(u(b))+12)) = o
	q = *I(p.Add(a, v(u(b))+4))
	if q == o {
		goto c
	}
	r = q << 2
	if r == 0 {
		goto c
	}
	K = *I(p.Add(a, u(b)))
	base.MemoryFill(m, K, i(0), r)
c:
	*I(p.Add(a, v(u(b))+20)) = 0
f:
	return
a:
	return
d:
	L = 17906720
	s = *I(p.Add(a, base.MemoryEA(m, 17906720, 0, 4)))
	if s == 0 {
		goto g
	}
	t = 0
	*I(p.Add(a, k[8])) = t
	*I(p.Add(a, base.MemoryEA(m, 17906720, 24, 4))) = t
	w = 18399584
	*I(p.Add(a, k[9])) = w
	*I(p.Add(a, k[10])) = w
	N = *I(p.Add(a, k[11]))
	*I(p.Add(a, k[12])) = N
	g = s
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, g)
	a = m.M
	if x != 0 {
		g = x
		goto h
	}
g:
	O = 0
	d = *I(p.Add(a, k[13]))
	if d == O {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if y == 0 {
		goto j
	}
	c = y
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < P {
		goto l
	}
	Q = *I(p.Add(a, v(u(c))+8))
	R = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, Q, R&2147483647)
	a = m.M
l:
	Fn9058(m, c)
	a = m.M
	if z != 0 {
		c = z
		goto k
	}
j:
	A = *I(p.Add(a, u(d)))
	B = 0
	*I(p.Add(a, u(d))) = B
	if A == B {
		goto m
	}
	Fn9058(m, A)
	a = m.M
m:
	Fn9018(m, d, 44)
	a = m.M
i:
	T = 0
	*I(p.Add(a, k[13])) = T
	goto a
}
func Fn26858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn26907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, e, d, k, c, l, n, o, f, q, r, s, t i
	var w, x, y, z j
	_, _ = l, q
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, v(u(b))+4)) = 10817468
	Fn25223(m, l0, 769971, 62586)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 16
	d = b + e
	k = m.G0
	c = k - e
	m.G0 = c
	if d == 0 {
		goto b
	}
	l = Fn9092(m, 0, c)
	a = m.M
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = w
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	o = base.I32_div_s(n, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.I64_extend_i32_s(o)
b:
	m.G0 = c + 16
	f = 0
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	z = x*1000000 + y
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(17906832), 8))), v(z))
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(17906824), 4))), base.Ui32(i(1))))
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20556(m, s, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return 0
a:
	return 0
}
func Fn26964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, d, h, j, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 224, 4))) = e
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+228)), 0, 1))) = b(f)
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 229, 1))) = b(g)
	d = c + 4
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h != 48 {
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	switch j + -49 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	Fn26963(m, l1, l2, base.B2i32(c != 0), 2, 1644)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
b:
	d = l2 + 224
	goto c
f:
	Fn26963(m, l1, l2, base.B2i32(c != 0), 2, 1643)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
e:
	Fn26963(m, l1, l2, base.B2i32(c != 0), 1, 1642)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn27050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn27499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, f, g, d, h, n, o, j, q, r, s, t, w, k i
	var e i
	_ = t
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	if f == c {
		e = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 4)))
	if u(g) <= u(f) {
		e = c
		goto a
	}
	d = f
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 556, 4)))
	j = m.T0[o].(func(*base.Module, i) i)(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if j != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	Fn52178(m, 1348, 0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 1
a:
	m.G0 = b + 16
	return e
e:
	e = c
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	t = Fn12334(m, l0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = d + 8
	if u(k) < u(g) {
		d = k
		goto c
	}
	goto e
b:
	return 0
}
func Fn27583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var q, r, s, c, t, e, f, g, h, d, l, n, w i
	var o j
	_ = q
	q = 17902200
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = l13
	*I(p.Add(a, v(u(l0))+128)) = l12
	*I(p.Add(a, v(u(l0))+124)) = c
	*I(p.Add(a, v(u(l0))+120)) = l11
	*I(p.Add(a, v(u(l0))+116)) = l4
	*I(p.Add(a, v(u(l0))+112)) = l9
	*I(p.Add(a, v(u(l0))+36)) = l6
	*I(p.Add(a, v(u(l0))+32)) = l14
	*I(p.Add(a, v(u(l0))+28)) = l3
	*I(p.Add(a, v(u(l0))+24)) = l10
	*B(p.Add(a, v(u(l0))+20)) = b(c)
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l1
	t = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = t
	e = 56
	base.MemoryFill(m, l0+e, i(0), e)
	*I(p.Add(a, v(u(l0))+68)) = s
	*I(p.Add(a, v(u(l0))+48)) = l2
	*I(p.Add(a, v(u(l0))+44)) = r
	*I(p.Add(a, v(u(l0))+40)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = l8
	*I(p.Add(a, v(u(l0))+52)) = l4 + 17709728
	f = 0
	*B(p.Add(a, v(u(l0))+689)) = b(f)
	*B(p.Add(a, v(u(l0))+656)) = b(f)
	g = l0 + 140
	base.MemoryFill(m, g, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = g
	h = *I(p.Add(a, base.MemoryEA(m, 17902200, 4, 4)))
	if h == 0 {
		*I(p.Add(a, k[14])) = l0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = l0
	}
	*I(p.Add(a, k[15])) = l0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 8))) = o
	*I(p.Add(a, u(l0))) = 10822436
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+968)), 0, 8))) = o
	d = l7
	l = -1
	for {
		n = l + 1
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if w != 0 {
			d = d + 4
			l = n
			continue
		}
		break
		break
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4))) = l7
	*I(p.Add(a, v(u(l0))+964)) = 9359917
	*I(p.Add(a, v(u(l0))+960)) = n
	*I(p.Add(a, v(u(l0))+60)) = l0 + 960
	return l0
}
func Fn28195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn28196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, d, e, q, r, c, h, s, f, g, j, t, k, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(n) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1<<2 + 7) & -8
	if u(o-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	q = Fn52150(m, b, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto c
	}
	return 0
d:
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(l0))+4))
	f = s
	g = c
	j = h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = t
	k = 4
	l = j + -1
	if l != 0 {
		f = f + k
		g = g + k
		j = l
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn28204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, j, o, E, q, r, k, s, t, w, x, d, b, e, y, F i
	var l, G, z, A, f, g, H, n, J, C, c, K, h i
	D = m.G0
	j = D - 16
	m.G0 = j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 584, 1))))
	if E != 0 {
		goto c
	}
	r = l0 + 4
g:
	k = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == k {
		h = k
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		h = k
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if w == 0 {
		h = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	y = base.I32_popcnt(b)
	if 1 < u(y) {
		goto h
	}
	l = (b + -1) & e
d:
	G = *I(p.Add(a, u(x)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(G+l<<2)), 0, 4)))
	if z == 0 {
		c = d
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		c = d
		goto a
	}
	f = A
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto j
	}
	if 1 < u(y) {
		goto k
	}
	n = g & (b + -1)
e:
	if n != l {
		c = d
		goto a
	}
l:
	C = *I(p.Add(a, u(f)))
	if C != 0 {
		f = C
		goto i
	}
	c = d
a:
	if c == 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = K
b:
	m.G0 = j + 16
	return h
f:
	h = 0
	goto b
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == 0 {
		goto f
	}
	r = q + 248
	goto g
h:
	if u(e) < u(b) {
		l = e
		goto d
	}
	F = base.I32_rem_u_s(e, b)
	l = F
	goto d
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if J != e {
		goto l
	}
	c = f
	goto a
k:
	if u(g) < u(b) {
		n = g
		goto e
	}
	H = base.I32_rem_u_s(g, b)
	n = H
	goto e
}
func Fn28280(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, c, f, g, h, k, l, n, o i
	var q j
	_, _ = k, n
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	c = e + 40
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = c
	*I(p.Add(b, v(u(a))+16)) = 10831476
	*I(p.Add(b, v(u(a))+12)) = 15858
	*I(p.Add(b, u(a))) = 10831568
	*I(p.Add(b, v(u(a))+4)) = a + 20
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*I(p.Add(b, v(u(a))+24)) = 15859
	f = Fn26360(m, l0, a+24, 1, 8, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	n = Fn28279(m, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = a + 32
	return f
b:
	h = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn28279(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn28323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, N, O, h, c, w, j, P, x, Q, y, z, R, S i
	var T, l, d, A, U, V, n, e, B, o, W, C, X, D, E, Y i
	var Z, aa, F, f, G, ab, ac, q, g, H, r, ad, J, ae, K, L i
	var af, ag i
	_, _, _ = R, Y, af
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if s&1 == 0 {
		l = s
		goto f
	}
	b = 1196
	t = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	h = t
	c = -40
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[2]))), 0, 4)))
	if b < j {
		goto b
	}
	if w+j <= b {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	x = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+(b-j)<<(uint(x)%32)+h<<(uint(x)%32))), 0, 4)))
	z = Q
h:
	R = Fn24115(m, l1, b, t, 1, z, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+36))
	l = T
f:
	if l&2 == 0 {
		F = l
		goto i
	}
	d = 1751
	A = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 52, 4)))
	n = A
	e = -40
j:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[1]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 4)))
	if d < o {
		goto c
	}
	if B+o <= d {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	C = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+(d-o)<<(uint(C)%32)+n<<(uint(C)%32))), 0, 4)))
	E = X
k:
	Y = Fn24115(m, l1, d, A, 1, E, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+36))
	F = aa
i:
	if F&4 == 0 {
		goto l
	}
	f = 1752
	G = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	q = G
	g = -40
m:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 4)))
	if f < r {
		goto d
	}
	if H+r <= f {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	J = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+(f-r)<<(uint(J)%32)+q<<(uint(J)%32))), 0, 4)))
	L = ae
n:
	af = Fn24115(m, l1, f, G, 1, L, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	return
o:
	z = 433701
	goto h
b:
	y = c + 4
	if y != 0 {
		h = w + h
		c = y
		goto g
	}
	goto o
a:
	return
p:
	E = 433701
	goto k
c:
	D = e + 4
	if D != 0 {
		n = B + n
		e = D
		goto j
	}
	goto p
e:
	L = 433701
	goto n
d:
	K = g + 4
	if K != 0 {
		q = H + q
		g = K
		goto m
	}
	goto e
	goto e
}
func Fn28406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, o, g, h, q, r, s, t, e, b, w, x, j, k i
	var l, n i
	_ = w
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = o
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	h = 1
	q = Fn28421(m, l0, d<<(uint(h)%32))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		n = h
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	e = s
	b = t
e:
	w = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
i:
	x = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto j
	}
	j = l0 + 8
k:
	if b < 0 {
		goto l
	}
	k = b
m:
	l = 56
	base.MemoryCopy(m, j+k*l, l1, l)
	n = 0
g:
	return n
a:
	d = f
	goto b
c:
	g = 16
	goto d
f:
	return 0
h:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto i
j:
	j = x
	goto k
l:
	k = e
	goto m
}
func Fn28427(m *base.Module) int32 {
	c := m.M
	var a, f, e, d, g, h i
	a = Fn9013(m, 60, 9685386)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
	} else {
		*J(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 8))) = 0
		*J(p.Add(c, v(u(a))+32)) = 2199023256064
		e = 18399584
		*I(p.Add(c, v(u(a))+28)) = e
		*I(p.Add(c, v(u(a))+24)) = e
		d = 0
		*I(p.Add(c, v(u(a))+20)) = d
		*B(p.Add(c, v(u(a))+16)) = b(d)
		*I(p.Add(c, v(u(a))+8)) = d
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 4))) = d
		*I(p.Add(c, v(u(a))+52)) = 4192
		g = *I(p.Add(c, base.MemoryEA(m, 0, 17901572, 4)))
		*I(p.Add(c, v(u(a))+12)) = g
		*B(p.Add(c, base.MemoryEA(m, v(u(a+48)), 0, 1))) = b(d)
		*I(p.Add(c, v(u(a))+4)) = a
		*I(p.Add(c, u(a))) = a
	}
	h = 0
	*I(p.Add(c, base.MemoryEA(m, 0, 18365844, 4))) = a
	return base.B2i32(a == h)
}
func Fn28464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, j, d, l, n, o, e, f, g, q, r, s, t, w, x i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 4)))
	*I(p.Add(a, v(u(l1))+v(k[16]))) = j | 4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	l = *I(p.Add(a, v(u(l1))+v(k[17])))
	Fn14681(m, c+8, l1, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))) = b(o)
	e = *I(p.Add(a, v(u(c))+8))
	f = 0
	*B(p.Add(a, v(u(l0))+36)) = b(base.B2i32(e != f))
	if e == f {
		goto b
	}
	g = 0
	Fn52178(m, 1402, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = Fn28440(m, d+40)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = i(*B(p.Add(a, v(u(l0))+36)))
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 216, 1))) = b(w)
		x = (r | t) & 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))) = b(x)
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn28917(m *base.Module, l0 float64, l1 int64) int32 {
	a := m.M
	var D, c, r, e, s, t, g, h, f, E, k, w, x, F, G, l i
	var y d
	var z, H, A, n, o, K, q, C, L j
	D = m.G0
	c = D - 64
	m.G0 = c
	y = base.F64_convert_i64_s(l1)
	if base.F64_lt(l0, y) == 0 {
		goto b
	}
	l = -1
a:
	m.G0 = c + 64
	return l
b:
	if base.F64_gt(l0, y) != 0 {
		l = 1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 9
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c + 28
	z = 63
	H = j(v(l1) >> (uint(z) % 64))
	*B(p.Add(a, v(u(c))+20)) = b(H)
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = r
	A = l1 >> (uint(z) % 64)
	n = l1 ^ A - A
	e = c + 8
	if base.B2i32(n == 0) == r {
		goto c
	}
	g = 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if g < h {
		goto e
	}
	f = h
f:
	*I(p.Add(a, u(e))) = f * 9
	if h == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	q = n
	k = f<<2 + E + -4
	w = f
h:
	C = base.I64_div_u_s(q, j(1000000000))
	L = C*3294967296 + q
	*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = u(L)
	x = w + -1
	if x != 0 {
		q = C
		k = k + -4
		w = x
		goto h
	}
g:
	F = Fn28916(m, c+8, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	l = 0 - F
	goto a
c:
	s = 0
	o = n
j:
	t = s + 1
	K = base.I64_div_u_s(o, j(1000000000))
	if 999999999 < v(o) {
		s = t
		o = K
		goto j
	}
	g = t
	goto d
e:
	f = g
	goto f
i:
	return 0
}
func Fn28954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ae, c, af, J, j, ag, k, ah, l, ai, K, aj, A, n, o i
	var C, L, N, O, P, Q, q, D, e, E, ak, al, f, r, R, s i
	var t, T, w, d, U, am, V, g, x, W, X, an, Y, Z, y, F i
	var aa, ao, ab, ap, h, ac, aq, ar, ad, as, at, z i
	_ = ai
	G = 0
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if af != 0 {
		z = G
		goto a
	}
	J = *I(p.Add(a, v(u(l1))+8))
	if J == 0 {
		z = G
		goto a
	}
	j = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 31, 1))))
	ai = base.B2i32(l < j)
	if l < j {
		goto h
	}
	K = k + 20
i:
	aj = *I(p.Add(a, v(u(k))+24))
	if l < j {
		goto j
	}
	A = l
k:
	n = *I(p.Add(a, v(u(l1))+8))
	if n != 0 {
		goto l
	}
	w = 0
m:
	if w == J {
		z = j
		goto a
	}
	d = c + 8
	U = *I(p.Add(a, v(u(l1))+8))
	if u(w) < u(U) {
		goto n
	}
	am = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))) = b(am)
	*I(p.Add(a, u(d))) = 0
b:
	ar = *I(p.Add(a, u(l2)))
	ad = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ar + ad
	as = Fn28910(m, c+8, c+ad, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto o
	}
	z = as
a:
	m.G0 = c + 32
	return z
h:
	K = ah
	goto i
j:
	A = aj
	goto k
l:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if o != 0 {
		goto p
	}
	C = 2
q:
	L = C << 1
	if o != 0 {
		goto r
	}
	N = 7
s:
	if o != 0 {
		goto t
	}
	O = 4
u:
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, v(u(l1))+12))
	q = 0
	D = n
v:
	e = i(u(D+q) >> 1)
	E = P + L + e*O
	if o == 0 {
		goto w
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	f = ak
x:
	if u(f) < u(L+N*n) {
		goto c
	}
	if u(Q) < u(f) {
		goto c
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+C)), 0, 2))))
	if u(Q-f) < u(r) {
		goto c
	}
	if u(r) < u(A) {
		goto d
	}
	if u(r) <= u(A) {
		goto y
	}
	s = q
	t = e
e:
	if u(s) < u(t) {
		q = s
		D = t
		goto v
	}
c:
	T = n
z:
	w = T
	goto m
p:
	C = 4
	goto q
r:
	N = 11
	goto s
t:
	O = 6
	goto u
w:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	f = al
	goto x
d:
	s = e + 1
	t = D
	goto e
y:
	R = Fn9463(m, K, P+f, r)
	a = m.M
	if 1 <= R {
		goto d
	}
	if -1 < R {
		T = e
		goto z
	}
	s = q
	t = e
	goto e
n:
	V = *I(p.Add(a, u(l1)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if g != 0 {
		goto A
	}
	x = 3
B:
	if g != 0 {
		goto C
	}
	W = 4
D:
	if g != 0 {
		goto E
	}
	X = 4
F:
	an = i(*B(p.Add(a, v(u(l1))+20)))
	if an != 0 {
		goto G
	}
	Y = X * U
H:
	Z = x*w + W + Y
	y = V + Z
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	switch F + -4 {
	case 0, 1, 2:
		goto f
	case 3, 4:
		goto I
	default:
	}
	aa = y + 1
	if g == 0 {
		ab = aa
		goto g
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	h = ao
J:
	ac = *I(p.Add(a, v(u(l1))+12))
	if u(ac) < u(h) {
		goto K
	}
	if u(Z+x) <= u(h) {
		goto L
	}
K:
	aq = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))) = b(aq)
	*I(p.Add(a, u(d))) = 0
	goto b
g:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	h = ap
	goto J
f:
	Fn28795(m, d, F, y+1, x+-1)
	a = m.M
	goto b
I:
	if g != 0 {
		goto f
	}
	ab = y + 1
	goto g
A:
	x = 5
	goto B
C:
	W = 8
	goto D
E:
	X = 6
	goto F
G:
	Y = 0
	goto H
L:
	Fn28796(m, d, F, V+h, ac-h)
	a = m.M
	goto b
o:
	return 0
}
func Fn29518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn30001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn30242(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, c i
	var h, k, l, n, o, q, r, s j
	d = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	e = 72
	b = 56
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = s
	f = l0 + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	c = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f+base.B2i32(g != c)*b)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+base.B2i32(g == c)*b)), 0, 4))) = d
	return
}
func Fn31501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn31489(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn31549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	switch l3 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto a
	}
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
f:
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
}
func Fn31614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, n, o, q, c, e, r, f, b, g, s, h, j, t, w i
	var x, y, z, A, B, C, E, F, G, H, K, L, N i
	var O, P d
	_ = t
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if u(n) < 4 {
		goto b
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	e = 24
	r = m.G0
	f = 32
	b = r - f
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	g = b + e
	O = Fn29585(m, q+-48, c, c+e, g)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = O
	*J(p.Add(a, v(u(b))+8)) = 0
	s = Fn29574(m, b+16, b+8, g)
	a = m.M
	P = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + f
	if base.F64_gt(P, d(0)) != 0 {
		goto d
	}
	h = -1
e:
	if s != 0 {
		goto f
	}
	j = h
g:
	if j != 0 {
		goto b
	}
	t = Fn31620(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn31621(m, l0+4, z+-1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 44, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 3 < u(L) {
		goto c
	}
b:
	return
a:
	return
d:
	h = 1
	goto e
f:
	j = 0
	goto g
}
func Fn31795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, f, z, c, g, A, B, C, h, D, k, d, E, F, l i
	var n, G, H, o, q, K, L, N, O, P, r, s, Q, R, S, t i
	var T, w, x, U, e i
	var V, W, X j
	_ = C
	y = m.G0
	b = y - 64
	m.G0 = b
	f = Fn30703(m, l0, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	c = b + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	C = Fn31807(m, b+40, A, B)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = g
	h = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = h
	D = m.G0
	k = 32
	d = D - k
	m.G0 = d
	V = *J(p.Add(a, v(u(l1))+8))
	E = *I(p.Add(a, v(u(l1))+28))
	F = *I(p.Add(a, v(u(l1))+32))
	l = Fn31807(m, d+4, E, F)
	a = m.M
	n = 16
	G = *I(p.Add(a, v(u(l1))+28))
	H = *I(p.Add(a, v(u(l1))+32))
	o = Fn31807(m, d+n, G, H)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	q = 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = K
	X = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = X
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = L
	m.G0 = d + k
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if N != O {
		r = 0
		goto d
	}
	P = Fn31809(m, b+20, b+52)
	a = m.M
	r = P
d:
	if r != 0 {
		goto c
	}
e:
	s = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, v(u(b))+4))
	if s != Q {
		goto f
	}
	Fn31810(m, b+20)
	a = m.M
g:
	R = Fn31800(m, b, b+32)
	a = m.M
	if R^1 == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	t = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+4))
	if t == T {
		goto h
	}
	w = t
i:
	x = Fn30703(m, w, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	e = x
b:
	m.G0 = b + 64
	return e
a:
	return 0
c:
	e = 0
	goto b
f:
	*I(p.Add(a, u(b))) = s + 24
	goto g
h:
	w = S
	goto i
}
func Fn31838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b i
	var g, h j
	var k, l, e, n, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != f {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = k
		l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = l
		*D(p.Add(a, v(u(l1))+32)) = k
		b = c + 24
		for {
			if b == f {
				break
			}
			e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			n = *D(p.Add(a, v(u(l1))+8))
			if base.F64_lt(e, n) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+8)) = e
			}
			o = *D(p.Add(a, v(u(l1))+32))
			if base.F64_gt(e, o) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+32)) = e
			}
			Fn30828(m, l1, b)
			a = m.M
			b = b + 24
			continue
			break
		}
	} else {
		g = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = g
		h = 9218868437227405311
		*J(p.Add(a, v(u(l1))+8)) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = g
		*J(p.Add(a, v(u(l1))+16)) = h
	}
	return
}
func Fn32005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn31996(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn32105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, f, z, c, g, A, B, C, h, D, k, d, E, F, l i
	var n, G, H, o, q, K, L, N, O, P, r, s, Q, R, S, t i
	var T, w, x, U, e i
	var V, W, X j
	_ = C
	y = m.G0
	b = y - 64
	m.G0 = b
	f = Fn30711(m, l0, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	c = b + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	C = Fn31807(m, b+40, A, B)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = g
	h = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = h
	D = m.G0
	k = 32
	d = D - k
	m.G0 = d
	V = *J(p.Add(a, v(u(l1))+8))
	E = *I(p.Add(a, v(u(l1))+28))
	F = *I(p.Add(a, v(u(l1))+32))
	l = Fn31807(m, d+4, E, F)
	a = m.M
	n = 16
	G = *I(p.Add(a, v(u(l1))+28))
	H = *I(p.Add(a, v(u(l1))+32))
	o = Fn31807(m, d+n, G, H)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	q = 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = K
	X = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = X
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = L
	m.G0 = d + k
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if N != O {
		r = 0
		goto d
	}
	P = Fn31809(m, b+20, b+52)
	a = m.M
	r = P
d:
	if r != 0 {
		goto c
	}
e:
	s = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, v(u(b))+4))
	if s != Q {
		goto f
	}
	Fn31810(m, b+20)
	a = m.M
g:
	R = Fn31800(m, b, b+32)
	a = m.M
	if R^1 == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	t = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+4))
	if t == T {
		goto h
	}
	w = t
i:
	x = Fn30711(m, w, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	e = x
b:
	m.G0 = b + 64
	return e
a:
	return 0
c:
	e = 0
	goto b
f:
	*I(p.Add(a, u(b))) = s + 24
	goto g
h:
	w = S
	goto i
}
func Fn32222(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, h, d, e, k, f, l, n i
	var o, q, r, s j
	g = m.G0
	a = g - 64
	m.G0 = a
	Fn32227(m, a+48, l0)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = a + 40
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 8, 4)))
	o = *J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = o
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 1))) = b(e)
	q = *J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 8))) = q
	*I(p.Add(c, v(u(a))+36)) = f
	*I(p.Add(c, v(u(a))+32)) = f
	r = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8)))
	*J(p.Add(c, v(u(a))+16)) = r
	s = *J(p.Add(c, v(u(a))+32))
	*J(p.Add(c, u(a))) = s
	l = Fn32244(m, a+16, a)
	c = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 64
		return l
	}
a:
	return 0
}
func Fn32288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c i
	var g, h j
	var k, l, n, o, e, q, r d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != f {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
		l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = l
		n = *D(p.Add(a, v(u(b))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = n
		o = *D(p.Add(a, v(u(b))+16))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = o
		c = b + 24
		for {
			if c == f {
				break
			}
			e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			q = *D(p.Add(a, u(l1)))
			if base.F64_lt(e, q) == 0 {
			} else {
				*D(p.Add(a, u(l1))) = e
			}
			r = *D(p.Add(a, v(u(l1))+16))
			if base.F64_gt(e, r) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+16)) = e
			}
			Fn32293(m, l1, c)
			a = m.M
			c = c + 24
			continue
			break
		}
	} else {
		g = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = g
		h = 9218868437227405311
		*J(p.Add(a, u(l1))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = g
		*J(p.Add(a, v(u(l1))+8)) = h
	}
	return
}
func Fn32291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c i
	var g, h j
	var k, l, n, o, e, q, r d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != f {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
		l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = l
		n = *D(p.Add(a, v(u(b))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = n
		o = *D(p.Add(a, v(u(b))+16))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = o
		c = b + 24
		for {
			if c == f {
				break
			}
			e = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			q = *D(p.Add(a, u(l1)))
			if base.F64_lt(e, q) == 0 {
			} else {
				*D(p.Add(a, u(l1))) = e
			}
			r = *D(p.Add(a, v(u(l1))+16))
			if base.F64_gt(e, r) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+16)) = e
			}
			Fn32293(m, l1, c)
			a = m.M
			c = c + 24
			continue
			break
		}
	} else {
		g = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = g
		h = 9218868437227405311
		*J(p.Add(a, u(l1))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = g
		*J(p.Add(a, v(u(l1))+8)) = h
	}
	return
}
func Fn32496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn32487(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn32605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, j, c, d, k, l, n, e, f, o, q, r, b, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch g {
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
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	goto e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	r = Fn31840(m, l3, q)
	a = m.M
	b = r
	goto a
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	e = l + n*44
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < f {
		goto g
	}
	b = e + 4
	goto a
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c = h + j*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < d) {
		b = c + 4
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	b = k + d*24
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	b = o + f*24
	goto a
f:
	return
}
func Fn32642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn32634(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn33442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn33430(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn33489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	switch l3 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto a
	}
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
f:
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
}
func Fn33490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, c, y, h, z, k, l, A, d, e, B, n, b, C, D i
	var E, o, F, q, r, s, G, f, g, H, t i
	var K, L j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	h = x + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(h)>>2)&1073741820)), 0, 4)))
	k = z + h&15*248
	l = *I(p.Add(a, v(u(c))+4))
	if l == 0 {
		d = c
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if d != B {
				d = e
				continue
			}
			break
			break
		}
		n = e
	} else {
		A = Fn31424(m, l)
		a = m.M
		n = A
	}
	b = n
	for {
		if b == l0+4 {
			break
		}
		C = *I(p.Add(a, v(u(l1))+4))
		D = *I(p.Add(a, v(u(l1))+16))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		o = D + E
		F = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(o)>>2)&1073741820)), 0, 4)))
		q = F + o&15*248
		K = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = K
		r = 16
		L = *J(p.Add(a, base.MemoryEA(m, v(u(k+r)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 8))) = L
		s = *I(p.Add(a, v(u(b))+4))
		if s == 0 {
			f = b
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
				H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				if f != H {
					f = g
					continue
				}
				break
				break
			}
			t = g
		} else {
			G = Fn31424(m, s)
			a = m.M
			t = G
		}
		b = t
		continue
		break
	}
	return
}
func Fn33709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, f, z, c, g, A, B, C, h, D, k, d, E, F, l i
	var n, G, H, o, q, K, L, N, O, P, r, s, Q, R, S, t i
	var T, w, x, U, e i
	var V, W, X j
	_ = C
	y = m.G0
	b = y - 64
	m.G0 = b
	f = Fn29357(m, l0, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	c = b + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	C = Fn33718(m, b+40, A, B)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = g
	h = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = h
	D = m.G0
	k = 32
	d = D - k
	m.G0 = d
	V = *J(p.Add(a, v(u(l1))+8))
	E = *I(p.Add(a, v(u(l1))+28))
	F = *I(p.Add(a, v(u(l1))+32))
	l = Fn33718(m, d+4, E, F)
	a = m.M
	n = 16
	G = *I(p.Add(a, v(u(l1))+28))
	H = *I(p.Add(a, v(u(l1))+32))
	o = Fn33718(m, d+n, G, H)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	q = 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = K
	X = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = X
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = L
	m.G0 = d + k
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if N != O {
		r = 0
		goto d
	}
	P = Fn33720(m, b+20, b+52)
	a = m.M
	r = P
d:
	if r != 0 {
		goto c
	}
e:
	s = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, v(u(b))+4))
	if s != Q {
		goto f
	}
	Fn33721(m, b+20)
	a = m.M
g:
	R = Fn33714(m, b, b+32)
	a = m.M
	if R^1 == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	t = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+4))
	if t == T {
		goto h
	}
	w = t
i:
	x = Fn29357(m, w, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	e = x
b:
	m.G0 = b + 64
	return e
a:
	return 0
c:
	e = 0
	goto b
f:
	*I(p.Add(a, u(b))) = s + 24
	goto g
h:
	w = S
	goto i
}
func Fn33955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn33946(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn34055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, f, z, c, g, A, B, C, h, D, k, d, E, F, l i
	var n, G, H, o, q, K, L, N, O, P, r, s, Q, R, S, t i
	var T, w, x, U, e i
	var V, W, X j
	_ = C
	y = m.G0
	b = y - 64
	m.G0 = b
	f = Fn30373(m, l0, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		e = f
		goto b
	}
	c = b + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	C = Fn33718(m, b+40, A, B)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = g
	h = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = h
	D = m.G0
	k = 32
	d = D - k
	m.G0 = d
	V = *J(p.Add(a, v(u(l1))+8))
	E = *I(p.Add(a, v(u(l1))+28))
	F = *I(p.Add(a, v(u(l1))+32))
	l = Fn33718(m, d+4, E, F)
	a = m.M
	n = 16
	G = *I(p.Add(a, v(u(l1))+28))
	H = *I(p.Add(a, v(u(l1))+32))
	o = Fn33718(m, d+n, G, H)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = V
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	q = 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = K
	X = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = X
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = L
	m.G0 = d + k
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if N != O {
		r = 0
		goto d
	}
	P = Fn33720(m, b+20, b+52)
	a = m.M
	r = P
d:
	if r != 0 {
		goto c
	}
e:
	s = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, v(u(b))+4))
	if s != Q {
		goto f
	}
	Fn33721(m, b+20)
	a = m.M
g:
	R = Fn33714(m, b, b+32)
	a = m.M
	if R^1 == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	t = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+4))
	if t == T {
		goto h
	}
	w = t
i:
	x = Fn30373(m, w, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	e = x
b:
	m.G0 = b + 64
	return e
a:
	return 0
c:
	e = 0
	goto b
f:
	*I(p.Add(a, u(b))) = s + 24
	goto g
h:
	w = S
	goto i
}
func Fn34181(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, h, d, e, k, f, l, n i
	var o, q, r, s j
	g = m.G0
	a = g - 64
	m.G0 = a
	Fn34186(m, a+48, l0)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = a + 40
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 8, 4)))
	o = *J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = o
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 1))) = b(e)
	q = *J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 8))) = q
	*I(p.Add(c, v(u(a))+36)) = f
	*I(p.Add(c, v(u(a))+32)) = f
	r = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8)))
	*J(p.Add(c, v(u(a))+16)) = r
	s = *J(p.Add(c, v(u(a))+32))
	*J(p.Add(c, u(a))) = s
	l = Fn34203(m, a+16, a)
	c = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 64
		return l
	}
a:
	return 0
}
func Fn34480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn34471(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn34589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, j, c, d, k, l, n, e, f, o, q, r, b, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	switch g {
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
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	goto e
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	r = Fn33797(m, l3, q)
	a = m.M
	b = r
	goto a
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	e = l + n*44
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if -1 < f {
		goto g
	}
	b = e + 4
	goto a
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	c = h + j*44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if !(-1 < d) {
		b = c + 4
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	b = k + d*24
	goto a
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	b = o + f*24
	goto a
f:
	return
}
func Fn34626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn34618(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn35091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, k, l, n, o, q, b, r, s, d, t, w i
	var x, y, z, A, B, C i
	var D j
	_, _ = y, B
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	h = base.I32_div_s(f-g, i(24))
	k = Fn31900(m, l0, h+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	q = base.I32_div_s(n-o, i(24))
	b = Fn31901(m, c+12, k, q, l0+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = Fn31909(m, s, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 10843264
	*I(p.Add(a, u(d))) = 10843180
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = t + 24
	Fn31903(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = Fn31904(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		return A
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn31904(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn35097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, k, l, n, o, q, b, r, s, d, t, w i
	var x, y, z, A, B, C i
	var D j
	_, _ = y, B
	e = m.G0
	c = e - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	h = base.I32_div_s(f-g, i(24))
	k = Fn33861(m, l0, h+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	q = base.I32_div_s(n-o, i(24))
	b = Fn33862(m, c+12, k, q, l0+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = Fn33870(m, s, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 10843528
	*I(p.Add(a, u(d))) = 10843444
	t = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = t + 24
	Fn33864(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = Fn33865(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		return A
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn33865(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn35101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, e, d, b, f, h, j, k, l, n, o, q i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = g + (c - e)
	b = 0
	for {
		f = c + b
		if f == e {
			break
		}
		h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d+b)), 0, 4))) = h
		b = b + 4
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = c
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = j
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
func Fn35117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, b, s, d, e, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_, _, _ = t, z, C
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	k = base.I32_div_s(g-h, i(20))
	l = Fn34809(m, l0, k+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(o-q, i(20))
	b = Fn34810(m, c+12, l, r, l0+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842864
	e = 4
	t = Fn31910(m, d+e, l1+e)
	a = m.M
	w = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = w + 20
	Fn34811(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+4))
	C = Fn34812(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 32
		return B
	}
a:
	return 0
b:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn34812(m, b)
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
	goto a
}
func Fn35122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, b, s, d, e, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_, _, _ = t, z, C
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	k = base.I32_div_s(g-h, i(20))
	l = Fn34819(m, l0, k+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(o-q, i(20))
	b = Fn34820(m, c+12, l, r, l0+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10843052
	e = 4
	t = Fn33871(m, d+e, l1+e)
	a = m.M
	w = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = w + 20
	Fn34821(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+4))
	C = Fn34822(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 32
		return B
	}
a:
	return 0
b:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn34822(m, b)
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
	goto a
}
func Fn35127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, k, l, n, o, q, r, s, b, t, d, e, w, f i
	var x, y, z, A, B, C, D, E, F i
	var G j
	_, _, _, _ = w, x, B, E
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	l = base.I32_div_s(h-k, i(44))
	n = Fn34830(m, l0, l+1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, u(l0)))
	s = base.I32_div_s(q-r, i(44))
	b = Fn34831(m, c+12, n, s, l0+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10843676
	e = 4
	w = Fn31907(m, d+e, l1+e)
	a = m.M
	f = 28
	x = Fn34778(m, d+f, l1+f)
	a = m.M
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = y + 44
	Fn34832(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = Fn34833(m, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = c + 32
		return D
	}
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	B = Fn34833(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn35132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, k, l, n, o, q, r, s, b, t, d, e, w, f i
	var x, y, z, A, B, C, D, E, F i
	var G j
	_, _, _, _ = w, x, B, E
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	l = base.I32_div_s(h-k, i(44))
	n = Fn34840(m, l0, l+1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, u(l0)))
	s = base.I32_div_s(q-r, i(44))
	b = Fn34841(m, c+12, n, s, l0+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10843832
	e = 4
	w = Fn33868(m, d+e, l1+e)
	a = m.M
	f = 28
	x = Fn34793(m, d+f, l1+f)
	a = m.M
	y = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = y + 44
	Fn34842(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = Fn34843(m, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = c + 32
		return D
	}
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	B = Fn34843(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn35549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, c i
	var h, k, l, n, o, q, r, s j
	d = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	e = 72
	b = 56
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = s
	f = l0 + 32
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	c = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f+base.B2i32(g != c)*b)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(f+base.B2i32(g == c)*b)), 0, 4))) = d
	return
}
func Fn35655(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, h, d, e, k, f, l, n i
	var o, q, r, s j
	g = m.G0
	a = g - 64
	m.G0 = a
	Fn35659(m, a+48, l0)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = a + 40
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 8, 4)))
	o = *J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = o
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 1))) = b(e)
	q = *J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 8))) = q
	*I(p.Add(c, v(u(a))+36)) = f
	*I(p.Add(c, v(u(a))+32)) = f
	r = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8)))
	*J(p.Add(c, v(u(a))+16)) = r
	s = *J(p.Add(c, v(u(a))+32))
	*J(p.Add(c, u(a))) = s
	l = Fn32244(m, a+16, a)
	c = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 64
		return l
	}
a:
	return 0
}
func Fn35994(m *base.Module, l0 int32) int32 {
	c := m.M
	var g, a, h, d, e, k, f, l, n i
	var o, q, r, s j
	g = m.G0
	a = g - 64
	m.G0 = a
	Fn35998(m, a+48, l0)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = a + 40
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(k)), 8, 4)))
	o = *J(p.Add(c, base.MemoryEA(m, v(u(a+56)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 8))) = o
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 1))) = b(e)
	q = *J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 8))) = q
	*I(p.Add(c, v(u(a))+36)) = f
	*I(p.Add(c, v(u(a))+32)) = f
	r = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8)))
	*J(p.Add(c, v(u(a))+16)) = r
	s = *J(p.Add(c, v(u(a))+32))
	*J(p.Add(c, u(a))) = s
	l = Fn34203(m, a+16, a)
	c = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 64
		return l
	}
a:
	return 0
}
func Fn36225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	switch l3 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto a
	}
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
f:
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
}
func Fn36347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn36339(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn36389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn36381(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn36399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, g, h, d, b, c, f, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(g-e, i(80))
	d = h
	b = e + 48
c:
	if d == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	if l2 < l1 {
		goto e
	}
	if c < l1 {
		goto a
	}
	if c <= l2 {
		goto b
	}
a:
	d = d + -1
	b = b + 80
	goto c
d:
	return
b:
	switch l3 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto a
	}
e:
	if l1 <= c {
		goto b
	}
	if l2 < c {
		goto a
	}
	goto b
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = k + 1
	goto a
f:
	f = b + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = j + 1
	goto a
}
func Fn36480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn36472(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn36521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, k, r, s, t, w, x, b, y, d, ag, z, ah, ai, A i
	var B, C, aj, D, ak, al, E, am, an, F, G, H, K, L, l, N i
	var ao, O, P, n, Q, R, ap, o, aq, ar, as, S, h, T, U, V i
	var W, X, g, Y, Z, aa, c, ab, ac, q, e, ad, at, ae i
	var au, av j
	af = base.I32_div_s(l2+-2, i(2))
	f = l0
	k = 0
b:
	r = 1
	s = k << (uint(r) % 32)
	t = s | r
	w = 20
	x = f + k*w
	b = x + w
	y = s + 2
	if y < l2 {
		goto c
	}
	q = t
	e = b
d:
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ad = 16
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ad)), 0, 4))) = at
	ae = 8
	av = *J(p.Add(a, base.MemoryEA(m, v(u(e+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+ae)), 0, 8))) = av
	if q <= af {
		f = e
		k = q
		goto b
	}
	return e
c:
	d = x + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	z = 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn29684(m, ag+z, ah+z)
	a = m.M
	A = *I(p.Add(a, v(u(d))+16))
	B = *I(p.Add(a, v(u(b))+16))
	if ai != 0 {
		goto e
	}
	C = 4
	aj = Fn29683(m, B+C, A+C)
	a = m.M
	c = aj
a:
	if c != 0 {
		goto f
	}
	ab = b
g:
	if c != 0 {
		goto h
	}
	ac = t
i:
	q = ac
	e = ab
	goto d
e:
	D = 24
	ak = Fn29687(m, B+D, A+D)
	a = m.M
	if ak == 0 {
		al = *I(p.Add(a, v(u(b))+16))
		E = 24
		am = *I(p.Add(a, v(u(d))+16))
		an = Fn29606(m, al+E, am+E)
		a = m.M
		c = an
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	L = H + K
	l = 2
	N = 1073741820
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(L)>>(uint(l)%32))&N)), 0, 4)))
	O = 15
	P = 248
	n = ao + L&O*P
	Q = *I(p.Add(a, u(b)))
	R = K + Q
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(u(R)>>(uint(l)%32))&N)), 0, 4)))
	o = ap + R&O*P
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if aq != l {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if ar == 2 {
		as = Fn36513(m, l1, b, d)
		a = m.M
		c = as
		goto a
	}
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	h = 3
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	U = base.B2i32(S == h) & base.B2i32(T == h)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	X = base.B2i32(V != h) | base.B2i32(W != h)
	if X != 0 {
		goto k
	}
	if U == 0 {
		c = 1
		goto a
	}
k:
	if X&U != 0 {
		c = 0
		goto a
	}
	g = 1
	Y = base.B2i32(S == g) & base.B2i32(T == g)
	Z = base.B2i32(V != g) | base.B2i32(W != g)
	if Z != 0 {
		goto l
	}
	if Y == 0 {
		aa = g
		goto m
	}
l:
	aa = base.B2i32(u(Q) < u(H)) & (Z&Y ^ 1)
m:
	c = aa
	goto a
f:
	ab = d
	goto g
h:
	ac = y
	goto i
}
func Fn37342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b i
	var g, h j
	var k, l, e, n, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != f {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = k
		l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = l
		*D(p.Add(a, v(u(l1))+32)) = k
		b = c + 24
		for {
			if b == f {
				break
			}
			e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			n = *D(p.Add(a, v(u(l1))+8))
			if base.F64_lt(e, n) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+8)) = e
			}
			o = *D(p.Add(a, v(u(l1))+32))
			if base.F64_gt(e, o) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+32)) = e
			}
			Fn30828(m, l1, b)
			a = m.M
			b = b + 24
			continue
			break
		}
	} else {
		g = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = g
		h = 9218868437227405311
		*J(p.Add(a, v(u(l1))+8)) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = g
		*J(p.Add(a, v(u(l1))+16)) = h
	}
	return
}
func Fn37514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	c = m.G0
	b = Fn9012(m, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842864
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	Fn37522(m, l1, b, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, u(b)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if 1 < u(l) {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	m.T0[w].(func(*base.Module, i))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	return b
a:
	return 0
b:
	o = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	m.T0[r].(func(*base.Module, i))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn37950(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e i
	var f j
	c = m.G0
	a = c - 32
	m.G0 = a
	if l0 == 42 {
		goto a
	}
	if l0 == 70 {
		goto a
	}
	if l0 == 84 {
		goto a
	}
	if u((l0+-48)&255) < 10 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 10889136
	*J(p.Add(b, v(u(a))+20)) = 300647710983
	*I(p.Add(b, v(u(a))+16)) = 747205
	*I(p.Add(b, v(u(a))+12)) = 242416
	Fn37952(m, a+28, a+12)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = a + 32
	return
b:
	e = i(m.ExcTag)
	f = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	{
		m.ExcTag = u(e)
		m.ExcVals[0] = v(f)
		m.ExcPending = 1
	}
	return
}
func Fn38094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn38402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn38689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn38850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, g, L, N, O i
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = base.B2i32(c != d)
	if c != d {
		goto d
	}
	if f == e {
		goto b
	}
d:
	if c != d {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))))
	if k != 70 {
		goto f
	}
	l = 1
	*B(p.Add(a, v(u(l2))+9)) = b(l)
g:
	return
b:
	return
e:
	if f != e {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if r != 70 {
		goto i
	}
	s = 1
	*B(p.Add(a, v(u(l2))+9)) = b(s)
j:
	return
f:
	n = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((n+-58)&255) {
		goto k
	}
	o = 48
	*B(p.Add(a, v(u(l2))+6)) = b(o)
k:
	goto g
h:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u(E) <= u(z) {
		goto l
	}
	Fn38851(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 1))))
	g = K + -48
	if 22 < u(g) {
		goto c
	}
	if i(1)<<(uint(g)%32)&4194307 == 0 {
		goto c
	}
	L = 1
	*B(p.Add(a, v(u(l2))+9)) = b(L)
n:
	goto b
i:
	t = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((t+-58)&255) {
		goto o
	}
	w = 48
	*B(p.Add(a, v(u(l2))+2)) = b(w)
o:
	goto j
l:
	Fn38852(m, l1, l0, l2)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto m
	}
a:
	return
c:
	N = i(*B(p.Add(a, v(u(l2))+8)))
	if 247 < u((N+-58)&255) {
		goto p
	}
	O = 50
	*B(p.Add(a, v(u(l2))+8)) = b(O)
p:
	goto n
}
func Fn38932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, b, g i
	var h, k, l, n, o, q, r, s j
	c = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, u(l0))) = k
	d = 72
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = s
	e = l0 + 32
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)<<(uint(g)%32))), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)<<(uint(g)%32))), 0, 4))) = c
	return
}
func Fn39114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, d, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, g, L, N, O i
	_ = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = base.B2i32(c != d)
	if c != d {
		goto d
	}
	if f == e {
		goto b
	}
d:
	if c != d {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))))
	if k != 70 {
		goto f
	}
	l = 1
	*B(p.Add(a, v(u(l2))+9)) = b(l)
g:
	return
b:
	return
e:
	if f != e {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if r != 70 {
		goto i
	}
	s = 1
	*B(p.Add(a, v(u(l2))+9)) = b(s)
j:
	return
f:
	n = i(*B(p.Add(a, v(u(l2))+6)))
	if 245 < u((n+-58)&255) {
		goto k
	}
	o = 48
	*B(p.Add(a, v(u(l2))+6)) = b(o)
k:
	goto g
h:
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u(E) <= u(z) {
		goto l
	}
	Fn39115(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 1))))
	g = K + -48
	if 22 < u(g) {
		goto c
	}
	if i(1)<<(uint(g)%32)&4194307 == 0 {
		goto c
	}
	L = 1
	*B(p.Add(a, v(u(l2))+9)) = b(L)
n:
	goto b
i:
	t = i(*B(p.Add(a, v(u(l2))+2)))
	if 245 < u((t+-58)&255) {
		goto o
	}
	w = 48
	*B(p.Add(a, v(u(l2))+2)) = b(w)
o:
	goto j
l:
	Fn39116(m, l1, l0, l2)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto m
	}
a:
	return
c:
	N = i(*B(p.Add(a, v(u(l2))+8)))
	if 247 < u((N+-58)&255) {
		goto p
	}
	O = 50
	*B(p.Add(a, v(u(l2))+8)) = b(O)
p:
	goto n
}
func Fn39789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b i
	var g, h j
	var k, l, e, n, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != f {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = k
		l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = l
		*D(p.Add(a, v(u(l1))+32)) = k
		b = c + 24
		for {
			if b == f {
				break
			}
			e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			n = *D(p.Add(a, v(u(l1))+8))
			if base.F64_lt(e, n) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+8)) = e
			}
			o = *D(p.Add(a, v(u(l1))+32))
			if base.F64_gt(e, o) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+32)) = e
			}
			Fn30828(m, l1, b)
			a = m.M
			b = b + 24
			continue
			break
		}
	} else {
		g = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = g
		h = 9218868437227405311
		*J(p.Add(a, v(u(l1))+8)) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = g
		*J(p.Add(a, v(u(l1))+16)) = h
	}
	return
}
func Fn39885(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b i
	var g, h j
	var k, l, e, n, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != f {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = k
		l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = l
		*D(p.Add(a, v(u(l1))+32)) = k
		b = c + 24
		for {
			if b == f {
				break
			}
			e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			n = *D(p.Add(a, v(u(l1))+8))
			if base.F64_lt(e, n) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+8)) = e
			}
			o = *D(p.Add(a, v(u(l1))+32))
			if base.F64_gt(e, o) == 0 {
			} else {
				*D(p.Add(a, v(u(l1))+32)) = e
			}
			Fn30828(m, l1, b)
			a = m.M
			b = b + 24
			continue
			break
		}
	} else {
		g = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = g
		h = 9218868437227405311
		*J(p.Add(a, v(u(l1))+8)) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = g
		*J(p.Add(a, v(u(l1))+16)) = h
	}
	return
}
func Fn40036(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var y, f, t, w, q, z, g, r, A, B, h, s, C, E, F i
	var b, x, G, k, l, H, J, K, L, c, N, O, n, o, P, Q d
	var R, S, e, T d
	_ = E
	y = m.G0
	f = y - 32
	m.G0 = f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = 1
	q = i(u(t)>>(uint(w)%32)) + w
	b = l2
c:
	if q == 0 {
		m.G0 = f + 32
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 10841320
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	z = m.G0
	g = z - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto d
	}
	if u(r) < 1044816030 {
		c = d(1)
		goto a
	}
	G = Fn11982(m, b, d(0))
	a = m.M
	c = G
a:
	m.G0 = g + 16
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = base.F64_add(base.F64_mul(x, c), N)
	B = m.G0
	h = B - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto e
	}
	if u(s) < 1045430272 {
		e = b
		goto b
	}
	O = Fn11985(m, b, d(0), 0)
	a = m.M
	e = O
b:
	m.G0 = h + 16
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = base.F64_add(base.F64_mul(x, e), T)
	E = Fn32201(m, l4, f+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	q = q + -1
	b = base.F64_sub(b, base.F64_div(d(6.283185307179586), base.F64_convert_i32_u(t)))
	goto c
d:
	if !(u(r) < 2146435072) {
		c = base.F64_sub(b, b)
		goto a
	}
	A = Fn11984(m, b, g)
	a = m.M
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	l = *D(p.Add(a, u(g)))
	switch A & 3 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	H = Fn11982(m, l, k)
	a = m.M
	c = H
	goto a
i:
	L = Fn11985(m, l, k, 1)
	a = m.M
	c = L
	goto a
h:
	K = Fn11982(m, l, k)
	a = m.M
	c = base.F64_neg(K)
	goto a
g:
	J = Fn11985(m, l, k, 1)
	a = m.M
	c = base.F64_neg(J)
	goto a
e:
	if !(u(s) < 2146435072) {
		e = base.F64_sub(b, b)
		goto b
	}
	C = Fn11984(m, b, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch C & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	P = Fn11985(m, o, n, 1)
	a = m.M
	e = P
	goto b
l:
	S = Fn11982(m, o, n)
	a = m.M
	e = base.F64_neg(S)
	goto b
k:
	R = Fn11985(m, o, n, 1)
	a = m.M
	e = base.F64_neg(R)
	goto b
j:
	Q = Fn11982(m, o, n)
	a = m.M
	e = Q
	goto b
f:
	return
}
func Fn40063(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e j
	var f, g, k, l, o, n, c i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = d
	*J(p.Add(a, v(u(l0))+24)) = d
	f = -1
	*I(p.Add(a, v(u(l0))+12)) = f
	e = -1
	*J(p.Add(a, v(u(l0))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = d
	*J(p.Add(a, v(u(l0))+48)) = d
	g = 10841320
	*I(p.Add(a, v(u(l0))+16)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = 0
	*J(p.Add(a, v(u(l0))+64)) = e
	*I(p.Add(a, v(u(l0))+40)) = g
	k = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 2))) = h(k)
	*I(p.Add(a, v(u(l0))+84)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 1))) = b(k)
	l = 16
	o = m.G0
	n = 32
	c = o - n
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+l)
	a = m.M
	m.G0 = c + n
	*I(p.Add(a, u(l0))) = 0
	return l0
}
func Fn40298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, n, o, q, c, r, s, F, G, f, g, h, H, K, L, N j
	var w, x j
	var O, b, y, z, k, l, A, P, e, B i
	var Q, R, C, S, T, E d
	t = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if y != z {
		n = t
		k = y
		o = 0
		for {
			l = k + 24
			if l == z {
				w = n
				x = o
				break
			}
			A = b + 16
			Q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
			R = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
			C = base.F64_sub(Q, R)
			S = *D(p.Add(a, v(u(k))+8))
			T = *D(p.Add(a, v(u(l))+8))
			E = base.F64_sub(S, T)
			P = m.G0
			e = P - 16
			m.G0 = e
			q = base.I64_reinterpret_f64(base.F64_sqrt(base.F64_add(base.F64_mul(C, C), base.F64_add(base.F64_mul(E, E), d(0)))))
			c = q & 4503599627370495
			r = j(v(q)>>52) & 2047
			if r == 0 {
				if base.B2i32(c == 0) == 0 {
					B = base.I32_wrap_i64(base.I64_clz(c))
					Fn9606(m, e, c, 0, B+49)
					a = m.M
					F = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
					G = *J(p.Add(a, u(e)))
					f = G
					g = base.I64_extend_i32_u(15372 - B)
					h = F ^ 281474976710656
				} else {
					s = 0
					f = s
					g = s
					h = s
				}
			} else {
				if r == 2047 {
					f = c << 60
					g = 32767
					h = j(v(c) >> 4)
				} else {
					f = c << 60
					g = r + 15360
					h = j(v(c) >> 4)
				}
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = g<<48 | q&j(-9223372036854775807-1) | h
			m.G0 = e + 16
			H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			Fn9591(m, b, n, o, H, K)
			a = m.M
			L = *J(p.Add(a, v(u(b))+8))
			N = *J(p.Add(a, u(b)))
			n = N
			k = l
			o = L
			continue
			break
		}
	} else {
		w = t
		x = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = x
	m.G0 = b + 32
	return
}
func Fn41619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, c, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = -4294967296
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == h {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = k
	o = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = o
	Fn30802(m, c, l1, l2, l3, b, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = d
	c = c + 44
	d = d + 1
	goto a
b:
	Fn30801(m, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn41708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, c, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = -4294967296
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == h {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = k
	o = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = o
	Fn32839(m, c, l1, l2, l3, b, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = d
	c = c + 44
	d = d + 1
	goto a
b:
	Fn32838(m, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn41795(m *base.Module, l0 float64) float64 {
	c := m.M
	var a, F, q, r, G, b, t, H, f, I, K, L, l, N, O, w d
	var P, Q, R, x, e, S, T, af, ag, ah, U, V, W, ai, aj, n d
	var y, ak, al, am, an, ao, X, ap, Y, g, aq, Z, aa d
	var z, A, B, C, ar, ab j
	var s, ac, E, h, o, ad, as, ae i
	_ = as
	a = base.F64_abs(l0)
	z = base.I64_reinterpret_f64(a)
	if 4604418530035630079 < v(z) {
		goto h
	}
	if v(z) < 4490088828488384512 {
		aa = d(1)
		goto e
	}
	A = base.I64_reinterpret_f64(a)
	s = base.I32_wrap_i64(j(v(A)>>32)) & 2147483647
	if u(s) < 1078159482 {
		goto i
	}
	if base.F64_ne(a, a) != 0 {
		x = a
		goto c
	}
	if 0 <= A {
		goto j
	}
	e = d(-1)
a:
	S = d(1)
	T = base.F64_add(e, S)
	return base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(T, T)), S)
e:
	return aa
h:
	if 4649454526309335039 < v(z) {
		goto k
	}
	B = base.I64_reinterpret_f64(a)
	o = base.I32_wrap_i64(j(v(B)>>52)) & 2047
	if 63 <= u(o+-969) {
		goto l
	}
	ad = o
m:
	as = 0
	ah = *D(p.Add(c, base.MemoryEA(m, 0, 9729384, 8)))
	U = *D(p.Add(c, base.MemoryEA(m, 0, 9729392, 8)))
	V = base.F64_add(base.F64_mul(a, ah), U)
	W = base.F64_sub(V, U)
	ai = *D(p.Add(c, base.MemoryEA(m, 0, 9729408, 8)))
	aj = *D(p.Add(c, k[18]))
	n = base.F64_add(base.F64_mul(W, ai), base.F64_add(base.F64_mul(W, aj), a))
	y = base.F64_mul(n, n)
	ak = *D(p.Add(c, base.MemoryEA(m, 0, 9729440, 8)))
	al = *D(p.Add(c, k[19]))
	am = *D(p.Add(c, k[20]))
	an = *D(p.Add(c, k[21]))
	C = base.I64_reinterpret_f64(V)
	ae = base.I32_wrap_i64(C) << 4 & 2032
	ao = *D(p.Add(c, base.MemoryEA(m, v(u(ae)), 9729496, 8)))
	X = base.F64_add(base.F64_mul(base.F64_mul(y, y), base.F64_add(base.F64_mul(n, ak), al)), base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(n, am), an)), base.F64_add(ao, n)))
	ar = *J(p.Add(c, base.MemoryEA(m, v(u(ae+i(k[22]))), 0, 8)))
	ab = ar + C<<45
	if ad != 0 {
		goto n
	}
	ap = Fn11977(m, X, ab, C)
	c = m.M
	g = ap
b:
	return base.F64_mul(base.F64_add(g, base.F64_div(d(1), g)), d(0.5))
c:
	e = x
	goto a
f:
	H = base.F64_mul(b, d(0.5))
	f = base.F64_mul(b, H)
	I = base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-2.0109921818362437e-07)), d(4.008217827329362e-06))), d(-7.93650757867488e-05))), d(0.0015873015872548146))), d(-0.03333333333333313))), d(1))
	K = base.F64_sub(d(3), base.F64_mul(I, H))
	L = base.F64_mul(f, base.F64_div(base.F64_sub(I, K), base.F64_sub(d(6), base.F64_mul(b, K))))
	if h != 0 {
		goto o
	}
	e = base.F64_sub(b, base.F64_sub(base.F64_mul(b, L), f))
	goto a
p:
	if u(s) < 1016070144 {
		x = a
		goto c
	}
	b = a
	h = 0
	t = d(0)
	goto f
d:
	G = base.F64_sub(q, r)
	b = G
	h = E
	t = base.F64_sub(base.F64_sub(q, G), r)
	goto f
g:
	ac = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, d(1.4426950408889634)), base.F64_copysign(d(0.5), a)))
	F = base.F64_convert_i32_s(ac)
	E = ac
	q = base.F64_add(a, base.F64_mul(F, d(-0.6931471803691238)))
	r = base.F64_mul(F, d(1.9082149292705877e-10))
	goto d
i:
	if u(s) < 1071001155 {
		goto p
	}
	if 1072734897 < u(s) {
		goto g
	}
	if A < 0 {
		goto q
	}
	E = 1
	q = base.F64_add(a, d(-0.6931471803691238))
	r = d(1.9082149292705877e-10)
	goto d
j:
	if base.F64_gt(a, d(709.782712893384)) == 0 {
		goto g
	}
	e = base.F64_mul(a, d(8.98846567431158e+307))
	goto a
q:
	E = -1
	q = base.F64_add(a, d(0.6931471803691238))
	r = d(-1.9082149292705877e-10)
	goto d
o:
	l = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(L, t)), t), f)
	switch h + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	O = base.F64_reinterpret_i64(base.I64_extend_i32_u(h+1023) << 52)
	if u(h) < 57 {
		goto t
	}
	w = base.F64_add(base.F64_sub(b, l), d(1))
	if h == 1024 {
		goto u
	}
	P = base.F64_mul(w, O)
v:
	e = base.F64_add(P, d(-1))
	goto a
s:
	if base.F64_lt(b, d(-0.25)) == 0 {
		goto w
	}
	e = base.F64_mul(base.F64_sub(l, base.F64_add(b, d(0.5))), d(-2))
	goto a
r:
	e = base.F64_add(base.F64_mul(base.F64_sub(b, l), d(0.5)), d(-0.5))
	goto a
w:
	N = base.F64_sub(b, l)
	e = base.F64_add(base.F64_add(N, N), d(1))
	goto a
t:
	Q = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-h) << 52)
	if 19 < u(h) {
		goto x
	}
	R = base.F64_add(base.F64_sub(d(1), Q), base.F64_sub(b, l))
y:
	x = base.F64_mul(R, O)
	goto c
u:
	P = base.F64_mul(base.F64_add(w, w), d(8.98846567431158e+307))
	goto v
x:
	R = base.F64_add(base.F64_sub(b, base.F64_add(l, Q)), d(1))
	goto y
k:
	aq = Fn11976(m, base.F64_add(a, d(-1416.0996898839683)))
	c = m.M
	Z = d(2.247116418577895e+307)
	aa = base.F64_mul(base.F64_mul(aq, Z), Z)
	goto e
l:
	if !(969 <= u(o)) {
		g = d(1)
		goto b
	}
	if u(o) < 1033 {
		ad = 0
		goto m
	}
	if B == -4503599627370496 {
		g = d(0)
		goto b
	}
	if o == 2047 {
		g = base.F64_add(a, d(1))
		goto b
	}
	if !(-1 < B) {
		af = Fn9792(m, 0)
		c = m.M
		g = af
		goto b
	}
	ag = Fn9791(m, 0)
	c = m.M
	g = ag
	goto b
n:
	Y = base.F64_reinterpret_i64(ab)
	g = base.F64_add(base.F64_mul(Y, X), Y)
	goto b
}
func Fn41966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, e, l, n, f, o, g, q, r, s, t, h, b i
	var w j
	_ = q
	k = m.G0
	base.MemoryCopy(m, l0, l1, i(216))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = 0
	c = l0 + 216
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	l = base.I32_div_s(e-d, i(12))
	Fn22263(m, c, d, e, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 228
	base.MemoryCopy(m, l0+f, l1+f, i(44))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 272, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4))) = o
	g = 276
	q = Fn29655(m, l0+g, l1+g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return l0
a:
	return 0
b:
	s = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	t = m.G0
	h = 16
	b = t - h
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	Fn14656(m, b+12)
	a = m.M
	m.G0 = b + h
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn42449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, f, a, e, g d
	c = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	a = base.F64_mul(f, f)
	e = base.F64_mul(c, c)
	*D(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-0.0547009)), base.F64_add(base.F64_mul(e, d(-0.0143059)), d(-0.119161)))), d(0.975534)))
	g = *D(p.Add(b, u(l3)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(g, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(-0.0491032)), d(0.0998909))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.000199025)), base.F64_add(base.F64_mul(a, d(-0.02855)), d(0.0802894)))), d(1.00384))))
	return
}
func Fn42583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, e, a, c, g d
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	a = base.F64_mul(e, e)
	c = base.F64_mul(a, a)
	*D(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(f, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(base.F64_mul(a, c), base.F64_add(base.F64_mul(a, d(-0.001529)), d(0.003971))), d(-0.013791))), d(-0.131979))), d(0.8707)))
	g = *D(p.Add(b, u(l3)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(g, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-0.005916)), base.F64_add(base.F64_mul(a, d(0.028874)), d(-0.044475)))), d(0.015085))), d(1.007226)))
	return
}
func Fn43210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, c, d, h, k, l, n i
	var o j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l4
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = -4294967296
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = g
	d = 1
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == h {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = k
	o = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = o
	Fn39636(m, c, l1, l2, l3, b, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = d
	c = c + 20
	d = d + 1
	goto a
b:
	Fn39637(m, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return
	}
c:
	return
}
func Fn43649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, c, o, q, f, r, s, t, g, j, d, w, x, l, y i
	var z, A, B, b i
	e = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(18379848), 4)))))
	if n == 1 {
		b = e
		goto a
	}
	c = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	q = *I(p.Add(a, v(u(l0))+v(k[23])))
	if q < c {
		goto b
	}
	f = l0 + 4604
c:
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+t*36)), 0, 4)))
	if g == r {
		b = c
		goto a
	}
	if l2 != 0 {
		goto d
	}
	j = 16
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+j)), 248, 4)))
	if d == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5188, 4))) = 0
	l = d + x
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 2))))
	z = y | 1
	*H(p.Add(a, v(u(l))+104)) = h(z)
f:
	A = Fn43739(m, 18376512, l0, 0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	b = A
a:
	return b
b:
	f = o
	goto c
d:
	j = 280
	goto e
g:
	return 0
}
func Fn43696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, d, s, h, t, w, j, k, e, l, n, f, g, x, c i
	var o, q, y, z, A i
	_, _, _, _ = w, x, z, A
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	*I(p.Add(a, v(u(b))+8)) = 7517
	*I(p.Add(a, v(u(b))+4)) = 513227
	d = l0 + 3344
	*I(p.Add(a, u(b))) = d
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s&15 != 0 {
		goto b
	}
	h = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if t == h {
		goto c
	}
b:
	w = Fn9547(m, d, 0)
	a = m.M
c:
	j = l0 + 3372
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k != 0 {
		goto d
	}
e:
	A = Fn9550(m, d)
	a = m.M
	m.G0 = b + 16
	return
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	l = l0 + 3376
	n = l
	f = k
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	x = base.B2i32(u(g) < u(e))
	if u(g) < u(e) {
		goto g
	}
	c = f
h:
	if u(g) < u(e) {
		goto i
	}
	o = 0
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 4)))
	if q != 0 {
		n = c
		f = q
		goto f
	}
	if c == l {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(e) < u(y) {
		goto a
	}
	z = Fn43832(m, j, c)
	a = m.M
	Fn9018(m, c, 20)
	a = m.M
a:
	goto e
g:
	c = n
	goto h
i:
	o = 4
	goto j
}
func Fn43989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, d, a, g, e, h, j, k i
	f = m.G0
	d = f - 16
	m.G0 = d
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	a = Fn52576(m, l0, d+12, l2)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	e = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 4))) = e
	*I(p.Add(c, v(u(a))+140)) = a + 88
	*I(p.Add(c, v(u(a))+136)) = a + 40
	*I(p.Add(c, v(u(a))+128)) = e
	*J(p.Add(c, v(u(a))+120)) = 0
	*I(p.Add(c, v(u(a))+108)) = e
	h = 1
	*B(p.Add(c, v(u(a))+104)) = b(h)
	*I(p.Add(c, v(u(a))+100)) = e
	*I(p.Add(c, v(u(a))+96)) = 11011056
	*I(p.Add(c, u(a))) = 11011024
	j = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	k = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+112)) = j & k
	m.G0 = d + 16
	return a
}
func Fn44067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, d, e, g, h, j i
	a = Fn52585(m, l0, l1, l2)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 240, 4))) = d
	*I(p.Add(c, v(u(a))+208)) = d
	*J(p.Add(c, v(u(a))+200)) = 0
	*I(p.Add(c, v(u(a))+188)) = d
	e = 1
	*B(p.Add(c, v(u(a))+184)) = b(e)
	*I(p.Add(c, v(u(a))+180)) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 308, 4))) = d
	*I(p.Add(c, v(u(a))+176)) = 11001316
	*I(p.Add(c, u(a))) = 11001272
	*I(p.Add(c, v(u(a))+220)) = a + 88
	*I(p.Add(c, v(u(a))+216)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+192)) = g & h
	j = i(*B(p.Add(c, v(u(a))+82)))
	if j != e {
	} else {
		*I(p.Add(c, v(u(a))+56)) = 15
	}
	return a
}
func Fn44344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, y, d, z, o, k, q, A, r, e, c, f, s, C, D, g i
	var E, h, F, t, G, w, x, l i
	_ = E
	n = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < n {
		k = z
	} else {
		k = o
	}
	if 32 < u(k) {
		l = n
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = k
		q = 12
		A = m.G0
		r = A - 16
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 4)))
		c = i(u((32-base.I32_clz(e))*575) >> (uint(q) % 32))
		f = c + 1
		s = -1
		C = i(j(e<<(uint(f)%32)) | j(i(j(s<<(uint(c)%32))^j(s))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(C)
		if u(e) < 128 {
		} else {
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = j(v(base.I64_extend_i32_u(e)) >> (uint(base.I64_extend_i32_u(7-c)) % 64))
			if c == 0 {
			} else {
				base.MemoryCopy(m, l0+1, r+8, c)
			}
		}
		D = *I(p.Add(a, v(u(l1))+4))
		g = i(*S(p.Add(a, v(u(l1))+11)))
		E = base.B2i32(g < 0)
		if g < 0 {
			h = D
		} else {
			h = g
		}
		if h == 0 {
			l = f
		} else {
			if h == 0 {
			} else {
				F = *I(p.Add(a, u(l1)))
				if g < 0 {
					t = F
				} else {
					t = l1
				}
				base.MemoryCopy(m, l0+f, t, h)
			}
			G = *I(p.Add(a, v(u(l1))+4))
			w = i(*S(p.Add(a, v(u(l1))+11)))
			if w < 0 {
				x = G
			} else {
				x = w
			}
			l = x + f
		}
	}
	m.G0 = d + 16
	return l
}
func Fn44571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, b, l, n, o, e, q, r, f, d, s, t, w i
	var g, x i
	h = m.G0
	c = h - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	b = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 512, 4)))
	if n == l2+516 {
		d = b
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if o&2 != 0 {
		d = b
		goto b
	}
	e = Fn44815(m, l2, b, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9471(m, b, e)
	a = m.M
	if r != 0 {
		goto c
	}
	f = b
d:
	d = f
b:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if s&2 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
e:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	g = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = g
		m.G0 = c + 16
		return g
	}
a:
	return 0
c:
	f = e
	goto d
}
func Fn44904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, l, c, g, h i
	var d, f, n, o, q j
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, u(l0))) = l2
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = d
	*J(p.Add(a, v(u(l0))+76)) = d
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(l0))+36)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+84)), 0, 1))) = b(e)
	if l2 == e {
	} else {
		*I(p.Add(a, v(u(l0))+28)) = 0
		l = m.G0
		c = l - 32
		g = c + 16
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = f
		h = c + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
		n = *J(p.Add(a, v(u(c))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = n
		o = *J(p.Add(a, u(g)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = o
		q = *J(p.Add(a, u(h)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = q
	}
	return l0
}
func Fn44945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, c, d, e, f, l, h, j, n, g, o, q, r, s, t i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = k + (b - c)
	if b == c {
		g = b
	} else {
		e = b
		f = d
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l
			h = 4
			j = e + h
			if j != c {
				e = j
				f = f + h
				continue
			}
			break
			break
		}
		n = *I(p.Add(a, u(l0)))
		g = n
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = g
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, v(u(l1))+8)) = o
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l1))+12)) = r
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = t
	return
}
func Fn45048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, e, f, o, q, g i
	var r, s, c, h, k, l, n, t j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = r - s
	c = *J(p.Add(a, v(u(b))+272))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if h < c {
		goto b
	}
	k = h
c:
	l = *J(p.Add(a, v(u(l0))+8))
	if l < c {
		goto d
	}
	n = 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = n
	d = *I(p.Add(a, v(u(l1))+1024))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = e + -36
	if 15 < u(f) {
		goto f
	}
	if i(1)<<(uint(f)%32)&33295 != 0 {
		goto a
	}
f:
	if e != 3 {
		g = 0
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 138, 1))))
	g = q & 1
g:
	if l2 != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
a:
	t = *J(p.Add(a, v(u(b))+280))
	*J(p.Add(a, v(u(l0))+32)) = t
h:
	return
b:
	k = c
	goto c
d:
	n = k - l
	goto e
}
func Fn45312(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q, r, s i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))))
	if c != 1 {
		goto a
	}
	d = i(*B(p.Add(a, v(u(l0))+44)))
	if d&1 != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+40))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < h {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+24))
	k = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, j, k&2147483647)
	a = m.M
c:
	l = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, n, o&2147483647)
	a = m.M
d:
	q = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
e:
	return l0
b:
	return 0
}
func Fn45324(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l, n, o, q, r, s i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))))
	if c != 1 {
		goto a
	}
	d = i(*B(p.Add(a, v(u(l0))+44)))
	if d&1 != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+40))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < h {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+24))
	k = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, j, k&2147483647)
	a = m.M
c:
	l = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, n, o&2147483647)
	a = m.M
d:
	q = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
e:
	return
b:
	return
}
func Fn45482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32) int32 {
	a := m.M
	var j, b, d, e, k, l, n, g, o, q, r, s, t, h, c i
	j = m.G0
	b = j - 16
	m.G0 = b
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+i(u(l1)>>3))), 0, 1))))
	if i(u(l)>>(uint(l1&7)%32))&d != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(e))+4))
	g = n + l1*20
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if o == 0 {
		goto c
	}
	q = Fn11009(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	s = Fn9425(m, q, 359404, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 1 {
		goto d
	}
	h = 2
e:
	c = h
a:
	m.G0 = b + 16
	return c
c:
	if base.F32_ne(l3, f(0)) != 0 {
		goto f
	}
	c = 2
	goto a
b:
	return 0
d:
	h = 0
	goto e
f:
	*F(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l3
	c = 0
	goto a
}
func Fn45497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, n, o, g, q, h, j, r, s, t, w, e, c, x, y i
	var z, A, k, l i
	_ = z
	f = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 476, 4)))
	g = m.T0[o].(func(*base.Module, i, i) i)(m, d, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = h
	if g != 0 {
		goto b
	}
	j = 2
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = j
	if g != 0 {
		k = 0
		l = f
		goto d
	}
	r = *I(p.Add(a, v(u(l2))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	t = Fn14704(m, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = e
	*I(p.Add(a, v(u(c))+260)) = e
	*I(p.Add(a, v(u(c))+220)) = e
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 480, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = base.B2i32(t != 137)
	l = e
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(k)
	*B(p.Add(a, u(l0))) = b(l)
	return
a:
	return
b:
	j = h
	goto c
}
func Fn45676(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, t, b, w, x, y, z, g, A, d, h, B, e i
	var l, n, o, C, D, q, E, F, f, r, s, G, H, K j
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12912, 4)))
	if w == c {
		e = c
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12960, 4)))
		if x != 0 {
			e = c
		} else {
			y = 0
			z = *I(p.Add(a, base.MemoryEA(m, 0, 17708156, 4)))
			if z == y {
				e = c
			} else {
				g = 0
				A = m.G0
				d = A - 16
				m.G0 = d
				h = Fn9115(m, g, 1, d+8)
				a = m.M
				if h == g {
					*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
					l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
					n = 1000000000
					o = base.I64_div_u_s(l, n)
					*J(p.Add(a, u(b))) = o
					C = l - o*n
					*U(p.Add(a, v(u(b))+8)) = u(C)
				} else {
					B = m.G1
					*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = h
				}
				m.G0 = d + 16
				D = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
				q = 100
				E = base.I64_div_u_s(D, q)
				F = *J(p.Add(a, u(b)))
				f = 10000000
				r = E + F*f
				s = base.I64_div_u_s(r, f)
				G = j(*I(p.Add(a, v(u(l0))+v(k[24]))))
				H = *J(p.Add(a, v(u(l0))+v(k[25])))
				K = j(*U(p.Add(a, k[26])))
				e = base.B2i32(v(K*1000000) <= v((r-s*f)*q-G+(s-H)*1000000000))
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn45852(m *base.Module, l0 int32, l1 int32) int32 {
	var q u
	a := m.M
	var e, r, s, t, w, x, y, z, j, A, C, D, l, d, c, E i
	var n, f, o, g, F, G, H, J, K, L, h i
	_, _ = G, L
	e = 0
	if l0 == e {
		h = e
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1496, 1))))
	if s != 1 {
		h = e
		goto a
	}
	t = Fn23808(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9692, 4)))
	if x&-5 == 0 {
		goto b
	}
	y = Fn9471(m, l0+1516, 230721)
	a = m.M
	if y != 0 {
		goto b
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1500), 4)))))
	if z != 0 {
		goto e
	}
b:
	j = 1
	A = Fn45820(m, l0, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	return base.B2i32(A != 0)
a:
	return h
e:
	D = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(D)
	d = l + 4
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = 0
	f = c & 2147483647
	if f == 1 {
		goto g
	}
	o = c + -1
h:
	if f == 2147483647 {
		goto i
	}
	g = o
j:
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != F {
		goto f
	}
	if g != 0 {
		goto d
	}
	if E != 0 {
		goto k
	}
	if -1 < c {
		goto d
	}
k:
	G = Fn9368(m, d, f)
	a = m.M
d:
	Fn45561(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		J = 0
		K = *I(p.Add(a, k[27]))
		L = Fn9559(m, K+4, J)
		a = m.M
		h = -1
		goto a
	}
c:
	return 0
g:
	o = n
	goto h
i:
	g = n
	goto j
}
func Fn45882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, h, c, l, e, q, r, n, s, f, t, w, o, x, y i
	var z, A, b, B, C, D, E i
	var F, G j
	_, _, _ = B, D, E
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14180, 4)))
	if g == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14904, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1184, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 14904, 4)))
		if h != l {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8560, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			r = *I(p.Add(a, v(u(e))+4))
			if r < 0 {
				n = q
			} else {
				n = e + 8
			}
			s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16088, 4)))
			F = *J(p.Add(a, base.MemoryEA(m, v(u(n+s*136)), 120, 8)))
			f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8560, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			w = *I(p.Add(a, v(u(f))+4))
			if w < 0 {
				o = t
			} else {
				o = f + 8
			}
			x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16088, 4)))
			G = *J(p.Add(a, base.MemoryEA(m, v(u(o+x*136)), 120, 8)))
			if F <= G {
			} else {
				y = 1
				base.AtomicStore32_8(m, c, i(16104), y)
				z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
				A = *I(p.Add(a, v(u(c))+v(k[28])))
				b = *I(p.Add(a, base.MemoryEA(m, v(u(z+A*56)), 4, 4)))
				B = Fn9546(m, b)
				a = m.M
				C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
				if C != 0 {
				} else {
					*I(p.Add(a, v(u(b))+80)) = 2
					D = Fn9517(m, b+28)
					a = m.M
				}
				E = Fn9550(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn46323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, a, f, d, g, h, k, l, n, o, q i
	var r j
	_, _ = k, o
	e = m.G0
	a = e - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 60, 4))) = 0
	*I(p.Add(c, v(u(a))+12)) = l0
	base.MemoryFill(m, a+16, i(0), i(40))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(c, v(u(a))+56)) = f
	*I(p.Add(c, v(u(l0))+184)) = a + 12
	d = Fn47054(m, l0, l1, a+60)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
	n = *I(p.Add(c, v(u(a))+60))
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(n != 0))
c:
	o = Fn46843(m, a+12)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = a + 64
	return d
b:
	h = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn46843(m, a+12)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn46584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, l, f, g, d, n, o, q, r, s, t, h, e, w, x i
	var y, z j
	k = m.G0
	c = Fn9012(m, 40)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	g = c + 16
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if n < f {
		goto b
	}
	y = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = y
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = o
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = 0
	return
a:
	return
b:
	q = *I(p.Add(a, u(d)))
	r = *I(p.Add(a, v(u(d))+4))
	Fn16351(m, g, q, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	h = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = h
	if e == h {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if w != 1 {
		goto e
	}
	Fn46582(m, e+16)
	a = m.M
e:
	Fn9018(m, e, 40)
	a = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn46722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n, o, q, r, s i
	var t, w j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if e < 0 {
		goto a
	}
	c = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = f
	t = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = t
b:
	Fn46723(m, l0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < r {
		goto d
	}
	s = *I(p.Add(a, u(b)))
	Fn9058(m, s)
	a = m.M
d:
	m.G0 = b + 16
	return
a:
	g = *I(p.Add(a, u(l2)))
	h = *I(p.Add(a, v(u(l2))+4))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
e:
	return
c:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto f
	}
	q = *I(p.Add(a, u(b)))
	Fn9058(m, q)
	a = m.M
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto e
}
func Fn47114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, c, g, d, h, k, l, n, o, q i
	var r j
	_, _ = l, o
	e = m.G0
	a = e - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	base.MemoryFill(m, a+20, i(0), i(40))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = f
	*I(p.Add(b, v(u(l0))+184)) = a + 16
	c = Fn46957(m, l0, l1, l2, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	d = *I(p.Add(b, v(u(a))+12))
	if d == 0 {
		goto b
	}
	Fn46960(m, l0, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	o = Fn46843(m, a+16)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	m.G0 = a + 64
	return c
a:
	k = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	l = Fn46843(m, a+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn48553(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o, q j
	d = m.G0
	b = Fn9013(m, 32, 9685386)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = 128849018882
	*J(p.Add(a, v(u(b))+4)) = 12884901897
	*I(p.Add(a, u(b))) = 11028192
	c = b + 20
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if f < 0 {
		goto c
	}
	o = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = g
	return b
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
		goto b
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
func Fn49440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, h, j, k, l, n, d, o, q, r, s, t i
	_, _ = f, s
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn46689(m, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k + -1
	Fn48765(m, l2, b+12, 34232, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 16
	Fn48765(m, l2, l0+d, 265285, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn48764(m, l2, l0+20, 403907, 22)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = r + -8
	s = Fn48911(m, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn49474(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn46157(m, l0+100, l1, q, c)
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
func Fn49849(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn46159(m, l0+172, l1, q, c)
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
func Fn49994(m *base.Module, l0 int32) int32 {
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
	*I(p.Add(a, v(u(b))+4)) = 11075864
	*I(p.Add(a, u(b))) = 11075764
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	k = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = (h-k)>>2 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	Fn46086(m, l0+100, c+12)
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
func Fn50137(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, c, a, k, l, d, n, e i
	var f j
	g = m.G0
	c = g - 16
	m.G0 = c
	a = Fn52206(m, 36, 16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = f
	d = 0
	*H(p.Add(b, v(u(a))+8)) = h(d)
	*I(p.Add(b, v(u(a))+4)) = 11077776
	*I(p.Add(b, u(a))) = 11077636
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))) = l0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 8))) = f
	*I(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 4))) = d
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a
	Fn46105(m, l0+172, c+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = c + 16
	if a != 0 {
		goto d
	}
	e = 0
e:
	return e
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	e = a + 4
	goto e
}
func Fn50239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, d, e, o, q, r, f, s, t, c, w i
	var x, g, y, z, A, C i
	_, _ = j, l
	h = m.G0
	b = h - 16
	m.G0 = b
	j = Fn48776(m, l0+8, l2, 125390)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn48776(m, l0+40, l2, 537621)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = 34222
	e = 1
	o = Fn17637(m, l2, d)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	r = *I(p.Add(a, u(l2)))
	if o == q+r*48 {
		c = e
		goto b
	}
	f = Fn25611(m, l2, d)
	a = m.M
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 22, 1))))
	if s&64 == 0 {
		c = e
		goto b
	}
	t = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = t
	c = 0
b:
	if c != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	x = *I(p.Add(a, v(u(l1))+116))
	if x < 0 {
		goto d
	}
	g = l1 + 120
e:
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+y<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = z
c:
	A = Fn49856(m, l1, l0+80, l2, 358378)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 16
		return A
	}
a:
	return 0
d:
	g = w
	goto e
}
func Fn51165(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var e, b i
	var h, f, k, l, c d
	var g j
	e = 0
	if l0 < e {
		goto c
	}
	if 308 < u(l0) {
		b = e
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0<<3)), 11090624, 8)))
	c = base.F64_mul(h, base.F64_convert_i64_u(l2))
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	b = 1
a:
	return b
c:
	if 4294966988 < u(l0) {
		goto d
	}
	g = base.I64_rem_u_s(l2, j(10))
	f = base.F64_div(base.F64_add(base.F64_convert_i64_u(g), base.F64_convert_i64_u(l2-g)), d(1e+307))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = f
	if u(l0) < 4294966682 {
		b = 0
		goto a
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u((-307-l0)<<3)), 11090624, 8)))
	c = base.F64_div(f, k)
	goto b
d:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(11090624-l0<<3)), 0, 8)))
	c = base.F64_div(base.F64_convert_i64_u(l2), l)
	goto b
}
func Fn51545(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn46165(m, l0+136, l1, q, c)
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
func Fn52043(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var r, s, c, d, e, g, t, w, x, y, z, A, h, B, j, S i
	var C, D, E, F, G, H, J, K, T, L, V, l, W, n, N, O i
	var P, X, o, Q, Y, R, b, q i
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4)))))
	s = r & 65535
	if s == 0 {
		goto c
	}
	c = r
	d = s
d:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	e = 16
	g = 5
e:
	t = g + -1
	w = e + -4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[29]))), 0, 4)))
	if u(d) < u(x) {
		e = w
		g = t
		goto e
	}
	y = d - x
	z = l0 + w
	if g+-2 < 1 {
		J = z
		K = y
		goto f
	}
	A = z
	h = y
	B = t
	j = e + 11140556
g:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	S = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	if C == S {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	E = base.I32_div_u_s(h, D)
	F = h - E*D
	G = C + E<<2
	H = B + -1
	if 1 < H {
		A = G
		h = F
		B = H
		j = j + -4
		goto g
	}
	J = G
	K = F
f:
	T = 0
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J, i(0), 4)))))
	if L == T {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = L + V*K
h:
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(28), 4)))))
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(c), base.Ui32(c&-65536+W+65536)))
	if n == c {
		R = d
		b = l
		goto i
	}
	N = n & 65535
	if N != 0 {
		c = n
		d = N
		goto d
	}
c:
	O = 0
	P = 1
	X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(36), 4))), base.Ui32(P)))
	o = X + P
	if 65535 < u(o) {
		q = O
		goto b
	}
	Q = Fn52052(m, l0, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	if Q == 0 {
		q = O
		goto b
	}
	R = o
	b = Q
i:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(28), 4))), u(R))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	q = b
b:
	return q
a:
	l = 0
	goto h
j:
	return 0
}
func Fn52148(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, j, k, l, n, g, d, o, q, r, s, h, c i
	b = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e == b {
		c = b
		goto a
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if f == 0 {
		c = b
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11140928, 1))))
	if j&1 == 0 {
		c = b
		goto a
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 11140928, 1))))
	if k&2 == 0 {
		c = b
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11140928, 1))))
	if n&4 == 0 {
		c = b
		goto a
	}
	g = 856382
	d = 11140840
b:
	o = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, 15078284, g, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		c = b
		goto a
	}
	g = h
	d = d + 4
	goto b
a:
	return c
d:
	c = 1
	goto a
c:
	return 0
}
func Fn52202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, y, z, A, f, d, C, n, D, g, h, j, o, q i
	var E, F, G, H, e, r, J, s, K, t, L, l i
	_ = F
	w = m.G0
	c = w - 144
	m.G0 = c
	x = Fn9213(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		l = l1
		goto b
	}
	z = m.G1
	A = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+496)), 0, 4))) = f
	if l2&24 != 0 {
		goto e
	}
	l = 0
b:
	m.G0 = c + 144
	return l
a:
	return 0
e:
	d = c + 16
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(C)
	n = f + -120
	if 89 < u(n) {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11141184, 4)))
	g = d
	h = D
	j = 127
g:
	if j == 0 {
		goto h
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		h = h + q
		j = j + -1
		goto g
	}
c:
	G = i(*B(p.Add(a, u(d))))
	if G == 0 {
		goto i
	}
	H = Fn9471(m, d, 276951)
	a = m.M
	if H != 0 {
		goto d
	}
i:
	e = 0
j:
	r = d + e
	if 127 == e {
		goto k
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(J)
	s = e + 1
	if s != 14 {
		e = s
		goto j
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = l0
	t = 0
	Fn52178(m, 13, t, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = t
	goto b
f:
	F = Fn9475(m, f, d, 128)
	a = m.M
	goto c
h:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(E)
	goto c
k:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(K)
	goto d
}
func Fn52514(m *base.Module, l0 int32) int32 {
	var l u
	a := m.M
	var g, n, o, q, r, s, e, f, t, c, w, x, y, z, A i
	var h, b, d j
	_ = y
	g = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 161)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = 1
	if l0 == 0 {
		c = e
		goto a
	}
	f = Fn52536(m, l0)
	a = m.M
	if f == 0 {
		c = e
		goto a
	}
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(8), 8)))))
	if h == 0 {
		c = e
		goto a
	}
	b = h
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	d = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, f, i(8), 8))), base.Ui64(b), base.Ui64(b+-1)))
	t = base.B2i32(d == b)
	if d == b {
		goto e
	}
	if d != 0 {
		b = d
		goto d
	}
e:
	c = t ^ 1
a:
	if q != 0 {
		goto f
	}
	w = *I(p.Add(a, k[31]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
f:
	return c
c:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
g:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52516(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s i
	_ = q
	b = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 202)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	h = Fn52545(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	n = *I(p.Add(a, k[31]))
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
func Fn52711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, k, A, B, f, d, e, l, b, C, n, o, q, r, s i
	var t, g, D, w, x, j, y, E, F, G, J i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = Fn52712(m, l1, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	f = z
	d = B + 4
	e = c
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if u(e) < u(l) {
		goto e
	}
	b = l
f:
	if b == 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	base.MemoryCopy(m, C, f, b)
g:
	n = e - b
	if n != 0 {
		f = f + b
		d = d + 12
		e = n
		goto d
	}
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if o != -1 {
		y = o
		goto h
	}
	q = 0
	r = *I(p.Add(a, v(u(l1))+8))
	s = *I(p.Add(a, v(u(l1))+12))
	if r == s {
		j = q
		goto i
	}
	t = q
	g = r
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	w = D + t
	x = g + 12
	if x != s {
		t = w
		g = x
		goto j
	}
	j = w
i:
	*I(p.Add(a, v(u(l1))+16)) = j
	y = j
h:
	Fn24207(m, y+c, l1+4, l1+20)
	a = m.M
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	m.T0[F].(func(*base.Module, i))(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	J = 256
	*H(p.Add(a, v(u(l0))+4)) = h(J)
b:
	return k
a:
	return 0
e:
	b = e
	goto f
}
func Fn52717(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, k, b, z, l, n, c, o, q, r, s, d, t i
	var A, w, x, e, y i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f != -1 {
		o = f
	} else {
		g = 0
		h = *I(p.Add(a, v(u(l0))+8))
		j = *I(p.Add(a, v(u(l0))+12))
		if h == j {
			c = g
		} else {
			k = g
			b = h
			for {
				z = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
				l = z + k
				n = b + 12
				if n != j {
					k = l
					b = n
					continue
				}
				break
				break
			}
			c = l
		}
		*I(p.Add(a, v(u(l0))+16)) = c
		o = c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if q != -1 {
		y = q
	} else {
		r = *I(p.Add(a, v(u(l0))+24))
		s = *I(p.Add(a, v(u(l0))+28))
		if r != s {
			d = r
			t = 0
			for {
				A = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
				w = A + t
				x = d + 12
				if x != s {
					d = x
					t = w
					continue
				}
				break
				break
			}
			e = w
		} else {
			e = 0
		}
		*I(p.Add(a, v(u(l0))+32)) = e
		y = e
	}
	return y + o
}
func Fn52745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, j, k, l, n, c, o, q, r, s, t i
	_, _ = k, l
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn52746(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn52747(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if h != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	j = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, v(u(b))+8)) = j + 4
	if d == 0 {
		goto c
	}
	k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
c:
	l = Fn52748(m, l1, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+12))
	if c == 0 {
		goto b
	}
	o = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[r].(func(*base.Module, i))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn52998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j, k, l i
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if l0 == c {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = l4
	e = Fn9427(m, b+12, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e <= -1 {
		goto d
	}
	g = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(b))) = g
	Fn52877(m, l0, l1, l2, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, j)
	a = m.M
d:
	m.G0 = b + 16
	return
c:
	Fn58989(m, 205284, 518332, 24263)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 207020, 518332, 24262)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn53514(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, b, g, h, j, c, q, r, s, d, k, l, n, t, w i
	var x, e i
	_ = w
	f = 0
	o = m.G0
	b = o - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == h {
		e = f
		goto b
	}
	j = 0
	c = g
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = Fn53512(m, q, b+156)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r + j
	k = c + 4
	if k != h {
		j = d
		c = k
		goto c
	}
	l = *I(p.Add(a, v(u(b))+156))
	if l == 0 {
		e = d
		goto b
	}
	*I(p.Add(a, u(b))) = l
	n = Fn53515(m, b+4, 3, 13672, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150376
	w = Fn59015(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 160
	return e
a:
	return 0
}
func Fn53572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn53719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn53161(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn53809(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, l, n, o, e, q i
	var d j
	f = 0
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 14853745, 1))))
	base.AtomicStore32_8(m, f, i(14853744), h)
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516944, 4)))
	n = Fn53810(m, l, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, k[32])) = n
	e = 0
	d = 0
	*J(p.Add(a, k[33])) = d
	*J(p.Add(a, k[34])) = d
	*J(p.Add(a, k[35])) = d
	*B(p.Add(a, k[36])) = b(e)
	*I(p.Add(a, k[37])) = e
	Fn53123(m, 18406572, 1, 518928, 192)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn53810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn53811(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn53860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn53161(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn53864(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, C, k, D, l, d, E, n, f i
	var g, o, c, q, r, e, s, t, w, x, y, h, F, z, A j
	B = m.G0
	b = B - 48
	m.G0 = b
	Fn52871(m, b+24, l0+16, b+47)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	o = 0
	c = 32
	q = j(v(l1) >> (uint(c) % 64))
	r = j(v(g) >> (uint(c) % 64))
	e = 4294967295
	s = l1 & e
	t = g & e
	w = s * t
	x = j(v(w)>>(uint(c)%64)) + s*r
	y = x&e + q*t
	*J(p.Add(a, v(u(b))+8)) = o*g + o*l1 + q*r + j(v(x)>>(uint(c)%64)) + j(v(y)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = y<<(uint(c)%64) | w&e
	k = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *J(p.Add(a, v(u(b))+24))
	F = *J(p.Add(a, v(u(b))+8))
	z = l1 - h*F
	if v(z) < v(h) {
		goto c
	}
	A = h
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D+base.I32_wrap_i64(z-A)<<2)), 0, 4)))
	if l == 0 {
		f = k
		goto a
	}
	d = l
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if E == l2 {
		goto f
	}
	n = *I(p.Add(a, v(u(d))+8))
	if n != 0 {
		d = n
		goto e
	}
	f = k
a:
	m.G0 = b + 48
	return f
b:
	return 0
c:
	A = 0
	goto d
f:
	*I(p.Add(a, v(u(d))+12)) = l3
	f = 1
	goto a
}
func Fn54010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, o, q, r, c, d, e, s, t, w, f i
	var g i
	_ = j
	h = m.G0
	b = h - 224
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	j = Fn9423(m, b+16, 193, 50724, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14845328, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14845348, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	d = 97200
	if u(c) < u(d) {
		goto b
	}
	e = c
c:
	s = Fn46534(m, l0, 4, 534672, b+16, l, e, 1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		g = 35
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if w != 0 {
		goto e
	}
	f = 35
f:
	g = f
d:
	m.G0 = b + 224
	return g
a:
	return 0
b:
	e = c + d
	goto c
e:
	f = 10
	goto f
}
func Fn54218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, h, k, b, l, n, o, q, r, s, t, w i
	var x j
	_ = n
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 280, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 418937)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn27109(m, h, b, base.B2i32(e&256 == 0))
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
func Fn54278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, g, l, f, c, n, o, b, q i
	var h j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d&64 != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if k&12582912|d&1024 == 0 {
		goto b
	}
e:
	return 0
b:
	e = 1
	g = *I(p.Add(a, v(u(l0))+20))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 49, 1))))
	if l&e != 0 {
		b = e
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8)))
	if h == 0 {
		b = e
		goto a
	}
	f = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if c == f {
		goto f
	}
	if c == 0 {
		b = f
		goto a
	}
	if c&1 != 0 {
		b = f
		goto a
	}
	n = Fn54279(m, c, h, g+20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	b = n
a:
	return b
d:
	if d&1024 != 0 {
		goto e
	}
	goto b
f:
	Fn58989(m, 1453806, 340703, 81)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn54444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 24
	d = 65280
	e = 8
	if b<<(uint(c)%32)|b&d<<(uint(e)%32)|(i(u(b)>>(uint(e)%32))&d|i(u(b)>>(uint(c)%32))) != l1 {
		goto b
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))))
	g = 8
	h = (f<<(uint(g)%32) | i(u(f)>>(uint(g)%32))) & 65535
	if u(h) <= 37 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if !(u(j+-8) < u(h)) {
		return
	}
	Fn58989(m, 957642, 507366, 158)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009741, 507366, 157)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 440858, 507366, 156)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn54589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, s, t, d, g, h, b, j, k, l, c, n, o, q, w i
	var r i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	d = e
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 34, 4)))
	j = 24
	k = 65280
	l = 8
	if b<<(uint(j)%32)|b&k<<(uint(l)%32)|(i(u(b)>>(uint(l)%32))&k|i(u(b)>>(uint(j)%32))) != t {
		goto b
	}
	c = *I(p.Add(a, v(u(h))+4))
	n = 24
	o = 65280
	q = 8
	if c<<(uint(n)%32)|c&o<<(uint(q)%32)|(i(u(c)>>(uint(q)%32))&o|i(u(c)>>(uint(n)%32))) != s {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 1))))
	if w == 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	r = d + 4
	if r != f {
		d = r
		goto c
	}
	goto a
	goto a
}
func Fn54672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, j, f, k, l, d, n, o, q, r, s, t, e, w i
	g = m.G0
	c = g - 16
	m.G0 = c
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j != 0 {
		e = 0
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(f)
	k = Fn54684(m, l0, c+14, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = f
		goto b
	}
	d = i(*H(p.Add(a, v(u(c))+14)))
	*H(p.Add(a, v(u(c))+12)) = h(d)
	*I(p.Add(a, v(u(c))+8)) = 336
	if 337 <= u(d) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = d
	n = *I(p.Add(a, u(l1)))
	o = Fn54684(m, l0, n, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l1)))
	s = i(*H(p.Add(a, v(u(c))+14)))
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(t)
	e = o
b:
	m.G0 = c + 16
	return e
c:
	Fn54685(m, c+12, c+8)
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
}
func Fn54683(m *base.Module) {
	a := m.M
	var e, c, f, g, h, l, d, n, o, q, r, s, t, w, x i
	var y j
	e = m.G0
	c = e - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 308
	*I(p.Add(a, v(u(c))+8)) = 505635
	y = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = y
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, f, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18407908, 1))) = b(h)
	Fn53884(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn54674(m, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, k[38]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59022(m, o, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn59064(m, 18514636, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, k[38]))
	Fn59021(m, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 0
		*I(p.Add(a, k[38])) = x
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn54784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, o, q, r i
	var a, d, e, f, g, h, k, l, n, s j
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c == 0 {
		goto a
	}
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 28, 1))))
	if o != 6 {
		goto b
	}
	q = *I(p.Add(b, v(u(c))+12))
	a = *J(p.Add(b, base.MemoryEA(m, v(u(q)), 0, 8)))
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	n = a<<(uint(d)%64) | a&e<<(uint(f)%64) | (a&g<<(uint(h)%64) | a&k<<(uint(l)%64)) | (j(v(a)>>(uint(l)%64))&k | j(v(a)>>(uint(h)%64))&g | (j(v(a)>>(uint(f)%64))&e | j(v(a)>>(uint(d)%64))))
	s = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 280, 8)))
	if v(n) < v(s) {
		goto a
	}
	*J(p.Add(b, v(u(l1))+280)) = n + 1
a:
	return 1
b:
	Fn58989(m, 774251, 505868, 6171)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn54967(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o, q i
	var r j
	_, _, _ = e, g, o
	d = m.G0
	a = d - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11157380), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	r = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = r
	e = Fn52780(m, 18408712, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 23308, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	n = *I(p.Add(b, base.MemoryEA(m, 0, 18515244, 4)))
	*I(p.Add(b, k[39])) = n + 2
	o = Fn9255(m, 23309, l, 1024)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn55026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 104)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	g = Fn55028(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn55028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, f, h i
	var c, d j
	g = l1
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+96)) = e
	f = 32
	*I(p.Add(a, v(u(l0))+64)) = f
	c = 0
	*J(p.Add(a, v(u(l0))+56)) = c
	*I(p.Add(a, v(u(l0))+48)) = f
	*J(p.Add(a, v(u(l0))+40)) = c
	d = 9223372036854775807
	*J(p.Add(a, v(u(l0))+32)) = d
	*J(p.Add(a, v(u(l0))+24)) = d
	*J(p.Add(a, v(u(l0))+16)) = d
	*B(p.Add(a, v(u(l0))+8)) = b(g)
	*J(p.Add(a, u(l0))) = c
	*J(p.Add(a, v(u(l0))+72)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+85)), 0, 8))) = c
	Fn53123(m, l0+72, 50, 340505, 178)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return l0
}
func Fn55336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, l, n, o, q, e, r, s, d, t, w i
	var x i
	var y j
	_ = r
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, u(l0)))
	Fn55203(m, g, l1, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if c == 0 {
		goto b
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if y == 0 {
		e = c
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn55281(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+72))
	e = q
c:
	r = Fn55289(m, e, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+72))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + 32
	Fn55286(m, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
d:
	*I(p.Add(a, v(u(l0))+72)) = 0
b:
	w = *I(p.Add(a, v(u(l0))+8))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	m.G0 = b + 16
	return x
a:
	return 0
}
func Fn55352(m *base.Module, l0 int32) {
	a := m.M
	var r, j, k, l, d, b, c, e, n, s, t, w, x, o, f, g i
	var h, q, y, z i
	r = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	k = *I(p.Add(a, v(u(l0))+24))
	if j == k {
		goto b
	}
	l = 0
	d = j
	b = k
	c = l
	e = l
c:
	if e == 0 {
		g = d
		h = b
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4)))
	if n == 0 {
		o = d
		f = b
		goto e
	}
	s = Fn55327(m, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9058(m, s)
	a = m.M
	w = *I(p.Add(a, v(u(l0))+28))
	x = *I(p.Add(a, v(u(l0))+24))
	o = w
	f = x
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4))) = 0
	g = o
	h = f
d:
	q = e + 1
	if u(q) < u((g-h)>>2) {
		d = g
		b = h
		c = c + 4
		e = q
		goto c
	}
b:
	Fn55353(m, l0+24, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	return
a:
	return
f:
	m.ExcPending = 0
	m.G0 = r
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
func Fn55427(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, r, s, e, f, g, t, h, d, j, k, w, x, y, z i
	var l, n, A, o, C, D, E, F, G, H i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	f = e + 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = *I(p.Add(a, u(g)))
	if u((t-h)>>2) <= u(f) {
		goto c
	}
	d = e<<2 + 4
	j = f
	k = h
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k+d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn55335(m, w, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = j + 1
	n = *I(p.Add(a, v(u(c))+8))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, u(n)))
	if u(l) < u((A-o)>>2) {
		d = d + 4
		j = l
		k = o
		goto d
	}
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	Fn58204(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(c)))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(H)
b:
	return 10
a:
	return 0
}
func Fn55530(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, e, k, l, n, o, q i
	var d, r j
	_ = n
	c = 0
	f = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+64)) = 0
	*B(p.Add(a, v(u(l0))+60)) = b(c)
	*I(p.Add(a, v(u(l0))+56)) = c
	base.MemoryFill(m, l0, i(0), i(53))
	g = Fn55531(m, l0+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, v(u(l0))+60)) = b(e)
	*I(p.Add(a, v(u(l0))+56)) = e
	d = 0
	*J(p.Add(a, v(u(l0))+32)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+45)), 0, 8))) = d
	Fn53123(m, l0+32, 115, 514833, 60)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(72), q)
	return l0
a:
	return 0
b:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	n = Fn55532(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn55964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, g, e, h, j, k, f, l, n i
	if 6 <= l1 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch l1 + -2 {
	case 0:
		goto d
	case 1:
		c = 1
		goto b
	default:
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = l1
	j = *I(p.Add(a, v(u(b))+12))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(64), 4)))))
	if u(k) <= 1 {
		goto f
	}
	f = 10
g:
	return f
f:
	Fn58989(m, 1411479, 512983, 2535)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1447691, 512983, 2525)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 4))) = 319593
	g = *I(p.Add(a, v(u(b))+4))
	e = Fn56991(m, g, d, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 10 {
		f = e
		goto g
	}
	goto e
d:
	c = 0
	goto b
a:
	return 0
}
func Fn56420(m *base.Module, l0 int32) {
	a := m.M
	var c, k, q, l, b, d, r, s, t, w, e, n, f, g, x, o i
	var h, j, y i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if k == q {
		goto a
	}
	l = c
	b = k
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if r != s {
		goto c
	}
	t = Fn56404(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	Fn9058(m, t)
	a = m.M
	e = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = b + 4
	g = n - f
	if n == f {
		o = e
		goto e
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, b, f, g)
f:
	x = *I(p.Add(a, u(l0)))
	o = x
e:
	*I(p.Add(a, v(u(e))+4)) = b + g
	h = o
	j = b
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j != y {
		l = h
		b = j
		goto b
	}
a:
	return
c:
	h = l
	j = b + 4
	goto g
d:
	return
}
func Fn56674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, d, k, e, c, f, g, h, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	d = 8
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	e = j<<(uint(d)%32) | k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	c = *I(p.Add(a, v(u(b))+6))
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
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if !(u((l+-1)&(b+6)) <= 37) {
		return
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56677(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, g, f, h, l, n, o i
	var b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	e = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if e != -1 {
		goto c
	}
b:
	g = *I(p.Add(a, k[40]))
	f = c + 6
	if u((g+-1)&f) <= 37 {
		goto d
	}
	Fn57541(m, f, e, 4, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn57541(m, c+10, base.I32_wrap_i64(j(v(b)>>32)), 2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, d, t, w, q, x, y, r i
	var s i
	var z j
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
	q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	x = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, x, d)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = y + 1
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
func Fn56719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, d, k, e, c, f, g, h, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	d = 8
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	e = j<<(uint(d)%32) | k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	c = *I(p.Add(a, v(u(b))+6))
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
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if !(u((l+-1)&(b+6)) <= 37) {
		return
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56725(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, g, f, h, l, n, o i
	var b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	e = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if e != -1 {
		goto c
	}
b:
	g = *I(p.Add(a, k[40]))
	f = c + 6
	if u((g+-1)&f) <= 37 {
		goto d
	}
	Fn57541(m, f, e, 4, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn57541(m, c+10, base.I32_wrap_i64(j(v(b)>>32)), 2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56739(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, g, f, h, l, n, o i
	var b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	e = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if e != -1 {
		goto c
	}
b:
	g = *I(p.Add(a, k[40]))
	f = c + 6
	if u((g+-1)&f) <= 37 {
		goto d
	}
	Fn57541(m, f, e, 4, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn57541(m, c+10, base.I32_wrap_i64(j(v(b)>>32)), 2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, d, k, e, c, f, g, h, l, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	d = 8
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	e = j<<(uint(d)%32) | k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	c = *I(p.Add(a, v(u(b))+6))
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
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if !(u((l+-1)&(b+6)) <= 37) {
		return
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, e, k i
	var l, n j
	f = m.G0
	b = f - 32
	m.G0 = b
	if u(l1) < u(l2) {
		goto b
	}
	c = l1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	if u(l2) < u(l1) {
		goto d
	}
	d = l1
e:
	*I(p.Add(a, u(l0))) = d
	if d == c {
		e = c
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 113
	*I(p.Add(a, v(u(b))+24)) = 506922
	l = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = l
	Fn52839(m, d, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	e = h
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 115
	*I(p.Add(a, v(u(b))+16)) = 506922
	n = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = n
	Fn52839(m, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.G0 = b + 32
	return l0
b:
	c = l2
	goto c
d:
	d = l2
	goto e
a:
	return 0
}
func Fn56954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, n, o, q, d, r, s, t, w, b, x, c, y, z, A i
	var C, D, e, E i
	var f, g, F j
	_ = E
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	if !(0 <= l) {
		return 17
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = n | 256
	Fn56948(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+4))
	d = Fn56952(m, l0, q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(112), 4))), u(t))
	w = *I(p.Add(a, u(d)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 264, 4)))
	if b == 0 {
		goto a
	}
	x = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 264, 4)))
	if c == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6224, 4)))
	if y != 64 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6224, 4)))
	if z != 64 {
		goto a
	}
	Fn45882(m, b, c)
	a = m.M
a:
	Fn56953(m, l0, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = 0
	D = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427021, 1))))
	if D&8 == C {
		goto c
	}
	e = 0
	E = 18428152
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(18428152), 8)))))
	g = f + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(18428152), 8))), v(g))
	F = *J(p.Add(a, base.MemoryEA(m, 0, 18428160, 8)))
	if f < F {
		goto c
	}
	*J(p.Add(a, k[41])) = g
c:
	return 16
b:
	return 0
}
func Fn57302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, c, d i
	var k j
	e = m.G0
	if l3 == 0 {
		goto a
	}
	if u(l3) < 1073741824 {
		goto e
	}
	Fn54018(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + l3<<2
	d = l2 - l1
	if l2 == l1 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, d)
d:
	*I(p.Add(a, v(u(l0))+4)) = b + d
	goto a
b:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	Fn9058(m, c)
	a = m.M
f:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	return
e:
	b = Fn54017(m, l0, l3, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn57341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, g, b, h, c, e j
	var k, l, n i
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = f
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < d {
		b = d
		goto b
	}
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	b = g
b:
	h = base.I64_div_u_s(b, j(496))
	c = b + h<<4 + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	if v(c) <= 8191 {
		goto c
	}
	e = *J(p.Add(a, u(l2)))
	if v(e) <= 8191 {
		goto d
	}
	if !(v(c) < v(e)) {
		return
	}
	Fn58989(m, 259938, 513418, 1499)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 843781, 513418, 1496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 843814, 513418, 1495)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57461(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, c, e, n, f, o, g, h, q, j, d, r, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = l0 + 4
	if k == l {
	} else {
		b = k
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
			if c == 0 {
			} else {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				if e == 0 {
				} else {
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e
					Fn9058(m, e)
					a = m.M
				}
				Fn9058(m, c)
				a = m.M
			}
			n = *I(p.Add(a, v(u(b))+4))
			if n == 0 {
				g = b
				for {
					h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
					q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					if g != q {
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
			if j != l {
				b = j
				continue
			}
			break
			break
		}
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn57462(m, l0, r)
		a = m.M
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn57462(m, l0, s)
		a = m.M
		Fn9058(m, d)
		a = m.M
	}
	return l0
}
func Fn57618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, c, j, z, f, d, e, k, l, n, A, o, q, r, s, C i
	var t, g, w, D, E, F, G, J, K, x i
	y = m.G0
	c = y - 16
	m.G0 = c
	j = Fn57617(m, l0, l1, l2, l3, 0, 1024, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 10 {
		x = j
		goto b
	}
	f = 8
	d = c + f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3+54)), 0, 4)))
	k = 24
	l = 65280
	n = e<<(uint(k)%32) | e&l<<(uint(f)%32) | (i(u(e)>>(uint(f)%32))&l | i(u(e)>>(uint(k)%32)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))))
	o = i(u(n)>>6) & 15
	if o != 0 {
		goto c
	}
	q = 16384
d:
	r = q & 130560
	s = A<<16&-131072 | r
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = i(u(n)>>1) & 15
	if t != 0 {
		goto e
	}
	g = s & 16645632
	w = r
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(g)
	D = i(u(g) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 1))) = b(D)
	*I(p.Add(a, u(d))) = w | C&-131072
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	G = *I(p.Add(a, u(d)))
	J = Fn57617(m, l0, l1, l2, l3, 0, i(u(l4)>>(uint(F)%32))*(G&131071), E, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = J
b:
	m.G0 = c + 16
	return x
a:
	return 0
c:
	q = i(512) << (uint(o) % 32)
	goto d
e:
	g = s | 131072
	w = i(512) << (uint(t) % 32) & 130048
	goto f
}
func Fn57637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn57638(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn57810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, g, c, h, d, o, q, e, f, b, r, k, s, t, w i
	var x j
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		b = l
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = q
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 48
	b = e + f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 23
	Fn57792(m, 0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 68, 4)))
	if s == 97 {
		goto d
	}
	Fn58989(m, 812465, 506371, 1548)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = w
	return b
}
func Fn58197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, f, q, c, d, e, g, h, r, k, s, l, n, t, w i
	var x j
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(f+50800016) < 50800000 {
		goto c
	}
	q = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == q {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, u(c)))
	if d != e {
		goto d
	}
	k = 0
e:
	if k == 0 {
		goto a
	}
c:
	Fn58989(m, 1463603, 517356, 342)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+8)) = 517356
	x = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = x
	l = 1
	n = 0
	t = Fn53750(m, l1, l0+20, l, n, l, b, l2, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.G0 = b + 16
	return t
d:
	g = Fn9494(m, e, f, (d-e)>>2)
	a = m.M
	if g != 0 {
		goto f
	}
	h = d
g:
	r = *I(p.Add(a, v(u(c))+4))
	k = base.B2i32(h != r)
	goto e
f:
	h = g
	goto g
b:
	return 0
}
func Fn58256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, h, l, r, s, n, o, e, c, f, q, G, t, H, w, x i
	var k, g, y, z, d, K, A, L, N, C, O, P, D, E i
	var Q, R, S, T j
	F = m.G0
	h = F - 16
	m.G0 = h
	l = l1 + 4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r != 0 {
		goto d
	}
	k = l
	g = l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = k
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if y != 0 {
		D = y
		E = 0
		goto e
	}
	z = 1
	d = Fn58259(m, l1, z, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	A = 24
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = T
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = L
	*I(p.Add(a, u(g))) = d
	N = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if C == 0 {
		goto g
	}
	*I(p.Add(a, u(l1))) = C
g:
	O = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, O, d)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = P + 1
	D = d
	E = z
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(E)
	*I(p.Add(a, u(l0))) = D
	m.G0 = h + 16
	return
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	n = *I(p.Add(a, v(u(l2))+16))
	e = l
	f = r
	o = e
	c = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if u(n) < u(q) {
		goto h
	}
	if n != q {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if u(G) <= u(s) {
		goto c
	}
h:
	t = *I(p.Add(a, u(c)))
	if t != 0 {
		e = c
		f = t
		o = e
		c = f
		goto b
	}
	k = c
	g = c
	goto a
i:
	k = c
	g = w
	goto a
c:
	if u(q) < u(n) {
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if u(s) <= u(H) {
		k = c
		g = o
		goto a
	}
j:
	w = c + 4
	x = *I(p.Add(a, v(u(c))+4))
	if x != 0 {
		e = w
		f = x
		o = e
		c = f
		goto b
	}
	goto i
f:
	return
}
func Fn58276(m *base.Module, l0 int32) {
	a := m.M
	var h, k, l, n, d, e, b, o, q, f, c, r, s, t i
	var g j
	h = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if k == 0 {
		goto b
	}
	Fn58989(m, 204206, 340653, 246)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if b == 0 {
		goto d
	}
	f = b + 16
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	c = b + 24
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = r
	*I(p.Add(a, u(f))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(t))
d:
	*I(p.Add(a, v(u(l0))+8)) = b
	return
a:
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if d != 0 {
		goto f
	}
	e = 64
g:
	b = Fn59055(m, n, e, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
f:
	e = d
	goto g
e:
	return
}
func Fn58335(m *base.Module, l0 int32) {
	a := m.M
	var e, c, g, h, j, k, d, l, n, o, q, r, s, f, t, w i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if e == 0 {
	} else {
		c = e
		for {
			g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
			if g != 1 {
			} else {
				h = 0
				*B(p.Add(a, v(u(c))+16)) = b(h)
				j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
				k = *I(p.Add(a, v(u(l0))+200))
				d = j + k*12
				l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				n = *I(p.Add(a, v(u(c))+12))
				*I(p.Add(a, u(d))) = n
				o = *I(p.Add(a, v(u(c))+20))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
				*I(p.Add(a, v(u(c))+20)) = q
				*I(p.Add(a, v(u(d))+4)) = o
				r = *I(p.Add(a, v(u(c))+32))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
				*I(p.Add(a, v(u(c))+32)) = s
				*I(p.Add(a, v(u(d))+8)) = r
				*I(p.Add(a, v(u(c))+12)) = l
			}
			f = *I(p.Add(a, v(u(c))+48))
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	}
	t = *I(p.Add(a, v(u(l0))+196))
	*I(p.Add(a, v(u(l0))+196)) = t + -1
	w = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, v(u(l0))+200)) = w + 1
	return
}
func Fn58513(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, f, g, h, c, l, n, o, q, r, s i
	var t, w j
	_ = r
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1017
	*I(p.Add(a, v(u(b))+8)) = 503904
	t = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = t
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	Fn52839(m, e+44, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	w = Fn58518(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	c = *I(p.Add(a, k[42]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(h))
	l = base.AtomicLoad32_8u(m, c, i(72))
	if l != 1 {
		goto b
	}
	n = 0
	base.AtomicStore32_8(m, c, i(72), n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	Fn57688(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[43])) = s + 1
b:
	m.G0 = b + 16
	return w
a:
	return 0
}
func Fn58602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 80)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn58590(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn58658(m *base.Module) {
	b := m.M
	var e, a, c, f, g, h, k, d, l, n i
	var o j
	_, _, _ = f, h, l
	e = m.G0
	a = e - 112
	m.G0 = a
	base.MemoryCopy(m, a+8, i(11199232), i(96))
	c = 8
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+104)) = a + c
	o = *J(p.Add(b, v(u(a))+104))
	*J(p.Add(b, u(a))) = o
	f = Fn52780(m, 18515208, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9255(m, 24228, 0, 1024)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18515232, 8))) = 0
	*I(p.Add(b, base.MemoryEA(m, 0, 18515240, 4))) = d
	l = Fn9255(m, 24229, d, 1024)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn58843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn57906(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn58863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 48)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn58864(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn58926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, d, t, w i
	var x, y j
	_ = l
	b = m.G0
	c = Fn9055(m, 64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn58930(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return g
b:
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
c:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if k != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	l = Fn9042(m, i(x))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9058(m, c)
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
	m.G0 = b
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
func Fn59295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, l, n, d, e, j, c, o, k, q, f, g i
	if l2 < 1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(l2) <= u(h^2147483647) {
		goto d
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(l)
	*I(p.Add(a, v(u(l0))+16)) = 2147483647
	return
a:
	return
d:
	*I(p.Add(a, v(u(l0))+16)) = h + l2
	n = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l0))+12))
	e = n - d
	if l2 <= e {
		c = l2
		goto b
	}
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(j)
	if j <= e {
		c = e
		goto b
	}
	f = e
	g = d
c:
	*I(p.Add(a, v(u(l0))+12)) = f + g
	goto a
b:
	o = *I(p.Add(a, v(u(l0))+4))
	k = o + d
	if l1 == k {
		f = c
		g = d
		goto c
	}
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, k, l1, c)
e:
	q = *I(p.Add(a, v(u(l0))+12))
	f = c
	g = q
	goto c
}
func Fn59972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D i
	_ = x
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, v(u(l0))+20))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if -1 < e {
		b = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if e < f {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+12))
	if e <= g {
		b = c
		goto b
	}
c:
	h = *I(p.Add(a, u(d)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	m.T0[j].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+24))
	b = l
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+20))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 76, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l1, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*H(p.Add(a, v(u(l0))+16)))
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	C = m.T0[B].(func(*base.Module, i, i) i)(m, l1, z)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*I(p.Add(a, v(u(l0))+8)) = C
		return
	}
a:
	return
}
func Fn60048(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, g, h, l, e, n, o i
	var b j
	_ = f
	if l0 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+16))
	f = Fn7885(m, d, c-d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	*J(p.Add(a, v(u(l0))+16)) = 0
c:
	h = i(*B(p.Add(a, v(u(l0))+12)))
	if h == 0 {
		goto d
	}
	if l0 == 11206224 {
		goto a
	}
	l = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if e == l {
		goto e
	}
	n = *I(p.Add(a, k[44]))
	m.T0[e].(func(*base.Module, i, i))(m, n, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return
a:
	return
b:
	return
d:
	b = 0
	*J(p.Add(a, u(l0))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	goto a
e:
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn60082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, c, h, e, k, d, l, n, o, q i
	var r, s, t j
	_ = o
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = e
	k = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	if e < h {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	*I(p.Add(a, v(u(c))+16)) = 11206052
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	s = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = s
	d = 0
	Fn60083(m, c+8, c+16, d, d, d, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = Fn59114(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
c:
	return
}
func Fn60084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, c, h, e, k, d, l, n, o, q i
	var r, s, t j
	_ = o
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = e
	k = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	if e < h {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	*I(p.Add(a, v(u(c))+16)) = 11206052
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	s = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = s
	d = 0
	Fn60083(m, c+8, d, c+16, d, d, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = Fn59114(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
c:
	return
}
func Fn60085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, c, h, e, k, d, l, n, o, q i
	var r, s, t j
	_ = o
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = e
	k = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	if e < h {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	*I(p.Add(a, v(u(c))+16)) = 11206052
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	s = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = s
	d = 0
	Fn60083(m, c+8, d, d, c+16, d, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = Fn59114(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
c:
	return
}
func Fn60086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, c, h, e, k, d, l, n, o, q i
	var r, s, t j
	_ = o
	f = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = e
	k = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	if e < h {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	*I(p.Add(a, v(u(c))+16)) = 11206052
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = r
	s = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = s
	d = 0
	Fn60083(m, c+8, d, d, d, c+16, d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	return
b:
	n = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = Fn59114(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
c:
	return
}
func Fn60115(m *base.Module, l0 int32) int32 {
	g := m.M
	var h, q, b, j, a, k, c, l, d, n, o, e, f i
	h = *I(p.Add(g, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		return 0
	}
	q = *I(p.Add(g, u(l0)))
	b = q
	j = h
	a = 0
d:
	k = i(*B(p.Add(g, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = k & 255
	if c == 45 {
		goto e
	}
	if u((k+-48)&255) < 10 {
		goto a
	}
	if u(c+-97) < 6 {
		goto a
	}
	if u(c+-65) <= 5 {
		goto a
	}
	e = a
	f = 0
b:
	return f & base.B2i32(u(e+-4) < 3)
f:
	e = d
	f = n
	goto b
c:
	n = 1
	o = j + -1
	if o != 0 {
		b = b + n
		j = o
		a = d
		goto d
	}
	goto f
e:
	l = 0
	if 2 < u(a+-4) {
		e = a
		f = l
		goto b
	}
	d = l
	goto c
a:
	d = a + 1
	goto c
}
func Fn60124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var k, c, a, b, l, h, n, o, j, d, f, q, r, g i
	if -1 < l2 {
		c = l2
		goto e
	}
	k = Fn9478(m, l1)
	e = m.M
	c = k
e:
	if c < 1 {
		goto a
	}
	a = 0
	b = l1
b:
	l = i(*B(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l != 45 {
		goto f
	}
	if a == 0 {
		goto a
	}
	h = 0
	n = m.T0[l0].(func(*base.Module, i, i) i)(m, a, b-a)
	e = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		g = h
		goto d
	}
	j = b + 1
	if j-l1 < c {
		a = 0
		b = j
		goto b
	}
	g = h
d:
	return g
a:
	return 0
g:
	q = m.T0[l0].(func(*base.Module, i, i) i)(m, d, f-d)
	e = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	g = q
	goto d
f:
	if a != 0 {
		goto h
	}
	d = b
i:
	f = b + 1
	if f-l1 < c {
		a = d
		b = f
		goto b
	}
	goto g
c:
	return 0
h:
	d = a
	goto i
}
func Fn60241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, b, k, c, l, n, o, q, r, s, t, f, d i
	var w j
	e = 0
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e < h {
		d = e
		goto b
	}
	b = Fn60392(m, 24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = Fn60621(m, b, 24359, 24357, 1, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	q = *I(p.Add(a, u(l1)))
	if q < 1 {
		d = 1
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = f
	d = f
b:
	return d
c:
	*I(p.Add(a, u(l1))) = 7
	goto e
a:
	return 0
d:
	n = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn60393(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn60543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, C, D, b, c, l, E, t, n, o, F, w, x, G, f, J i
	var y, d, K, e, g, L, q, r, z, j, A, N, s i
	k = 0
	if l1 == k {
		s = k
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < C {
		s = k
		goto a
	}
	if -1 < l2 {
		b = l2
		goto d
	}
	D = Fn9478(m, l1)
	a = m.M
	b = D
d:
	c = l0 + 4
	l = Fn60357(m, c, b+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if l != 0 {
		goto f
	}
	*I(p.Add(a, u(l3))) = 7
	return 0
a:
	return s
f:
	if b < 1 {
		goto g
	}
	t = b + 1
	n = l1
	o = l
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(F)
	w = 1
	x = t + -1
	if u(w) < u(x) {
		t = x
		n = n + w
		o = o + 2
		goto h
	}
g:
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l+b<<1)), 0, 2))) = h(G)
	if b < -1 {
		goto b
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	if f&16 == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	y = f & 2
	if y != 0 {
		goto i
	}
	d = J
j:
	if b != -1 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if y != 0 {
		goto l
	}
	e = K
m:
	if d < 1 {
		r = e
		goto c
	}
	g = e
n:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if L == 0 {
		r = g
		goto c
	}
	q = g + 2
	if u(q) < u(e+d<<1) {
		g = q
		goto n
	}
	r = q
c:
	j = (r - e) >> 1
o:
	if 1023 < j {
		goto p
	}
	A = j<<5 | f&31
q:
	N = A & 65519
	*H(p.Add(a, v(u(c))+4)) = h(N)
b:
	s = c
	goto a
e:
	return 0
i:
	d = 29
	goto j
k:
	if b < d {
		goto r
	}
	z = d
s:
	j = z
	goto o
l:
	e = l0 + 10
	goto m
r:
	z = b
	goto s
p:
	*I(p.Add(a, v(u(c))+8)) = j
	A = f | -32
	goto q
}
func Fn60606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, e, l, n, f, o, b, q, r, g, s, t, w, x, y i
	var c i
	var z, A, h j
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if d < k {
		c = d
		goto a
	}
	if l2 == 0 {
		goto c
	}
	*I(p.Add(a, u(l3))) = 16
	return 0
a:
	return c
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	f = m.T0[n].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = Fn60592(m, l0, f, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, u(l3)))
	if 0 < r {
		c = b
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+40))
	s = *I(p.Add(a, v(u(l1))+28))
	if s < g {
		goto d
	}
	z = *J(p.Add(a, v(u(l1))+32))
	h = z + base.I64_extend_i32_s(g)
e:
	Fn60583(m, b, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = f
		c = b
		goto a
	}
b:
	return 0
d:
	t = *I(p.Add(a, v(u(l1))+52))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	A = m.T0[w].(func(*base.Module, i) j)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = A
	goto e
}
func Fn60774(m *base.Module, l0 int32) {
	a := m.M
	var x, f, h, y, b, z, A, j, d, e, c, C, k, D, E, l i
	var n, o, g, q, r, F, G, s, t, w, H i
	_ = C
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if x == 0 {
		goto c
	}
	f = 112
	h = 0
d:
	y = *I(p.Add(a, v(u(l0))+80))
	b = y + f
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+-100)), 0, 1))))
	if z != 1 {
		goto e
	}
	Fn52310(m, b, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
g:
	w = h + 1
	H = *I(p.Add(a, v(u(l0))+144))
	if u(w) < u(H) {
		f = f + 480
		h = w
		goto d
	}
c:
	*J(p.Add(a, v(u(l0))+104)) = 0
	return
e:
	j = b + -28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d == 0 {
		goto a
	}
	e = b + -92
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if d != 1 {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
b:
	if c == 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
a:
	t = 0
	*I(p.Add(a, u(j))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4))) = t
	goto g
f:
	return
h:
	k = d*12 + e
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if D == c {
		goto i
	}
	n = c + 512
	o = 128
j:
	g = c
	q = n
	r = o
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = Fn60777(m, e, d+-1, F, q)
	a = m.M
	s = r + -1
	if s != 0 {
		g = g + 4
		q = G
		r = s
		goto k
	}
	goto b
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 4)))
	l = 128 - E
	if l < 1 {
		goto b
	}
	n = c + 512
	o = l
	goto j
}
func Fn60777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, j, G, k, H, l, n, o, q, c, d, r, b, J, s, K i
	var t, L, w, x, y, e, z, A, N, B, C, f, g, D, h, E i
	if l1 != 1 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	h = l2 + F
a:
	if l2 == l3 {
		E = h
		goto d
	}
	Fn9058(m, l2)
	a = m.M
	E = l3
d:
	return E
c:
	j = l1*12 + l0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if G == l2 {
		goto e
	}
	n = l2 + 512
	o = 128
f:
	q = l1 + -1
	c = l2
	d = n
	r = o
g:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 1 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	f = b + J
b:
	if b == d {
		g = f
		goto i
	}
	Fn9058(m, b)
	a = m.M
	g = d
i:
	D = r + -1
	if D != 0 {
		c = c + 4
		d = g
		r = D
		goto g
	}
	h = g
	goto a
e:
	k = l2 + 512
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j+-8)), 0, 4)))
	l = 128 - H
	if l < 1 {
		h = k
		goto a
	}
	n = k
	o = l
	goto f
h:
	s = q*12 + l0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if K == b {
		goto j
	}
	x = b + 512
	y = 128
k:
	e = b
	z = x
	A = y
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = Fn60777(m, l0, l1+-2, N, z)
	a = m.M
	C = A + -1
	if C != 0 {
		e = e + 4
		z = B
		A = C
		goto l
	}
	f = B
	goto b
j:
	t = b + 512
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 4)))
	w = 128 - L
	if w < 1 {
		f = t
		goto b
	}
	x = t
	y = w
	goto k
}
func Fn60812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, d, j, c, k, l, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = b
	if b != 0 {
		j = *I(p.Add(a, u(l0)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 136, 4)))
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
		if k != 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 50
			if c == 0 {
			} else {
				base.MemoryCopy(m, l1, b, c)
			}
			f = 0
			*I(p.Add(a, v(u(l0))+8)) = f
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
			*I(p.Add(a, v(u(l0))+16)) = g
			*I(p.Add(a, v(u(l0))+12)) = g
			return f
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 48
		l = m.G1
		e = 134
		*I(p.Add(a, base.MemoryEA(m, v(u(l+496)), 0, 4))) = e
		return e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
	h = m.G1
	d = 137
	*I(p.Add(a, base.MemoryEA(m, v(u(h+496)), 0, 4))) = d
	return d
}
func Fn60914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, d, r, s, e, f, b, g, h, j, t, k, w i
	var x, y, c i
	l = Fn60913(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	if l1 != -1 {
		goto d
	}
	e = 14890192
	f = 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	g = f + l2
	h = g * 36
	j = b + h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if t != 0 {
		c = b
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j+4)), 0, 4))) = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == 0 {
		c = b
		goto c
	}
	w = m.T0[k].(func(*base.Module, i) i)(m, b+g*36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+144))
	c = y
c:
	return c + h
b:
	return 0
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 412, 4)))
	d = q + l1*68
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = s
	f = r << 1
	goto e
}
func Fn61103(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, d, f, g, h, q, k i
	var r, s, t, e, l, n j
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	if r != 0 {
		goto a
	}
	s = *J(p.Add(a, v(u(b))+56))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8)))
	if s == t {
		goto b
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 456, 4)))
	f = Fn9478(m, d)
	a = m.M
	if 64 < u(f) {
		goto c
	}
	g = d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	h = 126
	Fn52178(m, h, 64, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	k = h
f:
	m.G0 = c + 16
	return k
b:
	e = -1
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4))))
	if v(l) < 64 {
		goto g
	}
	n = e
h:
	*J(p.Add(a, v(u(b))+152)) = n
	k = 0
	goto f
c:
	g = d + f + -64
	goto d
e:
	return 0
g:
	n = e<<(uint(l)%64) ^ e
	goto h
}
func Fn61873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, D, d, e, g, X, Y, l, r, s, n, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, t, ai, aj, ak, w, x, al, E, F, am, an, ao i
	var ap, aq, ar, as, at, au, av, y, aw, ax, ay, z, A, az, G, H i
	var aA, aB, C, K, c, f, aC, aD, L, N, h, aE, aF, aG, aH, O i
	var P, k, aI, aJ, aK, aL, Q, aM, R, aN, S, aO, T, aP, V, W i
	var o j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, aa, ac, af, ag, ah, ai, ak, al, am, an, ao, aq, at, au, av
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, az, aA, aE, aF, aI, aJ, aM, aN, aO, aP
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	D = l1 + q*36
	if l0 != 0 {
		if q == 0 {
		} else {
			c = l1
			f = l2
			for {
				aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				if aC != 1 {
				} else {
					aD = 1
					base.AtomicStore32_8(m, f, i(0), aD)
					L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
					N = *I(p.Add(a, v(u(c))+4))
					if u(L) < u(N) {
						h = L
					} else {
						h = N
					}
					if h == 0 {
					} else {
						aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(h)))
						aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), base.Ui32(h)))
						aG = *I(p.Add(a, v(u(c))+4))
						*I(p.Add(a, v(u(c))+4)) = aG - h
						aH = *I(p.Add(a, v(u(c))+8))
						*I(p.Add(a, v(u(c))+8)) = aH - h
					}
					O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					P = *I(p.Add(a, v(u(c))+12))
					if u(O) < u(P) {
						k = O
					} else {
						k = P
					}
					if k == 0 {
					} else {
						aI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), base.Ui32(k)))
						aJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4))), base.Ui32(k)))
						aK = *I(p.Add(a, v(u(c))+12))
						*I(p.Add(a, v(u(c))+12)) = aK - k
						aL = *I(p.Add(a, v(u(c))+16))
						*I(p.Add(a, v(u(c))+16)) = aL - k
					}
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
					if Q == 0 {
					} else {
						aM = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), base.Ui32(Q)))
						*I(p.Add(a, v(u(c))+20)) = 0
					}
					R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
					if R == 0 {
					} else {
						aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4))), base.Ui32(R)))
						*I(p.Add(a, v(u(c))+24)) = 0
					}
					S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
					if S == 0 {
					} else {
						aO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4))), base.Ui32(S)))
						*I(p.Add(a, v(u(c))+28)) = 0
					}
					T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
					if T == 0 {
					} else {
						aP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), base.Ui32(T)))
						*I(p.Add(a, v(u(c))+32)) = 0
					}
				}
				V = 36
				W = c + V
				if u(W) < u(D) {
					c = W
					f = f + V
					continue
				}
				break
				break
			}
		}
	} else {
		if q == 0 {
		} else {
			d = l1
			e = l2
			g = l3
			for {
				X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
				if X != 1 {
				} else {
					Y = 1
					base.AtomicStore32_8(m, e, i(0), Y)
					l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
					r = *I(p.Add(a, v(u(d))+12))
					s = *I(p.Add(a, v(u(d))+4))
					n = *I(p.Add(a, v(u(d))+8))
					if u(n) < u(s) {
						ae = 1
						base.AtomicStore32_8(m, g, i(0), ae)
						af = 4
						ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(n)))
						ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(n)))
						t = s - n
						ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(t)))
						aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
						ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(aj)))
						w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
						if u(t) < u(w) {
							x = t
						} else {
							x = w
						}
						al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(w-x)))
						E = g
						F = x
					} else {
						Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(s)))
						aa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), base.Ui32(n)))
						ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
						ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(ab)))
						ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
						E = e
						F = ad
					}
					am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, E, i(24), 4))), base.Ui32(F)))
					if u(l) < u(r) {
						as = 1
						base.AtomicStore32_8(m, g, i(0), as)
						at = 12
						au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(l)))
						av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(l)))
						y = r - l
						aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), base.Ui32(y)))
						ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
						ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(ax)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
						if u(y) < u(z) {
							A = y
						} else {
							A = z
						}
						az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), base.Ui32(z-A)))
						G = A
						H = g
					} else {
						an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(r)))
						ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(l)))
						ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
						aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4))), base.Ui32(ap)))
						ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
						G = ar
						H = e
					}
					aA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, H, i(32), 4))), base.Ui32(G)))
				}
				o = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 8))) = o
				aB = 0
				*B(p.Add(a, u(d))) = b(aB)
				*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = o
				*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = o
				*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = o
				C = 36
				K = d + C
				if u(K) < u(D) {
					d = K
					e = e + C
					g = g + C
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn61952(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = r + s*704
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	l = b | 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(l)))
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
func Fn62076(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = r + s*704
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if b&3 != 0 {
		goto c
	}
	l = b | 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(l)))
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
func Fn62134(m *base.Module) {
	var d u
	a := m.M
	var r, e, O, y, P, Q, z, c, R, f, s, S, g, T, A, V i
	var W, X, C, h, k, t, Y, l, Z, D, aa, ab, ac, E, n, w i
	var ad, o, F, G, ae, x, af, q, H, K, ag, L, N i
	var ah, ai, aj, ak j
	_, _, _ = O, T, Z
	r = 0
f:
	d++
	if d&1023 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r<<2, i(18541104), 4)))))
	if e == 0 {
		goto c
	}
	O = 68
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	z = P + Q*896
	if u(z) <= u(y) {
		goto c
	}
	c = y
g:
	d++
	if d&2047 == 0 {
		base.SpinRelax()
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c+436, i(0), 4)))))
	if R&3 != 2 {
		goto h
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+804)), 0, 4)))
	s = 0
i:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	S = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18541796+s, i(0), 4)))))
	if g == S {
		goto a
	}
	T = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(f) < u(A) {
		goto a
	}
	if u(V+W*576) <= u(f) {
		goto a
	}
	X = base.I32_rem_u_s(f-A, i(576))
	if X == 0 {
		h = f
		goto j
	}
a:
	C = s + 4
	if C != 512 {
		s = C
		goto i
	}
	h = 0
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+808)), 0, 4)))
	t = 0
k:
	d++
	if d&8191 == 0 {
		base.SpinRelax()
	}
	Y = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18542488+t, i(0), 4)))))
	if l == Y {
		goto b
	}
	Z = 68
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(k) < u(D) {
		goto b
	}
	if u(aa+ab*768) <= u(k) {
		goto b
	}
	ac = base.I32_rem_u_s(k-D, i(768))
	if ac == 0 {
		n = k
		goto l
	}
b:
	E = t + 4
	if E != 512 {
		t = E
		goto k
	}
	n = 0
l:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if h == 0 {
		x = w
		goto d
	}
	if w&1 == 0 {
		x = w
		goto d
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))) = b(ad)
	o = 40
m:
	F = h + o
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8)))
	*J(p.Add(a, u(F))) = ah + ai
	G = o + 8
	if G != 432 {
		o = G
		goto m
	}
	ae = i(*B(p.Add(a, v(u(c))+32)))
	x = ae
d:
	if n == 0 {
		goto e
	}
	if x&1 == 0 {
		goto e
	}
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 1))) = b(af)
	q = 40
n:
	H = n + q
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, u(H))) = aj + ak
	K = q + 8
	if K != 432 {
		q = K
		goto n
	}
e:
	ag = 0
	*B(p.Add(a, v(u(c))+32)) = b(ag)
	base.MemoryFill(m, c+40, i(0), i(392))
h:
	L = c + 896
	if u(L) < u(z) {
		c = L
		goto g
	}
c:
	N = r + 1
	if N != 128 {
		r = N
		goto f
	}
	return
}
func Fn62198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, o, g, q, r, s, t, e, b, w, x, h, k, l i
	var n i
	var y, z j
	_ = x
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto a
	}
	d = c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto c
	}
	g = o
d:
	if d != g {
		e = f
		b = c
		goto e
	}
	q = Fn62196(m, l0, d<<1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	if q != 0 {
		goto g
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+4))
	e = s
	b = t
e:
	w = *I(p.Add(a, v(u(l0))+8))
	x = base.B2i32(b < 0)
	if b < 0 {
		goto h
	}
	h = l0 + 8
i:
	if b < 0 {
		goto j
	}
	k = b
k:
	l = h + k<<4
	if b < 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
m:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = y
	n = 8
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 8))) = z
g:
	return
a:
	d = f
	goto b
c:
	g = 200
	goto d
f:
	return
h:
	h = w
	goto i
j:
	k = e
	goto k
l:
	*I(p.Add(a, v(u(l0))+12)) = e + 1
	goto m
}
func Fn62340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, l i
	var n, r, s, t, w, o, x, q j
	b = -32
	for {
		c = l1 + b
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[45]))), 0, 8)))
		if n == 0 {
		} else {
			d = l0 + b
			e = d + 40
			r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, u(e))) = r + n
			f = d + 48
			s = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			t = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[46]))), 0, 8)))
			*J(p.Add(a, u(f))) = s + t
			g = d + 56
			w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			o = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 8)))
			if v(w) <= v(o) {
			} else {
				*J(p.Add(a, u(g))) = o
			}
			h = d + 64
			x = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			q = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[48]))), 0, 8)))
			if v(q) <= v(x) {
			} else {
				*J(p.Add(a, u(h))) = q
			}
		}
		l = b + 32
		if u(l) < 288 {
			b = l
			continue
		}
		break
		break
	}
	return
}
func Fn62478(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h, j, k, l, n i
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11548060
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, d, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+360)) = 0
b:
	*I(p.Add(a, v(u(l0))+304)) = 11549424
	k = Fn62530(m, l0+328)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 312
	Fn62549(m, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
c:
	m.ExcPending = 0
	m.G0 = b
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
func Fn62565(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h, j, k, l, n i
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11549656
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, d, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+228)) = 0
b:
	*I(p.Add(a, v(u(l0))+172)) = 11549372
	k = Fn62530(m, l0+196)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 180
	Fn62531(m, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
c:
	m.ExcPending = 0
	m.G0 = b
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
func Fn62705(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, g, x, c, h, y, z, A, B, l, e, b, C, f, n i
	var o, D, E, q, d, F, r i
	var G, s, H, K, L j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch t + 1 {
	case 0:
		e = 0
		goto b
	case 1:
		goto c
	default:
	}
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	if y == h {
		e = h
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	B = *I(p.Add(a, k[49]))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	if v(H) < v(K) {
		goto d
	}
	l = A
e:
	e = l
b:
	b = e
f:
	if b == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	f = b + C&-8
	n = f + 64
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23987932, 4)))
	if n == o {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 23987940, 4)))
	if u(D) < u(f+120) {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+112)), 0, 4)))
	if E != 0 {
		d = n
		goto h
	}
g:
	q = *I(p.Add(a, k[50]))
	if q == o {
		goto a
	}
	d = q
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	if d == 0 {
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = L
	F = *I(p.Add(a, u(l0)))
	r = F + 1
i:
	*I(p.Add(a, u(l0))) = r
	return b
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, v(u(l0))+4)) = 0
	r = -1
	goto i
c:
	w = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 23987928, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 23987948, 4)))
	if x != 0 {
		goto j
	}
	c = w
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	if c != 0 {
		goto l
	}
	s = 0
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = s
	b = c
	goto f
j:
	c = g
	goto k
l:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	s = G
	goto m
d:
	l = z
	goto e
}
func Fn62869(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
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
	C = l1 + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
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
	G = l1 + 212
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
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
func Fn63367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, d, e, c i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	if 63 < u(l2) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	g = Fn9424(m, l0+396, 1442438, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4))) = g
e:
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4))) = e
	c = e
	goto b
c:
	if 63 < u(l2) {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4))) = d
	if 192 < u(d) {
		c = 1
		goto b
	}
	base.MemoryCopy(m, l0+396, l1+4, i(192))
	goto e
d:
	return 0
}
func Fn63579(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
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
	C = l1 + 16
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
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
	G = l1 + 212
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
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
func Fn63691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, h, d, k, l, e, n, o i
	var q, r j
	_ = k
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, v(u(l0))+216)) = c
	if c == f {
	} else {
		base.MemoryCopy(m, l0+24, g, c)
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, v(u(l0))+412)) = d
	if d == 0 {
	} else {
		base.MemoryCopy(m, l0+220, h, d)
	}
	k = Fn28758(m, l0+416, l1+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, v(u(l0))+436)) = n
	q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(l0))+440)) = q
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(16), 8)))))
	o = 1
	*B(p.Add(a, v(u(l0))+456)) = b(o)
	*J(p.Add(a, v(u(l0))+448)) = r
	return
}
func Fn63947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, x, y, c, g, h, z, e, A, C, D, n, E, F, o i
	var q, r, d, G, s, t i
	var K, L, N, O, P, Q, R, w, f j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	c = k
	g = l4 + 4
d:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(u(h)>>3))), 0, 1))))
	if i(u(z)>>(uint(h&7)%32))&1 == 0 {
		goto b
	}
	switch h + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		t = 131
	}
g:
	return t
c:
	t = 0
	goto g
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if s != 0 {
		c = s
		g = g + 4
		goto d
	}
	goto c
f:
	d = *I(p.Add(a, v(u(c))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch G + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		w = 0
	case 7:
		goto l
	}
m:
	f = w
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))) = b(base.B2i32(base.I32_wrap_i64(f) == 1))
	goto b
e:
	e = *I(p.Add(a, v(u(c))+4))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))))
	if A != 1 {
		goto n
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	r = C | D<<16
o:
	K = base.I64_extend_i32_s(r)
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4))) = u(K)
	goto b
n:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	E = i(*B(p.Add(a, u(e))))
	F = i(*B(p.Add(a, v(u(e))+1)))
	o = n&255<<16 | E | F<<8
	if n < 0 {
		goto p
	}
	q = o
q:
	r = q
	goto o
p:
	q = o | -16777216
	goto q
l:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	w = R
	goto m
k:
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
	f = Q
	goto a
j:
	O = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	f = O | P<<16
	goto a
i:
	N = j(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	f = N
	goto a
h:
	L = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	f = L
	goto a
}
func Fn63968(m *base.Module) int32 {
	a := m.M
	var A, c, C, f, D, E, g, e, F, q, G, H, r, d, J, h i
	var j, s, t, K, L, l, N, w, O, P, Q, R, S, T, n, o i
	var V, W, X, x, y, z i
	_ = F
	A = m.G0
	c = A - 16
	m.G0 = c
	C = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C+544)), 0, 4)))
	if f != 0 {
		goto e
	}
	z = 128
f:
	m.G0 = c + 16
	return z
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = 11542976
	Fn61961(m, 18576044, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, v(u(c))+8)) = 11543096
	Fn61962(m, 18642120, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
g:
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g<<2, i(18565232), 4)))))
	if e == 0 {
		goto b
	}
	F = 68
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	r = G + H*9216
	if u(r) <= u(q) {
		goto b
	}
	d = q
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	h = Fn61959(m, 18576044, J)
	a = m.M
	if h == 0 {
		goto i
	}
	j = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if s != 1 {
		l = j
		goto c
	}
	t = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if K&1 == t {
		l = t
		goto c
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))))
	l = L
c:
	N = l & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(N)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 5, 1))))
	O = 0
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700037, 1))))
	Q = w & P
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(Q)
	if s == O {
		n = j
		goto d
	}
	R = 0
	S = i(*B(p.Add(a, k[51])))
	if S&1 == R {
		n = j
		goto d
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))))
	n = T
d:
	o = 1
	V = n & o
	*B(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 1))) = b(V)
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700229, 1))))
	X = w & W & o
	*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))) = b(X)
j:
	x = d + 9216
	if u(x) < u(r) {
		d = x
		goto h
	}
b:
	y = g + 1
	if y != 1024 {
		g = y
		goto g
	}
	z = 0
	goto f
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	goto j
}
func Fn63971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, s, j, P, Q, z, A, b, R, C, h, k, D, E, F i
	var t, w, G, H, T, U, c, l, d, n, J, K, L, x, y, N i
	var O, V, W, e, o, f, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		goto f
	}
	g = 0
	s = l0 + 36
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	P = base.B2i32(j == g)
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 1))))
	if Q != 1 {
		goto k
	}
	b = P ^ 1
g:
	R = *I(p.Add(a, v(u(s))+8))
	switch R {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
		C = 0
	}
q:
	h = C
c:
	if h == 0 {
		q = g
		goto h
	}
	if r == 1 {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 4)))
	D = base.B2i32(k == 0)
	E = l1 + 8
	F = l0 + 65
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	w = i(*B(p.Add(a, v(u(l0))+64)))
	G = *I(p.Add(a, v(u(l0))+60))
	if G != 0 {
		goto r
	}
	H = D & w
	if k == 0 {
		l = H
		goto d
	}
	if w != 0 {
		l = H
		goto d
	}
	if t == k {
		goto s
	}
	d = 0
a:
	if d == 0 {
		q = g
		goto h
	}
	if u(r) < 3 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 396, 4)))
	J = base.B2i32(n == 0)
	K = l1 + 204
	L = l0 + 405
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	y = i(*B(p.Add(a, v(u(l0))+404)))
	N = *I(p.Add(a, v(u(l0))+400))
	if N != 0 {
		goto t
	}
	O = J & y
	if n == 0 {
		o = O
		goto e
	}
	if y != 0 {
		o = O
		goto e
	}
	if x == n {
		goto u
	}
	f = 0
b:
	if f == 0 {
		q = g
		goto h
	}
f:
	q = 1
h:
	return q
k:
	z = -1
	if j == g {
		b = z
		goto g
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 13, 1))))
	if j < A {
		b = z
		goto g
	}
	b = base.B2i32(A < j)
	goto g
o:
	C = base.B2i32(0 < b)
	goto q
p:
	h = i(u(b) >> 31)
	goto c
n:
	h = base.B2i32(b < 1)
	goto c
m:
	h = base.B2i32(-1 < b)
	goto c
l:
	h = base.B2i32(b == 0)
	goto c
d:
	d = l
	goto a
r:
	if w == 0 {
		goto v
	}
	c = D ^ 1
i:
	switch G + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
		l = 0
		goto d
	}
s:
	T = Fn9479(m, E, F, t)
	a = m.M
	d = base.B2i32(T == 0)
	goto a
v:
	if k == 0 {
		c = -1
		goto i
	}
	U = Fn9479(m, E, F, t)
	a = m.M
	c = U
	goto i
y:
	l = base.B2i32(0 < c)
	goto d
z:
	d = i(u(c) >> 31)
	goto a
x:
	d = base.B2i32(c < 1)
	goto a
w:
	d = base.B2i32(-1 < c)
	goto a
e:
	f = o
	goto b
t:
	if y == 0 {
		goto A
	}
	e = J ^ 1
j:
	switch N + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		o = 0
		goto e
	}
u:
	V = Fn9479(m, K, L, x)
	a = m.M
	f = base.B2i32(V == 0)
	goto b
A:
	if n == 0 {
		e = -1
		goto j
	}
	W = Fn9479(m, K, L, x)
	a = m.M
	e = W
	goto j
D:
	o = base.B2i32(0 < e)
	goto e
E:
	f = i(u(e) >> 31)
	goto b
C:
	f = base.B2i32(e < 1)
	goto b
B:
	f = base.B2i32(-1 < e)
	goto b
}
func Fn64409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, g, h, e, k, f, l, c, n, o, q, r, s i
	var t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if b == 0 {
		goto a
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2128, 8)))
	*J(p.Add(a, v(u(b))+2128)) = t + 1
a:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))))
	if g != 1 {
		goto e
	}
	c = l0 + 484
b:
	n = *I(p.Add(a, v(u(l0))+472))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = Fn64493(m, n, l1, l2, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	return q
d:
	Fn52199(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if h != 0 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if 2 <= u(k+-1) {
		goto d
	}
	c = e + 12
	goto b
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if 2 <= u(l+-1) {
		goto d
	}
	c = f + 20
	goto b
c:
	return 0
}
func Fn64450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	_ = l
	d = m.G0
	c = d - 16
	m.G0 = c
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch e {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	Fn52199(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return
c:
	Fn64453(m, l0, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn64451(m, l0, l2, l3, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(f)
	*I(p.Add(a, v(u(c))+4)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	Fn64451(m, l0, l2, l3, c+4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn64452(m, c+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
a:
	return
}
func Fn64476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, d, e, f, h, k, n, g, o, q, r, s, t i
	var w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l + (b - c)
	if b == c {
		g = b
	} else {
		e = b
		f = d
		for {
			w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = w
			h = 8
			k = e + h
			if k != c {
				e = k
				f = f + h
				continue
			}
			break
			break
		}
		n = *I(p.Add(a, u(l0)))
		g = n
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = g
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, v(u(l1))+8)) = o
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l1))+12)) = r
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, u(l1))) = t
	return
}
func Fn64567(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, h, e, f, c, j, g, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = -496
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[52]))), 0, 4)))
	if h == d {
		goto b
	}
	e = b + 16
	if e != 0 {
		b = e
		goto a
	}
	return -1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[53]))), 0, 4)))
	if f == 1 {
		goto c
	}
	c = f
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != j {
		return -3
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != 0 {
		goto e
	}
	return -6
c:
	c = 4
	goto d
e:
	if d&1040187392 != 0 {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[54]))), 0, 4)))
	n = Fn9471(m, g, l)
	a = m.M
	if n != 0 {
		return -4
	}
f:
	if c != 4 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		return -5
	}
g:
	return 0
}
func Fn64650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, h, b, t, f, l, n, w, c, o, q, r, g i
	var d, x, y, z, A j
	e = 0
	if l0 == e {
		g = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s == 0 {
		g = e
		goto a
	}
	h = 0
	b = Fn52206(m, 73784, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if b == 0 {
		g = h
		goto a
	}
	base.MemoryFill(m, b, i(0), i(73784))
	f = 116
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 4))) = 0
	l = f + 144
	if l != 73844 {
		f = l
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 73776, 4))) = 0
	*I(p.Add(a, u(b))) = l0
	if l1 != 0 {
		goto d
	}
	n = 512
e:
	*I(p.Add(a, v(u(b))+8)) = n
	w = m.G0
	c = w - 32
	o = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = d
	q = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = d
	x = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[55]))), 0, 8))) = x
	y = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[56]))), 0, 8))) = y
	z = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[57]))), 0, 8))) = z
	A = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[58]))), 0, 8))) = A
	return b
a:
	return g
b:
	return 0
d:
	n = l1
	goto e
}
func Fn64693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, d, e, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A j
	f = m.G0
	c = Fn9012(m, 40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = c
	e = c + 16
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if h < d {
		goto c
	}
	y = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = y
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
d:
	x = 1
	*B(p.Add(a, v(u(l0))+8)) = b(x)
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = A
	return
a:
	return
c:
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, v(u(l2))+4))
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
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < s {
		goto b
	}
	t = *I(p.Add(a, v(u(c))+16))
	w = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, t, w&2147483647)
	a = m.M
b:
	Fn9018(m, c, 40)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn65164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, n, c, o, q, h, k, d i
	var r, s, t, l j
	e = 1
	if l0 == 0 {
		d = e
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if f == 0 {
			d = e
		} else {
			g = f + l1<<3
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
			if n != 4 {
				k = 1
			} else {
				c = *I(p.Add(a, u(g)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
				s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
				t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))) = o
				q = *I(p.Add(a, v(u(c))+24))
				*I(p.Add(a, v(u(l2))+24)) = q
				*J(p.Add(a, v(u(l2))+16)) = t
				*J(p.Add(a, v(u(l2))+8)) = s
				*J(p.Add(a, u(l2))) = r
				h = *I(p.Add(a, v(u(c))+32))
				if u(h) < 4 {
					l = base.I64_extend_i32_u(h) << 32
				} else {
					l = -8589934592
				}
				*J(p.Add(a, v(u(l2))+28)) = l
				k = 0
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(k)
			d = 0
		}
	}
	return d
}
func Fn65333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var g, a, d, e, q, r, h, s, l, f, n, o, j, k, t, w i
	g = l1 + l2
	if l5 != 0 {
		goto d
	}
	j = l1
	k = l3
a:
	t = Fn65360(m, l0, l1, j, g, k, l6)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	return t
d:
	a = l1
	d = l3
	e = l4
f:
	if u(g) <= u(a) {
		goto b
	}
	if d == 0 {
		goto b
	}
	q = i(*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))))
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(q)), 13440224, 1))))
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))) = b(r)
	h = a + 1
	s = i(*B(p.Add(c, u(e))))
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(s)), 13439952, 1))))
	if l == 0 {
		f = h
		goto c
	}
	if u(g) <= u(h) {
		f = h
		goto c
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))) = b(l)
	f = a + 2
c:
	n = d + -1
	o = e + 1
	if u(o) < u(l4+l5) {
		a = f
		d = n
		e = o
		goto f
	}
	j = f
	k = n
	goto a
b:
	j = a
	k = d
	goto a
e:
	return 0
}
func Fn65382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, j, c, k, l, g, d, n, a, o, h, e i
	f = 0
	switch l3 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		e = f
	}
a:
	return e
c:
	n = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if n != 46 {
		e = f
		goto a
	}
	a = l1 + 1
e:
	if a == l2 {
		h = l2
		goto f
	}
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	if o == 48 {
		a = a + 1
		goto e
	}
	h = a + 0
f:
	e = h - l1
	goto a
d:
	if u(l2) <= u(l1) {
		d = l1
		goto b
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = l1
g:
	k = i(*B(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(j+1+k)), 0, 1))))
	if l&8 == 0 {
		d = c
		goto b
	}
	g = c + 1
	if g != l2 {
		c = g
		goto g
	}
	d = l2
b:
	return d - l1
}
func Fn65491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, j, k, l, g, h, c i
	d = l2 + 2
	if !(u(d) <= u(l3)) {
		return -102
	}
	e = 0
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	switch b&252 + -216 {
	case 0:
		goto b
	default:
	case 4:
		c = e
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	g = b<<8 | l
	h = 2
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	c = h
a:
	return c
b:
	if !(u(l2+4) <= u(l3)) {
		return -104
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if f&252 != 220 {
		c = e
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	g = j<<10 | ((b<<18|f<<8)&787200 | k) + 65536
	h = 4
	goto c
}
func Fn65560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, t, f, w, d, g i
	var x, y, h, k, l, n, e, c, z, o, q, r, s j
	b = l2
a:
	if b < 2 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+b+-1)), 0, 1))))
	if t != 32 {
		goto c
	}
	f = b + -2
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+l1)), 0, 1))))
	if w == 0 {
		b = f
		goto a
	}
c:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	l = x
	n = y
d:
	d = l1
	e = l
	c = n
e:
	z = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	o = (e+c&63)*z + c<<8 ^ c
	q = e + 3
	g = d + 1
	if u(g) < u(l1+b) {
		d = g
		e = q
		c = o
		goto e
	}
	r = q
	s = o
f:
	*J(p.Add(a, u(l3))) = s
	*J(p.Add(a, u(l4))) = r
	return
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if b != 1 {
		r = h
		s = k
		goto f
	}
	l = h
	n = k
	goto d
}
func Fn65716(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var s, b, t, f, w, c, g, x i
	var y, z, h, l, n, A, B, e, d, o, C, D, q, r, E j
	_ = t
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 != -2 {
		f = 0
		w = m.G0
		c = w - 16
		m.G0 = c
		g = Fn9115(m, f, 1, c+8)
		a = m.M
		if g == f {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
			h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			l = 1000000000
			n = base.I64_div_u_s(h, l)
			*J(p.Add(a, u(b))) = n
			A = h - n*l
			*U(p.Add(a, v(u(b))+8)) = u(A)
		} else {
			x = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(x+28)), 0, 4))) = g
		}
		m.G0 = c + 16
		B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		e = 10000000
		d = 100
		o = base.I64_div_u_s(l1, d)
		C = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
		D = base.I64_div_u_s(C, d)
		q = B*e + o + D
		r = base.I64_div_u_s(q, e)
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = r
		E = (q-r*e)*d + (l1 - o*d)
		*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = u(E)
	} else {
		t = 0
		y = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = y
		z = *J(p.Add(a, k[59]))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = z
	}
	m.G0 = b + 16
	return
}
func Fn65753(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, e, c, g, h i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(l0) < u(b) {
		d = 1
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = base.B2i32(u(f) <= u(l0))
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4892, 4)))
	c = *I(p.Add(a, v(u(l0))+v(k[60])))
	base.MemoryFill(m, l0+16, i(0), i(44))
	if b == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	m.T0[c].(func(*base.Module, i, i))(m, e, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
e:
	if d == 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.T0[c].(func(*base.Module, i, i))(m, e, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return 0
c:
	Fn9058(m, l0)
	a = m.M
	goto a
f:
	Fn9058(m, b)
	a = m.M
	if d == 0 {
		goto a
	}
	goto c
b:
	return 0
}
func Fn66319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, f, r, s, t, g, h, c, w, l, n, j, o, d, x i
	var y, z, k i
	q = l1
	e = l0 << 3
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	r = *I(p.Add(a, u(l2)))
	if u(f) < u(r) {
		g = f
		goto b
	}
	s = Fn66231(m, l2, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
b:
	if 128 <= u(e) {
		goto c
	}
	j = g
	o = e
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(o)
	d = j + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	x = *I(p.Add(a, u(l2)))
	if u(d) < u(x) {
		k = d
		goto e
	}
	y = Fn66231(m, l2, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = y
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(q)
	*I(p.Add(a, v(u(l2))+48)) = k + 1
	return
a:
	return
c:
	h = g
	c = e
f:
	w = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(w)
	l = h + 1
	n = i(u(c) >> 7)
	if 16383 < u(c) {
		h = l
		c = n
		goto f
	}
	j = l
	o = n
	goto d
}
func Fn66433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, e, l, c, n, f, o, q, g, h, d, j, r, s, t, w i
	var x, y i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	e = k + -1
	l = *I(p.Add(a, v(u(l0))+88))
	if u(e) < u(l) {
		d = k
		j = e
		goto a
	}
	c = e
	n = l
b:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f == 46 {
		g = n
		goto c
	}
	if f != 57 {
		goto d
	}
	o = 48
	*B(p.Add(a, u(c))) = b(o)
	q = *I(p.Add(a, v(u(l0))+88))
	g = q
c:
	h = c + -1
	if u(g) <= u(h) {
		c = h
		n = g
		goto b
	}
	d = c + 0
	j = h
a:
	r = 49
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(l0))+88)) = j
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	t = i(*B(p.Add(a, u(d))))
	*B(p.Add(a, v(u(d))+1)) = b(t)
	*B(p.Add(a, u(d))) = b(s)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = w + 1
	x = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = x + -1
	return
d:
	y = f + 1
	*B(p.Add(a, u(c))) = b(y)
	return
}
func Fn66527(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, l, f, n, o, c, e, b, h, g, j i
	d = 1
	if l0 == 0 {
		c = d
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		if k == 0 {
			c = d
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
			if l == 0 {
				c = d
			} else {
				f = *I(p.Add(a, v(u(l0))+28))
				if f == 0 {
					c = d
				} else {
					n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					if n != l0 {
						c = d
					} else {
						o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
						c = base.B2i32(u(o+-16212) < 4294967264)
					}
				}
			}
		}
	}
	if c != 0 {
		j = -2
	} else {
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = e
		*J(p.Add(a, v(u(l0))+20)) = 0
		*I(p.Add(a, v(u(l0))+8)) = e
		b = *I(p.Add(a, v(u(l0))+28))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = e
		h = *I(p.Add(a, v(u(b))+12))
		if h == e {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = h & 1
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8))) = 0
		*I(p.Add(a, v(u(b))+36)) = 0
		*I(p.Add(a, v(u(b))+24)) = 32768
		*J(p.Add(a, v(u(b))+16)) = -4294967296
		*J(p.Add(a, v(u(b))+4)) = 16180
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 7108, 8))) = -4294967295
		g = b + 1332
		*I(p.Add(a, v(u(b))+112)) = g
		*I(p.Add(a, v(u(b))+84)) = g
		*I(p.Add(a, v(u(b))+80)) = g
		j = e
	}
	return j
}
