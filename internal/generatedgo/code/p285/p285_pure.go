package p285

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p284"
	"sync/atomic"
	p "unsafe"
)

func Fn162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, j, g, k, l, n, d, o, q, e, r, f, s, t, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		c = b
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if j == 0 {
		c = b
		goto a
	}
	g = l0 + 2312
	k = Fn618(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		c = b
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	if n != 0 {
		c = b
		goto a
	}
	if l1 != 0 {
		goto d
	}
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	o = *I(p.Add(a, u(l0)))
	if o != 0 {
		e = d
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+124))
	e = q
c:
	if e != 0 {
		c = b
		goto a
	}
d:
	Fn861(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+316)) = 0
	f = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	*I(p.Add(a, v(u(l0))+324)) = s + f
	t = *I(p.Add(a, v(u(l0))+320))
	*I(p.Add(a, v(u(l0))+320)) = t + f
	c = f
a:
	return c
b:
	return 0
}
func Fn277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, j, c, k, d, l, e, f, n, g, o, q, r, s, t i
	_ = s
	if l0 == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if j == 0 {
		d = b
		goto c
	}
	c = Fn1284(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = c
	d = c
c:
	Fn1288(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = l1
	e = *I(p.Add(a, v(u(l0))+48))
	if e == 0 {
		g = l1
		goto d
	}
	f = Fn1283(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = f
	g = f
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	q = *I(p.Add(a, v(u(l0))+2328))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, o, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, j, k, d, l, e, n, o, f, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	c = -1
	if c < l2 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531362, 2372, 491010)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 271, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = c
c:
	m.G0 = b + 16
	return g
b:
	e = Fn300(m, l0, l1, l2, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if 0 < e {
		goto d
	}
	f = e
e:
	g = f
	goto c
a:
	return 0
d:
	f = o
	goto e
}
func Fn379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, l, d, n, o, q, r, s, c i
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		c = b
		goto b
	}
	f = Fn3221(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn218(m, l0, 262151, f, 0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531362, 7619, 26870)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 20, 394, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn3229(m, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *I(p.Add(a, v(u(l0))+1768))
		*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = l1
		c = 1
		goto b
	}
a:
	return 0
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, r, s, c, g, h, j, t, b, w, k, f, x, y, z i
	var d, l, n, A, o i
	if l2 != 0 {
		g = l2
		h = 0
		goto b
	}
	e = 0
	if l1 == e {
		c = e
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q <= e {
		c = 0
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+0)), 0, 4)))
	c = s
c:
	if c != 0 {
		g = c
		h = 1
		goto b
	}
	return 786691
b:
	j = Fn564(m, l0, 0, g, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if j != 1 {
		o = j
		goto e
	}
	b = h
f:
	if l1 != 0 {
		goto g
	}
	k = -1
h:
	if b < k {
		goto i
	}
	return 1
e:
	return o
d:
	return 0
j:
	o = n
	goto e
i:
	f = 0
	if l1 == f {
		d = f
		goto a
	}
	if b < 0 {
		d = f
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x <= b {
		d = 0
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+b<<2)), 0, 4)))
	d = z
a:
	l = 0
	n = Fn564(m, l0, l, d, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if n == 1 {
		b = b + 1
		goto f
	}
	goto j
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = w
	goto h
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q, b, r i
	var s j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if c == 0 {
		return 2
	}
	d = Fn3788(m, l1, 41, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn3774(m, l1, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2228, 4))))
	h = Fn3788(m, l1, s, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	l = Fn3775(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		return 1
	}
b:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 523925, 2287, 314709)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 80, 786691, b, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
}
func Fn924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, g, k, l, n, o, c, q, r, d, e, s, t, b, w i
	var x, y, f i
	if l1 < 1 {
		goto e
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 523650, 1069, 476336)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
e:
	l = Fn102(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		f = l1
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o == 1 {
		f = l1
		goto b
	}
	c = 0
	if l0 == c {
		d = c
		goto c
	}
	q = *I(p.Add(a, u(l0)))
	if q != 0 {
		d = c
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	d = r
c:
	if d != 0 {
		goto f
	}
	e = 0
	if l0 == e {
		b = e
		goto d
	}
	s = *I(p.Add(a, u(l0)))
	if s != 0 {
		b = e
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+40))
	b = t
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, v(u(b))+28)) = w | 1
	return l1
a:
	return 0
b:
	return f
f:
	x = Fn101(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto b
}
func Fn925(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, d, e, f, o, c, g, q, r, s, t, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 276, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
b:
	d = b + 12
	e = 0
	if d == e {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if f == 0 {
		c = e
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, u(d))) = o
	c = f
a:
	if c == 0 {
		h = 1
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 2))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	s = Fn926(m, l0, (q<<1-r)&65535, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if 0 < s {
		goto b
	}
	h = -1
c:
	m.G0 = b + 16
	return h
d:
	return 0
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var e, a, f, g, c, d, b i
	if l1 != 0 {
		goto d
	}
	d = 0
c:
	*I(p.Add(h, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	b = 1
a:
	return b
d:
	e = l1 + -768
	a = 1
	if l1 == 256 {
		c = a
		goto b
	}
	f = l1 + -65277
	g = base.B2i32(u(f) < 3)
	if u(e) < 5 {
		c = g
		goto b
	}
	if u(f) <= 2 {
		c = g
		goto b
	}
	return 0
b:
	if l0 == 131071 {
		goto e
	}
	if l0 != 65536 {
		b = a
		goto a
	}
	if u(e) < 5 {
		d = l1
		goto c
	}
	b = a
	goto a
e:
	if c == 0 {
		b = a
		goto a
	}
	d = l1
	goto c
}
func Fn1230(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, j, l, n, c, o, q, r i
	_ = l
	d = *I(p.Add(a, base.MemoryEA(m, 17636700, 0, 4)))
	b = Fn9536(m, d)
	a = m.M
	if b == 0 {
		goto b
	}
	Fn1237(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn4778(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn3734(m, b, 530688, 417)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, k[0]))
	l = Fn9568(m, j, 0)
	a = m.M
b:
	n = Fn4012(m, 17636696)
	a = m.M
	c = 0
	o = *I(p.Add(a, base.MemoryEA(m, 17636696, 0, 4)))
	q = Fn9568(m, o, c)
	a = m.M
	if base.B2i32(q == c) == 0 {
		goto c
	}
	Fn3734(m, n, 530688, 73)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, e, n, o, b, q, r, f, g, h, s, c, t, w, x i
	var y, z, j, A, k i
	switch l0 {
	case 0:
		goto c
	default:
		k = 1
	case 2:
		goto d
	case 5:
		goto e
	}
f:
	return k
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*I(p.Add(a, v(u(b))+76)) = q & -61441
	r = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, v(u(b))+76)) = r | 0
	if b == 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, v(u(b))+36)) = f
	g = *I(p.Add(a, v(u(b))+8))
	if g == f {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+16))
	if h == 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	c = Fn3401(m, g, s, h)
	a = m.M
	if c == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+12))
	if t != 0 {
		goto g
	}
	w = Fn3405(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+12)) = w
g:
	x = Fn3402(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+36)) = x
	y = Fn3404(m, c)
	a = m.M
	*I(p.Add(a, v(u(b))+60)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	*I(p.Add(a, v(u(b))+112)) = z + 1
a:
	j = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	*I(p.Add(a, v(u(b))+112)) = A + j
	k = j
	goto f
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn1721(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 0
	return 2
c:
	d = Fn1719(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	if d != 0 {
		goto h
	}
	e = 0
i:
	return e
b:
	return 0
h:
	e = 2
	goto i
}
func Fn1651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, l, n, f, g, h, o, c, q, r, s, t, w, j i
	var x, y, z, A, d i
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn3398(m, l0+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = e
		goto c
	}
	if l0 == 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = f
	g = *I(p.Add(a, v(u(l0))+8))
	if g == f {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	if h == 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+12))
	c = Fn3401(m, g, o, h)
	a = m.M
	if c == 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+12))
	if q != 0 {
		goto d
	}
	r = Fn3405(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = r
d:
	s = Fn3402(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+36)) = s
	t = Fn3404(m, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = w + 1
a:
	j = Fn3819(m, l1, 294488)
	a = m.M
	if j == 0 {
		goto e
	}
	x = Fn3836(m, j, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		d = e
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = A + 1
e:
	d = 1
c:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn1937(m *base.Module, l0 int32) int32 {
	var b, c, d, e, f, a i
	b = Fn1388(m, 9417504, l0)
	if b != 0 {
		c = Fn1388(m, 9417524, l0)
		if c != 0 {
			d = Fn1388(m, 9417544, l0)
			if d != 0 {
				e = Fn1388(m, 9417564, l0)
				if e != 0 {
					f = Fn1388(m, 9417584, l0)
					if f != 0 {
						a = 0
					} else {
						a = 580
					}
					return a
				}
				return 579
			}
			return 578
		}
		return 577
	}
	return 576
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, q, y, z, e, c, f, g, A, h, r, B, d, j, k i
	var l, C, s, t, D, n, E, F, o, G, H, J, w i
	x = m.G0
	b = x - 32
	m.G0 = b
	q = 6
	y = Fn1406(m, l2)
	a = m.M
	if y == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	e = z
	c = 0
f:
	f = e
	g = e<<5 + -1
g:
	if f < 1 {
		goto h
	}
	A = *I(p.Add(a, u(l2)))
	h = f + -1
	r = A + h<<2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if B == 0 {
		f = h
		g = g + -32
		goto g
	}
	d = c
	j = 31
	k = g
	l = -2147483648
i:
	if j < 0 {
		e = h
		c = d
		goto f
	}
	C = *I(p.Add(a, u(r)))
	if C&l == 0 {
		s = d
		goto j
	}
	if q <= d {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 0, 4))) = k
k:
	s = d + 1
j:
	t = -1
	d = s
	j = j + t
	k = k + t
	l = i(u(l) >> 1)
	goto i
c:
	m.G0 = b + 32
	return w
l:
	H = Fn1939(m, l0, l1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = H
	goto c
d:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 525960, 389, 443431)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 3, 106, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = o
	goto c
e:
	if n == 0 {
		goto d
	}
	if n < 7 {
		goto l
	}
	goto d
b:
	n = 0
	goto e
h:
	if c < 1 {
		goto m
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 661 < D {
		goto b
	}
m:
	if q <= c {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2)), 0, 4))) = -1
n:
	n = c + 1
	goto e
a:
	return 0
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, b, d, f, l, g, n, o, e, q, c i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = Fn2043(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = base.I32_div_s(j+7, i(8))
	d = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f == d {
		c = d
		goto b
	}
	if l1 != 0 {
		goto c
	}
	return b
a:
	return 0
b:
	return c
c:
	if u(l2) < u(b) {
		c = d
		goto b
	}
	if 0 <= b {
		goto d
	}
	g = -1
e:
	if g != -1 {
		c = b
		goto b
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 520677, 972, 96550)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 100, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = e
	goto b
d:
	l = Fn1378(m, f, l1, b, 0, 1)
	a = m.M
	g = l
	goto e
}
func Fn2083(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, e, b, f, h, j, k, l i
	_ = g
	if l0 == 0 {
		goto a
	}
	c = 1
	d = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(c)))
	if d != c {
		goto d
	}
	g = base.AtomicFence(m)
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto b
	}
	b = e
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto g
	}
	Fn2033(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	b = b + 4
	goto f
a:
	return
d:
	if 1 < d {
		goto a
	}
	goto e
b:
	Fn3734(m, l0, 522829, 101)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto a
g:
	j = *I(p.Add(a, v(u(l0))+16))
	Fn3734(m, j, 522829, 98)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
c:
	return
}
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	o := m.M
	var l, b, c, d, e, f, a, g, h, k, n, q i
	l = 0
	b = l
	c = l
	for {
		if b == 14 {
			break
		}
		d = 0
		f = d
		g = d
		k = d
		e = f
		a = g
		h = k
		for {
			n = c + a
			if 3 < u(a) {
				break
			}
			if u(l2) <= u(n) {
				break
			}
			q = i(*B(p.Add(o, base.MemoryEA(m, v(u(l1+c+a)), 0, 1))))
			f = e + 8
			g = a + 1
			k = i(j(q<<(uint(e)%32)) | j(h))
			e = f
			a = g
			h = k
			continue
			break
		}
		*I(p.Add(o, base.MemoryEA(m, v(u(l0+b<<2)), 0, 4))) = h
		b = b + 1
		c = n
		continue
		break
	}
	return
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, h, j, k, d, l, b, n, o, q, r, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	c = Fn3240(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 527405, 869, 1030687)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 116, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	if l2 != 64 {
		e = 0
		goto c
	}
	b = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = Fn2186(m, l3, l4, l1, c+9, b, b, b, b, b, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
c:
	return e
a:
	return 0
}
func Fn2398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, c, d, t, A, e, f, g, w, B, h, j, k, x i
	var C, l, n, o, y, D, z, b i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if q == r {
		goto b
	}
	if q < r {
		goto c
	}
	s = 1
d:
	return s
b:
	c = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l1))+8))
	if c == 0 {
		goto e
	}
	if d != 0 {
		goto f
	}
e:
	if c != 0 {
		goto g
	}
	t = base.B2i32(d != 0)
h:
	e = t
i:
	if e != 0 {
		b = e
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, u(l1)))
	if f == 0 {
		goto j
	}
	if g != 0 {
		goto k
	}
j:
	if f != 0 {
		goto l
	}
	w = base.B2i32(g != 0)
m:
	h = w
n:
	if h != 0 {
		b = h
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l1))+4))
	if j == 0 {
		goto o
	}
	if k != 0 {
		goto p
	}
o:
	if j != 0 {
		goto q
	}
	x = base.B2i32(k != 0)
r:
	l = x
s:
	if l != 0 {
		b = l
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if n == 0 {
		goto t
	}
	if o != 0 {
		goto u
	}
t:
	if n != 0 {
		goto v
	}
	y = base.B2i32(o != 0)
w:
	z = y
x:
	b = z
a:
	return b
c:
	s = -1
	goto d
f:
	A = Fn3764(m, c, d)
	a = m.M
	e = A
	goto i
g:
	t = -1
	goto h
k:
	B = Fn3764(m, f, g)
	a = m.M
	h = B
	goto n
l:
	w = -1
	goto m
p:
	C = Fn3764(m, j, k)
	a = m.M
	l = C
	goto s
q:
	x = -1
	goto r
u:
	D = Fn9471(m, n, o)
	a = m.M
	z = D
	goto x
v:
	y = -1
	goto w
}
func Fn2406(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r i
	_ = r
	b = Fn3499(m, l0, 20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = Fn9564(m, e)
	a = m.M
	if f == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 520464, 809, 332829)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 60, 524348, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn3459(m, k, 743)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+4))
	Fn3454(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(b)))
	r = Fn9562(m, q)
	a = m.M
	return 1
}
func Fn2812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, c, h, k i
	var d j
	e = m.G0
	a = e - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	*J(p.Add(b, v(u(a))+12)) = -4294967292
	*I(p.Add(b, v(u(a))+8)) = a + 44
	*I(p.Add(b, v(u(a))+4)) = 2
	*I(p.Add(b, u(a))) = 298618
	*I(p.Add(b, base.MemoryEA(m, v(u(a+36)), 0, 4))) = 0
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 8))) = d
	*J(p.Add(b, v(u(a))+20)) = d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 148, 4)))
	c = Fn2910(m, f, g, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c == 0 {
	} else {
		k = *I(p.Add(b, v(u(a))+44))
		*I(p.Add(b, v(u(l0))+80)) = k
	}
	m.G0 = a + 48
	return base.B2i32(c != 0)
}
func Fn3292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, c, j, f, k, l, n, o, q, r, s, d, t, g i
	_ = q
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = Fn3357(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	f = 0
	k = Fn3285(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 1 {
		d = f
		goto b
	}
	n = Fn3378(m, c, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 1 {
		d = f
		goto b
	}
	q = Fn3289(m, c, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	d = s
b:
	Fn3351(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn3345(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, a, d, j, e, f, k, g, l, n, c i
	h = m.G0
	a = h - 144
	m.G0 = a
	d = Fn3346(m, l0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	*I(p.Add(b, v(u(a))+8)) = a + 12
	e = 0
	f = Fn4146(m, a+8, 14759104, 10, 4, 1016)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		c = e
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		c = e
		goto b
	}
	l = m.T0[g].(func(*base.Module) i)(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	m.G0 = a + 144
	return c
a:
	return 0
}
func Fn3431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var w, N, O, n, o, P, Q, R, x, q, b, S, c, y, z, d i
	var A, B, T, C, U, D, e, r, V, W, E, s, f, X, g, F i
	var G, h, H, J, Y, K, Z, L, j, t, l i
	_ = R
	w = 2
	N = Fn1373(m, l3, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if N == 0 {
		return 0
	}
	n = 0
	o = w
i:
	P = Fn1667(m, l2, l3, l5, l4, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P == 0 {
		l = n
		goto a
	}
	R = 9391864
	if l2 == 0 {
		goto j
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if q != 0 {
		goto k
	}
	b = 1
l:
	S = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if q != S {
		e = b
		goto b
	}
	c = *I(p.Add(a, v(u(l2))+4))
	y = *I(p.Add(a, k[1]))
	if y < c {
		e = b
		goto b
	}
	if q != 0 {
		goto m
	}
	z = -1
n:
	if c < y {
		goto f
	}
	d = c<<2 + -4
	A = c + 1
o:
	B = A + -1
	if 1 <= B {
		goto p
	}
	r = 0
g:
	if 0 < r {
		goto q
	}
	V = Fn1485(m, l3, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if V == 0 {
		l = n
		goto a
	}
	if l3 == 0 {
		goto r
	}
	if l6 != 0 {
		goto s
	}
r:
	if l3 != 0 {
		goto t
	}
	E = base.B2i32(l6 != 0)
u:
	t = E
h:
	if -1 < t {
		l = n
		goto a
	}
	o = o + 1
	goto i
d:
	return 0
a:
	return l
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = o
	l = 1
	goto a
j:
	if l2 != 0 {
		goto v
	}
	x = 1
w:
	r = x
	goto g
v:
	x = -1
	goto w
k:
	b = -1
	goto l
b:
	r = e
	goto g
m:
	z = 1
	goto n
f:
	e = z
	goto b
p:
	T = *I(p.Add(a, u(l2)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(T+d)), 0, 4)))
	U = *I(p.Add(a, k[2]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(U+d)), 0, 4)))
	if u(D) < u(C) {
		e = b
		goto b
	}
	if u(D) <= u(C) {
		d = d + -4
		A = B
		goto o
	}
	goto f
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if s != 0 {
		goto x
	}
	f = 1
y:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	if s != X {
		j = f
		goto c
	}
	g = *I(p.Add(a, v(u(l3))+4))
	F = *I(p.Add(a, v(u(l6))+4))
	if F < g {
		j = f
		goto c
	}
	if s != 0 {
		goto z
	}
	G = -1
A:
	if g < F {
		goto e
	}
	h = g<<2 + -4
	H = g + 1
B:
	J = H + -1
	if 1 <= J {
		goto C
	}
	t = 0
	goto h
t:
	E = -1
	goto u
x:
	f = -1
	goto y
c:
	t = j
	goto h
z:
	G = 1
	goto A
e:
	j = G
	goto c
C:
	Y = *I(p.Add(a, u(l3)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Y+h)), 0, 4)))
	Z = *I(p.Add(a, u(l6)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Z+h)), 0, 4)))
	if u(L) < u(K) {
		j = f
		goto c
	}
	if u(L) <= u(K) {
		h = h + -4
		H = J
		goto B
	}
	goto e
	goto e
}
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 530304, 125, 77430)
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
	d = c
d:
	m.G0 = b + 16
	return d
c:
	j = Fn3802(m, l0, l1, b+12, 4, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto d
	}
a:
	return 0
}
func Fn3804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 530304, 136, 75847)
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
	d = c
d:
	m.G0 = b + 16
	return d
c:
	j = Fn3802(m, l0, l1, b+12, 4, 2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto d
	}
a:
	return 0
}
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, j, k, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 530304, 148, 344941)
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
	d = c
d:
	m.G0 = b + 16
	return d
c:
	j = Fn3802(m, l0, l1, b+12, 4, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto d
	}
a:
	return 0
}
func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, k, x, y, e, c, z, l, n, o, d, b, f, g, q i
	var A, h, C, D, E, r, s, F, G, H, j, J, K, L, N, O i
	_ = A
	if l0 == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 530304, 312, 487976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 786690, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	if l2 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if base.B2i32(y != 0) == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l2))+4))
	c = e + -1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if z&4 == 0 {
		goto f
	}
	l = *I(p.Add(a, v(u(l2))+8))
	n = 0
	if n < l {
		goto g
	}
	o = n
h:
	d = 0
	b = d
	f = d
	g = d
	q = d
i:
	if o == b {
		goto j
	}
	A = base.B2i32(c == b)
	if c == b {
		goto k
	}
	h = q
l:
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+f)), 0, 4)))
	E = Fn1357(m, D)
	a = m.M
	if c == b {
		goto m
	}
	r = 0
n:
	b = b + 1
	f = f + 4
	g = (h^-1)&32 + g + r
	q = h
	goto i
a:
	return 0
c:
	N = Fn3807(m, l0, l1, l2, l3, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
b:
	J = base.I32_div_s(j+7, i(8))
	K = Fn3807(m, l0, l1, l2, J, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
f:
	if e != 0 {
		goto o
	}
	j = 0
	goto b
g:
	o = l
	goto h
j:
	if e != 0 {
		goto p
	}
	s = 0
q:
	j = s
	goto b
k:
	h = -1
	goto l
m:
	r = E
	goto n
p:
	s = g
	goto q
o:
	F = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+c<<2)), 0, 4)))
	H = Fn1357(m, G)
	a = m.M
	j = H + c<<5
	goto b
}
func Fn3972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, l, q, c, r, s, j, d, n, t, e, w, x, y, k i
	var f, o, z, g, A, B, C, D, E, F i
	_, _, _ = r, x, C
	h = 0
	if l1 == h {
		c = h
		goto b
	}
	b = l1
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l == 0 {
		c = h
		goto b
	}
	q = Fn9471(m, 283517, l)
	a = m.M
	if q != 0 {
		goto f
	}
	c = b
b:
	if c == 0 {
		goto g
	}
	r = Fn3867(m, c, 1080551)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	j = 0
	if l1 == j {
		e = j
		goto c
	}
	d = l1
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if n == 0 {
		e = j
		goto c
	}
	t = Fn9471(m, 405295, n)
	a = m.M
	if t != 0 {
		goto i
	}
	e = d
c:
	if e == 0 {
		goto j
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	x = Fn3867(m, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	k = 0
	if l1 == k {
		g = k
		goto d
	}
	f = l1
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if o == 0 {
		g = k
		goto d
	}
	z = Fn9471(m, 399278, o)
	a = m.M
	if z != 0 {
		goto l
	}
	g = f
d:
	if g == 0 {
		goto m
	}
	A = Fn3958(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn3867(m, g, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
m:
	E = Fn3950(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
f:
	b = b + 20
	goto e
a:
	return 0
i:
	d = d + 20
	goto h
l:
	f = f + 20
	goto k
}
func Fn4472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, j, l, n, o, q, r, s, t, b i
	_, _, _ = o, r, t
	c = 0
	e = Fn4030(m, 17638472, 1308)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17638476, 4)))
	if h == g {
		b = c
		goto a
	}
	d = 0
	j = *I(p.Add(a, k[3]))
	l = Fn9564(m, j)
	a = m.M
	if base.B2i32(l == d) == 0 {
		b = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17638480, 4)))
	o = Fn2430(m, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = 0
	*I(p.Add(a, k[4])) = l0
	*I(p.Add(a, k[5])) = l1
	s = *I(p.Add(a, k[3]))
	t = Fn9562(m, s)
	a = m.M
	b = 1
a:
	return b
b:
	return 0
}
func Fn4517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, h, j, k, l, d, n, o, q, r, s, e i
	b = Fn4553(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if l2 == 20 {
		goto c
	}
	c = Fn1150(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	if c == 0 {
		goto b
	}
	h = Fn1023(m, c, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
c:
	k = Fn1205(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	d = l0
e:
	n = Fn1208(m, b+4, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = Fn1205(m, b+16, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = b
		goto f
	}
b:
	Fn4554(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
f:
	return e
a:
	return 0
d:
	d = l1
	goto e
}
func Fn4924(m *base.Module) int32 {
	a := m.M
	var b, g, d, h, e, j, k, l, n, c, o, f i
	b = Fn3731(m, 48, 520386, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	d = Fn1198(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	e = Fn1145(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	if d == 0 {
		goto b
	}
	if e != 0 {
		f = b
		goto c
	}
b:
	Fn4925(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 520386, 28, 41824)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 13, 524301, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = c
c:
	return f
a:
	return 0
}
func Fn5020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, j, b, k, g, e, l, n, o, f, q, r, s, t, w i
	var h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn5605(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	b = 0
d:
	if c != 0 {
		goto e
	}
	g = -1
f:
	if g <= b {
		goto g
	}
	e = 0
	if c == e {
		f = e
		goto b
	}
	if b < 0 {
		f = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l <= b {
		f = 0
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+b<<2)), 0, 4)))
	f = o
b:
	q = Fn5552(m, d, f, -1, base.B2i32(b == e))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = b + 1
		goto d
	}
h:
	Fn5604(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	h = 0
i:
	return h
a:
	return 0
g:
	s = Fn5602(m, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if -1 < s {
		h = d
		goto i
	}
	goto h
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = k
	goto f
}
func Fn5052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, c, j, d, e, k, l, f, n, o, q, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn5053(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l1 == 2 {
		goto c
	}
	d = 0
d:
	if l1 == 1 {
		goto e
	}
	e = d
f:
	k = Fn5054(m, b+12, l3, l4, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	n = Fn4792(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		g = 1
		goto g
	}
	Fn5045(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
g:
	m.G0 = b + 16
	return g
a:
	return 0
c:
	d = 16
	goto d
e:
	e = 4
	goto f
}
func Fn5057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, c, j, d, e, k, l, f, n, o, q, g i
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn5053(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l1 == 2 {
		goto c
	}
	d = 0
d:
	if l1 == 1 {
		goto e
	}
	e = d
f:
	k = Fn5058(m, b+12, l3, l4, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	n = Fn4792(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		g = 1
		goto g
	}
	Fn5045(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	g = 0
g:
	m.G0 = b + 16
	return g
a:
	return 0
c:
	d = 16
	goto d
e:
	e = 4
	goto f
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, J, l, c, g, K, L, o, N, q, O, P, r, s, t, n i
	var Q, d, h, R, S, w, T, x, U, V, y, z, A, W, C, e i
	var j, X, Y, D, Z, E, aa, ab, F, G, H, f i
	k = 0
	if l0 == k {
		f = k
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch J {
	case 0:
		goto f
	case 1:
		goto g
	default:
		f = k
	}
a:
	return f
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if u(l3) < u(j) {
		H = 0
		goto h
	}
	if j == 0 {
		goto c
	}
	if j == 0 {
		goto i
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	base.MemoryCopy(m, l2, X, j)
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	D = Y & 7
	if D == 0 {
		goto c
	}
	Z = *I(p.Add(a, u(e)))
	E = l2 + Z + -1
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ab = aa | i(base.Ui32(i(255))>>(uint(8-D)%32))
	*B(p.Add(a, u(E))) = b(ab)
c:
	F = *I(p.Add(a, u(e)))
	G = l3 - F
	if G == 0 {
		goto j
	}
	base.MemoryFill(m, l2+F, i(255), G)
j:
	H = 1
h:
	f = H
	goto a
g:
	n = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(l3) < u(h) {
		A = n
		goto k
	}
	if h == 0 {
		goto d
	}
	if h == 0 {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	base.MemoryCopy(m, l1, R, h)
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	w = S & 7
	if w == 0 {
		goto d
	}
	T = *I(p.Add(a, u(d)))
	x = l1 + T + -1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	V = U & (i(-256) >> (uint(8-w) % 32))
	*B(p.Add(a, u(x))) = b(V)
d:
	y = *I(p.Add(a, u(d)))
	z = l3 - y
	if z == 0 {
		goto m
	}
	base.MemoryFill(m, l1+y, n, z)
m:
	A = 1
k:
	if A == 0 {
		f = n
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+4))
	C = W + 4
	goto b
f:
	l = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(l3) < u(g) {
		t = l
		goto n
	}
	if g == 0 {
		goto e
	}
	if g == 0 {
		goto o
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	base.MemoryCopy(m, l1, K, g)
o:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = L & 7
	if o == 0 {
		goto e
	}
	N = *I(p.Add(a, u(c)))
	q = l1 + N + -1
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	P = O & (i(-256) >> (uint(8-o) % 32))
	*B(p.Add(a, u(q))) = b(P)
e:
	r = *I(p.Add(a, u(c)))
	s = l3 - r
	if s == 0 {
		goto p
	}
	base.MemoryFill(m, l1+r, l, s)
p:
	t = 1
n:
	if t == 0 {
		f = l
		goto a
	}
	C = l0 + 4
	goto b
}
func Fn5111(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var q, f, g, a, b, c, d, h, j, k, r, l, n, o i
	if l0 != 0 {
		if -1 < l1 {
			f = l1
		} else {
			q = Fn9478(m, l0)
			e = m.M
			f = q
		}
		g = 0
		a = l0
		b = f
		c = g
		d = g
		for {
			if b < 1 {
				break
			}
			h = i(*S(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 1))))
			if -1 < h {
				j = d
			} else {
				j = 1
			}
			k = h & 255
			if 127 < u(k) {
				l = 0
			} else {
				r = i(*H(p.Add(e, base.MemoryEA(m, v(u(k<<1)), 9500240, 2))))
				l = base.B2i32(2048&r != 0)
			}
			if l != 0 {
				n = c
			} else {
				n = 1
			}
			a = a + 1
			b = b + -1
			c = n
			d = j
			continue
			break
		}
		if d == 0 {
			if c != 0 {
				o = 22
			} else {
				o = 19
			}
			return o
		}
		return 20
	}
	return 19
}
func Fn5283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, f, e, c, n, h, j, o, d, q, r, s, t, w, k i
	var l i
	g = 0
	a = g
	f = 9600816
	e = g
e:
	if a == 7 {
		l = 1
		goto b
	}
	c = 0
	if a < c {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = i(u(a) >> 3)
	if n <= h {
		d = c
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if j == 0 {
		d = c
		goto a
	}
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(j+h)), 0, 1))))
	d = i(u(o)>>(uint((a^-1)&7)%32)) & 1
a:
	if d == 0 {
		k = e
		goto f
	}
	if e < 1 {
		goto g
	}
	q = Fn1278(m, l0, 1553880)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto d
	}
g:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = Fn1278(m, l0, s)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		goto d
	}
	k = e + 1
f:
	a = a + 1
	f = f + 4
	e = k
	goto e
b:
	return l
h:
	l = 0
	goto b
d:
	goto h
c:
	return 0
}
func Fn5296(m *base.Module, l0 int32, l1 int32) int32 {
	var a, g, b, h, c, d, j, k, e, l, f, n i
	if l1 == 0 {
		return 0
	}
	a = Fn1031(m, l1, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = 524301
	d = 174
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 526028, d, 977846)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 34, c, e, e)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
d:
	Fn1363(m, a)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return f
b:
	b = Fn5297(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		f = b
		goto d
	}
	c = 524322
	d = 176
	goto c
a:
	return 0
}
func Fn5298(m *base.Module, l0 int32, l1 int32) int32 {
	var a, g, b, h, c, d, j, k, e, l, f, n i
	if l1 == 0 {
		return 0
	}
	a = Fn1027(m, l1, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = 524301
	d = 189
c:
	Fn2571(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 526028, d, 830320)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 34, c, e, e)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
d:
	Fn1363(m, a)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return f
b:
	b = Fn5297(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		f = b
		goto d
	}
	c = 524322
	d = 191
	goto c
a:
	return 0
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, b, c, f, g i
	if l3&32768 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(d) < u(l2) {
		goto d
	}
	e = l2
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = d
	c = h
f:
	if u(b) <= u(l2) {
		g = e
		goto b
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f == 0 {
		goto c
	}
	if base.B2i32(l3&16 != 0)&base.B2i32(f == 46) != 0 {
		goto c
	}
	b = b + -1
	c = c + 1
	goto f
a:
	return
d:
	e = d
	goto e
b:
	if g != l2 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l2
	*I(p.Add(a, u(l0))) = c
	goto a
g:
	g = b
	goto b
c:
	goto g
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, d i
	e = m.G0
	a = e - 240
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 232, 4))) = l1
	c = -1
	switch l1 + c {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = c
	}
d:
	m.G0 = a + 240
	return d
a:
	f = Fn4791(m, l0, a+232, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	d = f
	goto d
c:
	*I(p.Add(b, v(u(a))+20)) = l2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 236, 4))) = a + 8
	goto a
b:
	*I(p.Add(b, v(u(a))+48)) = l2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 236, 4))) = a + 8
	goto a
e:
	return 0
}
func Fn5509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = Fn5538(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 520340, 3025, 84171)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	Fn2574(m, 11, 121, 173533, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
c:
	m.G0 = b + 16
	return d
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = Fn5524(m, k, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto c
	}
a:
	return 0
}
func Fn5551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, e, f, a, g, h, j, k, l, n, o, c i
	if l0 == 0 {
		goto e
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		a = d
		goto f
	}
e:
	e = Fn5597(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	a = e
f:
	g = Fn5553(m, a, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	j = Fn5554(m, a, l2, l3, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	if l0 == 0 {
		c = a
		goto c
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l != 0 {
		c = a
		goto c
	}
	*I(p.Add(b, u(l0))) = a
	return a
c:
	return c
b:
	c = 0
	goto c
a:
	return 0
d:
	if l0 == 0 {
		goto g
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == n {
		goto b
	}
g:
	Fn5598(m, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, l, n, h, d, o, j, e, q, k, r, s, b i
	if l1 != 0 {
		goto c
	}
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if f == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if g == 0 {
		b = c
		goto a
	}
	Fn1160(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 0
	return 1
a:
	return b
c:
	h = 0
	d = Fn5669(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d == 0 {
		b = h
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if j != 0 {
		k = j
		goto d
	}
	e = Fn1159(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+8)) = e
	if e == 0 {
		b = h
		goto a
	}
	k = e
d:
	r = Fn1068(m, k, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto a
	}
b:
	return 0
}
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, l, n, h, d, o, j, e, q, k, r, s, b i
	if l1 != 0 {
		goto c
	}
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if f == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if g == 0 {
		b = c
		goto a
	}
	Fn1146(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+200))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = 0
	return 1
a:
	return b
c:
	h = 0
	d = Fn5669(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d == 0 {
		b = h
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if j != 0 {
		k = j
		goto d
	}
	e = Fn1145(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+12)) = e
	if e == 0 {
		b = h
		goto a
	}
	k = e
d:
	r = Fn1068(m, k, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto a
	}
b:
	return 0
}
func Fn5930(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d, h, j i
	if l0 == 0 {
		goto c
	}
	a = Fn3750(m, l0, 384, 524512, 78)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4)))
	if f == 0 {
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 96, 4)))
	d = Fn3750(m, c, g, 524512, 82)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+88)) = d
	if d != 0 {
		goto b
	}
	Fn3734(m, a, 524512, 84)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	return 0
b:
	return a
a:
	return 0
}
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k i
	_ = k
	if 16 < u(l2) {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if l2 == d {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 525066, 710, 42714)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 109, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	j = h | 4
	*B(p.Add(a, v(u(l0))+80)) = b(j)
	k = base.B2i32(l2 == 0)
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+32, l1, l2)
d:
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, l0, l1, l2)
e:
	return 1
a:
	return 0
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, j, k, c i
	if l4 != 0 {
		goto c
	}
	d = Fn6075(m, l0, l4, l2, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return d
b:
	return c
c:
	if u(l5) <= u(l3) {
		goto d
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 525907, 323, 232596)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 106, b, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
d:
	j = Fn6073(m, l0, l1, l2, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l5
	c = 1
	goto b
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, h, j, k, l, d, n, o, q, r, s, f, t, w, e i
	var x, g i
	_ = t
	b = 0
	if l2&3 == b {
		g = b
		goto c
	}
	c = Fn3230(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = b
		goto b
	}
	j = m.T0[l4].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		e = b
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn5701(m, l, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		e = b
		goto b
	}
	if l2&1 != 0 {
		goto d
	}
	o = Fn6318(m, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
e:
	t = Fn1260(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = f
b:
	Fn3229(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = e
c:
	return g
a:
	return 0
d:
	r = Fn6315(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = r
	goto e
}
func Fn6863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, d, c, j, e, k, l, n, f i
	b = Fn3731(m, 12, 527981, 53)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		f = 0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	if l1 != 0 {
		goto d
	}
	d = 0
e:
	c = Fn2934(m, d, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = Fn2926(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	Fn2939(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	return b
b:
	return f
a:
	return 0
c:
	Fn3734(m, b, 527981, 70)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	goto b
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = h
	goto e
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, c, d, e, b, f, g, h, j, k, l, n i
	a = Fn2821(m, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if !(1 <= a) {
		return 0
	}
	if l7 == a {
		goto b
	}
	Fn2571(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 528873, 515, 98684)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 139, b, b)
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
b:
	g = Fn2817(m, l1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn2821(m, l1)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn3079(m, l0, 1005045, 0, g, 0, l2, l3, l4, l5, l6, j, 0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return base.B2i32(l != 0)
}
func Fn6935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, j, d, k, l, e, n, o, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3736(m, f, g, 532211, 167)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = 0
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if j != 0 {
		goto d
	}
	d = Fn3730(m, 1, 532211, 172)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto a
	}
	c = b
c:
	return c
b:
	return 0
a:
	c = 1
	goto c
d:
	l = *I(p.Add(a, v(u(l2))+8))
	if l == 0 {
		goto a
	}
	e = 0
	n = Fn3858(m, l2, l0, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = e
		goto c
	}
	goto a
	goto a
}
func Fn6946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, j, d, k, l, e, n, o, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3736(m, f, g, 529078, 204)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = 0
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if j != 0 {
		goto d
	}
	d = Fn3730(m, 1, 529078, 209)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto a
	}
	c = b
c:
	return c
b:
	return 0
a:
	c = 1
	goto c
d:
	l = *I(p.Add(a, v(u(l2))+8))
	if l == 0 {
		goto a
	}
	e = 0
	n = Fn3858(m, l2, l0, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = e
		goto c
	}
	goto a
	goto a
}
func Fn7250(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, f, g, h, k, a, l, j, n, b i
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	if l1&3 != 0 {
		goto c
	}
	return 1
a:
	return b
c:
	e = l1 & 2
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = 0
	h = base.B2i32(e == 0) & base.B2i32(f != g)
	if e == g {
		a = h
		goto b
	}
	if f == 0 {
		a = h
		goto b
	}
	k = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 4)))
	a = base.B2i32(k != 0)
b:
	l = base.B2i32(l1&1 == 0)
	j = l & a
	if l1&1 == 0 {
		b = j
		goto a
	}
	if a == 0 {
		b = j
		goto a
	}
	n = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = base.B2i32(n != 0)
	goto a
}
func Fn7347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, j, n, c, o, q, r, g, h, d, k, s, e, t, w i
	var x, l, y i
	f = 0
	if l1 == f {
		c = f
		goto a
	}
	b = l1
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if j == 0 {
		c = f
		goto a
	}
	n = Fn9471(m, 64852, j)
	a = m.M
	if n != 0 {
		goto f
	}
	c = b
a:
	if c != 0 {
		goto g
	}
	g = 0
h:
	h = 0
	if l1 == h {
		e = h
		goto b
	}
	d = l1
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k == 0 {
		e = h
		goto b
	}
	s = Fn9471(m, 226619, k)
	a = m.M
	if s != 0 {
		goto j
	}
	e = d
b:
	if e == 0 {
		l = g
		goto c
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4)))))
	w = Fn3832(m, e, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w != 0 {
		goto k
	}
l:
	return 0
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+l*20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = base.B2i32(y == 0)
	return 1
k:
	l = g + 1
	goto c
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	q = Fn3848(m, c, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q == 0 {
		goto l
	}
	g = 1
	goto h
f:
	b = b + 20
	goto e
d:
	return 0
j:
	d = d + 20
	goto i
}
func Fn7395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, f, c, g, b, h, j, k i
	_ = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 530932, 123, 86035)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 150, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = base.B2i32(b == 0)
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, l0+20, i(0), b)
c:
	if b == 0 {
		goto d
	}
	base.MemoryFill(m, l0+84, i(1), b)
d:
	j = Fn7396(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, o, q, e, g, h, j, k, r, l, n, c, d i
	f = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(o) < u(l2) {
		d = f
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+4))
	if q == 0 {
		goto b
	}
	e = 0
c:
	if l3 != e {
		goto d
	}
	return l3
a:
	return d
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == 0 {
		d = f
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(n) < u(l4) {
		goto e
	}
	c = l4
f:
	if l1 == 0 {
		d = c
		goto a
	}
	if c == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, l1, l, c)
	d = c
	goto a
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	h = g<<13 ^ g
	j = i(u(h)>>17) ^ h
	k = j<<5 ^ j
	*I(p.Add(a, v(u(l0))+44)) = k
	r = k & 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))) = b(r)
	e = e + 1
	goto c
e:
	c = n
	goto f
}
func Fn7450(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, y, b, l, z, c, n, A, h, C, o, D, k, E, F, e i
	var d, G, H, K, L, q, f, r, s, t, w, x, N, O, P, Q j
	var R, S, T, V, W j
	g = 0
	y = m.G0
	b = y - 144
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l == -1 {
		e = g
	} else {
		z = m.G0
		c = z - 64
		m.G0 = c
		n = Fn9122(m, l, c)
		a = m.M
		if n == 0 {
			d = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
			G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			*J(p.Add(a, v(u(b))+16)) = G
			H = *J(p.Add(a, v(u(c))+8))
			*J(p.Add(a, v(u(b))+8)) = H
			K = *J(p.Add(a, u(c)))
			*J(p.Add(a, u(b))) = K
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = d
			L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
			*J(p.Add(a, v(u(b))+48)) = L
			h = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = h
			*I(p.Add(a, v(u(b))+84)) = h
			*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = d
			q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
			f = 1000000000
			r = base.I64_div_u_s(q, f)
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = r
			s = *J(p.Add(a, v(u(c))+48))
			t = base.I64_div_u_s(s, f)
			*J(p.Add(a, v(u(b))+88)) = t
			w = *J(p.Add(a, v(u(c))+40))
			x = base.I64_div_u_s(w, f)
			*J(p.Add(a, v(u(b))+72)) = x
			N = w - x*f
			*U(p.Add(a, v(u(b))+80)) = u(N)
			O = s - t*f
			*U(p.Add(a, v(u(b))+96)) = u(O)
			P = q - r*f
			*U(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = u(P)
			*I(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 4))) = h
			*J(p.Add(a, base.MemoryEA(m, v(u(b+132)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 8))) = d
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 8))) = d
			C = i(*B(p.Add(a, v(u(c))+16)))
			o = (C + -1) & 255
			if 8 < u(o) {
				k = h
			} else {
				D = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2)), 9708236, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = D
				k = h
			}
		} else {
			A = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(A+28)), 0, 4))) = n
			k = -1
		}
		m.G0 = c + 64
		if k == -1 {
			e = g
		} else {
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if Q != R {
				e = g
			} else {
				S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				if S != T {
					e = g
				} else {
					E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
					F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
					if 511 < u(E^F) {
						e = g
					} else {
						V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
						W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
						e = base.B2i32(V == W)
					}
				}
			}
		}
	}
	m.G0 = b + 144
	return e
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var d, k, l j
	e = m.G0
	b = e - 80
	m.G0 = b
	c = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = 385107
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = f
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = l
	g = Fn7491(m, l0, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 80
	return g
}
func Fn7536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var d, k, l j
	e = m.G0
	b = e - 80
	m.G0 = b
	c = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = 385107
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = f
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = l
	g = Fn7562(m, l0, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 80
	return g
}
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h i
	var d, k, l j
	e = m.G0
	b = e - 80
	m.G0 = b
	c = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = 5
	*I(p.Add(a, u(c))) = 385107
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = f
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = l
	g = Fn7687(m, l0, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 80
	return g
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, j, d, k, l, e, n, o, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3736(m, f, g, 532374, 163)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = 0
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if j != 0 {
		goto d
	}
	d = Fn3730(m, 1, 532374, 168)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto a
	}
	c = b
c:
	return c
b:
	return 0
a:
	c = 1
	goto c
d:
	l = *I(p.Add(a, v(u(l2))+8))
	if l == 0 {
		goto a
	}
	e = 0
	n = Fn3858(m, l2, l0, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = e
		goto c
	}
	goto a
	goto a
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, j, d, k, l, e, n, o, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn3736(m, f, g, 528793, 119)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = 0
	*I(p.Add(a, u(l1))) = b
	*I(p.Add(a, u(l0))) = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if j != 0 {
		goto d
	}
	d = Fn3730(m, 1, 528793, 124)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto a
	}
	c = b
c:
	return c
b:
	return 0
a:
	c = 1
	goto c
d:
	l = *I(p.Add(a, v(u(l2))+8))
	if l == 0 {
		goto a
	}
	e = 0
	n = Fn3858(m, l2, l0, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		c = e
		goto c
	}
	goto a
	goto a
}
func Fn7962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, w, x, y, d, z, k, A, c, f, g, h, j, l, n i
	var o, q, r, e, s i
	_ = z
	t = m.G0
	b = Fn9478(m, l1)
	a = m.M
	if b != -1 {
		goto b
	}
	Fn15192(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	z = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	k = l0
e:
	A = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto f
	}
	c = d
g:
	if u(b) < u(c) {
		goto h
	}
	f = c
i:
	g = 0
	if f == g {
		e = g
		goto a
	}
	h = k
	j = l1
	l = f
j:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if n != o {
		goto k
	}
	q = 1
	r = l + -1
	if r != 0 {
		h = h + q
		j = j + q
		l = r
		goto j
	}
	e = g
a:
	if e != 0 {
		goto l
	}
	s = base.B2i32(u(b) < u(c)) - base.B2i32(u(c) < u(b))
m:
	return s
c:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 0
d:
	k = y
	goto e
f:
	c = A
	goto g
h:
	f = b
	goto i
k:
	e = n - o
	goto a
l:
	s = e
	goto m
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var a, d, e, h, f, g, j i
	a = l2
	if 1 < u(a) {
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	f = l0
b:
	g = a<<2 + 4
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, f, l1, g)
c:
	return
d:
	Fn7970(m)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if 1073741816 <= u(a) {
		goto d
	}
	d = a | 1
	e = Fn9012(m, d<<2+4)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4))) = d + -2147483647
		*I(p.Add(c, u(l0))) = e
		*I(p.Add(c, v(u(l0))+4)) = a
		f = e
		goto b
	}
e:
	return
}
func Fn8546(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(17640552))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640552)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn8523(m, 17640540, 9689532)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 3652, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 17640552)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 17640540
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640552)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn8550(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(17640572))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640572)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn8523(m, 17640560, 9689568)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 3654, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 17640572)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 17640560
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640572)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn8552(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(17640588))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640588)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn9646(m, 17640576, 758793)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 3655, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 17640588)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 17640576
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640588)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn8554(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(17640604))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640604)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn8523(m, 17640592, 9689604)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 3656, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 17640604)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 17640592
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640604)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn8556(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(17640620))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640620)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn9646(m, 17640608, 252810)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 3657, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 17640620)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 17640608
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640620)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn8558(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(17640636))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 17640636)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn8523(m, 17640624, 9689688)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 3658, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 17640636)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 17640624
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640636)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn9026(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, n, o, q, d, e, r, s i
	var t j
	_, _ = k, n
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn9025(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	k = Fn9386(m, c, 9331021, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9376(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	q = m.G1
	d = q + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	e = 1
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	r = Fn9048(m, e, e, t, l0, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 16
		return r
	}
a:
	return 0
}
func Fn9053(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, c, g, h, j, k, l, n, o i
	e = m.G0
	f = m.G1
	d = f + 24
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, u(d))) = g
	h = *I(p.Add(a, v(u(c))+4))
	j = *I(p.Add(a, u(c)))
	m.T0[j].(func(*base.Module, i))(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
	goto a
b:
	n = m.G1
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 1))) = b(o)
	return
c:
	m.ExcPending = 0
	m.G0 = e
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
	return
}
func Fn9209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, d, g, h, e, A, B, C, D, b, k, l, E, n, o, F i
	var q, r, s, G, H, c, t i
	var f, w, x, y j
	z = m.G0
	d = z - 16
	m.G0 = d
	g = m.G1
	h = g + 32
	e = Fn9200(m, l0, d+12, h, g+36, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if e != -1 {
		goto d
	}
	B = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = 44
	t = -1
e:
	m.G0 = d + 16
	return t
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = m.G0
	b = D - 32
	m.G0 = b
	k = i(u(l1&503316480+-33554432) >> 25)
	if 9 < u(k) {
		goto f
	}
	l = i(1) << (uint(k) % 32)
	if l&642 != 0 {
		goto g
	}
	if l&9 != 0 {
		x = -4211012
		goto b
	}
f:
	E = m.G1
	n = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(E+n)), 0, 4))) = n
	c = -1
a:
	m.G0 = b + 32
	t = c
	goto e
c:
	return 0
b:
	o = Fn9120(m, e, b+8)
	a = m.M
	if o == 0 {
		goto h
	}
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = o
	c = -1
	goto a
g:
	if l1&67108864 != 0 {
		goto i
	}
	f = -4211012
j:
	if l1&268435456 != 0 {
		goto k
	}
	w = f
l:
	x = w
	goto b
i:
	f = -4194626
	goto j
k:
	w = f | 4194625
	goto l
h:
	q = -1
	r = 4095
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	s = Fn9161(m, e, i(u(l1^q)>>24)&1, C, i(u(l1)>>12)&r, y&x, y, l1&r, i(u(l1)>>30), b+4)
	a = m.M
	if s != 0 {
		G = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = s
		c = q
		goto a
	}
	H = *I(p.Add(a, v(u(b))+4))
	c = H
	goto a
}
func Fn9210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, g, h, e, A, B, C, D, b, k, l, E, n, o, F i
	var q, r, s, G, H, c, t i
	var f, w, x, y j
	z = m.G0
	d = z - 16
	m.G0 = d
	g = m.G1
	h = g + 32
	e = Fn9200(m, l0, d+12, h, g+36, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if e != -1 {
		goto d
	}
	B = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = 44
	t = -1
e:
	m.G0 = d + 16
	return t
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = m.G0
	b = D - 32
	m.G0 = b
	k = i(u(l1&503316480+-33554432) >> 25)
	if 9 < u(k) {
		goto f
	}
	l = i(1) << (uint(k) % 32)
	if l&642 != 0 {
		goto g
	}
	if l&9 != 0 {
		x = -4211012
		goto b
	}
f:
	E = m.G1
	n = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(E+n)), 0, 4))) = n
	c = -1
a:
	m.G0 = b + 32
	t = c
	goto e
c:
	return 0
b:
	o = Fn9120(m, e, b+8)
	a = m.M
	if o == 0 {
		goto h
	}
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = o
	c = -1
	goto a
g:
	if l1&67108864 != 0 {
		goto i
	}
	f = -4211012
j:
	if l1&268435456 != 0 {
		goto k
	}
	w = f
l:
	x = w
	goto b
i:
	f = -4194626
	goto j
k:
	w = f | 4194625
	goto l
h:
	q = -1
	r = 4095
	y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	s = Fn9161(m, e, i(u(l1^q)>>24)&1, C, i(u(l1)>>12)&r, y&x, y, l1&r, i(u(l1)>>30), b+4)
	a = m.M
	if s != 0 {
		G = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = s
		c = q
		goto a
	}
	H = *I(p.Add(a, v(u(b))+4))
	c = H
	goto a
}
func Fn9216(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, c, d, e, k, l, n, f, o, g, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = m.G1
	d = c + 32
	e = Fn9200(m, l0, b+12, d, c+36, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e != -1 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = Fn9141(m, e, n)
		a = m.M
		if f != 0 {
			o = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = f
			g = -1
		} else {
			g = 0
		}
		h = g
	} else {
		l = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 44
		h = -1
	}
	m.G0 = b + 16
	return h
}
func Fn9217(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, c, d, e, k, l, n, f, o, g, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = m.G1
	d = c + 32
	e = Fn9200(m, l0, b+12, d, c+36, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e != -1 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = Fn9138(m, e, n)
		a = m.M
		if f != 0 {
			o = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = f
			g = -1
		} else {
			g = 0
		}
		h = g
	} else {
		l = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 44
		h = -1
	}
	m.G0 = b + 16
	return h
}
func Fn9219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, d, e, k, l, n, f, o, g, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = m.G1
	d = c + 32
	e = Fn9200(m, l0, b+12, d, c+36, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e != -1 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = Fn9134(m, e, n)
		a = m.M
		if f != 0 {
			o = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = f
			g = -1
		} else {
			g = 0
		}
		h = g
	} else {
		l = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 44
		h = -1
	}
	m.G0 = b + 16
	return h
}
func Fn9223(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, e, h, j, k, l, n, f i
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = c + 32
	e = Fn9200(m, l0, b+12, d, c+36, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != -1 {
		goto b
	}
	j = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(j+28)), 0, 4))) = 44
	f = 0
c:
	m.G0 = b + 16
	return f
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = Fn9191(m, e, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = l
		goto c
	}
a:
	return 0
}
func Fn9224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, d, e, k, l, n, f, o, g, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = m.G1
	d = c + 32
	e = Fn9200(m, l1, b+12, d, c+36, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e != -1 {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		f = Fn9140(m, l0, e, n)
		a = m.M
		if f != 0 {
			o = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = f
			g = -1
		} else {
			g = 0
		}
		h = g
	} else {
		l = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 44
		h = -1
	}
	m.G0 = b + 16
	return h
}
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, d, h, e, f, j, k, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = -1
	if d < l2 {
		f = Fn9128(m, l0, l1, l2, a+12)
		b = m.M
		if f == 0 {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
			c = k
		} else {
			j = m.G1
			*I(p.Add(b, base.MemoryEA(m, v(u(j+28)), 0, 4))) = f
			c = -1
		}
	} else {
		h = m.G1
		e = 28
		*I(p.Add(b, base.MemoryEA(m, v(u(h+e)), 0, 4))) = e
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, d, h, e, f, j, k, c i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = -1
	if d < l2 {
		f = Fn9133(m, l0, l1, l2, a+12)
		b = m.M
		if f == 0 {
			k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
			c = k
		} else {
			j = m.G1
			*I(p.Add(b, base.MemoryEA(m, v(u(j+28)), 0, 4))) = f
			c = -1
		}
	} else {
		h = m.G1
		e = 28
		*I(p.Add(b, base.MemoryEA(m, v(u(h+e)), 0, 4))) = e
		c = d
	}
	m.G0 = a + 16
	return c
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	b = d - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = -1
	c = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	e = *I(p.Add(a, v(u(c))+40))
	f = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = base.I64_extend_i32_s(e - f)
	g = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+100)) = g
	o = Fn9436(m, b+8, l2, 1, 4294967295)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if l1 == 0 {
	} else {
		k = *I(p.Add(a, v(u(b))+12))
		l = *I(p.Add(a, v(u(b))+48))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0 + (k - l) + n
	}
	m.G0 = b + 144
	return base.I32_wrap_i64(o)
}
func Fn9461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n i
	var o j
	d = m.G0
	b = d - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = -1
	c = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = 0
	e = *I(p.Add(a, v(u(c))+40))
	f = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = base.I64_extend_i32_s(e - f)
	g = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+100)) = g
	o = Fn9436(m, b+8, l2, 1, 2147483648)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if l1 == 0 {
	} else {
		k = *I(p.Add(a, v(u(b))+12))
		l = *I(p.Add(a, v(u(b))+48))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0 + (k - l) + n
	}
	m.G0 = b + 144
	return base.I32_wrap_i64(o)
}
func Fn9526(m *base.Module) {
	var c u
	a := m.M
	var r, s, d, t, e, h, b, w, j, l, x, y, z, A, B, C i
	var n, f, D, E, F, G, g, H, o, q, J, K i
	_, _, _, _ = z, C, F, J
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17643168, 4)))
	if d == t {
		goto d
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(17643168), 4))), base.Ui32(e), base.Ui32(d)))
	if h == e {
		goto e
	}
	b = h
f:
	w = 17643168
	j = 17691452
	l = -100
g:
	x = *I(p.Add(a, base.MemoryEA(m, 17691452, 0, 4)))
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if y != b {
		goto b
	}
	z = base.AtomicFence(m)
	A = *I(p.Add(a, k[6]))
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, k[7]))
	if B != b {
		goto b
	}
	C = base.AtomicFence(m)
	n = l + 2
	if n != 0 {
		l = n
		goto g
	}
a:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, k[6]))
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != D {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, 17643168, 0, 4)))
	if E != b {
		goto c
	}
h:
	F = Fn9367(m, w, 0, b, -1)
	a = m.M
	G = *I(p.Add(a, k[7]))
	if G == b {
		goto h
	}
c:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, k[6]))
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(g), base.Ui32(g+-1)))
	if g != H {
		goto c
	}
b:
	o = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(17643168), 4))), base.Ui32(o), base.Ui32(d)))
	if q != 0 {
		b = q
		goto f
	}
e:
	return
d:
	J = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17691448, 4)))
	*I(p.Add(a, k[8])) = K + 1
	return
}
func Fn9599(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.M
	var k, n, a, e, b, o, c i
	var d, l, f, g j
	k = 0
	n = m.G0
	a = n - 16
	m.G0 = a
	if l1 < 0 {
		c = k
	} else {
		e = base.I32_wrap_i64(j(v(l1)>>48)) & 32767
		if u(e) < 16383 {
			c = k
		} else {
			if u(e+-16415) < 4294967264 {
				c = -1
			} else {
				d = l1&281474976710655 | 281474976710656
				b = 16495 - e
				if b&64 == 0 {
					if b == 0 {
						f = l0
						g = d
					} else {
						l = base.I64_extend_i32_u(b)
						f = d<<(uint(base.I64_extend_i32_u(64-b))%64) | j(v(l0)>>(uint(l)%64))
						g = j(v(d) >> (uint(l) % 64))
					}
				} else {
					f = j(v(d) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
					g = 0
				}
				*J(p.Add(h, base.MemoryEA(m, v(u(a)), 0, 8))) = f
				*J(p.Add(h, base.MemoryEA(m, v(u(a)), 8, 8))) = g
				o = *I(p.Add(h, u(a)))
				c = o
			}
		}
	}
	m.G0 = a + 16
	return c
}
func Fn9601(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, g, c i
	var h, d, k, l, e, f, r, s, n, o j
	q = m.G0
	a = q - 16
	m.G0 = a
	if l1 != 0 {
		d = base.I64_extend_i32_u(l1)
		k = 0
		g = base.I32_clz(l1)
		c = 112 - (g ^ 31)
		if c&64 == 0 {
			if c == 0 {
				e = d
				f = k
			} else {
				l = base.I64_extend_i32_u(c)
				e = d << (uint(l) % 64)
				f = j(v(d)>>(uint(base.I64_extend_i32_u(64-c))%64)) | k<<(uint(l)%64)
			}
		} else {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c+-64)) % 64)
		}
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = e
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = f
		r = *J(p.Add(b, v(u(a))+8))
		s = *J(p.Add(b, u(a)))
		n = s
		o = r ^ 281474976710656 + base.I64_extend_i32_u(16414-g)<<48
	} else {
		h = 0
		n = h
		o = h
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = o
	m.G0 = a + 16
	return
}
func Fn9623(m *base.Module) int32 {
	a := m.M
	var c, h, e, j, l, n, o, f, g, b, q, r i
	var s d
	_, _, _ = l, n, r
	c = 17696844
	h = i(*B(p.Add(a, base.MemoryEA(m, 17696844, 0, 1))))
	if h&15 != 0 {
		goto a
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto b
	}
a:
	l = Fn9547(m, c, 0)
	a = m.M
b:
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17697776, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17697780, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17697784, 4)))
	b = base.I32_rem_u_s(o*3+f, g)
	*I(p.Add(a, k[9])) = b
	q = base.I32_rem_u_s(f+b+33, g)
	*I(p.Add(a, k[10])) = q
	s = *D(p.Add(a, base.MemoryEA(m, 0, 17697792, 8)))
	r = Fn9550(m, 17696844)
	a = m.M
	return base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_div(base.F64_convert_i32_u(b), s), d(4.294967295e+09)))
}
func Fn9691(m *base.Module) int32 {
	b := m.M
	var c, a, e, d i
	c = *I(p.Add(b, base.MemoryEA(m, 0, 18366148, 4)))
	if c != 0 {
		d = c
		goto a
	}
	a = Fn9013(m, 48, 9685386)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 40, 8))) = 17179869194
	*J(p.Add(b, v(u(a))+32)) = 25769803783
	*J(p.Add(b, v(u(a))+24)) = 38654705666
	*J(p.Add(b, v(u(a))+16)) = 51539607557
	*J(p.Add(b, v(u(a))+8)) = 1
	*J(p.Add(b, u(a))) = 34359738379
c:
	*I(p.Add(b, k[11])) = a
	d = a
a:
	return d
b:
	return 0
}
func Fn9696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, k, l, n, o, q, r, d, s, e, t, w, f i
	var x j
	_ = r
	if l0 == l1 {
		f = l0
		goto a
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if g < 0 {
		goto b
	}
	if b < 0 {
		goto c
	}
	x = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = x
	c = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = h
	return l0
a:
	return f
b:
	q = *I(p.Add(a, u(l1)))
	r = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	d = l1
e:
	s = *I(p.Add(a, v(u(l1))+4))
	if b < 0 {
		goto f
	}
	e = b
g:
	t = Fn7957(m, l0, d, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	f = t
	goto a
c:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	n = Fn7958(m, l0, k, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
h:
	return 0
d:
	d = q
	goto e
f:
	e = s
	goto g
}
func Fn10116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, r, s, k, c, d, l, t, w, n, x, e, f i
	var o, y, q j
	g = 0
	if l2 != 7 {
		f = g
		goto a
	}
	h = Fn9798(m, 168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == 0 {
		f = g
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	o = 0
	c = Fn12990(m, h)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = k
	t = 8
	*B(p.Add(a, v(u(c))+98)) = b(t)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(w)
	y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = y * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto c
	}
	n = base.I32_wrap_i64(q)
d:
	*I(p.Add(a, v(u(c))+80)) = n
	x = 8
	*B(p.Add(a, v(u(c))+98)) = b(x)
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(e)
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*B(p.Add(a, v(u(c))+132)) = b(e)
	*I(p.Add(a, u(c))) = 9759764
	f = c
a:
	return f
b:
	return 0
c:
	n = -1
	goto d
}
func Fn10117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, s, t, l, c, d, n, w, x, o, y, e, f i
	var q, z, r j
	g = 0
	if l2 != 7 {
		f = g
		goto a
	}
	k = Fn9798(m, 168)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k == 0 {
		f = g
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	q = 0
	c = Fn12990(m, k)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = q
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	n = 0
	*I(p.Add(a, v(u(c))+112)) = n
	*I(p.Add(a, v(u(c))+120)) = l
	w = 8
	*B(p.Add(a, v(u(c))+98)) = b(w)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(n)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(x)
	z = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	r = z * 21
	if base.I32_wrap_i64(j(v(r)>>32)) != 0 {
		goto c
	}
	o = base.I32_wrap_i64(r)
d:
	*I(p.Add(a, v(u(c))+80)) = o
	y = 8
	*B(p.Add(a, v(u(c))+98)) = b(y)
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 2))) = h(e)
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9753244
	*B(p.Add(a, v(u(c))+132)) = b(e)
	f = c
a:
	return f
b:
	return 0
c:
	o = -1
	goto d
}
func Fn10639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, k, a, l, d, e, f, g, n, o, q, r, h, c i
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 108, 4)))
	a = m.T0[k].(func(*base.Module, i) i)(m, l0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = l3 & 255
	if d == 0 {
		c = a
		goto b
	}
	if a == d {
		c = a
		goto b
	}
	if u(d) < u(a) {
		goto c
	}
	e = a
d:
	f = 255
	if u(f) < u(l3) {
		goto e
	}
	g = 0
f:
	n = *I(p.Add(b, u(l0)))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(n)), 172, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == q {
		goto g
	}
	h = a
h:
	c = h
b:
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, l1, l2, c)
i:
	return l2 + c
a:
	return 0
c:
	e = d
	goto d
e:
	g = i(u(l3)>>8) & f
	goto f
g:
	h = e
	goto h
}
func Fn10690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, j, k, l, n, o i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	k = i(*B(p.Add(a, v(u(l0))+145)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	*I(p.Add(a, u(b))) = j
	l = m.T0[h].(func(*base.Module, i, i, i, i, i) i)(m, c, f, e, 1441871, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = l
	Fn10668(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn10694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, k, l, d, n, o, q, r, s, b i
	var e j
	c = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != k {
		b = c
		goto a
	}
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if base.I32_wrap_i64(j(v(e&32)>>5)) != i(u(d&32)>>5) {
		b = c
		goto a
	}
	if base.I32_wrap_i64(j(v(e&512)>>9)) != i(u(d&512)>>9) {
		b = c
		goto a
	}
	n = Fn16374(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+96))
	if n != q {
		b = c
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+32))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 145, 1))))
	b = base.B2i32(r == s)
a:
	return b
b:
	return 0
}
func Fn10931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b, l, n, d, o, q, r, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+96))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	h = base.I32_div_u_s(l2, g)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	b = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, c, e, e+f, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, l1, n, b)
b:
	if u(l2) <= u(b) {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+144))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, d, l1+b, l2-b, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	return b
a:
	return 0
}
func Fn10983(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, j, d, e, l, n, o, q, r, s, f, t, w i
	_, _ = l, t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	b = g + -2
	if 2 < u(b) {
		d = 23479
		e = 4
		goto b
	}
	c = b << 2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9781120, 4)))
	j = *I(p.Add(a, v(u(c))+v(k[12])))
	d = j
	e = h
b:
	l = Fn28761(m, l1, d, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 308, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 15060140 {
		goto c
	}
	f = 56431
d:
	t = Fn28764(m, l1, f, 4)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
c:
	f = 533130
	goto d
}
func Fn11590(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, c, l, d, n, o, e, q, r, s, t, w i
	var f, g, h j
	k = m.G0
	c = k - 48
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 236, 4)))
	e = m.T0[o].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		h = 0
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
		s = *I(p.Add(a, v(u(c))+20))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		f = base.I64_extend_i32_u(r*60 + s*3600 + t)
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
		if w != 0 {
			g = 0 - f
		} else {
			g = f
		}
		h = g
	}
	m.G0 = c + 48
	return h
}
func Fn11649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, k, l, n, o, q, r, s, t, w i
	var c j
	_, _, _, _, _ = d, l, o, r, t
	d = Fn28764(m, l2, 1475751, 5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	m.T0[h].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l2, 1514027, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28764(m, l2, 396564, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = j(*B(p.Add(a, v(u(l0))+104)))
	if c == 0 {
		goto b
	}
	r = Fn28768(m, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = Fn9813(m, l2, 41)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn11651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, k, l, n, o, q, r, s, t, w i
	var c j
	_, _, _, _, _ = d, l, o, r, t
	d = Fn28764(m, l2, 1475751, 5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	m.T0[h].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn28764(m, l2, 1514027, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28764(m, l2, 397532, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = j(*B(p.Add(a, v(u(l0))+104)))
	if c == 0 {
		goto b
	}
	r = Fn28768(m, l2, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = Fn9813(m, l2, 41)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
}
func Fn11949(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9796956
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+180)) = c
		*B(p.Add(a, v(u(l0))+184)) = b(c)
		f = *I(p.Add(a, v(u(l0))+168))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+168)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn11970(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9822900
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn12400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, k, l, n, o, q, r, d, s, e, t, w, f i
	var x j
	_ = r
	if l0 == l1 {
		f = l0
		goto a
	}
	b = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	g = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 11, 12))))
	if g < 0 {
		goto b
	}
	if b < 0 {
		goto c
	}
	x = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = x
	c = 8
	h = *I(p.Add(a, base.MemoryEA32(m, u(l1+c), 0, 4)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0+c), 0, 4))) = h
	return l0
a:
	return f
b:
	q = *I(p.Add(a, u(l1)))
	r = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	d = l1
e:
	s = *I(p.Add(a, v(u(l1))+4))
	if b < 0 {
		goto f
	}
	e = b
g:
	t = Fn12963(m, l0, d, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	f = t
	goto a
c:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	n = Fn12962(m, l0, k, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
h:
	return 0
d:
	d = q
	goto e
f:
	e = s
	goto g
}
func Fn12576(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9857228
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+180)) = c
		*B(p.Add(a, v(u(l0))+184)) = b(c)
		f = *I(p.Add(a, v(u(l0))+168))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+168)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn12588(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9858068
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn12632(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9865048
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+176)) = c
		*B(p.Add(a, v(u(l0))+180)) = b(c)
		f = *I(p.Add(a, v(u(l0))+164))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+164)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn12678(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, b, k, d, l, n, o, q, r i
	var s, e j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	b = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	m.G0 = c + 16
	return e
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	s = m.T0[q].(func(*base.Module, i, i, i, i, i, i) j)(m, d, l, n, 10, 0, c+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = s
		goto c
	}
a:
	return 0
}
func Fn12703(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9876048
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn12823(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9916812
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+180)) = c
		*B(p.Add(a, v(u(l0))+184)) = b(c)
		f = *I(p.Add(a, v(u(l0))+168))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+168)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn13127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*I(p.Add(a, v(u(l0))+140)) = l4
	*I(p.Add(a, v(u(l0))+136)) = l3
	*I(p.Add(a, v(u(l0))+132)) = l2
	f = 0
	*B(p.Add(a, v(u(l0))+124)) = b(f)
	*I(p.Add(a, v(u(l0))+120)) = l4
	*I(p.Add(a, v(u(l0))+116)) = l3
	*I(p.Add(a, v(u(l0))+112)) = l2
	*I(p.Add(a, u(l0))) = 9927408
	if l4 == f {
		n = f
	} else {
		x = Fn9478(m, l4)
		a = m.M
		n = x
	}
	*I(p.Add(a, v(u(l0))+60)) = n
	*I(p.Add(a, v(u(l0))+56)) = l4
	return l0
}
func Fn13217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d, h, l, j, n i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = l1
	e = -14
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 1))) = b(c)
	f = c + e
	g = f & 255
	if 5 < u(g) {
		goto a
	}
	if i(base.Ui32(i(57))>>(uint(g)%32))&1 != 0 {
		goto b
	}
a:
	d = c & 255
	if u(d) < 17 {
		goto c
	}
	h = d + -226
d:
	j = h
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2+i(k[13]))), 0, 4)))
	*I(p.Add(a, v(u(l0))+144)) = n
	return
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f&255<<2)), 9950832, 4)))
	j = l
	goto e
c:
	h = d
	goto d
}
func Fn13287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, c, l, n, o, q, r, s, t, w, x i
	var y d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	y = m.T0[f].(func(*base.Module, i) d)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if h != 1 {
		goto c
	}
	j = Fn13797(m, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c == 0 {
		goto d
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	o = l & (n ^ -1)
	*B(p.Add(a, u(c))) = b(o)
b:
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	w = m.T0[t].(func(*base.Module, i, d) i)(m, l1, y)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if q != 1 {
		goto b
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(r)
	goto b
}
func Fn13403(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, j, k, l, d, n, o, e, q, r, s, t, w i
	_ = r
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		return 0
	}
	f = *I(p.Add(a, v(u(l0))+88))
	if f != 2 {
		goto c
	}
	g = Fn13402(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
c:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(k)
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(l)
	d = l0 + 144
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	e = m.T0[o].(func(*base.Module, i, i) i)(m, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if e == d {
		goto b
	}
	r = Fn28758(m, d, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *I(p.Add(a, v(u(l0))+120))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 2))))
	*H(p.Add(a, v(u(l0))+106)) = h(w)
	return 1
a:
	return 0
}
func Fn13447(m *base.Module, l0 int32) {
	a := m.M
	var c, j, k, l, n, o, q, e, d, f, r, g, s, t, w, h i
	var x i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 552, 4)))
	m.T0[k].(func(*base.Module, i))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+120))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if q == 0 {
		goto a
	}
	e = 0
	d = e
	f = e
c:
	r = *I(p.Add(a, v(u(l0))+144))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r+d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 552, 4)))
	m.T0[t].(func(*base.Module, i))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = f + 1
	x = *I(p.Add(a, v(u(l0))+148))
	if u(h) < u(x) {
		d = d + 4
		f = h
		goto c
	}
a:
	return
b:
	return
}
func Fn13513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, j, k, l, f, b, g, h, n, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		goto c
	}
	if e != d {
		f = c
		goto d
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn28159(m, d, c, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+156))
	f = l
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b == 0 {
		goto a
	}
	if b == f {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	h = *I(p.Add(a, u(l1)))
	if h == 0 {
		goto e
	}
	if h != g {
		goto a
	}
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn28159(m, g, b, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn13713(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9945336
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+156)) = c
		*B(p.Add(a, v(u(l0))+160)) = b(c)
		f = *I(p.Add(a, v(u(l0))+144))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+144)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn14604(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, h, j, k, l, n, o, q i
	_ = n
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	b = c
b:
	if b != c+e<<2 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+8))
	Fn52066(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, h)
	a = m.M
	j = *I(p.Add(a, v(u(l0))+24))
	if j == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
d:
	return l0
e:
	b = b + 4
	goto b
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	n = Fn13846(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	return 0
}
func Fn14778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e i
	var q, f, r, s d
	var b j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	q = m.T0[h].(func(*base.Module, i) d)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1820, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	f = Fn14776(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
		e = *I(p.Add(a, v(u(c))+1816))
		r = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
		s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
		*D(p.Add(a, u(l0))) = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(f, r), base.F64_mul(base.F64_sub(d(1), f), s))), d(0))
		return
	}
a:
	return
}
func Fn15126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, A, n, C, e, D, o, E, b, F, c, h, j, k, l i
	var q, r, s, t, w, f, x, g, y i
	_, _ = A, D
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	A = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	n = l0
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	o = l1
f:
	E = *I(p.Add(a, v(u(l1))+4))
	if e < 0 {
		goto g
	}
	b = e
h:
	F = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto i
	}
	c = d
j:
	if u(b) < u(c) {
		goto k
	}
	h = c
l:
	j = 0
	if h == j {
		f = j
		goto a
	}
	k = n
	l = o
	q = h
m:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if r != s {
		goto n
	}
	t = 1
	w = q + -1
	if w != 0 {
		k = k + t
		l = l + t
		q = w
		goto m
	}
	f = j
a:
	if f != 0 {
		g = f
		goto b
	}
	if c == b {
		g = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	x = 1
p:
	g = x
b:
	y = 0
	return base.B2i32(y < g) - base.B2i32(g < y)
c:
	n = z
	goto d
e:
	o = C
	goto f
g:
	b = E
	goto h
i:
	c = F
	goto j
k:
	h = b
	goto l
n:
	f = r - s
	goto a
o:
	x = -1
	goto p
}
func Fn15380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, d, c, g, h, e, k, l, n, o, q i
	var r j
	f = m.G0
	d = l1 + 16
	c = Fn15383(m, d, 1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	e = c + 8
	Fn15384(m, d, e, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(l0))+8)) = b(n)
	o = Fn12247(m, l1, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, v(u(c))+4)) = o
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn15390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, d, c, g, h, e, k, l, n, o, q i
	var r j
	f = m.G0
	d = l1 + 16
	c = Fn15393(m, d, 1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(h)
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	e = c + 8
	Fn15394(m, d, e, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(l0))+8)) = b(n)
	o = Fn12247(m, l1, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*I(p.Add(a, v(u(c))+4)) = o
		return
	}
a:
	return
b:
	l = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn15445(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, k, l, n, o, d i
	var q, r j
	e = m.G0
	b = Fn9012(m, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9962996
	c = b + 4
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if g < 0 {
		goto b
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = q
	d = 12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = h
	return b
a:
	return 0
b:
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, v(u(l0))+8))
	Fn7948(m, c, k, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return b
	}
	o = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, b, 16)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn15726(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, d, e, l, f, g, n, b, o, q, r, s, t, w i
	var x, y, z, c, A, B, C, D, E, F, G, H, J i
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+132))
		k = *I(p.Add(a, v(u(l0))+140))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		l = Fn15674(m, e)
		a = m.M
		Fn9018(m, l, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		n = Fn15674(m, g)
		a = m.M
		Fn9018(m, n, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+24))
		r = *I(p.Add(a, v(u(b))+32))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+12))
		w = *I(p.Add(a, v(u(b))+20))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	x = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, u(b)))
		z = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	c = l0 + 4
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+24))
		C = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, v(u(c))+12))
		F = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	G = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < G {
	} else {
		H = *I(p.Add(a, u(c)))
		J = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, H, J&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 144)
	a = m.M
	return
}
func Fn15728(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, d, e, l, f, g, n, b, o, q, r, s, t, w i
	var x, y, z, c, A, B, C, D, E, F, G, H, J i
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+132))
		k = *I(p.Add(a, v(u(l0))+140))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		l = Fn15674(m, e)
		a = m.M
		Fn9018(m, l, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		n = Fn15674(m, g)
		a = m.M
		Fn9018(m, n, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+24))
		r = *I(p.Add(a, v(u(b))+32))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(b))+12))
		w = *I(p.Add(a, v(u(b))+20))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	x = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < x {
	} else {
		y = *I(p.Add(a, u(b)))
		z = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	c = l0 + 4
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+24))
		C = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, v(u(c))+12))
		F = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	G = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < G {
	} else {
		H = *I(p.Add(a, u(c)))
		J = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, H, J&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 144)
	a = m.M
	return
}
func Fn15747(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, f, j, l, n, o, q, r, s, g, t, w, c i
	d = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17821888, 4)))
	if h == d {
		c = d
		goto a
	}
	b = 17821872
	e = 0
b:
	f = *I(p.Add(a, k[14]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, f, l, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto d
	}
	s = 0
	g = e + 1
	t = *I(p.Add(a, k[15]))
	if u(t) <= u(g) {
		c = s
		goto a
	}
	b = b + 8
	e = g
	goto b
a:
	return c
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	c = w
	goto a
c:
	return 0
}
func Fn15776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, k, e i
	var l, n, o j
	b = 0
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = n
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = l
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn15923(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		d = 0
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn15779(m, l0, k)
		a = m.M
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn15978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, j, k, e, l, n, o, q, r, s, f, t, w i
	_, _, _ = h, r, t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	h = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto e
	}
	e = l1
f:
	l = Fn52246(m, j, e, d, 20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto g
	}
d:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(o)
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f < 0 {
		goto i
	}
	t = Fn52215(m, f, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = -1
i:
	return l0
g:
	q = *I(p.Add(a, v(u(l0))+16))
	r = Fn52238(m, q, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
b:
	d = g
	goto c
e:
	e = k
	goto f
a:
	return 0
}
func Fn16227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, k, l, n, z, o, A, d, g, q, C, h, D, e, f i
	var j, r, s, t, w, x, E i
	y = m.G0
	c = y - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	n = *I(p.Add(a, u(k)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if z != 1 {
		d = n
		g = l
	} else {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8972, 4)))
		if o == 0 {
			d = n
			g = l
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8980, 4)))
			d = o
			g = A
		}
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = q
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = 1015363
	C = m.G0
	h = C - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c
	if d == q {
		x = l1
	} else {
		D = *I(p.Add(a, v(u(h))+12))
		e = l1
		f = d
		j = D
		for {
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(r)
			if r == 0 {
			} else {
				s = 1
				e = e + s
				f = f + s
				continue
			}
			t = j + 4
			*I(p.Add(a, v(u(h))+12)) = t
			w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			if w != 0 {
				f = w
				j = t
				continue
			}
			break
			break
		}
		x = e
	}
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(E)
	m.G0 = c + 16
	return
}
func Fn16258(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, c, l, n, o, d, q, r i
	_ = q
	b = Fn9012(m, 52)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.MemoryFill(m, b, i(0), i(49))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17823656, 4))) = b
	if l0 == f {
		d = b
		goto b
	}
	g = Fn16250(m, b, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 0
	c = *I(p.Add(a, k[16]))
	if g == j {
		d = c
		goto b
	}
	if c == 0 {
		goto c
	}
	l = Fn16243(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9018(m, l, 52)
	a = m.M
c:
	o = 0
	*I(p.Add(a, k[16])) = o
	return 1
a:
	return 0
b:
	q = Fn16253(m, d, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn16311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	var k j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l5
	*I(p.Add(a, v(u(l0))+12)) = l4
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	if l5 != 0 {
		goto b
	}
	c = Fn9012(m, 44)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(f)
	*I(p.Add(a, u(c))) = 9975208
	Fn16303(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 32
	*I(p.Add(a, v(u(l0))+20)) = c
b:
	return l0
a:
	return 0
c:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 44)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn16592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, f, g, b, h, c, q, r, j, k, s, d, l, n i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if e == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	f = e
	g = o
	b = 0
c:
	h = 0
	if g == h {
		d = f
		l = h
		goto b
	}
	c = 0
d:
	q = Fn16595(m, l0, l1, b, c, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q != 0 {
		goto f
	}
	j = c + 1
	k = *I(p.Add(a, v(u(l0))+460))
	if u(k) <= u(j) {
		goto g
	}
	c = j
	goto d
a:
	return 0
b:
	n = b + 1
	if u(n) < u(d) {
		f = d
		g = l
		b = n
		goto c
	}
	goto a
g:
	s = *I(p.Add(a, v(u(l0))+392))
	d = s
	l = k
	goto b
f:
	return 1
e:
	return 0
}
func Fn17091(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9992936
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+244)) = c
		*B(p.Add(a, v(u(l0))+248)) = b(c)
		f = *I(p.Add(a, v(u(l0))+232))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+232)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17352(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, c, o, q, r, s, b, d, t, e, w, x, y, f, z i
	var g, h, A, k, l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 192, 4)))
	g = m.T0[q].(func(*base.Module, i) j)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(s) < 2 {
		l = g
		goto b
	}
	b = 4
	h = g
	d = 1
c:
	t = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t+b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 192, 4)))
	A = m.T0[x].(func(*base.Module, i) j)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = A | h
	f = d + 2
	z = *I(p.Add(a, v(u(l0))+128))
	if u(f) < u(z) {
		b = b + 8
		h = k
		d = f
		goto c
	}
	l = k
b:
	return l
a:
	return 0
}
func Fn17447(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, c, h, j, d, k i
	_ = e
	e = Fn17278(m, l0+180)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		h = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	j = i(*B(p.Add(a, v(u(l0))+40)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		k = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17455(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, c, h, j, d, k i
	_ = e
	e = Fn17278(m, l0+184)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		h = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	j = i(*B(p.Add(a, v(u(l0))+40)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		k = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn17459(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10015672
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17500(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10025864
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn17619(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, d, b, g, j, c, e, k i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	d = base.I32_wrap_i64(l1)
	b = f + d*-48
	*I(p.Add(a, v(u(l0))+44)) = b
	g = *I(p.Add(a, v(u(l0))+24))
	j = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(j)
	if l1 == 0 {
		goto b
	}
	c = d * 48
	e = Fn17632(m, g, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4))) = e
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, e, b, c)
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 8))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8))) = l1
	return 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4))) = 0
	goto a
c:
	return 0
}
func Fn17626(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, d, b, g, j, c, e, k i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	d = base.I32_wrap_i64(l1)
	b = f + d*-24
	*I(p.Add(a, v(u(l0))+44)) = b
	g = *I(p.Add(a, v(u(l0))+24))
	j = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(j)
	if l1 == 0 {
		goto b
	}
	c = d * 24
	e = Fn17632(m, g, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4))) = e
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, e, b, c)
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 8))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8))) = l1
	return 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4))) = 0
	goto a
c:
	return 0
}
func Fn17910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b, e, d, f i
	if l1 == l2 {
		goto a
	}
	a = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	b = a + -36
	if 27 < u(b) {
		goto b
	}
	if i(1)<<(uint(b)%32)&134218961 != 0 {
		goto a
	}
	if b != 5 {
		goto b
	}
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		goto c
	}
a:
	return l1
c:
	Fn17829(m, l0, base.I32_extend8_s(a))
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return l1 + 1
b:
	d = a + -94
	if 30 < u(d) {
		goto e
	}
	if i(1)<<(uint(d)%32)&1610612737 != 0 {
		goto a
	}
e:
	if u(a+-91) < 2 {
		goto a
	}
	goto c
d:
	return 0
}
func Fn18061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, d, f, g, k, l, n, o i
	var c, q j
	_, _ = k, n
	e = m.G0
	a = e - 32
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = c
	if l2 != 0 {
		goto b
	}
	d = 9
c:
	*H(p.Add(b, base.MemoryEA(m, v(u(a)), 30, 2))) = h(d)
	Fn17920(m, l0, l1, a+8, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	n = Fn17561(m, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = a + 32
	return l0
b:
	d = 10
	goto c
d:
	g = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	k = Fn17561(m, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn18197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, k, l, n, o, q, e, r, s, t, b i
	c = 1
	f = Fn12006(m, l0, l1, 0, c, c, 15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = c
		goto b
	}
	d = 1
	h = Fn12006(m, l0, l1, d, 2, d, 8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 664, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 1
	r = Fn13022(m, l0+44, o, k, e, 11, e, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = 1
		goto b
	}
	Fn18195(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn18199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, j, k, l, n, o, q, e, r, s, t, b i
	c = 1
	f = Fn12006(m, l0, l1, 0, c, c, 15)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = c
		goto b
	}
	d = 1
	h = Fn12006(m, l0, l1, d, 2, d, 8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		b = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 664, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 1
	r = Fn13022(m, l0+44, o, k, e, 11, e, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = 1
		goto b
	}
	Fn18195(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
b:
	return b
a:
	return 0
}
func Fn18216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, k, c, l, n, o, d i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	g = Fn18212(m, l0, b, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
d:
	return 0
a:
	o = i(*B(p.Add(a, v(u(l0))+106)))
	if o != 0 {
		goto e
	}
	d = l0 + 24
f:
	return d
c:
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4260, 4)))
	l = Fn18212(m, l0, c+100, c+564)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto d
	}
	goto a
b:
	return 0
e:
	d = 0
	goto f
}
func Fn18352(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10053140
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18355(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10106684
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18358(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10053948
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18370(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10056264
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+180)) = c
		*B(p.Add(a, v(u(l0))+184)) = b(c)
		f = *I(p.Add(a, v(u(l0))+168))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+168)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18373(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10058576
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18376(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10059348
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18379(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10060120
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18403(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10065564
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18445(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10079512
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+172)) = c
		*B(p.Add(a, v(u(l0))+176)) = b(c)
		f = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18448(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, d, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10105944
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if e != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+184)) = c
		*B(p.Add(a, v(u(l0))+188)) = b(c)
		f = *I(p.Add(a, v(u(l0))+172))
		Fn9058(m, f)
		a = m.M
		*J(p.Add(a, v(u(l0))+172)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	g = i(*B(p.Add(a, v(u(l0))+40)))
	if g != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+36)) = d
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		h = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18870(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var o, F, g d
	var q, G, H, J, K, L, N, O, P, r, Q, R, s, h, k, l i
	var t, b, S, T, V, W, X, Y, Z, aa, w, ab, ac, ad, f, n i
	var ae, af, x, y, z, c, ag, ah, A, C, E, e j
	_ = ad
	o = d(0)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if q == 0 {
		g = o
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch G {
	case 0:
		goto d
	case 1, 3:
		goto e
	case 2:
		goto f
	default:
		z = 0
	}
g:
	c = z
b:
	s = *I(p.Add(a, v(u(l0))+76))
	h = s
	k = q
h:
	l = i(u(k) >> 1)
	t = 48
	b = h + l*t
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	switch S {
	case 0:
		goto i
	case 1, 3:
		goto j
	case 2:
		goto k
	default:
		E = 0
	}
l:
	e = E
c:
	ad = base.B2i32(e < c)
	if e < c {
		goto m
	}
	f = h
n:
	if e < c {
		goto o
	}
	n = l
p:
	if n != 0 {
		h = f
		k = n
		goto h
	}
	if f == s {
		g = o
		goto a
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8)))
	g = F
a:
	return g
f:
	L = *I(p.Add(a, v(u(l1))+20))
	N = *I(p.Add(a, v(u(l1))+16))
	O = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+4))
	if P != 0 {
		goto q
	}
	r = O * 24
r:
	Q = *I(p.Add(a, v(u(l1))+12))
	af = j(*U(p.Add(a, v(u(l1))+24)))
	x = base.I64_extend_i32_s(L|N<<6|(r+Q)<<12)<<24 + af
	R = i(*B(p.Add(a, v(u(l1))+28)))
	if R != 0 {
		goto s
	}
	y = x
t:
	z = y
	goto g
e:
	ae = Fn65699(m, l1)
	a = m.M
	c = ae
	goto b
d:
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, v(u(l1))+4))
	K = *I(p.Add(a, v(u(l1))+8))
	c = base.I64_extend_i32_u((H*13+J)<<5|K) << 41
	goto b
q:
	r = 0
	goto r
s:
	y = 0 - x
	goto t
k:
	X = *I(p.Add(a, v(u(b))+20))
	Y = *I(p.Add(a, v(u(b))+16))
	Z = *I(p.Add(a, v(u(b))+8))
	aa = *I(p.Add(a, v(u(b))+4))
	if aa != 0 {
		goto u
	}
	w = Z * 24
v:
	ab = *I(p.Add(a, v(u(b))+12))
	ah = j(*U(p.Add(a, v(u(b))+24)))
	A = base.I64_extend_i32_s(X|Y<<6|(w+ab)<<12)<<24 + ah
	ac = i(*B(p.Add(a, v(u(b))+28)))
	if ac != 0 {
		goto w
	}
	C = A
x:
	E = C
	goto l
j:
	ag = Fn65699(m, b)
	a = m.M
	e = ag
	goto c
i:
	T = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, v(u(b))+4))
	W = *I(p.Add(a, v(u(b))+8))
	e = base.I64_extend_i32_u((T*13+V)<<5|W) << 41
	goto c
u:
	w = 0
	goto v
w:
	C = 0 - A
	goto x
m:
	f = b + t
	goto n
o:
	n = k + (l ^ -1)
	goto p
}
func Fn20189(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, b, k, d, l, n, o, q, r i
	var s, e j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 4)))
	b = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	m.G0 = c + 16
	return e
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	l = *I(p.Add(a, u(b)))
	n = *I(p.Add(a, v(u(b))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	s = m.T0[q].(func(*base.Module, i, i, i, i, i, i) j)(m, d, l, n, 10, 0, c+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = s
		goto c
	}
a:
	return 0
}
func Fn20440(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, c, d, k, l, n, o, q, r, s i
	_, _ = h, n
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*I(p.Add(a, v(u(l0))+28)) = c
	d = *I(p.Add(a, v(u(l0))+24))
	if d == c {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+24)) = 0
	r = Fn20439(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
a:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn20628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, f, g, e, k, l, n, o, q, r, d i
	var s j
	h = m.G0
	c = h - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if g != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = c + 16
	return d
b:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	k = *I(p.Add(a, v(u(f))+36))
	l = Fn20625(m, k, g, 14, c+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		d = e
		goto a
	}
	o = i(*B(p.Add(a, v(u(c))+15)))
	if o&1 == 0 {
		d = e
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+220))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 80, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(s == 0))
	d = 1
	goto a
c:
	return 0
}
func Fn20783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, k, e, c, f i
	var l, n j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16390(m, h, 20000, b+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if d != 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
		*J(p.Add(a, v(u(e))+136)) = l | 128
		c = *I(p.Add(a, v(u(l1))+48))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if 2 < u(f) {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = f
		}
		n = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(c))+112)) = n | 8388608
	}
	m.G0 = b + 16
	return d
}
func Fn20891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, f, j, k, l, n, o, g, q, r, e, s, t, c i
	h = m.G0
	d = h - 16
	m.G0 = d
	f = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, j, 20000, d+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		c = f
		goto a
	}
	n = Fn20711(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		c = f
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g&4 == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	r = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4))) = r
c:
	e = 0
	if g&2 == e {
		c = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 494, 1))) = b(t)
	c = e
a:
	m.G0 = d + 16
	return c
b:
	return 0
}
func Fn20917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, l, n, o, c, q, r, f, g, h, s, d, t, j, w i
	var x, y i
	_ = w
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != k {
		c = e
		goto b
	}
	l = Fn20693(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+8))
	c = o
b:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = 2
	g = 25
	h = base.I32_div_u_s(c, g)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q+r<<(uint(f)%32)+h<<(uint(f)%32))), 0, 4)))
	d = s + (c-h*g)*40
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	j = 4
	w = Fn20695(m, d+j, l1+j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))) = b(y)
c:
	return
a:
	return
}
func Fn20942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, k, b, e, l, n, f i
	var o, q j
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16390(m, h, 20000, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if d != 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = e
		l = *I(p.Add(a, v(u(l0))+32))
		*I(p.Add(a, v(u(b))+148)) = l
		o = *J(p.Add(a, v(u(b))+136))
		q = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(b))+136)) = o | q
		n = *I(p.Add(a, v(u(l0))+36))
		if e != 0 {
			f = n
		} else {
			f = b + 148
		}
		*I(p.Add(a, v(u(b))+152)) = f
	}
	m.G0 = c + 16
	return d
}
func Fn21460(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, d, l, e, f, g, n, o, b, q, h, r, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c == 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
		if l == 64 {
			e = 5
		} else {
			e = 7
		}
		f = e
	} else {
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
		if u((k+-13)&255) < 3 {
			d = 10
		} else {
			d = 6
		}
		f = d
	}
	g = *I(p.Add(a, v(u(l0))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	b = m.T0[o].(func(*base.Module, i) i)(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14776208, 4)))
	r = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = r
	*I(p.Add(a, v(u(b))+44)) = h
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = j
	return j
}
func Fn22087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, h, c, j, k, e, f i
	g = m.G0
	d = g - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(b) < 17 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 164962
	Fn52178(m, 1655, 0, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	f = 16
	m.G0 = d + f
	return base.B2i32(u(f) < u(b))
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = b
	*I(p.Add(a, v(u(c))+32)) = b
	j = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+24)) = j
	k = *I(p.Add(a, v(u(l1))+4))
	if b != 0 {
		goto d
	}
	e = c + 24
e:
	*I(p.Add(a, v(u(c))+28)) = e
	goto c
b:
	return 0
d:
	e = k
	goto e
}
func Fn22090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, f, j, k, l, n, o, g, c, q, e i
	h = m.G0
	d = h - 16
	m.G0 = d
	f = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = Fn16390(m, j, 20000, d+15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = f
		goto b
	}
	n = Fn22088(m, l1, l0+24, l0+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = f
		goto b
	}
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 1))) = b(g)
	*I(p.Add(a, v(u(c))+244)) = 2
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	*B(p.Add(a, v(u(c))+304)) = b(q)
	*I(p.Add(a, v(u(c))+200)) = 1
	e = g
b:
	m.G0 = d + 16
	return e
a:
	return 0
}
func Fn22117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, l, g, n, h, c, j, k, o, q, r, d, s, b i
	e = 1
	if l1 == 0 {
		b = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == 0 {
		b = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	g = i(u(l+31)>>3) & 536870908
	if g == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+132))
	base.MemoryFill(m, n, i(0), g)
c:
	h = l1
	c = 1
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	o = Fn9694(m, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	d = Fn22115(m, l0, o, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto a
	}
	if u(c) < u(f) {
		h = j
		c = c + 1
		goto d
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn22272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, c, q, r, s, d, k, e, t, w, x, l, y, z i
	var f, g, h, A i
	var C j
	n = m.G0
	b = n - 16
	m.G0 = b
	Fn22328(m, b+4, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = Fn22329(m, l0, b, c+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if l == 0 {
		goto c
	}
	*I(p.Add(a, u(l0))) = l
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, y, c)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = z + 1
	f = 0
	*I(p.Add(a, v(u(b))+4)) = f
	g = b + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = f
	if h == f {
		goto d
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))))
	if A != 1 {
		goto e
	}
	Fn9757(m, h+16)
	a = m.M
e:
	Fn9018(m, h, 80)
	a = m.M
d:
	m.G0 = b + 16
	return
a:
	return
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 4
	k = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = k
	if e == k {
		goto f
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if t != 1 {
		goto g
	}
	Fn9757(m, e+16)
	a = m.M
g:
	Fn9018(m, e, 80)
	a = m.M
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn22365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	if l1 == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch c + -252 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto a
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 1
	h = i(*B(p.Add(a, u(l0))))
	return h
a:
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return b
d:
	if u(l1) <= 8 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 4)))
	return g
c:
	if u(l1) <= 3 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	return e | f<<16
b:
	if u(l1) <= 2 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 3
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))))
	return d
}
func Fn22404(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var d j
	var g, c, h, k, l, n, o, q, e, r, s, t, f i
	d = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if h != 1 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = k + 1
	l = *I(p.Add(a, v(u(l0))+16))
	n = Fn22385(m, d, 0, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = n
c:
	m.G0 = c + 16
	return f
a:
	q = *I(p.Add(a, v(u(l0))+40))
	e = 1
	*I(p.Add(a, v(u(l0))+40)) = q + e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(d)
	r = *I(p.Add(a, v(u(l0))+16))
	s = Fn10168(m, r, c+15, e, 1024)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = s
		goto c
	}
b:
	return 0
}
func Fn22554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch b + -12 {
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
	case 5:
		goto g
	default:
	}
h:
	return
g:
	Fn22481(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto h
f:
	Fn22537(m, l0, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
e:
	Fn22609(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
d:
	Fn22608(m, l0, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
c:
	Fn22479(m, l0, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return
b:
	Fn22530(m, l0, l1, l2, l3)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn22661(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, l, d, n, e, o, f, q, r, s, t, w, g, j i
	_, _ = n, r
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	n = base.B2i32(d < c)
	if d < c {
		goto b
	}
	e = l1
c:
	o = *I(p.Add(a, v(u(l1))+4))
	if d < c {
		goto d
	}
	f = d
e:
	Fn59103(m, k, e, f, l0+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn22662(m, l0+12, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < t {
		goto f
	}
	w = *I(p.Add(a, v(u(l0))+24))
	g = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(g)
	*I(p.Add(a, v(u(l0))+28)) = g
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
	return
b:
	e = l
	goto c
d:
	f = o
	goto e
a:
	return
f:
	j = 0
	*B(p.Add(a, v(u(l0))+35)) = b(j)
	*H(p.Add(a, v(u(l0))+24)) = h(j)
	goto g
}
func Fn22662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, k, l, n, o, q, r, d, s, e, t, w, f i
	var x j
	_ = r
	if l0 == l1 {
		f = l0
		goto a
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if g < 0 {
		goto b
	}
	if b < 0 {
		goto c
	}
	x = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = x
	c = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = h
	return l0
a:
	return f
b:
	q = *I(p.Add(a, u(l1)))
	r = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	d = l1
e:
	s = *I(p.Add(a, v(u(l1))+4))
	if b < 0 {
		goto f
	}
	e = b
g:
	t = Fn22664(m, l0, d, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	f = t
	goto a
c:
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	n = Fn22663(m, l0, k, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
h:
	return 0
d:
	d = q
	goto e
f:
	e = s
	goto g
}
func Fn22664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, d, g, e, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = f & 2147483647
	if u(b) <= u(l2) {
		e = *I(p.Add(a, v(u(l0))+4))
		Fn22675(m, l0, b+-1, l2-b+1, e, e, l2, l1)
		a = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		return l0
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	c = *I(p.Add(a, u(l0)))
	if l2 == 0 {
	} else {
		d = l2 << 1
		if d == 0 {
		} else {
			base.MemoryCopy(m, c, l1, d)
		}
	}
	g = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+l2<<1)), 0, 2))) = h(g)
	return l0
}
func Fn22721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, c, y, b, q, r, s, t, e, f, z, g, w, x i
	var A, B, C, h i
	var d, k, D j
	_ = y
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l != 0 {
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		n = l0 + 4
		o = n
		c = l
		for {
			k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			y = base.B2i32(v(k) < v(d))
			if v(k) < v(d) {
				b = o
			} else {
				b = c
			}
			if v(k) < v(d) {
				q = 4
			} else {
				q = 0
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4)))
			if r != 0 {
				o = b
				c = r
				continue
			}
			break
			break
		}
		s = 0
		if b == n {
			h = s
		} else {
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			if v(d) < v(D) {
				h = s
			} else {
				t = *I(p.Add(a, v(u(b))+4))
				if t != 0 {
					g = t
					for {
						w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if w != 0 {
							g = w
							continue
						}
						break
						break
					}
					x = g
				} else {
					e = b
					for {
						f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
						if e != z {
							e = f
							continue
						}
						break
						break
					}
					x = f
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = x
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				*I(p.Add(a, v(u(l0))+8)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9018(m, b, 24)
				a = m.M
				h = 1
			}
		}
		return h
	}
	return 0
}
func Fn22946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, k, e i
	var l, n, o j
	b = 0
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = n
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = l
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn23065(m, l0, 10)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		d = 0
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn22951(m, l0, k)
		a = m.M
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn22969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, h, k, l, n i
	var o, d, e j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if f != 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
		o = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))))
		if c&66560 != 0 {
			e = 1099511627776
		} else {
			g = *I(p.Add(a, v(u(l2))+32))
			if g == 1 {
				d = 1099511627776
			} else {
				d = 0
			}
			e = d
		}
		*J(p.Add(a, v(u(l0))+4)) = e | base.I64_extend_i32_u(i(u(c)>>17)&1)<<32 | o
		h = 1
		*B(p.Add(a, v(u(l0))+12)) = b(h)
		k = i(*B(p.Add(a, v(u(l2))+30)))
		if k&2 == 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
			n = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1493, 1))) = b(n)
		}
	}
	return
}
func Fn23182(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, j, l, n i
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17901768, 4)))
	c = *I(p.Add(a, k[14]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = h
	*I(p.Add(a, v(u(b))+16)) = c
	j = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(b))+20)) = j
	*I(p.Add(a, v(u(b))+12)) = g
	l = Fn23184(m, l0, 10, b+24, b+16, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	m.G0 = b + 32
	return l
}
func Fn23184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h i
	var k, l, n j
	_ = g
	b = 0
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = l
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = k
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn23195(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		g = Fn23192(m, l0)
		a = m.M
		h = m.ExcPending
		if h != 0 {
		} else {
			{
				m.ExcTag = u(f)
				m.ExcVals[0] = v(n)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn23215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, b, d, l, n, g, o, h, j, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1256, 4)))
	if e == 0 {
		goto b
	}
	f = e
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if c == 0 {
		goto d
	}
	b = c
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 228, 4)))
	if d == -1 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(d)>>3))), 0, 1))))
	if i(u(n)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	g = 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 1))))
	if o != g {
		k = g
		goto f
	}
a:
	h = *I(p.Add(a, v(u(b))+220))
	if h != 0 {
		b = h
		goto e
	}
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
	if j != 0 {
		f = j
		goto c
	}
b:
	k = 0
f:
	return k
}
func Fn23457(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, c, n, e, d, f, g, h, o, j i
	_ = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	l = base.B2i32(b < 0)
	if b < 0 {
		c = k
	} else {
		c = b
	}
	if c == 0 {
		j = b
	} else {
		n = *I(p.Add(a, v(u(l0))+8))
		if b < 0 {
			e = n
		} else {
			e = l0 + 8
		}
		d = e
		f = c << 2
		for {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			if g == 0 {
			} else {
				Fn9018(m, g, 8)
				a = m.M
			}
			h = f + -4
			if h != 0 {
				d = d + 4
				f = h
				continue
			}
			break
			break
		}
		o = *I(p.Add(a, v(u(l0))+4))
		j = o
	}
	if j < 0 {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	return
}
func Fn23528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, e, f, g, k, l, c i
	var n j
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = base.I32_wrap_i64(j(v(n)>>9)) & 1073741823
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + e
	f = 1
	if u(e) < 4 {
		c = f
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = d + 4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if g == 0 {
		c = f
		goto a
	}
	if u(i(u(e+-4)>>4)) < u(g) {
		c = f
		goto a
	}
	k = Fn23503(m, l1, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn23750(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, d, e, c, f, h, j, k, l, n i
	g = m.G0
	a = g - 16
	m.G0 = a
	d = l1
b:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = c
	if c == 0 {
		goto c
	}
	f = a + 4
	Fn23751(m, a+8, l0+24, f, f)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 1))))
	if j != 0 {
		d = e
		goto b
	}
	k = *I(p.Add(b, v(u(a))+4))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(b, u(a))) = l
	Fn52178(m, 1060, 0, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = a + 16
	return base.B2i32(c != 0)
a:
	return 0
}
func Fn24000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, g, h, j, k, l, e, n, o, q, f, r, s i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		goto a
	}
	c = l1 + 4
	b = d
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if h == 3 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 364, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(u(e)>>3))), 0, 1))))
	if i(u(n)>>(uint(e&7)%32))&1 == 0 {
		goto b
	}
	o = Fn10632(m, b, 1048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if o == 0 {
		goto b
	}
	return 1
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	return base.B2i32(s == 3)
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f != 0 {
		c = c + 4
		b = f
		goto c
	}
	goto a
d:
	return 0
}
func Fn24009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, d, c, j, k, l, n, o i
	Fn24066(m, l0, l2, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 436, 4)))
	b = Fn23976(m, l0, l1, f, 2075)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = h + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = d
	*I(p.Add(a, v(u(b))+340)) = d
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if j&1 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 152, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return b
	}
b:
	return 0
a:
	return b
c:
	Fn24071(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn24097(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, q, c, h, j, b, r, k, l, n, s, d, o i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
	} else {
		f = 0
		*I(p.Add(a, u(l0))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = f
		g = 18399584
		*I(p.Add(a, v(u(l0))+8)) = g
		*I(p.Add(a, v(u(l0))+4)) = g
		q = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+12)) = q
		c = e
		for {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 0
	j = 0
	*I(p.Add(a, v(u(l0))+40)) = j
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b == j {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = b
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
		Fn9018(m, b, r-b)
		a = m.M
	}
	k = *I(p.Add(a, u(l0)))
	if k == 0 {
	} else {
		l = 0
		*I(p.Add(a, u(l0))) = l
		*I(p.Add(a, v(u(l0))+24)) = l
		n = 18399584
		*I(p.Add(a, v(u(l0))+8)) = n
		*I(p.Add(a, v(u(l0))+4)) = n
		s = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+12)) = s
		d = k
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn9058(m, d)
			a = m.M
			if o != 0 {
				d = o
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn24187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, c, d i
	var k j
	e = m.G0
	if l3 == 0 {
		goto b
	}
	Fn24233(m, l0, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	c = l2 - l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 == l1 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, c)
a:
	*I(p.Add(a, v(u(l0))+4)) = d + c
b:
	return
c:
	g = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, h-b)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	return
}
func Fn24300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, e, d, l, n, o, q i
	var f, g j
	k = l2
	c = Fn12992(m, l0, l1)
	a = m.M
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	e = 1
	*I(p.Add(a, v(u(c))+136)) = e
	*B(p.Add(a, v(u(c))+132)) = b(e)
	d = 0
	*I(p.Add(a, v(u(c))+128)) = d
	*I(p.Add(a, v(u(c))+112)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(d)
	*H(p.Add(a, v(u(c))+208)) = h(d)
	*B(p.Add(a, v(u(c))+198)) = b(e)
	*I(p.Add(a, v(u(c))+180)) = d
	*B(p.Add(a, v(u(c))+170)) = b(d)
	*H(p.Add(a, v(u(c))+168)) = h(d)
	*I(p.Add(a, v(u(c))+164)) = l3
	*I(p.Add(a, v(u(c))+160)) = d
	*I(p.Add(a, u(c))) = 9978124
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = g
	*B(p.Add(a, v(u(c))+211)) = b(k)
	*I(p.Add(a, u(c))) = 9984188
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4))) = 0
	*J(p.Add(a, v(u(c))+236)) = 0
	l = 1
	*B(p.Add(a, v(u(c))+107)) = b(l)
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(c))+232)) = q
	return c
}
func Fn24302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, e, d, g, n, k i
	var l, f j
	a = Fn12992(m, l0, l1)
	c = m.M
	l = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = l
	e = 1
	*I(p.Add(c, v(u(a))+136)) = e
	*B(p.Add(c, v(u(a))+132)) = b(e)
	*I(p.Add(c, v(u(a))+128)) = e
	d = 0
	*I(p.Add(c, v(u(a))+112)) = d
	*I(p.Add(c, v(u(a))+120)) = l2
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*B(p.Add(c, v(u(a))+198)) = b(e)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l3
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = l
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 211, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 229, 8))) = f
	g = 1
	*B(p.Add(c, v(u(a))+228)) = b(g)
	*I(p.Add(c, v(u(a))+224)) = 2
	*I(p.Add(c, v(u(a))+44)) = 15060140
	*I(p.Add(c, u(a))) = 9992076
	*J(p.Add(c, base.MemoryEA(m, v(u(a+216)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+237)), 0, 8))) = f
	*I(p.Add(c, base.MemoryEA(m, v(u(a+244)), 0, 4))) = 0
	n = *I(p.Add(c, base.MemoryEA(m, 12, 15060140, 4)))
	if n&4096 != 0 {
		k = g
	} else {
		k = 3
	}
	*I(p.Add(c, v(u(a))+52)) = k
	return a
}
func Fn24303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, e, d, f, n, k i
	var l, g j
	a = Fn12992(m, l0, l1)
	c = m.M
	l = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = l
	e = 1
	*I(p.Add(c, v(u(a))+136)) = e
	*B(p.Add(c, v(u(a))+132)) = b(e)
	*I(p.Add(c, v(u(a))+128)) = e
	d = 0
	*I(p.Add(c, v(u(a))+112)) = d
	*I(p.Add(c, v(u(a))+120)) = l2
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 210, 1))) = b(d)
	*H(p.Add(c, v(u(a))+208)) = h(d)
	*B(p.Add(c, v(u(a))+198)) = b(e)
	*I(p.Add(c, v(u(a))+180)) = d
	*B(p.Add(c, v(u(a))+170)) = b(d)
	*H(p.Add(c, v(u(a))+168)) = h(d)
	*I(p.Add(c, v(u(a))+164)) = l3
	*I(p.Add(c, v(u(a))+160)) = d
	*I(p.Add(c, u(a))) = 9978124
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = l
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 229, 8))) = g
	f = 1
	*B(p.Add(c, v(u(a))+228)) = b(f)
	*J(p.Add(c, v(u(a))+220)) = 8589934592
	*J(p.Add(c, v(u(a))+212)) = g
	*B(p.Add(c, v(u(a))+211)) = b(f)
	*I(p.Add(c, v(u(a))+44)) = 15060140
	*I(p.Add(c, u(a))) = 9991216
	*J(p.Add(c, base.MemoryEA(m, v(u(a+237)), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a+244)), 0, 4))) = 0
	n = *I(p.Add(c, base.MemoryEA(m, 12, 15060140, 4)))
	if n&4096 != 0 {
		k = f
	} else {
		k = 3
	}
	*I(p.Add(c, v(u(a))+52)) = k
	return a
}
func Fn24319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, g, k j
	var t, l, d, w, x, e, y, n, o, f, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	t = 12
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	x = 256
	*H(p.Add(a, v(u(l0))+96)) = h(x)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	f = 0
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = f
	q = 10
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	*B(p.Add(a, v(u(l0))+104)) = b(f)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+80)) = q
	*I(p.Add(a, u(l0))) = 9803352
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, g, k j
	var t, l, d, w, x, e, y, n, o, f, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	t = 12
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	d = 0
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	x = 256
	*H(p.Add(a, v(u(l0))+96)) = h(x)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		n = e
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = g
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = k
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	f = 0
	*I(p.Add(a, v(u(l0))+128)) = f
	*I(p.Add(a, v(u(l0))+112)) = f
	q = 10
	*B(p.Add(a, v(u(l0))+98)) = b(q)
	*B(p.Add(a, v(u(l0))+104)) = b(f)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*I(p.Add(a, v(u(l0))+80)) = q
	*I(p.Add(a, u(l0))) = 9802568
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = k
	return l0
}
func Fn24327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, q, l, r, s, t, n, w, e i
	var o j
	c = Fn12992(m, l0, l1)
	a = m.M
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	f = 0
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = f
	*I(p.Add(a, u(c))) = 10062444
	g = 3
	*I(p.Add(a, v(u(c))+48)) = g
	*I(p.Add(a, v(u(c))+116)) = c + 120
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+44)) = h
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if q&4096 != 0 {
		l = d
	} else {
		l = g
	}
	*I(p.Add(a, v(u(c))+52)) = l
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(r)
	*I(p.Add(a, u(c))) = 10064004
	s = *I(p.Add(a, k[14]))
	t = i(*B(p.Add(a, v(u(c))+40)))
	if t != 1 {
	} else {
		n = 0
		*I(p.Add(a, v(u(c))+36)) = n
		*B(p.Add(a, v(u(c))+40)) = b(n)
		w = *I(p.Add(a, v(u(c))+24))
		Fn9058(m, w)
		a = m.M
	}
	e = 0
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+28)) = e
	*I(p.Add(a, v(u(c))+24)) = 9359917
	*I(p.Add(a, v(u(c))+32)) = s
	return c
}
func Fn25071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, k, e i
	var l, n, o j
	b = 0
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = n
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = l
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn25063(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		d = 0
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn25073(m, l0, k)
		a = m.M
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn25084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, n, o, q, c, e, r, s, t, w, x i
	var g, d j
	k = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	if u(l-f) < 144 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = f + 144
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = g
	*I(p.Add(a, u(c))) = 10820988
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = -1
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))) = b(e)
	*I(p.Add(a, v(u(c))+92)) = e
	r = 1
	*B(p.Add(a, v(u(c))+88)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = e
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+380)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	d = 0
	*J(p.Add(a, v(u(c))+28)) = d
	*I(p.Add(a, v(u(c))+24)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+64)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+100)) = d
	x = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(x)
	*I(p.Add(a, v(u(c))+110)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+113)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = l1
	*I(p.Add(a, v(u(c))+132)) = 0
	*I(p.Add(a, u(c))) = 10739572
c:
	return c
a:
	n = Fn52150(m, l0, 144)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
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
func Fn25207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	g = Fn9478(m, l1)
	a = m.M
	c = Fn52155(m, f, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	j = Fn9478(m, c)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17820912, 4)))
	l = i(*B(p.Add(a, v(u(l0))+216)))
	if l != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		n = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, n)
		a = m.M
	}
	e = 0
	*B(p.Add(a, v(u(l0))+216)) = b(e)
	*I(p.Add(a, v(u(l0))+212)) = e
	*I(p.Add(a, v(u(l0))+204)) = j
	*I(p.Add(a, v(u(l0))+200)) = c
	*I(p.Add(a, v(u(l0))+208)) = k
	return
}
func Fn25394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f, g, h, k, l i
	var n, o j
	d = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto a
	}
	n = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	c = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = f
b:
	*I(p.Add(a, v(u(l0))+4)) = b + 12
	return
a:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	return
}
func Fn25398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, A, n, C, e, D, o, E, b, F, c, h, j, k, l i
	var q, r, s, t, w, f, x, g, y i
	_, _ = A, D
	z = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA32(m, u(l0), 11, 12))))
	A = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	n = l0
d:
	C = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	D = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	o = l1
f:
	E = *I(p.Add(a, v(u(l1))+4))
	if e < 0 {
		goto g
	}
	b = e
h:
	F = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto i
	}
	c = d
j:
	if u(b) < u(c) {
		goto k
	}
	h = c
l:
	j = 0
	if h == j {
		f = j
		goto a
	}
	k = n
	l = o
	q = h
m:
	r = i(*B(p.Add(a, base.MemoryEA32(m, u(k), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA32(m, u(l), 0, 1))))
	if r != s {
		goto n
	}
	t = 1
	w = q + -1
	if w != 0 {
		k = k + t
		l = l + t
		q = w
		goto m
	}
	f = j
a:
	if f != 0 {
		g = f
		goto b
	}
	if c == b {
		g = 0
		goto b
	}
	if u(c) < u(b) {
		goto o
	}
	x = 1
p:
	g = x
b:
	y = 0
	return base.B2i32(y < g) - base.B2i32(g < y)
c:
	n = z
	goto d
e:
	o = C
	goto f
g:
	b = E
	goto h
i:
	c = F
	goto j
k:
	h = b
	goto l
n:
	f = r - s
	goto a
o:
	x = -1
	goto p
}
func Fn25480(m *base.Module, l0 int32) int32 {
	c := m.M
	var r, s, f, t, k, w, x, y, a, z, l, e, o, q, A, n i
	var d, g j
	r = m.G0
	s = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 228, 4)))
	f = *I(p.Add(c, base.MemoryEA(m, v(u(s)), 12, 4)))
	t = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(c, v(u(f))+4))
	if u(t-k) < 600 {
		goto a
	}
	*I(p.Add(c, v(u(f))+4)) = k + 600
	a = k
b:
	if a == 0 {
		goto c
	}
	z = *I(p.Add(c, v(u(l0))+228))
	l = *I(p.Add(c, base.MemoryEA(m, v(u(z)), 12, 4)))
	e = 0
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 8))) = d
	*I(p.Add(c, u(a))) = 10265196
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 72, 4))) = e
	*I(p.Add(c, v(u(a))+60)) = l
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 88, 4))) = e
	o = 14814388
	*I(p.Add(c, v(u(a))+64)) = o
	*I(p.Add(c, v(u(a))+80)) = o
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 92, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+9)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+36)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+44)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+50)), 0, 8))) = d
	q = a + 80
	*I(p.Add(c, v(u(a))+76)) = q
	*I(p.Add(c, v(u(a))+68)) = a + 64
	*I(p.Add(c, v(u(a))+84)) = q
	*J(p.Add(c, base.MemoryEA(m, v(u(a+100)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+108)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+114)), 0, 8))) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 292, 4))) = e
	*I(p.Add(c, v(u(a))+284)) = e
	*I(p.Add(c, v(u(a))+276)) = e
	*I(p.Add(c, v(u(a))+164)) = a + 160
	*I(p.Add(c, v(u(a))+160)) = e
	*J(p.Add(c, v(u(a))+152)) = d
	*I(p.Add(c, v(u(a))+148)) = a + 144
	*J(p.Add(c, v(u(a))+140)) = d
	*I(p.Add(c, v(u(a))+136)) = a + 132
	*J(p.Add(c, v(u(a))+128)) = d
	*I(p.Add(c, v(u(a))+124)) = l
	*J(p.Add(c, v(u(a))+168)) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+176)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+184)), 0, 8))) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a+192)), 0, 4))) = e
	*J(p.Add(c, v(u(a))+200)) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+208)), 0, 8))) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a+216)), 0, 4))) = e
	base.MemoryFill(m, a+224, i(0), i(44))
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 300, 8))) = g
	*I(p.Add(c, v(u(a))+296)) = a + 256
	*J(p.Add(c, base.MemoryEA(m, v(u(a+308)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+316)), 0, 8))) = g
	*J(p.Add(c, base.MemoryEA(m, v(u(a+322)), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 336, 4))) = a + 304
	*I(p.Add(c, v(u(a))+332)) = l
	base.MemoryFill(m, a+340, i(0), i(136))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 490, 8))) = 0
	A = 256
	*H(p.Add(c, v(u(a))+488)) = h(A)
	n = 0
	*I(p.Add(c, v(u(a))+484)) = n
	*B(p.Add(c, v(u(a))+480)) = b(n)
	*I(p.Add(c, v(u(a))+476)) = 1
	*I(p.Add(c, base.MemoryEA(m, v(u(a+498)), 0, 4))) = n
	base.MemoryFill(m, a+504, i(0), i(64))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 584, 8))) = 0
	*I(p.Add(c, v(u(a))+576)) = 0
	*I(p.Add(c, v(u(a))+572)) = e
	*I(p.Add(c, v(u(a))+568)) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+591)), 0, 8))) = 4294967296
	*I(p.Add(c, v(u(a))+236)) = l0
c:
	return a
a:
	w = Fn52150(m, f, 600)
	c = m.M
	x = m.ExcPending
	if x == 0 {
		a = w
		goto b
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn25920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, h, d, k, e, b, l, n, o, q, r, f i
	var s j
	_ = n
	c = 0
	g = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*J(p.Add(a, v(u(l0))+4)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, u(l0))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if d == c {
		goto a
	}
	k = *I(p.Add(a, v(u(l2))+4))
	e = d << 2
	b = k
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = Fn25243(m, l, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = e + -4
	if f != 0 {
		e = f
		b = b + 4
		goto b
	}
a:
	return
c:
	q = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
d:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	return
}
func Fn25937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, n, o, d, q, r, b, c, s, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 2 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 672, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	b = 0
	c = q
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if r != s {
		goto d
	}
	return b
a:
	return -1
b:
	return 0
d:
	e = b + 1
	if d != e {
		b = e
		c = c + 4
		goto c
	}
	goto a
	goto a
}
func Fn26057(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, f, d, g, h, k, l, n i
	var o, q j
	_ = l
	e = m.G0
	b = e - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, v(u(l0))+8))
	d = 40
	base.MemoryCopy(m, b+8, f+c*d+-40, d)
	*I(p.Add(a, v(u(l0))+12)) = c + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	Fn25976(m, g, h<<1, o, q)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26055(m, l0+20, b+8)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn26787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, k, e i
	var l, n, o j
	b = 0
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = n
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = l
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn26794(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		d = 0
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn26795(m, l0, k)
		a = m.M
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn26810(m *base.Module) {
	a := m.M
	var c, d, e, f i
	_ = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17906740, 8))) = 0
	*J(p.Add(a, k[17])) = 2199023256064
	d = 18399584
	*I(p.Add(a, k[18])) = d
	*I(p.Add(a, k[19])) = d
	*I(p.Add(a, base.MemoryEA(m, 0, 17906752, 4))) = 4192
	*I(p.Add(a, k[20])) = c
	*B(p.Add(a, k[21])) = b(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 17906756, 4))) = c
	e = Fn9255(m, 15104, c, 1024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn27185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, k, d, f, g, l, n, o, h, q, e i
	var r, s j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	if c == 0 {
		e = b
		goto a
	}
	k = *I(p.Add(a, v(u(b))+4))
	d = k
	f = c << 2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l != 4 {
		goto b
	}
	n = Fn27184(m, l0, l1, l2, l3, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n == 0 {
		goto b
	}
	return 1
a:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	s = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(e))+136)) = r | s
	return 0
e:
	q = *I(p.Add(a, v(u(l0))+4))
	e = q
	goto a
b:
	h = f + -4
	if h != 0 {
		d = d + 4
		f = h
		goto c
	}
	goto e
d:
	return 0
}
func Fn27190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, k, d, f, g, l, n, o, h, q, e i
	var r, s j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	if c == 0 {
		e = b
		goto a
	}
	k = *I(p.Add(a, v(u(b))+84))
	d = k
	f = c << 2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l != 1 {
		goto b
	}
	n = Fn27189(m, l0, l1, l2, l3, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n == 0 {
		goto b
	}
	return 1
a:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	s = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(e))+136)) = r | s
	return 0
e:
	q = *I(p.Add(a, v(u(l0))+4))
	e = q
	goto a
b:
	h = f + -4
	if h != 0 {
		d = d + 4
		f = h
		goto c
	}
	goto e
d:
	return 0
}
func Fn27203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, c, G, J, x, K, L, y, g, N, z, A, j, C, s, t i
	var d, f, w, D, O, P, Q, E, R, T, U, e, l, n, o, q i
	var r, V, W, X i
	_ = W
	F = m.G0
	c = F - 48
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn28781(m, l1, G, J, c+44, c+43)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if x == 0 {
		goto e
	}
	L = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	g = L + y
	N = *I(p.Add(a, v(u(l0))+4))
	z = N - y
	A = 3
	if u(z) < u(A) {
		goto f
	}
	j = A
g:
	C = 3
	if g == 0 {
		goto c
	}
	if u(C) < u(j) {
		goto h
	}
	s = j
i:
	if s == 0 {
		o = c
		q = g
		r = c
		goto a
	}
	t = c + 31
	d = c
	f = g
	w = c
j:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if D < 32 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	if O != 1 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
	e = d + 1
k:
	if 2 < t-e {
		goto l
	}
	l = w
m:
	n = f + 1
	if u(t) <= u(e) {
		o = e
		q = n
		r = l
		goto a
	}
	if u(n) < u(g+s) {
		d = e
		f = n
		w = l
		goto j
	}
	o = e
	q = n
	r = l
a:
	if u(g+j) <= u(q) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 3026478
c:
	W = Fn7951(m, l2, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
e:
	m.G0 = c + 48
	return x
b:
	return 0
f:
	j = z
	goto g
h:
	s = C
	goto i
d:
	if t-d < 4 {
		o = d
		q = f
		r = w
		goto a
	}
	P = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(P)
	Q = i(*B(p.Add(a, u(f))))
	E = 4
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(Q)>>(uint(E)%32)))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(R)
	T = i(*B(p.Add(a, u(f))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T&15+i(k[22]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(U)
	e = d + E
	goto k
l:
	l = e
	goto m
n:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(V)
	goto c
}
func Fn27354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, k, e i
	var l, n, o j
	b = 0
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = n
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = l
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn27364(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		d = 0
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn27367(m, l0, k)
		a = m.M
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn27366(m *base.Module) {
	a := m.M
	var r, d, f, c, g, s, t, w, h, j, x, y, l, n, o, z i
	var e, q, A i
	_ = y
	r = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	if d == r {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		if f == 0 {
		} else {
			c = f
			for {
				g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
				if -1 < s {
				} else {
					t = *I(p.Add(a, v(u(c))+8))
					w = *I(p.Add(a, v(u(c))+16))
					Fn9018(m, t, w&2147483647)
					a = m.M
				}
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
		h = *I(p.Add(a, u(d)))
		j = 0
		*I(p.Add(a, u(d))) = j
		if h == j {
		} else {
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, d, 44)
		a = m.M
		x = 0
		*I(p.Add(a, k[23])) = x
	}
	y = 17906884
	l = *I(p.Add(a, base.MemoryEA(m, 17906884, 0, 4)))
	if l == 0 {
	} else {
		n = 0
		*I(p.Add(a, k[24])) = n
		*I(p.Add(a, base.MemoryEA(m, 17906884, 24, 4))) = n
		o = 18399584
		*I(p.Add(a, k[25])) = o
		*I(p.Add(a, k[26])) = o
		z = *I(p.Add(a, k[27]))
		*I(p.Add(a, k[28])) = z
		e = l
		for {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			Fn9058(m, e)
			a = m.M
			if q != 0 {
				e = q
				continue
			}
			break
			break
		}
	}
	A = 0
	*B(p.Add(a, k[29])) = b(A)
	return
}
func Fn27382(m *base.Module) {
	a := m.M
	var c, d, e, f i
	_ = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17906904, 8))) = 0
	*J(p.Add(a, k[28])) = 2199023256064
	d = 18399584
	*I(p.Add(a, k[25])) = d
	*I(p.Add(a, k[26])) = d
	*I(p.Add(a, base.MemoryEA(m, 0, 17906916, 4))) = 4192
	*I(p.Add(a, k[24])) = c
	*B(p.Add(a, k[30])) = b(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 17906920, 4))) = c
	e = Fn9255(m, 15276, c, 1024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn27604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, k, f, e, g, b, l, n, o, q, r, s, t, h, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == d {
		c = d
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		c = d
		goto a
	}
	e = 1
	g = f
	b = 4
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+b+-4)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i, i) i)(m, l3, l1, l2, g, n, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		c = e
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t+b)), 0, 4)))
	if h != 0 {
		e = e + 1
		g = h
		b = b + 4
		goto b
	}
	c = 0
a:
	return c
c:
	return 0
}
func Fn28078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, k, l, f, c, g, n, o, h i
	var q, r j
	b = 0
	for {
		d = l0 + b
		q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
		*J(p.Add(a, u(d))) = q + r
		e = b + 8
		if e != 392 {
			b = e
			continue
		}
		break
		break
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 392, 4)))
	*I(p.Add(a, v(u(l0))+392)) = k + l
	f = 396
	c = 0
	for {
		g = l0 + f + c
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f+c)), 0, 4)))
		*I(p.Add(a, u(g))) = n + o
		h = c + 4
		if h != 640 {
			c = h
			continue
		}
		break
		break
	}
	return
}
func Fn28083(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, j, b, k, l i
	e = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(f-d) < 16 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
b:
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10830616
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1752, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l
c:
	return b
a:
	g = Fn52150(m, c, 16)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto b
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn28202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, g, d, h, j, b, k, l, n, o, q, r, c, s i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1828, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f+g<<2)), 0, 4)))
	if l4 != 0 {
		goto c
	}
	Fn28829(m, d, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
c:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 1))))
	if j != 1 {
		goto d
	}
	b = *I(p.Add(a, u(l4)))
	if b != 0 {
		goto e
	}
	c = 0
b:
	Fn28828(m, d, l2, l3, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
d:
	q = Fn28850(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn28272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, k, c, g, l, n, h, j i
	b = 0
b:
	d = 0
	e = 1
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8+b<<3+d<<2)), 0, 4)))
	if f == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = k
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == 0 {
		goto a
	}
	Fn28334(m, g, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	n = *I(p.Add(a, u(c)))
	c = n
	goto d
f:
	return
g:
	j = b + 1
	if j != 3 {
		b = j
		goto b
	}
	goto f
a:
	h = 1
	if e&h != 0 {
		d = h
		e = 0
		goto c
	}
	goto g
e:
	return
}
func Fn28334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, q, r, d, e, c, g, f, s, h, t, l, n, w, x i
	var y, z i
	var A, B j
	o = m.G0
	b = o - 16
	m.G0 = b
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	if A|B != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	d = 3010
	e = 0
	c = -40
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[31]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[32]))), 0, 4)))
	if d < f {
		goto a
	}
	if g+f <= d {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	h = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	n = t
d:
	w = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = y
	*I(p.Add(a, v(u(b))+4)) = x
	*I(p.Add(a, u(b))) = w
	Fn25222(m, l1, 1, 3010, n, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
b:
	m.G0 = b + 16
	return
f:
	n = 433701
	goto d
a:
	l = c + 4
	if l != 0 {
		e = g + e
		c = l
		goto c
	}
	goto f
e:
	return
}
func Fn28418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, j, k, d, l, n, o, q, r, s, c, t, w, x i
	var y, e i
	_, _ = h, q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = Fn13846(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn14698(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 572, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 468, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, c, 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
b:
	return
a:
	return
}
func Fn28431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, g, b, h, j, e, k i
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+4)) = g
	b = Fn28432(m, c+4, d, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = j
	*I(p.Add(a, v(u(b))+4)) = l0
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = b
	*I(p.Add(a, u(l0))) = b
	k = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = k + 1
	m.G0 = c + 16
	return
}
func Fn28605(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, f, g, h, j, d, k, l i
	if l0 == 0 {
	} else {
		e = l0 + 8
		b = 0
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(e+b<<3)), 0, 4)))
			if c == 0 {
			} else {
				f = 0
				g = c
				for {
					h = f + -1
					j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
					if j != 0 {
						f = h
						g = j
						continue
					}
					break
					break
				}
				if h == 0 {
				} else {
					d = c
					for {
						k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
						Fn9058(m, d)
						a = m.M
						if k != 0 {
							d = k
							continue
						}
						break
						break
					}
				}
			}
			l = b + 1
			if l != 6 {
				b = l
				continue
			}
			break
			break
		}
		base.MemoryFill(m, e, i(0), i(48))
	}
	return
}
func Fn28608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, j, k, d, l, e, f, n, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	h = Fn28741(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h == 1 {
		c = 1
		goto a
	}
	k = *I(p.Add(a, v(u(b))+12))
	d = Fn28609(m, l0, l1, l2, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	if d != -1 {
		goto c
	}
	e = 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if f == 0 {
		c = e
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n == 0 {
		c = e
		goto a
	}
c:
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn28661(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, j, k, l, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, u(l0)))
	f = i(*B(p.Add(a, v(u(l0))+4)))
	if f != 1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if d == 0 {
		goto a
	}
	g = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0+32, c, l0+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g != 1 {
		goto b
	}
	e = 2
d:
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 16010
	e = 1
	goto d
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	k = m.T0[j].(func(*base.Module, i, i) i)(m, l0+32, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = k
		goto b
	}
c:
	return 0
}
func Fn28709(m *base.Module) {
	a := m.M
	var c, d, e, f i
	_ = e
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18366724, 8))) = 0
	*J(p.Add(a, k[33])) = 2199023256064
	d = 18399584
	*I(p.Add(a, k[34])) = d
	*I(p.Add(a, k[35])) = d
	*I(p.Add(a, base.MemoryEA(m, 0, 18366736, 4))) = 4192
	*I(p.Add(a, k[36])) = c
	*B(p.Add(a, k[37])) = b(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 18366740, 4))) = c
	e = Fn9255(m, 16043, c, 1024)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn28757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, d, h, j, k, e, l, n, o, q, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 84, 4)))
	c = g - l3
	d = c + l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(d) < u(h) {
		goto a
	}
	j = Fn28750(m, l0, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		f = 1
		goto c
	}
a:
	e = 0
	if c == e {
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	base.MemoryFill(m, l, i(0), c)
d:
	if l2 == 0 {
		goto e
	}
	n = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, n+c, l1, l2)
e:
	o = *I(p.Add(a, u(l0)))
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+d)), 0, 1))) = b(q)
	*I(p.Add(a, v(u(l0))+8)) = l4
	*I(p.Add(a, v(u(l0))+4)) = d
	f = e
c:
	return f
b:
	return 0
}
func Fn28854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, c, j, f, b, h, g, k, l, n i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == e {
		b = d
		goto a
	}
	c = d
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == l1 {
		b = c
		goto a
	}
	f = c + 4
	if f != e {
		c = f
		goto d
	}
	b = f
a:
	if b == e {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = l2
	if h != 0 {
		g = h
		goto b
	}
c:
	return
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	goto c
e:
	if l2 == 0 {
		goto c
	}
	g = l2
	goto b
f:
	return
}
func Fn28867(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, c, h, k, l, n, o, d, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == f {
		goto a
	}
	g = f
b:
	b = g + -4
	*I(p.Add(a, v(u(l0))+8)) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = 0
	*I(p.Add(a, u(b))) = h
	if c == h {
		d = b
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	d = o
c:
	if e != d {
		g = d
		goto b
	}
a:
	j = *I(p.Add(a, u(l0)))
	if j == 0 {
		goto e
	}
	Fn9058(m, j)
	a = m.M
e:
	return l0
d:
	return 0
}
func Fn28980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8964, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	Fn52178(m, l2, 0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn29450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18367432))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18367432)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367424, 8))) = 4417820128217923584
	Fn8949(m, 18367432)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18367424
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn29473(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn29474(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 88
	goto c
d:
	return
b:
	return
}
func Fn29511(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e i
	var f, c j
	d = 0
	for {
		a = l0 + d
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		c = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+53)), 0, 8))) = c
		e = d + 64
		if e != 128 {
			d = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn29583(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, e, c, g, l, h i
	var d, k j
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	e = f
	for {
		c = l0 + e
		g = 56
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = d
		k = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = d
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(l)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = k
		h = e + g
		if h != 112 {
			e = h
			continue
		}
		break
		break
	}
	return l0
}
func Fn29587(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 int32) {
	a := m.M
	var q, b, c, r, e, j, s, t i
	var k, f, l, w, g, x, n, o, y d
	q = m.G0
	b = q - 32
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = base.F64_sub(l4, l3)
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(l2, l3)
	c = b + 8
	k = d(0)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_lt(f, k) == 0 {
		g = f
		goto a
	}
	l = base.F64_neg(f)
	*D(p.Add(a, v(u(c))+8)) = l
	w = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_neg(w)
	g = l
a:
	if base.F64_eq(g, d(0)) != 0 {
		n = k
		goto b
	}
	x = *D(p.Add(a, u(c)))
	n = base.F64_div(base.F64_mul(x, d(1e+06)), g)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	o = *D(p.Add(a, v(u(b))+8))
	if base.F64_ge(o, d(0)) == 0 {
		goto c
	}
	y = *D(p.Add(a, v(u(b))+16))
	if base.F64_le(o, y) != 0 {
		goto d
	}
c:
	r = m.G0
	e = r - 48
	m.G0 = e
	j = Fn29583(m, l0)
	a = m.M
	base.MemoryFill(m, e+8, i(0), i(40))
	s = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 152, 2))) = h(s)
	base.MemoryCopy(m, j+154, e+6, i(42))
	m.G0 = e + 48
e:
	m.G0 = b + 32
	return
d:
	Fn29597(m, l0, l1, b+8, l5)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto e
	}
	return
}
func Fn29591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, h, e, l, K, n, f, L, c, N, O, o, q i
	var g, r, P, Q, R, S, T, U j
	var s, t, w, x, y, V, z, A, C, E, W, F, G, H, X, Y d
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k
	h = k
	for {
		e = l0 + h
		l = 56
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(e+l)), 0, 8))) = g
		r = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = r
		*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = g
		K = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 1))) = b(K)
		*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = r
		n = h + l
		if n != 112 {
			h = n
			continue
		}
		break
		break
	}
	*I(p.Add(a, u(l0))) = 1
	f = l0 + 8
	L = m.G0
	c = L - 32
	m.G0 = c
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.F64_add(base.F64_mul(s, s), base.F64_mul(t, t))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(c))+16)) = base.F64_add(base.F64_mul(w, w), base.F64_mul(x, x))
	y = d(1)
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 8)))
	z = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(V, d(1e+06))))
	A = base.F64_add(z, z)
	if base.F64_gt(A, y) != 0 {
		C = y
	} else {
		C = A
	}
	*D(p.Add(a, v(u(c))+8)) = C
	E = d(1)
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	F = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(W, d(1e+06))))
	G = base.F64_add(F, F)
	if base.F64_gt(G, E) != 0 {
		H = E
	} else {
		H = G
	}
	*D(p.Add(a, u(c))) = H
	N = Fn29617(m, c+24, c+16, c+8, c)
	a = m.M
	if N == 0 {
		Fn29619(m, l2, f, l3, l4)
		a = m.M
	} else {
		Fn29618(m, l2, f, l3, l4)
		a = m.M
	}
	X = *D(p.Add(a, v(u(l2))+40))
	if base.F64_lt(base.F64_abs(X), d(0.001)) == 0 {
	} else {
		Y = *D(p.Add(a, v(u(l2))+64))
		if base.F64_lt(base.F64_abs(Y), d(0.001)) == 0 {
		} else {
			Fn29620(m, f, l3)
			a = m.M
			Fn29620(m, f, l4)
			a = m.M
		}
	}
	m.G0 = c + 32
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(O)
	P = *J(p.Add(a, v(u(l2))+32))
	*J(p.Add(a, v(u(l0))+40)) = P
	o = 48
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = R
	S = *J(p.Add(a, v(u(l2))+56))
	*J(p.Add(a, v(u(l0))+64)) = S
	q = 72
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 8))) = T
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = U
	return
}
func Fn29624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn29625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn29626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, u(l1)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn29627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, u(l1)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn29850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18367512))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18367512)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367504, 8))) = 4417820128217923584
	Fn8949(m, 18367512)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18367504
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn29960(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn29961(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 88
	goto c
d:
	return
b:
	return
}
func Fn29881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var e, c, a i
	var f, g, h, j, k, l d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(b, v(u(a))+24)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(b, v(u(a))+16)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(b, v(u(a))+8)) = j
	Fn29885(m, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	l = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l6)), 0, 8))) = l
	m.G0 = a + c
	return
}
func Fn29995(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e i
	var f, c j
	d = 0
	for {
		a = l0 + d
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		c = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+53)), 0, 8))) = c
		e = d + 64
		if e != 128 {
			d = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn30059(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, e, c, g, l, h i
	var d, k j
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	e = f
	for {
		c = l0 + e
		g = 56
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = d
		k = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = d
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(l)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = k
		h = e + g
		if h != 112 {
			e = h
			continue
		}
		break
		break
	}
	return l0
}
func Fn30068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, h, c, l, y, n, e, z, o, q, r, s, f, A, t, w i
	var g, x, C, E, F, G, H, K j
	var L, N, O, P, Q, R d
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = k
	h = k
	for {
		c = l0 + h
		l = 56
		g = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = g
		x = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = x
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = g
		y = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(y)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = g
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = x
		n = h + l
		if n != 112 {
			h = n
			continue
		}
		break
		break
	}
	*I(p.Add(a, u(l0))) = 1
	e = l0 + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	switch z {
	case 0:
		L = *D(p.Add(a, u(l2)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = L
		f = l2 + 8
	case 1:
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		N = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = N
		f = o + 16
	case 2:
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		O = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = O
		f = q + 16
	case 3:
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
		P = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
		f = r + 16
	default:
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
		Q = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = Q
		f = s + 16
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = R
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(A)
	C = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l0))+40)) = C
	t = 48
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = E
	w = 56
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = F
	G = *J(p.Add(a, v(u(l2))+40))
	*J(p.Add(a, v(u(l0))+64)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = K
	return
}
func Fn30285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, f, g, h, x, y, d, z, A, e, k i
	var C, D, l, n i
	var E, F, G, o j
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 4 {
		l = -1
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.I64_rotl(E, j(32))
	f = 8
	n = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = G
	g = 24
	h = c + g
	x = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(x)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = z + -48
c:
	k = e + 24
	if k == A {
		goto d
	}
	C = Fn30287(m, c+f, l0, k, e, d+8)
	a = m.M
	if C != 0 {
		e = e + -24
		goto c
	}
d:
	D = Fn30288(m, d+8)
	a = m.M
	m.G0 = d + 32
	l = D
b:
	m.G0 = c + 32
	return l
a:
	return 0
}
func Fn30297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, f, g, h, x, y, d, z, A, e, k i
	var C, D, l, n i
	var E, F, G, o j
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 4 {
		l = -1
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.I64_rotl(E, j(32))
	f = 8
	n = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = G
	g = 24
	h = c + g
	x = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(x)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = z + -48
c:
	k = e + 24
	if k == A {
		goto d
	}
	C = Fn30299(m, c+f, l0, k, e, d+8)
	a = m.M
	if C != 0 {
		e = e + -24
		goto c
	}
d:
	D = Fn30288(m, d+8)
	a = m.M
	m.G0 = d + 32
	l = D
b:
	m.G0 = c + 32
	return l
a:
	return 0
}
func Fn30801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18367664))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18367664)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367656, 8))) = 4417820128217923584
	Fn8949(m, 18367664)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18367656
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn30829(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn30830(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 104
	goto c
d:
	return
b:
	return
}
func Fn30876(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e i
	var f, c j
	d = 0
	for {
		a = l0 + d
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		c = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+53)), 0, 8))) = c
		e = d + 64
		if e != 128 {
			d = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn30941(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 int32) {
	a := m.M
	var q, b, c, r, e, s, j, t, w i
	var k, f, l, x, g, y, n, o, z d
	q = m.G0
	b = q - 32
	m.G0 = b
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = base.F64_sub(l4, l3)
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(l2, l3)
	c = b + 8
	k = d(0)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_lt(f, k) == 0 {
		g = f
		goto a
	}
	l = base.F64_neg(f)
	*D(p.Add(a, v(u(c))+8)) = l
	x = *D(p.Add(a, u(c)))
	*D(p.Add(a, u(c))) = base.F64_neg(x)
	g = l
a:
	if base.F64_eq(g, d(0)) != 0 {
		n = k
		goto b
	}
	y = *D(p.Add(a, u(c)))
	n = base.F64_div(base.F64_mul(y, d(1e+06)), g)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	o = *D(p.Add(a, v(u(b))+8))
	if base.F64_ge(o, d(0)) == 0 {
		goto c
	}
	z = *D(p.Add(a, v(u(b))+16))
	if base.F64_le(o, z) != 0 {
		goto d
	}
c:
	r = m.G0
	e = r - 224
	m.G0 = e
	s = Fn30940(m, e+56)
	a = m.M
	base.MemoryFill(m, e+16, i(0), i(40))
	j = Fn30939(m, l0, s)
	a = m.M
	t = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 168, 2))) = h(t)
	base.MemoryCopy(m, j+170, e+14, i(42))
	m.G0 = e + 224
e:
	m.G0 = b + 32
	return
d:
	Fn30945(m, l0, l1, b+8, l5)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto e
	}
	return
}
func Fn30956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn30957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn30958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, u(l1)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn30959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, w, h, j, x, c, y, k, l, n, o, z, e, A i
	var q, f i
	var B, g, r, C, E, F, G d
	s = m.G0
	b = s - 16
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, u(b))) = g
	w = *I(p.Add(a, u(l1)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	if base.F64_lt(g, r) == 0 {
		l = 0
		if base.F64_gt(g, r) == l {
			f = l
		} else {
			n = b + 8
			o = 0
			z = m.G0
			e = z - 16
			m.G0 = e
			F = *D(p.Add(a, u(b)))
			G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
			if base.F64_lt(F, G) == o {
				q = o
			} else {
				A = Fn29441(m, n, b, e+15)
				a = m.M
				q = A ^ 1
			}
			m.G0 = e + 16
			f = q
		}
	} else {
		h = b + 8
		j = 0
		x = m.G0
		c = x - 16
		m.G0 = c
		C = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		E = *D(p.Add(a, u(b)))
		if base.F64_lt(C, E) == j {
			k = j
		} else {
			y = Fn29441(m, b, h, c+15)
			a = m.M
			k = y ^ 1
		}
		m.G0 = c + 16
		f = k
	}
	m.G0 = b + 16
	return f
}
func Fn31454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, c, g i
	var d, h j
	e = m.G0
	a = e - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 36, 1))))
	if f != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+40)) = l2
	d = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = a + 44
	h = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = h
	*J(p.Add(b, v(u(a))+28)) = d
	*J(p.Add(b, v(u(a))+8)) = d
	Fn31455(m, l2+40, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = a + 48
	return
b:
	return
}
func Fn32112(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, e, x, y, g, d, h, z, c, k, A, B, l, f i
	var C, D, n, o, E, F, q, r, G, H, s, K, L i
	var N, O, P, Q j
	_, _ = K, L
	t = m.G0
	b = t - 32
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = w
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == x {
		goto a
	}
	y = m.G0
	g = 64
	d = y - g
	m.G0 = d
	h = d + 32
	Fn31799(m, h, e)
	a = m.M
	Fn31798(m, d, e)
	a = m.M
	z = Fn31800(m, h, d)
	a = m.M
	m.G0 = d + g
	c = *I(p.Add(a, u(l0)))
	if z == 0 {
		goto b
	}
	k = c + 44
	*I(p.Add(a, u(l0))) = k
	e = k
	goto c
a:
	m.G0 = b + 32
	return
b:
	A = *I(p.Add(a, v(u(l0))+4))
	if c == A {
		goto a
	}
	B = m.G0
	l = 32
	f = B - l
	m.G0 = f
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	n = Fn31807(m, f+4, C, D)
	a = m.M
	o = 16
	E = *I(p.Add(a, v(u(c))+28))
	F = *I(p.Add(a, v(u(c))+32))
	q = Fn31807(m, f+o, E, F)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	r = 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = G
	P = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = P
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = H
	m.G0 = f + l
	s = 8
	Q = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = Q
	K = Fn32115(m, l0+16, b+s)
	a = m.M
	L = Fn32115(m, l0+28, b+20)
	a = m.M
	goto a
	goto b
}
func Fn32744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, f, g, h, x, y, d, z, A, e, k i
	var C, D, l, n i
	var E, F, G, o j
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 4 {
		l = -1
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.I64_rotl(E, j(32))
	f = 8
	n = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = G
	g = 24
	h = c + g
	x = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(x)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = z + -48
c:
	k = e + 24
	if k == A {
		goto d
	}
	C = Fn30299(m, c+f, l0, k, e, d+8)
	a = m.M
	if C != 0 {
		e = e + -24
		goto c
	}
d:
	D = Fn30288(m, d+8)
	a = m.M
	m.G0 = d + 32
	l = D
b:
	m.G0 = c + 32
	return l
a:
	return 0
}
func Fn32838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18367776))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18367776)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18367768, 8))) = 4417820128217923584
	Fn8949(m, 18367776)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18367768
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn32884(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn32885(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 104
	goto c
d:
	return
b:
	return
}
func Fn32926(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e i
	var f, c j
	d = 0
	for {
		a = l0 + d
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 0
		f = -1
		*J(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 8))) = f
		*J(p.Add(b, base.MemoryEA(m, v(u(a+12)), 0, 8))) = f
		*I(p.Add(b, base.MemoryEA(m, v(u(a+20)), 0, 4))) = -1
		c = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+40)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8))) = c
		*J(p.Add(b, base.MemoryEA(m, v(u(a+53)), 0, 8))) = c
		e = d + 64
		if e != 128 {
			d = e
			continue
		}
		break
		break
	}
	return l0
}
func Fn32991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, k, c, o, y, q, e, z, r, s, t, w, f, A i
	var g, h, x, C, E, F, G, H, K j
	var L, N, O, P, Q, R d
	l = 0
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = g
	*J(p.Add(a, v(u(l0))+16)) = g
	*I(p.Add(a, u(l0))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = g
	*J(p.Add(a, v(u(l0))+40)) = g
	n = 10841392
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l0))+32)) = n
	k = l
	for {
		c = l0 + k
		h = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = h
		x = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = x
		o = 56
		*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = h
		y = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 1))) = b(y)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = h
		*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = x
		q = k + o
		if q != 112 {
			k = q
			continue
		}
		break
		break
	}
	*I(p.Add(a, u(l0))) = 1
	e = l0 + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	switch z {
	case 0:
		L = *D(p.Add(a, u(l2)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = L
		f = l2 + 8
	case 1:
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		N = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = N
		f = r + 16
	case 2:
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
		O = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = O
		f = s + 16
	case 3:
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
		P = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = P
		f = t + 16
	default:
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
		Q = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = Q
		f = w + 16
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = R
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(A)
	C = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l0))+56)) = C
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = F
	G = *J(p.Add(a, v(u(l2))+40))
	*J(p.Add(a, v(u(l0))+80)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = K
	return
}
func Fn33396(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, c, g i
	var d, h j
	e = m.G0
	a = e - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l1
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 36, 1))))
	if f != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+40)) = l2
	d = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = a + 44
	h = *J(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = h
	*J(p.Add(b, v(u(a))+28)) = d
	*J(p.Add(b, v(u(a))+8)) = d
	Fn33397(m, l2+40, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = a + 48
	return
b:
	return
}
func Fn33801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, q, r, s, t, e, w, x, f, h, y, z, k i
	var g, A j
	var C d
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if u(q) < 4 {
		k = 0
		goto b
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = g
	*I(p.Add(a, v(u(c))+8)) = 10841392
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = C
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, u(c))) = base.I64_rotl(A, j(32))
	s = 0
	t = m.G0
	e = t - 32
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 1))) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = g
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+4))
	f = w + -48
c:
	h = f + 24
	if h == x {
		goto d
	}
	y = Fn33804(m, l2, c+8, h, f, e+8)
	a = m.M
	if y != 0 {
		f = f + -24
		goto c
	}
d:
	z = Fn33805(m, e+8)
	a = m.M
	m.G0 = e + 32
	k = base.B2i32(0 < z)
b:
	m.G0 = c + 32
	return k
a:
	return 0
}
func Fn33802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, e, f, o, g, c i
	var h j
	var q, r, s, t, k, l d
	n = m.G0
	b = n - 32
	m.G0 = b
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = h
	*J(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(b))+8)) = 10841392
	e = 8
	f = b + e
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(c))) = r
	Fn29842(m, c+e, c)
	a = m.M
	s = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = s
	t = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = t
	m.G0 = c + g
	k = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = k
	l = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(l1))+32)) = l
	*D(p.Add(a, v(u(l1))+16)) = k
	*D(p.Add(a, v(u(l1))+8)) = l
	m.G0 = b + 32
	return
}
func Fn34062(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, e, x, y, g, d, h, z, c, k, A, B, l, f i
	var C, D, n, o, E, F, q, r, G, H, s, K, L i
	var N, O, P, Q j
	_, _ = K, L
	t = m.G0
	b = t - 32
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = w
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == x {
		goto a
	}
	y = m.G0
	g = 64
	d = y - g
	m.G0 = d
	h = d + 32
	Fn33713(m, h, e)
	a = m.M
	Fn33712(m, d, e)
	a = m.M
	z = Fn33714(m, h, d)
	a = m.M
	m.G0 = d + g
	c = *I(p.Add(a, u(l0)))
	if z == 0 {
		goto b
	}
	k = c + 44
	*I(p.Add(a, u(l0))) = k
	e = k
	goto c
a:
	m.G0 = b + 32
	return
b:
	A = *I(p.Add(a, v(u(l0))+4))
	if c == A {
		goto a
	}
	B = m.G0
	l = 32
	f = B - l
	m.G0 = f
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	n = Fn33718(m, f+4, C, D)
	a = m.M
	o = 16
	E = *I(p.Add(a, v(u(c))+28))
	F = *I(p.Add(a, v(u(c))+32))
	q = Fn33718(m, f+o, E, F)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	r = 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = G
	P = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = P
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = H
	m.G0 = f + l
	s = 8
	Q = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = Q
	K = Fn34065(m, l0+16, b+s)
	a = m.M
	L = Fn34065(m, l0+28, b+20)
	a = m.M
	goto a
	goto b
}
func Fn34259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, e, f, o, g, c i
	var h j
	var q, r, s, t, k, l d
	n = m.G0
	b = n - 32
	m.G0 = b
	h = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = h
	*J(p.Add(a, v(u(b))+16)) = h
	*I(p.Add(a, v(u(b))+8)) = 10841392
	e = 8
	f = b + e
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, u(c))) = r
	Fn29842(m, c+e, c)
	a = m.M
	s = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = s
	t = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = t
	m.G0 = c + g
	k = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = k
	l = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(l1))+16)) = l
	*D(p.Add(a, v(u(l1))+8)) = k
	*D(p.Add(a, u(l1))) = l
	m.G0 = b + 32
	return
}
func Fn35316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, b i
	var B, C, E, F d
	c = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(B, C) != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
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
	F = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if base.F64_gt(E, F) != 0 {
		b = c
		goto b
	}
	z = Fn36061(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
b:
	return b
a:
	return 0
}
func Fn36722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, c, e, h, f, k, l i
	var n j
	g = m.G0
	b = g - 16
	m.G0 = b
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = n | 2199023255552
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	d = -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if c != 0 {
		e = 0
	} else {
		e = d
	}
	*I(p.Add(a, v(u(b))+8)) = e
	if c == 0 {
		f = d
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
		f = h
	}
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = f
	k = Fn37009(m, l0, b+8, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return k
}
func Fn37058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, ae, b, af, c, q, ag, r, ah, s, t, ai, e, aj, f, w d
	var ak, x, al, y, z, am, g, an, h, A, ao, B, ap, C, E, aq d
	var k, ar, l, F, as, G, at, H d
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ j
	var K, L, N, O, P, Q, R, S, T, n, aK, U, V, W, X, Y i
	var aL, aM, aN, Z, aa, ab, ac, ad, aO i
	o = d(0)
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = au | 2199023255552
	K = *I(p.Add(a, v(u(l1))+8))
	if K == 0 {
		b = o
		goto c
	}
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	b = ae
c:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = av | 2199023255552
	L = *I(p.Add(a, v(u(l0))+8))
	if L == 0 {
		c = o
		goto d
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	c = af
d:
	if base.F64_ne(b, c) != 0 {
		goto e
	}
	aw = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aw | 2199023255552
	q = d(0)
	N = *I(p.Add(a, v(u(l1))+8))
	if N == 0 {
		r = q
		goto f
	}
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	r = ag
f:
	ax = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ax | 2199023255552
	O = *I(p.Add(a, v(u(l0))+8))
	if O == 0 {
		s = q
		goto g
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	s = ah
g:
	P = base.F64_lt(r, s)
h:
	t = d(0)
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l2))+16)) = ay | 2199023255552
	Q = *I(p.Add(a, v(u(l2))+8))
	if Q == 0 {
		e = t
		goto i
	}
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	e = ai
i:
	az = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = az | 2199023255552
	R = *I(p.Add(a, v(u(l1))+8))
	if R == 0 {
		f = t
		goto j
	}
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	f = aj
j:
	if base.F64_ne(e, f) != 0 {
		goto k
	}
	aA = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = aA | 2199023255552
	w = d(0)
	S = *I(p.Add(a, v(u(l2))+8))
	if S == 0 {
		x = w
		goto l
	}
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	x = ak
l:
	aB = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aB | 2199023255552
	T = *I(p.Add(a, v(u(l1))+8))
	if T == 0 {
		y = w
		goto m
	}
	al = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	y = al
m:
	n = base.F64_lt(x, y)
n:
	if P != 0 {
		goto o
	}
	if n == 0 {
		goto a
	}
	Fn37046(m, l1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	z = d(0)
	aC = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aC | 2199023255552
	U = *I(p.Add(a, v(u(l1))+8))
	if U == 0 {
		g = z
		goto p
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	g = am
p:
	aD = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = aD | 2199023255552
	V = *I(p.Add(a, v(u(l0))+8))
	if V == 0 {
		h = z
		goto q
	}
	an = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	h = an
q:
	if base.F64_ne(g, h) != 0 {
		goto r
	}
	aE = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aE | 2199023255552
	A = d(0)
	W = *I(p.Add(a, v(u(l1))+8))
	if W == 0 {
		B = A
		goto s
	}
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	B = ao
s:
	aF = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = aF | 2199023255552
	X = *I(p.Add(a, v(u(l0))+8))
	if X == 0 {
		C = A
		goto t
	}
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	C = ap
t:
	Y = base.F64_lt(B, C)
u:
	if Y == 0 {
		goto a
	}
	Fn37046(m, l0, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	return
e:
	P = base.F64_lt(b, c)
	goto h
k:
	n = base.F64_lt(e, f)
	goto n
a:
	return
o:
	if n == 0 {
		goto v
	}
	Fn37046(m, l0, l2)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		return
	}
b:
	return
r:
	Y = base.F64_lt(g, h)
	goto u
v:
	Fn37046(m, l0, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	E = d(0)
	aG = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = aG | 2199023255552
	Z = *I(p.Add(a, v(u(l2))+8))
	if Z == 0 {
		k = E
		goto w
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	k = aq
w:
	aH = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aH | 2199023255552
	aa = *I(p.Add(a, v(u(l1))+8))
	if aa == 0 {
		l = E
		goto x
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	l = ar
x:
	if base.F64_ne(k, l) != 0 {
		goto y
	}
	aI = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l2))+16)) = aI | 2199023255552
	F = d(0)
	ab = *I(p.Add(a, v(u(l2))+8))
	if ab == 0 {
		G = F
		goto z
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	G = as
z:
	aJ = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aJ | 2199023255552
	ac = *I(p.Add(a, v(u(l1))+8))
	if ac == 0 {
		H = F
		goto A
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	H = at
A:
	ad = base.F64_lt(G, H)
B:
	if ad == 0 {
		goto a
	}
	Fn37046(m, l1, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
y:
	ad = base.F64_lt(k, l)
	goto B
}
func Fn37848(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, d, a, e, f, h, j, k i
	_ = k
	g = m.G0
	d = g - 16
	m.G0 = d
	a = 0
b:
	if a == 9 {
		goto a
	}
	e = l0 + a
	f = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1+a)), 0, 1))))
	if f == 0 {
		goto c
	}
	Fn37950(m, f)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))) = b(f)
	a = a + 1
	goto b
a:
	m.G0 = d + 16
	return l0
c:
	j = 42
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 15, 1))) = b(j)
	k = Fn37965(m, e, l0+9-e, d+15)
	c = m.M
	goto a
d:
	return 0
}
func Fn37966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, U, A, C, f, g, V, D, E, h, j, W, F, G i
	var k, l, X, H, I, n, o, Y, J, K, q, r, Z, L, N, s i
	var t, aa, O, P, w, x, ab, Q, R, y, z, ac, S, T, b i
	c = 0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e == 84 {
		U = 255
		C = base.B2i32(d&U == 84) | base.B2i32(u((d+-48)&U) < 10)
	} else {
		if e != 70 {
			A = 255
			C = base.B2i32(u((e+-58)&A) < 246) | base.B2i32(d&A == e&A)
		} else {
			C = base.B2i32(d&255 == 70)
		}
	}
	if C == 0 {
		b = c
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
		if g == 84 {
			V = 255
			E = base.B2i32(f&V == 84) | base.B2i32(u((f+-48)&V) < 10)
		} else {
			if g != 70 {
				D = 255
				E = base.B2i32(u((g+-58)&D) < 246) | base.B2i32(f&D == g&D)
			} else {
				E = base.B2i32(f&255 == 70)
			}
		}
		if E == 0 {
			b = c
		} else {
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
			if j == 84 {
				W = 255
				G = base.B2i32(h&W == 84) | base.B2i32(u((h+-48)&W) < 10)
			} else {
				if j != 70 {
					F = 255
					G = base.B2i32(u((j+-58)&F) < 246) | base.B2i32(h&F == j&F)
				} else {
					G = base.B2i32(h&255 == 70)
				}
			}
			if G == 0 {
				b = c
			} else {
				k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
				l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
				if l == 84 {
					X = 255
					I = base.B2i32(k&X == 84) | base.B2i32(u((k+-48)&X) < 10)
				} else {
					if l != 70 {
						H = 255
						I = base.B2i32(u((l+-58)&H) < 246) | base.B2i32(k&H == l&H)
					} else {
						I = base.B2i32(k&255 == 70)
					}
				}
				if I == 0 {
					b = c
				} else {
					n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
					o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
					if o == 84 {
						Y = 255
						K = base.B2i32(n&Y == 84) | base.B2i32(u((n+-48)&Y) < 10)
					} else {
						if o != 70 {
							J = 255
							K = base.B2i32(u((o+-58)&J) < 246) | base.B2i32(n&J == o&J)
						} else {
							K = base.B2i32(n&255 == 70)
						}
					}
					if K == 0 {
						b = c
					} else {
						q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
						r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
						if r == 84 {
							Z = 255
							N = base.B2i32(q&Z == 84) | base.B2i32(u((q+-48)&Z) < 10)
						} else {
							if r != 70 {
								L = 255
								N = base.B2i32(u((r+-58)&L) < 246) | base.B2i32(q&L == r&L)
							} else {
								N = base.B2i32(q&255 == 70)
							}
						}
						if N == 0 {
							b = c
						} else {
							s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
							t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
							if t == 84 {
								aa = 255
								P = base.B2i32(s&aa == 84) | base.B2i32(u((s+-48)&aa) < 10)
							} else {
								if t != 70 {
									O = 255
									P = base.B2i32(u((t+-58)&O) < 246) | base.B2i32(s&O == t&O)
								} else {
									P = base.B2i32(s&255 == 70)
								}
							}
							if P == 0 {
								b = c
							} else {
								w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))))
								x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
								if x == 84 {
									ab = 255
									R = base.B2i32(w&ab == 84) | base.B2i32(u((w+-48)&ab) < 10)
								} else {
									if x != 70 {
										Q = 255
										R = base.B2i32(u((x+-58)&Q) < 246) | base.B2i32(w&Q == x&Q)
									} else {
										R = base.B2i32(w&255 == 70)
									}
								}
								if R == 0 {
									b = c
								} else {
									y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
									z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
									if z == 84 {
										ac = 255
										T = base.B2i32(y&ac == 84) | base.B2i32(u((y+-48)&ac) < 10)
									} else {
										if z != 70 {
											S = 255
											T = base.B2i32(u((z+-58)&S) < 246) | base.B2i32(y&S == z&S)
										} else {
											T = base.B2i32(y&255 == 70)
										}
									}
									b = T
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn38209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, x, h, j, y, b, z, A, k, l, n, B, o i
	var q, C, r, E, s i
	var F, G, H, J, t, w d
	f = 0
	g = 120
	c = l0 + g
	e = l1 + g
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(F, G)), d(50)) == f {
		h = f
		goto b
	}
	x = Fn29690(m, c, e)
	a = m.M
	h = x
b:
	if h == 0 {
		goto a
	}
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = J
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	k = A
c:
	m.G0 = b + 16
	if k == 0 {
		goto a
	}
	l = -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(n) {
		o = l
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10889172, 4)))
	o = B
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(q) {
		r = l
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10889172, 4)))
	r = C
e:
	return base.B2i32(o < r)
a:
	t = *D(p.Add(a, v(u(c))+16))
	w = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(t, w)), d(50)) == 0 {
		goto f
	}
	E = Fn29607(m, c, e)
	a = m.M
	s = E
g:
	return s
f:
	s = base.F64_lt(t, w)
	goto g
}
func Fn38511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, x, h, y, j, b, k, z, l, n, A, o, q i
	var B, r, C, s i
	var E, F, t, w d
	f = 0
	g = 120
	c = l0 + g
	e = l1 + g
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(E, F)), d(50)) == f {
		h = f
		goto b
	}
	x = Fn29690(m, c, e)
	a = m.M
	h = x
b:
	if h == 0 {
		goto a
	}
	y = m.G0
	j = 32
	b = y - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	z = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if z == 0 {
		goto a
	}
	l = -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(n) {
		o = l
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10889172, 4)))
	o = A
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(q) {
		r = l
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10889172, 4)))
	r = B
d:
	return base.B2i32(o < r)
a:
	t = *D(p.Add(a, v(u(c))+16))
	w = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(t, w)), d(50)) == 0 {
		goto e
	}
	C = Fn29607(m, c, e)
	a = m.M
	s = C
f:
	return s
e:
	s = base.F64_lt(t, w)
	goto f
}
func Fn38789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, x, h, j, y, b, z, A, k, l, n, B, o i
	var q, C, r, E, s i
	var F, G, H, J, t, w d
	f = 0
	g = 120
	c = l0 + g
	e = l1 + g
	F = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(F, G)), d(50)) == f {
		h = f
		goto b
	}
	x = Fn29690(m, c, e)
	a = m.M
	h = x
b:
	if h == 0 {
		goto a
	}
	j = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = J
	z = Fn29370(m, b+8, b)
	a = m.M
	if z == j {
		k = j
		goto c
	}
	A = Fn29652(m, l0, l1)
	a = m.M
	k = A
c:
	m.G0 = b + 16
	if k == 0 {
		goto a
	}
	l = -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(n) {
		o = l
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10889172, 4)))
	o = B
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(q) {
		r = l
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10889172, 4)))
	r = C
e:
	return base.B2i32(o < r)
a:
	t = *D(p.Add(a, v(u(c))+16))
	w = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(t, w)), d(50)) == 0 {
		goto f
	}
	E = Fn29607(m, c, e)
	a = m.M
	s = E
g:
	return s
f:
	s = base.F64_lt(t, w)
	goto g
}
func Fn39032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, e, x, h, y, j, b, k, z, l, n, A, o, q i
	var B, r, C, s i
	var E, F, t, w d
	f = 0
	g = 120
	c = l0 + g
	e = l1 + g
	E = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(E, F)), d(50)) == f {
		h = f
		goto b
	}
	x = Fn29690(m, c, e)
	a = m.M
	h = x
b:
	if h == 0 {
		goto a
	}
	y = m.G0
	j = 32
	b = y - j
	m.G0 = b
	k = b + 16
	Fn29877(m, l0, k)
	a = m.M
	Fn29877(m, l1, b)
	a = m.M
	z = Fn29840(m, k, b)
	a = m.M
	m.G0 = b + j
	if z == 0 {
		goto a
	}
	l = -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(n) {
		o = l
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 10889172, 4)))
	o = A
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 5 < u(q) {
		r = l
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10889172, 4)))
	r = B
d:
	return base.B2i32(o < r)
a:
	t = *D(p.Add(a, v(u(c))+16))
	w = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(base.F64_abs(base.F64_sub(t, w)), d(50)) == 0 {
		goto e
	}
	C = Fn29607(m, c, e)
	a = m.M
	s = C
f:
	return s
e:
	s = base.F64_lt(t, w)
	goto f
}
func Fn39637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18368096))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18368096)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368088, 8))) = 4417820128217923584
	Fn8949(m, 18368096)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18368088
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn29960(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn29961(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 88
	goto c
d:
	return
b:
	return
}
func Fn40266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, f, g, h, x, y, d, z, A, e, k i
	var C, D, l, n i
	var E, F, G, o j
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < 4 {
		l = -1
		goto b
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.I64_rotl(E, j(32))
	f = 8
	n = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = G
	g = 24
	h = c + g
	x = 0
	y = m.G0
	d = y - 32
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(x)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = z + -48
c:
	k = e + 24
	if k == A {
		goto d
	}
	C = Fn30299(m, c+f, l0, k, e, d+8)
	a = m.M
	if C != 0 {
		e = e + -24
		goto c
	}
d:
	D = Fn30288(m, d+8)
	a = m.M
	m.G0 = d + 32
	l = D
b:
	m.G0 = c + 32
	return l
a:
	return 0
}
func Fn40339(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var o, q, r, s, t, c, e, g, w, h i
	var b, x, y, j, z, A, k, f, l, n d
	Fn40338(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = d(0)
	c = 0
	e = s
	g = 1
b:
	if e != 0 {
		goto c
	}
	return b
a:
	return d(0)
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = w + c
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	j = base.F64_sub(x, y)
	z = *D(p.Add(a, v(u(l0))+8))
	A = *D(p.Add(a, v(u(h))+8))
	k = base.F64_sub(z, A)
	f = base.F64_sqrt(base.F64_add(base.F64_mul(j, j), base.F64_add(base.F64_mul(k, k), d(0))))
	if base.F64_lt(f, b) != 0 {
		goto d
	}
	l = b
e:
	if g&1 != 0 {
		goto f
	}
	n = l
g:
	b = n
	c = c + 24
	e = e + -1
	g = 0
	goto b
d:
	l = f
	goto e
f:
	n = f
	goto g
}
func Fn40488(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var l, b, e, f, g, n, h, c i
	var o, q, r, s, t, w, x, y, j, k d
	l = m.G0
	b = l - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = q
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	*I(p.Add(a, u(b))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = r
	s = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = s
	n = m.G0
	h = 16
	c = n - h
	m.G0 = c
	Fn37549(m, c, l0, b, b+24)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	m.G0 = c + h
	j = base.F64_sub(x, y)
	k = base.F64_sub(t, w)
	m.G0 = b + 48
	return base.F64_add(base.F64_mul(j, j), base.F64_add(base.F64_mul(k, k), d(0)))
}
func Fn40509(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, c, n, g, h, e, d, o, q, r, s, t, w i
	var k, x j
	_, _ = q, t
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = f
	*J(p.Add(a, u(l0))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(f)
	*I(p.Add(a, v(u(c))+8)) = l0
	Fn29804(m, l0, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+4))
	h = 48
	e = h
	d = g
c:
	if e != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = g + h
	s = 1
	*B(p.Add(a, v(u(c))+12)) = b(s)
	t = Fn29806(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 16
	return l0
b:
	o = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = Fn29806(m, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	k = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = k
	*J(p.Add(a, v(u(d))+8)) = k
	*I(p.Add(a, u(d))) = 10841320
	e = e + -24
	d = d + 24
	goto c
}
func Fn40551(m *base.Module, l0 int32, l1 int32) int32 {
	l := m.M
	var a, b, e, f, g, c, d, h, j, k i
	a = *I(p.Add(l, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = base.I32_div_u_s(l0, a)
	e = l0 - b*a
	if e != 0 {
		f = *I(p.Add(l, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if u(e) < u(f) {
			c = l0 - f
			d = base.I32_div_u_s(c, a)
			h = c - d*a
			if h != 0 {
				if u(c) < u(a) {
					k = h
				} else {
					k = i(u(d+2)>>1) * a
				}
				return k
			}
			j = 1
			return i(u(d+j)>>(uint(j)%32)) * a
		}
		g = 1
		return i(u(b+g)>>(uint(g)%32)) * a
	}
	return i(u(b)>>1) * a
}
func Fn40588(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18368224))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18368224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368216, 8))) = 4417820128217923584
	Fn8949(m, 18368224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18368216
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn29473(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn29474(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 88
	goto c
d:
	return
b:
	return
}
func Fn40741(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var n, e, c, f, g, h, j, k, o, l, b i
	var q, r, s, t, w, x, y, z, A, B, C d
	n = m.G0
	e = 48
	c = n - e
	m.G0 = c
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = f
	*I(p.Add(a, u(c))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = r
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = t
	j = 24
	k = c + j
	o = m.G0
	l = 80
	b = o - l
	m.G0 = b
	w = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = w
	x = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, v(u(b))+40)) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = A
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = B
	Fn40731(m, b+56, b+e, b+40, b+32, b+j, b+16, b+8, l2)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	m.G0 = b + l
	m.G0 = c + 48
	return C
}
func Fn40804(m *base.Module, l0 int32, l1 int32) int32 {
	l := m.M
	var a, b, e, f, g, c, d, h, j, k i
	a = *I(p.Add(l, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = base.I32_div_u_s(l0, a)
	e = l0 - b*a
	if e != 0 {
		f = *I(p.Add(l, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if u(e) < u(f) {
			c = l0 - f
			d = base.I32_div_u_s(c, a)
			h = c - d*a
			if h != 0 {
				if u(c) < u(a) {
					k = h
				} else {
					k = i(u(d+2)>>1) * a
				}
				return k
			}
			j = 1
			return i(u(d+j)>>(uint(j)%32)) * a
		}
		g = 1
		return i(u(b+g)>>(uint(g)%32)) * a
	}
	return i(u(b)>>1) * a
}
func Fn40835(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18368240))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18368240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368232, 8))) = 4417820128217923584
	Fn8949(m, 18368240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18368232
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn29960(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn29961(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 88
	goto c
d:
	return
b:
	return
}
func Fn41355(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, j, k, l, n, d, e, o, f, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	c = h
c:
	if c == g {
		goto d
	}
	j = base.AtomicLoad32_8u(m, i(0), i(18368304))
	if j&1 != 0 {
		goto a
	}
	k = Fn8947(m, 18368304)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18368296, 8))) = 4417820128217923584
	Fn8949(m, 18368304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	d = c + 24
	e = 18368296
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	Fn32884(m, b+12, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = d
	Fn32885(m, b+8, e)
	a = m.M
	m.G0 = b + f
	c = c + 104
	goto c
d:
	return
b:
	return
}
func Fn42197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, K, L, N, r, s, O, P, Q, R, e, S, t, w, T, U d
	var V, W, f, X, Y, C, Z, aa, ab, ac, I, J, ad, c, ae, x d
	var y, af, ag, ah, ai, g, aj, z, A, ak, al, am, an, h, ao d
	var ap, aq, k, E, ar, as, l, F, at, n, au, o, G, av, aw, q i
	var H, ax i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 1))))
	if ap != 1 {
		I = b
	} else {
		aq = m.G0
		k = aq - 16
		m.G0 = k
		E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
		if 1072243195 < u(E) {
			if u(E) < 2146435072 {
				ar = Fn11984(m, b, k)
				a = m.M
				r = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
				s = *D(p.Add(a, u(k)))
				switch ar & 3 {
				default:
					O = Fn11985(m, s, r, 1)
					a = m.M
					e = O
				case 1:
					P = Fn11982(m, s, r)
					a = m.M
					e = P
				case 2:
					Q = Fn11985(m, s, r, 1)
					a = m.M
					e = base.F64_neg(Q)
				case 3:
					R = Fn11982(m, s, r)
					a = m.M
					e = base.F64_neg(R)
				}
			} else {
				e = base.F64_sub(b, b)
			}
		} else {
			if u(E) < 1045430272 {
				e = b
			} else {
				N = Fn11985(m, b, d(0), 0)
				a = m.M
				e = N
			}
		}
		m.G0 = k + 16
		as = m.G0
		l = as - 16
		m.G0 = l
		F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
		if 1072243195 < u(F) {
			if u(F) < 2146435072 {
				at = Fn11984(m, b, l)
				a = m.M
				t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
				w = *D(p.Add(a, u(l)))
				switch at & 3 {
				default:
					T = Fn11982(m, w, t)
					a = m.M
					f = T
				case 1:
					U = Fn11985(m, w, t, 1)
					a = m.M
					f = base.F64_neg(U)
				case 2:
					V = Fn11982(m, w, t)
					a = m.M
					f = base.F64_neg(V)
				case 3:
					W = Fn11985(m, w, t, 1)
					a = m.M
					f = W
				}
			} else {
				f = base.F64_sub(b, b)
			}
		} else {
			if u(F) < 1044816030 {
				f = d(1)
			} else {
				S = Fn11982(m, b, d(0))
				a = m.M
				f = S
			}
		}
		m.G0 = l + 16
		n = l0 + 336
		X = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
		Y = *D(p.Add(a, u(l3)))
		C = base.F64_mul(e, e)
		Z = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
		aa = *D(p.Add(a, v(u(n))+24))
		ab = *D(p.Add(a, v(u(n))+16))
		ac = *D(p.Add(a, v(u(n))+8))
		I = base.F64_sub(base.F64_mul(X, Y), base.F64_mul(base.F64_mul(e, f), base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, Z), aa)), ab)), ac)))
	}
	J = base.F64_sub(K, I)
	ad = *D(p.Add(a, v(u(l0))+312))
	c = base.F64_mul(L, ad)
	au = m.G0
	o = au - 16
	m.G0 = o
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(G) {
		if u(G) < 2146435072 {
			av = Fn11984(m, c, o)
			a = m.M
			x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			y = *D(p.Add(a, u(o)))
			switch av & 3 {
			default:
				af = Fn11985(m, y, x, 1)
				a = m.M
				g = af
			case 1:
				ag = Fn11982(m, y, x)
				a = m.M
				g = ag
			case 2:
				ah = Fn11985(m, y, x, 1)
				a = m.M
				g = base.F64_neg(ah)
			case 3:
				ai = Fn11982(m, y, x)
				a = m.M
				g = base.F64_neg(ai)
			}
		} else {
			g = base.F64_sub(c, c)
		}
	} else {
		if u(G) < 1045430272 {
			g = c
		} else {
			ae = Fn11985(m, c, d(0), 0)
			a = m.M
			g = ae
		}
	}
	m.G0 = o + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(J, g)
	aw = m.G0
	q = aw - 16
	m.G0 = q
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(H) {
		if u(H) < 2146435072 {
			ax = Fn11984(m, c, q)
			a = m.M
			z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			A = *D(p.Add(a, u(q)))
			switch ax & 3 {
			default:
				ak = Fn11982(m, A, z)
				a = m.M
				h = ak
			case 1:
				al = Fn11985(m, A, z, 1)
				a = m.M
				h = base.F64_neg(al)
			case 2:
				am = Fn11982(m, A, z)
				a = m.M
				h = base.F64_neg(am)
			case 3:
				an = Fn11985(m, A, z, 1)
				a = m.M
				h = an
			}
		} else {
			h = base.F64_sub(c, c)
		}
	} else {
		if u(H) < 1044816030 {
			h = d(1)
		} else {
			aj = Fn11982(m, c, d(0))
			a = m.M
			h = aj
		}
	}
	m.G0 = q + 16
	ao = *D(p.Add(a, v(u(l0))+320))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(ao, base.F64_mul(J, h))
	return
}
func Fn42328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, H, I, b, J, r, s, K, L, N, O, e, P, t, w, Q d
	var R, S, T, c, U, V, x, y, W, X, Y, Z, f, G, aa, h d
	var ab, z, A, ac, ad, ae, af, g d
	var ag, l, B, ah, ai, n, C, aj, ak, o, E, al, am, q, F, an i
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	I = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	b = base.F64_mul(H, I)
	ag = m.G0
	l = ag - 16
	m.G0 = l
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(B) {
		if u(B) < 2146435072 {
			ah = Fn11984(m, b, l)
			a = m.M
			r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			s = *D(p.Add(a, u(l)))
			switch ah & 3 {
			default:
				K = Fn11982(m, s, r)
				a = m.M
				e = K
			case 1:
				L = Fn11985(m, s, r, 1)
				a = m.M
				e = base.F64_neg(L)
			case 2:
				N = Fn11982(m, s, r)
				a = m.M
				e = base.F64_neg(N)
			case 3:
				O = Fn11985(m, s, r, 1)
				a = m.M
				e = O
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(B) < 1044816030 {
			e = d(1)
		} else {
			J = Fn11982(m, b, d(0))
			a = m.M
			e = J
		}
	}
	m.G0 = l + 16
	ai = m.G0
	n = ai - 16
	m.G0 = n
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(C) {
		if u(C) < 2146435072 {
			aj = Fn11984(m, k, n)
			a = m.M
			t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			w = *D(p.Add(a, u(n)))
			switch aj & 3 {
			default:
				Q = Fn11982(m, w, t)
				a = m.M
				c = Q
			case 1:
				R = Fn11985(m, w, t, 1)
				a = m.M
				c = base.F64_neg(R)
			case 2:
				S = Fn11982(m, w, t)
				a = m.M
				c = base.F64_neg(S)
			case 3:
				T = Fn11985(m, w, t, 1)
				a = m.M
				c = T
			}
		} else {
			c = base.F64_sub(k, k)
		}
	} else {
		if u(C) < 1044816030 {
			c = d(1)
		} else {
			P = Fn11982(m, k, d(0))
			a = m.M
			c = P
		}
	}
	m.G0 = n + 16
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	ak = m.G0
	o = ak - 16
	m.G0 = o
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(E) {
		if u(E) < 2146435072 {
			al = Fn11984(m, b, o)
			a = m.M
			x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			y = *D(p.Add(a, u(o)))
			switch al & 3 {
			default:
				W = Fn11985(m, y, x, 1)
				a = m.M
				f = W
			case 1:
				X = Fn11982(m, y, x)
				a = m.M
				f = X
			case 2:
				Y = Fn11985(m, y, x, 1)
				a = m.M
				f = base.F64_neg(Y)
			case 3:
				Z = Fn11982(m, y, x)
				a = m.M
				f = base.F64_neg(Z)
			}
		} else {
			f = base.F64_sub(b, b)
		}
	} else {
		if u(E) < 1045430272 {
			f = b
		} else {
			V = Fn11985(m, b, d(0), 0)
			a = m.M
			f = V
		}
	}
	m.G0 = o + 16
	G = base.F64_sqrt(base.F64_div(d(2), base.F64_add(base.F64_mul(c, e), d(1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(f, base.F64_mul(c, base.F64_mul(U, G)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	h = *D(p.Add(a, u(l3)))
	am = m.G0
	q = am - 16
	m.G0 = q
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(F) {
		if u(F) < 2146435072 {
			an = Fn11984(m, h, q)
			a = m.M
			z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			A = *D(p.Add(a, u(q)))
			switch an & 3 {
			default:
				ac = Fn11985(m, A, z, 1)
				a = m.M
				g = ac
			case 1:
				ad = Fn11982(m, A, z)
				a = m.M
				g = ad
			case 2:
				ae = Fn11985(m, A, z, 1)
				a = m.M
				g = base.F64_neg(ae)
			case 3:
				af = Fn11982(m, A, z)
				a = m.M
				g = base.F64_neg(af)
			}
		} else {
			g = base.F64_sub(h, h)
		}
	} else {
		if u(F) < 1045430272 {
			g = h
		} else {
			ab = Fn11985(m, h, d(0), 0)
			a = m.M
			g = ab
		}
	}
	m.G0 = q + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(g, base.F64_mul(aa, G))
	return
}
func Fn42523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, k, l, n, c, f, o i
	var q, r, s, b, t, w, x, y, e, z d
	g = base.AtomicLoad32_8u(m, i(0), i(18375152))
	if g&1 != 0 {
		goto b
	}
	h = Fn8947(m, 18375152)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if h == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375144, 8))) = 4605249457297304856
	Fn8949(m, 18375152)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, 0, 18375144, 8)))
	b = base.F64_add(base.F64_mul(r, d(0.4)), s)
	n = m.G0
	c = n - 16
	m.G0 = c
	f = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(f) {
		goto d
	}
	if u(f) < 1044381696 {
		e = b
		goto a
	}
	t = Fn11988(m, b, d(0), 0)
	a = m.M
	e = t
a:
	m.G0 = c + 16
	z = Fn9283(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(z, d(1.25))
	return
c:
	return
d:
	if !(u(f) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	o = Fn11984(m, b, c)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	y = Fn11988(m, w, x, o&1)
	a = m.M
	e = y
	goto a
}
func Fn43019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, f, d, e i
	c = Fn36638(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(f)
	*I(p.Add(a, v(u(c))+172)) = f
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10981648
	d = c + 160
	e = 0
	Fn35209(m, d)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(e)
	*I(p.Add(a, v(u(d))+12)) = e
	*I(p.Add(a, v(u(d))+4)) = e
	*I(p.Add(a, u(d))) = c + 180
	*I(p.Add(a, v(u(d))+8)) = e
	return c
}
func Fn43553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, k, l, n i
	var o, q j
	d = m.G0
	b = Fn9012(m, 20)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	*I(p.Add(a, u(b))) = l1
	c = b + 8
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if f < 0 {
		goto b
	}
	o = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = g
	return b
a:
	return 0
b:
	h = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, c, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return b
	}
	n = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, b, 20)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
	goto a
}
func Fn43948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, b, h, j, k, l, d, n, o, q, r, s i
	_ = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	c = m.T0[f].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = c
	if b == 0 {
		d = c
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+16))
	d = l
b:
	if d != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10
	return 1
a:
	return 0
c:
	o = Fn7951(m, l0+20, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn43945(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
}
func Fn44061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, e, o, c, f, q, g, h, j, d, l, r, b i
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8412, 1))))
	if n != 1 {
		goto b
	}
	e = 0
	o = *I(p.Add(a, v(u(l0))+v(k[40])))
	c = *I(p.Add(a, v(u(l0))+v(k[41])))
	if c < e {
		goto c
	}
	f = c
d:
	if u(f) <= u(l1) {
		b = e
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+v(k[42])))
	if c < 0 {
		goto e
	}
	g = l0 + 8272
f:
	l = g
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l+l1<<2)), 0, 4)))
	b = r
a:
	return b
b:
	h = 0
	j = *I(p.Add(a, v(u(l0))+v(k[38])))
	d = *I(p.Add(a, v(u(l0))+v(k[39])))
	if j == d {
		b = h
		goto a
	}
	if u((j-d)>>2) <= u(l1) {
		b = h
		goto a
	}
	l = d
	goto g
c:
	f = o
	goto d
e:
	g = q
	goto f
}
func Fn44087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, e, c, h, k, l, f, n, o, q, r, s, t, w, x i
	var d i
	var y j
	g = m.G0
	b = g - 16
	m.G0 = b
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = y
	e = 1
	c = l0 + 112
	h = *I(p.Add(a, v(u(l0))+96))
	k = Fn44033(m, c, l1, h+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	f = 8
	n = Fn44031(m, c, l1, b+f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = e
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+92))
	r = *I(p.Add(a, v(u(l0))+96))
	s = Fn44031(m, c, l1, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = e
		goto b
	}
	w = Fn44032(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn44120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, c, f, D, g, q, d, r, E, l, s, n, F, G, K i
	var L, N, O i
	var P, Q, e, t, w, x, o, y, z j
	_, _ = A, N
	A = 0
	C = m.G0
	c = C - 128
	m.G0 = c
	P = *J(p.Add(a, base.MemoryEA(m, 0, 1019362, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 8))) = P
	Q = *J(p.Add(a, k[43]))
	*J(p.Add(a, u(c))) = Q
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	f = c | 14
	D = m.G0
	g = D - 16
	m.G0 = g
	if -1 < e {
	} else {
	}
	q = Fn65655(m, g+15, e)
	a = m.M
	d = f + q
	if q&1 != 0 {
		r = d + -1
		t = 10
		w = base.I64_div_u_s(e, t)
		E = base.I32_wrap_i64(e-w*t) | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(E)
		l = r
		x = w
	} else {
		l = d
		x = e
	}
	if u(l) <= u(f) {
	} else {
		s = l
		o = x
		for {
			n = s + -2
			y = 100
			z = base.I64_div_u_s(o, y)
			F = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(o-z*y)<<1)), 11140344, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(F)
			if u(f) < u(n) {
				s = n
				o = z
				continue
			}
			break
			break
		}
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(G)
	m.G0 = g + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 3090976
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l1, c, d-c+3, 15060140)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		return 0
	}
	m.G0 = c + 128
	return 0
}
func Fn44321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	var l, n, o, q j
	_, _ = c, g
	c = 0
	d = m.G0
	b = d - 256
	m.G0 = b
	l = *J(p.Add(a, base.MemoryEA(m, 0, 78890, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+23)), 0, 8))) = l
	n = *J(p.Add(a, k[44]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = n
	o = *J(p.Add(a, k[45]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	q = *J(p.Add(a, k[46]))
	*J(p.Add(a, u(b))) = q
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	g = m.T0[f].(func(*base.Module, i, i, i, i) i)(m, l1, b, 30, 15060140)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 256
	return 0
}
func Fn44518(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	c = l0 + -176
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if e != 1 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11147356
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-8)), 0, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	return c
}
func Fn44636(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11011844
	b = l0 + -112
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if d != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11010248
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-9)), 0, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-20)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4)))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return b
}
func Fn44795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, k, e i
	var l, n, o j
	b = 0
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = n
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = l
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn44796(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		o = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = f
		d = 0
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn44763(m, l0, k)
		a = m.M
		e = *I(p.Add(a, u(l0)))
		*I(p.Add(a, u(l0))) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		{
			m.ExcTag = u(h)
			m.ExcVals[0] = v(o)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn44917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, d, e, c, f, o, g, h i
	var q, r j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	n = *I(p.Add(a, v(u(l0))+40))
	if n < 0 {
		goto a
	}
	d = l0 + 44
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + l1<<2 + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e == 0 {
		goto c
	}
	c = e
	f = l2
d:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	Fn44909(m, l0, b+12, q, r, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if h != 0 {
		c = h
		f = g + 16
		goto d
	}
c:
	m.G0 = b + 16
	return
a:
	d = l
	goto b
e:
	return
}
func Fn45009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, n, d, o, q i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*I(p.Add(a, u(b))) = l2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if h < 0 {
		goto b
	}
	c = l1
c:
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 23988108, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = m.T0[n].(func(*base.Module, i, i, i, i, i) i)(m, c, k, b, 16, 807329)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	Fn44998(m, 7, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return base.B2i32(d != 0)
b:
	c = g
	goto c
a:
	return 0
}
func Fn45052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var V, d, W, s, X, t, w, e, Y, a, x, y, Z, f, g, z i
	var h, A, C, D, E, j, aa, F, ab, G, J, K, l, ac, ad, L i
	var N, O, P, Q, R, n, ae, af, S, ag, T, ah, o, c, U, q i
	var r i
	V = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(V+l1)), 0, 1))))
	if d == 10 {
		goto i
	}
	if d != 254 {
		e = d
		goto c
	}
	W = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = 2
	X = *I(p.Add(b, base.MemoryEA(m, v(u(W+l1<<(uint(s)%32))), 0, 4)))
	t = i(u(X) >> 8)
	if u(t+-247) < u(s) {
		goto j
	}
	w = -2
k:
	e = w
c:
	if l4 != 0 {
		goto l
	}
	return 2
i:
	e = 14
	goto c
j:
	w = t
	goto k
l:
	Y = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a = *I(p.Add(b, base.MemoryEA(m, v(u(Y+l1<<2)), 0, 4)))
	x = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
	y = e & 255
	Z = m.G0
	f = Z - 16
	switch y {
	case 0, 4, 5:
		c = a
		goto a
	case 1, 13:
		goto m
	case 2:
		goto n
	case 3, 7:
		goto o
	case 6:
		U = x
		goto p
	case 8, 12:
		goto q
	case 9, 10, 11, 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	default:
	}
	g = y + -245
	if 10 < u(g) {
		goto d
	}
	z = i(1) << (uint(g) % 32)
	if z&1265 != 0 {
		goto x
	}
	if z&524 != 0 {
		goto y
	}
	if g != 1 {
		goto d
	}
	h = a & 255
	A = i(u(a)>>8) - h
	C = 9
	D = base.I32_div_s(A, C)
	E = -9
	j = 2
	aa = *I(p.Add(b, base.MemoryEA(m, v(u((D*E+A)<<(uint(j)%32)+i(k[47]))), 0, 4)))
	F = base.I32_div_u_s(h, C)
	ab = *I(p.Add(b, base.MemoryEA(m, v(u((F*E+h)<<(uint(j)%32)+i(k[47]))), 0, 4)))
	c = aa + (D+F)<<(uint(j)%32) + ab
a:
	if u(l3) < u(c) {
		goto b
	}
	U = c
p:
	*I(p.Add(b, u(l4))) = U
	q = 0
e:
	r = q
f:
	return r
b:
	r = 1
	goto f
z:
	c = o + a
	goto a
g:
	if u(a^-1) < u(o) {
		goto b
	}
	goto z
h:
	r = 2
	goto f
m:
	c = 1
	goto a
d:
	goto h
x:
	if 3 < u(a+-1) {
		goto h
	}
	if u(l3) < u(a) {
		goto b
	}
	if a != 1 {
		goto A
	}
	ag = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 1))))
	o = ag
	goto g
s:
	R = 1
	if u(a) < 256 {
		goto B
	}
	n = 2
C:
	if u(l3) < u(n) {
		q = R
		goto e
	}
	if 255 < u(a) {
		goto D
	}
	ae = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 1))))
	S = ae
E:
	c = S + n
	goto a
t:
	Q = 255
	c = i(u(a)>>8)&Q + base.B2i32(a&Q != 0)
	goto a
v:
	P = 1
	c = i(u(a+P)>>(uint(P)%32)) + 5
	goto a
u:
	O = 1
	c = i(u(a+O)>>(uint(O)%32)) + 4
	goto a
w:
	N = 1
	c = i(u(a+N)>>(uint(N)%32)) + 3
	goto a
q:
	c = 8
	goto a
o:
	c = 4
	goto a
r:
	c = 3
	goto a
n:
	c = 2
	goto a
y:
	G = 1
	if !(u(G) < u(i(u(a)>>8)&255+-247)) {
		c = a & 255
		goto a
	}
	J = 12288
	K = a & J
	if K == J {
		goto F
	}
	l = 2
G:
	if u(l3) < u(l) {
		q = G
		goto e
	}
	if K != 12288 {
		goto H
	}
	ac = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 1))))
	L = ac
I:
	c = L + l
	goto a
F:
	l = 1
	goto G
H:
	ad = i(*H(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 2))))
	L = ad
	goto I
B:
	n = R
	goto C
D:
	af = i(*H(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 2))))
	S = af
	goto E
A:
	T = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = T
	if a == T {
		goto J
	}
	base.MemoryCopy(m, f+12, l2, a)
J:
	ah = *I(p.Add(b, v(u(f))+12))
	o = ah
	goto g
}
func Fn45063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, e, k, d, l, n, h, j, o i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		return 1
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if g != 1 {
		goto a
	}
	e = 0
	*B(p.Add(a, v(u(c))+8)) = b(e)
	k = *I(p.Add(a, v(u(c))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = e
	if d == e {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = *I(p.Add(a, u(c)))
	if l != n {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, u(l1))) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 1))) = b(o)
	*I(p.Add(a, v(u(j))+4)) = d
a:
	return g ^ 1
b:
	*I(p.Add(a, u(l1))) = 0
	goto a
}
func Fn45092(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, b, d, e, g, h, k, l, n, o, q, c i
	var r j
	f = m.G0
	b = f - 16
	m.G0 = b
	d = 1
	r = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))))
	if v(r^-1) < v(l1) {
		c = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto c
	}
	Fn2714(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+8)) = 0
	h = Fn45088(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, b, b, base.I32_wrap_i64(l1)&15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn45100(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, b, d, e, g, h, k, l, n, o, q, c i
	var r j
	f = m.G0
	b = f - 16
	m.G0 = b
	d = 1
	r = j(*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))))
	if v(r^-1) < v(l1) {
		c = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto c
	}
	Fn2714(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+8)) = 0
	h = Fn45096(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, b, b, base.I32_wrap_i64(l1)&15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn45183(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, c, j, k, l, n, o, q, d, r i
	_, _ = k, q
	for {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		f = base.AtomicLoad32_8u(m, e, i(0))
		if f != 1 {
		} else {
			b = Fn9143(m)
			a = m.M
			if b != 0 {
				g = m.G1
				*I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4))) = b
			} else {
			}
			continue
		}
		h = *I(p.Add(a, v(u(l0))+16))
		c = 1
		j = 0
		k = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(c)))
		l = *I(p.Add(a, v(u(l0))+32))
		n = base.AtomicLoad32_8u(m, l, j)
		if n != c {
			break
		}
		o = *I(p.Add(a, v(u(l0))+16))
		q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(i(1))))
		d = Fn9143(m)
		a = m.M
		if d != 0 {
			r = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4))) = d
		} else {
		}
		continue
		break
	}
	return
}
func Fn45240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, n, z, o, A, C, D, d, c, e, q, E, j, F, r, s i
	var g, h, G, l, H, t, b, J, K, L, w, N, f, O, x, P i
	_, _, _, _ = C, D, O, P
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	if y == 0 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	n = 17711184
	z = i(*B(p.Add(a, base.MemoryEA(m, 17711184, 0, 1))))
	if z&15 != 0 {
		goto g
	}
	o = 0
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if A == o {
		goto c
	}
g:
	C = Fn9547(m, n, 0)
	a = m.M
c:
	D = 18381576
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, 18381576, 4, 4)))
	if c == d {
		b = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[48]))), 0, 4)))
	q = base.I32_popcnt(c)
	if 1 < u(q) {
		goto h
	}
	j = (c + -1) & e
d:
	F = *I(p.Add(a, k[49]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F+j<<2)), 0, 4)))
	if r == 0 {
		b = d
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		b = d
		goto a
	}
	g = s
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == e {
		goto j
	}
	if 1 < u(q) {
		goto k
	}
	l = h & (c + -1)
e:
	if l != j {
		b = d
		goto a
	}
l:
	t = *I(p.Add(a, u(g)))
	if t != 0 {
		g = t
		goto i
	}
	b = d
a:
	if b == 0 {
		goto f
	}
	if l1 == 0 {
		goto m
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 400, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	if K != L {
		goto f
	}
m:
	w = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn45266(m, f+4, 18381576, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = w
	if x == w {
		goto n
	}
	Fn45265(m, f+8, x)
	a = m.M
n:
	m.G0 = f + 16
f:
	if l2 == 0 {
		goto b
	}
	P = Fn9550(m, 17711184)
	a = m.M
b:
	return
h:
	if u(e) < u(c) {
		j = e
		goto d
	}
	E = base.I32_rem_u_s(e, c)
	j = E
	goto d
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if H != e {
		goto l
	}
	b = g
	goto a
k:
	if u(h) < u(c) {
		l = h
		goto e
	}
	G = base.I32_rem_u_s(h, c)
	l = G
	goto e
}
func Fn45552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, au, b, av, c, d, aw, e, ax, f, g, ay, h, az, aA, aB i
	var k, l, aC, n, aD, aE, aF, o, q, aG, r, aH, aI, aJ, s, t i
	var aK, w, aL, x, y, aM, z, aN, aO, aP, A, B, aQ, C, aR, aS i
	var aT, D, E, aU, F, aV, G, H, aW, K, aX, L, N, aY, O, aZ i
	var a0, a1, P, Q, a2, R, a3, a4, a5, S, T, a6, U, a7, V, W i
	var a8, X, a9, Y, Z, ba, aa, bb, bc, bd, ab, ac, be, ad, bf, bg i
	var bh, ae, af, bi, ag, bj, bk, bl, ah, ai, bm, aj, bn, ak, al, bo i
	var am, bp, bq, br, an, ao, bs, ap, bt, bu, bv, aq, ar, bw, as, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN j
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 j
	var b4, b5, b6, b7, b8, b9, ca, cb j
	at = Fn45551(m, l1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	b = Fn45551(m, l2, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if at != 0 {
		goto c
	}
	if b == 0 {
		goto a
	}
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l1))) = bz
	c = 8
	d = l1 + c
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = l2 + c
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(d))) = ax
	*J(p.Add(a, u(l2))) = by
	*I(p.Add(a, u(e))) = aw
	f = 20
	g = l1 + f
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = l2 + f
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(g))) = az
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 8)))
	*J(p.Add(a, v(u(l1))+12)) = bB
	*J(p.Add(a, v(u(l2))+12)) = bA
	*I(p.Add(a, u(h))) = ay
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, v(u(l1))+24)) = aB
	*I(p.Add(a, v(u(l2))+24)) = aA
	k = 36
	l = l1 + k
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = l2 + k
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(l))) = aD
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 8)))
	*J(p.Add(a, v(u(l1))+28)) = bD
	*J(p.Add(a, v(u(l2))+28)) = bC
	*I(p.Add(a, u(n))) = aC
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	*I(p.Add(a, v(u(l1))+40)) = aF
	*I(p.Add(a, v(u(l2))+40)) = aE
	o = 52
	q = l1 + o
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = l2 + o
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(q))) = aH
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
	*J(p.Add(a, v(u(l1))+44)) = bF
	*J(p.Add(a, v(u(l2))+44)) = bE
	*I(p.Add(a, u(r))) = aG
	aI = Fn45551(m, l1, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		goto a
	}
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bH = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = bH
	s = 8
	t = l0 + s
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = l1 + s
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, u(t))) = aL
	*J(p.Add(a, u(l1))) = bG
	*I(p.Add(a, u(w))) = aK
	x = 20
	y = l0 + x
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = l1 + x
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(y))) = aN
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	bJ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(l0))+12)) = bJ
	*J(p.Add(a, v(u(l1))+12)) = bI
	*I(p.Add(a, u(z))) = aM
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aP = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l0))+24)) = aP
	*I(p.Add(a, v(u(l1))+24)) = aO
	A = 36
	B = l0 + A
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = l1 + A
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(B))) = aR
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	bL = *J(p.Add(a, v(u(l1))+28))
	*J(p.Add(a, v(u(l0))+28)) = bL
	*J(p.Add(a, v(u(l1))+28)) = bK
	*I(p.Add(a, u(C))) = aQ
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aT = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l0))+40)) = aT
	*I(p.Add(a, v(u(l1))+40)) = aS
	D = 52
	E = l0 + D
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = l1 + D
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(E))) = aV
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	bN = *J(p.Add(a, v(u(l1))+44))
	*J(p.Add(a, v(u(l0))+44)) = bN
	*J(p.Add(a, v(u(l1))+44)) = bM
	*I(p.Add(a, u(F))) = aU
	return
b:
	return
a:
	return
c:
	if b != 0 {
		bO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		bP = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, u(l0))) = bP
		G = 8
		H = l0 + G
		aW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
		K = l2 + G
		aX = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
		*I(p.Add(a, u(H))) = aX
		*J(p.Add(a, u(l2))) = bO
		*I(p.Add(a, u(K))) = aW
		L = 20
		N = l0 + L
		aY = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
		O = l2 + L
		aZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
		*I(p.Add(a, u(N))) = aZ
		bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
		bR = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 8)))
		*J(p.Add(a, v(u(l0))+12)) = bR
		*J(p.Add(a, v(u(l2))+12)) = bQ
		*I(p.Add(a, u(O))) = aY
		a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
		*I(p.Add(a, v(u(l0))+24)) = a1
		*I(p.Add(a, v(u(l2))+24)) = a0
		P = 36
		Q = l0 + P
		a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
		R = l2 + P
		a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
		*I(p.Add(a, u(Q))) = a3
		bS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
		bT = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 8)))
		*J(p.Add(a, v(u(l0))+28)) = bT
		*J(p.Add(a, v(u(l2))+28)) = bS
		*I(p.Add(a, u(R))) = a2
		a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = a5
		*I(p.Add(a, v(u(l2))+40)) = a4
		S = 52
		T = l0 + S
		a6 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
		U = l2 + S
		a7 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
		*I(p.Add(a, u(T))) = a7
		bU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
		bV = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
		*J(p.Add(a, v(u(l0))+44)) = bV
		*J(p.Add(a, v(u(l2))+44)) = bU
		*I(p.Add(a, u(U))) = a6
		return
	}
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = bX
	V = 8
	W = l0 + V
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = l1 + V
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(W))) = a9
	*J(p.Add(a, u(l1))) = bW
	*I(p.Add(a, u(X))) = a8
	Y = 20
	Z = l0 + Y
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = l1 + Y
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(Z))) = bb
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, v(u(l0))+12)) = bZ
	*J(p.Add(a, v(u(l1))+12)) = bY
	*I(p.Add(a, u(aa))) = ba
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = bd
	*I(p.Add(a, v(u(l1))+24)) = bc
	ab = 36
	ac = l0 + ab
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = l1 + ab
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ac))) = bf
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8)))
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8)))
	*J(p.Add(a, v(u(l0))+28)) = b1
	*J(p.Add(a, v(u(l1))+28)) = b0
	*I(p.Add(a, u(ad))) = be
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = bh
	*I(p.Add(a, v(u(l1))+40)) = bg
	ae = 52
	af = l0 + ae
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = l1 + ae
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(af))) = bj
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
	*J(p.Add(a, v(u(l0))+44)) = b3
	*J(p.Add(a, v(u(l1))+44)) = b2
	*I(p.Add(a, u(ag))) = bi
	bk = Fn45551(m, l2, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk == 0 {
		goto a
	}
	b4 = *J(p.Add(a, u(l1)))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l1))) = b5
	ah = 8
	ai = l1 + ah
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = l2 + ah
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(ai))) = bn
	*J(p.Add(a, u(l2))) = b4
	*I(p.Add(a, u(aj))) = bm
	ak = 20
	al = l1 + ak
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	am = l2 + ak
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(al))) = bp
	b6 = *J(p.Add(a, v(u(l1))+12))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 8)))
	*J(p.Add(a, v(u(l1))+12)) = b7
	*J(p.Add(a, v(u(l2))+12)) = b6
	*I(p.Add(a, u(am))) = bo
	bq = *I(p.Add(a, v(u(l1))+24))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, v(u(l1))+24)) = br
	*I(p.Add(a, v(u(l2))+24)) = bq
	an = 36
	ao = l1 + an
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	ap = l2 + an
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ao))) = bt
	b8 = *J(p.Add(a, v(u(l1))+28))
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 8)))
	*J(p.Add(a, v(u(l1))+28)) = b9
	*J(p.Add(a, v(u(l2))+28)) = b8
	*I(p.Add(a, u(ap))) = bs
	bu = *I(p.Add(a, v(u(l1))+40))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	*I(p.Add(a, v(u(l1))+40)) = bv
	*I(p.Add(a, v(u(l2))+40)) = bu
	aq = 52
	ar = l1 + aq
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = l2 + aq
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, u(ar))) = bx
	ca = *J(p.Add(a, v(u(l1))+44))
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 8)))
	*J(p.Add(a, v(u(l1))+44)) = cb
	*J(p.Add(a, v(u(l2))+44)) = ca
	*I(p.Add(a, u(as))) = bw
	goto a
	goto a
}
func Fn45608(m *base.Module, l0 int32) {
	a := m.M
	var t, w, f, j, l, g, e, n, c, o, x, q, y, r, z, h i
	var s, A, C, d, D, E, F, G, H i
	t = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18381840, 4)))
	if j == t {
	} else {
		Fn9018(m, j, 40)
		a = m.M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 18381828
	l = f + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		if e == n {
			h = e
			s = g
		} else {
			c = n + -20
			for {
				o = c + 16
				x = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
				if x != 1 {
				} else {
					q = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = q
					*B(p.Add(a, u(o))) = b(q)
					y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					Fn9058(m, y)
					a = m.M
					*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
				}
				if c+-12 != e {
					c = c + -32
					continue
				}
				break
				break
			}
			r = *I(p.Add(a, u(l)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			h = z
			s = r
		}
		*I(p.Add(a, v(u(g))+4)) = e
		A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
		Fn9018(m, h, A-h)
		a = m.M
	}
	C = 0
	d = *I(p.Add(a, k[50]))
	if d == C {
	} else {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn45609(m, D)
		a = m.M
		E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn45609(m, E)
		a = m.M
		F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
		if -1 < F {
		} else {
			G = *I(p.Add(a, v(u(d))+16))
			H = *I(p.Add(a, v(u(d))+24))
			Fn9018(m, G, H&2147483647)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	m.G0 = f + 16
	return
}
func Fn45842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, n, f, o, q, c, r, g, s, t, w, h, x, y, z i
	var l i
	var A j
	_, _ = t, z
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	if d == 0 {
		return 1
	}
	e = 1
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 1))))
	if n != e {
		l = e
		goto a
	}
	f = 0
	o = Fn45820(m, l0, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = l0 + 1140
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if r&15 != 0 {
		goto c
	}
	g = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if s == g {
		goto d
	}
c:
	t = Fn9547(m, c, 0)
	a = m.M
d:
	w = *I(p.Add(a, v(u(l1))+96))
	h = w + 1
	if h == 0 {
		goto e
	}
	x = *I(p.Add(a, v(u(l1))+92))
	base.MemoryCopy(m, l0+9146, x, h)
e:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10273, 1))) = b(y)
	A = *J(p.Add(a, v(u(l1))+104))
	*J(p.Add(a, v(u(l0))+v(k[51]))) = A
	z = Fn9550(m, c)
	a = m.M
	l = o
a:
	return l
b:
	return 0
}
func Fn46427(m *base.Module) int32 {
	c := m.M
	var g, a, h, k, l, d i
	var e, f j
	g = m.G0
	a = Fn52206(m, 56, 16)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		c = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if a == 0 {
		} else {
			e = 0
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = e
			f = -1
			*J(p.Add(c, v(u(a))+8)) = f
			l = 1
			*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(l)
			*J(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 8))) = f
			*J(p.Add(c, v(u(a))+40)) = e
			d = 0
			*B(p.Add(c, v(u(a))+36)) = b(d)
			*I(p.Add(c, v(u(a))+32)) = 11063268
			*I(p.Add(c, u(a))) = 11063100
			*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = d
		}
		return a
	}
}
func Fn46540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, w, j, b, x, c, k, y, z, A, l, d, e, f, n, o i
	var q, r, s, g, t i
	h = 0
	w = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	b = Fn9478(m, j)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if c < h {
		goto c
	}
	k = c
d:
	if b != k {
		t = h
		goto a
	}
	if b != -1 {
		goto e
	}
	Fn12959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return t
c:
	k = x
	goto d
e:
	A = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto g
	}
	l = l1
h:
	d = 0
	if b == d {
		g = d
		goto b
	}
	e = l
	f = j
	n = b
i:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if o != q {
		goto j
	}
	r = 1
	s = n + -1
	if s != 0 {
		e = e + r
		f = f + r
		n = s
		goto i
	}
	g = d
b:
	t = base.B2i32(g == 0)
	goto a
f:
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	return 0
g:
	l = A
	goto h
j:
	g = o - q
	goto b
}
func Fn46601(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18385440))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385440)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18385428, 803354)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19174, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18385440)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385428
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18385440)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn46603(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18385424))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385424)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18385412, 803337)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19175, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18385424)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385412
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18385424)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn46604(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18385408))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385408)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18385396, 798823)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19176, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18385408)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385396
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18385408)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn46605(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18385456))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385456)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18385444, 793385)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19177, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18385456)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385444
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18385456)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn46606(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18385472))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385472)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18385460, 793460)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19178, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18385472)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385460
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18385472)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn46607(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18385488))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385488)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18385476, 793480)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19179, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18385488)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385476
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18385488)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn46608(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18385504))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18385504)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18385492, 802407)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19180, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18385504)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18385492
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18385504)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn46765(m *base.Module, l0 int32) int32 {
	c := m.M
	var j, e, a, f, d, k, b, g, h, l, n i
	_ = k
	j = 0
	e = *I(p.Add(c, base.MemoryEA(m, 0, 18385952, 4)))
	if e == j {
		goto a
	}
	a = e
	f = 18385952
c:
	d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4)))
	k = base.B2i32(u(d) < u(l0))
	if u(d) < u(l0) {
		goto d
	}
	b = a
e:
	if u(d) < u(l0) {
		goto f
	}
	g = 0
g:
	h = *I(p.Add(c, base.MemoryEA(m, v(u(a+g)), 0, 4)))
	if h != 0 {
		a = h
		f = b
		goto c
	}
	if b == 18385952 {
		goto a
	}
	l = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l) <= u(l0) {
		goto b
	}
a:
	if 80413 <= u(l0) {
		goto h
	}
	return 1
b:
	return 0
d:
	b = f
	goto e
f:
	g = 4
	goto g
h:
	if 99 < u(l0+-80400) {
		goto b
	}
	n = base.I32_rem_u_s(l0, i(100))
	return base.B2i32(13 < u(n))
}
func Fn47136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e j
	var f, n, b, o, g, q, h, r, c, s, k, t, l, w, x, y i
	var z i
	_, _ = o, s
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if d == e {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
		n = *I(p.Add(a, v(u(l0))+24))
		b = i(*S(p.Add(a, v(u(l0))+35)))
		o = base.B2i32(b < 0)
		if b < 0 {
			g = n
		} else {
			g = l0 + 24
		}
		q = *I(p.Add(a, v(u(l0))+28))
		if b < 0 {
			h = q
		} else {
			h = b
		}
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 35, 1))))
		s = base.B2i32(c < 0)
		if c < 0 {
			k = r
		} else {
			k = l1 + 24
		}
		t = *I(p.Add(a, v(u(l1))+28))
		if c < 0 {
			l = t
		} else {
			l = c
		}
		w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
		y = m.T0[x].(func(*base.Module, i, i, i, i, i, i) i)(m, f, g, h, k, l, 0)
		a = m.M
		z = m.ExcPending
		if z != 0 {
			return 0
		}
		return i(u(y) >> 31)
	}
	return base.B2i32(v(d) < v(e))
}
func Fn47166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, c i
	var o j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, c i
	var o j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, c i
	var o j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, d, e, x, b, o, q, r, y, s, f, g, z i
	var h, t, w, A, B, C, j i
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		l = l0 + 4
		n = l
		d = k
		for {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
			x = base.B2i32(u(e) < u(c))
			if u(e) < u(c) {
				b = n
			} else {
				b = d
			}
			if u(e) < u(c) {
				o = 4
			} else {
				o = 0
			}
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
			if q != 0 {
				n = b
				d = q
				continue
			}
			break
			break
		}
		r = 0
		if b == l {
			j = r
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
			if u(c) < u(y) {
				j = r
			} else {
				s = *I(p.Add(a, v(u(b))+4))
				if s != 0 {
					h = s
					for {
						t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
						if t != 0 {
							h = t
							continue
						}
						break
						break
					}
					w = h
				} else {
					f = b
					for {
						g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
						z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
						if f != z {
							f = g
							continue
						}
						break
						break
					}
					w = g
				}
				A = *I(p.Add(a, u(l0)))
				if A != b {
				} else {
					*I(p.Add(a, u(l0))) = w
				}
				B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
				*I(p.Add(a, v(u(l0))+12)) = B + -1
				C = *I(p.Add(a, v(u(l0))+4))
				Fn15374(m, C, b)
				a = m.M
				Fn9058(m, b)
				a = m.M
				j = 1
			}
		}
		return j
	}
	return 0
}
func Fn47285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, c i
	var o j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027416
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	b = l0 + 8
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
	if e < 0 {
		goto a
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = o
	c = 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	return l0
a:
	g = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+12))
	Fn16351(m, b, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	return 0
}
func Fn47969(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027720
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+60))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, j)
		a = m.M
	}
	Fn9018(m, l0, 72)
	a = m.M
	return
}
func Fn47998(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, j, k, d, l, n, o, q, e i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	if h == 0 {
		goto a
	}
	c = Fn14703(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	m.T0[n].(func(*base.Module, i, i, i))(m, d, c, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		goto c
	}
	Fn9018(m, e, 3084)
	a = m.M
c:
	return l0
b:
	m.ExcPending = 0
	m.G0 = f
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
func Fn48030(m *base.Module) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18388504))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18388504)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn11138(m, 18388492, 1448033)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 19327, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18388504)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18388492
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18388504)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n i
	var o j
	c = m.G0
	a = c - 16
	m.G0 = a
	Fn46417(m, a+4, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn48411(m, l0, l1, l2, a+4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	l = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < l {
		goto c
	}
	n = *I(p.Add(b, v(u(a))+4))
	Fn9058(m, n)
	b = m.M
c:
	m.G0 = a + 16
	return e
a:
	return 0
b:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	h = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 15, 1))))
	if -1 < h {
		goto d
	}
	k = *I(p.Add(b, v(u(a))+4))
	Fn9058(m, k)
	b = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn48682(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11060012
	*I(p.Add(a, u(l0))) = 11059776
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+48))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+36))
		Fn9058(m, e)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11059660
	*I(p.Add(a, u(l0))) = 11059532
	f = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn48784(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var e, f, b, d, g, h, r, s, k, t, w, x, l, c, y, n i
	var o, q i
	var z j
	_ = y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if e == f {
		goto a
	}
	b = e
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = d + 32
	if d != 0 {
		goto c
	}
	h = 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-48)), 0, 4)))
	k = h + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	z = m.T0[w].(func(*base.Module, i) j)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if z == l1 {
		q = g
		goto f
	}
	l = b + 4
	c = *I(p.Add(a, v(u(l0))+96))
	y = base.B2i32(b == c)
	if b == c {
		goto g
	}
	n = l
h:
	if b == c {
		goto i
	}
	o = l
j:
	if o != f {
		b = n
		goto b
	}
a:
	q = 0
f:
	return q
c:
	h = g
	goto d
e:
	return 0
g:
	n = b
	goto h
i:
	o = c
	goto j
}
func Fn49448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, c i
	var l j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 11068244
	*I(p.Add(a, u(l0))) = 11068124
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	b = l0 + 20
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 31, 1))))
	if e < 0 {
		g = *I(p.Add(a, v(u(l1))+20))
		h = *I(p.Add(a, v(u(l1))+24))
		Fn16351(m, b, g, h)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return l0
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = l
	c = 28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	return l0
}
func Fn49787(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, e, h, j, k, c, l, n, o, f, q i
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d != 0 {
		goto b
	}
	e = Fn48442(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1125008
	if o < 0 {
		goto c
	}
	f = c
d:
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 3506, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
c:
	f = n
	goto d
}
func Fn50277(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, e, h, j, k, c, l, n, o, f, q i
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != 0 {
		goto b
	}
	e = Fn48542(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1319149
	if o < 0 {
		goto c
	}
	f = c
d:
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 3506, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
c:
	f = n
	goto d
}
func Fn50367(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	var k j
	c = m.G0
	b = Fn52206(m, 224, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4))) = 11080456
	f = Fn50491(m, b, 11078664, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+216)) = 11078448
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11077980
c:
	return b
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
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
}
func Fn50723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 1052 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9801 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9804 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9807 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9808 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9809 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9810 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9817 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn50788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, b i
	var l, n, o, q, r, s, t, w, x, y d
	c = 0
	e = Fn50687(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 9826 {
		b = c
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	if base.F64_ne(l, n) != 0 {
		b = c
		goto a
	}
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if base.F64_ne(o, q) != 0 {
		b = c
		goto a
	}
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	if base.F64_ne(r, s) != 0 {
		b = c
		goto a
	}
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if base.F64_ne(t, w) != 0 {
		b = c
		goto a
	}
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
	b = base.F64_eq(x, y)
a:
	return b
b:
	return 0
}
func Fn51202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, j, k, l, n, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if d == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 4, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i, i) i)(m, c+20, g, h, b+4, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		e = 0
		goto c
	}
a:
	e = 1
c:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn51290(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var e, f, b, d, g, h, r, s, k, t, w, x, l, c, y, n i
	var o, q i
	var z j
	_ = y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if e == f {
		goto a
	}
	b = e
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = d + 32
	if d != 0 {
		goto c
	}
	h = 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-48)), 0, 4)))
	k = h + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	z = m.T0[w].(func(*base.Module, i) j)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if z == l1 {
		q = g
		goto f
	}
	l = b + 4
	c = *I(p.Add(a, v(u(l0))+296))
	y = base.B2i32(b == c)
	if b == c {
		goto g
	}
	n = l
h:
	if b == c {
		goto i
	}
	o = l
j:
	if o != f {
		b = n
		goto b
	}
a:
	q = 0
f:
	return q
c:
	h = g
	goto d
e:
	return 0
g:
	n = b
	goto h
i:
	o = c
	goto j
}
func Fn51501(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, e, h, j, k, c, l, n, o, f, q i
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d != 0 {
		goto b
	}
	e = Fn48559(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1280740
	if o < 0 {
		goto c
	}
	f = c
d:
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 3506, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
c:
	f = n
	goto d
}
func Fn51850(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, e, h, j, k, c, l, n, o, f, q i
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if d != 0 {
		goto b
	}
	e = Fn48589(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = m.T0[k].(func(*base.Module, i) i)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1137991
	if o < 0 {
		goto c
	}
	f = c
d:
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 3506, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return base.B2i32(d == 0)
a:
	return 0
c:
	f = n
	goto d
}
func Fn52025(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, j, a, c, f, k, l, n, g, h i
	var o d
	e = 0
	j = m.G0
	a = j - 368
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 342
	c = a + 16
	f = Fn52019(m, l0, c, a+12, e, e)
	b = m.M
	k = *I(p.Add(b, v(u(a))+12))
	*I(p.Add(b, v(u(a))+4)) = c + k
	o = Fn65650(m, c, a+4, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8))) = o
	n = *I(p.Add(b, v(u(a))+8))
	m.G0 = a + 368
	if n != 0 {
		g = 2
	} else {
		g = 0
	}
	if f != 0 {
		h = f
	} else {
		h = g
	}
	return h
}
func Fn52099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, d, h, j, e i
	_ = j
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if f != 1 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
		if g < 1 {
		} else {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
			if c == 0 {
			} else {
				Fn9058(m, c)
				a = m.M
				d = 0
				*I(p.Add(a, v(u(l0))+100)) = d
				h = *I(p.Add(a, v(u(l0))+96))
				Fn9058(m, h)
				a = m.M
				*I(p.Add(a, v(u(l0))+96)) = d
			}
			*I(p.Add(a, v(u(l0))+64)) = 0
			*I(p.Add(a, v(u(l0))+52)) = -1
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 0
		if l1 == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 4)))
			e = 0
			*B(p.Add(a, u(l0))) = b(e)
			*B(p.Add(a, v(u(l0))+3)) = b(e)
		}
	}
	return
}
func Fn52318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, n, g, o, h, q, j, r, k, l, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d == 0 {
		goto c
	}
	b = l1
	e = d
d:
	f = Fn52318(m, l0, e, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if g == 0 {
		goto e
	}
	h = b + g
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = m.T0[l2].(func(*base.Module, i, i, i) i)(m, h, q&2147483647, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto b
	}
	k = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l != 0 {
		b = k
		e = l
		goto d
	}
c:
	c = 0
b:
	return c
a:
	return 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = o
	goto f
}
func Fn52420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, c, d i
	var k j
	e = m.G0
	if l3 == 0 {
		goto b
	}
	Fn52463(m, l0, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	c = l2 - l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 == l1 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, c)
a:
	*I(p.Add(a, v(u(l0))+4)) = d + c
b:
	return
c:
	g = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, h-b)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	return
}
func Fn52574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, bf, w, bg, x, n, bh, F, G, J, K, L, bi, bj, N, ak i
	var O, P, o, y, z, Q, al, A, C, am, an, ao, ap, aq, ar, g i
	var bk, as, q, r, bl, bm, at, bn, bo, au, bp, bq, av, br, bs, aw i
	var bt, h, j, ax, ay, az, aA, aB, s, t, bu, R, bv, S, bw, T i
	var bx, U, by, V, aC, aD, l, aE, aF, aG, aH, aI, bz, W, aJ, bA i
	var aK, aL, bB, X, aM, bC, aN, aO, bD, Y, aP, bE, aQ, aR, bF, Z i
	var aS, bG, aT, aU, bH, aV, aa, bI, aW, aX, ab, D, ac, c, aY, ad i
	var bJ, f, d, bK, e, aZ, bL, bM, a0, bN, bO, a1, bP, bQ, a2, bR i
	var bS, a3, bT, bU, a4, bV, bW, a5, a6, bX, bY, a7, a8, ae, a9, af i
	var ag, ah, ba, ai, bZ, b0, bb, bc, bd, be, aj i
	E = 0
	if l2 == E {
		aj = E
		goto a
	}
	if l2 == 255 {
		aj = E
		goto a
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if bf != 15 {
		x = 0
		goto b
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 2))))
	if w&1 == 0 {
		x = w
		goto b
	}
	bg = w & 254
	*B(p.Add(a, v(u(l0))+17)) = b(bg)
	x = w
b:
	n = l1 + -4
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(n+l0)), 0, 4)))
	if l0 != 0 {
		goto d
	}
	be = 0
e:
	if x == 0 {
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(x)
f:
	aj = base.B2i32(be != bh)
a:
	return aj
d:
	F = -1
	if u(n) < 23 {
		ab = l0
		D = n
		ac = F
		goto g
	}
	if l0&3 != 0 {
		goto h
	}
	o = l0
	y = F
	z = n
c:
	Q = base.I32_div_u_s(z, i(20))
	al = Q + -1
	if al != 0 {
		goto i
	}
	A = 0
	l = o
	aE = y
	aF = A
	aG = A
	aH = A
	aI = A
j:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	W = bz ^ aE
	aJ = 4
k:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(W&255<<2)), 14736624, 4)))
	aK = bA ^ i(u(W)>>8)
	aL = aJ + -1
	if aL != 0 {
		W = aK
		aJ = aL
		goto k
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	X = aG ^ bB ^ aK
	aM = 4
l:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(X&255<<2)), 14736624, 4)))
	aN = bC ^ i(u(X)>>8)
	aO = aM + -1
	if aO != 0 {
		X = aN
		aM = aO
		goto l
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Y = aF ^ bD ^ aN
	aP = 4
m:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(Y&255<<2)), 14736624, 4)))
	aQ = bE ^ i(u(Y)>>8)
	aR = aP + -1
	if aR != 0 {
		Y = aQ
		aP = aR
		goto m
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Z = aH ^ bF ^ aQ
	aS = 4
n:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(Z&255<<2)), 14736624, 4)))
	aT = bG ^ i(u(Z)>>8)
	aU = aS + -1
	if aU != 0 {
		Z = aT
		aS = aU
		goto n
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aV = 4
	aa = aI ^ bH ^ aT
o:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aa&255<<2)), 14736624, 4)))
	aW = bI ^ i(u(aa)>>8)
	aX = aV + -1
	if aX != 0 {
		aV = aX
		aa = aW
		goto o
	}
	ab = l + 20
	D = Q*-20 + z
	ac = aW
g:
	if u(D) < 8 {
		a9 = ab
		af = D
		ag = ac
		goto p
	}
	c = ab
	aY = D
	ad = ac
q:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = 255
	d = 2
	bK = *I(p.Add(a, base.MemoryEA(m, v(u((bJ^ad)&f<<(uint(d)%32))), 14736624, 4)))
	e = 8
	aZ = bK ^ i(u(ad)>>(uint(e)%32))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u((bL^aZ)&f<<(uint(d)%32))), 14736624, 4)))
	a0 = i(u(aZ)>>(uint(e)%32)) ^ bM
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u((bN^a0)&f<<(uint(d)%32))), 14736624, 4)))
	a1 = i(u(a0)>>(uint(e)%32)) ^ bO
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u((bP^a1)&f<<(uint(d)%32))), 14736624, 4)))
	a2 = i(u(a1)>>(uint(e)%32)) ^ bQ
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u((bR^a2)&f<<(uint(d)%32))), 14736624, 4)))
	a3 = i(u(a2)>>(uint(e)%32)) ^ bS
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u((bT^a3)&f<<(uint(d)%32))), 14736624, 4)))
	a4 = i(u(a3)>>(uint(e)%32)) ^ bU
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u((bV^a4)&f<<(uint(d)%32))), 14736624, 4)))
	a5 = i(u(a4)>>(uint(e)%32)) ^ bW
	a6 = 7
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 1))))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u((bX^a5)&f<<(uint(d)%32))), 14736624, 4)))
	a7 = i(u(a5)>>(uint(e)%32)) ^ bY
	a8 = c + e
	ae = aY + -8
	if u(a6) < u(ae) {
		c = a8
		aY = ae
		ad = a7
		goto q
	}
	a9 = a8
	af = ae
	ag = a7
p:
	if af == 0 {
		bd = ag
		goto r
	}
	ah = a9
	ba = af
	ai = ag
s:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u((bZ^ai)&255<<2)), 14736624, 4)))
	bb = b0 ^ i(u(ai)>>8)
	bc = ba + -1
	if bc != 0 {
		ah = ah + 1
		ba = bc
		ai = bb
		goto s
	}
	bd = bb
r:
	be = bd ^ -1
	goto e
h:
	G = l0 + 1
	J = l0
	K = n
	L = F
t:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u((bi^L)&255<<2)), 14736624, 4)))
	N = bj ^ i(u(L)>>8)
	ak = 1
	O = J + ak
	P = K + -1
	if K == ak {
		o = O
		y = N
		z = P
		goto c
	}
	if G&3 != 0 {
		G = G + 1
		J = O
		K = P
		L = N
		goto t
	}
	o = O
	y = N
	z = P
	goto c
i:
	C = 0
	am = y
	an = C
	ao = al
	ap = C
	aq = C
	ar = C
	g = o
u:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	as = bk ^ ar
	q = 255
	r = 2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(as&q<<(uint(r)%32))), 14737648, 4)))
	bm = *I(p.Add(a, v(u(g))+12))
	at = bm ^ aq
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(at&q<<(uint(r)%32))), 14737648, 4)))
	bo = *I(p.Add(a, v(u(g))+8))
	au = bo ^ an
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(au&q<<(uint(r)%32))), 14737648, 4)))
	bq = *I(p.Add(a, v(u(g))+4))
	av = bq ^ ap
	br = *I(p.Add(a, base.MemoryEA(m, v(u(av&q<<(uint(r)%32))), 14737648, 4)))
	bs = *I(p.Add(a, u(g)))
	aw = bs ^ am
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aw&q<<(uint(r)%32))), 14737648, 4)))
	h = 0
	j = 8
	ax = bt
	ay = bp
	az = br
	aA = bn
	aB = bl
v:
	s = 255
	t = 2
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(as)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[52]))), 0, 4)))
	R = bu ^ aB
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(at)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[52]))), 0, 4)))
	S = bv ^ aA
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(au)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[52]))), 0, 4)))
	T = bw ^ ay
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(av)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[52]))), 0, 4)))
	U = bx ^ az
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(aw)>>(uint(j)%32))&s<<(uint(t)%32)+i(k[52]))), 0, 4)))
	V = by ^ ax
	aC = h + 1024
	if aC != 3072 {
		h = aC
		j = j + 8
		ax = V
		ay = T
		az = U
		aA = S
		aB = R
		goto v
	}
	aD = ao + -1
	if aD != 0 {
		am = V
		an = T
		ao = aD
		ap = U
		aq = S
		ar = R
		g = g + 20
		goto u
	}
	l = o + Q*20 + -20
	aE = V
	aF = T
	aG = U
	aH = S
	aI = R
	goto j
}
func Fn52686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var c, e, a, g, h, o, j, l, f, q, n, r, b i
	c = 0
	if u(l1) < 2 {
		b = c
	} else {
		e = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 1))))
		if l2 < e {
			b = c
		} else {
			a = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 1, 1))))
			if u(e) < u(a) {
				b = c
			} else {
				if l3 < a {
					b = c
				} else {
					g = e - a
					h = 9
					o = base.I32_div_s(g, h)
					j = base.I32_extend16_s(o)
					l = -9
					f = 2
					q = *I(p.Add(d, base.MemoryEA(m, v(u((j*l+g)<<(uint(f)%32)+i(k[53]))), 0, 4)))
					n = base.I32_div_u_s(a, h)
					r = *I(p.Add(d, base.MemoryEA(m, v(u((n*l+a)<<(uint(f)%32)+i(k[53]))), 0, 4)))
					b = base.B2i32(q+(j+n)<<(uint(f)%32)+r <= l1+-2)
				}
			}
		}
	}
	return b
}
func Fn52707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, k, l, b, n, c i
	var o, e j
	f = m.G0
	if l0 == 255 {
		goto c
	}
	if l0 != 0 {
		c = 0
		goto b
	}
	d = Fn9012(m, 68)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn52769(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = h
b:
	return c
c:
	b = Fn9012(m, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = e
	*I(p.Add(a, u(b))) = 11148024
	c = b
	goto b
d:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, d, 68)
	a = m.M
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn52766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, s, k, l, c, n, o, t, q, w, r i
	var x j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != -1 {
		n = d
		goto a
	}
	e = 0
	f = *I(p.Add(a, v(u(l0))+24))
	g = *I(p.Add(a, v(u(l0))+28))
	if f == g {
		c = e
		goto b
	}
	h = e
	b = f
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	k = s + h
	l = b + 12
	if l != g {
		h = k
		b = l
		goto c
	}
	c = k
b:
	*I(p.Add(a, v(u(l0))+32)) = c
	n = c
a:
	if n != 0 {
		goto d
	}
	o = Fn52712(m, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if o != 0 {
		r = o
		goto f
	}
d:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = q
	w = *I(p.Add(a, v(u(l0))+24))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 8)))
	*J(p.Add(a, u(l1))) = x
	r = q
f:
	return r
e:
	return 0
}
func Fn53037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, h, j, e, k, d, l, n, o, q, r i
	_ = l
	c = Fn52812(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	base.MemoryCopy(m, g, h+40, i(140))
	j = i(*B(p.Add(a, v(u(c))+239)))
	if j != 1 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+264))
	if e == 0 {
		goto c
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6321, 1))))
	if k != 0 {
		goto b
	}
c:
	d = 0
	*B(p.Add(a, v(u(c))+239)) = b(d)
	*I(p.Add(a, v(u(c))+240)) = d
	l = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(18426988), 4))), base.Ui32(i(1))))
b:
	n = Fn58922(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn52799(m, n, 0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
}
func Fn53178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, h, c, d i
	var k j
	e = m.G0
	if l3 == 0 {
		goto b
	}
	Fn53200(m, l0, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	c = l2 - l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 == l1 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, d, l1, c)
a:
	*I(p.Add(a, v(u(l0))+4)) = d + c
b:
	return
c:
	g = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, b, h-b)
	a = m.M
d:
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	return
}
func Fn53204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, d, g, h, j, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870584, 4)))
	if u(d) <= u(c) {
		e = c
		goto b
	}
	Fn25222(m, l0, 1, 1210, 1092323, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[55]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	Fn25222(m, l0, 1, 1210, 48644, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = d
b:
	*I(p.Add(a, k[54])) = e
	m.G0 = b + 16
	return
a:
	return
}
func Fn53223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h i
	var c, j d
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, 0, 18459592, 8)))
	if base.F64_lt(c, j) == e {
		goto b
	}
	Fn25222(m, l0, 1, 1210, 1230756, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	Fn25222(m, l0, 1, 1210, 357751, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*D(p.Add(a, k[57])) = c
b:
	*D(p.Add(a, k[56])) = c
	m.G0 = b + 16
	return
a:
	return
}
func Fn53232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, d, g, h, j, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870492, 4)))
	if u(c) <= u(d) {
		e = c
		goto b
	}
	Fn25222(m, l0, 1, 1210, 1108742, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, k[54]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	Fn25222(m, l0, 1, 1210, 48610, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = d
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 14870584, 4))) = e
	m.G0 = b + 16
	return
a:
	return
}
func Fn53310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h, k i
	var l j
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = c
	*I(p.Add(b, v(u(a))+16)) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 647
	*I(p.Add(b, v(u(a))+24)) = 509650
	l = *J(p.Add(b, v(u(a))+24))
	*J(p.Add(b, v(u(a))+8)) = l
	e = Fn53750(m, a+16, l2, 4, c, c, a+8, l3, c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 184, 4)))
	h = Fn53289(m, g+38, l0, l1, l3, 0)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 32
		return h
	}
a:
	return 0
}
func Fn53315(m *base.Module, l0 int32) int32 {
	g := m.M
	var h, a, e, c, j, d, b, k, f i
	h = 0
	a = *I(p.Add(g, base.MemoryEA(m, 0, 14870640, 4)))
	if u(a) < 32769 {
		goto b
	}
	e = 4194304
c:
	if u(a) < 16385 {
		goto d
	}
	c = e
e:
	j = base.I32_div_u_s(c, a)
	if u(c) < u(a) {
		goto a
	}
	d = h
	b = 0
f:
	k = i(*B(p.Add(g, base.MemoryEA(m, v(u(l0+24+i(u(b)>>2))), 0, 1))))
	if i(u(k)>>(uint(d&6)%32))&1 == 0 {
		goto g
	}
	return b
b:
	e = 2097152
	goto c
d:
	c = 1048576
	goto e
a:
	return -1
g:
	f = b + 1
	if u(f) < u(j) {
		d = d + 2
		b = f
		goto f
	}
	goto a
	goto a
}
func Fn53364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+72)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn53382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, b, n, o, q, r, s, t, c i
	var w, x, y, z i
	_ = y
	d = Fn9639(m, l0+4, 1018763, 21)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn8123(m, d, f&131071)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9639(m, g, 1018785, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	b = l1 + 6
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	o = Fn8123(m, j, (l|n<<16)&131071)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9639(m, o, 1019516, 13)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, u(b))))
	c = 1
	w = Fn8113(m, r, i(u(t)>>(uint(c)%32))&c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, w, 747386, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return l0
	}
a:
	return 0
}
func Fn53649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+28)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn53657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+56)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn53723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, j, d, k, l, n i
	_, _ = g, l
	c = 0
	e = m.G0
	b = e - 160
	m.G0 = b
	f = base.I32_div_u_s(l0*100, l1)
	g = 18406548
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18406548), 4))), u(f))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(18406544), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(18406548), 4)))))
	*I(p.Add(a, u(b))) = j
	d = Fn53727(m, b+8, 3, 13953, b+4, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	l = Fn59015(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 160
		return
	}
a:
	return
}
func Fn53868(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, d, c, e, k, l, f, n i
	var o j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if h == 0 {
		goto a
	}
	d = 0
	c = d
	e = d
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 65
	*I(p.Add(a, v(u(b))+8)) = 513132
	o = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = o
	Fn58611(m, k+c, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = e + 1
	n = *I(p.Add(a, v(u(l0))+44))
	if u(f) < u(n) {
		c = c + 72
		e = f
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	return
}
func Fn53910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+112)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn53981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, k, e, f, l, n, o, q, g, h, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if c == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	d = 0
d:
	b = c
e:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if l2^base.B2i32(k&1 == 0) != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		g = d
		goto f
	}
	if l1 == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, f, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	g = o
f:
	if g == 0 {
		j = b
		goto h
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
	if h != 0 {
		b = h
		goto e
	}
b:
	j = 0
h:
	return j
c:
	d = -1
	goto d
g:
	return 0
}
func Fn53999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, e, f, k, g, c, h i
	j = m.G0
	b = j - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	d = 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn53971(m, b+d, e, f, (f-e)>>(uint(d)%32))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	g = *I(p.Add(a, v(u(b))+8))
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	m.G0 = b + 16
	if g == c {
		h = 0
	} else {
		h = (g-c)>>4*12 | 2
	}
	return h
}
func Fn54029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, j, r, k, h, c, a, d, s, l, t, n, w, o, q, e i
	var f i
	g = l0 + 4
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if j != 0 {
		goto d
	}
	e = g
	f = g
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	return f
d:
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	c = g
	d = j
	h = c
	a = d
b:
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = Fn9471(m, k, l)
	b = m.M
	if -1 < t {
		goto e
	}
	n = *I(p.Add(b, u(a)))
	if n != 0 {
		c = a
		d = n
		h = c
		a = d
		goto b
	}
	e = a
	f = a
	goto a
c:
	e = a
	f = o
	goto a
e:
	w = Fn9471(m, l, k)
	b = m.M
	if -1 < w {
		e = a
		f = h
		goto a
	}
	o = a + 4
	q = *I(p.Add(b, v(u(a))+4))
	if q != 0 {
		c = o
		d = q
		h = c
		a = d
		goto b
	}
	goto c
	goto c
}
func Fn54292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, f, d, x, y, L, h, N, z, O, j, P, k, l, Q, n i
	var A, o, R, S, T, U, V, q, W, r, s, t, X, w, C, g i
	var Y, Z, aa, ab, c, D, E, e, ac, ad, ae, af, F, ag, ah, G i
	var H i
	K = m.G0
	f = K - 16
	m.G0 = f
	d = f + 12
	x = f + 8
	y = l1 + 4
	if l2 == y {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = Fn9471(m, h, z)
	a = m.M
	if -1 < O {
		goto d
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == P {
		q = l2
		goto e
	}
	if j != 0 {
		goto f
	}
	k = l2
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k == Q {
		k = l
		goto g
	}
	o = l
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = Fn9471(m, S, U)
	a = m.M
	if -1 < V {
		goto b
	}
	q = o
e:
	if j != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l2
	c = l2
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if D != 0 {
		G = D
		H = 0
		goto j
	}
	E = 1
	e = Fn54030(m, l1, E, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto k
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, v(u(e))+8)) = ae
	*I(p.Add(a, u(c))) = e
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if F == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = F
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn13373(m, ag, e)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ah + 1
	G = e
	H = E
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(H)
	*I(p.Add(a, u(l0))) = G
	m.G0 = f + 16
	return
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l2
	c = x
	goto a
b:
	ab = Fn54029(m, l1, d, l3)
	a = m.M
	c = ab
	goto a
d:
	W = Fn9471(m, z, h)
	a = m.M
	if -1 < W {
		goto m
	}
	r = *I(p.Add(a, v(u(l2))+4))
	if r != 0 {
		goto n
	}
	s = l2
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != X {
		s = t
		goto o
	}
	g = t
p:
	if g == y {
		goto q
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	aa = Fn9471(m, h, Z)
	a = m.M
	if -1 < aa {
		goto b
	}
q:
	if r != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l2
	c = l2 + 4
	goto a
f:
	n = j
s:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if A != 0 {
		n = A
		goto s
	}
	o = n
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = q
	c = q + 4
	goto a
n:
	w = r
t:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if C != 0 {
		w = C
		goto t
	}
	g = w
	goto p
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = g
	c = g
	goto a
k:
	return
}
func Fn54315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, k, e, n, o, f, g, c, l i
	var q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	k = l2&-8 + 8
	q = j(*U(p.Add(a, v(u(d))+28)))
	if v(base.I64_extend_i32_u(h)+base.I64_extend_i32_u(k)) <= v(q) {
		f = d
		g = h
		goto a
	}
	e = Fn59052(m, l0, l2+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	c = 0
e:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+l2)), 0, 1))) = b(l)
	if l2 == l {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l1, l2)
b:
	return c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + k
	c = f + g
	goto e
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	f = e
	g = o
	goto a
c:
	return 0
}
func Fn54391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, b, h, k, e, c, l, n, o i
	var f j
	g = m.G0
	if l1 != 0 {
		d = l1
	} else {
		d = 64
	}
	b = Fn59055(m, 0, d, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		m.ExcPending = 0
		m.G0 = g
		Fn8954(m)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if b == 0 {
		} else {
			e = b + 16
			f = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = f
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = f
			c = b + 24
			l = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l
			*I(p.Add(a, u(e))) = b
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
			n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
			o = n + 1
			atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(o))
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
		return l0
	}
}
func Fn54793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var n, b, e, c, f, g, o, q, a, r, h, j, k, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	if l2 != 0 {
		goto a
	}
	l = 0
b:
	m.G0 = b + 16
	return l
a:
	e = l1 + l2
	c = l1
	f = 0
c:
	g = f + 1
	o = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 108, 4)))
	q = *I(p.Add(d, base.MemoryEA(m, v(u(o)), 40, 4)))
	a = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, c, e)
	d = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if a != 0 {
		goto e
	}
	h = 1
f:
	if 0 < a {
		goto g
	}
	j = h
h:
	k = c + j
	if u(k) < u(e) {
		c = k
		f = g
		goto c
	}
	l = g
	goto b
d:
	return 0
e:
	h = 0 - a
	goto f
g:
	j = a
	goto h
}
func Fn54957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, h, b, e, c i
	var k j
	d = 0
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	*J(p.Add(a, u(l0))) = 0
	if l1 == d {
		goto a
	}
	Fn54958(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+4))
	c = l1 << 2
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, e, i(0), c)
c:
	*I(p.Add(a, v(u(l0))+4)) = e + c
a:
	return l0
b:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	Fn9058(m, b)
	a = m.M
d:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	return 0
}
func Fn54999(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, b, h, k, l, f, c j
	var n, g, o, q, r, d i
	e = 9223372036854775807
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(l1) < v(b) {
		d = 0
		c = e
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+20))
	if n != 0 {
		d = 3804
		c = e
		goto a
	}
	g = l0 + 88
	o = i(*B(p.Add(a, u(l0))))
	if o != 0 {
		goto b
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if v(l1) < v(h) {
		goto b
	}
	Fn55074(m, g, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	k = *J(p.Add(a, v(u(l0))+40))
	f = k
d:
	d = 0
	c = f
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = c
	return d
b:
	l = Fn54996(m, g, b, l1, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = l
		goto d
	}
c:
	return 0
}
func Fn55133(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18409040))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18409040)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn9646(m, 18409028, 225246)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 23338, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18409040)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18409028
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18409040)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn55192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+8)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn55199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, n, g, o, q, h, r, c, k, l, s i
	var t j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if d == b {
		goto a
	}
	e = (d-b)<<7 + -1
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, v(u(l0))+16))
	g = f + n
	if e != g {
		c = g
		k = b
		l = f
		goto c
	}
	Fn55200(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, v(u(l0))+4))
	c = q + h
	k = r
	l = h
c:
	*I(p.Add(a, v(u(l0))+20)) = l + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(c)>>7)&33554428)), 0, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+c&511<<3)), 0, 8))) = t
	return
a:
	e = 0
	goto b
d:
	return
}
func Fn55316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, j, q, c, r, s, t, k, l, d, e, f, b, g, w, n i
	var o, x, y, z i
	if l3 < 2 {
		goto a
	}
	h = i(u(l3+-2) >> 1)
	j = l0 + h<<2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = l1 + -4
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = Fn55310(m, l2, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	k = *I(p.Add(a, u(c)))
	d = c
	f = h
	g = j
	l = d
	e = f
	b = g
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = w
	if e == 0 {
		goto d
	}
	n = i(u(e+-1) >> 1)
	o = l0 + n<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	y = Fn55310(m, l2, x, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		d = b
		f = n
		g = o
		l = d
		e = f
		b = g
		goto c
	}
d:
	*I(p.Add(a, u(b))) = k
a:
	return
b:
	return
}
func Fn55379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, c, g, h, j, k, l i
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	c = Fn58294(m, l1, l2, e, f, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	if c != 0 {
		goto b
	}
	Fn58989(m, 206535, 516019, 78)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = *I(p.Add(a, u(l0)))
	Fn55380(m, j, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	return
}
func Fn55779(m *base.Module, l0 int32) {
	a := m.M
	var s, t, h, c, w, x, k, y, z, A, l, d, e, f, g, n i
	var o, C, D, E i
	var q, r j
	Fn53886(m, l0, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = 1
	q = 0
	*J(p.Add(a, v(u(l0))+240)) = q
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(108), 4)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8))) = q
	*I(p.Add(a, v(u(l0))+252)) = t + -1
	h = *I(p.Add(a, v(u(l0))+100))
	if h == 0 {
		goto b
	}
	c = h
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if w&8 != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	k = i(u(x)>>13) & 1023
	if k == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 4)))
	z = *I(p.Add(a, v(u(c))+364))
	A = *I(p.Add(a, v(u(c))+360))
	l = k
	d = y
	e = z
	f = A
f:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = r
	g = 8
	n = l + -1
	if n != 0 {
		l = n
		d = d + g
		e = e + g
		f = f + g
		goto f
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 8))) = 4294967297
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if o != 0 {
		c = o
		goto c
	}
b:
	C = i(*B(p.Add(a, v(u(l0))+212)))
	D = C | 1
	*B(p.Add(a, v(u(l0))+212)) = b(D)
	Fn53889(m, l0, 2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
}
func Fn55843(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, h, f, g, c, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto c
	}
	b = d
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	h = *I(p.Add(a, u(b)))
	switch h + -2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	Fn9058(m, b)
	a = m.M
	if e != 0 {
		b = e
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	return
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, j)
	a = m.M
	Fn9058(m, c)
	a = m.M
	goto a
e:
	g = *I(p.Add(a, v(u(b))+12))
	if g == 0 {
		goto a
	}
	c = g
	goto b
f:
	f = *I(p.Add(a, v(u(b))+4))
	if f != 0 {
		c = f
		goto b
	}
	goto a
	goto a
}
func Fn56090(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 684, 4))) = 11170936
	*I(p.Add(a, v(u(l0))+552)) = 11170788
	*I(p.Add(a, u(l0))) = 11169988
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	*I(p.Add(a, v(u(l0))+692)) = b
	if c == b {
	} else {
		Fn9058(m, c+-16)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11149676
	*I(p.Add(a, v(u(l0))+552)) = 10266568
	d = Fn53112(m, l0+472)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = 9958364
	return l0
}
func Fn56169(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, d, k, b i
	var e, l, n j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if f != 0 {
		b = 0
		goto a
	}
	e = *J(p.Add(a, v(u(l0))+72))
	c = 0
	if e&16384 == 0 {
		d = c
		goto c
	}
	g = Fn56170(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	d = g ^ 1
c:
	if e&137456190640 != 16777216 {
		goto b
	}
	if d != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 8)))
	if l&34111488 == 0 {
		b = c
		goto a
	}
b:
	n = *J(p.Add(a, v(u(l0))+72))
	b = base.B2i32(n&137456190640 != 0)
a:
	return b
d:
	return 0
}
func Fn56353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = *I(p.Add(a, v(u(l0))+16))
	if u((d-b)>>2) <= u(l2) {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	f = base.I32_div_s(e-c, i(176))
	if u(f) <= u(l2) {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+l2<<2)), 0, 4)))
	h = Fn56354(m, c+l2*176, l1, g, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
c:
	Fn58989(m, 1468659, 512624, 136)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1468990, 512624, 133)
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
func Fn56378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d, h, f, b, j, g, k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	c = l0 + 252
	if e == c {
		goto a
	}
	d = e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l1 == h {
		goto c
	}
	f = *I(p.Add(a, v(u(d))+4))
	if f != c {
		d = f
		goto b
	}
a:
	b = Fn9012(m, 12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	g = *I(p.Add(a, v(u(l0))+252))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = b
	*I(p.Add(a, v(u(l0))+252)) = b
	*I(p.Add(a, u(b))) = g
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	*I(p.Add(a, v(u(l0))+260)) = k + 1
	return
c:
	return
d:
	return
}
func Fn56519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, c, o, d, q, r, s, t, w, e, f, g, x i
	var y, z, A, C, D, E, F, h i
	if l1 == 0 {
		goto b
	}
	j = Fn9478(m, l1)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	c = m.T0[n].(func(*base.Module, i, i, i, i) i)(m, l0, l1, j, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	s = q & (r ^ -1)
	*B(p.Add(a, u(d))) = b(s)
	return c
a:
	return h
b:
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == e {
		goto e
	}
	g = f + e
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	z = x | y
	*B(p.Add(a, u(g))) = b(z)
f:
	h = e
	goto a
c:
	return 0
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if t != 1 {
		h = c
		goto a
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(w)
	return c
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if A != 1 {
		goto g
	}
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(C)
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = F
g:
	goto f
}
func Fn56681(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, q, r, c, d, s, t, f, e, w, x i
	var g, h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 184, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 1))))
	l = i(*B(p.Add(a, v(u(b))+45)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if k|l|n|o != 0 {
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 49, 1))))
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 50, 1))))
		c = b + q<<8 + r
		d = 0
		for {
			s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
			f = s<<8 | t
			if u(d) < u(f) {
				e = f
			} else {
				e = d
			}
			w = i(*B(p.Add(a, v(u(c))+2)))
			x = i(*B(p.Add(a, v(u(c))+3)))
			g = w<<8 | x
			if g != 0 {
				c = b + g
				d = e
				continue
			}
			break
			break
		}
		h = e
	} else {
		h = 0
	}
	return h
}
func Fn56748(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, b, j, k, l, n, o, q, r, s, t i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = h + -704
	if u(c) < u(d) {
		goto b
	}
	b = d
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57543(m, f+696, g, b, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, n+54, b, 4, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn56714(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = s + b
	t = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = t - b
	return b
b:
	b = c
	goto c
a:
	return 0
}
func Fn56783(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, n, o, w, x, y, q, r, z, A, C, s, D, g i
	var k, E, F, G, t, K, L, N, l, O i
	var d j
	_, _ = w, z
	e = 0
	c = l0 + 8
	f = 1
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = d
	n = l0 + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(f)
	*I(p.Add(a, v(u(c))+1084)) = e
	*J(p.Add(a, v(u(c))+1076)) = d
	o = l0 + 572
	*I(p.Add(a, v(u(c))+548)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 4))) = e
	*I(p.Add(a, u(n))) = o
	w = 556
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	y = x + f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(y))
	*J(p.Add(a, u(c))) = d
	q = l0 + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = e
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = e
	r = l0 + 28
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, u(q))) = r
	z = 12
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	C = A + f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(C))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(e)
	*B(p.Add(a, v(u(c))+1090)) = b(e)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	D = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1100, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(s<<2+k)), 14862256, 1))))
	if E != 1 {
	} else {
		*I(p.Add(a, v(u(l0))+1108)) = k
	}
	if k != 2 {
		l = g
	} else {
		if s != 2 {
			l = g
		} else {
			F = i(*B(p.Add(a, v(u(c))+1090)))
			if F != 1 {
			} else {
				G = *I(p.Add(a, v(u(c))+1092))
				Fn57557(m, 18416520, G)
				a = m.M
				t = 0
				*I(p.Add(a, v(u(c))+1092)) = t
				*B(p.Add(a, v(u(c))+1090)) = b(t)
				K = *I(p.Add(a, v(u(c))+1100))
				if K != 2 {
				} else {
					*I(p.Add(a, v(u(c))+1100)) = 0
				}
			}
			*I(p.Add(a, v(u(l0))+1108)) = 2
			L = *I(p.Add(a, u(l0)))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
			l = N
		}
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1116, 4))) = O
	return c
}
func Fn56947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, k, l, d, e, f, n i
	var o j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = (l1 + 63) & -8
	o = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(h)) <= v(o) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, l0, l1+56)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	if f&7 == 0 {
		goto e
	}
	Fn58989(m, 1425640, 512797, 1112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + h
	f = d + e
	goto d
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = l
	goto a
b:
	return 0
e:
	return f
}
func Fn57017(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = d, f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 11176476
	*I(p.Add(a, u(l0))) = 11176456
	*I(p.Add(a, v(u(l0))+4)) = 11176664
	b = i(*S(p.Add(a, v(u(l0))+47)))
	if -1 < b {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+36))
	Fn9058(m, c)
	a = m.M
a:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	d = Fn8423(m, l0+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = Fn8075(m, l0+56)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return l0
	}
b:
	return 0
}
func Fn57102(m *base.Module, l0 int32, l1 int64, l2 int64) {
	var g u
	a := m.M
	var h, k, d, b, e, l, f j
	var c, n, o, q i
	h = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	k = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))))
	d = l1 + k
	if v(d) < v(l2) {
		goto a
	}
	b = l2
b:
	if v(b) <= v(l1) {
		goto c
	}
	e = b - l1
	c = base.I32_wrap_i64(l1)
d:
	g++
	if g&8191 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n+(o+-1)&c<<3, i(0), 8)))))
	if v(h) < v(l) {
		goto e
	}
	f = e + -1
	if f != 0 {
		e = f
		c = c + 1
		goto d
	}
c:
	return
a:
	b = d
	goto b
e:
	Fn58989(m, 310216, 340055, 450)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return
}
func Fn57133(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = e, k
	a = m.G0
	b = base.AtomicLoad32_8u(m, i(0), i(18411536))
	if b&1 != 0 {
		goto b
	}
	c = Fn8947(m, 18411536)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = Fn9646(m, 18411524, 226906)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	k = Fn9255(m, 23911, 0, 1024)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 18411536)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 18411524
a:
	return 0
c:
	g = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 18411536)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
}
func Fn57287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, d, g, h, j, e, k, l, n, c i
	_ = l
	f = m.G0
	a = f - 672
	m.G0 = a
	d = Fn57282(m, l0, 0, 512, a+160, 1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 10 {
		c = d
		goto b
	}
	h = Fn57286(m, a+160, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		c = 10
		goto b
	}
	e = Fn52838(m, a+8, 1, 13089)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	l = Fn59015(m, e)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 39
b:
	m.G0 = a + 672
	return c
a:
	return 0
}
func Fn57395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, d, l, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	c = 0
	Fn52178(m, 1138, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 1
c:
	m.G0 = b + 16
	return e
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	j = Fn9478(m, l1)
	a = m.M
	Fn15659(m, b+14, h, l1, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14, 1))))
	if d != 0 {
		goto d
	}
	*I(p.Add(a, u(b))) = l1
	Fn52178(m, 1227, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	e = d ^ 1
	goto c
a:
	return 0
}
func Fn57500(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, c, h, j, k, l, n, o i
	if l0 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn57500(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57500(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = 0
	*I(p.Add(a, v(u(l0))+28)) = c
	if b == c {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+16))
	o = *I(p.Add(a, v(u(l0))+24))
	Fn9018(m, n, o&2147483647)
	a = m.M
d:
	Fn9018(m, l0, 32)
	a = m.M
b:
	return
a:
	return
}
func Fn57532(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var z, aI, C, b, n, r, D, E, aJ, F, G, aK, aL, H, J, aM i
	var aN, aO, K, L, w, N, O, P, Q, R, aP, T, U, aQ, aR, V i
	var W, aS, aT, aU, e, f, X, c, o, s, Y, Z, aV, aa, ab, aW i
	var aX, ac, ad, aY, aZ, a0, ae, af, x, ag, ah, ai, aj, ak, a1, al i
	var am, a2, a3, an, ao, a4, a5, a6, g, h, a7, ap, d, q, t, aq i
	var ar, a8, as, at, a9, ba, au, av, bb, bc, bd, aw, ax, y, ay, az i
	var aA, aB, aC, be, aD, aE, bf, bg, aF, aG, bh, bi, bj, k, l, bk i
	var aH, A j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(z) < u(l1) {
		aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
		if aI == 255 {
			*I(p.Add(a, u(l0))) = z + 1
			X = 0
			c = *I(p.Add(a, u(l0)))
			if u(l1) <= u(c) {
				g = X
				h = X
			} else {
				o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				s = o & 255
				if o < 0 {
					if 4294967231 < u(o) {
						if 4294967263 < u(o) {
							if 4294967279 < u(o) {
								if 4294967287 < u(o) {
									if 4294967291 < u(o) {
										if 4294967293 < u(o) {
											an = 0
											ao = c + 4
											if u(l1) < u(ao) {
												g = an
												h = an
											} else {
												a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
												a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
												a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
												g = ao
												h = a4<<16 | a5<<8 | a6 | -16777216
											}
										} else {
											al = 0
											am = c + 3
											if u(l1) < u(am) {
												g = al
												h = al
											} else {
												a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
												a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
												g = am
												h = s<<16 | a2<<8 | a3 | -131072
											}
										}
									} else {
										aj = 0
										ak = c + 2
										if u(l1) < u(ak) {
											g = aj
											h = aj
										} else {
											a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
											g = ak
											h = s<<8 | a1 | -1024
										}
									}
								} else {
									ae = 0
									af = c + 5
									if u(l1) < u(af) {
										g = ae
										h = ae
									} else {
										x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
										ag = 24
										ah = 65280
										ai = 8
										g = af
										h = x<<(uint(ag)%32) | x&ah<<(uint(ai)%32) | (i(u(x)>>(uint(ai)%32))&ah | i(u(x)>>(uint(ag)%32)))
									}
								}
							} else {
								ac = 0
								ad = c + 4
								if u(l1) < u(ad) {
									g = ac
									h = ac
								} else {
									aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
									aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
									a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
									g = ad
									h = aY<<16 | s<<24&251658240 | aZ<<8 | a0
								}
							}
						} else {
							aa = 0
							ab = c + 3
							if u(l1) < u(ab) {
								g = aa
								h = aa
							} else {
								aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
								aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
								g = ab
								h = aW<<8 | s<<16&2031616 | aX
							}
						}
					} else {
						Y = 0
						Z = c + 2
						if u(l1) < u(Z) {
							g = Y
							h = Y
						} else {
							aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
							g = Z
							h = s<<8&16128 | aV
						}
					}
				} else {
					g = c + 1
					h = s
				}
			}
			*I(p.Add(a, u(l0))) = g
			aH = 0
			a7 = *I(p.Add(a, u(l0)))
			if a7 == 0 {
				A = aH
			} else {
				ap = 0
				d = *I(p.Add(a, u(l0)))
				if u(l1) <= u(d) {
					k = ap
					l = ap
				} else {
					q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
					t = q & 255
					if q < 0 {
						if 4294967231 < u(q) {
							if 4294967263 < u(q) {
								if 4294967279 < u(q) {
									if 4294967287 < u(q) {
										if 4294967291 < u(q) {
											if 4294967293 < u(q) {
												aF = 0
												aG = d + 4
												if u(l1) < u(aG) {
													k = aF
													l = aF
												} else {
													bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
													bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
													bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
													k = aG
													l = bh<<16 | bi<<8 | bj | -16777216
												}
											} else {
												aD = 0
												aE = d + 3
												if u(l1) < u(aE) {
													k = aD
													l = aD
												} else {
													bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
													bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
													k = aE
													l = t<<16 | bf<<8 | bg | -131072
												}
											}
										} else {
											aB = 0
											aC = d + 2
											if u(l1) < u(aC) {
												k = aB
												l = aB
											} else {
												be = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
												k = aC
												l = t<<8 | be | -1024
											}
										}
									} else {
										aw = 0
										ax = d + 5
										if u(l1) < u(ax) {
											k = aw
											l = aw
										} else {
											y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
											ay = 24
											az = 65280
											aA = 8
											k = ax
											l = y<<(uint(ay)%32) | y&az<<(uint(aA)%32) | (i(u(y)>>(uint(aA)%32))&az | i(u(y)>>(uint(ay)%32)))
										}
									}
								} else {
									au = 0
									av = d + 4
									if u(l1) < u(av) {
										k = au
										l = au
									} else {
										bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
										bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
										bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
										k = av
										l = bb<<16 | t<<24&251658240 | bc<<8 | bd
									}
								}
							} else {
								as = 0
								at = d + 3
								if u(l1) < u(at) {
									k = as
									l = as
								} else {
									a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
									ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
									k = at
									l = a9<<8 | t<<16&2031616 | ba
								}
							}
						} else {
							aq = 0
							ar = d + 2
							if u(l1) < u(ar) {
								k = aq
								l = aq
							} else {
								a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
								k = ar
								l = t<<8&16128 | a8
							}
						}
					} else {
						k = d + 1
						l = t
					}
				}
				*I(p.Add(a, u(l0))) = k
				bk = *I(p.Add(a, u(l0)))
				if bk == 0 {
					A = aH
				} else {
					A = base.I64_extend_i32_u(h)<<32 | base.I64_extend_i32_u(l)
				}
			}
			return A
		}
		C = 0
		b = *I(p.Add(a, u(l0)))
		if u(l1) <= u(b) {
			e = C
			f = C
		} else {
			n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
			r = n & 255
			if n < 0 {
				if 4294967231 < u(n) {
					if 4294967263 < u(n) {
						if 4294967279 < u(n) {
							if 4294967287 < u(n) {
								if 4294967291 < u(n) {
									if 4294967293 < u(n) {
										V = 0
										W = b + 4
										if u(l1) < u(W) {
											e = V
											f = V
										} else {
											aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
											aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
											aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
											e = W
											f = aS<<16 | aT<<8 | aU | -16777216
										}
									} else {
										T = 0
										U = b + 3
										if u(l1) < u(U) {
											e = T
											f = T
										} else {
											aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
											aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
											e = U
											f = r<<16 | aQ<<8 | aR | -131072
										}
									}
								} else {
									Q = 0
									R = b + 2
									if u(l1) < u(R) {
										e = Q
										f = Q
									} else {
										aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
										e = R
										f = r<<8 | aP | -1024
									}
								}
							} else {
								K = 0
								L = b + 5
								if u(l1) < u(L) {
									e = K
									f = K
								} else {
									w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
									N = 24
									O = 65280
									P = 8
									e = L
									f = w<<(uint(N)%32) | w&O<<(uint(P)%32) | (i(u(w)>>(uint(P)%32))&O | i(u(w)>>(uint(N)%32)))
								}
							}
						} else {
							H = 0
							J = b + 4
							if u(l1) < u(J) {
								e = H
								f = H
							} else {
								aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
								aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
								aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
								e = J
								f = aM<<16 | r<<24&251658240 | aN<<8 | aO
							}
						}
					} else {
						F = 0
						G = b + 3
						if u(l1) < u(G) {
							e = F
							f = F
						} else {
							aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
							aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
							e = G
							f = aK<<8 | r<<16&2031616 | aL
						}
					}
				} else {
					D = 0
					E = b + 2
					if u(l1) < u(E) {
						e = D
						f = D
					} else {
						aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
						e = E
						f = r<<8&16128 | aJ
					}
				}
			} else {
				e = b + 1
				f = r
			}
		}
		*I(p.Add(a, u(l0))) = e
		return base.I64_extend_i32_u(f)
	}
	*I(p.Add(a, u(l0))) = 0
	return 0
}
func Fn57732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = l1 + 2
	if u(l2) < u(b) {
		f = 0
		goto c
	}
	if l3 == 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	c = g<<8 | h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 184, 4)))
	if l0 == 15 {
		goto b
	}
	if l0 == 75 {
		goto b
	}
	if l0 != 43 {
		goto d
	}
b:
	e = -1
	Fn57733(m, d+c, l3, l4, e, e, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
a:
	f = b
c:
	return f
d:
	Fn57734(m, d+c, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
e:
	return 0
}
func Fn57907(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	d = m.G0
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto c
	}
	Fn57908(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if c == 0 {
		goto d
	}
	Fn9058(m, c+-16)
	a = m.M
d:
	Fn9058(m, b)
	a = m.M
	goto b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return l0
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	if f == 0 {
		goto f
	}
	Fn58989(m, 1087586, 517512, 348)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto e
g:
	return 0
}
func Fn57908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+108)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn58020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, g, e, c, d, h, q, r, j, s, t, w, k, f i
	var x i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < l {
		goto d
	}
	n = *I(p.Add(a, u(l0)))
	e = n
b:
	if i(u(e)>>4)&1 != 0 {
		goto a
	}
	c = l1
	d = l2
e:
	h = Fn9380(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	switch h + 1 {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	if d == 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(h)
	j = -1
	s = *I(p.Add(a, v(u(l0))+72))
	if j < s {
		goto h
	}
	t = *I(p.Add(a, u(l0)))
	f = t
c:
	if i(u(f)>>4)&1 == 0 {
		c = c + 1
		d = d + j
		goto e
	}
a:
	x = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 28
	return 100
d:
	o = Fn9369(m, l0)
	a = m.M
	g = *I(p.Add(a, u(l0)))
	if o == 0 {
		e = g
		goto b
	}
	Fn9370(m, l0)
	a = m.M
	e = g
	goto b
g:
	if d != 1 {
		goto a
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(r)
	return 10
f:
	return 0
h:
	w = Fn9369(m, l0)
	a = m.M
	k = *I(p.Add(a, u(l0)))
	if w == 0 {
		f = k
		goto c
	}
	Fn9370(m, l0)
	a = m.M
	f = k
	goto c
}
func Fn58098(m *base.Module) int32 {
	c := m.M
	var a, e, f, g, d, h, j i
	a = Fn9055(m, 160)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != 0 {
		base.MemoryFill(m, a, i(0), i(160))
		*J(p.Add(c, base.MemoryEA(m, v(u(a)), 84, 8))) = 0
		f = 1
		*B(p.Add(c, v(u(a))+80)) = b(f)
		g = 0
		*B(p.Add(c, base.MemoryEA(m, v(u(a+92)), 0, 1))) = b(g)
		base.MemoryFill(m, a+96, i(0), i(60))
		return a
	}
	d = Fn9036(m, 4)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = 9706628
	Fn9040(m, d, 9706744, 3542)
	c = m.M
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
func Fn58183(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, d, j, c, e, k, l i
	f = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == 0 {
		goto c
	}
	Fn58989(m, 203216, 340653, 222)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = d
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn59057(m, b, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto e
	}
b:
	return l0
d:
	return 0
}
func Fn58608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+60)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn58785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+24)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn58882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+76)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn58997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, g, e, d, h i
	c = Fn9060(m, 1, 28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	b = Fn9060(m, 1, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	*I(p.Add(a, u(c))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b
	*I(p.Add(a, v(u(b))+4)) = b
	d = Fn9060(m, e, 20)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = b
		*I(p.Add(a, u(d))) = 1
		*I(p.Add(a, v(u(c))+4)) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
		*I(p.Add(a, v(u(d))+4)) = b
		*I(p.Add(a, v(u(c))+12)) = l1
		return c
	}
a:
	return 0
}
func Fn59058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h i
	_ = e
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if d == 0 {
		Fn58989(m, 1084711, 337996, 398)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		if c == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b
		}
		if b == 0 {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
		}
		*J(p.Add(a, v(u(l1))+8)) = 0
		e = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		g = f + -1
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(g))
		return
	}
}
func Fn59066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d, f, g, b, h, k, l, n, o i
	var q j
	e = m.G0
	c = e - 16
	m.G0 = c
	d = Fn59067(m, c+8, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(d))) = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = b
	*J(p.Add(a, u(l0))) = q
	if b == 0 {
		goto b
	}
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(-1))))
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	m.T0[l].(func(*base.Module, i))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn7929(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn59139(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var d, h, k, b, l, n, o, q, r, s, t, c, w, x, e, y i
	var f, g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	if d != 0 {
		c = d
		goto b
	}
	h = Fn59411(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn59262(m, h, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+268)) = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < n {
		g = l1
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+16))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	m.T0[r].(func(*base.Module, i, i, i))(m, b, o, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+268))
	c = t
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 60, 4)))
	e = m.T0[x].(func(*base.Module, i, i) i)(m, c, base.I32_wrap_i64(l1))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == -1 {
		goto d
	}
	f = base.I64_extend_i32_s(e)
e:
	g = f
c:
	return g
a:
	return 0
d:
	f = l1
	goto e
}
func Fn59143(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d j
	var e i
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = c
	*J(p.Add(a, v(u(l0))+72)) = c
	*J(p.Add(a, v(u(l0))+56)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = c
	*J(p.Add(a, v(u(l0))+128)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 8))) = 42949672960000
	e = 0
	*H(p.Add(a, v(u(l0))+144)) = h(e)
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	d = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l0))+96)) = d
	*J(p.Add(a, v(u(l0))+48)) = d
	*J(p.Add(a, v(u(l0))+80)) = d
	*J(p.Add(a, v(u(l0))+64)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = c
	return l0
}
func Fn59316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, j, k, d, e, l, f, n, g, o, h i
	if u(l1) < 61 {
		h = l1
		goto a
	}
	if l1 != 61 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = 1
	*I(p.Add(a, v(u(l0))+4)) = b + c
	j = *I(p.Add(a, u(l0)))
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+b<<(uint(c)%32))), 0, 2))))
	return k & 32767
a:
	return h
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = 2
	*I(p.Add(a, v(u(l0))+4)) = d + e
	l = *I(p.Add(a, u(l0)))
	f = l + d<<1
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	g = 32767
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+e)), 0, 2))))
	h = n&g<<15 | l1<<30&1073741824 | o&g
	goto a
}
func Fn59333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, n, o, q, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	k = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if l != 0 {
		goto d
	}
	c = 1
	goto b
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	Fn59325(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn59326(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o ^ 1
	goto b
}
func Fn59517(m *base.Module) int32 {
	a := m.M
	var f, c, g, h, j, e, d, l, n, o, b i
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525708, 4)))
	if c == f {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*I(p.Add(a, k[58])) = e
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18525712, 4)))
	if d == e {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	b = 0
	*I(p.Add(a, k[59])) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18525720), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(18525728), 4))), u(b))
	return 1
a:
	return 0
}
func Fn59531(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, J, q, d, c, r, s, e, t, w, f, g, x, y, z, A i
	var C, j, K, h, k, D, E, l, L, n, N, O, F, P, o, Q i
	var R, S i
	_ = K
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < G {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l1 == J {
		goto b
	}
	q = 0
	d = l0 + 24
	c = *I(p.Add(a, v(u(l0))+8))
	r = d + c<<2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if l1 < s {
		n = q
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+12))
	t = d + e<<2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w < l1 {
		n = q
		goto c
	}
	if l1 != s {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	l = r
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = L
	n = 1
c:
	if n != 0 {
		goto b
	}
	N = Fn59527(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if N == 0 {
		goto a
	}
b:
	F = *I(p.Add(a, v(u(l0))+16))
	if l1 != F {
		goto g
	}
	Fn59529(m, l0, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	return
a:
	return
f:
	if l1 == w {
		goto h
	}
	if c == e {
		D = c
		goto i
	}
	f = c
	g = e
j:
	if g < f {
		goto k
	}
	x = 0
l:
	y = 2
	z = base.I32_div_s(f+g+x, y)
	A = 127
	C = z & A
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+C<<(uint(y)%32))), 0, 4)))
	K = base.B2i32(l1 < j)
	if l1 < j {
		goto m
	}
	h = (z + 1) & A
n:
	if l1 < j {
		goto o
	}
	k = g
p:
	if h != k {
		f = h
		g = k
		goto j
	}
	D = h
i:
	E = (D + -1) & 127
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = E
	l = d + E<<2
	goto d
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = e
	l = t
	goto d
k:
	x = 128
	goto l
m:
	h = f
	goto n
o:
	k = C
	goto p
e:
	return
g:
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 136, 4))) = F
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 192, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+R<<1+536)), 0, 2))))
	*I(p.Add(a, v(u(o))+140)) = S
	goto a
}
func Fn59596(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r i
	_, _, _, _, _ = f, h, k, n, q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256160
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 764, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn60245(m, l0+612)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn60245(m, l0+460)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn60245(m, l0+308)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn60245(m, l0+156)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 11256124
	q = Fn60245(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
a:
	return 0
}
func Fn59617(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, c, h, j, l, n, o i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11257436
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn60048(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b == 11206224 {
		goto b
	}
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == g {
		goto d
	}
	h = *I(p.Add(a, k[60]))
	m.T0[c].(func(*base.Module, i, i))(m, h, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	n = Fn59641(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	return n
d:
	Fn9058(m, b)
	a = m.M
	goto b
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn59716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, c, e, b, h, f, j, k, l, n i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < g {
		goto a
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if d&17 != 0 {
		goto b
	}
	c = base.I32_extend16_s(d)
	if c&2 == 0 {
		goto c
	}
	b = l1 + 6
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c < 0 {
		goto e
	}
	f = c >> 5
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 80, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, b, b+f<<1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	return (l - b) >> 1
a:
	return 0
b:
	*I(p.Add(a, u(l2))) = 1
	goto a
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if e != 0 {
		b = e
		goto d
	}
	goto b
e:
	f = h
	goto f
g:
	return 0
}
func Fn59745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d, e, f, g, h, k, l, n, o, q i
	var b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 < c {
		goto b
	}
	if l4 == 0 {
		goto c
	}
	if l1&8192 != 0 {
		goto d
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+16)), 0, 8))) = b
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Fn59312(m, l4, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	if l1&16384 != 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	m.T0[k].(func(*base.Module, i, i, i))(m, l3, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	m.T0[o].(func(*base.Module, i))(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn59777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q i
	var r j
	_, _, _ = e, g, o
	c = m.G0
	a = c - 112
	m.G0 = a
	base.MemoryFill(m, a, i(0), i(112))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn60469(m, d, l2, a, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn59773(m, l0, a, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < k {
		goto b
	}
	Fn60451(m, a, 1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
b:
	m.G0 = a + 112
	return
a:
	return
c:
	n = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = Fn59774(m, l0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn59911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, f, n, g, o, q, r, c, s, h, j, d, t, b i
	e = -1
	if l1 == 0 {
		b = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < l {
		b = e
		goto a
	}
	if u(l0) < 1114112 {
		goto c
	}
	*I(p.Add(a, u(l1))) = 1
	return -1
a:
	return b
c:
	f = 0
	if 55295 < u(l0) {
		goto d
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11403440, 2))))
	c = n<<2 + l0&31
b:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1)), 11403440, 2))))
	h = *I(p.Add(a, base.MemoryEA(m, v(u((f+s)<<2+i(k[61]))), 0, 4)))
	j = h & 1023
	d = h & 4095
	if 1024 <= u(d) {
		goto e
	}
	return j
d:
	if 65535 < u(l0) {
		goto f
	}
	if u(l0) < 56320 {
		goto g
	}
	g = 0
h:
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+i(u(l0)>>4)&268435454)), 11403440, 2))))
	c = o<<2 + l0&31
	goto b
f:
	if 1114111 < u(l0) {
		c = 5364
		goto b
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11407600, 2))))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+q<<1)), 11403440, 2))))
	c = r<<2 + l0&31
	goto b
g:
	g = 640
	goto h
e:
	if u(d) < 2048 {
		b = f
		goto a
	}
	if u(d) < 3072 {
		b = 1
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(j<<1)), 11354736, 2))))
	b = t
	goto a
}
func Fn59968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, f, g, c, d, h, j, e, q, r, s, t, b, k, l, n i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o != 0 {
		n = l1
		goto a
	}
	f = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = l1
	d = f + g<<2
	h = g + 1
	j = 0
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if e == 0 {
		b = c
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	s = m.T0[r].(func(*base.Module, i, i) i)(m, e, c-j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	b = s
c:
	k = 1
	l = h + -1
	if k < l {
		c = b
		d = d + -4
		h = l
		j = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	n = b
a:
	return n
d:
	return 0
}
func Fn59987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, B, n, o, q, r, s, e, h, b, c, C, t, w, x i
	var f, y, z, D, A, j, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g < 0 {
		goto g
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if l1 != B {
		goto h
	}
	n = d + 2
	*I(p.Add(a, v(u(l0))+8)) = n
	*I(p.Add(a, v(u(l0))+12)) = g + -1
	o = 1
	if g != 0 {
		l = o
		goto a
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if u(q) < 64 {
		l = o
		goto a
	}
	return i(u(q)>>15) ^ 3
a:
	return l
g:
	s = d + 2
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if u(e) < 48 {
		y = e
		z = s
		goto c
	}
	h = e & 63
	b = e
	c = s
i:
	if 63 < u(b) {
		goto j
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if l1 != C {
		goto d
	}
	t = c + 2
	*I(p.Add(a, v(u(l0))+8)) = t
	*I(p.Add(a, v(u(l0))+12)) = b + -49
	w = 1
	if b != 48 {
		j = w
		goto b
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if u(x) < 64 {
		j = w
		goto b
	}
	k = i(u(x)>>15) ^ 3
e:
	l = k
	goto a
h:
	r = 0
	*I(p.Add(a, v(u(l0))+8)) = r
	return r
b:
	k = j
	goto e
d:
	A = 0
	*I(p.Add(a, v(u(l0))+8)) = A
	j = A
	goto b
c:
	D = Fn59990(m, l0, z, y, l1)
	a = m.M
	k = D
	goto e
k:
	y = h
	z = f
	goto c
j:
	if 32767 < u(b) {
		goto d
	}
	if u(b) < 16448 {
		f = c
		goto f
	}
	if 32703 < u(b) {
		goto l
	}
	f = c + 2
f:
	if base.B2i32(u(h) < 48) == 0 {
		b = h
		c = f
		goto i
	}
	goto k
l:
	f = c + 4
	goto f
}
func Fn60062(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, l, e, f, g, n, h, c, o, j, k i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == 0 {
		goto a
	}
	b = 0
b:
	l = i(*H(p.Add(d, base.MemoryEA(m, v(u(a+b)), 0, 2))))
	if l != 0 {
		b = b + 2
		goto b
	}
	e = b + 0
	f = 1
	g = e >> (uint(f) % 32)
	n = base.I32_div_s(g+-32, i(32))
	if g < f {
		goto a
	}
	h = 0
	c = a
c:
	o = i(*H(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 2))))
	j = h*37 + o
	k = c + (n<<1 + 2)
	if u(k) < u(e+a) {
		h = j
		c = k
		goto c
	}
	return j
a:
	return 0
}
func Fn60167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, F, o, G, q, r, e, J, f, s, t, w, K, b, x, L i
	var g, y, z, c, h, j, A, k, N, O, B, C, l, D, E, d i
	var P, Q, R i
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = l2 + l3<<(uint(n)%32)
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	q = l3 + n
	r = G
	e = o + 2
c:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	f = r*37 + J
	s = q + 1
	if s < F+l3 {
		q = s
		r = f
		e = e + 2
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+8))
	K = base.I32_rem_u_s(f, w+-1)
	b = K + 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+b<<2)), 0, 4)))
	if x != 0 {
		goto d
	}
	E = b
e:
	d = E ^ -1
b:
	if !(0 <= d) {
		return -1
	}
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+d<<2)), 0, 4)))
	return P&R + -1
d:
	L = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+20))
	y = 1
	z = *I(p.Add(a, v(u(l0))+16))
	c = b
	h = x
f:
	if h&(z^-1) != f<<(uint(L)%32) {
		goto a
	}
	if g < 1 {
		goto g
	}
	j = l2 + l3<<(uint(y)%32)
	A = g + y
	k = l1 + -2 + h&z<<1
h:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 2))))
	if N != O {
		goto a
	}
	B = 2
	C = A + -1
	if C <= 1 {
		d = c
		goto b
	}
	j = j + B
	A = C
	k = k + B
	goto h
i:
	E = l
	goto e
a:
	l = base.I32_rem_s(c+b, w)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t+l<<2)), 0, 4)))
	if D != 0 {
		c = l
		h = D
		goto f
	}
	goto i
g:
	if g == 0 {
		d = c
		goto b
	}
	goto a
	goto a
}
func Fn60192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, z, b, j, k, A, B, c, l, n, C, D, o, q, r, s i
	var E, t, d, F, G, H, w, e, J, f, K, x, L, N, y, O i
	var P, g i
	_ = K
	h = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = 2
	A = base.I32_div_s(j, k)
	if j < k {
		r = h
		goto c
	}
	B = *I(p.Add(a, v(u(l0))+8))
	c = B
	l = A
	n = 0
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = C + n - D
	q = l + -1
	if q != 0 {
		c = c + 8
		l = q
		n = o
		goto d
	}
	r = o
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if s == 0 {
		t = h
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = E
e:
	if t+r < 30 {
		g = l0
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	d = Fn60209(m, 34, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+12))
	if 0 < G {
		g = l0
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+16))
	w = 2
	e = base.I32_div_s(H, w)
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = base.I32_div_s(J, w)
	K = base.B2i32(f < e)
	if f < e {
		goto f
	}
	x = l0
g:
	L = Fn60278(m, l1, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f < e {
		goto h
	}
	y = d
i:
	O = Fn60278(m, L, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = O
b:
	m.G0 = b + 16
	return g
a:
	return 0
f:
	x = d
	goto g
h:
	y = l0
	goto i
}
func Fn60199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, e, n, f, g, c, o, h, j, q, k, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = l + l1
	*I(p.Add(a, v(u(l0))+16)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = i(*T(p.Add(a, v(u(b))+4)))
	if f < 0 {
		goto c
	}
	g = f >> 5
d:
	if e == g {
		*I(p.Add(a, v(u(l0))+12)) = 0
		return
	}
a:
	return
b:
	c = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = o + l1
	*I(p.Add(a, v(u(c))+4)) = h
	j = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = i(*T(p.Add(a, v(u(j))+4)))
	if k < 0 {
		goto e
	}
	d = k >> 5
f:
	if h <= d {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d
	goto a
c:
	g = n
	goto d
e:
	d = q
	goto f
}
func Fn60226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, k, b, l, d, n, e, f, o, q, r, s, g, h, j, t i
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = Fn60027(m, l, c, c, c, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d < 0 {
		goto b
	}
	e = d
	f = 0
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	m.T0[q].(func(*base.Module, i, i))(m, o, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+4))
	g = e + 1
	h = 0
	j = Fn60027(m, s, g, h, h, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if -1 < j {
		e = j
		f = g
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn60361(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, f, a, g, j, d, k, l, e i
	b = l1
	f = m.G0
	a = f - 16
	m.G0 = a
	if 65535 < u(b) {
		goto a
	}
	*H(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 2))) = h(b)
	d = 1
b:
	k = Fn60342(m, l0, a+12, 0, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = k
d:
	m.G0 = a + 16
	return e
a:
	if 1114111 < u(b) {
		e = l0
		goto d
	}
	g = b&1023 | 56320
	*H(p.Add(c, base.MemoryEA(m, v(u(a)), 14, 2))) = h(g)
	j = i(u(b)>>10) + -10304
	*H(p.Add(c, v(u(a))+12)) = h(j)
	d = 2
	goto b
c:
	return 0
}
func Fn60425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, f, l, n, g, b, h, j, c i
	a = 11516656
	e = -2
c:
	f = 0
	l = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 4)))
	if l1 < l {
		c = f
		goto a
	}
	n = *I(p.Add(d, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if l1 < n {
		goto b
	}
	g = e + 2
	if 7 < u(g) {
		goto d
	}
	a = a + 8
	e = g
	goto c
a:
	return c
d:
	if l1 < 8706 {
		c = f
		goto a
	}
	b = -48
e:
	h = *I(p.Add(d, base.MemoryEA(m, v(u(b+i(k[62]))), 0, 4)))
	j = base.B2i32(l1 == h)
	if l1 == h {
		c = j
		goto a
	}
	if b != 0 {
		b = b + 4
		goto e
	}
	c = j
	goto a
b:
	return 1
	goto b
}
func Fn60498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, j, k, b, l, f, g i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c < h {
		g = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d&-268435456 != 805306368 {
		goto b
	}
	e = d & 268435455
	if e != 0 {
		goto c
	}
	b = 11533088
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return b + 4
a:
	return g
b:
	*I(p.Add(a, u(l2))) = 17
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	g = f
	goto a
c:
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = k + e<<2
	goto d
}
func Fn60501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, j, k, b, l, f, g i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c < h {
		g = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d&-268435456 != -536870912 {
		goto b
	}
	e = d & 268435455
	if e != 0 {
		goto c
	}
	b = 11533096
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return b + 4
a:
	return g
b:
	*I(p.Add(a, u(l2))) = 17
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	g = f
	goto a
c:
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = k + e<<2
	goto d
}
func Fn60502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, j, k, b, l, f, g i
	c = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c < h {
		g = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d&-268435456 != 268435456 {
		goto b
	}
	e = d & 268435455
	if e != 0 {
		goto c
	}
	b = 11533096
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	return b + 4
a:
	return g
b:
	*I(p.Add(a, u(l2))) = 17
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	g = f
	goto a
c:
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = k + e<<2
	goto d
}
func Fn60622(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, j i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11535540
	Fn60623(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 11206224 {
		goto b
	}
	f = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if c == f {
		goto c
	}
	g = *I(p.Add(a, k[60]))
	m.T0[c].(func(*base.Module, i, i))(m, g, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+12)) = 0
	return l0
c:
	Fn9058(m, b)
	a = m.M
	goto b
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn60655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, n, o, q, e, r, f, s, t, c, d, g, h, k i
	var w j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b < 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b <= l {
		e = b
		goto d
	}
c:
	n = Fn60656(m, l0, b, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l1))+4))
	e = q
d:
	Fn60657(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+4))
	if f < 1 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	c = s
	d = t
	g = f
e:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = w
	h = 8
	k = g + -1
	if k != 0 {
		c = c + h
		d = d + h
		g = k
		goto e
	}
b:
	return
a:
	return
}
func Fn60661(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, h, k, l, c, n, d, e j
	var b, f i
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	h = *J(p.Add(a, u(l0)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = base.I64_rotl(g, j(7)) + base.I64_rotl(h, j(1)) + base.I64_rotl(k, j(12)) + base.I64_rotl(l, j(18))
	b = 0
	for {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8)))
		d = -7046029288634856825
		e = (base.I64_rotl(n*-4417276706812531889, j(31))*d^c)*d + -8796714831421723037
		f = b + 8
		if f != 32 {
			c = e
			b = f
			continue
		}
		break
		break
	}
	return e
}
func Fn60667(m *base.Module, l0 int32, l1 int64, l2 int32) {
	c := m.M
	var f, e, g, a, k, l, n, o, q, r i
	var d, s j
	_, _ = q, s
	f = l2
	e = 0
	g = m.G0
	a = g - 48
	m.G0 = a
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+18)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+26)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 10, 8))) = d
	*J(p.Add(c, v(u(a))+2)) = l1
	k = 510
	*H(p.Add(c, u(a))) = h(k)
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 34, 1))) = b(f)
	s = Fn52220(m, l0, d, e, e)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn52246(m, l0, a, 35, 0)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 35 {
		goto b
	}
	q = Fn52238(m, l0, 16)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	return
a:
	return
}
func Fn60684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, h, k, l, c, n, f, o, q, d, r, g i
	var s, t, w j
	_, _ = q, r
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if b == 0 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2048, 8)))
	*J(p.Add(a, v(u(b))+2048)) = s + 1
a:
	h = Fn60670(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h != 0 {
		g = -1
		goto c
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*J(p.Add(a, v(u(l0))+96)) = t + -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	c = l + 536
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if n&15 != 0 {
		goto d
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto e
	}
d:
	q = Fn9547(m, c, 0)
	a = m.M
e:
	d = *I(p.Add(a, v(u(l0))+508))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 680, 8)))
	*J(p.Add(a, v(u(d))+680)) = w + -1
	r = Fn9550(m, d+536)
	a = m.M
	g = 0
c:
	return g
b:
	return 0
}
func Fn60687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, b, d, h, e i
	var k, l, n, o j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 676, 1))))
	if g == 0 {
		c = *I(p.Add(a, v(u(l0))+8))
		if c == 0 {
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
			if b == 0 {
			} else {
				k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2104, 8)))
				*J(p.Add(a, v(u(b))+2104)) = k + 1
			}
		}
		l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 8)))
		*J(p.Add(a, v(u(l0))+512)) = l
		n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
		if base.B2i32(n == 0) == 0 {
			d = Fn60671(m, l0, l1)
			a = m.M
			h = m.ExcPending
			if h != 0 {
				return 0
			}
			if d != 0 {
				e = d
			} else {
				o = *J(p.Add(a, v(u(l0))+96))
				*J(p.Add(a, v(u(l0))+96)) = o + 1
				e = 0
			}
			return e
		}
		return 137
	}
	return 145
}
func Fn60946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, j, k, l, n, o i
	_ = l
	d = m.G0
	b = d - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = Fn60908(m, e, b+28, l1+l2, b+8, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+8))
	j = *I(p.Add(a, v(u(b))+12))
	k = *I(p.Add(a, v(u(l0))+4))
	l = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, h, j, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if o == 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return 0
a:
	return 0
}
func Fn61097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, aO, c, aP, aq, aQ, aR, aS, aT, ar, n, aU, aV, aW, aX, Y i
	var o, q, Z, aa, ab, ac, as, at, aY, al, au, av, aZ, ad, am, ae i
	var a0, af, an, r, ag, V, W, X, ah, ai, a1, aj, ak, aw, ax, ay i
	var az, ao i
	var a2, a3, a4, C, d, e, f, g, h, k, l, D, E, F, G, H j
	var K, L, N, O, aA, aB, aC, aD, aE, aF, aG, P, aH, aI, aJ, aK j
	var aL, aM, aN, Q, s, t, w, x, y, z, A, R, S, T, U j
	ap = 0
	aO = m.G0
	c = aO - 4912
	m.G0 = c
	aP = i(*B(p.Add(a, base.MemoryEA(m, 0, 18527630, 1))))
	if aP != 0 {
		ao = ap
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
	if l2 == 0 {
		goto e
	}
	aQ = Fn52216(m, l0, c, aq, 0, 4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ == 0 {
		goto c
	}
f:
	ao = 1
a:
	m.G0 = c + 4912
	return ao
c:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(l1))) = a2
	ar = 16
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(c+ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+ar)), 0, 8))) = a3
	n = 8
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8))) = a4
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 25, 1))))
	*I(p.Add(a, v(u(l1))+196)) = aU<<(uint(n)%32) | aV
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 1))))
	*B(p.Add(a, v(u(l1))+200)) = b(aW)
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	*I(p.Add(a, v(u(l1))+192)) = aX
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8)))
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	*J(p.Add(a, v(u(l1))+24)) = C<<(uint(d)%64) | C&e<<(uint(f)%64) | (C&g<<(uint(h)%64) | C&k<<(uint(l)%64)) | (j(v(C)>>(uint(l)%64))&k | j(v(C)>>(uint(h)%64))&g | (j(v(C)>>(uint(f)%64))&e | j(v(C)>>(uint(d)%64))))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 8)))
	*J(p.Add(a, v(u(l1))+32)) = D<<(uint(d)%64) | D&e<<(uint(f)%64) | (D&g<<(uint(h)%64) | D&k<<(uint(l)%64)) | (j(v(D)>>(uint(l)%64))&k | j(v(D)>>(uint(h)%64))&g | (j(v(D)>>(uint(f)%64))&e | j(v(D)>>(uint(d)%64))))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8)))
	*J(p.Add(a, v(u(l1))+80)) = E<<(uint(d)%64) | E&e<<(uint(f)%64) | (E&g<<(uint(h)%64) | E&k<<(uint(l)%64)) | (j(v(E)>>(uint(l)%64))&k | j(v(E)>>(uint(h)%64))&g | (j(v(E)>>(uint(f)%64))&e | j(v(E)>>(uint(d)%64))))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8)))
	*J(p.Add(a, v(u(l1))+88)) = F<<(uint(d)%64) | F&e<<(uint(f)%64) | (F&g<<(uint(h)%64) | F&k<<(uint(l)%64)) | (j(v(F)>>(uint(l)%64))&k | j(v(F)>>(uint(h)%64))&g | (j(v(F)>>(uint(f)%64))&e | j(v(F)>>(uint(d)%64))))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 8)))
	*J(p.Add(a, v(u(l1))+56)) = G<<(uint(d)%64) | G&e<<(uint(f)%64) | (G&g<<(uint(h)%64) | G&k<<(uint(l)%64)) | (j(v(G)>>(uint(l)%64))&k | j(v(G)>>(uint(h)%64))&g | (j(v(G)>>(uint(f)%64))&e | j(v(G)>>(uint(d)%64))))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8)))
	*J(p.Add(a, v(u(l1))+64)) = H<<(uint(d)%64) | H&e<<(uint(f)%64) | (H&g<<(uint(h)%64) | H&k<<(uint(l)%64)) | (j(v(H)>>(uint(l)%64))&k | j(v(H)>>(uint(h)%64))&g | (j(v(H)>>(uint(f)%64))&e | j(v(H)>>(uint(d)%64))))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8)))
	*J(p.Add(a, v(u(l1))+40)) = K<<(uint(d)%64) | K&e<<(uint(f)%64) | (K&g<<(uint(h)%64) | K&k<<(uint(l)%64)) | (j(v(K)>>(uint(l)%64))&k | j(v(K)>>(uint(h)%64))&g | (j(v(K)>>(uint(f)%64))&e | j(v(K)>>(uint(d)%64))))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 8)))
	*J(p.Add(a, v(u(l1))+48)) = L<<(uint(d)%64) | L&e<<(uint(f)%64) | (L&g<<(uint(h)%64) | L&k<<(uint(l)%64)) | (j(v(L)>>(uint(l)%64))&k | j(v(L)>>(uint(h)%64))&g | (j(v(L)>>(uint(f)%64))&e | j(v(L)>>(uint(d)%64))))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8)))
	*J(p.Add(a, v(u(l1))+96)) = N<<(uint(d)%64) | N&e<<(uint(f)%64) | (N&g<<(uint(h)%64) | N&k<<(uint(l)%64)) | (j(v(N)>>(uint(l)%64))&k | j(v(N)>>(uint(h)%64))&g | (j(v(N)>>(uint(f)%64))&e | j(v(N)>>(uint(d)%64))))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	o = 24
	q = 65280
	*I(p.Add(a, v(u(l1))+72)) = Y<<(uint(o)%32) | Y&q<<(uint(n)%32) | (i(u(Y)>>(uint(n)%32))&q | i(u(Y)>>(uint(o)%32)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	*I(p.Add(a, v(u(l1))+104)) = Z<<(uint(o)%32) | Z&q<<(uint(n)%32) | (i(u(Z)>>(uint(n)%32))&q | i(u(Z)>>(uint(o)%32)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	*I(p.Add(a, v(u(l1))+108)) = aa<<(uint(o)%32) | aa&q<<(uint(n)%32) | (i(u(aa)>>(uint(n)%32))&q | i(u(aa)>>(uint(o)%32)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	*I(p.Add(a, v(u(l1))+116)) = ab<<(uint(o)%32) | ab&q<<(uint(n)%32) | (i(u(ab)>>(uint(n)%32))&q | i(u(ab)>>(uint(o)%32)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	*I(p.Add(a, v(u(l1))+112)) = ac<<(uint(o)%32) | ac&q<<(uint(n)%32) | (i(u(ac)>>(uint(n)%32))&q | i(u(ac)>>(uint(o)%32)))
	as = i(*B(p.Add(a, v(u(l1))+14)))
	at = i(*B(p.Add(a, v(u(l1))+15)))
	aY = *I(p.Add(a, v(u(l1))+204))
	al = c + aY
	au = i(*B(p.Add(a, v(u(l1))+21)))
	av = i(*B(p.Add(a, v(u(l1))+18)))
	if av != 0 {
		goto g
	}
	ae = al + 124
h:
	if au == 0 {
		r = ae
		goto i
	}
	a0 = *I(p.Add(a, v(u(l1))+128))
	af = 0
j:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(ae+af)), 0, 8)))
	aH = 56
	aI = 65280
	aJ = 40
	aK = 16711680
	aL = 24
	aM = 4278190080
	aN = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(a0+af)), 0, 8))) = P<<(uint(aH)%64) | P&aI<<(uint(aJ)%64) | (P&aK<<(uint(aL)%64) | P&aM<<(uint(aN)%64)) | (j(v(P)>>(uint(aN)%64))&aM | j(v(P)>>(uint(aL)%64))&aK | (j(v(P)>>(uint(aJ)%64))&aI | j(v(P)>>(uint(aH)%64))))
	an = af + 8
	if au<<3 != an {
		af = an
		goto j
	}
	r = ae + an
i:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, v(u(l1))+144)) = ag<<(uint(V)%32) | ag&W<<(uint(X)%32) | (i(u(ag)>>(uint(X)%32))&W | i(u(ag)>>(uint(V)%32)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	*I(p.Add(a, v(u(l1))+148)) = ah<<(uint(V)%32) | ah&W<<(uint(X)%32) | (i(u(ah)>>(uint(X)%32))&W | i(u(ah)>>(uint(V)%32)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, v(u(l1))+164)) = ai<<(uint(V)%32) | ai&W<<(uint(X)%32) | (i(u(ai)>>(uint(X)%32))&W | i(u(ai)>>(uint(V)%32)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 8)))
	s = 56
	t = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	*J(p.Add(a, v(u(l1))+152)) = Q<<(uint(s)%64) | Q&t<<(uint(w)%64) | (Q&x<<(uint(y)%64) | Q&z<<(uint(A)%64)) | (j(v(Q)>>(uint(A)%64))&z | j(v(Q)>>(uint(y)%64))&x | (j(v(Q)>>(uint(w)%64))&t | j(v(Q)>>(uint(s)%64))))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 8)))
	*J(p.Add(a, v(u(l1))+168)) = R<<(uint(s)%64) | R&t<<(uint(w)%64) | (R&x<<(uint(y)%64) | R&z<<(uint(A)%64)) | (j(v(R)>>(uint(A)%64))&z | j(v(R)>>(uint(y)%64))&x | (j(v(R)>>(uint(w)%64))&t | j(v(R)>>(uint(s)%64))))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 8)))
	*J(p.Add(a, v(u(l1))+176)) = S<<(uint(s)%64) | S&t<<(uint(w)%64) | (S&x<<(uint(y)%64) | S&z<<(uint(A)%64)) | (j(v(S)>>(uint(A)%64))&z | j(v(S)>>(uint(y)%64))&x | (j(v(S)>>(uint(w)%64))&t | j(v(S)>>(uint(s)%64))))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 8)))
	*J(p.Add(a, v(u(l1))+184)) = T<<(uint(s)%64) | T&t<<(uint(w)%64) | (T&x<<(uint(y)%64) | T&z<<(uint(A)%64)) | (j(v(T)>>(uint(A)%64))&z | j(v(T)>>(uint(y)%64))&x | (j(v(T)>>(uint(w)%64))&t | j(v(T)>>(uint(s)%64))))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 8)))
	*J(p.Add(a, v(u(l1))+136)) = U<<(uint(s)%64) | U&t<<(uint(w)%64) | (U&x<<(uint(y)%64) | U&z<<(uint(A)%64)) | (j(v(U)>>(uint(A)%64))&z | j(v(U)>>(uint(y)%64))&x | (j(v(U)>>(uint(w)%64))&t | j(v(U)>>(uint(s)%64))))
	if as<<(uint(n)%32)|at != 0 {
		goto k
	}
d:
	ao = ap
	goto a
e:
	aS = Fn52218(m, l0, c, aq, 4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		goto f
	}
	goto c
b:
	return 0
g:
	aZ = *I(p.Add(a, v(u(l1))+124))
	ad = 0
l:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(al+ad+124)), 0, 8)))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ+ad)), 0, 8))) = O<<(uint(aA)%64) | O&aB<<(uint(aC)%64) | (O&aD<<(uint(aE)%64) | O&aF<<(uint(aG)%64)) | (j(v(O)>>(uint(aG)%64))&aF | j(v(O)>>(uint(aE)%64))&aD | (j(v(O)>>(uint(aC)%64))&aB | j(v(O)>>(uint(aA)%64))))
	am = ad + 8
	if av<<3 != am {
		ad = am
		goto l
	}
	ae = al + am + 124
	goto h
k:
	a1 = *I(p.Add(a, v(u(l1))+120))
	aj = 0
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r+aj+52)), 0, 4)))
	aw = 24
	ax = 65280
	ay = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a1+aj)), 0, 4))) = ak<<(uint(aw)%32) | ak&ax<<(uint(ay)%32) | (i(u(ak)>>(uint(ay)%32))&ax | i(u(ak)>>(uint(aw)%32)))
	az = aj + 4
	if as<<10|at<<2 != az {
		aj = az
		goto m
	}
	goto d
	goto d
}
func Fn61102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, e, d, l, f, n, g, o, q, r i
	j = m.G0
	c = j - 16
	m.G0 = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(k)
	e = i(*H(p.Add(a, u(l1))))
	d = 8
	l = e<<(uint(d)%32) | i(u(e)>>(uint(d)%32))
	*H(p.Add(a, v(u(c))+9)) = h(l)
	f = i(*H(p.Add(a, v(u(l1))+2)))
	n = f<<(uint(d)%32) | i(u(f)>>(uint(d)%32))
	*H(p.Add(a, v(u(c))+11)) = h(n)
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	o = g<<(uint(d)%32) | i(u(g)>>(uint(d)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))) = h(o)
	q = Fn52246(m, l0, c+9, 7, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	m.G0 = c + 16
	return base.B2i32(q != 0)
}
func Fn61201(m *base.Module, l0 int32) {
	a := m.M
	var d, e, n, f, b, g, h, o, j, q, r, s, c, k, t, w i
	var l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if d == 0 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 304, 4)))
	if n == 0 {
		l = d
		goto b
	}
	f = 0
	b = f
	g = e
	h = f
c:
	o = *I(p.Add(a, v(u(l0))+96))
	j = o + b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if q == 0 {
		c = g
		goto d
	}
	Fn52310(m, j, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	s = *I(p.Add(a, u(l0)))
	c = s
d:
	k = h + 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4)))
	if u(k) < u(t) {
		b = b + 352
		g = c
		h = k
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+96))
	l = w
b:
	Fn9058(m, l)
	a = m.M
	*I(p.Add(a, v(u(l0))+96)) = 0
a:
	return
e:
	return
}
func Fn61259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, g, c, k, l, n, o, h, q, r, f, s, t, d i
	var w j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if e == 0 {
		goto b
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 2136, 8)))
	*J(p.Add(a, v(u(e))+2136)) = w + 1
b:
	g = 165
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if k == 0 {
		d = g
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if l == 0 {
		d = g
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	if n == 0 {
		f = c
		goto c
	}
	o = *I(p.Add(a, v(u(b))+56))
	if l1 != o {
		f = c
		goto c
	}
	h = Fn14727(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if h != 0 {
		d = h
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+472))
	f = r
c:
	s = Fn61324(m, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	d = s
a:
	return d
d:
	return 0
}
func Fn61357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, g, h, d, j, k i
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 == 131 {
		goto c
	}
	if l1 != 164 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	*I(p.Add(a, u(b))) = f
	Fn52178(m, 1682, 0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	Fn14736(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
c:
	d = 0
	Fn52178(m, 1683, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
}
func Fn61359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, e, g, h, j, k, l, b, n, o, q, r i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+508))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+512)) = e
	b = e
c:
	*I(p.Add(a, v(u(l0))+276)) = l1
	if b != 0 {
		goto d
	}
	return 128
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *I(p.Add(a, v(u(l0))+512))
		b = l
		goto c
	}
a:
	return 0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn61377(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, h, j, e, f, k i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if -1 < g {
			} else {
				h = *I(p.Add(a, v(u(b))+8))
				j = *I(p.Add(a, v(u(b))+16))
				Fn9018(m, h, j&2147483647)
				a = m.M
			}
			Fn9018(m, b, 24)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		k = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, k<<2)
		a = m.M
	}
	return l0
}
func Fn61448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, w, x, y, c, d, e, f, q, z, r, A, s, C, D i
	var E, g, h, k, l, t i
	var F, G, H, K j
	if l0 == 0 {
		return 1
	}
	if l1 != 0 {
		goto j
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(464), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1408), 4)))))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = F
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = w
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = G
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = x
	y = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 644, 1))) = b(y)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(l2))+640)) = c
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, l2+592, l0+3776, c)
a:
	d = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(l2))+124)) = d
	if d == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, l2+28, l0+1412, d)
b:
	e = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(l2))+384)) = e
	if e == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, l2+128, l0+1512, e)
c:
	f = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(l2))+580)) = f
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l2+388, l0+1968, f)
d:
	q = 1
	if o&3 != 2 {
		r = q
		goto k
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1408), 4)))))
	r = base.B2i32(o != z)
k:
	if n&3 != 2 {
		t = q
		goto e
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(464), 4)))))
	if n == A {
		goto l
	}
	s = 1
m:
	return s
e:
	return t
j:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = H
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = C
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = K
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = D
	E = i(*B(p.Add(a, v(u(l0))+540)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 644, 1))) = b(E)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3824, 4)))
	*I(p.Add(a, v(u(l2))+640)) = g
	if g == 0 {
		goto f
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, l2+592, l0+3776, g)
f:
	h = *I(p.Add(a, v(u(l0))+1508))
	*I(p.Add(a, v(u(l2))+124)) = h
	if h == 0 {
		goto g
	}
	if h == 0 {
		goto g
	}
	base.MemoryCopy(m, l2+28, l0+1412, h)
g:
	k = *I(p.Add(a, v(u(l0))+1768))
	*I(p.Add(a, v(u(l2))+384)) = k
	if k == 0 {
		goto h
	}
	if k == 0 {
		goto h
	}
	base.MemoryCopy(m, l2+128, l0+1512, k)
h:
	l = *I(p.Add(a, v(u(l0))+2160))
	*I(p.Add(a, v(u(l2))+580)) = l
	if l == 0 {
		goto i
	}
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, l2+388, l0+1968, l)
i:
	t = 0
	goto e
l:
	s = r
	goto m
}
func Fn61602(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y, z, A, B, C i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, e, f, h, j, l, n, q, r, t, u, w, x, z, A, C
	a = base.AtomicLoad32_8u(m, l0, i(0))
	if a != 1 {
	} else {
		b = 1
		base.AtomicStore32_8(m, l1, i(0), b)
		c = 4
		d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4)))))
		e = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(d)))
		f = 8
		g = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(8), 4)))))
		h = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(g)))
		j = 12
		k = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(12), 4)))))
		l = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(k)))
		n = 16
		o = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(16), 4)))))
		q = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(o)))
		r = 20
		s = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(20), 4)))))
		t = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(s)))
		u = 24
		v = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4)))))
		w = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(v)))
		x = 28
		y = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4)))))
		z = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(y)))
		A = 32
		B = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(32), 4)))))
		C = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(B)))
	}
	return
}
func Fn61753(m *base.Module) {
	var l u
	a := m.M
	var c, b, n, f, o, q, g, d, e, h, j, k i
	_ = n
	c = 0
	for {
		l++
		if l&4095 == 0 {
			base.SpinRelax()
		}
		b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c<<2, i(18574988), 4)))))
		if b == 0 {
		} else {
			n = 68
			f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(68), 4)))))
			q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4)))))
			g = o + q*3904
			if u(g) <= u(f) {
			} else {
				d = f
				for {
					e = 408
					for {
						*I(p.Add(a, base.MemoryEA(m, v(u(d+e+216)), 0, 4))) = 0
						h = e + 136
						if u(h) < 1224 {
							e = h
							continue
						}
						break
						break
					}
					j = d + 3904
					if u(j) < u(g) {
						d = j
						continue
					}
					break
					break
				}
			}
		}
		k = c + 1
		if k != 256 {
			c = k
			continue
		}
		break
		break
	}
	return
}
func Fn61887(m *base.Module, l0 int32) {
	a := m.M
	var g, f, c, h, j, l, n, o, d, e i
	g = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if u(c) < u(f) {
		d = g
		e = g
		goto a
	}
	h = 0
	j = *I(p.Add(a, k[63]))
	if u(f+j<<8) <= u(c) {
		goto b
	}
	if c == 0 {
		goto b
	}
	if (c-f)&255 != 0 {
		d = h
		e = 0
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	n = i(*B(p.Add(a, k[64])))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	d = l & n & 1
	e = o
a:
	*B(p.Add(a, v(u(l0))+8)) = b(e)
	*B(p.Add(a, u(l0))) = b(d)
	return
b:
	d = h
	e = 0
	goto a
}
func Fn62193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, c, d, e, k, l i
	var n, o j
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	*I(p.Add(a, v(u(b))+12)) = 11545348
	base.MemoryFill(m, l1, i(0), i(1056))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if g != 1 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 4, 4)))
		c = 0
		for {
			d = h + c
			n = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			o = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40+c)), 0, 8)))
			*J(p.Add(a, u(d))) = n + o
			e = c + 8
			if e != 392 {
				c = e
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	*I(p.Add(a, v(u(b))+20)) = 11546736
	*I(p.Add(a, v(u(b))+24)) = b + 12
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, k, b+20)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn62873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, s, R, n, t, o, w, S, T, c, V, x, W, y, z, d i
	var A, C, e, D, E, X, Y, F, G, f i
	var q, H, K, g, L, Z, h, r, N, O, k, P, aa, l, ab, ac j
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as j
	var at, au, av, aw, ax j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	if s == 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, R, l1, s)
e:
	n = 134
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(t)>>8)&16777212, i(18642268), 4)))))
	if o == 0 {
		f = n
		goto a
	}
	w = t & 1023
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(S) <= u(w) {
		f = n
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	c = T + w*704
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if V&3 != 2 {
		f = n
		goto a
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(l0))+24)) = b(W)
	y = l0 + 28
	z = c + 16
	if y == z {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	if 191 < u(d+-1) {
		goto f
	}
	*I(p.Add(a, v(u(l0))+220)) = d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, y, z, d)
b:
	A = l0 + 224
	C = c + 212
	if A == C {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 4)))
	if 191 < u(e+-1) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+416)) = e
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, A, C, e)
c:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8)))
	*J(p.Add(a, v(u(l0))+424)) = q
	D = *I(p.Add(a, v(u(l0))+12))
	if q == 0 {
		goto d
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8)))
	if v(K) < v(H) {
		goto d
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, v(u(l0))+456)) = g * K
	*J(p.Add(a, v(u(l0))+440)) = g * H
	L = *J(p.Add(a, v(u(c))+632))
	*J(p.Add(a, v(u(l0))+432)) = g * L
	Z = base.I64_div_u_s(L, q)
	*J(p.Add(a, v(u(l0))+448)) = g * Z
h:
	E = l0 + 464
	r = *J(p.Add(a, v(u(c))+408))
	if r == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = r
	N = *J(p.Add(a, v(u(c))+424))
	O = *J(p.Add(a, v(u(c))+432))
	if v(O) < v(N) {
		goto j
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, v(u(l0))+496)) = k * O
	*J(p.Add(a, v(u(l0))+480)) = k * N
	P = *J(p.Add(a, v(u(c))+416))
	*J(p.Add(a, v(u(l0))+472)) = k * P
	aa = base.I64_div_u_s(P, r)
	*J(p.Add(a, v(u(l0))+488)) = k * aa
k:
	ab = *J(p.Add(a, v(u(c))+440))
	*J(p.Add(a, v(u(l0))+504)) = ab
	ac = *J(p.Add(a, v(u(c))+448))
	*J(p.Add(a, v(u(l0))+512)) = ac
	ad = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(l0))+520)) = ad
	ae = *J(p.Add(a, v(u(c))+472))
	*J(p.Add(a, v(u(l0))+536)) = ae
	af = *J(p.Add(a, v(u(c))+480))
	*J(p.Add(a, v(u(l0))+544)) = af
	ag = *J(p.Add(a, v(u(c))+488))
	*J(p.Add(a, v(u(l0))+552)) = ag
	ah = *J(p.Add(a, v(u(c))+496))
	*J(p.Add(a, v(u(l0))+560)) = ah
	ai = *J(p.Add(a, v(u(c))+504))
	*J(p.Add(a, v(u(l0))+568)) = ai
	aj = *J(p.Add(a, v(u(c))+464))
	*J(p.Add(a, v(u(l0))+528)) = aj * 1000000
	ak = *J(p.Add(a, v(u(c))+512))
	*J(p.Add(a, v(u(l0))+576)) = ak
	al = *J(p.Add(a, v(u(c))+520))
	*J(p.Add(a, v(u(l0))+584)) = al
	am = *J(p.Add(a, v(u(c))+528))
	*J(p.Add(a, v(u(l0))+592)) = am
	an = *J(p.Add(a, v(u(c))+536))
	*J(p.Add(a, v(u(l0))+600)) = an
	ao = *J(p.Add(a, v(u(c))+544))
	*J(p.Add(a, v(u(l0))+608)) = ao
	ap = *J(p.Add(a, v(u(c))+552))
	*J(p.Add(a, v(u(l0))+616)) = ap
	aq = *J(p.Add(a, v(u(c))+560))
	*J(p.Add(a, v(u(l0))+624)) = aq
	ar = *J(p.Add(a, v(u(c))+568))
	*J(p.Add(a, v(u(l0))+632)) = ar
	as = *J(p.Add(a, v(u(c))+576))
	*J(p.Add(a, v(u(l0))+640)) = as
	at = *J(p.Add(a, v(u(c))+584))
	*J(p.Add(a, v(u(l0))+648)) = at
	au = *J(p.Add(a, v(u(c))+592))
	*J(p.Add(a, v(u(l0))+656)) = au * 1000
	av = *J(p.Add(a, v(u(c))+600))
	*J(p.Add(a, v(u(l0))+664)) = av
	aw = *J(p.Add(a, v(u(c))+608))
	*J(p.Add(a, v(u(l0))+672)) = aw
	ax = *J(p.Add(a, v(u(c))+616))
	*J(p.Add(a, v(u(l0))+680)) = ax
l:
	if x&3 != 2 {
		G = 134
		goto m
	}
	X = 0
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if x == Y {
		goto n
	}
	F = 134
o:
	G = F
m:
	f = G
a:
	return f
f:
	*I(p.Add(a, v(u(l0))+220)) = 0
	goto b
g:
	*I(p.Add(a, v(u(l0))+416)) = 0
	goto c
d:
	h = 0
	*J(p.Add(a, v(u(l0))+432)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = h
	goto h
i:
	base.MemoryFill(m, E, i(0), i(224))
	goto l
j:
	l = 0
	*J(p.Add(a, v(u(l0))+472)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+480)), 0, 8))) = l
	goto k
n:
	F = X
	goto o
}
func Fn62997(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, j, k, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	*I(p.Add(a, v(u(l0))+176)) = b
	if b != 1 {
		goto a
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, c, 18700992)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	Fn62994(m, l0, 18700992)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+180)) = k + 1
	return 0
a:
	return 137
d:
	d = *I(p.Add(a, v(u(l0))+176))
	*I(p.Add(a, v(u(l0))+176)) = d + 1
	if d == 0 {
		goto c
	}
	goto a
b:
	return 0
}
func Fn63186(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn9012(m, 368)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15046964
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 280, 4))) = d
	*I(p.Add(c, u(a))) = 11559368
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 360, 4))) = d
	*J(p.Add(c, v(u(a))+352)) = 4294967297
	*J(p.Add(c, v(u(a))+344)) = 1
	*J(p.Add(c, v(u(a))+336)) = 4294967296
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 336
	return a
}
func Fn63218(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn9012(m, 208)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15047220
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(c, u(a))) = 11559784
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 4))) = d
	*J(p.Add(c, v(u(a))+192)) = 4294967297
	*J(p.Add(c, v(u(a))+184)) = 1
	*J(p.Add(c, v(u(a))+176)) = 4294967296
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 176
	return a
}
func Fn63264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, o, C, h, q, j, r, D, E, c, F, G, s, e, l, b i
	var H, J, t, w, f, n, K, L, N, x, y, O, P, z, Q, R i
	var S, T, A, d, g i
	_ = G
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	if o == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, C, l1, o)
e:
	h = 134
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4)))
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(q)>>10)&4194300, i(18548668), 4)))))
	if j == 0 {
		g = h
		goto b
	}
	r = q & 4095
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	if u(D) <= u(r) {
		g = h
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	c = E + r*704
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if F&3 != 2 {
		g = h
		goto b
	}
	G = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	e = 134
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4)))
	if u(b) < u(l) {
		d = e
		goto a
	}
	H = *I(p.Add(a, k[65]))
	if u(l+H*320) <= u(b) {
		d = e
		goto a
	}
	J = base.I32_rem_u_s(b-l, i(320))
	if b == 0 {
		d = e
		goto a
	}
	if J != 0 {
		d = e
		goto a
	}
	t = l0 + 20
	w = c + 24
	if t == w {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+536))
	if 511 < u(f+-1) {
		goto f
	}
	*I(p.Add(a, v(u(l0))+532)) = f
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, t, w, f)
c:
	n = b + 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if K != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+536)) = n
d:
	z = 128
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n+z)), 0, 4)))
	*I(p.Add(a, v(u(l0))+540)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 4)))
	*I(p.Add(a, v(u(l0))+544)) = R
	if s&3 != 2 {
		d = e
		goto a
	}
	S = 0
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if s == T {
		goto i
	}
	A = 134
j:
	d = A
a:
	g = d
b:
	return g
f:
	*I(p.Add(a, v(u(l0))+532)) = 0
	goto c
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	N = Fn27273(m)
	a = m.M
	x = *I(p.Add(a, v(u(b))+156))
	if u(N+-1) < u(L) {
		goto k
	}
	y = n
l:
	*I(p.Add(a, v(u(l0))+536)) = y
	if x == 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(b))+164))
	P = Fn27273(m)
	a = m.M
	if u(P+-1) < u(O) {
		z = 136
		goto h
	}
	goto d
k:
	y = x
	goto l
i:
	A = S
	goto j
}
func Fn63298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, q, C, h, r, l, s, D, E, b, F, G, t, e, n, c i
	var H, K, f, w, o, L, N, O, x, y, P, Q, z, R, S, T i
	var V, A, d, g i
	var W j
	_ = G
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	if q == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, C, l1, q)
e:
	h = 134
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 752, 4)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(r)>>10)&4194300, i(18548668), 4)))))
	if l == 0 {
		g = h
		goto b
	}
	s = r & 4095
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(D) <= u(s) {
		g = h
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	b = E + s*704
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if F&3 != 2 {
		g = h
		goto b
	}
	G = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	e = 134
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4)))
	if u(c) < u(n) {
		d = e
		goto a
	}
	H = *I(p.Add(a, k[65]))
	if u(n+H*320) <= u(c) {
		d = e
		goto a
	}
	K = base.I32_rem_u_s(c-n, i(320))
	if c == 0 {
		d = e
		goto a
	}
	if K != 0 {
		d = e
		goto a
	}
	if l0 == b {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+536))
	if 511 < u(f+-1) {
		goto f
	}
	*I(p.Add(a, v(u(l0))+536)) = f
	if f == 0 {
		goto c
	}
	w = 24
	base.MemoryCopy(m, l0+w, b+w, f)
c:
	o = c + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if L != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+540)) = o
d:
	z = 128
h:
	W = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+552)) = W
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o+z)), 0, 4)))
	*I(p.Add(a, v(u(l0))+544)) = R
	S = *I(p.Add(a, v(u(l0))+12))
	Fn63281(m, l0+560, S, b+552)
	a = m.M
	if t&3 != 2 {
		d = e
		goto a
	}
	T = 0
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if t == V {
		goto i
	}
	A = 134
j:
	d = A
a:
	g = d
b:
	return g
f:
	*I(p.Add(a, v(u(l0))+536)) = 0
	goto c
g:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	O = Fn27273(m)
	a = m.M
	x = *I(p.Add(a, v(u(c))+156))
	if u(O+-1) < u(N) {
		goto k
	}
	y = o
l:
	*I(p.Add(a, v(u(l0))+540)) = y
	if x == 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(c))+164))
	Q = Fn27273(m)
	a = m.M
	if u(Q+-1) < u(P) {
		z = 136
		goto h
	}
	goto d
k:
	y = x
	goto l
i:
	A = T
	goto j
}
func Fn63490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>8)&16777212, i(18570712), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 1023
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g<<9
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = Fn63489(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	b = q
a:
	return b
c:
	return 0
}
func Fn63638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, A, aa, s, C, t, D, ab, ac, c, ad, E, d, e, ae, F i
	var G, f, H, K, g, af, w, L, ag, ah, N, O, h i
	var ai, aj, ak, al, x, P, Q, k, R, am, l, y, S, T, n, V j
	var an, o, z, W, X, q, Y, ao, r, ap, aq, ar, as, at, au, av j
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL j
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	if A == 0 {
		goto h
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, aa, l1, A)
h:
	s = 134
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2824, 4)))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(C)>>8)&16777212, i(18536824), 4)))))
	if t == 0 {
		h = s
		goto a
	}
	D = C & 1023
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	if u(ab) <= u(D) {
		h = s
		goto a
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	c = ac + D*1984
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ad&3 != 2 {
		h = s
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, v(u(l0))+32)) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1256, 8)))
	*J(p.Add(a, v(u(l0))+2096)) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1264, 8)))
	*J(p.Add(a, v(u(l0))+2104)) = al
	d = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(l0))+1064)) = d
	if d < 1 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+40, c+32, d)
d:
	e = *I(p.Add(a, v(u(c))+1252))
	*I(p.Add(a, v(u(l0))+2092)) = e
	if e < 1 {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+1068, c+228, e)
e:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 1))))
	*B(p.Add(a, v(u(l0))+2112)) = b(ae)
	F = l0 + 2312
	G = c + 1472
	if F == G {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1664, 4)))
	if 191 < u(f+-1) {
		goto i
	}
	*I(p.Add(a, v(u(l0))+2504)) = f
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, F, G, f)
b:
	H = l0 + 2116
	K = c + 1276
	if H == K {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 4)))
	if 191 < u(g+-1) {
		goto j
	}
	*I(p.Add(a, v(u(l0))+2308)) = g
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, H, K, g)
c:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1736, 1))))
	*B(p.Add(a, v(u(l0))+2592)) = b(af)
	x = *J(p.Add(a, v(u(c))+1672))
	*J(p.Add(a, v(u(l0))+2512)) = x
	w = *I(p.Add(a, v(u(l0))+12))
	if x == 0 {
		goto f
	}
	P = *J(p.Add(a, v(u(c))+1688))
	Q = *J(p.Add(a, v(u(c))+1696))
	if v(Q) < v(P) {
		goto f
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2544)) = k * Q
	*J(p.Add(a, v(u(l0))+2528)) = k * P
	R = *J(p.Add(a, v(u(c))+1680))
	*J(p.Add(a, v(u(l0))+2520)) = k * R
	am = base.I64_div_u_s(R, x)
	*J(p.Add(a, v(u(l0))+2536)) = k * am
k:
	y = *J(p.Add(a, v(u(c))+1704))
	*J(p.Add(a, v(u(l0))+2552)) = y
	if y == 0 {
		goto g
	}
	S = *J(p.Add(a, v(u(c))+1720))
	T = *J(p.Add(a, v(u(c))+1728))
	if v(T) < v(S) {
		goto g
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2584)) = n * T
	*J(p.Add(a, v(u(l0))+2568)) = n * S
	V = *J(p.Add(a, v(u(c))+1712))
	*J(p.Add(a, v(u(l0))+2560)) = n * V
	an = base.I64_div_u_s(V, y)
	*J(p.Add(a, v(u(l0))+2576)) = n * an
l:
	L = l0 + 2600
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1744, 8)))
	if z == 0 {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = z
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1760, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1768, 8)))
	if v(X) < v(W) {
		goto n
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2632)) = q * X
	*J(p.Add(a, v(u(l0))+2616)) = q * W
	Y = *J(p.Add(a, v(u(c))+1752))
	*J(p.Add(a, v(u(l0))+2608)) = q * Y
	ao = base.I64_div_u_s(Y, z)
	*J(p.Add(a, v(u(l0))+2624)) = q * ao
o:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1776, 8)))
	*J(p.Add(a, v(u(l0))+2640)) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1784, 8)))
	*J(p.Add(a, v(u(l0))+2648)) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1792, 8)))
	*J(p.Add(a, v(u(l0))+2656)) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1808, 8)))
	*J(p.Add(a, v(u(l0))+2672)) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1816, 8)))
	*J(p.Add(a, v(u(l0))+2680)) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 8)))
	*J(p.Add(a, v(u(l0))+2688)) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1832, 8)))
	*J(p.Add(a, v(u(l0))+2696)) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1840, 8)))
	*J(p.Add(a, v(u(l0))+2704)) = aw
	ax = *J(p.Add(a, v(u(c))+1800))
	*J(p.Add(a, v(u(l0))+2664)) = ax * 1000000
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1848, 8)))
	*J(p.Add(a, v(u(l0))+2712)) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1856, 8)))
	*J(p.Add(a, v(u(l0))+2720)) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1864, 8)))
	*J(p.Add(a, v(u(l0))+2728)) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1872, 8)))
	*J(p.Add(a, v(u(l0))+2736)) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1880, 8)))
	*J(p.Add(a, v(u(l0))+2744)) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1888, 8)))
	*J(p.Add(a, v(u(l0))+2752)) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1896, 8)))
	*J(p.Add(a, v(u(l0))+2760)) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1904, 8)))
	*J(p.Add(a, v(u(l0))+2768)) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1912, 8)))
	*J(p.Add(a, v(u(l0))+2776)) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1920, 8)))
	*J(p.Add(a, v(u(l0))+2784)) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1928, 8)))
	*J(p.Add(a, v(u(l0))+2792)) = aI * 1000
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1936, 8)))
	*J(p.Add(a, v(u(l0))+2800)) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1944, 8)))
	*J(p.Add(a, v(u(l0))+2808)) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1952, 8)))
	*J(p.Add(a, v(u(l0))+2816)) = aL
p:
	if E&3 != 2 {
		O = 134
		goto q
	}
	ag = 0
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if E == ah {
		goto r
	}
	N = 134
s:
	O = N
q:
	h = O
a:
	return h
i:
	*I(p.Add(a, v(u(l0))+2504)) = 0
	goto b
j:
	*I(p.Add(a, v(u(l0))+2308)) = 0
	goto c
f:
	l = 0
	*J(p.Add(a, v(u(l0))+2520)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2544)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2536)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2528)), 0, 8))) = l
	goto k
g:
	o = 0
	*J(p.Add(a, v(u(l0))+2560)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2584)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2576)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2568)), 0, 8))) = o
	goto l
m:
	base.MemoryFill(m, L, i(0), i(224))
	goto p
n:
	r = 0
	*J(p.Add(a, v(u(l0))+2608)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2632)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2624)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2616)), 0, 8))) = r
	goto o
r:
	N = ag
	goto s
}
func Fn63694(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d i
	var e j
	a = Fn9012(m, 272)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = e
	*I(p.Add(c, v(u(a))+4)) = 15050420
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 260, 8))) = e
	d = 0
	*B(p.Add(c, v(u(a))+256)) = b(d)
	*J(p.Add(c, v(u(a))+248)) = e
	*B(p.Add(c, v(u(a))+236)) = b(d)
	*I(p.Add(c, v(u(a))+232)) = d
	*I(p.Add(c, v(u(a))+228)) = 15060140
	*I(p.Add(c, v(u(a))+224)) = d
	*J(p.Add(c, v(u(a))+216)) = e
	*I(p.Add(c, u(a))) = 11566396
	*I(p.Add(c, v(u(a))+8)) = a + 260
	return a
}
func Fn63893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, j, A, g, k, h, l, B, C, b, D, n, o, q, r, c i
	var s, d, t, w, e, E, F, x, y, f i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if j == 0 {
	} else {
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, A, l1, j)
	}
	g = 134
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(k)>>5)&134217724, i(18528244), 4)))))
	if h == 0 {
		f = g
	} else {
		l = k & 127
		B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
		if u(B) <= u(l) {
			f = g
		} else {
			C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
			b = C + l<<9
			D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
			if D&3 != 2 {
				f = g
			} else {
				n = l0 + 20
				o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
				q = l0 + 280
				r = b + 4
				if q == r {
				} else {
					c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
					if 95 < u(c+-1) {
						*I(p.Add(a, v(u(l0))+376)) = 0
					} else {
						*I(p.Add(a, v(u(l0))+376)) = c
						if c == 0 {
						} else {
							base.MemoryCopy(m, q, r, c)
						}
					}
				}
				s = b + 104
				if n == s {
				} else {
					d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 360, 4)))
					if 254 < u(d+-1) {
						*I(p.Add(a, v(u(l0))+276)) = 0
					} else {
						*I(p.Add(a, v(u(l0))+276)) = d
						if d == 0 {
						} else {
							base.MemoryCopy(m, n, s, d)
						}
					}
				}
				t = l0 + 380
				w = b + 364
				if t == w {
				} else {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 460, 4)))
					if 95 < u(e+-1) {
						*I(p.Add(a, v(u(l0))+476)) = 0
					} else {
						*I(p.Add(a, v(u(l0))+476)) = e
						if e == 0 {
						} else {
							base.MemoryCopy(m, t, w, e)
						}
					}
				}
				*I(p.Add(a, v(u(l0))+484)) = b + 465
				*I(p.Add(a, v(u(l0))+480)) = b + 464
				if o&3 != 2 {
					y = 134
				} else {
					E = 0
					F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
					if o == F {
						x = E
					} else {
						x = 134
					}
					y = x
				}
				f = y
			}
		}
	}
	return f
}
func Fn63910(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+24)) = c
	if 15 < u(c) {
		goto a
	}
	d = c
b:
	e = d<<4 + 15052096
	*I(p.Add(a, v(u(l0))+20)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, f, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+24))
	b = l + 1
	if j == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+28)) = b
	return 0
a:
	*I(p.Add(a, v(u(l0))+20)) = 0
	return 137
c:
	return 0
d:
	*I(p.Add(a, v(u(l0))+24)) = b
	if u(b) < 16 {
		d = b
		goto b
	}
	goto a
	goto a
}
func Fn63975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, j, y, g, k, h, l, z, A, c, C, n, D, o, q, d i
	var r, s, e, E, F, t, w, f i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if j == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, y, l1, j)
	}
	g = 134
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(k)>>5)&134217724, i(18532524), 4)))))
	if h == 0 {
		f = g
	} else {
		l = k & 127
		z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
		if u(z) <= u(l) {
			f = g
		} else {
			A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
			c = A + l*448
			C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
			if C&3 != 2 {
				f = g
			} else {
				n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
				*B(p.Add(a, v(u(l0))+20)) = b(D)
				o = l0 + 24
				q = c + 8
				if o == q {
				} else {
					d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
					if 191 < u(d+-1) {
						*I(p.Add(a, v(u(l0))+216)) = 0
					} else {
						*I(p.Add(a, v(u(l0))+216)) = d
						if d == 0 {
						} else {
							base.MemoryCopy(m, o, q, d)
						}
					}
				}
				r = l0 + 220
				s = c + 204
				if r == s {
				} else {
					e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
					if 191 < u(e+-1) {
						*I(p.Add(a, v(u(l0))+412)) = 0
					} else {
						*I(p.Add(a, v(u(l0))+412)) = e
						if e == 0 {
						} else {
							base.MemoryCopy(m, r, s, e)
						}
					}
				}
				*I(p.Add(a, v(u(l0))+420)) = c + 401
				*I(p.Add(a, v(u(l0))+416)) = c + 400
				if n&3 != 2 {
					w = 134
				} else {
					E = 0
					F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
					if n == F {
						t = E
					} else {
						t = 134
					}
					w = t
				}
				f = w
			}
		}
	}
	return f
}
func Fn63996(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, e i
	var d j
	a = Fn9012(m, 136)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 8))) = d
	*I(p.Add(c, v(u(a))+4)) = 15053248
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 8))) = d
	e = 0
	*I(p.Add(c, v(u(a))+52)) = e
	*I(p.Add(c, u(a))) = 11570912
	*J(p.Add(c, v(u(a))+24)) = d
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 128, 4))) = e
	*J(p.Add(c, v(u(a))+120)) = d
	*I(p.Add(c, v(u(a))+8)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+32)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+40)), 0, 8))) = d
	*B(p.Add(c, base.MemoryEA(m, v(u(a+48)), 0, 1))) = b(e)
	return a
}
func Fn64003(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var C, b, k, l, n, g, o, c, D, d, E, F, q, r, s, G i
	var H, t, h, e, J, K, w, x, y, z, L, A, j, N, O, P i
	var B i
	_ = E
	C = m.G0
	b = C - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	*I(p.Add(a, v(u(l0))+120)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 18569360
	*I(p.Add(a, v(u(b))+8)) = l
	n = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 65535 < u(g) {
		goto a
	}
	o = g & 255
	c = i(u(g) >> 8)
c:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	D = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18569508+c<<2, i(0), 4)))))
	if d == D {
		goto a
	}
	E = 68
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	q = 224
	r = o * q
	s = F + r
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	t = G + H*q
	if u(t) <= u(s) {
		goto b
	}
	h = r
	e = s
d:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+4, i(0), 4)))))
	if J&3 != 2 {
		goto e
	}
	K = base.I32_div_s(h, i(224))
	w = K + c<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 4))) = w
	A = w + 1
	j = e
f:
	*I(p.Add(a, u(n))) = A
	if j != 0 {
		goto g
	}
	B = 137
h:
	m.G0 = b + 16
	return B
g:
	N = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, v(u(l0))+124)) = N + 1
	O = Fn64004(m, l0, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	B = O
	goto h
a:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(8), 4)))))
	A = L
	j = 0
	goto f
b:
	z = c + 1
	if z != 256 {
		o = 0
		c = z
		goto c
	}
	goto a
e:
	x = 224
	y = e + x
	if u(y) < u(t) {
		h = h + x
		e = y
		goto d
	}
	goto b
i:
	return 0
}
func Fn64005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18569508), 4)))))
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
	h = n + g*224
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = Fn64004(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	b = q
a:
	return b
c:
	return 0
}
func Fn64042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, o, A, g, q, h, r, B, C, c, D, s, e, l, b, E i
	var F, n, G, H, K, t, w, L, N, x, O, P, Q, y, d, f i
	var R j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if o == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, A, l1, o)
d:
	g = 134
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(q)>>6)&67108860, i(18569508), 4)))))
	if h == 0 {
		f = g
		goto b
	}
	r = q & 255
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(B) <= u(r) {
		f = g
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	c = C + r*224
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if D&3 != 2 {
		f = g
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	e = 134
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if u(b) < u(l) {
		d = e
		goto a
	}
	E = *I(p.Add(a, k[66]))
	if u(l+E*320) <= u(b) {
		d = e
		goto a
	}
	F = base.I32_rem_u_s(b-l, i(320))
	if b == 0 {
		d = e
		goto a
	}
	if F != 0 {
		d = e
		goto a
	}
	n = b + 24
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if G != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = n
c:
	x = 128
f:
	R = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(l0))+32)) = R
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n+x)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = O
	P = *I(p.Add(a, v(u(l0))+12))
	Fn64026(m, l0+40, P, c+96)
	a = m.M
	if s&3 != 2 {
		d = e
		goto a
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if s == Q {
		goto g
	}
	y = 134
h:
	d = y
a:
	f = d
b:
	return f
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	K = Fn27273(m)
	a = m.M
	t = *I(p.Add(a, v(u(b))+156))
	if u(K+-1) < u(H) {
		goto i
	}
	w = n
j:
	*I(p.Add(a, v(u(l0))+24)) = w
	if t == 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(b))+164))
	N = Fn27273(m)
	a = m.M
	if u(N+-1) < u(L) {
		x = 136
		goto f
	}
	goto c
i:
	w = t
	goto j
g:
	y = 0
	goto h
}
func Fn64053(m *base.Module) int64 {
	a := m.M
	var d, h, e, j, k, b, l, n, o, f, g, q, r, c i
	_, _ = k, o
	d = 17820884
	h = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if h&15 != 0 {
		goto b
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto c
	}
b:
	k = Fn9547(m, d, 0)
	a = m.M
c:
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	o = Fn9550(m, 17820884)
	a = m.M
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541032), 4)))))
	if f == b {
		c = b
		goto a
	}
	g = f << 7
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
	if q == 128 {
		c = g
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
	c = g + r + -128
a:
	return base.I64_extend_i32_u(c * ((n - l) >> 4))
}
func Fn64070(m *base.Module) int64 {
	a := m.M
	var d, h, e, j, k, b, l, n, o, f, g, q, r, c i
	_, _ = k, o
	d = 17820884
	h = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if h&15 != 0 {
		goto b
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto c
	}
b:
	k = Fn9547(m, d, 0)
	a = m.M
c:
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	o = Fn9550(m, 17820884)
	a = m.M
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18542416), 4)))))
	if f == b {
		c = b
		goto a
	}
	g = f << 7
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
	if q == 128 {
		c = g
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
	c = g + r + -128
a:
	return base.I64_extend_i32_u(c * ((n - l) >> 4))
}
func Fn64089(m *base.Module) int64 {
	a := m.M
	var d, h, e, j, k, b, l, n, o, f, g, q, r, c i
	_, _ = k, o
	d = 17820884
	h = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if h&15 != 0 {
		goto b
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto c
	}
b:
	k = Fn9547(m, d, 0)
	a = m.M
c:
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	o = Fn9550(m, 17820884)
	a = m.M
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if f == b {
		c = b
		goto a
	}
	g = f << 8
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
	if q == 256 {
		c = g
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
	c = g + r + -256
a:
	return base.I64_extend_i32_u(c * ((n - l) >> 4))
}
func Fn64105(m *base.Module) int64 {
	a := m.M
	var d, h, e, j, k, b, l, n, o, f, g, q, r, c i
	_, _ = k, o
	d = 17820884
	h = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if h&15 != 0 {
		goto b
	}
	e = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if j == e {
		goto c
	}
b:
	k = Fn9547(m, d, 0)
	a = m.M
c:
	b = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17906800, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	o = Fn9550(m, 17820884)
	a = m.M
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541724), 4)))))
	if f == b {
		c = b
		goto a
	}
	g = f << 7
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
	if q == 128 {
		c = g
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
	c = g + r + -128
a:
	return base.I64_extend_i32_u(c * ((n - l) >> 4))
}
func Fn64138(m *base.Module, l0 int32) int32 {
	var o u
	a := m.M
	var X, f, w, x, y, q, z, h, Y, l, Z, aa, A, C, D, ab i
	var ac, E, r, n, ad, ae, F, G, H, K, af, L, d, ag, N, g i
	var s, c, ah, t, ai, aj, ak, O, P, al, am, Q, an, ao, R, ap i
	var S, T, aq, V, e, W i
	var ar, as j
	_ = Z
	X = m.G0
	f = X - 16
	m.G0 = f
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+64)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = w
	x = 18543040
	*I(p.Add(a, v(u(f))+8)) = x
	y = f + 12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if 1048575 < u(q) {
		goto b
	}
	z = q & 1023
	h = i(u(q) >> 10)
e:
	o++
	if o&4095 == 0 {
		base.SpinRelax()
	}
	Y = 0
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18543188+h<<2, i(0), 4)))))
	if l == Y {
		goto b
	}
	Z = 68
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	A = 72
	C = z * A
	D = aa + C
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	E = ab + ac*A
	if u(E) <= u(D) {
		goto c
	}
	r = C
	n = D
f:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n+4, i(0), 4)))))
	if ad&3 != 2 {
		goto g
	}
	ae = base.I32_div_s(r, i(72))
	F = ae + h<<10
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4))) = F
	L = F + 1
	d = n
h:
	*I(p.Add(a, u(y))) = L
	if d != 0 {
		goto i
	}
	W = 137
j:
	m.G0 = f + 16
	return W
i:
	ag = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+68)) = ag + 1
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	g = 134
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if u(c) < u(s) {
		e = g
		goto a
	}
	ah = *I(p.Add(a, k[67]))
	if u(s+ah<<8) <= u(c) {
		e = g
		goto a
	}
	if c == 0 {
		e = g
		goto a
	}
	if (c-s)&255 != 0 {
		e = g
		goto a
	}
	t = c + 24
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if ai != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+24)) = t
d:
	Q = 128
l:
	ar = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(l0))+32)) = ar
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t+Q)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	R = Fn61831(m, 18574840, ao)
	a = m.M
	if R == 0 {
		goto m
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 504, 8)))
	*J(p.Add(a, v(u(l0))+48)) = as
	S = 0
	T = 1
n:
	*B(p.Add(a, v(u(l0))+40)) = b(T)
	*I(p.Add(a, v(u(l0))+56)) = S
	if N&3 != 2 {
		e = g
		goto a
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if N == aq {
		goto o
	}
	V = 134
p:
	e = V
a:
	W = e
	goto j
b:
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(8), 4)))))
	L = af
	d = 0
	goto h
c:
	K = h + 1
	if K != 1024 {
		z = 0
		h = K
		goto e
	}
	goto b
g:
	G = 72
	H = n + G
	if u(H) < u(E) {
		r = r + G
		n = H
		goto f
	}
	goto c
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	ak = Fn27273(m)
	a = m.M
	O = *I(p.Add(a, v(u(c))+156))
	if u(ak+-1) < u(aj) {
		goto q
	}
	P = t
r:
	*I(p.Add(a, v(u(l0))+24)) = P
	if O == 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(c))+164))
	am = Fn27273(m)
	a = m.M
	if u(am+-1) < u(al) {
		Q = 136
		goto l
	}
	goto d
q:
	P = O
	goto r
m:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	S = ap
	T = 0
	goto n
o:
	V = 0
	goto p
}
func Fn64140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, q, F, h, r, l, s, G, H, d, K, t, f, n, c, L i
	var o, N, O, P, w, x, Q, R, y, S, T, z, V, A, C, W i
	var D, e, g i
	var X, Y j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	if q == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, F, l1, q)
d:
	h = 134
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(r)>>8)&16777212, i(18543188), 4)))))
	if l == 0 {
		g = h
		goto b
	}
	s = r & 1023
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(72), 4)))))
	if u(G) <= u(s) {
		g = h
		goto b
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(68), 4)))))
	d = H + s*72
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if K&3 != 2 {
		g = h
		goto b
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	f = 134
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if u(c) < u(n) {
		e = f
		goto a
	}
	L = *I(p.Add(a, k[67]))
	if u(n+L<<8) <= u(c) {
		e = f
		goto a
	}
	if c == 0 {
		e = f
		goto a
	}
	if (c-n)&255 != 0 {
		e = f
		goto a
	}
	o = c + 24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if N != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = o
c:
	y = 128
f:
	X = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(l0))+32)) = X
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o+y)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	z = Fn61831(m, 18574840, T)
	a = m.M
	if z == 0 {
		goto g
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 504, 8)))
	*J(p.Add(a, v(u(l0))+48)) = Y
	A = 0
	C = 1
h:
	*B(p.Add(a, v(u(l0))+40)) = b(C)
	*I(p.Add(a, v(u(l0))+56)) = A
	if t&3 != 2 {
		e = f
		goto a
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if t == W {
		goto i
	}
	D = 134
j:
	e = D
a:
	g = e
b:
	return g
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	P = Fn27273(m)
	a = m.M
	w = *I(p.Add(a, v(u(c))+156))
	if u(P+-1) < u(O) {
		goto k
	}
	x = o
l:
	*I(p.Add(a, v(u(l0))+24)) = x
	if w == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(c))+164))
	R = Fn27273(m)
	a = m.M
	if u(R+-1) < u(Q) {
		y = 136
		goto f
	}
	goto c
k:
	x = w
	goto l
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	A = V
	C = 0
	goto h
i:
	D = 0
	goto j
}
func Fn64149(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var R, e, t, w, x, o, y, g, S, h, T, V, z, A, B, W i
	var X, C, q, l, Y, D, E, F, G, Z, H, c, aa, K, f, r i
	var b, ab, s, ac, ad, ae, L, N, af, ag, O, ah, ai, P, d, Q i
	var aj j
	_ = T
	R = m.G0
	e = R - 16
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l0))+40)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = t
	w = 18547316
	*I(p.Add(a, v(u(e))+8)) = w
	x = e + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if 65535 < u(o) {
		goto b
	}
	y = o & 255
	g = i(u(o) >> 8)
e:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	S = 0
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18547464+g<<2, i(0), 4)))))
	if h == S {
		goto b
	}
	T = 68
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	z = 6
	A = y << (uint(z) % 32)
	B = V + A
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	C = W + X<<(uint(z)%32)
	if u(C) <= u(B) {
		goto c
	}
	q = A
	l = B
f:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l+4, i(0), 4)))))
	if Y&3 != 2 {
		goto g
	}
	D = q>>6 + g<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = D
	H = D + 1
	c = l
h:
	*I(p.Add(a, u(x))) = H
	if c != 0 {
		goto i
	}
	Q = 137
j:
	m.G0 = e + 16
	return Q
i:
	aa = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+44)) = aa + 1
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	f = 134
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if u(b) < u(r) {
		d = f
		goto a
	}
	ab = *I(p.Add(a, k[68]))
	if u(r+ab<<8) <= u(b) {
		d = f
		goto a
	}
	if b == 0 {
		d = f
		goto a
	}
	if (b-r)&255 != 0 {
		d = f
		goto a
	}
	s = b + 24
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if ac != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+24)) = s
d:
	O = 128
l:
	aj = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(l0))+32)) = aj
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s+O)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = ah
	if K&3 != 2 {
		d = f
		goto a
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
	if K == ai {
		goto m
	}
	P = 134
n:
	d = P
a:
	Q = d
	goto j
b:
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(8), 4)))))
	H = Z
	c = 0
	goto h
c:
	G = g + 1
	if G != 256 {
		y = 0
		g = G
		goto e
	}
	goto b
g:
	E = 64
	F = l + E
	if u(F) < u(C) {
		q = q + E
		l = F
		goto f
	}
	goto c
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	ae = Fn27273(m)
	a = m.M
	L = *I(p.Add(a, v(u(b))+156))
	if u(ae+-1) < u(ad) {
		goto o
	}
	N = s
p:
	*I(p.Add(a, v(u(l0))+24)) = N
	if L == 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(b))+164))
	ag = Fn27273(m)
	a = m.M
	if u(ag+-1) < u(af) {
		O = 136
		goto l
	}
	goto d
o:
	N = L
	goto p
m:
	P = 0
	goto n
}
func Fn64151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, o, A, g, q, h, r, B, C, d, D, s, e, l, b, E i
	var n, F, G, H, t, w, K, L, x, N, O, y, c, f i
	var P j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if o == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, A, l1, o)
d:
	g = 134
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(q)>>6)&67108860, i(18547464), 4)))))
	if h == 0 {
		f = g
		goto b
	}
	r = q & 255
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(B) <= u(r) {
		f = g
		goto b
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	d = C + r<<6
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if D&3 != 2 {
		f = g
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	e = 134
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if u(b) < u(l) {
		c = e
		goto a
	}
	E = *I(p.Add(a, k[68]))
	if u(l+E<<8) <= u(b) {
		c = e
		goto a
	}
	if b == 0 {
		c = e
		goto a
	}
	if (b-l)&255 != 0 {
		c = e
		goto a
	}
	n = b + 24
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	if F != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = n
c:
	x = 128
f:
	P = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(l0))+32)) = P
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n+x)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = N
	if s&3 != 2 {
		c = e
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if s == O {
		goto g
	}
	y = 134
h:
	c = y
a:
	f = c
b:
	return f
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	H = Fn27273(m)
	a = m.M
	t = *I(p.Add(a, v(u(b))+156))
	if u(H+-1) < u(G) {
		goto i
	}
	w = n
j:
	*I(p.Add(a, v(u(l0))+24)) = w
	if t == 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(b))+164))
	L = Fn27273(m)
	a = m.M
	if u(L+-1) < u(K) {
		x = 136
		goto f
	}
	goto c
i:
	w = t
	goto j
g:
	y = 0
	goto h
}
func Fn64183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, h, y, e, k, f, l, z, A, b, B, n, g, C, o, D i
	var E, q, F, r, c, d i
	var G, s, H, K, t, w, L j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if h == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, y, l1, h)
	}
	e = 134
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(k)>>8)&16777212, i(18565232), 4)))))
	if f == 0 {
		d = e
	} else {
		l = k & 1023
		z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
		if u(z) <= u(l) {
			d = e
		} else {
			A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
			b = A + l*9216
			B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
			if B&3 != 2 {
				d = e
			} else {
				n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
				g = 134
				C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
				o = Fn61959(m, 18576044, C)
				a = m.M
				if o == 0 {
					c = g
				} else {
					D = Fn63360(m, l0+24, o)
					a = m.M
					if D != 0 {
						c = g
					} else {
						G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
						*J(p.Add(a, v(u(l0))+424)) = G
						E = *I(p.Add(a, v(u(b))+12))
						q = Fn61831(m, 18574840, E)
						a = m.M
						if q != 0 {
							H = *J(p.Add(a, v(u(b))+16))
							K = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 504, 8)))
							t = K
							w = H
						} else {
							s = 0
							t = s
							w = s
						}
						*J(p.Add(a, v(u(l0))+440)) = w
						*J(p.Add(a, v(u(l0))+432)) = t
						L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 9200, 8)))
						*J(p.Add(a, v(u(l0))+448)) = L
						if n&3 != 2 {
							c = g
						} else {
							F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(8), 4)))))
							if n == F {
								r = 0
							} else {
								r = 134
							}
							c = r
						}
					}
				}
				d = c
			}
		}
	}
	return d
}
func Fn64241(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn9012(m, 720)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15054912
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, u(a))) = 11575184
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 416, 4))) = d
	*B(p.Add(c, v(u(a))+28)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 712, 4))) = d
	*J(p.Add(c, v(u(a))+704)) = 0
	*B(p.Add(c, v(u(a))+224)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 704
	return a
}
func Fn64250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>10)&4194300, i(18576192), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 4095
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*704
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = Fn64249(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	b = q
a:
	return b
c:
	return 0
}
func Fn64270(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, e, d i
	a = Fn9012(m, 960)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+4)) = 15055168
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 220, 4))) = d
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*I(p.Add(c, u(a))) = 11575476
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 416, 4))) = d
	*B(p.Add(c, v(u(a))+28)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 952, 4))) = d
	*J(p.Add(c, v(u(a))+944)) = 0
	*B(p.Add(c, v(u(a))+224)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18715096
	*I(p.Add(c, v(u(a))+8)) = a + 944
	return a
}
func Fn64278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, c, f, d, g, l, n, h, o, q, r, b i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, k, l1, e)
b:
	c = 134
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 944, 4)))
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>10)&4194300, i(18576192), 4)))))
	if d == 0 {
		b = c
		goto a
	}
	g = f & 4095
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(l) <= u(g) {
		b = c
		goto a
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	h = n + g*704
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if o&3 != 2 {
		b = c
		goto a
	}
	q = Fn64277(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	b = q
a:
	return b
c:
	return 0
}
func Fn64353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, h, y, e, z, l, A, c, C, n, D, f, b, o, E, F i
	var g, G, q, r, H, s, K, t, L, w, N, d i
	var O j
	_ = C
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if h == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, y, l1, h)
	}
	e = 134
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if z != 1 {
		d = e
	} else {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004968, 4)))
		A = *I(p.Add(a, v(u(l0))+68))
		c = *I(p.Add(a, v(u(l0))+60))
		C = base.B2i32(c < 0)
		if c < 0 {
			n = A
		} else {
			n = c
		}
		if u(n) <= u(l) {
			d = e
		} else {
			D = *I(p.Add(a, v(u(l0))+64))
			if c < 0 {
				f = D
			} else {
				f = l0 + 64
			}
			if f == 0 {
				d = e
			} else {
				b = f + l*4592
				o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
				if o == 0 {
				} else {
					base.MemoryCopy(m, l0+1003360, b, o)
				}
				E = *I(p.Add(a, v(u(b))+68))
				*I(p.Add(a, v(u(l0))+v(k[69]))) = E
				F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1116, 4)))
				*I(p.Add(a, v(u(l0))+v(k[70]))) = F
				g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 2148, 4)))
				if g != 0 {
					if g == 0 {
					} else {
						base.MemoryCopy(m, l0+1003432, b+1120, g)
					}
					G = *I(p.Add(a, v(u(b))+2148))
					q = G
				} else {
					q = 0
				}
				*I(p.Add(a, v(u(l0))+v(k[71]))) = q
				r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 3180, 4)))
				if r == 0 {
				} else {
					base.MemoryCopy(m, l0+1004460, b+2152, r)
				}
				H = *I(p.Add(a, v(u(b))+3180))
				*I(p.Add(a, v(u(l0))+v(k[72]))) = H
				s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4212, 4)))
				if s == 0 {
				} else {
					base.MemoryCopy(m, l0+1004528, b+3184, s)
				}
				K = *I(p.Add(a, v(u(b))+v(k[73])))
				*I(p.Add(a, v(u(l0))+v(k[74]))) = K
				O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4216, 8)))
				*J(p.Add(a, v(u(l0))+v(k[75]))) = O
				t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4320, 4)))
				if t == 0 {
				} else {
					base.MemoryCopy(m, l0+1004608, b+4224, t)
				}
				L = *I(p.Add(a, v(u(b))+v(k[76])))
				*I(p.Add(a, v(u(l0))+v(k[77]))) = L
				w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4580, 4)))
				if w == 0 {
				} else {
					base.MemoryCopy(m, l0+1004708, b+4324, w)
				}
				N = *I(p.Add(a, v(u(b))+v(k[78])))
				*I(p.Add(a, v(u(l0))+v(k[79]))) = N
				d = 0
			}
		}
	}
	return d
}
func Fn64590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h i
	var k, l, n j
	_ = g
	b = 0
	d = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = l
	*I(p.Add(a, v(u(l0))+32)) = 1065353216
	*J(p.Add(a, v(u(l0))+24)) = k
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = c
	*J(p.Add(a, u(l0))) = 0
	Fn64583(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		g = Fn64645(m, l0)
		a = m.M
		h = m.ExcPending
		if h != 0 {
		} else {
			{
				m.ExcTag = u(f)
				m.ExcVals[0] = v(n)
				m.ExcPending = 1
			}
		}
		return 0
	}
	return l0
}
func Fn64741(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, f, c, d, g, h i
	e = m.G0
	a = e - 16
	m.G0 = a
	if l0 != 0 {
		d = l0
		goto a
	}
	f = m.G1
	c = *I(p.Add(b, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	if c == 0 {
		goto b
	}
	d = c
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 10281964
	Fn15035(m, d+776, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	m.G0 = a + 16
	return 0
c:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, h, d, A, k, l, C, e, D, E, n, o, q, r, c, f i
	var F, g, s, b, t, G, J, K, L, N, w, O, x, P, y, Q i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = -1
	d = i(j(h<<(uint(l2)%32)) ^ j(h))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	k = A + z*112
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	C = m.G1
	e = 0
	if d == e {
		b = e
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1394, 1))))
	if E&1 != 0 {
		goto d
	}
	n = 12
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k+n)), 0, 4)))
	if o == 0 {
		b = e
		goto a
	}
	q = 24
	r = 0
	c = l + q
	f = d
f:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-10)), 0, 2))))
	g = r + F
	if u(l+o*q) <= u(c) {
		b = g
		goto a
	}
	s = 1
	if u(s) < u(f) {
		r = g
		c = c + 24
		f = i(u(f) >> (uint(s) % 32))
		goto f
	}
	b = g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 3080, 4))) = b
	t = l3 + 8
	G = *I(p.Add(a, v(u(l1))+56))
	J = *I(p.Add(a, v(u(l3))+4))
	Fn16211(m, t, G, J, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, v(u(l1))+56))
	w = Fn14719(m, L, N, t, d, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+60))
	if x == 0 {
		goto b
	}
	P = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 304, 4)))
	if y == 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l1))+56))
	base.MemoryCopy(m, x, Q, y)
b:
	return w
d:
	n = 16
	goto e
c:
	return 0
}
func Fn65045(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l i
	var n j
	_ = k
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 9916788
	*I(p.Add(a, v(u(l0))+20)) = 8678
	*I(p.Add(a, v(u(l0))+8)) = 0
	b = l0 + 8
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	*I(p.Add(a, u(l0))) = e
	f = Fn65048(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		h = i(m.ExcTag)
		n = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = c
		k = Fn22270(m, b)
		a = m.M
		l = m.ExcPending
		if l != 0 {
		} else {
			{
				m.ExcTag = u(h)
				m.ExcVals[0] = v(n)
				m.ExcPending = 1
			}
		}
		return 0
	}
	*I(p.Add(a, v(u(l0))+4)) = f
	return l0
}
func Fn65424(m *base.Module, l0 int32) int32 {
	var a i
	switch l0 + -64384 {
	case 0:
		goto b
	case 1, 2, 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	default:
	}
	switch l0 + -64320 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if l0 == 64256 {
		a = 63009
		goto a
	}
c:
	a = l0 + -1438
a:
	return a & 65535
e:
	a = 48579
	goto a
d:
	a = 48578
	goto a
b:
	a = 48577
	goto a
g:
	a = 48576
	goto a
f:
	a = 48575
	goto a
}
func Fn65448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, n, c, b, f, g, j, o, d, q, r, s, k i
	e = l2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	c = l1
	b = l0 + 28
	f = e
	for {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		j = 6
		o = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(g)>>(uint(j)%32))&67108860)), 0, 4)))
		d = o + g&255<<1
		q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 512, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 2))) = h(q)
		r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1024, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))) = h(r)
		s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1536, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(s)
		k = f + -1
		if k != 0 {
			c = c + 4
			b = b + j
			f = k
			continue
		}
		break
		break
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 2))) = h(e)
	return
}
func Fn65480(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, w, x, d, y, e, c, f, g, h, j, k, z, l, n i
	var o, q, r, A, s i
	t = m.G0
	b = t - 16
	m.G0 = b
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if w != 0 {
	} else {
		x = *I(p.Add(a, v(u(l0))+8))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
		y = *I(p.Add(a, v(u(l0))+4))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
		if d == e {
		} else {
			c = d
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c + -68
				f = b + 8
				g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				if h == 0 {
				} else {
					Fn65470(m, g, h)
					a = m.M
					j = *I(p.Add(a, u(f)))
					k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
					z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
					Fn9018(m, k, z-k)
					a = m.M
				}
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c + -80
				l = b + 12
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
				o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
				if o == 0 {
				} else {
					Fn65470(m, n, o)
					a = m.M
					q = *I(p.Add(a, u(l)))
					r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
					A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
					Fn9018(m, r, A-r)
					a = m.M
				}
				s = c + -84
				if s != e {
					c = s
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 16
	return l0
}
func Fn65658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.M
	var a, b, j, k, c, l, g, d, e, h i
	if u(l2) <= u(l1) {
		e = l1
		goto a
	}
	a = l1
c:
	b = Fn65626(m, l0, a, l2)
	f = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	switch b {
	case 0:
		h = b
		goto e
	case 1:
		goto f
	default:
	}
b:
	d = a + b
	if u(d) < u(l2) {
		a = d
		goto c
	}
	e = d
a:
	h = e - l1
e:
	return h
f:
	if l4 == 0 {
		goto b
	}
	k = i(*B(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 1))))
	c = l3
g:
	l = i(*B(p.Add(f, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l == k&255 {
		e = a
		goto a
	}
	g = c + 1
	if u(g) < u(l3+l4) {
		c = g
		goto g
	}
	goto b
d:
	return 0
}
func Fn65750(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, c i
	if l0 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 736, 4)))
	if d != 0 {
		c = -64
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+560))
	if u(e) <= u(l0) {
		goto d
	}
	Fn65751(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
e:
	b = *I(p.Add(a, v(u(l0))+724))
	if b == 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+728))
	m.T0[b].(func(*base.Module, i, i))(m, j, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	c = 0
c:
	return c
d:
	g = *I(p.Add(a, v(u(l0))+564))
	Fn65751(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if u(l0) < u(g) {
		goto a
	}
	goto e
b:
	return 0
f:
	Fn9058(m, l0)
	a = m.M
	goto a
}
func Fn65954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, f, b, r, c, g, h, a, j, k, s, l, n, o, q i
	e = l1 + 1
	f = 0
	b = l0
	for {
		r = *I(p.Add(d, base.MemoryEA(m, v(u(b)), 0, 4)))
		c = r + f
		g = e + -1
		if g != 0 {
			e = g
			f = c
			b = b + 4
			continue
		}
		break
		break
	}
	h = i(u(c) >> (uint(l2) % 32))
	if u(h) < 2 {
		q = c
	} else {
		a = l0
		j = 0
		k = l1 + 1
		for {
			s = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 4)))
			l = i(u(s)>>(uint(base.I32_clz(h)^31)%32)) + 1
			*I(p.Add(d, u(a))) = l
			n = l + j
			o = k + -1
			if o != 0 {
				a = a + 4
				j = n
				k = o
				continue
			}
			break
			break
		}
		q = n
	}
	return q
}
func Fn66200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, c, a, k, d, e, f, l, n, o, q, g i
	var r j
	_ = l
	h = m.G0
	c = 16
	a = h - c
	m.G0 = a
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = k - l1 + c
	e = 512
	if d < e {
		goto b
	}
	f = e
c:
	if f < l2 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	r = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = r
	l = Fn66373(m, l3, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l1 + l2
e:
	m.G0 = a + 16
	return g
d:
	o = Fn66293(m, l0, l1, l2, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = o
	goto e
b:
	f = d
	goto c
a:
	return 0
}
func Fn66240(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, b, c, g, h, k, l, d, n, e i
	var o j
	_ = k
	f = m.G0
	b = f - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 15
	*I(p.Add(a, v(u(b))+16)) = 878726
	o = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = o
	g = Fn66344(m, b+24, 514314, 180, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn66345(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	n = *I(p.Add(a, v(u(c))+4))
	m.G0 = b + 32
	if d < 0 {
		goto c
	}
	e = d
d:
	return base.I64_extend_i32_u(e)
a:
	return 0
c:
	e = n
	goto d
}
func Fn66434(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var c, e, f j
	var k, g, l, d, n, h, o, q, r i
	if base.B2i32(l0 == 0) == 0 {
		c = l0
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
			g = k + -1
			*I(p.Add(a, v(u(l1))+88)) = g
			e = 10
			f = base.I64_div_u_s(c, e)
			l = base.I32_wrap_i64(c-f*e) | 48
			*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(l)
			if 9 < v(c) {
				c = f
				continue
			}
			break
			break
		}
		d = *I(p.Add(a, v(u(l1))+88))
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		h = d + -1
		*I(p.Add(a, v(u(l1))+88)) = h
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(n)
		q = *I(p.Add(a, v(u(l1))+88))
		r = 46
		*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))) = b(r)
		return o - d
	}
	return 0
}
func Fn66486(m *base.Module) int64 {
	a := m.M
	var e, q, b, f, d, r, c, g, s, h, k, t i
	var l, n, o, w, x, y j
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	f = 16
	d = b + f
	r = m.G0
	c = r - f
	m.G0 = c
	g = Fn9115(m, e, 1, c+8)
	a = m.M
	if g == e {
		h = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = h
		l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		n = 1000000000
		o = base.I64_div_u_s(l, n)
		*J(p.Add(a, u(d))) = o
		w = l - o*n
		*U(p.Add(a, v(u(d))+8)) = u(w)
		k = h
	} else {
		s = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 4))) = g
		k = -1
	}
	m.G0 = c + 16
	if k == 0 {
		x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		y = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
		m.G0 = b + 32
		return y + x*1000000000
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1238960
	*I(p.Add(a, u(b))) = 1087616
	Fn66502(m, 3, 499212, 17, 195844, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
