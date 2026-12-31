package p273

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p272"
	"sync/atomic"
	p "unsafe"
)

func Fn193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, r, s, t, j, k, d, e, l, n, o, f, g, w, h i
	var x, y, b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		b = c
	}
a:
	return b
b:
	l = 0
	n = d - e
	if u(d) < u(n) {
		goto f
	}
	o = n
g:
	f = o
	g = e * 20
h:
	if f == 0 {
		b = l
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+20))
	h = w + g
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	if y == 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = h
	b = 1
	goto a
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = base.I32_div_s(r-s, i(20))
	j = t + 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if u(k) <= u(j) {
		b = c
		goto a
	}
	d = k
	e = j
	goto b
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = q
	e = 0
	goto b
f:
	o = l
	goto g
c:
	f = f + -1
	g = g + 20
	goto h
}
func Fn391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, b, h, k i
	var c j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	Fn389(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l1 + 2000
	*I(p.Add(a, v(u(l0))+40)) = l1 + 1996
	*I(p.Add(a, v(u(l0))+20)) = l1 + 1984
	*I(p.Add(a, v(u(l0))+36)) = l1 + 1936
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1768, 4)))
	*I(p.Add(a, v(u(l0))+32)) = f + 16
	g = *I(p.Add(a, v(u(l1))+184))
	b = Fn3731(m, g<<2, 528562, 1165)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = b
	if b == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l1))+184))
	*I(p.Add(a, v(u(l0))+28)) = k
	return
b:
	return
a:
	return
c:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = c
	*I(p.Add(a, v(u(l0))+20)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	goto a
}
func Fn392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, h i
	var c j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+12)) = l1
	Fn389(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l1 + 208
	*I(p.Add(a, v(u(l0))+40)) = l1 + 204
	*I(p.Add(a, v(u(l0))+20)) = l1 + 192
	*I(p.Add(a, v(u(l0))+36)) = l1 + 236
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	*I(p.Add(a, v(u(l0))+32)) = e + 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 860, 4)))
	b = Fn3731(m, f<<2+36, 528562, 1189)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = b
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+860))
	*I(p.Add(a, v(u(l0))+28)) = h + 9
	return
a:
	return
b:
	return
c:
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = c
	*I(p.Add(a, v(u(l0))+20)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	goto b
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, j, k, l, n, o, q, c, r, g, s, f, t, w i
	var x, y, d i
	e = 0
	h = m.G0
	b = h - 80
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	l = Fn139(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = e
		goto b
	}
	o = Fn359(m, l0, b, 64, b+76)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		d = e
		goto b
	}
	c = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k&512 != 0 {
		goto c
	}
	f = 12
d:
	t = Fn480(m, l0, l1, l2, b, r, c, c, c, c, g+72, s, l3, f, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
	x = *I(p.Add(a, v(u(b))+76))
	Fn3737(m, b, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 80
	return d
a:
	return 0
c:
	f = 32
	goto d
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, n, g, h, j, o, q, d, e, r, s, t, f, w i
	var b i
	c = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if k != 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2116, 4)))
	if l == 0 {
		b = c
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+2112))
	if n == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2124, 4)))
	if g == 0 {
		b = c
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+2120))
	if h == 0 {
		b = c
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+604))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if o&4|q&8 == 0 {
		b = c
		goto a
	}
	d = g
	e = h
c:
	if e == 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r != 0 {
		goto e
	}
	return 1
a:
	return b
d:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn2573(m, 523407, 1069, 114548)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	Fn863(m, l0, 47, 157, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = f
	goto a
e:
	d = d + 1
	e = e + -1
	goto c
b:
	return 0
}
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, r, s, b, t, c i
	var w, x i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2216, 4)))
	if d == 0 {
		return 2
	}
	e = Fn3788(m, l1, 44, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = Fn3774(m, l1, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+2212))
	k = *I(p.Add(a, v(u(l0))+2216))
	l = Fn3793(m, l1, j, k, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn3775(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = 1
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 522350, 804, 420865)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = b
c:
	w = *I(p.Add(a, v(u(l0))+2212))
	Fn3734(m, w, 522350, 810)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*J(p.Add(a, v(u(l0))+2212)) = 0
		return c
	}
a:
	return 0
}
func Fn964(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, c, q, r, s, f, t, w, g, h, d i
	var j i
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	if l == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 4)))
	if n != 0 {
		goto b
	}
d:
	e = Fn933(m, l0, b+12, b+8, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if e != 0 {
		j = e
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+36)) = c
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 1))))
	if s&8 == 0 {
		goto f
	}
	if c != 256 {
		d = c
		goto a
	}
	f = 256
	t = Fn626(m, l0, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t != 0 {
		d = f
		goto a
	}
b:
	j = 0
e:
	m.G0 = b + 16
	return j
c:
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2012, 4))) = d
	goto b
f:
	g = 771
	if c < g {
		goto g
	}
	h = g
h:
	d = h
	goto a
g:
	h = c
	goto h
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, j, x, k, l, f, n, y, g, o, z, h, A, C, c i
	var q, d, D, E, F, G, H, r, s, e, J i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = *I(p.Add(a, v(u(l0))+28))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(w^-1)>>7)&4)), 0, 4)))
	x = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = x & -16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = l2 + -1
	if k < l {
		goto d
	}
	f = l
e:
	if !(0 < f) {
		n = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(n)
		return n
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	g = 0
f:
	if f != g {
		goto g
	}
	h = f
h:
	A = *I(p.Add(a, v(u(l0))+40))
	C = *I(p.Add(a, v(u(l0))+28))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(C^-1)>>7)&4)), 0, 4)))
	Fn1268(m, l0, 15)
	a = m.M
	if h < 0 {
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(q) < u(h) {
		d = q
		goto j
	}
i:
	d = h
j:
	if l1 == 0 {
		goto a
	}
	if d < 1 {
		goto a
	}
	if d == 0 {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	base.MemoryCopy(m, l1, D, d)
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = E - d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = F - d
	G = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = G + d
	e = d
b:
	if e < 1 {
		goto l
	}
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))) = b(J)
l:
	return e
d:
	f = k
	goto e
m:
	h = o
	goto h
g:
	o = g + 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+g)), 0, 1))))
	if z != 10 {
		g = o
		goto f
	}
	goto m
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if H != 0 {
		s = d
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+36))
	if r != 0 {
		goto n
	}
	e = 0
	goto b
c:
	e = s
	goto b
n:
	Fn1270(m, l0, 9)
	a = m.M
	s = r
	goto c
}
func Fn1420(m *base.Module, l0 int32) {
	a := m.M
	var g, h, j, c, b, d, k, l, e, n, o, f, q i
	if l0 == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3734(m, g, 521005, 262)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	j = *I(p.Add(a, u(l0)))
	c = j
c:
	if c == 0 {
		goto d
	}
	b = 0
e:
	if b == 320 {
		goto f
	}
	d = c + b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k == 0 {
		goto g
	}
	Fn1360(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
g:
	b = b + 20
	goto e
b:
	return
a:
	return
d:
	Fn3734(m, l0, 521005, 182)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	e = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 324, 4)))
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn3734(m, e, 521005, 310)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(l0))) = f
	c = f
	goto c
}
func Fn1721(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, e, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y i
	_, _, _ = f, g, k
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(84), 4))), base.Ui32(b)))
	if c != b {
		goto d
	}
	f = base.AtomicFence(m)
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if e == 0 {
		goto c
	}
	g = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, v(u(l0))+96))
	k = Fn2430(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3576(m, 6, l0, l0+88)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Fn4029(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn3412(m, l0+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+68))
	Fn1360(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+72))
	Fn1360(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn3734(m, l0, 531467, 164)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return
d:
	if 1 < c {
		goto b
	}
	goto e
a:
	return
}
func Fn1783(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, e, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y i
	_, _, _ = f, g, k
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(b)))
	if c != b {
		goto d
	}
	f = base.AtomicFence(m)
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if e == 0 {
		goto c
	}
	g = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	k = Fn2430(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3576(m, 7, l0, l0+84)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn4029(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn3412(m, l0+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+64))
	Fn1360(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+68))
	Fn1360(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn3734(m, l0, 531663, 241)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return
d:
	if 1 < c {
		goto b
	}
	goto e
a:
	return
}
func Fn1822(m *base.Module) int32 {
	a := m.M
	var b, f, c, g, h, j, d, k, l, n, o, e, q, r, s, t i
	_ = s
	b = Fn3731(m, 40, 531256, 17)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn4780(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if c != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531256, 23, 443696)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 37, 524303, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn3734(m, b, 531256, 24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	return b
b:
	return 0
a:
	return 0
d:
	n = 14758352
	*I(p.Add(a, u(b))) = n
	o = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4))), u(o))
	e = *I(p.Add(a, base.MemoryEA(m, 14758352, 28, 4)))
	if e == 0 {
		goto c
	}
	q = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	s = Fn1823(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1990(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, c, l, n, d, e, o, q, f, r, s, b, t, g i
	if l0 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 520677, 212, 27753)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786690, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	n = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if d == 0 {
		goto e
	}
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 1 {
		g = e
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	f = 1
	*I(p.Add(a, v(u(l0))+56)) = q + f
	return f
a:
	return 0
b:
	return g
e:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 520677, 224, 27753)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 16, 152, b, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = b
	goto b
}
func Fn2254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, d, k, l, n i
	c = Fn3731(m, 84, 520617, 23)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	g = f&254 | l2&1
	*B(p.Add(a, v(u(c))+8)) = b(g)
	if 3 < u(l1) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 9473900, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l1
	j = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(80), 4))), u(j))
	if l3 == 0 {
		goto b
	}
	d = Fn3747(m, l3, 520617, 50)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d
	if d != 0 {
		goto b
	}
	Fn3734(m, 0, 520617, 57)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3734(m, c, 520617, 60)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
b:
	return c
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, h, j, d, k, l, n, o, q, r, e, s, t, w, x i
	var f, y, z, g i
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, v(u(l2))+24)) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j != 2 {
		g = c
		goto b
	}
	d = Fn3247(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 408 {
		goto c
	}
	if d != 28 {
		goto d
	}
	l = Fn3253(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	f = o
e:
	*I(p.Add(a, v(u(l2))+24)) = f
	y = Fn3145(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
b:
	return g
c:
	t = Fn3130(m, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
		f = x
		goto e
	}
a:
	return 0
d:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 529188, 1587, 27713)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 224, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn3326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, b, f, d, n, o, U, q, r, s, t, g, w, x, y, z i
	var V, A, h, B, W, X, Y, c, j, e, C, D, Z, E, F, G i
	var H, k, I, J, K, L, aa, N, l, O, ab, ac, ad, P, ae, af i
	var ag, Q, ah, ai, aj, R i
	T = Fn9471(m, l1, 112095)
	a = m.M
	if T != 0 {
		goto g
	}
	b = l2
b:
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = b + 1
	n = f & 255
	if n == 32 {
		b = d
		goto b
	}
	if 4294967290 < u(f+-14) {
		b = d
		goto b
	}
	switch n + -43 {
	case 0:
		o = 1
		goto c
	default:
	case 2:
		goto h
	}
	q = f
	r = b + 0
	s = 1
i:
	t = q + -48
	if 9 < u(t) {
		h = 0
		goto j
	}
	g = r + 1
	w = t
	x = 0
k:
	y = 10
	z = x*y - w
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	A = V + -48
	if u(A) < u(y) {
		g = g + 1
		w = A
		x = z
		goto k
	}
	h = z
j:
	if s != 0 {
		goto l
	}
	B = h
m:
	W = Fn3314(m, l0, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return W
g:
	Y = Fn9471(m, l1, 111992)
	a = m.M
	if Y != 0 {
		goto n
	}
	c = l2
d:
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = c + 1
	C = j & 255
	if C == 32 {
		c = e
		goto d
	}
	if 4294967290 < u(j+-14) {
		c = e
		goto d
	}
	switch C + -43 {
	case 0:
		D = 1
		goto e
	default:
	case 2:
		goto o
	}
	E = j
	F = c + 0
	G = 1
p:
	H = E + -48
	if 9 < u(H) {
		l = 0
		goto q
	}
	k = F + 1
	I = H
	J = 0
r:
	K = 10
	L = J*K - I
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	N = aa + -48
	if u(N) < u(K) {
		k = k + 1
		I = N
		J = L
		goto r
	}
	l = L
q:
	if G != 0 {
		goto s
	}
	O = l
t:
	ab = Fn3315(m, l0, O)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return ab
c:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = U
	r = d
	s = o
	goto i
h:
	o = 0
	goto c
l:
	B = 0 - h
	goto m
a:
	return 0
n:
	ad = Fn9471(m, l1, 447848)
	a = m.M
	if ad != 0 {
		R = -2
		goto f
	}
	P = Fn3098(m, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if P != 0 {
		goto u
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 527214, 199, 203098)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 10, 106, Q, Q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return 0
e:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	E = Z
	F = e
	G = D
	goto p
o:
	D = 0
	goto e
s:
	O = 0 - l
	goto t
f:
	return R
u:
	ai = Fn3316(m, l0, P)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = ai
	goto f
}
func Fn3460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, f, e, h, j, b, c, d, k, l, n, o i
	if l0 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	f = g
d:
	e = f + -1
	if e < 0 {
		goto c
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+e<<2)), 0, 4)))
	b = j
a:
	if b == 0 {
		f = e
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l1 == 0 {
		goto e
	}
	if l5 == 0 {
		goto f
	}
	m.T0[l5].(func(*base.Module, i, i, i))(m, c, l6, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = d
	goto a
c:
	return
e:
	if l2 == 0 {
		goto g
	}
	m.T0[l2].(func(*base.Module, i, i))(m, c, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = d
	goto a
f:
	m.T0[l4].(func(*base.Module, i, i))(m, c, l6)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = d
		goto a
	}
b:
	return
g:
	m.T0[l3].(func(*base.Module, i))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = d
	goto a
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aX, e, g, c, y, l, z, A, C, D, E, F, n, G, H, o i
	var K, L, N, O, P, Q, R, S, f, T, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, h, d, al, am, q i
	var an, ao, ap, aq, ar, as, r, at, au, s, av, aw, ax, ay, az, aA i
	var aB, aC, k, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, t, w, aV, aY, x, aZ, aW, a0, a1, a2, a3 i
	var a4 j
	aX = m.G0
	e = aX - 16
	m.G0 = e
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a4
	if l5 == 0 {
		h = 8
		d = e + h
		al = 0
		am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		q = 4
		an = *I(p.Add(a, u(d)))
		ao = 252645135
		ap = (i(u(am)>>(uint(q)%32)) ^ an) & ao
		aq = ap<<(uint(q)%32) ^ am
		ar = 65535
		as = ap ^ an
		r = 16
		at = aq&ar ^ i(u(as)>>(uint(r)%32))
		au = at ^ aq
		s = 2
		av = at<<(uint(r)%32) ^ as
		aw = 858993459
		ax = (i(u(au)>>(uint(s)%32)) ^ av) & aw
		ay = ax ^ av
		az = ax<<(uint(s)%32) ^ au
		aA = 16711935
		aB = (i(u(ay)>>(uint(h)%32)) ^ az) & aA
		aC = aB ^ az
		k = 1
		aD = aB<<(uint(h)%32) ^ ay
		aE = 1431655765
		aF = (i(u(aC)>>(uint(k)%32)) ^ aD) & aE
		*I(p.Add(a, u(d))) = aF ^ aD
		*I(p.Add(a, v(u(d))+4)) = aF<<(uint(k)%32) ^ aC
		Fn3607(m, d, l4, al)
		a = m.M
		Fn3607(m, d, l3, k)
		a = m.M
		Fn3607(m, d, l2, al)
		a = m.M
		aG = *I(p.Add(a, v(u(d))+4))
		aH = *I(p.Add(a, u(d)))
		aI = (i(u(aG)>>(uint(k)%32)) ^ aH) & aE
		aJ = aI ^ aH
		aK = aI<<(uint(k)%32) ^ aG
		aL = (i(u(aJ)>>(uint(h)%32)) ^ aK) & aA
		aM = aL ^ aK
		aN = aL<<(uint(h)%32) ^ aJ
		aO = (i(u(aM)>>(uint(s)%32)) ^ aN) & aw
		aP = aO<<(uint(s)%32) ^ aM
		aQ = aO ^ aN
		aR = aP&ar ^ i(u(aQ)>>(uint(r)%32))
		aS = aR ^ aP
		aT = aR<<(uint(r)%32) ^ aQ
		aU = (i(u(aS)>>(uint(q)%32)) ^ aT) & ao
		*I(p.Add(a, u(d))) = aU ^ aT
		*I(p.Add(a, v(u(d))+4)) = aU<<(uint(q)%32) ^ aS
	} else {
		g = 8
		c = e + g
		y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		l = 4
		z = *I(p.Add(a, u(c)))
		A = 252645135
		C = (i(u(y)>>(uint(l)%32)) ^ z) & A
		D = C<<(uint(l)%32) ^ y
		E = 65535
		F = C ^ z
		n = 16
		G = D&E ^ i(u(F)>>(uint(n)%32))
		H = G ^ D
		o = 2
		K = G<<(uint(n)%32) ^ F
		L = 858993459
		N = (i(u(H)>>(uint(o)%32)) ^ K) & L
		O = N ^ K
		P = N<<(uint(o)%32) ^ H
		Q = 16711935
		R = (i(u(O)>>(uint(g)%32)) ^ P) & Q
		S = R ^ P
		f = 1
		T = R<<(uint(g)%32) ^ O
		U = 1431655765
		V = (i(u(S)>>(uint(f)%32)) ^ T) & U
		*I(p.Add(a, u(c))) = V ^ T
		*I(p.Add(a, v(u(c))+4)) = V<<(uint(f)%32) ^ S
		Fn3607(m, c, l2, f)
		a = m.M
		Fn3607(m, c, l3, 0)
		a = m.M
		Fn3607(m, c, l4, f)
		a = m.M
		W = *I(p.Add(a, v(u(c))+4))
		X = *I(p.Add(a, u(c)))
		Y = (i(u(W)>>(uint(f)%32)) ^ X) & U
		Z = Y ^ X
		aa = Y<<(uint(f)%32) ^ W
		ab = (i(u(Z)>>(uint(g)%32)) ^ aa) & Q
		ac = ab ^ aa
		ad = ab<<(uint(g)%32) ^ Z
		ae = (i(u(ac)>>(uint(o)%32)) ^ ad) & L
		af = ae<<(uint(o)%32) ^ ac
		ag = ae ^ ad
		ah = af&E ^ i(u(ag)>>(uint(n)%32))
		ai = ah ^ af
		aj = ah<<(uint(n)%32) ^ ag
		ak = (i(u(ai)>>(uint(l)%32)) ^ aj) & A
		*I(p.Add(a, u(c))) = ak ^ aj
		*I(p.Add(a, v(u(c))+4)) = ak<<(uint(l)%32) ^ ai
	}
	t = *I(p.Add(a, v(u(e))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(t)
	w = *I(p.Add(a, v(u(e))+8))
	*B(p.Add(a, u(l1))) = b(w)
	aV = 24
	aY = i(u(t) >> (uint(aV) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(aY)
	x = 16
	aZ = i(u(t) >> (uint(x) % 32))
	*B(p.Add(a, v(u(l1))+6)) = b(aZ)
	aW = 8
	a0 = i(u(t) >> (uint(aW) % 32))
	*B(p.Add(a, v(u(l1))+5)) = b(a0)
	a1 = i(u(w) >> (uint(aV) % 32))
	*B(p.Add(a, v(u(l1))+3)) = b(a1)
	a2 = i(u(w) >> (uint(x) % 32))
	*B(p.Add(a, v(u(l1))+2)) = b(a2)
	a3 = i(u(w) >> (uint(aW) % 32))
	*B(p.Add(a, v(u(l1))+1)) = b(a3)
	m.G0 = e + x
	return
}
func Fn3680(m *base.Module) int32 {
	a := m.M
	var d, b, r, s, e, t, f, w, g, h, x, j, y, l, z, n i
	var A, o, B, c, q i
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17638196, 4)))
	if d != 0 {
		q = d
		goto c
	}
	b = Fn2823(m, 64, 65)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if s != 0 {
		e = 0
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = 20
	e = 1
d:
	if e == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if t != 0 {
		f = 0
		goto e
	}
	*I(p.Add(a, v(u(b))+40)) = 64
	f = 1
e:
	if f == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if w != 0 {
		g = 0
		goto f
	}
	*I(p.Add(a, v(u(b))+44)) = 100
	g = 1
f:
	if g == 0 {
		goto a
	}
	h = 0
	x = *I(p.Add(a, v(u(b))+12))
	if x != 0 {
		j = h
		goto g
	}
	*I(p.Add(a, v(u(b))+12)) = h
	j = 1
g:
	if j == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+20))
	if y != 0 {
		l = 0
		goto h
	}
	*I(p.Add(a, v(u(b))+20)) = 1085
	l = 1
h:
	if l == 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+24))
	if z != 0 {
		n = 0
		goto i
	}
	*I(p.Add(a, v(u(b))+24)) = 1086
	n = 1
i:
	if n == 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(b))+28))
	if A != 0 {
		o = 0
		goto j
	}
	*I(p.Add(a, v(u(b))+28)) = 1087
	o = 1
j:
	if o != 0 {
		c = b
		goto k
	}
a:
	Fn2825(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = 0
k:
	*I(p.Add(a, k[0])) = c
	q = c
c:
	return q
b:
	return 0
}
func Fn3771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, A, n, f, g, h, o, q, r, s, t, C, D, w, j i
	var x, y, k, E, F, G, H, l, d, e, J, b i
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if z == 0 {
		b = c
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, v(u(l0))+12))
	if u(A-n) < u(l1) {
		b = c
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(l1) <= u(g-n) {
		goto c
	}
	if u(g) < u(l1) {
		goto d
	}
	h = g
e:
	o = h << 1
	q = 256
	if u(q) < u(o) {
		goto f
	}
	r = q
g:
	s = -1
	if s < h {
		goto h
	}
	t = s
i:
	C = Fn1491(m, f, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	if C == 0 {
		b = c
		goto a
	}
c:
	if l2 != 0 {
		goto k
	}
	return 1
a:
	return b
d:
	h = l1
	goto e
f:
	r = o
	goto g
h:
	t = r
	goto i
j:
	return 0
k:
	w = *I(p.Add(a, v(u(l0))+4))
	if w != 0 {
		k = w
		goto l
	}
	j = 0
	x = *I(p.Add(a, u(l0)))
	if x == j {
		l = j
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y == 0 {
		l = j
		goto b
	}
	k = y
l:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if E&1 == 0 {
		goto m
	}
	F = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, v(u(l0))+8))
	d = k + F - G
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	e = 1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if J&e == 0 {
		b = e
		goto a
	}
	if d == 0 {
		b = e
		goto a
	}
	*I(p.Add(a, u(l2))) = d - l1
	b = e
	goto a
b:
	d = l
	goto n
m:
	H = *I(p.Add(a, v(u(l0))+8))
	l = k + H
	goto b
}
func Fn3774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, e, h, j, b, k, l, f, n, o, c i
	d = 0
	g = m.G0
	e = g - 16
	m.G0 = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == d {
		c = d
		goto a
	}
	if l1 == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if j&1 != 0 {
		c = d
		goto a
	}
c:
	b = Fn3731(m, 20, 523054, 380)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if b == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	l = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, u(b))) = l
	*I(p.Add(a, v(u(l0))+20)) = b
	f = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + l1
	if l1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+4)) = 0
	c = 1
a:
	m.G0 = e + 16
	return c
b:
	return 0
d:
	*I(p.Add(a, v(u(b))+4)) = f
	n = Fn3770(m, l0, l1, e+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
	goto a
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, b, j, e, k, l, f, n, g, c i
	h = m.G0
	d = h - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	b = Fn3731(m, 20, 523054, 110)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = b
	if b != 0 {
		goto c
	}
	c = 0
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	e = 1
	if l1 == 0 {
		c = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	k = Fn3770(m, l0, l1, d+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	if k != 0 {
		goto d
	}
	Fn3734(m, f, 523054, 120)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, v(u(l0))+20)) = g
	c = g
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	c = e
	goto b
}
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, c, r, d, e, s, f, g, t, h, w, k, x, l i
	var y, z i
	_ = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	o = Fn9564(m, n)
	a = m.M
	if o != 0 {
		return 0
	}
	q = *I(p.Add(a, v(u(l0))+92))
	c = i(u(l1) >> 3)
	if u(c) < u(q) {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+88))
	d = c + 1
	e = Fn3733(m, r, d, 529502, 2072)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	l = 0
d:
	y = *I(p.Add(a, v(u(l0))+96))
	z = Fn9562(m, y)
	a = m.M
	return l
a:
	t = *I(p.Add(a, v(u(l0))+88))
	h = t + c
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	k = 1
	x = i(j(w) | j(k<<(uint(l1&7)%32)))
	*B(p.Add(a, u(h))) = b(x)
	l = k
	goto d
c:
	*I(p.Add(a, v(u(l0))+88)) = e
	f = *I(p.Add(a, v(u(l0))+92))
	g = d - f
	if g == 0 {
		goto e
	}
	base.MemoryFill(m, e+f, i(0), g)
e:
	*I(p.Add(a, v(u(l0))+92)) = d
	goto a
b:
	return 0
}
func Fn4041(m *base.Module) int64 {
	b := m.M
	var l, d, a, n, c, o, q, r i
	var s, e, f, g, h, t, k j
	_ = o
	l = m.G0
	d = 16
	a = l - d
	m.G0 = a
	n = m.G0
	c = n - d
	m.G0 = c
	if a == 0 {
	} else {
		o = Fn9092(m, 0, c)
		b = m.M
		s = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = s
		q = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 4)))
		r = base.I32_div_s(q, i(1000))
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.I64_extend_i32_s(r)
	}
	m.G0 = c + 16
	e = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
	if 0 < e {
		t = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
		k = t + e*1000000
	} else {
		f = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8)))
		g = 0
		if g < f {
			h = f
		} else {
			h = g
		}
		k = h
	}
	m.G0 = a + 16
	return k * 1000
}
func Fn4224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, d, j, k, l, c, n, o, q, r, s, t, e i
	var w i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f == 0 {
		goto c
	}
	g = Fn4223(m, l0, 135, 9582320, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
c:
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if d == 0 {
		goto d
	}
	j = m.T0[d].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 524450, 122, 30296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 167, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return -1
d:
	l = *I(p.Add(a, v(u(b))+40))
	if l == 0 {
		goto b
	}
	c = Fn2906(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	o = Fn1086(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn1088(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return o
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, j, c, k, l, g, n, h, o, e, q, r, s, t, w, x i
	var f, y, z, d i
	_ = z
	b = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	if l0 == b {
		d = b
		goto a
	}
	if l2 < 1 {
		d = b
		goto a
	}
	if l3 == 0 {
		d = b
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = Fn4026(m, k)
	a = m.M
	if l == 0 {
		d = b
		goto a
	}
	g = 0
	n = *I(p.Add(a, v(u(l0))+4))
	h = Fn4362(m, n, base.I64_extend_i32_u(l2))
	a = m.M
	if h == 0 {
		f = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	e = Fn3458(m, o, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if e == 0 {
		f = g
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		f = g
		goto b
	}
	x = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	f = 1
b:
	if l0 == 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+8))
	z = Fn4028(m, y)
	a = m.M
d:
	d = f
a:
	m.G0 = c + 32
	return d
c:
	return 0
}
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, j, e, k, f, g, l, n, h, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	j = *I(p.Add(a, v(u(l0))+72))
	e = Fn3127(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if f != 4 {
		goto c
	}
	g = -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	n = Fn1358(m, l)
	a = m.M
	h = base.I32_div_s(n+7, i(8))
	o = Fn4689(m, b, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		d = g
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	w = *I(p.Add(a, v(u(b))+24))
	x = *I(p.Add(a, v(u(b))+28))
	y = Fn4655(m, r, h, l3, l4, s, t, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = g
		goto b
	}
	A = *I(p.Add(a, v(u(b))+40))
	B = Fn4591(m, h, A, l1, e, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
d:
	if c < 0 {
		d = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	d = 1
b:
	return d
a:
	return 0
c:
	D = Fn4591(m, l4, l3, l1, e, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto d
}
func Fn5242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, c, d, q, h, j, b, f, r, s, t, e, k, w, x i
	var y, z, l, A, B, n, C i
	_ = x
	g = 0
	if l2 != 0 {
		goto e
	}
	c = -1
f:
	d = Fn4781(m, g, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	h = 0
	if h < c {
		goto h
	}
	j = h
i:
	b = g
j:
	if j == b {
		l = d
		goto c
	}
	f = 0
	if l2 == f {
		e = f
		goto b
	}
	if b < 0 {
		e = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if r <= b {
		e = 0
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+b<<2)), 0, 4)))
	e = t
b:
	k = Fn5239(m, l0, l1, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	x = Fn4792(m, d, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = b + 1
	goto j
g:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 525485, 481, 802984)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 34, 524303, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = o
	goto f
a:
	return 0
h:
	j = c
	goto i
c:
	return l
d:
	Fn4796(m, d, 1449)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	goto c
	goto d
}
func Fn5505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, b, h, j, k, e, l, n, o, q, r, s, t, f, w i
	var x, y, c i
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))))
	if j&d != 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 73, 1))))
	if k&2 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 36
	e = 0
	l = *I(p.Add(a, v(u(l0))+28))
	n = m.T0[l].(func(*base.Module, i, i) i)(m, e, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = e
		goto b
	}
c:
	q = Fn5587(m, l1, b+12, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if t == 8 {
		c = 2
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 23
	f = 0
	w = *I(p.Add(a, v(u(l0))+28))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, f, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = f
		goto b
	}
d:
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, w, x, y, z, A, d, B, C, D, k, E, l, n, e i
	var f, g, h, o, q, F, r, s, j, G, H, b i
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l2 != 0 {
		goto e
	}
	if l3 != 0 {
		b = c
		goto a
	}
e:
	if l1 < 1 {
		goto c
	}
	if l1&4096 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = Fn4149(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn1565(m, l0+4, l2, l3, l1, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return base.B2i32(y != 0)
a:
	return b
c:
	if -1 < l3 {
		d = l3
		goto f
	}
	A = Fn9478(m, l2)
	a = m.M
	d = A
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = Fn1068(m, B, l2, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		b = c
		goto a
	}
	k = 1
	switch l1 + 2 {
	case 0:
		goto g
	case 1:
		b = k
		goto a
	default:
	}
	H = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = l1
	b = k
	goto a
b:
	return 0
g:
	if l2 != 0 {
		goto h
	}
	j = 19
d:
	G = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = j
	return 1
h:
	if -1 < d {
		l = d
		goto i
	}
	E = Fn9478(m, l2)
	a = m.M
	l = E
i:
	n = 0
	e = l2
	f = l
	g = n
	h = n
j:
	if f < 1 {
		goto k
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if -1 < o {
		goto l
	}
	q = 1
m:
	F = Fn3553(m, o&255, 2048)
	a = m.M
	if F != 0 {
		goto n
	}
	r = 1
o:
	e = e + 1
	f = f + -1
	g = r
	h = q
	goto j
k:
	if h == 0 {
		goto p
	}
	j = 20
	goto d
l:
	q = h
	goto m
n:
	r = g
	goto o
p:
	if g != 0 {
		goto q
	}
	s = 19
r:
	j = s
	goto d
q:
	s = 22
	goto r
}
func Fn6442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, k, b, e, l, n, o, q, r, f, g, d, s, t, w, h i
	var x, j i
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	e = -1
	*I(p.Add(a, v(u(b))+8)) = e
	if l4 == c {
		f = e
		g = c
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	n = m.T0[l4].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, l, b+12, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	j = 0
d:
	m.G0 = b + 16
	return j
b:
	d = Fn6757(m, l1, l2, g, f, l5, l6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		h = c
		goto e
	}
	t = Fn5571(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = t
e:
	Fn5624(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = h
	goto d
c:
	q = *I(p.Add(a, v(u(b))+8))
	r = *I(p.Add(a, v(u(b))+12))
	f = q
	g = r
	goto b
a:
	return 0
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, d, j, k, l, e, n, b, o, q, r, s, t, w i
	var x, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = Fn2058(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = base.I32_div_s(g+7, i(8))
	if d != l4 {
		goto c
	}
	if u(d) <= u(l3) {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 525656, 529, 300139)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2574(m, 57, 142, 453104, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	b = Fn1416(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		c = e
		goto b
	}
	q = Fn1997(m, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn1420(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if q == 0 {
		c = e
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+16))
	w = Fn2029(m, l2, l4, t, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = base.B2i32(0 < w)
b:
	return c
a:
	return 0
}
func Fn7143(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, f, g, h, j, l, b, n, k, o, a i
	d = 0
	if l0 == d {
		a = d
		goto a
	}
	if l1&135 != 0 {
		goto d
	}
	return 1
a:
	return a
d:
	if l1&2 == 0 {
		goto e
	}
	e = l1 & 1
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = 0
	h = base.B2i32(e == 0) & base.B2i32(f != g)
	if e == g {
		b = h
		goto c
	}
	if f != 0 {
		goto b
	}
	b = h
c:
	n = base.B2i32(l1&4 == 0)
	k = n & b
	if l1&4 == 0 {
		a = k
		goto a
	}
	if b == 0 {
		a = k
		goto a
	}
f:
	o = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a = base.B2i32(o != 0)
	goto a
g:
	if l1&4 == 0 {
		a = j
		goto a
	}
	goto f
b:
	l = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = base.B2i32(l != 0)
	goto c
e:
	j = 1
	if l1&j == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, d, b, f, c, g, h, j, k, l, n, o, q i
	if l0 != 0 {
		goto e
	}
	d = 0
f:
	if l1&3 == 0 {
		goto d
	}
	b = Fn3731(m, 56, 522689, 460)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	c = Fn1365(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	if c == 0 {
		goto c
	}
	h = Fn1373(m, c, 65537)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 2
	*I(p.Add(a, v(u(b))+12)) = 2048
	*I(p.Add(a, v(u(b))+8)) = l2
	k = Fn7239(m, b, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	return b
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = e
	goto f
d:
	return 0
b:
	Fn3734(m, b, 522689, 480)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	return 0
c:
	n = *I(p.Add(a, v(u(b))+16))
	Fn1363(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, n, f, e, g, o, a, q, r, s, t, w, h, j, k, l i
	var x, c i
	_ = w
	d = 0
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if n == -1 {
		c = d
		goto a
	}
	f = *I(p.Add(b, u(l1)))
	e = 0
	if f == e {
		a = e
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		a = e
		goto b
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 4, 4)))
	a = o
b:
	if a == 0 {
		c = d
		goto a
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(b, u(l1)))
	s = Fn2745(m, q, r)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		c = d
		goto a
	}
	w = base.B2i32(a == 0)
	if a == 0 {
		goto d
	}
	h = 4
	base.MemoryCopy(m, l0+h, l1+h, a)
d:
	if a == 0 {
		goto e
	}
	j = 36
	base.MemoryCopy(m, l0+j, l1+j, a)
e:
	if a == 0 {
		goto f
	}
	k = 68
	base.MemoryCopy(m, l0+k, l1+k, a)
f:
	if a == 0 {
		goto g
	}
	l = 100
	base.MemoryCopy(m, l0+l, l1+l, a)
g:
	x = *I(p.Add(b, v(u(l1))+132))
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 132, 4))) = x
	c = 1
a:
	return c
c:
	return 0
}
func Fn7394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, n, d, c, f, o, q, j, k, r, e, l, s, g i
	h = -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	d = l3
	c = n + l1 + h
	f = 0
	for {
		if d == 0 {
			break
		}
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+h+d)), 0, 1))))
		j = o + f&255 + q
		*B(p.Add(a, u(c))) = b(j)
		k = -1
		d = d + k
		c = c + k
		f = i(u(j) >> 8)
		continue
		break
	}
	if f&255 == 0 {
	} else {
		r = *I(p.Add(a, v(u(l0))+132))
		e = 0
		for {
			if l3-r == e {
				break
			}
			l = c + e
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			g = s + 1
			*B(p.Add(a, u(l))) = b(g)
			if g&255 == g {
				break
			}
			e = e + -1
			continue
			break
		}
	}
	return
}
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, b, c, h, k, l, n, o, d i
	var f, q, r j
	e = 0
	g = m.G0
	b = g - 80
	m.G0 = b
	if l1&2 == 0 {
		d = e
		goto a
	}
	if l0 == 0 {
		d = e
		goto a
	}
	c = b + 32
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = k
	*I(p.Add(a, v(u(c))+8)) = h
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = 142840
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = l
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = r
	n = m.T0[l2].(func(*base.Module, i, i) i)(m, b+32, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
a:
	m.G0 = b + 80
	return d
b:
	return 0
}
func Fn7766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	e = *I(p.Add(a, u(l0)))
	c = 8
	f = i(u(e) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(f)
	g = i(*H(p.Add(a, v(u(l0))+2)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))) = b(g)
	h = i(*B(p.Add(a, v(u(l0))+3)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(j)
	k = *I(p.Add(a, v(u(l0))+4))
	l = i(u(k) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))) = b(l)
	n = i(*H(p.Add(a, v(u(l0))+6)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))) = b(n)
	o = i(*B(p.Add(a, v(u(l0))+7)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))) = b(q)
	r = *I(p.Add(a, v(u(l0))+8))
	s = i(u(r) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))) = b(s)
	t = i(*H(p.Add(a, v(u(l0))+10)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))) = b(t)
	w = i(*B(p.Add(a, v(u(l0))+11)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(x)
	y = *I(p.Add(a, v(u(l0))+12))
	z = i(u(y) >> (uint(c) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))) = b(z)
	A = i(*H(p.Add(a, v(u(l0))+14)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 1))) = b(A)
	C = i(*B(p.Add(a, v(u(l0))+15)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))) = b(C)
	return
}
func Fn7802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, f, V, F, G, e, H, k, o, l, q, n, r, c, s, K i
	var W, L, X, d, Y, N, t, w, x, g, O, Z, P, aa, y, z i
	var A, C, h, Q, ab, ac, R, D, S, E, T, ad i
	var ae, af, ag, ah j
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = V
	F = 1073741824
	if u(l3) < u(F) {
		G = l3
	} else {
		G = F
	}
	e = l0 + 32
	H = l0 + 128
	o = l1
	q = l2
	r = l3
	s = G
	k = o
	l = q
	n = r
	c = s
	for {
		if n == 0 {
			break
		}
		if u(n) < u(c) {
			break
		}
		K = f + 12
		W = i(*B(p.Add(a, v(u(l0))+80)))
		L = 1
		X = m.G0
		d = X - 16
		m.G0 = d
		Y = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
		N = Y & 7
		if i(u(W)>>(uint(L)%32))&L != 0 {
			z = l
			A = k
			C = c
			h = N
			for {
				if C == 0 {
					S = h
					break
				}
				if h != 0 {
				} else {
					ag = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ag
					Fn3606(m, d+8, H, 1)
					a = m.M
					ah = *J(p.Add(a, v(u(d))+8))
					*J(p.Add(a, u(e))) = ah
				}
				Q = e + h
				ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
				ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
				R = ab ^ ac
				*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(R)
				*B(p.Add(a, u(Q))) = b(R)
				D = 1
				z = z + D
				A = A + D
				C = C + -1
				h = (h + D) & 7
				continue
				break
			}
		} else {
			t = l
			w = k
			x = c
			g = N
			for {
				if x == 0 {
					S = g
					break
				}
				if g != 0 {
				} else {
					ae = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ae
					Fn3606(m, d+8, H, 1)
					a = m.M
					af = *J(p.Add(a, v(u(d))+8))
					*J(p.Add(a, u(e))) = af
				}
				O = e + g
				Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
				P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
				*B(p.Add(a, u(O))) = b(P)
				aa = Z ^ P
				*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(aa)
				y = 1
				t = t + y
				w = w + y
				x = x + -1
				g = (g + y) & 7
				continue
				break
			}
		}
		*I(p.Add(a, u(K))) = S
		m.G0 = d + 16
		E = n - c
		if u(E) < u(c) {
			T = E
		} else {
			T = c
		}
		o = k + c
		q = l + c
		r = E
		s = T
		k = o
		l = q
		n = r
		c = s
		continue
		break
	}
	ad = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(l0))+108)) = ad
	m.G0 = f + 16
	return 1
}
func Fn8015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n, o, q i
	var r, s j
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn7996(m, b+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = Fn7936(m, l0, b+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < n {
		goto c
	}
	o = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, o, q&2147483647)
	a = m.M
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9686128
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
	m.G0 = b + 16
	return c
a:
	return 0
b:
	g = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, l&2147483647)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn8428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, D, f, c, o, E, q, F, r, G, g, s, H, t i
	var J, w, h, j, k, x, y, z, A, C, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == b {
		return 1
	}
	e = d + 144
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 155, 1))))
	if f < 0 {
		goto c
	}
	c = f
d:
	if c != 1 {
		goto e
	}
	o = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f < o {
		goto f
	}
	q = e
g:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if F == 42 {
		n = o
		goto a
	}
e:
	r = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 155, 1))))
	if g < r {
		goto h
	}
	s = g
i:
	if c != s {
		n = r
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f < 0 {
		goto j
	}
	t = e
k:
	J = *I(p.Add(a, v(u(b))+144))
	if g < 0 {
		goto l
	}
	w = b + 144
m:
	h = 0
	if c == h {
		l = h
		goto b
	}
	j = t
	k = w
	x = c
n:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if y != z {
		goto o
	}
	A = 1
	C = x + -1
	if C != 0 {
		j = j + A
		k = k + A
		x = C
		goto n
	}
	l = h
b:
	n = base.B2i32(l == 0)
a:
	return n
c:
	c = D
	goto d
f:
	q = E
	goto g
h:
	s = G
	goto i
j:
	t = H
	goto k
l:
	w = J
	goto m
o:
	l = y - z
	goto b
}
func Fn8685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, r, l, f, g, n, d, s, t, w, o, q, x, y i
	var z i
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
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = t
	w = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(w)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9702768
	q = d + 13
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
	*I(p.Add(a, v(u(l0))+v(k[1]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8715(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = 72
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9701904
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
	*I(p.Add(a, v(u(l0))+v(k[1]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, q, l, f, g, d, r, s, n, o, t, w, x i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(j+-4072) <= 4294963207 {
		goto b
	}
	f = j
	g = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f + 16
	d = g + f
	r = 73
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+15)), 0, 1))) = b(base.B2i32(s != 0))
	n = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9698568
	o = d + 13
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	w = t&61440 | 1344
	*H(p.Add(a, u(o))) = h(w)
	return n
d:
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
	c = Fn9055(m, 4096)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	*I(p.Add(a, u(c))) = e
	*I(p.Add(a, v(u(l0))+v(k[1]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = 74
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9699020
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
	*I(p.Add(a, v(u(l0))+v(k[1]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn8723(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = 75
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(t)
	o = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9700100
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
	*I(p.Add(a, v(u(l0))+v(k[1]))) = c
	f = l
	g = c
	goto c
a:
	return 0
}
func Fn9286(m *base.Module, l0 float64, l1 int32) float64 {
	var c, e, a d
	var f, g, h, j, b i
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			e = base.F64_mul(l0, d(2.004168360008973e-292))
			if u(l1) <= 4294965304 {
				h = -2960
				if u(h) < u(l1) {
					j = l1
				} else {
					j = h
				}
				a = base.F64_mul(e, d(2.004168360008973e-292))
				b = j + 1938
			} else {
				a = e
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, d(8.98846567431158e+307))
		if 2047 <= u(l1) {
			f = 3069
			if u(l1) < u(f) {
				g = l1
			} else {
				g = f
			}
			a = base.F64_mul(c, d(8.98846567431158e+307))
			b = g + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn9931(m *base.Module, l0 int32) float64 {
	a := m.M
	var j, e, k, l, n, o, q, f, c, r, s, t, w, x, y, z i
	var g, A i
	var C, h d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+116))
	if n != 0 {
		goto b
	}
	f = 8
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+f)), 0, 4)))
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	g = l0 + 105
	h = d(0)
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	return h
a:
	return d(0)
b:
	f = 4
	goto c
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 128, 4)))
	C = m.T0[y].(func(*base.Module, i) d)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = c + 106
	h = C
	goto e
}
func Fn9968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, e, n, o, c, f, g, q, r, s, h, t, w, j, x i
	var y, z, k i
	d = 0
	l = m.G0
	e = l - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if n == d {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	c = d
	f = o
	g = 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4)))
	r = Fn17312(m, q, l1, e+15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	if r != 0 {
		goto f
	}
	h = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+c)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	if w == 0 {
		goto b
	}
	j = g + 1
	x = *I(p.Add(a, v(u(l0))+128))
	if u(x) <= u(j) {
		goto a
	}
	c = c + 4
	f = h
	g = j
	goto d
c:
	m.G0 = e + 16
	return k
b:
	k = 0
	goto c
a:
	z = 1
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	goto b
f:
	y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	k = 1
	goto c
e:
	return 0
}
func Fn10045(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, d, l, e, n, o, q, c, f, g, r i
	h = m.G0
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(l-e) < 24 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 24
	c = e
b:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9731736
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	r = base.B2i32(u(g) < 19) & i(base.Ui32(i(414848))>>(uint(g)%32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(r)
c:
	return c
a:
	n = Fn52150(m, d, 24)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn11070(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var g, b, e, h, j, k, l, f, n, o, q, r, s, t, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	if base.F64_lt(l1, d(-9.223372036854776e+18)) == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 128
	e = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, b+e, e, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 16
	return c
c:
	if base.F64_gt(l1, d(9.223372036854775e+18)) == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = -129
	f = 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l0, b+f, f, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
a:
	return 0
d:
	s = Fn11071(m, l0, base.I64_trunc_sat_f64_s(l1), b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
}
func Fn11428(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9774432
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+216)) = c
		*B(p.Add(a, v(u(l0))+220)) = b(c)
		g = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+196)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		j = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	k = i(*B(p.Add(a, v(u(l0))+176)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		l = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, l)
		a = m.M
	}
	Fn9018(m, l0, 224)
	a = m.M
	return
}
func Fn11440(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9774432
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+216)) = c
		*B(p.Add(a, v(u(l0))+220)) = b(c)
		g = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+196)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		j = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	k = i(*B(p.Add(a, v(u(l0))+176)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		l = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, l)
		a = m.M
	}
	Fn9018(m, l0, 240)
	a = m.M
	return
}
func Fn11446(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9774432
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+216)) = c
		*B(p.Add(a, v(u(l0))+220)) = b(c)
		g = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+196)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		j = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	k = i(*B(p.Add(a, v(u(l0))+176)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		l = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, l)
		a = m.M
	}
	Fn9018(m, l0, 224)
	a = m.M
	return
}
func Fn11493(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9774432
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+216)) = c
		*B(p.Add(a, v(u(l0))+220)) = b(c)
		g = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+196)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		j = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	k = i(*B(p.Add(a, v(u(l0))+176)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		l = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	return l0
}
func Fn11494(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, d, j, k, e, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9774432
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+216)) = c
		*B(p.Add(a, v(u(l0))+220)) = b(c)
		g = *I(p.Add(a, v(u(l0))+204))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+204)) = 0
	}
	h = i(*B(p.Add(a, v(u(l0))+196)))
	if h != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		j = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	k = i(*B(p.Add(a, v(u(l0))+176)))
	if k != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		l = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, l)
		a = m.M
	}
	Fn9018(m, l0, 248)
	a = m.M
	return
}
func Fn11580(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n, o, q, r, s, t, w, x i
	var y, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	e = m.T0[l].(func(*base.Module, i, i, i) i)(m, d, c+8, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		f = j(-9223372036854775807 - 1)
		goto c
	}
	if l1 != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+12))
	if q != 1 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if w == 0 {
		goto d
	}
a:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(x)
d:
	y = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	f = y
c:
	m.G0 = c + 48
	return f
b:
	return 0
}
func Fn12070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, k, c, l, n, o, q, r, d, s, t, w i
	var x, y, z, A, C, D, E i
	var F j
	_, _, _, _, _, _, _ = g, q, s, w, y, A, D
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	b = *I(p.Add(a, v(u(l0))+80))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	g = Fn28764(m, l2, 1475751, 5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	m.T0[n].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn28764(m, l2, 1475947, 12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	s = Fn28765(m, l2, base.I64_extend_i32_u(b-base.B2i32(e != d)-base.B2i32(b != d)&(f^1)))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9813(m, l2, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	F = j(*B(p.Add(a, v(u(l0))+104)))
	y = Fn28765(m, l2, F)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9813(m, l2, 41)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9813(m, l2, 41)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
}
func Fn12074(m *base.Module, l0 int32) int64 {
	a := m.M
	var e, f, g, h, k, l, n i
	var b d
	var c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	b = m.T0[f].(func(*base.Module, i) d)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if h != 0 {
		c = 0
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if k != 1 {
		goto c
	}
	if base.F64_lt(b, d(0)) != 0 {
		goto d
	}
	if base.F64_ge(b, d(1.844674407370955e+19)) == 0 {
		goto e
	}
d:
	Fn13471(m, l0, 984066)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
b:
	return c
c:
	if base.F64_le(b, d(-9.223372036854776e+18)) != 0 {
		goto f
	}
	if base.F64_gt(b, d(9.223372036854775e+18)) == 0 {
		goto g
	}
f:
	Fn13471(m, l0, 774777)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	return base.I64_trunc_sat_f64_u(b)
g:
	c = base.I64_trunc_sat_f64_s(b)
	goto b
}
func Fn12250(m *base.Module, l0 int32, l1 int32) {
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
	Fn12966(m, l0, j)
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
func Fn12271(m *base.Module, l0 int32, l1 int32) {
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
	Fn12954(m, l0, j)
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
func Fn13070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, e, F, G, f, H, K, g, h, L, N, O, k, d, P, c i
	var Q, l, n, o, q, R, S, r, s, t, w, x, y, T i
	var U, z, A, C, D, V j
	E = m.G0
	e = E - 48
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 236, 4)))
	f = m.T0[G].(func(*base.Module, i, i) i)(m, l0, e+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	K = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1764, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 4528, 8)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i, i, j))(m, h, l1, U)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = z
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = z
	d = e + 8
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if Q == k {
		goto c
	}
	n = 1
d:
	o = 8
	q = 4
	R = Fn65711(m, l1, d, n, c+o, c+q)
	a = m.M
	*B(p.Add(a, v(u(l1))+28)) = b(R)
	*I(p.Add(a, v(u(l1))+8)) = 0
	*J(p.Add(a, u(l1))) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(l1))+24)) = S
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	C = 86400
	D = base.I64_div_s(A, C)
	r = base.I32_wrap_i64(A - D*C)
	s = 3600
	t = base.I32_div_s(r, s)
	*I(p.Add(a, v(u(l1))+12)) = t
	w = r - t*s
	x = 60
	y = base.I32_div_s(base.I32_extend16_s(w), x)
	*I(p.Add(a, v(u(l1))+16)) = base.I32_extend16_s(y)
	*I(p.Add(a, v(u(l1))+20)) = base.I32_extend16_s(w - y*x)
	Fn65706(m, base.I64_extend32_s(D), l1, l1+q, l1+o)
	a = m.M
e:
	*I(p.Add(a, v(u(l1))+32)) = 1
	m.G0 = c + 16
b:
	m.G0 = e + 48
	return f
a:
	return 0
f:
	*I(p.Add(a, v(u(l1))+12)) = l
	T = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(l1))+16)) = T
	V = *J(p.Add(a, v(u(d))+20))
	*J(p.Add(a, v(u(l1))+20)) = V
	goto e
c:
	l = *I(p.Add(a, v(u(d))+12))
	if u(l) <= 23 {
		goto f
	}
	n = -1
	goto d
}
func Fn13166(m *base.Module, l0 int32) int64 {
	a := m.M
	var O, bK, d, bL, n, c, at, bM, au, av, t, P, l, f, bN, aw i
	var bO, ax, q, e, ay, z, bP, g, az, Q, h, aA, aB, R, aC, S i
	var aD, T, bQ, bR, aE, aF, aG, aH, aI, bS, r, aJ, o, aK, U, aL i
	var V, bT, aM, aN, aO, bU, aP, A, aQ, bV, W, X, bW, s, aR, Y i
	var aS, aT, aU, aV, aW, aX, aY, Z, w, E, bX, aZ, a0, a1, bY, aa i
	var a2, a3, a4, a5, C, bZ, ab, F, ac, a6, ad, ae, b0, af, a7, a8 i
	var a9, ba, bb, bc, bd, D, x, be, bf, b1, b2, bg, bh, G, H, b3 i
	var bi, bj, ag, bk, bl, bm, bn, bo, bp, ah, bq, b4, br, ai, bs, y i
	var bt, bu, aj, bv, ak, bw, al, b5, b6, am, an, bx, by, ao, bz, b7 i
	var bA, ap, bB, bC, b8, b9 i
	var K, bD, ca, aq, bE, ar, as, bF, bG, L, bH, bI, N, bJ, cb j
	_, _, _, _ = bP, bX, bY, b8
	O = 0
	bK = m.G0
	d = bK - 64
	m.G0 = d
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = O
	*I(p.Add(a, v(u(d))+24)) = d + 28
	*I(p.Add(a, v(u(d))+16)) = 9
	*B(p.Add(a, v(u(d))+20)) = b(O)
	*J(p.Add(a, v(u(d))+8)) = 1
	n = l0 + 120
	c = d + 8
	at = base.I32_div_s(i(1), i(9))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	au = 8
	av = 9
	t = base.I32_div_s(bM+au, av)
	P = *I(p.Add(a, u(n)))
	l = base.I32_div_s(P+au, av)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto r
	case 1, 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ay = f - l
	z = l + at
	bP = base.B2i32(f < z)
	if f < z {
		goto v
	}
	g = O
w:
	if -1 < g+P {
		goto x
	}
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = az
	*B(p.Add(a, v(u(c))+12)) = b(az)
	*J(p.Add(a, u(c))) = 1
e:
	if bL != 1 {
		goto y
	}
	H = d + 8
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if b3 != 0 {
		ar = 0
		goto f
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	bj = *I(p.Add(a, u(H)))
	if 1 <= bj {
		goto z
	}
	bn = bi
	bE = 0
A:
	*J(p.Add(a, u(d))) = bE
	bo = 0
	bp = *I(p.Add(a, v(u(H))+4))
	if bp < 1 {
		ai = bo
		goto g
	}
	ah = bn
	bq = bp + 9
B:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if b4 == 0 {
		goto C
	}
	bs = 1
D:
	bC = bs
E:
	b8 = Fn28811(m, n, 30, bC)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto F
	}
	cb = *J(p.Add(a, u(d)))
	m.G0 = d + 64
	return cb
r:
	q = 10
	goto b
u:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bO != 0 {
		goto G
	}
	ax = 10
H:
	q = ax
	goto b
t:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bN != 0 {
		goto I
	}
	aw = 0
J:
	q = aw
	goto b
s:
	q = 5
	goto b
I:
	aw = 10
	goto J
G:
	ax = 0
	goto H
x:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if f < z {
		goto K
	}
	h = at
L:
	if c == n {
		aF = Q
		goto M
	}
	if h < t {
		goto N
	}
	aA = h
O:
	aB = 2
	R = aA<<(uint(aB)%32) + l<<(uint(aB)%32)
	if R < 1 {
		goto P
	}
	aC = R + Q
	S = R + e + -4
Q:
	aD = -4
	T = aC + aD
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bQ
	if u(Q) < u(T) {
		aC = T
		S = S + aD
		goto Q
	}
P:
	bR = i(*B(p.Add(a, v(u(n))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(bR)
	if f < l {
		goto R
	}
	aE = l
S:
	*I(p.Add(a, u(c))) = aE * 9
	aF = e
M:
	if h <= t {
		goto T
	}
	if f < z {
		goto U
	}
	aG = z
V:
	aH = (aG - (l + t)) << 2
	if aH == 0 {
		G = g
		goto h
	}
	aI = 2
	base.MemoryFill(m, e+l<<(uint(aI)%32)+t<<(uint(aI)%32), i(0), aH)
	G = g
h:
	*I(p.Add(a, v(u(c))+4)) = G
	goto e
v:
	g = ay * 9
	goto w
K:
	h = ay
	goto L
N:
	aA = t
	goto O
R:
	aE = f
	goto S
T:
	bS = *I(p.Add(a, v(u(n))+4))
	if bS <= g {
		G = g
		goto h
	}
	r = h + l
	aJ = r<<2 + -4
	o = e + aJ
	aK = h * 9
	if g != aK {
		goto W
	}
	U = aF + aJ
	if q == 5 {
		goto X
	}
	if q != 0 {
		goto c
	}
	aL = t - h
	if aL < 1 {
		goto c
	}
	V = U + aL<<2
Y:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if bT != 0 {
		goto i
	}
	aM = V + -4
	if u(aM) <= u(U) {
		goto c
	}
	V = aM
	goto Y
U:
	aG = f
	goto V
d:
	if t <= h {
		goto j
	}
	if u(P+16) < 17 {
		goto Z
	}
	aR = r
aa:
	if g != 0 {
		goto ab
	}
	Y = aR
ac:
	if f <= Y {
		goto j
	}
	aS = 2
	aT = Y << (uint(aS) % 32)
	aU = e + aT
	aV = aU + 4
	aW = f<<(uint(aS)%32) + e
	if u(aW) < u(aV) {
		goto ad
	}
	aX = aW
ae:
	aY = (e^-1-aT+aX)&-4 + 4
	if aY == 0 {
		goto j
	}
	base.MemoryFill(m, aU, i(0), aY)
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if 999999999 < Z {
		goto af
	}
	if Z != 0 {
		D = s
		x = g
		goto a
	}
	ad = s
ag:
	if ad == e {
		goto ah
	}
	ae = ad + -4
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if b0 != 0 {
		D = ae
		x = g
		goto a
	}
	ad = ae
	goto ag
ai:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = bW + 1
	s = o
	goto d
i:
	if 1 <= r {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	s = o + 4
	goto d
W:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u((aK+(g^-1))<<2+i(k[2]))), 0, 4)))
	A = base.I32_div_s(bU, aP)
	aQ = 10
	bV = base.I32_div_s(A, aQ)
	W = A - bV*aQ
	if q < W {
		goto aj
	}
	if q != 5 {
		X = A
		goto l
	}
	if W != 5 {
		X = A
		goto l
	}
aj:
	X = A + 10
l:
	*I(p.Add(a, u(o))) = (X - W) * aP
	s = o
	goto d
c:
	if h != 0-l {
		s = o
		goto d
	}
	aO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aO
	*B(p.Add(a, v(u(c))+12)) = b(aO)
	*J(p.Add(a, u(c))) = 1
	goto e
X:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if 599999999 < aN {
		goto i
	}
	if 99999999 < u(aN+-500000000) {
		goto c
	}
	goto i
Z:
	aR = 1
	goto aa
ab:
	Y = r
	goto ac
ad:
	aX = aV
	goto ae
a:
	be = *I(p.Add(a, u(c)))
	bf = base.I32_rem_s(be, i(9))
	if bf == 0 {
		goto m
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(bf<<2+i(k[2]))), 0, 4)))
	if b1 < b2 {
		goto m
	}
	*I(p.Add(a, u(c))) = be + 1
m:
	bg = 0
	if bg < x {
		goto ak
	}
	bh = bg
al:
	G = bh
	goto h
af:
	*I(p.Add(a, u(s))) = Z + -1000000000
	w = s + -4
am:
	if u(w) < u(e) {
		goto an
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bX = base.B2i32(999999998 < E)
	if 999999998 < E {
		goto ao
	}
	aZ = 1
ap:
	*I(p.Add(a, u(w))) = aZ + E
	if 999999998 < E {
		w = w + -4
		goto am
	}
	D = w + 0
	x = g
	goto a
an:
	a0 = l << 2
	a1 = h + -1
	bY = base.B2i32(r < f)
	if r < f {
		goto aq
	}
	aa = a1
ar:
	a2 = 0
	if a2 < aa {
		goto as
	}
	a3 = a2
at:
	a4 = a3 << 2
	a5 = e + a0 + a4
	if 1 <= a4+a0 {
		goto au
	}
	F = a5
av:
	if r < f {
		goto aw
	}
	ac = a1 * 9
ax:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 1
	a6 = *I(p.Add(a, u(c)))
	if a6 < f*9 {
		goto ay
	}
	D = F
	x = ac
	goto a
ao:
	aZ = -999999999
	goto ap
aq:
	aa = h
	goto ar
as:
	a3 = aa
	goto at
au:
	C = a5
az:
	if u(e+f<<2) <= u(C) {
		goto aA
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = bZ
aA:
	ab = C + -4
	if u(e) < u(ab) {
		C = ab
		goto az
	}
	F = ab
	goto av
aw:
	ac = g
	goto ax
ay:
	*I(p.Add(a, u(c))) = a6 + 1
	D = F
	x = ac
	goto a
ah:
	af = 0
	*B(p.Add(a, v(u(c))+12)) = b(af)
	*I(p.Add(a, u(c))) = 1
	if af < g {
		goto aB
	}
	a7 = af
aC:
	*I(p.Add(a, v(u(c))+4)) = a7
	if h < 0 {
		goto n
	}
	a8 = 2
	a9 = r << (uint(a8) % 32)
	ba = l << (uint(a8) % 32)
	bb = a9 - ba
	if u(e-ba+a9) < u(bb) {
		goto aD
	}
	bc = bb
aE:
	bd = bc + 4
	if bd == 0 {
		goto n
	}
	base.MemoryFill(m, e, i(0), bd)
n:
	goto e
aB:
	a7 = g
	goto aC
aD:
	bc = 0
	goto aE
ak:
	bh = x
	goto al
y:
	y = d + 8
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	bu = *I(p.Add(a, u(y)))
	if bu < 1 {
		goto aF
	}
	aj = bt
	bv = bu + 9
	as = 0
aG:
	if as < -9223372036 {
		goto o
	}
	bF = as * 1000000000
	bG = j(*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))))
	if bF < bG|j(-9223372036854775807-1) {
		goto o
	}
	L = bF - bG
	ak = aj + 4
	bw = bv + -9
	if 9 < bw {
		aj = ak
		bv = bw
		as = L
		goto aG
	}
	al = i(*B(p.Add(a, v(u(y))+12)))
	if al != 0 {
		am = ak
		an = al
		N = L
		goto p
	}
	if L == j(-9223372036854775807-1) {
		bI = 9223372036854775807
		goto q
	}
	am = ak
	an = al
	N = L
p:
	if an&1 != 0 {
		goto aH
	}
	bJ = 0 - N
aI:
	*J(p.Add(a, u(d))) = bJ
	bx = 0
	by = *I(p.Add(a, v(u(y))+4))
	if by < 1 {
		ap = bx
		goto k
	}
	ao = am
	bz = by + 9
aJ:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if b7 == 0 {
		goto aK
	}
	bB = 1
aL:
	bC = bB
	goto E
g:
	bs = ai
	goto D
f:
	*J(p.Add(a, u(d))) = ar
	ai = 2
	goto g
z:
	ag = bi
	bk = bj + 9
	K = 0
aM:
	bD = -1
	if 18446744073 < v(K) {
		ar = bD
		goto f
	}
	ca = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))))
	aq = K*1000000000 + ca
	if v(aq) < v(K) {
		ar = bD
		goto f
	}
	bl = ag + 4
	bm = bk + -9
	if 9 < bm {
		ag = bl
		bk = bm
		K = aq
		goto aM
	}
	bn = bl
	bE = aq
	goto A
C:
	br = bq + -9
	if 9 < br {
		ah = ah + 4
		bq = br
		goto B
	}
	ai = bo
	goto g
k:
	bB = ap
	goto aL
aF:
	b6 = i(*B(p.Add(a, v(u(y))+12)))
	am = bt
	an = b6
	N = 0
	goto p
q:
	*J(p.Add(a, u(d))) = bI
	ap = 2
	goto k
o:
	b5 = i(*B(p.Add(a, v(u(y))+12)))
	if b5 != 0 {
		goto aN
	}
	bH = 9223372036854775807
aO:
	bI = bH
	goto q
aN:
	bH = j(-9223372036854775807 - 1)
	goto aO
aH:
	bJ = N
	goto aI
aP:
	ap = bx
	goto k
aK:
	bA = bz + -9
	if 9 < bA {
		ao = ao + 4
		bz = bA
		goto aJ
	}
	goto aP
F:
	return 0
}
func Fn13678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, s, c, t, w, x i
	var y, z, A, d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = e
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(f)
	g = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l0))+44)) = g
	y = *J(p.Add(a, v(u(l1))+48))
	*J(p.Add(a, v(u(l0))+48)) = y
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(h)
	k = i(*B(p.Add(a, v(u(l0))+111)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	n = k | l
	*B(p.Add(a, v(u(l0))+111)) = b(n)
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	if c == 0 {
		goto c
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	d = z
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = d
c:
	return 0
b:
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	A = m.T0[w].(func(*base.Module, i) j)(m, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = A
		goto d
	}
a:
	return 0
}
func Fn13963(m *base.Module, l0 int32) {
	a := m.M
	var h, c, x, j, e, k, l, n, o, d, q, y, z, A, B, C i
	var f, b, g, r, D, s, t, w i
	_, _ = x, D
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	x = base.B2i32(c < 0)
	if c < 0 {
		j = h
	} else {
		j = c
	}
	if j == 0 {
		w = c
	} else {
		e = l0 + 8
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		if c < 0 {
			l = k
		} else {
			l = e
		}
		n = h
		o = c
		d = l
		q = k
		for {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
			if -1 < y {
				f = n
				b = o
				g = q
			} else {
				z = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
				Fn9058(m, z)
				a = m.M
				A = *I(p.Add(a, v(u(l0))+12))
				B = *I(p.Add(a, v(u(l0))+8))
				C = *I(p.Add(a, v(u(l0))+4))
				f = A
				b = C
				g = B
			}
			r = d + 80
			D = base.B2i32(b < 0)
			if b < 0 {
				s = g
			} else {
				s = e
			}
			if b < 0 {
				t = f
			} else {
				t = b
			}
			if r != s+t*80 {
				n = f
				o = b
				d = r
				q = g
				continue
			}
			break
			break
		}
		w = b
	}
	if w < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn14569(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, e, f, b, c, k, g, l, n, o, q, r, s, t, w i
	var x, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if d == 0 {
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 493, 1))))
	if j != 0 {
		goto a
	}
d:
	e = *I(p.Add(a, v(u(l0))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto e
	}
	b = f
	c = e + 4
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+i(u(g)>>3))), 0, 1))))
	if i(u(l)>>(uint(g&7)%32))&1 == 0 {
		goto b
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 252 {
		goto b
	}
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 296, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if 70000 < u(w) {
		goto a
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h != 0 {
		b = h
		c = c + 4
		goto f
	}
e:
	return 0
a:
	return 1
c:
	return 0
}
func Fn14582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s, e, c, E, f, t, F, G, H, K, w, x, n, L i
	var y, g, d, N, h, z, O, P, Q, R, A, C, o, S, D i
	var k, l j
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1784, 4)))
	*I(p.Add(a, v(u(l0))+1784)) = q
	if r == q {
	} else {
		Fn9058(m, r)
		a = m.M
	}
	s = 0
	*B(p.Add(a, v(u(l0))+1780)) = b(s)
	if l1 == s {
	} else {
		e = *I(p.Add(a, v(u(l0))+1768))
		if e == 0 {
		} else {
			c = e + 20
			E = m.G0
			f = E - 16
			m.G0 = f
			t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
			F = *I(p.Add(a, v(u(c))+28))
			G = *I(p.Add(a, v(u(c))+20))
			H = *I(p.Add(a, v(u(c))+40))
			K = *I(p.Add(a, v(u(c))+44))
			w = F - G + H + K
			if u(w) < u(t) {
				x = t
			} else {
				x = w
			}
			*I(p.Add(a, v(u(c))+48)) = x
			Fn16432(m, e+40)
			a = m.M
			n = 0
			*I(p.Add(a, v(u(c))+28)) = n
			k = 0
			*J(p.Add(a, v(u(c))+20)) = k
			Fn16433(m, e+28)
			a = m.M
			*I(p.Add(a, v(u(c))+16)) = n
			*J(p.Add(a, v(u(c))+8)) = k
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = n
			*J(p.Add(a, u(f))) = k
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = f
			Fn14616(m, f+12)
			a = m.M
			*J(p.Add(a, u(c))) = k
			*J(p.Add(a, v(u(c))+40)) = k
			m.G0 = f + 16
			L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
			Fn9058(m, L)
			a = m.M
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = 0
			y = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = y
			*I(p.Add(a, v(u(l0))+1768)) = y
		}
		g = *I(p.Add(a, v(u(l0))+1772))
		if g == 0 {
		} else {
			d = g + 20
			N = m.G0
			h = N - 16
			m.G0 = h
			z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
			O = *I(p.Add(a, v(u(d))+28))
			P = *I(p.Add(a, v(u(d))+20))
			Q = *I(p.Add(a, v(u(d))+40))
			R = *I(p.Add(a, v(u(d))+44))
			A = O - P + Q + R
			if u(A) < u(z) {
				C = z
			} else {
				C = A
			}
			*I(p.Add(a, v(u(d))+48)) = C
			Fn16432(m, g+40)
			a = m.M
			o = 0
			*I(p.Add(a, v(u(d))+28)) = o
			l = 0
			*J(p.Add(a, v(u(d))+20)) = l
			Fn16433(m, g+28)
			a = m.M
			*I(p.Add(a, v(u(d))+16)) = o
			*J(p.Add(a, v(u(d))+8)) = l
			*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = o
			*J(p.Add(a, u(h))) = l
			*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = h
			Fn14616(m, h+12)
			a = m.M
			*J(p.Add(a, u(d))) = l
			*J(p.Add(a, v(u(d))+40)) = l
			m.G0 = h + 16
			S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
			Fn9058(m, S)
			a = m.M
			*J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8))) = 0
			D = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4))) = D
			*I(p.Add(a, v(u(l0))+1772)) = D
		}
	}
	return
}
func Fn14995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, e, n, o, f, q, r, s, g, t, h, b, j, w, x i
	var y, k, z, A, c i
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 2))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	e = d + l1<<1
	n = *I(p.Add(a, v(u(l0))+520))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+n*22)), 22, 2))))
	if l&o != 0 {
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if f&r != 0 {
		goto a
	}
	g = 1
	t = i(*H(p.Add(a, v(u(l0))+496)))
	if f&t == 0 {
		c = g
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+492))
	if h == 0 {
		c = g
		goto b
	}
	b = h
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if w == l2 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 536, 4)))
	k = 1
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+l1<<(uint(k)%32))), 0, 2))))
	A = *I(p.Add(a, v(u(b))+20))
	if i(u(z)>>(uint(A)%32))&k != 0 {
		goto a
	}
e:
	if j != 0 {
		b = j
		goto d
	}
	c = 1
b:
	return c
a:
	return 0
c:
	return 0
}
func Fn15013(m *base.Module, l0 int32, l1 int32) {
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
	Fn15051(m, l0, j)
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
func Fn15265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, e, o, d, q, f, r i
	var g j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(l)
	*I(p.Add(a, v(u(c))+24)) = l1
	*I(p.Add(a, v(u(c))+20)) = 2
	*I(p.Add(a, v(u(c))+12)) = l0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	*I(p.Add(a, v(u(c))+16)) = n
	e = Fn16342(m, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	if e != 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
		if u(q+-3) < 2 {
		} else {
			g = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = g
			f = 0
			*I(p.Add(a, v(u(d))+588)) = f
			*B(p.Add(a, v(u(d))+76)) = b(f)
			*I(p.Add(a, v(u(d))+72)) = 1
			r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
			*I(p.Add(a, v(u(d))+624)) = r
			*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = g
		}
	}
	m.G0 = c + 32
	return e
}
func Fn15406(m *base.Module, l0 int32, l1 int32) {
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
	Fn15408(m, l0, j)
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
func Fn15691(m *base.Module, l0 int32, l1 int32) {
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
	Fn15731(m, l0, j)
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
func Fn15832(m *base.Module, l0 int32) {
	a := m.M
	var E, f, F, b, n, o, q, g, e, r, s, h, t, G, j, w i
	var H, J, k, x, K, y, l, z, L, c, A, N, B, O, P, d i
	var C, Q, D, R i
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if b == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		if n == 0 {
		} else {
			Fn9018(m, n, 1)
			a = m.M
		}
		o = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + o
		q = f + o
		g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if e == 0 {
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
			if e == r {
				j = e
				w = g
			} else {
				s = r
				for {
					h = s + -272
					Fn15364(m, h)
					a = m.M
					if h != e {
						s = h
						continue
					}
					break
					break
				}
				t = *I(p.Add(a, u(q)))
				G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
				j = G
				w = t
			}
			*I(p.Add(a, v(u(g))+4)) = e
			H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
			Fn9018(m, j, H-j)
			a = m.M
		}
		J = *I(p.Add(a, v(u(b))+8))
		if J == 0 {
		} else {
			*I(p.Add(a, v(u(b))+8)) = 0
			k = *I(p.Add(a, v(u(b))+4))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			K = *I(p.Add(a, u(b)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = y
			*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = x
			if k == b {
			} else {
				l = k
				for {
					z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
					Fn9018(m, l, 24)
					a = m.M
					if z != b {
						l = z
						continue
					}
					break
					break
				}
			}
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if c == 0 {
	} else {
		A = 0
		N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		Fn15500(m, c, N)
		a = m.M
		B = *I(p.Add(a, u(c)))
		*I(p.Add(a, u(c))) = A
		if B == A {
		} else {
			O = *I(p.Add(a, v(u(c))+4))
			Fn9018(m, B, O<<2)
			a = m.M
		}
		Fn9018(m, c, 20)
		a = m.M
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if d == 0 {
	} else {
		C = 0
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn15369(m, d, Q)
		a = m.M
		D = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(d))) = C
		if D == C {
		} else {
			R = *I(p.Add(a, v(u(d))+4))
			Fn9018(m, D, R<<2)
			a = m.M
		}
		Fn9018(m, d, 20)
		a = m.M
	}
	m.G0 = f + 16
	return
}
func Fn16185(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, r, s, c, g, t, h, w, b, j, k, l, x, e, n i
	var f, o, y, z, A, B i
	_ = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9971312
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 212, 4)))
	m.T0[r].(func(*base.Module, i))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if c == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == 0 {
		goto d
	}
	t = Fn15674(m, g)
	a = m.M
	Fn9018(m, t, 20)
	a = m.M
d:
	*I(p.Add(a, v(u(c))+4)) = 0
	h = *I(p.Add(a, v(u(c))+4))
	if h == 0 {
		goto e
	}
	w = Fn15674(m, h)
	a = m.M
	Fn9018(m, w, 20)
	a = m.M
e:
	*I(p.Add(a, v(u(c))+4)) = 0
	Fn9018(m, c, 8)
	a = m.M
c:
	b = l0 + 28
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j == 0 {
		goto f
	}
	k = 0
	*I(p.Add(a, u(b))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	l = 18399584
	*I(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, v(u(b))+4)) = l
	x = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = x
	e = j
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if n != 0 {
		e = n
		goto g
	}
f:
	f = *I(p.Add(a, v(u(l0))+24))
	o = 0
	*I(p.Add(a, v(u(l0))+24)) = o
	if f == o {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	return l0
a:
	return 0
}
func Fn16215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, b, h, j, k, f, l, n, o, q, r, s, t, w i
	var x, g i
	_, _ = j, q
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if d == c {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	b = e
e:
	h = *I(p.Add(a, v(u(l0))+4))
	if h == 0 {
		goto f
	}
	j = Fn9813(m, l0, 45)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
f:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	if f == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))))
	if o&f == 0 {
		goto b
	}
	q = Fn28764(m, l0, 878768, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = b + 24
	if u(g) < u(e+d*24) {
		b = g
		goto e
	}
d:
	return
a:
	return
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 2))))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+18)), 0, 2))))
	Fn16214(m, l0, s, t, i(u(w&4)>>2))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, j, d, k, c, l, e, n, f, o, q, g, r, s, t i
	var w i
	_, _, _ = l, r, t
	h = m.G0
	b = h - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = l4
	Fn52328(m, b+80, 21)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != 0 {
		goto b
	}
	base.MemoryFill(m, b, i(0), i(80))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	l = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = l1
d:
	n = *I(p.Add(a, v(u(l1))+4))
	if c < 0 {
		goto e
	}
	f = c
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if q < 0 {
		goto g
	}
	g = l2
h:
	r = Fn52327(m, b, 79, e, f, g, 0, b+108)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn7950(m, l3, b+24, 43)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return base.B2i32(d != 0)
a:
	return 0
c:
	e = k
	goto d
e:
	f = n
	goto f
g:
	g = o
	goto h
}
func Fn16380(m *base.Module, l0 int32, l1 int32) {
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
	Fn16387(m, l0, j)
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
func Fn16430(m *base.Module, l0 int32) {
	a := m.M
	var N, b, r, O, P, Q, R, s, t, d, g, S, w, c, e, x i
	var y, h, z, A, T, n, U, o, B, k, f, C, D, l, E, F i
	var G, V, q, H, W i
	var K, L j
	N = m.G0
	b = N - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	O = *I(p.Add(a, v(u(l0))+28))
	P = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, v(u(l0))+40))
	R = *I(p.Add(a, v(u(l0))+44))
	s = O - P + Q + R
	if u(s) < u(r) {
		t = r
	} else {
		t = s
	}
	*I(p.Add(a, v(u(l0))+48)) = t
	d = l0 + 20
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
		S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, g, S-g)
		a = m.M
		*I(p.Add(a, v(u(d))+8)) = 0
		*J(p.Add(a, u(d))) = 0
	}
	w = 0
	*I(p.Add(a, v(u(l0))+28)) = w
	*J(p.Add(a, v(u(l0))+20)) = 0
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if e == w {
	} else {
		x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		if e == x {
			n = e
		} else {
			y = x
			for {
				h = y + -4
				z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				A = 0
				*I(p.Add(a, u(h))) = A
				if z == A {
				} else {
					Fn9058(m, z)
					a = m.M
				}
				if h != e {
					y = h
					continue
				}
				break
				break
			}
			T = *I(p.Add(a, u(c)))
			n = T
		}
		*I(p.Add(a, v(u(c))+4)) = e
		U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		Fn9018(m, n, U-n)
		a = m.M
		*I(p.Add(a, v(u(c))+8)) = 0
		*J(p.Add(a, u(c))) = 0
	}
	o = 0
	*I(p.Add(a, v(u(l0))+16)) = o
	K = 0
	*J(p.Add(a, v(u(l0))+8)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	*J(p.Add(a, u(b))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b
	B = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == o {
	} else {
		C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		if f == C {
			q = f
			H = k
		} else {
			D = C
			for {
				l = D + -4
				E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
				F = 0
				*I(p.Add(a, u(l))) = F
				if E == F {
				} else {
					Fn9058(m, E)
					a = m.M
				}
				if l != f {
					D = l
					continue
				}
				break
				break
			}
			G = *I(p.Add(a, u(B)))
			V = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
			q = V
			H = G
		}
		*I(p.Add(a, v(u(k))+4)) = f
		W = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
		Fn9018(m, q, W-q)
		a = m.M
	}
	L = 0
	*J(p.Add(a, u(l0))) = L
	*J(p.Add(a, v(u(l0))+40)) = L
	m.G0 = b + 16
	return
}
func Fn16644(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d j
	var o, b, c, e, f, q, r, g, h, s, k, t, w, l, x, y i
	n = Fn7923(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == -1 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 556, 4)))
	f = e + c<<3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q == 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 4)))
	if r == c {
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
	*I(p.Add(a, v(u(b))+560)) = c
a:
	k = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	l = m.T0[w].(func(*base.Module, i) i)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn13975(m, l0+80, n, base.B2i32(l == 0))
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return l
	}
b:
	return 0
}
func Fn16728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, k, c, l, n, o, q, e i
	var r, s, f j
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if g != 0 {
		return l0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 224, h, 9685386)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		return 0
	}
	c = Fn16665(m, d, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(n)
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(o)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9987748
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(q)
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = r
	s = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	f = s * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		goto b
	}
	e = base.I32_wrap_i64(f)
c:
	*I(p.Add(a, v(u(c))+80)) = e
	return c
a:
	return 0
b:
	e = -1
	goto c
}
func Fn16817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, d, k, l, n, o, q, r, s, e, b, c, t, w, x i
	var f, y, z, A, g, B, C, D i
	_, _, _, _ = n, q, t, C
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 664, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9478(m, d)
	a = m.M
	n = Fn28764(m, l2, d, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9813(m, l2, 40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if s == 0 {
		goto b
	}
	e = 0
	b = e
	c = e
c:
	if c == 0 {
		goto d
	}
	t = Fn9813(m, l2, 44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x+b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 220, 4)))
	m.T0[z].(func(*base.Module, i, i, i, i))(m, f, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = c + 1
	B = *I(p.Add(a, v(u(l0))+128))
	if u(g) < u(B) {
		b = b + 4
		c = g
		goto c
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
func Fn16870(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, c, e, f, k, l, n, o, g, q, r, h, s i
	_ = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9984188
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if d == 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+236))
	c = j
	e = d << 2
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	g = e + -4
	if g != 0 {
		c = c + 4
		e = g
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+240))
	if q == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+240)) = 0
a:
	*I(p.Add(a, u(l0))) = 9948048
	r = i(*B(p.Add(a, v(u(l0))+40)))
	if r != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(l0))+36)) = h
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	s = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, s)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
d:
	return l0
c:
	return 0
}
func Fn16930(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, f, g, h, k, l, n, o, q, r, s, d, t, w, x, e i
	var y, z, A, C i
	var D, E j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if f != 0 {
		goto c
	}
	g = i(*B(p.Add(a, v(u(c))+272)))
	if g != 1 {
		goto b
	}
	h = i(*B(p.Add(a, v(u(c))+57)))
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 776, 4)))
	m.T0[l].(func(*base.Module, i))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = Fn16931(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	r = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	return 0
c:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	return 0
a:
	return 0
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 245, 1))))
	if s != 1 {
		goto e
	}
	d = *I(p.Add(a, v(u(l0))+240))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	D = m.T0[w].(func(*base.Module, i) j)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return D
e:
	e = *I(p.Add(a, v(u(l0))+236))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	E = m.T0[z].(func(*base.Module, i) j)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return E
}
func Fn16936(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 236, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, e, l1)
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
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 236, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto c
}
func Fn17628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, q, r, d, h, e, j, b, f, k, l, n, o i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = g
	h = g
c:
	e = q + d
	if e == r {
		goto a
	}
	j = -48
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u((b+j)&255) < 10 {
		f = j
		goto b
	}
	if 6 <= u((b+-65)&255) {
		goto d
	}
	f = -55
b:
	k = 1
	*I(p.Add(a, u(c))) = e + k
	l = 4
	n = h<<(uint(l)%32) + b + f
	o = d + k
	if o != l {
		d = o
		h = n
		goto c
	}
	return n
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+24)) = 8
	return 0
d:
	if 6 <= u((b+-97)&255) {
		goto a
	}
	f = -87
	goto b
}
func Fn17673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, D, c, d, E, F, l, n j
	var G, K, o, q, r, L, b, N, s, O, t, e, f, g, w, x i
	var y, z, A, h i
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	if k == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	o = K & 16
	if o != 0 {
		goto d
	}
	q = G
e:
	C = j(*S(p.Add(a, v(u(l1))+21)))
	D = *J(p.Add(a, u(l1)))
	if o != 0 {
		goto f
	}
	c = D
g:
	r = base.I32_wrap_i64(c)
	L = *I(p.Add(a, v(u(l0))+216))
	b = L
	d = 0
h:
	E = j(*S(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+22)), 0, 2))))
	s = N & 4096
	if s != 0 {
		goto i
	}
	l = F
j:
	if l != c {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if s != 0 {
		goto k
	}
	t = O
l:
	e = 0
	if r == e {
		h = e
		goto c
	}
	f = t
	g = q
	w = r
m:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if x != y {
		goto n
	}
	z = 1
	A = w + -1
	if A != 0 {
		f = f + z
		g = g + z
		w = A
		goto m
	}
	h = e
c:
	if h != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = d
	return 1
a:
	return 0
d:
	q = l1
	goto e
f:
	c = 21 - C
	goto g
b:
	n = d + 1
	if k != n {
		b = b + 48
		d = n
		goto h
	}
	goto a
i:
	l = 21 - E
	goto j
k:
	t = b
	goto l
n:
	h = x - y
	goto c
}
func Fn17999(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y i
	var z j
	_, _ = t, x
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
	Fn17920(m, l0+104, d, l2+76, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	x = Fn17561(m, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn17561(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn18126(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var l, d, n, o, q, r, s, e, t, w, x, y, z, c, A, C i
	var f, g i
	var h, k j
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))) = b(l)
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8)))
	if v(h) <= v(l2) {
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4)))
	m.T0[o].(func(*base.Module, i, j, j))(m, d, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = 10
	r = Fn17682(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))))
	if C&4096 != 0 {
		goto d
	}
	f = A
e:
	*I(p.Add(a, v(u(l1))+20)) = f
	g = 0
f:
	return g
b:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	if v(l2) <= v(k) {
		g = 1
		goto f
	}
	e = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	m.T0[w].(func(*base.Module, i, j, j))(m, e, l2, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = 9
	y = Fn17683(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto c
	}
a:
	return 0
d:
	f = c
	goto e
}
func Fn18280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, k, l, n, o, q, r, s, t, w, x, c i
	var y, z, A, B, C i
	var d j
	_, _, _, _, _, _ = e, n, q, t, z, B
	e = Fn28764(m, l2, 1475751, 5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	m.T0[k].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28764(m, l2, 238353, 8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	if d < 0 {
		goto b
	}
	q = Fn28768(m, l2, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *I(p.Add(a, v(u(l0))+164))
	if s == 0 {
		goto c
	}
	t = Fn28764(m, l2, 1511943, 9)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+164))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	y = Fn9478(m, c)
	a = m.M
	z = Fn28764(m, l2, c, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = Fn9813(m, l2, 41)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
}
func Fn18620(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, q, r, f, s, e, t, g, w, x, y, h, j i
	var z, A, C, E, k i
	var F d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 468, 4)))
	f = m.T0[r].(func(*base.Module, i, i, i) i)(m, c, o, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(c))+260)) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	t = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	m.T0[x].(func(*base.Module, i, i, i))(m, g, f, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 1
c:
	return k
b:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(E)
	k = 0
	goto c
d:
	h = 0
	*I(p.Add(a, v(u(c))+260)) = h
	*B(p.Add(a, v(u(c))+177)) = b(h)
	j = 1
	*I(p.Add(a, v(u(c))+288)) = j
	z = *I(p.Add(a, v(u(l0))+8))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	A = Fn25242(m, z, F)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		k = j
		goto c
	}
	goto b
a:
	return 0
}
func Fn18811(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, n, o, j, k, b i
	var r, s, q, t, w, x, y, z, l d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
		goto b
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = c
	g = e
c:
	h = i(u(g) >> 1)
	n = f + h<<4
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	o = base.F64_lt(s, r)
	if o != 0 {
		goto d
	}
	j = f
e:
	if o != 0 {
		goto f
	}
	k = h
g:
	if k != 0 {
		f = j
		g = k
		goto c
	}
	b = j
b:
	q = d(0)
	if b == c+e<<4 {
		l = q
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_lt(t, w) != 0 {
		l = q
		goto a
	}
	if b != c {
		goto h
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	return x
d:
	j = n + 16
	goto e
f:
	k = g + (h ^ -1)
	goto g
a:
	return l
h:
	y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	l = base.F64_sub(y, z)
	goto a
}
func Fn18841(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, t, k, l, b i
	var n, o, w, x j
	var s, y, z, A, q d
	_ = t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
		goto b
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = c
	g = e
c:
	h = i(u(g) >> 1)
	r = f + h<<4
	o = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	t = base.B2i32(v(o) < v(n))
	if v(o) < v(n) {
		goto d
	}
	k = f
e:
	if v(o) < v(n) {
		goto f
	}
	l = h
g:
	if l != 0 {
		f = k
		g = l
		goto c
	}
	b = k
b:
	s = d(0)
	if b == c+e<<4 {
		q = s
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if v(w) < v(x) {
		q = s
		goto a
	}
	if b != c {
		goto h
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	return y
d:
	k = r + 16
	goto e
f:
	l = g + (h ^ -1)
	goto g
a:
	return q
h:
	z = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	q = base.F64_sub(z, A)
	goto a
}
func Fn18855(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, r, t, k, l, b i
	var n, o, w, x j
	var s, y, z, A, q d
	_ = t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
		goto b
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	f = c
	g = e
c:
	h = i(u(g) >> 1)
	r = f + h<<4
	o = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	t = base.B2i32(o < n)
	if o < n {
		goto d
	}
	k = f
e:
	if o < n {
		goto f
	}
	l = h
g:
	if l != 0 {
		f = k
		g = l
		goto c
	}
	b = k
b:
	s = d(0)
	if b == c+e<<4 {
		q = s
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if w < x {
		q = s
		goto a
	}
	if b != c {
		goto h
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	return y
d:
	k = r + 16
	goto e
f:
	l = g + (h ^ -1)
	goto g
a:
	return q
h:
	z = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	q = base.F64_sub(z, A)
	goto a
}
func Fn18862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, e, f, n, o, c, q, g, d, h, r, j, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(k) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 * 48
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
	base.MemoryCopy(m, c+d, r+d, i(48))
	j = h + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(s) {
		d = d + 48
		h = j
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn18949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, g, h, k, l, r, s, t, e, w, c, f, n, o i
	var x, y, z, A, C, D j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != q {
		e = d
		goto a
	}
	g = 1
	h = d << (uint(g) % 32)
	k = 20
	if u(k) < u(h) {
		goto b
	}
	l = k
c:
	r = Fn18948(m, l0, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r != 0 {
		o = g
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	e = t
a:
	w = *I(p.Add(a, v(u(l0))+4))
	c = w + e*56
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	*I(p.Add(a, v(u(l0))+8)) = e + 1
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(f)
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, v(u(c))+20)) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, v(u(c))+28)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = C
	n = 48
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = D
	o = f
e:
	return o
b:
	l = h
	goto c
d:
	return 0
}
func Fn19116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, r, s, t, w, x, y, z, A i
	var C, e, D, E, f, F, d, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if h != 0 {
		goto a
	}
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 684, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+164))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if r != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 144, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return x
a:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 680, 4)))
	m.T0[A].(func(*base.Module, i))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		g = 0
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+44))
	E = i(*B(p.Add(a, v(u(l0))+40)))
	if E != 1 {
		goto d
	}
	f = 0
	*I(p.Add(a, v(u(l0))+36)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	F = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, F)
	a = m.M
d:
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = D
	g = l0 + 24
c:
	return g
b:
	return 0
}
func Fn19318(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, c, k, l, n, d, o, q, r, e, f, s, t, w i
	var x, y, g i
	_ = w
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn14786(m, j, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = Fn18612(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
d:
	m.G0 = b + 16
	return g
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = Fn20686(m, l0+56, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+36)) = y
	g = 0
	goto d
c:
	d = *I(p.Add(a, v(u(b))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 4)))
	if o != 3 {
		goto f
	}
	q = *I(p.Add(a, v(u(l0))+52))
	r = *I(p.Add(a, v(u(l0))+24))
	e = 3
	f = (d - r) >> (uint(e) % 32)
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(f)>>(uint(e)%32)))), 0, 1))))
	if i(u(s)>>(uint(f&7)%32))&1 != 0 {
		goto b
	}
f:
	goto e
a:
	return 0
}
func Fn19333(m *base.Module, l0 int32) {
	a := m.M
	var q, d, r, f, s, g, c, t, e, w, h, x, k, j, l, y i
	var n, z, A, o i
	_, _ = r, w
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	r = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = d
d:
	if f == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+8))
	if d < 0 {
		goto e
	}
	g = l0 + 8
f:
	c = g
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = *I(p.Add(a, v(u(c))+8))
	w = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	h = e
i:
	if h == 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(c))+12))
	if e < 0 {
		goto j
	}
	k = c + 12
k:
	j = k + 4
	l = h << 3
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if y == 255 {
		goto m
	}
	n = l + -8
	if n == 0 {
		goto a
	}
	j = j + 8
	l = n
	goto l
b:
	return
c:
	f = q
	goto d
e:
	g = s
	goto f
a:
	o = c + 80
	if o != g+f*80 {
		c = o
		goto g
	}
	goto b
h:
	h = t
	goto i
j:
	k = x
	goto k
m:
	z = *I(p.Add(a, u(c)))
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1691, 1))) = b(A)
	goto a
}
func Fn19342(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, b, r, s, t, w i
	var x, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(6288), 4)))))
	if e != 0 {
		goto e
	}
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch f {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4, 5:
		goto k
	case 6:
		c = -1
		goto d
	default:
	}
b:
	s = *I(p.Add(a, v(u(l0))+4))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(6288), 4)))))
	if t == 0 {
		goto f
	}
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = 1
d:
	return c
k:
	b = Fn19341(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == -1 {
		goto b
	}
	if b == 0 {
		c = b
		goto d
	}
	goto c
i:
	o = Fn19339(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	goto b
h:
	l = Fn19338(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	goto c
g:
	j = Fn19335(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	goto c
j:
	g = Fn19334(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	goto c
a:
	return 0
}
func Fn19348(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, g, h, A, C, k, l, D, n, E, F, o, G, f, d i
	var q, r, H, K, s, t, L, w, N, O, P, Q, R, S, T, U i
	var V, W, x, X, Y, Z, aa, ab, ac, b i
	var y, z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == -1 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 556, 4)))
	h = g + c<<3
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if A == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 560, 4)))
	if C == c {
		goto c
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = base.I32_wrap_i64(y)
	if k == 0 {
		goto e
	}
	l = base.I32_wrap_i64(j(v(y)>>30)) & -4
	if l == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	base.MemoryCopy(m, D, k, l)
e:
	*I(p.Add(a, v(u(e))+560)) = c
c:
	n = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	o = m.T0[F].(func(*base.Module, i) i)(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == -1 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 556, 4)))
	r = q + d<<3
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if H == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 560, 4)))
	if K == d {
		goto d
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	s = base.I32_wrap_i64(z)
	if s == 0 {
		goto f
	}
	t = base.I32_wrap_i64(j(v(z)>>30)) & -4
	if t == 0 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	base.MemoryCopy(m, L, s, t)
f:
	*I(p.Add(a, v(u(f))+560)) = d
d:
	if o != 0 {
		b = o
		goto b
	}
	w = 1
	N = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, v(u(l0))+4))
	P = Fn25240(m, N, O, 5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		b = w
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+16))
	Fn13832(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, v(u(l0))+4))
	V = Fn25240(m, T, U, 7)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		b = w
		goto b
	}
	x = 1
	X = *I(p.Add(a, v(u(l0))+16))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 42, 1))))
	if Y != x {
		goto g
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = Fn25240(m, Z, aa, 6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		b = x
		goto b
	}
g:
	b = 0
b:
	return b
a:
	return 0
}
func Fn19372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, d, k, e, l, n i
	var f j
	c = Fn11999(m, l0, l1, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(d)
	*H(p.Add(a, v(u(c))+208)) = h(d)
	*I(p.Add(a, v(u(c))+180)) = d
	f = 0
	*J(p.Add(a, v(u(c))+160)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*I(p.Add(a, v(u(c))+220)) = d
	*I(p.Add(a, v(u(c))+216)) = l2
	*I(p.Add(a, u(c))) = 9996360
	*J(p.Add(a, v(u(c))+280)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+167)), 0, 4))) = d
	if l2 == d {
		e = d
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
		e = k
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 1))) = b(l)
	*J(p.Add(a, v(u(c))+304)) = 0
	*I(p.Add(a, v(u(c))+300)) = e
	*I(p.Add(a, v(u(c))+296)) = 15060140
	n = 0
	*B(p.Add(a, v(u(c))+198)) = b(n)
	return c
}
func Fn19588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if 1 < u(k-l) {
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
	c = Fn9693(m, 944, o, 9685386)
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	r = Fn17305(m, c, l1, b+8, b+28)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10025076
		d = c
		goto b
	}
a:
	return 0
}
func Fn19590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if 1 < u(k-l) {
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
	c = Fn9693(m, 944, o, 9685386)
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	r = Fn17305(m, c, l1, b+8, b+28)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10024288
		d = c
		goto b
	}
a:
	return 0
}
func Fn20594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, c, q, f, r, s, g, t, w, x, d, y, h i
	var z, A, j, C, D, E, e, k i
	_, _, _, _ = s, w, A, D
	l = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17901400, 4)))
	if b == l {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n != 0 {
		goto a
	}
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	o = *I(p.Add(a, v(u(l0))+4))
	k = o
e:
	*I(p.Add(a, v(u(l0))+8)) = k + 8
a:
	return
b:
	*I(p.Add(a, v(u(l0))+4)) = e
	k = e
	goto e
d:
	d = b + 8
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if y&15 != 0 {
		goto f
	}
	h = 0
	z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if z == h {
		goto g
	}
f:
	A = Fn9547(m, d, 0)
	a = m.M
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 124, 4)))
	*I(p.Add(a, v(u(j))+124)) = C + 1
	D = Fn9550(m, d)
	a = m.M
	E = *I(p.Add(a, v(u(b))+4))
	e = E
	goto b
c:
	c = b + 8
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&15 != 0 {
		goto h
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto i
	}
h:
	s = Fn9547(m, c, 0)
	a = m.M
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 124, 4)))
	*I(p.Add(a, v(u(g))+124)) = t + 1
	w = Fn9550(m, c)
	a = m.M
	x = *I(p.Add(a, u(b)))
	e = x
	goto b
}
func Fn20909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, j, k, l, e, c, f, n, o, q, r, s, t, w, x i
	var g i
	h = m.G0
	d = h - 16
	m.G0 = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, j, 20000, d+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		g = 1
		goto b
	}
	e = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 980, 4))) = 1
	*I(p.Add(a, v(u(c))+4)) = 31
	f = 0
	*I(p.Add(a, v(u(c))+416)) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1027, 1))) = b(f)
	*I(p.Add(a, v(u(c))+408)) = 14814388
	*I(p.Add(a, v(u(c))+412)) = c + 408
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn21341(m, e, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	w = Fn10178(m, t, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
b:
	m.G0 = d + 16
	return g
a:
	return 0
}
func Fn20955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, n, o, q, r, f, s, g, h, t, d, j, w, x i
	var k, y, c i
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn21347(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = e
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if u(q) < 65 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	f = 0
	Fn52178(m, 1059, f, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if h == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(g))+4))
	d = t
	j = h << 3
e:
	w = Fn21345(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = e
		goto b
	}
	k = j + -8
	if k != 0 {
		d = d + 8
		j = k
		goto e
	}
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 150
	c = l0 + 20
	goto b
}
func Fn21484(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, y, z, A, C, D, j, E, F, k, G, H, d, l i
	var n, J, e, o, K, c, q, r, L, N, O, P, s, t, Q, w i
	var R, S, x, T, U, V, W i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if h == -2 {
		goto b
	}
	y = *I(p.Add(a, u(g)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+h*88)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 60, 4)))
	if u(D) < 4 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	k = m.T0[F].(func(*base.Module, i) i)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+32))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if d == 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if n == 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l))+12))
	e = J
	o = n
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if c == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(q) < u(r) {
		goto c
	}
	L = *I(p.Add(a, v(u(c))+8))
	if u(L+r) <= u(q) {
		goto c
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 520, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 88, 4)))
	t = P
f:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))) = b(Q)
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = t
g:
	return 0
b:
	w = *I(p.Add(a, v(u(l0))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	x = m.T0[S].(func(*base.Module, i) i)(m, w)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		U = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(U)
		V = *I(p.Add(a, v(u(l0))+16))
		W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 372, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = W
		goto g
	}
d:
	return 0
a:
	t = 0
	goto f
c:
	s = o + -1
	if s != 0 {
		e = e + 88
		o = s
		goto e
	}
	goto a
	goto a
}
func Fn21568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, l, t, e, w, n, o, q, x, y, z, r, A, C i
	var s, D, E, F, G, K i
	var f j
	_ = w
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = l1
	*I(p.Add(a, v(u(l0))+44)) = 10235412
	*I(p.Add(a, v(u(l0))+36)) = 10233016
	*I(p.Add(a, v(u(l0))+40)) = 8
	c = l0 + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = d
	f = 0
	*J(p.Add(a, v(u(c))+20)) = f
	g = 1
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
	*I(p.Add(a, v(u(c))+36)) = l0 + 88
	*I(p.Add(a, v(u(c))+60)) = l0 + 112
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*I(p.Add(a, v(u(c))+96)) = l0 + 148
	*I(p.Add(a, v(u(c))+92)) = l
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+116)) = l0 + 168
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = f
	*B(p.Add(a, v(u(c))+216)) = b(g)
	*B(p.Add(a, v(u(c))+200)) = b(g)
	*B(p.Add(a, v(u(c))+184)) = b(g)
	*B(p.Add(a, v(u(c))+168)) = b(g)
	*B(p.Add(a, v(u(c))+152)) = b(g)
	*I(p.Add(a, v(u(c))+244)) = l
	*I(p.Add(a, v(u(c))+248)) = l0 + 300
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	t = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 312
	*I(p.Add(a, v(u(c))+256)) = l
	*I(p.Add(a, v(u(c))+272)) = l
	*I(p.Add(a, v(u(c))+276)) = l0 + 328
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = l
	*I(p.Add(a, v(u(c))+288)) = l0 + 340
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = f
	*H(p.Add(a, v(u(c))+296)) = h(t)
	*I(p.Add(a, v(u(l0))+36)) = 10235908
	*I(p.Add(a, u(l0))) = 10235808
	e = l0 + 4
	w = 10235760
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 10235760, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	q = -12
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 10235760, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 4))) = y
	z = *I(p.Add(a, u(e)))
	r = -16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+r)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 10235760, 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 4))) = C
	s = *I(p.Add(a, k[3]))
	*I(p.Add(a, u(e))) = s
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s+q)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 10235760, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 4))) = E
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+r)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 10235760, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = n
	*I(p.Add(a, v(u(e))+12)) = l0 + 12
	*I(p.Add(a, v(u(e))+8)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 4))) = K
	*I(p.Add(a, v(u(l0))+36)) = 10235632
	*I(p.Add(a, u(l0))) = 10235436
	*I(p.Add(a, u(e))) = 10235504
	*I(p.Add(a, u(c))) = 10235736
	*I(p.Add(a, v(u(l0))+32)) = 0
	*I(p.Add(a, v(u(l0))+28)) = l0 + 24
	*I(p.Add(a, v(u(l0))+24)) = 14814388
	return l0
}
func Fn21569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, g, l, x, e, y, q, z, A, n, o, r, s, t, w i
	var C, D, E, F, G, K i
	var f j
	_ = y
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = l1
	*I(p.Add(a, v(u(l0))+152)) = 10235412
	*I(p.Add(a, v(u(l0))+144)) = 10233016
	*I(p.Add(a, v(u(l0))+148)) = 9
	c = l0 + 160
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	*I(p.Add(a, v(u(c))+28)) = d
	f = 0
	*J(p.Add(a, v(u(c))+20)) = f
	g = 1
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
	*I(p.Add(a, v(u(c))+36)) = l0 + 192
	*I(p.Add(a, v(u(c))+60)) = l0 + 216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+236)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = d
	*B(p.Add(a, v(u(c))+104)) = b(g)
	*I(p.Add(a, v(u(c))+96)) = l0 + 252
	*I(p.Add(a, v(u(c))+92)) = l
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+116)) = l0 + 272
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+300)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = d
	*J(p.Add(a, v(u(c))+232)) = f
	*B(p.Add(a, v(u(c))+216)) = b(g)
	*B(p.Add(a, v(u(c))+200)) = b(g)
	*B(p.Add(a, v(u(c))+184)) = b(g)
	*B(p.Add(a, v(u(c))+168)) = b(g)
	*B(p.Add(a, v(u(c))+152)) = b(g)
	*I(p.Add(a, v(u(c))+244)) = l
	*I(p.Add(a, v(u(c))+248)) = l0 + 404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = d
	*I(p.Add(a, v(u(c))+268)) = d
	x = 256
	*I(p.Add(a, v(u(c))+260)) = l0 + 416
	*I(p.Add(a, v(u(c))+256)) = l
	*I(p.Add(a, v(u(c))+272)) = l
	*I(p.Add(a, v(u(c))+276)) = l0 + 432
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = l
	*I(p.Add(a, v(u(c))+288)) = l0 + 444
	*I(p.Add(a, v(u(c))+300)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = f
	*H(p.Add(a, v(u(c))+296)) = h(x)
	*I(p.Add(a, v(u(l0))+144)) = 10237932
	*I(p.Add(a, u(l0))) = 10237832
	e = l0 + 4
	y = 10237772
	q = *I(p.Add(a, base.MemoryEA(m, 10237772, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 10237772, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4))) = A
	n = 0
	for {
		o = e + n
		r = o + 4
		*I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4))) = r
		*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 14814388
		s = 12
		*I(p.Add(a, base.MemoryEA(m, v(u(o+s)), 0, 4))) = 0
		t = n + s
		if t != 108 {
			n = t
			continue
		}
		break
		break
	}
	w = *I(p.Add(a, k[4]))
	*I(p.Add(a, u(e))) = w
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 10237772, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+C)), 0, 4))) = D
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-16)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, 10237772, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 8))) = 0
	*I(p.Add(a, v(u(e))+116)) = l0 + 116
	*I(p.Add(a, v(u(e))+112)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 4))) = G
	*I(p.Add(a, v(u(l0))+144)) = 10237644
	*I(p.Add(a, u(l0))) = 10237368
	K = 0
	*B(p.Add(a, v(u(l0))+140)) = b(K)
	*I(p.Add(a, u(e))) = 10237444
	*I(p.Add(a, u(c))) = 10237748
	*I(p.Add(a, v(u(l0))+136)) = 10237524
	return l0
}
func Fn21728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, j, c, k, l, n, o, d, q, r, e, s, f, t, w i
	var g, x, y, z, A i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if h != 1 {
		goto d
	}
	if b&1 == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = 0
	Fn20661(m, j, 10242896, 369366, 4, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = i(*B(p.Add(a, u(l2))))
	if l != 0 {
		goto c
	}
a:
	f = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	g = f + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return z
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	d = o << 3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10214256, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10214260, 4)))
	e = 0
	Fn20661(m, n, 10242918, q, r, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
d:
	if b&1 == 0 {
		goto a
	}
	goto c
b:
	return 0
}
func Fn21931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, e, j, k, b, l, n, o, q, r, f, s, t, w i
	var x, d, y, z, A i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn16390(m, h, 20000, c+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 224, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = l0 + 28
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = Fn20596(m, r, f, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
c:
	x = *I(p.Add(a, v(u(l1))+4))
	d = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	m.T0[z].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, x, 3126, d, d, d, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return e
a:
	return 0
d:
	*I(p.Add(a, v(u(b))+4)) = f
	goto b
}
func Fn22139(m *base.Module, l0 int32, l1 int32) {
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
	Fn22163(m, l0, j)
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
func Fn22167(m *base.Module, l0 int32, l1 int32) {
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
	Fn22168(m, l0, j)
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
func Fn22190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, j, e, k, l, n, c, o, q, r, s, t, w i
	var d i
	f = m.G0
	b = f - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	j = *I(p.Add(a, v(u(l0))+12))
	e = Fn26182(m, l1, h, j, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e != 0 {
		d = e
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 148, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(c)>>3))), 0, 1))))
	if i(u(o)>>(uint(c&7)%32))&1 != 0 {
		goto c
	}
	d = 178
a:
	m.G0 = b + 16
	return d
b:
	return 0
c:
	q = *I(p.Add(a, v(u(l0))+24))
	if c != q {
		*I(p.Add(a, v(u(l0))+28)) = l1
		d = 186
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l0, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = t
	goto a
}
func Fn22786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
	a := m.M
	var b, e, c, f, g i
	var d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = 0
	b = Fn22787(m, l0+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if b != 0 {
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l4
		*J(p.Add(a, v(u(b))+32)) = l3
		*J(p.Add(a, v(u(l0))+56)) = d
		c = *I(p.Add(a, v(u(l0))+8))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
		if f == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = b
			*I(p.Add(a, v(u(c))+80)) = b
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = b
			*I(p.Add(a, v(u(c))+84)) = b
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = 0
		*I(p.Add(a, v(u(l0))+84)) = 0
	} else {
		*J(p.Add(a, v(u(l0))+56)) = 0
	}
	return base.B2i32(b == 0)
}
func Fn22984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, f, n, o, q, r, s, t, w, x, y, z, g, A, c, B i
	var d, C, h, D, e, j, E, b i
	_, _ = l, C
	l = 0
	f = 1
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17902168, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = Fn22983(m, l3, o+r+f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = f
		goto b
	}
	w = *I(p.Add(a, k[5]))
	x = Fn22982(m, w, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = f
		goto b
	}
	z = *I(p.Add(a, k[6]))
	g = Fn22982(m, z, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		b = g
		goto b
	}
	if l0 == 0 {
		b = g
		goto b
	}
	c = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	d = *I(p.Add(a, v(u(l3))+4))
	C = base.B2i32(d < c)
	if d < c {
		goto c
	}
	h = l3 + 8
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if d < c {
		goto e
	}
	e = d
f:
	if e != 0 {
		goto g
	}
	j = 0
h:
	Fn22985(m, h, h+e*408, j, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = c
b:
	return b
a:
	return 0
c:
	h = B
	goto d
e:
	e = D
	goto f
g:
	j = 62 - base.I32_clz(e)<<1
	goto h
}
func Fn23065(m *base.Module, l0 int32, l1 int32) {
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
	Fn23066(m, l0, j)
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
func Fn23108(m *base.Module, l0 int32, l1 int32) {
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
	Fn23129(m, l0, j)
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
func Fn23448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, e, f, d, c, g, o, h, q, j, r, s, t, w i
	var x, y, z, k i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	b = l0
	e = l3
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	d = f<<3 + -4
	c = 0 - f
c:
	if c == 0 {
		goto d
	}
	g = c + 1
	o = *I(p.Add(a, v(u(b))+84))
	h = o + d
	q = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i, i, i) i)(m, j, n, l, r, s, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x != 0 {
		d = d + -8
		c = g
		goto c
	}
	z = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z - g
a:
	return base.B2i32(c != 0)
d:
	if e&1 != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+12))
	if k != 0 {
		b = k
		e = 0
		goto b
	}
	goto a
e:
	return 0
}
func Fn23473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, q, e, f, r, s, t, w, g, x, y i
	var z, A, c, h, B, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b != 0 {
		goto d
	}
	c = 1326
b:
	h = 0
	Fn52178(m, c, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 1
c:
	return d
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+36))
	if j != k {
		c = 1328
		goto b
	}
	*I(p.Add(a, v(u(l0))+32)) = l1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	e = 1
	f = *I(p.Add(a, v(u(l0))+40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, f, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto c
	}
e:
	g = *I(p.Add(a, v(u(l0))+40))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = 0
		goto c
	}
	c = 1329
	goto b
a:
	return 0
}
func Fn23881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, d, w, e, j, l, x, g, f, n, o, q, y, z, A i
	var C, r, D, E, F, s i
	t = m.G0
	c = t - 432
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	d = c + 28
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(w)
	e = 0
a:
	j = d + e
	if e == 192 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j+7)), 0, 1))) = b(l)
	if l != 0 {
		e = e + 1
		goto a
	}
c:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	g = 0
	f = e + 8
d:
	n = d + f
	if g == 192 {
		goto e
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		f = f + q
		goto d
	}
f:
	z = f + -5
	*H(p.Add(a, u(d))) = h(z)
	A = i(*H(p.Add(a, v(u(d))+2)))
	C = f - A + -8
	*H(p.Add(a, v(u(d))+4)) = h(C)
	*I(p.Add(a, v(u(c))+428)) = 111
	*I(p.Add(a, v(u(c))+424)) = 512701
	*I(p.Add(a, v(u(c))+24)) = 0
	if l2 != 0 {
		goto g
	}
	r = 2
h:
	*I(p.Add(a, v(u(c))+12)) = r
	*I(p.Add(a, v(u(c))+8)) = 0
	D = Fn15008(m, l1+776, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(c))+24))
	m.G0 = c + 432
	if D != 0 {
		goto j
	}
	s = base.B2i32(F != 0)
k:
	return s
b:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+7)), 0, 1))) = b(x)
	goto c
e:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(y)
	goto f
g:
	r = 1
	goto h
i:
	return 0
j:
	s = 2
	goto k
}
func Fn23905(m *base.Module, l0 int32, l1 int32) {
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
	Fn24033(m, l0, j)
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
func Fn23935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, A, b, C, D, n, o, e, c, q, E, r, f, g, h, s i
	var t, w, x, y, k, z, l i
	var F, G j
	d = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = C
	D = *I(p.Add(a, v(u(l0))+1712))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = D
	n = *I(p.Add(a, v(u(l0))+52))
	if n == d {
		l = d
		goto b
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 648, 2))))
	e = o + -1
	c = n
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	if E != o+7 {
		goto a
	}
	r = *I(p.Add(a, v(u(q))+188))
	f = 0
	if e == f {
		k = f
		goto c
	}
	g = r
	h = l1 + 655
	s = e
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if t != w {
		goto f
	}
	x = 1
	y = s + -1
	if y != 0 {
		g = g + x
		h = h + x
		s = y
		goto e
	}
	k = f
c:
	if k != 0 {
		goto a
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(r+e)), 0, 8)))
	G = *J(p.Add(a, v(u(b))+8))
	if F != G {
		goto a
	}
	l = c
b:
	m.G0 = b + 16
	return l
g:
	l = d
	goto b
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if z != 0 {
		c = z
		goto d
	}
	goto g
f:
	k = t - w
	goto c
}
func Fn24005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, j, c, k, w, x, y, l, n, o, d, z, A, C i
	var D, E, F, q, r, s, t, f i
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if j == e {
		f = e
		goto a
	}
	c = j
	k = h
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	if w == 0 {
		goto b
	}
	x = Fn12343(m, c, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto b
	}
	f = 1
a:
	return f
f:
	f = e
	goto a
b:
	l = *I(p.Add(a, u(g)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == c {
		goto g
	}
	o = l
	d = n
h:
	z = Fn12344(m, c, d, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	if C != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+196)) = d
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 249, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 249, 1))))
	F = D & E
	*B(p.Add(a, v(u(d))+249)) = b(F)
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r != c {
		o = q
		d = r
		goto h
	}
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t != 0 {
		c = t
		k = s
		goto e
	}
	goto f
c:
	return 0
}
func Fn24082(m *base.Module, l0 int32, l1 int32) {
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
	Fn24237(m, l0, j)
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
func Fn24301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, c, f, l, g, e, n, o, q, t i
	var r, s j
	k = l3
	d = 0
	c = Fn12992(m, l0, l1)
	a = m.M
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = r
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+120)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(d)
	*H(p.Add(a, v(u(c))+208)) = h(d)
	*B(p.Add(a, v(u(c))+198)) = b(f)
	*I(p.Add(a, v(u(c))+180)) = d
	*B(p.Add(a, v(u(c))+170)) = b(d)
	*H(p.Add(a, v(u(c))+168)) = h(d)
	*I(p.Add(a, v(u(c))+164)) = l4
	*I(p.Add(a, v(u(c))+160)) = d
	*I(p.Add(a, u(c))) = 9978124
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = -1
	*I(p.Add(a, u(c))) = 9978952
	l = 0
	*B(p.Add(a, v(u(c))+211)) = b(l)
	g = l
	for {
		e = l0 + g
		n = e + 244
		o = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = o
		*I(p.Add(a, base.MemoryEA(m, v(u(e+240)), 0, 4))) = n
		*I(p.Add(a, base.MemoryEA(m, v(u(e+232)), 0, 4))) = 9
		*B(p.Add(a, base.MemoryEA(m, v(u(e+236)), 0, 1))) = b(o)
		*J(p.Add(a, base.MemoryEA(m, v(u(e+224)), 0, 8))) = 1
		q = g + 56
		if q != 112 {
			g = q
			continue
		}
		break
		break
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = s
	*B(p.Add(a, v(u(c))+170)) = b(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8))) = s
	t = k ^ 1
	*B(p.Add(a, v(u(c))+198)) = b(t)
	return c
}
func Fn24338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, d, l, e j
	var t, n, f, w, x, g, y, o, k, c, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	t = 12
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = s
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
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	x = 256
	*H(p.Add(a, v(u(l0))+96)) = h(x)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = d
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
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
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	q = 15060140
	*I(p.Add(a, v(u(l0))+188)) = q
	*J(p.Add(a, v(u(l0))+180)) = e
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = q
	*J(p.Add(a, v(u(l0))+160)) = e
	*I(p.Add(a, u(l0))) = 10026640
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = e
	return l0
}
func Fn24584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, q, g, h, k, r, d, e, s, f, t, b i
	var w, x j
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = Fn16390(m, n, 20000, c+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	b = 1
a:
	m.G0 = c + 16
	return b
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 136, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(g))+136)) = w | x
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if k != 0 {
		goto d
	}
	b = 0
	goto a
b:
	return 0
d:
	r = *I(p.Add(a, v(u(h))+4))
	d = r
	e = k<<2 + -4
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = Fn20765(m, s, l1)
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
func Fn24922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, f, c, n, g, d, o, h, e, q, k, r, s, t, w i
	var x, y i
	var z j
	_, _ = t, x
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
	Fn17920(m, l0+104, d, l2+76, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	x = Fn17561(m, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn17561(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn25007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, j, d, e, s, t, f, g, c, l, h, w, n, x, o i
	var q, y i
	r = m.G0
	b = r - 16
	m.G0 = b
	if 32768 <= u(l0) {
		goto c
	}
	d = 32767
	e = 0
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	f = 3715
	g = 0
	c = -40
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[8]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	if f < h {
		goto b
	}
	if l+h <= f {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	n = 2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+(f-h)<<(uint(n)%32)+g<<(uint(n)%32))), 0, 4)))
	q = x
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	*I(p.Add(a, u(b))) = e
	Fn25222(m, l1, 1, 3715, q, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
g:
	m.G0 = b + 16
	return
c:
	if !(10000000 <= u(l0+-60000000)) {
		d = 69999999
		e = 60000000
		goto a
	}
	j = 2000000000
	if l0 < j {
		goto g
	}
	d = 2147483647
	e = j
	goto a
h:
	q = 433701
	goto e
b:
	o = c + 4
	if o != 0 {
		g = l + g
		c = o
		goto d
	}
	goto h
f:
	return
}
func Fn25090(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, l, d, e, n, f, o, b, g, q, r, s, t i
	var w, x i
	_ = s
	h = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if c == 0 {
		goto b
	}
	Fn27325(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	d = 1
	e = i(u(l) >> (uint(d) % 32))
	*I(p.Add(a, v(u(l0))+236)) = e
	*I(p.Add(a, v(u(l0))+232)) = e
	n = *I(p.Add(a, v(u(l0))+148))
	f = i(u(n) >> (uint(d) % 32))
	*I(p.Add(a, v(u(l0))+144)) = f
	*I(p.Add(a, v(u(l0))+140)) = f
	o = *I(p.Add(a, v(u(l0))+120))
	if o == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+120)) = 0
d:
	b = *I(p.Add(a, v(u(l0))+104))
	g = 0
	*I(p.Add(a, v(u(l0))+104)) = g
	if b == g {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	w = Fn25091(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
c:
	m.ExcPending = 0
	m.G0 = h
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
}
func Fn25194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, j, k, b, c, l, n, o, q, r, s, t, w, x i
	var y, d, z, e, A i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 12 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	b = k
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
		goto b
	}
	Fn25194(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	b = n
	goto e
b:
	return
d:
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 116, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 2 {
		goto c
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 672, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 17 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 4)))
	*I(p.Add(a, v(u(d))+416)) = z + 1
	return
a:
	return
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	*I(p.Add(a, v(u(e))+412)) = A + 1
	goto b
}
func Fn25647(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, h, c, r, e, b, f, s, t, w, g, x, y, d, k, l i
	var z, A, C, n, D, o i
	var E, F j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 344, 4)))
	if h == 0 {
		return 0
	}
	c = h
c:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	e = r
	b = c
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1060, 4)))
	if f == 0 {
		d = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	F = m.T0[t].(func(*base.Module, i) j)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if F&E == 0 {
		d = e
		goto a
	}
	g = *I(p.Add(a, v(u(b))+1060))
	x = i(*B(p.Add(a, v(u(b))+60)))
	if x != 1 {
		d = g
		goto a
	}
	y = *I(p.Add(a, v(u(b))+56))
	if y != 0 {
		l = g
		goto e
	}
	d = g
a:
	k = *I(p.Add(a, v(u(b))+524))
	if k != 0 {
		e = d
		b = k
		goto d
	}
	l = d
e:
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	C = *I(p.Add(a, u(l0)))
	n = Fn25159(m, z, A, C, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if n != 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if o != 0 {
		c = o
		goto c
	}
f:
	return n
b:
	return 0
}
func Fn25682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var d, l, e, f, b, g, n, h, k, a, c, o, q i
	var r j
	d = 0
	l = m.G0
	e = l1 - l0
	f = base.I32_div_s(e, i(72))
	if e < 9217 {
		a = d
		c = d
		goto a
	}
	b = f
c:
	g = Fn9013(m, b*72, 9685386)
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	a = g
	c = b
a:
	Fn25748(m, l0, l1, l2, f, a, c)
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if a != 0 {
		Fn9058(m, a)
	}
	return
f:
	a = 0
	c = k
	goto a
d:
	h = 1
	k = i(u(b) >> (uint(h) % 32))
	if u(h) < u(b) {
		b = k
		goto c
	}
	goto f
b:
	return
e:
	q = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	if a != 0 {
		Fn9058(m, a)
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto b
}
func Fn25852(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, b, n, o, q, r, s, t, c, w, x i
	var y, z, e i
	var A, B d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 672, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	switch h + -4 {
	case 0:
		goto b
	default:
	case 3:
		goto c
	case 5:
		e = 1
		goto d
	}
	e = 0
d:
	return e
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 676, 4)))
	c = m.T0[t].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 128, 4)))
	B = m.T0[y].(func(*base.Module, i) d)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return base.F64_eq(B, d(0))
c:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 676, 4)))
	b = m.T0[l].(func(*base.Module, i, i) i)(m, l0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	A = m.T0[q].(func(*base.Module, i) d)(m, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return base.F64_eq(A, d(0))
	}
a:
	return 0
}
func Fn25901(m *base.Module, l0 int32) {
	a := m.M
	var l, b, f, n, d, g, e, o, q, r, s, h, t, w, k, x i
	var y, c, z j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l == 100 {
		goto c
	}
	b = l0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if f == 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(b))+60))
	d = n
	g = f << 2
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 188, 4)))
	y = m.T0[q].(func(*base.Module, i) j)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = y & 2305843009213693951
	if c&(c+-1) == 0 {
		goto b
	}
	z = *J(p.Add(a, v(u(b))+8))
	if z&c != c {
		goto b
	}
	Fn25933(m, e, b, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = g + -4
	if h != 0 {
		d = d + 4
		g = h
		goto f
	}
e:
	t = *I(p.Add(a, v(u(b))+32))
	Fn25901(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+36))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if x != 100 {
		b = k
		goto d
	}
c:
	return
a:
	return
}
func Fn26046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, k i
	var l, c, n, o, d, q j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+4))
	b = f
d:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if l == 0 {
		goto a
	}
	c = l
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+base.I32_wrap_i64(base.I64_ctz(c))<<2)), 0, 4)))
	if g == l2 {
		goto b
	}
	if g == l3 {
		goto b
	}
	n = (c + -1) & c
	if base.B2i32(n == 0) == 0 {
		c = n
		goto e
	}
a:
	k = b + 16
	if k != f+e<<4 {
		b = k
		goto d
	}
c:
	return 0
b:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	if o == 0 {
		goto a
	}
	d = o
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+base.I32_wrap_i64(base.I64_ctz(d))<<2)), 0, 4)))
	if h == l2 {
		goto g
	}
	if h != l3 {
		return 1
	}
g:
	q = (d + -1) & d
	if q != 0 {
		d = q
		goto f
	}
	goto a
	goto a
}
func Fn26072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, e, f, n, o, c, q, g, d, h, r, j, s i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(k) {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = *I(p.Add(a, v(u(b))+4))
	f = l1 * 40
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
	base.MemoryCopy(m, c+d, r+d, i(40))
	j = h + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(s) {
		d = d + 40
		h = j
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	goto a
}
func Fn26261(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, l, c, n, o, q, r, s, e, t, w, x, y, f i
	var g i
	var d, z, A j
	_ = r
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if d != z {
		goto b
	}
	A = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = A
	g = -1
c:
	m.G0 = b + 16
	return g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*J(p.Add(a, v(u(l0))+16)) = d + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = m.T0[q].(func(*base.Module, i, j, i) i)(m, c, d, i(u(n&32)>>5))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+32))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, e, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if w != 0 {
		goto d
	}
	f = y
e:
	g = f
	goto c
a:
	return 0
d:
	f = -1
	goto e
}
func Fn26473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, h, j, l, n, o, e, q, r, s, t, c, w, x, y i
	var z, f, A, C, D i
	d = Fn24176(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4288, 4)))
	e = l0 + 28
	*I(p.Add(a, v(u(l1))+v(k[10]))) = e
	*I(p.Add(a, v(u(l0))+32)) = o
	q = *I(p.Add(a, v(u(l0))+28))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 84, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.AtomicStore32_8(m, l1, i(3296), s)
	c = *I(p.Add(a, v(u(l1))+v(k[10])))
	if c == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(y))
b:
	f = Fn24164(m, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	C = 1
	*B(p.Add(a, v(u(l0))+24)) = b(C)
c:
	Fn24177(m, l1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return f
	}
a:
	return 0
}
func Fn26692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, e, l, n, o, q, f, r, g, h, s, t i
	var w, x d
	_ = s
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1912, 4)))
	if k == 2 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+1176))
	if e != 0 {
		goto d
	}
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 3104, 8)))
	x = *D(p.Add(a, v(u(l0))+1920))
	if base.F64_le(w, x) == 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	f = 0
	if l1 == f {
		g = f
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = base.B2i32(r != 0)
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = 15081
	h = 8
	s = Fn26360(m, l0, c+h, 1, h, c+7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto b
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		goto b
	}
	goto a
c:
	return
}
func Fn26759(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, c, h, d, t, j, e, k, l, b, w, f, x, y, z i
	var n, A, C, D, o, g, q i
	r = m.G0
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if s != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if h == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if u(j) < u(d) {
		goto a
	}
	e = h
	k = d
	l = j
	b = d * 88
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if f == 0 {
		o = e
		g = l
		goto d
	}
	Fn27324(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn27325(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(c))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = 0
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	o = n
	g = D
d:
	q = k + 1
	if u(q) <= u(g) {
		e = o
		k = q
		l = g
		b = b + 88
		goto c
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn27006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, c, o, f, h, e, j, q, k, d, l, r, g, s, t i
	var w, x i
	n = m.G0
	b = n - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	c = Fn27000(m, b, b+28, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = l0 + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		goto a
	}
	e = h
	j = f
c:
	q = Fn27001(m, e+16, c)
	a = m.M
	k = base.I32_extend8_s(q)
	if k < 0 {
		goto d
	}
	d = e
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(u(k)>>29)&4)), 0, 4)))
	if l != 0 {
		e = l
		j = d
		goto c
	}
	if d == f {
		goto a
	}
	r = Fn27001(m, c, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(r) {
		g = d
		goto f
	}
a:
	g = f
f:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < s {
		goto g
	}
	t = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, t)
	a = m.M
g:
	w = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
h:
	if g == l0+4 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = 1
i:
	m.G0 = b + 32
	return
b:
	return
d:
	d = j
	goto e
}
func Fn27151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, c, o, e, f, q, r, g, h, j, s, l, t, w, x i
	var y, z i
	_ = y
	d = 0
	n = m.G0
	c = n - 528
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = o + -10
	if 8 < u(e) {
		g = d
		h = d
		goto a
	}
	f = e << 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 10818996, 4)))
	r = *I(p.Add(a, v(u(f))+v(k[11])))
	g = r
	h = q
a:
	j = c + 8
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = Fn65624(m, j, 511, s, 14721136, g, 15078284, c+524)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+l)), 0, 1))) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4))) = l
	x = *I(p.Add(a, v(u(l1))+4))
	y = Fn27278(m, l0, 1, c+8, h, x)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = c + 528
		return
	}
b:
	return
}
func Fn27374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, c, f, g, b, h, j, l, n i
	_ = d
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17906892, 4)))
	c = *I(p.Add(a, k[12]))
	if u(e-c) < 48 {
		goto a
	}
	*I(p.Add(a, k[12])) = c + 48
	b = c
b:
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, b, i(0), i(48))
	h = Fn9478(m, l0)
	a = m.M
	j = Fn52155(m, 17906884, l0, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	n = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l4
	*I(p.Add(a, v(u(b))+28)) = l3
	*I(p.Add(a, v(u(b))+24)) = l2
	*I(p.Add(a, v(u(b))+4)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 1
	*I(p.Add(a, v(u(b))+8)) = l1
c:
	return b
a:
	f = Fn52150(m, 17906884, 48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
d:
	return 0
}
func Fn27623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, s, t, h, w, x, d, e, c, l, f, y, n, z i
	var o, q, A i
	var B, C, D j
	r = m.G0
	b = r - 16
	m.G0 = b
	g = Fn27620(m, l2, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if B != 2 {
		goto a
	}
	t = *I(p.Add(a, v(u(l2))+8))
	h = t + -2
	if 2 < u(h) {
		goto e
	}
	C = *J(p.Add(a, base.MemoryEA(m, 0, 17710064, 8)))
	if C != 0 {
		goto f
	}
e:
	if u(h) < 3 {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1672, 8)))
	if D == 0 {
		goto a
	}
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	d = 3647
	e = 0
	c = -40
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[8]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	if d < f {
		goto c
	}
	if l+f <= d {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	n = 2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+(d-f)<<(uint(n)%32)+e<<(uint(n)%32))), 0, 4)))
	q = z
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 845127
	*I(p.Add(a, u(b))) = 879036
	Fn25222(m, l1, 1, 3647, q, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return g
b:
	return 0
d:
	q = 433701
	goto h
c:
	o = c + 4
	if o != 0 {
		e = l + e
		c = o
		goto g
	}
	goto d
	goto d
}
func Fn27665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, k, e, h, s, b, l, n, t, w, f, o, j, x, c i
	var q, r, y i
	_, _ = s, x
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto a
	}
	d = l0 + 4
	k = d
	e = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	s = base.B2i32(h < l1)
	if h < l1 {
		goto c
	}
	b = e
d:
	if h < l1 {
		goto e
	}
	l = 0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 4)))
	if n != 0 {
		k = b
		e = n
		goto b
	}
	if b != d {
		goto g
	}
h:
	f = g
	o = d
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	x = base.B2i32(j < l1)
	if j < l1 {
		goto j
	}
	c = f
k:
	if j < l1 {
		goto l
	}
	q = 0
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4)))
	if r != 0 {
		f = r
		o = c
		goto i
	}
	if c == d {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if !(l1 < y) {
		return c + 24
	}
a:
	return l0 + 1052
c:
	b = k
	goto d
e:
	l = 4
	goto f
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l1 < t {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	return w
j:
	c = o
	goto k
l:
	q = 4
	goto m
}
func Fn27717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, h, a, j, g, k, l, n, e i
	var f d
	c = 0
	h = m.G0
	a = h - 528
	m.G0 = a
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if j == c {
		e = c
		goto a
	}
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if base.F64_eq(f, d(0)) != 0 {
		e = c
		goto a
	}
	if base.F64_lt(f, d(1)) != 0 {
		goto c
	}
	if base.F64_gt(f, d(2.147483647e+09)) == 0 {
		e = c
		goto a
	}
c:
	g = 1
	k = Fn65639(m, f, g, 511, a+12, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 249994
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 524, 4))) = k
	*I(p.Add(b, v(u(a))+4)) = a + 12
	Fn52178(m, 1231, 0, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = g
a:
	m.G0 = a + 528
	return e
b:
	return 0
}
func Fn27733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var t u
	a := m.M
	var g, h, w, x, y, z, A, C, j, c, D, l, d, n, e, E i
	var F, o, G, q, H, J, K, L, r, N, s, O, P, Q, f i
	_, _, _, _, _ = y, z, F, J, P
	g = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818893, 1))))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17823524, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1872, 1))))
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
	A = *I(p.Add(a, k[13]))
	Fn16028(m, A+944)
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
	K = Fn16045(m, 17823484, l1, 1)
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
	*B(p.Add(a, k[14])) = b(Q)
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
func Fn28090(m *base.Module, l0 int32) {
	a := m.M
	var c, d, j, k, l, n, e, o, q, r, s, f, t, w, x, y i
	var g, z, A, B, C, b, D, E i
	c = 32
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 252 {
		b = c
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 168, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 255 {
		b = c
		goto b
	}
	f = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 172, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 15 {
		goto c
	}
	b = 8
b:
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 2))))
	E = D | b
	*H(p.Add(a, v(u(l0))+18)) = h(E)
d:
	return
a:
	return
c:
	g = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 168, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 16 {
		goto d
	}
	b = 1024
	goto b
}
func Fn28269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, n, o, q, r, s, t, w, x, j i
	var k, l i
	c = 0
b:
	d = 0
	e = 1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8+c<<3+d<<2)), 0, 4)))
	if f == 0 {
		goto a
	}
	g = f
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if b == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 112, 16043876, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i, i, i) i)(m, 16043876, n, o, q, r, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if w != 0 {
		g = h
		goto d
	}
	l = b
f:
	return l
g:
	l = 0
	goto f
h:
	k = c + 1
	if k != 3 {
		c = k
		goto b
	}
	goto g
a:
	j = 1
	if e&j != 0 {
		d = j
		e = 0
		goto c
	}
	goto h
e:
	return 0
}
func Fn28270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c, n, o, d, q, e, f, g, r, h, s, j, k, b, t i
	var w i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if l != 1 {
		goto b
	}
	c = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(14844664), 4)))))
	m.T0[n].(func(*base.Module, i, i, i))(m, 1064, l0+45, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 1
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l2<<3+l3<<2+8)), 0, 4)))
	if d != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	q = *I(p.Add(a, v(u(l0))+4))
	e = q + 48
	f = l0 + 32
	if l4 != 0 {
		goto d
	}
	g = f
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l4 != 0 {
		goto f
	}
	h = e
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, v(u(l0))+40)) = s
	*I(p.Add(a, v(u(l0))+36)) = r
	j = d
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if b == 0 {
		goto i
	}
	t = Fn28330(m, b, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		j = k
		goto h
	}
i:
	*J(p.Add(a, v(u(l0))+36)) = 0
	return base.B2i32(b != 0)
d:
	g = e
	goto e
f:
	h = f
	goto g
}
func Fn28333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, d, c, j, k, l, n, e, o, q, r, s, t, w, x i
	var y, z, A, C, f, D, E, F i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	d = 2
	c = *I(p.Add(a, v(u(l0))+172))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	q = Fn23103(m, l2, h, d, j, k, l, n, e, d, e, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+172))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, v(u(l3))+192))
	Fn23243(m, s, l1, l2+8, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+172))
	z = *I(p.Add(a, v(u(l3))+192))
	Fn23111(m, l1, l2, y+348, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	f = *I(p.Add(a, v(u(l0))+172))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1428, 4)))
	*I(p.Add(a, v(u(l2))+48)) = C | D
	E = i(*B(p.Add(a, v(u(f))+5)))
	if E&32 == 0 {
		goto a
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 57, 1))) = b(F)
a:
	return
b:
	return
}
func Fn28491(m *base.Module, l0 int32) {
	a := m.M
	var d, n, c, g, o, q, r, s, t, w, e i
	var x, f, l j
	d = 0
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, v(u(l0))+1440)) = x & -1048577
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
	*I(p.Add(a, v(u(l0))+v(k[15]))) = n & -8194
	c = *I(p.Add(a, v(u(l0))+v(k[16])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(d)
	*B(p.Add(a, v(u(c))+208)) = b(d)
	f = 0
	*J(p.Add(a, v(u(c))+28)) = f
	*B(p.Add(a, v(u(c))+8)) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = -4294967296
	*J(p.Add(a, base.MemoryEA(m, v(u(c+17)), 0, 8))) = f
	*J(p.Add(a, v(u(c))+12)) = f
	g = l0 + 776
	Fn15023(m, g, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15023(m, g, 1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn28309(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	Fn22889(m, s, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	w = *I(p.Add(a, v(u(c))+212))
	if w != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+40)) = -1
b:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = l
	e = 0
	*I(p.Add(a, v(u(c))+308)) = e
	*J(p.Add(a, v(u(c))+296)) = l
	*H(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 2))) = h(e)
	Fn22830(m, c+320)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))) = b(e)
	Fn52153(m, c+220)
	a = m.M
	return
a:
	return
}
func Fn28505(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, c, e, f i
	var d, n, o, q j
	_ = h
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 9359917
	*J(p.Add(a, v(u(l0))+44)) = 1
	*I(p.Add(a, v(u(l0))+40)) = 421761
	*J(p.Add(a, v(u(l0))+28)) = 0
	*I(p.Add(a, u(l0))) = 10834024
	*I(p.Add(a, v(u(l0))+36)) = l0 + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	h = Fn28506(m, l0+56, 10, b+15, b+14, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+28)) = 0
	l = m.G0
	c = l - 32
	e = c + 16
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = d
	f = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d
	n = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8))) = n
	o = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = o
	q = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = q
	m.G0 = b + 16
	return l0
}
func Fn28515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s i
	var t, w j
	_ = f
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	b = Fn9012(m, 16)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
		*I(p.Add(a, u(b))) = 10834076
		*J(p.Add(a, v(u(b))+4)) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		return l0
	}
	e = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	if e == 0 {
		goto b
	}
	m.ExcPending = 1
a:
	return 0
b:
	m.G0 = c
	f = Fn9042(m, i(t))
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 1))))
	if h != 1 {
		goto c
	}
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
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
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		{
			m.ExcTag = u(q)
			m.ExcVals[0] = v(w)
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
func Fn28782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, l, n, o, q, h, j, e, a, c, r, s, f, t, w, k i
	var g i
	d = 0
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = Fn28751(m, l0, l+n, d)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	h = *I(p.Add(b, v(u(l1))+4))
	if h == 0 {
		g = d
		goto c
	}
	j = *I(p.Add(b, u(l1)))
	e = j
f:
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 38 < a {
		goto g
	}
	if a == 0 {
		goto h
	}
	if a != 26 {
		f = a
		goto e
	}
	c = 90
d:
	r = Fn9813(m, l0, 92)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	f = c
e:
	t = Fn9813(m, l0, base.I32_extend8_s(f))
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	k = e + 1
	if u(j+h) <= u(k) {
		g = d
		goto c
	}
	e = k
	goto f
c:
	return g
b:
	g = 1
	goto c
a:
	return 0
h:
	c = 48
	goto d
g:
	if a == 39 {
		c = a
		goto d
	}
	if a == 92 {
		c = a
		goto d
	}
	f = a
	goto e
}
func Fn28804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, f, r, g, h, s, t, w, x, d, j, k, y, z, l i
	var A, C, D, n, P, Q, E, e, F, G, J, K, o, L, N, R i
	var S, T, q i
	O = m.G0
	c = O - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if r == 1 {
		g = f
		goto d
	}
	if f != 0 {
		goto e
	}
	g = 0
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if h != 0 {
		goto f
	}
	s = 3
g:
	if h != 0 {
		goto h
	}
	t = 4
i:
	if h != 0 {
		goto j
	}
	w = 4
k:
	if r != 0 {
		goto l
	}
	x = w * g
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s*g + t + x
	q = 0
a:
	m.G0 = c + 32
	return q
e:
	d = c + 8
	j = f + -1
	k = *I(p.Add(a, v(u(l0))+8))
	if u(j) < u(k) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	o = 10
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))) = b(o)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	N = base.B2i32(L == 10)
	if L == 10 {
		q = N
		goto a
	}
	R = *I(p.Add(a, v(u(c))+8))
	S = *I(p.Add(a, v(u(c))+20))
	T = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = R + S - T
	q = N
	goto a
f:
	s = 5
	goto g
h:
	t = 8
	goto i
j:
	w = 6
	goto k
l:
	x = 0
	goto m
n:
	y = 6
	z = *I(p.Add(a, u(l0)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if l != 0 {
		goto o
	}
	A = 4
p:
	if l != 0 {
		goto q
	}
	C = 4
r:
	D = A*j + C
	n = z + D
	if l == 0 {
		goto s
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	E = y
	e = P
	F = 4
	G = 5
t:
	if u(e) < u(G*k+D+E*(k-j)) {
		goto c
	}
	J = *I(p.Add(a, v(u(l0))+12))
	if u(J) < u(e) {
		goto c
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+F)), 0, 2))))
	if u(K) <= u(J-e) {
		goto u
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	o = 10
	goto b
o:
	A = y
	goto p
q:
	C = 8
	goto r
s:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	E = 4
	e = Q
	F = 2
	G = 3
	goto t
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = K
	*I(p.Add(a, u(d))) = z + e
	o = 2
	goto b
}
func Fn28877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, r, b, d, c, e, f, g, n, s, o, t, h, j, k, w i
	var x, y, q i
	l = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	if d == c {
		k = c
		goto b
	}
	e = c
	f = (d - c) >> 2
c:
	g = i(u(f) >> 1)
	n = e + g<<2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = Fn28878(m, b+12, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	h = e
e:
	if o != 0 {
		goto f
	}
	j = g
g:
	if j != 0 {
		e = h
		f = j
		goto c
	}
	k = h
b:
	if k == d {
		q = l
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = Fn28878(m, b+12, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = x ^ 1
h:
	m.G0 = b + 16
	return q
a:
	return 0
d:
	h = n + 4
	goto e
f:
	j = f + (g ^ -1)
	goto g
}
func Fn28887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, k, l, n, d, o, q, r, e, f i
	var s, t, w j
	if l1 == l0 {
		goto b
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if g != 1 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(l0))+4)))
	if h&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
a:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	*B(p.Add(a, v(u(l0))+24)) = b(d)
	if d != 1 {
		goto d
	}
	o = i(*B(p.Add(a, v(u(l1))+4)))
	*B(p.Add(a, v(u(l0))+4)) = b(o)
	q = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = q
	r = 1
	*B(p.Add(a, v(u(l1))+4)) = b(r)
	return l0
b:
	return l0
c:
	return 0
d:
	s = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = s
	e = 14
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = t
	f = 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = w
	goto b
}
func Fn29156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, j, c i
	d = m.G0
	a = d - 64
	m.G0 = a
	e = Fn24184(m, l0, 5, l1, 1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = 0
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = l10
	*I(p.Add(b, v(u(a))+56)) = l9
	*I(p.Add(b, v(u(a))+52)) = l8
	*I(p.Add(b, v(u(a))+48)) = l7
	*I(p.Add(b, v(u(a))+44)) = l6
	*I(p.Add(b, v(u(a))+40)) = l5
	*I(p.Add(b, v(u(a))+36)) = l4
	*I(p.Add(b, v(u(a))+32)) = l3
	*I(p.Add(b, v(u(a))+28)) = l1
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(b, v(u(a))+24)) = g
	*I(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+12)) = 5
	*I(p.Add(b, v(u(a))+16)) = a + 24
	h = Fn29150(m, l0, l2, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = h
b:
	m.G0 = a + 64
	return c
a:
	return 0
}
func Fn29463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(88))
	q = Fn29464(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(88))
	b = Fn29465(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(88))
	*I(p.Add(a, v(u(b))+8)) = f + 88
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-88))
	h = y + A*88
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
	Fn29470(m, b)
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
func Fn29571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, k, l, n, o, y, c, z, q, r, s, A, e, B, t i
	var w i
	var f, g, h, j, C, E, F, G d
	x = m.G0
	b = x - 32
	m.G0 = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, u(b))) = j
	if base.F64_gt(f, g) == 0 {
	} else {
		*D(p.Add(a, v(u(b))+16)) = f
		*D(p.Add(a, v(u(b))+24)) = g
	}
	if base.F64_gt(h, j) == 0 {
	} else {
		*D(p.Add(a, u(b))) = h
		*D(p.Add(a, v(u(b))+8)) = j
	}
	k = 16
	l = b + k
	n = b + 8
	o = 0
	y = m.G0
	c = y - k
	m.G0 = c
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if base.F64_lt(C, E) == o {
		q = o
	} else {
		z = Fn29441(m, n, l, c+15)
		a = m.M
		q = z ^ 1
	}
	m.G0 = c + 16
	if q != 0 {
		w = 1
	} else {
		r = b + 24
		s = 0
		A = m.G0
		e = A - 16
		m.G0 = e
		F = *D(p.Add(a, u(b)))
		G = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		if base.F64_lt(F, G) == s {
			t = s
		} else {
			B = Fn29441(m, r, b, e+15)
			a = m.M
			t = B ^ 1
		}
		m.G0 = e + 16
		w = t
	}
	m.G0 = b + 32
	return w
}
func Fn29572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, k, l, n, o, y, c, z, q, r, s, A, e, B, t i
	var w i
	var f, g, h, j, C, E, F, G d
	x = m.G0
	b = x - 32
	m.G0 = b
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = f
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, u(b))) = j
	if base.F64_gt(f, g) == 0 {
	} else {
		*D(p.Add(a, v(u(b))+16)) = f
		*D(p.Add(a, v(u(b))+24)) = g
	}
	if base.F64_gt(h, j) == 0 {
	} else {
		*D(p.Add(a, u(b))) = h
		*D(p.Add(a, v(u(b))+8)) = j
	}
	k = 16
	l = b + k
	n = b + 8
	o = 0
	y = m.G0
	c = y - k
	m.G0 = c
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if base.F64_lt(C, E) == o {
		q = o
	} else {
		z = Fn29441(m, n, l, c+15)
		a = m.M
		q = z ^ 1
	}
	m.G0 = c + 16
	if q != 0 {
		w = 1
	} else {
		r = b + 24
		s = 0
		A = m.G0
		e = A - 16
		m.G0 = e
		F = *D(p.Add(a, u(b)))
		G = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		if base.F64_lt(F, G) == s {
			t = s
		} else {
			B = Fn29441(m, r, b, e+15)
			a = m.M
			t = B ^ 1
		}
		m.G0 = e + 16
		w = t
	}
	m.G0 = b + 32
	return w
}
func Fn29602(m *base.Module, l0 int32) {
	a := m.M
	var h, l, n, o, q, r, s i
	var e, b, f, t, c, w, g d
	var x, y, z j
	_, _, _ = o, q, s
	h = base.AtomicLoad32_8u(m, i(0), i(18367464))
	if h&1 != 0 {
		goto a
	}
	l = Fn8947(m, 18367464)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18367448, 8))) = 4607182418800017408
	*J(p.Add(a, k[18])) = 0
	q = 18367440
	e = d(0)
	b = *D(p.Add(a, base.MemoryEA(m, 18367440, 8, 8)))
	if base.F64_lt(b, e) == 0 {
		c = b
		goto c
	}
	f = base.F64_neg(b)
	*D(p.Add(a, k[17])) = f
	t = *D(p.Add(a, k[18]))
	*D(p.Add(a, k[18])) = base.F64_neg(t)
	c = f
c:
	if base.F64_eq(c, d(0)) != 0 {
		g = e
		goto d
	}
	w = *D(p.Add(a, k[18]))
	g = base.F64_div(base.F64_mul(w, d(1e+06)), c)
d:
	*D(p.Add(a, base.MemoryEA(m, 18367440, 16, 8))) = g
	Fn8949(m, 18367464)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	s = 0
	x = *J(p.Add(a, base.MemoryEA(m, 0, 18367456, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = x
	y = *J(p.Add(a, k[17]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = y
	z = *J(p.Add(a, k[18]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = z
	return
b:
	return
}
func Fn29637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(160))
	q = Fn29638(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(160))
	b = Fn29639(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(160))
	*I(p.Add(a, v(u(b))+8)) = f + 160
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-160))
	h = y + A*160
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
	Fn29644(m, b)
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
func Fn29866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(88))
	q = Fn29867(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(88))
	b = Fn29868(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(88))
	*I(p.Add(a, v(u(b))+8)) = f + 88
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-88))
	h = y + A*88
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
	Fn29873(m, b)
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
func Fn30045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn30046(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn30049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var w, a, f, g, x, o, h, y, j, z, k, A, B, q, l, C i
	var r, c i
	var E, F, G, e, n, s, t, H, I d
	w = m.G0
	a = w - 32
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = 0
	*J(p.Add(b, v(u(a))+16)) = 4614256656552045848
	E = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	F = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(b, v(u(a))+8)) = base.F64_sub(E, F)
	f = a + 8
	G = *D(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 8)))
	e = G
	for {
		if base.F64_gt(e, d(3.141592653589793)) != 0 {
			t = base.F64_add(e, d(-6.283185307179586))
			*D(p.Add(b, u(f))) = t
			e = t
			continue
		}
		break
		break
	}
	n = e
	for {
		if base.F64_le(n, d(-3.141592653589793)) == 0 {
			break
		}
		s = base.F64_add(n, d(6.283185307179586))
		*D(p.Add(b, u(f))) = s
		n = s
		continue
		break
	}
	g = 0
	x = m.G0
	o = 16
	h = x - o
	m.G0 = h
	y = Fn29441(m, a+8, a+24, h+15)
	b = m.M
	m.G0 = h + o
	if y != 0 {
		c = g
	} else {
		j = 16
		z = m.G0
		k = z - j
		m.G0 = k
		A = Fn29441(m, a+8, a+j, k+15)
		b = m.M
		m.G0 = k + j
		if A != 0 {
			c = g
		} else {
			H = *D(p.Add(b, v(u(a))+16))
			*D(p.Add(b, u(a))) = base.F64_neg(H)
			B = m.G0
			q = 16
			l = B - q
			m.G0 = l
			C = Fn29441(m, a+8, a, l+15)
			b = m.M
			m.G0 = l + q
			if C != 0 {
				c = g
			} else {
				I = *D(p.Add(b, v(u(a))+8))
				if base.F64_gt(I, d(0)) != 0 {
					r = -1
				} else {
					r = 1
				}
				c = r
			}
		}
	}
	m.G0 = a + 32
	return c
}
func Fn30080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, g, w, P, Q, l, R, x, S, T, n, U, h, q i
	var y, V, W, X, z, A, Y, Z, C, r, c, e, E, b, F, f d
	var G, H, k, K, s, L, N, o, aa d
	var t j
	O = m.G0
	g = O - 16
	m.G0 = g
	w = 1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 117, 1))))
	if P != w {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	q = w
b:
	m.G0 = g + 16
	return q
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	Q = m.G0
	l = Q - 16
	m.G0 = l
	R = i(*B(p.Add(a, v(u(l0))+117)))
	if R != 0 {
		z = d(0)
		goto e
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	V = *D(p.Add(a, v(u(l0))+104))
	if base.F64_le(base.F64_abs(base.F64_div(y, V)), d(1)) != 0 {
		goto f
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_abs(y)
	x = 0
	S = Fn29370(m, l+8, l0+104)
	a = m.M
	if S == x {
		n = x
		goto g
	}
f:
	W = Fn30078(m, l0, l1)
	a = m.M
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	T = *I(p.Add(a, v(u(l0))+112))
	z = base.F64_mul(base.F64_sub(W, X), base.F64_convert_i32_s(T))
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = z
	n = 1
g:
	m.G0 = l + 16
	if n == 0 {
		q = n
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+112))
	A = d(-1)
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	C = base.F64_div(Y, Z)
	if base.F64_lt(C, A) != 0 {
		goto h
	}
	r = C
i:
	if base.F64_gt(r, d(1)) != 0 {
		goto j
	}
	c = r
k:
	t = base.I64_reinterpret_f64(c)
	h = base.I32_wrap_i64(j(v(t)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto l
	}
	if h+-1072693248|base.I32_wrap_i64(t) != 0 {
		goto m
	}
	o = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	aa = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(U), o), aa)
	q = n
	goto b
h:
	r = A
	goto i
j:
	c = d(1)
	goto k
l:
	if 1071644671 < u(h) {
		goto n
	}
	if u(h+-1048576) < 1044381696 {
		N = c
		goto c
	}
	e = base.F64_mul(c, c)
	o = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto a
m:
	o = base.F64_div(d(0), base.F64_sub(c, c))
	goto a
c:
	o = N
	goto a
n:
	E = d(1)
	b = base.F64_mul(base.F64_sub(E, base.F64_abs(c)), d(0.5))
	F = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), E))
	f = base.F64_sqrt(b)
	if u(h) < 1072640819 {
		goto o
	}
	G = base.F64_add(base.F64_mul(f, F), f)
	s = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(G, G), d(-6.123233995736766e-17)))
p:
	if t < 0 {
		goto q
	}
	L = s
r:
	N = L
	goto c
o:
	H = d(0.7853981633974483)
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & -4294967296)
	K = base.F64_div(base.F64_sub(b, base.F64_mul(k, k)), base.F64_add(f, k))
	s = base.F64_add(base.F64_sub(base.F64_sub(H, base.F64_add(k, k)), base.F64_sub(base.F64_mul(base.F64_add(f, f), F), base.F64_sub(d(6.123233995736766e-17), base.F64_add(K, K)))), H)
	goto p
q:
	L = base.F64_neg(s)
	goto r
}
func Fn30101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(160))
	q = Fn30102(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(160))
	b = Fn30103(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(160))
	*I(p.Add(a, v(u(b))+8)) = f + 160
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-160))
	h = y + A*160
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
	Fn30108(m, b)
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
func Fn30267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn30046(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn30272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(144))
	q = Fn30273(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(144))
	b = Fn30274(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(144))
	*I(p.Add(a, v(u(b))+8)) = f + 144
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-144))
	h = y + A*144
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
	Fn30279(m, b)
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
func Fn31073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, w, b, l, x, f, g, y, n, o, z, h, j, A, k i
	var C, D, E, q, F, G, H, J, d, r, K, L, N, O, P, s i
	var Q, R, S, e, T, U i
	_, _ = H, R
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = t
	for {
		if c == l1+4 {
			break
		}
		w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		b = w
		for {
			if b != c+24 {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if o == 0 {
					h = b
					for {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
						A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
						if h != A {
							h = j
							continue
						}
						break
						break
					}
					k = j
				} else {
					z = Fn31424(m, o)
					a = m.M
					k = z
				}
				C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
				D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				q = D + E
				F = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(q)>>2)&1073741820)), 0, 4)))
				G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+q&15*248)), 36, 1))))
				if G != 1 {
					b = k
					continue
				}
				H = Fn31449(m, c+20, b)
				a = m.M
				Fn9018(m, b, 20)
				a = m.M
				b = k
				continue
				continue
			}
			break
			break
		}
		l = *I(p.Add(a, v(u(c))+4))
		if l == 0 {
			f = c
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
				y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				if f != y {
					f = g
					continue
				}
				break
				break
			}
			n = g
		} else {
			x = Fn31424(m, l)
			a = m.M
			n = x
		}
		c = n
		continue
		break
	}
	J = *I(p.Add(a, u(l1)))
	d = J
	for {
		if d == l1+4 {
			break
		}
		r = Fn31077(m, d)
		a = m.M
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
		if K != 1 {
			d = r
			continue
		}
		L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		O = *I(p.Add(a, v(u(d))+20))
		P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
		s = N + P
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(u(s)>>2)&1073741820)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(Q+s&15*248)), 32, 4))) = -1
		R = Fn31550(m, l1, d)
		a = m.M
		d = r
		continue
		break
	}
	S = *I(p.Add(a, u(l1)))
	e = S
	for {
		if e == l1+4 {
			break
		}
		T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
		if u(T) < 2 {
		} else {
			Fn31551(m, e+20, l0)
			a = m.M
		}
		U = Fn31077(m, e)
		a = m.M
		e = U
		continue
		break
	}
	return
}
func Fn31131(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = s
	e = l0 + 40
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)*g)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)*g)), 0, 4))) = c
	return
}
func Fn31516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	var k, l, n, o j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 1
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841320
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = o
	g = Fn31517(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn31545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, f, l, q, r, s, t, w, b, x, c, G, g, H, K, h i
	var L, N, k, O, P, y, Q, R, z, S, T, U, V, W, X, Y i
	var Z, n, aa, ab, A, ac, d, B, C, o, e, D, E i
	var ad, ae j
	F = base.I32_div_s(l2+-2, i(2))
	f = l0
	l = 0
c:
	q = 1
	r = l << (uint(q) % 32)
	s = r | q
	t = 80
	w = f + l*t
	b = w + t
	x = r + 2
	if x < l2 {
		goto d
	}
	o = s
	e = b
e:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ad
	D = 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+D)), 0, 8))) = ae
	E = 24
	base.MemoryCopy(m, f+E, e+E, i(52))
	if o <= F {
		f = e
		l = o
		goto c
	}
	return e
d:
	c = w + 160
	G = m.G0
	g = G - 16
	m.G0 = g
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn29558(m, H, K, b)
	a = m.M
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, v(u(l1))+4))
	k = Fn29558(m, L, N, c)
	a = m.M
	if h|k != 0 {
		goto f
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, v(u(l1))+4))
	y = Fn29555(m, O, P, b)
	a = m.M
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l1))+4))
	z = Fn29555(m, Q, R, c)
	a = m.M
	if y == z {
		goto g
	}
	d = base.B2i32(y < z)
a:
	m.G0 = g + 16
	if d != 0 {
		goto h
	}
	B = b
i:
	if d != 0 {
		goto j
	}
	C = s
k:
	o = C
	e = B
	goto e
f:
	if h != 0 {
		goto b
	}
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, v(u(l1))+4))
	V = Fn29555(m, T, U, b)
	a = m.M
	if V != -1 {
		goto b
	}
	d = 1
	goto a
g:
	S = Fn31539(m, g+15, b, c)
	a = m.M
	d = S
	goto a
b:
	if k != 0 {
		goto l
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, v(u(l1))+4))
	Y = Fn29555(m, W, X, c)
	a = m.M
	if Y == -1 {
		d = 0
		goto a
	}
l:
	if h != k {
		d = base.B2i32(h < k)
		goto a
	}
	Z = *I(p.Add(a, v(u(l1))+4))
	n = Fn29558(m, Z, b, c)
	a = m.M
	if n == 0 {
		aa = Fn31539(m, g+15, b, c)
		a = m.M
		d = aa
		goto a
	}
	ab = *I(p.Add(a, v(u(l1))+4))
	A = Fn29558(m, ab, c, b)
	a = m.M
	if n != 0-A {
		ac = Fn31539(m, g+15, b, c)
		a = m.M
		d = ac
		goto a
	}
	d = base.B2i32(A < n)
	goto a
h:
	B = c
	goto i
j:
	C = x
	goto k
}
func Fn31654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = 0
	r = *I(p.Add(a, u(k)))
	if c < q {
		goto h
	}
	if g != r {
		e = q
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = r
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn32248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, f, d, b, c, g, h, k, n, o, q, r, s i
	var t, w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l + (e - f)
	b = e
	c = d
	for {
		if b == f {
			break
		}
		t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
		g = 8
		w = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
		h = 16
		b = b + h
		c = c + h
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = k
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
func Fn32976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn32977(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn33107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, w, b, l, x, f, g, y, n, o, z, h, j, A, k i
	var C, D, E, q, F, G, H, J, d, r, K, L, N, O, P, s i
	var Q, R, S, e, T, U i
	_, _ = H, R
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = t
	for {
		if c == l1+4 {
			break
		}
		w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		b = w
		for {
			if b != c+24 {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				if o == 0 {
					h = b
					for {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
						A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
						if h != A {
							h = j
							continue
						}
						break
						break
					}
					k = j
				} else {
					z = Fn31424(m, o)
					a = m.M
					k = z
				}
				C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
				D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				q = D + E
				F = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(q)>>2)&1073741820)), 0, 4)))
				G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+q&15*248)), 36, 1))))
				if G != 1 {
					b = k
					continue
				}
				H = Fn31449(m, c+20, b)
				a = m.M
				Fn9018(m, b, 20)
				a = m.M
				b = k
				continue
				continue
			}
			break
			break
		}
		l = *I(p.Add(a, v(u(c))+4))
		if l == 0 {
			f = c
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
				y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				if f != y {
					f = g
					continue
				}
				break
				break
			}
			n = g
		} else {
			x = Fn31424(m, l)
			a = m.M
			n = x
		}
		c = n
		continue
		break
	}
	J = *I(p.Add(a, u(l1)))
	d = J
	for {
		if d == l1+4 {
			break
		}
		r = Fn31077(m, d)
		a = m.M
		K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
		if K != 1 {
			d = r
			continue
		}
		L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		O = *I(p.Add(a, v(u(d))+20))
		P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
		s = N + P
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(u(s)>>2)&1073741820)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(Q+s&15*248)), 32, 4))) = -1
		R = Fn31550(m, l1, d)
		a = m.M
		d = r
		continue
		break
	}
	S = *I(p.Add(a, u(l1)))
	e = S
	for {
		if e == l1+4 {
			break
		}
		T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
		if u(T) < 2 {
		} else {
			Fn33490(m, e+20, l0)
			a = m.M
		}
		U = Fn31077(m, e)
		a = m.M
		e = U
		continue
		break
	}
	return
}
func Fn33163(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = s
	e = l0 + 40
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	b = 1
	g = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f != b)*g)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e+base.B2i32(f == b)*g)), 0, 4))) = c
	return
}
func Fn33198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn32977(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn33268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn32977(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn33314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn32977(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn33456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	var k, l, n, o j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 1
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841392
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = o
	g = Fn33457(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn33485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var y, b, d, g, h, k, l, n, e, o, q, r, z, s, t, f i
	var a, w, x i
	var A, B j
	y = base.I32_div_s(l2+-2, i(2))
	b = l0
	d = 0
a:
	g = 1
	h = d << (uint(g) % 32)
	k = h | g
	l = 80
	n = b + d*l
	e = n + l
	o = h + 2
	if o < l2 {
		goto b
	}
	f = k
	a = e
c:
	A = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	w = 16
	B = *J(p.Add(c, base.MemoryEA(m, v(u(a+w)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(b+w)), 0, 8))) = B
	x = 24
	base.MemoryCopy(m, b+x, a+x, i(52))
	if f <= y {
		b = a
		d = f
		goto a
	}
	return a
b:
	q = n + 160
	r = Fn33469(m, l1, e, q)
	c = m.M
	z = m.ExcPending
	if z != 0 {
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
func Fn33589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = 0
	r = *I(p.Add(a, u(k)))
	if c < q {
		goto h
	}
	if g != r {
		e = q
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = r
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn34207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, f, d, b, c, g, h, k, n, o, q, r, s i
	var t, w j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = l + (e - f)
	b = e
	c = d
	for {
		if b == f {
			break
		}
		t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
		g = 8
		w = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
		h = 16
		b = b + h
		c = c + h
		continue
		break
	}
	*I(p.Add(a, v(u(l1))+4)) = d
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l1))+4)) = k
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
func Fn34247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, k, l, c, n, o, f, d, q, r, s, t, w, x, y i
	var g, e i
	var z j
	_ = t
	h = m.G0
	b = h - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	*J(p.Add(a, v(u(b))+36)) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = k
c:
	if c != l {
		goto d
	}
	Fn34249(m, b+36, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = m.G0
	f = 16
	d = o - f
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn34278(m, d+12)
	a = m.M
	m.G0 = d + f
	m.G0 = b + 48
	return
b:
	c = c + 24
	goto c
a:
	x = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = m.G0
	g = 16
	e = y - g
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 36
	Fn34278(m, e+12)
	a = m.M
	m.G0 = e + g
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if q == r {
		goto b
	}
	Fn34251(m, c, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn34252(m, b+36, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn34435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn32977(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn35835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn30046(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn36222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	var k, l, n, o j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 1
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841320
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = o
	g = Fn31517(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn36233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = 0
	r = *I(p.Add(a, u(k)))
	if c < q {
		goto h
	}
	if g != r {
		e = q
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = r
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn36244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	var k, l, n, o j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 1
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841320
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = o
	g = Fn31517(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn36261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, f, l, q, r, s, t, w, b, x, c, G, g, H, K, h i
	var L, N, k, O, P, y, Q, R, z, S, T, U, V, W, X, Y i
	var Z, n, aa, ab, A, ac, d, B, C, o, e, D, E i
	var ad, ae j
	F = base.I32_div_s(l2+-2, i(2))
	f = l0
	l = 0
c:
	q = 1
	r = l << (uint(q) % 32)
	s = r | q
	t = 80
	w = f + l*t
	b = w + t
	x = r + 2
	if x < l2 {
		goto d
	}
	o = s
	e = b
e:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ad
	D = 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+D)), 0, 8))) = ae
	E = 24
	base.MemoryCopy(m, f+E, e+E, i(52))
	if o <= F {
		f = e
		l = o
		goto c
	}
	return e
d:
	c = w + 160
	G = m.G0
	g = G - 16
	m.G0 = g
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn29558(m, H, K, b)
	a = m.M
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, v(u(l1))+4))
	k = Fn29558(m, L, N, c)
	a = m.M
	if h|k != 0 {
		goto f
	}
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, v(u(l1))+4))
	y = Fn29555(m, O, P, b)
	a = m.M
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l1))+4))
	z = Fn29555(m, Q, R, c)
	a = m.M
	if y == z {
		goto g
	}
	d = base.B2i32(y < z)
a:
	m.G0 = g + 16
	if d != 0 {
		goto h
	}
	B = b
i:
	if d != 0 {
		goto j
	}
	C = s
k:
	o = C
	e = B
	goto e
f:
	if h != 0 {
		goto b
	}
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, v(u(l1))+4))
	V = Fn29555(m, T, U, b)
	a = m.M
	if V != -1 {
		goto b
	}
	d = 1
	goto a
g:
	S = Fn31539(m, g+15, b, c)
	a = m.M
	d = S
	goto a
b:
	if k != 0 {
		goto l
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, v(u(l1))+4))
	Y = Fn29555(m, W, X, c)
	a = m.M
	if Y == -1 {
		d = 0
		goto a
	}
l:
	if h != k {
		d = base.B2i32(k < h)
		goto a
	}
	Z = *I(p.Add(a, v(u(l1))+4))
	n = Fn29558(m, Z, b, c)
	a = m.M
	if n == 0 {
		aa = Fn31539(m, g+15, b, c)
		a = m.M
		d = aa
		goto a
	}
	ab = *I(p.Add(a, v(u(l1))+4))
	A = Fn29558(m, ab, c, b)
	a = m.M
	if n != 0-A {
		ac = Fn31539(m, g+15, b, c)
		a = m.M
		d = ac
		goto a
	}
	d = base.B2i32(n < A)
	goto a
h:
	B = c
	goto i
j:
	C = x
	goto k
}
func Fn36396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	var k, l, n, o j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 1
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841392
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = o
	g = Fn33457(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn36407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = 0
	r = *I(p.Add(a, u(k)))
	if c < q {
		goto h
	}
	if g != r {
		e = q
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = r
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn36418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	var k, l, n, o j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 1
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841392
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = o
	g = Fn33457(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn36435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var y, b, d, g, h, k, l, n, e, o, q, r, z, s, t, f i
	var a, w, x i
	var A, B j
	y = base.I32_div_s(l2+-2, i(2))
	b = l0
	d = 0
a:
	g = 1
	h = d << (uint(g) % 32)
	k = h | g
	l = 80
	n = b + d*l
	e = n + l
	o = h + 2
	if o < l2 {
		goto b
	}
	f = k
	a = e
c:
	A = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(b)), 8, 8))) = A
	w = 16
	B = *J(p.Add(c, base.MemoryEA(m, v(u(a+w)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(b+w)), 0, 8))) = B
	x = 24
	base.MemoryCopy(m, b+x, a+x, i(52))
	if f <= y {
		b = a
		d = f
		goto a
	}
	return a
b:
	q = n + 160
	r = Fn36420(m, l1, e, q)
	c = m.M
	z = m.ExcPending
	if z != 0 {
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
func Fn36611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, k, l, n, o, d, e, q, r, s, t, w, x i
	var y, z, A j
	_ = s
	f = m.G0
	c = f - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	switch l {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	m.G0 = c + 16
	return 1
b:
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	if r == 0 {
		goto f
	}
	m.ExcPending = 1
c:
	return 0
e:
	d = 8
	e = *I(p.Add(a, v(u(l0))+4))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = z
	Fn36613(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
d:
	Fn36612(m, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	m.G0 = c
	s = Fn9042(m, i(A))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(w)
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn36728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, n, h, j, o, k, f, q, r, s, e i
	var t, g, w, x d
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == c {
		e = c
		goto a
	}
	h = 8
	j = l0 + h
	o = m.G0
	k = 16
	f = o - k
	m.G0 = f
	q = Fn29441(m, j, b+h, f+15)
	a = m.M
	m.G0 = f + k
	if q != 0 {
		e = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	g = base.F64_mul(t, d(3))
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		e = c
		goto a
	}
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(b))) = base.F64_div(w, g)
	Fn36668(m, l1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*D(p.Add(a, u(b))) = base.F64_div(x, g)
	Fn36669(m, l1, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 1
a:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn37217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(144))
	q = Fn37218(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(144))
	b = Fn37219(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(144))
	*I(p.Add(a, v(u(b))+8)) = f + 144
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-144))
	h = y + A*144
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
	Fn37224(m, b)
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
func Fn38108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(168))
	q = Fn38109(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(168))
	b = Fn38110(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(168))
	*I(p.Add(a, v(u(b))+8)) = f + 168
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-168))
	h = y + A*168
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
	Fn38115(m, b)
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
func Fn38415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(168))
	q = Fn38416(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(168))
	b = Fn38417(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(168))
	*I(p.Add(a, v(u(b))+8)) = f + 168
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-168))
	h = y + A*168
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
	Fn38422(m, b)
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
func Fn38702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(168))
	q = Fn38703(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(168))
	b = Fn38704(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(168))
	*I(p.Add(a, v(u(b))+8)) = f + 168
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-168))
	h = y + A*168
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
	Fn38709(m, b)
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
func Fn38945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, r, s, t, w, b, x, f, y, z, g i
	var d, A, h, j, B, C, D, E, F, G, H, e, J i
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(l-n, i(168))
	q = Fn38946(m, l0, o+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(s-t, i(168))
	b = Fn38947(m, c+12, q, w, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	base.MemoryCopy(m, f, l1, i(168))
	*I(p.Add(a, v(u(b))+8)) = f + 168
	y = *I(p.Add(a, v(u(b))+4))
	z = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, u(l0)))
	d = z - g
	A = base.I32_div_s(d, i(-168))
	h = y + A*168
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
	Fn38952(m, b)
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
func Fn39691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, c, e, f, g, h, k, l, j, n, o, r i
	var s, t, w, x d
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	e = *I(p.Add(a, v(u(l2))+8))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	g = *I(p.Add(a, v(u(l3))+8))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(b))) = g
	h = base.F64_gt(t, s)
	if h != 0 {
		k = c
	} else {
		k = e
	}
	if h != 0 {
		l = e
	} else {
		l = c
	}
	j = base.F64_gt(x, w)
	if j != 0 {
		n = f
	} else {
		n = g
	}
	if j != 0 {
		o = g
	} else {
		o = f
	}
	Fn30046(m, l0, l1, b+8, b, k, l, n, o, h, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn39850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, b, e d
	var f, n, o, q, g, r, s, t, h, w, x, y, z i
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	k = m.T0[o].(func(*base.Module, i) d)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	l = m.T0[s].(func(*base.Module, i) d)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = base.F64_sub(j, base.F64_mul(k, l))
	h = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 136, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	b = base.F64_neg(c)
c:
	if base.F64_le(b, d(-3.141592653589793)) == 0 {
		goto d
	}
	e = d(6.283185307179586)
e:
	*D(p.Add(a, v(u(l1))+8)) = base.F64_add(b, e)
f:
	return 0
d:
	if base.F64_gt(b, d(3.141592653589793)) == 0 {
		goto f
	}
	e = d(-6.283185307179586)
	goto e
a:
	return 0
b:
	b = c
	goto c
}
func Fn40000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = *I(p.Add(a, u(k)))
	r = 0
	if c < r {
		goto h
	}
	if l3|base.B2i32(g != q) != 0 {
		e = r
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = q
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn40256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = *I(p.Add(a, u(k)))
	r = 0
	if c < r {
		goto h
	}
	if l3|base.B2i32(g != q) != 0 {
		e = r
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = q
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn40552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, aj, ak, t, c, w, x, e, y, z, A, al, am, an, ao, f i
	var C, E, g, F, G, H, ap, aq, h, K, L, k, N, O, P, ar i
	var as, l, Q, R, n, S, T, V, at, au, W, av, aw, o, X, Y i
	var q, Z, aa, ab, ax, ay, r i
	var ac, s, az, aA, aB, aC, aD d
	var aE, aF, aG, aH, ad, aI, aJ, aK, aL, aM, ae, aN, aO, aP, aQ, aR j
	var af, aS, aT, aU, aV, aW, ag, aX, aY, aZ, a0, a1, ah, a2 j
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	if base.F64_lt(s, az) != 0 {
		goto b
	}
	t = 0
	if base.F64_lt(ac, s) == t {
		r = t
		goto a
	}
	c = *I(p.Add(a, u(l1)))
	w = 8
	x = c + w
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	e = *I(p.Add(a, u(l2)))
	y = e + w
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(x))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(c))) = aH
	*J(p.Add(a, u(e))) = aG
	*J(p.Add(a, u(y))) = aE
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	z = 20
	A = e + z
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = am
	*U(p.Add(a, v(u(e))+16)) = u(ad)
	aI = j(v(ad) >> 32)
	*B(p.Add(a, u(A))) = b(aI)
	an = *I(p.Add(a, u(l1)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ao = *I(p.Add(a, u(l0)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	if base.F64_lt(aA, aB) == 0 {
		r = 1
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	C = 8
	E = f + C
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	g = *I(p.Add(a, u(l1)))
	F = g + C
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = aM
	*J(p.Add(a, u(g))) = aL
	*J(p.Add(a, u(F))) = aJ
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	G = 20
	H = g + G
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = aq
	*U(p.Add(a, v(u(g))+16)) = u(ae)
	aN = j(v(ae) >> 32)
	*B(p.Add(a, u(H))) = b(aN)
	return 1
a:
	return r
b:
	if base.F64_lt(ac, s) != 0 {
		h = *I(p.Add(a, u(l0)))
		K = 8
		L = h + K
		aO = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
		k = *I(p.Add(a, u(l2)))
		N = k + K
		aP = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
		*J(p.Add(a, u(L))) = aP
		aQ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		aR = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, u(h))) = aR
		*J(p.Add(a, u(k))) = aQ
		*J(p.Add(a, u(N))) = aO
		af = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
		O = 20
		P = k + O
		ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(h+O)), 0, 1))) = b(ar)
		as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
		*I(p.Add(a, v(u(h))+16)) = as
		*U(p.Add(a, v(u(k))+16)) = u(af)
		aS = j(v(af) >> 32)
		*B(p.Add(a, u(P))) = b(aS)
		return 1
	}
	l = *I(p.Add(a, u(l0)))
	Q = 8
	R = l + Q
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	n = *I(p.Add(a, u(l1)))
	S = n + Q
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(R))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = aW
	*J(p.Add(a, u(n))) = aV
	*J(p.Add(a, u(S))) = aT
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	T = 20
	V = n + T
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+T)), 0, 1))) = b(at)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = au
	*U(p.Add(a, v(u(n))+16)) = u(ag)
	aX = j(v(ag) >> 32)
	*B(p.Add(a, u(V))) = b(aX)
	W = 1
	av = *I(p.Add(a, u(l2)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	aw = *I(p.Add(a, u(l1)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	if base.F64_lt(aC, aD) == 0 {
		r = W
		goto a
	}
	o = *I(p.Add(a, u(l1)))
	X = 8
	Y = o + X
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	q = *I(p.Add(a, u(l2)))
	Z = q + X
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(Y))) = aZ
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = a1
	*J(p.Add(a, u(q))) = a0
	*J(p.Add(a, u(Z))) = aY
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aa = 20
	ab = q + aa
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+aa)), 0, 1))) = b(ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = ay
	*U(p.Add(a, v(u(q))+16)) = u(ah)
	a2 = j(v(ah) >> 32)
	*B(p.Add(a, u(ab))) = b(a2)
	r = W
	goto a
}
func Fn40553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, aj, ak, t, c, w, x, e, y, z, A, al, am, an, ao, f i
	var C, E, g, F, G, H, ap, aq, h, K, L, k, N, O, P, ar i
	var as, l, Q, R, n, S, T, V, at, au, W, av, aw, o, X, Y i
	var q, Z, aa, ab, ax, ay, r i
	var ac, s, az, aA, aB, aC, aD d
	var aE, aF, aG, aH, ad, aI, aJ, aK, aL, aM, ae, aN, aO, aP, aQ, aR j
	var af, aS, aT, aU, aV, aW, ag, aX, aY, aZ, a0, a1, ah, a2 j
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	if base.F64_lt(s, az) != 0 {
		goto b
	}
	t = 0
	if base.F64_lt(ac, s) == t {
		r = t
		goto a
	}
	c = *I(p.Add(a, u(l1)))
	w = 8
	x = c + w
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	e = *I(p.Add(a, u(l2)))
	y = e + w
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(x))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(c))) = aH
	*J(p.Add(a, u(e))) = aG
	*J(p.Add(a, u(y))) = aE
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	z = 20
	A = e + z
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = am
	*U(p.Add(a, v(u(e))+16)) = u(ad)
	aI = j(v(ad) >> 32)
	*B(p.Add(a, u(A))) = b(aI)
	an = *I(p.Add(a, u(l1)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	ao = *I(p.Add(a, u(l0)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	if base.F64_lt(aA, aB) == 0 {
		r = 1
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	C = 8
	E = f + C
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	g = *I(p.Add(a, u(l1)))
	F = g + C
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = aM
	*J(p.Add(a, u(g))) = aL
	*J(p.Add(a, u(F))) = aJ
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	G = 20
	H = g + G
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = aq
	*U(p.Add(a, v(u(g))+16)) = u(ae)
	aN = j(v(ae) >> 32)
	*B(p.Add(a, u(H))) = b(aN)
	return 1
a:
	return r
b:
	if base.F64_lt(ac, s) != 0 {
		h = *I(p.Add(a, u(l0)))
		K = 8
		L = h + K
		aO = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
		k = *I(p.Add(a, u(l2)))
		N = k + K
		aP = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
		*J(p.Add(a, u(L))) = aP
		aQ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		aR = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, u(h))) = aR
		*J(p.Add(a, u(k))) = aQ
		*J(p.Add(a, u(N))) = aO
		af = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
		O = 20
		P = k + O
		ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(h+O)), 0, 1))) = b(ar)
		as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
		*I(p.Add(a, v(u(h))+16)) = as
		*U(p.Add(a, v(u(k))+16)) = u(af)
		aS = j(v(af) >> 32)
		*B(p.Add(a, u(P))) = b(aS)
		return 1
	}
	l = *I(p.Add(a, u(l0)))
	Q = 8
	R = l + Q
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	n = *I(p.Add(a, u(l1)))
	S = n + Q
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(R))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = aW
	*J(p.Add(a, u(n))) = aV
	*J(p.Add(a, u(S))) = aT
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	T = 20
	V = n + T
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+T)), 0, 1))) = b(at)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = au
	*U(p.Add(a, v(u(n))+16)) = u(ag)
	aX = j(v(ag) >> 32)
	*B(p.Add(a, u(V))) = b(aX)
	W = 1
	av = *I(p.Add(a, u(l2)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8)))
	aw = *I(p.Add(a, u(l1)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	if base.F64_lt(aC, aD) == 0 {
		r = W
		goto a
	}
	o = *I(p.Add(a, u(l1)))
	X = 8
	Y = o + X
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	q = *I(p.Add(a, u(l2)))
	Z = q + X
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(Y))) = aZ
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = a1
	*J(p.Add(a, u(q))) = a0
	*J(p.Add(a, u(Z))) = aY
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aa = 20
	ab = q + aa
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+aa)), 0, 1))) = b(ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = ay
	*U(p.Add(a, v(u(q))+16)) = u(ah)
	a2 = j(v(ah) >> 32)
	*B(p.Add(a, u(ab))) = b(a2)
	r = W
	goto a
}
func Fn40629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40628(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40628(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40628(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40628(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40628(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40628(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40628(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40628(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40628(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40628(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, R, S, s, b, t, w, c, x, T, U, V, W, e, y, z i
	var f, A, X, Y, g, B, C, h, E, Z, aa, k, F, G, l, H i
	var ab, ac, K, ad, ae, n, L, N, o, O, af, ag, q i
	var P, r, ah, ai, aj, ak, al d
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	if base.F64_lt(r, ah) != 0 {
		goto b
	}
	s = 0
	if base.F64_lt(P, r) == s {
		q = s
		goto a
	}
	b = *I(p.Add(a, u(l1)))
	t = 8
	w = b + t
	am = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	c = *I(p.Add(a, u(l2)))
	x = c + t
	an = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(w))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = ap
	*J(p.Add(a, u(c))) = ao
	*J(p.Add(a, u(x))) = am
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = U
	*I(p.Add(a, v(u(c))+16)) = T
	V = *I(p.Add(a, u(l1)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	W = *I(p.Add(a, u(l0)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	if base.F64_lt(ai, aj) == 0 {
		q = 1
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	y = 8
	z = e + y
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	f = *I(p.Add(a, u(l1)))
	A = f + y
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(z))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = at
	*J(p.Add(a, u(f))) = as
	*J(p.Add(a, u(A))) = aq
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = Y
	*I(p.Add(a, v(u(f))+16)) = X
	return 1
a:
	return q
b:
	if base.F64_lt(P, r) != 0 {
		g = *I(p.Add(a, u(l0)))
		B = 8
		C = g + B
		au = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		h = *I(p.Add(a, u(l2)))
		E = h + B
		av = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, u(C))) = av
		aw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(g))) = ax
		*J(p.Add(a, u(h))) = aw
		*J(p.Add(a, u(E))) = au
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
		*I(p.Add(a, v(u(g))+16)) = aa
		*I(p.Add(a, v(u(h))+16)) = Z
		return 1
	}
	k = *I(p.Add(a, u(l0)))
	F = 8
	G = k + F
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	l = *I(p.Add(a, u(l1)))
	H = l + F
	az = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(G))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(k))) = aB
	*J(p.Add(a, u(l))) = aA
	*J(p.Add(a, u(H))) = ay
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = ac
	*I(p.Add(a, v(u(l))+16)) = ab
	K = 1
	ad = *I(p.Add(a, u(l2)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	ae = *I(p.Add(a, u(l1)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	if base.F64_lt(ak, al) == 0 {
		q = K
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	L = 8
	N = n + L
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	o = *I(p.Add(a, u(l2)))
	O = o + L
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(N))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = aF
	*J(p.Add(a, u(o))) = aE
	*J(p.Add(a, u(O))) = aC
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = ag
	*I(p.Add(a, v(u(o))+16)) = af
	q = K
	goto a
}
func Fn40652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, R, S, s, b, t, w, c, x, T, U, V, W, e, y, z i
	var f, A, X, Y, g, B, C, h, E, Z, aa, k, F, G, l, H i
	var ab, ac, K, ad, ae, n, L, N, o, O, af, ag, q i
	var P, r, ah, ai, aj, ak, al d
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	if base.F64_lt(r, ah) != 0 {
		goto b
	}
	s = 0
	if base.F64_lt(P, r) == s {
		q = s
		goto a
	}
	b = *I(p.Add(a, u(l1)))
	t = 8
	w = b + t
	am = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	c = *I(p.Add(a, u(l2)))
	x = c + t
	an = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(w))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = ap
	*J(p.Add(a, u(c))) = ao
	*J(p.Add(a, u(x))) = am
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = U
	*I(p.Add(a, v(u(c))+16)) = T
	V = *I(p.Add(a, u(l1)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	W = *I(p.Add(a, u(l0)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	if base.F64_lt(ai, aj) == 0 {
		q = 1
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	y = 8
	z = e + y
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	f = *I(p.Add(a, u(l1)))
	A = f + y
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(z))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = at
	*J(p.Add(a, u(f))) = as
	*J(p.Add(a, u(A))) = aq
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = Y
	*I(p.Add(a, v(u(f))+16)) = X
	return 1
a:
	return q
b:
	if base.F64_lt(P, r) != 0 {
		g = *I(p.Add(a, u(l0)))
		B = 8
		C = g + B
		au = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		h = *I(p.Add(a, u(l2)))
		E = h + B
		av = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, u(C))) = av
		aw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(g))) = ax
		*J(p.Add(a, u(h))) = aw
		*J(p.Add(a, u(E))) = au
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
		*I(p.Add(a, v(u(g))+16)) = aa
		*I(p.Add(a, v(u(h))+16)) = Z
		return 1
	}
	k = *I(p.Add(a, u(l0)))
	F = 8
	G = k + F
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	l = *I(p.Add(a, u(l1)))
	H = l + F
	az = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(G))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(k))) = aB
	*J(p.Add(a, u(l))) = aA
	*J(p.Add(a, u(H))) = ay
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = ac
	*I(p.Add(a, v(u(l))+16)) = ab
	K = 1
	ad = *I(p.Add(a, u(l2)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	ae = *I(p.Add(a, u(l1)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	if base.F64_lt(ak, al) == 0 {
		q = K
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	L = 8
	N = n + L
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	o = *I(p.Add(a, u(l2)))
	O = o + L
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(N))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = aF
	*J(p.Add(a, u(o))) = aE
	*J(p.Add(a, u(O))) = aC
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = ag
	*I(p.Add(a, v(u(o))+16)) = af
	q = K
	goto a
}
func Fn40672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40671(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40671(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40671(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40671(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40671(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40671(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40671(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40671(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40671(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40671(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40688(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40688(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40688(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40688(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40688(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40688(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40688(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40688(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40688(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40688(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, aj, ak, t, c, w, x, e, y, z, A, al, am, an, ao, f i
	var C, E, g, F, G, H, ap, aq, h, K, L, k, N, O, P, ar i
	var as, l, Q, R, n, S, T, V, at, au, W, av, aw, o, X, Y i
	var q, Z, aa, ab, ax, ay, r i
	var ac, s, az, aA, aB, aC, aD d
	var aE, aF, aG, aH, ad, aI, aJ, aK, aL, aM, ae, aN, aO, aP, aQ, aR j
	var af, aS, aT, aU, aV, aW, ag, aX, aY, aZ, a0, a1, ah, a2 j
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	if base.F64_lt(s, az) != 0 {
		goto b
	}
	t = 0
	if base.F64_lt(ac, s) == t {
		r = t
		goto a
	}
	c = *I(p.Add(a, u(l1)))
	w = 8
	x = c + w
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	e = *I(p.Add(a, u(l2)))
	y = e + w
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(x))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(c))) = aH
	*J(p.Add(a, u(e))) = aG
	*J(p.Add(a, u(y))) = aE
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	z = 20
	A = e + z
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = am
	*U(p.Add(a, v(u(e))+16)) = u(ad)
	aI = j(v(ad) >> 32)
	*B(p.Add(a, u(A))) = b(aI)
	an = *I(p.Add(a, u(l1)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ao = *I(p.Add(a, u(l0)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	if base.F64_lt(aA, aB) == 0 {
		r = 1
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	C = 8
	E = f + C
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	g = *I(p.Add(a, u(l1)))
	F = g + C
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = aM
	*J(p.Add(a, u(g))) = aL
	*J(p.Add(a, u(F))) = aJ
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	G = 20
	H = g + G
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = aq
	*U(p.Add(a, v(u(g))+16)) = u(ae)
	aN = j(v(ae) >> 32)
	*B(p.Add(a, u(H))) = b(aN)
	return 1
a:
	return r
b:
	if base.F64_lt(ac, s) != 0 {
		h = *I(p.Add(a, u(l0)))
		K = 8
		L = h + K
		aO = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
		k = *I(p.Add(a, u(l2)))
		N = k + K
		aP = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
		*J(p.Add(a, u(L))) = aP
		aQ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		aR = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, u(h))) = aR
		*J(p.Add(a, u(k))) = aQ
		*J(p.Add(a, u(N))) = aO
		af = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
		O = 20
		P = k + O
		ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(h+O)), 0, 1))) = b(ar)
		as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
		*I(p.Add(a, v(u(h))+16)) = as
		*U(p.Add(a, v(u(k))+16)) = u(af)
		aS = j(v(af) >> 32)
		*B(p.Add(a, u(P))) = b(aS)
		return 1
	}
	l = *I(p.Add(a, u(l0)))
	Q = 8
	R = l + Q
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	n = *I(p.Add(a, u(l1)))
	S = n + Q
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(R))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = aW
	*J(p.Add(a, u(n))) = aV
	*J(p.Add(a, u(S))) = aT
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	T = 20
	V = n + T
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+T)), 0, 1))) = b(at)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = au
	*U(p.Add(a, v(u(n))+16)) = u(ag)
	aX = j(v(ag) >> 32)
	*B(p.Add(a, u(V))) = b(aX)
	W = 1
	av = *I(p.Add(a, u(l2)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	aw = *I(p.Add(a, u(l1)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	if base.F64_lt(aC, aD) == 0 {
		r = W
		goto a
	}
	o = *I(p.Add(a, u(l1)))
	X = 8
	Y = o + X
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	q = *I(p.Add(a, u(l2)))
	Z = q + X
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(Y))) = aZ
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = a1
	*J(p.Add(a, u(q))) = a0
	*J(p.Add(a, u(Z))) = aY
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aa = 20
	ab = q + aa
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+aa)), 0, 1))) = b(ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = ay
	*U(p.Add(a, v(u(q))+16)) = u(ah)
	a2 = j(v(ah) >> 32)
	*B(p.Add(a, u(ab))) = b(a2)
	r = W
	goto a
}
func Fn40806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, aj, ak, t, c, w, x, e, y, z, A, al, am, an, ao, f i
	var C, E, g, F, G, H, ap, aq, h, K, L, k, N, O, P, ar i
	var as, l, Q, R, n, S, T, V, at, au, W, av, aw, o, X, Y i
	var q, Z, aa, ab, ax, ay, r i
	var ac, s, az, aA, aB, aC, aD d
	var aE, aF, aG, aH, ad, aI, aJ, aK, aL, aM, ae, aN, aO, aP, aQ, aR j
	var af, aS, aT, aU, aV, aW, ag, aX, aY, aZ, a0, a1, ah, a2 j
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	if base.F64_lt(s, az) != 0 {
		goto b
	}
	t = 0
	if base.F64_lt(ac, s) == t {
		r = t
		goto a
	}
	c = *I(p.Add(a, u(l1)))
	w = 8
	x = c + w
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	e = *I(p.Add(a, u(l2)))
	y = e + w
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(x))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(c))) = aH
	*J(p.Add(a, u(e))) = aG
	*J(p.Add(a, u(y))) = aE
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	z = 20
	A = e + z
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))) = b(al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = am
	*U(p.Add(a, v(u(e))+16)) = u(ad)
	aI = j(v(ad) >> 32)
	*B(p.Add(a, u(A))) = b(aI)
	an = *I(p.Add(a, u(l1)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	ao = *I(p.Add(a, u(l0)))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	if base.F64_lt(aA, aB) == 0 {
		r = 1
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	C = 8
	E = f + C
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	g = *I(p.Add(a, u(l1)))
	F = g + C
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(E))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = aM
	*J(p.Add(a, u(g))) = aL
	*J(p.Add(a, u(F))) = aJ
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	G = 20
	H = g + G
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+G)), 0, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = aq
	*U(p.Add(a, v(u(g))+16)) = u(ae)
	aN = j(v(ae) >> 32)
	*B(p.Add(a, u(H))) = b(aN)
	return 1
a:
	return r
b:
	if base.F64_lt(ac, s) != 0 {
		h = *I(p.Add(a, u(l0)))
		K = 8
		L = h + K
		aO = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
		k = *I(p.Add(a, u(l2)))
		N = k + K
		aP = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
		*J(p.Add(a, u(L))) = aP
		aQ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		aR = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, u(h))) = aR
		*J(p.Add(a, u(k))) = aQ
		*J(p.Add(a, u(N))) = aO
		af = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
		O = 20
		P = k + O
		ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(h+O)), 0, 1))) = b(ar)
		as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
		*I(p.Add(a, v(u(h))+16)) = as
		*U(p.Add(a, v(u(k))+16)) = u(af)
		aS = j(v(af) >> 32)
		*B(p.Add(a, u(P))) = b(aS)
		return 1
	}
	l = *I(p.Add(a, u(l0)))
	Q = 8
	R = l + Q
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	n = *I(p.Add(a, u(l1)))
	S = n + Q
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(R))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = aW
	*J(p.Add(a, u(n))) = aV
	*J(p.Add(a, u(S))) = aT
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	T = 20
	V = n + T
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+T)), 0, 1))) = b(at)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = au
	*U(p.Add(a, v(u(n))+16)) = u(ag)
	aX = j(v(ag) >> 32)
	*B(p.Add(a, u(V))) = b(aX)
	W = 1
	av = *I(p.Add(a, u(l2)))
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8)))
	aw = *I(p.Add(a, u(l1)))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	if base.F64_lt(aC, aD) == 0 {
		r = W
		goto a
	}
	o = *I(p.Add(a, u(l1)))
	X = 8
	Y = o + X
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	q = *I(p.Add(a, u(l2)))
	Z = q + X
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(Y))) = aZ
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = a1
	*J(p.Add(a, u(q))) = a0
	*J(p.Add(a, u(Z))) = aY
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aa = 20
	ab = q + aa
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+aa)), 0, 1))) = b(ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = ay
	*U(p.Add(a, v(u(q))+16)) = u(ah)
	a2 = j(v(ah) >> 32)
	*B(p.Add(a, u(ab))) = b(a2)
	r = W
	goto a
}
func Fn40879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40878(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40878(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40878(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40878(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40878(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40878(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40878(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40878(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40878(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40878(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, R, S, s, b, t, w, c, x, T, U, V, W, e, y, z i
	var f, A, X, Y, g, B, C, h, E, Z, aa, k, F, G, l, H i
	var ab, ac, K, ad, ae, n, L, N, o, O, af, ag, q i
	var P, r, ah, ai, aj, ak, al d
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	if base.F64_lt(r, ah) != 0 {
		goto b
	}
	s = 0
	if base.F64_lt(P, r) == s {
		q = s
		goto a
	}
	b = *I(p.Add(a, u(l1)))
	t = 8
	w = b + t
	am = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	c = *I(p.Add(a, u(l2)))
	x = c + t
	an = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(w))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = ap
	*J(p.Add(a, u(c))) = ao
	*J(p.Add(a, u(x))) = am
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = U
	*I(p.Add(a, v(u(c))+16)) = T
	V = *I(p.Add(a, u(l1)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	W = *I(p.Add(a, u(l0)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	if base.F64_lt(ai, aj) == 0 {
		q = 1
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	y = 8
	z = e + y
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	f = *I(p.Add(a, u(l1)))
	A = f + y
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(z))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = at
	*J(p.Add(a, u(f))) = as
	*J(p.Add(a, u(A))) = aq
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = Y
	*I(p.Add(a, v(u(f))+16)) = X
	return 1
a:
	return q
b:
	if base.F64_lt(P, r) != 0 {
		g = *I(p.Add(a, u(l0)))
		B = 8
		C = g + B
		au = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		h = *I(p.Add(a, u(l2)))
		E = h + B
		av = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, u(C))) = av
		aw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(g))) = ax
		*J(p.Add(a, u(h))) = aw
		*J(p.Add(a, u(E))) = au
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
		*I(p.Add(a, v(u(g))+16)) = aa
		*I(p.Add(a, v(u(h))+16)) = Z
		return 1
	}
	k = *I(p.Add(a, u(l0)))
	F = 8
	G = k + F
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	l = *I(p.Add(a, u(l1)))
	H = l + F
	az = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(G))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(k))) = aB
	*J(p.Add(a, u(l))) = aA
	*J(p.Add(a, u(H))) = ay
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = ac
	*I(p.Add(a, v(u(l))+16)) = ab
	K = 1
	ad = *I(p.Add(a, u(l2)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	ae = *I(p.Add(a, u(l1)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	if base.F64_lt(ak, al) == 0 {
		q = K
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	L = 8
	N = n + L
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	o = *I(p.Add(a, u(l2)))
	O = o + L
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(N))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = aF
	*J(p.Add(a, u(o))) = aE
	*J(p.Add(a, u(O))) = aC
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = ag
	*I(p.Add(a, v(u(o))+16)) = af
	q = K
	goto a
}
func Fn40909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, R, S, s, b, t, w, c, x, T, U, V, W, e, y, z i
	var f, A, X, Y, g, B, C, h, E, Z, aa, k, F, G, l, H i
	var ab, ac, K, ad, ae, n, L, N, o, O, af, ag, q i
	var P, r, ah, ai, aj, ak, al d
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	if base.F64_lt(r, ah) != 0 {
		goto b
	}
	s = 0
	if base.F64_lt(P, r) == s {
		q = s
		goto a
	}
	b = *I(p.Add(a, u(l1)))
	t = 8
	w = b + t
	am = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	c = *I(p.Add(a, u(l2)))
	x = c + t
	an = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(w))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = ap
	*J(p.Add(a, u(c))) = ao
	*J(p.Add(a, u(x))) = am
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = U
	*I(p.Add(a, v(u(c))+16)) = T
	V = *I(p.Add(a, u(l1)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	W = *I(p.Add(a, u(l0)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	if base.F64_lt(ai, aj) == 0 {
		q = 1
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	y = 8
	z = e + y
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	f = *I(p.Add(a, u(l1)))
	A = f + y
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(z))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(e))) = at
	*J(p.Add(a, u(f))) = as
	*J(p.Add(a, u(A))) = aq
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = Y
	*I(p.Add(a, v(u(f))+16)) = X
	return 1
a:
	return q
b:
	if base.F64_lt(P, r) != 0 {
		g = *I(p.Add(a, u(l0)))
		B = 8
		C = g + B
		au = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		h = *I(p.Add(a, u(l2)))
		E = h + B
		av = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		*J(p.Add(a, u(C))) = av
		aw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(g))) = ax
		*J(p.Add(a, u(h))) = aw
		*J(p.Add(a, u(E))) = au
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
		*I(p.Add(a, v(u(g))+16)) = aa
		*I(p.Add(a, v(u(h))+16)) = Z
		return 1
	}
	k = *I(p.Add(a, u(l0)))
	F = 8
	G = k + F
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	l = *I(p.Add(a, u(l1)))
	H = l + F
	az = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(G))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(k))) = aB
	*J(p.Add(a, u(l))) = aA
	*J(p.Add(a, u(H))) = ay
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = ac
	*I(p.Add(a, v(u(l))+16)) = ab
	K = 1
	ad = *I(p.Add(a, u(l2)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	ae = *I(p.Add(a, u(l1)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	if base.F64_lt(ak, al) == 0 {
		q = K
		goto a
	}
	n = *I(p.Add(a, u(l1)))
	L = 8
	N = n + L
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	o = *I(p.Add(a, u(l2)))
	O = o + L
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(N))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = aF
	*J(p.Add(a, u(o))) = aE
	*J(p.Add(a, u(O))) = aC
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(n))+16)) = ag
	*I(p.Add(a, v(u(o))+16)) = af
	q = K
	goto a
}
func Fn40926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40925(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40925(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40925(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40925(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40925(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40925(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40925(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40925(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40925(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40925(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40942(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40942(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40942(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40942(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40942(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn40944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, e, l, n, o, q, r, s, t, w, x, y, f, z i
	var A, B, C, b i
	var g, c, E, F, G, H, J d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(c, E) != 0 {
		goto b
	}
	e = 0
	if base.F64_lt(g, c) == e {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, u(l2)))
	Fn40942(m, l, n)
	a = m.M
	o = *I(p.Add(a, u(l1)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	q = *I(p.Add(a, u(l0)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if base.F64_lt(F, G) == 0 {
		b = 1
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, u(l1)))
	Fn40942(m, r, s)
	a = m.M
	return 1
a:
	return b
b:
	if base.F64_lt(g, c) != 0 {
		t = *I(p.Add(a, u(l0)))
		w = *I(p.Add(a, u(l2)))
		Fn40942(m, t, w)
		a = m.M
		return 1
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, u(l1)))
	Fn40942(m, x, y)
	a = m.M
	f = 1
	z = *I(p.Add(a, u(l2)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	A = *I(p.Add(a, u(l1)))
	J = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(H, J) == 0 {
		b = f
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, u(l2)))
	Fn40942(m, B, C)
	a = m.M
	b = f
	goto a
}
func Fn41219(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if r != 0 {
		goto e
	}
	h = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + h
	Fn41181(m, l2, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	c = c + 8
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
func Fn41246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = 0
	r = *I(p.Add(a, u(k)))
	if c < q {
		goto h
	}
	if g != r {
		e = q
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = r
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn41426(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	if r != 0 {
		goto e
	}
	h = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g + h
	Fn41096(m, l2, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	c = c + 8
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
func Fn41453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, A, f, b, g, h, c, C, k, l, j, d, n, o, q i
	var r, D, E, s, t, w, x, e i
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if y != 1 {
		e = 0
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	f = -1
	b = A
	g = f
	h = f
	c = f
c:
	if b == z {
		goto d
	}
	C = *I(p.Add(a, u(l0)))
	k = b + 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	j = C + 4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d != 0 {
		goto e
	}
	o = 0
f:
	if o != 0 {
		s = g
		t = h
		w = c
		goto g
	}
	q = 0
	r = *I(p.Add(a, u(k)))
	if c < q {
		goto h
	}
	if g != r {
		e = q
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = r
	t = D
	w = E
g:
	b = b + 16
	g = s
	h = t
	c = w
	goto c
a:
	return e
d:
	x = 0
	if c < x {
		e = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	e = 1
	goto a
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if l < n {
		j = d
		goto b
	}
	if !(n < l) {
		o = 1
		goto f
	}
	j = d + 4
	goto b
}
func Fn42342(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var R, E, g, S, l, y, T, n i
	var h, U, q, r, V, W, X, Y, f, F, Z, s, z, A, t, aa d
	var ab, G, ac, w, H, I, c, e, J, b, K, k, L, N, o, O d
	var B, P, Q, x d
	var C j
	R = m.G0
	E = 16
	g = R - E
	m.G0 = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	S = m.G0
	l = S - E
	m.G0 = l
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto d
	}
	if u(y) < 1045430272 {
		f = h
		goto a
	}
	U = Fn11985(m, h, d(0), 0)
	a = m.M
	f = U
a:
	m.G0 = l + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = f
	F = d(1)
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*D(p.Add(a, u(g))) = base.F64_sub(F, Z)
	s = *D(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	if base.F64_ge(z, d(1e-07)) == 0 {
		goto e
	}
	A = d(1)
	t = base.F64_mul(z, s)
	aa = Fn9283(m, base.F64_div(base.F64_sub(A, t), base.F64_add(t, A)))
	a = m.M
	ab = *D(p.Add(a, u(g)))
	G = base.F64_mul(base.F64_add(base.F64_mul(base.F64_div(d(-0.5), z), aa), base.F64_div(s, base.F64_sub(A, base.F64_mul(t, t)))), ab)
f:
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	w = base.F64_div(G, ac)
	if base.F64_lt(w, d(0)) != 0 {
		goto g
	}
	H = d(0)
h:
	if base.F64_gt(w, d(0)) != 0 {
		goto i
	}
	I = H
j:
	if base.F64_gt(base.F64_abs(w), d(1)) != 0 {
		goto k
	}
	c = w
l:
	C = base.I64_reinterpret_f64(c)
	n = base.I32_wrap_i64(j(v(C)>>32)) & 2147483647
	if u(n) < 1072693248 {
		goto m
	}
	if n+-1072693248|base.I32_wrap_i64(C) != 0 {
		goto n
	}
	x = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
b:
	m.G0 = g + 16
	return x
d:
	if !(u(y) < 2146435072) {
		f = base.F64_sub(h, h)
		goto a
	}
	T = Fn11984(m, h, l)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	r = *D(p.Add(a, u(l)))
	switch T & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	V = Fn11985(m, r, q, 1)
	a = m.M
	f = V
	goto a
q:
	Y = Fn11982(m, r, q)
	a = m.M
	f = base.F64_neg(Y)
	goto a
p:
	X = Fn11985(m, r, q, 1)
	a = m.M
	f = base.F64_neg(X)
	goto a
o:
	W = Fn11982(m, r, q)
	a = m.M
	f = W
	goto a
e:
	G = base.F64_add(s, s)
	goto f
g:
	H = d(-1)
	goto h
i:
	I = F
	goto j
k:
	c = I
	goto l
m:
	if 1071644671 < u(n) {
		goto r
	}
	if u(n+-1048576) < 1044381696 {
		Q = c
		goto c
	}
	e = base.F64_mul(c, c)
	x = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto b
n:
	x = base.F64_div(d(0), base.F64_sub(c, c))
	goto b
c:
	x = Q
	goto b
r:
	J = d(1)
	b = base.F64_mul(base.F64_sub(J, base.F64_abs(c)), d(0.5))
	K = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), J))
	k = base.F64_sqrt(b)
	if u(n) < 1072640819 {
		goto s
	}
	L = base.F64_add(base.F64_mul(k, K), k)
	B = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(L, L), d(-6.123233995736766e-17)))
t:
	if C < 0 {
		goto u
	}
	P = B
v:
	Q = P
	goto c
s:
	N = d(0.7853981633974483)
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(k) & -4294967296)
	O = base.F64_div(base.F64_sub(b, base.F64_mul(o, o)), base.F64_add(k, o))
	B = base.F64_add(base.F64_sub(base.F64_sub(N, base.F64_add(o, o)), base.F64_sub(base.F64_mul(base.F64_add(k, k), K), base.F64_sub(d(6.123233995736766e-17), base.F64_add(O, O)))), N)
	goto t
u:
	P = base.F64_neg(B)
	goto v
}
func Fn43195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, g, t, h, w, j, k, x, b, y, z, l, A, n i
	var o, e, C, E, f, F, G, c i
	var H, J d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q == 3 {
		c = 0
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	g = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if u(g) < 2 {
		c = 1
		goto a
	}
	if g != 2 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = w + -24
	k = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(b))) = J
	y = Fn29370(m, b+8, b)
	a = m.M
	if y == k {
		l = k
		goto e
	}
	z = Fn29440(m, h, j)
	a = m.M
	l = z
e:
	m.G0 = b + 16
	if l == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+8))
	f = A
c:
	if f == 3 {
		c = 0
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 9, 1))))
	c = G ^ 1
a:
	return c & 1
d:
	return 0
b:
	n = *I(p.Add(a, v(u(l0))+8))
	o = 1
	e = n | o
	*I(p.Add(a, v(u(l0))+8)) = e
	if u(o) < u(n) {
		f = e
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if E == 0 {
		f = e
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
	c = 0
	goto a
}
func Fn43204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, g, t, h, w, j, k, x, b, y, z, l, A, n i
	var o, e, C, E, f, F, G, c i
	var H, J d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q == 3 {
		c = 0
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	g = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if u(g) < 2 {
		c = 1
		goto a
	}
	if g != 2 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = w + -24
	k = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	H = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(b))) = J
	y = Fn29370(m, b+8, b)
	a = m.M
	if y == k {
		l = k
		goto e
	}
	z = Fn29440(m, h, j)
	a = m.M
	l = z
e:
	m.G0 = b + 16
	if l == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+8))
	f = A
c:
	if f == 3 {
		c = 0
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 9, 1))))
	c = G ^ 1
a:
	return c & 1
d:
	return 0
b:
	n = *I(p.Add(a, v(u(l0))+8))
	o = 1
	e = n | o
	*I(p.Add(a, v(u(l0))+8)) = e
	if u(o) < u(n) {
		f = e
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+4))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if E == 0 {
		f = e
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
	c = 0
	goto a
}
func Fn43742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, b, q, d, r, s, e, t, f, g, w, x, y i
	var k i
	var z, A, C, D j
	_, _, _ = s, t, x
	l = m.G0
	c = l - 16
	m.G0 = c
	n = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 5172, 2))) = h(n)
	z = *J(p.Add(a, base.MemoryEA(m, 0, 9958144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
	Fn14770(m, l1, c+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = l0 + 4
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if q&15 != 0 {
		goto d
	}
	d = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if r == d {
		goto e
	}
d:
	s = Fn9547(m, b, 0)
	a = m.M
e:
	if l2 != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	C = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))))
	D = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 3168, 4))))
	if v(D) <= v(A+C) {
		goto b
	}
	t = Fn9550(m, b)
	a = m.M
c:
	k = 0
f:
	m.G0 = c + 16
	return k
a:
	return 0
b:
	f = 0
	g = Fn43665(m, l0, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9550(m, b)
	a = m.M
	if g != 0 {
		k = g
		goto f
	}
	Fn43666(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn43872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, j, d, k, l, n, o, e, q, r, s, t, w i
	_, _ = l, t
	f = m.G0
	c = f - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if g != 0 {
		goto c
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(h)
	j = 1
	*B(p.Add(a, v(u(l0))+4)) = b(j)
d:
	o = 0
	*B(p.Add(a, v(u(l0))+48)) = b(o)
	e = l1 + 96
	Fn28293(m, c+8, l0+112, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if r != 0 {
		goto b
	}
	s = 1
	*B(p.Add(a, v(u(l0))+49)) = b(s)
	t = Fn7950(m, l0+52, 967593, 34)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	k = d ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(k)
	if d != 0 {
		goto d
	}
	l = Fn7950(m, l0+52, 271274, 93)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
}
func Fn43991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, d, f, g, h i
	a = Fn52593(m, l0, l1, l2)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 192, 4))) = d
	*I(p.Add(c, v(u(a))+160)) = d
	*J(p.Add(c, v(u(a))+152)) = 0
	*I(p.Add(c, v(u(a))+140)) = d
	f = 1
	*B(p.Add(c, v(u(a))+136)) = b(f)
	*I(p.Add(c, v(u(a))+132)) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 260, 4))) = 10997528
	*I(p.Add(c, v(u(a))+128)) = 11010380
	*I(p.Add(c, u(a))) = 11010328
	*I(p.Add(c, v(u(a))+172)) = a + 88
	*I(p.Add(c, v(u(a))+168)) = a + 40
	g = *I(p.Add(c, base.MemoryEA(m, 0, 17709724, 4)))
	h = *I(p.Add(c, v(u(a))+60))
	*I(p.Add(c, v(u(a))+144)) = g & h
	base.MemoryFill(m, a+264, i(0), i(68))
	return a
}
func Fn44063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, d, s, e, f, t, w, x, g, h, y, z, k, A i
	var c, C, D, l, E, F, G, n, b i
	var H, K j
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6984), 4)))))
	if o == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 92, 4)))
	s = Fn9471(m, 860367, d)
	a = m.M
	if s != 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 1440, 8)))
	*J(p.Add(a, v(u(e))+1440)) = H | 1048576
	f = 1
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6984), 4)))))
	if t == f {
		h = f
		goto c
	}
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	if y != z {
		goto e
	}
	k = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1848, 1))))
	if A != k {
		b = k
		goto a
	}
e:
	c = 1
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6984), 4)))))
	if C != c {
		goto f
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14200, 1))))
	if D&1 != 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+1492))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1442, 1))))
	if E&16 != 0 {
		b = c
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 6544, 4)))
	if F != 0 {
		b = c
		goto a
	}
f:
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6984), 4)))))
	if G != 0 {
		goto g
	}
	n = 0
h:
	b = n
a:
	return b
c:
	return h
d:
	w = Fn9471(m, 781868, d)
	a = m.M
	if w == 0 {
		goto i
	}
	x = Fn9471(m, 886421, d)
	a = m.M
	if x != 0 {
		goto b
	}
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 1440, 8)))
	*J(p.Add(a, v(u(g))+1440)) = K & -1048577
	h = 2
	goto c
g:
	n = 2
	goto h
}
func Fn44607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, E, d, F, G, o, e, f, q, r, s, t, w, g, H, J i
	var K, L, N, O, P, h, Q, R, x, j, k, l, y, z, A, C i
	var D, n, S, T, U, V, W, X, c i
	b = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	o = i(u(G+31)>>3)&536870908 + -4
	if o == b {
		g = b
		goto b
	}
	e = E
	f = F
	q = o
d:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if r != s {
		goto e
	}
	t = 1
	w = q + -1
	if w != 0 {
		e = e + t
		f = f + t
		q = w
		goto d
	}
	g = b
b:
	if g != 0 {
		c = b
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if H|K != L|O {
		c = b
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	x = i(u(R+31)>>3)&536870908 + -4
	j = 0
	if x == j {
		n = j
		goto c
	}
	k = P
	l = Q
	y = x
f:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if z != A {
		goto g
	}
	C = 1
	D = y + -1
	if D != 0 {
		k = k + C
		l = l + C
		y = D
		goto f
	}
	n = j
c:
	if n != 0 {
		c = b
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	c = base.B2i32(S|U == V|X)
a:
	return c
e:
	g = r - s
	goto b
g:
	n = z - A
	goto c
}
func Fn44642(m *base.Module, l0 int32, l1 int32) {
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
	Fn44644(m, l0, j)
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
func Fn44735(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 11013000
	*I(p.Add(a, u(l0))) = 11012560
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	*J(p.Add(a, v(u(l0))+84)) = 0
	*I(p.Add(a, v(u(l0))+64)) = 11013000
	d = *I(p.Add(a, v(u(l0))+72))
	if d == c {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	e = 0
	*I(p.Add(a, v(u(l0))+76)) = e
	*J(p.Add(a, v(u(l0))+68)) = 0
	*I(p.Add(a, v(u(l0))+32)) = 11012844
	*I(p.Add(a, v(u(l0))+16)) = 11012700
	f = *I(p.Add(a, v(u(l0))+48))
	if f == e {
	} else {
		Fn9016(m, f)
		a = m.M
		g = 0
		*I(p.Add(a, v(u(l0))+60)) = g
		*I(p.Add(a, v(u(l0))+48)) = g
	}
	return l0
}
func Fn44793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, e, h, l, n, d, f, o, q, r, s, t, w i
	var x j
	_ = l
	g = m.G0
	c = g - 32
	m.G0 = c
	e = Fn9012(m, 44)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17901600, 4)))
	d = *I(p.Add(a, k[19]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	*I(p.Add(a, v(u(c))+16)) = d
	q = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, v(u(c))+12)) = n
	r = Fn44795(m, e, 10, c+24, c+16, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = r
	m.G0 = c + 32
	return
a:
	return
b:
	t = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 44)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn44847(m *base.Module, l0 int32) {
	a := m.M
	var h, e, k, f, l, n, c, d, o, q i
	var g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != 0 {
	} else {
		e = 0
		k = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(e), base.Ui32(i(1))))
		if k == e {
		} else {
			for {
				f = Fn9143(m)
				a = m.M
				if f != 0 {
					l = m.G1
					*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = f
				} else {
				}
				n = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
				if n != 0 {
					continue
				}
				break
				break
			}
		}
	}
	c = *I(p.Add(a, u(l0)))
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 1))) = b(d)
	*I(p.Add(a, v(u(c))+1088)) = d
	*J(p.Add(a, v(u(c))+1080)) = 0
	*B(p.Add(a, v(u(c))+56)) = b(d)
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, u(c))) = d
	base.MemoryFill(m, c+8, i(0), i(42))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+1096)) = 255
	o = *I(p.Add(a, v(u(l0))+8))
	if o != 0 {
	} else {
		q = 0
		base.AtomicStore32_8(m, l0, i(12), q)
	}
	return
}
func Fn44871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, r, s, g, t, w, h, c, x, k, b, d, y, l, n, o i
	var q, e i
	var z, A j
	f = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, v(u(l0))+8))
	if s < f {
		goto d
	}
	g = l0 + 12
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g+t<<2+-4)), 0, 4)))
	h = l1 + 8
	c = Fn44867(m, w, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = c
h:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if b == 0 {
		goto i
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	if A == z {
		k = b
		goto h
	}
i:
	if l2 == 0 {
		q = b
		goto a
	}
	if c == b {
		goto b
	}
	d = c
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	n = base.B2i32(l == l2)
	if l == l2 {
		e = n
		goto c
	}
	o = *I(p.Add(a, u(d)))
	if o != b {
		d = o
		goto j
	}
	e = n
c:
	return e
a:
	e = base.B2i32(c == q)
	goto c
b:
	return 0
g:
	if l2 == 0 {
		q = f
		goto a
	}
	goto b
d:
	g = r
	goto e
f:
	return 0
}
func Fn44873(m *base.Module, l0 int32, l1 int32) {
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
	Fn44874(m, l0, j)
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
func Fn44953(m *base.Module, l0 int32, l1 int32) {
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
	Fn44957(m, l0, j)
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
func Fn45073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, O, e, y, P, d, Q, R, S, T, U, V, W, c, z, A i
	var X, Y, C, Z, f, k, D, l, n, o, g, E, F, aa, G, q i
	var H, r, s, t, h, J, K, ab, L, ac, w, ad, N, ae i
	var af j
	x = 0
	O = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = x
	*I(p.Add(a, u(l0))) = 11013556
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(base.B2i32(l1 == x))
	e = l0 + 4
	if l1 != 0 {
		goto d
	}
	y = Fn9012(m, 9272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	d = Fn24075(m, y, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 3380, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = d
	S = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4))) = d
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4404, 1))) = b(T)
	U = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+380)), 0, 4))) = d + 12
	V = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6204, 4))) = V
	W = *I(p.Add(a, u(e)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4260, 4)))
	z = 228328
	A = 61366
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if Y != 1 {
		goto g
	}
	C = 0
	*I(p.Add(a, v(u(c))+72)) = C
	*B(p.Add(a, v(u(c))+76)) = b(C)
	Z = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, Z)
	a = m.M
g:
	f = 0
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = f
	*I(p.Add(a, v(u(c))+64)) = f
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = X
	k = Fn9478(m, z)
	a = m.M
	if k == f {
		goto h
	}
	D = 95
	if u(k) < u(D) {
		goto i
	}
	l = D
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = l
	n = z
	o = l
	g = c + 100
k:
	if o == 0 {
		goto l
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(E)
	F = 1
	if E != 0 {
		n = n + F
		o = o + -1
		g = g + F
		goto k
	}
a:
	q = Fn9478(m, A)
	a = m.M
	if q == 0 {
		goto m
	}
	H = 255
	if u(q) < u(H) {
		goto n
	}
	r = H
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = r
	s = r
	t = A
	h = c + 564
p:
	if s == 0 {
		goto q
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(J)
	K = 1
	if J != 0 {
		s = s + -1
		t = t + K
		h = h + K
		goto p
	}
b:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if w == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4260, 4)))
	if ad != c {
		goto c
	}
	N = 1
	base.AtomicStore32_8(m, w, i(9081), N)
	ae = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, ae, i(9082), N)
c:
	return l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l1
	return l0
f:
	R = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = O
	Fn9018(m, y, 9272)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
e:
	return 0
h:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = G
	*B(p.Add(a, v(u(c))+100)) = b(G)
	goto a
i:
	l = k
	goto j
l:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aa)
	goto a
m:
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = L
	*B(p.Add(a, v(u(c))+564)) = b(L)
	goto b
n:
	r = q
	goto o
q:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ab)
	goto b
}
func Fn45231(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d, e i
	if l0 == 0 {
	} else {
		a = l0
		for {
			c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
			d = 0
			*I(p.Add(b, v(u(a))+12)) = d
			e = *I(p.Add(b, u(a)))
			if c == d {
			} else {
				Fn9058(m, c)
				b = m.M
			}
			Fn9058(m, a)
			b = m.M
			if e != 0 {
				a = e
				continue
			}
			break
			break
		}
	}
	return
}
func Fn45528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, k, c, l, d, n, o, q, r, e, s, f i
	var t, w j
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < g {
	} else {
		h = *I(p.Add(a, u(l0)))
		k = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, h, k&2147483647)
		a = m.M
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = t
	c = 8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = l
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(d)
	*B(p.Add(a, u(l1))) = b(d)
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < n {
	} else {
		o = *I(p.Add(a, v(u(l0))+12))
		q = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, o, q&2147483647)
		a = m.M
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = w
	f = 20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = r
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))) = b(e)
	*B(p.Add(a, v(u(l1))+12)) = b(e)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = s
	return
}
func Fn45810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, o, c, q, j, r, s, t, l, w, x, e, y, z, f, A i
	var C, D, E, n, d, F, G, g, H, J, h i
	_, _, _, _ = s, x, H, J
	if l3 != 0 {
		goto e
	}
	if l4 != 0 {
		h = 0
		goto a
	}
e:
	b = l0 + 1140
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	c = o + 1860
	if l2 == 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if q&15 != 0 {
		goto f
	}
	j = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(j), base.Ui32(i(10))))
	if r == j {
		goto g
	}
f:
	s = Fn9547(m, c, 0)
	a = m.M
g:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if t&15 != 0 {
		goto h
	}
	l = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if w == l {
		goto b
	}
h:
	x = Fn9547(m, b, 0)
	a = m.M
b:
	e = 0
	if l3 == e {
		d = e
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+v(k[20])))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 2600, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if f == 0 {
		d = e
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if D != 0 {
		goto i
	}
	n = 0
j:
	d = n
c:
	if l4 != 0 {
		g = d
		goto k
	}
	F = Fn45563(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	g = F | d
k:
	if l2 == 0 {
		h = g
		goto a
	}
	H = Fn9550(m, b)
	a = m.M
	J = Fn9550(m, c)
	a = m.M
	h = g
a:
	return h
d:
	return 0
i:
	n = 2
	goto j
}
func Fn45873(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 11013000
	*I(p.Add(a, u(l0))) = 11020052
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	*J(p.Add(a, v(u(l0))+84)) = 0
	*I(p.Add(a, v(u(l0))+64)) = 11013000
	d = *I(p.Add(a, v(u(l0))+72))
	if d == c {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	e = 0
	*I(p.Add(a, v(u(l0))+76)) = e
	*J(p.Add(a, v(u(l0))+68)) = 0
	*I(p.Add(a, v(u(l0))+32)) = 11012844
	*I(p.Add(a, v(u(l0))+16)) = 11020172
	f = *I(p.Add(a, v(u(l0))+48))
	if f == e {
	} else {
		Fn9016(m, f)
		a = m.M
		g = 0
		*I(p.Add(a, v(u(l0))+60)) = g
		*I(p.Add(a, v(u(l0))+48)) = g
	}
	return l0
}
func Fn46400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, n, o, q, c, r, f, s, g, t, w, x, y, d, z i
	var A, e, B, h, C, j, D, E, F, G, k i
	_, _, _ = r, B, F
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = *I(p.Add(a, v(u(l0))+88))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	r = base.B2i32(c < b)
	if c < b {
		goto b
	}
	f = l1
c:
	s = *I(p.Add(a, v(u(l1))+4))
	if c < b {
		goto d
	}
	g = c
e:
	t = *I(p.Add(a, v(u(l0))+108))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, l0, f, f+g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = m.T0[n].(func(*base.Module, i, i) i)(m, l0, o*x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if u(l3) < u(d) {
		k = b
		goto f
	}
	A = *I(p.Add(a, u(l1)))
	e = i(*S(p.Add(a, v(u(l1))+11)))
	B = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	h = l1
h:
	C = *I(p.Add(a, v(u(l1))+4))
	if e < 0 {
		goto i
	}
	j = e
j:
	D = *I(p.Add(a, v(u(l0))+112))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, l2, d, d, h, j, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = d
f:
	return k
b:
	f = q
	goto c
d:
	g = s
	goto e
a:
	return 0
g:
	h = A
	goto h
i:
	j = C
	goto j
}
func Fn46519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, k, l, n, o, q, r, s, t, w i
	var x j
	_ = l
	e = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	g = Fn48400(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = Fn11138(m, c+12, 855457)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn48412(m, g, l1, d, c+24, c+31)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(d)))
	Fn9058(m, t)
	a = m.M
c:
	w = *I(p.Add(a, v(u(c))+24))
	m.G0 = c + 32
	return w
b:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(d)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn46520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, k, l, n, o, q, r, s, t, w i
	var x j
	_ = l
	e = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	g = Fn48400(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = Fn11138(m, c+12, 855054)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn48412(m, g, l1, d, c+24, c+31)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(d)))
	Fn9058(m, t)
	a = m.M
c:
	w = *I(p.Add(a, v(u(c))+24))
	m.G0 = c + 32
	return w
b:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(d)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn46522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, k, l, n, o, q, r, s, t, w i
	var x j
	_ = l
	e = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	g = Fn48400(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = Fn11138(m, c+12, 855001)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn48412(m, g, l1, d, c+24, c+31)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto c
	}
	t = *I(p.Add(a, u(d)))
	Fn9058(m, t)
	a = m.M
c:
	w = *I(p.Add(a, v(u(c))+24))
	m.G0 = c + 32
	return w
b:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(d)))
	Fn9058(m, r)
	a = m.M
d:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
e:
	return 0
a:
	goto e
}
func Fn46678(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11022152), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18385508, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19199, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18385524, 8))) = 0
	*I(p.Add(b, k[21])) = 18385524
	n = Fn9255(m, 19200, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn46758(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11022844), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18385864, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19213, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18385880, 8))) = 0
	*I(p.Add(b, k[22])) = 18385880
	n = Fn9255(m, 19214, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn46761(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11023048), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18385888, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19217, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18385904, 8))) = 0
	*I(p.Add(b, k[23])) = 18385904
	n = Fn9255(m, 19218, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn46796(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11023092), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18385936, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19219, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18385952, 8))) = 0
	*I(p.Add(b, k[24])) = 18385952
	n = Fn9255(m, 19220, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn46955(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, b, g, h, j, d, k, c, e, l, n, o, q i
	_ = g
	f = m.G0
	b = f - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = l1
	*I(p.Add(a, v(u(b))+16)) = 11027292
	*I(p.Add(a, v(u(b))+12)) = 0
	g = Fn47833(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	d = Fn47852(m, j, b+16, 1, 0, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(b))+12))
	if c != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
b:
	m.G0 = b + 32
	return d
a:
	return 0
c:
	e = Fn8999(m, c, 10282704, 10282752, -1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	if e != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[o].(func(*base.Module, i))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn47141(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11023220), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18385960, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19236, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18385976, 8))) = 0
	*I(p.Add(b, k[25])) = 18385976
	n = Fn9255(m, 19237, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn47155(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z, A, C i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47165(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 11027536
	k = 1
	*B(p.Add(a, v(u(c))+80)) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+100))
	Fn9058(m, z)
	a = m.M
h:
	*I(p.Add(a, v(u(c))+40)) = 11027476
	A = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < A {
		goto i
	}
	C = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, C)
	a = m.M
i:
	Fn9018(m, c, 128)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto j
	}
	h = g
	goto f
a:
	return
}
func Fn47247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	c = d - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = l2
	b = Fn47249(m, c, l1, c+68)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn47250(m, c+72, l0, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027920
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(a, v(u(b))+36))
	Fn9058(m, n)
	a = m.M
c:
	m.G0 = c + 80
	return
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027920
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+36))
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
func Fn47928(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11026960), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18388388, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19244, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18388404, 8))) = 0
	*I(p.Add(b, k[26])) = 18388404
	n = Fn9255(m, 19245, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn48358(m *base.Module, l0 int64, l1 int32) int32 {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l0
	*J(p.Add(a, v(u(b))+4)) = 12884901889
	*I(p.Add(a, u(b))) = 11027476
	c = b + 24
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto c
	}
	o = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 16043996
b:
	return b
a:
	return 0
c:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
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
func Fn48436(m *base.Module, l0 int64, l1 int32) int32 {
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
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l0
	*J(p.Add(a, v(u(b))+4)) = 12884901889
	*I(p.Add(a, u(b))) = 11027476
	c = b + 24
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto c
	}
	o = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = g
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 16043876
b:
	return b
a:
	return 0
c:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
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
func Fn48633(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11059424
	*I(p.Add(a, u(l0))) = 11059244
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 83, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+72))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+71)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+60))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+59)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+48))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, j)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11059072
	*I(p.Add(a, u(l0))) = 11058944
	k = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, l)
		a = m.M
	}
	return l0
}
func Fn48759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, t, h, w, e, k, d, l, x, n, b, o, y, f i
	var z, q, A, B, C, c, D, E, F i
	var G j
	g = Fn48384(m)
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
	*J(p.Add(a, v(u(c))+4)) = 4294967297
	*I(p.Add(a, u(c))) = 11027352
i:
	E = Fn46154(m, l0+92, l1, q, c)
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
func Fn49006(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11062480), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18389648, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 19926, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18389664, 8))) = 0
	*I(p.Add(b, k[27])) = 18389664
	n = Fn9255(m, 19927, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn49217(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn49959(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11074132), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18389744, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 20889, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18389760, 8))) = 0
	*I(p.Add(b, k[28])) = 18389760
	n = Fn9255(m, 20890, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn50126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, o, q, r, s, t, w, h, c, x, k, l, n i
	var y, z, A, B, C, D, d i
	var E j
	_ = x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if e == f {
		goto c
	}
	b = e
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 60, 4)))
	E = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	m.T0[t].(func(*base.Module, i, j))(m, g+32, E)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = b + 4
	c = *I(p.Add(a, v(u(l0))+224))
	x = base.B2i32(b == c)
	if b == c {
		goto e
	}
	k = h
f:
	if b == c {
		goto g
	}
	l = h
h:
	if l != f {
		b = k
		goto d
	}
c:
	n = 1
	y = Fn46148(m, l0+172, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = n
		goto b
	}
	A = Fn46147(m, l0+196, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = n
		goto b
	}
	C = Fn46146(m, l0+220, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
b:
	return d
a:
	return 0
e:
	k = b
	goto f
g:
	l = c
	goto h
}
func Fn50482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, t, h, w, e, k, d, l, x, n, b, o, y, f i
	var z, q, A, B, C, c, D, E, F i
	var G j
	g = Fn48481(m)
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
	*J(p.Add(a, v(u(c))+4)) = 4294967297
	*I(p.Add(a, u(c))) = 11027352
i:
	E = Fn46161(m, l0+156, l1, q, c)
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
func Fn50504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B i
	var C, D, c, E j
	d = m.G0
	b = Fn46429(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	C = m.T0[g].(func(*base.Module, i) j)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	m.T0[l].(func(*base.Module, i, j))(m, b, C)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4528, 8)))
	c = Fn46674(m, D)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 208, 4)))
	m.T0[r].(func(*base.Module, i, j))(m, b, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 216, 4)))
	m.T0[w].(func(*base.Module, i, j))(m, b, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return b
b:
	return 0
a:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if b == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto b
}
func Fn50524(m *base.Module, l0 int32) {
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
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn51223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, e, c, f, h, o, q, C, E, r, s, F, t, w, G, H i
	var x, y, K, g, L, N, k, O, P, Q, R, S, l, z, T i
	var U, n, V, W j
	var X d
	_, _, _ = L, N, T
	A = m.G0
	e = A - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = l3
	*I(p.Add(a, v(u(e))+24)) = l3
	*I(p.Add(a, v(u(e))+8)) = l0
	*I(p.Add(a, v(u(e))+16)) = e + 28
	*I(p.Add(a, v(u(e))+12)) = e + 24
	c = l1
	f = l3
	for {
		if c == l2 {
			break
		}
		h = 0
		U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = U
		o = 8
		q = c + o
		C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 4))) = C
		*I(p.Add(a, u(q))) = h
		n = 0
		*J(p.Add(a, u(c))) = n
		X = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = X
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))) = b(E)
		r = 36
		s = c + r
		F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 4))) = F
		V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 8))) = V
		*J(p.Add(a, v(u(c))+28)) = n
		*I(p.Add(a, u(s))) = h
		t = 48
		w = c + t
		G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 4))) = G
		W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = W
		*J(p.Add(a, v(u(c))+40)) = n
		*I(p.Add(a, u(w))) = h
		H = *I(p.Add(a, v(u(e))+28))
		x = 56
		y = H + x
		*I(p.Add(a, v(u(e))+28)) = y
		c = c + x
		f = y
		continue
		break
	}
	K = 1
	*B(p.Add(a, v(u(e))+20)) = b(K)
	g = l1
	for {
		if g == l2 {
			break
		}
		L = Fn50969(m, g+24)
		a = m.M
		N = Fn7946(m, g)
		a = m.M
		g = g + 56
		continue
		break
	}
	k = e + 8
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if O != 0 {
	} else {
		P = *I(p.Add(a, v(u(k))+4))
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		R = *I(p.Add(a, v(u(k))+8))
		S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
		l = S
		for {
			if l == Q {
				break
			}
			z = l + -56
			T = Fn50979(m, z)
			a = m.M
			l = z
			continue
			break
		}
	}
	m.G0 = e + 32
	return
}
func Fn51286(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s i
	var t j
	_ = g
	d = m.G0
	c = d - 16
	m.G0 = c
	b = Fn52206(m, 208, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	g = Fn49835(m, b, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	n = *I(p.Add(a, v(u(l0))+292))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, b, (l-n)>>2+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn46071(m, l0+292, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c + 16
	return b + 32
b:
	m.ExcPending = 0
	m.G0 = c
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
	k = i(m.ExcTag)
	t = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(t)
		m.ExcPending = 1
	}
	goto a
}
func Fn51495(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11101592), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18389832, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 21853, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18389848, 8))) = 0
	*I(p.Add(b, k[29])) = 18389848
	n = Fn9255(m, 21854, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn51940(m *base.Module) {
	b := m.M
	var d, a, c, e, f, g, h, l, n, o i
	var q j
	_, _, _ = e, g, n
	d = m.G0
	a = d - 64
	m.G0 = a
	base.MemoryCopy(m, a+12, i(11138300), i(44))
	c = 11
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+56)) = a + 12
	q = *J(p.Add(b, v(u(a))+56))
	*J(p.Add(b, u(a))) = q
	e = Fn46662(m, 18389956, a, a+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 22505, 0, 1024)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(b, base.MemoryEA(m, 0, 18389972, 8))) = 0
	*I(p.Add(b, k[30])) = 18389972
	n = Fn9255(m, 22506, l, 1024)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = a + 64
		return
	}
a:
	return
}
func Fn52139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, y, c, k, l, n, e, f, o, q, g, h, z, r, A, s i
	var C, D, t, d, w, x, E i
	_ = D
	j = 0
	y = m.G0
	c = y - 528
	m.G0 = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if k == j {
		g = j
		goto a
	}
	l = 0
	n = k
	e = l1
b:
	if n&255 == 47 {
		goto c
	}
	f = l
d:
	o = e + 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q != 0 {
		l = f
		n = q
		e = o
		goto b
	}
	g = f
a:
	if g != 0 {
		goto e
	}
	h = 0
f:
	z = Fn52068(m, c, l1, l1+h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+524)), 0, 4))) = z - c
	r = Fn52138(m, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	s = l1 + h
	C = Fn9478(m, s)
	a = m.M
	if 511 < u(r+C) {
		t = l1
		goto h
	}
	D = Fn9465(m, c+r, s)
	a = m.M
	t = c
h:
	d = 0
i:
	w = l0 + d
	if d == 511 {
		goto j
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(x)
	if x != 0 {
		d = d + 1
		goto i
	}
k:
	m.G0 = c + 528
	return d
c:
	f = e
	goto d
e:
	h = g - l1 + 1
	goto f
g:
	return 0
j:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(E)
	goto k
}
func Fn52219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, y, z, A, f, n, d, C, o, D, g, h, j, q i
	var r, E, F, G, H, e, s, J, t, K, L, l i
	_ = F
	w = m.G0
	c = w - 144
	m.G0 = c
	x = Fn9225(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		goto e
	}
	l = 0
a:
	m.G0 = c + 144
	return l
e:
	z = m.G1
	A = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+496)), 0, 4))) = f
	n = -1
	if l2&24 == 0 {
		l = n
		goto a
	}
	d = c + 16
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(C)
	o = f + -120
	if 89 < u(o) {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 11141184, 4)))
	g = d
	h = D
	j = 127
g:
	if j == 0 {
		goto h
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	r = 1
	if q != 0 {
		g = g + r
		h = h + r
		j = j + -1
		goto g
	}
b:
	G = i(*B(p.Add(a, u(d))))
	if G == 0 {
		goto i
	}
	H = Fn9471(m, d, 276951)
	a = m.M
	if H != 0 {
		goto c
	}
i:
	e = 0
j:
	s = d + e
	if 127 == e {
		goto k
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(J)
	t = e + 1
	if t != 14 {
		e = t
		goto j
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 7, 0, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		l = n
		goto a
	}
d:
	return 0
f:
	F = Fn9475(m, f, d, 128)
	a = m.M
	goto b
h:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(E)
	goto b
k:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(K)
	goto c
}
func Fn52221(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var w, c, x, y, z, f, A, C, d, D, n, E, g, h, l, o i
	var q, F, G, H, J, e, r, K, s, L, N i
	var t j
	_ = G
	w = m.G0
	c = w - 144
	m.G0 = c
	t = Fn52220(m, l0, 0, 1, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if t != -1 {
		goto b
	}
	y = m.G1
	z = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+496)), 0, 4))) = f
	if l1&16 == 0 {
		goto b
	}
	A = Fn52187(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = c + 16
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
	n = f + -120
	if 89 < u(n) {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11141184, 4)))
	g = d
	h = E
	l = 127
f:
	if l == 0 {
		goto g
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		h = h + q
		l = l + -1
		goto f
	}
c:
	H = i(*B(p.Add(a, u(d))))
	if H == 0 {
		goto h
	}
	J = Fn9471(m, d, 276951)
	a = m.M
	if J != 0 {
		goto d
	}
h:
	e = 0
i:
	r = d + e
	if 127 == e {
		goto j
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(K)
	s = e + 1
	if s != 14 {
		e = s
		goto i
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = A
	Fn52178(m, 33, 0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	return t
a:
	return 0
e:
	G = Fn9475(m, f, d, 128)
	a = m.M
	goto c
g:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(F)
	goto c
j:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(L)
	goto d
}
func Fn52248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, n, o, h, j, k, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(c) {
		switch c + -251 {
		case 0:
			*I(p.Add(a, u(l0))) = b + 1
			return -1
		case 1:
			*I(p.Add(a, u(l0))) = b + 3
			f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
			if u(l1) < u(f) {
				g = l1
			} else {
				g = f
			}
			return g
		case 2:
			*I(p.Add(a, u(l0))) = b + 4
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
			h = n | o<<16
			if u(h) < u(l1) {
				j = h
			} else {
				j = l1
			}
			return j
		default:
			*I(p.Add(a, u(l0))) = b + 9
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
			if u(k) < u(l1) {
				l = k
			} else {
				l = l1
			}
			return l
		}
	} else {
		*I(p.Add(a, u(l0))) = b + 1
		d = i(*B(p.Add(a, u(b))))
		if u(l1) < u(d) {
			e = l1
		} else {
			e = d
		}
		return e
	}
}
func Fn52369(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, d, h, k, e, l, n, o, q, c, r, f, s i
	var t, w j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		goto b
	}
	b = l0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if d == 0 {
		goto d
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	m.T0[l1].(func(*base.Module, i, i, j))(m, b, d, t)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 1))))
	if k&128 == 0 {
		goto e
	}
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18402632, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, 9359917, e, b, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
f:
	if c == 0 {
		goto g
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	m.T0[l1].(func(*base.Module, i, i, j))(m, b, c, w)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	f = b + 72
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s != 0 {
		b = f
		goto c
	}
b:
	return
a:
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	c = q
	goto f
}
func Fn52830(m *base.Module, l0 int32) {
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
	g = base.I64_extend_i32_u(i(338445)) | 1696512081920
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
	q = 395
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 50, 2))) = h(q)
	*I(p.Add(a, v(u(b))+40)) = 338445
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+376)), 0, 4)))
	t = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(s)))
	goto e
d:
	return
}
func Fn52873(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, x, y, b, l, n, o, d, e, q, r, f, z i
	var s, t, g, w i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	h = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	j = (h - c) >> 2
	if u(j) < 3 {
		d = h
		e = c
		q = j
		goto b
	}
	k = c
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, v(u(l0))+8))
	n = 2
	o = (l - b) >> (uint(n) % 32)
	if u(n) < u(o) {
		k = b
		goto c
	}
	d = l
	e = b
	q = o
b:
	switch q + -1 {
	case 0:
		r = 512
		goto a
	case 1:
		goto d
	default:
	}
e:
	if e == d {
		goto f
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	s = f + 4
	if s != d {
		f = s
		goto g
	}
f:
	t = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if t == g {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (t-g+3)&-4
h:
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto i
	}
	Fn9058(m, w)
	a = m.M
i:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = r
	goto e
d:
	r = 1024
	goto a
}
func Fn53098(m *base.Module) {
	a := m.M
	var g, b, h, d, j, l, n, o, q, c, r, e, s, t, w, x i
	var y, f, z, A, B, C, D i
	_, _, _ = l, t, B
	g = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18403092, 4)))
	if b == g {
		goto b
	}
	h = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18403096, 4)))
	if d == h {
		c = b
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, k[34])) = o
	q = *I(p.Add(a, k[33]))
	c = q
c:
	r = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18405552, 4)))
	if e == r {
		f = c
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, k[35])) = x
	y = *I(p.Add(a, k[33]))
	f = y
d:
	z = *I(p.Add(a, k[32]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, k[33])) = D
b:
	return
a:
	return
}
func Fn53248(m *base.Module, l0 int32, l1 int32) {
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
	Fn53249(m, l0, j)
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
func Fn53302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, e, f, l, g, h, c, b, n, o, q, r, s, t, w i
	var x, j i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(d) < 32769 {
		goto b
	}
	e = 4194304
c:
	if u(d) < 16385 {
		goto d
	}
	f = e
e:
	l = base.I32_div_u_s(f, d)
	g = l<<1&16777212 + 64
	h = base.I32_div_u_s(k&131071+-60, g)
	if u(h) <= u(l1) {
		goto a
	}
	c = l1
f:
	b = l0 + 50 + c*g
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	o = i(*B(p.Add(a, u(b))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	if n|o|q|r|s|t|w|x != 0 {
		goto g
	}
	return c
a:
	return -1
b:
	e = 2097152
	goto c
d:
	f = 1048576
	goto e
g:
	j = c + 1
	if u(j) < u(h) {
		c = j
		goto f
	}
	goto a
	goto a
}
func Fn53426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, n, o, g, q, h, j, d, b, r, s, t, w, x i
	var y, z, l i
	_ = y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == f {
		goto b
	}
	c = e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn53366(m, n, 1666)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = c + 4
	if g != f {
		c = g
		goto c
	}
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(l1) <= u(q) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+28)) = l1
d:
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, v(u(l0))+4))
	if h == j {
		goto e
	}
	d = h
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(r))
	s = base.AtomicLoad32_8u(m, b, i(116))
	if s != 1 {
		goto g
	}
	t = 0
	base.AtomicStore32_8(m, b, i(116), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = z + 1
g:
	l = d + 4
	if l != j {
		d = l
		goto f
	}
e:
	return
a:
	return
}
func Fn53428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, b, q, c, r, e, f, h, j, s, k, l, n, o, g, t i
	var w, x i
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 50799999 < u(b+50800016) {
		c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
		if c != 0 {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			f = *I(p.Add(a, u(c)))
			if e != f {
				h = Fn9494(m, f, b, (e-f)>>2)
				a = m.M
				if h != 0 {
					j = h
				} else {
					j = e
				}
				s = *I(p.Add(a, v(u(c))+4))
				k = base.B2i32(j != s)
			} else {
				k = 0
			}
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			n = 2
			if k != 0 {
				o = l + b&3<<(uint(n)%32) + 256
			} else {
				o = l + b&63<<(uint(n)%32)
			}
			g = o
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			g = r + b&63<<2
		}
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = q + b&3<<2 + 256
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = Fn53487(m, t, l0, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	return w
}
func Fn53618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, g, h, j, b, c, k, o, e, l i
	var q f
	d = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = n
	g = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = d
	*I(p.Add(a, v(u(l1))+4)) = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h
	q = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = q
	*I(p.Add(a, u(l0))) = g
	j = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l0))+12)) = j
	if j == d {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		c = *I(p.Add(a, v(u(l0))+4))
		k = c + -1
		if c&k != 0 {
			if u(b) < u(c) {
				e = b
			} else {
				o = base.I32_rem_u_s(b, c)
				e = o
			}
		} else {
			e = k & b
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g+e<<2)), 0, 4))) = l0 + 8
		l = 0
		*I(p.Add(a, v(u(l1))+12)) = l
		*I(p.Add(a, v(u(l1))+8)) = l
	}
	return l0
}
func Fn53794(m *base.Module, l0 int32, l1 int32) {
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
	Fn53795(m, l0, j)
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
func Fn53919(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, l, c, n, o, q, r, s, t i
	var w j
	_ = s
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4370
	*I(p.Add(a, v(u(b))+8)) = 505635
	w = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = w
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	Fn52839(m, e+12, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(148), 4)))))
	if g != 0 {
		goto b
	}
	Fn53976(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	l = 0
	c = *I(p.Add(a, k[37]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(l))
	n = base.AtomicLoad32_8u(m, c, i(40))
	if n != 1 {
		goto c
	}
	o = 0
	base.AtomicStore32_8(m, c, i(40), o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = t + 1
c:
	m.G0 = b + 16
	return
a:
	return
}
func Fn53935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, q, r, h, j, b, k, c, l, n, d, o i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = i(u(e)>>1) & 15
	if f == 0 {
		goto a
	}
	g = i(512) << (uint(f) % 32) & 130048
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if u(q&131071) <= u(g) {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	h = g - i(u(r)>>9)&2046
	j = 121
	if j < h {
		goto b
	}
	b = j
c:
	k = b + -122
	if u(b+-121) < u(k) {
		goto d
	}
	c = k
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	o = i(u(c) >> 1)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o
	return
a:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if e&1 != 0 {
		goto g
	}
	n = -137
h:
	if l == 65536 {
		goto i
	}
	d = i(u(l+n) >> 1)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	o = d
	goto f
b:
	b = h
	goto c
d:
	c = 0
	goto e
g:
	n = -132
	goto h
i:
	d = 16383
	goto j
}
func Fn53964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = Fn54033(m, l1, q, 0)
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
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = z + 1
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
	if l <= k {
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
	if !(l < k) {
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
func Fn54148(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h, b, k, l, n, o, q, r, s, t, w i
	var x i
	var y j
	_ = o
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	d = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn11138(m, c+4, 307376)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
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
	return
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
	return
a:
	goto e
}
func Fn54779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, b, g, d, h, k, l, n, o, e, q, r i
	var s j
	_, _, _ = h, n, q
	c = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l2
	*I(p.Add(a, v(u(b))+16)) = 23259
	*I(p.Add(a, v(u(b))+12)) = 23260
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(b))+28)) = g
	s = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+32)) = s
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == c {
		goto b
	}
	h = m.T0[d].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *I(p.Add(a, v(u(l1))+4))
	n = m.T0[l].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if e == 0 {
		goto c
	}
	q = m.T0[e].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
}
func Fn54874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, j, c, d, k, l, r, s, t, w, n, o i
	var q i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if e == f {
		goto a
	}
	b = e
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == h {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = g
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if j != 0 {
		goto e
	}
	if d != 0 {
		goto f
	}
	k = 0
g:
	n = k
h:
	if n == 0 {
		goto i
	}
j:
	o = c + 224
	if o == h {
		goto b
	}
	c = o
	goto d
a:
	return 0
b:
	q = b + 224
	if q != f {
		b = q
		goto c
	}
	goto a
i:
	return 1
e:
	if d == 0 {
		goto j
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, l, j, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	n = t
	goto h
f:
	k = -1
	goto g
k:
	return 0
}
func Fn55126(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, c, d, e, j, k, f, l i
	_ = j
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(b, v(u(l0))+32)) = l1
	c = h + -3
	d = *I(p.Add(b, base.MemoryEA(m, 0, 18411836, 4)))
	e = l1 + -1
	if u(e) < 2 {
		goto b
	}
	if u(c) < 4294967294 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l0 + 80
	j = Fn57139(m, d+2484, a+8)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	m.G0 = a + 16
	return
b:
	if 1 < u(e) {
		goto a
	}
	if 4294967293 < u(c) {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = l0 + 80
	f = a + 4
	Fn57138(m, a+8, d+2484, f, f)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	return
}
func Fn55168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, k, d, b, l, n, e, c, o, q, r, s, t i
	var f j
	g = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h == 0 {
		goto c
	}
	Fn58989(m, 204926, 339304, 458)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if b == 0 {
		goto e
	}
	e = b + 16
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
	c = b + 24
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	*I(p.Add(a, u(e))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	r = q + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(r))
e:
	s = *I(p.Add(a, u(l0)))
	if s == b {
		goto f
	}
	Fn54065(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
f:
	return
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l1 != 0 {
		goto g
	}
	d = 64
h:
	b = Fn59055(m, 0, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
g:
	d = l1
	goto h
b:
	return
}
func Fn55182(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, x, y, b, l, n, o, d, e, q, r, f, z i
	var s, t, g, w i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	h = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	j = (h - c) >> 2
	if u(j) < 3 {
		d = h
		e = c
		q = j
		goto b
	}
	k = c
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, v(u(l0))+8))
	n = 2
	o = (l - b) >> (uint(n) % 32)
	if u(n) < u(o) {
		k = b
		goto c
	}
	d = l
	e = b
	q = o
b:
	switch q + -1 {
	case 0:
		r = 256
		goto a
	case 1:
		goto d
	default:
	}
e:
	if e == d {
		goto f
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	s = f + 4
	if s != d {
		f = s
		goto g
	}
f:
	t = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if t == g {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (t-g+3)&-4
h:
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto i
	}
	Fn9058(m, w)
	a = m.M
i:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = r
	goto e
d:
	r = 512
	goto a
}
func Fn55214(m *base.Module, l0 int32) {
	a := m.M
	var n, b, c, g, d, h, o, q, j, r, k, e, f, s, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == g {
		k = c
		goto b
	}
	d = c
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto d
	}
	o = Fn55188(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9058(m, o)
	a = m.M
d:
	j = d + 4
	if j != g {
		d = j
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	k = r
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto e
	}
	f = 96
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + f
	Fn55216(m, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = f + -16
	if l != 0 {
		f = l
		goto f
	}
	Fn9058(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = 0
e:
	m.G0 = b + 16
	return
a:
	return
}
func Fn55387(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, j, k, x, y, b, l, n, o, d, e, q, r, f, z i
	var s, t, g, w i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	h = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	j = (h - c) >> 2
	if u(j) < 3 {
		d = h
		e = c
		q = j
		goto b
	}
	k = c
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	y = *I(p.Add(a, v(u(l0))+4))
	b = y + 4
	*I(p.Add(a, v(u(l0))+4)) = b
	l = *I(p.Add(a, v(u(l0))+8))
	n = 2
	o = (l - b) >> (uint(n) % 32)
	if u(n) < u(o) {
		k = b
		goto c
	}
	d = l
	e = b
	q = o
b:
	switch q + -1 {
	case 0:
		r = 256
		goto a
	case 1:
		goto d
	default:
	}
e:
	if e == d {
		goto f
	}
	f = e
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	s = f + 4
	if s != d {
		f = s
		goto g
	}
f:
	t = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	if t == g {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = g + (t-g+3)&-4
h:
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto i
	}
	Fn9058(m, w)
	a = m.M
i:
	return l0
a:
	*I(p.Add(a, v(u(l0))+16)) = r
	goto e
d:
	r = 512
	goto a
}
func Fn55421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, A, d, C, D, E, F, n, G, o, H, g, q, r, K i
	var s, L, t, e, N, w, x, h, O, P, k, y, c i
	var z j
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	z = 0
	*J(p.Add(a, v(u(l0))+8)) = z
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	*J(p.Add(a, v(u(l0))+24)) = z
	*B(p.Add(a, v(u(l0))+20)) = b(f)
	*I(p.Add(a, u(l0))) = 11161460
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = A
	d = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if C != 0 {
		e = d
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+28))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 100, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 33, 1))))
	if F&32 != 0 {
		e = d
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+64))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 364, 4)))
	if o == 0 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	g = H
	q = o
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	if K == 0 {
		goto e
	}
	s = 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 136, 1))))
	if L != s {
		e = s
		goto b
	}
e:
	t = q + -1
	if t != 0 {
		g = g + 4
		q = t
		goto d
	}
c:
	e = 0
b:
	if e != 0 {
		c = d
		goto a
	}
	N = i(*B(p.Add(a, v(u(l))+49)))
	if N&4 != 0 {
		c = d
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+40))
	x = *I(p.Add(a, v(u(l1))+44))
	if w != x {
		goto f
	}
	c = 0
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(c)
	return l0
f:
	h = w
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 33, 1))))
	k = i(u(P&8) >> 3)
	if k != 0 {
		c = k
		goto a
	}
	y = h + 4
	if y != x {
		h = y
		goto g
	}
	c = k
	goto a
}
func Fn55636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, c, e, f, k, l, s, n, g, o, b, t, w, x, h, q i
	var y, z, r, A, d i
	_ = t
	if u(l2+50800016) < 50800000 {
		g = 1
		goto b
	}
	j = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == j {
		g = j
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	if e != f {
		goto e
	}
	n = 0
f:
	g = n
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l3 != 0 {
		goto c
	}
	if base.B2i32(l1 != 9)&g != 0 {
		goto c
	}
	b = 0
	t = Fn55617(m, l0, b, b, b, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(l0))+68))
	if o != x {
		d = b
		goto a
	}
c:
	h = 0
	q = Fn55617(m, l0, 1, h, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = q
	if q != 0 {
		d = h
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+68))
	if o != z {
		d = h
		goto a
	}
	r = 1
	A = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = A + r
	d = r
a:
	return d
e:
	k = Fn9494(m, f, l2, (e-f)>>2)
	a = m.M
	if k != 0 {
		goto g
	}
	l = e
h:
	s = *I(p.Add(a, v(u(c))+4))
	n = base.B2i32(l != s)
	goto f
g:
	l = k
	goto h
d:
	return 0
}
func Fn55710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, j, s, t, d, f, g, w, x, k, y, l, n, z, c i
	var o, A, C, D, q, h, E i
	_ = D
	r = m.G0
	e = r - 16
	m.G0 = e
	j = Fn55584(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if t != 1 {
		h = j
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	g = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	switch w + -2 {
	case 0, 1:
		goto e
	case 2:
		goto f
	default:
		c = g
	}
b:
	if c != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 287386
	o = 1815
	Fn52178(m, o, 0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = o
c:
	m.G0 = e + 16
	return h
a:
	return 0
h:
	Fn58989(m, 1083382, 338043, 134)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	if C == 0 {
		goto h
	}
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), base.Ui32(i(1))))
	q = 0
	*I(p.Add(a, v(u(l1))+32)) = q
	*B(p.Add(a, v(u(l1))+24)) = b(q)
	h = j
	goto c
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n+f<<2)), 0, 4)))
	c = z
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 316, 4)))
	l = *I(p.Add(a, v(u(d))+312))
	if u((y-l)>>2) <= u(f) {
		c = g
		goto b
	}
	n = l
	goto d
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	k = *I(p.Add(a, v(u(d))+96))
	if u(f) < u((x-k)>>2) {
		n = k
		goto d
	}
	c = g
	goto b
}
func Fn55827(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var g, G, b, H, w, x, c, y, n, o, h, k, l, d, e, z i
	var q, r, K, L, N, s i
	var A, O j
	var B, C, P, t, D, E f
	g = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = -1
	if c == g {
		q = y
		goto a
	}
	if g < c {
		goto e
	}
	d = g
	e = c
f:
	if d != e {
		goto b
	}
	if c <= d {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(x+e<<4)), 0, 8)))
	if l1 != O {
		goto g
	}
	r = e
d:
	if -1 < r {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	L = Fn59005(m, K, b, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	if L != 0 {
		goto c
	}
	B = f(1)
	s = *I(p.Add(a, u(b)))
	if l2 != 0 {
		goto i
	}
	C = B
j:
	P = *F(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	t = base.F32_add(C, P)
	*F(p.Add(a, v(u(s))+24)) = t
	if base.F32_ge(t, f(1)) != 0 {
		E = B
		goto k
	}
	D = f(-1)
	if base.F32_le(t, D) == 0 {
		goto c
	}
	E = D
k:
	*F(p.Add(a, v(u(s))+24)) = E
c:
	m.G0 = b + 16
	return
a:
	r = q
	goto d
e:
	n = g
	o = c
l:
	h = (o + n) >> 1
	A = *J(p.Add(a, base.MemoryEA(m, v(u(x+h<<4)), 0, 8)))
	if v(l1) <= v(A) {
		goto m
	}
	k = h + 1
	l = o
n:
	if k < l {
		n = k
		o = l
		goto l
	}
	d = k
	e = l
	goto f
m:
	if !(v(l1) < v(A)) {
		r = h
		goto d
	}
	k = n
	l = h + -1
	goto n
b:
	if d != 0 {
		goto o
	}
	z = -1
p:
	q = z
	goto a
g:
	if e == 0 {
		q = y
		goto a
	}
	goto b
o:
	z = 0 - d
	goto p
h:
	return
i:
	C = f(-1)
	goto j
}
func Fn56084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, n, b, c, o, q, r, d, s, e, t i
	var w i
	_ = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = Fn53023(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l3 != 5 {
		goto b
	}
	if g != 49 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(n) < 2 {
		goto b
	}
	b = 4
	c = 1
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	d = Fn58468(m, r, 1, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 10 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	e = c + 1
	t = *I(p.Add(a, v(u(l0))+572))
	if u(e) < u(t) {
		b = b + 4
		c = e
		goto c
	}
b:
	return l2
a:
	return 0
e:
	Fn58989(m, 975220, 504723, 4002)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57212(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var n, o, q, r, s i
	var c, t, w, x, e, f, g, h, k, b, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	switch n {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	Fn58989(m, 0, 502953, 471)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 13176, 502953, 459)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *J(p.Add(a, v(u(l0))+48))
	e = Fn57206(m, x)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 511
	g = -512
	h = (base.I64_trunc_sat_f64_u(base.F64_ceil(base.F64_div(base.F64_convert_i64_u((base.I64_trunc_sat_f64_u(base.F64_ceil(base.F64_div(base.F64_convert_i64_u(l1), d(0.9375))))+f)&g), d(0.95)))) + f) & g
	k = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8)))))
	if v(h) < v(k) {
		goto e
	}
	b = k
f:
	if v(b) < v(e) {
		goto g
	}
	l = b
h:
	return l
b:
	c = *J(p.Add(a, v(u(l0))+40))
	t = *J(p.Add(a, v(u(l0))+48))
	if c != t {
		goto d
	}
	w = Fn57206(m, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return w
	}
a:
	return 0
e:
	b = h
	goto f
g:
	l = e
	goto h
}
func Fn57552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, e, b, h, k, c, l, d i
	var n j
	f = m.G0
	if l3 == 0 {
		goto a
	}
	if u(l3) < 715827883 {
		goto e
	}
	Fn57551(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b + e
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
	k = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, c, l-c)
	a = m.M
f:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(n)
		m.ExcPending = 1
	}
	return
e:
	e = l3 * 6
	b = Fn9012(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn58001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, g, h, e, j, k, l, n, o, q, r, s, t, w i
	f = m.G0
	c = f - 672
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	if d == 0 {
		goto b
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(6288), 4)))))
	if g != 0 {
		goto c
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	j = Fn9478(m, e)
	a = m.M
	k = Fn52823(m, c+16, 655, e, j, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	q = Fn59013(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = q
	*I(p.Add(a, v(u(c))+4)) = l2
	*I(p.Add(a, u(c))) = c + 16
	Fn52877(m, o, 1, 1816, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = Fn57999(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = c + 672
		return t
	}
a:
	return 0
}
func Fn58023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, d, g, e, n, o, q, h, f, j, r, k, s i
	c = Fn9055(m, l1+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	d = c + 16
	if l1 == 0 {
		goto b
	}
	g = 0
	if l1 == g {
		goto e
	}
	base.MemoryFill(m, d, i(0), l1)
e:
	e = g
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < n {
		goto g
	}
	o = *I(p.Add(a, u(l0)))
	f = o
c:
	if i(u(f)>>4)&1 != 0 {
		goto d
	}
	j = Fn9380(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e+16)), 0, 1))) = b(j)
	k = e + 1
	if l1 == k {
		goto b
	}
	e = k
	goto f
a:
	return 0
b:
	return d
d:
	s = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 28
	if d == 0 {
		goto h
	}
	Fn9058(m, c)
	a = m.M
h:
	return 0
g:
	q = Fn9369(m, l0)
	a = m.M
	h = *I(p.Add(a, u(l0)))
	if q == 0 {
		f = h
		goto c
	}
	Fn9370(m, l0)
	a = m.M
	f = h
	goto c
}
func Fn58754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, o, d, t, w, x, q, y i
	var z, r, s i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	o = 1
	d = Fn58765(m, l1, o, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = w
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	x = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, y, d)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = z + 1
	r = d
	s = o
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
func Fn58837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, c, d, e, n, f, g, h, j, k i
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 24
	d = 65280
	e = 8
	n = base.B2i32(b<<(uint(c)%32)|b&d<<(uint(e)%32)|(i(u(b)>>(uint(e)%32))&d|i(u(b)>>(uint(c)%32))) != 873422344)
	if b<<(uint(c)%32)|b&d<<(uint(e)%32)|(i(u(b)>>(uint(e)%32))&d|i(u(b)>>(uint(c)%32))) != 873422344 {
	} else {
		*I(p.Add(a, u(l1))) = l0 + 12
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		g = 24
		h = 65280
		j = 8
		*I(p.Add(a, u(l2))) = f<<(uint(g)%32) | f&h<<(uint(j)%32) | (i(u(f)>>(uint(j)%32))&h | i(u(f)>>(uint(g)%32)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, u(l3))) = k<<(uint(g)%32) | k&h<<(uint(j)%32) | (i(u(k)>>(uint(j)%32))&h | i(u(k)>>(uint(g)%32)))
	}
	return n
}
func Fn58905(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, g, h, b, j, k, l, n, e, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, v(u(l0))+56))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if f == d {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if g != 1 {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 2
	h = *I(p.Add(a, v(u(l0))+44))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if j != 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(b))+100))
	if k == 1 {
		goto e
	}
	Fn58902(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+100)) = 3
	Fn58899(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(b))+100)) = e
	return e
e:
	Fn58989(m, 782787, 503479, 2417)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 203965, 503479, 2416)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, v(u(l0))+56)) = d
	*I(p.Add(a, v(u(c))+36)) = 1
	return l0
a:
	return 0
}
func Fn59022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, l, n, o, q, r, s, t, w i
	var x, y j
	_, _ = f, t
	c = m.G0
	b = c - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 83
	*I(p.Add(a, v(u(b))+8)) = 514036
	x = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = x
	Fn52839(m, l0, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = Fn59024(m, e, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, v(u(l0))+40)) = y + 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn57688(m, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(n))
	o = base.AtomicLoad32_8u(m, l0, i(28))
	if o != 1 {
		goto b
	}
	q = 0
	base.AtomicStore32_8(m, l0, i(28), q)
	r = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[36])) = w + 1
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn59146(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var f, b, g, h, c, k, l, n, o, d i
	var q, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < f {
		e = -1
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if b < 1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = b
	return -1
a:
	return e
b:
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g == 0 {
		*I(p.Add(a, u(l2))) = 66306
		return -1
	}
	if l1 < 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if l1 <= k {
		goto d
	}
c:
	*I(p.Add(a, u(l2))) = 8
	return -1
d:
	if l1 != 0 {
		goto e
	}
	d = l0 + 112
f:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = q
	goto a
e:
	l = *I(p.Add(a, v(u(l0))+152))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+l1<<2+-4)), 0, 4)))
	d = l + o<<3 + 16
	goto f
}
func Fn59520(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, j, k, l, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if c != 0 {
		return c + 36
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525728), 4)))))
	if d == 2 {
		goto b
	}
	e = Fn60174(m, 18525728)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn60392(m, 64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(j)
	*I(p.Add(a, u(b))) = 11515044
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18525712, 4))) = b
	Fn60173(m, 18526348)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526060, 4))) = 24506
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18526372), 4)))))
	Fn8040(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn60175(m, 18525728)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525712, 4)))
	return r
a:
	return 0
}
func Fn59629(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, s, g, d, t, k, l, b, n, w, c, x, y, z, A i
	var B, C, D, f, E, o, q, r, h i
	j = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = e
	s = *I(p.Add(a, v(u(l0))+12))
	if u(e) <= u(s) {
		h = j
	} else {
		g = e + -2
		*I(p.Add(a, v(u(l0))+28)) = g
		d = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
		if d&64512 != 56320 {
			b = d
		} else {
			t = *I(p.Add(a, v(u(l0))+8))
			if u(g) <= u(t) {
				b = d
			} else {
				k = e + -4
				l = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
				if l&64512 != 55296 {
					b = d
				} else {
					*I(p.Add(a, v(u(l0))+28)) = k
					b = d + l<<10 + -56613888
				}
			}
		}
		n = *I(p.Add(a, u(l0)))
		w = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 2))))
		if u(b) < u(w) {
			h = j
		} else {
			if b&-1024 == 55296 {
				o = 1
			} else {
				c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
				x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				if 65535 < u(b) {
					if 1114111 < u(b) {
						D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
						f = D + -1
					} else {
						A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
						if b < A {
							C = Fn60021(m, c, b)
							a = m.M
							f = C
						} else {
							B = *I(p.Add(a, v(u(c))+12))
							f = B + -2
						}
					}
				} else {
					y = *I(p.Add(a, u(c)))
					z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+i(u(b)>>5)&134217726)), 0, 2))))
					f = b&63 + z
				}
				E = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+f<<1)), 0, 2))))
				o = E
			}
			q = o & 65535
			if 64511 < u(q) {
				r = i(u(q) >> 1)
			} else {
				r = 0
			}
			h = r
		}
	}
	return h & 255
}
func Fn59730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, l, g, c, h, d, n, o, j, q, r, s, e i
	_ = r
	k = m.G0
	b = k - 16
	m.G0 = b
	f = 2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < l {
		e = f
		goto a
	}
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if g&17 != 0 {
		goto b
	}
	c = base.I32_extend16_s(g)
	if c&2 == 0 {
		goto c
	}
	d = l1 + 6
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c < 0 {
		goto e
	}
	j = c >> 5
f:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	r = Fn59674(m, o, d, d+j<<1, q, b+12)
	a = m.M
	s = *I(p.Add(a, v(u(b))+12))
	e = s
a:
	m.G0 = b + 16
	return e
b:
	*I(p.Add(a, u(l2))) = 1
	e = f
	goto a
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if h != 0 {
		d = h
		goto d
	}
	goto b
e:
	j = n
	goto f
}
func Fn59795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, z, k, A, b, c, C, d, l, D, n, E, o, q, e i
	var f, g, r, s, t, w, x, h, F, G, J i
	_ = F
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	if y == 0 {
		goto a
	}
	j = i(*H(p.Add(a, v(u(l0))+12)))
	if j&1 == 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if z&1 != 0 {
		goto b
	}
a:
	Fn60339(m, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	return l3
b:
	F = Fn60348(m, l3, l0+8, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	return l3
e:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if k&1 != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+16))
	b = base.I32_extend16_s(j)
	if b < 0 {
		goto f
	}
	c = b >> 5
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = base.I32_extend16_s(k)
	if d < 0 {
		goto h
	}
	l = d >> 5
i:
	if c != l {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+24))
	if b&2 != 0 {
		goto j
	}
	n = D
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d&2 != 0 {
		goto l
	}
	o = E
m:
	q = c << 1
	e = 0
	if q == e {
		h = e
		goto d
	}
	f = n
	g = o
	r = q
n:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s != t {
		goto o
	}
	w = 1
	x = r + -1
	if x != 0 {
		f = f + w
		g = g + w
		r = x
		goto n
	}
	h = e
d:
	if h != 0 {
		goto a
	}
	goto b
f:
	c = A
	goto g
h:
	l = C
	goto i
j:
	n = l0 + 14
	goto k
l:
	o = l1 + 6
	goto m
o:
	h = s - t
	goto d
c:
	return 0
}
func Fn59855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, f, a, g, k, l, n, c, o, q, r, s, t, w, x, y i
	var z, A, e i
	var B, C j
	_, _, _, _ = l, q, x, z
	d = 0
	f = m.G0
	a = f - 64
	m.G0 = a
	if l0 == d {
		e = d
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < g {
		e = d
		goto b
	}
	k = 2
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 2))) = h(k)
	*I(p.Add(b, u(a))) = 11515044
	l = Fn59825(m, l0, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn60392(m, 264)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	q = Fn59856(m, c, l0, a, l1, l2)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
d:
	z = Fn60353(m, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	e = c
b:
	m.G0 = a + 64
	return e
a:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	x = Fn60353(m, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
c:
	return 0
e:
	s = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn60393(m, c)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn59877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, J, d, K, f, l, w, x, L, n, g, o, y, c, N, z i
	var A, q, r, C, h, O, D, E, F, P, s, e, Q, G, R, S i
	var U, V, W, k i
	var X j
	t = 0
	J = m.G0
	d = J - 32
	m.G0 = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if t < K {
		k = t
		goto a
	}
	f = 0
	l = l0 + 72
	w = 2147483647
	x = 20
	if d != 0 {
		goto d
	}
	s = f
c:
	if 19 < s {
		k = f
		goto a
	}
	e = Fn60392(m, 12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if e == 0 {
		k = f
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	*I(p.Add(a, u(e))) = 11294692
	G = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	S = Fn60464(m, G, d, R, G, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	*I(p.Add(a, v(u(e))+4)) = S
	k = e
a:
	m.G0 = d + 32
	return k
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = i(*T(p.Add(a, v(u(l))+4)))
	if n < 0 {
		goto f
	}
	g = n >> 5
g:
	if f < g {
		goto h
	}
	o = g
i:
	y = g - o
	if w < y {
		goto j
	}
	c = y
k:
	if x < c {
		goto l
	}
	if c < 1 {
		goto m
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if n&2 != 0 {
		goto n
	}
	z = N
o:
	A = 1
	q = d
	r = z + o<<(uint(A)%32)
	C = c + A
p:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if 127 < u(h) {
		goto q
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(h)>>3)&8188)), 11477312, 4)))
	if i(u(O)>>(uint(h)%32))&1 != 0 {
		D = h
		goto r
	}
q:
	D = 0
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(D)
	E = 1
	F = C + -1
	if E < F {
		q = q + E
		r = r + 2
		C = F
		goto p
	}
m:
	if c < 0 {
		s = c
		goto c
	}
l:
	if x <= c {
		goto s
	}
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(P)
s:
	s = c
	goto c
f:
	g = L
	goto g
h:
	o = f
	goto i
j:
	c = w
	goto k
n:
	z = l0 + 78
	goto o
b:
	return 0
e:
	V = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
}
func Fn60356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, k, o, q, A, C, D, E, r, F, G, e, f i
	var J, s, c, K, d, g, L, l, n, t, j, w, N, O, P i
	_ = G
	x = m.G0
	b = x - 16
	m.G0 = b
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if y&1 == 0 {
		goto d
	}
	z = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(z)
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = 29
	if o < k {
		goto e
	}
	q = o
f:
	A = Fn60357(m, l0, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	E = i(*H(p.Add(a, v(u(l0))+4)))
	if E&2 != 0 {
		goto g
	}
	r = D
h:
	F = *I(p.Add(a, u(l1)))
	G = Fn60578(m, A, r, b+12, F, k, 65533, 0, b+8)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e < -1 {
		goto b
	}
	f = i(*H(p.Add(a, v(u(l0))+4)))
	if f&16 == 0 {
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+12))
	s = f & 2
	if s != 0 {
		goto i
	}
	c = J
j:
	if e != -1 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != 0 {
		goto l
	}
	d = K
m:
	if c < 1 {
		n = d
		goto c
	}
	g = d
n:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if L == 0 {
		n = g
		goto c
	}
	l = g + 2
	if u(l) < u(d+c<<1) {
		g = l
		goto n
	}
	n = l
c:
	j = (n - d) >> 1
o:
	if 1023 < j {
		goto p
	}
	w = j<<5 | f&31
q:
	N = w & 65519
	*H(p.Add(a, v(u(l0))+4)) = h(N)
b:
	O = *I(p.Add(a, v(u(b))+8))
	if O < 1 {
		goto r
	}
	Fn60339(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
r:
	m.G0 = b + 16
	return l0
e:
	q = k + 1
	goto f
a:
	return 0
g:
	r = 29
	goto h
i:
	c = 29
	goto j
k:
	if e < c {
		goto s
	}
	t = c
t:
	j = t
	goto o
l:
	d = l0 + 6
	goto m
s:
	t = e
	goto t
p:
	*I(p.Add(a, v(u(l0))+8)) = j
	w = f | -32
	goto q
}
func Fn60457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, f, g, h, n, o, b, q, c, j, k, d i
	if l2 == 0 {
		goto b
	}
	e = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < l {
		d = e
		goto a
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	*I(p.Add(a, u(l2))) = k
b:
	d = 0
a:
	return d
c:
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if g&-268435456 != -536870912 {
		c = f
		j = f
		goto e
	}
	h = g & 268435455
	if h != 0 {
		goto f
	}
	b = 11533096
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = b + 4
	j = q
e:
	if l1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
h:
	if c != 0 {
		d = c
		goto a
	}
	k = 17
	goto d
f:
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	b = o + h<<2
	goto g
}
func Fn60491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, d, l, n, e, c, f, h, o, j, g, q i
	k = m.G0
	b = k - 16
	m.G0 = b
	base.MemoryFill(m, l0, i(0), i(40))
	d = Fn60040(m, l1, 147829, l2, 24970, b+12, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < n {
		goto c
	}
	e = 0
	if d == e {
		g = e
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if c == 0 {
		g = e
		goto b
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	h = 8
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if o != 0 {
		goto d
	}
	j = f
e:
	g = c + j&65535
b:
	Fn60490(m, l0, b+12, g, -1, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
d:
	j = f<<(uint(h)%32) | i(u(f)>>(uint(h)%32))
	goto e
}
func Fn60625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, o, q, r, s, e, b, f, c, g, h, t, w, d i
	var x, y, j, z i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = Fn60626(m, l0, k, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+4))
	Fn60627(m, l0, o, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < r {
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+4))
	if s < 1 {
		goto b
	}
	e = 0
	b = e
	f = e
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+b)), 0, 4)))
	if g == 0 {
		d = c
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if h == 0 {
		d = c
		goto c
	}
	m.T0[h].(func(*base.Module, i))(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+12))
	d = w
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	m.T0[l2].(func(*base.Module, i, i))(m, d+b, x+b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = f + 1
	z = *I(p.Add(a, v(u(l1))+4))
	if j < z {
		b = b + 4
		f = j
		goto d
	}
b:
	return
a:
	return
}
func Fn60626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, f, b, j, g, k, d i
	e = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < h {
		d = e
		goto a
	}
	if -1 < l1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 1
	return 0
a:
	return d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 <= c {
		d = 1
		goto a
	}
	if !(c < 1073741824) {
		*I(p.Add(a, u(l2))) = 1
		return 0
	}
	f = c << 1
	if l1 < f {
		goto c
	}
	b = l1
d:
	if !(u(b) < 536870912) {
		*I(p.Add(a, u(l2))) = 1
		return 0
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = Fn59309(m, j, b<<2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	*I(p.Add(a, u(l2))) = 7
	return 0
c:
	b = f
	goto d
f:
	*I(p.Add(a, v(u(l0))+8)) = b
	*I(p.Add(a, v(u(l0))+12)) = g
	d = 1
	goto a
e:
	return 0
}
func Fn60839(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, l, s, t, w, x, e, n, y, f, z, A, C, D, E, F i
	var G i
	var o, h, q, k, d, K, g, L, N, r j
	_, _ = w, F
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 152, 8)))
	h = -1
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 304, 4))))
	if v(q) < 64 {
		goto d
	}
	k = h
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 1))) = b(base.B2i32(o == k))
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	d = -100
	w = base.B2i32(v(d) < v(l1+d))
	if v(d) < v(l1+d) {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	if K != 0 {
		goto a
	}
	if o != k {
		goto a
	}
	e = *I(p.Add(a, u(c)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 304, 4)))
	if n == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	f = y
	g = 0
g:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+6)), 0, 2))))
	if z&1041 != 0 {
		goto b
	}
	A = Fn61006(m, f, l1)
	a = m.M
	if A != 0 {
		goto b
	}
	L = j(*U(p.Add(a, v(u(e))+308)))
	if g+1 == L {
		goto b
	}
	N = *J(p.Add(a, v(u(e))+152))
	*J(p.Add(a, v(u(e))+152)) = N & base.I64_rotl(j(-2), g)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	*I(p.Add(a, v(u(c))+300)) = C | 1
b:
	r = g + 1
	if base.I64_extend_i32_u(n) != r {
		f = f + 68
		g = r
		goto g
	}
f:
	return
d:
	k = h<<(uint(q)%64) ^ h
	goto e
a:
	if v(d) < v(l1+d) {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1472, 4)))
	F = Fn61198(m, c, E, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
c:
	return
h:
	return
}
func Fn60906(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, k, l, n, g, b, d, e, o, h, j, a i
	f = 1
	if l0 == 0 {
		a = f
		goto a
	}
	k = Fn9478(m, l0)
	c = m.M
	if k != 14 {
		a = f
		goto a
	}
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l == 32 {
		goto b
	}
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if n != 32 {
		a = f
		goto a
	}
b:
	g = 1
	b = 0
c:
	d = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0+b)), 0, 1))))
	if d < 0 {
		a = g
		goto a
	}
	if base.B2i32(u(d+-48) < 10)|base.B2i32(u(d|32+-97) < 26) != 0 {
		a = g
		goto a
	}
	if b == 0 {
		goto d
	}
	e = 0
e:
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+e)), 0, 1))))
	if d&255 != o {
		goto f
	}
	if base.B2i32(b != 11)|base.B2i32(e != 10) != 0 {
		a = g
		goto a
	}
f:
	h = e + 1
	if b != h {
		e = h
		goto e
	}
d:
	j = b + 1
	if j != 15 {
		b = j
		goto c
	}
	a = 0
a:
	return a
}
func Fn61055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var h, j, b, k, l, n, o, q, r, s, t, w, d, e, x, c i
	var f, y, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 268, 4)))
	b = Fn52206(m, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		return 1
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 312, 4)))
	if o == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+184)) = 0
b:
	q = Fn61054(m, l0, l3, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = -1
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	t = Fn61187(m, l1, l2, b, base.B2i32(s != 0))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = t
c:
	e = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 312, 4)))
	if x == 0 {
		goto d
	}
	c = *I(p.Add(a, v(u(l0))+184))
	if c != 0 {
		goto e
	}
	f = 0
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 528, 4)))
	if y&1 != 0 {
		goto g
	}
	g = c
h:
	Fn9058(m, g)
	a = m.M
	*I(p.Add(a, v(u(l0))+184)) = l
d:
	Fn9058(m, b)
	a = m.M
	return d
a:
	return 0
e:
	f = c + -24
	goto f
g:
	g = f
	goto h
}
func Fn61140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var n, c, o, e, q, b, r, s, f, g, t, w, x, y i
	var z, A, h j
	var l d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	c = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 4)))
	e = n + o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	r = Fn61063(m, l0, b, e, l1, l2, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3<<2+i(k[38]))), 0, 4)))
	if f&259 != 0 {
		goto b
	}
	g = 2224
c:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 124, 4)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(w+b<<3)), 0, 8)))
	l = Fn61141(m, l0, q+b*68, e, g, f|96, z)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if base.F64_ge(l, d(0)) == 0 {
		h = -1
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+4))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	h = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(l, base.F64_convert_i64_u(A)), d(0.5))))
d:
	return h
a:
	return 0
b:
	g = r
	goto c
}
func Fn61180(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, d, f, n, g, e, o, q, r, s i
	var t, w, x, y, h j
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = t + 1
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	f = *I(p.Add(a, u(l0)))
	x = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4))))
	*J(p.Add(a, v(u(d))+16)) = w + x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(k)
	y = *J(p.Add(a, v(u(f))+88))
	Fn61159(m, l0, c+8, y)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(g)
	e = *I(p.Add(a, u(l0)))
	h = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8))) = h
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 4)))
	q = *I(p.Add(a, v(u(e))+512))
	r = m.T0[q].(func(*base.Module, i, i, i, j, i) i)(m, l0, c+7, o+g, h, 4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 16
		return base.B2i32(r != 0)
	}
a:
	return 0
}
func Fn61347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, o, q, r, e, c, f, s, t, g, w, x, h, y, l i
	var z, b i
	var A, C j
	d = 137
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if n != 1 {
		b = d
		goto a
	}
	o = i(*B(p.Add(a, k[39])))
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 1))))
	if r != 1 {
		b = d
		goto a
	}
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if c == 0 {
		goto b
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2104, 8)))
	*J(p.Add(a, v(u(c))+2104)) = A + 1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	g = m.T0[t].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if g != 0 {
		b = g
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+512))
	h = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	l = Fn61661(m, x, h, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if l != 0 {
		b = l
		goto a
	}
	C = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, v(u(l0))+96)) = C + 1
	b = 0
a:
	return b
c:
	return 0
}
func Fn61678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, q, g, e, r, s, t, w, h, j, f, k, x, l, y i
	var z, n, o i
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
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		*I(p.Add(a, v(u(l0))+24)) = k + -1
		l = 1
		*I(p.Add(a, v(u(l0))+20)) = f + l
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = y + l
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(x)
		z = *I(p.Add(a, v(u(l0))+24))
		if z != 0 {
			n = 0
		} else {
			n = l1
		}
		o = n
	}
	return o
}
func Fn61679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, q, g, e, r, s, t, w, h, j, f, k, x, l, y i
	var z, n, o i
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
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		*I(p.Add(a, v(u(l0))+24)) = k + -1
		l = 1
		*I(p.Add(a, v(u(l0))+20)) = f + l
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = y + l
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(x)
		z = *I(p.Add(a, v(u(l0))+24))
		if z != 0 {
			n = 0
		} else {
			n = l1
		}
		o = n
	}
	return o
}
func Fn61686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, r, g, e, s, t, w, x, h, k, f, l, n, y, o i
	var q i
	var z j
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
			h = c + -1
			*I(p.Add(a, v(u(l0))+24)) = h
			k = e + 1
			*I(p.Add(a, v(u(l0))+20)) = k
			f = k
			l = h
		}
		z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		n = l + -8
		*I(p.Add(a, v(u(l0))+24)) = n
		*I(p.Add(a, v(u(l0))+20)) = f + 8
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = z
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = y + 1
		if n != 0 {
			o = 0
		} else {
			o = l1
		}
		q = o
	}
	return q
}
func Fn61687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, r, g, e, s, t, w, x, h, k, f, l, n, y, o i
	var q i
	var z j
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
			h = c + -1
			*I(p.Add(a, v(u(l0))+24)) = h
			k = e + 1
			*I(p.Add(a, v(u(l0))+20)) = k
			f = k
			l = h
		}
		z = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		n = l + -8
		*I(p.Add(a, v(u(l0))+24)) = n
		*I(p.Add(a, v(u(l0))+20)) = f + 8
		*I(p.Add(a, v(u(l0))+16)) = d + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = z
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = y + 1
		if n != 0 {
			o = 0
		} else {
			o = l1
		}
		q = o
	}
	return q
}
func Fn61724(m *base.Module) {
	var r u
	a := m.M
	var e, d, s, h, t, w, j, k, c, f, l, g, n, o, q i
	_ = s
	e = 0
	for {
		r++
		if r&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18574988), 4)))))
		if d == 0 {
		} else {
			s = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			j = t + w*3904
			if u(j) <= u(h) {
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, 0, 18695424, 4)))
				c = h
				for {
					f = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1376, 4))) = f
					*B(p.Add(a, v(u(c))+1372)) = b(f)
					if k == f {
					} else {
						l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1380, 4)))
						g = l
						for {
							*I(p.Add(a, base.MemoryEA(m, v(u(g+48)), 0, 4))) = 0
							n = g + 96
							if u(n) < u(l+k*96) {
								g = n
								continue
							}
							break
							break
						}
					}
					o = c + 3904
					if u(o) < u(j) {
						c = o
						continue
					}
					break
					break
				}
			}
		}
		q = e + 1
		if q != 256 {
			e = q
			continue
		}
		break
		break
	}
	return
}
func Fn61736(m *base.Module) {
	var r u
	a := m.M
	var e, d, s, h, t, w, j, k, c, f, l, g, n, o, q i
	_ = s
	e = 0
	for {
		r++
		if r&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18574988), 4)))))
		if d == 0 {
		} else {
			s = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			j = t + w*3904
			if u(j) <= u(h) {
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, 0, 18695436, 4)))
				c = h
				for {
					f = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1388, 4))) = f
					*B(p.Add(a, v(u(c))+1384)) = b(f)
					if k == f {
					} else {
						l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1392, 4)))
						g = l
						for {
							*I(p.Add(a, base.MemoryEA(m, v(u(g+48)), 0, 4))) = 0
							n = g + 1456
							if u(n) < u(l+k*1456) {
								g = n
								continue
							}
							break
							break
						}
					}
					o = c + 3904
					if u(o) < u(j) {
						c = o
						continue
					}
					break
					break
				}
			}
		}
		q = e + 1
		if q != 256 {
			e = q
			continue
		}
		break
		break
	}
	return
}
func Fn61745(m *base.Module) {
	var r u
	a := m.M
	var e, d, s, h, t, w, j, k, c, f, l, g, n, o, q i
	_ = s
	e = 0
	for {
		r++
		if r&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18574988), 4)))))
		if d == 0 {
		} else {
			s = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			j = t + w*3904
			if u(j) <= u(h) {
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, 0, 18695444, 4)))
				c = h
				for {
					f = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1400, 4))) = f
					*B(p.Add(a, v(u(c))+1396)) = b(f)
					if k == f {
					} else {
						l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1404, 4)))
						g = l
						for {
							*I(p.Add(a, base.MemoryEA(m, v(u(g+48)), 0, 4))) = 0
							n = g + 400
							if u(n) < u(l+k*400) {
								g = n
								continue
							}
							break
							break
						}
					}
					o = c + 3904
					if u(o) < u(j) {
						c = o
						continue
					}
					break
					break
				}
			}
		}
		q = e + 1
		if q != 256 {
			e = q
			continue
		}
		break
		break
	}
	return
}
func Fn61754(m *base.Module) {
	var r u
	a := m.M
	var e, d, s, h, t, w, j, k, c, f, l, g, n, o, q i
	_ = s
	e = 0
	for {
		r++
		if r&4095 == 0 {
			base.SpinRelax()
		}
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e<<2, i(18574988), 4)))))
		if d == 0 {
		} else {
			s = 68
			h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			j = t + w*3904
			if u(j) <= u(h) {
			} else {
				k = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				c = h
				for {
					f = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 4))) = f
					*B(p.Add(a, v(u(c))+1360)) = b(f)
					if k == f {
					} else {
						l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1368, 4)))
						g = l
						for {
							*I(p.Add(a, base.MemoryEA(m, v(u(g+80)), 0, 4))) = 0
							n = g + 136
							if u(n) < u(l+k*136) {
								g = n
								continue
							}
							break
							break
						}
					}
					o = c + 3904
					if u(o) < u(j) {
						c = o
						continue
					}
					break
					break
				}
			}
		}
		q = e + 1
		if q != 256 {
			e = q
			continue
		}
		break
		break
	}
	return
}
func Fn61799(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16532), 4)))))
	q = l0 + i(k[40])
	f = l0 + 16536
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
	if o != 16384 {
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
func Fn61878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, o, g, q, c, h, k, f, r, d, l, n i
	var s, t, w, x j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 4)))
	if e == 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3088, 1))))
	if o != 0 {
		goto a
	}
	g = e + 2024
	if l1 != 0 {
		f = l1
		goto b
	}
	if l2 == 0 {
		goto c
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))) = b(q)
	c = 0
d:
	h = l2 + 40 + c
	s = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 8)))
	*J(p.Add(a, u(h))) = s + t
	k = c + 8
	if k != 392 {
		c = k
		goto d
	}
c:
	if l3 == 0 {
		goto a
	}
	f = l3
b:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))) = b(r)
	d = 0
e:
	l = f + 40 + d
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 8)))
	*J(p.Add(a, u(l))) = w + x
	n = d + 8
	if n != 392 {
		d = n
		goto e
	}
a:
	return
}
func Fn61914(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16532), 4)))))
	q = l0 + i(k[40])
	f = l0 + 16536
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
	if o != 16384 {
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
func Fn61928(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16532), 4)))))
	q = l0 + i(k[40])
	f = l0 + 16536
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
	e = 336 * z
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
	if o != 16384 {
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
func Fn61931(m *base.Module, l0 int32) {
	a := m.M
	var r, s, f, t, h, w, x, g, j, y, c, b, z, l, d, A i
	var C, e, D, E, F, G, H, J, n, o, K, L, N, q i
	_, _, _, _, _, _, _, _ = x, A, C, D, E, G, K, L
	r = base.AtomicLoad32_8u(m, l0, i(4))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32916), 4)))))
	q = l0 + i(k[41])
	f = l0 + 32920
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
	e = 344 * z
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
	if o != 32768 {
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
func Fn62334(m *base.Module, l0 int32) {
	a := m.M
	var y, z, A, B, c, d, e, f, w, g, C, h, l, n, o, q j
	var r, s, t j
	var b, x i
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	z = *J(p.Add(a, v(u(l0))+24))
	A = *J(p.Add(a, v(u(l0))+16))
	B = *J(p.Add(a, v(u(l0))+8))
	c = y
	d = z
	e = A
	f = B
	b = -32
	for {
		w = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[42]))), 0, 8)))
		if w == 0 {
			q = c
			r = d
			s = e
			t = f
		} else {
			g = w + f
			*J(p.Add(a, v(u(l0))+8)) = g
			C = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[43]))), 0, 8)))
			h = C + e
			*J(p.Add(a, v(u(l0))+16)) = h
			l = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[44]))), 0, 8)))
			if v(d) <= v(l) {
				n = d
			} else {
				*J(p.Add(a, v(u(l0))+24)) = l
				n = l
			}
			o = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[45]))), 0, 8)))
			if v(o) <= v(c) {
				q = c
				r = n
				s = h
				t = g
			} else {
				*J(p.Add(a, v(u(l0))+32)) = o
				q = o
				r = n
				s = h
				t = g
			}
		}
		x = b + 32
		if u(x) < 288 {
			c = q
			d = r
			e = s
			f = t
			b = x
			continue
		}
		break
		break
	}
	return
}
func Fn63027(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, l, n, o, q, r, b, c, s, d, e, t, w, x, g i
	var h i
	j = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18689856, 4)))
	if f == j {
		goto a
	}
	l = i(*B(p.Add(a, k[46])))
	if l != 0 {
		b = f
		goto c
	}
	n = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18689600), 4)))))
	q = *I(p.Add(a, k[47]))
	r = base.I32_rem_u_s(o, q)
	b = r
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if u(b) <= u(c) {
		h = c
		goto b
	}
	s = *I(p.Add(a, k[48]))
	d = c
	e = s + c*96
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	if t == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+184)) = d
	*I(p.Add(a, v(u(l0))+188)) = d + 1
	w = Fn63011(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	return w
a:
	return 137
b:
	*I(p.Add(a, v(u(l0))+184)) = h
	goto a
g:
	h = b
	goto b
e:
	g = d + 1
	if b != g {
		d = g
		e = e + 96
		goto d
	}
	goto g
f:
	return 0
}
func Fn63099(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, l, n, o, q, r, b, c, s, d, e, t, w, x, g i
	var h i
	j = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18690880, 4)))
	if f == j {
		goto a
	}
	l = i(*B(p.Add(a, k[49])))
	if l != 0 {
		b = f
		goto c
	}
	n = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18690624), 4)))))
	q = *I(p.Add(a, k[50]))
	r = base.I32_rem_u_s(o, q)
	b = r
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	if u(b) <= u(c) {
		h = c
		goto b
	}
	s = *I(p.Add(a, k[51]))
	d = c
	e = s + c*400
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4)))
	if t == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+456)) = d
	*I(p.Add(a, v(u(l0))+460)) = d + 1
	w = Fn63082(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	return w
a:
	return 137
b:
	*I(p.Add(a, v(u(l0))+456)) = h
	goto a
g:
	h = b
	goto b
e:
	g = d + 1
	if b != g {
		d = g
		e = e + 400
		goto d
	}
	goto g
f:
	return 0
}
func Fn63128(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, l, n, o, q, r, b, c, s, d, e, t, w, x, g i
	var h i
	j = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
	if f == j {
		goto a
	}
	l = i(*B(p.Add(a, k[52])))
	if l != 0 {
		b = f
		goto c
	}
	n = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18691008), 4)))))
	q = *I(p.Add(a, k[53]))
	r = base.I32_rem_u_s(o, q)
	b = r
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	if u(b) <= u(c) {
		h = c
		goto b
	}
	s = *I(p.Add(a, k[54]))
	d = c
	e = s + c*136
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 4)))
	if t == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+984)) = d
	*I(p.Add(a, v(u(l0))+988)) = d + 1
	w = Fn63115(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	return w
a:
	return 137
b:
	*I(p.Add(a, v(u(l0))+984)) = h
	goto a
g:
	h = b
	goto b
e:
	g = d + 1
	if b != g {
		d = g
		e = e + 136
		goto d
	}
	goto g
f:
	return 0
}
func Fn63316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, g, e, h, o, q, j, f, r, d, l i
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1052, 1))))
	if n != 1 {
		l = 134
	} else {
		c = *I(p.Add(a, v(u(l1))+4))
		g = 64
		if u(c) < u(g) {
			e = c
		} else {
			e = g
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296180, 4))) = e
		h = l0 + 296112
		if c == 0 {
			j = e
		} else {
			if c == 0 {
			} else {
				o = *I(p.Add(a, u(l1)))
				base.MemoryCopy(m, h, o, c)
			}
			q = *I(p.Add(a, v(u(l0))+v(k[55])))
			j = q
		}
		f = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(h+j)), 0, 1))) = b(f)
		r = *I(p.Add(a, v(u(l1))+1048))
		d = *I(p.Add(a, v(u(l1))+1036))
		if d == f {
		} else {
			if d == 0 {
			} else {
				base.MemoryCopy(m, l0+296184, l1+8, d)
			}
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297212, 4))) = r
		*I(p.Add(a, v(u(l0))+v(k[56]))) = d
		l = f
	}
	return l
}
func Fn63341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, c, h, k, l, n, o, e, f, q, r i
	var s j
	_ = q
	d = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	h = Fn10917(m, l0, 0, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		l = i(m.ExcTag)
		s = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
		if n != 1 {
		} else {
			o = *I(p.Add(a, v(u(c))+12))
			Fn9058(m, o)
			a = m.M
		}
		{
			m.ExcTag = u(l)
			m.ExcVals[0] = v(s)
			m.ExcPending = 1
		}
		return 0
	}
	e = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = Fn9466(m, l1, f, e)
	a = m.M
	r = i(*B(p.Add(a, v(u(c))+28)))
	if r != 1 {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	m.G0 = c + 32
	return l1
}
func Fn63376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	_, _, _, _ = d, h, n, s
	switch l1 {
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
f:
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, 754271, 19, 16044356)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, 754291, 18, 16044356)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, l0, 976430, 7, 16044356)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, 902041, 7, 16044356)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn63378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	_, _, _, _ = d, h, n, s
	switch l1 {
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
f:
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	s = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, l0, 936381, 12, 16044356)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i) i)(m, l0, 1002246, 15, 16044356)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, l0, 973510, 14, 16044356)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, 973478, 16, 16044356)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn63748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g i
	var h, b j
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	Fn44843(m, l1, c, l0+1416, l0+1508, l0+1512, l0+1520, l0+1528, l0+2588, l0+2592, l0+3616, l0+3624, l0+2584)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 49, 1))))
	if e != 0 {
		goto b
	}
	b = 0
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1408, 8))) = b
	f = *I(p.Add(a, k[57]))
	Fn44843(m, l2, f, l0+1288, l0+1380, l0+1384, l0+1392, l0+1400, l0+1540, l0+1544, l0+2568, l0+2576, l0+1536)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
b:
	b = h
	goto c
}
func Fn63834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, d, h, j, l, n, o, q, e, r, s, t, w, x i
	var y, f i
	g = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g+544)), 0, 4)))
	if b == 0 {
		return 0
	}
	c = 0
	d = 1412
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1508, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1508, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 112, 16044356, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i, i, i, i) i)(m, 16044356, l1+d, h, b+d, j, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		f = c
		goto b
	}
	e = 1512
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1768, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1768, 4)))
	t = *I(p.Add(a, k[58]))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i, i, i, i) i)(m, 16044356, l1+e, r, b+e, s, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = base.B2i32(x == 0)
b:
	return f
a:
	return 0
}
func Fn64126(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, c, o, w, x, l, n, y, q, W, g, z, X, A, C, D i
	var E, F, Y, G, H, r, e, Z, aa, K, L, h, s, d, ab, t i
	var ac, ad, ae, N, O, af, ag, P, ah, ai, Q, R, aj, S, f, T i
	var ak, al j
	V = m.G0
	c = V - 32
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+56)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = o & 16777215
	w = 24
	*I(p.Add(a, v(u(c))+16)) = i(u(o) >> (uint(w) % 32))
	*I(p.Add(a, v(u(c))+12)) = 18543032
	x = 16
	l = c + x
	n = c + 20
	y = c + 28
	q = c + w
	W = m.G0
	g = W - x
	m.G0 = g
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if 1 < u(z) {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = z
	C = X
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A<<2+i(k[59]))), 0, 4)))
	*I(p.Add(a, v(u(g))+8)) = D
	E = Fn62382(m, D, g+12, q)
	a = m.M
	F = *I(p.Add(a, u(l)))
	if E == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = F
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(n))) = Y + 1
	e = E
f:
	m.G0 = g + 16
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aa = *I(p.Add(a, v(u(c))+24))
	K = Z<<24 + aa
	*I(p.Add(a, v(u(l0))+56)) = K
	if e != 0 {
		goto g
	}
	T = 137
h:
	m.G0 = c + 32
	return T
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 2
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = r
	e = r
	goto f
e:
	*I(p.Add(a, u(l))) = F + 1
	G = 0
	*I(p.Add(a, u(n))) = G
	H = *I(p.Add(a, u(l)))
	if u(H) < 2 {
		A = H
		C = G
		goto d
	}
	goto b
g:
	*I(p.Add(a, v(u(l0))+60)) = K + 1
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	h = 134
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(d) < u(s) {
		f = h
		goto a
	}
	ab = *I(p.Add(a, k[60]))
	if u(s+ab<<8) <= u(d) {
		f = h
		goto a
	}
	if d == 0 {
		f = h
		goto a
	}
	if (d-s)&255 != 0 {
		f = h
		goto a
	}
	t = d + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if ac != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+24)) = t
c:
	P = 128
j:
	ak = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(l0))+32)) = ak
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t+P)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	Q = Fn61831(m, 18574840, ai)
	a = m.M
	if Q != 0 {
		goto k
	}
	R = 0
l:
	*B(p.Add(a, v(u(l0))+40)) = b(R)
	if L&3 != 2 {
		f = h
		goto a
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	if L == aj {
		goto m
	}
	S = 134
n:
	f = S
a:
	T = f
	goto h
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4)))
	ae = Fn27273(m)
	a = m.M
	N = *I(p.Add(a, v(u(d))+156))
	if u(ae+-1) < u(ad) {
		goto o
	}
	O = t
p:
	*I(p.Add(a, v(u(l0))+24)) = O
	if N == 0 {
		goto c
	}
	af = *I(p.Add(a, v(u(d))+164))
	ag = Fn27273(m)
	a = m.M
	if u(ag+-1) < u(af) {
		P = 136
		goto j
	}
	goto c
o:
	O = N
	goto p
k:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 504, 8)))
	*J(p.Add(a, v(u(l0))+48)) = al
	R = 1
	goto l
m:
	S = 0
	goto n
}
func Fn65096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, k, d, l, c, n, o, e, q, r, s, t, w i
	var x j
	f = m.G0
	if l0 != 0 {
		d = l0
		goto c
	}
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6340, 4)))
	d = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
e:
	*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = u(x)
	goto a
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 244, 4)))
	e = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(e)
	if e != 0 {
		goto a
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	x = m.T0[s].(func(*base.Module, i) j)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto e
f:
	return 0
}
func Fn65112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, k, d, l, c, n, o, e, q, r, s, t, w i
	var x j
	f = m.G0
	if l0 != 0 {
		d = l0
		goto c
	}
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6340, 4)))
	d = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = x
	goto a
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 244, 4)))
	e = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(e)
	if e != 0 {
		goto a
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	x = m.T0[s].(func(*base.Module, i) j)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto e
f:
	return 0
}
func Fn65114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, k, d, l, c, n, o, e, q, r, s, t, w i
	var x j
	f = m.G0
	if l0 != 0 {
		d = l0
		goto c
	}
	g = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6340, 4)))
	d = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = x
	goto a
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 244, 4)))
	e = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(e)
	if e != 0 {
		goto a
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	x = m.T0[s].(func(*base.Module, i) j)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto e
f:
	return 0
}
func Fn65116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, j, k, e, l, c, n, o, f, q, r, s, t, w i
	var x d
	g = m.G0
	if l0 != 0 {
		e = l0
		goto c
	}
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 6340, 4)))
	e = k
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = x
	goto a
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 244, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(f)
	if f != 0 {
		goto a
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 128, 4)))
	x = m.T0[s].(func(*base.Module, i) d)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto e
f:
	return 0
}
func Fn65143(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, j, k, l, n, o, q, r, f, e, s, t, w i
	var x, y, z, A, c i
	g = m.G0
	d = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, u(b)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4)))
	if f == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if e == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	y = Fn22756(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		c = d
		goto a
	}
c:
	c = 0
a:
	return c
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn65196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, g, k, h, d, l, n, e, f, o, q, b, c i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	g = Fn338(m, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	switch g + -2 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	d = Fn2553(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn2549(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	f = g + -1
	if 7 < u(f) {
		b = e
		c = d
		goto a
	}
	if i(base.Ui32(i(225))>>(uint(f&255)%32))&1 == 0 {
		b = e
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 11582192, 4)))
	q = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = o
	b = e
	c = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	return b
d:
	h = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	b = h
	c = 3
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	b = 1
	c = 2
	goto a
b:
	return 0
}
func Fn65404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, f, c, g, h, j, e i
	a = l1
	if 127 < a {
		goto c
	}
	if a != 92 {
		goto d
	}
	g = 95
	h = 129
e:
	j = 2
	if u(l2+j) <= u(l3) {
		goto f
	}
	return -102
a:
	return e
b:
	return -101
c:
	f = 0
	if 65535 < u(a) {
		e = f
		goto a
	}
	c = i(*H(p.Add(d, base.MemoryEA(m, v(u(a<<1)), 13590672, 2))))
	if c == 0 {
		e = f
		goto a
	}
	if u(c) <= 255 {
		goto g
	}
	g = c
	h = i(u(c) >> 8)
	goto e
d:
	if u(l3) <= u(l2) {
		goto b
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(a)
	return 1
g:
	if u(l3) <= u(l2) {
		goto b
	}
	*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	return 1
f:
	*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(g)
	*B(p.Add(d, u(l2))) = b(h)
	e = j
	goto a
}
func Fn65430(m *base.Module, l0 int32) {
	a := m.M
	var e, c, k, b, f, d, g, h, j, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		k = m.G0
		b = k - 16
		m.G0 = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		if c == f {
		} else {
			d = f
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + -68
				Fn65430(m, b+12)
				a = m.M
				*I(p.Add(a, v(u(b))+8)) = d + -80
				Fn65430(m, b+8)
				a = m.M
				g = d + -84
				if g != c {
					d = g
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(e))+4)) = c
		m.G0 = b + 16
		h = *I(p.Add(a, u(l0)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
		Fn9018(m, j, l-j)
		a = m.M
	}
	return
}
func Fn65470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, d, c, e, f, g, h, j, t, k, l, n, o, q, w i
	var r i
	s = m.G0
	b = s - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == d {
	} else {
		c = d
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + -68
			e = b + 12
			f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			if g == 0 {
			} else {
				Fn65470(m, f, g)
				a = m.M
				h = *I(p.Add(a, u(e)))
				j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
				Fn9018(m, j, t-j)
				a = m.M
			}
			*I(p.Add(a, v(u(b))+8)) = c + -80
			k = b + 8
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			if n == 0 {
			} else {
				Fn65470(m, l, n)
				a = m.M
				o = *I(p.Add(a, u(k)))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
				Fn9018(m, q, w-q)
				a = m.M
			}
			r = c + -84
			if r != l1 {
				c = r
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	m.G0 = b + 16
	return
}
func Fn65508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, q, f, g, c, r, s, h, t, w, d i
	var j i
	k = m.G0
	b = k - 16
	m.G0 = b
	if l3 != 2 {
		j = 0
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	e = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e < 1 {
		d = l1
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if q != 32 {
		d = l1
		goto a
	}
	f = e
	g = l1
d:
	c = g + f
	r = *I(p.Add(a, v(u(l0))+108))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	h = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, c, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h < 1 {
		d = c
		goto a
	}
	w = *I(p.Add(a, v(u(b))+12))
	if w == 32 {
		f = h
		g = c
		goto d
	}
	d = c
a:
	j = d - l1
c:
	m.G0 = b + 16
	return j
b:
	return 0
}
func Fn65578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, f, c, g, e i
	if !(u(l2) < u(l3)) {
		return -101
	}
	if 128 <= u(l1) {
		goto c
	}
	a = 1
a:
	if u(l2+a) <= u(l3) {
		goto d
	}
	return -100 - a
c:
	if !(2048 <= u(l1)) {
		a = 2
		goto a
	}
	if !(u(l1) <= 65535) {
		return 0
	}
	a = 3
	goto a
d:
	switch a + -1 {
	default:
		e = l1
	case 1:
		c = l1
		goto b
	case 2:
		goto e
	}
f:
	*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(e)
	return a
b:
	g = c&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(g)
	e = i(u(c)>>6) | 192
	goto f
e:
	f = l1&63 | 128
	*B(p.Add(d, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(f)
	c = i(u(l1)>>6) | 2048
	goto b
}
func Fn65679(m *base.Module) {
	a := m.M
	var o, c, q, d, r, f, g, s, t, h, w, k, x i
	var l, y, z, e, A, C, n, D, E j
	_, _ = r, E
	o = m.G0
	c = o - 112
	m.G0 = c
	q = m.G0
	d = q - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	l = 1000000000
	r = Fn9115(m, 0, l, d+8)
	a = m.M
	y = *J(p.Add(a, v(u(d))+8))
	z = base.I64_div_u_s(y, l)
	m.G0 = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = z
	f = c + 56
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8)))
	if v(e+-67908586878892801) < 18310926899920143615 {
		goto a
	}
	g = 0
	Fn9574(m, e, g, c+88, c+92, g, c+96)
	a = m.M
	A = j(*I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))))
	s = Fn9578(m, e+A, f)
	a = m.M
	if -1 < s {
		goto b
	}
a:
	t = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = 61
b:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 23988304, 8))) = 3600
	*B(p.Add(a, v(u(c))+44)) = b(h)
	*I(p.Add(a, v(u(c))+40)) = h
	w = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+16)) = w + 1900
	k = 1
	*I(p.Add(a, v(u(c))+48)) = k
	x = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+20)) = x + k
	C = *J(p.Add(a, v(u(c))+64))
	n = 32
	*J(p.Add(a, v(u(c))+24)) = base.I64_rotl(C, n)
	D = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = base.I64_rotl(D, n)
	E = Fn65680(m, c+16, 23988304, c+15)
	a = m.M
	m.G0 = c + 112
	return
}
func Fn66264(m *base.Module, l0 int32) {
	a := m.M
	var f, l, g, c, b, n, h, o, q, k, d, r i
	var e, s j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))))
	if l == 0 {
		goto b
	}
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = base.I32_wrap_i64(e)
	s = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if j(v(e)>>32) != s {
		goto a
	}
	c = g
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	if n != 0 {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, v(u(l0))+4)) = h
	o = i(*B(p.Add(a, v(u(b))+6)))
	if h == o {
		c = b
		goto c
	}
a:
	return
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = f + (q+1)&255<<2 + 248
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if r == 0 {
		k = d + 248
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
d:
	*J(p.Add(a, u(l0))) = e
	return
}
func Fn66317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, e, r, s, t, f, l, g, c, w, n, o, h, q, d, x i
	var y, z, j i
	k = l0 << 3
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	r = *I(p.Add(a, u(l2)))
	if u(e) < u(r) {
		f = e
		goto b
	}
	s = Fn66231(m, l2, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
b:
	l = k | 5
	if 128 <= u(k) {
		goto c
	}
	h = f
	q = l
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(q)
	d = h + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	x = *I(p.Add(a, u(l2)))
	if u(d) < u(x) {
		j = d
		goto e
	}
	y = Fn66231(m, l2, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = l1
	*I(p.Add(a, v(u(l2))+48)) = j + 4
	return
a:
	return
c:
	g = f
	c = l
f:
	w = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(w)
	n = g + 1
	o = i(u(c) >> 7)
	if 16383 < u(c) {
		g = n
		c = o
		goto f
	}
	h = n
	q = o
	goto d
}
func Fn66318(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var k, e, r, s, t, f, l, g, c, w, n, o, h, q, d, x i
	var y, z, j i
	k = l0 << 3
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	r = *I(p.Add(a, u(l2)))
	if u(e) < u(r) {
		f = e
		goto b
	}
	s = Fn66231(m, l2, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
b:
	l = k | 1
	if 128 <= u(k) {
		goto c
	}
	h = f
	q = l
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(q)
	d = h + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	x = *I(p.Add(a, u(l2)))
	if u(d) < u(x) {
		j = d
		goto e
	}
	y = Fn66231(m, l2, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = l1
	*I(p.Add(a, v(u(l2))+48)) = j + 8
	return
a:
	return
c:
	g = f
	c = l
f:
	w = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(w)
	n = g + 1
	o = i(u(c) >> 7)
	if 16383 < u(c) {
		g = n
		c = o
		goto f
	}
	h = n
	q = o
	goto d
}
func Fn66398(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, g, h, j, k, l, d, n, o, q, r, s, t i
	var w i
	b = l0
	e = m.G0
	if b == 0 {
		goto c
	}
	c = Fn66397(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	if g != 0 {
		goto b
	}
	h = Fn66397(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4)))))
	if k == 0 {
		goto b
	}
	Fn66449(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(b))
	Fn66458(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
c:
	return
a:
	return
b:
	s = *I(p.Add(a, u(b)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
d:
	Fn66458(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	goto b
e:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
}
func Fn66539(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, n, o, f, q, r, g, j, s, t, w, x, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	if c != 16 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+20))
	e = 1
	*I(p.Add(a, v(u(l0))+20)) = d + e
	n = *I(p.Add(a, v(u(l0))+8))
	o = i(*B(p.Add(a, v(u(l0))+v(k[61]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 1))) = b(o)
	f = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = f + e
	q = *I(p.Add(a, v(u(l0))+8))
	r = i(*B(p.Add(a, v(u(l0))+v(k[62]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 1))) = b(r)
	g = 0
	*H(p.Add(a, v(u(l0))+v(k[61]))) = h(g)
	l = g
b:
	*I(p.Add(a, v(u(l0))+v(k[63]))) = l
c:
	return
a:
	if c < 8 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = j + 1
	s = *I(p.Add(a, v(u(l0))+8))
	t = i(*B(p.Add(a, v(u(l0))+v(k[61]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j+s)), 0, 1))) = b(t)
	w = i(*B(p.Add(a, v(u(l0))+v(k[62]))))
	*H(p.Add(a, v(u(l0))+v(k[61]))) = h(w)
	x = *I(p.Add(a, v(u(l0))+v(k[63])))
	l = x + -8
	goto b
}
